package routes

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"jahitin/handlers/admin"
	authhandler "jahitin/handlers/auth"
	"jahitin/handlers/public"
	"jahitin/models"
	"jahitin/site"
)

// active also ends access for staff who were deactivated while still logged in.
func active() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil || !user.IsActive {
			return web.Abort(http.StatusUnauthorized)
		}
		return next(r)
	})
}

func requireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(http.StatusUnauthorized)
		}
		if !slices.Contains(roles, user.Role) {
			return admin.Forbidden()
		}
		return next(r)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/public/profile", public.Profile)
	route.Get("/public/catalog", public.Catalog)
	route.Post("/public/estimate", public.Estimate).Middleware(middleware.ThrottlePerMinute(120).WithBucket("estimate"))
	route.Post("/public/quotes", public.RequestQuote).Middleware(middleware.ThrottlePerMinute(5).WithBucket("quotes"))
	route.Get("/public/orders/{token}", public.Track).Middleware(middleware.ThrottlePerMinute(60).WithBucket("track"))
	route.Get("/public/orders/{token}/files/{file}", public.TrackDesign).Middleware(middleware.ThrottlePerMinute(60).WithBucket("track-files"))
	route.Post("/public/orders/{token}/design", public.Decide).Middleware(middleware.ThrottlePerMinute(10).WithBucket("decide"))

	route.Post("/auth/login", authhandler.Login).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
	route.Post("/auth/logout", authhandler.Logout)
	route.Middleware(auth.Authenticate{}, active()).Get("/auth/me", authhandler.Me)

	staff := route.Prefix("/admin").Middleware(auth.Authenticate{}, active())
	staff.Get("/branches", admin.ListBranches)
	staff.Get("/accounts", admin.ListAccounts)
	staff.Get("/settings", admin.GetSettings)
	staff.Get("/cash", admin.ListCash)
	staff.Post("/cash", admin.CreateCash)
	staff.Get("/dashboard", admin.Dashboard)
	staff.Get("/board", admin.Board)
	staff.Post("/price", admin.PriceQuote)
	staff.Get("/orders", admin.ListOrders)
	staff.Post("/orders", admin.CreateOrder)
	staff.Get("/orders/{id}", admin.GetOrder)
	staff.Put("/orders/{id}", admin.UpdateOrder)
	staff.Post("/orders/{id}/status", admin.SetOrderStatus)
	staff.Post("/orders/{id}/payments", admin.CreatePayment)
	staff.Post("/orders/{id}/deliveries", admin.CreateDelivery)
	staff.Post("/orders/{id}/files", admin.UploadDesign).Limits(web.Limits{Uploads: 6 << 20})
	staff.Get("/orders/{id}/files/{file}", admin.GetDesign)
	staff.Post("/orders/{id}/materials", admin.UseMaterial)
	staff.Get("/orders/{id}/spk.pdf", admin.WorkOrderPDF)
	staff.Get("/orders/{id}/invoice.pdf", admin.InvoicePDF)
	staff.Get("/requests", admin.ListQuoteRequests)
	staff.Post("/requests/{id}/convert", admin.ConvertQuoteRequest)
	staff.Post("/requests/{id}/reject", admin.RejectQuoteRequest)
	staff.Get("/customers", admin.ListCustomers)
	staff.Post("/customers", admin.CreateCustomer)
	staff.Put("/customers/{id}", admin.UpdateCustomer)
	staff.Get("/products", admin.ListProducts)
	staff.Get("/work/queue", admin.WorkQueue)
	staff.Get("/work-logs", admin.ListWorkLogs)
	staff.Post("/work-logs", admin.CreateWorkLog)
	staff.Get("/materials", admin.ListMaterials)

	manager := staff.Middleware(requireRole(models.RoleOwner, models.RoleBranchAdmin))
	manager.Post("/cash/{id}/void", admin.VoidCash)
	manager.Post("/orders/{id}/cancel", admin.CancelOrder)
	manager.Post("/payments/{id}/void", admin.VoidPayment)
	manager.Post("/work-logs/{id}/void", admin.VoidWorkLog)
	manager.Get("/workers", admin.ListWorkers)
	manager.Post("/workers", admin.CreateWorker)
	manager.Put("/workers/{id}", admin.UpdateWorker)
	manager.Get("/workers/{id}/unpaid", admin.WorkerUnpaid)
	manager.Post("/workers/{id}/advances", admin.CreateAdvance)
	manager.Post("/workers/{id}/payrolls", admin.CreatePayroll)
	manager.Get("/payrolls", admin.ListPayrolls)
	manager.Get("/payrolls/{id}/slip.pdf", admin.WageSlipPDF)
	manager.Post("/products", admin.CreateProduct)
	manager.Put("/products/{id}", admin.UpdateProduct)
	manager.Post("/materials", admin.CreateMaterial)
	manager.Put("/materials/{id}", admin.UpdateMaterial)
	manager.Post("/materials/purchase", admin.BuyMaterial)
	manager.Post("/materials/adjust", admin.AdjustMaterial)
	manager.Post("/materials/transfer", admin.TransferMaterial)
	manager.Post("/materials/purchase/{id}/pay", admin.PaySupplier)
	manager.Post("/transfers", admin.CreateTransfer)
	manager.Get("/reports", admin.Reports)
	manager.Get("/ledger", admin.Ledger)
	manager.Get("/journals", admin.ListJournals)
	manager.Get("/journals/export", admin.ExportLedger)
	manager.Get("/journals/{id}", admin.GetJournal)
	manager.Get("/closings", admin.ListClosings)

	owner := staff.Middleware(requireRole(models.RoleOwner))
	owner.Post("/journals", admin.CreateJournal)
	owner.Post("/journals/{id}/void", admin.VoidJournal)
	owner.Post("/closings", admin.CloseMonth)
	owner.Delete("/closings/{month}", admin.ReopenMonth)
	owner.Post("/accounts", admin.CreateAccount)
	owner.Put("/accounts/{id}", admin.UpdateAccount)
	owner.Post("/branches", admin.CreateBranch)
	owner.Put("/branches/{id}", admin.UpdateBranch)
	owner.Get("/users", admin.ListUsers)
	owner.Post("/users", admin.CreateUser)
	owner.Put("/users/{id}", admin.UpdateUser)
	owner.Put("/settings", admin.UpdateSettings)
	owner.Get("/backup", admin.Backup)
	site.Routes(route, owner, site.Options{Required: SiteRequired})
}
