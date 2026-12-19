package domain

import "time"

// TenantState is the lifecycle state of a tenant (managed SOC / RL08 section
// 2).
//
// Happy path: ACTIVE -> SUSPENDED -> OFFBOARDING -> EXPORTED -> DELETED, with
// OFFBOARDING also reachable directly from ACTIVE. SUSPENDED is SOC-side only:
// SOC access is paused while the tenant's appliance keeps protecting locally
// (ADR-0009).
type TenantState string

const (
	TenantStateActive      TenantState = "ACTIVE"
	TenantStateSuspended   TenantState = "SUSPENDED"
	TenantStateOffboarding TenantState = "OFFBOARDING"
	TenantStateExported    TenantState = "EXPORTED"
	TenantStateDeleted     TenantState = "DELETED"
)

// TenantRecord is one tenant record (managed SOC / RL08 section 2).
// CreatedAt and UpdatedAt are supplied by the caller, never read from a clock
// here.
type TenantRecord struct {
	TenantID    string
	DisplayName string
	State       TenantState
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// WithState returns a copy of this record with the given state and updated-at
// instant.
func (r TenantRecord) WithState(newState TenantState, newUpdatedAt time.Time) TenantRecord {
	r.State = newState
	r.UpdatedAt = newUpdatedAt
	return r
}

// ApplianceBinding is one appliance-to-tenant binding (managed SOC / RL08
// section 2). BoundAt is supplied by the caller.
//
// CredentialRef is a vault reference name for the appliance's unique
// credential, never a secret value (RULES S1).
type ApplianceBinding struct {
	TenantID      string
	ApplianceID   string
	CredentialRef string
	BoundAt       time.Time
}

// TenantStore is the tenant and appliance-binding record store port (managed
// SOC / RL08 section 2).
//
// Implementations preserve insertion order: list queries return records in
// first-insertion order, SaveTenant/SaveBinding replace existing records in
// place, and deleting a binding then saving it again places it at the end.
// Lookups are exact and a blank id matches nothing (fail-closed).
type TenantStore interface {
	// FindTenant returns the tenant stored under tenantID.
	FindTenant(tenantID string) (TenantRecord, bool, error)

	// SaveTenant inserts record under its tenant id, or replaces the tenant
	// already stored under that id in place, and returns it.
	SaveTenant(record TenantRecord) (TenantRecord, error)

	// FindBindingByApplianceID returns the binding stored under applianceID.
	FindBindingByApplianceID(applianceID string) (ApplianceBinding, bool, error)

	// SaveBinding inserts binding under its appliance id, or replaces the
	// binding already stored under that id in place, and returns it.
	SaveBinding(binding ApplianceBinding) (ApplianceBinding, error)

	// DeleteBinding removes and returns the binding stored under applianceID.
	DeleteBinding(applianceID string) (ApplianceBinding, bool, error)

	// FindAllTenants returns all stored tenants in insertion order, as a
	// defensive copy.
	FindAllTenants() ([]TenantRecord, error)

	// FindAllBindings returns all stored appliance bindings in insertion
	// order, as a defensive copy.
	FindAllBindings() ([]ApplianceBinding, error)
}
