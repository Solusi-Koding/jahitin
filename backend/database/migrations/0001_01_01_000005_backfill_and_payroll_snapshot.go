package migrations

import (
	"context"

	"go.laravel.com/db"
)

func backfillAndPayrollSnapshot(ctx context.Context) error {
	if _, err := db.Exec(ctx, "UPDATE accounts SET system_key = 'other_revenue' WHERE code = '4901' AND (system_key IS NULL OR system_key = '')"); err != nil {
		return err
	}
	type column struct {
		Name string `db:"name"`
	}
	cols, err := db.Select[column](ctx, "PRAGMA table_info(payrolls)")
	if err != nil {
		return err
	}
	for _, col := range cols {
		if col.Name == "advance_after" {
			return nil
		}
	}
	_, err = db.Exec(ctx, "ALTER TABLE payrolls ADD COLUMN advance_after INTEGER")
	return err
}
