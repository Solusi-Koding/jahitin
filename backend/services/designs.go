package services

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	_ "golang.org/x/image/webp"

	"jahitin/models"
)

const maxUpload = 5 << 20

var DesignDir = filepath.Join("storage", "uploads", "designs")

// sanitizeImage re-encodes the upload as JPEG, which drops anything that is not pixels.
func sanitizeImage(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxUpload+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxUpload {
		return nil, Problem("file", "Ukuran gambar paling besar 5 MB.")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 40_000_000 {
		return nil, Problem("file", "File harus gambar JPG, PNG, atau WebP.")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, Problem("file", "Gambar rusak, coba file lain.")
	}
	flat := image.NewRGBA(src.Bounds())
	draw.Draw(flat, flat.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, src.Bounds().Min, draw.Over)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, flat, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var designable = []string{models.StatusQuote, models.StatusWaitDP, models.StatusWaitDesign}

func AddDesign(ctx context.Context, orderID int64, file io.Reader, note string) (int64, error) {
	if len(note) > 300 {
		return 0, Problem("note", "Catatan terlalu panjang.")
	}
	data, err := sanitizeImage(file)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(DesignDir, 0o755); err != nil {
		return 0, err
	}
	name := NewToken() + ".jpg"
	path := filepath.Join(DesignDir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return 0, err
	}
	id, err := db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		order, err := FindOrder(ctx, orderID)
		if err != nil {
			return 0, err
		}
		if !slices.Contains(designable, order.Status) {
			return 0, Problem("file", "Desain tidak bisa diganti setelah produksi dimulai.")
		}
		version, err := sum(ctx, "SELECT COALESCE(MAX(version), 0) + 1 AS total FROM order_files WHERE order_id = ?", orderID)
		if err != nil {
			return 0, err
		}
		if _, err := db.Exec(ctx, "UPDATE order_files SET status = 'diganti' WHERE order_id = ? AND status != 'diganti'", orderID); err != nil {
			return 0, err
		}
		if _, err := db.Table("orders").Where("id", "=", orderID).Update(ctx, db.Values{"design_status": models.DesignWaiting}); err != nil {
			return 0, err
		}
		return db.Table("order_files").InsertGetID(ctx, db.Values{
			"order_id": orderID, "version": version, "filename": name, "note": strings.TrimSpace(note), "created_at": time.Now(),
		})
	})
	if err != nil {
		_ = os.Remove(path)
	}
	return id, err
}

// DecideDesign records the customer's answer on the newest version.
func DecideDesign(ctx context.Context, order models.Order, fileID int64, approve bool, comment string) error {
	comment = strings.TrimSpace(comment)
	if len(comment) > 500 {
		return Problem("comment", "Catatan terlalu panjang.")
	}
	if !approve && comment == "" {
		return Problem("comment", "Tulis bagian yang perlu diubah.")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		current, err := FindOrder(ctx, order.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(designable, current.Status) {
			return Problem("file_id", "Desain sudah tidak bisa diubah. Hubungi kami lewat WhatsApp.")
		}
		status, designStatus := "disetujui", models.DesignApproved
		if !approve {
			status, designStatus = "revisi", models.DesignRevise
		}
		result, err := db.Exec(ctx, "UPDATE order_files SET status = ?, comment = ?, decided_at = ? WHERE id = ? AND order_id = ? AND status = 'menunggu'",
			status, comment, time.Now(), fileID, order.ID)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return Problem("file_id", "Versi desain ini sudah dijawab atau sudah diganti.")
		}
		_, err = db.Table("orders").Where("id", "=", order.ID).Update(ctx, db.Values{"design_status": designStatus})
		return err
	})
}

func Designs(ctx context.Context, orderID int64) ([]models.OrderFile, error) {
	return db.Select[models.OrderFile](ctx, "SELECT * FROM order_files WHERE order_id = ? ORDER BY version DESC", orderID)
}
