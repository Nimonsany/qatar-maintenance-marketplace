package dev020regression

import (
	"context"
	"errors"
	"qatar-maintenance/backend/internal/persistencecontract"
	"sync"
	"sync/atomic"
	"testing"
)

func TestT03ReplayPayloadCollisionAndRevokedReplay(t *testing.T) {
	sim, id, _, bridge := requestFixture(t)
	a, err := bridge.Execute(context.Background(), cancel("stable-key"))
	if err != nil || a.Replayed {
		t.Fatalf("first=%+v %v", a, err)
	}
	b, err := bridge.Execute(context.Background(), cancel("stable-key"))
	if err != nil || !b.Replayed || b.Record != a.Record {
		t.Fatalf("replay=%+v %v", b, err)
	}
	changed := cancel("stable-key")
	changed.ExpectedVersion = 2
	if _, err = bridge.Execute(context.Background(), changed); !errors.Is(err, persistencecontract.ErrConflict) {
		t.Fatalf("changed payload: %v", err)
	}
	if _, err = bridge.Execute(context.Background(), cancel("new-key")); !errors.Is(err, persistencecontract.ErrConflict) {
		t.Fatalf("new key transition: %v", err)
	}
	id.change(id.actor, true)
	if _, err = bridge.Execute(context.Background(), cancel("stable-key")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("revoked replay: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Cancelled, 2, 1)
}
func TestT03ConcurrentSameKeySingleEvent(t *testing.T) {
	sim, _, _, bridge := requestFixture(t)
	const n = 48
	var wg sync.WaitGroup
	var newCommits, replays atomic.Int64
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := bridge.Execute(context.Background(), cancel("same-key"))
			if err != nil {
				t.Errorf("retry error: %v", err)
				return
			}
			if out.Replayed {
				replays.Add(1)
			} else {
				newCommits.Add(1)
			}
		}()
	}
	wg.Wait()
	if newCommits.Load() != 1 || replays.Load() != n-1 {
		t.Fatalf("commits=%d replay=%d", newCommits.Load(), replays.Load())
	}
	assertSnapshot(t, sim, persistencecontract.Cancelled, 2, 1)
}
