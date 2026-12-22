package seeders

import (
	"context"
	"errors"
	"os"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/support/rbac"
)

func admin(ctx context.Context) error {
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		return errors.New("set ADMIN_PASSWORD in .env before seeding the super admin")
	}

	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		email = "admin@hris.test"
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user := models.User{
		Name:            "Super Admin",
		Email:           email,
		Password:        hashed,
		EmailVerifiedAt: new(time.Now()),
	}

	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("code", rbac.SuperAdmin).First(ctx)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.UserRole{UserID: user.ID, RoleID: role.ID})
}
