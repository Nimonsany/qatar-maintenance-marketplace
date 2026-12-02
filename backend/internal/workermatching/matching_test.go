package workermatching

import (
	"errors"
	"reflect"
	"testing"

	"qatar-maintenance/backend/internal/marketplace"
)

func requested() marketplace.Request {
	return marketplace.Request{
		ID: "request-1", CustomerID: "customer-1", Category: marketplace.Plumbing,
		LocationRef: "zone-a", Status: marketplace.Requested,
	}
}

func provider(id string) ProviderSnapshot {
	return ProviderSnapshot{
		ID: id, Role: marketplace.Worker, Category: marketplace.Plumbing,
		LocationRef: "zone-a", AdminApproved: true,
		EligibilityApproved: true, Available: true,
	}
}

func approvedPolicy() Policy {
	return Policy{TrustedEligibilitySource: true, DiscoveryPolicyApproved: true}
}

func TestFindOnlyEligibleExactMatchesInStableOrder(t *testing.T) {
	first := provider("worker-z")
	second := provider("worker-a")
	company := provider("company-b")
	company.Role = marketplace.Company
	wrongZone := provider("worker-c")
	wrongZone.LocationRef = "zone-b"
	wrongCategory := provider("worker-d")
	wrongCategory.Category = marketplace.Painting
	unapproved := provider("worker-e")
	unapproved.AdminApproved = false
	unverified := provider("worker-f")
	unverified.EligibilityApproved = false
	unavailable := provider("worker-g")
	unavailable.Available = false
	all := []ProviderSnapshot{first, wrongZone, unapproved, second, unavailable, company, wrongCategory, unverified}
	before := append([]ProviderSnapshot(nil), all...)
	got, err := Find(requested(), all, approvedPolicy(), MaxResults)
	if err != nil {
		t.Fatal(err)
	}
	want := []Match{
		{ProviderID: "company-b", Role: marketplace.Company},
		{ProviderID: "worker-a", Role: marketplace.Worker},
		{ProviderID: "worker-z", Role: marketplace.Worker},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matches = %+v; want %+v", got, want)
	}
	if !reflect.DeepEqual(all, before) {
		t.Fatal("matching mutated provider inputs")
	}
	got, err = Find(requested(), all, approvedPolicy(), 2)
	if err != nil || !reflect.DeepEqual(got, want[:2]) {
		t.Fatalf("limit = %+v; err = %v", got, err)
	}
}

func TestFailClosedWithoutTrustedEligibilityOrPolicy(t *testing.T) {
	for _, policy := range []Policy{
		{},
		{TrustedEligibilitySource: true},
		{DiscoveryPolicyApproved: true},
	} {
		got, err := Find(requested(), []ProviderSnapshot{provider("worker-1")}, policy, 1)
		if !errors.Is(err, ErrNotReady) || got != nil {
			t.Fatalf("policy %+v: matches = %+v, err = %v", policy, got, err)
		}
	}
}

func TestRejectedStatesAndMalformedRequests(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*marketplace.Request)
	}{
		{"wrong-status", func(r *marketplace.Request) { r.Status = marketplace.Accepted }},
		{"quoted", func(r *marketplace.Request) { r.Quote = &marketplace.Quote{} }},
		{"assigned", func(r *marketplace.Request) { r.AssignedProviderID = "worker-1" }},
		{"empty-id", func(r *marketplace.Request) { r.ID = "" }},
		{"blank-customer", func(r *marketplace.Request) { r.CustomerID = "" }},
		{"unknown-category", func(r *marketplace.Request) { r.Category = "unknown" }},
		{"invalid-location", func(r *marketplace.Request) { r.LocationRef = "zone-a\n" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := requested()
			tc.mutate(&req)
			got, err := Find(req, []ProviderSnapshot{provider("worker-1")}, approvedPolicy(), 1)
			if !errors.Is(err, ErrInvalid) || got != nil {
				t.Fatalf("matches = %+v; err = %v", got, err)
			}
		})
	}
	for _, limit := range []int{0, -1, MaxResults + 1} {
		if _, err := Find(requested(), nil, approvedPolicy(), limit); !errors.Is(err, ErrInvalid) {
			t.Fatalf("limit %d accepted: %v", limit, err)
		}
	}
}

func TestMalformedOrDuplicateProvidersRejectEntireBatch(t *testing.T) {
	valid := provider("worker-1")
	bad := []struct {
		name  string
		value ProviderSnapshot
	}{
		{"blank-id", ProviderSnapshot{Role: marketplace.Worker, Category: marketplace.Plumbing, LocationRef: "zone-a"}},
		{"wrong-role", ProviderSnapshot{ID: "admin-1", Role: marketplace.Admin, Category: marketplace.Plumbing, LocationRef: "zone-a"}},
		{"unknown-category", ProviderSnapshot{ID: "worker-2", Role: marketplace.Worker, Category: "unknown", LocationRef: "zone-a"}},
		{"bad-zone", ProviderSnapshot{ID: "worker-2", Role: marketplace.Worker, Category: marketplace.Plumbing, LocationRef: " zone-a"}},
		{"newline-id", ProviderSnapshot{ID: "worker-2\n", Role: marketplace.Worker, Category: marketplace.Plumbing, LocationRef: "zone-a"}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Find(requested(), []ProviderSnapshot{valid, tc.value}, approvedPolicy(), MaxResults)
			if !errors.Is(err, ErrInvalid) || got != nil {
				t.Fatalf("matches = %+v; err = %v", got, err)
			}
		})
	}
	if _, err := Find(requested(), []ProviderSnapshot{valid, valid}, approvedPolicy(), 2); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate provider accepted: %v", err)
	}
}

func TestNoEligibleProviderReturnsEmptyResult(t *testing.T) {
	p := provider("worker-1")
	p.Available = false
	got, err := Find(requested(), []ProviderSnapshot{p}, approvedPolicy(), MaxResults)
	if err != nil || len(got) != 0 {
		t.Fatalf("got = %+v, err = %v", got, err)
	}
}
