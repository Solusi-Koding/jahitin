package services

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"go.laravel.com/db"

	"jahitin/models"
)

var StandardSizes = []string{"S", "M", "L", "XL", "XXL", "XXXL"}

const MaxPieces = 5000

type SizeQty struct {
	Size   string `json:"size"`
	Sleeve string `json:"sleeve"`
	Qty    int64  `json:"qty"`
}

type QuoteLine struct {
	SizeQty
	UnitPrice int64 `json:"unit_price"`
}

type Quote struct {
	Qty         int64           `json:"qty"`
	Total       int64           `json:"total"`
	UnitBase    int64           `json:"unit_base"`
	OptionPrice int64           `json:"option_price"`
	Average     int64           `json:"average"`
	TierMin     int64           `json:"tier_min"`
	NextMin     int64           `json:"next_min"`
	NextPrice   int64           `json:"next_price"`
	Need        int64           `json:"need"`
	Lines       []QuoteLine     `json:"lines"`
	Options     []models.Option `json:"options"`
}

// LoadProducts fills each product's decoded price rules and steps. id 0 loads all.
func LoadProducts(ctx context.Context, id int64) ([]models.Product, error) {
	products, err := db.Select[models.Product](ctx, "SELECT * FROM products WHERE (? = 0 OR id = ?) ORDER BY id", id, id)
	if err != nil {
		return nil, err
	}
	steps, err := db.Select[models.ProductStep](ctx, "SELECT * FROM product_steps WHERE (? = 0 OR product_id = ?) ORDER BY position, id", id, id)
	if err != nil {
		return nil, err
	}
	for i := range products {
		p := &products[i]
		p.SizeExtras, p.Tiers, p.Options, p.Steps = map[string]int64{}, []models.Tier{}, []models.Option{}, []models.ProductStep{}
		_ = json.Unmarshal([]byte(p.SizeExtrasJSON), &p.SizeExtras)
		_ = json.Unmarshal([]byte(p.TiersJSON), &p.Tiers)
		_ = json.Unmarshal([]byte(p.OptionsJSON), &p.Options)
		for _, step := range steps {
			if step.ProductID == p.ID {
				p.Steps = append(p.Steps, step)
			}
		}
	}
	return products, nil
}

func Product(ctx context.Context, id int64) (models.Product, error) {
	if id <= 0 {
		return models.Product{}, Problem("product_id", "Pilih produk.")
	}
	rows, err := LoadProducts(ctx, id)
	if err != nil {
		return models.Product{}, err
	}
	if len(rows) == 0 {
		return models.Product{}, Problem("product_id", "Produk tidak ditemukan.")
	}
	return rows[0], nil
}

func cleanSizes(sizes []SizeQty, hasSleeve bool) ([]SizeQty, int64, error) {
	out := []SizeQty{}
	var total int64
	for _, s := range sizes {
		if s.Qty < 0 || s.Qty > MaxPieces {
			return nil, 0, Problem("sizes", "Jumlah per ukuran harus 0 sampai %d.", MaxPieces)
		}
		if s.Qty == 0 {
			continue
		}
		s.Size = strings.ToUpper(strings.TrimSpace(s.Size))
		if s.Size == "" || len(s.Size) > 12 {
			return nil, 0, Problem("sizes", "Nama ukuran harus 1 sampai 12 huruf.")
		}
		if !hasSleeve || s.Sleeve != "panjang" {
			s.Sleeve = "pendek"
		}
		total += s.Qty
		if i := slices.IndexFunc(out, func(o SizeQty) bool { return o.Size == s.Size && o.Sleeve == s.Sleeve }); i >= 0 {
			out[i].Qty += s.Qty
		} else {
			out = append(out, s)
		}
	}
	if len(out) > 60 || total > MaxPieces {
		return nil, 0, Problem("sizes", "Maksimal %d potong per barang.", MaxPieces)
	}
	return out, total, nil
}

// Price applies the product's rules. override replaces the tier price, for custom work priced by hand.
func Price(p models.Product, sizes []SizeQty, optionNames []string, override int64) (Quote, error) {
	q := Quote{Lines: []QuoteLine{}, Options: []models.Option{}}
	clean, total, err := cleanSizes(sizes, p.HasSleeve)
	if err != nil {
		return q, err
	}
	seen := map[string]bool{}
	for _, name := range optionNames {
		i := slices.IndexFunc(p.Options, func(o models.Option) bool { return o.Name == name })
		if i < 0 {
			return q, Problem("options", "Pilihan %q tidak ada pada produk ini.", name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		q.Options = append(q.Options, p.Options[i])
		q.OptionPrice += p.Options[i].Price
	}
	tiers := slices.Clone(p.Tiers)
	slices.SortFunc(tiers, func(a, b models.Tier) int { return int(a.MinQty - b.MinQty) })
	q.Qty, q.UnitBase, q.TierMin = total, p.BasePrice, 1
	for _, t := range tiers {
		if total >= t.MinQty {
			q.UnitBase, q.TierMin = t.Price, t.MinQty
		} else if q.NextMin == 0 {
			q.NextMin, q.NextPrice, q.Need = t.MinQty, t.Price, t.MinQty-total
		}
	}
	if override > 0 {
		q.UnitBase, q.NextMin, q.NextPrice, q.Need = override, 0, 0, 0
	}
	for _, s := range clean {
		unit := q.UnitBase + p.SizeExtras[s.Size] + q.OptionPrice
		if s.Sleeve == "panjang" {
			unit += p.LongSleeveExtra
		}
		q.Lines = append(q.Lines, QuoteLine{SizeQty: s, UnitPrice: unit})
		q.Total += unit * s.Qty
	}
	if total > 0 {
		q.Average = (q.Total + total/2) / total
	}
	return q, nil
}
