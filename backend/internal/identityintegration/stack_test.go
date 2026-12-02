package identityintegration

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
	"qatar-maintenance/backend/internal/marketplace"
)

type identityKey struct{}

// All credential and verifier fixtures exist only in _test.go.
type testCredentialSource struct{}

func (testCredentialSource) Credential(ctx context.Context) (string, error) {
	credential, ok := ctx.Value(identityKey{}).(string)
	if !ok || credential == "" {
		return "", errors.New("missing trusted test credential")
	}
	return credential, nil
}

type sessionRecord struct {
	principal authboundary.Principal
	state     authboundary.SessionState
}

type testIdentityBackend struct {
	mu      sync.RWMutex
	records map[string]sessionRecord
	failed  bool
}

func (b *testIdentityBackend) Verify(_ context.Context, token string) (authboundary.Principal, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.failed {
		return authboundary.Principal{}, errors.New("sensitive verifier failure")
	}
	record, ok := b.records[token]
	if !ok {
		return authboundary.Principal{}, errors.New("bad credential")
	}
	return record.principal, nil
}
func (b *testIdentityBackend) CheckSession(_ context.Context, session string) (authboundary.SessionState, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.failed {
		return authboundary.SessionState{}, errors.New("sensitive session store failure")
	}
	for _, record := range b.records {
		if record.principal.SessionID == session {
			return record.state, nil
		}
	}
	return authboundary.SessionState{}, errors.New("session unavailable")
}
func (b *testIdentityBackend) change(token string, f func(*sessionRecord)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := b.records[token]
	f(&r)
	b.records[token] = r
}
func (b *testIdentityBackend) setFailure(f bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failed = f
}

func newFixture(t *testing.T) (*Stack, *testIdentityBackend) {
	t.Helper()
	now := time.Now().UTC()
	backend := &testIdentityBackend{records: make(map[string]sessionRecord)}
	for _, info := range []struct {
		token, subject string
		role           marketplace.Role
	}{
		{"test-customer-one", "customer-one", marketplace.Customer},
		{"test-customer-two", "customer-two", marketplace.Customer},
		{"test-worker-one", "worker-one", marketplace.Worker},
		{"test-worker-two", "worker-two", marketplace.Worker},
		{"test-admin-one", "admin-one", marketplace.Admin},
	} {
		p := authboundary.Principal{
			Subject: info.subject, Role: info.role, Issuer: "isolated-test-issuer",
			Audience: "isolated-test-audience", SessionID: "session-" + info.subject,
			SessionVersion: 1, IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		}
		backend.records[info.token] = sessionRecord{
			principal: p,
			state:     authboundary.SessionState{Subject: p.Subject, Role: p.Role, SessionVersion: p.SessionVersion},
		}
	}
	stack, err := NewIsolatedStack(testCredentialSource{}, backend, backend, authboundary.Requirements{
		Issuer: "isolated-test-issuer", Audience: "isolated-test-audience", MaxAge: 2 * time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	return stack, backend
}

func call(handler http.Handler, method, path, credential, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	// This key is private to tests: it models a trusted upstream credential
	// source and is never populated from HTTP request headers.
	if credential != "" {
		req = req.WithContext(context.WithValue(req.Context(), identityKey{}, credential))
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
func draft() string {
	return fmt.Sprintf(`{"category":"plumbing","description":"Repair leaking pipe in kitchen","location_ref":"test-only-zone","scheduled_at":%q}`, time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano))
}
func createRequest(t *testing.T, stack *Stack) string {
	t.Helper()
	rec := call(stack.Handler, "POST", "/v1/requests", "test-customer-one", draft(), nil)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data.ID) != 32 {
		t.Fatalf("invalid request id %q", out.Data.ID)
	}
	return out.Data.ID
}
func TestFullIntegrationFlowAndIsolation(t *testing.T) {
	stack, _ := newFixture(t)
	id := createRequest(t, stack)
	path := "/v1/requests/" + id
	for _, tc := range []struct {
		name, method, path, token, body string
		want                            int
	}{
		{"missing identity", "GET", path, "", "", 401},
		{"other customer", "GET", path, "test-customer-two", "", 404},
		{"worker without quote", "GET", path, "test-worker-two", "", 404},
		{"provider quote", "POST", path + "/quote", "test-worker-one", `{"amount_minor":1250}`, 200},
		{"wrong owner accept", "POST", path + "/accept", "test-customer-two", "", 404},
		{"customer accept", "POST", path + "/accept", "test-customer-one", "", 200},
		{"worker cannot assign", "POST", path + "/assign", "test-worker-one", "", 403},
		{"admin assign", "POST", path + "/assign", "test-admin-one", "", 200},
		{"wrong worker start", "POST", path + "/start", "test-worker-two", "", 404},
		{"worker starts", "POST", path + "/start", "test-worker-one", "", 200},
		{"worker completes", "POST", path + "/complete", "test-worker-one", "", 200},
		{"cannot cancel completion", "POST", path + "/cancel", "test-admin-one", "", 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(stack.Handler, tc.method, tc.path, tc.token, tc.body, nil)
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d body %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
func TestSpoofingAndCredentialFailures(t *testing.T) {
	stack, backend := newFixture(t)
	headers := map[string]string{"X-User-ID": "admin-one", "X-Role": "admin", "Authorization": "Bearer test-admin-one"}
	rec := call(stack.Handler, "POST", "/v1/requests", "", draft(), headers)
	if rec.Code != 401 {
		t.Fatalf("spoofed headers accepted: %d", rec.Code)
	}
	rec = call(stack.Handler, "GET", "/v1/requests", "forged-test-token", "", headers)
	if rec.Code != 401 {
		t.Fatalf("forged credential accepted: %d", rec.Code)
	}
	backend.setFailure(true)
	rec = call(stack.Handler, "GET", "/v1/requests", "test-customer-one", "", nil)
	if rec.Code != 401 || strings.Contains(rec.Body.String(), "sensitive") {
		t.Fatalf("failure not sanitized: %d %s", rec.Code, rec.Body.String())
	}
}
func TestSessionRevocationRoleChangeAndExpiry(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*sessionRecord)
	}{
		{"revoked", func(r *sessionRecord) { r.state.Revoked = true }},
		{"role changed", func(r *sessionRecord) { r.state.Role = marketplace.Admin }},
		{"version changed", func(r *sessionRecord) { r.state.SessionVersion++ }},
		{"subject changed", func(r *sessionRecord) { r.state.Subject = "someone-else" }},
		{"expired", func(r *sessionRecord) { r.principal.ExpiresAt = time.Now().Add(-time.Second) }},
		{"wrong audience", func(r *sessionRecord) { r.principal.Audience = "other" }},
		{"wrong issuer", func(r *sessionRecord) { r.principal.Issuer = "other" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stack, backend := newFixture(t)
			rec := call(stack.Handler, "GET", "/v1/requests", "test-customer-one", "", nil)
			if rec.Code != 200 {
				t.Fatalf("valid credential denied: %d", rec.Code)
			}
			backend.change("test-customer-one", tc.modify)
			rec = call(stack.Handler, "GET", "/v1/requests", "test-customer-one", "", nil)
			if rec.Code != 401 {
				t.Fatalf("identity change accepted: %d %s", rec.Code, rec.Body.String())
			}
		})
	}
}
func TestConcurrentQuoteAndSessionSafety(t *testing.T) {
	stack, backend := newFixture(t)
	id := createRequest(t, stack)
	const n = 32
	var wg sync.WaitGroup
	out := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := call(stack.Handler, "POST", "/v1/requests/"+id+"/quote", "test-worker-one", `{"amount_minor":500}`, nil)
			out <- rec.Code
		}()
	}
	wg.Wait()
	close(out)
	count := 0
	for code := range out {
		if code == 200 {
			count++
		} else if code != 409 {
			t.Fatalf("unexpected status %d", code)
		}
	}
	if count != 1 {
		t.Fatalf("successful quotes = %d", count)
	}
	backend.change("test-worker-one", func(r *sessionRecord) { r.state.Revoked = true })
	var wg2 sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			rec := call(stack.Handler, "GET", "/v1/requests/"+id, "test-worker-one", "", nil)
			if rec.Code != 401 {
				t.Errorf("revoked session accepted: %d", rec.Code)
			}
		}()
	}
	wg2.Wait()
}
func TestFailClosedConstruction(t *testing.T) {
	_, err := NewIsolatedStack(nil, nil, nil, authboundary.Requirements{})
	if !errors.Is(err, ErrConfiguration) {
		t.Fatalf("missing deps: %v", err)
	}
}
