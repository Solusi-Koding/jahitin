package services

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/boombuler/barcode/qr"
	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/barcode"
	"go.laravel.com/db"

	"jahitin/models"
)

var (
	inkRGB   = [3]int{22, 38, 74}
	chalkRGB = [3]int{171, 49, 38}
	kraftRGB = [3]int{238, 228, 208}
	lineRGB  = [3]int{150, 160, 180}
)

type doc struct {
	*fpdf.Fpdf
	tr    func(string) string
	width float64
}

func newDoc(size, orientation string, margin float64) doc {
	pdf := fpdf.New(orientation, "mm", size, "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(true, margin)
	pdf.SetTextColor(inkRGB[0], inkRGB[1], inkRGB[2])
	pdf.SetDrawColor(lineRGB[0], lineRGB[1], lineRGB[2])
	pdf.SetFillColor(kraftRGB[0], kraftRGB[1], kraftRGB[2])
	pdf.SetLineWidth(0.2)
	pdf.AddPage()
	w, _ := pdf.GetPageSize()
	translate := pdf.UnicodeTranslatorFromDescriptor("")
	clean := strings.NewReplacer("\u2013", "-", "\u2014", "-", "\n", " ", "\r", " ", "\t", " ")
	return doc{pdf, func(s string) string { return translate(clean.Replace(s)) }, w - 2*margin}
}

func (d doc) font(style string, size float64) { d.SetFont("Helvetica", style, size) }

// cell draws one box, shortening text that would spill over its neighbour.
func (d doc) cell(w, h float64, text, border, align string, fill bool) {
	t := d.tr(text)
	if d.GetStringWidth(t) > w-2 {
		for len(t) > 0 && d.GetStringWidth(t+"...") > w-2 {
			t = t[:len(t)-1]
		}
		t += "..."
	}
	d.CellFormat(w, h, t, border, 0, align, fill, 0, "")
}

func (d doc) line(h float64, text, align string) {
	d.CellFormat(0, h, d.tr(text), "", 1, align, false, 0, "")
}

func (d doc) cutLine() {
	d.SetDashPattern([]float64{2, 1.5}, 0)
	y := d.GetY() + 2
	left, _, _, _ := d.GetMargins()
	d.Line(left, y, left+d.width, y)
	d.SetDashPattern(nil, 0)
	d.SetY(y + 3)
}

func (d doc) output() ([]byte, error) {
	var buf bytes.Buffer
	if err := d.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (d doc) qr(url string, x, y, size float64) {
	key := barcode.RegisterQR(d.Fpdf, url, qr.M, qr.Auto)
	barcode.Barcode(d.Fpdf, key, x, y, size, size, false)
}

func dateText(value string) string {
	months := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	if !ValidDate(value) {
		return "-"
	}
	var y, m, day int
	_, _ = fmt.Sscanf(value, "%d-%d-%d", &y, &m, &day)
	return fmt.Sprintf("%d %s %d", day, months[m-1], y)
}

type docData struct {
	company  models.CompanySetting
	branch   models.Branch
	order    models.Order
	customer models.Customer
	items    []models.Item
}

func loadDocData(ctx context.Context, orderID int64) (data docData, err error) {
	if data.order, err = FindOrder(ctx, orderID); err != nil {
		return
	}
	if data.company, err = db.SelectOne[models.CompanySetting](ctx, "SELECT * FROM company_settings ORDER BY id LIMIT 1"); err != nil {
		return
	}
	if data.branch, err = db.Table("branches").Find[models.Branch](ctx, data.order.BranchID); err != nil {
		return
	}
	if data.customer, err = db.Table("customers").Find[models.Customer](ctx, data.order.CustomerID); err != nil {
		return
	}
	data.items, err = Items(ctx, orderID)
	return
}

func (d doc) letterhead(data docData, title, number string) {
	d.font("B", 15)
	d.cell(d.width*0.6, 7, data.company.BusinessName, "", "L", false)
	d.font("B", 13)
	d.cell(d.width*0.4, 7, title, "", "R", false)
	d.Ln(7)
	d.font("", 8.5)
	address := strings.Trim(data.branch.Address+", "+data.branch.City, ", ")
	d.cell(d.width*0.6, 5, address, "", "L", false)
	d.cell(d.width*0.4, 5, number, "", "R", false)
	d.Ln(5)
	d.line(5, "WhatsApp "+data.company.Whatsapp, "L")
	d.cutLine()
}

func sizeColumns(item models.Item) []string {
	columns := slices.Clone(StandardSizes)
	for _, s := range item.Sizes {
		if !slices.Contains(columns, s.Size) {
			columns = append(columns, s.Size)
		}
	}
	return columns
}

func sizeQty(item models.Item, size, sleeve string) int64 {
	for _, s := range item.Sizes {
		if s.Size == size && s.Sleeve == sleeve {
			return s.Qty
		}
	}
	return 0
}

func optionText(item models.Item) string {
	names := []string{}
	for _, o := range item.Options {
		names = append(names, o.Name)
	}
	return strings.Join(names, ", ")
}

// WorkOrderPDF is the sheet that goes to the cutting table. It carries no prices.
func WorkOrderPDF(ctx context.Context, orderID int64, trackURL string) ([]byte, error) {
	data, err := loadDocData(ctx, orderID)
	if err != nil {
		return nil, err
	}
	d := newDoc("A4", "P", 12)
	d.letterhead(data, "SURAT PERINTAH KERJA", data.order.Number)
	top := d.GetY()
	rows := [][2]string{
		{"Pemesan", strings.Trim(data.customer.Name+", "+data.customer.Organization, ", ")},
		{"Tanggal pesan", dateText(data.order.OrderDate)},
		{"Harus selesai", dateText(data.order.Deadline)},
		{"Jumlah", fmt.Sprintf("%d potong", data.order.Qty)},
	}
	for _, row := range rows {
		d.font("", 9)
		d.cell(32, 6, row[0], "", "L", false)
		d.font("B", 10)
		d.cell(110, 6, row[1], "", "L", false)
		d.Ln(6)
	}
	d.qr(trackURL, 12+d.width-24, top, 24)
	if data.order.Notes != "" {
		d.font("", 9)
		d.MultiCell(d.width-28, 4.5, d.tr("Catatan: "+data.order.Notes), "", "L", false)
	}
	d.SetY(max(d.GetY(), top+26))

	for _, item := range data.items {
		d.cutLine()
		d.font("B", 11)
		d.line(6, fmt.Sprintf("%s, %d potong", item.Name, item.Qty), "L")
		d.font("", 9)
		if text := optionText(item); text != "" {
			d.line(5, "Sablon/bordir: "+text, "L")
		}
		if item.Note != "" {
			d.MultiCell(0, 4.5, d.tr("Catatan: "+item.Note), "", "L", false)
		}
		if item.Mode == "badan" {
			widths := []float64{46, 17, 17, 17, 17, 17, d.width - 131}
			d.font("B", 8.5)
			for i, h := range []string{"Nama", "Dada", "Pinggang", "Bahu", "Panjang", "Lengan", "Catatan"} {
				d.cell(widths[i], 6, h, "1", "C", true)
			}
			d.Ln(6)
			d.font("", 9)
			for _, m := range item.Measurements {
				values := []string{m.Name, cm(m.Chest), cm(m.Waist), cm(m.Shoulder), cm(m.Length), cm(m.Arm), m.Note}
				for i, v := range values {
					d.cell(widths[i], 6, v, "1", "L", false)
				}
				d.Ln(6)
			}
		} else {
			columns := sizeColumns(item)
			w := (d.width - 34) / float64(len(columns)+1)
			d.font("B", 9)
			d.cell(34, 7, "Lengan", "1", "L", true)
			for _, c := range columns {
				d.cell(w, 7, c, "1", "C", true)
			}
			d.cell(w, 7, "Total", "1", "C", true)
			d.Ln(7)
			for _, sleeve := range []string{"pendek", "panjang"} {
				var total int64
				for _, c := range columns {
					total += sizeQty(item, c, sleeve)
				}
				if total == 0 {
					continue
				}
				d.font("", 9)
				d.cell(34, 8, strings.ToUpper(sleeve[:1])+sleeve[1:], "1", "L", false)
				d.font("B", 12)
				for _, c := range columns {
					text := ""
					if q := sizeQty(item, c, sleeve); q > 0 {
						text = fmt.Sprint(q)
					}
					d.cell(w, 8, text, "1", "C", false)
				}
				d.cell(w, 8, fmt.Sprint(total), "1", "C", false)
				d.Ln(8)
			}
		}
		if len(item.Steps) > 0 {
			d.Ln(2)
			w := d.width / float64(len(item.Steps))
			d.font("B", 8.5)
			for _, s := range item.Steps {
				d.cell(w, 6, s.Name, "1", "C", true)
			}
			d.Ln(6)
			for range item.Steps {
				d.cell(w, 10, "", "1", "C", false)
			}
			d.Ln(10)
		}
		if len(item.Names) > 0 {
			d.Ln(2)
			col := d.width / 2
			d.font("B", 8.5)
			for range 2 {
				d.cell(10, 6, "No", "1", "C", true)
				d.cell(col-50, 6, "Nama", "1", "L", true)
				d.cell(16, 6, "Nomor", "1", "C", true)
				d.cell(24, 6, "Ukuran", "1", "C", true)
			}
			d.Ln(6)
			d.font("", 9)
			for i, n := range item.Names {
				size := n.Size
				if n.Sleeve == "panjang" {
					size += " panjang"
				}
				d.cell(10, 5.5, fmt.Sprint(i+1), "1", "C", false)
				d.cell(col-50, 5.5, n.Name, "1", "L", false)
				d.cell(16, 5.5, n.Number, "1", "C", false)
				d.cell(24, 5.5, size, "1", "C", false)
				if i%2 == 1 || i == len(item.Names)-1 {
					d.Ln(5.5)
				}
			}
		}
	}

	files, err := Designs(ctx, orderID)
	if err != nil {
		return nil, err
	}
	d.Ln(2)
	d.cutLine()
	d.font("B", 11)
	if len(files) == 0 {
		d.line(6, "Desain: belum ada gambar", "L")
		return d.output()
	}
	state := map[string]string{"disetujui": "disetujui pelanggan", "menunggu": "BELUM disetujui", "revisi": "DIMINTA REVISI"}[files[0].Status]
	path := filepath.Join(DesignDir, filepath.Base(files[0].Filename))
	if _, err := os.Stat(path); err != nil {
		d.line(6, "Desain: file gambar tidak ditemukan", "L")
		return d.output()
	}
	info := d.RegisterImageOptions(path, fpdf.ImageOptions{ImageType: "JPG"})
	if info == nil {
		return nil, d.Error()
	}
	w, h := info.Extent()
	scale := min(d.width/w, 110/h)
	if _, page := d.GetPageSize(); d.GetY()+h*scale+10 > page-12 {
		d.AddPage()
	}
	d.line(6, fmt.Sprintf("Desain versi %d, %s", files[0].Version, state), "L")
	d.ImageOptions(path, 12+(d.width-w*scale)/2, d.GetY()+1, w*scale, h*scale, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
	return d.output()
}

func cm(v int64) string {
	if v == 0 {
		return "-"
	}
	return fmt.Sprint(v)
}

func InvoicePDF(ctx context.Context, orderID int64, trackURL string) ([]byte, error) {
	data, err := loadDocData(ctx, orderID)
	if err != nil {
		return nil, err
	}
	paid, err := Paid(ctx, orderID)
	if err != nil {
		return nil, err
	}
	d := newDoc("A5", "P", 10)
	title := "NOTA"
	if data.order.Status == models.StatusQuote {
		title = "PENAWARAN"
	}
	d.letterhead(data, title, data.order.Number)
	d.font("", 9)
	d.line(5, "Kepada: "+strings.Trim(data.customer.Name+", "+data.customer.Organization, ", "), "L")
	d.line(5, "Tanggal "+dateText(data.order.OrderDate)+", selesai "+dateText(data.order.Deadline), "L")
	if data.order.Status == models.StatusCancelled {
		d.font("B", 9)
		d.line(5, "Status: Dibatalkan", "L")
	}
	d.Ln(2)
	widths := []float64{d.width - 74, 16, 28, 30}
	d.font("B", 9)
	for i, h := range []string{"Barang", "Jumlah", "Harga", "Total"} {
		d.cell(widths[i], 7, h, "B", map[bool]string{true: "L", false: "R"}[i == 0], true)
	}
	d.Ln(7)
	for _, item := range data.items {
		prices := []int64{}
		for _, s := range item.Sizes {
			if !slices.Contains(prices, s.UnitPrice) {
				prices = append(prices, s.UnitPrice)
			}
		}
		slices.Sort(prices)
		for _, price := range prices {
			var qty int64
			sizes := []string{}
			for _, s := range item.Sizes {
				if s.UnitPrice != price {
					continue
				}
				qty += s.Qty
				label := s.Size
				if item.Mode == "badan" {
					label = "ukur badan"
				}
				if s.Sleeve == "panjang" {
					label += " panjang"
				}
				if !slices.Contains(sizes, label) {
					sizes = append(sizes, label)
				}
			}
			d.font("", 9)
			d.cell(widths[0], 5.5, item.Name, "", "L", false)
			d.cell(widths[1], 5.5, fmt.Sprint(qty), "", "R", false)
			d.cell(widths[2], 5.5, Rupiah(price), "", "R", false)
			d.cell(widths[3], 5.5, Rupiah(price*qty), "", "R", false)
			d.Ln(5.5)
			d.font("", 7.5)
			d.line(4, strings.Join(sizes, ", "), "L")
		}
		if text := optionText(item); text != "" {
			d.font("", 7.5)
			d.line(4, "Termasuk "+text, "L")
		}
	}
	d.cutLine()
	rows := [][2]string{{"Jumlah harga", Rupiah(data.order.Subtotal)}}
	if data.order.Discount > 0 {
		rows = append(rows, [2]string{"Potongan", "-" + Rupiah(data.order.Discount)})
	}
	remaining := data.order.Total - paid
	if data.order.Status == models.StatusCancelled {
		remaining = 0
	}
	rows = append(rows, [2]string{"Total", Rupiah(data.order.Total)}, [2]string{"Sudah dibayar", Rupiah(paid)}, [2]string{"Sisa tagihan", Rupiah(remaining)})
	for _, row := range rows {
		bold := ""
		if row[0] == "Total" || row[0] == "Sisa tagihan" {
			bold = "B"
		}
		d.font(bold, 10)
		d.cell(d.width-40, 6, row[0], "", "R", false)
		d.cell(40, 6, row[1], "", "R", false)
		d.Ln(6)
	}
	d.Ln(3)
	if _, page := d.GetPageSize(); d.GetY()+32 > page-10 {
		d.AddPage()
	}
	y := d.GetY()
	d.qr(trackURL, 10, y, 24)
	d.SetXY(38, y+2)
	d.font("", 8.5)
	text := "Pindai untuk melihat progres pesanan dan sisa tagihan."
	if data.company.BankAccountNumber != "" && remaining > 0 {
		text += fmt.Sprintf("\nTransfer ke %s %s a.n. %s.", data.company.BankName, data.company.BankAccountNumber, data.company.BankAccountHolder)
	}
	text += "\n" + data.company.ReceiptFooter
	translate := d.UnicodeTranslatorFromDescriptor("")
	d.MultiCell(d.width-28, 4.5, translate(text), "", "L", false)
	return d.output()
}

func WageSlipPDF(ctx context.Context, payrollID int64) ([]byte, error) {
	p, err := db.SelectOne[models.Payroll](ctx, "SELECT p.*, w.name AS worker_name FROM payrolls p JOIN workers w ON w.id = p.worker_id WHERE p.id = ?", payrollID)
	if err != nil {
		return nil, err
	}
	company, err := db.SelectOne[models.CompanySetting](ctx, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return nil, err
	}
	type row struct {
		Order  string `db:"number"`
		Step   string `db:"name"`
		Qty    int64  `db:"qty"`
		Wage   int64  `db:"wage"`
		Amount int64  `db:"amount"`
	}
	rows, err := db.Select[row](ctx, `
		SELECT o.number, s.name, SUM(w.qty) AS qty, w.wage, SUM(w.amount) AS amount
		FROM work_logs w JOIN orders o ON o.id = w.order_id JOIN order_item_steps s ON s.id = w.step_id
		WHERE w.payroll_id = ? GROUP BY o.number, s.name, w.wage ORDER BY o.number, s.name`, payrollID)
	if err != nil {
		return nil, err
	}
	var advance int64
	if p.AdvanceAfter != nil {
		advance = *p.AdvanceAfter
	} else {
		advance, err = sum(ctx, `SELECT COALESCE((SELECT SUM(amount) FROM worker_advances WHERE worker_id = ? AND advance_date <= ?), 0)
			- COALESCE((SELECT SUM(deduction) FROM payrolls WHERE worker_id = ? AND (pay_date < ? OR (pay_date = ? AND id <= ?))), 0) AS total`,
			p.WorkerID, p.Date, p.WorkerID, p.Date, p.Date, p.ID)
		if err != nil {
			return nil, err
		}
	}
	d := newDoc("A6", "P", 7)
	d.font("B", 12)
	d.line(6, company.BusinessName, "L")
	d.font("", 8)
	d.line(4, "Slip upah "+p.Number+", dibayar "+dateText(p.Date), "L")
	d.font("B", 11)
	d.line(6, p.WorkerName, "L")
	d.font("", 8)
	d.line(4, "Pekerjaan "+dateText(p.From)+" sampai "+dateText(p.To), "L")
	d.cutLine()
	widths := []float64{d.width - 45, 9, 15, 21}
	d.font("B", 8)
	for i, h := range []string{"Pesanan, tahap", "Jml", "Upah", "Total"} {
		d.cell(widths[i], 5, h, "B", map[bool]string{true: "L", false: "R"}[i == 0], false)
	}
	d.Ln(5)
	d.font("", 8)
	for _, r := range rows {
		d.cell(widths[0], 4.5, strings.TrimPrefix(r.Order, "PSN-")+" "+r.Step, "", "L", false)
		d.cell(widths[1], 4.5, fmt.Sprint(r.Qty), "", "R", false)
		d.cell(widths[2], 4.5, strings.TrimPrefix(Rupiah(r.Wage), "Rp "), "", "R", false)
		d.cell(widths[3], 4.5, strings.TrimPrefix(Rupiah(r.Amount), "Rp "), "", "R", false)
		d.Ln(4.5)
	}
	d.cutLine()
	for _, total := range [][2]string{{"Upah", Rupiah(p.Gross)}, {"Potong kasbon", "-" + Rupiah(p.Deduction)}, {"Diterima", Rupiah(p.Net)}, {"Sisa kasbon", Rupiah(advance)}} {
		d.font(map[bool]string{true: "B", false: ""}[total[0] == "Diterima"], 9)
		d.cell(d.width-32, 5, total[0], "", "L", false)
		d.cell(32, 5, total[1], "", "R", false)
		d.Ln(5)
	}
	d.Ln(6)
	d.font("", 8)
	d.cell(d.width/2, 4, "Penerima,", "", "C", false)
	d.cell(d.width/2, 4, "Pembayar,", "", "C", false)
	d.Ln(16)
	d.cell(d.width/2, 4, "( "+p.WorkerName+" )", "", "C", false)
	d.cell(d.width/2, 4, "( ................ )", "", "C", false)
	return d.output()
}
