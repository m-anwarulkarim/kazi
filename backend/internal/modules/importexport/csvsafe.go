// Package importexport implements the shared Import / Export menu for admins and merchants:
// streaming CSV/XLSX exports and a two-step (preview, then commit) import of products,
// categories and coupons.
package importexport

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// dhaka is the display zone for every exported timestamp.
var dhaka = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Dhaka"); err == nil {
		return loc
	}
	return time.FixedZone("BST", 6*60*60)
}()

// SafeCell neutralises spreadsheet formula injection: a text cell that starts with
// = + - @ TAB or CR is prefixed with a single quote so Excel/Sheets treat it as text.
func SafeCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// UnsafeInput reports whether an imported TEXT value looks like a formula or a control-prefixed
// cell. Numeric columns are parsed separately and never go through this check.
func UnsafeInput(s string) bool {
	if s == "" {
		return false
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return true
	}
	return false
}

// cellValue converts one scanned database value into a spreadsheet/CSV value. Text is made
// formula-safe; numbers stay numbers (so a negative amount is never quoted).
func cellValue(v any) any {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return SafeCell(x)
	case []byte:
		return SafeCell(string(x))
	case time.Time:
		return x.In(dhaka).Format(time.RFC3339)
	case float64:
		return x
	case float32:
		return float64(x)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return x
	case bool:
		return x
	default:
		return SafeCell(fmt.Sprint(x))
	}
}

// csvText renders a cellValue for a CSV file.
func csvText(v any) string {
	switch x := v.(type) {
	case float64:
		return strconv.FormatFloat(x, 'f', 2, 64)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

// normalizeHeader lower-cases a header and turns spaces/hyphens into underscores.
func normalizeHeader(h string) string {
	h = strings.TrimPrefix(h, "\ufeff")
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.NewReplacer(" ", "_", "-", "_").Replace(h)
	return h
}
