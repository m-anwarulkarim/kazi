package logistics

import (
	"context"
	"testing"
)

func TestLogisticsService_HeatmapAndDynamicETA(t *testing.T) {
	svc := NewLogisticsService(nil, nil, nil, nil)
	ctx := context.Background()

	t.Run("GetDemandHeatmap returns enriched Dhaka zones", func(t *testing.T) {
		points, err := svc.GetDemandHeatmap(ctx, nil)
		if err != nil {
			t.Fatalf("GetDemandHeatmap failed: %v", err)
		}
		if len(points) == 0 {
			t.Fatal("expected non-empty demand heatmap zones")
		}
		for _, pt := range points {
			if pt.ZoneName == "" {
				t.Fatalf("expected zone name on point: %+v", pt)
			}
			if pt.DemandLevel != "high" && pt.DemandLevel != "medium" && pt.DemandLevel != "low" {
				t.Fatalf("unexpected demand_level %q on point: %+v", pt.DemandLevel, pt)
			}
			if pt.SurgeMultiplier < 1.0 {
				t.Fatalf("expected surge multiplier >= 1.0, got %.2f", pt.SurgeMultiplier)
			}
			if pt.RecommendedAction == "" {
				t.Fatalf("expected recommended_action on point: %+v", pt)
			}
		}
	})

	t.Run("CalculateETA computes road distance and traffic metadata", func(t *testing.T) {
		// Dhanmondi 27 to Gulshan 2 (~6.7 km straight line)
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
		if eta.TrafficLevel == "" || eta.TrafficLabelBn == "" || eta.ArrivalTime == "" || eta.OptimalRouteHint == "" {
			t.Fatalf("expected complete traffic/route metadata, got: %+v", eta)
		}
	})
}
