package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type WorkInput struct {
	StepID     int64
	WorkerID   int64
	Date       string
	Qty        int64
	RejectQty  int64
	Rework     bool
	Unpaid     bool
	Note       string
	RequestKey string
	UserID     *int64
}

// OrderOfStep returns the order and item a production step belongs to.
func OrderOfStep(ctx context.Context, stepID int64) (models.Order, int64, error) {
	type row struct {
		OrderID int64 `db:"order_id"`
		ItemID  int64 `db:"item_id"`
	}
	rows, err := db.Select[row](ctx, "SELECT i.order_id, i.id AS item_id FROM order_item_steps s JOIN order_items i ON i.id = s.item_id WHERE s.id = ?", stepID)
	if err != nil {
		return models.Order{}, 0, err
	}
	if len(rows) == 0 {
		return models.Order{}, 0, Problem("step_id", "Pilih pesanan dan tahapnya.")
	}
	order, err := FindOrder(ctx, rows[0].OrderID)
	return order, rows[0].ItemID, err
}

func itemSteps(ctx context.Context, orderID, itemID int64) (models.Item, error) {
	items, err := Items(ctx, orderID)
	if err != nil {
		return models.Item{}, err
	}
	for _, item := range items {
		if item.ID == itemID {
			return item, nil
		}
	}
	return models.Item{}, Problem("step_id", "Barang tidak ditemukan.")
}

func fullyDelivered(ctx context.Context, orderID int64) (bool, error) {
	type row struct {
		Left int64 `db:"remaining"`
	}
	r, err := db.SelectOne[row](ctx, "SELECT COALESCE(SUM(qty - delivered_qty), 0) AS remaining FROM order_items WHERE order_id = ?", orderID)
	return r.Left == 0, err
}

// RecordWork stores finished pieces and accrues the piece wage into work in process.
func RecordWork(ctx context.Context, in WorkInput) (int64, error) {
	if in.Qty < 0 || in.RejectQty < 0 || in.Qty+in.RejectQty == 0 || in.Qty > MaxPieces || in.RejectQty > MaxPieces {
		return 0, Problem("qty", "Isi jumlah yang selesai atau yang rusak.")
	}
	if !ValidDate(in.Date) || in.Date > Today() {
		return 0, Problem("date", "Tanggal kerja tidak valid.")
	}
	if len(in.Note) > 250 {
		return 0, Problem("note", "Catatan terlalu panjang.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		order, itemID, err := OrderOfStep(ctx, in.StepID)
		if err != nil {
			return 0, err
		}
		if order.Status != models.StatusProduction && order.Status != models.StatusReady {
			return 0, Problem("step_id", "Pesanan %s belum atau sudah tidak diproduksi.", order.Number)
		}
		worker, err := db.Table("workers").Find[models.Worker](ctx, in.WorkerID)
		if err != nil || !worker.IsActive || worker.BranchID != order.BranchID {
			return 0, Problem("worker_id", "Pilih karyawan dari cabang pesanan ini.")
		}
		item, err := itemSteps(ctx, order.ID, itemID)
		if err != nil {
			return 0, err
		}
		var wage, available int64
		var name, previous string
		available = item.Qty
		for i, step := range item.Steps {
			if step.ID != in.StepID {
				continue
			}
			if i > 0 {
				available, previous = item.Steps[i-1].Done, item.Steps[i-1].Name
			}
			if in.Qty > available-step.Done {
				if previous == "" {
					return 0, Problem("qty", "%s tinggal %d potong lagi dari %d.", step.Name, available-step.Done, item.Qty)
				}
				return 0, Problem("qty", "Baru %d potong lewat %s, jadi %s paling banyak %d lagi.", available, previous, step.Name, available-step.Done)
			}
			wage, name = step.Wage, step.Name
		}
		if in.Unpaid {
			wage = 0
		}
		amount := wage * in.Qty
		id, err := db.Table("work_logs").InsertGetID(ctx, db.Values{
			"branch_id": order.BranchID, "order_id": order.ID, "step_id": in.StepID, "worker_id": worker.ID,
			"work_date": in.Date, "qty": in.Qty, "reject_qty": in.RejectQty, "rework": in.Rework, "wage": wage, "amount": amount,
			"note": strings.TrimSpace(in.Note), "request_key": optionalKey(in.RequestKey), "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, duplicate(err)
		}
		if _, err := Post(ctx, Entry{
			BranchID: order.BranchID, Date: in.Date, Description: "Upah " + name + " " + worker.Name + ", " + order.Number,
			SourceType: "work_log", SourceID: id, Event: "recorded", UserID: in.UserID,
			Lines: []Line{Debit(models.KeyWIP, amount), Credit(models.KeyWagesPayable, amount)},
		}); err != nil {
			return 0, err
		}
		return id, refreshReady(ctx, order)
	})
}

func VoidWork(ctx context.Context, id int64, userID *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		log, err := db.Table("work_logs").Find[models.WorkLog](ctx, id)
		if err != nil {
			return err
		}
		if log.VoidedAt != nil {
			return Problem("id", "Catatan ini sudah dibatalkan.")
		}
		if log.PayrollID != nil {
			return Problem("id", "Upah ini sudah dibayar, tidak bisa dibatalkan.")
		}
		order, itemID, err := OrderOfStep(ctx, log.StepID)
		if err != nil {
			return err
		}
		done, err := fullyDelivered(ctx, order.ID)
		if err != nil {
			return err
		}
		if done || order.Status == models.StatusCancelled {
			return Problem("id", "Pesanan sudah ditutup, catatannya tidak bisa dibatalkan.")
		}
		item, err := itemSteps(ctx, order.ID, itemID)
		if err != nil {
			return err
		}
		for i, step := range item.Steps {
			if step.ID != log.StepID {
				continue
			}
			left := step.Done - log.Qty
			if i+1 < len(item.Steps) && item.Steps[i+1].Done > left {
				return Problem("id", "Tahap %s sudah memakai potongan ini. Batalkan yang itu dulu.", item.Steps[i+1].Name)
			}
			if i+1 == len(item.Steps) && item.DeliveredQty > left {
				return Problem("id", "Potongan ini sudah dikirim ke pelanggan.")
			}
		}
		if _, err := db.Exec(ctx, "UPDATE work_logs SET voided_at = ? WHERE id = ?", time.Now(), id); err != nil {
			return err
		}
		if err := Reverse(ctx, "work_log", id, "recorded", max(Today(), log.Date), "", userID); err != nil {
			return err
		}
		return refreshReady(ctx, order)
	})
}
