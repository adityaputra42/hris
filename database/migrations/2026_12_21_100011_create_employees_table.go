package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeesTable(ctx context.Context) error {
	return schema.Create(ctx, "employees", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained()
		table.ForeignID("user_id").Nullable().Constrained()
		table.String("employee_number")
		table.String("full_name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("birth_place").Nullable()
		table.Date("birth_date").Nullable()
		table.String("gender").Nullable()
		table.String("marital_status").Nullable()
		table.String("religion").Nullable()
		table.String("national_id").Nullable()
		table.String("tax_id").Nullable()
		table.String("bpjs_employment_no").Nullable()
		table.String("bpjs_health_no").Nullable()
		table.String("employment_status").Default("active")
		table.Date("join_date")
		table.Date("probation_end_date").Nullable()
		table.Date("termination_date").Nullable()
		table.String("termination_type").Nullable()
		table.Text("termination_reason").Nullable()
		table.ForeignID("branch_id").Nullable().Constrained()
		table.ForeignID("department_id").Nullable().Constrained()
		table.ForeignID("position_id").Nullable().Constrained()
		table.ForeignID("employment_type_id").Nullable().Constrained()
		table.ForeignID("manager_id").Nullable().References("employees")
		table.TimestampsTZ()

		table.Unique("company_id", "employee_number")
		table.Unique("user_id")
		table.Index("company_id", "department_id")
		table.Index("manager_id")
		table.Index("employment_status")
		table.Index("full_name")
	})
}
