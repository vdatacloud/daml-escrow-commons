// Package operation is the platform's pattern for a write that takes longer
// than a request should wait (daml-escrow PLAN.md 112.0.8): a ledger commit
// whose time isn't reliable, a step waiting on an institution's signer. The
// service answers 202 Accepted with an Operation; the client follows it by
// polling GET /operations/{id} (Wait) or through the push channel (topic
// "operation:{id}", package push), and may ask to cancel it.
//
// An operation is a record, not a goroutine: the service keeps it in its own
// store (Store), runs its steps in a worker, and after a restart resumes a
// submitted step with the same ledger command id (CommandID), so a retry is
// deduplicated by the ledger instead of done twice.
//
// The wire form (Operation's JSON) is mirrored by @vdatacloud/cx-commons
// sdk/operations.ts; testdata/operation.json is the shared example.
// Operations carry ids, states and results, never request bodies or
// personal data.
package operation

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/vdatacloud/daml-escrow-commons/apierror"
	"github.com/vdatacloud/daml-escrow-commons/push"
)

// State is where an operation is.
type State string

const (
	// Queued: accepted, its next step not yet submitted.
	Queued State = "QUEUED"
	// AwaitingSigner: a step waits for an institution's signer to act.
	AwaitingSigner State = "AWAITING_SIGNER"
	// Submitted: a step is with the ledger.
	Submitted State = "SUBMITTED"
	// Committed: every step committed; Result holds the outcome.
	Committed State = "COMMITTED"
	// Rejected: a step was refused; Error says why.
	Rejected State = "REJECTED"
	// TimedOut: a step didn't commit before its deadline (the ledger
	// rejects it past its max record time, so it will not commit later).
	TimedOut State = "TIMED_OUT"
	// Cancelled: stopped on request before its remaining steps ran.
	Cancelled State = "CANCELLED"
)

// Terminal reports whether s is a final state.
func (s State) Terminal() bool {
	switch s {
	case Committed, Rejected, TimedOut, Cancelled:
		return true
	}
	return false
}

// Valid reports whether s is a known state.
func (s State) Valid() bool {
	switch s {
	case Queued, AwaitingSigner, Submitted, Committed, Rejected, TimedOut, Cancelled:
		return true
	}
	return false
}

var transitions = map[State][]State{
	Queued:         {AwaitingSigner, Submitted, Rejected, Cancelled},
	AwaitingSigner: {Submitted, Rejected, TimedOut, Cancelled},
	// Submitted -> Submitted is the next step; -> Queued waits between steps;
	// -> Cancelled only between steps (the worker checks CancelRequested
	// before submitting the next one).
	Submitted: {Submitted, Queued, AwaitingSigner, Committed, Rejected, TimedOut, Cancelled},
}

// CanTransition reports whether an operation may move from one state to another.
func CanTransition(from, to State) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Operation is one long-running write as the API shows it.
type Operation struct {
	ID    string `json:"operationId"`
	Kind  string `json:"kind"` // what it does, e.g. "agreement.introduce"
	State State  `json:"state"`
	// Seq increases with every change; it is the push event id and the
	// store's version for compare-and-set.
	Seq uint64 `json:"seq"`
	// Step is the step running or last run (1-based) of Steps.
	Step  int `json:"step"`
	Steps int `json:"steps"`
	// Subject is the resource it acts on (an agreement or escrow id), when
	// known. Never a person.
	Subject string `json:"subject,omitempty"`
	// Result is the outcome once Committed (e.g. {"agreementId": ...}).
	Result json.RawMessage `json:"result,omitempty"`
	// Error is why it was Rejected or TimedOut.
	Error *apierror.Error `json:"error,omitempty"`
	// CancelRequested: a cancel was asked for and the worker hasn't acted yet.
	CancelRequested bool      `json:"cancelRequested,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	Links           Links     `json:"links"`

	// Owner and Institution decide who may read and cancel it (the starter,
	// and the institution's staff where it acts for one). They stay on the
	// server: an audit reference and an institution name, never on the wire.
	Owner       string `json:"-"`
	Institution string `json:"-"`
}

// Links are where a client follows an operation.
type Links struct {
	Self   string `json:"self"`
	Events string `json:"events"`
	Cancel string `json:"cancel,omitempty"`
}

// LinksFor is an operation's links under an API base path such as "/api/v1".
func LinksFor(base, id string) Links {
	base = strings.TrimSuffix(base, "/")
	self := base + "/operations/" + id
	return Links{Self: self, Events: base + "/events?topic=" + string(Topic(id)), Cancel: self + "/cancel"}
}

// Cancellable reports whether a cancel can still stop it: before its first
// submission, while waiting for a signer, or between steps. A step already
// with the ledger can't be pulled back; undoing a committed step is the
// business process's own act (e.g. withdrawing a version).
func (o *Operation) Cancellable() bool {
	switch o.State {
	case Queued, AwaitingSigner:
		return true
	}
	return false
}

// Err is nil for a committed operation and otherwise an error carrying its
// state and, where there is one, its apierror.
func (o *Operation) Err() error {
	switch {
	case o.State == Committed:
		return nil
	case !o.State.Terminal():
		return fmt.Errorf("%w: %s", ErrNotFinished, o.State)
	case o.Error != nil:
		return &Failed{State: o.State, Cause: o.Error}
	default:
		return &Failed{State: o.State}
	}
}

// ErrNotFinished is an operation not yet in a terminal state.
var ErrNotFinished = errors.New("operation: not finished")

// Failed is a terminal operation that didn't commit.
type Failed struct {
	State State
	Cause *apierror.Error
}

func (f *Failed) Error() string {
	if f.Cause != nil {
		return "operation " + strings.ToLower(string(f.State)) + ": " + f.Cause.Error()
	}
	return "operation " + strings.ToLower(string(f.State))
}

// Unwrap exposes the apierror, so errors.As finds it.
func (f *Failed) Unwrap() error {
	if f.Cause == nil {
		return nil
	}
	return f.Cause
}

// ErrInvalidTransition is a state change the machine doesn't allow.
var ErrInvalidTransition = errors.New("operation: invalid transition")

// Transition moves o to state to at now, bumping Seq. It refuses a move the
// machine doesn't allow and any move out of a terminal state.
func Transition(o *Operation, to State, now time.Time) error {
	if !CanTransition(o.State, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, o.State, to)
	}
	o.State = to
	o.Seq++
	o.UpdatedAt = now
	if to.Terminal() {
		o.CancelRequested = false
	}
	return nil
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewID is a new operation id: "op_" and 26 base32 characters (128 random
// bits), unguessable so an id alone grants nothing (reads are still checked
// against Owner and Institution).
func NewID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("operation: making an id: %w", err)
	}
	return "op_" + strings.ToLower(b32.EncodeToString(b[:])), nil
}

var idPattern = regexp.MustCompile(`^op_[a-z2-7]{26}$`)

// ValidID reports whether id is an operation id NewID could have made.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// CommandID is the ledger command id of step (1-based) of operation id. It
// is the same on every attempt, so a step resubmitted after a restart is
// deduplicated by the ledger rather than committed twice.
func CommandID(id string, step int) string {
	return fmt.Sprintf("%s-s%d", id, step)
}

// Topic is the push topic that carries operation id's changes.
func Topic(id string) push.Topic { return push.Topic("operation:" + id) }

// EventType is the push event type of an operation change.
const EventType = "operation"
