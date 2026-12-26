package tests

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"jahitin/bootstrap"
	"jahitin/models"
	"jahitin/services"
)

type shop struct {
	t                                         *testing.T
	c                                         *laraveltest.Client
	pst, cmh, cash, bank                      int64
	product, customer, worker, cloth, orderID int64
	steps                                     []int64
}

type obj = map[string]any

type id struct {
	ID int64 `json:"id"`
}

func (s *shop) post(path string, body any, status int) string {
	s.t.Helper()
	res := s.c.PostJSON("/api/"+path, body)
	if res.Status != status {
		s.t.Fatalf("POST %s = %d, want %d: %s", path, res.Status, status, res.Body)
	}
	return res.Body
}

func (s *shop) created(path string, body any) int64 {
	s.t.Helper()
	return decode[id](s.t, s.post(path, body, http.StatusCreated)).ID
}

func (s *shop) refused(path string, body any, contains string) {
	s.t.Helper()
	out := s.post(path, body, http.StatusUnprocessableEntity)
	if !strings.Contains(out, contains) {
		s.t.Fatalf("POST %s: want %q in %s", path, contains, out)
	}
}

func (s *shop) get(path string) string {
	s.t.Helper()
	res := s.c.GetJSON("/api/" + path)
	res.AssertOK()
	return res.Body
}

func (s *shop) as(email string) {
	s.t.Helper()
	s.c.PostJSON("/api/auth/logout", nil)
	login(s.t, s.c, email)
}

func newShop(t *testing.T) *shop {
	t.Helper()
	s := &shop{t: t, c: testClient(t)}
	s.pst, s.cmh = branch(t, s.c, "PST"), branch(t, s.c, "CMH")
	s.cash, s.bank = account(t, s.c, "1101"), account(t, s.c, "1102")
	login(t, s.c, "owner@jahitin.test")
	res := s.c.PostJSON("/api/admin/products", obj{
		"name": "Kaos", "category": "kaos", "base_price": 60000, "long_sleeve_extra": 5000, "has_sleeve": true, "is_public": true, "is_active": true,
		"size_extras": obj{"XXL": 7000}, "tiers": []obj{{"min_qty": 10, "price": 50000}},
		"options": []obj{{"name": "Sablon depan", "kind": "sablon", "price": 3000}},
		"steps":   []obj{{"name": "Potong", "wage": 1000, "days": 1}, {"name": "Jahit", "wage": 5000, "days": 3}},
	})
	res.AssertOK()
	s.product = decode[id](t, res.Body).ID
	s.customer = s.created("admin/customers", obj{"branch_id": s.pst, "name": "Agus Rahasia", "phone": "081299998888", "notes": "catatan-internal"})
	s.worker = s.created("admin/workers", obj{"branch_id": s.pst, "name": "Asep"})
	res = s.c.PostJSON("/api/admin/materials", obj{"name": "Katun", "unit": "m", "min_qty": 500})
	res.AssertOK()
	s.cloth = decode[id](t, res.Body).ID
	s.post("admin/cash", obj{"branch_id": s.pst, "direction": "in", "date": services.Today(), "account_id": account(t, s.c, "3101"), "cash_account_id": s.cash, "amount": 5_000_000}, http.StatusCreated)
	return s
}

func (s *shop) orderBody(qty int64) obj {
	return obj{
		"branch_id": s.pst, "customer_id": s.customer, "deadline": services.AddDays(services.Today(), 7),
		"discount": 1000, "dp_required": 100000, "notes": "catatan-internal",
		"items": []obj{{"product_id": s.product, "sizes": []obj{{"size": "M", "sleeve": "pendek", "qty": qty}}}},
	}
}

func (s *shop) newOrder(qty int64) int64 {
	s.t.Helper()
	s.orderID = s.created("admin/orders", s.orderBody(qty))
	items, err := services.Items(s.c.Context(), s.orderID)
	if err != nil {
		s.t.Fatal(err)
	}
	s.steps = nil
	for _, step := range items[0].Steps {
		s.steps = append(s.steps, step.ID)
	}
	return s.orderID
}

func (s *shop) order() models.Order {
	s.t.Helper()
	o, err := services.FindOrder(s.c.Context(), s.orderID)
	if err != nil {
		s.t.Fatal(err)
	}
	return o
}

func (s *shop) path(suffix string) string { return fmt.Sprintf("admin/orders/%d%s", s.orderID, suffix) }

func (s *shop) upload(content []byte, status int) string {
	s.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("file", "desain.png")
	_, _ = part.Write(content)
	_ = w.Close()
	res := s.c.PostBody("/api/"+s.path("/files"), w.FormDataContentType(), body.Bytes())
	if res.Status != status {
		s.t.Fatalf("upload = %d, want %d: %s", res.Status, status, res.Body)
	}
	return res.Body
}

func picture() []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	return buf.Bytes()
}

// startProduction uploads a design, has the customer approve it, and starts work.
func (s *shop) startProduction() {
	s.t.Helper()
	s.post(s.path("/payments"), obj{"date": services.Today(), "amount": 100000, "cash_account_id": s.cash}, http.StatusCreated)
	file := decode[id](s.t, s.upload(picture(), http.StatusCreated)).ID
	s.post("public/orders/"+s.order().Token+"/design", obj{"file_id": file, "approve": true}, http.StatusNoContent)
	s.post(s.path("/status"), obj{"status": "produksi"}, http.StatusNoContent)
}

func (s *shop) work(step int, qty int64) int64 {
	s.t.Helper()
	return s.created("admin/work-logs", obj{"step_id": s.steps[step], "worker_id": s.worker, "date": services.Today(), "qty": qty})
}

func (s *shop) balance(branchID int64, key string) int64 {
	s.t.Helper()
	rows, err := services.Balances(s.c.Context(), branchID, "", "9999-12-31")
	if err != nil {
		s.t.Fatal(err)
	}
	a, err := services.AccountByKey(s.c.Context(), key)
	if err != nil {
		s.t.Fatal(err)
	}
	for _, row := range rows {
		if row.AccountID == a.ID {
			return row.Amount
		}
	}
	return 0
}

func (s *shop) expect(want map[string]int64) {
	s.t.Helper()
	for key, amount := range want {
		if got := s.balance(0, key); got != amount {
			s.t.Errorf("%s = %d, want %d", key, got, amount)
		}
	}
}

func TestOrderLifeCycleAndLedger(t *testing.T) {
	s := newShop(t)
	today := services.Today()
	s.post("admin/materials/purchase", obj{"branch_id": s.pst, "material_id": s.cloth, "date": today, "qty": 1000, "total": 300000, "cash_account_id": s.cash}, http.StatusNoContent)
	s.newOrder(12)
	// 12 pieces reach the tier: 12 x 50.000 = 600.000, less 1.000.
	if o := s.order(); o.Total != 599000 || o.Status != "menunggu_dp" {
		t.Fatalf("order = %d %s", o.Total, o.Status)
	}
	s.startProduction()
	s.expect(map[string]int64{models.KeyCustomerDeposit: 100000, models.KeySales: 0})
	s.post(s.path("/materials"), obj{"material_id": s.cloth, "date": today, "qty": 500}, http.StatusNoContent)
	s.work(0, 12)
	s.work(1, 7)
	s.expect(map[string]int64{models.KeyWIP: 150000 + 12000 + 35000, models.KeyWagesPayable: 47000, models.KeyInventory: 150000})

	items, _ := services.Items(s.c.Context(), s.orderID)
	line := func(qty int64) obj {
		return obj{"date": today, "lines": []obj{{"item_id": items[0].ID, "qty": qty}}}
	}
	s.refused(s.path("/deliveries"), line(8), "hanya 7")
	s.post(s.path("/deliveries"), line(5), http.StatusCreated)
	// 5/12 of 600.000 and 1.000, both rounded down; the deposit is used first.
	s.expect(map[string]int64{models.KeySales: 250000, models.KeyDiscount: -416, models.KeyCustomerDeposit: 0, models.KeyReceivable: 149584, models.KeyCOGS: 82083})

	s.work(1, 5)
	if got := s.order().Status; got != "siap_kirim" {
		t.Fatalf("status = %s", got)
	}
	s.post(s.path("/deliveries"), line(7), http.StatusCreated)
	if got := s.order().Status; got != "selesai" {
		t.Fatalf("status = %s", got)
	}
	wages := int64(12000 + 60000)
	s.expect(map[string]int64{models.KeySales: 600000, models.KeyDiscount: -1000, models.KeyReceivable: 499000, models.KeyCOGS: 150000 + wages, models.KeyWIP: 0})

	s.post(s.path("/payments"), obj{"date": today, "amount": 499000, "cash_account_id": s.bank}, http.StatusCreated)
	s.expect(map[string]int64{models.KeyReceivable: 0, models.KeyCustomerDeposit: 0})

	worker := fmt.Sprintf("admin/workers/%d", s.worker)
	s.created(worker+"/advances", obj{"date": today, "amount": 20000, "cash_account_id": s.cash})
	s.expect(map[string]int64{models.KeyWorkerAdvance: 20000})
	run := obj{"from": today, "to": today, "date": today, "deduction": 30000, "cash_account_id": s.cash}
	s.refused(worker+"/payrolls", run, "kasbon")
	run["deduction"] = 20000
	payroll := s.created(worker+"/payrolls", run)
	s.expect(map[string]int64{models.KeyWorkerAdvance: 0, models.KeyWagesPayable: 0})
	s.refused(worker+"/payrolls", run, "Tidak ada upah")
	var log models.WorkLog
	log, err := db.Table("work_logs").First[models.WorkLog](s.c.Context())
	if err != nil {
		t.Fatal(err)
	}
	s.refused(fmt.Sprintf("admin/work-logs/%d/void", log.ID), nil, "sudah dibayar")

	for _, path := range []string{s.path("/spk.pdf"), s.path("/invoice.pdf"), fmt.Sprintf("admin/payrolls/%d/slip.pdf", payroll)} {
		res := s.c.Get("/api/" + path)
		res.AssertOK()
		if !strings.HasPrefix(res.Body, "%PDF") {
			t.Fatalf("%s is not a PDF", path)
		}
	}
	getReports(t, s.c, 0)
	getReports(t, s.c, s.pst)
}

func TestRefusals(t *testing.T) {
	s := newShop(t)
	today := services.Today()
	body := s.orderBody(12)
	body["request_key"] = "once"
	s.created("admin/orders", body)
	s.refused("admin/orders", body, "sudah tersimpan")
	s.newOrder(12)

	s.refused(s.path("/status"), obj{"status": "selesai"}, "tidak bisa langsung")
	s.refused(s.path("/status"), obj{"status": "produksi"}, "tidak bisa langsung")
	s.refused(s.path("/payments"), obj{"date": today, "amount": 599001, "cash_account_id": s.cash}, "Kelebihan bayar")
	s.refused("admin/work-logs", obj{"step_id": s.steps[0], "worker_id": s.worker, "date": today, "qty": 1}, "tidak diproduksi")
	s.upload([]byte("<html><script>x</script>"), http.StatusUnprocessableEntity)
	s.upload(append(picture(), make([]byte, 5<<20)...), http.StatusUnprocessableEntity)

	pay := obj{"date": today, "amount": 100000, "cash_account_id": s.cash, "request_key": "pay-once"}
	payment := s.created(s.path("/payments"), pay)
	s.refused(s.path("/payments"), pay, "sudah tersimpan")

	s.as("admin@jahitin.test")
	s.refused(s.path("/status"), obj{"status": "produksi", "override_reason": "buru-buru sekali"}, "Hanya pemilik")
	s.as("owner@jahitin.test")
	s.refused(s.path("/status"), obj{"status": "produksi"}, "Tulis alasan")
	s.post(s.path("/status"), obj{"status": "produksi", "override_reason": "Pelanggan setuju lewat telepon"}, http.StatusNoContent)
	if o := s.order(); o.OverrideReason == "" || o.OverriddenBy == nil {
		t.Fatal("override was not recorded")
	}
	s.upload(picture(), http.StatusUnprocessableEntity)

	s.refused("admin/work-logs", obj{"step_id": s.steps[1], "worker_id": s.worker, "date": today, "qty": 1}, "Baru 0 potong")
	work := obj{"step_id": s.steps[0], "worker_id": s.worker, "date": today, "qty": 6, "request_key": "work-once"}
	first := s.created("admin/work-logs", work)
	s.refused("admin/work-logs", work, "sudah tersimpan")
	s.refused("admin/work-logs", obj{"step_id": s.steps[0], "worker_id": s.worker, "date": today, "qty": 7}, "tinggal 6")
	s.work(1, 6)
	s.refused(fmt.Sprintf("admin/work-logs/%d/void", first), nil, "Batalkan yang itu")

	s.refused(s.path("/materials"), obj{"material_id": s.cloth, "date": today, "qty": 1}, "tidak cukup")
	s.refused("admin/materials/adjust", obj{"branch_id": s.pst, "material_id": s.cloth, "date": today, "qty": -1, "note": "hitung"}, "tidak cukup")
	s.refused("admin/materials/transfer", obj{"branch_id": s.pst, "to_branch_id": s.cmh, "material_id": s.cloth, "date": today, "qty": 1}, "tidak cukup")

	items, _ := services.Items(s.c.Context(), s.orderID)
	s.post(s.path("/deliveries"), obj{"date": today, "lines": []obj{{"item_id": items[0].ID, "qty": 2}}}, http.StatusCreated)
	s.refused(fmt.Sprintf("admin/payments/%d/void", payment), nil, "sudah dipakai")
	s.refused(s.path("/cancel"), obj{"reason": "batal saja", "money": "kembali", "cash_account_id": s.cash}, "sudah diserahkan")
}

func TestCancelSettlesDepositAndWork(t *testing.T) {
	s := newShop(t)
	s.newOrder(10)
	s.startProduction()
	s.work(0, 4)
	s.refused(s.path("/cancel"), obj{"reason": "acara batal"}, "dikembalikan atau hangus")
	s.post(s.path("/cancel"), obj{"reason": "acara batal", "money": "kembali", "cash_account_id": s.cash}, http.StatusNoContent)
	s.expect(map[string]int64{models.KeyCustomerDeposit: 0, models.KeyWIP: 0, models.KeyStockLoss: 4000, models.KeyWagesPayable: 4000, models.KeyCash: 5_000_000})
	s.refused(s.path("/cancel"), obj{"reason": "acara batal"}, "tidak bisa dibatalkan")
	getReports(t, s.c, s.pst)
}

func TestNameListMustMatchBeforeProduction(t *testing.T) {
	s := newShop(t)
	body := s.orderBody(2)
	body["items"] = []obj{{"product_id": s.product, "sizes": []obj{{"size": "M", "qty": 2}}, "names": []obj{{"name": "Budi", "size": "M"}}}}
	s.orderID = s.created("admin/orders", body)
	s.post(s.path("/payments"), obj{"date": services.Today(), "amount": 100000, "cash_account_id": s.cash}, http.StatusCreated)
	s.refused(s.path("/status"), obj{"status": "produksi", "override_reason": "tanpa desain"}, "daftar nama")
}

func TestMaterialAverageAndTransferBalance(t *testing.T) {
	s := newShop(t)
	today := services.Today()
	buy := obj{"branch_id": s.pst, "material_id": s.cloth, "date": today, "qty": 100, "total": 100000, "cash_account_id": s.cash}
	s.post("admin/materials/purchase", buy, http.StatusNoContent)
	buy["total"], buy["on_credit"] = 200000, true
	s.post("admin/materials/purchase", buy, http.StatusNoContent)
	s.post("admin/materials/transfer", obj{"branch_id": s.pst, "to_branch_id": s.cmh, "material_id": s.cloth, "date": today, "qty": 50}, http.StatusNoContent)
	if got := s.balance(s.cmh, models.KeyInventory); got != 75000 {
		t.Fatalf("moving average transfer = %d", got)
	}
	var debt id
	debts := decode[struct{ Debts []id }](t, s.get("admin/materials"))
	debt = debts.Debts[0]
	pay := fmt.Sprintf("admin/materials/purchase/%d/pay", debt.ID)
	s.refused(pay, obj{"amount": 200001, "date": today, "cash_account_id": s.cash}, "Kelebihan bayar")
	s.post(pay, obj{"amount": 200000, "date": today, "cash_account_id": s.cash}, http.StatusNoContent)
	s.expect(map[string]int64{models.KeyPayable: 0, models.KeyInterBranch: 0, models.KeyInventory: 300000})
	getReports(t, s.c, s.pst)
	getReports(t, s.c, s.cmh)
	getReports(t, s.c, 0)
}

func TestBranchIsolation(t *testing.T) {
	s := newShop(t)
	today := services.Today()
	s.post("admin/materials/purchase", obj{"branch_id": s.pst, "material_id": s.cloth, "date": today, "qty": 100, "total": 1000, "on_credit": true}, http.StatusNoContent)
	s.newOrder(10)
	s.startProduction()
	log := s.work(0, 3)
	payroll := s.created(fmt.Sprintf("admin/workers/%d/payrolls", s.worker), obj{"from": today, "to": today, "date": today, "cash_account_id": s.cash})
	s.post("public/quotes", obj{"branch_id": s.pst, "name": "Maya", "phone": "081200000999", "product_id": s.product, "sizes": []obj{{"size": "M", "qty": 3}}}, http.StatusCreated)
	payment, err := db.Table("payments").First[models.Payment](s.c.Context())
	_ = err
	var paymentID, debtID, requestID, fileID int64
	for table, target := range map[string]*int64{"payments": &paymentID, "material_moves": &debtID, "quote_requests": &requestID, "order_files": &fileID} {
		row, err := db.Table(table).First[id](s.c.Context())
		if err != nil {
			t.Fatal(err)
		}
		*target = row.ID
	}
	_ = payment

	// Make the branch admin belong to the other branch, so every rule is checked against a manager too.
	if _, err := db.Exec(s.c.Context(), "UPDATE users SET branch_id = ? WHERE email = 'admin@jahitin.test'", s.cmh); err != nil {
		t.Fatal(err)
	}
	s.as("admin@jahitin.test")
	gets := []string{
		s.path(""), s.path("/spk.pdf"), s.path("/invoice.pdf"), s.path(fmt.Sprintf("/files/%d", fileID)),
		fmt.Sprintf("admin/workers/%d/unpaid", s.worker), fmt.Sprintf("admin/payrolls/%d/slip.pdf", payroll),
	}
	for _, path := range gets {
		if res := s.c.GetJSON("/api/" + path); res.Status != http.StatusForbidden {
			t.Errorf("GET %s = %d", path, res.Status)
		}
	}
	posts := []string{
		s.path("/status"), s.path("/payments"), s.path("/deliveries"), s.path("/materials"), s.path("/cancel"),
		fmt.Sprintf("admin/work-logs/%d/void", log), fmt.Sprintf("admin/payments/%d/void", paymentID),
		fmt.Sprintf("admin/workers/%d/advances", s.worker), fmt.Sprintf("admin/workers/%d/payrolls", s.worker),
		fmt.Sprintf("admin/materials/purchase/%d/pay", debtID), fmt.Sprintf("admin/requests/%d/convert", requestID),
		fmt.Sprintf("admin/requests/%d/reject", requestID),
	}
	for _, path := range posts {
		if res := s.c.PostJSON("/api/"+path, obj{}); res.Status != http.StatusForbidden {
			t.Errorf("POST %s = %d", path, res.Status)
		}
	}
	s.upload(picture(), http.StatusForbidden)
	for _, path := range []string{s.path(""), fmt.Sprintf("admin/workers/%d", s.worker), fmt.Sprintf("admin/customers/%d", s.customer)} {
		if res := s.c.PutJSON("/api/"+path, obj{}); res.Status != http.StatusForbidden {
			t.Errorf("PUT %s = %d", path, res.Status)
		}
	}
	s.refused("admin/work-logs", obj{"step_id": 999999}, "tahap")
	if res := s.c.PostJSON("/api/admin/work-logs", obj{"step_id": s.steps[1], "worker_id": s.worker, "date": today, "qty": 1}); res.Status != http.StatusForbidden {
		t.Errorf("work log in another branch = %d", res.Status)
	}
	s.refused("admin/orders", s.orderBody(1), "dari cabang ini")
	for _, path := range []string{"orders", "board", "customers", "workers", "payrolls", "work-logs", "requests", "work/queue"} {
		body := s.get(fmt.Sprintf("admin/%s?branch_id=%d", path, s.pst))
		if strings.Contains(body, "Agus Rahasia") || strings.Contains(body, "Asep") || strings.Contains(body, "Maya") {
			t.Errorf("%s leaks another branch: %s", path, body)
		}
	}

	s.as("staf@jahitin.test")
	for _, path := range []string{"workers", "payrolls", "reports"} {
		s.c.GetJSON("/api/admin/" + path).AssertStatus(http.StatusForbidden)
	}
}

func TestPublicPages(t *testing.T) {
	s := newShop(t)
	catalog := s.get("public/catalog")
	if strings.Contains(catalog, "wage") {
		t.Fatalf("catalog leaks wages: %s", catalog)
	}
	quote := decode[services.Quote](t, s.post("public/estimate", obj{
		"product_id": s.product, "options": []string{"Sablon depan"},
		"sizes": []obj{{"size": "M", "qty": 7}, {"size": "XXL", "sleeve": "panjang", "qty": 1}},
	}, http.StatusOK))
	if quote.Total != 7*63000+75000 || quote.Need != 2 || quote.NextPrice != 50000 {
		t.Fatalf("quote = %+v", quote)
	}

	s.newOrder(10)
	s.startProduction()
	s.work(0, 2)
	token := s.order().Token
	if len(token) < 22 {
		t.Fatalf("token too short: %s", token)
	}
	body := s.get("public/orders/" + token)
	for _, secret := range []string{"catatan-internal", "81299998888", "Agus Rahasia", "wage", "cost", "Asep", "override"} {
		if strings.Contains(body, secret) {
			t.Errorf("tracking page leaks %q: %s", secret, body)
		}
	}
	s.c.GetJSON("/api/public/orders/" + strings.Repeat("a", 27)).AssertStatus(http.StatusNotFound)
	s.c.GetJSON(fmt.Sprintf("/api/public/orders/%d", s.orderID)).AssertStatus(http.StatusNotFound)
	s.c.Get("/api/public/orders/" + token + "/files/1").AssertOK()
	first := s.orderID
	s.newOrder(10)
	s.c.Get("/api/public/orders/" + s.order().Token + "/files/1").AssertStatus(http.StatusNotFound)
	s.orderID = first

	request := obj{"branch_id": s.pst, "name": "Maya", "phone": "081200000999", "product_id": s.product, "sizes": []obj{{"size": "M", "qty": 3}}, "request_key": "q1", "estimate": 1}
	s.post("public/quotes", request, http.StatusCreated)
	s.refused("public/quotes", request, "sudah tersimpan")
	s.refused("public/quotes", obj{"name": "M", "phone": "1"}, "nama")
	stored, err := services.FindQuoteRequest(s.c.Context(), 1)
	if err != nil || stored.Estimate != 180000 {
		t.Fatalf("estimate = %d %v", stored.Estimate, err)
	}
	for range 2 {
		s.c.PostJSON("/api/public/quotes", obj{})
	}
	s.post("public/quotes", request, http.StatusTooManyRequests)

	converted := s.created("admin/requests/1/convert", nil)
	s.refused("admin/requests/1/convert", nil, "sudah diproses")
	s.orderID = converted
	if s.order().Status != "penawaran" {
		t.Fatal("converted order is not a quotation")
	}
}

func TestDesignDecision(t *testing.T) {
	s := newShop(t)
	s.newOrder(10)
	file := decode[id](t, s.upload(picture(), http.StatusCreated)).ID
	path := "public/orders/" + s.order().Token + "/design"
	s.refused(path, obj{"file_id": file, "approve": false}, "perlu diubah")
	s.post(path, obj{"file_id": file, "approve": false, "comment": "Logo diperbesar"}, http.StatusNoContent)
	s.refused(path, obj{"file_id": file, "approve": true}, "sudah dijawab")
	next := decode[id](t, s.upload(picture(), http.StatusCreated)).ID
	s.post(path, obj{"file_id": next, "approve": true}, http.StatusNoContent)
	if s.order().DesignStatus != "disetujui" {
		t.Fatal("approval not recorded")
	}
}

func TestDemoSeedBalances(t *testing.T) {
	t.Chdir(t.TempDir())
	client := laraveltest.New(t, bootstrap.Options(), testEnv("sqlite://"+filepath.Join(t.TempDir(), "demo.sqlite")))
	client.Command("migrate --force").AssertSuccessful()
	client.Command("db:seed --force").AssertSuccessful()
	login(t, client, "owner@jahitin.test")
	for _, branchID := range []int64{0, branch(t, client, "PST"), branch(t, client, "CMH")} {
		r := getReports(t, client, branchID)
		if r.CashFlow.Closing < 0 {
			t.Errorf("branch %d has negative cash", branchID)
		}
	}
	ctx := client.Context()
	for _, key := range []string{models.KeyWIP, models.KeyWagesPayable, models.KeyCustomerDeposit, models.KeyReceivable, models.KeyInventory} {
		a, err := services.AccountByKey(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		type row struct {
			Total int64 `db:"total"`
		}
		got, err := db.SelectOne[row](ctx, "SELECT COALESCE(SUM(debit - credit), 0) AS total FROM journal_lines WHERE account_id = ?", a.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Total == 0 {
			continue
		}
		if credit := key == models.KeyWagesPayable || key == models.KeyCustomerDeposit; credit == (got.Total > 0) {
			t.Errorf("%s has the wrong sign: %d", key, got.Total)
		}
	}
	client.GetJSON("/api/admin/dashboard").AssertOK()
}

func TestStaffCannotSkipTheDownPayment(t *testing.T) {
	s := newShop(t)
	s.as("staf@jahitin.test")
	body := s.orderBody(24)
	body["as_quote"], body["dp_required"] = true, 100000
	body["customer_id"] = s.created("admin/customers", obj{"name": "Bu Rina", "phone": "081255556666"})
	s.orderID = s.created("admin/orders", body)
	s.refused(s.path("/status"), obj{"status": models.StatusWaitDesign}, "DP belum lunas")
	pay := func(amount int64) int64 {
		return s.created(s.path("/payments"), obj{"date": services.Today(), "amount": amount, "cash_account_id": s.cash})
	}
	pay(1000)
	s.refused(s.path("/status"), obj{"status": models.StatusWaitDesign}, "DP belum lunas")
	payment := pay(99000)
	if got := s.order().Status; got != models.StatusWaitDesign {
		t.Fatalf("status after full DP = %s", got)
	}
	s.as("owner@jahitin.test")
	s.post(fmt.Sprintf("admin/payments/%d/void", payment), nil, http.StatusNoContent)
	if got := s.order().Status; got != models.StatusWaitDP {
		t.Fatalf("status after voided DP = %s", got)
	}
}

func TestCustomerSearchByLocalPhone(t *testing.T) {
	s := newShop(t)
	s.as("owner@jahitin.test")
	s.created("admin/customers", obj{"branch_id": s.pst, "name": "Pak Cari", "phone": "0857-1111-2222"})
	if !strings.Contains(s.get("admin/customers?q=0857-1111"), "Pak Cari") {
		t.Fatal("customer not found by local phone format")
	}
}

func TestNameMismatchChecksEveryRow(t *testing.T) {
	base := models.Item{Name: "Kaos", Qty: 2, Sizes: []models.ItemSize{{Size: "M", Sleeve: "pendek", Qty: 2}}}
	// First row missing size while second row has size must fail.
	partial := base
	partial.Names = []models.JerseyName{{Name: "A", Size: ""}, {Name: "B", Size: "M"}}
	if got := services.NameMismatch(partial); !strings.Contains(got, "belum punya ukuran") {
		t.Fatalf("partial mismatch = %q", got)
	}
	// Extra size not present in grid must fail.
	extra := base
	extra.Names = []models.JerseyName{{Name: "A", Size: "M"}, {Name: "B", Size: "L"}}
	if got := services.NameMismatch(extra); !strings.Contains(got, "di daftar nama 1") {
		t.Fatalf("extra size mismatch = %q", got)
	}
	extraOnly := models.Item{Name: "Kaos", Qty: 1, Sizes: []models.ItemSize{{Size: "M", Sleeve: "pendek", Qty: 0}}, Names: []models.JerseyName{{Name: "B", Size: "L"}}}
	if got := services.NameMismatch(extraOnly); !strings.Contains(got, "ukuran L") {
		t.Fatalf("extra-only size mismatch = %q", got)
	}
	// All rows without size remain allowed.
	none := base
	none.Names = []models.JerseyName{{Name: "A"}, {Name: "B"}}
	if got := services.NameMismatch(none); got != "" {
		t.Fatalf("all-empty sizes rejected: %q", got)
	}
}

func TestForfeitDepositUsesSystemKey4901(t *testing.T) {
	s := newShop(t)
	s.newOrder(10)
	s.post(s.path("/payments"), obj{"date": services.Today(), "amount": 100000, "cash_account_id": s.cash}, http.StatusCreated)
	s.post(s.path("/cancel"), obj{"reason": "batal sepihak", "money": "hangus"}, http.StatusNoContent)
	s.expect(map[string]int64{models.KeyCustomerDeposit: 0, models.KeyOtherRevenue: 100000})

	otherID := account(t, s.c, "4901")
	res := s.c.PutJSON(fmt.Sprintf("/api/admin/accounts/%d", otherID), obj{"code": "4901", "name": "Pendapatan Lain", "type": "revenue", "is_active": false})
	res.AssertStatus(http.StatusUnprocessableEntity)
}

func TestWageSlipSnapshotAndCancelledInvoice(t *testing.T) {
	s := newShop(t)
	today := services.Today()
	s.newOrder(10)
	s.startProduction()
	s.work(0, 10)
	workerPath := fmt.Sprintf("admin/workers/%d", s.worker)
	s.created(workerPath+"/advances", obj{"date": today, "amount": 20000, "cash_account_id": s.cash})
	payrollID := s.created(workerPath+"/payrolls", obj{"from": today, "to": today, "date": today, "deduction": 5000, "cash_account_id": s.cash})
	// Add another advance after payroll; snapshot must stay at 15000.
	s.created(workerPath+"/advances", obj{"date": today, "amount": 10000, "cash_account_id": s.cash})
	p, err := db.SelectOne[models.Payroll](s.c.Context(), "SELECT p.*, w.name AS worker_name FROM payrolls p JOIN workers w ON w.id = p.worker_id WHERE p.id = ?", payrollID)
	if err != nil || p.AdvanceAfter == nil || *p.AdvanceAfter != 15000 {
		t.Fatalf("advance_after = %+v, err = %v", p.AdvanceAfter, err)
	}
	slip := s.c.Get(fmt.Sprintf("/api/admin/payrolls/%d/slip.pdf", payrollID))
	slip.AssertOK()
	if !strings.HasPrefix(slip.Body, "%PDF") {
		t.Fatal("slip is not a PDF")
	}
	// Legacy NULL snapshot falls back to historical query safely.
	if _, err := db.Exec(s.c.Context(), "UPDATE payrolls SET advance_after = NULL WHERE id = ?", payrollID); err != nil {
		t.Fatal(err)
	}
	s.c.Get(fmt.Sprintf("/api/admin/payrolls/%d/slip.pdf", payrollID)).AssertOK()

	// Cancelled order invoice still renders cleanly.
	s.newOrder(5)
	s.post(s.path("/cancel"), obj{"reason": "batal cetak"}, http.StatusNoContent)
	inv := s.c.Get("/api/" + s.path("/invoice.pdf"))
	inv.AssertOK()
	if !strings.HasPrefix(inv.Body, "%PDF") {
		t.Fatal("cancelled invoice is not a PDF")
	}
}

func TestDashboardUnpaidCountAndJournalReversed(t *testing.T) {
	s := newShop(t)
	for range 9 {
		s.newOrder(2)
	}
	dash := decode[struct {
		Unpaid      []obj `json:"unpaid"`
		UnpaidCount int64 `json:"unpaid_count"`
	}](t, s.get("admin/dashboard"))
	if len(dash.Unpaid) != 8 || dash.UnpaidCount != 9 {
		t.Fatalf("unpaid len=%d count=%d, want 8 and 9", len(dash.Unpaid), dash.UnpaidCount)
	}

	jID := s.created("admin/journals", obj{
		"branch_id": s.pst, "date": services.Today(), "description": "Koreksi kas",
		"lines": []obj{
			{"account_id": account(t, s.c, "6901"), "debit": 10000, "credit": 0},
			{"account_id": s.cash, "debit": 0, "credit": 10000},
		},
	})
	detail := decode[struct {
		Journal struct {
			Reversed bool `json:"reversed"`
		} `json:"journal"`
	}](t, s.get(fmt.Sprintf("admin/journals/%d", jID)))
	if detail.Journal.Reversed {
		t.Fatal("new journal marked reversed")
	}
	s.post(fmt.Sprintf("admin/journals/%d/void", jID), nil, http.StatusNoContent)
	detail = decode[struct {
		Journal struct {
			Reversed bool `json:"reversed"`
		} `json:"journal"`
	}](t, s.get(fmt.Sprintf("admin/journals/%d", jID)))
	if !detail.Journal.Reversed {
		t.Fatal("voided journal not marked reversed")
	}
	s.refused(fmt.Sprintf("admin/journals/%d/void", jID), nil, "sudah dibatalkan")
}

func TestUsersInactiveBranchSettingsAndPublic404(t *testing.T) {
	s := newShop(t)
	// Deactivate secondary branch and confirm user creation rejects it.
	s.c.PutJSON(fmt.Sprintf("/api/admin/branches/%d", s.cmh), obj{"code": "CMH", "name": "Cimahi", "is_active": false}).AssertStatus(http.StatusNoContent)
	s.refused("admin/users", obj{"name": "Budi", "email": "budi@jahitin.test", "role": "staff", "branch_id": s.cmh, "password": "password123", "is_active": true}, "Cabang")

	// Settings email validation accepts empty and valid email, rejects bad format.
	s.c.PutJSON("/api/admin/settings", obj{"business_name": "Jahitin", "email": "bukan-email"}).AssertStatus(http.StatusUnprocessableEntity)
	s.c.PutJSON("/api/admin/settings", obj{"business_name": "Jahitin", "email": ""}).AssertStatus(http.StatusNoContent)
	s.c.PutJSON("/api/admin/settings", obj{"business_name": "Jahitin", "email": "halo@jahitin.test"}).AssertStatus(http.StatusNoContent)

	// Invalid public tracking token returns friendly Indonesian JSON message.
	res := s.c.GetJSON("/api/public/orders/token-tidak-ada")
	res.AssertStatus(http.StatusNotFound)
	if !strings.Contains(res.Body, "Tautan pesanan tidak ditemukan.") {
		t.Fatalf("unexpected 404 body: %s", res.Body)
	}
}
