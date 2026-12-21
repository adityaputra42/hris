package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepartmentManagersTable(ctx context.Context) error {
	return schema.Create(ctx, "department_managers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("department_id").Constrained().CascadeOnDelete()
		table.ForeignID("employee_id").Constrained()
		table.Date("starts_on")
		table.Date("ends_on").Nullable()
		table.Boolean("is_acting").Default(false)
		table.TimestampsTZ()

		table.Unique("department_id", "employee_id", "starts_on")
		table.Index("employee_id")
	})
}
