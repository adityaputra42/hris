package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeSalaryHistoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_salary_histories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.ForeignID("salary_structure_id").Nullable().Constrained()
		table.Decimal("basic_salary", 15, 2)
		table.JSONB("component_overrides").Nullable()
		table.Date("effective_date")
		table.Date("end_date").Nullable()
		table.Text("reason").Nullable()
		table.ForeignID("changed_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Unique("employee_id", "effective_date")
	})
}
