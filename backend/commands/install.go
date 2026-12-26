package commands

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"jahitin/models"
	"jahitin/services"
)

// Install prepares a real business: accounts, one main branch, and the owner from
// OWNER_EMAIL and OWNER_PASSWORD. It adds no sample data and refuses to run twice.
type Install struct{}

func (*Install) Name() string        { return "app:install" }
func (*Install) Description() string { return "Set up a new business without demo data" }

func (*Install) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("OWNER_EMAIL")))
	password := os.Getenv("OWNER_PASSWORD")
	business := strings.TrimSpace(os.Getenv("BUSINESS_NAME"))
	if email == "" || len(password) < 8 {
		return errors.New("set OWNER_EMAIL and an OWNER_PASSWORD of at least 8 characters")
	}
	if business == "" {
		business = "Usaha Saya"
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		users, err := db.Table("users").Count(ctx)
		if err != nil {
			return err
		}
		if users > 0 {
			return errors.New("this database already has users")
		}
		if err := services.InstallChart(ctx, services.Chart()); err != nil {
			return err
		}
		now := time.Now()
		if err := db.Table("company_settings").Insert(ctx, db.Values{"business_name": business, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		if err := db.Table("branches").Insert(ctx, db.Values{"code": "PST", "name": "Pusat", "is_main": true, "is_active": true, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}
		return db.Table("users").Insert(ctx, db.Values{"name": "Pemilik", "email": email, "role": models.RoleOwner, "is_active": true, "password": hashed, "created_at": now, "updated_at": now})
	})
	if err != nil {
		return err
	}
	c.Line("Ready. Log in as " + email + ".")
	return nil
}
