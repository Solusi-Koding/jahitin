// Package site stores the landing page the owner builds in the editor.
//
// It is shared by every app made from UMKM Starter and overwritten by scripts/sync-site.sh,
// so change it in the starter, not in an app.
package site

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"jahitin/models"
)

const keepVersions = 30

type Options struct {
	// Required lists block types that must stay visible, such as the order form.
	Required []string
}

type page struct {
	Draft       string     `db:"draft"`
	Published   string     `db:"published"`
	Revision    int64      `db:"revision"`
	PublishedAt *time.Time `db:"published_at"`
}

type version struct {
	ID        int64     `db:"id" json:"id"`
	UserName  string    `db:"user_name" json:"user_name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// Routes adds the public and the owner-only endpoints. Pass a router that only owners can reach as owner.
func Routes(public, owner *routing.Router, options Options) {
	public.Get("/public/site", show)
	public.Get("/public/site/media/{name}", serveMedia)

	owner.Get("/site", edit)
	owner.Put("/site/draft", save(options, false))
	owner.Post("/site/publish", save(options, true))
	owner.Get("/site/versions/{id}", showVersion)
	owner.Get("/site/media", listMedia)
	owner.Post("/site/media", uploadMedia).Limits(web.Limits{Uploads: maxUpload + 1<<20})
	owner.Delete("/site/media/{id}", deleteMedia)
}

func load(ctx context.Context) (page, error) {
	return db.SelectOne[page](ctx, "SELECT draft, published, revision, published_at FROM site_pages WHERE id = 1")
}

// raw turns an empty column into JSON null, which tells the frontend to use the app's own template.
func raw(doc string) json.RawMessage {
	if doc == "" {
		return json.RawMessage("null")
	}
	return json.RawMessage(doc)
}

func show(r *web.Request) *web.Response {
	current, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"doc": raw(current.Published)})
}

func edit(r *web.Request) *web.Response {
	current, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	versions, err := db.Select[version](r, "SELECT id, user_name, created_at FROM site_versions ORDER BY id DESC")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"draft": raw(current.Draft), "published": raw(current.Published), "revision": current.Revision,
		"published_at": current.PublishedAt, "versions": versions,
	})
}

type saveForm struct {
	Doc      json.RawMessage `json:"doc"`
	Revision int64           `json:"revision"`
}

var errStale = errors.New("site: draft changed elsewhere")

func save(options Options, publish bool) web.Handler {
	return func(r *web.Request) *web.Response {
		// Bind would read the nested document as a list of bytes, so the body is decoded here.
		var form saveForm
		if err := json.NewDecoder(io.LimitReader(r.Body, 2*maxDocument)).Decode(&form); err != nil {
			return web.Invalid("doc", "Isi halaman tidak terbaca atau terlalu besar.")
		}
		// A draft may be unfinished, so the required blocks only matter when it goes live.
		var required []string
		if publish {
			required = options.Required
		}
		doc, message := check(form.Doc, required)
		if message != "" {
			return web.Invalid("doc", message)
		}
		now := time.Now()
		err := db.Transaction(r, func(ctx context.Context) error {
			query, args := "UPDATE site_pages SET draft = ?, revision = revision + 1, updated_at = ? WHERE id = 1 AND revision = ?", []any{doc, now, form.Revision}
			if publish {
				query, args = "UPDATE site_pages SET draft = ?, published = ?, published_at = ?, revision = revision + 1, updated_at = ? WHERE id = 1 AND revision = ?", []any{doc, doc, now, now, form.Revision}
			}
			result, err := db.Exec(ctx, query, args...)
			if err != nil {
				return err
			}
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				return errors.Join(err, errStale)
			}
			if !publish {
				return nil
			}
			if err := db.Table("site_versions").Insert(ctx, db.Values{"doc": doc, "user_name": models.CurrentUser(r).Name, "created_at": now}); err != nil {
				return err
			}
			_, err = db.Exec(ctx, "DELETE FROM site_versions WHERE id NOT IN (SELECT id FROM site_versions ORDER BY id DESC LIMIT ?)", keepVersions)
			return err
		})
		if errors.Is(err, errStale) {
			return web.JSON(map[string]any{"message": "Halaman ini baru saja diubah dari perangkat atau tab lain."}).WithStatus(http.StatusConflict)
		}
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"revision": form.Revision + 1})
	}
}

func showVersion(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	type row struct {
		Doc string `db:"doc"`
	}
	found, err := db.Select[row](r, "SELECT doc FROM site_versions WHERE id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if len(found) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"doc": raw(found[0].Doc)})
}
