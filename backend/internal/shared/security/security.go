package security

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// GenerateCryptoNumberE produces an unguessable cryptographically secure numeric string
// (e.g. 6-digit OTP, 4-digit PIN) and returns an error if the OS CSPRNG fails.
func GenerateCryptoNumberE(digits int) (string, error) {
	if digits <= 0 {
		digits = 6
	}
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("crypto/rand failed: %w", err)
	}
	format := fmt.Sprintf("%%0%dd", digits)
	return fmt.Sprintf(format, n.Int64()), nil
}

// GenerateCryptoNumber produces an unguessable cryptographically secure numeric string.
// Panics rather than falling back to a predictable constant if crypto/rand is broken.
func GenerateCryptoNumber(digits int) string {
	val, err := GenerateCryptoNumberE(digits)
	if err != nil {
		panic(err)
	}
	return val
}
