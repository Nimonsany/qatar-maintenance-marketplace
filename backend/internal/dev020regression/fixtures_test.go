// Package dev020regression is an isolated, test-only cross-package regression
// suite. Nothing here is wired to HTTP, a production verifier, or a database.
package dev020regression

import (
	"context"
	"errors"
	"sync"
	"testing"

	"qatar-maintenance/backend/internal/authorizationcontract"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
	"qatar-maintenance/backend/internal/transactionbridge"
)

type identityState struct {
	mu            sync.Mutex
	actor         marketplace.Actor
	revoked       bool
	calls         int
	failFrom      int
	alternateFrom int
	alternate     marketplace.Actor
}

func (s *identityState) ResolveIdentity(_ context.Context) (marketplace.Actor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.revoked || (s.failFrom > 0 && s.calls >= s.failFrom) {
		return marketplace.Actor{}, errors.New("PRIVATE_SESSION_SECRET")
	}
	if s.alternateFrom > 0 && s.calls >= s.alternateFrom {
		return s.alternate, nil
	}
	return s.actor, nil
}
func (s *identityState) change(actor marketplace.Actor, revoked bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.actor = actor
	s.revoked = revoked
}

type membershipState struct {
	mu              sync.Mutex
	active          bool
	fail            bool
	calls           int
	failFrom        int
	member, company string
}

func (s *membershipState) ActiveMember(_ context.Context, member, company string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.fail {
		return false, errors.New("PRIVATE_MEMBERSHIP_DB_DETAIL")
	}
	return s.active && !(s.failFrom > 0 && s.calls >= s.failFrom) && s.member == member && s.company == company, nil
}
func (s *membershipState) set(active, fail bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active = active
	s.fail = fail
}

func requestFixture(t *testing.T) (*persistencecontract.Simulator, *identityState, *membershipState, *transactionbridge.Bridge) {
	t.Helper()
	sim, err := persistencecontract.NewSimulator([]persistencecontract.Snapshot{{RequestID: "req-one", CustomerID: "customer-one", Status: persistencecontract.Requested, Version: 1}})
	if err != nil {
		t.Fatal(err)
	}
	id := &identityState{actor: marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}}
	members := &membershipState{member: "staff-one", company: "company-one", active: true}
	return sim, id, members, makeBridge(t, sim, id, members)
}
func makeBridge(t *testing.T, sim *persistencecontract.Simulator, id *identityState, members *membershipState) *transactionbridge.Bridge {
	t.Helper()
	g, err := authorizationcontract.NewGuard(id, members)
	if err != nil {
		t.Fatal(err)
	}
	b, err := transactionbridge.New(g, sim)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func cancel(key string) transactionbridge.Intent {
	return transactionbridge.Intent{RequestID: "req-one", Action: persistencecontract.Cancel, ExpectedVersion: 1, IdempotencyKey: key}
}
func assertSnapshot(t *testing.T, sim *persistencecontract.Simulator, status persistencecontract.Status, version uint64, eventCount int) {
	t.Helper()
	snap, err := sim.Snapshot("req-one")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Status != status || snap.Version != version || len(sim.Events()) != eventCount {
		t.Fatalf("unexpected state=%+v events=%+v", snap, sim.Events())
	}
}

// fixtureAuthorizer is test-only. It cannot be obtained through the DEV-014
// Guard, which intentionally denies all real quotation attempts.
type fixtureAuthorizer struct{}

func (fixtureAuthorizer) Authorize(_ context.Context, c persistencecontract.Command, s persistencecontract.Snapshot) error {
	switch c.Action {
	case persistencecontract.Quote:
		if c.ActorID == "company-one" {
			return nil
		}
	case persistencecontract.Accept:
		if c.ActorID == s.CustomerID {
			return nil
		}
	case persistencecontract.Assign:
		if c.ActorID == "admin-one" {
			return nil
		}
	}
	return persistencecontract.ErrDenied
}
func assignedFixture(t *testing.T) (*persistencecontract.Simulator, *identityState, *membershipState, *transactionbridge.Bridge) {
	t.Helper()
	sim, id, members, _ := requestFixture(t)
	commands := []persistencecontract.Command{
		{RequestID: "req-one", ActorID: "company-one", Action: persistencecontract.Quote, ExpectedVersion: 1, IdempotencyKey: "fixture-quote", AmountMinor: 1500},
		{RequestID: "req-one", ActorID: "customer-one", Action: persistencecontract.Accept, ExpectedVersion: 2, IdempotencyKey: "fixture-accept"},
		{RequestID: "req-one", ActorID: "admin-one", Action: persistencecontract.Assign, ExpectedVersion: 3, IdempotencyKey: "fixture-assign"},
	}
	for _, c := range commands {
		if _, err := sim.Execute(context.Background(), c, fixtureAuthorizer{}); err != nil {
			t.Fatal(err)
		}
	}
	id.change(marketplace.Actor{ID: "staff-one", Role: marketplace.Company}, false)
	return sim, id, members, makeBridge(t, sim, id, members)
}
func start(key string) transactionbridge.Intent {
	return transactionbridge.Intent{RequestID: "req-one", Action: persistencecontract.Start, ExpectedVersion: 4, IdempotencyKey: key}
}
