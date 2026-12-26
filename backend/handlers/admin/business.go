package admin

import (
	"context"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"jahitin/models"
	"jahitin/services"
)

func ListBranches(r *web.Request) *web.Response {
	branches, err := db.Select[models.Branch](r, "SELECT * FROM branches ORDER BY is_main DESC, name")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"branches": branches})
}

type BranchForm struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	City     string `json:"city"`
	Phone    string `json:"phone"`
	IsActive bool   `json:"is_active"`
}

func (f *BranchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(6)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Address, rule.Max(250)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Phone, rule.Max(30)),
	)
}

func (f *BranchForm) values() db.Values {
	return db.Values{
		"code": strings.ToUpper(strings.TrimSpace(f.Code)), "name": strings.TrimSpace(f.Name),
		"address": f.Address, "city": f.City, "phone": f.Phone, "is_active": f.IsActive, "updated_at": time.Now(),
	}
}

func CreateBranch(r *web.Request) *web.Response {
	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}
	values := form.values()
	values["created_at"] = time.Now()
	id, err := db.Table("branches").InsertGetID(r, values)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode cabang sudah dipakai.")
		}
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func UpdateBranch(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}
	branch, err := db.Table("branches").Find[models.Branch](r, id)
	if err != nil {
		return web.Fail(err)
	}
	if branch.IsMain && !form.IsActive {
		return web.Invalid("is_active", "Cabang utama tidak bisa dinonaktifkan.")
	}
	if _, err := db.Table("branches").Where("id", "=", id).Update(r, form.values()); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode cabang sudah dipakai.")
		}
		return web.Fail(err)
	}
	return web.NoContent()
}

type SettingsForm struct {
	BusinessName      string `json:"business_name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	Address           string `json:"address"`
	City              string `json:"city"`
	Phone             string `json:"phone"`
	Whatsapp          string `json:"whatsapp"`
	Email             string `json:"email"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	ReceiptFooter     string `json:"receipt_footer"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessName, rule.Required, rule.Max(120)),
		rule.Field(&f.Tagline, rule.Max(160)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Address, rule.Max(250)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Whatsapp, rule.Max(30)),
		rule.Field(&f.Email, rule.Max(150)),
		rule.Field(&f.BankName, rule.Max(60)),
		rule.Field(&f.BankAccountNumber, rule.Max(40)),
		rule.Field(&f.BankAccountHolder, rule.Max(120)),
		rule.Field(&f.ReceiptFooter, rule.Max(250)),
	)
}

func GetSettings(r *web.Request) *web.Response {
	company, err := db.SelectOne[models.CompanySetting](r, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"company": company})
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.TrimSpace(form.Email)
	if email != "" {
		addr, err := mail.ParseAddress(email)
		_, domain, hasAt := strings.Cut(email, "@")
		if err != nil || addr.Address != email || !hasAt || !strings.Contains(domain, ".") || strings.ContainsAny(email, " \t\r\n") {
			return web.Invalid("email", "Format email tidak valid.")
		}
	}
	if _, err := db.Table("company_settings").Update(r, db.Values{
		"business_name": strings.TrimSpace(form.BusinessName), "tagline": strings.TrimSpace(form.Tagline), "description": strings.TrimSpace(form.Description),
		"address": strings.TrimSpace(form.Address), "city": strings.TrimSpace(form.City), "phone": strings.TrimSpace(form.Phone), "whatsapp": strings.TrimSpace(form.Whatsapp), "email": email,
		"bank_name": strings.TrimSpace(form.BankName), "bank_account_number": strings.TrimSpace(form.BankAccountNumber), "bank_account_holder": strings.TrimSpace(form.BankAccountHolder),
		"receipt_footer": strings.TrimSpace(form.ReceiptFooter), "updated_at": time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Backup sends a consistent snapshot of the whole database, including password hashes, so keep it owner-only.
func Backup(r *web.Request) *web.Response {
	data, err := snapshot(r)
	if err != nil {
		return web.Fail(err)
	}
	return download("backup-"+services.Today()+".sqlite", "application/vnd.sqlite3", data)
}

func snapshot(ctx context.Context) ([]byte, error) {
	dir, err := os.MkdirTemp("", "umkm-backup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "backup.sqlite")
	if _, err := db.Exec(ctx, "VACUUM INTO ?", file); err != nil {
		return nil, err
	}
	return os.ReadFile(file)
}
