package services

import (
	"context"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type ChartRow struct {
	Code, Name, Type, Key, Section string
	Cash, Quick                    bool
}

// AppChart holds the accounts that only this kind of business needs.
var AppChart = []ChartRow{
	{Code: "1202", Name: "Kasbon Karyawan", Type: models.Asset, Key: models.KeyWorkerAdvance},
	{Code: "1302", Name: "Pesanan Sedang Dikerjakan", Type: models.Asset, Key: models.KeyWIP},
}

func Chart() []ChartRow { return append(append([]ChartRow{}, BaseChart...), AppChart...) }

// BaseChart is shared by every app built from the starter.
var BaseChart = []ChartRow{
	{Code: "1101", Name: "Kas Tunai", Type: models.Asset, Key: models.KeyCash, Cash: true},
	{Code: "1102", Name: "Bank & QRIS", Type: models.Asset, Key: models.KeyBank, Cash: true},
	{Code: "1201", Name: "Piutang Pelanggan", Type: models.Asset, Key: models.KeyReceivable},
	{Code: "1301", Name: "Persediaan", Type: models.Asset, Key: models.KeyInventory},
	{Code: "1501", Name: "Peralatan Usaha", Type: models.Asset, Section: "investing", Quick: true},
	{Code: "1901", Name: "Hubungan Antar Cabang", Type: models.Asset, Key: models.KeyInterBranch},
	{Code: "2101", Name: "Utang Pemasok", Type: models.Liability, Key: models.KeyPayable},
	{Code: "2102", Name: "Uang Muka Pelanggan", Type: models.Liability, Key: models.KeyCustomerDeposit},
	{Code: "2103", Name: "Upah Belum Dibayar", Type: models.Liability, Key: models.KeyWagesPayable},
	{Code: "2201", Name: "Pinjaman", Type: models.Liability, Section: "financing", Quick: true},
	{Code: "3101", Name: "Modal Pemilik", Type: models.Equity, Key: models.KeyCapital, Section: "financing", Quick: true},
	{Code: "3102", Name: "Ambil Pribadi (Prive)", Type: models.Equity, Key: models.KeyDrawing, Section: "financing", Quick: true},
	{Code: "4101", Name: "Penjualan", Type: models.Revenue, Key: models.KeySales},
	{Code: "4102", Name: "Potongan Penjualan", Type: models.Revenue, Key: models.KeyDiscount},
	{Code: "4901", Name: "Pendapatan Lain", Type: models.Revenue, Key: models.KeyOtherRevenue, Quick: true},
	{Code: "5101", Name: "Harga Pokok Penjualan", Type: models.Expense, Key: models.KeyCOGS},
	{Code: "5102", Name: "Kerugian Persediaan", Type: models.Expense, Key: models.KeyStockLoss},
	{Code: "6101", Name: "Gaji & Upah", Type: models.Expense, Key: models.KeyWages, Quick: true},
	{Code: "6102", Name: "Sewa Tempat", Type: models.Expense, Quick: true},
	{Code: "6103", Name: "Listrik, Air & Internet", Type: models.Expense, Quick: true},
	{Code: "6104", Name: "Transport & Bensin", Type: models.Expense, Quick: true},
	{Code: "6105", Name: "Perlengkapan & Kemasan", Type: models.Expense, Quick: true},
	{Code: "6106", Name: "Promosi & Iklan", Type: models.Expense, Quick: true},
	{Code: "6901", Name: "Biaya Lain", Type: models.Expense, Quick: true},
}

// InstallChart adds missing accounts and leaves existing ones alone, so it is safe to rerun.
func InstallChart(ctx context.Context, chart []ChartRow) error {
	now := time.Now()
	for _, row := range chart {
		var key *string
		if row.Key != "" {
			key = &row.Key
		}
		section := row.Section
		if section == "" {
			section = "operating"
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO accounts (code, name, type, system_key, is_cash, quick_entry, cash_section, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?) ON CONFLICT DO NOTHING`,
			row.Code, row.Name, row.Type, key, row.Cash, row.Quick, section, now, now); err != nil {
			return err
		}
	}
	return nil
}
