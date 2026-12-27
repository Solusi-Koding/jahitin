package public

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/handlers/admin"
	"jahitin/models"
	"jahitin/services"
)

type publicStep struct {
	Name string `json:"name"`
	Days int64  `json:"days"`
}

type publicProduct struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Category        string           `json:"category"`
	Fabric          string           `json:"fabric"`
	Description     string           `json:"description"`
	HasSleeve       bool             `json:"has_sleeve"`
	BasePrice       int64            `json:"base_price"`
	LongSleeveExtra int64            `json:"long_sleeve_extra"`
	SizeExtras      map[string]int64 `json:"size_extras"`
	Tiers           []models.Tier    `json:"tiers"`
	Options         []models.Option  `json:"options"`
	DesignDays      int64            `json:"design_days"`
	Steps           []publicStep     `json:"steps"`
}

// Catalog lists public products without piece wages, which are internal costs.
func Catalog(r *web.Request) *web.Response {
	products, err := services.LoadProducts(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	out := []publicProduct{}
	for _, p := range products {
		if !p.IsPublic || !p.IsActive {
			continue
		}
		item := publicProduct{
			ID: p.ID, Name: p.Name, Category: p.Category, Fabric: p.Fabric, Description: p.Description, HasSleeve: p.HasSleeve,
			BasePrice: p.BasePrice, LongSleeveExtra: p.LongSleeveExtra, SizeExtras: p.SizeExtras, Tiers: p.Tiers,
			Options: p.Options, DesignDays: p.DesignDays, Steps: []publicStep{},
		}
		for _, s := range p.Steps {
			item.Steps = append(item.Steps, publicStep{s.Name, s.Days})
		}
		out = append(out, item)
	}
	return web.JSON(map[string]any{"products": out})
}

type estimateForm struct {
	ProductID int64              `json:"product_id"`
	Sizes     []services.SizeQty `json:"sizes"`
	Options   []string           `json:"options"`
}

func Estimate(r *web.Request) *web.Response {
	form, err := r.Bind[estimateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Sizes) > 60 || len(form.Options) > 20 {
		return web.Invalid("sizes", "Data ukuran terlalu banyak.")
	}
	product, err := services.Product(r, form.ProductID)
	if err != nil {
		return admin.Fail(err)
	}
	if !product.IsPublic || !product.IsActive {
		return web.Invalid("product_id", "Produk tidak tersedia.")
	}
	quote, err := services.Price(product, form.Sizes, form.Options, 0)
	if err != nil {
		return admin.Fail(err)
	}
	return web.JSON(quote)
}

type quoteForm struct {
	ProductID    int64              `json:"product_id"`
	Sizes        []services.SizeQty `json:"sizes"`
	Options      []string           `json:"options"`
	BranchID     int64              `json:"branch_id"`
	Name         string             `json:"name"`
	Phone        string             `json:"phone"`
	Organization string             `json:"organization"`
	Note         string             `json:"note"`
	Deadline     string             `json:"deadline"`
	RequestKey   string             `json:"request_key"`
}

func RequestQuote(r *web.Request) *web.Response {
	form, err := r.Bind[quoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := services.RequestQuote(r, services.QuoteRequestInput{
		BranchID: form.BranchID, Name: form.Name, Phone: form.Phone, Organization: form.Organization, Note: form.Note,
		Deadline: form.Deadline, ProductID: form.ProductID, Sizes: form.Sizes, Options: form.Options, RequestKey: form.RequestKey,
	}); err != nil {
		return admin.Fail(err)
	}
	return web.Created(map[string]any{"ok": true})
}

func orderByToken(r *web.Request) (models.Order, *web.Response) {
	notFound := func() *web.Response {
		return web.JSON(map[string]any{"message": "Tautan pesanan tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	token := r.PathValue("token")
	if len(token) < 20 {
		return models.Order{}, notFound()
	}
	orders, err := db.Select[models.Order](r, "SELECT * FROM orders WHERE token = ?", token)
	if err != nil {
		return models.Order{}, web.Fail(err)
	}
	if len(orders) == 0 {
		return models.Order{}, notFound()
	}
	return orders[0], nil
}

// Track is what the customer sees. It must never carry phones, internal notes, wages, or cost.
func Track(r *web.Request) *web.Response {
	order, res := orderByToken(r)
	if res != nil {
		return res
	}
	items, err := services.Items(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	files, err := services.Designs(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	paid, err := services.Paid(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	branch, err := db.Table("branches").Find[models.Branch](r, order.BranchID)
	if err != nil {
		return web.Fail(err)
	}
	company, err := db.SelectOne[models.CompanySetting](r, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return web.Fail(err)
	}
	type step struct {
		Name string `json:"name"`
		Done int64  `json:"done"`
	}
	type line struct {
		Name      string              `json:"name"`
		Qty       int64               `json:"qty"`
		Delivered int64               `json:"delivered"`
		Sizes     []services.SizeQty  `json:"sizes"`
		Steps     []step              `json:"steps"`
		Names     []models.JerseyName `json:"names"`
	}
	lines := []line{}
	for _, it := range items {
		l := line{Name: it.Name, Qty: it.Qty, Delivered: it.DeliveredQty, Sizes: []services.SizeQty{}, Steps: []step{}, Names: it.Names}
		for _, s := range it.Sizes {
			l.Sizes = append(l.Sizes, services.SizeQty{Size: s.Size, Sleeve: s.Sleeve, Qty: s.Qty})
		}
		for _, s := range it.Steps {
			l.Steps = append(l.Steps, step{s.Name, s.Done})
		}
		lines = append(lines, l)
	}
	return web.JSON(map[string]any{
		"number": order.Number, "status": order.Status, "status_label": services.StatusLabel[order.Status],
		"order_date": order.OrderDate, "deadline": order.Deadline, "customer_note": order.CustomerNote,
		"design_status": order.DesignStatus, "total": order.Total, "paid": paid, "items": lines, "files": files,
		"branch": map[string]string{"name": branch.Name, "address": branch.Address, "city": branch.City, "phone": branch.Phone},
		"bank":   map[string]string{"name": company.BankName, "number": company.BankAccountNumber, "holder": company.BankAccountHolder},
	}).WithHeader("Cache-Control", "no-store").WithHeader("X-Robots-Tag", "noindex")
}

func TrackDesign(r *web.Request) *web.Response {
	order, res := orderByToken(r)
	if res != nil {
		return res
	}
	fileID, err := r.PathInt("file")
	if err != nil {
		return web.JSON(map[string]any{"message": "File desain tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}
	return admin.DesignResponse(r, order.ID, int64(fileID))
}

type decisionForm struct {
	FileID  int64  `json:"file_id"`
	Approve bool   `json:"approve"`
	Comment string `json:"comment"`
}

func Decide(r *web.Request) *web.Response {
	order, res := orderByToken(r)
	if res != nil {
		return res
	}
	form, err := r.Bind[decisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.DecideDesign(r, order, form.FileID, form.Approve, form.Comment); err != nil {
		return admin.Fail(err)
	}
	return web.NoContent()
}
