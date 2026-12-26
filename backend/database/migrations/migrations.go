package migrations

import (
	"go.laravel.com/db"

	"jahitin/site"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_business_tables", Run: createBusinessTables},
	{Name: "0001_01_01_000003_create_accounting_tables", Run: createAccountingTables},
	{Name: "0001_01_01_000004_create_jahitin_tables", Run: createJahitinTables},
	{Name: "0001_01_01_000005_backfill_and_payroll_snapshot", Run: backfillAndPayrollSnapshot},
	{Name: "2026_12_26_100000_create_site_tables", Run: site.Migrate},
}
