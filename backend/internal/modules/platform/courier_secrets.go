package platform

import (
	"strings"

	"github.com/kazi/delivery-platform/internal/settingscrypt"
)

const courierSettingsGroup = "courier"

var courierProviders = []string{"steadfast", "pathao", "redx", "paperfly", "ecourier", "inhouse"}

func isCourierProvider(p string) bool {
	l := strings.ToLower(strings.TrimSpace(p))
	for _, x := range courierProviders {
		if x == l {
			return true
		}
	}
	return false
}

// isCourierSecretKey reports whether a setting/field name holds sensitive credentials.
func isCourierSecretKey(k string) bool {
	l := strings.ToLower(k)
	if strings.HasSuffix(l, "_set") || strings.HasSuffix(l, "_last4") {
		return false
	}
	for _, frag := range []string{"secret", "password", "pass", "token", "private_key", "api_key", "client_secret"} {
		if strings.Contains(l, frag) {
			return true
		}
	}
	return false
}

func isDerivedCourierSecretKey(k string) bool {
	l := strings.ToLower(k)
	for _, suf := range []string{"_set", "_last4"} {
		if strings.HasSuffix(l, suf) && isCourierSecretKey(strings.TrimSuffix(l, suf)) {
			return true
		}
	}
	return false
}

// maskCourierItem returns a copy of m with every secret replaced by <k>_set / <k>_last4.
func maskCourierItem(m map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		switch {
		case k == "providers":
			if arr, ok := v.([]interface{}); ok {
				items := make([]interface{}, 0, len(arr))
				for _, it := range arr {
					if mm, ok := it.(map[string]interface{}); ok {
						items = append(items, maskCourierItem(mm))
					} else {
						items = append(items, it)
					}
				}
				out[k] = items
			} else {
				out[k] = v
			}
		case isDerivedCourierSecretKey(k):
			// never echo derived flags from storage
		case isCourierSecretKey(k):
			plain := settingscrypt.MustDecrypt(strVal(v))
			out[k+"_set"] = plain != ""
			out[k+"_last4"] = secretLast4(plain)
		default:
			out[k] = v
		}
	}
	return out
}

// prepareCourierSecretsForSave encrypts incoming secrets and preserves stored values when empty or masked.
func prepareCourierSecretsForSave(incoming, existing map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(incoming))
	for k, v := range incoming {
		switch {
		case isDerivedCourierSecretKey(k):
			continue
		case k == "providers":
			arr, ok := v.([]interface{})
			if !ok {
				out[k] = v
				continue
			}
			old := map[string]map[string]interface{}{}
			if ex, ok := existing["providers"].([]interface{}); ok {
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
					if isDerivedCourierSecretKey(fk) {
						continue
					}
					if isCourierSecretKey(fk) {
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
		case isCourierSecretKey(k):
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

func diffCourierSettings(existing, prepared map[string]interface{}) []settingChange {
	var changes []settingChange
	for k, v := range prepared {
		if k == "providers" {
			continue
		}
		if isCourierSecretKey(k) {
			continue
		}
		oldV, has := existing[k]
		if !has || oldV != v {
			changes = append(changes, settingChange{Field: k, Old: oldV, New: v})
		}
	}
	return changes
}
