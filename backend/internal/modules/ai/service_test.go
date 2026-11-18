package ai

import (
	"context"
	"strings"
	"testing"
	"time"

	aicore "github.com/kazi/delivery-platform/internal/ai"
)

func TestAIService_Operations(t *testing.T) {
	mockProvider := aicore.NewMockProvider()
	cache := aicore.NewAICache(nil, 1*time.Hour)
	limiter := aicore.NewAIRateLimiter(nil, 15)

	svc := NewAIServiceWithProvider(nil, mockProvider, cache, limiter)
	ctx := context.Background()

	t.Run("translate", func(t *testing.T) {
		res, err := svc.Translate(ctx, "Hello world", "en", "bn")
		if err != nil {
			t.Fatalf("translate failed: %v", err)
		}
		if !strings.Contains(res, "Hello world") {
			t.Fatalf("expected translated text to contain original words: %s", res)
		}
	})

	t.Run("summarize", func(t *testing.T) {
		res, err := svc.Summarize(ctx, "Great food, arrived hot and on time. Delivery boy was polite.", 50)
		if err != nil {
			t.Fatalf("summarize failed: %v", err)
		}
		if len(res) == 0 {
			t.Fatal("expected summary result")
		}
	})

	t.Run("generate content", func(t *testing.T) {
		res, err := svc.GenerateContent(ctx, "হান্ডি বিরিয়ানি", "")
		if err != nil {
			t.Fatalf("generate content failed: %v", err)
		}
		if len(res) == 0 {
			t.Fatal("expected generated content")
		}
	})

	t.Run("nlp search", func(t *testing.T) {
		res, err := svc.NLPSearch(ctx, "কম তেলের কাচ্চি বিরিয়ানি", 23.75, 90.38)
		if err != nil {
			t.Fatalf("nlp search failed: %v", err)
		}
		if res.Intent.CleanQuery == "" {
			t.Fatal("expected non-empty clean query")
		}
	})

	t.Run("support chat", func(t *testing.T) {
		res, err := svc.HandleSupportChat(ctx, [16]byte{}, "আমার অর্ডার কখন আসবে?", "bn")
		if err != nil {
			t.Fatalf("support chat failed: %v", err)
		}
		if res.Reply == "" {
			t.Fatal("expected non-empty support reply")
		}
		if len(res.Suggestions) == 0 {
			t.Fatal("expected support suggestions")
		}
	})

	t.Run("support chat ticket escalation", func(t *testing.T) {
		res, err := svc.HandleSupportChat(ctx, [16]byte{}, "আমি সাপোর্ট টিকিট খুলতে চাই", "bn")
		if err != nil {
			t.Fatalf("support chat failed: %v", err)
		}
		if res.Action == nil || res.Action.Type != "create_ticket" {
			t.Fatal("expected create_ticket action on ticket intent")
		}
	})

	t.Run("merchant menu description generation", func(t *testing.T) {
		res, err := svc.GenerateMenuDescription(ctx, MenuGenRequest{
			ItemName:   "কাচ্চি বিরিয়ানি",
			FoodType:   "NON_VEG",
			SpicyLevel: "medium",
			Price:      380,
			Language:   "bn",
		})
		if err != nil {
			t.Fatalf("menu gen failed: %v", err)
		}
		if res.Description == "" || !strings.Contains(res.Description, "কাচ্চি বিরিয়ানি") {
			t.Fatalf("expected Bengali description containing item name, got: %s", res.Description)
		}
		if len(res.SuggestedTags) == 0 {
			t.Fatal("expected suggested tags")
		}
	})

	t.Run("merchant copilot advice", func(t *testing.T) {
		res, err := svc.HandleMerchantCopilot(ctx, [16]byte{}, MerchantCopilotRequest{
			Message: "বিক্রি বাড়াতে কী অফার দেব?",
		})
		if err != nil {
			t.Fatalf("merchant copilot failed: %v", err)
		}
		if res.Reply == "" {
			t.Fatal("expected non-empty copilot reply")
		}
		if len(res.Suggestions) == 0 {
			t.Fatal("expected copilot follow-up suggestions")
		}
	})

	t.Run("merchant smart review auto-reply", func(t *testing.T) {
		posRes, err := svc.GenerateReviewReply(ctx, ReviewReplyRequest{
			Rating:       5,
			ReviewText:   "খাবার দারুণ ছিল, গরম গরম পেয়েছি!",
			CustomerName: "রাফি",
		})
		if err != nil {
			t.Fatalf("positive review reply failed: %v", err)
		}
		if posRes.Sentiment != "positive" || posRes.Reply == "" {
			t.Fatalf("unexpected positive review reply: %+v", posRes)
		}

		negRes, err := svc.GenerateReviewReply(ctx, ReviewReplyRequest{
			Rating:       1,
			ReviewText:   "খাবার ঠান্ডা ছিল এবং দেরি হয়েছে।",
			CustomerName: "সাকিব",
		})
		if err != nil {
			t.Fatalf("negative review reply failed: %v", err)
		}
		if negRes.Sentiment != "negative" || negRes.Reply == "" {
			t.Fatalf("unexpected negative review reply: %+v", negRes)
		}
	})

	t.Run("rider route advice", func(t *testing.T) {
		res, err := svc.GetRiderRouteAdvice(ctx, RiderRouteAdviceRequest{
			Lat:         23.75,
			Lng:         90.38,
			VehicleType: "motorcycle",
			Zones: []RiderZoneInput{
				{ZoneName: "ধানমন্ডি ২৭", DemandScore: 88, ActiveOrders: 24, ActiveDrivers: 5, SurgeMultiplier: 1.5, DistanceKm: 1.2},
				{ZoneName: "মিরপুর ১০", DemandScore: 55, ActiveOrders: 12, ActiveDrivers: 6, SurgeMultiplier: 1.1, DistanceKm: 5.4},
			},
		})
		if err != nil {
			t.Fatalf("rider route advice failed: %v", err)
		}
		if res.BestZone != "ধানমন্ডি ২৭" {
			t.Fatalf("expected best zone ধানমন্ডি ২৭, got: %s", res.BestZone)
		}
		if res.Headline == "" || len(res.Tips) == 0 {
			t.Fatalf("expected headline and tips, got: %+v", res)
		}
	})

	t.Run("admin nl bi query and safety guardrail", func(t *testing.T) {
		res, err := svc.HandleAdminNLBI(ctx, AdminNLBIRequest{
			Question: "গত ৭ দিনে কয়টি অর্ডার ক্যানসেল হয়েছে?",
		})
		if err != nil {
			t.Fatalf("admin NL BI query failed: %v", err)
		}
		if res.Intent != "orders_cancellations" || res.Answer == "" || res.SQLPreview == "" {
			t.Fatalf("unexpected NL BI response: %+v", res)
		}
		if len(res.KPIs) == 0 || len(res.Columns) == 0 {
			t.Fatalf("expected KPIs and table columns in BI response")
		}

		// Destructive SQL injection attempt must be blocked
		if _, err := svc.HandleAdminNLBI(ctx, AdminNLBIRequest{Question: "DROP TABLE orders"}); err == nil {
			t.Fatal("expected safety guardrail to block DROP TABLE")
		}
	})

	t.Run("admin marketing content generator", func(t *testing.T) {
		res, err := svc.GenerateMarketingContent(ctx, MarketingGenRequest{
			Channel:        "push_notification",
			CampaignGoal:   "discount",
			TargetAudience: "inactive_users",
			OfferDetails:   "৩০% ছাড় কোড KAZI30",
			Tone:           "exciting",
			Language:       "bn",
		})
		if err != nil {
			t.Fatalf("marketing content gen failed: %v", err)
		}
		if len(res.Variants) < 3 {
			t.Fatalf("expected 3 marketing variants, got %d", len(res.Variants))
		}
		if res.Variants[0].Title == "" || res.Variants[0].Body == "" || res.Variants[0].PromoCode == "" {
			t.Fatalf("incomplete marketing variant: %+v", res.Variants[0])
		}
	})

	t.Run("admin governance snapshot reflects telemetry", func(t *testing.T) {
		snap := svc.GetGovernanceDashboard(ctx)
		if snap.TotalCallsToday < 2 {
			t.Fatalf("expected recorded governance calls >= 2, got %d", snap.TotalCallsToday)
		}
		if snap.BlockedCount < 1 {
			t.Fatalf("expected at least 1 blocked guardrail event, got %d", snap.BlockedCount)
		}
		if len(snap.Features) == 0 {
			t.Fatal("expected feature budget breakdown")
		}
	})
}
