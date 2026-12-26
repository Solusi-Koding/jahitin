package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type stock struct {
	Qty   int64 `db:"qty"`
	Value int64 `db:"value"`
}

func stockOf(ctx context.Context, branchID, materialID int64) (stock, error) {
	rows, err := db.Select[stock](ctx, "SELECT qty, value FROM material_stocks WHERE branch_id = ? AND material_id = ?", branchID, materialID)
	if err != nil || len(rows) == 0 {
		return stock{}, err
	}
	return rows[0], nil
}

// cost values an outgoing quantity at moving average. Taking the last of it takes all remaining value.
func (s stock) cost(qty int64) int64 {
	if qty >= s.Qty {
		return s.Value
	}
	return (s.Value*qty + s.Qty/2) / s.Qty
}

func shiftStock(ctx context.Context, branchID, materialID, qty, value int64) error {
	_, err := db.Exec(ctx, `INSERT INTO material_stocks (branch_id, material_id, qty, value) VALUES (?, ?, ?, ?)
		ON CONFLICT (branch_id, material_id) DO UPDATE SET qty = qty + excluded.qty, value = value + excluded.value`,
		branchID, materialID, qty, value)
	return err
}

type MoveInput struct {
	BranchID      int64
	ToBranchID    int64
	MaterialID    int64
	Date          string
	Qty           int64
	Total         int64
	OrderID       int64
	CashAccountID int64
	OnCredit      bool
	Note          string
	RequestKey    string
	UserID        *int64
}

const maxStockQty = 100_000_000

func (in MoveInput) check(ctx context.Context) (models.Material, error) {
	var m models.Material
	if !ValidDate(in.Date) || in.Date > Today() || len(in.Note) > 250 {
		return m, Problem("date", "Tanggal atau catatan tidak valid.")
	}
	if in.Qty == 0 || in.Qty > maxStockQty || in.Qty < -maxStockQty {
		return m, Problem("qty", "Isi jumlah bahan.")
	}
	m, err := db.Table("materials").Find[models.Material](ctx, in.MaterialID)
	if err != nil {
		return m, Problem("material_id", "Pilih bahan.")
	}
	return m, nil
}

func (in MoveInput) insert(ctx context.Context, branchID int64, kind string, qty, value int64, orderID *int64) (int64, error) {
	id, err := db.Table("material_moves").InsertGetID(ctx, db.Values{
		"branch_id": branchID, "material_id": in.MaterialID, "move_date": in.Date, "kind": kind, "qty": qty, "value": value,
		"order_id": orderID, "note": strings.TrimSpace(in.Note), "on_credit": kind == "beli" && in.OnCredit,
		"request_key": optionalKey(in.RequestKey), "created_by": in.UserID, "created_at": time.Now(),
	})
	if err != nil {
		return 0, duplicate(err)
	}
	return id, shiftStock(ctx, branchID, in.MaterialID, qty, value)
}

func shortage(m models.Material, have int64) error {
	return Problem("qty", "Stok %s tidak cukup, tersisa %s.", m.Name, Quantity(have, m.Unit))
}

func BuyMaterial(ctx context.Context, in MoveInput) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		m, err := in.check(ctx)
		if err != nil {
			return 0, err
		}
		if in.Qty < 0 || in.Total <= 0 {
			return 0, Problem("total", "Isi jumlah dan total harga beli.")
		}
		credit := Credit(models.KeyPayable, in.Total)
		if !in.OnCredit {
			if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
				return 0, err
			}
			credit = Line{AccountID: in.CashAccountID, Credit: in.Total}
		}
		id, err := in.insert(ctx, in.BranchID, "beli", in.Qty, in.Total, nil)
		if err != nil {
			return 0, err
		}
		_, err = Post(ctx, Entry{
			BranchID: in.BranchID, Date: in.Date, Description: "Beli " + m.Name, SourceType: "material_move", SourceID: id,
			Event: "recorded", UserID: in.UserID, Lines: []Line{Debit(models.KeyInventory, in.Total), credit},
		})
		return id, err
	})
}

func PaySupplier(ctx context.Context, moveID, amount, cashAccountID int64, date string, userID *int64) error {
	if amount <= 0 || !ValidDate(date) || date > Today() {
		return Problem("amount", "Isi nominal dan tanggal yang benar.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		move, err := db.SelectOne[models.MaterialMove](ctx, "SELECT m.*, '' AS material_name, '' AS unit FROM material_moves m WHERE id = ?", moveID)
		if err != nil {
			return err
		}
		if !move.OnCredit || amount > move.Value-move.Paid {
			return Problem("amount", "Kelebihan bayar. Sisa utang %s.", Rupiah(max(move.Value-move.Paid, 0)))
		}
		if _, err := CashAccount(ctx, cashAccountID); err != nil {
			return err
		}
		id, err := db.Table("supplier_payments").InsertGetID(ctx, db.Values{
			"move_id": moveID, "pay_date": date, "amount": amount, "cash_account_id": cashAccountID, "created_by": userID, "created_at": time.Now(),
		})
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "UPDATE material_moves SET paid = paid + ? WHERE id = ?", amount, moveID); err != nil {
			return err
		}
		_, err = Post(ctx, Entry{
			BranchID: move.BranchID, Date: date, Description: "Bayar utang bahan", SourceType: "supplier_payment", SourceID: id,
			Event: "recorded", UserID: userID, Lines: []Line{Debit(models.KeyPayable, amount), {AccountID: cashAccountID, Credit: amount}},
		})
		return err
	})
}

// UseMaterial moves stock into an order's work in process.
func UseMaterial(ctx context.Context, in MoveInput) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		m, err := in.check(ctx)
		if err != nil {
			return 0, err
		}
		order, err := FindOrder(ctx, in.OrderID)
		if err != nil {
			return 0, err
		}
		if order.Status == models.StatusDone || order.Status == models.StatusCancelled || order.Status == models.StatusQuote {
			return 0, Problem("order_id", "Pesanan berstatus %s tidak memakai bahan.", StatusLabel[order.Status])
		}
		s, err := stockOf(ctx, order.BranchID, m.ID)
		if err != nil {
			return 0, err
		}
		if in.Qty < 0 || in.Qty > s.Qty {
			return 0, shortage(m, s.Qty)
		}
		value := s.cost(in.Qty)
		id, err := in.insert(ctx, order.BranchID, "pakai", -in.Qty, -value, &order.ID)
		if err != nil {
			return 0, err
		}
		_, err = Post(ctx, Entry{
			BranchID: order.BranchID, Date: in.Date, Description: m.Name + " untuk " + order.Number, SourceType: "material_move",
			SourceID: id, Event: "recorded", UserID: in.UserID, Lines: []Line{Debit(models.KeyWIP, value), Credit(models.KeyInventory, value)},
		})
		return id, err
	})
}

// AdjustMaterial applies a signed stock count difference.
func AdjustMaterial(ctx context.Context, in MoveInput) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		m, err := in.check(ctx)
		if err != nil {
			return 0, err
		}
		if strings.TrimSpace(in.Note) == "" {
			return 0, Problem("note", "Tulis alasan penyesuaian.")
		}
		s, err := stockOf(ctx, in.BranchID, m.ID)
		if err != nil {
			return 0, err
		}
		if s.Qty+in.Qty < 0 {
			return 0, shortage(m, s.Qty)
		}
		var value int64
		lines := []Line{}
		if in.Qty < 0 {
			value = -s.cost(-in.Qty)
			lines = []Line{Debit(models.KeyStockLoss, -value), Credit(models.KeyInventory, -value)}
		} else {
			if s.Qty == 0 {
				return 0, Problem("qty", "Stok kosong. Catat sebagai pembelian supaya ada harganya.")
			}
			value = (s.Value*in.Qty + s.Qty/2) / s.Qty
			lines = []Line{Debit(models.KeyInventory, value), Credit(models.KeyStockLoss, value)}
		}
		id, err := in.insert(ctx, in.BranchID, "koreksi", in.Qty, value, nil)
		if err != nil {
			return 0, err
		}
		_, err = Post(ctx, Entry{
			BranchID: in.BranchID, Date: in.Date, Description: "Koreksi stok " + m.Name, SourceType: "material_move",
			SourceID: id, Event: "recorded", UserID: in.UserID, Lines: lines,
		})
		return id, err
	})
}

func TransferMaterial(ctx context.Context, in MoveInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		m, err := in.check(ctx)
		if err != nil {
			return err
		}
		if in.ToBranchID == in.BranchID {
			return Problem("to_branch_id", "Cabang asal dan tujuan harus berbeda.")
		}
		n, err := db.Table("branches").Where("id", "=", in.ToBranchID).Where("is_active", "=", true).Count(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return Problem("to_branch_id", "Cabang tujuan tidak ditemukan.")
		}
		s, err := stockOf(ctx, in.BranchID, m.ID)
		if err != nil {
			return err
		}
		if in.Qty < 0 || in.Qty > s.Qty {
			return shortage(m, s.Qty)
		}
		value := s.cost(in.Qty)
		out, err := in.insert(ctx, in.BranchID, "kirim", -in.Qty, -value, nil)
		if err != nil {
			return err
		}
		in.RequestKey = ""
		if _, err := in.insert(ctx, in.ToBranchID, "terima", in.Qty, value, nil); err != nil {
			return err
		}
		entry := Entry{BranchID: in.BranchID, Date: in.Date, Description: "Pindah bahan " + m.Name, SourceType: "material_transfer", SourceID: out, Event: "recorded", UserID: in.UserID}
		target := entry
		target.BranchID = in.ToBranchID
		if value == 0 {
			return nil
		}
		return PostInterBranch(ctx, entry, target, Line{Key: models.KeyInventory}, Line{Key: models.KeyInventory}, value)
	})
}

// Quantity formats stock for messages and documents. Metres are stored as centimetres.
func Quantity(qty int64, unit string) string {
	if unit != "m" {
		return Problem("", "%d %s", qty, unit).Error()
	}
	sign := ""
	if qty < 0 {
		sign, qty = "-", -qty
	}
	return Problem("", "%s%d,%02d m", sign, qty/100, qty%100).Error()
}
