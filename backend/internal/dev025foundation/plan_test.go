package dev025foundation

import (
	"errors"
	"strings"
	"testing"
)

func goodRolePlan() RolePlan {
	return RolePlan{Database: DevelopmentDatabase, Application: ApplicationRole, Migrator: MigrationRole}
}

func TestDedicatedRolesAndNoClusterPrivileges(t *testing.T) {
	if err := ValidateRolePlan(goodRolePlan()); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*RolePlan)
	}{
		{"wrong database", func(p *RolePlan) { p.Database = "postgres" }},
		{"wrong application", func(p *RolePlan) { p.Application = "postgres" }},
		{"same role", func(p *RolePlan) { p.Migrator = ApplicationRole }},
		{"app create db", func(p *RolePlan) { p.ApplicationCanCreateDB = true }},
		{"app create role", func(p *RolePlan) { p.ApplicationCanCreateRole = true }},
		{"app create schema", func(p *RolePlan) { p.ApplicationCanCreateSchema = true }},
		{"migration superuser", func(p *RolePlan) { p.MigrationIsSuperuser = true }},
		{"migration cluster privilege", func(p *RolePlan) { p.MigrationHasClusterWidePrivileges = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := goodRolePlan()
			tc.mutate(&p)
			if !errors.Is(ValidateRolePlan(p), ErrInvalid) {
				t.Fatal("accepted unsafe role plan")
			}
		})
	}
}

func TestBuildGatesFailClosed(t *testing.T) {
	err := CheckBuildGates(ApprovalGates{})
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("default allowed: %v", err)
	}
	if !strings.Contains(err.Error(), "revocation ordering") || !strings.Contains(err.Error(), "migration execution approval") {
		t.Fatal("missing blockers")
	}
	full := ApprovalGates{true, true, true, true, true, true, true, true, true}
	if err := CheckBuildGates(full); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*ApprovalGates)
	}{
		{"creation", func(g *ApprovalGates) { g.OwnerApprovedDatabaseCreation = false }},
		{"roles", func(g *ApprovalGates) { g.OwnerApprovedRoleCreation = false }},
		{"migrations", func(g *ApprovalGates) { g.OwnerApprovedMigrationExecution = false }},
		{"isolation", func(g *ApprovalGates) { g.IsolationVerified = false }},
		{"schema review", func(g *ApprovalGates) { g.DraftSQLSecurityReviewed = false }},
		{"revocation", func(g *ApprovalGates) { g.SessionRevocationOrderingDefined = false }},
		{"eligibility", func(g *ApprovalGates) { g.WorkerEligibilityAndQuotePolicyApproved = false }},
		{"restore", func(g *ApprovalGates) { g.RestoreRehearsed = false }},
		{"rollback", func(g *ApprovalGates) { g.RollbackReviewed = false }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := full
			tc.mutate(&g)
			if !errors.Is(CheckBuildGates(g), ErrNotReady) {
				t.Fatal("gate bypass")
			}
		})
	}
}

func TestDraftSQLLabels(t *testing.T) {
	if err := DraftSQLLabel("000001_booking.draft.sql"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "000001_booking.up.sql", "../x.draft.sql", "/tmp/a.draft.sql", "x\\a.draft.sql"} {
		if !errors.Is(DraftSQLLabel(name), ErrInvalid) {
			t.Errorf("unexpected acceptance %q", name)
		}
	}
}
