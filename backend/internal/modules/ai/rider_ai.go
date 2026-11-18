package ai

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	aicore "github.com/kazi/delivery-platform/internal/ai"
)

// ── Rider AI Route & Earnings Advisor ────────────────────────────────

type RiderZoneInput struct {
	ZoneName        string  `json:"zone_name"`
	Lat             float64 `json:"lat"`
	Lng             float64 `json:"lng"`
	DemandScore     float64 `json:"demand_score"`
	ActiveOrders    int     `json:"active_orders"`
	ActiveDrivers   int     `json:"active_drivers"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	DistanceKm      float64 `json:"distance_km"`
}

type RiderRouteAdviceRequest struct {
	Lat           float64          `json:"lat"`
	Lng           float64          `json:"lng"`
	VehicleType   string           `json:"vehicle_type"`
	Zones         []RiderZoneInput `json:"zones"`
	ActiveAddress string           `json:"active_address,omitempty"`
}

type RiderRouteAdviceResponse struct {
	BestZone      string   `json:"best_zone"`
	Headline      string   `json:"headline"`
	Tips          []string `json:"tips"`
	PeakWindow    string   `json:"peak_window"`
	EstimatedGain string   `json:"estimated_gain"`
	ModelUsed     string   `json:"model_used"`
}

func (s *AIService) GetRiderRouteAdvice(ctx context.Context, req RiderRouteAdviceRequest) (*RiderRouteAdviceResponse, error) {
	start := time.Now()
	bstNow := time.Now().UTC().Add(6 * time.Hour)
	hour := bstNow.Hour()

	peakWindow := "রাত ৭:৩০ – ১০:৩০ (ডিনার পিক)"
	if hour >= 11 && hour < 15 {
		peakWindow = "দুপুর ১২:০০ – ৩:০০ (লাঞ্চ পিক)"
	} else if hour >= 15 && hour < 19 {
		peakWindow = "বিকাল ৪:৩০ – ৭:৩০ (ইভিনিং স্ন্যাকস পিক)"
	}

	bestZone := "ধানমন্ডি"
	bestScore := -1.0
	var topZone *RiderZoneInput
	for i := range req.Zones {
		z := &req.Zones[i]
		// Efficiency score = demand * surge / (distance + 1)
		eff := (z.DemandScore * math.Max(z.SurgeMultiplier, 1.0)) / (z.DistanceKm + 1.0)
		if eff > bestScore {
			bestScore = eff
			bestZone = z.ZoneName
			topZone = z
		}
	}

	estGain := "৳২৫০–৳৪০০ / ঘণ্টা"
	if topZone != nil && topZone.SurgeMultiplier >= 1.5 {
		estGain = fmt.Sprintf("৳৩৫০–৳৫৫০ / ঘণ্টা (%.1fx সার্জ)", topZone.SurgeMultiplier)
	}

	resp := &RiderRouteAdviceResponse{
		BestZone:      bestZone,
		Headline:      fmt.Sprintf("এখন %s জোনে অর্ডারের চাপ সবচেয়ে বেশি — দ্রুত অবস্থান নিন!", bestZone),
		PeakWindow:    peakWindow,
		EstimatedGain: estGain,
		Tips: []string{
			fmt.Sprintf("%s এলাকায় রাইডার কম থাকায় দ্রুত অর্ডার অ্যাসাইন হওয়ার সম্ভাবনা বেশি।", bestZone),
			"মূল সড়কের জ্যাম এড়াতে গলির শর্টকাট ও বাই-লেন ব্যবহার করুন।",
			"পিক আওয়ারে ব্যাচ ডেলিভারি গ্রহণ করলে প্রতি ট্রিপে ৩০% পর্যন্ত বেশি আয় হয়।",
		},
		ModelUsed: "heuristic",
	}

	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		var zoneLines []string
		for i, z := range req.Zones {
			if i >= 4 {
				break
			}
			zoneLines = append(zoneLines, fmt.Sprintf("- %s: %d orders, %d drivers, %.1fx surge, %.1f km away",
				z.ZoneName, z.ActiveOrders, z.ActiveDrivers, z.SurgeMultiplier, z.DistanceKm))
		}
		sysPrompt := `You are KAZI Rider AI Coach for Dhaka delivery riders.
Give 1 crisp Bengali headline (max 15 words) + 2 ultra-short practical Bengali tips (separated by newline, starting with "• ") to maximize earnings and beat Dhaka traffic right now. Do not use markdown bold.`
		userPrompt := fmt.Sprintf("BST Time: %02d:00\nVehicle: %s\nTop Zones:\n%s",
			hour, req.VehicleType, strings.Join(zoneLines, "\n"))

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: userPrompt}},
			MaxTokens:    160,
			Temperature:  0.5,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			lines := strings.Split(strings.TrimSpace(aiResp.Content), "\n")
			var cleanLines []string
			for _, l := range lines {
				l = strings.TrimSpace(l)
				if l != "" {
					cleanLines = append(cleanLines, strings.TrimPrefix(strings.TrimPrefix(l, "• "), "- "))
				}
			}
			if len(cleanLines) > 0 {
				resp.Headline = cleanLines[0]
				if len(cleanLines) > 1 {
					resp.Tips = cleanLines[1:]
				}
				resp.ModelUsed = aiResp.Model
			}
		}
	}

	s.Tracker().Record(aicore.AuditEvent{
		Feature:   "rider_coach",
		Model:     resp.ModelUsed,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    "success",
		Note:      fmt.Sprintf("best_zone=%s", resp.BestZone),
	})

	return resp, nil
}
