// Package identityintegration composes existing DEV-005..DEV-009 contracts for
// isolated, non-production identity-integration tests. It registers no HTTP
// routes and supplies no real credential sources, verifiers, or session stores.
package identityintegration

import (
	"errors"
	"net/http"

	"qatar-maintenance/backend/internal/apiadapter"
	"qatar-maintenance/backend/internal/application"
	"qatar-maintenance/backend/internal/authboundary"
)

// ErrConfiguration is returned when the isolated stack cannot be constructed.
// It never includes untrusted dependency errors, credentials, or session data.
var ErrConfiguration = errors.New("isolated identity stack configuration invalid")

// Stack exposes the in-memory application service and an unregistered HTTP
// contract handler. No part of this type is connected to the running server.
// Do not register Handler in the application's production HTTP router.
type Stack struct {
	Service *application.Service
	Handler http.Handler
}

// NewIsolatedStack composes the DEV-009 fail-closed resolver, DEV-006 service,
// DEV-005 in-memory repository and DEV-007 test contract adapter. Callers MUST
// inject a trusted source/verifier/session checker; none is provided here.
// There is no live authentication, token issuing, persistence, or listener.
func NewIsolatedStack(
	source authboundary.CredentialSource,
	verifier authboundary.Verifier,
	sessions authboundary.SessionChecker,
	requirements authboundary.Requirements,
) (*Stack, error) {
	resolver, err := authboundary.NewResolver(source, verifier, sessions, requirements)
	if err != nil {
		return nil, ErrConfiguration
	}
	service, err := application.NewService(resolver, application.NewMemoryRepository())
	if err != nil {
		return nil, ErrConfiguration
	}
	adapter, err := apiadapter.NewIsolatedAdapter(service)
	if err != nil {
		return nil, ErrConfiguration
	}
	return &Stack{Service: service, Handler: adapter}, nil
}
