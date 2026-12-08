package importexport

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/kazi/delivery-platform/internal/shared/storageurl"
)

// RowError is one problem in one row. Both languages are sent so the UI just picks one.
type RowError struct {
	Row    int    `json:"row"`
	Column string `json:"column,omitempty"`
	Code   string `json:"code"`
	En     string `json:"message_en"`
	Bn     string `json:"message_bn"`
}

// rowReader reads typed values from one row and collects its errors.
type rowReader struct {
	idx  map[string]int
	vals []string
	row  int
	errs []RowError
}

func newRowReader(headers []string, vals []string, row int) *rowReader {
	idx := make(map[string]int, len(headers))
	for i, h := range headers {
		if h != "" {
			idx[h] = i
		}
	}
	return &rowReader{idx: idx, vals: vals, row: row}
}

func (r *rowReader) get(col string) string {
	if i, ok := r.idx[col]; ok && i < len(r.vals) {
		return r.vals[i]
	}
	return ""
}

func (r *rowReader) fail(col, code, en, bn string) {
	r.errs = append(r.errs, RowError{Row: r.row, Column: col, Code: code, En: en, Bn: bn})
}

// text reads a free-text column: length and formula checks, plus "required".
func (r *rowReader) text(col string, max int, required bool) string {
	v := r.get(col)
	switch {
	case v == "" && required:
		r.fail(col, "required", col+" is required", "")
	case UnsafeInput(v):
		r.fail(col, "formula", col+" must not start with = + - @", "")
		return ""
	case utf8.RuneCountInString(v) > max:
		r.fail(col, "too_long", col+" is longer than "+strconv.Itoa(max)+" characters", "")
		return ""
	}
	return v
}

var bnDigits = strings.NewReplacer("\u09e6", "0", "\u09e7", "1", "\u09e8", "2", "\u09e9", "3", "\u09ea", "4", "\u09eb", "5", "\u09ec", "6", "\u09ed", "7", "\u09ee", "8", "\u09ef", "9")

var takaRe = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)

// parseTaka turns "1,250.50" (or Bengali digits) into paisa. Negative, scientific and absurdly
// large values are rejected.
func parseTaka(s string) (int64, bool) {
	s = bnDigits.Replace(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "\u09f3")
	s = strings.ReplaceAll(s, ",", "")
	if !takaRe.MatchString(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || f > 100_000_000 {
		return 0, false
	}
	return int64(math.Round(f * 100)), true
}

func (r *rowReader) money(col string, required bool) (int64, bool) {
	v := r.get(col)
	if v == "" {
		if required {
			r.fail(col, "required", col+" is required", "")
		}
		return 0, false
	}
	p, ok := parseTaka(v)
	if !ok {
		r.fail(col, "invalid_price", col+" must be a positive amount like 250 or 250.50", "")
		return 0, false
	}
	return p, true
}

func (r *rowReader) integer(col string, min, max int) (int, bool) {
	v := bnDigits.Replace(r.get(col))
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		r.fail(col, "invalid_number", col+" must be a whole number between "+strconv.Itoa(min)+" and "+strconv.Itoa(max), "")
		return 0, false
	}
	return n, true
}

func (r *rowReader) boolean(col string, def bool) bool {
	switch strings.ToLower(r.get(col)) {
	case "":
		return def
	case "true", "yes", "y", "1", "\u09b9\u09cd\u09af\u09be\u0981", "\u09b9\u09be\u0981":
		return true
	case "false", "no", "n", "0", "\u09a8\u09be":
		return false
	}
	r.fail(col, "invalid_boolean", col+" must be true or false", "")
	return def
}

var (
	skuRe    = regexp.MustCompile(`^[A-Za-z0-9._/\-]{1,100}$`)
	couponRe = regexp.MustCompile(`^[A-Z0-9_\-]{3,50}$`)
)

// validateProduct checks one product row. Categories must already exist (cats is lower(name) -> id).
func validateProduct(r *rowReader, cats map[string]uuid.UUID, storageBase string) productRow {
	p := productRow{Row: r.row}
	p.SKU = r.text("sku", 100, true)
	if p.SKU != "" && !skuRe.MatchString(p.SKU) {
		r.fail("sku", "invalid_sku", "sku may only contain letters, digits and . _ - /", "")
	}
	p.Name = r.text("name", 200, true)
	p.NameBn = r.text("name_bn", 200, false)
	p.Description = r.text("description", 2000, false)
	p.Unit = r.text("unit", 20, false)
	if c := r.get("category"); c != "" {
		if id, ok := cats[strings.ToLower(c)]; ok {
			p.CategoryID = &id
		} else {
			r.fail("category", "unknown_category", "Category \""+c+"\" does not exist. Import categories first", "")
		}
	}
	price, okPrice := r.money("price", true)
	p.Price = price
	if ca, ok := r.money("compare_at_price", false); ok && ca > 0 {
		if okPrice && ca < price {
			r.fail("compare_at_price", "compare_below_price", "compare_at_price must not be lower than price", "")
		} else {
			p.CompareAt = &ca
		}
	}
	if n, ok := r.integer("stock", 0, 10_000_000); ok {
		p.Stock = &n
	}
	p.Available = r.boolean("is_available", true)
	if u := r.get("image_url"); u != "" {
		if clean, err := storageurl.Validate(u, storageBase); err != nil {
			r.fail("image_url", "invalid_image_url", "image_url must be an image uploaded to this platform", "")
		} else {
			p.ImageURL = clean
		}
	}
	return p
}

func validateCategory(r *rowReader) categoryRow {
	c := categoryRow{Row: r.row}
	c.Name = r.text("name", 100, true)
	c.NameBn = r.text("name_bn", 100, false)
	if n, ok := r.integer("sort_order", 0, 100_000); ok {
		c.SortOrder = n
	}
	c.Active = r.boolean("is_active", true)
	return c
}

var couponTypes = map[string]bool{"percentage": true, "fixed": true, "free_delivery": true, "bogo": true, "cashback": true}
var couponScopes = map[string]bool{"all": true, "food": true, "grocery": true, "pharmacy": true}

// parseWhen reads a date (Dhaka time). endOfDay makes a date-only value mean the end of that day.
func parseWhen(s string, endOfDay bool) (time.Time, bool) {
	s = strings.TrimSpace(bnDigits.Replace(s))
	if t, err := time.ParseInLocation("2006-01-02", s, dhaka); err == nil {
		if endOfDay {
			t = t.Add(24*time.Hour - time.Second)
		}
		return t, true
	}
	for _, layout := range []string{"2006-01-02 15:04", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, s, dhaka); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func validateCoupon(r *rowReader) couponRow {
	c := couponRow{Row: r.row}
	c.Code = strings.ToUpper(r.text("code", 50, true))
	if c.Code != "" && !couponRe.MatchString(c.Code) {
		r.fail("code", "invalid_code", "code may only contain A-Z 0-9 _ - (3-50 characters)", "")
	}
	c.Title = r.text("title", 200, true)
	c.TitleBn = r.text("title_bn", 200, false)
	c.Description = r.text("description", 1000, false)

	c.Type = strings.ToLower(r.get("type"))
	if !couponTypes[c.Type] {
		r.fail("type", "invalid_type", "type must be percentage, fixed, free_delivery, bogo or cashback", "")
	}
	if v, ok := r.money("value", c.Type != "free_delivery"); ok {
		c.Value = v
		if c.Type == "percentage" && v > 10_000 {
			r.fail("value", "percent_over_100", "A percentage cannot be above 100", "")
		}
	}
	if v, ok := r.money("max_discount", false); ok {
		c.MaxDiscount = &v
	}
	if v, ok := r.money("min_order_amount", false); ok {
		c.MinOrder = &v
	}
	if n, ok := r.integer("max_uses_total", 1, 100_000_000); ok {
		c.MaxUsesTotal = &n
	}
	c.MaxUsesPerUser = 1
	if n, ok := r.integer("max_uses_per_user", 1, 10_000); ok {
		c.MaxUsesPerUser = n
	}
	c.ApplicableTo = strings.ToLower(r.get("applicable_to"))
	if c.ApplicableTo == "" {
		c.ApplicableTo = "all"
	} else if !couponScopes[c.ApplicableTo] {
		r.fail("applicable_to", "invalid_scope", "applicable_to must be all, food, grocery or pharmacy", "")
	}
	okStart, okEnd := false, false
	if s := r.get("starts_at"); s == "" {
		r.fail("starts_at", "required", "starts_at is required", "")
	} else if c.StartsAt, okStart = parseWhen(s, false); !okStart {
		r.fail("starts_at", "invalid_date", "starts_at must look like 2026-12-01", "")
	}
	if s := r.get("expires_at"); s == "" {
		r.fail("expires_at", "required", "expires_at is required", "")
	} else if c.ExpiresAt, okEnd = parseWhen(s, true); !okEnd {
		r.fail("expires_at", "invalid_date", "expires_at must look like 2026-12-31", "")
	}
	if okStart && okEnd && !c.ExpiresAt.After(c.StartsAt) {
		r.fail("expires_at", "dates_order", "expires_at must be after starts_at", "")
	}
	c.Active = r.boolean("is_active", true)
	return c
}
