package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxDocument = 512 << 10
	maxBlocks   = 60
	maxText     = 5000
	maxDepth    = 8
)

// Document is the part of a page the server understands. Block content stays opaque here:
// the frontend escapes every text, so only structure, size, and links need checking.
type Document struct {
	Version int     `json:"v"`
	SEO     SEO     `json:"seo"`
	Blocks  []Block `json:"blocks"`
}

type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

type Block struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Hidden bool   `json:"hidden"`
}

var (
	idPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,59}$`)
	typePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,59}$`)
	badScheme   = regexp.MustCompile(`(?i)^[\s\x00-\x1f]*(javascript|vbscript|data)[\s\x00-\x1f]*:`)
)

// check returns the compacted document, or a message the owner can act on.
func check(raw json.RawMessage, required []string) (string, string) {
	if len(raw) > maxDocument {
		return "", "Halaman terlalu besar. Kurangi jumlah bagian."
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil || doc.Version != 1 {
		return "", "Isi halaman tidak terbaca. Muat ulang editor lalu coba lagi."
	}
	if len(doc.Blocks) == 0 {
		return "", "Halaman butuh minimal satu bagian."
	}
	if len(doc.Blocks) > maxBlocks {
		return "", fmt.Sprintf("Paling banyak %d bagian dalam satu halaman.", maxBlocks)
	}
	seen, visible := map[string]bool{}, map[string]bool{}
	for _, block := range doc.Blocks {
		if !idPattern.MatchString(block.ID) || !typePattern.MatchString(block.Type) || seen[block.ID] {
			return "", "Ada bagian yang rusak. Muat ulang editor lalu coba lagi."
		}
		seen[block.ID] = true
		if !block.Hidden {
			visible[block.Type] = true
		}
	}
	for _, kind := range required {
		if !visible[kind] {
			return "", "Bagian utama untuk menerima pesanan harus tetap ada dan tampil."
		}
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return "", "Isi halaman tidak terbaca."
	}
	if message := walk(tree, 0); message != "" {
		return "", message
	}
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		return "", "Isi halaman tidak terbaca."
	}
	return out.String(), ""
}

func walk(value any, depth int) string {
	if depth > maxDepth {
		return "Susunan halaman terlalu dalam."
	}
	switch v := value.(type) {
	case string:
		if utf8.RuneCountInString(v) > maxText {
			return fmt.Sprintf("Ada teks yang lebih dari %d huruf.", maxText)
		}
		if badScheme.MatchString(v) {
			return "Ada tautan yang tidak aman: " + strings.TrimSpace(v[:min(len(v), 40)])
		}
	case []any:
		for _, item := range v {
			if message := walk(item, depth+1); message != "" {
				return message
			}
		}
	case map[string]any:
		for _, item := range v {
			if message := walk(item, depth+1); message != "" {
				return message
			}
		}
	}
	return ""
}
