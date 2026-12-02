package dev020regression

import (
	"context"
	"errors"
	"fmt"
	"qatar-maintenance/backend/internal/persistencecontract"
	"sync"
	"sync/atomic"
	"testing"
)

func TestT04DistinctKeysSingleCommitNoPartialEvents(t *testing.T) {
	sim, _, _, bridge := requestFixture(t)
	const n = 64
	var successes, conflicts atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := bridge.Execute(context.Background(), cancel(fmt.Sprintf("unique-%03d", i)))
			switch {
			case err == nil:
				successes.Add(1)
			case errors.Is(err, persistencecontract.ErrConflict):
				conflicts.Add(1)
			default:
				t.Errorf("unexpected: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if successes.Load() != 1 || conflicts.Load() != n-1 {
		t.Fatalf("successes=%d conflicts=%d", successes.Load(), conflicts.Load())
	}
	assertSnapshot(t, sim, persistencecontract.Cancelled, 2, 1)
}
func TestT04CancelledContextAndStaleVersionAtomicity(t *testing.T) {
	sim, _, _, bridge := requestFixture(t)
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := bridge.Execute(ctx, cancel("cancelled-context")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	stale := cancel("stale-version")
	stale.ExpectedVersion = 3
	if _, err := bridge.Execute(context.Background(), stale); !errors.Is(err, persistencecontract.ErrConflict) {
		t.Fatalf("stale version: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
}
