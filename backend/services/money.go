package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

func Rupiah(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := fmt.Sprintf("%d", n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return sign + "Rp " + s
}

type sumRow struct {
	Total int64 `db:"total"`
}

func sum(ctx context.Context, query string, args ...any) (int64, error) {
	row, err := db.SelectOne[sumRow](ctx, query, args...)
	return row.Total, err
}

func Paid(ctx context.Context, orderID int64) (int64, error) {
	return sum(ctx, "SELECT COALESCE(SUM(amount), 0) AS total FROM payments WHERE order_id = ? AND voided_at IS NULL", orderID)
}

// depositBalance is money received for pieces not yet delivered.
func depositBalance(ctx context.Context, orderID int64) (int64, error) {
	return sum(ctx, `SELECT COALESCE((SELECT SUM(to_deposit) FROM payments WHERE order_id = ? AND voided_at IS NULL), 0)
		- COALESCE((SELECT SUM(deposit_used) FROM deliveries WHERE order_id = ?), 0) AS total`, orderID, orderID)
}

func receivableBalance(ctx context.Context, orderID int64) (int64, error) {
	return sum(ctx, `SELECT COALESCE((SELECT SUM(gross - discount - deposit_used) FROM deliveries WHERE order_id = ?), 0)
		- COALESCE((SELECT SUM(to_receivable) FROM payments WHERE order_id = ? AND voided_at IS NULL), 0) AS total`, orderID, orderID)
}

// workInProcess is the wage and material cost of an order not yet moved to cost of sales.
func workInProcess(ctx context.Context, orderID int64) (int64, error) {
	return sum(ctx, `SELECT COALESCE((SELECT SUM(amount) FROM work_logs WHERE order_id = ? AND voided_at IS NULL), 0)
		+ COALESCE((SELECT -SUM(value) FROM material_moves WHERE order_id = ?), 0)
		- COALESCE((SELECT SUM(cost) FROM deliveries WHERE order_id = ?), 0) AS total`, orderID, orderID, orderID)
}

type PaymentInput struct {
	OrderID       int64
	Date          string
	Amount        int64
	CashAccountID int64
	RequestKey    string
	UserID        *int64
}

// RecordPayment clears delivered receivables first; the rest is a customer deposit.
func RecordPayment(ctx context.Context, in PaymentInput) (int64, error) {
	if in.Amount <= 0 {
		return 0, Problem("amount", "Nominal harus lebih dari 0.")
	}
	if !ValidDate(in.Date) || in.Date > Today() {
		return 0, Problem("date", "Tanggal pembayaran tidak valid.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		order, err := FindOrder(ctx, in.OrderID)
		if err != nil {
			return 0, err
		}
		if order.Status == models.StatusCancelled {
			return 0, Problem("amount", "Pesanan ini sudah dibatalkan.")
		}
		if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
			return 0, err
		}
		paid, err := Paid(ctx, order.ID)
		if err != nil {
			return 0, err
		}
		if in.Amount > order.Total-paid {
			return 0, Problem("amount", "Kelebihan bayar. Sisa tagihan hanya %s.", Rupiah(order.Total-paid))
		}
		receivable, err := receivableBalance(ctx, order.ID)
		if err != nil {
			return 0, err
		}
		toReceivable := min(max(receivable, 0), in.Amount)
		kind := "cicilan"
		switch {
		case in.Amount == order.Total-paid:
			kind = "pelunasan"
		case paid == 0:
			kind = "dp"
		}
		id, err := db.Table("payments").InsertGetID(ctx, db.Values{
			"order_id": order.ID, "branch_id": order.BranchID, "pay_date": in.Date, "amount": in.Amount,
			"to_deposit": in.Amount - toReceivable, "to_receivable": toReceivable, "cash_account_id": in.CashAccountID,
			"kind": kind, "request_key": optionalKey(in.RequestKey), "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, duplicate(err)
		}
		if _, err := Post(ctx, Entry{
			BranchID: order.BranchID, Date: in.Date, Description: "Pembayaran " + order.Number,
			SourceType: "payment", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{
				{AccountID: in.CashAccountID, Debit: in.Amount},
				Credit(models.KeyReceivable, toReceivable),
				Credit(models.KeyCustomerDeposit, in.Amount-toReceivable),
			},
		}); err != nil {
			return 0, err
		}
		if order.Status == models.StatusWaitDP || order.Status == models.StatusQuote {
			if paid+in.Amount >= order.DPRequired {
				if _, err := db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"status": models.StatusWaitDesign}); err != nil {
					return 0, err
				}
			}
		}
		return id, nil
	})
}

func VoidPayment(ctx context.Context, id int64, userID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		p, err := db.SelectOne[models.Payment](ctx, "SELECT p.*, '' AS cash_name FROM payments p WHERE id = ?", id)
		if err != nil {
			return err
		}
		if p.VoidedAt != nil {
			return Problem("id", "Pembayaran ini sudah dibatalkan.")
		}
		order, err := FindOrder(ctx, p.OrderID)
		if err != nil {
			return err
		}
		if order.Status == models.StatusCancelled {
			return Problem("id", "Pesanan sudah dibatalkan.")
		}
		deposit, err := depositBalance(ctx, order.ID)
		if err != nil {
			return err
		}
		if p.ToDeposit > deposit {
			return Problem("id", "Uang muka ini sudah dipakai pada pengiriman, tidak bisa dibatalkan.")
		}
		if _, err := db.Exec(ctx, "UPDATE payments SET voided_at = ? WHERE id = ?", time.Now(), id); err != nil {
			return err
		}
		if order.Status == models.StatusWaitDesign {
			paid, err := Paid(ctx, order.ID)
			if err != nil {
				return err
			}
			if paid < order.DPRequired {
				if _, err := db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"status": models.StatusWaitDP}); err != nil {
					return err
				}
			}
		}
		return Reverse(ctx, "payment", id, "recorded", max(Today(), p.Date), "", userID)
	})
}

type DeliveryLine struct {
	ItemID int64 `json:"item_id"`
	Qty    int64 `json:"qty"`
}

type DeliveryInput struct {
	OrderID    int64
	Date       string
	Lines      []DeliveryLine
	Note       string
	RequestKey string
	UserID     *int64
}

// RecordDelivery recognises revenue and cost in proportion to delivered pieces.
// The last delivery takes whatever rounding left behind.
func RecordDelivery(ctx context.Context, in DeliveryInput) (int64, error) {
	if !ValidDate(in.Date) || in.Date > Today() {
		return 0, Problem("date", "Tanggal serah terima tidak valid.")
	}
	if len(in.Note) > 250 {
		return 0, Problem("note", "Catatan terlalu panjang.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		order, err := FindOrder(ctx, in.OrderID)
		if err != nil {
			return 0, err
		}
		if order.Status != models.StatusProduction && order.Status != models.StatusReady {
			return 0, Problem("lines", "Pesanan berstatus %s belum bisa diserahkan.", StatusLabel[order.Status])
		}
		items, err := Items(ctx, order.ID)
		if err != nil {
			return 0, err
		}
		var before, now int64
		for _, item := range items {
			before += item.DeliveredQty
		}
		asked := map[int64]int64{}
		for _, line := range in.Lines {
			if line.Qty < 0 {
				return 0, Problem("lines", "Jumlah tidak boleh minus.")
			}
			asked[line.ItemID] += line.Qty
		}
		lines := []DeliveryLine{}
		for _, item := range items {
			qty := asked[item.ID]
			delete(asked, item.ID)
			if qty == 0 {
				continue
			}
			if ready := finished(item) - item.DeliveredQty; qty > ready {
				return 0, Problem("lines", "%s: yang sudah jadi dan belum diserahkan hanya %d potong.", item.Name, ready)
			}
			if _, err := db.Exec(ctx, "UPDATE order_items SET delivered_qty = delivered_qty + ? WHERE id = ?", qty, item.ID); err != nil {
				return 0, err
			}
			now += qty
			lines = append(lines, DeliveryLine{ItemID: item.ID, Qty: qty})
		}
		if now == 0 || len(asked) > 0 {
			return 0, Problem("lines", "Isi jumlah yang diserahkan.")
		}
		type done struct {
			Gross    int64 `db:"gross"`
			Discount int64 `db:"discount"`
		}
		prior, err := db.SelectOne[done](ctx, "SELECT COALESCE(SUM(gross), 0) AS gross, COALESCE(SUM(discount), 0) AS discount FROM deliveries WHERE order_id = ?", order.ID)
		if err != nil {
			return 0, err
		}
		wip, err := workInProcess(ctx, order.ID)
		if err != nil {
			return 0, err
		}
		gross, discount, cost := order.Subtotal*(before+now)/order.Qty-prior.Gross, order.Discount*(before+now)/order.Qty-prior.Discount, wip*now/(order.Qty-before)
		revenue := gross - discount
		deposit, err := depositBalance(ctx, order.ID)
		if err != nil {
			return 0, err
		}
		used := min(max(deposit, 0), revenue)
		id, err := db.Table("deliveries").InsertGetID(ctx, db.Values{
			"order_id": order.ID, "branch_id": order.BranchID, "delivery_date": in.Date, "qty": now,
			"gross": gross, "discount": discount, "deposit_used": used, "cost": cost, "note": strings.TrimSpace(in.Note),
			"lines": toJSON(lines), "request_key": optionalKey(in.RequestKey), "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, duplicate(err)
		}
		entry := Entry{
			BranchID: order.BranchID, Date: in.Date, Description: fmt.Sprintf("Serah terima %d potong %s", now, order.Number),
			SourceType: "delivery", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{
				Debit(models.KeyCustomerDeposit, used),
				Debit(models.KeyReceivable, revenue-used),
				Debit(models.KeyDiscount, discount),
				Credit(models.KeySales, gross),
			},
		}
		if cost >= 0 {
			entry.Lines = append(entry.Lines, Debit(models.KeyCOGS, cost), Credit(models.KeyWIP, cost))
		} else {
			entry.Lines = append(entry.Lines, Debit(models.KeyWIP, -cost), Credit(models.KeyCOGS, -cost))
		}
		if _, err := Post(ctx, entry); err != nil {
			return 0, err
		}
		if before+now == order.Qty {
			if _, err := db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"status": models.StatusDone}); err != nil {
				return 0, err
			}
		}
		return id, nil
	})
}

type CancelInput struct {
	OrderID       int64
	Reason        string
	Money         string
	CashAccountID int64
	UserID        *int64
}

// CancelOrder writes off work already spent and settles any deposit by refunding or keeping it.
func CancelOrder(ctx context.Context, in CancelInput) error {
	reason := strings.TrimSpace(in.Reason)
	if len(reason) < 3 || len(reason) > 300 {
		return Problem("reason", "Tulis alasan pembatalan.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := FindOrder(ctx, in.OrderID)
		if err != nil {
			return err
		}
		if order.Status == models.StatusDone || order.Status == models.StatusCancelled {
			return Problem("status", "Pesanan berstatus %s tidak bisa dibatalkan.", StatusLabel[order.Status])
		}
		delivered, err := sum(ctx, "SELECT COUNT(*) AS total FROM deliveries WHERE order_id = ?", order.ID)
		if err != nil {
			return err
		}
		if delivered > 0 {
			return Problem("status", "Sebagian barang sudah diserahkan, pesanan tidak bisa dibatalkan.")
		}
		deposit, err := depositBalance(ctx, order.ID)
		if err != nil {
			return err
		}
		wip, err := workInProcess(ctx, order.ID)
		if err != nil {
			return err
		}
		lines := []Line{Debit(models.KeyStockLoss, max(wip, 0)), Credit(models.KeyWIP, max(wip, 0))}
		if deposit > 0 {
			switch in.Money {
			case "kembali":
				if _, err := CashAccount(ctx, in.CashAccountID); err != nil {
					return err
				}
				lines = append(lines, Debit(models.KeyCustomerDeposit, deposit), Line{AccountID: in.CashAccountID, Credit: deposit})
			case "hangus":
				lines = append(lines, Debit(models.KeyCustomerDeposit, deposit), Credit(models.KeyOtherRevenue, deposit))
			default:
				return Problem("money", "Pilih: uang %s dikembalikan atau hangus.", Rupiah(deposit))
			}
		}
		if _, err := Post(ctx, Entry{
			BranchID: order.BranchID, Date: Today(), Description: "Pembatalan pesanan " + order.Number,
			SourceType: "order", SourceID: order.ID, Event: "cancelled", UserID: in.UserID, Lines: lines,
		}); err != nil {
			return err
		}
		_, err = db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"status": models.StatusCancelled, "cancel_reason": reason})
		return err
	})
}
