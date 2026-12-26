package admin

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"jahitin/models"
	"jahitin/services"
)

// DateRange reads from and to, defaulting to this month so far.
func DateRange(r *web.Request) (string, string, error) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if to == "" {
		to = services.Today()
	}
	if from == "" && len(to) == 10 {
		from = to[:8] + "01"
	}
	if !services.ValidDate(from) || !services.ValidDate(to) || from > to {
		return "", "", services.Problem("from", "Rentang tanggal tidak valid.")
	}
	return from, to, nil
}

func ListAccounts(r *web.Request) *web.Response {
	accounts, err := db.Select[models.Account](r, "SELECT * FROM accounts ORDER BY code")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"accounts": accounts})
}

type AccountForm struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	IsCash     bool   `json:"is_cash"`
	QuickEntry bool   `json:"quick_entry"`
	IsActive   bool   `json:"is_active"`
}

func (f *AccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(12)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(models.Asset, models.Liability, models.Equity, models.Revenue, models.Expense)),
	)
}

func CreateAccount(r *web.Request) *web.Response {
	form, err := r.Validate[AccountForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.IsCash && form.Type != models.Asset {
		return web.Invalid("is_cash", "Akun kas atau bank harus bertipe aset.")
	}
	section := "operating"
	if form.Type == models.Equity {
		section = "financing"
	}
	now := time.Now()
	id, err := db.Table("accounts").InsertGetID(r, db.Values{
		"code": form.Code, "name": form.Name, "type": form.Type, "is_cash": form.IsCash,
		"quick_entry": form.QuickEntry && !form.IsCash, "cash_section": section, "is_active": true, "created_at": now, "updated_at": now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode akun sudah dipakai.")
		}
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

// UpdateAccount leaves code, type, and cash flag alone, because changing them would rewrite past reports.
func UpdateAccount(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[AccountForm]()
	if err != nil {
		return web.Fail(err)
	}
	account, err := db.Table("accounts").Find[models.Account](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if account.SystemKey != nil && !form.IsActive {
		return web.Invalid("is_active", "Akun ini dipakai otomatis oleh sistem dan tidak bisa dinonaktifkan.")
	}
	if _, err := db.Table("accounts").Where("id", "=", id).Update(r, db.Values{
		"name": form.Name, "quick_entry": form.QuickEntry && !account.IsCash, "is_active": form.IsActive, "updated_at": time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Reports(r *web.Request) *web.Response {
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	branch := ReadBranch(r)
	profit, err := services.ProfitAndLoss(r, branch, from, to)
	if err != nil {
		return web.Fail(err)
	}
	sheet, err := services.BalanceSheetAt(r, branch, to)
	if err != nil {
		return web.Fail(err)
	}
	cash, err := services.CashFlowBetween(r, branch, from, to)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"from": from, "to": to, "profit_loss": profit, "balance_sheet": sheet, "cash_flow": cash})
}

func Ledger(r *web.Request) *web.Response {
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	accountID, _ := strconv.ParseInt(r.URL.Query().Get("account_id"), 10, 64)
	report, err := services.AccountLedger(r, ReadBranch(r), accountID, from, to)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(report)
}

type journalRow struct {
	models.JournalEntry
	BranchName string `db:"branch_name" json:"branch_name"`
	Total      int64  `db:"total" json:"total"`
	Reversed   bool   `db:"reversed" json:"reversed"`
}

type journalLineRow struct {
	models.JournalLine
	AccountCode string `db:"account_code" json:"account_code"`
	AccountName string `db:"account_name" json:"account_name"`
}

func ListJournals(r *web.Request) *web.Response {
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	branch, page := ReadBranch(r), ParsePage(r, 20)
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, `SELECT COUNT(*) AS total FROM journal_entries
		WHERE (? = 0 OR branch_id = ?) AND entry_date >= ? AND entry_date <= ?`, branch, branch, from, to)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[journalRow](r, `
		SELECT e.*, b.name AS branch_name,
			(SELECT COALESCE(SUM(debit), 0) FROM journal_lines WHERE entry_id = e.id) AS total,
			EXISTS (SELECT 1 FROM journal_entries x WHERE x.reversal_of = e.id) AS reversed
		FROM journal_entries e JOIN branches b ON b.id = e.branch_id
		WHERE (? = 0 OR e.branch_id = ?) AND e.entry_date >= ? AND e.entry_date <= ?
		ORDER BY e.entry_date DESC, e.id DESC LIMIT ? OFFSET ?`, branch, branch, from, to, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"journals": rows, "meta": BuildMeta(page, total.Total)})
}

func GetJournal(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	entry, err := db.SelectOne[journalRow](r, `
		SELECT e.*, b.name AS branch_name,
			(SELECT COALESCE(SUM(debit), 0) FROM journal_lines WHERE entry_id = e.id) AS total,
			EXISTS (SELECT 1 FROM journal_entries x WHERE x.reversal_of = e.id) AS reversed
		FROM journal_entries e JOIN branches b ON b.id = e.branch_id
		WHERE e.id = ?`, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, entry.BranchID) {
		return Forbidden()
	}
	lines, err := db.Select[journalLineRow](r, `
		SELECT l.*, a.code AS account_code, a.name AS account_name
		FROM journal_lines l JOIN accounts a ON a.id = l.account_id WHERE l.entry_id = ? ORDER BY l.id`, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"journal": entry, "lines": lines})
}

type JournalForm struct {
	BranchID    int64  `json:"branch_id"`
	Date        string `json:"date"`
	Description string `json:"description"`
	Lines       []struct {
		AccountID int64  `json:"account_id"`
		Debit     int64  `json:"debit"`
		Credit    int64  `json:"credit"`
		Memo      string `json:"memo"`
	} `json:"lines"`
}

func (f *JournalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Description, rule.Required, rule.Max(250)),
	)
}

// CreateJournal is for adjustments and opening balances. Daily transactions post their own entries.
func CreateJournal(r *web.Request) *web.Response {
	form, err := r.Validate[JournalForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	entry := services.Entry{
		BranchID: branch, Date: form.Date, Description: form.Description,
		// Manual entries have no source record, so a timestamp keeps the source key unique.
		SourceType: "manual", SourceID: time.Now().UnixNano(), Event: "recorded", UserID: UserID(r),
	}
	for _, line := range form.Lines {
		if _, err := services.AccountByID(r, line.AccountID); err != nil {
			return Fail(err)
		}
		entry.Lines = append(entry.Lines, services.Line{AccountID: line.AccountID, Debit: line.Debit, Credit: line.Credit, Memo: line.Memo})
	}
	id, err := services.Post(r, entry)
	if err != nil {
		return Fail(err)
	}
	if id == 0 {
		return web.Invalid("lines", "Isi minimal dua baris jurnal.")
	}
	return web.Created(map[string]any{"id": id})
}

func VoidJournal(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	entry, err := db.SelectOne[journalRow](r, `
		SELECT e.*, b.name AS branch_name,
			(SELECT COALESCE(SUM(debit), 0) FROM journal_lines WHERE entry_id = e.id) AS total,
			EXISTS (SELECT 1 FROM journal_entries x WHERE x.reversal_of = e.id) AS reversed
		FROM journal_entries e JOIN branches b ON b.id = e.branch_id
		WHERE e.id = ?`, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, entry.BranchID) {
		return Forbidden()
	}
	if entry.SourceType != "manual" {
		return web.Invalid("id", "Jurnal otomatis hanya bisa dibatalkan dari transaksi asalnya.")
	}
	if entry.ReversalOf != nil {
		return web.Invalid("id", "Jurnal pembalik tidak bisa dibatalkan.")
	}
	type flag struct {
		Reversed bool `db:"reversed"`
	}
	state, err := db.SelectOne[flag](r, "SELECT EXISTS (SELECT 1 FROM journal_entries WHERE reversal_of = ?) AS reversed", entry.ID)
	if err != nil {
		return web.Fail(err)
	}
	if state.Reversed {
		return web.Invalid("id", "Jurnal ini sudah dibatalkan.")
	}
	if err := services.Reverse(r, entry.SourceType, entry.SourceID, entry.SourceEvent, max(services.Today(), entry.Date), "", UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type closingRow struct {
	Month    string    `db:"month" json:"month"`
	ClosedAt time.Time `db:"closed_at" json:"closed_at"`
}

func ListClosings(r *web.Request) *web.Response {
	rows, err := db.Select[closingRow](r, "SELECT month, closed_at FROM period_closings ORDER BY month DESC")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"closings": rows})
}

type ClosingForm struct {
	Month string `json:"month"`
}

func (f *ClosingForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Month, rule.Required))
}

func CloseMonth(r *web.Request) *web.Response {
	form, err := r.Validate[ClosingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !services.ValidDate(form.Month+"-01") || form.Month >= services.Today()[:7] {
		return web.Invalid("month", "Hanya bulan yang sudah lewat yang bisa ditutup.")
	}
	if err := db.Table("period_closings").Insert(r, db.Values{"month": form.Month, "closed_by": UserID(r), "closed_at": time.Now()}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("month", "Bulan ini sudah ditutup.")
		}
		return web.Fail(err)
	}
	return web.NoContent()
}

// ReopenMonth only reopens the latest closing, so an open month never sits before a closed one.
func ReopenMonth(r *web.Request) *web.Response {
	month := r.PathValue("month")
	err := db.Transaction(r, func(ctx context.Context) error {
		rows, err := db.Select[closingRow](ctx, "SELECT month, closed_at FROM period_closings ORDER BY month DESC LIMIT 1")
		if err != nil {
			return err
		}
		if len(rows) == 0 || rows[0].Month != month {
			return services.Problem("month", "Buka dulu bulan terakhir yang ditutup.")
		}
		_, err = db.Exec(ctx, "DELETE FROM period_closings WHERE month = ?", month)
		return err
	})
	if err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func ExportLedger(r *web.Request) *web.Response {
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	branch := ReadBranch(r)
	type row struct {
		Date        string `db:"entry_date"`
		Number      string `db:"number"`
		Branch      string `db:"branch"`
		Description string `db:"description"`
		Code        string `db:"code"`
		Account     string `db:"account"`
		Debit       int64  `db:"debit"`
		Credit      int64  `db:"credit"`
	}
	rows, err := db.Select[row](r, `
		SELECT e.entry_date, e.number, b.name AS branch, e.description, a.code, a.name AS account, l.debit, l.credit
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
		JOIN accounts a ON a.id = l.account_id JOIN branches b ON b.id = e.branch_id
		WHERE (? = 0 OR e.branch_id = ?) AND e.entry_date >= ? AND e.entry_date <= ?
		ORDER BY e.entry_date, e.id, l.id`, branch, branch, from, to)
	if err != nil {
		return web.Fail(err)
	}
	out := [][]string{{"Tanggal", "No. Jurnal", "Cabang", "Keterangan", "Kode Akun", "Akun", "Debit", "Kredit"}}
	for _, x := range rows {
		out = append(out, []string{x.Date, x.Number, x.Branch, x.Description, x.Code, x.Account, strconv.FormatInt(x.Debit, 10), strconv.FormatInt(x.Credit, 10)})
	}
	return CSV("jurnal-"+from+"-"+to+".csv", out)
}
