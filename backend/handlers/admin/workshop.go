package admin

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/handlers/pdfutil"
	"jahitin/models"
	"jahitin/services"
)

type boardStep struct {
	Name string `json:"name"`
	Done int64  `json:"done"`
	Qty  int64  `json:"qty"`
}

type boardRow struct {
	orderRow
	Steps    []boardStep `json:"steps"`
	DaysLeft int         `json:"days_left"`
	Current  string      `json:"current"`
}

func daysBetween(from, to string) int {
	a, errA := time.Parse(services.DateLayout, from)
	b, errB := time.Parse(services.DateLayout, to)
	if errA != nil || errB != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

// activeOrders returns unfinished orders with progress summed per step name.
func activeOrders(r *web.Request) ([]boardRow, []string, error) {
	branch := ReadBranch(r)
	orders, err := db.Select[orderRow](r, orderSelect+` WHERE (? = 0 OR o.branch_id = ?)
		AND o.status IN ('menunggu_dp', 'menunggu_desain', 'produksi', 'siap_kirim') ORDER BY o.deadline, o.id`, branch, branch)
	if err != nil {
		return nil, nil, err
	}
	type progress struct {
		OrderID  int64  `db:"order_id"`
		Name     string `db:"name"`
		Position int64  `db:"position"`
		Done     int64  `db:"done"`
		Qty      int64  `db:"qty"`
	}
	steps, err := db.Select[progress](r, `
		SELECT i.order_id, s.name, MIN(s.position) AS position, SUM(i.qty) AS qty,
			SUM((SELECT COALESCE(SUM(w.qty), 0) FROM work_logs w WHERE w.step_id = s.id AND w.voided_at IS NULL)) AS done
		FROM order_item_steps s JOIN order_items i ON i.id = s.item_id JOIN orders o ON o.id = i.order_id
		WHERE (? = 0 OR o.branch_id = ?) AND o.status IN ('menunggu_dp', 'menunggu_desain', 'produksi', 'siap_kirim')
		GROUP BY i.order_id, s.name ORDER BY position, s.name`, branch, branch)
	if err != nil {
		return nil, nil, err
	}
	names := []string{}
	position := map[string]int64{}
	for _, s := range steps {
		if p, ok := position[s.Name]; !ok || s.Position < p {
			position[s.Name] = s.Position
		}
		if !slices.Contains(names, s.Name) {
			names = append(names, s.Name)
		}
	}
	slices.SortStableFunc(names, func(a, b string) int { return int(position[a] - position[b]) })
	rows := []boardRow{}
	today := services.Today()
	for _, o := range orders {
		row := boardRow{orderRow: o, Steps: []boardStep{}, DaysLeft: daysBetween(today, o.Deadline)}
		for _, s := range steps {
			if s.OrderID == o.ID {
				row.Steps = append(row.Steps, boardStep{Name: s.Name, Done: s.Done, Qty: s.Qty})
				if row.Current == "" && s.Done < s.Qty && o.Status == models.StatusProduction {
					row.Current = s.Name
				}
			}
		}
		if row.Current == "" {
			row.Current = services.StatusLabel[o.Status]
		}
		rows = append(rows, row)
	}
	return rows, names, nil
}

func Board(r *web.Request) *web.Response {
	rows, names, err := activeOrders(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"orders": rows, "steps": names})
}

func Dashboard(r *web.Request) *web.Response {
	rows, _, err := activeOrders(r)
	if err != nil {
		return web.Fail(err)
	}
	branch := ReadBranch(r)
	atRisk := []boardRow{}
	waiting := map[string]int64{}
	orderCount := map[string]int64{}
	for _, row := range rows {
		if row.DaysLeft <= 4 && row.Status != models.StatusReady {
			atRisk = append(atRisk, row)
		}
		if row.Status != models.StatusProduction {
			continue
		}
		previous := int64(-1)
		for _, s := range row.Steps {
			available := s.Qty
			if previous >= 0 {
				available = min(previous, s.Qty)
			}
			if queued := available - s.Done; queued > 0 {
				waiting[s.Name] += queued
				orderCount[s.Name]++
			}
			previous = s.Done
		}
	}
	bottleneck := map[string]any{"name": "", "pieces": 0, "orders": 0}
	var most int64
	for name, pieces := range waiting {
		if pieces > most || (pieces == most && name < bottleneck["name"].(string)) {
			most = pieces
			bottleneck = map[string]any{"name": name, "pieces": pieces, "orders": orderCount[name]}
		}
	}
	type output struct {
		Worker string `db:"worker" json:"worker"`
		Step   string `db:"step" json:"step"`
		Qty    int64  `db:"qty" json:"qty"`
		Amount int64  `db:"amount" json:"amount"`
	}
	today, err := db.Select[output](r, `
		SELECT x.name AS worker, s.name AS step, SUM(w.qty) AS qty, SUM(w.amount) AS amount
		FROM work_logs w JOIN workers x ON x.id = w.worker_id JOIN order_item_steps s ON s.id = w.step_id
		WHERE (? = 0 OR w.branch_id = ?) AND w.work_date = ? AND w.voided_at IS NULL
		GROUP BY x.id, x.name, s.name ORDER BY x.name, s.name`, branch, branch, services.Today())
	if err != nil {
		return web.Fail(err)
	}
	unpaid, err := db.Select[orderRow](r, `SELECT * FROM (`+orderSelect+` WHERE (? = 0 OR o.branch_id = ?)
		AND o.status NOT IN ('penawaran', 'dibatalkan')) WHERE total > paid ORDER BY status != 'selesai', deadline LIMIT 8`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	type sums struct {
		Due         int64 `db:"due"`
		UnpaidCount int64 `db:"unpaid_count"`
		Requests    int64 `db:"requests"`
	}
	s, err := db.SelectOne[sums](r, `SELECT
		COALESCE((SELECT SUM(o.total - COALESCE((SELECT SUM(amount) FROM payments p WHERE p.order_id = o.id AND p.voided_at IS NULL), 0))
			FROM orders o WHERE (? = 0 OR o.branch_id = ?) AND o.status NOT IN ('penawaran', 'dibatalkan')), 0) AS due,
		(SELECT COUNT(*) FROM orders o WHERE (? = 0 OR o.branch_id = ?) AND o.status NOT IN ('penawaran', 'dibatalkan')
			AND o.total > COALESCE((SELECT SUM(amount) FROM payments p WHERE p.order_id = o.id AND p.voided_at IS NULL), 0)) AS unpaid_count,
		(SELECT COUNT(*) FROM quote_requests WHERE (? = 0 OR branch_id = ?) AND status = 'baru') AS requests`, branch, branch, branch, branch, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"at_risk": atRisk, "bottleneck": bottleneck, "today": today, "unpaid": unpaid, "unpaid_count": s.UnpaidCount, "due": s.Due,
		"new_requests": s.Requests, "active": len(rows),
	})
}

// WorkQueue lists what can be worked on now, with how many pieces each step may still take.
func WorkQueue(r *web.Request) *web.Response {
	branch := ReadBranch(r)
	orders, err := db.Select[orderRow](r, orderSelect+` WHERE (? = 0 OR o.branch_id = ?) AND o.status = 'produksi' ORDER BY o.deadline, o.id`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	type row struct {
		orderRow
		Lines []models.Item `json:"lines"`
	}
	out := []row{}
	for _, o := range orders {
		items, err := services.Items(r, o.ID)
		if err != nil {
			return web.Fail(err)
		}
		out = append(out, row{orderRow: o, Lines: items})
	}
	workers, err := db.Select[models.Worker](r, "SELECT * FROM workers WHERE (? = 0 OR branch_id = ?) AND is_active = 1 ORDER BY name", branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"orders": out, "workers": workers})
}

type workLogRow struct {
	models.WorkLog
	Worker string `db:"worker" json:"worker"`
	Step   string `db:"step" json:"step"`
	Number string `db:"number" json:"number"`
}

func ListWorkLogs(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 15)
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, "SELECT COUNT(*) AS total FROM work_logs WHERE (? = 0 OR branch_id = ?)", branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[workLogRow](r, `
		SELECT w.*, x.name AS worker, s.name AS step, o.number
		FROM work_logs w JOIN workers x ON x.id = w.worker_id JOIN order_item_steps s ON s.id = w.step_id JOIN orders o ON o.id = w.order_id
		WHERE (? = 0 OR w.branch_id = ?) ORDER BY w.work_date DESC, w.id DESC LIMIT ? OFFSET ?`, branch, branch, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"logs": rows, "meta": BuildMeta(page, total.Total)})
}

type WorkForm struct {
	StepID     int64  `json:"step_id"`
	WorkerID   int64  `json:"worker_id"`
	Date       string `json:"date"`
	Qty        int64  `json:"qty"`
	RejectQty  int64  `json:"reject_qty"`
	Rework     bool   `json:"rework"`
	Unpaid     bool   `json:"unpaid"`
	Note       string `json:"note"`
	RequestKey string `json:"request_key"`
}

func CreateWorkLog(r *web.Request) *web.Response {
	form, err := r.Bind[WorkForm]()
	if err != nil {
		return web.Fail(err)
	}
	order, _, err := services.OrderOfStep(r, form.StepID)
	if err != nil {
		return Fail(err)
	}
	if !CanAccess(r, order.BranchID) {
		return Forbidden()
	}
	id, err := services.RecordWork(r, services.WorkInput{
		StepID: form.StepID, WorkerID: form.WorkerID, Date: form.Date, Qty: form.Qty, RejectQty: form.RejectQty,
		Rework: form.Rework, Unpaid: form.Rework && form.Unpaid, Note: form.Note, RequestKey: form.RequestKey, UserID: UserID(r),
	})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func VoidWorkLog(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	log, err := db.Table("work_logs").Find[models.WorkLog](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, log.BranchID) {
		return Forbidden()
	}
	if err := services.VoidWork(r, log.ID, UserID(r)); err != nil {
		return Fail(err)
	}
	return web.NoContent()
}

type workerRow struct {
	models.Worker
	Unpaid  int64  `db:"unpaid" json:"unpaid"`
	Advance int64  `db:"advance" json:"advance"`
	Since   string `db:"since" json:"since"`
}

func ListWorkers(r *web.Request) *web.Response {
	branch := ReadBranch(r)
	rows, err := db.Select[workerRow](r, `
		SELECT w.*,
			COALESCE((SELECT SUM(amount) FROM work_logs l WHERE l.worker_id = w.id AND l.payroll_id IS NULL AND l.voided_at IS NULL), 0) AS unpaid,
			COALESCE((SELECT SUM(amount) FROM worker_advances a WHERE a.worker_id = w.id), 0)
				- COALESCE((SELECT SUM(deduction) FROM payrolls p WHERE p.worker_id = w.id), 0) AS advance,
			COALESCE((SELECT MIN(work_date) FROM work_logs l WHERE l.worker_id = w.id AND l.payroll_id IS NULL AND l.voided_at IS NULL), '') AS since
		FROM workers w WHERE (? = 0 OR w.branch_id = ?) ORDER BY w.is_active DESC, w.name`, branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"workers": rows})
}

type WorkerForm struct {
	BranchID int64  `json:"branch_id"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	IsActive bool   `json:"is_active"`
}

func (f *WorkerForm) valid() (string, bool) {
	name := strings.TrimSpace(f.Name)
	return name, len(name) >= 2 && len(name) <= 80 && len(f.Phone) <= 20
}

func CreateWorker(r *web.Request) *web.Response {
	form, err := r.Bind[WorkerForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := WriteBranch(r, form.BranchID)
	if err != nil {
		return Fail(err)
	}
	name, ok := form.valid()
	if !ok {
		return web.Invalid("name", "Tulis nama karyawan.")
	}
	id, err := db.Table("workers").InsertGetID(r, db.Values{"branch_id": branch, "name": name, "phone": form.Phone, "is_active": true})
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func workerFor(r *web.Request, id int64) (models.Worker, *web.Response) {
	worker, err := db.Table("workers").Find[models.Worker](r, id)
	if err != nil {
		return worker, web.Fail(err)
	}
	if !CanAccess(r, worker.BranchID) {
		return worker, Forbidden()
	}
	return worker, nil
}

func UpdateWorker(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	worker, res := workerFor(r, int64(id))
	if res != nil {
		return res
	}
	form, err := r.Bind[WorkerForm]()
	if err != nil {
		return web.Fail(err)
	}
	name, ok := form.valid()
	if !ok {
		return web.Invalid("name", "Tulis nama karyawan.")
	}
	if _, err := db.Table("workers").Where("id", "=", worker.ID).Update(r, db.Values{"name": name, "phone": form.Phone, "is_active": form.IsActive}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// WorkerUnpaid previews what a pay run over the period would include.
func WorkerUnpaid(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	worker, res := workerFor(r, int64(id))
	if res != nil {
		return res
	}
	from, to, err := DateRange(r)
	if err != nil {
		return Fail(err)
	}
	logs, err := db.Select[workLogRow](r, `
		SELECT w.*, x.name AS worker, s.name AS step, o.number
		FROM work_logs w JOIN workers x ON x.id = w.worker_id JOIN order_item_steps s ON s.id = w.step_id JOIN orders o ON o.id = w.order_id
		WHERE w.worker_id = ? AND w.payroll_id IS NULL AND w.voided_at IS NULL AND w.work_date BETWEEN ? AND ? ORDER BY w.work_date, w.id`, worker.ID, from, to)
	if err != nil {
		return web.Fail(err)
	}
	advance, err := services.AdvanceBalance(r, worker.ID)
	if err != nil {
		return web.Fail(err)
	}
	var gross int64
	for _, l := range logs {
		gross += l.Amount
	}
	return web.JSON(map[string]any{"logs": logs, "gross": gross, "advance": advance})
}

type AdvanceForm struct {
	Date          string `json:"date"`
	Amount        int64  `json:"amount"`
	CashAccountID int64  `json:"cash_account_id"`
	Note          string `json:"note"`
	RequestKey    string `json:"request_key"`
}

func CreateAdvance(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	worker, res := workerFor(r, int64(id))
	if res != nil {
		return res
	}
	form, err := r.Bind[AdvanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	advance, err := services.RecordAdvance(r, services.AdvanceInput{Worker: worker, Date: form.Date, Amount: form.Amount, CashAccountID: form.CashAccountID, Note: form.Note, RequestKey: form.RequestKey, UserID: UserID(r)})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": advance})
}

type PayrollForm struct {
	From          string `json:"from"`
	To            string `json:"to"`
	Date          string `json:"date"`
	Deduction     int64  `json:"deduction"`
	CashAccountID int64  `json:"cash_account_id"`
}

func CreatePayroll(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	worker, res := workerFor(r, int64(id))
	if res != nil {
		return res
	}
	form, err := r.Bind[PayrollForm]()
	if err != nil {
		return web.Fail(err)
	}
	payroll, err := services.PayWages(r, services.PayrollInput{Worker: worker, From: form.From, To: form.To, Date: form.Date, Deduction: form.Deduction, CashAccountID: form.CashAccountID, UserID: UserID(r)})
	if err != nil {
		return Fail(err)
	}
	return web.Created(map[string]any{"id": payroll})
}

func ListPayrolls(r *web.Request) *web.Response {
	branch, page := ReadBranch(r), ParsePage(r, 15)
	type count struct {
		Total int64 `db:"total"`
	}
	total, err := db.SelectOne[count](r, "SELECT COUNT(*) AS total FROM payrolls WHERE (? = 0 OR branch_id = ?)", branch, branch)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[models.Payroll](r, `SELECT p.*, w.name AS worker_name FROM payrolls p JOIN workers w ON w.id = p.worker_id
		WHERE (? = 0 OR p.branch_id = ?) ORDER BY p.id DESC LIMIT ? OFFSET ?`, branch, branch, page.PerPage, page.Offset)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"payrolls": rows, "meta": BuildMeta(page, total.Total)})
}

func WageSlipPDF(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	payroll, err := db.SelectOne[models.Payroll](r, "SELECT p.*, '' AS worker_name FROM payrolls p WHERE id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if !CanAccess(r, payroll.BranchID) {
		return Forbidden()
	}
	data, err := services.WageSlipPDF(r, payroll.ID)
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("slip-"+payroll.Number+".pdf", data, false)
}
