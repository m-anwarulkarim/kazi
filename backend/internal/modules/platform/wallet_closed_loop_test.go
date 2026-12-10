package platform

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// isClosedLoopWalletEnforced must default to closed-loop (true) unless BOTH the
// deployment env var and the country's own config explicitly opt into open-loop.
// These cases exercise every early-return branch without needing a real DB.

func TestIsClosedLoopWalletEnforced_DefaultsToClosedLoopWhenEnvUnset(t *testing.T) {
	t.Setenv("WALLET_ALLOW_OPEN_LOOP", "")
	countryID := uuid.New()
	if !isClosedLoopWalletEnforced(context.Background(), nil, &countryID) {
		t.Fatal("expected closed-loop to be enforced when WALLET_ALLOW_OPEN_LOOP is unset")
	}
}

func TestIsClosedLoopWalletEnforced_ClosedLoopWhenCountryIDNil(t *testing.T) {
	t.Setenv("WALLET_ALLOW_OPEN_LOOP", "true")
	if !isClosedLoopWalletEnforced(context.Background(), nil, nil) {
		t.Fatal("expected closed-loop to be enforced when the country cannot be resolved")
	}
}

func TestIsClosedLoopWalletEnforced_ClosedLoopWhenDBNil(t *testing.T) {
	t.Setenv("WALLET_ALLOW_OPEN_LOOP", "true")
	countryID := uuid.New()
	if !isClosedLoopWalletEnforced(context.Background(), nil, &countryID) {
		t.Fatal("expected closed-loop to be enforced when the db handle is unavailable")
	}
}

func TestIsClosedLoopWalletEnforced_EnvFalseStillEnforcesEvenWithoutDB(t *testing.T) {
	t.Setenv("WALLET_ALLOW_OPEN_LOOP", "false")
	countryID := uuid.New()
	if !isClosedLoopWalletEnforced(context.Background(), nil, &countryID) {
		t.Fatal("expected closed-loop to be enforced when WALLET_ALLOW_OPEN_LOOP=false")
	}
}

func TestClosedLoopWalletMessage_IsExactSpecText(t *testing.T) {
	const want = "Base wallet operates in closed-loop mode: funds can only be used for KAZI platform purchases or withdrawn to your verified linked payout account."
	if closedLoopWalletMessage != want {
		t.Fatalf("closedLoopWalletMessage changed:\n got:  %q\n want: %q", closedLoopWalletMessage, want)
	}
}

