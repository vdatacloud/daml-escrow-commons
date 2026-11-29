package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vdatacloud/daml-escrow-commons/push"
)

// ErrNotFound is an operation the store doesn't have.
var ErrNotFound = errors.New("operation: not found")

// ErrIdempotencyConflict is an idempotency key reused for a different kind
// of operation or by a different owner.
var ErrIdempotencyConflict = errors.New("operation: idempotency key reused for a different operation")

// Store keeps operations. A service implements it over its own database
// (this module holds no database code); MemoryStore is the in-process one
// for tests. Every change is also a push event on Topic(id), so a Store is
// usually a push.Source too.
type Store interface {
	// Create stores op (Seq 1). With a non-empty idempotencyKey, a second
	// Create with the same key, owner and kind returns the first operation
	// and created=false; the same key with another owner or kind is
	// ErrIdempotencyConflict.
	Create(ctx context.Context, op *Operation, idempotencyKey string) (stored *Operation, created bool, err error)
	// Get returns the operation, or ErrNotFound.
	Get(ctx context.Context, id string) (*Operation, error)
	// Update applies change to the stored operation atomically and returns
	// the result; change usually calls Transition. An error from change
	// leaves the operation as it was.
	Update(ctx context.Context, id string, change func(*Operation) error) (*Operation, error)
	// Resumable lists operations not in a terminal state, for the worker's
	// sweep after a restart.
	Resumable(ctx context.Context) ([]*Operation, error)
}

// Event is op as a push event.
func Event(op *Operation) (push.Event, error) {
	data, err := json.Marshal(op)
	if err != nil {
		return push.Event{}, fmt.Errorf("operation: encoding an event: %w", err)
	}
	return push.Event{Seq: op.Seq, Type: EventType, Data: data}, nil
}

// MemoryStore is an in-process Store and push.Source. For tests and a
// single replica only.
type MemoryStore struct {
	mu     sync.Mutex
	ops    map[string]*Operation
	keys   map[string]string // idempotency key -> operation id
	broker *push.MemoryBroker
	now    func() time.Time
}

// NewMemoryStore is an empty MemoryStore; now defaults to time.Now.
func NewMemoryStore(now func() time.Time) *MemoryStore {
	if now == nil {
		now = time.Now
	}
	return &MemoryStore{ops: map[string]*Operation{}, keys: map[string]string{}, broker: push.NewMemoryBroker(), now: now}
}

func clone(op *Operation) *Operation {
	c := *op
	if op.Result != nil {
		c.Result = append(json.RawMessage(nil), op.Result...)
	}
	if op.Error != nil {
		e := *op.Error
		c.Error = &e
	}
	return &c
}

func (s *MemoryStore) publish(op *Operation) error {
	e, err := Event(op)
	if err != nil {
		return err
	}
	_, err = s.broker.Publish(Topic(op.ID), e)
	return err
}

// Create implements Store.
func (s *MemoryStore) Create(_ context.Context, op *Operation, key string) (*Operation, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key != "" {
		if id, ok := s.keys[key]; ok {
			prev := s.ops[id]
			if prev.Owner != op.Owner || prev.Kind != op.Kind {
				return nil, false, ErrIdempotencyConflict
			}
			return clone(prev), false, nil
		}
	}
	if !op.State.Valid() {
		op.State = Queued
	}
	now := s.now()
	op.Seq, op.CreatedAt, op.UpdatedAt = 1, now, now
	stored := clone(op)
	s.ops[op.ID] = stored
	if key != "" {
		s.keys[key] = op.ID
	}
	if err := s.publish(stored); err != nil {
		return nil, false, err
	}
	return clone(stored), true, nil
}

// Get implements Store.
func (s *MemoryStore) Get(_ context.Context, id string) (*Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, ok := s.ops[id]
	if !ok {
		return nil, ErrNotFound
	}
	return clone(op), nil
}

// Update implements Store.
func (s *MemoryStore) Update(_ context.Context, id string, change func(*Operation) error) (*Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, ok := s.ops[id]
	if !ok {
		return nil, ErrNotFound
	}
	next := clone(op)
	before := next.Seq
	if err := change(next); err != nil {
		return nil, err
	}
	if next.Seq == before { // a change without a transition (e.g. CancelRequested)
		next.Seq++
		next.UpdatedAt = s.now()
	}
	s.ops[id] = next
	if err := s.publish(next); err != nil {
		return nil, err
	}
	return clone(next), nil
}

// Resumable implements Store.
func (s *MemoryStore) Resumable(context.Context) ([]*Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*Operation
	for _, op := range s.ops {
		if !op.State.Terminal() {
			out = append(out, clone(op))
		}
	}
	return out, nil
}

// Subscribe implements push.Source.
func (s *MemoryStore) Subscribe(ctx context.Context, topic push.Topic) (<-chan push.Event, func(), error) {
	return s.broker.Subscribe(ctx, topic)
}

// Replay implements push.Source.
func (s *MemoryStore) Replay(ctx context.Context, topic push.Topic, after uint64) ([]push.Event, error) {
	return s.broker.Replay(ctx, topic, after)
}

// IsFinal reports whether a push event is an operation's terminal state, for
// push.ServeOptions.Final.
func IsFinal(e push.Event) bool {
	if e.Type != EventType {
		return false
	}
	var op struct {
		State State `json:"state"`
	}
	return json.Unmarshal(e.Data, &op) == nil && op.State.Terminal()
}
