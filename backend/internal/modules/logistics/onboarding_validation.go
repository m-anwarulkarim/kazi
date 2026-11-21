package logistics

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/storageurl"
)

// Pure validators for the rider onboarding flow. Every failure is a bilingual, coded
// logisticsUserError so the UI can show field-level messages.

// dhakaZone is the calendar used for "is the licence still valid today".
var dhakaZone = time.FixedZone("Asia/Dhaka", 6*3600)

// allowedVehicleTypes mirrors the drivers.vehicle_type CHECK constraint.
var allowedVehicleTypes = map[string]bool{
	"bicycle": true, "motorcycle": true, "car": true, "van": true,
	"truck": true, "ev_bike": true, "ev_car": true,
}

// allowedDocTypes are the document slots of a rider application.
var allowedDocTypes = map[string]bool{
	"nid_front": true, "nid_back": true, "license": true, "vehicle_photo": true, "selfie": true,
}

var bnToASCIIDigits = map[rune]rune{
	'০': '0', '১': '1', '২': '2', '৩': '3', '৪': '4',
	'৫': '5', '৬': '6', '৭': '7', '৮': '8', '৯': '9',
}

func asciiDigits(raw string) string {
	var sb strings.Builder
	for _, r := range raw {
		if d, ok := bnToASCIIDigits[r]; ok {
			r = d
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

func allASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// validateVehicleType returns the normalised vehicle type or invalid_vehicle_type.
func validateVehicleType(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if !allowedVehicleTypes[v] {
		return "", newLogisticsUserErr(http.StatusBadRequest, "invalid_vehicle_type",
			"Vehicle type is not supported | যানবাহনের ধরন সমর্থিত নয়")
	}
	return v, nil
}

// normalizeNID strips spaces/dashes, converts Bengali digits and requires 10, 13 or 17 digits.
func normalizeNID(raw string) (string, error) {
	s := asciiDigits(strings.TrimSpace(raw))
	s = strings.NewReplacer(" ", "", "-", "").Replace(s)
	if !allASCIIDigits(s) || (len(s) != 10 && len(s) != 13 && len(s) != 17) {
		return "", newLogisticsUserErr(http.StatusBadRequest, "invalid_nid",
			"NID number must be 10, 13 or 17 digits | এনআইডি নম্বর ১০, ১৩ বা ১৭ সংখ্যার হতে হবে")
	}
	return s, nil
}

// normalizeVehicleNumber trims, upper-cases and collapses inner whitespace.
// A bicycle needs no plate; every motorised vehicle does.
func normalizeVehicleNumber(raw, vehicleType string) (string, error) {
	s := strings.ToUpper(strings.Join(strings.Fields(raw), " "))
	if s == "" && vehicleType == "bicycle" {
		return "", nil
	}
	if s == "" || len(s) > 30 {
		return "", newLogisticsUserErr(http.StatusBadRequest, "invalid_vehicle_number",
			"A valid vehicle registration number is required | সঠিক যানবাহন নিবন্ধন নম্বর আবশ্যক")
	}
	return s, nil
}

// parseLicenseExpiry parses YYYY-MM-DD and requires today (Asia/Dhaka) or later.
func parseLicenseExpiry(raw string, now time.Time) (*time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_license_expiry",
			"License expiry must be a date in YYYY-MM-DD format | লাইসেন্স মেয়াদ YYYY-MM-DD ফরম্যাটে দিন")
	}
	n := now.In(dhakaZone)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
	if d.Before(today) {
		return nil, newLogisticsUserErr(http.StatusBadRequest, "license_expired",
			"Your driving licence has expired | আপনার ড্রাইভিং লাইসেন্সের মেয়াদ শেষ হয়ে গেছে")
	}
	return &d, nil
}

// normalizeBDMobile returns the 11-digit local form (01XXXXXXXXX) or invalid_phone.
func normalizeBDMobile(raw string) (string, error) {
	s := asciiDigits(strings.TrimSpace(raw))
	s = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(s)
	s = strings.TrimPrefix(s, "+")
	switch {
	case strings.HasPrefix(s, "00880"):
		s = s[4:]
	case strings.HasPrefix(s, "8801"):
		s = s[2:]
	}
	if len(s) == 10 && strings.HasPrefix(s, "1") {
		s = "0" + s
	}
	if len(s) != 11 || !strings.HasPrefix(s, "01") || s[2] < '3' || s[2] > '9' || !allASCIIDigits(s) {
		return "", newLogisticsUserErr(http.StatusBadRequest, "invalid_phone",
			"A valid Bangladeshi mobile number is required on your account (01XXXXXXXXX) | আপনার অ্যাকাউন্টে সঠিক বাংলাদেশী মোবাইল নম্বর আবশ্যক (০১XXXXXXXXX)")
	}
	return s, nil
}

// validateDocType requires one of the known document slots.
func validateDocType(raw string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(raw))
	if !allowedDocTypes[t] {
		return "", newLogisticsUserErr(http.StatusBadRequest, "doc_type_invalid",
			"Unsupported document type | সমর্থিত নয় এমন ডকুমেন্ট টাইপ")
	}
	return t, nil
}

// validateFileURL accepts only files served from our own storage host (storageBase =
// STORAGE_PUBLIC_URL). See storageurl.Validate; an unknown base fails closed.
func validateFileURL(raw, storageBase string) (string, error) {
	u, err := storageurl.Validate(raw, storageBase)
	switch {
	case errors.Is(err, storageurl.ErrRequired):
		return "", newLogisticsUserErr(http.StatusBadRequest, "file_url_required", "File is required | ফাইল আবশ্যক")
	case err != nil:
		return "", newLogisticsUserErr(http.StatusBadRequest, "invalid_file_url",
			"The file must be uploaded through the app | ফাইলটি অ্যাপের মাধ্যমেই আপলোড করতে হবে")
	}
	return u, nil
}
