package admin

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/handlers/pdfutil"
	"jahitin/models"
	"jahitin/services"
)

type orderRow struct {
	ID           int64  `db:"id" json:"id"`
	BranchID     int64  `db:"branch_id" json:"branch_id"`
	Number       string `db:"number" json:"number"`
	Status       string `db:"status" json:"status"`
	DesignStatus string `db:"design_status" json:"design_status"`
	OrderDate    string `db:"order_date" json:"order_date"`
	Deadline     string `db:"deadline" json:"deadline"`
	Qty          int64  `db:"qty" json:"qty"`
	Total        int64  `db:"total" json:"total"`
	Paid         int64  `db:"paid" json:"paid"`
	Customer     string `db:"customer" json:"customer"`
	Organization string `db:"organization" json:"organization"`
	Items        string `db:"items" json:"items"`
}

const orderSelect = `
	SELECT o.id, o.branch_id, o.number, o.status, o.design_status, o.order_date, o.deadline, o.qty, o.total,
		c.name AS customer, c.organization,
		COALESCE((SELECT SUM(amount) FROM payments p WHERE p.order_id = o.id AND p.voided_at IS NULL), 0) AS paid,
		COALESCE((SELECT GROUP_CONCAT(name, ', ') FROM order_items i WHERE i.order_id = o.id), '') AS items
	FROM orders o JOIN customers c ON c.id = o.customer_id`

func ListOrders(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 20)
	status := r.URL.Query().Get("status")
	search := "%" + strings.TrimSpace(r.URL.Query().Get("q")) + "%"
	where := ` WHERE (? = 0 OR o.branch_id = ?) AND (o.number LIKE ? OR c.name LIKE ? OR c.organization LIKE ?)
		AND (? = '' OR o.status = ?
			OR (? = 'aktif' AND o.status NOT IN ('selesai', 'dibatalkan'))
			OR (? = 'belum_lunas' AND o.status NOT IN ('penawaran', 'dibatalkan')
				AND o.total > (SELECT COALESCE(SUM(amount), 0) FROM payments p WHERE p.order_id = o.id AND p.voided_at IS NULL)))`
	args := []any{branch, branch, search, search, search, status, status, status, status}
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, "SELECT COUNT(*) AS total FROM orders o JOIN customers c ON c.id = o.customer_id"+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[orderRow](r, orderSelect+where+` ORDER BY o.status IN ('selesai', 'dibatalkan'), o.deadline, o.id DESC LIMIT ? OFFSET ?`,
		append(args, page.PerPage, page.Offset)...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"orders": rows, "meta": BuildMeta(page, total.Total)})
}

// orderFor loads the order named in the path and rejects other branches.
func orderFor(r *web.Request) (models.Order, *web.Response) {
	id, err := r.PathInt("id")
	if err != nil {
		return models.Order{}, web.Abort(http.StatusBadRequest)
	}
	order, err := services.FindOrder(r, int64(id))
	if err != nil {
		return order, web.Fail(err)
	}
	if !CanAccess(r, order.BranchID) {
		return order, Forbidden()
	}
	return order, nil
}

func GetOrder(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	customer, err := db.Table("customers").Find[models.Customer](r, order.CustomerID)
	if err != nil {
		return web.Fail(err)
	}
	items, err := services.Items(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	files, err := services.Designs(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Select[models.Payment](r, "SELECT p.*, a.name AS cash_name FROM payments p JOIN accounts a ON a.id = p.cash_account_id WHERE p.order_id = ? ORDER BY p.id", order.ID)
	if err != nil {
		return web.Fail(err)
	}
	deliveries, err := db.Select[models.Delivery](r, "SELECT id, order_id, delivery_date, qty, gross, discount, deposit_used, cost, note FROM deliveries WHERE order_id = ? ORDER BY id", order.ID)
	if err != nil {
		return web.Fail(err)
	}
	materials, err := db.Select[models.MaterialMove](r, `SELECT m.*, x.name AS material_name, x.unit FROM material_moves m
		JOIN materials x ON x.id = m.material_id WHERE m.order_id = ? ORDER BY m.id`, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	paid, err := services.Paid(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	mismatches := []string{}
	for _, item := range items {
		if problem := services.NameMismatch(item); problem != "" {
			mismatches = append(mismatches, problem)
		}
	}
	out := map[string]any{
		"order": order, "customer": customer, "items": items, "files": files, "payments": payments,
		"deliveries": deliveries, "materials": materials, "paid": paid, "mismatches": mismatches,
	}
	user := models.CurrentUser(r)
	if user.Role != models.RoleStaff {
		type cost struct {
			Wages     int64 `db:"wages"`
			Materials int64 `db:"materials"`
		}
		c, err := db.SelectOne[cost](r, `SELECT
			COALESCE((SELECT SUM(amount) FROM work_logs WHERE order_id = ? AND voided_at IS NULL), 0) AS wages,
			COALESCE((SELECT -SUM(value) FROM material_moves WHERE order_id = ?), 0) AS materials`, order.ID, order.ID)
		if err != nil {
			return web.Fail(err)
		}
		out["cost"] = map[string]int64{"wages": c.Wages, "materials": c.Materials}
	} else {
		for i := range materials {
			materials[i].Value = 0
		}
	}
	return web.JSON(out)
}

type OrderForm struct {
	BranchID     int64                `json:"branch_id"`
	CustomerID   int64                `json:"customer_id"`
	Date         string               `json:"date"`
	Deadline     string               `json:"deadline"`
	Notes        string               `json:"notes"`
	CustomerNote string               `json:"customer_note"`
	Discount     int64                `json:"discount"`
	DPRequired   int64                `json:"dp_required"`
	AsQuote      bool                 `json:"as_quote"`
	RequestKey   string               `json:"request_key"`
	Items        []services.ItemInput `json:"items"`
}

func (f *OrderForm) input(r *web.Request, branch int64) services.OrderInput {
	date := f.Date
	if date == "" {
		date = services.Today()
	}
	return services.OrderInput{
		BranchID: branch, CustomerID: f.CustomerID, Date: date, Deadline: f.Deadline, Notes: f.Notes,
		CustomerNote: f.CustomerNote, Discount: f.Discount, DPRequired: f.DPRequired, AsQuote: f.AsQuote,
		RequestKey: f.RequestKey, Items: f.Items, UserID: UserID(r),
	}
}

func CreateOrder(r *web.Request) *web.Response {
	form, err := r.Bind[OrderForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	id, err := services.CreateOrder(r, form.input(r, branch))
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func UpdateOrder(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[OrderForm]()
	if err != nil {
		return web.Fail(err)
	}
	in := form.input(r, order.BranchID)
	in.Date = order.OrderDate
	if err := services.UpdateOrder(r, order.ID, in); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type StatusForm struct {
	Status         string `json:"status"`
	OverrideReason string `json:"override_reason"`
}

func SetOrderStatus(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.MoveOrder(r, order.ID, form.Status, form.OverrideReason, *models.CurrentUser(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type CancelForm struct {
	Reason        string `json:"reason"`
	Money         string `json:"money"`
	CashAccountID int64  `json:"cash_account_id"`
}

func CancelOrder(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[CancelForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.CancelOrder(r, services.CancelInput{OrderID: order.ID, Reason: form.Reason, Money: form.Money, CashAccountID: form.CashAccountID, UserID: UserID(r)}); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type PaymentForm struct {
	Date          string `json:"date"`
	Amount        int64  `json:"amount"`
	CashAccountID int64  `json:"cash_account_id"`
	RequestKey    string `json:"request_key"`
}

func CreatePayment(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := services.RecordPayment(r, services.PaymentInput{OrderID: order.ID, Date: form.Date, Amount: form.Amount, CashAccountID: form.CashAccountID, RequestKey: form.RequestKey, UserID: UserID(r)})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func VoidPayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	payment, err := db.SelectOne[models.Payment](r, "SELECT p.*, '' AS cash_name FROM payments p WHERE id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, payment.BranchID) {
		return Forbidden()
	}
	if err := services.VoidPayment(r, payment.ID, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type DeliveryForm struct {
	Date       string                  `json:"date"`
	Lines      []services.DeliveryLine `json:"lines"`
	Note       string                  `json:"note"`
	RequestKey string                  `json:"request_key"`
}

func CreateDelivery(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[DeliveryForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := services.RecordDelivery(r, services.DeliveryInput{OrderID: order.ID, Date: form.Date, Lines: form.Lines, Note: form.Note, RequestKey: form.RequestKey, UserID: UserID(r)})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

type DesignForm struct {
	File *web.Upload `json:"file"`
	Note string      `json:"note"`
}

func UploadDesign(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[DesignForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", "Pilih gambar desain.")
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	id, err := services.AddDesign(r, order.ID, file, form.Note)
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

// DesignResponse serves a stored design. Only re-encoded JPEG files ever reach this folder.
func DesignResponse(r *web.Request, orderID, fileID int64) *web.Response {
	file, err := db.SelectOne[models.OrderFile](r, "SELECT * FROM order_files WHERE id = ? AND order_id = ?", fileID, orderID)
	if err != nil {
		return web.Fail(err)
	}
	data, err := os.ReadFile(filepath.Join(services.DesignDir, filepath.Base(file.Filename)))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return download("desain.jpg", "image/jpeg", data).
		WithHeader("Content-Disposition", "inline").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "private, max-age=3600")
}

func GetDesign(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	fileID, err := r.PathInt("file")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	return DesignResponse(r, order.ID, int64(fileID))
}

func trackURL(r *web.Request, token string) string {
	appURL := ""
	if cfg := config.From(r); cfg != nil {
		appURL = cfg.App.URL
	}
	return resolveTrackURL(appURL, r.IsSecure(), r.Host, token)
}

func resolveTrackURL(appURL string, secure bool, host, token string) string {
	base := strings.TrimRight(strings.TrimSpace(appURL), "/")
	if base == "" {
		scheme := "http"
		if secure {
			scheme = "https"
		}
		base = scheme + "://" + host
	}
	return base + "/p/" + token
}

func WorkOrderPDF(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	data, err := services.WorkOrderPDF(r, order.ID, trackURL(r, order.Token))
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("spk-"+order.Number+".pdf", data, false)
}

func InvoicePDF(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	data, err := services.InvoicePDF(r, order.ID, trackURL(r, order.Token))
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("nota-"+order.Number+".pdf", data, false)
}

type priceForm struct {
	ProductID     int64              `json:"product_id"`
	Sizes         []services.SizeQty `json:"sizes"`
	Options       []string           `json:"options"`
	PriceOverride int64              `json:"price_override"`
}

func PriceQuote(r *web.Request) *web.Response {
	form, err := r.Bind[priceForm]()
	if err != nil {
		return web.Fail(err)
	}
	product, err := services.Product(r, form.ProductID)
	if err != nil {
		return Fail(err)
	}
	quote, err := services.Price(product, form.Sizes, form.Options, max(form.PriceOverride, 0))
	if err != nil {
		return Fail(err)
	}
	return web.JSON(quote)
}

func ListQuoteRequests(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 20)
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, "SELECT COUNT(*) AS total FROM quote_requests WHERE (? = 0 OR branch_id = ?)", branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[services.QuoteRequest](r, `SELECT q.*, p.name AS product_name FROM quote_requests q JOIN products p ON p.id = q.product_id
		WHERE (? = 0 OR q.branch_id = ?) ORDER BY q.status != 'baru', q.id DESC LIMIT ? OFFSET ?`, branch, branch, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		rows[i].Decode()
	}
	return web.JSON(map[string]any{"requests": rows, "meta": BuildMeta(page, total.Total)})
}

func requestFor(r *web.Request) (services.QuoteRequest, *web.Response) {
	id, err := r.PathInt("id")
	if err != nil {
		return services.QuoteRequest{}, web.Abort(http.StatusBadRequest)
	}
	q, err := services.FindQuoteRequest(r, int64(id))
	if err != nil {
		return q, web.Fail(err)
	}
	if !CanAccess(r, q.BranchID) {
		return q, Forbidden()
	}
	return q, nil
}

func ConvertQuoteRequest(r *web.Request) *web.Response {
	q, res := requestFor(r)
	if res != nil {
		return res
	}
	id, err := services.ConvertQuote(r, q.ID, UserID(r))
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func RejectQuoteRequest(r *web.Request) *web.Response {
	q, res := requestFor(r)
	if res != nil {
		return res
	}
	if q.Status != "baru" {
		return web.Invalid("id", "Permintaan ini sudah diproses.")
	}
	if _, err := db.Table("quote_requests").Where("id", "=", q.ID).Update(r, db.Values{"status": "ditolak"}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
