package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

type QuoteRequestInput struct {
	BranchID     int64
	Name         string
	Phone        string
	Organization string
	Note         string
	Deadline     string
	ProductID    int64
	Sizes        []SizeQty
	Options      []string
	RequestKey   string
}

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

func NormalizePhone(s string) string {
	d := digits(s)
	if strings.HasPrefix(d, "0") {
		return "62" + d[1:]
	}
	if strings.HasPrefix(d, "8") {
		return "62" + d
	}
	return d
}

func RequestQuote(ctx context.Context, in QuoteRequestInput) (int64, error) {
	in.Name, in.Organization, in.Note = strings.TrimSpace(in.Name), strings.TrimSpace(in.Organization), strings.TrimSpace(in.Note)
	phone := NormalizePhone(in.Phone)
	switch {
	case len(in.Name) < 2 || len(in.Name) > 80:
		return 0, Problem("name", "Tulis nama Anda.")
	case len(phone) < 10 || len(phone) > 15:
		return 0, Problem("phone", "Nomor WhatsApp tidak valid.")
	case len(in.Organization) > 100 || len(in.Note) > 500:
		return 0, Problem("note", "Catatan terlalu panjang.")
	case in.Deadline != "" && (!ValidDate(in.Deadline) || in.Deadline < Today()):
		return 0, Problem("deadline", "Tanggal dibutuhkan tidak boleh lewat.")
	case len(in.Sizes) > 60 || len(in.Options) > 10:
		return 0, Problem("sizes", "Data ukuran terlalu banyak.")
	}
	product, err := Product(ctx, in.ProductID)
	if err != nil {
		return 0, err
	}
	if !product.IsPublic || !product.IsActive {
		return 0, Problem("product_id", "Produk tidak tersedia.")
	}
	quote, err := Price(product, in.Sizes, in.Options, 0)
	if err != nil {
		return 0, err
	}
	if quote.Qty == 0 {
		return 0, Problem("sizes", "Isi jumlah potong dulu.")
	}
	if n, err := db.Table("branches").Where("id", "=", in.BranchID).Where("is_active", "=", true).Count(ctx); err != nil || n == 0 {
		return 0, Problem("branch_id", "Pilih cabang.")
	}
	sizes := []SizeQty{}
	for _, line := range quote.Lines {
		sizes = append(sizes, line.SizeQty)
	}
	if in.Options == nil {
		in.Options = []string{}
	}
	id, err := db.Table("quote_requests").InsertGetID(ctx, db.Values{
		"branch_id": in.BranchID, "name": in.Name, "phone": phone, "organization": in.Organization, "note": in.Note,
		"deadline": in.Deadline, "product_id": product.ID, "sizes": toJSON(sizes), "options": toJSON(in.Options),
		"qty": quote.Qty, "estimate": quote.Total, "request_key": optionalKey(in.RequestKey), "created_at": time.Now(),
	})
	return id, duplicate(err)
}

type QuoteRequest struct {
	ID           int64     `db:"id" json:"id"`
	BranchID     int64     `db:"branch_id" json:"branch_id"`
	Name         string    `db:"name" json:"name"`
	Phone        string    `db:"phone" json:"phone"`
	Organization string    `db:"organization" json:"organization"`
	Note         string    `db:"note" json:"note"`
	Deadline     string    `db:"deadline" json:"deadline"`
	ProductID    int64     `db:"product_id" json:"product_id"`
	ProductName  string    `db:"product_name" json:"product_name"`
	SizesJSON    string    `db:"sizes" json:"-"`
	OptionsJSON  string    `db:"options" json:"-"`
	Qty          int64     `db:"qty" json:"qty"`
	Estimate     int64     `db:"estimate" json:"estimate"`
	Status       string    `db:"status" json:"status"`
	OrderID      *int64    `db:"order_id" json:"order_id"`
	RequestKey   *string   `db:"request_key" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`

	Sizes   []SizeQty `db:"-" json:"sizes"`
	Options []string  `db:"-" json:"options"`
}

func (q *QuoteRequest) Decode() {
	q.Sizes, q.Options = []SizeQty{}, []string{}
	_ = json.Unmarshal([]byte(q.SizesJSON), &q.Sizes)
	_ = json.Unmarshal([]byte(q.OptionsJSON), &q.Options)
}

func FindQuoteRequest(ctx context.Context, id int64) (QuoteRequest, error) {
	q, err := db.SelectOne[QuoteRequest](ctx, "SELECT q.*, p.name AS product_name FROM quote_requests q JOIN products p ON p.id = q.product_id WHERE q.id = ?", id)
	q.Decode()
	return q, err
}

// ConvertQuote turns a request into a quotation order, reusing the customer with the same phone in that branch.
func ConvertQuote(ctx context.Context, id int64, userID *int64) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		q, err := FindQuoteRequest(ctx, id)
		if err != nil {
			return 0, err
		}
		if q.Status != "baru" {
			return 0, Problem("id", "Permintaan ini sudah diproses.")
		}
		existing, err := db.Select[models.Customer](ctx, "SELECT * FROM customers WHERE branch_id = ? AND phone = ? LIMIT 1", q.BranchID, q.Phone)
		if err != nil {
			return 0, err
		}
		var customerID int64
		if len(existing) > 0 {
			customerID = existing[0].ID
		} else if customerID, err = db.Table("customers").InsertGetID(ctx, db.Values{
			"branch_id": q.BranchID, "name": q.Name, "organization": q.Organization, "phone": q.Phone, "created_at": time.Now(),
		}); err != nil {
			return 0, err
		}
		deadline := q.Deadline
		if deadline < Today() {
			deadline = AddDays(Today(), 14)
		}
		orderID, err := CreateOrder(ctx, OrderInput{
			BranchID: q.BranchID, CustomerID: customerID, Date: Today(), Deadline: deadline, Notes: q.Note, AsQuote: true, UserID: userID,
			Items: []ItemInput{{ProductID: q.ProductID, Sizes: q.Sizes, Options: q.Options}},
		})
		if err != nil {
			return 0, err
		}
		_, err = db.Table("quote_requests").Where("id", "=", id).Update(ctx, db.Values{"status": "jadi_pesanan", "order_id": orderID})
		return orderID, err
	})
}
