package dev020regression

import (
	"context"
	"errors"
	"qatar-maintenance/backend/internal/marketplace"
	"qatar-maintenance/backend/internal/persistencecontract"
	"qatar-maintenance/backend/internal/transactionbridge"
	"reflect"
	"testing"
)

func TestT01IdentityRoleAndOwnershipMatrix(t *testing.T) {
	tests := []struct {
		name    string
		actor   marketplace.Actor
		allowed bool
	}{
		{"owner", marketplace.Actor{ID: "customer-one", Role: marketplace.Customer}, true},
		{"other-customer", marketplace.Actor{ID: "customer-two", Role: marketplace.Customer}, false},
		{"worker-masquerading-as-owner", marketplace.Actor{ID: "customer-one", Role: marketplace.Worker}, false},
		{"unknown-role", marketplace.Actor{ID: "customer-one", Role: "superuser"}, false},
		{"bad-identifier", marketplace.Actor{ID: " customer-one ", Role: marketplace.Customer}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sim, id, _, bridge := requestFixture(t)
			id.change(tt.actor, false)
			_, err := bridge.Execute(context.Background(), cancel("t01"))
			if (err == nil) != tt.allowed {
				t.Fatalf("actor=%+v err=%v", tt.actor, err)
			}
			if tt.allowed {
				assertSnapshot(t, sim, persistencecontract.Cancelled, 2, 1)
			} else {
				if !errors.Is(err, persistencecontract.ErrDenied) {
					t.Fatalf("unexpected denial: %v", err)
				}
				assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
			}
		})
	}
}
func TestT01IntentCannotCarryClientActor(t *testing.T) {
	typ := reflect.TypeOf(transactionbridge.Intent{})
	for _, field := range []string{"ActorID", "Role", "CompanyID", "CustomerID", "ProviderID"} {
		if _, present := typ.FieldByName(field); present {
			t.Fatalf("untrusted identity field exposed: %s", field)
		}
	}
	sim, id, _, bridge := requestFixture(t)
	id.change(marketplace.Actor{ID: "worker-one", Role: marketplace.Worker}, false)
	_, err := bridge.Execute(context.Background(), transactionbridge.Intent{RequestID: "req-one", Action: persistencecontract.Quote, ExpectedVersion: 1, IdempotencyKey: "quote", AmountMinor: 1500})
	if !errors.Is(err, persistencecontract.ErrDenied) {
		t.Fatalf("quote gate was bypassed: %v", err)
	}
	assertSnapshot(t, sim, persistencecontract.Requested, 1, 0)
}
