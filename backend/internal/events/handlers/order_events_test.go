package handlers

import (
	"strings"
	"testing"
)

func TestOrderNeedsRider(t *testing.T) {
	cases := []struct {
		orderType string
		want      bool
	}{
		{"pickup", false},
		{"PICKUP", false},
		{"dine_in", false},
		{"DINE_IN", false},
		{"delivery", true},
		{"DELIVERY", true},
		{"scheduled", true},
		{"", true},
		{"unknown", true},
	}

	for _, c := range cases {
		if got := orderNeedsRider(c.orderType); got != c.want {
			t.Errorf("orderNeedsRider(%q) = %v; want %v", c.orderType, got, c.want)
		}
	}
}

func TestStatusNotificationText(t *testing.T) {
	t.Run("ready notifications", func(t *testing.T) {
		// pickup
		title, body := statusNotificationText("ready", "pickup", false, "101")
		if !strings.Contains(title, "খাবার প্রস্তুত") || !strings.Contains(body, "কাউন্টারে এসে") {
			t.Errorf("unexpected pickup ready text: %q / %q", title, body)
		}

		// dine_in
		title, body = statusNotificationText("ready", "dine_in", false, "102")
		if !strings.Contains(title, "খাবার প্রস্তুত") || !strings.Contains(body, "টেবিলে") {
			t.Errorf("unexpected dine_in ready text: %q / %q", title, body)
		}

		// delivery with rider
		title, body = statusNotificationText("ready", "delivery", true, "103")
		if !strings.Contains(title, "Food is ready") || !strings.Contains(body, "রেস্তোরাঁয় যাচ্ছেন") {
			t.Errorf("unexpected delivery with rider ready text: %q / %q", title, body)
		}

		// delivery without rider
		title, body = statusNotificationText("ready", "delivery", false, "104")
		if !strings.Contains(title, "খাবার তৈরি") || !strings.Contains(body, "রাইডার খুঁজছি") {
			t.Errorf("unexpected delivery without rider ready text: %q / %q", title, body)
		}
	})

	t.Run("delivered notifications", func(t *testing.T) {
		// pickup/dine_in
		title, body := statusNotificationText("delivered", "pickup", false, "201")
		if !strings.Contains(title, "সম্পন্ন! | Completed!") || !strings.Contains(body, "সম্পন্ন হয়েছে") {
			t.Errorf("unexpected pickup delivered text: %q / %q", title, body)
		}

		title, body = statusNotificationText("delivered", "dine_in", false, "202")
		if !strings.Contains(title, "সম্পন্ন! | Completed!") || !strings.Contains(body, "সম্পন্ন হয়েছে") {
			t.Errorf("unexpected dine_in delivered text: %q / %q", title, body)
		}

		// delivery
		title, body = statusNotificationText("delivered", "delivery", true, "203")
		if !strings.Contains(title, "ডেলিভারি সম্পন্ন") || !strings.Contains(body, "সফলভাবে ডেলিভারি হয়েছে") {
			t.Errorf("unexpected delivery delivered text: %q / %q", title, body)
		}
	})

	t.Run("confirmed and preparing", func(t *testing.T) {
		title, body := statusNotificationText("confirmed", "delivery", false, "301")
		if !strings.Contains(title, "Order Confirmed") || !strings.Contains(body, "গ্রহণ করেছে") {
			t.Errorf("unexpected confirmed text: %q / %q", title, body)
		}

		title, body = statusNotificationText("preparing", "delivery", false, "302")
		if !strings.Contains(title, "Preparing") || !strings.Contains(body, "প্রস্তুত হচ্ছে") {
			t.Errorf("unexpected preparing text: %q / %q", title, body)
		}
	})
}
