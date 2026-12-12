package seeder

import (
	"context"

	"booking-platform/internal/authorisation"
	"booking-platform/internal/database"

	"gorm.io/gorm/clause"
)

type role struct {
	id          int32
	roleKey     string
	roleName    string
	description string
	isSystem    bool
}
type permission struct {
	permissionKey authorisation.PermissionKey
	description   string
}

var roles = []role{
	{
		id:          1,
		roleName:    "Super Admin",
		roleKey:     "super_admin",
		description: "Platform-wide access",
		isSystem:    true,
	},
	{
		id:          2,
		roleKey:     "admin",
		roleName:    "Admin",
		description: "Admin access scoped",
		isSystem:    true,
	},
	{
		id:          3,
		roleKey:     "staff",
		roleName:    "Staff Member",
		description: "Staff Member platform access",
		isSystem:    true,
	},
	{
		id:          4,
		roleKey:     "stylist",
		roleName:    "Hair Stylist",
		description: "Belongs to 1 organisation",
		isSystem:    false,
	},
	{
		id:          5,
		roleKey:     "org_admin",
		roleName:    "organisation admin",
		description: "has dashboard  access to the organisation",
		isSystem:    false,
	},
}

var permissions = []permission{
	{authorisation.PermissionUserRead, "Read user records"},
	{authorisation.PermissionUserManage, "Create and manage user records"},
	{authorisation.PermissionRoleRead, "Read role definitions"},
	{authorisation.PermissionRoleManage, "Create and update role definitions"},
	{authorisation.PermissionRoleGrant, "Grant and revoke roles"},
	{authorisation.PermissionOrganisationRead, "Read organization data"},
	{authorisation.PermissionOrganisationManage, "Manage organization data"},
	{authorisation.PermissionBookingCreate, "Create bookings"},
	{authorisation.PermissionBookingReadOwn, "Read own bookings"},
	{authorisation.PermissionBookingManage, "Manage bookings within an authorized scope"},
	{authorisation.PermissionServiceRead, "Read bookable services"},
	{authorisation.PermissionServiceManage, "Manage services and availability"},
	{authorisation.PermissionOrganisationInventoryManage,
		"Can manage their organisation's resources and inventory"},
	{authorisation.PermissionOrganisationUserManage, "Can manage their organisation's users"},
}

func (s *Seeder) seedRoles(ctx context.Context) error {
	rolesToInsert := make([]authorisation.Role, len(roles))
	for k, v := range roles {
		rolesToInsert[k] = authorisation.Role{
			ID:          v.id,
			RoleName:    v.roleName,
			RoleKey:     v.roleKey,
			Description: v.description,
			IsSystem:    v.isSystem,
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

	// Super Admin Gets All The Permissions
	query := `
	-- Super Admin gets all the permissions hence the Cross join
	INSERT INTO role_permissions (role_id,permission_id)
		SELECT r.id, p.id
		FROM roles r
		CROSS JOIN permissions p 
		WHERE r.role_key = 'super_admin'

		UNION ALL

	-- Admin Key
	--INSERT INTO role_permissions (role_id,permission_id)
	SELECT r.id, p.id
	FROM roles r
	JOIN permissions p ON p.permission_key IN (?,?,?,?,?,?,?)
	WHERE r.role_key = 'admin'
	
	UNION ALL

	SELECT r.id, p.id
	FROM roles r
	JOIN permissions p ON p.permission_key IN (?,?)
	WHERE r.role_key = 'org_admin'

	UNION ALL 

	-- Staff Key (could be employees in some businesses)
	--INSERT INTO role_permissions (role_id,permission_id)
	SELECT r.id, p.id
	FROM roles r
	JOIN permissions p ON p.permission_key IN (?,?,?,?,?)
	WHERE r.role_key = 'staff'

	-- Execute this only since on all Unions
	ON CONFLICT DO NOTHING;
	`
	adminKey := []any{
		authorisation.PermissionOrganisationRead,
		authorisation.PermissionOrganisationManage,
		authorisation.PermissionBookingReadOwn,
		authorisation.PermissionBookingCreate,
		authorisation.PermissionBookingManage,
		authorisation.PermissionServiceRead,
		authorisation.PermissionServiceManage,
	}

	staffKey := []any{
		authorisation.PermissionBookingCreate,
		authorisation.PermissionBookingManage,
		authorisation.PermissionBookingReadOwn,
		authorisation.PermissionServiceManage,
		authorisation.PermissionServiceRead,
	}

	orgAdminKey := []any{
		authorisation.PermissionOrganisationInventoryManage,
		authorisation.PermissionOrganisationUserManage,
	}
	var args []any

	args = append(args, adminKey...)
	args = append(args, orgAdminKey...)
	args = append(args, staffKey...)

	// Bulk insert in a transaction
	/*return s.Trx.Transaction(ctx, func(txCtx context.Context) error {
		db := database.DBFromTransaction(txCtx, s.DB)
		if err := db.Exec(query, args...).Error; err != nil {
			// Triggers a rollback
			return err
		}
		return nil // automatically commit when done
	})*/
	db := database.DBFromTransaction(ctx, s.DB)
	txErr := db.Exec(query, args...).Error
	if txErr != nil {
		return txErr
	}
	return nil
}
