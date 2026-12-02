package dev020regression

import (
	"context"
	"errors"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
	"sync"
	"testing"
)

func TestT02SessionAndRoleChangeBetweenChecks(t *testing.T) {
	for _, mode := range []string{"session-revoked", "role-switched"} {
		t.Run(mode, func(t *testing.T) {
			sim, id, _, bridge := requestFixture(t)
			id.mu.Lock()
			if mode == "session-revoked" {
				id.failFrom = 2
			} else {
				id.alternateFrom = 2
				id.alternate = marketplace.Actor{ID: "customer-one", Role: marketplace.Worker}
			}
			id.mu.Unlock()
			_, err := bridge.Execute(context.Background(), cancel("one"))
			if !errors.Is(err, persistencecontract.ErrDenied) {
				t.Fatalf("second check not enforced: %v", err)
			}
			assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
		})
	}
}
func TestT02MembershipChangeBetweenChecks(t *testing.T) {
	sim, _, members, bridge := assignedFixture(t)
	members.mu.Lock()
	members.failFrom = 2
	members.mu.Unlock()
	_, err := bridge.Execute(context.Background(), start("start"))
	if !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("second membership check: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Assigned, 4, 3)
}
func TestT02ConcurrentReadsAfterRevocationFailClosed(t *testing.T) {
	sim, id, _, bridge := requestFixture(t)
	id.change(marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, true)
	const n = 64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := bridge.Execute(context.Background(), cancel("revoked"))
			if !errors.Is(err, persistencecontract.ErrDenied) {
				t.Errorf("revoked request: %v", err)
			}
		}()
	}
	wg.Wait()
	assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
}
