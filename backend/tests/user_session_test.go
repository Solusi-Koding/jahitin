package tests

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"

	"jahitin/models"
)

func TestOwnerResetAndDeactivationEndSessions(t *testing.T) {
	client := testClient(t)
	ctx := client.Context()
	owner, err := db.Table("users").Where("role", "=", models.RoleOwner).First[models.User](ctx)
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.Table("users").Where("role", "!=", models.RoleOwner).First[models.User](ctx)
	if err != nil {
		t.Fatal(err)
	}
	login(t, client, owner.Email)
	for name, change := range map[string]map[string]any{
		"password reset": {"is_active": true, "password": "kata-sandi-baru"},
		"deactivation":   {"is_active": false, "password": ""},
	} {
		if _, err := db.Exec(ctx, "INSERT INTO sessions (id, user_id, payload, last_activity) VALUES ('old', ?, 'x', ?)", other.ID, time.Now().Unix()); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "UPDATE users SET remember_token = 'old' WHERE id = ?", other.ID); err != nil {
			t.Fatal(err)
		}
		change["name"], change["email"], change["role"], change["branch_id"] = other.Name, other.Email, other.Role, other.BranchID
		client.PutJSON(fmt.Sprintf("/api/admin/users/%d", other.ID), change).AssertStatus(http.StatusNoContent)
		if n, err := db.Table("sessions").Where("id", "=", "old").Count(ctx); err != nil || n != 0 {
			t.Errorf("%s: %d old sessions left, err %v", name, n, err)
		}
		if n, err := db.Table("users").Where("id", "=", other.ID).WhereNotNull("remember_token").Count(ctx); err != nil || n != 0 {
			t.Errorf("%s: remember token still set, err %v", name, err)
		}
	}
}
