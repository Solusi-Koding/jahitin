package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"jahitin/models"
	"jahitin/services"
)

const DemoPassword = "umkm2026"

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "base", Run: base, WithoutEvents: true},
}

// database seeds the demo business; base stops short of sample transactions, for tests.
func database(ctx context.Context) error {
	return seed(ctx, true)
}

func base(ctx context.Context) error {
	return seed(ctx, false)
}

func seed(ctx context.Context, withDemo bool) error {
	if err := services.InstallChart(ctx, services.Chart()); err != nil {
		return err
	}
	existing, err := db.Table("branches").Count(ctx)
	if err != nil || existing > 0 {
		return err
	}

	now := time.Now()
	if err := db.Table("company_settings").Insert(ctx, db.Values{
		"business_name": "Jahitin Konveksi", "tagline": "Kaos, kemeja, dan jaket seragam, dipotong dan dijahit di Bandung",
		"address": "Jl. Surapati No. 118", "city": "Bandung", "whatsapp": "6281200000001", "phone": "6281200000001",
		"bank_name": "BCA", "bank_account_number": "0000123456", "bank_account_holder": "Jahitin Konveksi",
		"receipt_footer": "Terima kasih sudah menjahit di sini.", "created_at": now, "updated_at": now,
	}); err != nil {
		return err
	}
	branches := map[string]int64{}
	for _, b := range []struct {
		code, name, address, city, phone string
		main                             bool
	}{
		{"PST", "Bengkel Surapati", "Jl. Surapati No. 118", "Bandung", "6281200000001", true},
		{"CMH", "Bengkel Cimahi", "Jl. Gandawijaya No. 52", "Cimahi", "6281200000002", false},
	} {
		id, err := db.Table("branches").InsertGetID(ctx, db.Values{
			"code": b.code, "name": b.name, "address": b.address, "city": b.city, "phone": b.phone,
			"is_main": b.main, "is_active": true, "created_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		branches[b.code] = id
	}
	password, err := hash.Make(ctx, DemoPassword)
	if err != nil {
		return err
	}
	for _, u := range []struct{ name, email, role, branch string }{
		{"Ratna Wulandari", "owner@jahitin.test", models.RoleOwner, ""},
		{"Dedi Kurniawan", "admin@jahitin.test", models.RoleBranchAdmin, "PST"},
		{"Sari Puspita", "staf@jahitin.test", models.RoleStaff, "CMH"},
	} {
		var branch *int64
		if id, ok := branches[u.branch]; ok {
			branch = &id
		}
		if err := db.Table("users").Insert(ctx, db.Values{
			"name": u.name, "email": u.email, "role": u.role, "branch_id": branch, "is_active": true,
			"password": password, "created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	if !withDemo {
		return nil
	}
	return demo(ctx, branches)
}
