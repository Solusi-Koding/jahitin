package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type ItemInput struct {
	ProductID     int64                `json:"product_id"`
	Name          string               `json:"name"`
	Mode          string               `json:"mode"`
	Sizes         []SizeQty            `json:"sizes"`
	Options       []string             `json:"options"`
	PriceOverride int64                `json:"price_override"`
	Names         []models.JerseyName  `json:"names"`
	Measurements  []models.Measurement `json:"measurements"`
	Note          string               `json:"note"`
}

type OrderInput struct {
	BranchID     int64
	CustomerID   int64
	Date         string
	Deadline     string
	Notes        string
	CustomerNote string
	Discount     int64
	DPRequired   int64
	AsQuote      bool
	RequestKey   string
	Items        []ItemInput
	UserID       *int64
}

func NewToken() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func optionalKey(key string) *string {
	if key = strings.TrimSpace(key); key == "" {
		return nil
	}
	return &key
}

func duplicate(err error) error {
	if db.IsUniqueViolation(err) {
		return Problem("request_key", "Data ini sudah tersimpan. Muat ulang halaman untuk melihatnya.")
	}
	return err
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func FindOrder(ctx context.Context, id int64) (models.Order, error) {
	return db.Table("orders").Find[models.Order](ctx, id)
}

// Items returns an order's items with sizes, steps, and per-step progress.
func Items(ctx context.Context, orderID int64) ([]models.Item, error) {
	items, err := db.Select[models.Item](ctx, "SELECT * FROM order_items WHERE order_id = ? ORDER BY id", orderID)
	if err != nil {
		return nil, err
	}
	sizes, err := db.Select[models.ItemSize](ctx, "SELECT s.* FROM order_item_sizes s JOIN order_items i ON i.id = s.item_id WHERE i.order_id = ? ORDER BY s.id", orderID)
	if err != nil {
		return nil, err
	}
	steps, err := db.Select[models.ItemStep](ctx, `
		SELECT s.id, s.item_id, s.position, s.name, s.wage,
			COALESCE((SELECT SUM(w.qty) FROM work_logs w WHERE w.step_id = s.id AND w.voided_at IS NULL), 0) AS done,
			COALESCE((SELECT SUM(w.reject_qty) FROM work_logs w WHERE w.step_id = s.id AND w.voided_at IS NULL), 0) AS rejects
		FROM order_item_steps s JOIN order_items i ON i.id = s.item_id WHERE i.order_id = ? ORDER BY s.position, s.id`, orderID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		it := &items[i]
		it.Options, it.Names, it.Measurements = []models.Option{}, []models.JerseyName{}, []models.Measurement{}
		it.Sizes, it.Steps = []models.ItemSize{}, []models.ItemStep{}
		_ = json.Unmarshal([]byte(it.OptionsJSON), &it.Options)
		_ = json.Unmarshal([]byte(it.NamesJSON), &it.Names)
		_ = json.Unmarshal([]byte(it.MeasurementsJSON), &it.Measurements)
		for _, s := range sizes {
			if s.ItemID == it.ID {
				it.Sizes = append(it.Sizes, s)
			}
		}
		for _, s := range steps {
			if s.ItemID == it.ID {
				it.Steps = append(it.Steps, s)
			}
		}
	}
	return items, nil
}

// NameMismatch explains why a jersey name list disagrees with its size grid, or returns "".
func NameMismatch(item models.Item) string {
	if len(item.Names) == 0 {
		return ""
	}
	if int64(len(item.Names)) != item.Qty {
		return Problem("", "%s: daftar nama berisi %d orang, sedangkan jumlah pada ukuran %d potong.", item.Name, len(item.Names), item.Qty).Error()
	}
	count := map[string]int64{}
	missing := 0
	for _, n := range item.Names {
		size := strings.ToUpper(strings.TrimSpace(n.Size))
		if size == "" {
			missing++
			continue
		}
		sleeve := n.Sleeve
		if sleeve != "panjang" {
			sleeve = "pendek"
		}
		count[size+"/"+sleeve]++
	}
	if len(count) == 0 {
		return ""
	}
	if missing > 0 {
		return Problem("", "%s: %d baris di daftar nama belum punya ukuran.", item.Name, missing).Error()
	}
	expected := map[string]int64{}
	for _, s := range item.Sizes {
		expected[strings.ToUpper(s.Size)+"/"+s.Sleeve] += s.Qty
	}
	for _, s := range item.Sizes {
		key := strings.ToUpper(s.Size) + "/" + s.Sleeve
		if got := count[key]; got != expected[key] {
			return Problem("", "%s: ukuran %s lengan %s diisi %d, di daftar nama %d.", item.Name, s.Size, s.Sleeve, expected[key], got).Error()
		}
	}
	for key, got := range count {
		if expected[key] == 0 && got > 0 {
			size, sleeve, _ := strings.Cut(key, "/")
			return Problem("", "%s: ukuran %s lengan %s diisi 0, di daftar nama %d.", item.Name, size, sleeve, got).Error()
		}
	}
	return ""
}

func insertItems(ctx context.Context, orderID int64, inputs []ItemInput) (qty, subtotal int64, err error) {
	if len(inputs) == 0 || len(inputs) > 20 {
		return 0, 0, Problem("items", "Isi 1 sampai 20 barang.")
	}
	for _, in := range inputs {
		product, err := Product(ctx, in.ProductID)
		if err != nil {
			return 0, 0, err
		}
		if !product.IsActive {
			return 0, 0, Problem("product_id", "%s sudah tidak dipakai.", product.Name)
		}
		if len(in.Names) > MaxPieces || len(in.Measurements) > 200 || len(in.Note) > 500 {
			return 0, 0, Problem("items", "Daftar nama atau catatan terlalu panjang.")
		}
		sizes := in.Sizes
		if in.Mode == "badan" {
			if len(in.Measurements) == 0 {
				return 0, 0, Problem("measurements", "Isi ukuran badan minimal satu orang.")
			}
			sizes = nil
			for _, m := range in.Measurements {
				sizes = append(sizes, SizeQty{Size: "BADAN", Sleeve: m.Sleeve, Qty: 1})
			}
			in.Names = nil
		} else {
			in.Mode, in.Measurements = "ukuran", nil
		}
		if in.PriceOverride < 0 {
			return 0, 0, Problem("price_override", "Harga tidak boleh minus.")
		}
		quote, err := Price(product, sizes, in.Options, in.PriceOverride)
		if err != nil {
			return 0, 0, err
		}
		if quote.Qty == 0 {
			return 0, 0, Problem("sizes", "Isi jumlah potong untuk %s.", product.Name)
		}
		if quote.UnitBase <= 0 {
			return 0, 0, Problem("price_override", "Isi harga satuan untuk %s.", product.Name)
		}
		name := strings.TrimSpace(in.Name)
		if name == "" {
			name = product.Name
		}
		if in.Names == nil {
			in.Names = []models.JerseyName{}
		}
		if in.Measurements == nil {
			in.Measurements = []models.Measurement{}
		}
		itemID, err := db.Table("order_items").InsertGetID(ctx, db.Values{
			"order_id": orderID, "product_id": product.ID, "name": name, "mode": in.Mode,
			"options": toJSON(quote.Options), "price_override": in.PriceOverride, "names": toJSON(in.Names),
			"measurements": toJSON(in.Measurements), "note": strings.TrimSpace(in.Note), "qty": quote.Qty, "subtotal": quote.Total,
		})
		if err != nil {
			return 0, 0, err
		}
		for _, line := range quote.Lines {
			if err := db.Table("order_item_sizes").Insert(ctx, db.Values{
				"item_id": itemID, "size": line.Size, "sleeve": line.Sleeve, "qty": line.Qty, "unit_price": line.UnitPrice,
			}); err != nil {
				return 0, 0, err
			}
		}
		for _, step := range product.Steps {
			if err := db.Table("order_item_steps").Insert(ctx, db.Values{
				"item_id": itemID, "position": step.Position, "name": step.Name, "wage": step.Wage,
			}); err != nil {
				return 0, 0, err
			}
		}
		qty += quote.Qty
		subtotal += quote.Total
	}
	return qty, subtotal, nil
}

func checkOrder(in OrderInput) error {
	switch {
	case !ValidDate(in.Date):
		return Problem("date", "Tanggal pesanan tidak valid.")
	case !ValidDate(in.Deadline):
		return Problem("deadline", "Isi tanggal selesai.")
	case in.Deadline < in.Date:
		return Problem("deadline", "Tanggal selesai tidak boleh sebelum tanggal pesanan.")
	case in.Discount < 0:
		return Problem("discount", "Potongan tidak boleh minus.")
	case len(in.Notes) > 1000 || len(in.CustomerNote) > 500:
		return Problem("notes", "Catatan terlalu panjang.")
	}
	return nil
}

func finishOrder(ctx context.Context, id int64, in OrderInput, qty, subtotal int64) error {
	if in.Discount > subtotal {
		return Problem("discount", "Potongan lebih besar dari harga pesanan.")
	}
	total := subtotal - in.Discount
	if in.DPRequired < 0 || in.DPRequired > total {
		return Problem("dp_required", "DP tidak boleh lebih dari total pesanan.")
	}
	_, err := db.Table("orders").Where("id", "=", id).Update(ctx, db.Values{"qty": qty, "subtotal": subtotal, "discount": in.Discount, "total": total, "dp_required": in.DPRequired})
	return err
}

func customerIn(ctx context.Context, id, branchID int64) error {
	n, err := db.Table("customers").Where("id", "=", id).Where("branch_id", "=", branchID).Count(ctx)
	if err == nil && n == 0 {
		err = Problem("customer_id", "Pilih pelanggan dari cabang ini.")
	}
	return err
}

func CreateOrder(ctx context.Context, in OrderInput) (int64, error) {
	if err := checkOrder(in); err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		if err := customerIn(ctx, in.CustomerID, in.BranchID); err != nil {
			return 0, err
		}
		number, err := NextNumber(ctx, in.BranchID, "PSN", in.Date)
		if err != nil {
			return 0, err
		}
		status := models.StatusQuote
		if !in.AsQuote {
			status = models.StatusWaitDesign
			if in.DPRequired > 0 {
				status = models.StatusWaitDP
			}
		}
		id, err := db.Table("orders").InsertGetID(ctx, db.Values{
			"branch_id": in.BranchID, "number": number, "customer_id": in.CustomerID, "status": status,
			"order_date": in.Date, "deadline": in.Deadline, "notes": strings.TrimSpace(in.Notes),
			"customer_note": strings.TrimSpace(in.CustomerNote), "qty": 0, "subtotal": 0, "total": 0,
			"token": NewToken(), "request_key": optionalKey(in.RequestKey), "created_by": in.UserID, "created_at": time.Now(),
		})
		if err != nil {
			return 0, duplicate(err)
		}
		qty, subtotal, err := insertItems(ctx, id, in.Items)
		if err != nil {
			return 0, err
		}
		return id, finishOrder(ctx, id, in, qty, subtotal)
	})
}

// UpdateOrder rewrites an order that has no production or delivery yet.
func UpdateOrder(ctx context.Context, id int64, in OrderInput) error {
	if err := checkOrder(in); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := FindOrder(ctx, id)
		if err != nil {
			return err
		}
		if !slices.Contains([]string{models.StatusQuote, models.StatusWaitDP, models.StatusWaitDesign}, order.Status) {
			return Problem("status", "Pesanan yang sudah diproduksi tidak bisa diubah.")
		}
		if err := customerIn(ctx, in.CustomerID, order.BranchID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "DELETE FROM order_items WHERE order_id = ?", id); err != nil {
			return err
		}
		qty, subtotal, err := insertItems(ctx, id, in.Items)
		if err != nil {
			return err
		}
		paid, err := Paid(ctx, id)
		if err != nil {
			return err
		}
		if subtotal-in.Discount < paid {
			return Problem("items", "Total baru lebih kecil dari uang yang sudah diterima (%s).", Rupiah(paid))
		}
		if _, err := db.Table("orders").Where("id", "=", id).Update(ctx, db.Values{
			"customer_id": in.CustomerID, "deadline": in.Deadline, "notes": strings.TrimSpace(in.Notes), "customer_note": strings.TrimSpace(in.CustomerNote),
		}); err != nil {
			return err
		}
		return finishOrder(ctx, id, in, qty, subtotal)
	})
}

var moves = map[string][]string{
	models.StatusQuote:      {models.StatusWaitDP, models.StatusWaitDesign},
	models.StatusWaitDP:     {models.StatusWaitDesign},
	models.StatusWaitDesign: {models.StatusProduction},
}

var StatusLabel = map[string]string{
	models.StatusQuote: "Penawaran", models.StatusWaitDP: "Menunggu DP", models.StatusWaitDesign: "Menunggu desain",
	models.StatusProduction: "Produksi", models.StatusReady: "Siap kirim", models.StatusDone: "Selesai", models.StatusCancelled: "Dibatalkan",
}

// MoveOrder handles the manual status steps. Ready and done follow from recorded work and deliveries.
func MoveOrder(ctx context.Context, id int64, to, overrideReason string, user models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := FindOrder(ctx, id)
		if err != nil {
			return err
		}
		if !slices.Contains(moves[order.Status], to) {
			return Problem("status", "Status %s tidak bisa langsung diubah ke %s.", StatusLabel[order.Status], StatusLabel[to])
		}
		values := db.Values{"status": to}
		if to == models.StatusWaitDesign && !user.IsOwner() {
			paid, err := Paid(ctx, id)
			if err != nil {
				return err
			}
			if paid < order.DPRequired {
				return Problem("status", "DP belum lunas, kurang %s. Catat pembayarannya dulu.", Rupiah(order.DPRequired-paid))
			}
		}
		if to == models.StatusProduction {
			items, err := Items(ctx, id)
			if err != nil {
				return err
			}
			for _, item := range items {
				if problem := NameMismatch(item); problem != "" {
					return Problem("names", "%s", problem)
				}
			}
			if order.DesignStatus != models.DesignApproved {
				reason := strings.TrimSpace(overrideReason)
				if !user.IsOwner() {
					return Problem("status", "Desain belum disetujui pelanggan. Hanya pemilik yang bisa melewatinya.")
				}
				if len(reason) < 5 || len(reason) > 300 {
					return Problem("override_reason", "Desain belum disetujui. Tulis alasan memulai produksi (minimal 5 huruf).")
				}
				values["override_reason"], values["overridden_by"] = reason, user.ID
			}
		}
		_, err = db.Table("orders").Where("id", "=", id).Update(ctx, values)
		return err
	})
}

// refreshReady flips between production and ready as the last step fills up or a log is voided.
func refreshReady(ctx context.Context, order models.Order) error {
	if order.Status != models.StatusProduction && order.Status != models.StatusReady {
		return nil
	}
	items, err := Items(ctx, order.ID)
	if err != nil {
		return err
	}
	status := models.StatusReady
	for _, item := range items {
		if finished(item) < item.Qty {
			status = models.StatusProduction
		}
	}
	_, err = db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"status": status})
	return err
}

// finished is how many pieces left the last step. An item without steps counts as finished.
func finished(item models.Item) int64 {
	if len(item.Steps) == 0 {
		return item.Qty
	}
	return item.Steps[len(item.Steps)-1].Done
}
