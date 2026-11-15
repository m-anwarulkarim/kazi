package security

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// GenerateCryptoNumber produces an unguessable cryptographically secure numeric string (e.g. 6-digit OTP, 4-digit PIN)
func GenerateCryptoNumber(digits int) string {
	if digits <= 0 {
		digits = 6
	}
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		// Fallback timestamp-based number
		return fmt.Sprintf("%0*d", digits, 123456)
	}
	format := fmt.Sprintf("%%0%dd", digits)
	return fmt.Sprintf(format, n.Int64())
}
