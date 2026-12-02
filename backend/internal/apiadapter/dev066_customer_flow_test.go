package apiadapter

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"qatar-maintenance/backend/internal/application"
	"qatar-maintenance/backend/internal/marketplace"
)

// All requests below use the isolated adapter and test-only trusted resolver.
// These tests must never register an endpoint in the production HTTP router.
func dev066Create(t *testing.T, a *Adapter, who *marketplace.Actor, description string) string {
	t.Helper()
	body, err := json.Marshal(application.RequestDraft{
		Category:    marketplace.Plumbing,
		Description: description,
		LocationRef: "dev066-test-zone",
		ScheduledAt: time.Now().Add(24 * time.Hour),
		PhotoRefs:   []string{"dev066-photo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := request(a, http.MethodPost, "/v1/requests", string(body), who, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", w.Code, w.Body.String())
	}
	var response struct {
		Data application.RequestView `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Data.ID) != 32 || response.Data.Status != marketplace.Requested || response.Data.CustomerID != who.ID {
		t.Fatalf("unexpected created request: %+v", response.Data)
	}
	return response.Data.ID
}

func dev066List(t *testing.T, a *Adapter, who *marketplace.Actor, headers map[string]string) []application.RequestView {
	t.Helper()
	w := request(a, http.MethodGet, "/v1/requests", "", who, headers)
	if w.Code != http.StatusOK {
		t.Fatalf("list failed: %d %s", w.Code, w.Body.String())
	}
	var response struct {
		Data []application.RequestView `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}

func TestDEV066MultiCustomerEndToEndIsolation(t *testing.T) {
	a := fixture(t)
	alice := actor("dev066-alice", marketplace.Customer)
	bob := actor("dev066-bob", marketplace.Customer)
	aliceID := dev066Create(t, a, alice, "Repair the leaking kitchen pipe")
	bobID := dev066Create(t, a, bob, "Repair the leaking bathroom pipe")

	for _, tc := range []struct {
		who        *marketplace.Actor
		own, other string
	}{
		{alice, aliceID, bobID},
		{bob, bobID, aliceID},
	} {
		mine := dev066List(t, a, tc.who, nil)
		if len(mine) != 1 || mine[0].ID != tc.own || mine[0].CustomerID != tc.who.ID {
			t.Fatalf("list isolation failure for %s: %+v", tc.who.ID, mine)
		}
		own := request(a, http.MethodGet, "/v1/requests/"+tc.own, "", tc.who, nil)
		if own.Code != http.StatusOK {
			t.Fatalf("owner cannot read request: %d", own.Code)
		}
		other := request(a, http.MethodGet, "/v1/requests/"+tc.other, "", tc.who, nil)
		if other.Code != http.StatusNotFound {
			t.Fatalf("other customer request leaked: %d", other.Code)
		}
	}

	spoof := map[string]string{"X-User-ID": alice.ID, "X-Role": "admin", "Authorization": "Bearer forged"}
	got := dev066List(t, a, bob, spoof)
	if len(got) != 1 || got[0].ID != bobID {
		t.Fatalf("spoofed headers changed trusted identity: %+v", got)
	}
	if w := request(a, http.MethodGet, "/v1/requests/"+aliceID, "", bob, spoof); w.Code != http.StatusNotFound {
		t.Fatalf("spoofed read allowed: %d", w.Code)
	}
}

func TestDEV066RejectedCreateDoesNotMutateStore(t *testing.T) {
	a := fixture(t)
	customer := actor("dev066-customer", marketplace.Customer)
	valid := application.RequestDraft{
		Category:    marketplace.Plumbing,
		Description: "Repair a leaking kitchen pipe",
		LocationRef: "dev066-test-zone",
		ScheduledAt: time.Now().Add(24 * time.Hour),
		PhotoRefs:   []string{"one-photo"},
	}
	cases := []struct {
		name   string
		change func(*application.RequestDraft)
	}{
		{"unknown category", func(d *application.RequestDraft) { d.Category = "unlisted" }},
		{"past schedule", func(d *application.RequestDraft) { d.ScheduledAt = time.Now().Add(-time.Hour) }},
		{"duplicate photo", func(d *application.RequestDraft) { d.PhotoRefs = []string{"same", "same"} }},
		{"too many photos", func(d *application.RequestDraft) { d.PhotoRefs = []string{"a", "b", "c", "d", "e", "f"} }},
		{"blank location", func(d *application.RequestDraft) { d.LocationRef = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid
			tc.change(&d)
			body, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			w := request(a, http.MethodPost, "/v1/requests", string(body), customer, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("invalid input accepted: %d %s", w.Code, w.Body.String())
			}
		})
	}
	for _, tc := range []struct {
		name    string
		who     *marketplace.Actor
		headers map[string]string
		want    int
	}{
		{"unauthenticated forged headers", nil, map[string]string{"X-User-ID": customer.ID, "X-Role": "customer"}, http.StatusUnauthorized},
		{"worker cannot create", actor("dev066-worker", marketplace.Worker), nil, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(valid)
			if err != nil {
				t.Fatal(err)
			}
			w := request(a, http.MethodPost, "/v1/requests", string(body), tc.who, tc.headers)
			if w.Code != tc.want {
				t.Fatalf("got %d want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
	if got := dev066List(t, a, customer, nil); len(got) != 0 {
		t.Fatalf("rejected create mutated store: %+v", got)
	}
}
