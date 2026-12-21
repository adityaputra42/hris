package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationPreferencesTable(ctx context.Context) error {
	return schema.Create(ctx, "notification_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("channel").Default("in_app")
		table.Boolean("is_enabled").Default(true)
		table.TimestampsTZ()

		table.Unique("user_id", "type", "channel")
	})
}
