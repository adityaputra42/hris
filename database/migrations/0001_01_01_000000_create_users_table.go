package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Boolean("is_active").Default(true)
		table.Boolean("must_change_password").Default(false)
		table.TimestampTZ("password_changed_at").Nullable()
		table.TimestampTZ("last_login_at").Nullable()
		table.Timestamps()
	})
}
