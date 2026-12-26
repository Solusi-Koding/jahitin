package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/models"
	"jahitin/services"
)

func ListCustomers(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 20)
	search := "%" + strings.TrimSpace(r.URL.Query().Get("q")) + "%"
	where := " WHERE (? = 0 OR branch_id = ?) AND (name LIKE ? OR organization LIKE ? OR phone LIKE ?)"
	phone := search
	// Phones are stored as 62..., but people search the way they dial: 08...
	if normal := services.NormalizePhone(search); len(normal) >= 5 {
		phone = "%" + normal + "%"
	}
	args := []any{branch, branch, search, search, phone}
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, "SELECT COUNT(*) AS total FROM customers"+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[models.Customer](r, "SELECT * FROM customers"+where+" ORDER BY name LIMIT ? OFFSET ?", append(args, page.PerPage, page.Offset)...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"customers": rows, "meta": BuildMeta(page, total.Total)})
}

type CustomerForm struct {
	BranchID     int64  `json:"branch_id"`
	Name         string `json:"name"`
	Organization string `json:"organization"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	Notes        string `json:"notes"`
}

func (f *CustomerForm) values() (db.Values, error) {
	name, phone := strings.TrimSpace(f.Name), services.NormalizePhone(f.Phone)
	switch {
	case len(name) < 2 || len(name) > 80:
		return nil, services.Problem("name", "Tulis nama pelanggan.")
	case phone != "" && (len(phone) < 10 || len(phone) > 15):
		return nil, services.Problem("phone", "Nomor WhatsApp tidak valid.")
	case len(f.Organization) > 100 || len(f.Address) > 250 || len(f.Notes) > 500:
		return nil, services.Problem("notes", "Isian terlalu panjang.")
	}
	return db.Values{"name": name, "phone": phone, "organization": strings.TrimSpace(f.Organization), "address": strings.TrimSpace(f.Address), "notes": strings.TrimSpace(f.Notes)}, nil
}

func CreateCustomer(r *web.Request) *web.Response {
	form, err := r.Bind[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	values, err := form.values()
	if err != nil {
		return Fail(err)
	}
	values["branch_id"], values["created_at"] = branch, time.Now()
	id, err := db.Table("customers").InsertGetID(r, values)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func UpdateCustomer(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	customer, err := db.Table("customers").Find[models.Customer](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, customer.BranchID) {
		return Forbidden()
	}
	form, err := r.Bind[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	values, err := form.values()
	if err != nil {
		return Fail(err)
	}
	if _, err := db.Table("customers").Where("id", "=", id).Update(r, values); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func ListProducts(r *web.Request) *web.Response {
	products, err := services.LoadProducts(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"products": products})
}

type ProductForm struct {
	models.Product
	Steps []models.ProductStep `json:"steps"`
}

var categories = []string{"kaos", "kemeja", "jaket", "celana", "custom"}

func saveProduct(r *web.Request, id int64) *web.Response {
	form, err := r.Bind[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	switch {
	case len(name) < 2 || len(name) > 80:
		return web.Invalid("name", "Tulis nama produk.")
	case !slices.Contains(categories, form.Category):
		return web.Invalid("category", "Pilih jenis produk.")
	case form.BasePrice < 0 || form.LongSleeveExtra < 0 || form.DesignDays < 0 || form.DesignDays > 60:
		return web.Invalid("base_price", "Harga dan hari tidak boleh minus.")
	case len(form.Steps) == 0 || len(form.Steps) > 12 || len(form.Tiers) > 10 || len(form.Options) > 20 || len(form.SizeExtras) > 30:
		return web.Invalid("steps", "Isi 1 sampai 12 tahap produksi.")
	case len(form.Fabric) > 200 || len(form.Description) > 500:
		return web.Invalid("description", "Keterangan terlalu panjang.")
	}
	for _, t := range form.Tiers {
		if t.MinQty < 2 || t.Price <= 0 {
			return web.Invalid("tiers", "Harga grosir butuh jumlah minimal 2 dan harga lebih dari 0.")
		}
	}
	for _, o := range form.Options {
		if strings.TrimSpace(o.Name) == "" || o.Price < 0 || (o.Kind != "sablon" && o.Kind != "bordir") {
			return web.Invalid("options", "Lengkapi nama dan harga sablon atau bordir.")
		}
	}
	for _, extra := range form.SizeExtras {
		if extra < 0 {
			return web.Invalid("size_extras", "Tambahan ukuran tidak boleh minus.")
		}
	}
	seen := map[string]bool{}
	for _, s := range form.Steps {
		step := strings.TrimSpace(s.Name)
		if step == "" || len(step) > 30 || s.Wage < 0 || s.Days < 0 || s.Days > 60 || seen[strings.ToLower(step)] {
			return web.Invalid("steps", "Setiap tahap butuh nama yang berbeda dan upah yang tidak minus.")
		}
		seen[strings.ToLower(step)] = true
	}
	if form.SizeExtras == nil {
		form.SizeExtras = map[string]int64{}
	}
	if form.Tiers == nil {
		form.Tiers = []models.Tier{}
	}
	if form.Options == nil {
		form.Options = []models.Option{}
	}
	extras, _ := json.Marshal(form.SizeExtras)
	tiers, _ := json.Marshal(form.Tiers)
	options, _ := json.Marshal(form.Options)
	values := db.Values{
		"name": name, "category": form.Category, "base_price": form.BasePrice, "long_sleeve_extra": form.LongSleeveExtra,
		"has_sleeve": form.HasSleeve, "design_days": form.DesignDays, "fabric": form.Fabric, "description": form.Description,
		"size_extras": string(extras), "tiers": string(tiers), "options": string(options), "is_public": form.IsPublic, "is_active": form.IsActive,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if id == 0 {
			var err error
			if id, err = db.Table("products").InsertGetID(ctx, values); err != nil {
				return err
			}
		} else {
			if _, err := db.Table("products").Where("id", "=", id).Update(ctx, values); err != nil {
				return err
			}
			if _, err := db.Exec(ctx, "DELETE FROM product_steps WHERE product_id = ?", id); err != nil {
				return err
			}
		}
		for i, s := range form.Steps {
			if err := db.Table("product_steps").Insert(ctx, db.Values{"product_id": id, "position": i + 1, "name": strings.TrimSpace(s.Name), "wage": s.Wage, "days": s.Days}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Fail(err)
	}
	return web.JSON(map[string]any{"id": id})
}

func CreateProduct(r *web.Request) *web.Response { return saveProduct(r, 0) }

func UpdateProduct(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if _, err := services.Product(r, int64(id)); err != nil {
		return Fail(err)
	}
	return saveProduct(r, int64(id))
}

type stockRow struct {
	BranchID   int64  `db:"branch_id" json:"branch_id"`
	BranchName string `db:"branch_name" json:"branch_name"`
	ID         int64  `db:"id" json:"id"`
	Name       string `db:"name" json:"name"`
	Unit       string `db:"unit" json:"unit"`
	MinQty     int64  `db:"min_qty" json:"min_qty"`
	Qty        int64  `db:"qty" json:"qty"`
	Value      int64  `db:"value" json:"value"`
}

type materialMoveRow struct {
	models.MaterialMove
	BranchName  string `db:"branch_name" json:"branch_name"`
	OrderNumber string `db:"order_number" json:"order_number"`
}

func ListMaterials(r *web.Request) *web.Response {
	branch := ReadBranch(r)
	stocks, err := db.Select[stockRow](r, `
		SELECT b.id AS branch_id, b.name AS branch_name, m.id, m.name, m.unit, m.min_qty,
			COALESCE(s.qty, 0) AS qty, COALESCE(s.value, 0) AS value
		FROM materials m CROSS JOIN branches b
		LEFT JOIN material_stocks s ON s.material_id = m.id AND s.branch_id = b.id
		WHERE m.is_active = 1 AND b.is_active = 1 AND (? = 0 OR b.id = ?) ORDER BY m.name, b.id`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	moves, err := db.Select[materialMoveRow](r, `SELECT m.*, x.name AS material_name, x.unit, b.name AS branch_name, COALESCE(o.number, '') AS order_number
		FROM material_moves m
		JOIN materials x ON x.id = m.material_id
		JOIN branches b ON b.id = m.branch_id
		LEFT JOIN orders o ON o.id = m.order_id
		WHERE (? = 0 OR m.branch_id = ?) ORDER BY m.move_date DESC, m.id DESC LIMIT 20`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	debts, err := db.Select[materialMoveRow](r, `SELECT m.*, x.name AS material_name, x.unit, b.name AS branch_name, '' AS order_number
		FROM material_moves m
		JOIN materials x ON x.id = m.material_id
		JOIN branches b ON b.id = m.branch_id
		WHERE (? = 0 OR m.branch_id = ?) AND m.on_credit = 1 AND m.value > m.paid ORDER BY m.move_date, m.id`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	if models.CurrentUser(r).Role == models.RoleStaff {
		for i := range stocks {
			stocks[i].Value = 0
		}
		for i := range moves {
			moves[i].Value = 0
		}
		debts = []materialMoveRow{}
	}
	return web.JSON(map[string]any{"stocks": stocks, "moves": moves, "debts": debts})
}

type MaterialForm struct {
	Name   string `json:"name"`
	Unit   string `json:"unit"`
	MinQty int64  `json:"min_qty"`
}

func saveMaterial(r *web.Request, id int64) *web.Response {
	form, err := r.Bind[MaterialForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if len(name) < 2 || len(name) > 60 || form.MinQty < 0 {
		return web.Invalid("name", "Tulis nama bahan dan batas minimal yang benar.")
	}
	values := db.Values{"name": name, "min_qty": form.MinQty}
	if id == 0 {
		if !slices.Contains([]string{"m", "pcs", "cone", "kg", "roll"}, form.Unit) {
			return web.Invalid("unit", "Pilih satuan.")
		}
		values["unit"] = form.Unit
		id, err = db.Table("materials").InsertGetID(r, values)
	} else {
		_, err = db.Table("materials").Where("id", "=", id).Update(r, values)
	}
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Bahan dengan nama ini sudah ada.")
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"id": id})
}

func CreateMaterial(r *web.Request) *web.Response { return saveMaterial(r, 0) }

func UpdateMaterial(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	return saveMaterial(r, int64(id))
}

type MoveForm struct {
	BranchID      int64  `json:"branch_id"`
	ToBranchID    int64  `json:"to_branch_id"`
	MaterialID    int64  `json:"material_id"`
	Date          string `json:"date"`
	Qty           int64  `json:"qty"`
	Total         int64  `json:"total"`
	OrderID       int64  `json:"order_id"`
	CashAccountID int64  `json:"cash_account_id"`
	OnCredit      bool   `json:"on_credit"`
	Note          string `json:"note"`
	RequestKey    string `json:"request_key"`
}

func (f *MoveForm) input(r *web.Request, branch int64) services.MoveInput {
	return services.MoveInput{
		BranchID: branch, ToBranchID: f.ToBranchID, MaterialID: f.MaterialID, Date: f.Date, Qty: f.Qty, Total: f.Total,
		OrderID: f.OrderID, CashAccountID: f.CashAccountID, OnCredit: f.OnCredit, Note: f.Note, RequestKey: f.RequestKey, UserID: UserID(r),
	}
}

func moveHandler(r *web.Request, run func(services.MoveInput) error) *web.Response {
	form, err := r.Bind[MoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	if err := run(form.input(r, branch)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

func BuyMaterial(r *web.Request) *web.Response {
	return moveHandler(r, func(in services.MoveInput) error { _, err := services.BuyMaterial(r, in); return err })
}

func AdjustMaterial(r *web.Request) *web.Response {
	return moveHandler(r, func(in services.MoveInput) error { _, err := services.AdjustMaterial(r, in); return err })
}

func TransferMaterial(r *web.Request) *web.Response {
	return moveHandler(r, func(in services.MoveInput) error { return services.TransferMaterial(r, in) })
}

// UseMaterial takes stock from the order's own branch, whatever branch the form names.
func UseMaterial(r *web.Request) *web.Response {
	order, res := orderFor(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[MoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.OrderID = order.ID
	if _, err := services.UseMaterial(r, form.input(r, order.BranchID)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type SupplierPaymentForm struct {
	Amount        int64  `json:"amount"`
	Date          string `json:"date"`
	CashAccountID int64  `json:"cash_account_id"`
}

func PaySupplier(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	move, err := db.Table("material_moves").Where("id", "=", id).First[struct {
		BranchID int64 `db:"branch_id"`
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, move.BranchID) {
		return Forbidden()
	}
	form, err := r.Bind[SupplierPaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.PaySupplier(r, int64(id), form.Amount, form.CashAccountID, form.Date, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}
