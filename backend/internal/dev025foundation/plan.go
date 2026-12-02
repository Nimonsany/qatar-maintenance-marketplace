// Package dev025foundation contains isolated planning-only validation contracts.
// It does not connect to PostgreSQL, authorize migrations or register routes.
package dev025foundation

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotReady = errors.New("DEV-025 database build gate not satisfied")
var ErrInvalid = errors.New("DEV-025 invalid foundation plan")

const (
	DevelopmentDatabase = "qmm_dev"
	ApplicationRole     = "qmm_app"
	MigrationRole       = "qmm_migrator"
)

type RolePlan struct {
	Database                          string
	Application                       string
	Migrator                          string
	ApplicationCanCreateDB            bool
	ApplicationCanCreateRole          bool
	ApplicationCanCreateSchema        bool
	MigrationIsSuperuser              bool
	MigrationHasClusterWidePrivileges bool
}

// ValidateRolePlan checks names and least-privilege intent only. It does not
// grant permissions or imply existing roles are isolated or configured.
func ValidateRolePlan(p RolePlan) error {
	if p.Database != DevelopmentDatabase || p.Application != ApplicationRole || p.Migrator != MigrationRole ||
		p.Application == p.Migrator || p.ApplicationCanCreateDB || p.ApplicationCanCreateRole ||
		p.ApplicationCanCreateSchema || p.MigrationIsSuperuser || p.MigrationHasClusterWidePrivileges {
		return ErrInvalid
	}
	return nil
}

type ApprovalGates struct {
	OwnerApprovedDatabaseCreation           bool
	OwnerApprovedRoleCreation               bool
	OwnerApprovedMigrationExecution         bool
	IsolationVerified                       bool
	DraftSQLSecurityReviewed                bool
	SessionRevocationOrderingDefined        bool
	WorkerEligibilityAndQuotePolicyApproved bool
	RestoreRehearsed                        bool
	RollbackReviewed                        bool
}

// CheckBuildGates deliberately fails closed for every unapproved prerequisite.
// This is NOT an authorization system; actual execution requires a new owner
// approval and a separate safe local script, neither provided in this package.
func CheckBuildGates(g ApprovalGates) error {
	missing := make([]string, 0, 9)
	flags := []struct {
		name   string
		passed bool
	}{
		{"database creation approval", g.OwnerApprovedDatabaseCreation},
		{"role creation approval", g.OwnerApprovedRoleCreation},
		{"migration execution approval", g.OwnerApprovedMigrationExecution},
		{"isolation verification", g.IsolationVerified},
		{"SQL security review", g.DraftSQLSecurityReviewed},
		{"revocation ordering", g.SessionRevocationOrderingDefined},
		{"worker eligibility and quotation policy", g.WorkerEligibilityAndQuotePolicyApproved},
		{"backup restore rehearsal", g.RestoreRehearsed},
		{"rollback review", g.RollbackReviewed},
	}
	for _, f := range flags {
		if !f.passed {
			missing = append(missing, f.name)
		}
	}
	if len(missing) != 0 {
		return fmt.Errorf("%w: %s", ErrNotReady, strings.Join(missing, ", "))
	}
	return nil
}

// DraftSQLLabel prevents accidental labeling of an executable migration.
func DraftSQLLabel(name string) error {
	if name == "" || strings.ContainsAny(name, "\\/\x00\n\r") ||
		!strings.HasSuffix(name, ".draft.sql") {
		return ErrInvalid
	}
	return nil
}
