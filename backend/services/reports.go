package services

import (
	"context"

	"go.laravel.com/db"

	"jahitin/models"
)

type Balance struct {
	AccountID int64  `db:"account_id" json:"account_id"`
	Code      string `db:"code" json:"code"`
	Name      string `db:"name" json:"name"`
	Type      string `db:"type" json:"type"`
	Debit     int64  `db:"debit" json:"debit"`
	Credit    int64  `db:"credit" json:"credit"`
	Amount    int64  `db:"amount" json:"amount"`
}

func debitNormal(accountType string) bool {
	return accountType == models.Asset || accountType == models.Expense
}

// Balances sums journal lines per account. An empty from means since the beginning,
// and branch 0 means every branch.
func Balances(ctx context.Context, branchID int64, from, to string) ([]Balance, error) {
	rows, err := db.Select[Balance](ctx, `
		SELECT a.id AS account_id, a.code, a.name, a.type,
			COALESCE(SUM(l.debit), 0) AS debit, COALESCE(SUM(l.credit), 0) AS credit, 0 AS amount
		FROM journal_lines l
		JOIN journal_entries e ON e.id = l.entry_id
		JOIN accounts a ON a.id = l.account_id
		WHERE (? = 0 OR e.branch_id = ?) AND e.entry_date >= ? AND e.entry_date <= ?
		GROUP BY a.id, a.code, a.name, a.type ORDER BY a.code`, branchID, branchID, from, to)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Amount = rows[i].Credit - rows[i].Debit
		if debitNormal(rows[i].Type) {
			rows[i].Amount = -rows[i].Amount
		}
	}
	return rows, nil
}

type ProfitLoss struct {
	Revenue      []Balance `json:"revenue"`
	Expenses     []Balance `json:"expenses"`
	TotalRevenue int64     `json:"total_revenue"`
	TotalExpense int64     `json:"total_expense"`
	NetProfit    int64     `json:"net_profit"`
}

func ProfitAndLoss(ctx context.Context, branchID int64, from, to string) (ProfitLoss, error) {
	report := ProfitLoss{Revenue: []Balance{}, Expenses: []Balance{}}
	rows, err := Balances(ctx, branchID, from, to)
	if err != nil {
		return report, err
	}
	for _, row := range rows {
		switch row.Type {
		case models.Revenue:
			report.Revenue = append(report.Revenue, row)
			report.TotalRevenue += row.Amount
		case models.Expense:
			report.Expenses = append(report.Expenses, row)
			report.TotalExpense += row.Amount
		}
	}
	report.NetProfit = report.TotalRevenue - report.TotalExpense
	return report, nil
}

type BalanceSheet struct {
	Assets           []Balance `json:"assets"`
	Liabilities      []Balance `json:"liabilities"`
	Equity           []Balance `json:"equity"`
	RetainedEarnings int64     `json:"retained_earnings"`
	TotalAssets      int64     `json:"total_assets"`
	TotalLiabilities int64     `json:"total_liabilities"`
	TotalEquity      int64     `json:"total_equity"`
}

// BalanceSheetAt derives retained earnings from all revenue and expense so far,
// so closing a month needs no closing entries.
func BalanceSheetAt(ctx context.Context, branchID int64, date string) (BalanceSheet, error) {
	report := BalanceSheet{Assets: []Balance{}, Liabilities: []Balance{}, Equity: []Balance{}}
	rows, err := Balances(ctx, branchID, "", date)
	if err != nil {
		return report, err
	}
	for _, row := range rows {
		if row.Amount == 0 {
			continue
		}
		switch row.Type {
		case models.Asset:
			report.Assets = append(report.Assets, row)
			report.TotalAssets += row.Amount
		case models.Liability:
			report.Liabilities = append(report.Liabilities, row)
			report.TotalLiabilities += row.Amount
		case models.Equity:
			report.Equity = append(report.Equity, row)
			report.TotalEquity += row.Amount
		case models.Revenue:
			report.RetainedEarnings += row.Amount
		case models.Expense:
			report.RetainedEarnings -= row.Amount
		}
	}
	report.TotalEquity += report.RetainedEarnings
	return report, nil
}

type CashFlowRow struct {
	Section string `db:"cash_section" json:"section"`
	Code    string `db:"code" json:"code"`
	Name    string `db:"name" json:"name"`
	Amount  int64  `db:"amount" json:"amount"`
}

type CashFlow struct {
	Opening int64         `json:"opening"`
	Rows    []CashFlowRow `json:"rows"`
	Net     int64         `json:"net"`
	Closing int64         `json:"closing"`
}

// CashFlowBetween explains cash movement by the non-cash side of each entry that touches cash.
// Entries balance, so those sides add up to exactly the change in cash.
func CashFlowBetween(ctx context.Context, branchID int64, from, to string) (CashFlow, error) {
	report := CashFlow{Rows: []CashFlowRow{}}
	type sum struct {
		Total int64 `db:"total"`
	}
	opening, err := db.SelectOne[sum](ctx, `
		SELECT COALESCE(SUM(l.debit - l.credit), 0) AS total
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id JOIN accounts a ON a.id = l.account_id
		WHERE a.is_cash = 1 AND (? = 0 OR e.branch_id = ?) AND e.entry_date < ?`, branchID, branchID, from)
	if err != nil {
		return report, err
	}
	rows, err := db.Select[CashFlowRow](ctx, `
		SELECT a.cash_section, a.code, a.name, SUM(l.credit - l.debit) AS amount
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id JOIN accounts a ON a.id = l.account_id
		WHERE a.is_cash = 0 AND (? = 0 OR e.branch_id = ?) AND e.entry_date >= ? AND e.entry_date <= ?
		AND EXISTS (SELECT 1 FROM journal_lines cl JOIN accounts ca ON ca.id = cl.account_id WHERE cl.entry_id = e.id AND ca.is_cash = 1)
		GROUP BY a.id, a.cash_section, a.code, a.name HAVING SUM(l.credit - l.debit) != 0 ORDER BY a.code`, branchID, branchID, from, to)
	if err != nil {
		return report, err
	}
	report.Opening = opening.Total
	report.Rows = append(report.Rows, rows...)
	for _, row := range rows {
		report.Net += row.Amount
	}
	report.Closing = report.Opening + report.Net
	return report, nil
}

type LedgerRow struct {
	EntryID     int64  `db:"entry_id" json:"entry_id"`
	Date        string `db:"entry_date" json:"date"`
	Number      string `db:"number" json:"number"`
	Description string `db:"description" json:"description"`
	BranchName  string `db:"branch_name" json:"branch_name"`
	Debit       int64  `db:"debit" json:"debit"`
	Credit      int64  `db:"credit" json:"credit"`
	Balance     int64  `db:"balance" json:"balance"`
}

type GeneralLedger struct {
	Account models.Account `json:"account"`
	Opening int64          `json:"opening"`
	Rows    []LedgerRow    `json:"rows"`
	Closing int64          `json:"closing"`
}

func AccountLedger(ctx context.Context, branchID, accountID int64, from, to string) (GeneralLedger, error) {
	report := GeneralLedger{Rows: []LedgerRow{}}
	account, err := db.SelectOne[models.Account](ctx, "SELECT * FROM accounts WHERE id = ?", accountID)
	if err != nil {
		return report, err
	}
	report.Account = account
	sign := int64(-1)
	if debitNormal(account.Type) {
		sign = 1
	}
	type sum struct {
		Total int64 `db:"total"`
	}
	opening, err := db.SelectOne[sum](ctx, `
		SELECT COALESCE(SUM(l.debit - l.credit), 0) AS total
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id
		WHERE l.account_id = ? AND (? = 0 OR e.branch_id = ?) AND e.entry_date < ?`, accountID, branchID, branchID, from)
	if err != nil {
		return report, err
	}
	rows, err := db.Select[LedgerRow](ctx, `
		SELECT e.id AS entry_id, e.entry_date, e.number, e.description, b.name AS branch_name, l.debit, l.credit, 0 AS balance
		FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id JOIN branches b ON b.id = e.branch_id
		WHERE l.account_id = ? AND (? = 0 OR e.branch_id = ?) AND e.entry_date >= ? AND e.entry_date <= ?
		ORDER BY e.entry_date, e.id, l.id`, accountID, branchID, branchID, from, to)
	if err != nil {
		return report, err
	}
	report.Opening = sign * opening.Total
	balance := report.Opening
	for i := range rows {
		balance += sign * (rows[i].Debit - rows[i].Credit)
		rows[i].Balance = balance
	}
	report.Rows = append(report.Rows, rows...)
	report.Closing = balance
	return report, nil
}
