package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createJahitinTables(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			name TEXT NOT NULL, organization TEXT NOT NULL DEFAULT '', phone TEXT NOT NULL DEFAULT '',
			address TEXT NOT NULL DEFAULT '', notes TEXT NOT NULL DEFAULT '', created_at DATETIME NOT NULL)`,
		`CREATE TABLE products (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, category TEXT NOT NULL,
			base_price INTEGER NOT NULL, long_sleeve_extra INTEGER NOT NULL DEFAULT 0,
			has_sleeve BOOLEAN NOT NULL DEFAULT 1, design_days INTEGER NOT NULL DEFAULT 2,
			fabric TEXT NOT NULL DEFAULT '', description TEXT NOT NULL DEFAULT '',
			size_extras TEXT NOT NULL DEFAULT '{}', tiers TEXT NOT NULL DEFAULT '[]', options TEXT NOT NULL DEFAULT '[]',
			is_public BOOLEAN NOT NULL DEFAULT 1, is_active BOOLEAN NOT NULL DEFAULT 1)`,
		`CREATE TABLE product_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT, product_id INTEGER NOT NULL REFERENCES products(id),
			position INTEGER NOT NULL, name TEXT NOT NULL, wage INTEGER NOT NULL DEFAULT 0, days INTEGER NOT NULL DEFAULT 1)`,
		`CREATE TABLE orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			number TEXT NOT NULL UNIQUE, customer_id INTEGER NOT NULL REFERENCES customers(id),
			status TEXT NOT NULL, order_date TEXT NOT NULL, deadline TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '', customer_note TEXT NOT NULL DEFAULT '',
			qty INTEGER NOT NULL, subtotal INTEGER NOT NULL, discount INTEGER NOT NULL DEFAULT 0, total INTEGER NOT NULL,
			dp_required INTEGER NOT NULL DEFAULT 0, token TEXT NOT NULL UNIQUE, request_key TEXT UNIQUE,
			design_status TEXT NOT NULL DEFAULT 'belum', override_reason TEXT NOT NULL DEFAULT '', overridden_by INTEGER,
			cancel_reason TEXT NOT NULL DEFAULT '', created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE INDEX orders_branch_status ON orders (branch_id, status, deadline)`,
		`CREATE TABLE order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT, order_id INTEGER NOT NULL REFERENCES orders(id),
			product_id INTEGER NOT NULL REFERENCES products(id), name TEXT NOT NULL, mode TEXT NOT NULL DEFAULT 'ukuran',
			options TEXT NOT NULL DEFAULT '[]', price_override INTEGER NOT NULL DEFAULT 0,
			names TEXT NOT NULL DEFAULT '[]', measurements TEXT NOT NULL DEFAULT '[]', note TEXT NOT NULL DEFAULT '',
			qty INTEGER NOT NULL, subtotal INTEGER NOT NULL, delivered_qty INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE order_item_sizes (
			id INTEGER PRIMARY KEY AUTOINCREMENT, item_id INTEGER NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
			size TEXT NOT NULL, sleeve TEXT NOT NULL, qty INTEGER NOT NULL, unit_price INTEGER NOT NULL)`,
		`CREATE TABLE order_item_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT, item_id INTEGER NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
			position INTEGER NOT NULL, name TEXT NOT NULL, wage INTEGER NOT NULL)`,
		`CREATE TABLE order_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT, order_id INTEGER NOT NULL REFERENCES orders(id),
			version INTEGER NOT NULL, filename TEXT NOT NULL, note TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'menunggu', comment TEXT NOT NULL DEFAULT '',
			decided_at DATETIME, created_at DATETIME NOT NULL, UNIQUE (order_id, version))`,
		`CREATE TABLE quote_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			name TEXT NOT NULL, phone TEXT NOT NULL, organization TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '',
			deadline TEXT NOT NULL DEFAULT '', product_id INTEGER NOT NULL REFERENCES products(id),
			sizes TEXT NOT NULL, options TEXT NOT NULL DEFAULT '[]', qty INTEGER NOT NULL, estimate INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'baru', order_id INTEGER REFERENCES orders(id), request_key TEXT UNIQUE,
			created_at DATETIME NOT NULL)`,
		`CREATE TABLE workers (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			name TEXT NOT NULL, phone TEXT NOT NULL DEFAULT '', is_active BOOLEAN NOT NULL DEFAULT 1)`,
		`CREATE TABLE payrolls (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			number TEXT NOT NULL UNIQUE, worker_id INTEGER NOT NULL REFERENCES workers(id),
			period_from TEXT NOT NULL, period_to TEXT NOT NULL, pay_date TEXT NOT NULL,
			gross INTEGER NOT NULL, deduction INTEGER NOT NULL DEFAULT 0, net INTEGER NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id), created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE TABLE work_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			order_id INTEGER NOT NULL REFERENCES orders(id), step_id INTEGER NOT NULL REFERENCES order_item_steps(id),
			worker_id INTEGER NOT NULL REFERENCES workers(id), work_date TEXT NOT NULL,
			qty INTEGER NOT NULL, reject_qty INTEGER NOT NULL DEFAULT 0, rework BOOLEAN NOT NULL DEFAULT 0,
			wage INTEGER NOT NULL, amount INTEGER NOT NULL, note TEXT NOT NULL DEFAULT '',
			payroll_id INTEGER REFERENCES payrolls(id), voided_at DATETIME, request_key TEXT UNIQUE,
			created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE INDEX work_logs_step ON work_logs (step_id)`,
		`CREATE TABLE worker_advances (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			worker_id INTEGER NOT NULL REFERENCES workers(id), advance_date TEXT NOT NULL, amount INTEGER NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id), note TEXT NOT NULL DEFAULT '',
			request_key TEXT UNIQUE, created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE TABLE materials (
			id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, unit TEXT NOT NULL,
			min_qty INTEGER NOT NULL DEFAULT 0, is_active BOOLEAN NOT NULL DEFAULT 1)`,
		`CREATE TABLE material_stocks (
			branch_id INTEGER NOT NULL REFERENCES branches(id), material_id INTEGER NOT NULL REFERENCES materials(id),
			qty INTEGER NOT NULL DEFAULT 0, value INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (branch_id, material_id))`,
		`CREATE TABLE material_moves (
			id INTEGER PRIMARY KEY AUTOINCREMENT, branch_id INTEGER NOT NULL REFERENCES branches(id),
			material_id INTEGER NOT NULL REFERENCES materials(id), move_date TEXT NOT NULL, kind TEXT NOT NULL,
			qty INTEGER NOT NULL, value INTEGER NOT NULL, order_id INTEGER REFERENCES orders(id),
			note TEXT NOT NULL DEFAULT '', paid INTEGER NOT NULL DEFAULT 0, on_credit BOOLEAN NOT NULL DEFAULT 0,
			request_key TEXT UNIQUE, created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE INDEX material_moves_order ON material_moves (order_id)`,
		`CREATE TABLE supplier_payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT, move_id INTEGER NOT NULL REFERENCES material_moves(id),
			pay_date TEXT NOT NULL, amount INTEGER NOT NULL, cash_account_id INTEGER NOT NULL REFERENCES accounts(id),
			created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE TABLE payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT, order_id INTEGER NOT NULL REFERENCES orders(id),
			branch_id INTEGER NOT NULL REFERENCES branches(id), pay_date TEXT NOT NULL, amount INTEGER NOT NULL,
			to_deposit INTEGER NOT NULL, to_receivable INTEGER NOT NULL,
			cash_account_id INTEGER NOT NULL REFERENCES accounts(id), kind TEXT NOT NULL,
			voided_at DATETIME, request_key TEXT UNIQUE, created_by INTEGER, created_at DATETIME NOT NULL)`,
		`CREATE TABLE deliveries (
			id INTEGER PRIMARY KEY AUTOINCREMENT, order_id INTEGER NOT NULL REFERENCES orders(id),
			branch_id INTEGER NOT NULL REFERENCES branches(id), delivery_date TEXT NOT NULL, qty INTEGER NOT NULL,
			gross INTEGER NOT NULL, discount INTEGER NOT NULL, deposit_used INTEGER NOT NULL, cost INTEGER NOT NULL,
			note TEXT NOT NULL DEFAULT '', lines TEXT NOT NULL, request_key TEXT UNIQUE,
			created_by INTEGER, created_at DATETIME NOT NULL)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
