package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"jahitin/bootstrap"
	"jahitin/database/seeders"
	"jahitin/models"
	"jahitin/services"
	"jahitin/webdist"
)

func testEnv(url string) laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"DATABASE_URL":   url,
		"SESSION_DRIVER": "memory",
		"CACHE_STORE":    "memory",
	})
}

func testClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	t.Chdir(t.TempDir())
	return laraveltest.New(t, bootstrap.Options(), testEnv("sqlite::memory:"),
		laraveltest.RefreshDatabase, laraveltest.SeedOnce("base"))
}

// fileClient uses a real database file with no wrapping transaction, as production does.
func fileClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := laraveltest.New(t, bootstrap.Options(), testEnv("sqlite://"+filepath.Join(t.TempDir(), "test.sqlite")))
	client.Command("migrate --force").AssertSuccessful()
	client.Command("db:seed base --force").AssertSuccessful()
	return client
}

func login(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()
	client.PostJSON("/api/auth/login", map[string]any{"email": email, "password": seeders.DemoPassword}).AssertOK()
}

func account(t *testing.T, client *laraveltest.Client, code string) int64 {
	t.Helper()
	row, err := db.Table("accounts").Where("code", "=", code).First[models.Account](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return row.ID
}

func branch(t *testing.T, client *laraveltest.Client, code string) int64 {
	t.Helper()
	row, err := db.Table("branches").Where("code", "=", code).First[models.Branch](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return row.ID
}

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return out
}

type reports struct {
	ProfitLoss   services.ProfitLoss   `json:"profit_loss"`
	BalanceSheet services.BalanceSheet `json:"balance_sheet"`
	CashFlow     services.CashFlow     `json:"cash_flow"`
}

func getReports(t *testing.T, client *laraveltest.Client, branchID int64) reports {
	t.Helper()
	res := client.GetJSON(fmt.Sprintf("/api/admin/reports?branch_id=%d", branchID))
	res.AssertOK()
	out := decode[reports](t, res.Body)
	if s := out.BalanceSheet; s.TotalAssets != s.TotalLiabilities+s.TotalEquity {
		t.Fatalf("branch %d does not balance: %+v", branchID, s)
	}
	return out
}

func TestGuestsAreRejected(t *testing.T) {
	client := testClient(t)
	client.Get("/").AssertOK()
	client.GetJSON("/api/public/profile").AssertOK()
	for _, path := range []string{"cash", "reports", "backup", "users"} {
		client.GetJSON("/api/admin/" + path).AssertStatus(http.StatusUnauthorized)
	}
}

func TestCashTransferAndReportsStayBalanced(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@jahitin.test")
	main, second := branch(t, client, "PST"), branch(t, client, "CMH")
	cash, bank := account(t, client, "1101"), account(t, client, "1102")
	today := services.Today()

	client.PostJSON("/api/admin/cash", map[string]any{"branch_id": main, "direction": "in", "date": today, "account_id": account(t, client, "3101"), "cash_account_id": cash, "amount": 1000000}).AssertStatus(http.StatusCreated)
	client.PostJSON("/api/admin/cash", map[string]any{"branch_id": main, "direction": "out", "date": today, "account_id": account(t, client, "6103"), "cash_account_id": cash, "amount": 150000}).AssertStatus(http.StatusCreated)
	client.PostJSON("/api/admin/transfers", map[string]any{"from_branch_id": main, "to_branch_id": second, "from_account_id": cash, "to_account_id": bank, "date": today, "amount": 200000}).AssertStatus(http.StatusCreated)

	all := getReports(t, client, 0)
	if all.ProfitLoss.NetProfit != -150000 || all.CashFlow.Closing != 850000 || len(all.CashFlow.Rows) != 2 {
		t.Fatalf("combined: %+v", all)
	}
	if got := getReports(t, client, main).CashFlow.Closing; got != 650000 {
		t.Fatalf("main cash = %d", got)
	}
	if got := getReports(t, client, second).CashFlow.Closing; got != 200000 {
		t.Fatalf("second cash = %d", got)
	}
}

func TestVoidingCashRestoresBalances(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@jahitin.test")
	res := client.PostJSON("/api/admin/cash", map[string]any{"branch_id": branch(t, client, "PST"), "direction": "out", "date": services.Today(), "account_id": account(t, client, "6901"), "cash_account_id": account(t, client, "1101"), "amount": 50000})
	res.AssertStatus(http.StatusCreated)
	id := decode[struct{ ID int64 }](t, res.Body).ID
	path := fmt.Sprintf("/api/admin/cash/%d/void", id)
	client.PostJSON(path, nil).AssertStatus(http.StatusNoContent)
	client.PostJSON(path, nil).AssertStatus(http.StatusUnprocessableEntity)
	if got := getReports(t, client, 0); got.ProfitLoss.NetProfit != 0 || got.CashFlow.Closing != 0 {
		t.Fatalf("after void: %+v", got)
	}
}

func TestLedgerRejectsUnbalancedAndDuplicateEntries(t *testing.T) {
	client := testClient(t)
	ctx := client.Context()
	entry := services.Entry{BranchID: branch(t, client, "PST"), Date: services.Today(), SourceType: "order", SourceID: 1, Event: "paid",
		Lines: []services.Line{services.Debit(models.KeyCash, 1000), services.Credit(models.KeySales, 900)}}
	if _, err := services.Post(ctx, entry); err == nil {
		t.Fatal("unbalanced entry was accepted")
	}
	entry.Lines[1].Credit = 1000
	if _, err := services.Post(ctx, entry); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Post(ctx, entry); err == nil {
		t.Fatal("duplicate event was accepted")
	}
}

func TestStaffOnlySeeAndWriteTheirBranch(t *testing.T) {
	client := testClient(t)
	main, second := branch(t, client, "PST"), branch(t, client, "CMH")
	login(t, client, "staf@jahitin.test")
	body := map[string]any{"branch_id": main, "direction": "in", "date": services.Today(), "account_id": account(t, client, "4901"), "cash_account_id": account(t, client, "1101"), "amount": 5000}
	client.PostJSON("/api/admin/cash", body).AssertStatus(http.StatusCreated)
	stored, err := db.Table("cash_entries").First[models.CashEntry](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.BranchID != second {
		t.Fatalf("staff wrote to branch %d", stored.BranchID)
	}
	client.GetJSON("/api/admin/reports").AssertStatus(http.StatusForbidden)
	client.GetJSON("/api/admin/backup").AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/auth/logout", nil)

	login(t, client, "admin@jahitin.test")
	list := client.GetJSON(fmt.Sprintf("/api/admin/cash?branch_id=%d", second))
	list.AssertOK()
	if got := decode[struct{ Entries []models.CashEntry }](t, list.Body); len(got.Entries) != 0 {
		t.Fatalf("admin saw another branch: %+v", got.Entries)
	}
	client.PostJSON(fmt.Sprintf("/api/admin/cash/%d/void", stored.ID), nil).AssertStatus(http.StatusForbidden)
	client.GetJSON("/api/admin/users").AssertStatus(http.StatusForbidden)
}

func TestClosedMonthRejectsPosting(t *testing.T) {
	client := testClient(t)
	login(t, client, "owner@jahitin.test")
	now := time.Now().In(services.WIB)
	previous := time.Date(now.Year(), now.Month(), 0, 0, 0, 0, 0, services.WIB).Format("2006-01-02")
	client.PostJSON("/api/admin/closings", map[string]any{"month": services.Today()[:7]}).AssertStatus(http.StatusUnprocessableEntity)
	client.PostJSON("/api/admin/closings", map[string]any{"month": previous[:7]}).AssertStatus(http.StatusNoContent)
	body := map[string]any{"branch_id": branch(t, client, "PST"), "direction": "in", "date": previous, "account_id": account(t, client, "4901"), "cash_account_id": account(t, client, "1101"), "amount": 5000}
	client.PostJSON("/api/admin/cash", body).AssertStatus(http.StatusUnprocessableEntity)
	if count, _ := db.Table("cash_entries").Count(client.Context()); count != 0 {
		t.Fatalf("rejected posting left %d cash entries", count)
	}
	client.DeleteJSON("/api/admin/closings/"+previous[:7], nil).AssertStatus(http.StatusNoContent)
	client.PostJSON("/api/admin/cash", body).AssertStatus(http.StatusCreated)
}

func TestDeactivatedUserLosesAccess(t *testing.T) {
	client := testClient(t)
	login(t, client, "staf@jahitin.test")
	if _, err := db.Exec(client.Context(), "UPDATE users SET is_active = 0 WHERE email = 'staf@jahitin.test'"); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/admin/cash").AssertStatus(http.StatusUnauthorized)
	client.PostJSON("/api/auth/login", map[string]any{"email": "staf@jahitin.test", "password": seeders.DemoPassword}).AssertStatus(http.StatusUnprocessableEntity)
}

func TestBackupAndCSV(t *testing.T) {
	client := fileClient(t)
	login(t, client, "owner@jahitin.test")
	client.PostJSON("/api/admin/cash", map[string]any{"branch_id": branch(t, client, "PST"), "direction": "in", "date": services.Today(), "account_id": account(t, client, "4901"), "cash_account_id": account(t, client, "1101"), "amount": 5000, "description": "=1+1"}).AssertStatus(http.StatusCreated)
	backup := client.Get("/api/admin/backup")
	backup.AssertOK()
	if !strings.HasPrefix(backup.Body, "SQLite format 3") {
		t.Fatal("backup is not a SQLite file")
	}
	export := client.Get("/api/admin/journals/export")
	export.AssertOK()
	if !strings.Contains(export.Body, "'=1+1") {
		t.Fatalf("formula was not escaped: %s", export.Body)
	}
}

func TestConcurrentPostingKeepsNumbersUnique(t *testing.T) {
	client := fileClient(t)
	ctx, id := client.Context(), branch(t, client, "PST")
	const workers = 20
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := services.Post(ctx, services.Entry{BranchID: id, Date: services.Today(), SourceType: "load", SourceID: int64(i + 1), Event: "x",
				Lines: []services.Line{services.Debit(models.KeyCash, 10), services.Credit(models.KeySales, 10)}})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if count, _ := db.Table("journal_entries").Count(ctx); count != workers {
		t.Fatalf("entries = %d", count)
	}
}

func TestInstallCreatesOnlyTheOwner(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), testEnv("sqlite://"+filepath.Join(t.TempDir(), "test.sqlite")))
	client.Command("migrate --force").AssertSuccessful()
	client.Command("app:install").AssertFailed()
	t.Setenv("OWNER_EMAIL", "Budi@usaha.test")
	t.Setenv("OWNER_PASSWORD", "rahasia-sekali")
	client.Command("app:install").AssertSuccessful()
	client.Command("app:install").AssertFailed()
	if users, _ := db.Table("users").Count(client.Context()); users != 1 {
		t.Fatalf("users = %d", users)
	}
	client.PostJSON("/api/auth/login", map[string]any{"email": "budi@usaha.test", "password": "rahasia-sekali"}).AssertOK()
}

func TestForwardedHostIsIgnored(t *testing.T) {
	t.Setenv("APP_URL", "")
	// A fresh clone has no frontend build to serve.
	built := webdist.Dist
	webdist.Dist = fstest.MapFS{"index.html": {Data: []byte(`<html><head><meta property="og:image" content="/a.webp" /></head></html>`)}}
	t.Cleanup(func() { webdist.Dist = built })
	body := testClient(t).WithIP("127.0.0.1").WithHeader("X-Forwarded-Host", "forged.test").WithHeader("X-Forwarded-Proto", "https").Get("/").AssertOK().Body
	if strings.Contains(body, "forged.test") {
		t.Fatal("a visitor can choose the host in our links")
	}
	if !strings.Contains(body, `content="https://`) {
		t.Fatal("X-Forwarded-Proto from a trusted proxy was ignored")
	}
}

func TestLoginAttemptsAreLimited(t *testing.T) {
	client := testClient(t)
	attempt := map[string]any{"email": "nobody@example.test", "password": "wrong-password"}
	for range 5 {
		client.PostJSON("/api/auth/login", attempt).AssertStatus(http.StatusUnprocessableEntity)
	}
	limited := client.PostJSON("/api/auth/login", attempt).AssertStatus(http.StatusTooManyRequests)
	if !strings.Contains(limited.Body, "Terlalu banyak percobaan masuk") || limited.Header.Get("Retry-After") == "" {
		t.Fatalf("limited login answered %q, Retry-After %q", limited.Body, limited.Header.Get("Retry-After"))
	}
}

func TestLoginAttemptsAcrossAccountsAreLimited(t *testing.T) {
	client := testClient(t)
	for i := range 10 {
		client.PostJSON("/api/auth/login", map[string]any{"email": fmt.Sprintf("nobody%d@example.test", i), "password": "wrong-password"}).AssertStatus(http.StatusUnprocessableEntity)
	}
	client.PostJSON("/api/auth/login", map[string]any{"email": "nobody@example.test", "password": "wrong-password"}).AssertStatus(http.StatusTooManyRequests)
}
