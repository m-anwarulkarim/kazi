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
		r.fail(col, "required", col+" is required", col+" আবশ্যক")
	case UnsafeInput(v):
		r.fail(col, "formula", col+" must not start with = + - @", col+" কলামের মান = + - @ দিয়ে শুরু হতে পারবে না")
		return ""
	case utf8.RuneCountInString(v) > max:
		r.fail(col, "too_long", col+" is longer than "+strconv.Itoa(max)+" characters", col+" "+strconv.Itoa(max)+" অক্ষরের বেশি")
		return ""
	}
	return v
}

var bnDigits = strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9")

var takaRe = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)

// parseTaka turns "1,250.50" (or Bengali digits) into paisa. Negative, scientific and absurdly
// large values are rejected.
func parseTaka(s string) (int64, bool) {
	s = bnDigits.Replace(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "৳")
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
			r.fail(col, "required", col+" is required", col+" আবশ্যক")
		}
		return 0, false
	}
	p, ok := parseTaka(v)
	if !ok {
		r.fail(col, "invalid_price", col+" must be a positive amount like 250 or 250.50", col+" একটি সঠিক টাকার অঙ্ক হতে হবে (যেমন ২৫০ বা ২৫০.৫০)")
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
		r.fail(col, "invalid_number", col+" must be a whole number between "+strconv.Itoa(min)+" and "+strconv.Itoa(max),
			col+" "+strconv.Itoa(min)+" থেকে "+strconv.Itoa(max)+" এর মধ্যে পূর্ণসংখ্যা হতে হবে")
		return 0, false
	}
	return n, true
}

func (r *rowReader) boolean(col string, def bool) bool {
	switch strings.ToLower(r.get(col)) {
	case "":
		return def
	case "true", "yes", "y", "1", "হ্যাঁ", "হাঁ":
		return true
	case "false", "no", "n", "0", "না":
		return false
	}
	r.fail(col, "invalid_boolean", col+" must be true or false", col+" true বা false হতে হবে")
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
		r.fail("sku", "invalid_sku", "sku may only contain letters, digits and . _ - /", "sku তে শুধু অক্ষর, সংখ্যা এবং . _ - / থাকতে পারে")
	}
	p.Name = r.text("name", 200, true)
	p.NameBn = r.text("name_bn", 200, false)
	p.Description = r.text("description", 2000, false)
	p.Unit = r.text("unit", 20, false)
	if c := r.get("category"); c != "" {
		if id, ok := cats[strings.ToLower(c)]; ok {
			p.CategoryID = &id
		} else {
			r.fail("category", "unknown_category", "Category \""+c+"\" does not exist. Import categories first", "\""+c+"\" নামে কোনো ক্যাটাগরি নেই। আগে ক্যাটাগরি ইমপোর্ট করুন")
		}
	}
	price, okPrice := r.money("price", true)
	p.Price = price
	if ca, ok := r.money("compare_at_price", false); ok && ca > 0 {
		if okPrice && ca < price {
			r.fail("compare_at_price", "compare_below_price", "compare_at_price must not be lower than price", "compare_at_price বিক্রয়মূল্যের কম হতে পারবে না")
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
			r.fail("image_url", "invalid_image_url", "image_url must be an image uploaded to this platform", "image_url অবশ্যই এই প্ল্যাটফর্মে আপলোড করা ছবির লিংক হতে হবে")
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
		r.fail("code", "invalid_code", "code may only contain A-Z 0-9 _ - (3-50 characters)", "code তে শুধু A-Z 0-9 _ - থাকতে পারে (৩-৫০ অক্ষর)")
	}
	c.Title = r.text("title", 200, true)
	c.TitleBn = r.text("title_bn", 200, false)
	c.Description = r.text("description", 1000, false)

	c.Type = strings.ToLower(r.get("type"))
	if !couponTypes[c.Type] {
		r.fail("type", "invalid_type", "type must be percentage, fixed, free_delivery, bogo or cashback", "type অবশ্যই percentage, fixed, free_delivery, bogo বা cashback হতে হবে")
	}
	if v, ok := r.money("value", c.Type != "free_delivery"); ok {
		c.Value = v
		if c.Type == "percentage" && v > 10_000 {
			r.fail("value", "percent_over_100", "A percentage cannot be above 100", "শতাংশ ১০০ এর বেশি হতে পারবে না")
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
		r.fail("applicable_to", "invalid_scope", "applicable_to must be all, food, grocery or pharmacy", "applicable_to অবশ্যই all, food, grocery বা pharmacy হতে হবে")
	}
	okStart, okEnd := false, false
	if s := r.get("starts_at"); s == "" {
		r.fail("starts_at", "required", "starts_at is required", "starts_at আবশ্যক")
	} else if c.StartsAt, okStart = parseWhen(s, false); !okStart {
		r.fail("starts_at", "invalid_date", "starts_at must look like 2026-12-01", "starts_at এর ফরম্যাট 2026-12-01 এর মতো হতে হবে")
	}
	if s := r.get("expires_at"); s == "" {
		r.fail("expires_at", "required", "expires_at is required", "expires_at আবশ্যক")
	} else if c.ExpiresAt, okEnd = parseWhen(s, true); !okEnd {
		r.fail("expires_at", "invalid_date", "expires_at must look like 2026-12-31", "expires_at এর ফরম্যাট 2026-12-31 এর মতো হতে হবে")
	}
	if okStart && okEnd && !c.ExpiresAt.After(c.StartsAt) {
		r.fail("expires_at", "dates_order", "expires_at must be after starts_at", "expires_at অবশ্যই starts_at এর পরে হতে হবে")
	}
	c.Active = r.boolean("is_active", true)
	return c
}
