package bookingdiscovery

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"qatar-maintenance/backend/internal/application"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/workermatching"
)

type actorContextKey struct{}
type fixtureResolver struct{}

func (fixtureResolver) ResolveIdentity(ctx context.Context) (marketplace.Actor, error) {
	actor, ok := ctx.Value(actorContextKey{}).(marketplace.Actor)
	if !ok {
		return marketplace.Actor{}, errors.New("missing trusted fixture identity")
	}
	return actor, nil
}

func asActor(id string, role marketplace.Role) context.Context {
	return context.WithValue(context.Background(), actorContextKey{}, marketplace.Actor{ID: id, Role: role})
}

type candidateFixture struct {
	providers []workermatching.ProviderSnapshot
	calls     int
	err       error
	category  marketplace.Category
	zone      string
}

func (c *candidateFixture) Candidates(_ context.Context, category marketplace.Category, zone string) ([]workermatching.ProviderSnapshot, error) {
	c.calls++
	c.category, c.zone = category, zone
	return append([]workermatching.ProviderSnapshot(nil), c.providers...), c.err
}

func makeProvider(id string) workermatching.ProviderSnapshot {
	return workermatching.ProviderSnapshot{
		ID: id, Role: marketplace.Worker, Category: marketplace.Plumbing,
		LocationRef: "zone-a", AdminApproved: true,
		EligibilityApproved: true, Available: true,
	}
}

func setup(t *testing.T) (*application.Service, string, *candidateFixture, *Bridge) {
	t.Helper()
	svc, err := application.NewService(fixtureResolver{}, application.NewMemoryRepository())
	if err != nil {
		t.Fatal(err)
	}
	view, err := svc.Create(asActor("customer-1", marketplace.Customer), application.RequestDraft{
		Category: marketplace.Plumbing, Description: "Repair leaking bathroom water pipe",
		LocationRef: "zone-a", ScheduledAt: time.Now().Add(24 * time.Hour),
		PhotoRefs: []string{"fixture-photo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	c := &candidateFixture{providers: []workermatching.ProviderSnapshot{makeProvider("worker-z"), makeProvider("worker-a")}}
	b, err := NewIsolatedBridge(svc, c, workermatching.Policy{
		TrustedEligibilitySource: true, DiscoveryPolicyApproved: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc, view.ID, c, b
}

func TestCustomerBookingDiscoveryIntegration(t *testing.T) {
	svc, id, source, bridge := setup(t)
	owner := asActor("customer-1", marketplace.Customer)
	matches, err := bridge.Discover(owner, id, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []workermatching.Match{{ProviderID: "worker-a", Role: marketplace.Worker}, {ProviderID: "worker-z", Role: marketplace.Worker}}
	if !reflect.DeepEqual(matches, want) {
		t.Fatalf("matches=%+v want=%+v", matches, want)
	}
	if source.calls != 1 || source.category != marketplace.Plumbing || source.zone != "zone-a" {
		t.Fatalf("candidate query not derived from stored booking: %+v", source)
	}
	// Discovery must not alter the request's state or its customer ownership.
	view, err := svc.Get(owner, id)
	if err != nil || view.Status != marketplace.Requested || view.CustomerID != "customer-1" || view.Quote != nil {
		t.Fatalf("discovery changed booking: %+v %v", view, err)
	}
}

func TestUntrustedCustomerAndMissingIdentityDoNotReachSource(t *testing.T) {
	_, id, source, bridge := setup(t)
	for _, who := range []context.Context{
		context.Background(),
		asActor("customer-2", marketplace.Customer),
		asActor("worker-1", marketplace.Worker),
	} {
		got, err := bridge.Discover(who, id, 2)
		if err == nil || len(got) != 0 {
			t.Fatalf("unauthorized discovery: got=%+v err=%v", got, err)
		}
	}
	if source.calls != 0 {
		t.Fatalf("unauthorized requests queried provider source %d times", source.calls)
	}
}

func TestInvalidAndClosedBookingNeverQueriesCandidates(t *testing.T) {
	svc, id, source, bridge := setup(t)
	owner := asActor("customer-1", marketplace.Customer)
	for _, args := range []struct {
		id    string
		limit int
	}{{"", 1}, {id, 0}, {id, workermatching.MaxResults + 1}} {
		if _, err := bridge.Discover(owner, args.id, args.limit); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid input accepted: %v", err)
		}
	}
	if _, err := svc.Cancel(owner, id); err != nil {
		t.Fatal(err)
	}
	if _, err := bridge.Discover(owner, id, 2); !errors.Is(err, workermatching.ErrInvalid) {
		t.Fatalf("cancelled booking discovered: %v", err)
	}
	if source.calls != 0 {
		t.Fatalf("invalid requests queried source %d times", source.calls)
	}
}

func TestEligibilityFiltersAndSourceFailureFailClosed(t *testing.T) {
	_, id, source, bridge := setup(t)
	badZone := makeProvider("worker-zone-b")
	badZone.LocationRef = "zone-b"
	unapproved := makeProvider("worker-unapproved")
	unapproved.EligibilityApproved = false
	source.providers = []workermatching.ProviderSnapshot{makeProvider("worker-ok"), badZone, unapproved}
	got, err := bridge.Discover(asActor("customer-1", marketplace.Customer), id, 10)
	if err != nil || !reflect.DeepEqual(got, []workermatching.Match{{ProviderID: "worker-ok", Role: marketplace.Worker}}) {
		t.Fatalf("eligible filtering: %+v %v", got, err)
	}
	source.err = errors.New("private credential: forbidden")
	got, err = bridge.Discover(asActor("customer-1", marketplace.Customer), id, 10)
	if !errors.Is(err, ErrUnavailable) || got != nil || strings.Contains(err.Error(), "credential") {
		t.Fatalf("source failure leaked data: %+v %v", got, err)
	}
}

func TestMisconfigurationContextAndNoProductionSideEffects(t *testing.T) {
	_, id, source, bridge := setup(t)
	if _, err := NewIsolatedBridge(nil, source, workermatching.Policy{TrustedEligibilitySource: true, DiscoveryPolicyApproved: true}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := NewIsolatedBridge(bridge.bookings, source, workermatching.Policy{}); !errors.Is(err, workermatching.ErrNotReady) {
		t.Fatal(err)
	}
	var nilBridge *Bridge
	if _, err := nilBridge.Discover(context.Background(), id, 1); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := bridge.Discover(nil, id, 1); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(asActor("customer-1", marketplace.Customer))
	cancel()
	if _, err := bridge.Discover(ctx, id, 1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if source.calls != 0 {
		t.Fatalf("invalid context queried source %d times", source.calls)
	}
}
