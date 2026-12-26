package auth

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"jahitin/models"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, strings.ToLower(strings.TrimSpace(form.Email)), form.Password, form.Remember); err != nil {
		return web.Invalid("email", "Email atau kata sandi tidak valid.")
	}
	user := models.CurrentUser(r)
	if !user.IsActive {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "Akun ini sudah dinonaktifkan. Hubungi pemilik usaha.")
	}
	return web.JSON(map[string]any{"user": user})
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Me(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"user": models.CurrentUser(r)})
}
