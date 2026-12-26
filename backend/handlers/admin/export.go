package admin

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"go.laravel.com/web"
)

func download(filename, contentType string, data []byte) *web.Response {
	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).
		WithHeader("Content-Type", contentType).
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename)).
		WithHeader("Cache-Control", "no-store")
}

// CSV writes a semicolon-separated file with a BOM, which Excel with Indonesian settings opens correctly.
func CSV(filename string, rows [][]string) *web.Response {
	var buf bytes.Buffer
	buf.WriteString("\ufeff")
	writer := csv.NewWriter(&buf)
	writer.Comma = ';'
	for _, row := range rows {
		safe := make([]string, len(row))
		for i, cell := range row {
			safe[i] = csvCell(cell)
		}
		_ = writer.Write(safe)
	}
	writer.Flush()
	return download(filename, "text/csv; charset=utf-8", buf.Bytes())
}

// csvCell stops spreadsheets from running customer-supplied text as a formula. Negative numbers stay numbers.
func csvCell(value string) string {
	if value == "" || !strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return value
	}
	if value[0] == '-' && len(value) > 1 && strings.Trim(value[1:], "0123456789") == "" {
		return value
	}
	return "'" + value
}
