package phone

import "testing"

func TestNormalizeBD(t *testing.T) {
	for _, in := range []string{"01712345678", "+8801712345678", "8801712345678", "০১৭১২৩৪৫৬৭৮", "1712345678", "01712-345678"} {
		got, err := NormalizeBD(in)
		if err != nil || got != "01712345678" {
			t.Errorf("NormalizeBD(%q) = %q, %v", in, got, err)
		}
		e164, err := NormalizeE164(in, "BD")
		if err != nil || e164 != "+8801712345678" {
			t.Errorf("NormalizeE164(%q, BD) = %q, %v", in, e164, err)
		}
	}
	for _, in := range []string{"", "0171234", "01212345678", "abc", "+8801712345678999"} {
		if _, err := NormalizeBD(in); err == nil {
			t.Errorf("NormalizeBD(%q) should fail", in)
		}
	}
}

func TestNormalizeUK(t *testing.T) {
	for _, in := range []string{"07873754167", "+447873754167", "447873754167", "+4407873754167", "7873754167", "07873 754167"} {
		got, err := NormalizeUK(in)
		if err != nil || got != "07873754167" {
			t.Errorf("NormalizeUK(%q) = %q, %v", in, got, err)
		}
		e164, err := NormalizeE164(in, "GB")
		if err != nil || e164 != "+447873754167" {
			t.Errorf("NormalizeE164(%q, GB) = %q, %v", in, e164, err)
		}
	}
	// +7... (Russian prefix) must NOT be treated as a valid UK number
	for _, in := range []string{"", "+7873754167", "01712345678", "02079460000", "abc"} {
		if _, err := NormalizeUK(in); err == nil {
			t.Errorf("NormalizeUK(%q) should fail", in)
		}
	}
}

func TestNormalizeUS(t *testing.T) {
	for _, in := range []string{"2025550123", "(202) 555-0123", "+12025550123", "12025550123"} {
		got, err := NormalizeUS(in)
		if err != nil || got != "2025550123" {
			t.Errorf("NormalizeUS(%q) = %q, %v", in, got, err)
		}
		e164, err := NormalizeE164(in, "US")
		if err != nil || e164 != "+12025550123" {
			t.Errorf("NormalizeE164(%q, US) = %q, %v", in, e164, err)
		}
	}
	for _, in := range []string{"", "1025550123", "2021550123", "01712345678"} {
		if _, err := NormalizeUS(in); err == nil {
			t.Errorf("NormalizeUS(%q) should fail", in)
		}
	}
}
