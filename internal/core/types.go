// Package core
package core

import (
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

type (
	Role   string
	RoleID int
)

const (
	RoleSuperAdmin Role = "Super Admin"
	RoleAdmin      Role = "Admin"
	RoleStaff      Role = "Staff"
	RoleCustomer   Role = "Customer"
)

const (
	RoleSuperAdminID RoleID = iota + 1 //1
	RoleAdminID                        //2
	RoleStaffID                        //3
	RoleCustomerID                     //4
)

type ScopeResolver func(*http.Request) (*uuid.UUID, error)

// GlobalResolver is used where the authorisation policy is global
func GlobalScope(_ *http.Request) (*uuid.UUID, error) {
	return nil, nil
}

type PermissionKey string

const (
	// Platform-wide (super_admin)
	PermissionPlatformManage = "platform:manage"

	// Organisation & user management (admin)
	PermissionOrganisationRead   = "organisation:read"
	PermissionOrganisationManage = "organisation:manage"
	PermissionStaffManage        = "staff:manage"

	// Service catalog (admin; read available to staff & customer)
	PermissionServiceRead   = "service:read"
	PermissionServiceManage = "service:manage"
	PermissionRoleGrant     = "role:grant"
	// Bookings (scoped by organisation, assigned staff, or customer ownership)
	PermissionBookingReadOrg   = "booking:read:org"
	PermissionBookingReadOwn   = "booking:read:own"
	PermissionBookingCreate    = "booking:create"
	PermissionBookingUpdateOwn = "booking:update:own" // reschedule / cancel own booking
	PermissionBookingManage    = "booking:manage"     // manage org bookings / assignments
)

// RoleParents defines the explicit linear inheritence of roles.
// Higher roles include lower roles' permissions.
var RoleParents = map[Role][]Role{
	RoleSuperAdmin: {RoleAdmin},
	RoleAdmin:      {RoleStaff},
	RoleStaff:      {RoleCustomer},
	RoleCustomer:   {},
}

// DirectRolePermissions lists the permissions defined to their
// respective roles before expanding RoleParents
var DirectRolePermissions = map[Role][]PermissionKey{
	RoleCustomer: {
		PermissionServiceRead,
		PermissionBookingCreate,
		PermissionBookingReadOwn,
		PermissionBookingUpdateOwn,
	},
	RoleStaff: {PermissionBookingReadOrg},
	RoleAdmin: {
		PermissionOrganisationRead,
		PermissionOrganisationManage,
		PermissionBookingManage,
		PermissionServiceManage,
		PermissionBookingManage,
	},
	RoleSuperAdmin: {PermissionPlatformManage},
}

// EffectivePermissions resolves a role's permission set explicitly
func EffectivePermissions(role Role) []PermissionKey {
	seen := make(map[PermissionKey]struct{})
	visitedRoles := make(map[Role]struct{})

	var walk func(r Role)
	walk = func(r Role) {
		if _, done := visitedRoles[r]; done {
			return
		}
		visitedRoles[r] = struct{}{}
		for _, parent := range RoleParents[r] {
			walk(parent)
		}
		for _, perm := range DirectRolePermissions[r] {
			seen[perm] = struct{}{}
		}
	}
	walk(role)

	out := make([]PermissionKey, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	return out
}

// RoleToID map of roles to their respective IDs
var RoleToID = map[Role]RoleID{
	RoleSuperAdmin: RoleSuperAdminID,
	RoleAdmin:      RoleAdminID,
	RoleStaff:      RoleStaffID,
	RoleCustomer:   RoleCustomerID,
}

// IDToRole Tied to RoleToID so these conversions never drift
var IDToRole = func() map[RoleID]Role {
	m := make(map[RoleID]Role, len(RoleToID))

	for r, id := range RoleToID {
		m[id] = r
	}
	return m
}()

// IsValid Validate that this role exists in our map of defined Roles
// and their respective IDs
func (r Role) IsValid() bool {
	_, ok := RoleToID[r]
	return ok
}

// ID Safely get role ID from role
// Role -> ID
func (r Role) ID() (RoleID, bool) {
	id, ok := RoleToID[r]
	return id, ok
}

// Role Safely get role name from role ID
// ID -> Role
func (id RoleID) Role() (Role, bool) {
	r, ok := IDToRole[id]
	return r, ok
}

// ParseRole Global helper to parse string to Role type
func ParseRole(s string) (Role, error) {
	//cast string to Role type
	r := Role(s)
	if !r.IsValid() {
		return "", fmt.Errorf("string not a valid role name: %q", s)
	}
	return r, nil
}

// AuthorizeOrgAction checks role validity, tenant sandboxing, and required permission.
func AuthorizeOrgAction(
	actorRole Role,
	actorOrgID string,
	targetOrgID string,
	requiredPerm string,
	hasPerm func(role Role, perm string) bool,
) error {
	if !actorRole.IsValid() {
		return fmt.Errorf("invalid role: %q", actorRole)
	}

	// Only Super Admin may operate across organisations.
	if actorRole != RoleSuperAdmin && actorOrgID != targetOrgID {
		return errors.New("cross-organisation access denied")
	}

	if !hasPerm(actorRole, requiredPerm) {
		return errors.New("forbidden")
	}

	return nil
}

// StringEnum Restricts the generic functions below to types whose underlying type
// is a string
// Used this to validate const types in core like their enums
type StringEnum interface {
	~string
}

// IsValidEnum Generic Validation method for enum types
func IsValidEnum[T StringEnum](value T, validOptions []T) bool {
	return slices.Contains(validOptions, value)
}
