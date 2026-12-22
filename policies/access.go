package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/access"
	"app/models"
)

func Can(permission string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		grants, err := access.Grants(ctx, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(grants.Can(permission))
	}
}
