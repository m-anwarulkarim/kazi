package sourcing

import (
	"strings"
	"testing"
)

func TestNormalizeAndValidateSupplierHost(t *testing.T) {
	valid := map[string]string{
		"www.Amazon.co.uk/dp/B0123":      "amazon.co.uk",
		"https://www.temu.com/uk/item":   "temu.com",
		"therange.co.uk":                 "therange.co.uk",
		"http://ARGOS.CO.UK/product/123": "argos.co.uk",
	}
	for in, want := range valid {
		got, err := NormalizeAndValidateSupplierHost(in)
		if err != nil {
			t.Fatalf("NormalizeAndValidateSupplierHost(%q) unexpected error: %v", in, err)
		}
		if got != want {
			t.Fatalf("NormalizeAndValidateSupplierHost(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{
		"",
		"localhost",
		"http://127.0.0.1:8080/admin",
		"http://10.0.0.5/secret",
		"http://169.254.169.254/latest/meta-data",
		"http://postgres.internal",
		"myhost.local",
		"notadomain",
		"bad domain.com",
	}
	for _, in := range invalid {
		if got, err := NormalizeAndValidateSupplierHost(in); err == nil {
			t.Fatalf("expected error for invalid/SSRF host %q, got %q", in, got)
		}
	}
}

func TestBuildSupplierSiteQuery(t *testing.T) {
	q := BuildSupplierSiteQuery("Curtain Rod", []string{"amazon.co.uk", "argos.co.uk", "temu.com"})
	if !strings.HasPrefix(q, "Curtain Rod (") {
		t.Fatalf("unexpected prefix: %q", q)
	}
	for _, want := range []string{"site:amazon.co.uk", "site:argos.co.uk", "site:temu.com"} {
		if !strings.Contains(q, want) {
			t.Fatalf("missing %q in %q", want, q)
		}
	}
	if empty := BuildSupplierSiteQuery("Curtain Rod", nil); empty != "Curtain Rod" {
		t.Fatalf("expected plain query when domains empty, got %q", empty)
	}
}

func TestInferCountryCodeFromSupplierDomain(t *testing.T) {
	cases := map[string]string{
		"abseed.com.bd": "BD",
		"daraz.com.bd":  "BD",
		"argos.co.uk":   "GB",
		"currys.co.uk":  "GB",
		"noon.ae":       "AE",
		"jarir.sa":      "SA",
		"jb.com.au":     "AU",
		"bestbuy.ca":    "CA",
		"temu.com":      "",
		"example.net":   "",
		"shop.org":      "",
	}
	for dom, want := range cases {
		if got := InferCountryCodeFromSupplierDomain(dom); got != want {
			t.Fatalf("InferCountryCodeFromSupplierDomain(%q) = %q, want %q", dom, got, want)
		}
	}
}
