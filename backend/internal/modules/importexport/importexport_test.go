package importexport

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

func TestSafeCellAndUnsafeInput(t *testing.T) {
	cases := []struct {
		in       string
		wantSafe string
		unsafe   bool
	}{
		{"plain", "plain", false},
		{"=1+1", "'=1+1", true},
		{"+88017", "'+88017", true},
		{"-5", "'-5", true},
		{"@SUM(A1)", "'@SUM(A1)", true},
		{"\tx", "'\tx", true},
		{"", "", false},
		{"বার্গার", "বার্গার", false},
	}
	for _, c := range cases {
		if got := SafeCell(c.in); got != c.wantSafe {
			t.Errorf("SafeCell(%q)=%q want %q", c.in, got, c.wantSafe)
		}
		if got := UnsafeInput(c.in); got != c.unsafe {
			t.Errorf("UnsafeInput(%q)=%v want %v", c.in, got, c.unsafe)
		}
	}
}

func TestCellValueKeepsNegativeNumbersNumeric(t *testing.T) {
	if v := cellValue(float64(-12.5)); v != float64(-12.5) {
		t.Fatalf("negative number must stay numeric, got %#v", v)
	}
	if v := cellValue("=cmd"); v != "'=cmd" {
		t.Fatalf("text formula must be neutralised, got %#v", v)
	}
	if csvText(float64(12.5)) != "12.50" {
		t.Fatal("money must render with 2 decimals")
	}
}

func TestParseUpload(t *testing.T) {
	csvOK := "\xEF\xBB\xBFSKU,Name,Price\nA1,Burger,250\n\nA2,Fries,120\n"
	pf, err := parseUpload("p.csv", []byte(csvOK))
	if err != nil || len(pf.Rows) != 2 || pf.Headers[0] != "sku" || pf.RowNums[1] != 4 {
		t.Fatalf("csv parse: %+v %v", pf, err)
	}
	if pf, err = parseUpload("p.csv", []byte("sku;name;price\nA1;Burger;250\n")); err != nil || pf.Rows[0][1] != "Burger" {
		t.Fatalf("semicolon delimiter: %+v %v", pf, err)
	}
	for _, c := range []struct {
		name string
		data []byte
		code string
	}{
		{"p.csv", nil, "empty_file"},
		{"p.txt", []byte("a,b\n1,2"), "bad_file_type"},
		{"p.csv", append([]byte("PK\x03\x04"), 1, 2, 3), "bad_file_type"},
		{"p.xlsx", []byte("a,b\n1,2"), "bad_file_type"},
		{"p.csv", []byte("a,b\n\xff\xfe,2"), "unreadable_file"},
		{"p.csv", []byte("a,b\n"), "empty_file"},
		{"p.csv", []byte("a,a\n1,2"), "duplicate_column"},
		{"p.csv", bytes.Repeat([]byte("x"), MaxFileBytes+1), "file_too_large"},
	} {
		if _, e := parseUpload(c.name, c.data); e == nil || e.Code != c.code {
			t.Errorf("%s: want %s got %v", c.name, c.code, e)
		}
	}
}

func TestParseUploadRowLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("sku\n")
	for i := 0; i <= MaxImportRows; i++ {
		b.WriteString("S1\n")
	}
	if _, e := parseUpload("p.csv", []byte(b.String())); e == nil || e.Code != "too_many_rows" {
		t.Fatalf("want too_many_rows, got %v", e)
	}
}

func xlsxBytes(t *testing.T, formula bool) []byte {
	t.Helper()
	f := excelize.NewFile()
	_ = f.SetSheetRow("Sheet1", "A1", &[]any{"sku", "name", "price"})
	_ = f.SetSheetRow("Sheet1", "A2", &[]any{"A1", "Burger", 250})
	if formula {
		_ = f.SetCellFormula("Sheet1", "C2", "1+1")
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseXLSXAndFormulas(t *testing.T) {
	pf, err := parseUpload("p.xlsx", xlsxBytes(t, false))
	if err != nil || len(pf.Rows) != 1 || pf.Rows[0][2] != "250" {
		t.Fatalf("xlsx parse: %+v %v", pf, err)
	}
	if _, e := parseUpload("p.xlsx", xlsxBytes(t, true)); e == nil || e.Code != "formulas_not_allowed" {
		t.Fatalf("formula must be rejected, got %v", e)
	}
	// a zip that is not a workbook is unreadable, not a crash
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("x.txt")
	_, _ = w.Write([]byte("hi"))
	_ = zw.Close()
	if _, e := parseUpload("p.xlsx", buf.Bytes()); e == nil {
		t.Fatal("non-workbook zip must be rejected")
	}
}

func reader(headers []string, vals ...string) *rowReader { return newRowReader(headers, vals, 2) }

func codes(r *rowReader) []string {
	out := []string{}
	for _, e := range r.errs {
		out = append(out, e.Column+":"+e.Code)
	}
	return out
}

func TestValidateProduct(t *testing.T) {
	h := []string{"sku", "name", "category", "price", "compare_at_price", "stock", "is_available", "image_url"}
	cat := uuid.New()
	cats := map[string]uuid.UUID{"burgers": cat}

	ok := reader(h, "BRG-1", "Beef Burger", "Burgers", "250.50", "300", "40", "yes", "")
	p := validateProduct(ok, cats, "https://cdn.kazi.test/media")
	if len(ok.errs) != 0 || p.Price != 25050 || *p.CompareAt != 30000 || *p.Stock != 40 || p.CategoryID == nil || !p.Available {
		t.Fatalf("valid row: %+v errs=%v", p, ok.errs)
	}

	bn := reader(h, "B2", "Name", "", "১২০", "", "", "", "")
	if p := validateProduct(bn, cats, ""); p.Price != 12000 || len(bn.errs) != 0 {
		t.Fatalf("bengali digits: %+v %v", p, bn.errs)
	}

	bad := reader(h, "bad sku!", "=HYPERLINK()", "Nope", "-5", "100", "-1", "maybe", "https://evil.example/x.png")
	validateProduct(bad, cats, "https://cdn.kazi.test/media")
	want := map[string]bool{"sku:invalid_sku": true, "name:formula": true, "category:unknown_category": true,
		"price:invalid_price": true, "stock:invalid_number": true, "is_available:invalid_boolean": true, "image_url:invalid_image_url": true}
	for _, c := range codes(bad) {
		delete(want, c)
	}
	if len(want) != 0 {
		t.Fatalf("missing errors %v (got %v)", want, codes(bad))
	}

	low := reader(h, "S", "N", "", "300", "250", "", "", "")
	validateProduct(low, cats, "")
	if got := codes(low); len(got) != 1 || got[0] != "compare_at_price:compare_below_price" {
		t.Fatalf("compare below price: %v", got)
	}
}

func TestValidateCoupon(t *testing.T) {
	h := []string{"code", "title", "type", "value", "starts_at", "expires_at"}
	ok := reader(h, "eid50", "Eid", "percentage", "10", "2026-12-01", "2026-12-31")
	c := validateCoupon(ok)
	if len(ok.errs) != 0 || c.Code != "EID50" || c.Value != 1000 || c.MaxUsesPerUser != 1 || c.ApplicableTo != "all" {
		t.Fatalf("valid coupon: %+v %v", c, ok.errs)
	}
	if c.ExpiresAt.Sub(c.StartsAt) < 29*24*time.Hour {
		t.Fatalf("expiry must be end of day: %v %v", c.StartsAt, c.ExpiresAt)
	}
	for _, tc := range []struct {
		vals []string
		want string
	}{
		{[]string{"E", "T", "percentage", "10", "2026-12-01", "2026-12-31"}, "code:invalid_code"},
		{[]string{"EID50", "T", "magic", "10", "2026-12-01", "2026-12-31"}, "type:invalid_type"},
		{[]string{"EID50", "T", "percentage", "150", "2026-12-01", "2026-12-31"}, "value:percent_over_100"},
		{[]string{"EID50", "T", "fixed", "10", "2026-12-31", "2026-12-01"}, "expires_at:dates_order"},
		{[]string{"EID50", "T", "fixed", "10", "31/12/2026", "2027-01-01"}, "starts_at:invalid_date"},
	} {
		r := reader(h, tc.vals...)
		validateCoupon(r)
		found := false
		for _, c := range codes(r) {
			found = found || c == tc.want
		}
		if !found {
			t.Errorf("want %s in %v", tc.want, codes(r))
		}
	}
}

func TestMerchantScopeAndArchiveInSQL(t *testing.T) {
	mid := uuid.New()
	other := uuid.New()
	f := exportFilter{From: time.Now().AddDate(0, 0, -30), To: time.Now(), MerchantID: other, IncludeArchived: true}
	for _, d := range listExportDatasets(false) {
		spec, ok := datasetSpec(d.Key, false)
		if !ok || spec.MerchantCol == "" {
			t.Fatalf("merchant dataset %s must be scoped to a merchant column", d.Key)
		}
		sql, args := spec.streamSQL(scope{MerchantID: mid}, f)
		if !strings.Contains(sql, spec.MerchantCol+" = ?") {
			t.Errorf("%s: merchant predicate missing: %s", d.Key, sql)
		}
		if args[0] != mid {
			t.Errorf("%s: first arg must be the caller's merchant id, got %v", d.Key, args[0])
		}
		for _, a := range args {
			if a == other {
				t.Errorf("%s: a merchant must never be able to filter by another merchant id", d.Key)
			}
		}
		if spec.ArchiveCol != "" && !strings.Contains(sql, spec.ArchiveCol+" IS NULL") {
			t.Errorf("%s: archived rows must stay hidden from merchants", d.Key)
		}
	}
	if _, ok := findExportDataset("wallet", false); ok {
		t.Fatal("merchants must not be able to export wallet transactions")
	}
	if _, ok := findImportDataset("coupons", false); ok {
		t.Fatal("merchants must not be able to import coupons")
	}
}

func TestAdminFiltersAndCountSQL(t *testing.T) {
	spec, _ := datasetSpec("orders", true)
	mid := uuid.New()
	f := exportFilter{From: time.Now().AddDate(0, 0, -7), To: time.Now(), MerchantID: mid, Status: "delivered"}
	sql, args := spec.streamSQL(scope{Admin: true}, f)
	if !strings.Contains(sql, "o.merchant_id = ?") || !strings.Contains(sql, "o.status = ?") || !strings.Contains(sql, "o.archived_at IS NULL") {
		t.Fatalf("admin filters missing: %s", sql)
	}
	if len(args) != 4 {
		t.Fatalf("want 4 args, got %d", len(args))
	}
	f.IncludeArchived = true
	if sql, _ = spec.streamSQL(scope{Admin: true}, f); strings.Contains(sql, "archived_at IS NULL") {
		t.Fatal("admin include_archived must lift the archive filter")
	}
	count, _ := spec.countSQL(scope{Admin: true}, f, 10)
	if !strings.Contains(count, "LIMIT 11") {
		t.Fatalf("count must stop at limit+1: %s", count)
	}
}

func TestParseTaka(t *testing.T) {
	good := map[string]int64{"250": 25000, "250.5": 25050, "1,250.50": 125050, "৳99": 9900, "০": 0}
	for in, want := range good {
		if got, ok := parseTaka(in); !ok || got != want {
			t.Errorf("parseTaka(%q)=%d,%v want %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "-1", "1e5", "12.345", "abc", "1000000000"} {
		if _, ok := parseTaka(in); ok {
			t.Errorf("parseTaka(%q) must be rejected", in)
		}
	}
}
