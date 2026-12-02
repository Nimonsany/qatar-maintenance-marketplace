package dev020regression

import (
	"context"
	"errors"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
	"qatar-maintenance/backend/internal/transactionbridge"
	"strings"
	"testing"
)

func TestT05MembershipBackendFailureSanitizesAndFailsClosed(t *testing.T) {
	sim, _, members, bridge := assignedFixture(t)
	members.set(true, true)
	_, err := bridge.Execute(context.Background(), start("backend-failed"))
	if !errors.Is(err, persistencecontract.ErrDenied) || strings.Contains(err.Error(), "PRIVATE_") {
		t.Fatalf("leaked membership failure: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Assigned, 4, 3)
}
func TestT05MisconfigurationUnknownActionAndInvalidReference(t *testing.T) {
	sim, id, _, bridge := requestFixture(t)
	for _, bad := range []transactionbridge.Intent{
		{RequestID: "req-one", Action: "unknown", ExpectedVersion: 1, IdempotencyKey: "x"},
		{RequestID: "req-one", Action: persistencecontract.Cancel, ExpectedVersion: 1, IdempotencyKey: "bad\nkey"},
		{RequestID: "does-not-exist", Action: persistencecontract.Cancel, ExpectedVersion: 1, IdempotencyKey: "x"},
	} {
		if _, err := bridge.Execute(context.Background(), bad); err == nil {
			t.Fatalf("bad request accepted: %+v", bad)
		}
	}
	var nilBridge *transactionbridge.Bridge
	if _, err := nilBridge.Execute(context.Background(), cancel("x")); !errors.Is(err, transactionbridge.ErrConfiguration) {
		t.Fatalf("nil bridge: %v", err)
	}
	id.change(marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, true)
	if _, err := bridge.Execute(context.Background(), cancel("x")); !errors.Is(err, persistencecontract.ErrDenied) || strings.Contains(err.Error(), "PRIVATE_") {
		t.Fatalf("private session failure: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
}
func TestT05CompanyMembershipRemovalAfterCommitDeniesReplay(t *testing.T) {
	sim, _, members, bridge := assignedFixture(t)
	first, err := bridge.Execute(context.Background(), start("persisted-start"))
	if err != nil || first.Record.Status != persistencecontract.InProgress {
		t.Fatalf("start result: %+v %v", first, err)
	}
	members.set(false, false)
	if _, err = bridge.Execute(context.Background(), start("persisted-start")); !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("revoked membership replay: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.InProgress, 5, 4)
}
