package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPasswordResetTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "password_reset_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.String("token")
		table.TimestampTZ("created_at").Nullable()
	})
}
