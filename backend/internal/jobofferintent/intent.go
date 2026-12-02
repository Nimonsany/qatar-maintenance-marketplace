// Package jobofferintent builds deterministic, non-deliverable offer intents
// for offline QA models. It never sends notifications, reads credentials,
// creates durable jobs, registers routes, or establishes legal eligibility.
// Nothing here is production authorization to discover or contact workers.
package jobofferintent

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/workermatching"
)

var ErrNotReady = errors.New("offline job offer intent model gate not satisfied")

// SimulationGate is caller-supplied test fixture state, NOT proof of trusted
// provenance or owner approval. Never derive these flags from HTTP or a worker.
type SimulationGate struct {
	TrustedBookingFixture      bool
	OfferPolicyFixtureApproved bool
}

// Intent is only a proposed internal work item. IdempotencyKey is a stable
// deduplication LABEL, not an authorization token, credential, or signed claim.
// No customer identity, location, description or photo data is included.
type Intent struct {
	RequestID      string
	ProviderID     string
	ProviderRole   marketplace.Role
	IdempotencyKey string
}

// Build models a job-offer intent for each DEV-067 eligible match.
// Matching and request-state rules are delegated to the verified offline
// workermatching contract. This function does not consult a live booking
// transaction, re-check revocation at delivery, or enqueue any work.
// The gate and policy are *test inputs*, never a production security boundary.
func Build(
	request marketplace.Request,
	providers []workermatching.ProviderSnapshot,
	discoveryPolicy workermatching.Policy,
	gate SimulationGate,
	limit int,
) ([]Intent, error) {
	if !gate.TrustedBookingFixture || !gate.OfferPolicyFixtureApproved {
		return nil, ErrNotReady
	}
	matches, err := workermatching.Find(request, providers, discoveryPolicy, limit)
	if err != nil {
		return nil, err
	}
	result := make([]Intent, 0, len(matches))
	for _, match := range matches {
		// NUL separators avoid ambiguous tuple concatenation. DEV-067 rejects
		// embedded NUL bytes in all request and provider IDs.
		digest := sha256.Sum256([]byte("qmm/offline-job-offer/v1\x00" + request.ID + "\x00" + match.ProviderID))
		result = append(result, Intent{
			RequestID:      request.ID,
			ProviderID:     match.ProviderID,
			ProviderRole:   match.Role,
			IdempotencyKey: hex.EncodeToString(digest[:]),
		})
	}
	return result, nil
}
