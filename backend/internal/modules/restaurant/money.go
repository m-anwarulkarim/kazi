package restaurant

import "math"

// restoFixToPaisa converts a BDT amount (as sent by the merchant UI, e.g. 19.99) to integer
// paisa. It ROUNDS: int64(19.99*100) would truncate to 1998 because 19.99*100 = 1998.9999….
// This is the ONLY BDT→paisa conversion allowed in this module.
func restoFixToPaisa(bdt float64) int64 {
	return int64(math.Round(bdt * 100))
}

// restoFixValidBDT reports whether v is a finite, non-negative amount below a sane ceiling
// (BDT 100,000,000) so it cannot overflow int64 paisa or sneak in NaN/Inf.
func restoFixValidBDT(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 100_000_000
}
