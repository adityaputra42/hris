package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepartmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "departments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("branch_id").Nullable().Constrained()
		table.ForeignID("parent_id").Nullable().References("departments")
		table.String("code")
		table.String("name")
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.TimestampsTZ()

		table.Unique("company_id", "code")
		table.Index("parent_id")
		table.Index("branch_id")
	})
}
