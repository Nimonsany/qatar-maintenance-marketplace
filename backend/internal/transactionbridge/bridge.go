// Package transactionbridge composes the existing isolated authorization and
// persistence simulation contracts. It does not register HTTP endpoints,
// implement authentication, or open a database. It is NOT production wiring.
package transactionbridge

import (
	"context"
	"errors"

	"qatar-maintenance/backend/internal/authboundary"
	"qatar-maintenance/backend/internal/authorizationcontract"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
)

var ErrConfiguration = errors.New("transaction bridge misconfigured")

// Intent is an operation request, not proof of identity. It deliberately has
// NO actor, role, or company ID. Only the trusted Guard can supply an actor.
// Callers must NOT construct persisted snapshots from client-supplied fields.
type Intent struct {
	RequestID       string
	Action          persistencecontract.Action
	ExpectedVersion uint64
	IdempotencyKey  string
	AmountMinor     int64
}

// Bridge is an isolated test adapter. A real transaction coordinator requires
// durable storage and a separately designed revocation/commit ordering policy.
type Bridge struct {
	guard     *authorizationcontract.Guard
	simulator *persistencecontract.Simulator
}

func New(guard *authorizationcontract.Guard, simulator *persistencecontract.Simulator) (*Bridge, error) {
	if guard == nil || simulator == nil {
		return nil, ErrConfiguration
	}
	return &Bridge{guard: guard, simulator: simulator}, nil
}

func policyAction(a persistencecontract.Action) (authboundary.Action, bool) {
	switch a {
	case persistencecontract.Quote:
		return authboundary.QuoteRequest, true
	case persistencecontract.Accept:
		return authboundary.AcceptQuote, true
	case persistencecontract.Assign:
		return authboundary.AssignWorker, true
	case persistencecontract.Start:
		return authboundary.StartWork, true
	case persistencecontract.Complete:
		return authboundary.CompleteWork, true
	case persistencecontract.Cancel:
		return authboundary.CancelRequest, true
	default:
		return "", false
	}
}

func resource(snapshot persistencecontract.Snapshot) authorizationcontract.Resource {
	return authorizationcontract.Resource{
		RequestID:  snapshot.RequestID,
		CustomerID: snapshot.CustomerID,
		ProviderID: snapshot.ProviderID,
	}
}

type transactionAuthorizer struct {
	guard         *authorizationcontract.Guard
	action        authboundary.Action
	expectedActor marketplace.Actor
}

// Authorize is invoked by the simulator while its current snapshot is locked.
// Re-resolving identity and membership prevents use of the preflight snapshot
// as a permanent grant. It does NOT guarantee revocation/commit atomicity with
// an external session store; that still needs a durable integration design.
func (a transactionAuthorizer) Authorize(ctx context.Context, command persistencecontract.Command, snapshot persistencecontract.Snapshot) error {
	actor, err := a.guard.Authorize(ctx, a.action, resource(snapshot))
	if err != nil || actor != a.expectedActor || actor.ID != command.ActorID ||
		snapshot.RequestID != command.RequestID {
		return persistencecontract.ErrDenied
	}
	return nil
}

// Execute derives ActorID exclusively from the Guard. It authorizes once for
// identity construction, then again against the current locked state inside
// the simulator, including on idempotent replay. Quote stays denied by DEV-014.
// The simulator itself is in-memory and cannot survive a process restart.
func (b *Bridge) Execute(ctx context.Context, intent Intent) (persistencecontract.Outcome, error) {
	if b == nil || b.guard == nil || b.simulator == nil {
		return persistencecontract.Outcome{}, ErrConfiguration
	}
	if ctx == nil {
		return persistencecontract.Outcome{}, persistencecontract.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return persistencecontract.Outcome{}, err
	}
	action, ok := policyAction(intent.Action)
	if !ok {
		return persistencecontract.Outcome{}, persistencecontract.ErrInvalid
	}
	snapshot, err := b.simulator.Snapshot(intent.RequestID)
	if err != nil {
		return persistencecontract.Outcome{}, err
	}
	actor, err := b.guard.Authorize(ctx, action, resource(snapshot))
	if err != nil {
		return persistencecontract.Outcome{}, persistencecontract.ErrDenied
	}
	command := persistencecontract.Command{
		RequestID:       intent.RequestID,
		ActorID:         actor.ID,
		Action:          intent.Action,
		ExpectedVersion: intent.ExpectedVersion,
		IdempotencyKey:  intent.IdempotencyKey,
		AmountMinor:     intent.AmountMinor,
	}
	return b.simulator.Execute(ctx, command, transactionAuthorizer{
		guard:         b.guard,
		action:        action,
		expectedActor: actor,
	})
}
