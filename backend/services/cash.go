package services

import (
	"context"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type CashInput struct {
	BranchID      int64
	Direction     string
	Date          string
	AccountID     int64
	CashAccountID int64
	Amount        int64
	Description   string
	UserID        *int64
}

func RecordCash(ctx context.Context, in CashInput) (int64, error) {
	if in.Amount <= 0 {
		return 0, Problem("amount", "Nominal harus lebih dari 0.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		account, err := AccountByID(ctx, in.AccountID)
		if err != nil {
			return 0, err
		}
		if !account.QuickEntry {
			return 0, Problem("account_id", "Kategori ini tidak bisa dipakai untuk catatan kas.")
		}
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return 0, err
		}
		id, err := db.Table("cash_entries").InsertGetID(ctx, db.Values{
			"branch_id": in.BranchID, "direction": in.Direction, "entry_date": in.Date,
			"account_id": in.AccountID, "cash_account_id": in.CashAccountID, "amount": in.Amount,
			"description": in.Description, "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, err
		}
		lines := []Line{DebitAccount(in.CashAccountID, in.Amount), CreditAccount(in.AccountID, in.Amount)}
		if in.Direction == "out" {
			lines = []Line{DebitAccount(in.AccountID, in.Amount), CreditAccount(in.CashAccountID, in.Amount)}
		}
		description := in.Description
		if description == "" {
			description = account.Name
		}
		_, err = Post(ctx, Entry{
			BranchID: in.BranchID, Date: in.Date, Description: description,
			SourceType: "cash", SourceID: id, Event: "recorded", UserID: in.UserID, Lines: lines,
		})
		return id, err
	})
}

func VoidCash(ctx context.Context, entry models.CashEntry, reason string, userID *int64) error {
	if entry.VoidedAt != nil {
		return Problem("id", "Catatan ini sudah dibatalkan.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		date := max(Today(), entry.Date)
		if err := Reverse(ctx, "cash", entry.ID, "recorded", date, reason, userID); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "UPDATE cash_entries SET voided_at = ? WHERE id = ?", time.Now(), entry.ID)
		return err
	})
}

// TransferCash moves money between cash accounts, within one branch or across two.
func TransferCash(ctx context.Context, in models.CashTransfer) (int64, error) {
	if in.Amount <= 0 {
		return 0, Problem("amount", "Nominal harus lebih dari 0.")
	}
	if in.FromBranchID == in.ToBranchID && in.FromAccountID == in.ToAccountID {
		return 0, Problem("to_account_id", "Asal dan tujuan transfer tidak boleh sama.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		for _, id := range []int64{in.FromAccountID, in.ToAccountID} {
			if _, err := CashAccount(ctx, id); err != nil {
				return 0, err
			}
		}
		id, err := db.Table("cash_transfers").InsertGetID(ctx, db.Values{
			"from_branch_id": in.FromBranchID, "to_branch_id": in.ToBranchID,
			"from_account_id": in.FromAccountID, "to_account_id": in.ToAccountID,
			"transfer_date": in.Date, "amount": in.Amount, "note": in.Note,
			"created_by": in.CreatedBy, "created_at": time.Now(),
		})
		if err != nil {
			return 0, err
		}
		description := "Pindah kas"
		if in.Note != "" {
			description += ": " + in.Note
		}
		entry := Entry{
			BranchID: in.FromBranchID, Date: in.Date, Description: description,
			SourceType: "cash_transfer", SourceID: id, Event: "recorded", UserID: in.CreatedBy,
		}
		if in.FromBranchID == in.ToBranchID {
			entry.Lines = []Line{DebitAccount(in.ToAccountID, in.Amount), CreditAccount(in.FromAccountID, in.Amount)}
			_, err = Post(ctx, entry)
			return id, err
		}
		target := entry
		target.BranchID = in.ToBranchID
		return id, PostInterBranch(ctx, entry, target, Line{AccountID: in.FromAccountID}, Line{AccountID: in.ToAccountID}, in.Amount)
	})
}
