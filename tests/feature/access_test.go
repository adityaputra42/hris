package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support/rbac"
	"app/tests"
)

func giveRole(t *testing.T, client *laraveltest.Client, user models.User, code string, grants map[string]string) models.Role {
	t.Helper()

	ctx := client.Context()

	role := models.Role{Code: code, Name: code}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}

	for permissionCode, scope := range grants {
		permission := models.Permission{Code: permissionCode, Module: "test", Action: "test", Name: permissionCode}
		if err := model.Create(ctx, &permission); err != nil {
			t.Fatal(err)
		}

		entry := models.RolePermission{RoleID: role.ID, PermissionID: permission.ID, DataScope: scope}
		if err := model.Create(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}

	if err := model.Create(ctx, &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}

	return role
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestWrongPasswordsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestDeactivatedUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := model.Update(client.Context(), &user, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertGuest()
}

func TestUsersMustChangeAnExpiredPasswordFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := model.Update(client.Context(), &user, db.Values{"must_change_password": true}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/password")
}

func TestPagesRequireTheirPermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/users").AssertForbidden()

	giveRole(t, client, user, "viewer", map[string]string{rbac.UserView: "company"})

	client.ActingAs(&user).Get("/users").AssertOK().AssertInertia("Users/Index")
	client.ActingAs(&user).Get("/users/create").AssertForbidden()
}

func TestSuperAdminsHoldEveryPermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	giveRole(t, client, user, rbac.SuperAdmin, map[string]string{rbac.RoleView: "all"})

	client.ActingAs(&user).Get("/roles").AssertOK().AssertInertia("Roles/Index")
}

func TestTheSuperAdminRoleCannotBeEdited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	role := giveRole(t, client, user, rbac.SuperAdmin, map[string]string{rbac.RoleManage: "all"})

	client.ActingAs(&user).
		Put("/roles/"+strconv.FormatInt(role.ID, 10), url.Values{"name": {"Renamed"}}).
		AssertForbidden()
}
