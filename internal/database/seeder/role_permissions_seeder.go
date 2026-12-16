package seeder

import (
	"context"

	"booking-platform/internal/authorisation"
	"booking-platform/internal/core"
	"booking-platform/internal/database"

	"gorm.io/gorm/clause"
)

type role struct {
	id          core.RoleID
	roleKey     string
	roleName    string
	description string
}

type permission struct {
	permissionKey core.PermissionKey
	description   string
}

var roles = []role{
	{
		id:          core.RoleSuperAdminID,
		roleName:    "Super Admin",
		roleKey:     "super_admin",
		description: "Platform-wide access",
	},
	{
		// id:          2,
		id:          core.RoleAdminID,
		roleName:    "Admin",
		roleKey:     "admin",
		description: "Admin, organisation access",
	},
	{
		// id:          3,
		id:          core.RoleStaffID,
		roleKey:     "staff",
		roleName:    "Staff",
		description: "Staff Member, organisation access",
	},
	{
		// id:          4,
		id:          core.RoleCustomerID,
		roleKey:     "Customer",
		roleName:    "customer",
		description: "A generic customer",
	},
}

var permissions = []permission{
	{core.PermissionPlatformManage, "Platform wide management"},
	{core.PermissionRoleGrant, "Grant and revoke roles"},
	{core.PermissionOrganisationRead, "Read organization data and user management"},
	{core.PermissionOrganisationManage, "Manage organization data"},
	{core.PermissionBookingCreate, "Create bookings"},
	{core.PermissionBookingReadOwn, "Read own bookings"},
	{core.PermissionBookingReadOrg, "Read bookings of an org"},
	{core.PermissionBookingUpdateOwn, "Update own bookings for cancelling or rescheduling"},
	{core.PermissionBookingManage, "Manage bookings within an authorized scope"},
	{core.PermissionServiceRead, "Read bookable services"},
	{core.PermissionServiceManage, "Manage services and availability"},
	{core.PermissionStaffManage, "Manage staff data of an organisation"},
}

func (s *Seeder) seedRoles(ctx context.Context) error {
	rolesToInsert := make([]authorisation.Role, len(roles))
	for k, v := range roles {
		rolesToInsert[k] = authorisation.Role{
			ID:          int(v.id),
			RoleName:    v.roleName,
			RoleKey:     v.roleKey,
			Description: v.description,
		}
	}
	if err := s.DB.WithContext(ctx).Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(rolesToInsert).Error; err != nil {
		return err
	}
	/*
		Roles are inserted with explicit primary keys (we dont necessarily use them
		anymore). We index using role keys
		Sync the seeded roles' ID
	*/
	queryResult := s.DB.WithContext(ctx).
		Exec(`
			SELECT setval(pg_get_serial_sequence('roles','id'),
			COALESCE(MAX(id),1),
			MAX(id) IS NOT NULL)
			FROM roles`)
	if queryResult.Error != nil {
		return queryResult.Error
	}

	return nil
}

func (s *Seeder) seedPermission(ctx context.Context) error {
	permissionsToInsert := make([]authorisation.Permission, len(permissions))
	for k, v := range permissions {
		permissionsToInsert[k] = authorisation.Permission{
			PermissionKey: v.permissionKey,
			Description:   v.description,
		}
	}
	// Bulk Insert
	if err := s.DB.WithContext(ctx).Table("permissions").
		Clauses(clause.OnConflict{DoNothing: true}).Create(&permissionsToInsert).Error; err != nil {
		return err
	}
	return nil
}

func (s *Seeder) seedRolePermissions(ctx context.Context) error {
	// Querying the database directly avoid round trips and memory overhead using GORM
	// Using raw SQL is the best approach, as data does not need to be moved back and forth between
	// the database and GORM (so no need for the Object Relational Mapper). This is
	// database administrative work

	var parsedRole = make([]core.Role, 0)
	for i, role := range roles {
		r, err := core.ParseRole(role.roleName)
		if err != nil {
			return err
		}
		parsedRole[i] = r
	}

	db := database.DBFromTransaction(ctx, s.DB)

	for _, r := range parsedRole {
		query := `
			INSERT INTO role_permissions (role_id,permission_id)
			SELECT r.id, p.id 
			FROM roles r
			JOIN permissions p ON p.permission_key = ANY(%2::text[])
			WHERE r.role_key = %1
			ON CONFLICT DO NOTHING;
		`
		perms := core.EffectivePermissions(r)
		txErr := db.Exec(query, perms).Error
		if txErr != nil {
			return txErr
		}
	}

	return nil
}
