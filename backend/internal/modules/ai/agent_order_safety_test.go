package ai

import (
	"reflect"
	"testing"

	aicore "github.com/kazi/delivery-platform/internal/ai"
)

func TestMatchAllergens(t *testing.T) {
	cases := []struct {
		name          string
		product, user []string
		want          []string
	}{
		{"exact", []string{"peanut"}, []string{"peanut"}, []string{"peanut"}},
		{"case and space", []string{" Peanut "}, []string{"PEANUT"}, []string{"peanut"}},
		{"none", []string{"milk"}, []string{"egg"}, nil},
		{"empty product", nil, []string{"egg"}, nil},
		{"empty user", []string{"egg"}, nil, nil},
		{"multi sorted dedupe", []string{"soy", "egg", "soy"}, []string{"egg", "soy"}, []string{"egg", "soy"}},
	}
	for _, c := range cases {
		if got := matchAllergens(c.product, c.user); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestIsConfirmationStrict(t *testing.T) {
	yes := []string{"yes", "Yes!", "হ্যাঁ", "ok", "অর্ডার দাও", "ঠিক আছে", "go ahead", "confirm order", "okay.", "হ্যাঁ, কনফার্ম করো", "Yes, confirm order", "হ্যাঁ, অর্ডার কনফার্ম করো", "Yes, confirm the order", "yes please"}
	no := []string{"", "no", "না", "book a table for tomorrow", "ঠিক আছে কিন্তু বাদ দাও", "don't order", "ok but remove the drink please and add naan", "হাসপাতাল", "cancel", "দেখাও", "order", "অর্ডার", "the"}
	for _, m := range yes {
		if !isConfirmation(m) {
			t.Errorf("%q should confirm", m)
		}
	}
	for _, m := range no {
		if isConfirmation(m) {
			t.Errorf("%q must NOT confirm", m)
		}
	}
}

func TestIsRejection(t *testing.T) {
	for _, m := range []string{"না", "no", "cancel", "থাক", "বাতিল করো", "চাই না"} {
		if !isRejection(m) {
			t.Errorf("%q should reject", m)
		}
	}
	for _, m := range []string{"I know a good place near the station and I want pizza from there today", "ঠিক আছে", "yes"} {
		if isRejection(m) {
			t.Errorf("%q must not reject", m)
		}
	}
}

func TestCartFingerprintStable(t *testing.T) {
	a := &aicore.CartPreview{MerchantID: "m", Items: []aicore.OrderCartItem{{ProductID: "1", Quantity: 2}, {ProductID: "2", Quantity: 1}}}
	b := &aicore.CartPreview{MerchantID: "m", Items: []aicore.OrderCartItem{{ProductID: "2", Quantity: 1}, {ProductID: "1", Quantity: 2}}}
	c := &aicore.CartPreview{MerchantID: "m", Items: []aicore.OrderCartItem{{ProductID: "1", Quantity: 3}, {ProductID: "2", Quantity: 1}}}
	if cartFingerprint(a) != cartFingerprint(b) {
		t.Error("order of items must not matter")
	}
	if cartFingerprint(a) == cartFingerprint(c) {
		t.Error("quantity change must change fingerprint")
	}
}

func TestIsPositiveDietTag(t *testing.T) {
	if !isPositiveDietTag("halal") || !isPositiveDietTag("vegetarian") || isPositiveDietTag("spicy") {
		t.Fatal("diet tag classification wrong")
	}
}
