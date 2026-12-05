package platform

import (
	"strings"
	"testing"
)

func TestRelevanceCondBindsEveryPlaceholder(t *testing.T) {
	for service, rule := range defaultRelevance {
		cond, args := rule.cond()
		if got := strings.Count(cond, "?"); got != len(args) {
			t.Errorf("%s: %d placeholders, %d args", service, got, len(args))
		}
		if !strings.Contains(cond, rule.signal) {
			t.Errorf("%s: secondary stores must be gated by the product signal", service)
		}
	}
}

func TestRelevancePrimaryTypesNeverNeedTheSignal(t *testing.T) {
	r := defaultRelevance["food"]
	if !r.isPrimary("Restaurant") || !r.isPrimary("cloud_kitchen") {
		t.Error("restaurants and cloud kitchens are primary for food")
	}
	if r.isPrimary("retail") || r.isPrimary("pharmacy") {
		t.Error("retail and pharmacy are not primary for food")
	}
	if !defaultRelevance["pharmacy"].isPrimary("pharmacy") {
		t.Error("pharmacy is primary for the pharmacy service")
	}
}

func TestRelevanceWithoutSecondaryTypesIsPrimaryOnly(t *testing.T) {
	cond, args := relevanceRule{Primary: []string{"pharmacy"}}.cond()
	if strings.Count(cond, "?") != 1 || len(args) != 1 {
		t.Errorf("primary-only rule should bind one list, got %q with %d args", cond, len(args))
	}
}
