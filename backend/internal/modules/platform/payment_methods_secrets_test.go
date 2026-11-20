package platform

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/kazi/delivery-platform/internal/settingscrypt"
)

func init() { settingscrypt.Configure("", "platform-test-secret") }

func mustEnc(t *testing.T, s string) string {
	t.Helper()
	e, err := settingscrypt.Encrypt(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestMaskNeverLeaksSecrets(t *testing.T) {
	stored := map[string]interface{}{
		"bkash_enabled":         true,
		"bkash_app_key":         "KEY-PUBLIC",
		"bkash_app_secret":      mustEnc(t, "super-secret-12345678"),
		"bkash_username":        "legacy-plain-user-9999",
		"sslcommerz_store_pass": "qwerty-plain-pass",
		"sslcommerz_store_id":   "testbox",
		"methods": []interface{}{
			map[string]interface{}{"id": "bkash", "app_secret": mustEnc(t, "nested-secret-98765432"), "password": "nested-pass-xyz-123", "store_id": "x", "private_key": "pk-material-1234"},
		},
	}
	out := maskItem(stored)
	raw, _ := json.Marshal(out)
	for _, leak := range []string{"super-secret", "legacy-plain-user", "qwerty-plain-pass", "nested-secret", "nested-pass", "pk-material", "enc:v1:"} {
		if strings.Contains(string(raw), leak) {
			t.Fatalf("masked output leaks %q: %s", leak, raw)
		}
	}
	if out["bkash_app_secret_set"] != true || out["bkash_app_secret_last4"] != "5678" {
		t.Fatalf("expected set+last4, got %v %v", out["bkash_app_secret_set"], out["bkash_app_secret_last4"])
	}
	if out["sslcommerz_store_pass_set"] != true || out["sslcommerz_store_pass_last4"] != "pass" {
		t.Fatalf("store pass flags wrong: %v", out)
	}
	if out["bkash_app_key"] != "KEY-PUBLIC" || out["sslcommerz_store_id"] != "testbox" {
		t.Fatal("non-secret fields must still be returned")
	}
	if _, has := out["bkash_app_secret"]; has {
		t.Fatal("secret key itself must be absent")
	}
}

func TestShortSecretHasNoLast4(t *testing.T) {
	out := maskItem(map[string]interface{}{"x_password": mustEnc(t, "abc123")})
	if out["x_password_last4"] != "" || out["x_password_set"] != true {
		t.Fatalf("short secrets must not reveal characters: %v", out)
	}
}

func TestPrepareSecretsKeepsOrEncrypts(t *testing.T) {
	existing := map[string]interface{}{
		"bkash_app_secret": mustEnc(t, "old-secret-value-1"),
		"methods": []interface{}{
			map[string]interface{}{"id": "bkash", "app_secret": mustEnc(t, "old-nested-secret-2")},
		},
	}
	in := map[string]interface{}{
		"bkash_app_secret":      "••••5678",
		"bkash_password":        "brand-new-password-xyz",
		"bkash_app_secret_set":  true,
		"sslcommerz_store_pass": "",
		"sslcommerz_store_id":   "newstore",
		"methods": []interface{}{
			map[string]interface{}{"id": "bkash", "app_secret": "", "password": "typed-new-nested-pw", "app_secret_last4": "x"},
		},
	}
	out := prepareSecretsForSave(in, existing)
	if _, has := out["bkash_app_secret"]; has {
		t.Fatal("masked secret must be left unchanged (key omitted from the write)")
	}
	if _, has := out["sslcommerz_store_pass"]; has {
		t.Fatal("empty secret must be left unchanged")
	}
	if _, has := out["bkash_app_secret_set"]; has {
		t.Fatal("derived flags must never be written")
	}
	pw := strVal(out["bkash_password"])
	if !settingscrypt.IsEncrypted(pw) || settingscrypt.MustDecrypt(pw) != "brand-new-password-xyz" {
		t.Fatalf("new secret must be stored encrypted, got %q", pw)
	}
	if out["sslcommerz_store_id"] != "newstore" {
		t.Fatal("non-secret must pass through")
	}
	m := out["methods"].([]interface{})[0].(map[string]interface{})
	if settingscrypt.MustDecrypt(strVal(m["app_secret"])) != "old-nested-secret-2" {
		t.Fatalf("empty nested secret must keep the stored one, got %v", m["app_secret"])
	}
	if settingscrypt.MustDecrypt(strVal(m["password"])) != "typed-new-nested-pw" {
		t.Fatal("new nested secret must be encrypted")
	}
	if _, has := m["app_secret_last4"]; has {
		t.Fatal("derived nested flags must be dropped")
	}
}

func TestDiffNeverShowsSecretValues(t *testing.T) {
	old := map[string]interface{}{"bkash_app_secret": mustEnc(t, "aaaa-old-secret"), "cod_enabled": true}
	next := map[string]interface{}{"bkash_app_secret": mustEnc(t, "bbbb-new-secret"), "cod_enabled": false}
	raw, _ := json.Marshal(diffSettings(old, next))
	if strings.Contains(string(raw), "secret") && strings.Contains(string(raw), "aaaa") || strings.Contains(string(raw), "bbbb") {
		t.Fatalf("audit diff leaks secret: %s", raw)
	}
	if !strings.Contains(string(raw), `"changed"`) || !strings.Contains(string(raw), "cod_enabled") {
		t.Fatalf("diff incomplete: %s", raw)
	}
	same := diffSettings(old, old)
	if len(same) != 0 {
		t.Fatalf("no change must yield no entries: %v", same)
	}
}

func TestLastMethodGuard(t *testing.T) {
	current := map[string]interface{}{"cod_enabled": true, "bkash_enabled": false, "nagad_enabled": false, "rocket_enabled": false, "sslcommerz_enabled": false, "wallet_enabled": false}
	if !leavesNoActiveMethod(current, map[string]interface{}{"cod_enabled": false}) {
		t.Fatal("disabling the only active method must be refused")
	}
	if leavesNoActiveMethod(current, map[string]interface{}{"cod_enabled": false, "wallet_enabled": true}) {
		t.Fatal("another method enabled in the same change is fine")
	}
	if leavesNoActiveMethod(map[string]interface{}{}, map[string]interface{}{"cod_enabled": false}) {
		t.Fatal("unset flags default to enabled")
	}
}

func TestNormalizeGatewayInput(t *testing.T) {
	out, err := normalizeGatewayInput("bkash", map[string]interface{}{"mode": "live", "min_amount": float64(5000), "max_amount": float64(100000), "fee_pct": 1.5, "sort_order": float64(2), "enabled": true})
	if err != nil {
		t.Fatal(err)
	}
	if out["bkash_sandbox"] != false || out["bkash_mode"] != "live" || out["bkash_min_amount"] != int64(5000) || out["bkash_fee_pct"] != 1.5 {
		t.Fatalf("mapping wrong: %v", out)
	}
	if o, _ := normalizeGatewayInput("card", map[string]interface{}{"enabled": false}); o["sslcommerz_enabled"] != false {
		t.Fatal("card enabled follows the sslcommerz flag")
	}
	bad := []map[string]interface{}{
		{"mode": "prod"}, {"min_amount": float64(-1)}, {"min_amount": 10.5}, {"fee_pct": float64(120)},
		{"enabled": "yes"}, {"evil": "x"}, {"min_amount": float64(900), "max_amount": float64(100)},
		{"base_url": "http://sandbox.sslcommerz.com"}, {"base_url": "https://evil.example.com"},
	}
	for i, b := range bad {
		if _, err := normalizeGatewayInput("sslcommerz", b); err == nil {
			t.Fatalf("case %d should be rejected: %v", i, b)
		}
	}
	if _, err := normalizeGatewayInput("bitcoin", map[string]interface{}{}); err == nil {
		t.Fatal("unknown gateway must be rejected")
	}
	if _, err := normalizeGatewayInput("sslcommerz", map[string]interface{}{"base_url": "https://securepay.sslcommerz.com"}); err != nil {
		t.Fatalf("official domain must be allowed: %v", err)
	}
}

func TestComputeLiveFlags(t *testing.T) {
	now := time.Now().UTC()
	fresh := now.Add(-24 * time.Hour).Format(time.RFC3339)
	stale := now.Add(-10 * 24 * time.Hour).Format(time.RFC3339)
	cfg := map[string]interface{}{
		"bkash_enabled": true, "bkash_mode": "live", "bkash_last_test_ok_at": fresh,
		"sslcommerz_enabled": true, "sslcommerz_sandbox": false, "sslcommerz_last_test_ok_at": stale,
		"nagad_enabled": true, "nagad_mode": "live",
	}
	got := computeLiveFlags(cfg, now)
	if !got["bkash"] {
		t.Fatal("enabled+live+fresh test must be live")
	}
	if got["sslcommerz"] || got["card"] {
		t.Fatal("a stale test must not count (and card follows sslcommerz)")
	}
	if got["nagad"] || got["rocket"] {
		t.Fatal("no test => not live")
	}
	cfg["bkash_enabled"] = false
	if computeLiveFlags(cfg, now)["bkash"] {
		t.Fatal("disabled must not be live")
	}
	cfg["bkash_enabled"] = true
	cfg["bkash_mode"] = "sandbox"
	if computeLiveFlags(cfg, now)["bkash"] {
		t.Fatal("sandbox must not be live")
	}
}

func TestSanitizePaymentSettingValue(t *testing.T) {
	blob := `[{"id":"bkash","app_secret":"plain-secret-123456","store_id":"s"}]`
	out := sanitizePaymentSettingValue("methods", blob)
	if strings.Contains(out, "plain-secret") || !strings.Contains(out, "app_secret_set") {
		t.Fatalf("methods blob not sanitized: %s", out)
	}
	if sanitizePaymentSettingValue("sslcommerz_store_pass", `"qwerty"`) != `""` {
		t.Fatal("secret value must be blanked")
	}
	if sanitizePaymentSettingValue("cod_enabled", "true") != "true" {
		t.Fatal("non-secret must pass through")
	}
}
