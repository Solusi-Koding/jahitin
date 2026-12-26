package models

import "time"

const (
	Asset     = "asset"
	Liability = "liability"
	Equity    = "equity"
	Revenue   = "revenue"
	Expense   = "expense"
)

// System keys let business code post to an account without knowing its code or name.
const (
	KeyCash            = "cash"
	KeyBank            = "bank"
	KeyReceivable      = "receivable"
	KeyInventory       = "inventory"
	KeyInterBranch     = "inter_branch"
	KeyPayable         = "payable"
	KeyCustomerDeposit = "customer_deposit"
	KeyWagesPayable    = "wages_payable"
	KeyCapital         = "capital"
	KeyDrawing         = "drawing"
	KeySales           = "sales"
	KeyDiscount        = "discount"
	KeyOtherRevenue    = "other_revenue"
	KeyCOGS            = "cogs"
	KeyWages           = "wages"
	KeyStockLoss       = "stock_loss"
)

type Account struct {
	ID          int64     `db:"id" json:"id"`
	Code        string    `db:"code" json:"code"`
	Name        string    `db:"name" json:"name"`
	Type        string    `db:"type" json:"type"`
	SystemKey   *string   `db:"system_key" json:"system_key"`
	IsCash      bool      `db:"is_cash" json:"is_cash"`
	QuickEntry  bool      `db:"quick_entry" json:"quick_entry"`
	CashSection string    `db:"cash_section" json:"cash_section"`
	IsActive    bool      `db:"is_active" json:"is_active"`
	CreatedAt   time.Time `db:"created_at" json:"-"`
	UpdatedAt   time.Time `db:"updated_at" json:"-"`
}

type JournalEntry struct {
	ID          int64     `db:"id" json:"id"`
	BranchID    int64     `db:"branch_id" json:"branch_id"`
	Number      string    `db:"number" json:"number"`
	Date        string    `db:"entry_date" json:"date"`
	Description string    `db:"description" json:"description"`
	SourceType  string    `db:"source_type" json:"source_type"`
	SourceID    int64     `db:"source_id" json:"source_id"`
	SourceEvent string    `db:"source_event" json:"source_event"`
	ReversalOf  *int64    `db:"reversal_of" json:"reversal_of"`
	CreatedBy   *int64    `db:"created_by" json:"created_by"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type JournalLine struct {
	ID        int64  `db:"id" json:"id"`
	EntryID   int64  `db:"entry_id" json:"entry_id"`
	AccountID int64  `db:"account_id" json:"account_id"`
	Debit     int64  `db:"debit" json:"debit"`
	Credit    int64  `db:"credit" json:"credit"`
	Memo      string `db:"memo" json:"memo"`
}

type CashEntry struct {
	ID            int64      `db:"id" json:"id"`
	BranchID      int64      `db:"branch_id" json:"branch_id"`
	Direction     string     `db:"direction" json:"direction"`
	Date          string     `db:"entry_date" json:"date"`
	AccountID     int64      `db:"account_id" json:"account_id"`
	CashAccountID int64      `db:"cash_account_id" json:"cash_account_id"`
	Amount        int64      `db:"amount" json:"amount"`
	Description   string     `db:"description" json:"description"`
	VoidedAt      *time.Time `db:"voided_at" json:"voided_at"`
	CreatedBy     *int64     `db:"created_by" json:"created_by"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
}

type CashTransfer struct {
	ID            int64     `db:"id" json:"id"`
	FromBranchID  int64     `db:"from_branch_id" json:"from_branch_id"`
	ToBranchID    int64     `db:"to_branch_id" json:"to_branch_id"`
	FromAccountID int64     `db:"from_account_id" json:"from_account_id"`
	ToAccountID   int64     `db:"to_account_id" json:"to_account_id"`
	Date          string    `db:"transfer_date" json:"date"`
	Amount        int64     `db:"amount" json:"amount"`
	Note          string    `db:"note" json:"note"`
	CreatedBy     *int64    `db:"created_by" json:"created_by"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
