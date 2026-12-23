package roles

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/support/rbac"
)

var scopes = []string{
	string(rbac.ScopeOwn),
	string(rbac.ScopeTeam),
	string(rbac.ScopeDepartment),
	string(rbac.ScopeBranch),
	string(rbac.ScopeCompany),
	string(rbac.ScopeAll),
}

type Row struct {
	ID          int64   `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsSystem    bool    `json:"is_system"`
	Permissions int64   `json:"permissions"`
	Users       int64   `json:"users"`
}

type Grant struct {
	Code  string `json:"code"`
	Scope string `json:"scope"`
}

func (g *Grant) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.Code, rule.Required),
		rule.Field(&g.Scope, rule.Required, rule.In(scopes...)),
	)
}

type UpdateRole struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Grants      []Grant `json:"grants"`
}

func (f *UpdateRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

type countRow struct {
	RoleID int64
	Total  int64
}

func Index(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := counts(r, "role_permissions")
	if err != nil {
		return web.Fail(err)
	}

	users, err := counts(r, "user_roles")
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]Row, len(roles))
	for i, role := range roles {
		rows[i] = Row{
			ID:          role.ID,
			Code:        role.Code,
			Name:        role.Name,
			Description: role.Description,
			IsSystem:    role.IsSystem,
			Permissions: permissions[role.ID],
			Users:       users[role.ID],
		}
	}

	return inertia.Render("Roles/Index", inertia.Props{"roles": rows})
}

func Edit(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	catalog, err := model.Query[models.Permission]().OrderBy("module").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	entries, err := model.Query[models.RolePermission]().WhereEq("role_id", role.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]string, len(catalog))
	for _, permission := range catalog {
		byID[permission.ID] = permission.Code
	}

	granted := make(map[string]string, len(entries))
	for _, entry := range entries {
		granted[byID[entry.PermissionID]] = entry.DataScope
	}

	return inertia.Render("Roles/Edit", inertia.Props{
		"role":        role,
		"locked":      role.Code == rbac.SuperAdmin,
		"permissions": catalog,
		"granted":     granted,
		"scopes":      scopes,
	})
}

func Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}

	if role.Code == rbac.SuperAdmin {
		return web.Fail(auth.Deny("Role Super Admin tidak dapat diubah."))
	}

	form, err := r.Validate[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	catalog, err := model.Query[models.Permission]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make(map[string]int64, len(catalog))
	for _, permission := range catalog {
		ids[permission.Code] = permission.ID
	}

	chosen := make(map[string]string, len(form.Grants))
	for _, grant := range form.Grants {
		if _, ok := ids[grant.Code]; !ok {
			return web.Invalid("grants", "Permission tidak dikenal: "+grant.Code)
		}

		chosen[grant.Code] = grant.Scope
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		values := db.Values{"name": form.Name, "description": form.Description}
		if err := model.Update(ctx, &role, values); err != nil {
			return err
		}

		return replaceGrants(ctx, role.ID, ids, chosen)
	})
	if err != nil {
		return web.Fail(err)
	}

	granted := make([]string, 0, len(chosen))
	for code, scope := range chosen {
		granted = append(granted, code+":"+scope)
	}

	sort.Strings(granted)

	if err := audit.Event(r, "role.permissions_updated", "role", role.ID, map[string]any{"grants": granted}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Role berhasil diperbarui.")

	return web.RedirectRoute("roles.index")
}

func replaceGrants(ctx context.Context, roleID int64, ids map[string]int64, chosen map[string]string) error {
	if _, err := db.Table("role_permissions").WhereEq("role_id", roleID).Delete(ctx); err != nil {
		return err
	}

	if len(chosen) == 0 {
		return nil
	}

	now := time.Now()
	rows := make([]db.Values, 0, len(chosen))

	for code, scope := range chosen {
		rows = append(rows, db.Values{
			"role_id":       roleID,
			"permission_id": ids[code],
			"data_scope":    scope,
			"created_at":    now,
			"updated_at":    now,
		})
	}

	return db.Table("role_permissions").Insert(ctx, rows...)
}

func counts(ctx context.Context, table string) (map[int64]int64, error) {
	rows, err := db.Table(table).
		Select("role_id").
		SelectRaw("count(*) as total").
		GroupBy("role_id").
		Get[countRow](ctx)
	if err != nil {
		return nil, err
	}

	totals := make(map[int64]int64, len(rows))
	for _, row := range rows {
		totals[row.RoleID] = row.Total
	}

	return totals, nil
}
