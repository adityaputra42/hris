package seeders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/support/rbac"
)

func rbacSeed(ctx context.Context) error {
	roleIDs := make(map[string]int64, len(rbac.Roles))

	for _, def := range rbac.Roles {
		role := models.Role{
			Code:        def.Code,
			Name:        def.Name,
			Description: new(def.Description),
			IsSystem:    true,
		}

		if err := model.Create(ctx, &role); err != nil {
			return err
		}

		roleIDs[def.Code] = role.ID
	}

	for _, def := range rbac.Permissions {
		permission := models.Permission{
			Code:   def.Code,
			Module: def.Module(),
			Action: def.Action(),
			Name:   def.Name,
		}

		if err := model.Create(ctx, &permission); err != nil {
			return err
		}

		for _, role := range rbac.Roles {
			scope, ok := rbac.Allowed(role.Code, def.Code)
			if !ok {
				continue
			}

			grant := models.RolePermission{
				RoleID:       roleIDs[role.Code],
				PermissionID: permission.ID,
				DataScope:    string(scope),
			}

			if err := model.Create(ctx, &grant); err != nil {
				return err
			}
		}
	}

	return nil
}
