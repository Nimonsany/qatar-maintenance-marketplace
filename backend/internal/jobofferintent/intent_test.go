package jobofferintent

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/workermatching"
)

func jobFixture() marketplace.Request {
	return marketplace.Request{
		ID: "request-A", CustomerID: "private-customer", Category: marketplace.Plumbing,
		Description: "private description", LocationRef: "private-zone", Status: marketplace.Requested,
		PhotoRefs: []string{"private-photo"},
	}
}

func workerFixture(id string) workermatching.ProviderSnapshot {
	return workermatching.ProviderSnapshot{
		ID: id, Role: marketplace.Worker, Category: marketplace.Plumbing,
		LocationRef: "private-zone", AdminApproved: true,
		EligibilityApproved: true, Available: true,
	}
}

func policies() (workermatching.Policy, SimulationGate) {
	return workermatching.Policy{TrustedEligibilitySource: true, DiscoveryPolicyApproved: true},
		SimulationGate{TrustedBookingFixture: true, OfferPolicyFixtureApproved: true}
}

func TestIntentsAreFilteredSortedDeterministicAndMinimal(t *testing.T) {
	discovery, gate := policies()
	otherZone := workerFixture("other-zone")
	otherZone.LocationRef = "elsewhere"
	notApproved := workerFixture("not-approved")
	notApproved.AdminApproved = false
	company := workerFixture("company-c")
	company.Role = marketplace.Company
	input := []workermatching.ProviderSnapshot{workerFixture("worker-z"), otherZone, company, notApproved, workerFixture("worker-a")}
	baseline := append([]workermatching.ProviderSnapshot(nil), input...)

	first, err := Build(jobFixture(), input, discovery, gate, 20)
	if err != nil {
		t.Fatal(err)
	}
	next, err := Build(jobFixture(), input, discovery, gate, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, next) || !reflect.DeepEqual(input, baseline) {
		t.Fatal("non-deterministic results or mutated fixture input")
	}
	want := []string{"company-c", "worker-a", "worker-z"}
	if len(first) != len(want) {
		t.Fatalf("intents: %+v", first)
	}
	seenKeys := map[string]struct{}{}
	for i, entry := range first {
		if entry.ProviderID != want[i] || entry.RequestID != "request-A" || len(entry.IdempotencyKey) != 64 {
			t.Fatalf("unexpected intent: %+v", entry)
		}
		if i == 0 && entry.ProviderRole != marketplace.Company {
			t.Fatal("company role lost")
		}
		if _, exists := seenKeys[entry.IdempotencyKey]; exists {
			t.Fatal("deduplication collision")
		}
		seenKeys[entry.IdempotencyKey] = struct{}{}
		raw, err := json.Marshal(entry)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"private-customer", "private-zone", "private description", "private-photo"} {
			if strings.Contains(string(raw), secret) {
				t.Fatal("customer/booking details leaked into intent")
			}
		}
	}
	limited, err := Build(jobFixture(), input, discovery, gate, 2)
	if err != nil || !reflect.DeepEqual(limited, first[:2]) {
		t.Fatalf("limit mismatch: %+v %v", limited, err)
	}
}

func TestNoPolicyOrFixtureTrustFailsClosed(t *testing.T) {
	discovery, gate := policies()
	cases := []struct {
		disc workermatching.Policy
		gate SimulationGate
	}{
		{discovery, SimulationGate{}},
		{discovery, SimulationGate{TrustedBookingFixture: true}},
		{discovery, SimulationGate{OfferPolicyFixtureApproved: true}},
		{workermatching.Policy{}, gate},
		{workermatching.Policy{TrustedEligibilitySource: true}, gate},
	}
	for _, c := range cases {
		got, err := Build(jobFixture(), []workermatching.ProviderSnapshot{workerFixture("w1")}, c.disc, c.gate, 1)
		if got != nil || (!errors.Is(err, ErrNotReady) && !errors.Is(err, workermatching.ErrNotReady)) {
			t.Fatalf("fail-open with %+v %+v: %+v %v", c.disc, c.gate, got, err)
		}
	}
}

func TestClosedRequestOrInvalidCandidatesNeverCreateIntent(t *testing.T) {
	discovery, gate := policies()
	req := jobFixture()
	req.Status = marketplace.Cancelled
	if got, err := Build(req, []workermatching.ProviderSnapshot{workerFixture("w1")}, discovery, gate, 1); got != nil || !errors.Is(err, workermatching.ErrInvalid) {
		t.Fatalf("cancelled booking sent an intent: %+v %v", got, err)
	}
	req = jobFixture()
	req.Quote = &marketplace.Quote{}
	if got, err := Build(req, []workermatching.ProviderSnapshot{workerFixture("w1")}, discovery, gate, 1); got != nil || !errors.Is(err, workermatching.ErrInvalid) {
		t.Fatalf("quoted booking generated offer: %+v %v", got, err)
	}
	req = jobFixture()
	for _, workers := range [][]workermatching.ProviderSnapshot{
		{workerFixture("x"), workerFixture("x")},
		{workerFixture("invalid\nprovider")},
	} {
		if got, err := Build(req, workers, discovery, gate, 10); got != nil || !errors.Is(err, workermatching.ErrInvalid) {
			t.Fatalf("malformed candidate generated intent: %+v %v", got, err)
		}
	}
}

func TestNoMatchesAndBounds(t *testing.T) {
	discovery, gate := policies()
	p := workerFixture("w1")
	p.Available = false
	got, err := Build(jobFixture(), []workermatching.ProviderSnapshot{p}, discovery, gate, 1)
	if err != nil || len(got) != 0 {
		t.Fatalf("no-match failed: %+v %v", got, err)
	}
	for _, limit := range []int{0, -1, workermatching.MaxResults + 1} {
		got, err := Build(jobFixture(), []workermatching.ProviderSnapshot{workerFixture("w1")}, discovery, gate, limit)
		if got != nil || !errors.Is(err, workermatching.ErrInvalid) {
			t.Fatalf("invalid limit %d: %+v %v", limit, got, err)
		}
	}
}

func TestIdempotencyKeyBindsRequestAndProvider(t *testing.T) {
	discovery, gate := policies()
	a, err := Build(jobFixture(), []workermatching.ProviderSnapshot{workerFixture("w1")}, discovery, gate, 1)
	if err != nil {
		t.Fatal(err)
	}
	changed := jobFixture()
	changed.ID = "request-B"
	b, err := Build(changed, []workermatching.ProviderSnapshot{workerFixture("w1")}, discovery, gate, 1)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Build(jobFixture(), []workermatching.ProviderSnapshot{workerFixture("w2")}, discovery, gate, 1)
	if err != nil {
		t.Fatal(err)
	}
	if a[0].IdempotencyKey == b[0].IdempotencyKey || a[0].IdempotencyKey == c[0].IdempotencyKey {
		t.Fatal("idempotency key not bound to request and provider")
	}
}

func TestConcurrentBuildsAreStable(t *testing.T) {
	discovery, gate := policies()
	req := jobFixture()
	providers := []workermatching.ProviderSnapshot{workerFixture("worker-b"), workerFixture("worker-a")}
	baseline, err := Build(req, providers, discovery, gate, 2)
	if err != nil {
		t.Fatal(err)
	}
	const calls = 32
	var wg sync.WaitGroup
	errs := make(chan error, calls)
	for i := 0; i < calls; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, e := Build(req, providers, discovery, gate, 2)
			if e != nil {
				errs <- e
				return
			}
			if !reflect.DeepEqual(got, baseline) {
				errs <- errors.New("unstable concurrent build")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
