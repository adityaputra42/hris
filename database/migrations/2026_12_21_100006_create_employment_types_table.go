package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmploymentTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "employment_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.String("code")
		table.String("name")
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
	})
}
