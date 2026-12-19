package admin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ridePenaltyDBStub struct {
	AdminService
	db *gorm.DB
}

func (s ridePenaltyDBStub) GetDB() *gorm.DB { return s.db }

// unreachableHandler has a database that fails every query: nothing listens on port 1.
func unreachableHandler(t *testing.T) *AdminHandler {
	t.Helper()
	db, err := gorm.Open(
		postgres.Open("host=127.0.0.1 port=1 user=x dbname=x sslmode=disable connect_timeout=1"),
		&gorm.Config{DisableAutomaticPing: true, Logger: logger.Discard},
	)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return &AdminHandler{service: ridePenaltyDBStub{db: db}}
}

func TestGetRidePenaltySettingsReportsDatabaseFailure(t *testing.T) {
	rec := httptest.NewRecorder()
	unreachableHandler(t).GetRidePenaltySettings(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; defaults must not pass as saved settings: %s", rec.Code, rec.Body)
	}
}

func TestSaveRidePenaltySettingsReportsDatabaseFailure(t *testing.T) {
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"auto_assign_enabled":true}`)
	unreachableHandler(t).SaveRidePenaltySettings(rec, httptest.NewRequest(http.MethodPut, "/", body))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; a lost write must not report success: %s", rec.Code, rec.Body)
	}
}

func fakeReader(rows map[string]string) settingReader {
	return func(key string) (string, bool, error) {
		v, ok := rows[key]
		return v, ok, nil
	}
}

func TestReadRidePenaltySettingsUsesDefaultsOnlyForMissingRows(t *testing.T) {
	got, err := readRidePenaltySettings(fakeReader(map[string]string{"auto-assign.enabled": "true"}))
	if err != nil {
		t.Fatal(err)
	}
	if !got.AutoAssignEnabled || got.OfferTimeoutSeconds != 60 || got.TimeoutFineBDT != 20 || !got.RidesAutoAssign {
		t.Fatalf("unexpected settings: %+v", got)
	}
}

func TestReadRidePenaltySettingsKeepsFractionalFines(t *testing.T) {
	got, err := readRidePenaltySettings(fakeReader(map[string]string{"ride-penalty.timeout_fine_bdt": "7.5"}))
	if err != nil || got.TimeoutFineBDT != 7.5 {
		t.Fatalf("got %v, %v; want 7.5", got.TimeoutFineBDT, err)
	}
}

func TestReadRidePenaltySettingsReturnsReadErrorsAndCorruptValues(t *testing.T) {
	failing := func(key string) (string, bool, error) {
		if key == "auto-assign.enabled" {
			return "", false, fmt.Errorf("connection reset")
		}
		return "", false, nil
	}
	if _, err := readRidePenaltySettings(failing); err == nil {
		t.Fatal("a failed read must not become the default OFF")
	}
	for key, bad := range map[string]string{
		"auto-assign.enabled":                "maybe",
		"ride-penalty.offer_timeout_seconds": "sixty",
		"ride-penalty.cancel_fine_bdt":       "NaN",
	} {
		if _, err := readRidePenaltySettings(fakeReader(map[string]string{key: bad})); err == nil {
			t.Errorf("%s=%q must be reported, not replaced by a default", key, bad)
		}
	}
}

func TestRidePenaltySettingRowsStoreFractionsExactly(t *testing.T) {
	rows := map[string]string{}
	for _, r := range ridePenaltySettingRows(RidePenaltySettings{TimeoutFineBDT: 7.5, CancelFineBDT: 0.01, DeclineFineBDT: 20, AutoAssignEnabled: true}) {
		rows[r.key] = r.value
	}
	want := map[string]string{
		"ride-penalty.timeout_fine_bdt": "7.5",
		"ride-penalty.cancel_fine_bdt":  "0.01",
		"ride-penalty.decline_fine_bdt": "20",
		"auto-assign.enabled":           "true",
		"auto-assign.food_enabled":      "false",
	}
	for k, v := range want {
		if rows[k] != v {
			t.Errorf("%s = %q, want %q", k, rows[k], v)
		}
	}
	if len(rows) != 10 {
		t.Errorf("stores %d settings, want 10", len(rows))
	}
}

func TestSaveThenReadRoundTripsFractions(t *testing.T) {
	store := map[string]string{}
	for _, r := range ridePenaltySettingRows(RidePenaltySettings{TimeoutFineBDT: 12.25, CancelFineBDT: 50, DailyReset: true}) {
		store[r.key] = r.value
	}
	got, err := readRidePenaltySettings(fakeReader(store))
	if err != nil || got.TimeoutFineBDT != 12.25 || got.CancelFineBDT != 50 || !got.DailyReset {
		t.Fatalf("round trip lost data: %+v, %v", got, err)
	}
}
