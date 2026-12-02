// Package dev022persistence contains isolated, non-production schema planning
// contracts. Nothing in this package connects to a database or registers routes.
package dev022persistence

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalid = errors.New("invalid persistence draft")

type BookingStatus string

const (
	Requested  BookingStatus = "requested"
	Quoted     BookingStatus = "quoted"
	Accepted   BookingStatus = "accepted"
	Assigned   BookingStatus = "assigned"
	InProgress BookingStatus = "in_progress"
	Completed  BookingStatus = "completed"
	Cancelled  BookingStatus = "cancelled"
)

// BookingSnapshot is a proposed mapping envelope, not a database entity.
// Actor identity must be resolved by trusted server-side infrastructure.
type BookingSnapshot struct {
	RequestID          string
	CustomerID         string
	Status             BookingStatus
	Version            uint64
	ProviderID         string
	AssignedProviderID string
	AmountMinor        int64
}

// MutationIntent is transport-neutral. The authenticated actor deliberately
// does not appear here. It is not an authorization decision.
type MutationIntent struct {
	RequestID       string
	ExpectedVersion uint64
	IdempotencyKey  string
}

// TxCapabilities records non-negotiable semantics for a future adapter.
// This interface is documentation-only: it is not implemented or registered.
type TxCapabilities interface {
	AtomicBookingEventAndDedup() bool
	RecheckAuthorizationInsideTransaction() bool
	SerializeConflictingBookingTransitions() bool
	RevalidateSessionWithDefinedRevocationOrdering() bool
}

func validID(v string) bool {
	return v != "" && len(v) <= 256 && strings.TrimSpace(v) == v && !strings.ContainsAny(v, "\x00\r\n\t")
}

func ValidStatus(s BookingStatus) bool {
	switch s {
	case Requested, Quoted, Accepted, Assigned, InProgress, Completed, Cancelled:
		return true
	default:
		return false
	}
}

// ValidateSnapshot checks a proposed row representation without storing it.
// Quotation and assignment remain disabled in production until eligibility
// and request-discovery policies are separately approved.
func ValidateSnapshot(s BookingSnapshot) error {
	if !validID(s.RequestID) || !validID(s.CustomerID) || !ValidStatus(s.Status) || s.Version == 0 {
		return fmt.Errorf("%w: core booking fields", ErrInvalid)
	}
	if s.ProviderID != "" && !validID(s.ProviderID) {
		return fmt.Errorf("%w: provider ID", ErrInvalid)
	}
	if s.AssignedProviderID != "" && !validID(s.AssignedProviderID) {
		return fmt.Errorf("%w: assigned provider ID", ErrInvalid)
	}
	if s.AmountMinor < 0 || s.AmountMinor > 100_000_000_00 {
		return fmt.Errorf("%w: quote amount", ErrInvalid)
	}
	if s.Status == Requested && (s.ProviderID != "" || s.AssignedProviderID != "" || s.AmountMinor != 0) {
		return fmt.Errorf("%w: requested state", ErrInvalid)
	}
	if s.Status == Quoted || s.Status == Accepted || s.Status == Assigned || s.Status == InProgress || s.Status == Completed {
		if s.ProviderID == "" || s.AmountMinor == 0 {
			return fmt.Errorf("%w: missing quotation", ErrInvalid)
		}
	}
	if s.Status == Assigned || s.Status == InProgress || s.Status == Completed {
		if s.AssignedProviderID == "" || s.AssignedProviderID != s.ProviderID {
			return fmt.Errorf("%w: assignment mismatch", ErrInvalid)
		}
	}
	return nil
}

func ValidateIntent(in MutationIntent) error {
	if !validID(in.RequestID) || in.ExpectedVersion == 0 || !validID(in.IdempotencyKey) {
		return fmt.Errorf("%w: transaction intent", ErrInvalid)
	}
	return nil
}
