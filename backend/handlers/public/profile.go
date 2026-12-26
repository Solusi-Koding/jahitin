package public

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/commands"
	"jahitin/models"
)

func Profile(r *web.Request) *web.Response {
	company, err := db.SelectOne[models.CompanySetting](r, "SELECT * FROM company_settings ORDER BY id LIMIT 1")
	if err != nil {
		return web.Fail(err)
	}
	// The bank account is only for customers who hold an order or bill link.
	company.BankName, company.BankAccountNumber, company.BankAccountHolder, company.ReceiptFooter = "", "", "", ""
	branches, err := db.Select[models.Branch](r, "SELECT * FROM branches WHERE is_active = 1 ORDER BY is_main DESC, name")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"company": company, "branches": branches, "demo": commands.IsDemoEnabled()})
}
