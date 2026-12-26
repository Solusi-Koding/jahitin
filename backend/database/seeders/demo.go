package seeders

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
	"jahitin/services"
)

func day(offset int) string { return services.AddDays(services.Today(), offset) }

func jsonText(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

type productSeed struct {
	name, category, fabric, description string
	base, long                          int64
	sleeve                              bool
	designDays                          int
	extras                              map[string]int64
	tiers                               []models.Tier
	options                             []models.Option
	steps                               []models.ProductStep
}

func step(name string, wage, days int64) models.ProductStep {
	return models.ProductStep{Name: name, Wage: wage, Days: days}
}

var screenPrint = []models.Option{
	{Name: "Sablon depan A4", Kind: "sablon", Price: 8000},
	{Name: "Sablon punggung A3", Kind: "sablon", Price: 14000},
	{Name: "Bordir logo dada", Kind: "bordir", Price: 10000},
	{Name: "Nama dan nomor punggung", Kind: "sablon", Price: 12000},
}

var embroidery = []models.Option{
	{Name: "Bordir logo dada", Kind: "bordir", Price: 12000},
	{Name: "Bordir nama", Kind: "bordir", Price: 7000},
	{Name: "Bordir punggung", Kind: "bordir", Price: 25000},
}

var products = []productSeed{
	{"Kaos combed 30s", "kaos", "Katun combed 30s, gramasi 140 sampai 150", "Adem untuk acara, komunitas, dan jersey santai.", 65000, 8000, true, 2,
		map[string]int64{"XXL": 7000, "XXXL": 12000},
		[]models.Tier{{MinQty: 12, Price: 52000}, {MinQty: 24, Price: 46000}, {MinQty: 50, Price: 41000}, {MinQty: 100, Price: 38000}}, screenPrint,
		[]models.ProductStep{step("Potong", 1200, 1), step("Sablon", 2500, 2), step("Jahit", 5000, 3), step("Finishing", 800, 1), step("Kemas", 500, 1)}},
	{"Kemeja PDH", "kemeja", "American drill", "Seragam kantor, sekolah, dan organisasi dengan saku ganda.", 165000, 10000, true, 3,
		map[string]int64{"XXL": 10000, "XXXL": 20000},
		[]models.Tier{{MinQty: 12, Price: 140000}, {MinQty: 24, Price: 128000}, {MinQty: 50, Price: 118000}}, embroidery,
		[]models.ProductStep{step("Potong", 3000, 2), step("Bordir", 3500, 2), step("Jahit", 16000, 5), step("Finishing", 2000, 1), step("Kemas", 700, 1)}},
	{"Jaket bomber", "jaket", "Taslan luar, furing dormeuil", "Jaket angkatan dan komunitas, ritsleting depan.", 235000, 0, false, 3,
		map[string]int64{"XXL": 15000, "XXXL": 30000},
		[]models.Tier{{MinQty: 12, Price: 205000}, {MinQty: 24, Price: 190000}, {MinQty: 50, Price: 178000}}, embroidery,
		[]models.ProductStep{step("Potong", 4000, 2), step("Bordir", 5000, 3), step("Jahit", 25000, 6), step("Finishing", 3000, 1), step("Kemas", 1000, 1)}},
	{"Celana kerja", "celana", "Twill 240 gsm", "Celana seragam lapangan, bisa diukur per orang.", 155000, 0, false, 2,
		map[string]int64{"XXL": 8000, "XXXL": 15000},
		[]models.Tier{{MinQty: 12, Price: 135000}, {MinQty: 24, Price: 125000}},
		[]models.Option{{Name: "Bordir logo saku", Kind: "bordir", Price: 8000}},
		[]models.ProductStep{step("Potong", 3000, 2), step("Jahit", 18000, 5), step("Finishing", 2000, 1), step("Kemas", 700, 1)}},
	{"Jahit custom", "custom", "Bahan sesuai permintaan", "Rompi, apron, tas kain, dan model lain. Harga dihitung setelah contoh dilihat.", 90000, 0, false, 3,
		map[string]int64{}, []models.Tier{}, []models.Option{},
		[]models.ProductStep{step("Potong", 3000, 2), step("Jahit", 12000, 4), step("Finishing", 1500, 1), step("Kemas", 500, 1)}},
}

// designImage draws a flat placeholder mockup so demo orders have something to approve.
func designImage(body color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	fill := func(r image.Rectangle, c color.RGBA) {
		draw.Draw(img, r, &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	fill(img.Bounds(), color.RGBA{255, 255, 255, 255})
	for _, x := range []int{60, 440} {
		fill(image.Rect(x+70, 90, x+230, 500), body)
		fill(image.Rect(x, 90, x+300, 200), body)
		fill(image.Rect(x+120, 90, x+180, 120), color.RGBA{255, 255, 255, 255})
	}
	mark := color.RGBA{255, 255, 255, 255}
	fill(image.Rect(245, 170, 280, 205), mark)
	fill(image.Rect(530, 190, 650, 210), mark)
	fill(image.Rect(560, 230, 620, 320), mark)
	var out bytes.Buffer
	_ = png.Encode(&out, img)
	return out.Bytes()
}

type seedOrder struct {
	branch, customer       string
	ordered, deadline      int
	product                int
	sizes                  []services.SizeQty
	options                []string
	names                  []models.JerseyName
	measures               []models.Measurement
	discount, dp           int64
	quote, design, approve bool
	// done holds finished pieces per step; dates spread between start and end.
	done           []int64
	start, end     int
	deliver        int64
	deliverOn      int
	settle         bool
	color          color.RGBA
	note, custNote string
}

func sizes(sleeve string, s, m, l, xl, xxl int64) []services.SizeQty {
	return []services.SizeQty{{Size: "S", Sleeve: sleeve, Qty: s}, {Size: "M", Sleeve: sleeve, Qty: m}, {Size: "L", Sleeve: sleeve, Qty: l}, {Size: "XL", Sleeve: sleeve, Qty: xl}, {Size: "XXL", Sleeve: sleeve, Qty: xxl}}
}

func demo(ctx context.Context, branches map[string]int64) error {
	productIDs := []int64{}
	for _, p := range products {
		id, err := db.Table("products").InsertGetID(ctx, db.Values{
			"name": p.name, "category": p.category, "base_price": p.base, "long_sleeve_extra": p.long, "has_sleeve": p.sleeve,
			"design_days": p.designDays, "fabric": p.fabric, "description": p.description, "size_extras": jsonText(p.extras),
			"tiers": jsonText(p.tiers), "options": jsonText(p.options), "is_public": true, "is_active": true,
		})
		if err != nil {
			return err
		}
		for i, s := range p.steps {
			if err := db.Table("product_steps").Insert(ctx, db.Values{"product_id": id, "position": i + 1, "name": s.Name, "wage": s.Wage, "days": s.Days}); err != nil {
				return err
			}
		}
		productIDs = append(productIDs, id)
	}

	owner, err := db.Table("users").Where("role", "=", models.RoleOwner).First[models.User](ctx)
	if err != nil {
		return err
	}
	userID := &owner.ID
	accountID := func(code string) (int64, error) {
		row, err := db.Table("accounts").Where("code", "=", code).First[models.Account](ctx)
		return row.ID, err
	}
	codes := map[string]int64{}
	for _, code := range []string{"1101", "1102", "3101", "6102", "6103"} {
		if codes[code], err = accountID(code); err != nil {
			return err
		}
	}
	cash, bank := codes["1101"], codes["1102"]

	for _, code := range []string{"PST", "CMH"} {
		for _, entry := range []struct {
			offset          int
			dir             string
			account, wallet int64
			amount          int64
			text            string
		}{
			{-31, "in", codes["3101"], cash, 15_000_000, "Modal awal kas bengkel"},
			{-31, "in", codes["3101"], bank, 25_000_000, "Modal awal rekening"},
			{-28, "out", codes["6102"], bank, 2_500_000, "Sewa bengkel"},
			{-9, "out", codes["6103"], cash, 685_000, "Listrik dan air"},
		} {
			if _, err := services.RecordCash(ctx, services.CashInput{BranchID: branches[code], Direction: entry.dir, Date: day(entry.offset), AccountID: entry.account, CashAccountID: entry.wallet, Amount: entry.amount, Description: entry.text, UserID: userID}); err != nil {
				return err
			}
		}
	}

	materials := map[string]int64{}
	for _, m := range []struct {
		name, unit string
		min        int64
	}{
		{"Katun combed 30s", "m", 6000}, {"American drill", "m", 4000}, {"Taslan", "m", 2000},
		{"Benang jahit", "cone", 12}, {"Tinta plastisol", "kg", 3}, {"Kancing kemeja", "pcs", 300},
	} {
		id, err := db.Table("materials").InsertGetID(ctx, db.Values{"name": m.name, "unit": m.unit, "min_qty": m.min})
		if err != nil {
			return err
		}
		materials[m.name] = id
	}
	for _, buy := range []struct {
		branch, material string
		offset           int
		qty, total       int64
		credit           bool
	}{
		{"PST", "Katun combed 30s", -30, 30000, 8_400_000, false},
		{"PST", "American drill", -29, 16000, 6_080_000, false},
		{"PST", "Taslan", -24, 5000, 1_900_000, true},
		{"PST", "Benang jahit", -29, 40, 480_000, false},
		{"PST", "Tinta plastisol", -29, 8, 1_040_000, false},
		{"PST", "Kancing kemeja", -29, 1200, 240_000, false},
		{"CMH", "Katun combed 30s", -27, 14000, 4_060_000, false},
		{"CMH", "American drill", -27, 8000, 3_120_000, true},
		{"CMH", "Benang jahit", -27, 10, 125_000, false},
	} {
		if _, err := services.BuyMaterial(ctx, services.MoveInput{BranchID: branches[buy.branch], MaterialID: materials[buy.material], Date: day(buy.offset), Qty: buy.qty, Total: buy.total, CashAccountID: bank, OnCredit: buy.credit, UserID: userID}); err != nil {
			return err
		}
	}
	if err := services.TransferMaterial(ctx, services.MoveInput{BranchID: branches["PST"], ToBranchID: branches["CMH"], MaterialID: materials["Tinta plastisol"], Date: day(-20), Qty: 2, UserID: userID}); err != nil {
		return err
	}

	customers := map[string]int64{}
	for i, c := range []struct{ branch, name, org, address string }{
		{"PST", "Agus Setiawan", "Karang Taruna RW 05 Sadang", "Sadang Serang, Bandung"},
		{"CMH", "Bu Lilis Suryani", "SMK Bina Karya", "Cimahi Tengah"},
		{"PST", "Fajar Nugraha", "Himpunan Teknik Mesin", "Dago, Bandung"},
		{"PST", "Rizky Ananda", "Futsal Garuda Muda", "Antapani, Bandung"},
		{"PST", "Yusuf Hamdani", "CV Sinar Logistik", "Soekarno Hatta, Bandung"},
		{"CMH", "Neng Fitri", "Komunitas Sepeda Cimahi", "Cibabat, Cimahi"},
		{"PST", "Pak Hendra Gunawan", "Koperasi Warga Sejahtera", "Cicadas, Bandung"},
		{"PST", "Dewi Lestari", "Kedai Kopi Sore", "Riau, Bandung"},
		{"CMH", "Ustaz Ahmad Fauzi", "DKM Al Ikhlas", "Leuwigajah, Cimahi"},
	} {
		id, err := db.Table("customers").InsertGetID(ctx, db.Values{
			"branch_id": branches[c.branch], "name": c.name, "organization": c.org, "address": c.address,
			"phone": fmt.Sprintf("62812000001%02d", i), "created_at": time.Now(),
		})
		if err != nil {
			return err
		}
		customers[c.org] = id
	}

	workers := map[string][]models.Worker{}
	for _, w := range []struct{ branch, name string }{
		{"PST", "Asep Saepudin"}, {"PST", "Imas Maryati"}, {"PST", "Ujang Permana"}, {"PST", "Teh Euis"},
		{"CMH", "Kang Deni"}, {"CMH", "Wati Herawati"}, {"CMH", "Iwan Ridwan"},
	} {
		id, err := db.Table("workers").InsertGetID(ctx, db.Values{"branch_id": branches[w.branch], "name": w.name, "phone": "", "is_active": true})
		if err != nil {
			return err
		}
		workers[w.branch] = append(workers[w.branch], models.Worker{ID: id, BranchID: branches[w.branch], Name: w.name, IsActive: true})
	}

	futsal := []models.JerseyName{}
	for i, name := range []string{"Rizky", "Dimas", "Bayu", "Aldi", "Gilang", "Reza", "Fikri", "Arif", "Yoga", "Ilham", "Raka", "Hadi", "Tio", "Wahyu", "Seno", "Panji"} {
		size := []string{"M", "M", "M", "M", "L", "L", "L", "L", "L", "L", "XL", "XL", "XL", "XL", "XXL", "XXL"}[i]
		futsal = append(futsal, models.JerseyName{Name: name, Number: fmt.Sprint(i + 1), Size: size, Sleeve: "pendek"})
	}

	orders := []seedOrder{
		{branch: "PST", customer: "Karang Taruna RW 05 Sadang", ordered: -30, deadline: -17, product: 0, sizes: sizes("pendek", 6, 14, 18, 8, 2), options: []string{"Sablon depan A4"}, dp: 1_200_000, design: true, approve: true, done: []int64{48, 48, 48, 48, 48}, start: -27, end: -19, deliver: 48, deliverOn: -18, settle: true, color: color.RGBA{22, 38, 74, 255}},
		{branch: "CMH", customer: "SMK Bina Karya", ordered: -28, deadline: -8, product: 1, sizes: sizes("panjang", 4, 12, 14, 6, 0), options: []string{"Bordir logo dada", "Bordir nama"}, dp: 2_500_000, discount: 150_000, design: true, approve: true, done: []int64{36, 36, 36, 36, 36}, start: -24, end: -11, deliver: 36, deliverOn: -10, color: color.RGBA{90, 110, 80, 255}},
		{branch: "PST", customer: "Himpunan Teknik Mesin", ordered: -24, deadline: -5, product: 2, sizes: sizes("pendek", 2, 7, 9, 5, 1), options: []string{"Bordir logo dada", "Bordir punggung"}, dp: 2_000_000, design: true, approve: true, done: []int64{24, 24, 24, 24, 24}, start: -20, end: -7, deliver: 24, deliverOn: -6, settle: true, color: color.RGBA{40, 40, 46, 255}},
		{branch: "PST", customer: "Futsal Garuda Muda", ordered: -9, deadline: 2, product: 0, sizes: sizes("pendek", 0, 4, 6, 4, 2), options: []string{"Sablon depan A4", "Nama dan nomor punggung"}, names: futsal, dp: 600_000, design: true, approve: true, done: []int64{16, 9, 0, 0, 0}, start: -5, end: 0, color: color.RGBA{163, 45, 38, 255}, note: "Kerah O, warna merah marun sesuai contoh."},
		{branch: "PST", customer: "CV Sinar Logistik", ordered: -12, deadline: 9, product: 1, sizes: sizes("pendek", 0, 10, 16, 10, 4), options: []string{"Bordir logo dada"}, dp: 2_800_000, design: true, approve: true, done: []int64{40, 40, 14, 0, 0}, start: -8, end: 0, color: color.RGBA{45, 72, 120, 255}},
		{branch: "CMH", customer: "Komunitas Sepeda Cimahi", ordered: -16, deadline: -1, product: 0, sizes: sizes("panjang", 6, 18, 22, 10, 4), options: []string{"Sablon punggung A3"}, dp: 1_500_000, design: true, approve: true, done: []int64{60, 60, 38, 20, 12}, start: -12, end: 0, color: color.RGBA{27, 105, 96, 255}, custNote: "Diambil sendiri di bengkel Cimahi."},
		{branch: "PST", customer: "Koperasi Warga Sejahtera", ordered: -14, deadline: 1, product: 0, sizes: sizes("pendek", 2, 8, 10, 4, 0), options: []string{"Bordir logo dada"}, dp: 500_000, design: true, approve: true, done: []int64{24, 24, 24, 24, 24}, start: -10, end: -2, deliver: 12, deliverOn: -1, color: color.RGBA{60, 90, 50, 255}},
		{branch: "PST", customer: "Kedai Kopi Sore", ordered: -3, deadline: 12, product: 0, sizes: sizes("pendek", 1, 4, 5, 2, 0), options: []string{"Sablon depan A4"}, dp: 300_000, design: true, color: color.RGBA{120, 78, 48, 255}},
		{branch: "CMH", customer: "DKM Al Ikhlas", ordered: -1, deadline: 15, product: 2, sizes: sizes("pendek", 0, 5, 6, 3, 1), options: []string{"Bordir punggung"}, dp: 1_500_000},
		{branch: "PST", customer: "CV Sinar Logistik", ordered: -1, deadline: 21, product: 3, quote: true, measures: []models.Measurement{
			{Name: "Yusuf", Chest: 100, Waist: 86, Length: 102, Note: "Pipa lurus"},
			{Name: "Anton", Chest: 108, Waist: 94, Length: 104},
			{Name: "Beni", Chest: 96, Waist: 80, Length: 98},
		}},
	}

	for _, so := range orders {
		branchID := branches[so.branch]
		item := services.ItemInput{ProductID: productIDs[so.product], Sizes: so.sizes, Options: so.options, Names: so.names}
		if so.measures != nil {
			item.Mode, item.Measurements = "badan", so.measures
		}
		id, err := services.CreateOrder(ctx, services.OrderInput{
			BranchID: branchID, CustomerID: customers[so.customer], Date: day(so.ordered), Deadline: day(so.deadline),
			Discount: so.discount, DPRequired: so.dp, AsQuote: so.quote, Notes: so.note, CustomerNote: so.custNote,
			Items: []services.ItemInput{item}, UserID: userID,
		})
		if err != nil {
			return fmt.Errorf("order %s: %w", so.customer, err)
		}
		order, err := services.FindOrder(ctx, id)
		if err != nil {
			return err
		}
		if so.dp > 0 && so.start != 0 || so.customer == "Kedai Kopi Sore" {
			if _, err := services.RecordPayment(ctx, services.PaymentInput{OrderID: id, Date: day(so.ordered), Amount: so.dp, CashAccountID: bank, UserID: userID}); err != nil {
				return err
			}
		}
		if so.design {
			fileID, err := services.AddDesign(ctx, id, bytes.NewReader(designImage(so.color)), "Depan dan belakang")
			if err != nil {
				return err
			}
			if so.approve {
				if err := services.DecideDesign(ctx, order, fileID, true, ""); err != nil {
					return err
				}
			}
		}
		if so.done == nil {
			continue
		}
		if err := services.MoveOrder(ctx, id, models.StatusProduction, "", owner); err != nil {
			return err
		}
		items, err := services.Items(ctx, id)
		if err != nil {
			return err
		}
		lines := items[0]
		crew := workers[so.branch]
		span := so.end - so.start
		for i, s := range lines.Steps {
			total := so.done[i]
			if total == 0 {
				continue
			}
			first := so.start + span*i/(len(lines.Steps)+1)
			parts := []int64{total - total/2, total / 2}
			for part, qty := range parts {
				if qty == 0 {
					continue
				}
				offset := min(first+part*2, so.end)
				reject := int64(0)
				if i == 2 && part == 0 && total > 30 {
					reject = 1
				}
				if _, err := services.RecordWork(ctx, services.WorkInput{StepID: s.ID, WorkerID: crew[(i+part)%len(crew)].ID, Date: day(offset), Qty: qty, RejectQty: reject, UserID: userID}); err != nil {
					return fmt.Errorf("work %s %s: %w", so.customer, s.Name, err)
				}
			}
		}
		fabric := []string{"Katun combed 30s", "American drill", "Taslan", "American drill", "Katun combed 30s"}[so.product]
		perPiece := []int64{130, 180, 160, 140, 100}[so.product]
		if _, err := services.UseMaterial(ctx, services.MoveInput{MaterialID: materials[fabric], Date: day(so.start), Qty: perPiece * order.Qty, OrderID: id, UserID: userID}); err != nil {
			return fmt.Errorf("material %s: %w", so.customer, err)
		}
		if so.deliver > 0 {
			if _, err := services.RecordDelivery(ctx, services.DeliveryInput{OrderID: id, Date: day(so.deliverOn), Lines: []services.DeliveryLine{{ItemID: lines.ID, Qty: so.deliver}}, UserID: userID}); err != nil {
				return fmt.Errorf("delivery %s: %w", so.customer, err)
			}
		}
		if so.settle {
			if _, err := services.RecordPayment(ctx, services.PaymentInput{OrderID: id, Date: day(so.deliverOn), Amount: order.Total - so.dp, CashAccountID: cash, UserID: userID}); err != nil {
				return err
			}
		}
	}

	for _, code := range []string{"PST", "CMH"} {
		for i, w := range workers[code] {
			if i == 0 {
				if _, err := services.RecordAdvance(ctx, services.AdvanceInput{Worker: w, Date: day(-16), Amount: 200_000, CashAccountID: cash, Note: "Keperluan sekolah anak", UserID: userID}); err != nil {
					return err
				}
			}
			for week, period := range [][3]int{{-31, -22, -21}, {-21, -15, -14}, {-14, -8, -7}} {
				var deduction int64
				if i == 0 && week == 2 {
					deduction = 50_000
				}
				_, err := services.PayWages(ctx, services.PayrollInput{Worker: w, From: day(period[0]), To: day(period[1]), Date: day(period[2]), Deduction: deduction, CashAccountID: cash, UserID: userID})
				if _, empty := err.(*services.UserError); err != nil && !empty {
					return err
				}
			}
		}
	}

	for _, q := range []services.QuoteRequestInput{
		{BranchID: branches["PST"], Name: "Maya Anggraini", Phone: "6281200000201", Organization: "Panitia Reuni SMA 3", ProductID: productIDs[0], Sizes: sizes("pendek", 4, 12, 18, 10, 6), Options: []string{"Sablon depan A4"}, Deadline: day(24), Note: "Warna navy, contoh logo dikirim lewat WhatsApp."},
		{BranchID: branches["CMH"], Name: "Bima Pratama", Phone: "6281200000202", Organization: "Bengkel Motor Bima", ProductID: productIDs[1], Sizes: sizes("pendek", 0, 3, 3, 2, 0), Options: []string{"Bordir logo dada"}},
	} {
		if _, err := services.RequestQuote(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
