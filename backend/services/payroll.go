package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

// AdvanceBalance is what a worker still owes from kasbon.
func AdvanceBalance(ctx context.Context, workerID int64) (int64, error) {
	return sum(ctx, `SELECT COALESCE((SELECT SUM(amount) FROM worker_advances WHERE worker_id = ?), 0)
		- COALESCE((SELECT SUM(deduction) FROM payrolls WHERE worker_id = ?), 0) AS total`, workerID, workerID)
}

type AdvanceInput struct {
	Worker        models.Worker
	Date          string
	Amount        int64
	CashAccountID int64
	Note          string
	RequestKey    string
	UserID        *int64
}

func RecordAdvance(ctx context.Context, in AdvanceInput) (int64, error) {
	if in.Amount <= 0 {
		return 0, Problem("amount", "Nominal harus lebih dari 0.")
	}
	if !ValidDate(in.Date) || in.Date > Today() || len(in.Note) > 250 {
		return 0, Problem("date", "Tanggal atau catatan tidak valid.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return 0, err
		}
		id, err := db.Table("worker_advances").InsertGetID(ctx, db.Values{
			"branch_id": in.Worker.BranchID, "worker_id": in.Worker.ID, "advance_date": in.Date, "amount": in.Amount,
			"cash_account_id": in.CashAccountID, "note": strings.TrimSpace(in.Note), "request_key": optionalKey(in.RequestKey),
			"created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, duplicate(err)
		}
		_, err = Post(ctx, Entry{
			BranchID: in.Worker.BranchID, Date: in.Date, Description: "Kasbon " + in.Worker.Name,
			SourceType: "advance", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{Debit(models.KeyWorkerAdvance, in.Amount), {AccountID: in.CashAccountID, Credit: in.Amount}},
		})
		return id, err
	})
}

type PayrollInput struct {
	Worker        models.Worker
	From, To      string
	Date          string
	Deduction     int64
	CashAccountID int64
	UserID        *int64
}

// PayWages pays every unpaid log in the period. Marking the logs paid in the same
// transaction is what stops a second request from paying them again.
func PayWages(ctx context.Context, in PayrollInput) (int64, error) {
	if !ValidDate(in.From) || !ValidDate(in.To) || in.From > in.To || !ValidDate(in.Date) || in.Date > Today() {
		return 0, Problem("from", "Periode upah tidak valid.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		gross, err := sum(ctx, `SELECT COALESCE(SUM(amount), 0) AS total FROM work_logs
			WHERE worker_id = ? AND payroll_id IS NULL AND voided_at IS NULL AND work_date BETWEEN ? AND ?`, in.Worker.ID, in.From, in.To)
		if err != nil {
			return 0, err
		}
		if gross <= 0 {
			return 0, Problem("from", "Tidak ada upah yang belum dibayar pada periode ini.")
		}
		advance, err := AdvanceBalance(ctx, in.Worker.ID)
		if err != nil {
			return 0, err
		}
		if in.Deduction < 0 || in.Deduction > advance || in.Deduction > gross {
			return 0, Problem("deduction", "Potongan kasbon paling banyak %s.", Rupiah(min(advance, gross)))
		}
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return 0, err
		}
		number, err := NextNumber(ctx, in.Worker.BranchID, "UPH", in.Date)
		if err != nil {
			return 0, err
		}
		id, err := db.Table("payrolls").InsertGetID(ctx, db.Values{
			"branch_id": in.Worker.BranchID, "number": number, "worker_id": in.Worker.ID, "period_from": in.From, "period_to": in.To,
			"pay_date": in.Date, "gross": gross, "deduction": in.Deduction, "net": gross - in.Deduction,
			"advance_after": advance - in.Deduction, "cash_account_id": in.CashAccountID, "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(ctx, `UPDATE work_logs SET payroll_id = ?
			WHERE worker_id = ? AND payroll_id IS NULL AND voided_at IS NULL AND work_date BETWEEN ? AND ?`, id, in.Worker.ID, in.From, in.To); err != nil {
			return 0, err
		}
		_, err = Post(ctx, Entry{
			BranchID: in.Worker.BranchID, Date: in.Date, Description: "Upah " + in.Worker.Name + " " + number,
			SourceType: "payroll", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{
				Debit(models.KeyWagesPayable, gross),
				{AccountID: in.CashAccountID, Credit: gross - in.Deduction},
				Credit(models.KeyWorkerAdvance, in.Deduction),
			},
		})
		return id, err
	})
}
