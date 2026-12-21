package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("module")
		table.String("action")
		table.String("name")
		table.Text("description").Nullable()
		table.TimestampsTZ()

		table.Index("module")
	})
}
