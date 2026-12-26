package admin

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"jahitin/models"
	"jahitin/services"
)

// Fail turns a services.UserError into a 422 on its field and passes other errors through.
func Fail(err error) *web.Response {
	var problem *services.UserError
	if errors.As(err, &problem) {
		return web.Invalid(problem.Field, problem.Message)
	}
	return web.Fail(err)
}

func Forbidden() *web.Response {
	return web.JSON(map[string]any{"message": "Anda tidak punya akses ke data ini."}).WithStatus(http.StatusForbidden)
}

// ReadBranch returns the branch a list or report must be limited to. Only owners get 0, meaning all branches.
func ReadBranch(r *web.Request) int64 {
	user := models.CurrentUser(r)
	if user.IsOwner() {
		id, _ := strconv.ParseInt(r.URL.Query().Get("branch_id"), 10, 64)
		return max(id, 0)
	}
	if user.BranchID == nil {
		return -1
	}
	return *user.BranchID
}

// WriteBranch returns the branch new data belongs to. Staff always write to their own branch,
// whatever the request says.
func WriteBranch(r *web.Request, requested int64) (int64, error) {
	user := models.CurrentUser(r)
	if !user.IsOwner() {
		if user.BranchID == nil {
			return 0, services.Problem("branch_id", "Akun Anda belum terhubung ke cabang.")
		}
		requested = *user.BranchID
	}
	branches, err := db.Select[models.Branch](r, "SELECT * FROM branches WHERE is_active = 1 AND (? = 0 OR id = ?) ORDER BY id LIMIT 2", requested, requested)
	if err != nil {
		return 0, err
	}
	if len(branches) != 1 {
		return 0, services.Problem("branch_id", "Pilih cabang terlebih dahulu.")
	}
	return branches[0].ID, nil
}

// CanAccess must guard every endpoint that loads a record by ID.
func CanAccess(r *web.Request, branchID int64) bool {
	user := models.CurrentUser(r)
	return user.IsOwner() || (user.BranchID != nil && *user.BranchID == branchID)
}

func UserID(r *web.Request) *int64 {
	if user := models.CurrentUser(r); user != nil {
		return &user.ID
	}
	return nil
}
