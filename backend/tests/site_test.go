package tests

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"jahitin/models"
	"jahitin/routes"
	"jahitin/site"
)

// userWith finds a seeded account by role, because every app seeds its own addresses.
func userWith(t *testing.T, client *laraveltest.Client, role string) string {
	t.Helper()
	user, err := db.Table("users").Where("role", "=", role).First[models.User](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return user.Email
}

func siteDoc(title string, types ...string) map[string]any {
	blocks := []map[string]any{}
	for i, kind := range types {
		blocks = append(blocks, map[string]any{"id": fmt.Sprintf("b-%d", i), "type": kind, "hidden": false, "props": map[string]any{"title": title}})
	}
	return map[string]any{"v": 1, "seo": map[string]any{"title": title, "description": "", "image": "/photos/a.webp"}, "blocks": blocks}
}

// siteBlocks satisfies whatever this app marks as required.
func siteBlocks() []string { return append([]string{"hero"}, routes.SiteRequired...) }

func TestSiteDraftStaysPrivateUntilPublished(t *testing.T) {
	client := testClient(t)
	client.GetJSON("/api/admin/site").AssertStatus(http.StatusUnauthorized)
	login(t, client, userWith(t, client, models.RoleOwner))

	client.PutJSON("/api/admin/site/draft", map[string]any{"doc": siteDoc("Judul Draf", siteBlocks()...), "revision": 0}).AssertOK()
	if body := client.GetJSON("/api/public/site").Body; !strings.Contains(body, `"doc":null`) {
		t.Fatalf("draft leaked: %s", body)
	}
	client.PutJSON("/api/admin/site/draft", map[string]any{"doc": siteDoc("Tab lama", siteBlocks()...), "revision": 0}).AssertStatus(http.StatusConflict)

	client.PostJSON("/api/admin/site/publish", map[string]any{"doc": siteDoc("Judul </script><b>Terbit", siteBlocks()...), "revision": 1}).AssertOK()
	if body := client.GetJSON("/api/public/site").Body; !strings.Contains(body, "Terbit") {
		t.Fatalf("not published: %s", body)
	}
	state := decode[struct {
		Revision int64
		Versions []struct{ ID int64 }
	}](t, client.GetJSON("/api/admin/site").Body)
	if state.Revision != 2 || len(state.Versions) != 1 {
		t.Fatalf("state: %+v", state)
	}
	client.GetJSON(fmt.Sprintf("/api/admin/site/versions/%d", state.Versions[0].ID)).AssertOK()
}

func TestSiteIsOwnerOnly(t *testing.T) {
	client := testClient(t)
	login(t, client, userWith(t, client, models.RoleStaff))
	client.GetJSON("/api/admin/site").AssertStatus(http.StatusForbidden)
	client.PostJSON("/api/admin/site/publish", map[string]any{"doc": siteDoc("x", siteBlocks()...), "revision": 0}).AssertStatus(http.StatusForbidden)
}

func TestSiteRejectsBrokenDocuments(t *testing.T) {
	client := testClient(t)
	login(t, client, userWith(t, client, models.RoleOwner))
	for name, doc := range map[string]any{
		"empty":     siteDoc("x"),
		"script":    siteDoc(" JavaScript:alert(1)", siteBlocks()...),
		"long text": siteDoc(strings.Repeat("a", 5001), siteBlocks()...),
		"too many":  siteDoc("x", strings.Split(strings.Repeat("hero ", 61), " ")[:61]...),
		"bad type":  siteDoc("x", "Hero<script>"),
		"no doc":    nil,
	} {
		res := client.PostJSON("/api/admin/site/publish", map[string]any{"doc": doc, "revision": 0})
		if res.Status != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status %d: %s", name, res.Status, res.Body)
		}
	}
	if len(routes.SiteRequired) > 0 {
		client.PostJSON("/api/admin/site/publish", map[string]any{"doc": siteDoc("x", "hero"), "revision": 0}).AssertStatus(http.StatusUnprocessableEntity)
		client.PutJSON("/api/admin/site/draft", map[string]any{"doc": siteDoc("x", "hero"), "revision": 0}).AssertOK()
	}
}

func TestSiteHeadCarriesSharePreview(t *testing.T) {
	client := testClient(t)
	login(t, client, userWith(t, client, models.RoleOwner))
	client.PostJSON("/api/admin/site/publish", map[string]any{"doc": siteDoc(`Kue </script> "Enak"`, siteBlocks()...), "revision": 0}).AssertOK()

	index := []byte("<html><head><title>x</title></head><body></body></html>")
	index = bytes.Replace(index, []byte("</head>"), []byte(`<meta property="og:title" content="Bawaan" /><meta property="og:image" content="/bawaan.webp" /></head>`), 1)
	page := string(site.Head(client.Context(), "/", "https://toko.test", index))
	if strings.Contains(page, "awaan") {
		t.Fatalf("tags from index.html must not stay next to the published ones: %s", page)
	}
	for _, want := range []string{"<title>Kue &lt;/script&gt; &#34;Enak&#34;</title>", `property="og:image" content="https://toko.test/photos/a.webp`, `id="site-data"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("missing %q in %s", want, page)
		}
	}
	if strings.Count(page, "</script>") != 1 {
		t.Fatalf("content escaped the data tag: %s", page)
	}
	if got := site.Head(client.Context(), "/admin/site", "https://toko.test", index); !bytes.Equal(got, index) {
		t.Fatalf("admin page changed: %s", got)
	}
}

func TestSiteImagesAreReencodedAndProtectedWhileUsed(t *testing.T) {
	client := testClient(t)
	login(t, client, userWith(t, client, models.RoleOwner))

	photo := image.NewRGBA(image.Rect(0, 0, 2400, 1200))
	for i := range photo.Pix {
		photo.Pix[i] = 255
	}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, photo, nil); err != nil {
		t.Fatal(err)
	}
	upload := func(name string, content []byte) *webtest.Response {
		return client.Upload("/api/admin/site/media", nil, webtest.File{Field: "file", Name: name, Content: content})
	}
	type item struct {
		ID            int64
		URL           string
		Width, Height int
	}
	res := upload("a.jpg", data.Bytes())
	res.AssertStatus(http.StatusCreated)
	big := decode[item](t, res.Body)
	if big.Width != 1800 || big.Height != 900 || !strings.HasSuffix(big.URL, ".jpg") {
		t.Fatalf("photo: %+v", big)
	}

	logo := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	logo.Set(1, 1, color.NRGBA{R: 255, A: 128})
	data.Reset()
	if err := png.Encode(&data, logo); err != nil {
		t.Fatal(err)
	}
	res = upload("b.png", data.Bytes())
	res.AssertStatus(http.StatusCreated)
	if got := decode[item](t, res.Body); !strings.HasSuffix(got.URL, ".png") {
		t.Fatalf("transparency lost: %+v", got)
	}
	upload("c.jpg", []byte("<svg onload=alert(1)>")).AssertStatus(http.StatusUnprocessableEntity)

	doc := siteDoc("x", siteBlocks()...)
	doc["seo"] = map[string]any{"image": big.URL}
	client.PutJSON("/api/admin/site/draft", map[string]any{"doc": doc, "revision": 0}).AssertOK()
	client.DeleteJSON(fmt.Sprintf("/api/admin/site/media/%d", big.ID), nil).AssertStatus(http.StatusUnprocessableEntity)
	client.Get(big.URL).AssertOK()
	client.Get("/api/public/site/media/..%2Fx.jpg").AssertStatus(http.StatusNotFound)
}
