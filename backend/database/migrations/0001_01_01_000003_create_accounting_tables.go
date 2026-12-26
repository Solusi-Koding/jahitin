package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountingTables(ctx context.Context) error {
	if err := schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("type")
		table.String("system_key").Nullable().Unique()
		table.Boolean("is_cash").Default(false)
		table.Boolean("quick_entry").Default(false)
		table.String("cash_section").Default("operating")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "journal_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("branch_id").Constrained()
		table.String("number").Unique()
		table.String("entry_date")
		table.String("description")
		table.String("source_type")
		table.BigInteger("source_id")
		table.String("source_event")
		table.BigInteger("reversal_of").Nullable().Unique()
		table.BigInteger("created_by").Nullable()
		table.Timestamp("created_at")
		// A retried or double-tapped request must not post the same event twice.
		table.Unique("source_type", "source_id", "source_event", "branch_id")
		table.Index("branch_id", "entry_date")
		table.Index("entry_date")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "journal_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().References("journal_entries")
		table.ForeignID("account_id").Constrained()
		table.BigInteger("debit").Default(0)
		table.BigInteger("credit").Default(0)
		table.String("memo").Default("")
		table.Index("entry_id")
		table.Index("account_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "period_closings", func(table *schema.Blueprint) {
		table.ID()
		table.String("month").Unique()
		table.BigInteger("closed_by").Nullable()
		table.Timestamp("closed_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cash_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("branch_id").Constrained()
		table.String("direction")
		table.String("entry_date")
		table.ForeignID("account_id").Constrained()
		table.ForeignID("cash_account_id").Constrained().References("accounts")
		table.BigInteger("amount")
		table.String("description").Default("")
		table.Timestamp("voided_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Timestamp("created_at")
		table.Index("branch_id", "entry_date")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "cash_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("from_branch_id").Constrained().References("branches")
		table.ForeignID("to_branch_id").Constrained().References("branches")
		table.ForeignID("from_account_id").Constrained().References("accounts")
		table.ForeignID("to_account_id").Constrained().References("accounts")
		table.String("transfer_date")
		table.BigInteger("amount")
		table.String("note").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamp("created_at")
	})
}
