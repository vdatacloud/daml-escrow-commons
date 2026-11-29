package push

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type goldenCase struct {
	Name  string `json:"name"`
	Event struct {
		Seq  uint64 `json:"seq"`
		Type string `json:"type"`
		Data string `json:"data"`
	} `json:"event"`
	Wire string `json:"wire"`
}

func TestEncodeGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/events.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []goldenCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no golden cases")
	}
	for _, c := range f.Cases {
		var b bytes.Buffer
		if err := Encode(&b, Event{Seq: c.Event.Seq, Type: c.Event.Type, Data: []byte(c.Event.Data)}); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		if b.String() != c.Wire {
			t.Errorf("%s: wire %q, want %q", c.Name, b.String(), c.Wire)
		}
	}
}

func TestEncodeRejectsBadType(t *testing.T) {
	for _, typ := range []string{"two words", "line\nbreak", "9starts-with-digit", strings.Repeat("a", 65)} {
		if err := Encode(&bytes.Buffer{}, Event{Type: typ}); !errors.Is(err, ErrInvalidEvent) {
			t.Errorf("type %q: err %v, want ErrInvalidEvent", typ, err)
		}
	}
}

func TestParseTopic(t *testing.T) {
	for s, ok := range map[string]bool{
		"operation:op_3f2a":                     true,
		"escrow:00ab:cd.ef-1":                   true,
		"worklist:me":                           true,
		"Operation:x":                           false,
		"operation:":                            false,
		":x":                                    false,
		"operation:has space":                   false,
		"operation:" + strings.Repeat("a", 201): false,
	} {
		topic, err := ParseTopic(s)
		if ok != (err == nil) {
			t.Errorf("ParseTopic(%q) err %v, want ok=%v", s, err, ok)
		}
		if ok && (topic.Kind()+":"+topic.ID() != s) {
			t.Errorf("Kind/ID of %q: %q %q", s, topic.Kind(), topic.ID())
		}
	}
}

func TestParseLastEventID(t *testing.T) {
	for v, want := range map[string]uint64{"": 0, "12": 12, " 5 ": 5, "x": 0, "-1": 0} {
		if got := ParseLastEventID(v); got != want {
			t.Errorf("ParseLastEventID(%q) = %d, want %d", v, got, want)
		}
	}
}

func TestMemoryBrokerOrderAndReplay(t *testing.T) {
	b := NewMemoryBroker()
	topic := Topic("operation:op_1")
	e1, err := b.Publish(topic, Event{Type: "operation", Data: []byte("1")})
	if err != nil || e1.Seq != 1 {
		t.Fatalf("first publish: %+v %v", e1, err)
	}
	if _, err := b.Publish(topic, Event{Seq: 1}); !errors.Is(err, ErrOutOfOrder) {
		t.Fatalf("repeated seq: %v, want ErrOutOfOrder", err)
	}
	if _, err := b.Publish(topic, Event{Seq: 5, Data: []byte("5")}); err != nil {
		t.Fatal(err)
	}
	got, _ := b.Replay(context.Background(), topic, 1)
	if len(got) != 1 || got[0].Seq != 5 {
		t.Fatalf("replay after 1: %+v", got)
	}
}

func TestMemoryBrokerDropsASlowSubscriber(t *testing.T) {
	b := NewMemoryBroker()
	b.Buffer = 1
	topic := Topic("operation:op_1")
	ch, cancel, _ := b.Subscribe(context.Background(), topic)
	defer cancel()
	_, _ = b.Publish(topic, Event{})
	_, _ = b.Publish(topic, Event{}) // buffer full: dropped
	<-ch
	if _, ok := <-ch; ok {
		t.Fatal("a subscriber past its buffer should be closed")
	}
	cancel() // idempotent after the drop
}

// readEvents parses SSE from r into (id, type, data) triples until n events.
func readEvents(t *testing.T, sc *bufio.Scanner, n int) [][3]string {
	t.Helper()
	var out [][3]string
	var cur [3]string
	var data []string
	for len(out) < n && sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			if data != nil || cur[0] != "" || cur[1] != "" {
				cur[2] = strings.Join(data, "\n")
				out = append(out, cur)
			}
			cur, data = [3]string{}, nil
		case strings.HasPrefix(line, ":"):
		case strings.HasPrefix(line, "id: "):
			cur[0] = strings.TrimPrefix(line, "id: ")
		case strings.HasPrefix(line, "event: "):
			cur[1] = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = append(data, strings.TrimPrefix(line, "data: "))
		}
	}
	return out
}

func TestServeReplaysThenStreamsUntilFinal(t *testing.T) {
	b := NewMemoryBroker()
	topic := Topic("operation:op_1")
	_, _ = b.Publish(topic, Event{Type: "operation", Data: []byte("QUEUED")})
	_, _ = b.Publish(topic, Event{Type: "operation", Data: []byte("SUBMITTED")})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = Serve(w, r, topic, b, ServeOptions{
			Heartbeat: 20 * time.Millisecond,
			Final:     func(e Event) bool { return string(e.Data) == "COMMITTED" },
		})
	}))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	req.Header.Set("Last-Event-ID", "1") // saw QUEUED already
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	got := readEvents(t, sc, 1)
	if len(got) != 1 || got[0] != [3]string{"2", "operation", "SUBMITTED"} {
		t.Fatalf("replay: %v", got)
	}
	time.Sleep(50 * time.Millisecond) // a heartbeat or two in between
	_, _ = b.Publish(topic, Event{Type: "operation", Data: []byte("COMMITTED")})
	got = readEvents(t, sc, 1)
	if len(got) != 1 || got[0] != [3]string{"3", "operation", "COMMITTED"} {
		t.Fatalf("live: %v", got)
	}
	if sc.Scan() && sc.Text() != "" && !strings.HasPrefix(sc.Text(), ":") {
		t.Fatalf("after the final event the stream should end, got %q", sc.Text())
	}
}

// A stream outlives the server's WriteTimeout: NewStream clears the deadline.
func TestNewStreamOutlivesWriteTimeout(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := NewStream(w)
		if err != nil {
			t.Error(err)
			return
		}
		time.Sleep(250 * time.Millisecond)
		_ = s.Send(Event{Seq: 1, Type: "done", Data: []byte("ok")})
	}))
	srv.Config.WriteTimeout = 100 * time.Millisecond
	srv.Start()
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	got := readEvents(t, bufio.NewScanner(resp.Body), 1)
	if len(got) != 1 || got[0][2] != "ok" {
		t.Fatalf("event after the server's WriteTimeout: %v", got)
	}
}
