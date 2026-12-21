package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveBalanceTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_balance_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("balance_id").References("leave_balances")
		table.ForeignID("employee_id").Constrained()
		table.String("transaction_type")
		table.Decimal("amount", 8, 2)
		table.Decimal("balance_after", 8, 2)
		table.Date("effective_date")
		table.Date("expires_on").Nullable()
		table.ForeignID("leave_request_id").Nullable().Constrained()
		table.String("idempotency_key").Nullable().Unique()
		table.Text("notes").Nullable()
		table.ForeignID("created_by_user_id").Nullable().References("users")
		table.TimestampsTZ()

		table.Index("balance_id", "effective_date")
		table.Index("employee_id")
		table.Index("leave_request_id")
	})
}
