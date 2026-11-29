package operation

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vdatacloud/daml-escrow-commons/apierror"
	"github.com/vdatacloud/daml-escrow-commons/push"
)

var t0 = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func TestStates(t *testing.T) {
	terminal := map[State]bool{Committed: true, Rejected: true, TimedOut: true, Cancelled: true}
	for _, s := range []State{Queued, AwaitingSigner, Submitted, Committed, Rejected, TimedOut, Cancelled} {
		if !s.Valid() {
			t.Errorf("%s not valid", s)
		}
		if s.Terminal() != terminal[s] {
			t.Errorf("%s terminal=%v", s, s.Terminal())
		}
		if s.Terminal() && len(transitions[s]) != 0 {
			t.Errorf("terminal %s has transitions", s)
		}
	}
	if State("DONE").Valid() {
		t.Error("unknown state valid")
	}
}

func TestTransition(t *testing.T) {
	for _, c := range []struct {
		from, to State
		ok       bool
	}{
		{Queued, Submitted, true},
		{Queued, AwaitingSigner, true},
		{Queued, Cancelled, true},
		{Queued, Committed, false}, // never committed without a submission
		{AwaitingSigner, Submitted, true},
		{AwaitingSigner, TimedOut, true},
		{Submitted, Submitted, true}, // the next step
		{Submitted, Queued, true},    // between steps
		{Submitted, Committed, true},
		{Committed, Submitted, false},
		{Cancelled, Queued, false},
		{Rejected, Committed, false},
	} {
		op := &Operation{State: c.from, Seq: 4, CancelRequested: true}
		err := Transition(op, c.to, t0)
		if c.ok != (err == nil) {
			t.Errorf("%s -> %s: err %v, want ok=%v", c.from, c.to, err, c.ok)
			continue
		}
		if !c.ok {
			if !errors.Is(err, ErrInvalidTransition) || op.State != c.from || op.Seq != 4 {
				t.Errorf("%s -> %s refused but changed: %+v %v", c.from, c.to, op, err)
			}
			continue
		}
		if op.State != c.to || op.Seq != 5 || !op.UpdatedAt.Equal(t0) {
			t.Errorf("%s -> %s: %+v", c.from, c.to, op)
		}
		if c.to.Terminal() && op.CancelRequested {
			t.Errorf("%s: a terminal operation keeps no pending cancel", c.to)
		}
	}
}

func TestCancellable(t *testing.T) {
	for s, want := range map[State]bool{Queued: true, AwaitingSigner: true, Submitted: false, Committed: false, Cancelled: false} {
		if got := (&Operation{State: s}).Cancellable(); got != want {
			t.Errorf("%s cancellable=%v, want %v", s, got, want)
		}
	}
}

func TestErr(t *testing.T) {
	if err := (&Operation{State: Committed}).Err(); err != nil {
		t.Fatalf("committed: %v", err)
	}
	if err := (&Operation{State: Submitted}).Err(); !errors.Is(err, ErrNotFinished) {
		t.Fatalf("submitted: %v", err)
	}
	cause := apierror.New(422, "AGREEMENT_WRONG_ESCROW_AGENT", "wrong agent")
	err := (&Operation{State: Rejected, Error: cause}).Err()
	var ae *apierror.Error
	if !errors.As(err, &ae) || ae.Code != "AGREEMENT_WRONG_ESCROW_AGENT" {
		t.Fatalf("rejected: %v", err)
	}
	var f *Failed
	if !errors.As((&Operation{State: TimedOut}).Err(), &f) || f.State != TimedOut || f.Unwrap() != nil {
		t.Fatalf("timed out without cause: %v", f)
	}
	if !strings.Contains(f.Error(), "timed_out") {
		t.Fatalf("message %q", f.Error())
	}
}

func TestIDsAndCommandIDs(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		id, err := NewID()
		if err != nil {
			t.Fatal(err)
		}
		if !ValidID(id) || seen[id] {
			t.Fatalf("id %q valid=%v repeated=%v", id, ValidID(id), seen[id])
		}
		seen[id] = true
	}
	for _, bad := range []string{"", "op_", "op_ABCDEFGHIJKLMNOPQRSTUVWXYZ", "xx_abcdefghijklmnopqrstuvwxyz", "op_abcdefghijklmnopqrstuvwxy1"} {
		if ValidID(bad) {
			t.Errorf("ValidID(%q)", bad)
		}
	}
	id := "op_abcdefghijklmnopqrstuvwxyz"
	if got := CommandID(id, 2); got != id+"-s2" || got == CommandID(id, 1) {
		t.Fatalf("command id %q: must be stable per step and differ between steps", got)
	}
	// Canton's command id: at most 255 of [A-Za-z0-9#:_ -]
	if c := CommandID(id, 12); len(c) > 255 || strings.Trim(c, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#:-_ ") != "" {
		t.Fatalf("command id %q isn't a Canton command id", c)
	}
	if _, err := push.ParseTopic(string(Topic(id))); err != nil {
		t.Fatalf("topic: %v", err)
	}
}

func TestWireGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/operation.json")
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"accepted", "committed", "rejected"} {
		var op Operation
		if err := json.Unmarshal(f[name], &op); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !op.State.Valid() || !ValidID(op.ID) {
			t.Fatalf("%s: %+v", name, op)
		}
		if op.Links != LinksFor("/api/v1", op.ID) {
			t.Errorf("%s links %+v, want LinksFor", name, op.Links)
		}
		back, _ := json.Marshal(&op)
		var a, b any
		_ = json.Unmarshal(f[name], &a)
		_ = json.Unmarshal(back, &b)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s doesn't round-trip:\n got %s\nwant %s", name, back, f[name])
		}
	}
	// Owner and Institution never reach the wire.
	b, _ := json.Marshal(&Operation{Owner: "ref:abc", Institution: "bank"})
	if strings.Contains(string(b), "ref:abc") || strings.Contains(string(b), "bank") {
		t.Fatalf("server-side fields on the wire: %s", b)
	}
}

func TestMemoryStore(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore(func() time.Time { return t0 })
	op := &Operation{ID: "op_abcdefghijklmnopqrstuvwxyz", Kind: "agreement.introduce", Steps: 2, Owner: "ref:a"}
	stored, created, err := s.Create(ctx, op, "key-1")
	if err != nil || !created || stored.State != Queued || stored.Seq != 1 {
		t.Fatalf("create: %+v %v %v", stored, created, err)
	}
	again, created, err := s.Create(ctx, &Operation{ID: "op_bbbbbbbbbbbbbbbbbbbbbbbbbb", Kind: "agreement.introduce", Owner: "ref:a"}, "key-1")
	if err != nil || created || again.ID != op.ID {
		t.Fatalf("same key: %+v %v %v", again, created, err)
	}
	if _, _, err := s.Create(ctx, &Operation{ID: "op_cccccccccccccccccccccccccc", Kind: "agreement.introduce", Owner: "ref:b"}, "key-1"); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("same key, other owner: %v", err)
	}
	if _, err := s.Get(ctx, "op_nonexistentnonexistentnon"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}

	// a refused change leaves it alone
	if _, err := s.Update(ctx, op.ID, func(o *Operation) error { return Transition(o, Committed, t0) }); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("queued -> committed: %v", err)
	}
	got, _ := s.Get(ctx, op.ID)
	if got.State != Queued || got.Seq != 1 {
		t.Fatalf("after a refused change: %+v", got)
	}
	// a change without a transition still bumps Seq (it is an event)
	got, _ = s.Update(ctx, op.ID, func(o *Operation) error { o.CancelRequested = true; return nil })
	if got.Seq != 2 || !got.CancelRequested {
		t.Fatalf("cancel requested: %+v", got)
	}
	got, _ = s.Update(ctx, op.ID, func(o *Operation) error { return Transition(o, Cancelled, t0) })
	if got.Seq != 3 || got.CancelRequested {
		t.Fatalf("cancelled: %+v", got)
	}
	if res, _ := s.Resumable(ctx); len(res) != 0 {
		t.Fatalf("resumable after cancel: %+v", res)
	}
	// every change was an event, the last one final
	evs, _ := s.Replay(ctx, Topic(op.ID), 0)
	if len(evs) != 3 || evs[2].Seq != 3 || !IsFinal(evs[2]) || IsFinal(evs[0]) {
		t.Fatalf("events: %+v", evs)
	}
	if IsFinal(push.Event{Type: "other", Data: []byte(`{"state":"COMMITTED"}`)}) {
		t.Fatal("a non-operation event isn't final")
	}
	// the store returns copies
	got.Result = json.RawMessage(`{"x":1}`)
	if again, _ := s.Get(ctx, op.ID); again.Result != nil {
		t.Fatal("caller's change leaked into the store")
	}
}

func TestWait(t *testing.T) {
	var reads atomic.Int32
	get := func(context.Context) (*Operation, error) {
		if reads.Add(1) < 3 {
			return &Operation{ID: "op_x", State: Submitted}, nil
		}
		return &Operation{ID: "op_x", State: Committed}, nil
	}
	op, err := Wait(context.Background(), get, WaitOptions{Initial: time.Millisecond, Max: 2 * time.Millisecond})
	if err != nil || op.State != Committed || reads.Load() != 3 {
		t.Fatalf("wait: %+v %v reads=%d", op, err, reads.Load())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	op, err = Wait(ctx, func(context.Context) (*Operation, error) { return &Operation{ID: "op_x", State: Submitted}, nil }, WaitOptions{Initial: time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) || op.State != Submitted {
		t.Fatalf("deadline: %+v %v", op, err)
	}

	boom := errors.New("boom")
	if _, err := Wait(context.Background(), func(context.Context) (*Operation, error) { return nil, boom }, WaitOptions{}); !errors.Is(err, boom) {
		t.Fatalf("read error: %v", err)
	}
}

func TestCancel(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore(func() time.Time { return t0 })
	mk := func(id string, to ...State) {
		if _, _, err := s.Create(ctx, &Operation{ID: id, Kind: "k", Steps: 2}, ""); err != nil {
			t.Fatal(err)
		}
		for _, st := range to {
			if _, err := s.Update(ctx, id, func(o *Operation) error { return Transition(o, st, t0) }); err != nil {
				t.Fatal(err)
			}
		}
	}
	const queued, waiting, submitted, committed = "op_aaaaaaaaaaaaaaaaaaaaaaaaaa", "op_bbbbbbbbbbbbbbbbbbbbbbbbbb", "op_cccccccccccccccccccccccccc", "op_dddddddddddddddddddddddddd"
	mk(queued)
	mk(waiting, AwaitingSigner)
	mk(submitted, Submitted)
	mk(committed, Submitted, Committed)

	// queued: cancelled at once
	op, err := Cancel(ctx, s, queued, t0)
	if err != nil || op.State != Cancelled {
		t.Fatalf("queued: %+v %v", op, err)
	}
	// waiting for a signer: a request the worker acts on; asking twice changes nothing
	op, err = Cancel(ctx, s, waiting, t0)
	if err != nil || op.State != AwaitingSigner || !op.CancelRequested {
		t.Fatalf("awaiting signer: %+v %v", op, err)
	}
	again, err := Cancel(ctx, s, waiting, t0)
	if err != nil || again.Seq != op.Seq {
		t.Fatalf("second cancel: %+v %v", again, err)
	}
	// too late: with the ledger, finished, or already cancelled
	for id, st := range map[string]State{submitted: Submitted, committed: Committed, queued: Cancelled} {
		before, _ := s.Get(ctx, id)
		_, err := Cancel(ctx, s, id, t0)
		var nc *NotCancellable
		if !errors.Is(err, ErrNotCancellable) || !errors.As(err, &nc) || nc.State != st || nc.ID != id {
			t.Fatalf("%s: %v", st, err)
		}
		ae := nc.APIError()
		if ae.Status != 409 || ae.Code != CodeNotCancellable {
			t.Fatalf("%s: %+v", st, ae)
		}
		if after, _ := s.Get(ctx, id); after.Seq != before.Seq {
			t.Fatalf("%s: a refused cancel changed it", st)
		}
	}
	if _, err := Cancel(ctx, s, "op_nonexistentnonexistentnon", t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestNotCancellableGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/operation.json")
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]json.RawMessage
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal((&NotCancellable{ID: "op_abcdefghijklmnopqrstuvwxyz", State: Submitted}).APIError())
	var a, b any
	_ = json.Unmarshal(f["notCancellable"], &a)
	_ = json.Unmarshal(got, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("409 body:\n got %s\nwant %s", got, f["notCancellable"])
	}
}
