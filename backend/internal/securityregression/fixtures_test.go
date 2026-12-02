// Package securityregression tests DEV-005..DEV-010 trust boundaries through an
// unregistered, in-memory HTTP contract. It is test-only: no production code.
package securityregression

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"qatar-maintenance/backend/internal/authboundary"
	"qatar-maintenance/backend/internal/identityintegration"
	"qatar-maintenance/backend/internal/marketplace"
)

type credentialKey struct{}
type source struct{}

func (source) Credential(ctx context.Context) (string, error) {
	v, ok := ctx.Value(credentialKey{}).(string)
	if !ok || v == "" {
		return "", errors.New("missing trusted fixture credential")
	}
	return v, nil
}

type entry struct {
	p authboundary.Principal
	s authboundary.SessionState
}
type backend struct {
	mu      sync.RWMutex
	records map[string]entry
	broken  bool
}

func (b *backend) Verify(_ context.Context, token string) (authboundary.Principal, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.broken {
		return authboundary.Principal{}, errors.New("PRIVATE-VERIFIER-SECRET")
	}
	e, ok := b.records[token]
	if !ok {
		return authboundary.Principal{}, errors.New("PRIVATE-INVALID-TOKEN")
	}
	return e.p, nil
}
func (b *backend) CheckSession(_ context.Context, session string) (authboundary.SessionState, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.broken {
		return authboundary.SessionState{}, errors.New("PRIVATE-SESSION-SECRET")
	}
	for _, e := range b.records {
		if e.p.SessionID == session {
			return e.s, nil
		}
	}
	return authboundary.SessionState{}, errors.New("PRIVATE-UNKNOWN-SESSION")
}
func (b *backend) mutate(token string, f func(*entry)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.records[token]
	f(&e)
	b.records[token] = e
}
func (b *backend) fail(value bool) { b.mu.Lock(); defer b.mu.Unlock(); b.broken = value }
func fixture(t *testing.T) (*identityintegration.Stack, *backend) {
	t.Helper()
	now := time.Now().UTC()
	b := &backend{records: map[string]entry{}}
	for _, v := range []struct {
		token, id string
		role      marketplace.Role
	}{
		{"customer-a", "customer-a", marketplace.Customer}, {"customer-b", "customer-b", marketplace.Customer},
		{"worker-a", "worker-a", marketplace.Worker}, {"worker-b", "worker-b", marketplace.Worker},
		{"company-a", "company-a", marketplace.Company}, {"admin-a", "admin-a", marketplace.Admin},
	} {
		p := authboundary.Principal{Subject: v.id, Role: v.role, Issuer: "dev011-issuer", Audience: "dev011-audience", SessionID: "session-" + v.id, SessionVersion: 1, IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
		b.records[v.token] = entry{p: p, s: authboundary.SessionState{Subject: p.Subject, Role: p.Role, SessionVersion: 1}}
	}
	s, err := identityintegration.NewIsolatedStack(source{}, b, b, authboundary.Requirements{Issuer: "dev011-issuer", Audience: "dev011-audience", MaxAge: 2 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return s, b
}
func send(h http.Handler, method, path, token, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req = req.WithContext(context.WithValue(req.Context(), credentialKey{}, token))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}
func draft() string {
	return fmt.Sprintf(`{"category":"plumbing","description":"Repair the leaking kitchen water pipe","location_ref":"isolated-zone","scheduled_at":%q}`, time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
}
func create(t *testing.T, h http.Handler) string {
	t.Helper()
	w := send(h, "POST", "/v1/requests", "customer-a", draft(), nil)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || len(out.Data.ID) != 32 {
		t.Fatalf("invalid created id: %v", err)
	}
	return out.Data.ID
}
