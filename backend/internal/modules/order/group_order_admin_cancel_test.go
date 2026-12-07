package order

import "testing"

func TestEvaluateGroupCancel(t *testing.T) {
	linked := func(status, payment string) *GroupLinkedOrder {
		return &GroupLinkedOrder{Status: status, PaymentStatus: payment, TotalAmount: 50000}
	}
	cases := []struct {
		name       string
		group      string
		linked     *GroupLinkedOrder
		allowed    bool
		block      string
		cancelsIt  bool
		needRefund bool
	}{
		{"open group without an order", "open", nil, true, "", false, false},
		{"locked group", "locked", nil, true, "", false, false},
		{"already cancelled", "cancelled", nil, false, GroupCancelAlreadyFinal, false, false},
		{"already completed", "completed", nil, false, GroupCancelAlreadyFinal, false, false},
		{"submitted, order still pending", "submitted", linked("pending", "pending"), true, "", true, false},
		{"submitted, order confirmed and paid", "submitted", linked("confirmed", "paid"), true, "", true, true},
		{"kitchen already cooking", "submitted", linked("preparing", "paid"), false, GroupCancelOrderInProgress, false, false},
		{"rider on the way", "submitted", linked("on_the_way", "pending"), false, GroupCancelOrderInProgress, false, false},
		{"delivered", "submitted", linked("delivered", "paid"), false, GroupCancelOrderInProgress, false, false},
		{"linked order already cancelled", "submitted", linked("cancelled", "pending"), true, "", false, false},
		{"linked order cancelled but money still held", "submitted", linked("cancelled", "paid"), true, "", false, true},
		{"linked order already refunded", "submitted", linked("refunded", "refunded"), true, "", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateGroupCancel(tc.group, tc.linked)
			if got.Allowed != tc.allowed || got.BlockReason != tc.block {
				t.Fatalf("allowed=%v block=%q, want %v %q", got.Allowed, got.BlockReason, tc.allowed, tc.block)
			}
			if got.CancelsLinkedOrder != tc.cancelsIt {
				t.Errorf("CancelsLinkedOrder=%v, want %v", got.CancelsLinkedOrder, tc.cancelsIt)
			}
			if got.RefundNeeded != tc.needRefund {
				t.Errorf("RefundNeeded=%v, want %v", got.RefundNeeded, tc.needRefund)
			}
		})
	}
}

func TestCleanCancelReason(t *testing.T) {
	if _, err := cleanCancelReason("  ab "); err == nil {
		t.Error("a reason shorter than 3 characters must be refused")
	}
	got, err := cleanCancelReason("  দোকান বন্ধ  ")
	if err != nil || got != "দোকান বন্ধ" {
		t.Errorf("got %q, %v", got, err)
	}
	long := make([]rune, 600)
	for i := range long {
		long[i] = 'ক'
	}
	if _, err := cleanCancelReason(string(long)); err == nil {
		t.Error("a reason longer than 500 characters must be refused")
	}
}
