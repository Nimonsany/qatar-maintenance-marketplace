package authorizationcontract

import (
	"context"
	"errors"
	"sync"
	"testing"

	"qatar-maintenance/backend/internal/authboundary"
	"qatar-maintenance/backend/internal/marketplace"
)

type trustedIdentity struct {
	mu      sync.RWMutex
	actor   marketplace.Actor
	revoked bool
}

func (x *trustedIdentity) ResolveIdentity(ctx context.Context) (marketplace.Actor, error) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	if x.revoked {
		return marketplace.Actor{}, errors.New("private verifier detail")
	}
	return x.actor, nil
}
func (x *trustedIdentity) set(actor marketplace.Actor, revoked bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.actor = actor
	x.revoked = revoked
}

type trustedMembers struct {
	mu              sync.RWMutex
	active          bool
	err             error
	member, company string
}

func (x *trustedMembers) ActiveMember(_ context.Context, member, company string) (bool, error) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.active && member == x.member && company == x.company, x.err
}
func (x *trustedMembers) set(active bool, err error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.active = active
	x.err = err
}
func base(t *testing.T, actor marketplace.Actor) (*Guard, *trustedIdentity, *trustedMembers) {
	t.Helper()
	id := &trustedIdentity{actor: actor}
	m := &trustedMembers{active: true, member: "staff-1", company: "company-1"}
	g, err := NewGuard(id, m)
	if err != nil {
		t.Fatal(err)
	}
	return g, id, m
}
func TestRejectsMisconfigurationAndUnauthenticated(t *testing.T) {
	if _, err := NewGuard(nil, &trustedMembers{}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	if _, err := NewGuard(&trustedIdentity{}, nil); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	var nilGuard *Guard
	if _, err := nilGuard.Authorize(context.Background(), authboundary.CreateRequest, Resource{}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
	g, id, _ := base(t, marketplace.Actor{ID: "customer-1", Role: marketplace.Customer})
	id.set(marketplace.Actor{ID: "customer-1", Role: marketplace.Customer}, true)
	if _, err := g.Authorize(context.Background(), authboundary.CreateRequest, Resource{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	id.set(marketplace.Actor{ID: "customer-1", Role: marketplace.Customer}, false)
	if _, err := g.Authorize(nil, authboundary.CreateRequest, Resource{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	id.set(marketplace.Actor{ID: " bad ", Role: marketplace.Admin}, false)
	if _, err := g.Authorize(context.Background(), authboundary.AssignWorker, Resource{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
}
func TestOwnershipAndRoleMatrix(t *testing.T) {
	r := Resource{RequestID: "request-1", CustomerID: "customer-1", ProviderID: "worker-1"}
	tests := []struct {
		role    marketplace.Role
		id      string
		action  authboundary.Action
		allowed bool
	}{
		{marketplace.Customer, "customer-1", authboundary.ViewRequest, true},
		{marketplace.Customer, "customer-2", authboundary.ViewRequest, false},
		{marketplace.Customer, "customer-2", authboundary.CancelRequest, false},
		{marketplace.Customer, "customer-1", authboundary.AcceptQuote, true},
		{marketplace.Worker, "worker-1", authboundary.ViewRequest, true},
		{marketplace.Worker, "worker-2", authboundary.ViewRequest, false},
		{marketplace.Worker, "worker-1", authboundary.StartWork, true},
		{marketplace.Worker, "worker-2", authboundary.CompleteWork, false},
		{marketplace.Worker, "worker-1", authboundary.AssignWorker, false},
		{marketplace.Admin, "admin-1", authboundary.AssignWorker, true},
		{marketplace.Admin, "admin-1", authboundary.AcceptQuote, false},
		{marketplace.Customer, "customer-1", authboundary.QuoteRequest, false},
		{marketplace.Worker, "worker-1", authboundary.QuoteRequest, false},
		{marketplace.Role("superadmin"), "a", authboundary.ViewRequest, false},
	}
	for _, tc := range tests {
		g, _, _ := base(t, marketplace.Actor{ID: tc.id, Role: tc.role})
		_, err := g.Authorize(context.Background(), tc.action, r)
		if (err == nil) != tc.allowed {
			t.Errorf("%s/%s/%s: %v", tc.role, tc.id, tc.action, err)
		}
	}
}
func TestCompanyMembershipIsAlwaysCurrent(t *testing.T) {
	g, _, members := base(t, marketplace.Actor{ID: "staff-1", Role: marketplace.Company})
	r := Resource{RequestID: "request-1", CustomerID: "customer-1", ProviderID: "company-1"}
	a, err := g.Authorize(context.Background(), authboundary.StartWork, r)
	if err != nil || a.Role != marketplace.Company || a.ID != "company-1" {
		t.Fatalf("actor=%+v err=%v", a, err)
	}
	members.set(false, nil)
	if _, err := g.Authorize(context.Background(), authboundary.StartWork, r); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	members.set(true, errors.New("private database details"))
	if _, err := g.Authorize(context.Background(), authboundary.ViewRequest, r); !errors.Is(err, ErrDenied) || err.Error() != "authorization denied" {
		t.Fatal(err)
	}
	members.set(true, nil)
	r.ProviderID = "other-company"
	if _, err := g.Authorize(context.Background(), authboundary.StartWork, r); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	r.ProviderID = "company-1"
	if _, err := g.Authorize(context.Background(), authboundary.QuoteRequest, r); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
}
func TestMissingResourceAndUnknownActionFailClosed(t *testing.T) {
	g, _, _ := base(t, marketplace.Actor{ID: "admin", Role: marketplace.Admin})
	for _, r := range []Resource{{}, {RequestID: "req", CustomerID: ""}, {RequestID: " req ", CustomerID: "cust"}, {RequestID: "req", CustomerID: "cust", ProviderID: "bad\nvalue"}} {
		if _, err := g.Authorize(context.Background(), authboundary.AssignWorker, r); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
	}
	if _, err := g.Authorize(context.Background(), authboundary.Action("unknown"), Resource{}); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
}
func TestConcurrentRevocationAndMembershipChange(t *testing.T) {
	g, id, m := base(t, marketplace.Actor{ID: "staff-1", Role: marketplace.Company})
	r := Resource{RequestID: "request-1", CustomerID: "customer-1", ProviderID: "company-1"}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := g.Authorize(context.Background(), authboundary.StartWork, r)
			if err != nil && !errors.Is(err, ErrDenied) {
				t.Errorf("unexpected %v", err)
			}
		}()
	}
	m.set(false, nil)
	id.set(marketplace.Actor{ID: "staff-1", Role: marketplace.Company}, true)
	wg.Wait()
	for i := 0; i < 32; i++ {
		if _, err := g.Authorize(context.Background(), authboundary.StartWork, r); !errors.Is(err, ErrDenied) {
			t.Fatalf("revoked accepted: %v", err)
		}
	}
}
