package models

import "time"

type CompanySetting struct {
	ID                int64     `db:"id" json:"id"`
	BusinessName      string    `db:"business_name" json:"business_name"`
	Tagline           string    `db:"tagline" json:"tagline"`
	Description       string    `db:"description" json:"description"`
	Address           string    `db:"address" json:"address"`
	City              string    `db:"city" json:"city"`
	Phone             string    `db:"phone" json:"phone"`
	Whatsapp          string    `db:"whatsapp" json:"whatsapp"`
	Email             string    `db:"email" json:"email"`
	BankName          string    `db:"bank_name" json:"bank_name"`
	BankAccountNumber string    `db:"bank_account_number" json:"bank_account_number"`
	BankAccountHolder string    `db:"bank_account_holder" json:"bank_account_holder"`
	ReceiptFooter     string    `db:"receipt_footer" json:"receipt_footer"`
	CreatedAt         time.Time `db:"created_at" json:"-"`
	UpdatedAt         time.Time `db:"updated_at" json:"-"`
}

type Branch struct {
	ID        int64     `db:"id" json:"id"`
	Code      string    `db:"code" json:"code"`
	Name      string    `db:"name" json:"name"`
	Address   string    `db:"address" json:"address"`
	City      string    `db:"city" json:"city"`
	Phone     string    `db:"phone" json:"phone"`
	IsMain    bool      `db:"is_main" json:"is_main"`
	IsActive  bool      `db:"is_active" json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"-"`
	UpdatedAt time.Time `db:"updated_at" json:"-"`
}
