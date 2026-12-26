package tests

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
)

func TestBankAccountStaysOutOfThePublicProfile(t *testing.T) {
	client := testClient(t)
	if _, err := db.Exec(client.Context(), "UPDATE company_settings SET bank_account_number = '9988776655'"); err != nil {
		t.Fatal(err)
	}
	if body := client.GetJSON("/api/public/profile").AssertOK().Body; strings.Contains(body, "9988776655") {
		t.Fatalf("public profile shows the bank account: %s", body)
	}
	client.GetJSON("/api/admin/settings").AssertStatus(http.StatusUnauthorized)
	login(t, client, "owner@jahitin.test")
	if body := client.GetJSON("/api/admin/settings").AssertOK().Body; !strings.Contains(body, "9988776655") {
		t.Fatalf("settings lost the bank account: %s", body)
	}
}
