package admin

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"jahitin/models"
)

type userRow struct {
	ID         int64  `db:"id" json:"id"`
	Name       string `db:"name" json:"name"`
	Email      string `db:"email" json:"email"`
	Role       string `db:"role" json:"role"`
	BranchID   *int64 `db:"branch_id" json:"branch_id"`
	BranchName string `db:"branch_name" json:"branch_name"`
	IsActive   bool   `db:"is_active" json:"is_active"`
}

func ListUsers(r *web.Request) *web.Response {
	users, err := db.Select[userRow](r, `
		SELECT u.id, u.name, u.email, u.role, u.branch_id, u.is_active, COALESCE(b.name, 'Semua cabang') AS branch_name
		FROM users u LEFT JOIN branches b ON b.id = u.branch_id ORDER BY u.is_active DESC, u.name`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"users": users})
}

type UserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	BranchID *int64 `json:"branch_id"`
	IsActive bool   `json:"is_active"`
	Password string `json:"password"`
}

func (f *UserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleOwner, models.RoleBranchAdmin, models.RoleStaff)),
		rule.Field(&f.Password, rule.Max(72)),
	)
}

func (f *UserForm) values() db.Values {
	if f.Role == models.RoleOwner {
		f.BranchID = nil
	}
	return db.Values{
		"name": strings.TrimSpace(f.Name), "email": strings.ToLower(strings.TrimSpace(f.Email)),
		"role": f.Role, "branch_id": f.BranchID, "is_active": f.IsActive, "updated_at": time.Now(),
	}
}

func (f *UserForm) problem(r *web.Request) *web.Response {
	if f.Role != models.RoleOwner {
		if f.BranchID == nil || *f.BranchID <= 0 {
			return web.Invalid("branch_id", "Pilih cabang untuk karyawan ini.")
		}
		n, err := db.Table("branches").Where("id", "=", *f.BranchID).Where("is_active", "=", true).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if n == 0 {
			return web.Invalid("branch_id", "Cabang tidak ditemukan atau sudah nonaktif.")
		}
	}
	if f.Password != "" && len(f.Password) < 8 {
		return web.Invalid("password", "Kata sandi minimal 8 karakter.")
	}
	return nil
}

func CreateUser(r *web.Request) *web.Response {
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if res := form.problem(r); res != nil {
		return res
	}
	if form.Password == "" {
		return web.Invalid("password", "Kata sandi wajib diisi.")
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	values := form.values()
	values["password"], values["created_at"] = hashed, time.Now()
	id, err := db.Table("users").InsertGetID(r, values)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Email sudah terdaftar.")
		}
		return web.Fail(err)
	}
	return web.Created(map[string]any{"id": id})
}

func UpdateUser(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if res := form.problem(r); res != nil {
		return res
	}
	if current := models.CurrentUser(r); current.ID == int64(id) && (!form.IsActive || form.Role != models.RoleOwner) {
		return web.Invalid("role", "Anda tidak bisa menonaktifkan atau menurunkan akun sendiri.")
	}
	values := form.values()
	if form.Password != "" {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
		values["remember_token"] = nil
	}
	if !form.IsActive {
		values["remember_token"] = nil
	}
	if _, err := db.Table("users").Where("id", "=", id).Update(r, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "Email sudah dipakai pengguna lain.")
		}
		return web.Fail(err)
	}
	if (form.Password != "" || !form.IsActive) && models.CurrentUser(r).ID != id {
		if _, err := db.Exec(r, "DELETE FROM sessions WHERE user_id = ?", id); err != nil {
			return web.Fail(err)
		}
	}
	return web.NoContent()
}
