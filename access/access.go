package access

import (
	"context"
	"net/http"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/rbac"
)

var Grants = laravel.OnceFor(func(ctx context.Context, userID int64) (rbac.Grants, error) {
	return load(ctx, userID)
})

func load(ctx context.Context, userID int64) (rbac.Grants, error) {
	assignments, err := model.Query[models.UserRole]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	roleIDs := make([]int64, 0, len(assignments)+1)

	for _, assignment := range assignments {
		if assignment.ExpiresAt != nil && assignment.ExpiresAt.Before(now) {
			continue
		}

		roleIDs = append(roleIDs, assignment.RoleID)
	}

	baseline, err := model.Query[models.Role]().WhereEq("code", rbac.Employee).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	if err == nil {
		roleIDs = append(roleIDs, baseline.ID)
	}

	roles, err := model.Query[models.Role]().WhereIn("id", roleIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	grants := rbac.Grants{}

	for _, role := range roles {
		if role.Code == rbac.SuperAdmin {
			return allPermissions(ctx)
		}
	}

	entries, err := model.Query[models.RolePermission]().WhereIn("role_id", roleIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	permissionIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		permissionIDs = append(permissionIDs, entry.PermissionID)
	}

	permissions, err := model.Query[models.Permission]().WhereIn("id", permissionIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	codes := make(map[int64]string, len(permissions))
	for _, permission := range permissions {
		codes[permission.ID] = permission.Code
	}

	for _, entry := range entries {
		if code, ok := codes[entry.PermissionID]; ok {
			grants.Add(code, rbac.Scope(entry.DataScope))
		}
	}

	return grants, nil
}

func allPermissions(ctx context.Context) (rbac.Grants, error) {
	codes, err := model.Query[models.Permission]().Pluck[string](ctx, "code")
	if err != nil {
		return nil, err
	}

	grants := rbac.Grants{}
	for _, code := range codes {
		grants.Add(code, rbac.ScopeAll)
	}

	return grants, nil
}

type Require struct {
	Permission string
}

func (m Require) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	grants, err := Grants(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if !grants.Can(m.Permission) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

type PasswordCurrent struct{}

func (PasswordCurrent) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user != nil && user.MustChangePassword {
		return web.RedirectRoute("password.edit")
	}

	return next(r)
}
