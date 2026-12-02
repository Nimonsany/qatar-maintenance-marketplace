package persistencecontract

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

type authorizerFunc func(context.Context, Command, Snapshot) error

func (f authorizerFunc) Authorize(ctx context.Context, c Command, v Snapshot) error {
	return f(ctx, c, v)
}

var trusted = authorizerFunc(func(_ context.Context, c Command, v Snapshot) error {
	switch c.Action {
	case Quote:
		if c.ActorID == "worker-a" {
			return nil
		}
	case Accept:
		if c.ActorID == v.CustomerID {
			return nil
		}
	case Assign:
		if c.ActorID == "admin-a" {
			return nil
		}
	case Start, Complete:
		if c.ActorID == v.AssignedProviderID {
			return nil
		}
	case Cancel:
		if c.ActorID == v.CustomerID || c.ActorID == "admin-a" {
			return nil
		}
	}
	return ErrDenied
})

func fixture(t *testing.T) *Simulator {
	t.Helper()
	s, err := NewSimulator([]Snapshot{{RequestID: "req-a", CustomerID: "customer-a", Status: Requested, Version: 1}})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func cmd(action Action, who string, version uint64, key string) Command {
	c := Command{RequestID: "req-a", ActorID: who, Action: action, ExpectedVersion: version, IdempotencyKey: key}
	if action == Quote {
		c.AmountMinor = 1500
	}
	return c
}
func must(t *testing.T, s *Simulator, c Command) Outcome {
	t.Helper()
	v, err := s.Execute(context.Background(), c, trusted)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func TestLifecycleAndAuditAtomicity(t *testing.T) {
	s := fixture(t)
	steps := []struct {
		a      Action
		who    string
		status Status
	}{
		{Quote, "worker-a", Quoted}, {Accept, "customer-a", Accepted}, {Assign, "admin-a", Assigned},
		{Start, "worker-a", InProgress}, {Complete, "worker-a", Completed},
	}
	for i, step := range steps {
		result := must(t, s, cmd(step.a, step.who, uint64(i+1), string(step.a)))
		if result.Record.Status != step.status || result.Record.Version != uint64(i+2) {
			t.Fatalf("unexpected transition: %+v", result)
		}
	}
	if events := s.Events(); len(events) != 5 || events[4].Sequence != 5 {
		t.Fatalf("audit mismatch: %+v", events)
	}
	if _, err := s.Execute(context.Background(), cmd(Cancel, "customer-a", 6, "late"), trusted); !errors.Is(err, ErrConflict) {
		t.Fatalf("late cancel: %v", err)
	}
	if len(s.Events()) != 5 {
		t.Fatal("failed transition emitted event")
	}
}
func TestDeniedAndCancelledWritesAreAtomic(t *testing.T) {
	s := fixture(t)
	deny := cmd(Cancel, "customer-b", 1, "deny")
	if _, err := s.Execute(context.Background(), deny, trusted); !errors.Is(err, ErrDenied) {
		t.Fatalf("permission: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Execute(ctx, cmd(Quote, "worker-a", 1, "cancelled"), trusted); !errors.Is(err, context.Canceled) {
		t.Fatalf("context: %v", err)
	}
	v, _ := s.Snapshot("req-a")
	if v.Status != Requested || v.Version != 1 || len(s.Events()) != 0 {
		t.Fatal("failed operation mutated state")
	}
}
func TestIdempotencyReplayConflictAndCurrentAuthorization(t *testing.T) {
	s := fixture(t)
	c := cmd(Quote, "worker-a", 1, "key-1")
	a := must(t, s, c)
	b, err := s.Execute(context.Background(), c, trusted)
	if err != nil || !b.Replayed || b.Record != a.Record {
		t.Fatalf("replay: %+v %v", b, err)
	}
	different := c
	different.AmountMinor = 2000
	if _, err = s.Execute(context.Background(), different, trusted); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed payload: %v", err)
	}
	revoked := authorizerFunc(func(context.Context, Command, Snapshot) error { return ErrDenied })
	if _, err = s.Execute(context.Background(), c, revoked); !errors.Is(err, ErrDenied) {
		t.Fatalf("replayed revoked credential: %v", err)
	}
	if len(s.Events()) != 1 {
		t.Fatal("replay emitted duplicate event")
	}
}
func TestConcurrentSingleWinner(t *testing.T) {
	s := fixture(t)
	const n = 40
	var wg sync.WaitGroup
	var ok, conflicts atomic.Int64
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Execute(context.Background(), cmd(Quote, "worker-a", 1, "key-concurrent-"+strconvI(i)), trusted)
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ErrConflict):
				conflicts.Add(1)
			default:
				t.Errorf("unexpected: %v", err)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 1 || conflicts.Load() != n-1 || len(s.Events()) != 1 {
		t.Fatalf("winners %d conflicts %d", ok.Load(), conflicts.Load())
	}
}
func strconvI(i int) string { return string(rune('A' + i)) }
func TestRevocationBetweenOperations(t *testing.T) {
	s := fixture(t)
	var revoked atomic.Bool
	checked := authorizerFunc(func(_ context.Context, c Command, v Snapshot) error {
		if revoked.Load() {
			return ErrDenied
		}
		return trusted.Authorize(context.Background(), c, v)
	})
	c := cmd(Quote, "worker-a", 1, "quote-key")
	if _, err := s.Execute(context.Background(), c, checked); err != nil {
		t.Fatal(err)
	}
	revoked.Store(true)
	if _, err := s.Execute(context.Background(), c, checked); !errors.Is(err, ErrDenied) {
		t.Fatalf("replay bypass: %v", err)
	}
	if len(s.Events()) != 1 {
		t.Fatal("revocation failure modified audit")
	}
}
func TestUntrustedAuthorizerNeverDefaulted(t *testing.T) {
	s := fixture(t)
	if _, err := s.Execute(context.Background(), cmd(Quote, "worker-a", 1, "none"), nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing authorizer: %v", err)
	}
	if _, err := s.Execute(context.Background(), Command{}, trusted); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid command: %v", err)
	}
	if _, err := NewSimulator([]Snapshot{{RequestID: "req-a", CustomerID: "customer-a", Status: Quoted, Version: 1}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad seed: %v", err)
	}
}
