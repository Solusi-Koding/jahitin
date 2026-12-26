package site

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"regexp"
	"strings"

	"go.laravel.com/db"
)

var titleTag = regexp.MustCompile(`(?is)<title>.*?</title>`)

// Head puts the published page and its share preview into index.html. Chat apps and search
// engines read this without running JavaScript, and visitors skip one request before first paint.
func Head(ctx context.Context, path, origin string, index []byte) []byte {
	if path == "/admin" || strings.HasPrefix(path, "/admin/") {
		return index
	}
	current, err := load(ctx)
	if err != nil {
		// The page still works without this: the frontend asks the API instead.
		return index
	}
	var data bytes.Buffer
	json.HTMLEscape(&data, raw(current.Published))

	var doc Document
	if current.Published != "" {
		_ = json.Unmarshal([]byte(current.Published), &doc)
	}
	title, description := business(ctx)
	if doc.SEO.Title != "" {
		title = doc.SEO.Title
	}
	if doc.SEO.Description != "" {
		description = doc.SEO.Description
	}

	var tags strings.Builder
	if path == "/" {
		index = meta(index, &tags, "name", "description", description)
		index = meta(index, &tags, "property", "og:type", "website")
		index = meta(index, &tags, "property", "og:title", title)
		index = meta(index, &tags, "property", "og:description", description)
		index = meta(index, &tags, "property", "og:url", origin+"/")
		if strings.HasPrefix(doc.SEO.Image, "/") {
			index = meta(index, &tags, "property", "og:image", origin+doc.SEO.Image)
			index = meta(index, &tags, "name", "twitter:card", "summary_large_image")
		}
	}
	// WhatsApp ignores a share picture without the full address.
	index = bytes.Replace(index, []byte(`property="og:image" content="/`), []byte(`property="og:image" content="`+html.EscapeString(origin)+`/`), 1)
	tags.WriteString(`<script type="application/json" id="site-data">` + data.String() + "</script>")

	if title != "" {
		index = titleTag.ReplaceAllLiteral(index, []byte("<title>"+html.EscapeString(title)+"</title>"))
	}
	return bytes.Replace(index, []byte("</head>"), []byte(tags.String()+"</head>"), 1)
}

// meta adds a tag and drops the one index.html already has, because readers use the first they find.
func meta(index []byte, out *strings.Builder, kind, name, content string) []byte {
	if content == "" {
		return index
	}
	out.WriteString("<meta " + kind + `="` + name + `" content="` + html.EscapeString(content) + `" />`)
	old := regexp.MustCompile(`\s*<meta ` + kind + `="` + regexp.QuoteMeta(name) + `"[^>]*>`)
	return old.ReplaceAllLiteral(index, nil)
}

func business(ctx context.Context) (string, string) {
	type row struct {
		Name    string `db:"business_name"`
		Tagline string `db:"tagline"`
	}
	found, err := db.Select[row](ctx, "SELECT business_name, tagline FROM company_settings ORDER BY id LIMIT 1")
	if err != nil || len(found) == 0 {
		return "", ""
	}
	return found[0].Name, found[0].Tagline
}
