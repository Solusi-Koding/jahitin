package services

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// NextNumber returns a per-branch monthly number such as SRV-PST-2612-0001.
// Call it inside the transaction that stores the document, so a rollback leaves no gap.
func NextNumber(ctx context.Context, branchID int64, kind, date string) (string, error) {
	if !ValidDate(date) {
		return "", Problem("date", "Tanggal tidak valid.")
	}
	period := date[2:4] + date[5:7]

	type row struct {
		Last int64  `db:"last_number"`
		Code string `db:"code"`
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO document_counters (branch_id, kind, period, last_number) VALUES (?, ?, ?, 1)
		ON CONFLICT (branch_id, kind, period) DO UPDATE SET last_number = last_number + 1`,
		branchID, kind, period); err != nil {
		return "", err
	}
	current, err := db.SelectOne[row](ctx, `
		SELECT c.last_number, b.code FROM document_counters c
		JOIN branches b ON b.id = c.branch_id
		WHERE c.branch_id = ? AND c.kind = ? AND c.period = ?`, branchID, kind, period)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%s-%04d", kind, current.Code, period, current.Last), nil
}
