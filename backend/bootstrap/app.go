package bootstrap

import (
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"

	"jahitin/commands"
	"jahitin/database/migrations"
	"jahitin/database/schema"
	"jahitin/database/seeders"
	"jahitin/jobs"
	"jahitin/listeners"
	"jahitin/models"
	"jahitin/routes"
	"jahitin/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:    routes.API,
			Bare:   routes.Bare,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Without this, rate limits behind nginx or Traefik would count every visitor as one client.
			m.TrustedProxies = []string{"127.0.0.1/32", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
			// Cloudflare Tunnel passes X-Forwarded-Host along as the visitor sent it, so it must not decide our links.
			m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}

			if origin := os.Getenv("EMBED_ORIGIN"); origin != "" {
				m.Global.Prepend(embeddable{origin})
			}

			// Share session + cookie encryption with /api so the Svelte SPA authenticates with HttpOnly session cookies.
			for _, mw := range m.Web {
				switch mw.(type) {
				case middleware.EncryptCookies, *middleware.EncryptCookies,
					middleware.StartSession, *middleware.StartSession:
					m.API.Append(mw)
				}
			}
			m.API.Append(auth.Session[models.User]{})
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
