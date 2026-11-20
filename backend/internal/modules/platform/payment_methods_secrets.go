package platform

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/settingscrypt"
)

const paymentSettingsGroup = "payment-methods"

var paymentGateways = []string{"cod", "bkash", "nagad", "rocket", "sslcommerz", "wallet", "card"}

func isPaymentGateway(g string) bool {
	for _, x := range paymentGateways {
		if x == g {
			return true
		}
	}
	return false
}

// isSecretSettingKey reports whether a setting/field name holds a credential.
// app_key / store_id / public_key are identifiers, not secrets.
func isSecretSettingKey(k string) bool {
	l := strings.ToLower(k)
	if strings.HasSuffix(l, "_set") || strings.HasSuffix(l, "_last4") {
		return false
	}
	for _, frag := range []string{"secret", "password", "pass", "token", "private_key", "api_key", "username"} {
		if strings.Contains(l, frag) {
			return true
		}
	}
	return false
}

func secretLast4(plain string) string {
	r := []rune(plain)
	if len(r) < 8 {
		return ""
	}
	return string(r[len(r)-4:])
}

func isMaskedValue(s string) bool {
	t := strings.TrimSpace(s)
	// "••••5678" / "***…" placeholders (bullets or 3+ asterisks, optionally followed by last4)
	return t == "" || strings.HasPrefix(t, "•") || strings.HasPrefix(t, "·") || strings.HasPrefix(t, "***")
}

func strVal(v interface{}) string {
	s, _ := v.(string)
	return s
}

func isDerivedSecretKey(k string) bool {
	l := strings.ToLower(k)
	for _, suf := range []string{"_set", "_last4"} {
		if strings.HasSuffix(l, suf) && isSecretSettingKey(strings.TrimSuffix(l, suf)) {
			return true
		}
	}
	return false
}

// maskItem returns a copy of m with every secret replaced by <k>_set / <k>_last4.
func maskItem(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		switch {
		case k == "methods":
			if arr, ok := v.([]interface{}); ok {
				items := make([]interface{}, 0, len(arr))
				for _, it := range arr {
					if mm, ok := it.(map[string]interface{}); ok {
						items = append(items, maskItem(mm))
					} else {
						items = append(items, it)
					}
				}
				out[k] = items
			} else {
				out[k] = v
			}
		case isDerivedSecretKey(k):
			// never echo derived flags from storage
		case isSecretSettingKey(k):
			plain := settingscrypt.MustDecrypt(strVal(v))
			out[k+"_set"] = plain != ""
			out[k+"_last4"] = secretLast4(plain)
		default:
			out[k] = v
		}
	}
	return out
}

// prepareSecretsForSave encrypts incoming secrets and keeps the stored value when the
// incoming one is empty or masked. existing is the currently stored (still encrypted) group.
func prepareSecretsForSave(incoming, existing map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(incoming))
	for k, v := range incoming {
		switch {
		case isDerivedSecretKey(k):
			continue
		case k == "methods":
			arr, ok := v.([]interface{})
			if !ok {
				out[k] = v
				continue
			}
			old := map[string]map[string]interface{}{}
			if ex, ok := existing["methods"].([]interface{}); ok {
				for _, it := range ex {
					if mm, ok := it.(map[string]interface{}); ok {
						old[strVal(mm["id"])] = mm
					}
				}
			}
			items := make([]interface{}, 0, len(arr))
			for _, it := range arr {
				mm, ok := it.(map[string]interface{})
				if !ok {
					items = append(items, it)
					continue
				}
				prev := old[strVal(mm["id"])]
				cp := make(map[string]interface{}, len(mm))
				for fk, fv := range mm {
					if isDerivedSecretKey(fk) {
						continue
					}
					if isSecretSettingKey(fk) {
						s := strVal(fv)
						if isMaskedValue(s) {
							if prev != nil && strVal(prev[fk]) != "" {
								cp[fk] = prev[fk]
							} else {
								cp[fk] = ""
							}
							continue
						}
						enc, err := settingscrypt.Encrypt(s)
						if err != nil {
							enc = ""
						}
						cp[fk] = enc
						continue
					}
					cp[fk] = fv
				}
				items = append(items, cp)
			}
			out[k] = items
		case isSecretSettingKey(k):
			s := strVal(v)
			if isMaskedValue(s) {
				continue
			}
			enc, err := settingscrypt.Encrypt(s)
			if err != nil {
				continue
			}
			out[k] = enc
		default:
			out[k] = v
		}
	}
	return out
}

type settingChange struct {
	Field string      `json:"field"`
	Old   interface{} `json:"old"`
	New   interface{} `json:"new"`
}

// diffSettings lists changed flat fields. Secrets are reported only as "changed".
func diffSettings(old, next map[string]interface{}) []settingChange {
	var out []settingChange
	for k, nv := range next {
		if k == "methods" || isDerivedSecretKey(k) {
			continue
		}
		ov := old[k]
		if isSecretSettingKey(k) {
			if settingscrypt.MustDecrypt(strVal(ov)) != settingscrypt.MustDecrypt(strVal(nv)) {
				out = append(out, settingChange{Field: k, Old: "(hidden)", New: "changed"})
			}
			continue
		}
		if fmt.Sprint(ov) != fmt.Sprint(nv) {
			out = append(out, settingChange{Field: k, Old: ov, New: nv})
		}
	}
	return out
}

var methodEnabledKeys = []string{"cod_enabled", "wallet_enabled", "bkash_enabled", "nagad_enabled", "rocket_enabled", "sslcommerz_enabled"}

// leavesNoActiveMethod reports whether applying changes over current disables every method.
// A missing flag counts as enabled (the storefront default).
func leavesNoActiveMethod(current, changes map[string]interface{}) bool {
	for _, k := range methodEnabledKeys {
		v, has := changes[k]
		if !has {
			v, has = current[k]
		}
		b, isBool := v.(bool)
		if !has || !isBool || b {
			return false
		}
	}
	return true
}

func toInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
			return 0, false
		}
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}

var gatewayHostSuffix = map[string][]string{
	"bkash":      {".bka.sh"},
	"sslcommerz": {".sslcommerz.com"},
}

func validBaseURLForGateway(gw, raw string) bool {
	suffixes, restricted := gatewayHostSuffix[gw]
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return false
	}
	if !restricted {
		return true
	}
	host := strings.ToLower(u.Hostname())
	for _, s := range suffixes {
		if strings.HasSuffix(host, s) || host == strings.TrimPrefix(s, ".") {
			return true
		}
	}
	return false
}

var patchStringFields = map[string]bool{
	"store_id": true, "store_pass": true, "base_url": true, "app_key": true, "app_secret": true,
	"username": true, "password": true, "account_number": true, "instruction": true,
}

// normalizeGatewayInput validates a PATCH body and maps it to stored flat keys.
func normalizeGatewayInput(gw string, in map[string]interface{}) (map[string]interface{}, error) {
	if !isPaymentGateway(gw) {
		return nil, fmt.Errorf("অজানা গেটওয়ে | Unknown gateway %q", gw)
	}
	out := map[string]interface{}{}
	hasSandboxFlag := gw == "bkash" || gw == "sslcommerz"
	for f, v := range in {
		if isDerivedSecretKey(f) {
			continue
		}
		switch f {
		case "method_id":
			continue
		case "enabled":
			b, ok := v.(bool)
			if !ok {
				return nil, fmt.Errorf("enabled অবশ্যই true/false হতে হবে | enabled must be a boolean")
			}
			if gw == "card" {
				out["sslcommerz_enabled"] = b
			} else {
				out[gw+"_enabled"] = b
			}
		case "mode":
			s, _ := v.(string)
			if s != "sandbox" && s != "live" {
				return nil, fmt.Errorf("mode হবে sandbox বা live | mode must be 'sandbox' or 'live'")
			}
			out[gw+"_mode"] = s
			if hasSandboxFlag {
				out[gw+"_sandbox"] = s != "live"
			}
		case "sandbox":
			b, ok := v.(bool)
			if !ok {
				return nil, fmt.Errorf("sandbox অবশ্যই true/false হতে হবে | sandbox must be a boolean")
			}
			if hasSandboxFlag {
				out[gw+"_sandbox"] = b
				if b {
					out[gw+"_mode"] = "sandbox"
				} else {
					out[gw+"_mode"] = "live"
				}
			}
		case "min_amount", "max_amount", "sort_order":
			n, ok := toInt64(v)
			limit := int64(math.MaxInt32)
			if f == "sort_order" {
				limit = 1000
			}
			if !ok || n < 0 || n > limit {
				return nil, fmt.Errorf("%s একটি অঋণাত্মক পূর্ণসংখ্যা হতে হবে | %s must be a non-negative integer", f, f)
			}
			out[gw+"_"+f] = n
		case "fee_pct":
			n, ok := v.(float64)
			if !ok || n < 0 || n > 100 || math.IsNaN(n) {
				return nil, fmt.Errorf("fee_pct ০–১০০ এর মধ্যে হতে হবে | fee_pct must be between 0 and 100")
			}
			out[gw+"_fee_pct"] = n
		default:
			if !patchStringFields[f] {
				return nil, fmt.Errorf("অনুমোদিত নয় এমন ফিল্ড %q | field %q is not allowed", f, f)
			}
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("%s অবশ্যই টেক্সট হতে হবে | %s must be a string", f, f)
			}
			s = strings.TrimSpace(s)
			if f == "base_url" && !validBaseURLForGateway(gw, s) {
				return nil, fmt.Errorf("base_url অবৈধ বা অনুমোদিত ডোমেইনের বাইরে | base_url is invalid or not an allowed gateway domain")
			}
			if len(s) > 500 {
				return nil, fmt.Errorf("%s অনেক দীর্ঘ | %s is too long", f, f)
			}
			out[gw+"_"+f] = s
		}
	}
	if mn, ok1 := toInt64(out[gw+"_min_amount"]); ok1 {
		if mx, ok2 := toInt64(out[gw+"_max_amount"]); ok2 && mx > 0 && mn > mx {
			return nil, fmt.Errorf("সর্বনিম্ন অঙ্ক সর্বোচ্চের বেশি হতে পারে না | min_amount cannot exceed max_amount")
		}
	}
	return out, nil
}

func gatewayEnabled(cfg map[string]interface{}, gw string) bool {
	key := gw + "_enabled"
	if gw == "card" {
		key = "sslcommerz_enabled"
	}
	if b, ok := cfg[key].(bool); ok {
		return b
	}
	return true
}

func gatewayIsLive(cfg map[string]interface{}, gw string) bool {
	probe := gw
	if gw == "card" {
		probe = "sslcommerz"
	}
	if m, ok := cfg[probe+"_mode"].(string); ok && m != "" {
		return m == "live"
	}
	if b, ok := cfg[probe+"_sandbox"].(bool); ok {
		return !b
	}
	return false
}

// computeLiveFlags tells the storefront which online gateways may be offered:
// enabled AND live AND a successful connection test within the last 7 days.
func computeLiveFlags(cfg map[string]interface{}, now time.Time) map[string]bool {
	out := map[string]bool{}
	for _, gw := range []string{"bkash", "nagad", "rocket", "sslcommerz", "card"} {
		probe := gw
		if gw == "card" {
			probe = "sslcommerz"
		}
		ok := gatewayEnabled(cfg, gw) && gatewayIsLive(cfg, gw)
		if ok {
			ts, err := time.Parse(time.RFC3339, strVal(cfg[probe+"_last_test_ok_at"]))
			ok = err == nil && now.Sub(ts) <= 7*24*time.Hour && ts.Before(now.Add(time.Minute))
		}
		out[gw] = ok
	}
	return out
}
