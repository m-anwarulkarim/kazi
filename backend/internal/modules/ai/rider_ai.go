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
	Lat              float64          `json:"lat"`
	Lng              float64          `json:"lng"`
	CurrentLat       float64          `json:"current_lat,omitempty"`
	CurrentLng       float64          `json:"current_lng,omitempty"`
	VehicleType      string           `json:"vehicle_type"`
	Zones            []RiderZoneInput `json:"zones"`
	ActiveAddress    string           `json:"active_address,omitempty"`
	Destination      string           `json:"destination,omitempty"`
	PickupAddress    string           `json:"pickup_address,omitempty"`
	DistanceKm       float64          `json:"distance_km,omitempty"`
	EstimatedMinutes int              `json:"estimated_minutes,omitempty"`
	TrafficLevel     string           `json:"traffic_level,omitempty"`
	Language         string           `json:"language,omitempty"` // "en" or "bn"
}

type RiderRouteAdviceResponse struct {
	BestZone      string   `json:"best_zone"`
	Headline      string   `json:"headline"`
	Advice        string   `json:"advice"`
	Tips          []string `json:"tips"`
	PeakWindow    string   `json:"peak_window"`
	EstimatedGain string   `json:"estimated_gain"`
	ModelUsed     string   `json:"model_used"`
}

func (s *AIService) GetRiderRouteAdvice(ctx context.Context, req RiderRouteAdviceRequest) (*RiderRouteAdviceResponse, error) {
	start := time.Now()
	bstNow := time.Now().UTC().Add(6 * time.Hour)
	hour := bstNow.Hour()
	isBn := strings.EqualFold(strings.TrimSpace(req.Language), "bn")

	if req.Lat == 0 && req.CurrentLat != 0 {
		req.Lat = req.CurrentLat
	}
	if req.Lng == 0 && req.CurrentLng != 0 {
		req.Lng = req.CurrentLng
	}
	dest := strings.TrimSpace(req.ActiveAddress)
	if dest == "" {
		dest = strings.TrimSpace(req.Destination)
	}

	var peakWindow string
	if isBn {
		peakWindow = "রাত ৭:30 – ১০:30 (ডিনার পিক)"
		if hour >= 11 && hour < 15 {
			peakWindow = "দুপুর ১২:০০ – ৩:০০ (লাঞ্চ পিক)"
		} else if hour >= 15 && hour < 19 {
			peakWindow = "বিকাল ৪:30 – ৭:30 (ইভিনিং স্ন্যাকস পিক)"
		}
	} else {
		peakWindow = "7:30 PM – 10:30 PM (Dinner Peak)"
		if hour >= 11 && hour < 15 {
			peakWindow = "12:00 PM – 3:00 PM (Lunch Peak)"
		} else if hour >= 15 && hour < 19 {
			peakWindow = "4:30 PM – 7:30 PM (Evening Snacks Peak)"
		}
	}

	bestZone := dest
	bestScore := -1.0
	var topZone *RiderZoneInput
	for i := range req.Zones {
		z := &req.Zones[i]
		eff := (z.DemandScore * math.Max(z.SurgeMultiplier, 1.0)) / (z.DistanceKm + 1.0)
		if eff > bestScore {
			bestScore = eff
			bestZone = z.ZoneName
			topZone = z
		}
	}
	if bestZone == "" {
		if isBn {
			bestZone = "বর্তValue এলাকা"
		} else {
			bestZone = "Current Area"
		}
	}

	var headline string
	var tips []string
	var estGain string

	if isBn {
		estGain = "৳২৫০–৳৪০০ / ঘণ্টা"
		if topZone != nil && topZone.SurgeMultiplier >= 1.4 {
			estGain = fmt.Sprintf("৳৩৫০–৳৫৫০ / ঘণ্টা (%.2fx সার্জ)", topZone.SurgeMultiplier)
		}
		if dest != "" {
			headline = fmt.Sprintf("%s Destinationে দ্রুত পৌঁছাতে মূল সংযোগ সড়ক ও কম যানজটের রুট নিন।", dest)
			tips = []string{
				"Pickupের আগে whatচেন হ্যান্ডওভার পিন Ready রাখুন যাতে অপেক্ষার সময় কমে।",
				"গ্রাহকের কাছাকাছি পৌঁছালে কল করে Delivery ওপি Confirmed please।",
			}
			if req.TrafficLevel == "heavy" {
				tips = append([]string{"বর্তমানে ট্রাফিক বেশি — প্রধান মোড় এড়িয়ে সংযোগ সড়ক ও বাই-লেন ব্যবহার করুন।"}, tips...)
			}
		} else {
			headline = fmt.Sprintf("এখন %s জোনে orderের চাহিদা সবচেয়ে বেশি — দ্রুত Statusন নিন!", bestZone)
			tips = []string{
				fmt.Sprintf("%s এলাকায় rider কম থাকায় দ্রুত order অ্যাসাইন হওয়ার সম্ভাবনা বেশি।", bestZone),
				"মূল সড়কের জ্যাম এড়াতে গলির শর্টকাট ও orই-লেন ব্যবহার please।",
				"পিক আওয়ারে শিফট বুক করে রাখলে অগ্রাধিকার order ও বোনাস পাবেন।",
			}
		}
	} else {
		estGain = "৳250–৳400 / hr"
		if topZone != nil && topZone.SurgeMultiplier >= 1.4 {
			estGain = fmt.Sprintf("৳350–৳550 / hr (%.2fx surge)", topZone.SurgeMultiplier)
		}
		if dest != "" {
			headline = fmt.Sprintf("Take direct connector corridors toward %s to stay ahead of ETA.", dest)
			tips = []string{
				"Keep the 4-digit handover PIN ready at pickup to minimize wait time.",
				"Call the customer 2 minutes before arrival to verify drop-off landmark and OTP.",
			}
			if req.TrafficLevel == "heavy" {
				tips = append([]string{"Heavy congestion detected — bypass major junctions using inner connector lanes."}, tips...)
			}
		} else {
			headline = fmt.Sprintf("%s currently offers the strongest order demand near you.", bestZone)
			tips = []string{
				fmt.Sprintf("Position near %s for faster dispatch and lower idle wait time.", bestZone),
				"Use parallel connector streets during peak congestion windows.",
				"Book peak-hour shifts in advance to unlock priority dispatch bonuses.",
			}
		}
	}

	resp := &RiderRouteAdviceResponse{
		BestZone:      bestZone,
		Headline:      headline,
		Advice:        headline,
		PeakWindow:    peakWindow,
		EstimatedGain: estGain,
		Tips:          tips,
		ModelUsed:     "heuristic",
	}

	var zoneLines []string
	for i, z := range req.Zones {
		if i >= 4 {
			break
		}
		zoneLines = append(zoneLines, fmt.Sprintf("- %s: %d orders, %d drivers, %.2fx surge, %.1f km away",
			z.ZoneName, z.ActiveOrders, z.ActiveDrivers, z.SurgeMultiplier, z.DistanceKm))
	}
	userPrompt := fmt.Sprintf("BST Time: %02d:00 | Vehicle: %s | Dest: %s | Traffic: %s | Zones: %s",
		hour, req.VehicleType, dest, req.TrafficLevel, strings.Join(zoneLines, "; "))

	promptTok, outTok := 0, 0
	status := "fallback"
	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		langInstruction := "English"
		if isBn {
			langInstruction = "Bengali"
		}
		sysPrompt := fmt.Sprintf(`You are KAZI Rider AI Coach for delivery riders in Bangladesh.
Give 1 crisp %s headline (max 18 words) + 2 ultra-short practical %s tips (separated by newline, starting with "• ") for routing, traffic, and earnings. Do not use markdown bold.`, langInstruction, langInstruction)
		chatPrompt := fmt.Sprintf("BST Time: %02d:00\nVehicle: %s\nPickup: %s\nDestination: %s\nDistance: %.1f km\nETA: %d min\nTraffic: %s\nTop Zones:\n%s",
			hour, req.VehicleType, req.PickupAddress, dest, req.DistanceKm, req.EstimatedMinutes, req.TrafficLevel, strings.Join(zoneLines, "\n"))

		aiResp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: sysPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: chatPrompt}},
			MaxTokens:    180,
			Temperature:  0.4,
		})
		if err == nil && aiResp != nil && strings.TrimSpace(aiResp.Content) != "" {
			promptTok = aiResp.TokensUsed.PromptTokens
			outTok = aiResp.TokensUsed.CompletionTokens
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
				resp.Advice = cleanLines[0]
				if len(cleanLines) > 1 {
					resp.Tips = cleanLines[1:]
				}
				resp.ModelUsed = aiResp.Model
				status = "success"
			}
		} else if err != nil {
			status = "error"
		}
	}

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  "driver",
		Feature:   "rider_coach",
		Model:     resp.ModelUsed,
		Prompt:    userPrompt,
		Response:  resp.Headline,
		TokensIn:  promptTok,
		TokensOut: outTok,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    status,
		Note:      fmt.Sprintf("best_zone=%s", resp.BestZone),
	})

	return resp, nil
}
