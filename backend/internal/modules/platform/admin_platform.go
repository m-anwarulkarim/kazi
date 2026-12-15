package platform

import (
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/referral"
	"github.com/kazi/delivery-platform/internal/modules/smartnotif"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/kazi/delivery-platform/internal/sms"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct {
	db          *gorm.DB
	rdb         *redis.Client
	ai          *aimod.AIService
	smartNotif  *smartnotif.Engine
	smsProvider *sms.DynamicProvider
	notifHub    *notification.NotificationHub
	notifier    *handlers.Notifier
	pusher      push.Sender
	referral    ReferralAdminService
	authService auth.AuthService
}

// ReferralAdminService is the minimal surface the admin referral-review endpoints
// (admin_referrals.go) need from the referral module — kept narrow so platform doesn't depend on
// the full referral.ReferralService.
type ReferralAdminService interface {
	ListAdmin(ctx context.Context, filter referral.AdminListFilter) ([]referral.AdminReferralRow, int64, error)
	GetAdminAnalytics(ctx context.Context) (*referral.ReferralAnalytics, error)
	ListRewardRules(ctx context.Context) ([]referral.ReferralRewardRule, error)
	UpdateRewardRule(ctx context.Context, id uuid.UUID, rewardAmount *int64, isActive *bool) error
	MarkPayoutPaid(ctx context.Context, id uuid.UUID, paidBy *uuid.UUID, reference, notes string) error
}

func (h *Handler) SetReferralService(svc ReferralAdminService) {
	h.referral = svc
}

func (h *Handler) SetAuthService(svc auth.AuthService) {
	h.authService = svc
}

func NewHandler(db *gorm.DB, rdb *redis.Client, aiSvc *aimod.AIService) *Handler {
	h := &Handler{db: db, rdb: rdb, ai: aiSvc}
	EnsureDeliveryExtrasSchema(db)
	EnsureHomeSectionsSchema(db)
	EnsurePhoneLookupIndexes(db)
	h.migratePaymentSecretsToEncrypted(context.Background())
	return h
}

func (h *Handler) SetNotifHub(hub *notification.NotificationHub) {
	h.notifHub = hub
}

func (h *Handler) SetPushSender(p push.Sender) {
	h.pusher = p
}

func (h *Handler) SetSmartNotifEngine(engine *smartnotif.Engine) {
	h.smartNotif = engine
}

// SetSmsProvider wires a live-updatable SMS provider so admin-saved
// /admin/system-settings/sms changes take effect immediately.
func (h *Handler) SetSmsProvider(p *sms.DynamicProvider) {
	h.smsProvider = p
	// Persisted admin settings override .env boot defaults across restarts.
	h.applySMSSettings(context.Background())
}

func (h *Handler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	h.registerDispatchRoutes(r, authMw)
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		// Enforce active admin_user_access status + country scope across all platform admin routes
		p.Use(middleware.RequireAdminPermission(h.db, h.rdb, "dashboard.view"))

		// System settings (all 24 /admin/settings/* pages)
		p.Get("/system-settings", h.GetAllSystemSettings)
		// Payment methods settings
		p.Get("/system-settings/payment-methods", h.GetPaymentMethodsSettings)
		p.Put("/system-settings/payment-methods", h.SavePaymentMethodsSettings)
		p.Get("/system-settings/payment-methods/health", h.PaymentMethodsHealth)
		p.Get("/system-settings/payment-methods/history", h.PaymentMethodsHistory)
		p.Patch("/system-settings/payment-methods/{gateway}", h.PatchPaymentMethod)
		p.Post("/system-settings/payment-methods/{gateway}/test", h.TestPaymentMethod)
		p.Get("/system-settings/payment-methods/{gateway}/webhook-info", h.PaymentWebhookInfo)

		// Courier settings (Multi-provider 3PL + Fleet)
		p.Get("/system-settings/courier", h.GetCourierSettings)
		p.Put("/system-settings/courier", h.SaveCourierSettings)
		p.Get("/system-settings/courier/health", h.CourierHealth)
		p.Get("/system-settings/courier/history", h.CourierHistory)
		p.Patch("/system-settings/courier/{provider}", h.PatchCourierProvider)
		p.Post("/system-settings/courier/{provider}/test", h.TestCourierProvider)
		p.Get("/system-settings/courier/{provider}/webhook-info", h.CourierWebhookInfo)

		// Smart Dispatch Cascade settings (validated dispatch.* settings)
		p.Get("/system-settings/dispatch", h.GetDispatchSettings)
		p.Put("/system-settings/dispatch", h.SaveDispatchSettings)

		p.Get("/system-settings/{group}", h.GetSystemSettingsByGroup)
		p.Put("/system-settings/{group}", h.SaveSystemSettingsByGroup)
		p.Post("/system-settings/{group}/test", h.TestSystemSettingsByGroup)

		// Geo Zones & Enterprise Zone Management (Postcodes, 360° Return Points, Driver Assignments)
		p.Get("/cities", h.ListCities)
		p.Post("/cities", h.CreateCity)
		p.Get("/zones", h.ListZones)
		p.Post("/zones", h.CreateZone)
		p.Put("/zones/{id}", h.UpdateZone)
		p.Delete("/zones/{id}", h.DeleteZone)
		p.Get("/zones/{id}/postcode-rules", h.ListZonePostcodeRules)
		p.Post("/zones/{id}/postcode-rules", h.UpsertZonePostcodeRule)
		p.Delete("/zones/{id}/postcode-rules/{ruleId}", h.DeleteZonePostcodeRule)
		p.Post("/zones/{id}/grab-postcodes", h.GrabZonePostcodes)
		p.Get("/zones/{id}/return-points", h.ListZoneReturnPoints)
		p.Post("/zones/{id}/return-points/generate", h.GenerateZoneReturnPoints)
		p.Get("/zones/{id}/drivers", h.ListZoneDrivers)
		p.Put("/return-points/{pointId}", h.UpdateReturnPoint)
		p.Delete("/return-points/{pointId}", h.DeleteReturnPoint)
		p.Post("/return-points/{pointId}/drivers", h.AssignDriversToReturnPoint)

		// Finance & Settlements
		p.Get("/finance/summary", h.GetFinanceSummary)
		p.Get("/finance/settlements", h.ListSettlements)
		p.Put("/finance/settlements/{id}", h.UpdateSettlementStatus)
		p.Get("/finance/driver-cashouts", h.ListDriverCashouts)
		p.Put("/finance/driver-cashouts/{id}", h.UpdateDriverCashoutStatus)
		p.Get("/finance/ledger", h.ListCommissionLedger)

		// Audit Logs
		p.Get("/audit-logs", h.GetAuditLogs)

		// Fraud Alerts & Scoring Engine
		p.Get("/fraud/alerts", h.ListFraudAlerts)
		p.Post("/fraud/alerts", h.CreateFraudAlert)
		p.Put("/fraud/alerts/{id}", h.UpdateFraudAlert)
		p.Post("/fraud/alerts/bulk", h.BulkUpdateFraudAlerts)
		p.Post("/fraud/score", h.ScoreFraudRisk)
		p.Post("/fraud/suspend-user/{id}", h.SuspendUserForFraud)
		p.Post("/fraud/cancel-order/{id}", h.CancelOrderForFraud)
		p.Get("/fraud/user-profile/{id}", h.GetUserFraudProfile)

		// Experiments (A/B Testing)
		p.Get("/experiments", h.ListExperiments)
		p.Post("/experiments", h.CreateExperiment)
		p.Put("/experiments/{id}", h.UpdateExperiment)

		// AI Governance
		p.Get("/ai-governance/stats", h.GetAIGovernanceStats)
		p.Get("/ai-governance/logs", h.GetAIGovernanceLogs)
		p.Put("/ai-governance/logs/{id}/flag", h.FlagAIGovernanceLog)
		p.Get("/ai-governance/policy", h.GetAIGovernancePolicy)
		p.Put("/ai-governance/policy", h.UpdateAIGovernancePolicy)

		// Phase 4: Admin Dispatch Control Center (Orders + Rides + Parcels + Manual Booking)
		p.Get("/bookings", h.GetAdminBookings)
		p.Get("/bookings/export", h.ExportAdminBookingsCSV)
		p.Get("/bookings/export", h.ExportAdminBookingsCSV)
		p.Get("/archive", h.ListArchived)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "orders.delete")).Post("/archive", h.ArchiveRecord)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "orders.delete")).Delete("/archive", h.DeleteArchived)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "orders.edit")).Post("/unarchive", h.UnarchiveRecord)
		p.Put("/coupons/{id}/active", h.SetCouponActive)
		p.Get("/bookings/{kind}/{id}", h.GetAdminBookingDetail)
		p.Put("/bookings/{kind}/{id}/field", h.UpdateAdminBookingField)
		p.Post("/dispatch/reveal-codes", h.RevealDispatchCodes)
		p.Get("/dispatch-staff", h.ListDispatchStaff)
		p.Put("/dispatch-staff", h.SaveDispatchStaff)
		p.Put("/dispatch/riders/{id}/location-mode", h.AdminSetRiderLocationMode)

		// Rider zone restriction + surge-assist
		p.Get("/dispatch/zones", h.GetAdminDispatchZones)
		p.Get("/dispatch/zones/surge-status", h.GetZoneSurgeStatus)
		p.Post("/dispatch/zones/{zoneId}/surge", h.SetZoneSurge)
		p.Get("/dispatch/zone-violations", h.GetAllZoneViolations)
		p.Get("/drivers/{driverId}/zones", h.GetDriverZones)
		p.Post("/drivers/{driverId}/zones", h.SetDriverZones)
		p.Get("/drivers/{driverId}/zone-overrides", h.GetDriverZoneOverrides)
		p.Post("/drivers/{driverId}/zone-override", h.CreateDriverZoneOverride)
		p.Delete("/drivers/{driverId}/zone-override/{overrideId}", h.RevokeDriverZoneOverride)
		p.Get("/drivers/{driverId}/zone-violations", h.GetDriverZoneViolations)

		// Referral program admin review + reward-rule config
		p.Get("/referrals", h.GetAdminReferrals)
		p.Get("/referrals/analytics", h.GetAdminReferralAnalytics)
		p.Get("/referrals/export", h.ExportAdminReferralsCSV)
		p.Get("/referrals/rules", h.GetAdminReferralRules)
		p.Put("/referrals/rules/{id}", h.UpdateAdminReferralRule)
		p.Post("/referrals/{id}/mark-paid", h.MarkAdminReferralPaid)

		// Phase 3: Admin Smart Personalization & Weather/Time Trigger Control Panel
		p.Get("/smart-triggers/overview", h.GetAdminSmartTriggersOverview)
		p.Put("/smart-triggers/toggle", h.ToggleAdminSmartTriggers)
		p.Put("/smart-triggers/config", h.SaveAdminSmartTriggersConfig)
		p.Post("/smart-triggers/simulate", h.SimulateAdminSmartTrigger)

		// Smart Geo-Events & Crowd Proximity Push Notifications (Method 1 + Method 3)
		p.Get("/geo-events/overview", h.GetAdminGeoEventsOverview)
		p.Post("/geo-events/estimate", h.EstimateGeoEventAudience)
		p.Post("/geo-events", h.CreateAdminGeoEvent)
		p.Post("/geo-events/{id}/dispatch", h.DispatchAdminGeoEvent)
		p.Post("/geo-events/crowd-spike-promo", h.TriggerCrowdSpikePromo)

		// Video Tutorials & Knowledge Academy Hub
		p.Get("/tutorials", h.AdminGetTutorials)
		p.Post("/tutorials", h.AdminCreateTutorial)
		p.Put("/tutorials/{id}", h.AdminUpdateTutorial)
		p.Patch("/tutorials/{id}/toggle", h.AdminToggleTutorial)
		p.Delete("/tutorials/{id}", h.AdminDeleteTutorial)

		// SuperApp Service Verticals Offers & Bookings
		p.Get("/verticals/offers", h.AdminListVerticalOffers)
		p.Post("/verticals/offers", h.AdminCreateVerticalOffer)
		p.Put("/verticals/offers/{id}", h.AdminUpdateVerticalOffer)
		p.Patch("/verticals/offers/{id}/status", h.AdminToggleVerticalOfferStatus)
		p.Delete("/verticals/offers/{id}", h.AdminDeleteVerticalOffer)
		p.Get("/verticals/bookings", h.AdminListVerticalBookings)
		p.Put("/verticals/bookings/{id}", h.AdminUpdateVerticalBooking)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "orders.edit")).Put("/verticals/bookings/{id}/status", h.AdminUpdateVerticalBookingStatus)
		p.Put("/verticals/bookings/{id}/prescription", h.AdminSaveTelehealthPrescription)

		// KYC Verification Vault Review
		p.Get("/kyc", h.AdminListKYC)
		p.Put("/kyc/{id}/review", h.AdminReviewKYC)

		// Phase 3: Admin Loyalty Tiers & Gamification Challenges
		h.RegisterPhase3AdminLoyaltyRoutes(p)

		// Phase 4: Admin Subscription Box MRR & Churn Analytics
		h.RegisterPhase4AdminSubscriptionRoutes(p)

		// Phase 5: UGC Moderation, Creators & Wet-Market Oversight
		h.RegisterPhase5AdminReelsRoutes(p)
		h.RegisterPhase5AdminCreatorsAndWetMarketRoutes(p)

		// Phase 6: Real A/B Experiment Metrics & Live Demo Overview
		h.RegisterPhase6AdminRoutes(p)

		// Phase 7: Multi-Currency FX & Feature-Phone SMS Logs
		h.RegisterPhase7AdminRoutes(p)

		// Phase 8: Mini-App Store Governance
		h.RegisterPhase8AdminDeveloperRoutes(p)
	})
}

// ── Fraud Alerts & 5-Rule Risk Scoring Engine ───────────────────────

func cfgIntSetting(cfg map[string]interface{}, key string, def int) int {
	raw, ok := cfg[key]
	if !ok || raw == nil {
		return def
	}
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

// writeAudit records an admin action; failures are logged, never surfaced to the caller.
func (h *Handler) writeAudit(r *http.Request, action, resourceType, resourceID string, payload interface{}) {
	if err := h.writeAuditErr(r, action, resourceType, resourceID, payload); err != nil {
		log.Printf("[audit] %s: %v", action, err)
	}
}

// writeAuditErr persists the audit row including resource_id (when it is a UUID) and the client IP.
func (h *Handler) writeAuditErr(r *http.Request, action, resourceType, resourceID string, payload interface{}) error {
	uid := middleware.GetUserID(r)
	var userPtr *uuid.UUID
	if uid != uuid.Nil {
		userPtr = &uid
	}
	var resPtr *uuid.UUID
	if rid, err := uuid.Parse(strings.TrimSpace(resourceID)); err == nil {
		resPtr = &rid
	}
	var ipPtr *string
	if ip := middleware.ExtractClientIP(r); net.ParseIP(ip) != nil {
		ipPtr = &ip
	}
	b, _ := json.Marshal(payload)
	return h.db.WithContext(r.Context()).Exec(
		`INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, new_value, ip_address, user_agent, created_at)
		 VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, ?::inet, ?, now())`,
		userPtr, action, resourceType, resPtr, string(b), ipPtr, r.UserAgent(),
	).Error
}

// ── Phase 4: Admin Dispatch Control Center ──────────────────────────

func isValidBangladeshCoord(lat, lng float64) bool {
	return lat >= -90.0 && lat <= 90.0 && lng >= -180.0 && lng <= 180.0
}
