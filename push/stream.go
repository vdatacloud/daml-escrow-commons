package push

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Stream is an open SSE response.
type Stream struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

// NewStream starts an SSE response on w: the event-stream headers, no
// caching or proxy buffering, and no write deadline (a stream outlives the
// server's WriteTimeout by design; heartbeats and the client's own reconnect
// bound it instead). Call it before writing anything else.
func NewStream(w http.ResponseWriter) (*Stream, error) {
	rc := http.NewResponseController(w)
	// Best effort: a writer without deadlines (a test recorder) has none to clear.
	_ = rc.SetWriteDeadline(time.Time{})
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no") // nginx and similar proxies: don't buffer
	w.WriteHeader(http.StatusOK)
	if err := rc.Flush(); err != nil {
		return nil, fmt.Errorf("push: the response can't be streamed: %w", err)
	}
	return &Stream{w: w, rc: rc}, nil
}

// Send writes e and flushes it to the client.
func (s *Stream) Send(e Event) error {
	if err := Encode(s.w, e); err != nil {
		return err
	}
	if err := s.rc.Flush(); err != nil {
		return fmt.Errorf("push: flushing an event: %w", err)
	}
	return nil
}

// Ping writes a heartbeat comment and flushes it.
func (s *Stream) Ping() error {
	if _, err := s.w.Write([]byte(Heartbeat)); err != nil {
		return fmt.Errorf("push: writing a heartbeat: %w", err)
	}
	if err := s.rc.Flush(); err != nil {
		return fmt.Errorf("push: flushing a heartbeat: %w", err)
	}
	return nil
}

// Source is where a topic's events come from: the store that keeps them
// (Replay) and the broker that announces new ones (Subscribe). A service
// backs it with its own database, e.g. a table plus Postgres LISTEN/NOTIFY,
// so every replica sees every event.
type Source interface {
	// Subscribe delivers the topic's events published from now on. The
	// channel closes when the subscription ends: ctx done, the returned
	// cancel called, or the subscriber fell too far behind (the client then
	// reconnects and replays, so nothing is lost).
	Subscribe(ctx context.Context, topic Topic) (<-chan Event, func(), error)
	// Replay returns the topic's stored events with Seq greater than after,
	// in Seq order.
	Replay(ctx context.Context, topic Topic, after uint64) ([]Event, error)
}

// ServeOptions tunes Serve.
type ServeOptions struct {
	// Heartbeat is the idle interval between pings (default 15s: under the
	// usual 30-100 s proxy idle timeouts).
	Heartbeat time.Duration
	// Final reports whether e is the topic's last event (an operation's
	// terminal state); Serve returns after sending it. Nil never ends.
	Final func(Event) bool
}

// DefaultHeartbeat is ServeOptions.Heartbeat's default.
const DefaultHeartbeat = 15 * time.Second

// Serve streams topic to the client: first the events after its
// Last-Event-ID, then new ones as they are published, with heartbeats in
// between. It subscribes before replaying, so an event published in between
// is not missed, and drops any it has already sent. It returns when the
// client goes away, the final event is sent, or the subscription ends.
// The caller has already checked that the requester may read topic.
func Serve(w http.ResponseWriter, r *http.Request, topic Topic, src Source, opts ServeOptions) error {
	if opts.Heartbeat <= 0 {
		opts.Heartbeat = DefaultHeartbeat
	}
	ctx := r.Context()
	events, cancel, err := src.Subscribe(ctx, topic)
	if err != nil {
		return fmt.Errorf("push: subscribing to %s: %w", topic.Kind(), err)
	}
	defer cancel()
	last := ParseLastEventID(r.Header.Get("Last-Event-ID"))
	missed, err := src.Replay(ctx, topic, last)
	if err != nil {
		return fmt.Errorf("push: replaying %s: %w", topic.Kind(), err)
	}
	s, err := NewStream(w)
	if err != nil {
		return err
	}
	send := func(e Event) (done bool, err error) {
		if e.Seq != 0 && e.Seq <= last {
			return false, nil
		}
		if err := s.Send(e); err != nil {
			return true, err
		}
		if e.Seq != 0 {
			last = e.Seq
		}
		return opts.Final != nil && opts.Final(e), nil
	}
	for _, e := range missed {
		if done, err := send(e); done || err != nil {
			return err
		}
	}
	tick := time.NewTicker(opts.Heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			if err := s.Ping(); err != nil {
				return err
			}
		case e, ok := <-events:
			if !ok {
				return nil
			}
			if done, err := send(e); done || err != nil {
				return err
			}
		}
	}
}

// MemoryBroker is an in-process Source: it keeps each topic's events and
// fans new ones out to subscribers. For tests and a single replica only;
// several replicas need a shared Source.
type MemoryBroker struct {
	mu      sync.Mutex
	history map[Topic][]Event
	subs    map[Topic]map[chan Event]struct{}
	// Buffer is each subscriber's channel size (default 64); a subscriber
	// that falls further behind is dropped and replays on reconnect.
	Buffer int
}

// NewMemoryBroker is an empty MemoryBroker.
func NewMemoryBroker() *MemoryBroker {
	return &MemoryBroker{history: map[Topic][]Event{}, subs: map[Topic]map[chan Event]struct{}{}}
}

// ErrOutOfOrder is a published event whose Seq doesn't follow the topic's last.
var ErrOutOfOrder = errors.New("push: event out of order")

// Publish records e on topic and delivers it to the topic's subscribers. A
// zero Seq is assigned the next one. It returns the event as recorded.
func (b *MemoryBroker) Publish(topic Topic, e Event) (Event, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	h := b.history[topic]
	var prev uint64
	if len(h) > 0 {
		prev = h[len(h)-1].Seq
	}
	switch {
	case e.Seq == 0:
		e.Seq = prev + 1
	case e.Seq <= prev:
		return Event{}, fmt.Errorf("%w: %d after %d", ErrOutOfOrder, e.Seq, prev)
	}
	b.history[topic] = append(h, e)
	for ch := range b.subs[topic] {
		select {
		case ch <- e:
		default: // too far behind: drop it; it replays on reconnect
			delete(b.subs[topic], ch)
			close(ch)
		}
	}
	return e, nil
}

// Subscribe implements Source.
func (b *MemoryBroker) Subscribe(ctx context.Context, topic Topic) (<-chan Event, func(), error) {
	size := b.Buffer
	if size <= 0 {
		size = 64
	}
	ch := make(chan Event, size)
	b.mu.Lock()
	if b.subs[topic] == nil {
		b.subs[topic] = map[chan Event]struct{}{}
	}
	b.subs[topic][ch] = struct{}{}
	b.mu.Unlock()
	drop := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if _, ok := b.subs[topic][ch]; ok {
			delete(b.subs[topic], ch)
			close(ch)
		}
	}
	stop := context.AfterFunc(ctx, drop)
	cancel := func() { stop(); drop() }
	return ch, cancel, nil
}

// Replay implements Source.
func (b *MemoryBroker) Replay(_ context.Context, topic Topic, after uint64) ([]Event, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Event
	for _, e := range b.history[topic] {
		if e.Seq > after {
			out = append(out, e)
		}
	}
	return out, nil
}
