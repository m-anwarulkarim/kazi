// Package storageurl validates that a file URL points at our own object storage.
//
// Onboarding documents are uploaded through POST /upload first; the API then stores only the
// resulting URL. Accepting any URL would let an applicant plant an arbitrary external link that
// admins (and the applicant's own page) later render as an image.
package storageurl

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

var (
	// ErrRequired is returned for an empty URL.
	ErrRequired = errors.New("file url required")
	// ErrInvalid is returned for a URL outside the configured storage base.
	ErrInvalid = errors.New("file url not under storage")
)

// maxLen bounds the stored URL.
const maxLen = 2048

// Validate returns the trimmed URL when it lives under storageBase (STORAGE_PUBLIC_URL):
// same scheme and host, path inside the base path, no credentials, no traversal.
// When storageBase is empty nothing is accepted, so the check can never silently fail open.
func Validate(raw, storageBase string) (string, error) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", ErrRequired
	}
	base := strings.TrimRight(strings.TrimSpace(storageBase), "/")
	if base == "" || len(u) > maxLen || strings.IndexFunc(u, unicode.IsControl) >= 0 {
		return "", ErrInvalid
	}
	parsed, err := url.Parse(u)
	baseParsed, berr := url.Parse(base)
	if err != nil || berr != nil || parsed.Host == "" || parsed.User != nil ||
		!strings.EqualFold(parsed.Scheme, baseParsed.Scheme) || !strings.EqualFold(parsed.Host, baseParsed.Host) {
		return "", ErrInvalid
	}
	prefix := strings.TrimRight(baseParsed.Path, "/") + "/"
	if !strings.HasPrefix(parsed.Path, prefix) || strings.Contains(parsed.Path, "..") {
		return "", ErrInvalid
	}
	return u, nil
}
