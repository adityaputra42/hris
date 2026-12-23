package users

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/support/rbac"
)

type Filters struct {
	Q    string `json:"q"`
	Page int    `json:"page"`
}

type Row struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	Roles       []string   `json:"roles"`
}

type RoleOption struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type StoreUser struct {
	Name               string  `json:"name"`
	Email              string  `json:"email" transform:"lowercase"`
	Password           string  `json:"password"`
	MustChangePassword bool    `json:"must_change_password"`
	RoleIDs            []int64 `json:"role_ids"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password),
		rule.Field(&f.RoleIDs, rule.Each(model.Exists[models.Role]())),
	)
}

type UpdateUser struct {
	Name               string  `json:"name"`
	Email              string  `json:"email" transform:"lowercase"`
	Password           *string `json:"password"`
	MustChangePassword bool    `json:"must_change_password"`
	RoleIDs            []int64 `json:"role_ids"`
}

func (f *UpdateUser) Rules(r *web.Request) (validation.Rules, error) {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(user)),
		rule.Field(&f.Password, rule.Password, hash.Password),
		rule.Field(&f.RoleIDs, rule.Each(model.Exists[models.Role]())),
	), nil
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]().OrderBy("name")

	if filters.Q != "" {
		pattern := "%" + filters.Q + "%"

		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	roleNames, err := namesByUser(r, model.Keys(page.Items()))
	if err != nil {
		return web.Fail(err)
	}

	rows := page.Map(func(user models.User) Row {
		return Row{
			ID:          user.ID,
			Name:        user.Name,
			Email:       user.Email,
			IsActive:    user.IsActive,
			LastLoginAt: user.LastLoginAt,
			Roles:       roleNames[user.ID],
		}
	})

	return inertia.Render("Users/Index", inertia.Props{
		"users":   rows.WithQueryString(),
		"filters": filters,
	})
}

func Create(r *web.Request) *web.Response {
	options, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	canAssign, err := auth.Can(r, policies.Can(rbac.UserAssignRole))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{
		"roles":          options,
		"canAssignRoles": canAssign,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	canAssign, err := auth.Can(r, policies.Can(rbac.UserAssignRole))
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)

	user := models.User{
		Name:               form.Name,
		Email:              form.Email,
		Password:           hashed,
		MustChangePassword: form.MustChangePassword,
		EmailVerifiedAt:    new(time.Now()),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		if !canAssign {
			return nil
		}

		return syncRoles(ctx, user.ID, form.RoleIDs, actor.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, "user.created", "user", user.ID, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pengguna berhasil dibuat.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	options, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	assigned, err := model.Query[models.UserRole]().WhereEq("user_id", user.ID).Pluck[int64](r, "role_id")
	if err != nil {
		return web.Fail(err)
	}

	canAssign, err := auth.Can(r, policies.Can(rbac.UserAssignRole))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{
		"user":           user,
		"roleIds":        assigned,
		"roles":          options,
		"canAssignRoles": canAssign && user.ID != models.CurrentUser(r).ID,
	})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	canAssign, err := auth.Can(r, policies.Can(rbac.UserAssignRole))
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":                 form.Name,
		"email":                form.Email,
		"must_change_password": form.MustChangePassword,
	}

	if form.Password != nil {
		hashed, err := hash.Make(r, *form.Password)
		if err != nil {
			return web.Fail(err)
		}

		values["password"] = hashed
		values["password_changed_at"] = time.Now()
	}

	actor := models.CurrentUser(r)
	before := user

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}

		if !canAssign || user.ID == actor.ID {
			return nil
		}

		return syncRoles(ctx, user.ID, form.RoleIDs, actor.ID)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Updated(r, "user.updated", "user", user.ID, before, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pengguna berhasil diperbarui.")

	return web.RedirectRoute("users.index")
}

func syncRoles(ctx context.Context, userID int64, roleIDs []int64, grantedBy int64) error {
	if _, err := db.Table("user_roles").WhereEq("user_id", userID).Delete(ctx); err != nil {
		return err
	}

	if len(roleIDs) == 0 {
		return nil
	}

	now := time.Now()
	rows := make([]db.Values, len(roleIDs))

	for i, roleID := range roleIDs {
		rows[i] = db.Values{
			"user_id":            userID,
			"role_id":            roleID,
			"granted_by_user_id": grantedBy,
			"created_at":         now,
			"updated_at":         now,
		}
	}

	return db.Table("user_roles").Insert(ctx, rows...)
}

func roleOptions(ctx context.Context) ([]RoleOption, error) {
	roles, err := model.Query[models.Role]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]RoleOption, len(roles))
	for i, role := range roles {
		options[i] = RoleOption{ID: role.ID, Code: role.Code, Name: role.Name}
	}

	return options, nil
}

func namesByUser(ctx context.Context, userIDs []any) (map[int64][]string, error) {
	assignments, err := model.Query[models.UserRole]().WhereIn("user_id", userIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	roles, err := model.Query[models.Role]().Get(ctx)
	if err != nil {
		return nil, err
	}

	names := make(map[int64]string, len(roles))
	for _, role := range roles {
		names[role.ID] = role.Name
	}

	byUser := make(map[int64][]string, len(userIDs))
	for _, assignment := range assignments {
		byUser[assignment.UserID] = append(byUser[assignment.UserID], names[assignment.RoleID])
	}

	return byUser, nil
}
