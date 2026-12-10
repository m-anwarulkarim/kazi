package localize

import (
	"encoding/json"
	"strings"
)

// ContainsBengali returns true if s contains any rune in the Bengali Unicode block (U+0980..U+09FF).
func ContainsBengali(s string) bool {
	for _, r := range s {
		if r >= '\u0980' && r <= '\u09FF' {
			return true
		}
	}
	return false
}

// DetectLocale returns "bn" if s contains Bengali characters, otherwise "en".
func DetectLocale(s string) string {
	if ContainsBengali(s) {
		return "bn"
	}
	return "en"
}

// MergeTranslation merges existing translations JSONB, optional incoming translations JSONB,
// and canonical field values (auto-bucketed by detected script locale) into a valid JSON object.
func MergeTranslation(existing []byte, fields map[string]string, incoming json.RawMessage) []byte {
	result := make(map[string]map[string]string)

	mergeRaw := func(raw []byte) {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed == "" || trimmed == "null" || trimmed == "{}" {
			return
		}
		var parsed map[string]map[string]string
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return
		}
		for lang, kv := range parsed {
			lang = strings.ToLower(strings.TrimSpace(lang))
			if lang == "" || len(kv) == 0 {
				continue
			}
			if result[lang] == nil {
				result[lang] = make(map[string]string)
			}
			for k, v := range kv {
				k = strings.TrimSpace(k)
				v = strings.TrimSpace(v)
				if k != "" && v != "" {
					result[lang][k] = v
				}
			}
			if len(result[lang]) == 0 {
				delete(result, lang)
			}
		}
	}

	mergeRaw(existing)
	mergeRaw(incoming)

	for field, value := range fields {
		field = strings.TrimSpace(field)
		value = strings.TrimSpace(value)
		if field == "" || value == "" {
			continue
		}
		loc := DetectLocale(value)
		if result[loc] == nil {
			result[loc] = make(map[string]string)
		}
		result[loc][field] = value
	}

	if len(result) == 0 {
		return []byte("{}")
	}
	out, err := json.Marshal(result)
	if err != nil || len(out) == 0 {
		return []byte("{}")
	}
	return out
}

// ResolveBnField resolves the legacy *_bn column value from the primary text and any explicit *_bn override.
//   - If explicitBn is non-empty, returns explicitBn.
//   - If primaryValue contains Bengali characters, returns primaryValue.
//   - If isUpdate and primaryValue is non-empty, returns "" (clears stale mismatched *_bn).
//   - Otherwise returns "".
func ResolveBnField(primaryValue string, explicitBn string, currentBn string, isUpdate bool) string {
	_ = currentBn
	if eb := strings.TrimSpace(explicitBn); eb != "" {
		return eb
	}
	if pv := strings.TrimSpace(primaryValue); pv != "" {
		if ContainsBengali(pv) {
			return pv
		}
		if isUpdate {
			return ""
		}
	}
	return ""
}
