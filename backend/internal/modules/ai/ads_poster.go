package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AdPosterRequest struct {
	ProductName  string `json:"product_name"`
	MerchantName string `json:"merchant_name"`
	OfferText    string `json:"offer_text"`
	Headline     string `json:"headline"`
	BadgeText    string `json:"badge_text"`
	AspectRatio  string `json:"aspect_ratio"` // "16:9" | "1:1"
	Palette      string `json:"palette"`      // "emerald" | "indigo" | "amber" | "rose" | "slate"
}

type AdPosterSpec struct {
	Headline     string `json:"headline"`
	Subheadline  string `json:"subheadline"`
	BadgeText    string `json:"badge_text"`
	CTAText      string `json:"cta_text"`
	AspectRatio  string `json:"aspect_ratio"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Palette      string `json:"palette"`
	BgFrom       string `json:"bg_from"`
	BgTo         string `json:"bg_to"`
	AccentHex    string `json:"accent_hex"`
	TextHex      string `json:"text_hex"`
	BadgeBgHex   string `json:"badge_bg_hex"`
	BadgeTextHex string `json:"badge_text_hex"`
}

// BuildAdPosterSpec returns a deterministic, high-contrast poster layout spec for 16:9 or 1:1 promotional banners.
func BuildAdPosterSpec(req AdPosterRequest) AdPosterSpec {
	ratio := strings.TrimSpace(req.AspectRatio)
	width, height := 1280, 720
	if ratio == "1:1" {
		width, height = 1080, 1080
	} else {
		ratio = "16:9"
	}

	palette := strings.ToLower(strings.TrimSpace(req.Palette))
	bgFrom, bgTo, accent, badgeBg, badgeText := "#064E3B", "#04110D", "#00EB79", "#00EB79", "#04110D"
	switch palette {
	case "indigo":
		bgFrom, bgTo, accent, badgeBg, badgeText = "#312E81", "#0F172A", "#818CF8", "#6366F1", "#FFFFFF"
	case "amber":
		bgFrom, bgTo, accent, badgeBg, badgeText = "#78350F", "#1C1917", "#F59E0B", "#FBBF24", "#1C1917"
	case "rose":
		bgFrom, bgTo, accent, badgeBg, badgeText = "#881337", "#1F0910", "#FB7185", "#F43F5E", "#FFFFFF"
	case "slate":
		bgFrom, bgTo, accent, badgeBg, badgeText = "#1E293B", "#020617", "#38BDF8", "#F8FAFC", "#0F172A"
	default:
		palette = "emerald"
	}

	product := strings.TrimSpace(req.ProductName)
	merchant := strings.TrimSpace(req.MerchantName)
	offer := strings.TrimSpace(req.OfferText)
	headline := strings.TrimSpace(req.Headline)
	badge := strings.TrimSpace(req.BadgeText)

	if headline == "" {
		switch {
		case offer != "" && product != "":
			headline = fmt.Sprintf("%s on %s", offer, product)
		case product != "":
			headline = fmt.Sprintf("Fresh %s Delivered Fast", product)
		case offer != "":
			headline = offer
		default:
			headline = "Limited-Time Special Offer"
		}
	}
	if badge == "" {
		if offer != "" {
			badge = strings.ToUpper(offer)
		} else {
			badge = "SPECIAL OFFER"
		}
	}
	sub := "Order now on KAZI for fast doorstep delivery"
	if merchant != "" {
		sub = fmt.Sprintf("Fresh from %s — tap to order now", merchant)
	}

	return AdPosterSpec{
		Headline:     headline,
		Subheadline:  sub,
		BadgeText:    badge,
		CTAText:      "Order Now",
		AspectRatio:  ratio,
		Width:        width,
		Height:       height,
		Palette:      palette,
		BgFrom:       bgFrom,
		BgTo:         bgTo,
		AccentHex:    accent,
		TextHex:      "#FFFFFF",
		BadgeBgHex:   badgeBg,
		BadgeTextHex: badgeText,
	}
}

func (h *AIHandler) GenerateAdPosterSpec(w http.ResponseWriter, r *http.Request) {
	var req AdPosterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	spec := BuildAdPosterSpec(req)
	response.Success(w, http.StatusOK, "Ad poster specification generated", spec)
}
