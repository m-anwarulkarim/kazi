package order

import (
	"context"
	"math"
	"testing"

	"github.com/google/uuid"
)

func TestAddTipRejectsInvalidAmounts(t *testing.T) {
	svc := &orderService{}
	for _, amt := range []float64{0, -10, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := svc.AddTip(context.Background(), uuid.New(), uuid.New(), amt); err == nil {
			t.Fatalf("expected AddTip to reject invalid amount %v", amt)
		}
	}
}
