package operation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/vdatacloud/daml-escrow-commons/apierror"
)

// CodeNotCancellable is the apierror code for a cancel that came too late:
// 409, details {"operationId", "state"}.
const CodeNotCancellable = "OPERATION_NOT_CANCELLABLE"

// ErrNotCancellable matches a *NotCancellable with errors.Is.
var ErrNotCancellable = errors.New("operation: not cancellable")

// NotCancellable is a cancel refused because the operation is past the point
// where a cancel can keep its promise: a step already with the ledger, or
// finished.
type NotCancellable struct {
	ID    string
	State State
}

func (e *NotCancellable) Error() string {
	return fmt.Sprintf("operation %s can't be cancelled: %s", e.ID, e.State)
}

// Is makes errors.Is(err, ErrNotCancellable) true.
func (e *NotCancellable) Is(target error) bool { return target == ErrNotCancellable }

// APIError is the refusal as the API returns it.
func (e *NotCancellable) APIError() *apierror.Error {
	var msg, hint string
	switch e.State {
	case Submitted:
		msg = "the operation is already with the ledger and can't be pulled back"
		hint = "It will commit or be refused on its own; follow the operation for the outcome."
	case Committed:
		msg = "the operation has already committed"
		hint = "Undo it through the business action (for example, withdraw the version), not a cancel."
	case Cancelled:
		msg = "the operation was already cancelled"
	default:
		msg = "the operation has already finished"
	}
	ae := apierror.New(http.StatusConflict, CodeNotCancellable, msg).
		WithDetails(map[string]string{"operationId": e.ID, "state": string(e.State)})
	if hint != "" {
		ae = ae.WithHint(hint)
	}
	return ae
}

var errUnchanged = errors.New("operation: unchanged")

// Cancel asks to cancel operation id, atomically against the worker:
//   - QUEUED (not yet submitted, or between steps) becomes CANCELLED at once;
//     steps already committed stay committed (Step says how far it got);
//   - AWAITING_SIGNER gets CancelRequested: the worker withdraws the pending
//     act on the ledger and then moves it to CANCELLED, or, if the signer
//     acted first, lets it finish (the cancel then lapses);
//   - a second cancel while one is pending returns the operation unchanged;
//   - SUBMITTED or terminal is a *NotCancellable (409 OPERATION_NOT_CANCELLABLE).
//
// The worker keeps the promise by moving QUEUED to SUBMITTED only through
// Store.Update, so a cancel and a submission can't both win.
func Cancel(ctx context.Context, s Store, id string, now time.Time) (*Operation, error) {
	op, err := s.Update(ctx, id, func(o *Operation) error {
		switch {
		case o.State == Queued:
			return Transition(o, Cancelled, now)
		case o.State == AwaitingSigner && o.CancelRequested:
			return errUnchanged
		case o.State == AwaitingSigner:
			o.CancelRequested = true
			return nil
		default:
			return &NotCancellable{ID: o.ID, State: o.State}
		}
	})
	if errors.Is(err, errUnchanged) {
		return s.Get(ctx, id)
	}
	return op, err
}
