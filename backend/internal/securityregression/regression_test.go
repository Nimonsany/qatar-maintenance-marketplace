package securityregression

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSpoofedHeadersCannotAuthenticateOrEscalate(t *testing.T) {
	s, _ := fixture(t)
	badHeaders := map[string]string{"X-User-ID": "admin-a", "X-Role": "admin", "Authorization": "Bearer admin-a", "X-Forwarded-User": "admin-a"}
	for _, tc := range []struct{ method, path, body string }{{"GET", "/v1/requests", ""}, {"POST", "/v1/requests", draft()}} {
		w := send(s.Handler, tc.method, tc.path, "", tc.body, badHeaders)
		if w.Code != 401 {
			t.Fatalf("spoof headers authorized: %s %d", tc.path, w.Code)
		}
	}
	w := send(s.Handler, "POST", "/v1/requests", "customer-a", draft(), badHeaders)
	if w.Code != 201 {
		t.Fatalf("headers damaged legitimate identity: %d", w.Code)
	}
	id := create(t, s.Handler)
	w = send(s.Handler, "POST", "/v1/requests/"+id+"/assign", "worker-a", "", badHeaders)
	if w.Code != 403 {
		t.Fatalf("worker gained admin action via headers: %d", w.Code)
	}
}
func TestUnauthorizedMutationsDoNotChangeRequest(t *testing.T) {
	s, _ := fixture(t)
	id := create(t, s.Handler)
	path := "/v1/requests/" + id
	attempts := []struct {
		token, suffix, body string
		want                int
	}{
		{"customer-b", "/cancel", "", 404},
		{"customer-b", "/accept", "", 404},
		{"worker-b", "/start", "", 404},
		{"worker-a", "/assign", "", 403},
		{"admin-a", "/quote", `{"amount_minor":500}`, 403},
		{"customer-a", "/quote", `{"amount_minor":500}`, 403},
	}
	for _, v := range attempts {
		w := send(s.Handler, "POST", path+v.suffix, v.token, v.body, nil)
		if w.Code != v.want {
			t.Fatalf("unauthorized %s/%s: got %d want %d", v.token, v.suffix, w.Code, v.want)
		}
	}
	w := send(s.Handler, "GET", path, "customer-a", "", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"requested"`) {
		t.Fatalf("unauthorized operations mutated request: %d %s", w.Code, w.Body.String())
	}
	w = send(s.Handler, "GET", path, "customer-b", "", nil)
	if w.Code != 404 {
		t.Fatalf("cross-account request visible: %d", w.Code)
	}
	w = send(s.Handler, "GET", "/v1/requests", "customer-b", "", nil)
	if w.Code != 200 || strings.Contains(w.Body.String(), id) {
		t.Fatalf("cross-account list leakage: %d", w.Code)
	}
}
func TestRevocationRoleVersionAndSessionFailureDenyAccess(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*entry)
	}{
		{"revoked", func(e *entry) { e.s.Revoked = true }},
		{"role-change", func(e *entry) { e.s.Role = "admin" }},
		{"version-change", func(e *entry) { e.s.SessionVersion++ }},
		{"subject-change", func(e *entry) { e.s.Subject = "different" }},
		{"expired", func(e *entry) { e.p.ExpiresAt = time.Now().Add(-time.Second) }},
		{"wrong-audience", func(e *entry) { e.p.Audience = "other" }},
		{"wrong-issuer", func(e *entry) { e.p.Issuer = "other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, b := fixture(t)
			id := create(t, s.Handler)
			b.mutate("customer-a", tc.change)
			w := send(s.Handler, "GET", "/v1/requests/"+id, "customer-a", "", nil)
			if w.Code != 401 {
				t.Fatalf("invalid session accepted: %d", w.Code)
			}
		})
	}
	s, b := fixture(t)
	b.fail(true)
	w := send(s.Handler, "GET", "/v1/requests", "customer-a", "", nil)
	if w.Code != 401 || strings.Contains(w.Body.String(), "PRIVATE-") {
		t.Fatalf("backend failure not sanitized: %d %s", w.Code, w.Body.String())
	}
}
func TestConcurrentRevocationAndDuplicateQuote(t *testing.T) {
	s, b := fixture(t)
	id := create(t, s.Handler)
	path := "/v1/requests/" + id
	const n = 40
	var wg sync.WaitGroup
	out := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := send(s.Handler, "POST", path+"/quote", "worker-a", `{"amount_minor":1500}`, nil)
			out <- w.Code
		}()
	}
	wg.Wait()
	close(out)
	success := 0
	for code := range out {
		if code == 200 {
			success++
		} else if code != 409 {
			t.Errorf("unexpected quote status: %d", code)
		}
	}
	if success != 1 {
		t.Fatalf("successful quotes: %d (want 1)", success)
	}
	b.mutate("worker-a", func(e *entry) { e.s.Revoked = true })
	var wg2 sync.WaitGroup
	for i := 0; i < n; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			w := send(s.Handler, "GET", path, "worker-a", "", nil)
			if w.Code != 401 {
				t.Errorf("revoked concurrent access: %d", w.Code)
			}
		}()
	}
	wg2.Wait()
}
func TestMalformedInputsAndSafeResponses(t *testing.T) {
	s, _ := fixture(t)
	for _, input := range []string{`{"category":"plumbing","category":"painting"}`, `{"unknown":"value"}`, `[]`, strings.Repeat(" ", 17000)} {
		w := send(s.Handler, "POST", "/v1/requests", "customer-a", input, nil)
		if w.Code != 400 {
			t.Fatalf("malformed payload accepted: %d", w.Code)
		}
	}
	w := send(s.Handler, "GET", "/v1/requests", "invalid-credential", "", map[string]string{"X-Role": "admin"})
	if w.Code != 401 || strings.Contains(w.Body.String(), "invalid-credential") {
		t.Fatalf("unsafe auth error: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing defensive response headers")
	}
}
