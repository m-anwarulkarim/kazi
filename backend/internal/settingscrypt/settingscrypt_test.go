package settingscrypt

import (
	"strings"
	"testing"
)

func TestRoundTripAndIdempotent(t *testing.T) {
	Configure("", "unit-test-secret")
	enc, err := Encrypt("s3cr3t-value")
	if err != nil || !IsEncrypted(enc) {
		t.Fatalf("encrypt failed: %v %q", err, enc)
	}
	if strings.Contains(enc, "s3cr3t") {
		t.Fatal("ciphertext leaks plaintext")
	}
	again, _ := Encrypt(enc)
	if again != enc {
		t.Fatal("encrypting ciphertext must be a no-op (migration idempotency)")
	}
	plain, err := Decrypt(enc)
	if err != nil || plain != "s3cr3t-value" {
		t.Fatalf("decrypt mismatch: %v %q", err, plain)
	}
	if p, _ := Decrypt("legacy-plaintext"); p != "legacy-plaintext" {
		t.Fatal("legacy plaintext must pass through")
	}
}

func TestExplicitKeyAndWrongKey(t *testing.T) {
	Configure("00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff", "")
	enc, _ := Encrypt("abc")
	Configure("ffeeddccbbaa99887766554433221100ffeeddccbbaa99887766554433221100", "")
	if MustDecrypt(enc) != "" {
		t.Fatal("wrong key must not decrypt")
	}
	Configure("00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff", "")
	if MustDecrypt(enc) != "abc" {
		t.Fatal("right key must decrypt")
	}
}

func TestEmptyStaysEmpty(t *testing.T) {
	Configure("", "x")
	if e, _ := Encrypt(""); e != "" {
		t.Fatal("empty must stay empty")
	}
}
