package logistics

import (
	"context"
	"testing"
)

func TestLogisticsService_HeatmapAndDynamicETA(t *testing.T) {
	svc := NewLogisticsService(nil, nil, nil, nil)
	ctx := context.Background()

	t.Run("GetDemandHeatmap returns empty slice without fabricated data when repo is nil", func(t *testing.T) {
		points, err := svc.GetDemandHeatmap(ctx, nil)
		if err != nil {
			t.Fatalf("GetDemandHeatmap failed: %v", err)
		}
		if len(points) != 0 {
			t.Fatalf("expected 0 fabricated zones when repo is nil, got %d", len(points))
		}
	})

	t.Run("enrichHeatmapPoint produces bilingual demand guidance", func(t *testing.T) {
		pt := HeatmapPoint{
			ZoneName:        "Dhanmondi",
			Latitude:        23.745,
			Longitude:       90.375,
			ActiveOrders:    6,
			ActiveDrivers:   2,
			DemandScore:     78.4,
			SurgeMultiplier: 1.4,
		}
		enrichHeatmapPoint(&pt)
		if pt.DemandLevel != "high" {
			t.Fatalf("expected high demand level, got %q", pt.DemandLevel)
		}
		if !pt.IsSurgeActive {
			t.Fatal("expected IsSurgeActive to be true for 1.4x surge")
		}
		if pt.RecommendedAction == "" || pt.RecommendedActionBn == "" {
			t.Fatalf("expected bilingual recommended actions, got en=%q bn=%q", pt.RecommendedAction, pt.RecommendedActionBn)
		}
	})

	t.Run("CalculateETA computes road distance and bilingual traffic metadata", func(t *testing.T) {
		eta, err := svc.CalculateETA(ctx, 23.7461, 90.3742, 23.7949, 90.4143)
		if err != nil {
			t.Fatalf("CalculateETA failed: %v", err)
		}
		if eta.DistanceKm <= 0 {
			t.Fatalf("expected positive distance, got %.2f", eta.DistanceKm)
		}
		if eta.RoadDistanceKm <= eta.DistanceKm {
			t.Fatalf("expected road_distance_km (%.2f) > straight distance_km (%.2f)", eta.RoadDistanceKm, eta.DistanceKm)
		}
		if eta.EstimatedMinutes < 4 {
			t.Fatalf("expected estimated minutes >= 4, got %d", eta.EstimatedMinutes)
		}
		if eta.SurgeMultiplier != 1.0 {
			t.Fatalf("expected 1.0 surge multiplier without active DB surge_zones, got %.2f", eta.SurgeMultiplier)
		}
		if eta.TrafficLevel == "" || eta.TrafficLabel == "" || eta.TrafficLabelBn == "" ||
			eta.ArrivalTime == "" || eta.OptimalRouteHint == "" || eta.OptimalRouteHintBn == "" {
			t.Fatalf("expected complete bilingual traffic/route metadata, got: %+v", eta)
		}
	})
}
