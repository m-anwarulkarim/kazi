package calling

import "testing"

func TestVerifyBridgeSecret(t *testing.T) {
	if verifyBridgeSecret("", "") {
		t.Fatal("empty secret must fail")
	}
	if verifyBridgeSecret("wrong", "super-secret-token") {
		t.Fatal("mismatched secret must fail")
	}
	if !verifyBridgeSecret("super-secret-token", "super-secret-token") {
		t.Fatal("matching secret must pass")
	}
}

func TestExtractTrailingTenDigits(t *testing.T) {
	cases := map[string]string{
		"+880 1711-000000": "1711000000",
		"01711000000":      "1711000000",
		"+44 7700 900123":  "7700900123",
		"07700900123":      "7700900123",
	}
	for input, want := range cases {
		if got := extractTrailingTenDigits(input); got != want {
			t.Fatalf("extractTrailingTenDigits(%q) = %q, want %q", input, got, want)
		}
	}
}
