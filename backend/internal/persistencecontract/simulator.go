// Package persistencecontract is an isolated DEV-016 in-memory transaction
// simulator. It does not open a database, implement production authorization,
// or register HTTP routes. Its contracts are candidates, not approved schemas.
package persistencecontract

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	ErrInvalid  = errors.New("invalid persistence operation")
	ErrConflict = errors.New("transaction conflict")
	ErrDenied   = errors.New("authorization denied")
	ErrNotFound = errors.New("request not found")
)

type Status string

const (
	Requested  Status = "requested"
	Quoted     Status = "quoted"
	Accepted   Status = "accepted"
	Assigned   Status = "assigned"
	InProgress Status = "in_progress"
	Completed  Status = "completed"
	Cancelled  Status = "cancelled"
)

type Action string

const (
	Quote    Action = "quote"
	Accept   Action = "accept"
	Assign   Action = "assign"
	Start    Action = "start"
	Complete Action = "complete"
	Cancel   Action = "cancel"
)

// Snapshot is an immutable-by-value snapshot exposed to an authorization
// callback. ActorID MUST come from trusted identity infrastructure upstream.
// This package itself neither verifies identity nor worker legal eligibility.
type Snapshot struct {
	RequestID          string
	CustomerID         string
	ProviderID         string
	AssignedProviderID string
	Status             Status
	Version            uint64
	AmountMinor        int64
}

type Command struct {
	RequestID       string
	ActorID         string
	Action          Action
	ExpectedVersion uint64
	IdempotencyKey  string
	AmountMinor     int64
}

type Event struct {
	Sequence  uint64
	RequestID string
	ActorID   string
	Action    Action
	Before    Status
	After     Status
	Version   uint64
}

type Outcome struct {
	Record   Snapshot
	Replayed bool
}

// Authorizer is required on EACH operation, including an idempotent replay.
// It is called while the simulator holds its transaction lock; production
// implementations must design their own deadlock-free transaction boundary.
// Do not use a permissive authorizer in a production application.
type Authorizer interface {
	Authorize(context.Context, Command, Snapshot) error
}

type storedOutcome struct {
	command Command
	outcome Outcome
}

// Simulator atomically commits state, event and deduplication result under
// one mutex. It is not a persistence adapter; a restart loses all state.
type Simulator struct {
	mu     sync.Mutex
	data   map[string]Snapshot
	events []Event
	dedup  map[string]storedOutcome
}

func validID(s string) bool {
	return s != "" && len(s) <= 256 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

func NewSimulator(seeds []Snapshot) (*Simulator, error) {
	s := &Simulator{data: make(map[string]Snapshot, len(seeds)), dedup: make(map[string]storedOutcome)}
	for _, v := range seeds {
		if !validID(v.RequestID) || !validID(v.CustomerID) || v.Status != Requested || v.Version != 1 || v.ProviderID != "" || v.AssignedProviderID != "" || v.AmountMinor != 0 {
			return nil, ErrInvalid
		}
		if _, exists := s.data[v.RequestID]; exists {
			return nil, ErrConflict
		}
		s.data[v.RequestID] = v
	}
	return s, nil
}

func validCommand(c Command) bool {
	if !validID(c.RequestID) || !validID(c.ActorID) || !validID(c.IdempotencyKey) || c.ExpectedVersion == 0 {
		return false
	}
	switch c.Action {
	case Quote, Accept, Assign, Start, Complete, Cancel:
	default:
		return false
	}
	if c.Action == Quote {
		return c.AmountMinor > 0 && c.AmountMinor <= 100_000_000_00
	}
	return c.AmountMinor == 0
}

func transition(v Snapshot, c Command) (Snapshot, error) {
	next := v
	switch c.Action {
	case Quote:
		if v.Status != Requested {
			return Snapshot{}, ErrConflict
		}
		next.Status, next.ProviderID, next.AmountMinor = Quoted, c.ActorID, c.AmountMinor
	case Accept:
		if v.Status != Quoted || v.ProviderID == "" || v.CustomerID != c.ActorID {
			return Snapshot{}, ErrConflict
		}
		next.Status = Accepted
	case Assign:
		if v.Status != Accepted || v.ProviderID == "" {
			return Snapshot{}, ErrConflict
		}
		next.Status, next.AssignedProviderID = Assigned, v.ProviderID
	case Start:
		if v.Status != Assigned || v.AssignedProviderID != c.ActorID {
			return Snapshot{}, ErrConflict
		}
		next.Status = InProgress
	case Complete:
		if v.Status != InProgress || v.AssignedProviderID != c.ActorID {
			return Snapshot{}, ErrConflict
		}
		next.Status = Completed
	case Cancel:
		switch v.Status {
		case Requested, Quoted, Accepted, Assigned:
		default:
			return Snapshot{}, ErrConflict
		}
		next.Status = Cancelled
	default:
		return Snapshot{}, ErrInvalid
	}
	next.Version++
	return next, nil
}

// Execute simulates an atomic transaction. Every request checks authorization
// using current state BEFORE it checks replay or attempts a transition.
// A denied, cancelled or conflicting operation never emits an event or writes.
func (s *Simulator) Execute(ctx context.Context, c Command, auth Authorizer) (Outcome, error) {
	if s == nil || auth == nil || ctx == nil || !validCommand(c) {
		return Outcome{}, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	old, ok := s.data[c.RequestID]
	if !ok {
		return Outcome{}, ErrNotFound
	}
	// Intentional test-only trust boundary: the authorizer must independently
	// establish session, role, membership, ownership and eligibility as applicable.
	if err := auth.Authorize(ctx, c, old); err != nil {
		return Outcome{}, ErrDenied
	}
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	key := c.ActorID + "\x00" + c.IdempotencyKey
	if prior, found := s.dedup[key]; found {
		if prior.command != c {
			return Outcome{}, ErrConflict
		}
		replay := prior.outcome
		replay.Replayed = true
		return replay, nil
	}
	if old.Version != c.ExpectedVersion {
		return Outcome{}, ErrConflict
	}
	next, err := transition(old, c)
	if err != nil {
		return Outcome{}, err
	}
	if err := ctx.Err(); err != nil {
		return Outcome{}, err
	}
	result := Outcome{Record: next}
	event := Event{Sequence: uint64(len(s.events) + 1), RequestID: c.RequestID, ActorID: c.ActorID, Action: c.Action, Before: old.Status, After: next.Status, Version: next.Version}
	s.data[c.RequestID] = next
	s.events = append(s.events, event)
	s.dedup[key] = storedOutcome{command: c, outcome: result}
	return result, nil
}

func (s *Simulator) Snapshot(id string) (Snapshot, error) {
	if s == nil {
		return Snapshot{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.data[id]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	return v, nil
}
func (s *Simulator) Events() []Event {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.events...)
}
