package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeeHistoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "employee_histories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained()
		table.String("change_type")
		table.Date("effective_date")
		table.ForeignID("branch_id").Nullable().Constrained()
		table.ForeignID("department_id").Nullable().Constrained()
		table.ForeignID("position_id").Nullable().Constrained()
		table.ForeignID("employment_type_id").Nullable().Constrained()
		table.ForeignID("manager_id").Nullable().References("employees")
		table.String("employment_status").Nullable()
		table.Text("reason").Nullable()
		table.ForeignID("changed_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Index("employee_id", "effective_date")
	})
}
