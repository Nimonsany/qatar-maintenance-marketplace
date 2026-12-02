// Package bookingdiscovery composes the isolated DEV-006 application service
// with the DEV-067 worker matcher. This bridge is a TEST/DEVELOPMENT MODEL:
// no production registration, durable storage, real eligibility verification,
// customer-facing discovery authorization, or provider notifications exist.
// A caller-supplied candidate list or policy assertion is NOT trustworthy.
package bookingdiscovery

import (
	"context"
	"errors"

	"qatar-maintenance/backend/internal/application"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/workermatching"
)

var (
	ErrInvalid     = errors.New("invalid isolated booking discovery configuration or request")
	ErrUnavailable = errors.New("isolated discovery source unavailable")
)

// CandidateSource is injected as a server-side trusted fixture in this isolated
// model. Real implementations must separately prove eligibility provenance,
// request-discovery policy, revocation behavior and source authorization.
// Never construct it from user-controlled request fields.
type CandidateSource interface {
	Candidates(context.Context, marketplace.Category, string) ([]workermatching.ProviderSnapshot, error)
}

// Bridge deliberately does NOT implement http.Handler or register endpoints.
type Bridge struct {
	bookings   *application.Service
	candidates CandidateSource
	policy     workermatching.Policy
}

func NewIsolatedBridge(bookings *application.Service, candidates CandidateSource, policy workermatching.Policy) (*Bridge, error) {
	if bookings == nil || candidates == nil {
		return nil, ErrInvalid
	}
	if !policy.TrustedEligibilitySource || !policy.DiscoveryPolicyApproved {
		return nil, workermatching.ErrNotReady
	}
	return &Bridge{bookings: bookings, candidates: candidates, policy: policy}, nil
}

// Discover obtains the booking through application.Service.Get FIRST. That
// service resolves a trusted fixture identity and applies per-request access
// checks, so unauthorized requests never invoke the candidate source.
// Only the requested state can be discovered; no booking state is changed.
// This is an offline integration exercise, NOT approval to disclose worker IDs.
func (b *Bridge) Discover(ctx context.Context, requestID string, limit int) ([]workermatching.Match, error) {
	if b == nil || b.bookings == nil || b.candidates == nil || ctx == nil {
		return nil, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if requestID == "" || limit < 1 || limit > workermatching.MaxResults {
		return nil, ErrInvalid
	}
	if !b.policy.TrustedEligibilitySource || !b.policy.DiscoveryPolicyApproved {
		return nil, workermatching.ErrNotReady
	}

	view, err := b.bookings.Get(ctx, requestID)
	if err != nil {
		return nil, err
	}
	// Do not query source for quoted, assigned, canceled or completed jobs.
	if view.Status != marketplace.Requested || view.Quote != nil || view.AssignedProviderID != "" {
		return nil, workermatching.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	providers, err := b.candidates.Candidates(ctx, view.Category, view.LocationRef)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Hide internal source errors (including accidental secrets).
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return workermatching.Find(marketplace.Request{
		ID:                 view.ID,
		CustomerID:         view.CustomerID,
		Category:           view.Category,
		LocationRef:        view.LocationRef,
		Status:             view.Status,
		Quote:              view.Quote,
		AssignedProviderID: view.AssignedProviderID,
	}, providers, b.policy, limit)
}
