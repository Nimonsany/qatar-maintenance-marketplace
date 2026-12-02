package dev022persistence

import (
	"errors"
	"testing"
)

func TestSnapshotValidation(t *testing.T) {
	tests := []struct {
		name  string
		snap  BookingSnapshot
		valid bool
	}{
		{"requested", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 1, Status: Requested}, true},
		{"quoted", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 2, Status: Quoted, ProviderID: "w1", AmountMinor: 1500}, true},
		{"assigned", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 4, Status: Assigned, ProviderID: "w1", AssignedProviderID: "w1", AmountMinor: 1500}, true},
		{"missing version", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Status: Requested}, false},
		{"unknown status", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 1, Status: "unknown"}, false},
		{"bad reference", BookingSnapshot{RequestID: " r1 ", CustomerID: "c1", Version: 1, Status: Requested}, false},
		{"premature provider", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 1, Status: Requested, ProviderID: "w1"}, false},
		{"quote missing amount", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 2, Status: Quoted, ProviderID: "w1"}, false},
		{"wrong assignee", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 4, Status: Assigned, ProviderID: "w1", AssignedProviderID: "w2", AmountMinor: 1500}, false},
		{"negative amount", BookingSnapshot{RequestID: "r1", CustomerID: "c1", Version: 2, Status: Quoted, ProviderID: "w1", AmountMinor: -1}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSnapshot(tc.snap)
			if (err == nil) != tc.valid {
				t.Fatalf("got %v, valid=%v", err, tc.valid)
			}
			if !tc.valid && !errors.Is(err, ErrInvalid) {
				t.Fatalf("wrong error: %v", err)
			}
		})
	}
}

func TestIntentAndStatusValidation(t *testing.T) {
	if !ValidStatus(Cancelled) || ValidStatus("complete") {
		t.Fatal("status policy")
	}
	for _, in := range []MutationIntent{
		{},
		{RequestID: "request", ExpectedVersion: 0, IdempotencyKey: "one"},
		{RequestID: "request", ExpectedVersion: 1, IdempotencyKey: "x\n"},
	} {
		if !errors.Is(ValidateIntent(in), ErrInvalid) {
			t.Fatalf("allowed invalid intent: %+v", in)
		}
	}
	if err := ValidateIntent(MutationIntent{RequestID: "request", ExpectedVersion: 1, IdempotencyKey: "one"}); err != nil {
		t.Fatal(err)
	}
}
