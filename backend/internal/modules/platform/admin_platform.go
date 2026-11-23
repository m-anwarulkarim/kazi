package platform

import (
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events/handlers"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/modules/notification"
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
}

func NewHandler(db *gorm.DB, rdb *redis.Client, aiSvc *aimod.AIService) *Handler {
	h := &Handler{db: db, rdb: rdb, ai: aiSvc}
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
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))

		// System settings (all 24 /admin/settings/* pages)
		p.Get("/system-settings", h.GetAllSystemSettings)
		p.Get("/system-settings/payment-methods", h.GetPaymentMethodsSettings)
		p.Put("/system-settings/payment-methods", h.SavePaymentMethodsSettings)
		p.Get("/system-settings/payment-methods/health", h.PaymentMethodsHealth)
		p.Get("/system-settings/payment-methods/history", h.PaymentMethodsHistory)
		p.Patch("/system-settings/payment-methods/{gateway}", h.PatchPaymentMethod)
		p.Post("/system-settings/payment-methods/{gateway}/test", h.TestPaymentMethod)
		p.Get("/system-settings/payment-methods/{gateway}/webhook-info", h.PaymentWebhookInfo)
		p.Get("/system-settings/{group}", h.GetSystemSettingsByGroup)
		p.Put("/system-settings/{group}", h.SaveSystemSettingsByGroup)
		p.Post("/system-settings/{group}/test", h.TestSystemSettingsByGroup)

		// Geo Zones
		p.Get("/cities", h.ListCities)
		p.Get("/zones", h.ListZones)
		p.Post("/zones", h.CreateZone)
		p.Put("/zones/{id}", h.UpdateZone)
		p.Delete("/zones/{id}", h.DeleteZone)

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
		p.Post("/fraud/score", h.ScoreFraudRisk)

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
		p.Get("/archive", h.ListArchived)
		p.Post("/archive", h.ArchiveRecord)
		p.Delete("/archive", h.DeleteArchived)
		p.Post("/unarchive", h.UnarchiveRecord)
		p.Put("/coupons/{id}/active", h.SetCouponActive)
		p.Get("/bookings/{kind}/{id}", h.GetAdminBookingDetail)
		p.Get("/dispatch/overview", h.GetAdminDispatchOverview)
		p.Get("/dispatch/drivers", h.GetDispatchDrivers)
		p.Post("/dispatch/reveal-codes", h.RevealDispatchCodes)
		p.Post("/dispatch/estimate", h.EstimateDispatchBooking)
		p.Post("/dispatch/assign", h.AdminAssignRider)
		p.Post("/dispatch/auto-assign", h.AdminAutoAssignRider)
		p.Post("/dispatch/unassign", h.AdminUnassignRider)
		p.Put("/dispatch/status", h.AdminUpdateDispatchStatus)
		p.Post("/dispatch/book-ride", h.AdminManualBookRide)
		p.Post("/dispatch/book-parcel", h.AdminManualBookParcel)
		p.Put("/dispatch/riders/{id}/location-mode", h.AdminSetRiderLocationMode)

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
