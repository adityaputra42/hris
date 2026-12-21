package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("title")
		table.Text("body").Nullable()
		table.JSONB("data").Nullable()
		table.String("action_url").Nullable()
		table.TimestampTZ("read_at").Nullable()
		table.TimestampTZ("emailed_at").Nullable()
		table.TimestampsTZ()

		table.Index("user_id", "read_at")
		table.Index("type")
	})
}
