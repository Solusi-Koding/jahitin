package admin

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"jahitin/models"
	"jahitin/services"
)

type cashRow struct {
	models.CashEntry
	AccountName string `db:"account_name" json:"account_name"`
	CashName    string `db:"cash_name" json:"cash_name"`
	BranchName  string `db:"branch_name" json:"branch_name"`
}

func ListCash(r *web.Request) *web.Response {
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	branch, page := ReadBranch(r), ParsePage(r, 20)
	type sums struct {
		Total int64 `db:"total"`
		In    int64 `db:"money_in"`
		Out   int64 `db:"money_out"`
	}
	total, err := db.SelectOne[sums](r, `
		SELECT COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN direction = 'in' AND voided_at IS NULL THEN amount ELSE 0 END), 0) AS money_in,
			COALESCE(SUM(CASE WHEN direction = 'out' AND voided_at IS NULL THEN amount ELSE 0 END), 0) AS money_out
		FROM cash_entries WHERE (? = 0 OR branch_id = ?) AND entry_date >= ? AND entry_date <= ?`, branch, branch, from, to)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[cashRow](r, `
		SELECT c.*, a.name AS account_name, k.name AS cash_name, b.name AS branch_name
		FROM cash_entries c JOIN accounts a ON a.id = c.account_id JOIN accounts k ON k.id = c.cash_account_id JOIN branches b ON b.id = c.branch_id
		WHERE (? = 0 OR c.branch_id = ?) AND c.entry_date >= ? AND c.entry_date <= ?
		ORDER BY c.entry_date DESC, c.id DESC LIMIT ? OFFSET ?`, branch, branch, from, to, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"entries": rows, "money_in": total.In, "money_out": total.Out, "meta": BuildMeta(page, total.Total)})
}

type CashForm struct {
	BranchID      int64  `json:"branch_id"`
	Direction     string `json:"direction"`
	Date          string `json:"date"`
	AccountID     int64  `json:"account_id"`
	CashAccountID int64  `json:"cash_account_id"`
	Amount        int64  `json:"amount"`
	Description   string `json:"description"`
}

func (f *CashForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Direction, rule.Required, rule.In("in", "out")),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Description, rule.Max(250)),
	)
}

func CreateCash(r *web.Request) *web.Response {
	form, err := r.Validate[CashForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	id, err := services.RecordCash(r, services.CashInput{
		BranchID: branch, Direction: form.Direction, Date: form.Date, AccountID: form.AccountID,
		CashAccountID: form.CashAccountID, Amount: form.Amount, Description: strings.TrimSpace(form.Description), UserID: UserID(r),
	})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func VoidCash(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	entry, err := db.Table("cash_entries").Find[models.CashEntry](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, entry.BranchID) {
		return Forbidden()
	}
	if err := services.VoidCash(r, entry, "", UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type TransferForm struct {
	FromBranchID  int64  `json:"from_branch_id"`
	ToBranchID    int64  `json:"to_branch_id"`
	FromAccountID int64  `json:"from_account_id"`
	ToAccountID   int64  `json:"to_account_id"`
	Date          string `json:"date"`
	Amount        int64  `json:"amount"`
	Note          string `json:"note"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ToBranchID, rule.Required),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Note, rule.Max(250)),
	)
}

func CreateTransfer(r *web.Request) *web.Response {
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}
	from, err := WriteBranch(r, form.FromBranchID)
	if err != nil {
		return Fail(err)
	}
	active, err := db.Table("branches").Where("id", "=", form.ToBranchID).Where("is_active", "=", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if active == 0 {
		return web.Invalid("to_branch_id", "Cabang tujuan tidak ditemukan.")
	}
	id, err := services.TransferCash(r, models.CashTransfer{
		FromBranchID: from, ToBranchID: form.ToBranchID, FromAccountID: form.FromAccountID, ToAccountID: form.ToAccountID,
		Date: form.Date, Amount: form.Amount, Note: strings.TrimSpace(form.Note), CreatedBy: UserID(r),
	})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}
