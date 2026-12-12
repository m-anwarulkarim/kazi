// service.go defines the OrderService interface and handles order creation, queries, access control, and status transitions.
package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/loyalty"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest, visitorIP, userAgent string) (*models.Order, error)
	QuoteOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest) (*QuoteResponse, error)
	GetOrderByID(ctx context.Context, id uuid.UUID) (*models.Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	GetCustomerOrders(ctx context.Context, customerID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	GetMerchantActiveOrders(ctx context.Context, merchantID uuid.UUID) ([]models.Order, error)
	GetMerchantAllOrders(ctx context.Context, merchantID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	CanAccessMerchant(ctx context.Context, userID uuid.UUID, role string, merchantID uuid.UUID) bool
	CanUpdateOrderStatus(ctx context.Context, userID uuid.UUID, role string, orderID uuid.UUID, newStatus string) error
	UpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string) error
	AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error
	AdminForceUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool, force bool) error
	UpdateStaffNotes(ctx context.Context, orderID uuid.UUID, staffNotes, callStatus string) error
	CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error
	AddTip(ctx context.Context, orderID, userID uuid.UUID, tipAmount float64) (*models.Order, error)
	UploadDeliveryPhoto(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, photoURL string) error
	UpdateDropoffMode(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, mode string) (string, error)
	ChangeAddress(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req ChangeAddressRequest) (*ChangeAddressResponse, error)
	GetReorderPayload(ctx context.Context, orderID, userID uuid.UUID) (*OrderResponse, error)
	ValidateCoupon(ctx context.Context, code string, orderAmount float64) (*CouponInfo, float64, error)
	CreateReview(ctx context.Context, customerID uuid.UUID, req *CreateReviewRequest) (*models.Review, error)

	GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error)
	GetActiveCampaigns(ctx context.Context) ([]models.Coupon, error)

	CreateSupportTicket(ctx context.Context, userID uuid.UUID, req *CreateSupportTicketRequest) (*models.SupportTicket, error)
	GetCustomerTickets(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, error)
	GetTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error)
	GetAllTickets(ctx context.Context, status *string, limit, offset int) ([]models.SupportTicket, error)
	UpdateTicket(ctx context.Context, id uuid.UUID, req *UpdateSupportTicketRequest) (*models.SupportTicket, error)

	CreateRefundClaim(ctx context.Context, userID uuid.UUID, req *CreateRefundClaimRequest) (*RefundClaim, error)
	GetRefundClaims(ctx context.Context, status *string, limit, offset int) ([]RefundClaim, error)
	UpdateRefundClaim(ctx context.Context, id uuid.UUID, req *UpdateRefundClaimRequest, approvedByID uuid.UUID) (*RefundClaim, error)
	// Delivery Time Control
	UpdateDeliveryTime(ctx context.Context, orderID, actorID uuid.UUID, actorRole string, req *UpdateDeliveryTimeRequest) (*models.OrderTimeExtension, error)
	GetDeliveryTimeLogs(ctx context.Context, orderID uuid.UUID) ([]models.OrderTimeExtension, error)
	UpdateMerchantDeliveryTime(ctx context.Context, merchantID uuid.UUID, req *MerchantDeliveryTimeRequest) error

	SetMailer(mailer email.Mailer)
	SetLoyaltyService(l loyalty.LoyaltyService)
	SetReferralService(r ReferralQualifier)
	AutoCancelStalePendingOrders(ctx context.Context) (int, error)
	AwardDeliveryLoyaltyPoints(ctx context.Context, orderID uuid.UUID) error
	// DecorateMerchantOrders fills requires_rider / auto_cancel_at on a merchant order list (index-aligned with orders).
	DecorateMerchantOrders(ctx context.Context, orders []models.Order, list []OrderResponse)
	// DecorateCustomerETA applies the busy-mode +15 minutes to customer-facing prep ETAs.
	DecorateCustomerETA(ctx context.Context, list []OrderResponse)
	// AutoAcceptIfEligible confirms a pending, paid/COD order of an auto-accept merchant (idempotent, system actor).
	AutoAcceptIfEligible(ctx context.Context, orderID uuid.UUID) error

	// Order Substitution & Deal Negotiation
	ProposeSubstitution(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req *ProposeSubstitutionRequest) (*models.OrderSubstitution, error)
	AcceptSubstitution(ctx context.Context, orderID, customerID uuid.UUID, subID uuid.UUID) (*models.Order, error)
	CustomizeSubstitution(ctx context.Context, orderID, customerID uuid.UUID, req *CustomizeSubstitutionRequest) (*models.OrderSubstitution, error)
	ConfirmCounterSubstitution(ctx context.Context, orderID, merchantID uuid.UUID, subID uuid.UUID) (*models.Order, error)
	RemoveItemSubstitution(ctx context.Context, orderID, customerID uuid.UUID, subID uuid.UUID) (*models.Order, error)
	GetOrderSubstitutions(ctx context.Context, orderID uuid.UUID) ([]models.OrderSubstitution, error)
	SetNotifier(n OrderNotifier)
	TriggerCustomerSOS(ctx context.Context, userID uuid.UUID, req *TriggerCustomerSOSRequest) (*models.CustomerSOSEvent, error)
}

type OrderNotifier interface {
	Notify(ctx context.Context, userID uuid.UUID, notifType, title, body string, data map[string]interface{})
}

// ReferralQualifier is the minimal surface orderService needs from the referral module (resolve
// a pending referral once the customer's first order is delivered) â€” kept narrow so order doesn't
// depend on the full referral.ReferralService.
type ReferralQualifier interface {
	QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error
}

type orderService struct {
	repo     OrderRepository
	db       *gorm.DB
	producer *events.Producer
	mailer   email.Mailer
	loyalty  loyalty.LoyaltyService
	notifier OrderNotifier
	referral ReferralQualifier
}

func NewOrderService(repo OrderRepository, db *gorm.DB, producer *events.Producer) OrderService {
	return &orderService{repo: repo, db: db, producer: producer}
}

func (s *orderService) SetMailer(mailer email.Mailer) {
	s.mailer = mailer
}

func (s *orderService) SetLoyaltyService(l loyalty.LoyaltyService) {
	s.loyalty = l
}

func (s *orderService) SetReferralService(r ReferralQualifier) {
	s.referral = r
}

func (s *orderService) SetNotifier(n OrderNotifier) {
	s.notifier = n
}

// resolveDynamicFees computes live delivery & service fees from active pricing_configs
// and active surge_zones. When no pricing_configs row applies (or for non-BD markets without a zone config),
// market-appropriate defaults are used.
func (s *orderService) resolveDynamicFees(ctx context.Context, merchantID *uuid.UUID, mkt ...market) (int64, int64) {
	m := defaultMarket
	if len(mkt) > 0 && mkt[0].Code != "" {
		m = mkt[0]
	}
	var deliveryFee, serviceFee int64
	if m.isPrimaryMarket(ctx, s.db) {
		deliveryFee = s.getSettingInt64(ctx, "delivery-charge", "base_fee_bdt", 30) * 100
		serviceFee = s.getSettingInt64(ctx, "currency", "service_fee_bdt", 5) * 100
	} else {
		deliveryFee, serviceFee, _ = m.defaultFeesMinor()
	}
	if s.db == nil {
		return deliveryFee, serviceFee
	}

	var zoneID *uuid.UUID
	if merchantID != nil && *merchantID != uuid.Nil {
		var mz struct {
			ZoneID *uuid.UUID `gorm:"column:zone_id"`
		}
		_ = s.db.WithContext(ctx).Table("merchants").Select("zone_id").Where("id = ?", *merchantID).Take(&mz)
		zoneID = mz.ZoneID
	}

	type pricingRow struct {
		BaseFare        int64   `gorm:"column:base_fare"`
		MinFare         int64   `gorm:"column:min_fare"`
		MaxFare         *int64  `gorm:"column:max_fare"`
		NightMultiplier float64 `gorm:"column:night_multiplier"`
		PeakMultiplier  float64 `gorm:"column:peak_multiplier"`
	}

	// 1. Active delivery pricing config (zone-specific first; global fallback for BD only so BDT fares never leak to GBP/USD)
	var delCfg pricingRow
	var hasDelCfg bool
	if zoneID != nil {
		if err := s.db.WithContext(ctx).Table("pricing_configs").
			Where("is_active = true AND config_type = 'delivery' AND zone_id = ?", *zoneID).
			Order("updated_at DESC").First(&delCfg).Error; err == nil {
			hasDelCfg = true
		}
	}
	if !hasDelCfg && m.isPrimaryMarket(ctx, s.db) {
		if err := s.db.WithContext(ctx).Table("pricing_configs").
			Where("is_active = true AND config_type = 'delivery' AND zone_id IS NULL").
			Order("updated_at DESC").First(&delCfg).Error; err == nil {
			hasDelCfg = true
		}
	}
	if hasDelCfg {
		fee := delCfg.BaseFare
		if delCfg.MinFare > 0 && fee < delCfg.MinFare {
			fee = delCfg.MinFare
		}
		// Apply night/peak multiplier based on Dhaka time (UTC+6)
		dhakaHour := (time.Now().UTC().Hour() + 6) % 24
		if (dhakaHour >= 23 || dhakaHour < 5) && delCfg.NightMultiplier > 1.0 {
			fee = int64(float64(fee) * delCfg.NightMultiplier)
		} else if ((dhakaHour >= 12 && dhakaHour <= 14) || (dhakaHour >= 19 && dhakaHour <= 21)) && delCfg.PeakMultiplier > 1.0 {
			fee = int64(float64(fee) * delCfg.PeakMultiplier)
		}
		if delCfg.MaxFare != nil && *delCfg.MaxFare > 0 && fee > *delCfg.MaxFare {
			fee = *delCfg.MaxFare
		}
		if fee >= 0 {
			deliveryFee = fee
		}
	}

	// 2. Active service/platform fee config
	var svcCfg pricingRow
	if err := s.db.WithContext(ctx).Table("pricing_configs").
		Where("is_active = true AND config_type IN ('service_fee', 'platform_fee')").
		Order("updated_at DESC").First(&svcCfg).Error; err == nil && svcCfg.BaseFare >= 0 {
		serviceFee = svcCfg.BaseFare
	}

	// 3. Active surge multiplier (zone-specific first, else global active surge)
	var surgeMult float64
	if zoneID != nil {
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(MAX(surge_multiplier), 1.0)
			FROM surge_zones
			WHERE is_active = true
			  AND (zone_id = ? OR zone_id IS NULL)
			  AND (starts_at IS NULL OR starts_at <= NOW())
			  AND (ends_at IS NULL OR ends_at >= NOW())
		`, *zoneID).Scan(&surgeMult)
	} else {
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(MAX(surge_multiplier), 1.0)
			FROM surge_zones
			WHERE is_active = true
			  AND zone_id IS NULL
			  AND (starts_at IS NULL OR starts_at <= NOW())
			  AND (ends_at IS NULL OR ends_at >= NOW())
		`).Scan(&surgeMult)
	}
	if surgeMult > 1.0 {
		deliveryFee = int64(float64(deliveryFee) * surgeMult)
		if hasDelCfg && delCfg.MaxFare != nil && *delCfg.MaxFare > 0 && deliveryFee > *delCfg.MaxFare {
			deliveryFee = *delCfg.MaxFare
		}
	}

	return deliveryFee, serviceFee
}

func (s *orderService) CreateOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest, visitorIP, userAgent string) (*models.Order, error) {
	if req.ScheduledAt != nil {
		nowUTC := time.Now().UTC()
		if req.ScheduledAt.Before(nowUTC.Add(-2 * time.Minute)) {
			return nil, errors.New("Scheduled delivery time cannot be in the past")
		}
		if req.ScheduledAt.After(nowUTC.Add(14 * 24 * time.Hour)) {
			return nil, errors.New("Scheduled delivery cannot be more than 14 days in advance")
		}
	}

	var (
		merchantCountryID *uuid.UUID
		merchantZoneID    *uuid.UUID
	)
	if s.db != nil {
		var merchantMeta struct {
			PausedUntil *time.Time `gorm:"column:paused_until"`
			CountryID   *uuid.UUID `gorm:"column:country_id"`
			ZoneID      *uuid.UUID `gorm:"column:zone_id"`
		}
		if err := s.db.WithContext(ctx).Raw(
			`SELECT paused_until, country_id, zone_id FROM merchants WHERE id = ? AND deleted_at IS NULL`,
			req.MerchantID,
		).Scan(&merchantMeta).Error; err == nil {
			merchantCountryID = merchantMeta.CountryID
			merchantZoneID = merchantMeta.ZoneID
			if merchantMeta.PausedUntil != nil && merchantMeta.PausedUntil.After(time.Now().UTC()) {
				if req.ScheduledAt == nil || !req.ScheduledAt.After(*merchantMeta.PausedUntil) {
					return nil, errors.New("This store is temporarily paused and not accepting new orders right now")
				}
			}
		}
	}

	fraudEnabled := s.getSettingBool(ctx, "fraud-check", "enabled", true)
	if fraudEnabled && s.db != nil && strings.TrimSpace(visitorIP) != "" {
		var blockedCnt int64
		if err := s.db.WithContext(ctx).Raw(`SELECT COUNT(*)::bigint FROM blocked_ips WHERE ip_address = ?`, strings.TrimSpace(visitorIP)).Scan(&blockedCnt).Error; err == nil && blockedCnt > 0 {
			return nil, errors.New("orders from this network are blocked for security reasons, please contact support")
		}
	}

	// Prices, fees, tax, coupon and payment policy all come from the shared server-side pricing path
	// (the same one POST /orders/quote uses); client-supplied prices are ignored.
	pricing, err := s.priceOrder(ctx, customerID, req, false)
	if err != nil {
		return nil, err
	}
	orderItems := pricing.Items
	subtotalPaisa := pricing.Breakdown.Subtotal
	deliveryFeePaisa := pricing.Breakdown.StoredDeliveryFee()
	serviceFeePaisa := pricing.Breakdown.ServiceFee
	tipPaisa := pricing.Breakdown.Tip
	discountPaisa := pricing.Breakdown.Discount
	taxPaisa := pricing.Breakdown.Tax
	totalPaisa := pricing.Breakdown.Total
	couponID := pricing.CouponID
	payMethod := pricing.PayMethod

	orderNumber := fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), security.GenerateCryptoNumber(4))
	handoverPIN := security.GenerateCryptoNumber(6)
	deliveryOTP := security.GenerateCryptoNumber(4)

	orderType := req.OrderType
	if orderType == "" {
		orderType = OrderTypeFood
	}

	if strings.EqualFold(payMethod, PaymentMethodCOD) || strings.EqualFold(payMethod, "CASH_ON_DELIVERY") {
		if !pricing.MerchantCfg.codApproved() {
			return nil, pricingErr("Cash on Delivery is not enabled for this store")
		}
		// Admin fraud guard: COD velocity per customer (fraud-check.max_cod_orders_per_hour)
		if fraudEnabled && s.db != nil {
			if maxCodPerHour := s.getSettingInt64(ctx, "fraud-check", "max_cod_orders_per_hour", 3); maxCodPerHour > 0 {
				var recentCod int64
				if err := s.db.WithContext(ctx).Raw(`
					SELECT COUNT(*)::bigint FROM orders
					WHERE user_id = ? AND LOWER(COALESCE(payment_method, '')) = 'cod'
					  AND status <> 'cancelled' AND created_at > NOW() - INTERVAL '1 hour'`,
					customerID,
				).Scan(&recentCod).Error; err == nil && recentCod >= maxCodPerHour {
					return nil, errors.New("too many cash-on-delivery orders in the last hour, please use another payment method or try again later")
				}
			}
		}
	}

	initialStatus := StatusPending
	if s.getSettingBool(ctx, "order-settings", "auto_confirm_orders", false) {
		initialStatus = StatusConfirmed
	}

	meta := OrderMetadata{
		HandoverPIN: handoverPIN,
		DeliveryOTP: deliveryOTP,
		VisitorIP:   visitorIP,
		UserAgent:   userAgent,
		CallStatus:  "PENDING",
		IsPriority:  req.IsPriority && orderFixRequiresRider(orderType),

		PrescriptionDigital: strings.TrimSpace(req.PrescriptionDigital),

		IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
		Fingerprint:    orderFingerprint(customerID, req, payMethod),
	}
	metaJSON, _ := json.Marshal(meta)

	orderRecord := &models.Order{
		ID:                   uuid.New(),
		UserID:               customerID,
		MerchantID:           req.MerchantID,
		CouponID:             couponID,
		OrderNumber:          orderNumber,
		OrderType:            orderType,
		Status:               initialStatus,
		Subtotal:             subtotalPaisa,
		DeliveryFee:          deliveryFeePaisa,
		ServiceFee:           serviceFeePaisa,
		TaxAmount:            taxPaisa,
		DiscountAmount:       discountPaisa,
		TipAmount:            tipPaisa,
		TotalAmount:          totalPaisa,
		PaymentMethod:        &payMethod,
		PaymentStatus:        PaymentStatusPending,
		CountryCode:          pricing.Market.Code,
		Currency:             pricing.Market.Currency,
		CountryID:            merchantCountryID,
		ZoneID:               merchantZoneID,
		PickupZoneID:         merchantZoneID,
		DeliveryAddress:      &req.DeliveryAddress,
		DeliveryLocation:     models.NewGeoPoint(req.DeliveryLat, req.DeliveryLng),
		DeliveryNote:         StrPtr(req.SpecialInstructions),
		ScheduledAt:          req.ScheduledAt,
		Metadata:             models.JSON(metaJSON),
		DropoffMode:          normalizeDropoffMode(req.DropoffMode),
		PrescriptionURL:      StrPtr(strings.TrimSpace(req.PrescriptionURL)),
		InternalPrepTimeMins: pricing.MerchantCfg.AvgPrepTimeMins,
		EstimatedPrepTime:    pricing.MerchantCfg.CustomerDeliveryTimeMins,
	}

	guard := CreateOrderOptions{
		IdempotencyKey:  meta.IdempotencyKey,
		Fingerprint:     meta.Fingerprint,
		DuplicateWindow: time.Duration(s.getSettingInt64(ctx, "order-settings", "duplicate_window_sec", defaultDuplicateWindowSec)) * time.Second,
		MaxOpenOrders:   int(s.getSettingInt64(ctx, "order-settings", "max_open_orders_per_user", defaultMaxOpenOrders)),
	}
	if err := s.repo.CreateOrderGuarded(ctx, orderRecord, orderItems, guard); err != nil {
		if isTypedCheckoutError(err) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	// Automatically decrement tracked inventory & record merchant_stock_logs
	s.adjustTrackedStockForOrder(ctx, req.MerchantID, orderRecord.OrderNumber, orderItems, true)

	// 24h Click-to-Order Ad ROAS Attribution (non-blocking — never fails checkout)
	s.attributeOrderToAd(ctx, orderRecord, req.AdClickID)

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderPlaced, orderRecord.ID.String(), events.OrderPlacedPayload{
			OrderID:    orderRecord.ID.String(),
			UserID:     customerID.String(),
			MerchantID: req.MerchantID.String(),
			Total:      totalPaisa,
			Address:    req.DeliveryAddress,
			Lat:        req.DeliveryLat,
			Lng:        req.DeliveryLng,
		})
	}

	// Merchant auto-accept: applied after the order is committed, through the normal lifecycle.
	// Failures are logged and never fail checkout.
	s.autoAcceptNewOrder(ctx, orderRecord)

	if s.mailer != nil && s.db != nil {
		go func(o models.Order, items []models.OrderItem, custID, merchID uuid.UUID, addr string) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			var user models.User
			if err := s.db.WithContext(bgCtx).Select("full_name", "email").Where("id = ?", custID).First(&user).Error; err != nil || user.Email == nil || *user.Email == "" {
				return
			}
			merchantName := "KAZI Partner"
			var merchant models.Merchant
			if err := s.db.WithContext(bgCtx).Select("business_name").Where("id = ?", merchID).First(&merchant).Error; err == nil && merchant.BusinessName != "" {
				merchantName = merchant.BusinessName
			}
			emailItems := make([]email.OrderEmailItem, 0, len(items))
			for _, it := range items {
				emailItems = append(emailItems, email.OrderEmailItem{
					Name:     it.ProductName,
					Quantity: it.Quantity,
					Price:    float64(it.TotalPrice) / 100.0,
				})
			}
			payMethod := "COD"
			if o.PaymentMethod != nil && *o.PaymentMethod != "" {
				payMethod = *o.PaymentMethod
			}
			_ = s.mailer.SendOrderConfirmation(bgCtx, *user.Email, email.OrderEmailData{
				CustomerName:    user.FullName,
				OrderNumber:     o.OrderNumber,
				MerchantName:    merchantName,
				DeliveryAddress: addr,
				PaymentMethod:   payMethod,
				SubtotalTaka:    float64(o.Subtotal) / 100.0,
				DeliveryFeeTaka: float64(o.DeliveryFee) / 100.0,
				DiscountTaka:    float64(o.DiscountAmount) / 100.0,
				TotalTaka:       float64(o.TotalAmount) / 100.0,
				Items:           emailItems,
				CreatedAt:       o.CreatedAt,
			})
		}(*orderRecord, orderItems, customerID, req.MerchantID, req.DeliveryAddress)
	}

	// Pharmacy direct-to-rider + Admin visibility & no-rider urgent alert
	if s.db != nil {
		go func(ord models.Order) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var mInfo struct {
				UserID       uuid.UUID
				BusinessName string
				BusinessType string
				Lat          float64
				Lng          float64
			}
			if err := s.db.WithContext(bgCtx).Raw(`
				SELECT user_id, business_name, COALESCE(business_type, '') AS business_type,
				       COALESCE(ST_Y(location::geometry), 0) AS lat, COALESCE(ST_X(location::geometry), 0) AS lng
				FROM merchants WHERE id = ? LIMIT 1
			`, ord.MerchantID).Scan(&mInfo).Error; err != nil || strings.ToLower(mInfo.BusinessType) != "pharmacy" {
				return
			}

			// 1) Notify Pharmacy Merchant immediately
			if s.notifier != nil && mInfo.UserID != uuid.Nil {
				s.notifier.Notify(bgCtx, mInfo.UserID, "PHARMACY_NEW_ORDER",
					"New Pharmacy Order",
					fmt.Sprintf("Order %s received â€” prepare medicines for direct rider pickup (No KDS).", ord.OrderNumber),
					map[string]interface{}{"order_id": ord.ID.String(), "order_number": ord.OrderNumber, "urgent": true})
			}

			// 2) Find nearest online driver (prioritizing 24/7 Pharmacy Zone riders)
			var driverUserID uuid.UUID
			if mInfo.Lat != 0 || mInfo.Lng != 0 {
				_ = s.db.WithContext(bgCtx).Raw(`
					SELECT user_id FROM drivers
					WHERE status = 'online' AND is_verified = true AND deleted_at IS NULL
					  AND current_location IS NOT NULL
					  AND ST_DWithin(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 15000)
					ORDER BY is_pharmacy_24_7 DESC,
					         ST_Distance(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) ASC
					LIMIT 1
				`, mInfo.Lng, mInfo.Lat, mInfo.Lng, mInfo.Lat).Scan(&driverUserID).Error
			} else {
				_ = s.db.WithContext(bgCtx).Raw(`
					SELECT user_id FROM drivers
					WHERE status = 'online' AND is_verified = true AND deleted_at IS NULL
					ORDER BY is_pharmacy_24_7 DESC, updated_at DESC LIMIT 1
				`).Scan(&driverUserID).Error
			}

			var adminIDs []uuid.UUID
			_ = s.db.WithContext(bgCtx).Raw(`SELECT id FROM users WHERE role IN ('admin', 'super_admin') AND deleted_at IS NULL`).Scan(&adminIDs).Error

			if driverUserID != uuid.Nil {
				// Direct rider notification (bypassing KDS)
				if s.notifier != nil {
					s.notifier.Notify(bgCtx, driverUserID, "PHARMACY_DIRECT_DISPATCH",
						"Urgent Pharmacy Pickup",
						fmt.Sprintf("Pickup from %s for Order %s", mInfo.BusinessName, ord.OrderNumber),
						map[string]interface{}{"order_id": ord.ID.String(), "order_number": ord.OrderNumber})
					for _, aid := range adminIDs {
						s.notifier.Notify(bgCtx, aid, "PHARMACY_ORDER_CREATED",
							"Pharmacy Order Dispatched",
							fmt.Sprintf("Order %s (%s) â€” rider alerted directly.", ord.OrderNumber, mInfo.BusinessName),
							map[string]interface{}{"order_id": ord.ID.String(), "order_number": ord.OrderNumber})
					}
				}
			} else {
				// NO RIDER FOUND: Urgent alert + alarm sound for Admin Control Center
				if s.notifier != nil {
					for _, aid := range adminIDs {
						s.notifier.Notify(bgCtx, aid, "NO_RIDER_PHARMACY_ALERT",
							"URGENT: No Rider for Pharmacy Order!",
							fmt.Sprintf("Order %s at %s has NO available rider! Assign manually or contact customer.", ord.OrderNumber, mInfo.BusinessName),
							map[string]interface{}{"order_id": ord.ID.String(), "order_number": ord.OrderNumber, "urgent": true, "sound": "alarm"})
					}
				}
				_ = s.db.WithContext(bgCtx).Exec(`
					INSERT INTO anomaly_alerts (id, alert_type, severity, title, description, status, metadata, created_at)
					VALUES (gen_random_uuid(), 'no_rider_pharmacy', 'critical', ?, ?, 'open', ?::jsonb, now())
				`, fmt.Sprintf("No Rider: Pharmacy Order %s", ord.OrderNumber),
					fmt.Sprintf("Order %s at %s could not find an online rider. Manual resolution required.", ord.OrderNumber, mInfo.BusinessName),
					fmt.Sprintf(`{"order_id":"%s","merchant_id":"%s"}`, ord.ID.String(), ord.MerchantID.String())).Error
			}
		}(*orderRecord)
	}

	return orderRecord, nil
}

func (s *orderService) GetOrderByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *orderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	return s.repo.FindByOrderNumber(ctx, orderNumber)
}

func (s *orderService) GetCustomerOrders(ctx context.Context, customerID uuid.UUID, status *string, limit, offset int) ([]models.Order, error) {
	return s.repo.FindOrdersByCustomer(ctx, customerID, status, limit, offset)
}

func (s *orderService) GetMerchantActiveOrders(ctx context.Context, merchantID uuid.UUID) ([]models.Order, error) {
	return s.repo.FindActiveOrdersByMerchant(ctx, merchantID)
}

func (s *orderService) GetMerchantAllOrders(ctx context.Context, merchantID uuid.UUID, status *string, limit, offset int) ([]models.Order, error) {
	return s.repo.FindAllOrdersByMerchant(ctx, merchantID, status, limit, offset)
}

var validOrderStatuses = map[string]bool{
	StatusPending:     true,
	StatusNegotiating: true,
	StatusConfirmed:   true,
	StatusPreparing:   true,
	StatusReady:       true,
	StatusPickedUp:    true,
	StatusOnTheWay:    true,
	StatusDelivered:   true,
	StatusCancelled:   true,
	StatusRefunded:    true,
}

func (s *orderService) CanAccessMerchant(ctx context.Context, userID uuid.UUID, role string, merchantID uuid.UUID) bool {
	r := strings.ToLower(strings.TrimSpace(role))
	if r == "admin" || r == "super_admin" {
		return true
	}
	if userID == uuid.Nil {
		return false
	}
	var cnt int64
	_ = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::bigint FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		merchantID, userID,
	).Scan(&cnt).Error
	if cnt > 0 {
		return true
	}
	var staffCnt int64
	_ = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::bigint FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true`,
		merchantID, userID,
	).Scan(&staffCnt).Error
	return staffCnt > 0
}

func (s *orderService) CanUpdateOrderStatus(ctx context.Context, userID uuid.UUID, role string, orderID uuid.UUID, newStatus string) error {
	target := strings.ToLower(strings.TrimSpace(newStatus))
	if !validOrderStatuses[target] {
		return fmt.Errorf("invalid order status: %q", newStatus)
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}

	r := strings.ToLower(strings.TrimSpace(role))
	hasRider := o.DriverID != nil && *o.DriverID != uuid.Nil
	if r == "admin" || r == "super_admin" {
		return validateStatusTransitionFor(actorAdmin, o.OrderType, o.Status, target, hasRider)
	}

	if s.CanAccessMerchant(ctx, userID, role, o.MerchantID) {
		if orderFixIsUnpaidOnline(o.PaymentStatus, o.PaymentMethod, o.Status) &&
			(target == StatusConfirmed || target == StatusPreparing || target == StatusReady) {
			return ErrAwaitingPayment
		}
		return validateStatusTransitionFor(actorMerchant, o.OrderType, o.Status, target, hasRider)
	}

	if hasRider {
		var drv struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := s.db.WithContext(ctx).Table("drivers").Select("id").
			Where("user_id = ? AND deleted_at IS NULL", userID).Take(&drv).Error; err == nil && drv.ID == *o.DriverID {
			return validateStatusTransitionFor(actorDriver, o.OrderType, o.Status, target, hasRider)
		}
	}

	return errors.New("unauthorized: you are not allowed to update this order's status")
}

func (s *orderService) UpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string) error {
	target := strings.ToLower(strings.TrimSpace(status))
	if !validOrderStatuses[target] {
		return fmt.Errorf("invalid order status: %q", status)
	}
	old, _ := s.repo.FindByID(ctx, orderID)
	oldStatus := ""
	if old != nil {
		oldStatus = old.Status
	}

	if err := s.repo.UpdateStatus(ctx, orderID, target, actorID, notes); err != nil {
		return err
	}

	if target == StatusCancelled && old != nil && oldStatus != StatusCancelled {
		var items []models.OrderItem
		if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error; err == nil && len(items) > 0 {
			s.adjustTrackedStockForOrder(ctx, old.MerchantID, old.OrderNumber, items, false)
		}
	}

	if target == StatusDelivered && oldStatus != StatusDelivered {
		if err := s.AwardDeliveryLoyaltyPoints(ctx, orderID); err != nil {
			log.Printf("[order] loyalty points award failed for order %s: %v", orderID, err)
		}
		if s.referral != nil && old != nil {
			if err := s.referral.QualifyReferral(ctx, old.UserID, "customer"); err != nil {
				log.Printf("[order] referral qualification failed for order %s: %v", orderID, err)
			}
		}
	}

	// Money: settle the delivered order in the finance journal (idempotent), or reverse it on refund.
	if target == StatusDelivered && oldStatus != StatusDelivered {
		if res, err := finance.SettleDeliveredOrder(ctx, s.db, orderID); err != nil {
			log.Printf("[order] finance settlement failed for order %s: %v", orderID, err)
		} else if res != nil && res.Created && old != nil && old.DriverID != nil && *old.DriverID != uuid.Nil {
			_ = s.db.WithContext(ctx).Exec(`UPDATE drivers SET total_deliveries = total_deliveries + 1, updated_at = now() WHERE id = ?`, *old.DriverID).Error
		}
	}
	if (target == StatusDelivered || target == StatusCancelled) && oldStatus != target && old != nil && old.DriverID != nil && *old.DriverID != uuid.Nil {
		s.syncDriverAvailabilityAfterOrder(ctx, *old.DriverID)
	}
	if target == StatusRefunded {
		if oldStatus == StatusDelivered {
			if _, err := finance.ReverseOrderSettlement(ctx, s.db, orderID, "order refunded"); err != nil {
				log.Printf("[order] finance reversal failed for order %s: %v", orderID, err)
			}
		}
		if old != nil && old.PaymentStatus == "paid" && old.TotalAmount > 0 {
			now := time.Now()
			_ = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				var ord models.Order
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Select("id, user_id, total_amount, payment_status, order_number, payment_method").
					First(&ord, "id = ?", orderID).Error; err != nil {
					return err
				}
				if ord.PaymentStatus != "paid" {
					return nil // already refunded or not paid
				}
				if err := tx.Model(&models.Order{}).Where("id = ?", orderID).
					Updates(map[string]interface{}{
						"payment_status": "refunded",
						"updated_at":     now,
					}).Error; err != nil {
					return err
				}
				var wRow struct {
					ID      uuid.UUID `gorm:"column:id"`
					Balance int64     `gorm:"column:balance"`
				}
				if err := tx.Raw(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
					VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
					ON CONFLICT (user_id) DO UPDATE
					SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
					RETURNING id, balance
				`, ord.UserID, ord.TotalAmount, now, now).Scan(&wRow).Error; err != nil {
					return err
				}
				pm := "ONLINE"
				if ord.PaymentMethod != nil && *ord.PaymentMethod != "" {
					pm = strings.ToUpper(*ord.PaymentMethod)
				}
				desc := fmt.Sprintf("Refund for order %s (%s) credited to KAZI Wallet", ord.OrderNumber, pm)
				return tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (?, ?, 'refund', ?, ?, 'order', ?, ?, ?)
				`, uuid.New(), wRow.ID, ord.TotalAmount, wRow.Balance, ord.ID, desc, now).Error
			})
		}
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: oldStatus,
			NewStatus: target,
		})
	}

	return nil
}

// syncDriverAvailabilityAfterOrder recomputes a driver's remaining active deliveries/rides/parcels
// whenever an assigned order finishes (delivered or cancelled) and flips drivers.status from 'busy'
// back to 'online' when capacity is free. Prevents riders from getting stuck in 'busy' after Admin
// status overrides or cancellations.
func (s *orderService) syncDriverAvailabilityAfterOrder(ctx context.Context, driverID uuid.UUID) {
	if s.db == nil || driverID == uuid.Nil {
		return
	}
	var counts struct {
		ActiveOrders int `gorm:"column:active_orders"`
		ActiveTotal  int `gorm:"column:active_total"`
		MaxCapacity  int `gorm:"column:max_capacity"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*)::int FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded') AND archived_at IS NULL) AS active_orders,
			(
				(SELECT COUNT(*)::int FROM orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled','refunded') AND archived_at IS NULL) +
				(SELECT COUNT(*)::int FROM ride_trips WHERE driver_id = ? AND status NOT IN ('completed','cancelled')) +
				(SELECT COUNT(*)::int FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled'))
			) AS active_total,
			GREATEST(COALESCE(d.max_concurrent_orders, 1), 1) AS max_capacity
		FROM drivers d
		WHERE d.id = ? AND d.deleted_at IS NULL
	`, driverID, driverID, driverID, driverID, driverID).Scan(&counts).Error
	if err != nil {
		log.Printf("[order] syncDriverAvailabilityAfterOrder query failed for driver %s: %v", driverID, err)
		return
	}
	if counts.ActiveTotal < counts.MaxCapacity {
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE drivers
			SET current_active_orders = ?,
			    status = CASE WHEN status = 'busy' THEN 'online' ELSE status END,
			    updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`, counts.ActiveOrders, driverID).Error
	} else {
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE drivers
			SET current_active_orders = ?,
			    updated_at = NOW()
			WHERE id = ? AND deleted_at IS NULL
		`, counts.ActiveOrders, driverID).Error
	}
}

// AdminUpdateStatus applies an admin status override through the same lifecycle graph, row lock,
// refund and stock handling as every other actor. externalCarrier marks orders handed to a 3PL
// courier, which satisfy the "rider assigned" requirement for pickup/delivery.
func (s *orderService) AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error {
	return s.AdminForceUpdateStatus(ctx, orderID, status, actorID, notes, externalCarrier, false)
}

func (s *orderService) AdminForceUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool, force bool) error {
	target := strings.ToLower(strings.TrimSpace(status))
	if !validOrderStatuses[target] {
		return fmt.Errorf("invalid order status: %q", status)
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}
	hasRider := externalCarrier || (o.DriverID != nil && *o.DriverID != uuid.Nil)
	finalNotes := strings.TrimSpace(notes)
	if force && !hasRider && orderFixRequiresRider(o.OrderType) && needsRider(target) {
		if len(finalNotes) < 3 {
			return &TransitionError{
				From: o.Status,
				To:   target,
				Msg:  "A reason (at least 3 characters) is required to force-update status without an assigned rider",
			}
		}
		hasRider = true
		finalNotes = "[Admin Force Override — no rider assigned] " + finalNotes
	}
	if err := validateStatusTransitionFor(actorAdmin, o.OrderType, o.Status, target, hasRider); err != nil {
		return err
	}
	return s.UpdateStatus(ctx, orderID, target, actorID, finalNotes)
}

func (s *orderService) UpdateStaffNotes(ctx context.Context, orderID uuid.UUID, staffNotes, callStatus string) error {
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}

	var meta OrderMetadata
	if len(o.Metadata) > 0 {
		_ = json.Unmarshal([]byte(o.Metadata), &meta)
	}
	if staffNotes != "" {
		meta.StaffNotes = staffNotes
	}
	if callStatus != "" {
		meta.CallStatus = callStatus
	}
	metaJSON, _ := json.Marshal(meta)

	return s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).
		Update("metadata", models.JSON(metaJSON)).Error
}

func (s *orderService) ValidateCoupon(ctx context.Context, code string, orderAmount float64) (*CouponInfo, float64, error) {
	amountPaisa := ToPaisa(orderAmount)
	coupon, discountPaisa, err := s.repo.ValidateCoupon(ctx, code, amountPaisa)
	if err != nil {
		return nil, 0, err
	}
	return CouponInfoFromModel(coupon), FromPaisa(discountPaisa), nil
}
