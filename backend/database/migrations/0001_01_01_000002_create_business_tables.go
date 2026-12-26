package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBusinessTables(ctx context.Context) error {
	if err := schema.Create(ctx, "company_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("business_name")
		for _, column := range []string{"tagline", "address", "city", "phone", "whatsapp", "email", "bank_name", "bank_account_number", "bank_account_holder", "receipt_footer"} {
			table.String(column).Default("")
		}
		table.Text("description").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("address").Default("")
		table.String("city").Default("")
		table.String("phone").Default("")
		table.Boolean("is_main").Default(false)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "document_counters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("branch_id").Constrained()
		table.String("kind")
		table.String("period")
		table.BigInteger("last_number").Default(0)
		table.Unique("branch_id", "kind", "period")
	})
}
