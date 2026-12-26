package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

// Line names an account by ID or, for business code, by system key.
type Line struct {
	AccountID int64
	Key       string
	Debit     int64
	Credit    int64
	Memo      string
}

func Debit(key string, amount int64) Line  { return Line{Key: key, Debit: amount} }
func Credit(key string, amount int64) Line { return Line{Key: key, Credit: amount} }

func DebitAccount(id, amount int64) Line  { return Line{AccountID: id, Debit: amount} }
func CreditAccount(id, amount int64) Line { return Line{AccountID: id, Credit: amount} }

// Entry is one balanced journal entry. SourceType, SourceID, and Event together
// identify the business event, and posting the same event twice fails.
type Entry struct {
	BranchID    int64
	Date        string
	Description string
	SourceType  string
	SourceID    int64
	Event       string
	UserID      *int64
	Lines       []Line
}

// Post writes a journal entry. Zero-amount lines are dropped; if nothing is left, no entry is written.
func Post(ctx context.Context, entry Entry) (int64, error) {
	return post(ctx, entry, nil)
}

func post(ctx context.Context, entry Entry, reversalOf *int64) (int64, error) {
	if !ValidDate(entry.Date) {
		return 0, Problem("date", "Tanggal tidak valid.")
	}
	if entry.BranchID <= 0 {
		return 0, Problem("branch_id", "Pilih cabang terlebih dahulu.")
	}

	var debit, credit int64
	lines := make([]Line, 0, len(entry.Lines))
	for _, line := range entry.Lines {
		if line.Debit < 0 || line.Credit < 0 || (line.Debit > 0 && line.Credit > 0) {
			return 0, Problem("lines", "Setiap baris jurnal hanya boleh berisi debit atau kredit, dan tidak boleh minus.")
		}
		if line.Debit == 0 && line.Credit == 0 {
			continue
		}
		debit += line.Debit
		credit += line.Credit
		lines = append(lines, line)
	}
	if debit != credit {
		return 0, Problem("lines", "Jurnal tidak seimbang: debit %d, kredit %d.", debit, credit)
	}
	if len(lines) == 0 {
		return 0, nil
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		if err := EnsureOpen(ctx, entry.Date); err != nil {
			return 0, err
		}
		number, err := NextNumber(ctx, entry.BranchID, "JU", entry.Date)
		if err != nil {
			return 0, err
		}
		id, err := db.Table("journal_entries").InsertGetID(ctx, db.Values{
			"branch_id":    entry.BranchID,
			"number":       number,
			"entry_date":   entry.Date,
			"description":  strings.TrimSpace(entry.Description),
			"source_type":  entry.SourceType,
			"source_id":    entry.SourceID,
			"source_event": entry.Event,
			"reversal_of":  reversalOf,
			"created_by":   entry.UserID,
			"created_at":   time.Now(),
		})
		if err != nil {
			if db.IsUniqueViolation(err) {
				return 0, Problem("source", "Transaksi ini sudah tercatat di pembukuan.")
			}
			return 0, err
		}
		for _, line := range lines {
			accountID := line.AccountID
			if accountID == 0 {
				account, err := AccountByKey(ctx, line.Key)
				if err != nil {
					return 0, err
				}
				accountID = account.ID
			}
			if err := db.Table("journal_lines").Insert(ctx, db.Values{
				"entry_id":   id,
				"account_id": accountID,
				"debit":      line.Debit,
				"credit":     line.Credit,
				"memo":       line.Memo,
			}); err != nil {
				return 0, err
			}
		}
		return id, nil
	})
}

// Reverse cancels every live entry of a business event by posting its mirror image on date.
// Posted entries are never edited or deleted.
func Reverse(ctx context.Context, sourceType string, sourceID int64, event, date, reason string, userID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		entries, err := db.Select[models.JournalEntry](ctx, `
			SELECT e.* FROM journal_entries e
			WHERE e.source_type = ? AND e.source_id = ? AND e.source_event = ? AND e.reversal_of IS NULL
			AND NOT EXISTS (SELECT 1 FROM journal_entries r WHERE r.reversal_of = e.id)
			ORDER BY e.id`, sourceType, sourceID, event)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if date < entry.Date {
				return Problem("date", "Tanggal pembatalan tidak boleh sebelum tanggal transaksi.")
			}
			stored, err := db.Select[models.JournalLine](ctx, "SELECT * FROM journal_lines WHERE entry_id = ? ORDER BY id", entry.ID)
			if err != nil {
				return err
			}
			lines := make([]Line, 0, len(stored))
			for _, line := range stored {
				lines = append(lines, Line{AccountID: line.AccountID, Debit: line.Credit, Credit: line.Debit, Memo: line.Memo})
			}
			description := "Pembatalan " + entry.Number
			if reason = strings.TrimSpace(reason); reason != "" {
				description += ": " + reason
			}
			original := entry.ID
			if _, err := post(ctx, Entry{
				BranchID:    entry.BranchID,
				Date:        date,
				Description: description,
				SourceType:  sourceType,
				SourceID:    sourceID,
				Event:       event + ":void",
				UserID:      userID,
				Lines:       lines,
			}, &original); err != nil {
				return err
			}
		}
		return nil
	})
}

// PostInterBranch moves value between branches. Each branch gets its own balanced entry
// against the inter-branch account, which nets to zero in the combined report.
func PostInterBranch(ctx context.Context, from, to Entry, fromLine, toLine Line, amount int64) error {
	if from.BranchID == to.BranchID {
		return Problem("to_branch_id", "Cabang asal dan tujuan harus berbeda.")
	}
	fromLine.Debit, fromLine.Credit = 0, amount
	toLine.Debit, toLine.Credit = amount, 0
	return db.Transaction(ctx, func(ctx context.Context) error {
		from.Lines = []Line{Debit(models.KeyInterBranch, amount), fromLine}
		if _, err := Post(ctx, from); err != nil {
			return err
		}
		to.Lines = []Line{toLine, Credit(models.KeyInterBranch, amount)}
		_, err := Post(ctx, to)
		return err
	})
}

func AccountByKey(ctx context.Context, key string) (models.Account, error) {
	rows, err := db.Select[models.Account](ctx, "SELECT * FROM accounts WHERE system_key = ?", key)
	if err != nil {
		return models.Account{}, err
	}
	if len(rows) == 0 {
		return models.Account{}, Problem("account", "Akun %q belum ada di daftar akun.", key)
	}
	return rows[0], nil
}

func AccountByID(ctx context.Context, id int64) (models.Account, error) {
	rows, err := db.Select[models.Account](ctx, "SELECT * FROM accounts WHERE id = ? AND is_active = 1", id)
	if err != nil {
		return models.Account{}, err
	}
	if len(rows) == 0 {
		return models.Account{}, Problem("account_id", "Akun tidak ditemukan atau tidak aktif.")
	}
	return rows[0], nil
}

// CashAccount returns an active cash or bank account.
func CashAccount(ctx context.Context, id int64) (models.Account, error) {
	account, err := AccountByID(ctx, id)
	if err != nil {
		return account, err
	}
	if !account.IsCash {
		return account, Problem("cash_account_id", "Pilih akun kas atau bank.")
	}
	return account, nil
}

func EnsureOpen(ctx context.Context, date string) error {
	type row struct {
		Month string `db:"month"`
	}
	rows, err := db.Select[row](ctx, "SELECT month FROM period_closings WHERE month >= ? ORDER BY month DESC LIMIT 1", date[:7])
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		return Problem("date", "Pembukuan sampai %s sudah ditutup. Pakai tanggal setelahnya.", rows[0].Month)
	}
	return nil
}
