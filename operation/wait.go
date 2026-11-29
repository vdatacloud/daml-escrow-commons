package operation

import (
	"context"
	"fmt"
	"time"
)

// Getter reads an operation's current state, e.g. GET /operations/{id} with
// the caller's own client and token.
type Getter func(ctx context.Context) (*Operation, error)

// WaitOptions tunes Wait's polling.
type WaitOptions struct {
	// Initial is the first interval (default 250ms); it doubles up to Max
	// (default 5s).
	Initial, Max time.Duration
}

// Wait polls get until the operation is terminal or ctx ends, backing off
// between reads. It returns the terminal operation; op.Err() tells whether
// it committed. A machine client (the CMS) uses it; a browser follows the
// push channel instead.
func Wait(ctx context.Context, get Getter, opts WaitOptions) (*Operation, error) {
	if opts.Initial <= 0 {
		opts.Initial = 250 * time.Millisecond
	}
	if opts.Max <= 0 {
		opts.Max = 5 * time.Second
	}
	interval := opts.Initial
	for {
		op, err := get(ctx)
		if err != nil {
			return nil, fmt.Errorf("operation: reading it while waiting: %w", err)
		}
		if op.State.Terminal() {
			return op, nil
		}
		t := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			t.Stop()
			return op, fmt.Errorf("operation: waiting for %s: %w", op.ID, ctx.Err())
		case <-t.C:
		}
		if interval *= 2; interval > opts.Max {
			interval = opts.Max
		}
	}
}
