package site

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxUpload = 10 << 20
	maxPixels = 50_000_000
	maxSide   = 1800
	maxMedia  = 300
	mediaPath = "/api/public/site/media/"
)

var mediaName = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png)$`)

type media struct {
	ID     int64  `db:"id" json:"id"`
	Name   string `db:"name" json:"-"`
	URL    string `db:"-" json:"url"`
	Width  int    `db:"width" json:"width"`
	Height int    `db:"height" json:"height"`
	Size   int    `db:"size" json:"size"`
}

func listMedia(r *web.Request) *web.Response {
	items, err := db.Select[media](r, "SELECT id, name, width, height, size FROM site_media ORDER BY id DESC")
	if err != nil {
		return web.Fail(err)
	}
	for i := range items {
		items[i].URL = mediaPath + items[i].Name
	}
	return web.JSON(map[string]any{"media": items})
}

type uploadForm struct {
	File *web.Upload `json:"file"`
}

func uploadMedia(r *web.Request) *web.Response {
	form, err := r.Bind[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Invalid("file", "Pilih gambar dulu.")
	}
	if form.File.Size > maxUpload {
		return web.Invalid("file", "Ukuran gambar paling besar 10 MB.")
	}
	count, err := db.Table("site_media").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count >= maxMedia {
		return web.Invalid("file", "Galeri sudah penuh. Hapus gambar yang tidak dipakai.")
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUpload+1))
	if err != nil {
		return web.Fail(err)
	}
	encoded, ext, size, ok := reencode(data)
	if !ok {
		return web.Invalid("file", "File harus gambar JPG, PNG, atau WebP.")
	}
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	item := media{Name: hex.EncodeToString(random) + ext, Width: size.X, Height: size.Y, Size: len(encoded)}
	item.URL = mediaPath + item.Name
	item.ID, err = db.Table("site_media").InsertGetID(r, db.Values{
		"name": item.Name, "width": item.Width, "height": item.Height, "size": item.Size, "data": encoded, "created_at": time.Now(),
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(item)
}

// reencode keeps only pixels, so nothing uploaded is ever served as it arrived.
// Transparent pictures such as logos stay PNG; everything else becomes JPEG.
func reencode(data []byte) ([]byte, string, image.Point, bool) {
	// The header is checked first so a tiny file cannot make the decoder allocate a huge picture.
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > maxPixels {
		return nil, "", image.Point{}, false
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", image.Point{}, false
	}
	size := src.Bounds().Size()
	if long := max(size.X, size.Y); long > maxSide {
		size = image.Pt(max(size.X*maxSide/long, 1), max(size.Y*maxSide/long, 1))
	}
	dst := image.NewRGBA(image.Rectangle{Max: size})
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	dst, size = rotate(dst, orientation(data))

	var out bytes.Buffer
	if !dst.Opaque() {
		if err := png.Encode(&out, dst); err != nil {
			return nil, "", image.Point{}, false
		}
		return out.Bytes(), ".png", size, true
	}
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 84}); err != nil {
		return nil, "", image.Point{}, false
	}
	return out.Bytes(), ".jpg", size, true
}

// Reencode gives an app's own uploads the same treatment as page builder pictures. The extension is ".jpg" or ".png".
func Reencode(data []byte) (out []byte, ext string, ok bool) {
	out, ext, _, ok = reencode(data)
	return out, ext, ok
}

func serveMedia(r *web.Request) *web.Response {
	name := r.PathValue("name")
	if !mediaName.MatchString(name) {
		return web.Abort(http.StatusNotFound)
	}
	type row struct {
		Data []byte `db:"data"`
	}
	found, err := db.Select[row](r, "SELECT data FROM site_media WHERE name = ?", name)
	if err != nil {
		return web.Fail(err)
	}
	if len(found) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	contentType := "image/jpeg"
	if strings.HasSuffix(name, ".png") {
		contentType = "image/png"
	}
	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(found[0].Data)
		return err
	}).WithHeader("Content-Type", contentType).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}

func deleteMedia(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	found, err := db.Select[media](r, "SELECT id, name, width, height, size FROM site_media WHERE id = ?", id)
	if err != nil {
		return web.Fail(err)
	}
	if len(found) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	current, err := load(r)
	if err != nil {
		return web.Fail(err)
	}
	if strings.Contains(current.Draft+current.Published, found[0].Name) {
		return web.Invalid("file", "Gambar ini masih dipakai di halaman.")
	}
	type usedFlag struct {
		Used bool `db:"used"`
	}
	inHistory, err := db.SelectOne[usedFlag](r, "SELECT EXISTS (SELECT 1 FROM site_versions WHERE instr(doc, ?) > 0) AS used", found[0].Name)
	if err != nil {
		return web.Fail(err)
	}
	if inHistory.Used {
		return web.Invalid("file", "Gambar ini masih dipakai di riwayat versi halaman.")
	}
	if _, err := db.Table("site_media").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
