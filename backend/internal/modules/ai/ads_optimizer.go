package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AdOptimizeRequest struct {
	MerchantName string `json:"merchant_name"`
	ProductName  string `json:"product_name"`
	Headline     string `json:"headline"`
	Body         string `json:"body"`
	OfferText    string `json:"offer_text"`
	Placement    string `json:"placement"` // sponsored_search | banner | featured | checkout
	Language     string `json:"language"`  // bn | en
}

type AdStyleVariant struct {
	StyleID     string `json:"style_id"`
	StyleName   string `json:"style_name"`
	StyleTag    string `json:"style_tag"`
	Headline    string `json:"headline"`
	Body        string `json:"body"`
	CTAText     string `json:"cta_text"`
	BadgeText   string `json:"badge_text"`
	ThemeClass  string `json:"theme_class"`
	AspectRatio string `json:"aspect_ratio"`
	ImageFilter string `json:"image_filter"`
}

type AdOptimizeResponse struct {
	Variants []AdStyleVariant `json:"variants"`
	Source   string           `json:"source"`
}

func (h *AIHandler) OptimizeAdVariants(w http.ResponseWriter, r *http.Request) {
	var req AdOptimizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if strings.TrimSpace(req.Headline) == "" && strings.TrimSpace(req.Body) == "" && strings.TrimSpace(req.ProductName) == "" {
		response.Error(w, http.StatusBadRequest, "Provide at least headline, body, or product_name")
		return
	}

	res := h.service.OptimizeAdVariants(r.Context(), req)
	response.Success(w, http.StatusOK, "6 optimized ad styles generated", res)
}

func (s *AIService) OptimizeAdVariants(ctx context.Context, req AdOptimizeRequest) *AdOptimizeResponse {
	variants := buildFallbackAdVariants(req)
	source := "smart_presets"

	if s.provider != nil {
		langLabel := "English"
		if strings.EqualFold(strings.TrimSpace(req.Language), "bn") {
			langLabel = "Bengali (natural, appetizing Bangladeshi tone)"
		}

		prompt := fmt.Sprintf(`You are an expert food & retail media ad copywriter for KAZI SuperApp.
Optimize the following ad input into 6 DISTINCT, high-converting ad styles in %s.

Input:
- Store/Merchant: %s
- Product/Item: %s
- Offer/Discount: %s
- Raw Headline: %s
- Raw Body: %s
- Placement: %s

Return ONLY valid JSON with this exact structure (6 items in "variants" matching these exact style_ids in order: "flash_urgency", "minimal_premium", "craving_story", "social_proof", "value_combo", "bold_spotlight"):
{
  "variants": [
    {
      "style_id": "flash_urgency",
      "headline": "short punchy headline (max 48 chars)",
      "body": "compelling description (max 110 chars)",
      "cta_text": "2-3 word CTA",
      "badge_text": "short badge e.g. 20%% OFF or HOT DEAL"
    }
  ]
}`,
			langLabel,
			defaultIfEmpty(req.MerchantName, "KAZI Partner Store"),
			defaultIfEmpty(req.ProductName, "Special Menu"),
			defaultIfEmpty(req.OfferText, "Special Offer"),
			defaultIfEmpty(req.Headline, "Special Deal Today"),
			defaultIfEmpty(req.Body, "Freshly prepared and delivered fast to your door."),
			defaultIfEmpty(req.Placement, "sponsored_search"),
		)

		resp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: "Return ONLY valid JSON matching the requested schema.",
			Messages:     []aicore.Message{{Role: "user", Content: prompt}},
			Temperature:  0.7,
			MaxTokens:    1100,
		})
		if err == nil && resp != nil && strings.TrimSpace(resp.Content) != "" {
			raw := stripJSONFences(resp.Content)

			var parsed struct {
				Variants []struct {
					StyleID   string `json:"style_id"`
					Headline  string `json:"headline"`
					Body      string `json:"body"`
					CTAText   string `json:"cta_text"`
					BadgeText string `json:"badge_text"`
				} `json:"variants"`
			}
			if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr == nil && len(parsed.Variants) >= 4 {
				byID := make(map[string]int, len(variants))
				for i, v := range variants {
					byID[v.StyleID] = i
				}
				for _, pv := range parsed.Variants {
					if idx, ok := byID[pv.StyleID]; ok {
						if strings.TrimSpace(pv.Headline) != "" {
							variants[idx].Headline = strings.TrimSpace(pv.Headline)
						}
						if strings.TrimSpace(pv.Body) != "" {
							variants[idx].Body = strings.TrimSpace(pv.Body)
						}
						if strings.TrimSpace(pv.CTAText) != "" {
							variants[idx].CTAText = strings.TrimSpace(pv.CTAText)
						}
						if strings.TrimSpace(pv.BadgeText) != "" {
							variants[idx].BadgeText = strings.TrimSpace(pv.BadgeText)
						}
					}
				}
				source = "gemini_ai"
			}
		}
	}

	return &AdOptimizeResponse{
		Variants: variants,
		Source:   source,
	}
}

func defaultIfEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return strings.TrimSpace(s)
}

func buildFallbackAdVariants(req AdOptimizeRequest) []AdStyleVariant {
	isBn := strings.EqualFold(strings.TrimSpace(req.Language), "bn")
	item := defaultIfEmpty(req.ProductName, defaultIfEmpty(req.Headline, "স্পেশাল মেনু"))
	if !isBn && item == "স্পেশাল মেনু" {
		item = "Special Menu"
	}
	store := defaultIfEmpty(req.MerchantName, "KAZI Store")
	offer := defaultIfEmpty(req.OfferText, "")
	baseBody := defaultIfEmpty(req.Body, "")

	aspect := "16:9"
	if req.Placement == "sponsored_search" || req.Placement == "checkout" {
		aspect = "1:1"
	} else if req.Placement == "featured" {
		aspect = "4:3"
	}

	if isBn {
		offerPrefix := ""
		if offer != "" {
			offerPrefix = offer + " · "
		}
		if baseBody == "" {
			baseBody = store + " থেকে গরম ও তাজা food দ্রুত Delivery।"
		}
		return []AdStyleVariant{
			{
				StyleID:     "flash_urgency",
				StyleName:   "ফ্ল্যাশ আর্জেন্সি (Flash Deal)",
				StyleTag:    "উচ্চ কনভার্সন",
				Headline:    fmt.Sprintf("⚡ %s%s — Todayই সীমিত offer!", offerPrefix, item),
				Body:        baseBody + " সময় শেষ হওয়ার আগেই order please।",
				CTAText:     "এখনই order please",
				BadgeText:   defaultIfEmpty(offer, "FLASH DEAL"),
				ThemeClass:  "from-rose-600 via-orange-500 to-amber-500",
				AspectRatio: aspect,
				ImageFilter: "contrast(1.08) saturate(1.18) brightness(1.02)",
			},
			{
				StyleID:     "minimal_premium",
				StyleName:   "মিনিমাল প্রিমিয়াম (Clean Luxury)",
				StyleTag:    "এলিগ্যান্ট",
				Headline:    fmt.Sprintf("%s — %s", item, store),
				Body:        "orছাইকৃত top উপাদানে তৈরি। পরিচ্ছন্ন ও নিখুঁত স্orদ।",
				CTAText:     "মেনু দেখুন",
				BadgeText:   "SIGNATURE",
				ThemeClass:  "from-slate-900 via-slate-800 to-slate-900",
				AspectRatio: aspect,
				ImageFilter: "contrast(1.04) saturate(1.02)",
			},
			{
				StyleID:     "craving_story",
				StyleName:   "ক্রেভিং ও স্টোরি (Appetite)",
				StyleTag:    "স্orদ-why্দ্রিক",
				Headline:    fmt.Sprintf("🔥 গরম গরম %s — প্রথম কামড়েই জাদু!", item),
				Body:        baseBody,
				CTAText:     "স্orদ নিন",
				BadgeText:   "FRESHLY MADE",
				ThemeClass:  "from-amber-900 via-stone-900 to-black",
				AspectRatio: aspect,
				ImageFilter: "saturate(1.22) contrast(1.06) sepia(0.06)",
			},
			{
				StyleID:     "social_proof",
				StyleName:   "সোশ্যাল প্রুফ (Bestseller)",
				StyleTag:    "ট্রাস্ট ব্যাজ",
				Headline:    fmt.Sprintf("★ সorর pickের %s (%s)", item, store),
				Body:        "হাজারো সন্তুষ্ট কাস্টমারের প্রথম pick। Todayই ট্রাই করে দেখুন!",
				CTAText:     "বেস্টসেলার order",
				BadgeText:   "★ TOP RATED",
				ThemeClass:  "from-emerald-700 via-teal-700 to-slate-900",
				AspectRatio: aspect,
				ImageFilter: "brightness(1.04) saturate(1.12)",
			},
			{
				StyleID:     "value_combo",
				StyleName:   "ভ্যালু ও কম্বো (Smart Saver)",
				StyleTag:    "সাশ্রয়ী",
				Headline:    fmt.Sprintf("🎁 সাশ্রয়ী দামে %s — %s", item, defaultIfEmpty(offer, "স্পেশাল প্যাক")),
				Body:        "একই সাথে দারুণ স্orদ ও সাশ্রয়—দ্রুত Delivery সুবিধা সহ।",
				CTAText:     "offer নিন",
				BadgeText:   "BEST VALUE",
				ThemeClass:  "from-indigo-600 via-violet-600 to-purple-700",
				AspectRatio: aspect,
				ImageFilter: "contrast(1.05) saturate(1.15)",
			},
			{
				StyleID:     "bold_spotlight",
				StyleName:   "বোল্ড স্পটলাইট (Hero Banner)",
				StyleTag:    "হিরো ভিউ",
				Headline:    fmt.Sprintf("%s × %s", store, item),
				Body:        baseBody,
				CTAText:     "এক্সপ্লোর please",
				BadgeText:   defaultIfEmpty(offer, "SPONSORED"),
				ThemeClass:  "from-emerald-500 via-cyan-600 to-blue-700",
				AspectRatio: aspect,
				ImageFilter: "contrast(1.1) saturate(1.15) brightness(1.03)",
			},
		}
	}

	offerPrefix := ""
	if offer != "" {
		offerPrefix = offer + " · "
	}
	if baseBody == "" {
		baseBody = "Freshly prepared at " + store + " and delivered fast to your doorstep."
	}

	return []AdStyleVariant{
		{
			StyleID:     "flash_urgency",
			StyleName:   "Flash Urgency",
			StyleTag:    "High CTR",
			Headline:    fmt.Sprintf("⚡ %s%s — Limited Time Deal!", offerPrefix, item),
			Body:        baseBody + " Grab yours before the offer ends.",
			CTAText:     "Order Now",
			BadgeText:   defaultIfEmpty(offer, "FLASH DEAL"),
			ThemeClass:  "from-rose-600 via-orange-500 to-amber-500",
			AspectRatio: aspect,
			ImageFilter: "contrast(1.08) saturate(1.18) brightness(1.02)",
		},
		{
			StyleID:     "minimal_premium",
			StyleName:   "Minimalist Premium",
			StyleTag:    "Clean Luxury",
			Headline:    fmt.Sprintf("%s by %s", item, store),
			Body:        "Crafted with premium ingredients. Clean presentation, unforgettable taste.",
			CTAText:     "View Menu",
			BadgeText:   "SIGNATURE",
			ThemeClass:  "from-slate-900 via-slate-800 to-slate-900",
			AspectRatio: aspect,
			ImageFilter: "contrast(1.04) saturate(1.02)",
		},
		{
			StyleID:     "craving_story",
			StyleName:   "Craving & Story",
			StyleTag:    "Appetite Appeal",
			Headline:    fmt.Sprintf("🔥 Hot & Fresh %s — Taste the Craft!", item),
			Body:        baseBody,
			CTAText:     "Treat Yourself",
			BadgeText:   "FRESHLY MADE",
			ThemeClass:  "from-amber-900 via-stone-900 to-black",
			AspectRatio: aspect,
			ImageFilter: "saturate(1.22) contrast(1.06) sepia(0.06)",
		},
		{
			StyleID:     "social_proof",
			StyleName:   "Social Proof (Bestseller)",
			StyleTag:    "Trust Badge",
			Headline:    fmt.Sprintf("★ Customer Favorite: %s", item),
			Body:        fmt.Sprintf("Loved by hundreds of diners at %s. See why it's trending!", store),
			CTAText:     "Order Bestseller",
			BadgeText:   "★ TOP RATED",
			ThemeClass:  "from-emerald-700 via-teal-700 to-slate-900",
			AspectRatio: aspect,
			ImageFilter: "brightness(1.04) saturate(1.12)",
		},
		{
			StyleID:     "value_combo",
			StyleName:   "Value & Combo Saver",
			StyleTag:    "Best Value",
			Headline:    fmt.Sprintf("🎁 Smart Saver: %s (%s)", item, defaultIfEmpty(offer, "Special Pack")),
			Body:        "More flavor for your budget with fast doorstep delivery.",
			CTAText:     "Claim Offer",
			BadgeText:   "BEST VALUE",
			ThemeClass:  "from-indigo-600 via-violet-600 to-purple-700",
			AspectRatio: aspect,
			ImageFilter: "contrast(1.05) saturate(1.15)",
		},
		{
			StyleID:     "bold_spotlight",
			StyleName:   "Bold Spotlight Banner",
			StyleTag:    "Hero Impact",
			Headline:    fmt.Sprintf("%s × %s", store, item),
			Body:        baseBody,
			CTAText:     "Explore Now",
			BadgeText:   defaultIfEmpty(offer, "SPONSORED"),
			ThemeClass:  "from-emerald-500 via-cyan-600 to-blue-700",
			AspectRatio: aspect,
			ImageFilter: "contrast(1.1) saturate(1.15) brightness(1.03)",
		},
	}
}
