// Package authorizationcontract defines an isolated DEV-014 authorization gate.
// It does not register routes, implement authentication, establish worker
// eligibility, or replace the DEV-005 transaction/ownership checks.
package authorizationcontract

import (
	"context"
	"errors"
	"strings"

	"qatar-maintenance/backend/internal/application"
	"qatar-maintenance/backend/internal/authboundary"
	"qatar-maintenance/backend/internal/marketplace"
)

var ErrDenied = errors.New("authorization denied")
var ErrConfiguration = errors.New("authorization gate misconfigured")

// MembershipChecker represents AUTHORITATIVE, server-side membership data.
// Implementations must never trust a company ID or role from HTTP headers.
// Membership checks must be current on every Authorize call; this contract is
// NOT a substitute for transaction-time authorization or worker eligibility.
type MembershipChecker interface {
	ActiveMember(ctx context.Context, memberID, companyID string) (bool, error)
}

// Resource is an authorization snapshot, not a client DTO. Server-side domain
// code must supply its values from a trusted repository. A checked snapshot
// may become stale before mutation; persistence must recheck in a transaction.
type Resource struct {
	RequestID  string
	CustomerID string
	ProviderID string
}

// Guard is an unregistered, isolated policy contract. The resolver dependency
// must authenticate each caller, including current session state, as DEV-009
// does. Client-supplied Actor values must NEVER be passed through this boundary.
type Guard struct {
	identities application.IdentityResolver
	members    MembershipChecker
}

func NewGuard(identities application.IdentityResolver, members MembershipChecker) (*Guard, error) {
	if identities == nil || members == nil {
		return nil, ErrConfiguration
	}
	return &Guard{identities: identities, members: members}, nil
}

func validID(v string) bool {
	return v != "" && len(v) <= 256 && strings.TrimSpace(v) == v &&
		!strings.ContainsAny(v, "\x00\r\n\t")
}

// Authorize permits an action only after trusted identity resolution, coarse
// role validation, and resource ownership/provider checks. QuoteRequest always
// fails closed until independently approved eligibility and discovery policies
// exist. This does NOT perform a booking transition or grant a production right.
func (g *Guard) Authorize(ctx context.Context, action authboundary.Action, r Resource) (marketplace.Actor, error) {
	empty := marketplace.Actor{}
	if g == nil || g.identities == nil || g.members == nil {
		return empty, ErrConfiguration
	}
	if ctx == nil || ctx.Err() != nil {
		return empty, ErrDenied
	}
	actor, err := g.identities.ResolveIdentity(ctx)
	if err != nil || !validID(actor.ID) {
		return empty, ErrDenied
	}
	if authboundary.PermitRole(actor.Role, action) != nil {
		return empty, ErrDenied
	}

	switch action {
	case authboundary.CreateRequest, authboundary.ListRequests:
		return actor, nil
	case authboundary.QuoteRequest:
		// Even an authenticated worker/company cannot quote without an
		// independently verified eligibility and request-discovery policy.
		return empty, ErrDenied
	case authboundary.ViewRequest, authboundary.AcceptQuote,
		authboundary.AssignWorker, authboundary.StartWork,
		authboundary.CompleteWork, authboundary.CancelRequest:
	default:
		return empty, ErrDenied
	}
	if !validID(r.RequestID) || !validID(r.CustomerID) ||
		(r.ProviderID != "" && !validID(r.ProviderID)) {
		return empty, ErrDenied
	}
	switch actor.Role {
	case marketplace.Admin:
		if action == authboundary.AssignWorker && r.ProviderID == "" {
			return empty, ErrDenied
		}
		return actor, nil // Admin scope/MFA must be constrained before production.
	case marketplace.Customer:
		if actor.ID == r.CustomerID {
			return actor, nil
		}
	case marketplace.Worker:
		if (action == authboundary.ViewRequest || action == authboundary.StartWork ||
			action == authboundary.CompleteWork) && actor.ID == r.ProviderID {
			return actor, nil
		}
	case marketplace.Company:
		if (action == authboundary.ViewRequest || action == authboundary.StartWork ||
			action == authboundary.CompleteWork) && validID(r.ProviderID) {
			// Actor.ID is the authenticated staff member; the domain provider
			// identity is the company. Never infer membership from role alone.
			active, err := g.members.ActiveMember(ctx, actor.ID, r.ProviderID)
			if err == nil && active && ctx.Err() == nil {
				return marketplace.Actor{ID: r.ProviderID, Role: marketplace.Company}, nil
			}
		}
	}
	return empty, ErrDenied
}
