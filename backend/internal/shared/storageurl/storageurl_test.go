package storageurl

import (
	"errors"
	"testing"
)

const base = "https://files.example.test/media"

func TestValidateAcceptsOwnStorage(t *testing.T) {
	good := base + "/onboarding/a.jpg"
	for _, b := range []string{base, base + "/"} {
		got, err := Validate("  "+good+" ", b)
		if err != nil || got != good {
			t.Fatalf("Validate(%q) = %q, %v", b, got, err)
		}
	}
}

func TestValidateRejectsForeignOrUnsafeURLs(t *testing.T) {
	bad := []string{
		"https://evil.example.test/media/onboarding/a.jpg",
		"http://files.example.test/media/onboarding/a.jpg",
		"https://files.example.test/other/a.jpg",
		"https://files.example.test/media/../secret.jpg",
		"https://files.example.test.evil.test/media/a.jpg",
		"https://user:pw@files.example.test/media/a.jpg",
		"https://files.example.test/media/a\n.jpg",
		"javascript:alert(1)",
		"/media/onboarding/a.jpg",
	}
	for _, u := range bad {
		if _, err := Validate(u, base); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q must be ErrInvalid, got %v", u, err)
		}
	}
}

func TestValidateEmptyAndUnconfigured(t *testing.T) {
	if _, err := Validate("   ", base); !errors.Is(err, ErrRequired) {
		t.Errorf("empty url: %v", err)
	}
	if _, err := Validate(base+"/a.jpg", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("unconfigured storage must fail closed: %v", err)
	}
}
