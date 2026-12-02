package transactionbridge

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"qatar-maintenance/backend/internal/authorizationcontract"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
)

type identityFunc func(context.Context) (marketplace.Actor, error)

func (f identityFunc) ResolveIdentity(ctx context.Context) (marketplace.Actor, error) { return f(ctx) }

type memberFunc func(context.Context, string, string) (bool, error)

func (f memberFunc) ActiveMember(ctx context.Context, who, company string) (bool, error) {
	return f(ctx, who, company)
}

func customerBridge(t *testing.T, identity identityFunc) (*Bridge, *persistencecontract.Simulator) {
	t.Helper()
	sim, err := persistencecontract.NewSimulator([]persistencecontract.Snapshot{{
		RequestID: "request-one", CustomerID: "customer-one",
		Status: persistencecontract.Requested, Version: 1,
	}})
	if err != nil {
		t.Fatal(err)
	}
	guard, err := authorizationcontract.NewGuard(identity, memberFunc(func(context.Context, string, string) (bool, error) { return false, nil }))
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(guard, sim)
	if err != nil {
		t.Fatal(err)
	}
	return b, sim
}

func cancelIntent(key string) Intent {
	return Intent{RequestID: "request-one", Action: persistencecontract.Cancel, ExpectedVersion: 1, IdempotencyKey: key}
}

func TestConfigurationAndInvalidIntent(t *testing.T) {
	if _, err := New(nil, nil); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("nil deps: %v", err)
	}
	var b *Bridge
	if _, err := b.Execute(context.Background(), cancelIntent("a")); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("nil bridge: %v", err)
	}
	good := identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, nil
	})
	bridge, sim := customerBridge(t, good)
	if _, err := bridge.Execute(nil, cancelIntent("a")); !errors.Is(err, persistencecontract.ErrInvalid) {
		t.Fatalf("nil ctx %v", err)
	}
	intent := cancelIntent("a")
	intent.Action = "unknown"
	if _, err := bridge.Execute(context.Background(), intent); !errors.Is(err, persistencecontract.ErrInvalid) {
		t.Fatalf("unknown action %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := bridge.Execute(ctx, cancelIntent("a")); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled %v", err)
	}
	if len(sim.Events()) != 0 {
		t.Fatal("invalid request mutated state")
	}
}

func TestCustomerCancelAtomicAndIdempotent(t *testing.T) {
	bridge, sim := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, nil
	}))
	first, err := bridge.Execute(context.Background(), cancelIntent("key-1"))
	if err != nil || first.Record.Status != persistencecontract.Cancelled || first.Record.Version != 2 {
		t.Fatalf("first result %+v %v", first, err)
	}
	replay, err := bridge.Execute(context.Background(), cancelIntent("key-1"))
	if err != nil || !replay.Replayed || replay.Record != first.Record {
		t.Fatalf("replay %+v %v", replay, err)
	}
	if len(sim.Events()) != 1 {
		t.Fatal("duplicate audit event")
	}
	if _, err := bridge.Execute(context.Background(), cancelIntent("different-key")); !errors.Is(err, persistencecontract.ErrConflict) {
		t.Fatalf("duplicate transition %v", err)
	}
	changed := cancelIntent("key-1")
	changed.ExpectedVersion = 2
	if _, err := bridge.Execute(context.Background(), changed); !errors.Is(err, persistencecontract.ErrConflict) {
		t.Fatalf("altered retry %v", err)
	}
}

func TestCrossCustomerAndLostSessionFailClosed(t *testing.T) {
	bridge, sim := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{ID: "other-customer", Role: marketplace.Customer}, nil
	}))
	if _, err := bridge.Execute(context.Background(), cancelIntent("a")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("cross owner %v", err)
	}
	if len(sim.Events()) != 0 {
		t.Fatal("cross-owner wrote")
	}
	denied, sim2 := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{}, errors.New("session revoked")
	}))
	if _, err := denied.Execute(context.Background(), cancelIntent("a")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("revocation %v", err)
	}
	if len(sim2.Events()) != 0 {
		t.Fatal("revoked wrote")
	}
}

func TestRevokedOrRoleChangedBetweenChecks(t *testing.T) {
	var calls atomic.Int64
	bridge, sim := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		if calls.Add(1) >= 2 {
			return marketplace.Actor{}, errors.New("revoked")
		}
		return marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, nil
	}))
	if _, err := bridge.Execute(context.Background(), cancelIntent("a")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("mid-operation revocation: %v", err)
	}
	if len(sim.Events()) != 0 {
		t.Fatal("revocation wrote")
	}
	var switched atomic.Int64
	changed, sim2 := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		if switched.Add(1) == 1 {
			return marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, nil
		}
		return marketplace.Actor{ID: "customer-one", Role: marketplace.Worker}, nil
	}))
	if _, err := changed.Execute(context.Background(), cancelIntent("b")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("mid-operation role change: %v", err)
	}
	if len(sim2.Events()) != 0 {
		t.Fatal("role change wrote")
	}
}

func TestQuoteAlwaysDeniedDespiteTestSimulatorCapability(t *testing.T) {
	bridge, sim := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{ID: "worker-one", Role: marketplace.Worker}, nil
	}))
	intent := Intent{RequestID: "request-one", Action: persistencecontract.Quote, ExpectedVersion: 1, IdempotencyKey: "quote", AmountMinor: 1500}
	if _, err := bridge.Execute(context.Background(), intent); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("quote improperly enabled: %v", err)
	}
	if len(sim.Events()) != 0 {
		t.Fatal("quote changed state")
	}
}

func TestConcurrentDistinctKeysOneCommit(t *testing.T) {
	bridge, sim := customerBridge(t, identityFunc(func(context.Context) (marketplace.Actor, error) {
		return marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, nil
	}))
	const n = 32
	var wg sync.WaitGroup
	var success, conflicts atomic.Int64
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := cancelIntent(string(rune('A' + i)))
			_, err := bridge.Execute(context.Background(), c)
			if err == nil {
				success.Add(1)
			} else if errors.Is(err, persistencecontract.ErrConflict) {
				conflicts.Add(1)
			} else {
				t.Errorf("unexpected: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if success.Load() != 1 || conflicts.Load() != n-1 || len(sim.Events()) != 1 {
		t.Fatalf("success %d conflict %d events %d", success.Load(), conflicts.Load(), len(sim.Events()))
	}
}

// A simulator can reach Assigned only through a test-only quotation fixture.
// Production quotation remains denied by DEV-014 and by this bridge.
type fixtureAuthorizer struct{}

func (fixtureAuthorizer) Authorize(_ context.Context, c persistencecontract.Command, v persistencecontract.Snapshot) error {
	switch c.Action {
	case persistencecontract.Quote:
		if c.ActorID == "company-one" {
			return nil
		}
	case persistencecontract.Accept:
		if c.ActorID == v.CustomerID {
			return nil
		}
	case persistencecontract.Assign:
		if c.ActorID == "admin-one" {
			return nil
		}
	}
	return persistencecontract.ErrDenied
}
func assignedFixture(t *testing.T) *persistencecontract.Simulator {
	t.Helper()
	sim, err := persistencecontract.NewSimulator([]persistencecontract.Snapshot{{RequestID: "request-one", CustomerID: "customer-one", Status: persistencecontract.Requested, Version: 1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []persistencecontract.Command{
		{RequestID: "request-one", ActorID: "company-one", Action: persistencecontract.Quote, ExpectedVersion: 1, IdempotencyKey: "fixture-q", AmountMinor: 1500},
		{RequestID: "request-one", ActorID: "customer-one", Action: persistencecontract.Accept, ExpectedVersion: 2, IdempotencyKey: "fixture-a"},
		{RequestID: "request-one", ActorID: "admin-one", Action: persistencecontract.Assign, ExpectedVersion: 3, IdempotencyKey: "fixture-assign"},
	} {
		if _, err := sim.Execute(context.Background(), c, fixtureAuthorizer{}); err != nil {
			t.Fatal(err)
		}
	}
	return sim
}

func TestCompanyMembershipMustStayActiveAtTransaction(t *testing.T) {
	sim := assignedFixture(t)
	var checks atomic.Int64
	guard, err := authorizationcontract.NewGuard(
		identityFunc(func(context.Context) (marketplace.Actor, error) {
			return marketplace.Actor{ID: "staff-one", Role: marketplace.Company}, nil
		}),
		memberFunc(func(_ context.Context, member, company string) (bool, error) {
			if member != "staff-one" || company != "company-one" {
				t.Errorf("wrong member %q %q", member, company)
			}
			return checks.Add(1) == 1, nil // removed between preflight and locked authorization
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	bridge, err := New(guard, sim)
	if err != nil {
		t.Fatal(err)
	}
	intent := Intent{RequestID: "request-one", Action: persistencecontract.Start, ExpectedVersion: 4, IdempotencyKey: "start"}
	if _, err := bridge.Execute(context.Background(), intent); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("company revocation: %v", err)
	}
	v, _ := sim.Snapshot("request-one")
	if v.Status != persistencecontract.Assigned || len(sim.Events()) != 3 {
		t.Fatal("revoked company changed state")
	}
}

func TestActiveCompanyMemberMapsToCompanyProvider(t *testing.T) {
	sim := assignedFixture(t)
	guard, err := authorizationcontract.NewGuard(
		identityFunc(func(context.Context) (marketplace.Actor, error) {
			return marketplace.Actor{ID: "staff-one", Role: marketplace.Company}, nil
		}),
		memberFunc(func(_ context.Context, member, company string) (bool, error) {
			return member == "staff-one" && company == "company-one", nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	bridge, err := New(guard, sim)
	if err != nil {
		t.Fatal(err)
	}
	out, err := bridge.Execute(context.Background(), Intent{RequestID: "request-one", Action: persistencecontract.Start, ExpectedVersion: 4, IdempotencyKey: "start"})
	if err != nil || out.Record.Status != persistencecontract.InProgress {
		t.Fatalf("company action %+v %v", out, err)
	}
	events := sim.Events()
	if len(events) != 4 || events[3].ActorID != "company-one" {
		t.Fatalf("provider identity mismatch: %+v", events)
	}
}
