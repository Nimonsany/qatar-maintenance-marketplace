// Package workermatching provides isolated, deterministic worker discovery
// for development simulations. It does NOT verify a worker's legal eligibility,
// authenticate callers, connect to persistence, send notifications, register
// routes, or authorize quotations. All provider snapshots and policy inputs
// must originate from a trusted server-side source before production use.
package workermatching

import (
	"errors"
	"sort"
	"strings"

	"qatar-maintenance/backend/internal/marketplace"
)

var (
	ErrInvalid  = errors.New("invalid workermatching input")
	ErrNotReady = errors.New("worker discovery has no trusted eligibility approval")
)

// MaxResults prevents the offline matching contract from returning unbounded lists.
const MaxResults = 20

// ProviderSnapshot is NOT a credential or an eligibility attestation. It models
// data that a future trusted, authorized backend service would have to supply.
// Never deserialize client-provided eligibility fields into this type.
type ProviderSnapshot struct {
	ID                  string
	Role                marketplace.Role
	Category            marketplace.Category
	LocationRef         string
	AdminApproved       bool
	EligibilityApproved bool
	Available           bool
}

type Match struct {
	ProviderID string
	Role       marketplace.Role
}

// Policy is an isolated simulation gate, not a substitute for production
// authorization, legal eligibility checks, or an owner-approved discovery policy.
type Policy struct {
	TrustedEligibilitySource bool
	DiscoveryPolicyApproved  bool
}

func validText(value string) bool {
	return value != "" && len(value) <= 128 && value == strings.TrimSpace(value) &&
		!strings.ContainsAny(value, "\x00\r\n\t")
}

func validCategory(category marketplace.Category) bool {
	switch category {
	case marketplace.Plumbing, marketplace.Electrical, marketplace.Painting,
		marketplace.Mechanical, marketplace.Civil, marketplace.Welding:
		return true
	default:
		return false
	}
}

func validRole(role marketplace.Role) bool {
	return role == marketplace.Worker || role == marketplace.Company
}

// Find returns exact-category and exact-location simulated matches, sorted by
// provider ID. No distance/rating calculation, notifications, personal details,
// or worker contact information is exposed.
// The caller MUST enforce trusted identity and resource access independently.
func Find(request marketplace.Request, providers []ProviderSnapshot, policy Policy, limit int) ([]Match, error) {
	if !policy.TrustedEligibilitySource || !policy.DiscoveryPolicyApproved {
		return nil, ErrNotReady
	}
	if request.Status != marketplace.Requested || request.Quote != nil ||
		request.AssignedProviderID != "" || !validText(request.ID) ||
		!validText(request.CustomerID) || !validCategory(request.Category) ||
		!validText(request.LocationRef) || limit < 1 || limit > MaxResults ||
		len(providers) > 10000 {
		return nil, ErrInvalid
	}

	seen := make(map[string]struct{}, len(providers))
	matches := make([]Match, 0)
	for _, p := range providers {
		if !validText(p.ID) || !validRole(p.Role) || !validCategory(p.Category) ||
			!validText(p.LocationRef) {
			return nil, ErrInvalid
		}
		if _, exists := seen[p.ID]; exists {
			return nil, ErrInvalid
		}
		seen[p.ID] = struct{}{}
		if p.Category == request.Category && p.LocationRef == request.LocationRef &&
			p.AdminApproved && p.EligibilityApproved && p.Available {
			matches = append(matches, Match{ProviderID: p.ID, Role: p.Role})
		}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].ProviderID < matches[j].ProviderID })
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}
