package platform

import "testing"

func TestComputeAdEventBillingCPM(t *testing.T) {
	// 1. CPM MUST NOT bill on clicks (fixes CPM double-billing bug)
	cost, perEvent, nextAccum := ComputeAdEventBilling("cpm", "click", 5000, 1, 0)
	if cost != 0 || perEvent != 0 || nextAccum != 0 {
		t.Fatalf("CPM click must bill 0, got cost=%d perEvent=%d accum=%d", cost, perEvent, nextAccum)
	}

	// 2. Sub-1000 paisa CPM bid (500 paisa per 1,000 impressions) accumulates exact milli-paisa with zero rounding overcharge
	var totalPaid int64
	var accum int64
	for i := 0; i < 1000; i++ {
		c, _, n := ComputeAdEventBilling("cpm", "impression", 500, 1, accum)
		totalPaid += c
		accum = n
	}
	if totalPaid != 500 || accum != 0 {
		t.Fatalf("1000 impressions at 500 CPM should total 500 paisa (accum 0), got total=%d accum=%d", totalPaid, accum)
	}
}

func TestComputeAdEventBillingCPCAndCPA(t *testing.T) {
	// CPC bills ONLY on clicks
	if cost, _, _ := ComputeAdEventBilling("cpc", "impression", 1200, 5, 0); cost != 0 {
		t.Fatalf("CPC impression must bill 0, got %d", cost)
	}
	if cost, per, _ := ComputeAdEventBilling("cpc", "click", 1200, 2, 0); cost != 2400 || per != 1200 {
		t.Fatalf("CPC 2 clicks at 1200 = (2400, 1200), got (%d, %d)", cost, per)
	}

	// CPA bills ONLY on verified conversions
	if cost, _, _ := ComputeAdEventBilling("cpa", "click", 3500, 1, 0); cost != 0 {
		t.Fatalf("CPA click must bill 0, got %d", cost)
	}
	if cost, per, _ := ComputeAdEventBilling("cpa", "conversion", 3500, 1, 0); cost != 3500 || per != 3500 {
		t.Fatalf("CPA conversion at 3500 = (3500, 3500), got (%d, %d)", cost, per)
	}
}

func TestComputeUnspentEscrowRefund(t *testing.T) {
	cases := []struct {
		name            string
		locked          int64
		spent           int64
		alreadyRefunded int64
		want            int64
	}{
		{"full refund on immediate reject", 300000, 0, 0, 300000},
		{"partial refund after partial spend", 300000, 125000, 0, 175000},
		{"zero refund when already refunded", 300000, 125000, 175000, 0},
		{"zero refund when fully exhausted", 300000, 310000, 0, 0},
		{"zero refund for admin house ad with no lock", 0, 50000, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeUnspentEscrowRefund(tc.locked, tc.spent, tc.alreadyRefunded); got != tc.want {
				t.Fatalf("ComputeUnspentEscrowRefund(%d,%d,%d) = %d, want %d",
					tc.locked, tc.spent, tc.alreadyRefunded, got, tc.want)
			}
		})
	}
}
