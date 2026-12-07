package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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
	UpdateStaffNotes(ctx context.Context, orderID uuid.UUID, staffNotes, callStatus string) error
	CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error
	AddTip(ctx context.Context, orderID, userID uuid.UUID, tipBDT float64) (*models.Order, error)
	UploadDeliveryPhoto(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, photoURL string) error
	UpdateDropoffMode(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, mode string) (string, error)
	ChangeAddress(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req ChangeAddressRequest) (*ChangeAddressResponse, error)
	GetReorderPayload(ctx context.Context, orderID, userID uuid.UUID) (*OrderResponse, error)
	ValidateCoupon(ctx context.Context, code string, amountBDT float64) (*CouponInfo, float64, error)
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
// a pending referral once the customer's first order is delivered) — kept narrow so order doesn't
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
	if m.isBD() {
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
	if !hasDelCfg && m.isBD() {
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

	if strings.EqualFold(payMethod, PaymentMethodCOD) {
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
		ID:               uuid.New(),
		UserID:           customerID,
		MerchantID:       req.MerchantID,
		CouponID:         couponID,
		OrderNumber:      orderNumber,
		OrderType:        orderType,
		Status:           initialStatus,
		Subtotal:         subtotalPaisa,
		DeliveryFee:      deliveryFeePaisa,
		ServiceFee:       serviceFeePaisa,
		TaxAmount:        taxPaisa,
		DiscountAmount:   discountPaisa,
		TipAmount:        tipPaisa,
		TotalAmount:      totalPaisa,
		PaymentMethod:    &payMethod,
		PaymentStatus:    PaymentStatusPending,
		CountryCode:      pricing.Market.Code,
		Currency:         pricing.Market.Currency,
		DeliveryAddress:  &req.DeliveryAddress,
		DeliveryLocation: models.NewGeoPoint(req.DeliveryLat, req.DeliveryLng),
		DeliveryNote:     StrPtr(req.SpecialInstructions),
		ScheduledAt:      req.ScheduledAt,
		Metadata:         models.JSON(metaJSON),
		DropoffMode:      normalizeDropoffMode(req.DropoffMode),
		PrescriptionURL:  StrPtr(strings.TrimSpace(req.PrescriptionURL)),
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
					fmt.Sprintf("Order %s received — prepare medicines for direct rider pickup (No KDS).", ord.OrderNumber),
					map[string]interface{}{"order_id": ord.ID.String(), "order_number": ord.OrderNumber, "urgent": true})
			}

			// 2) Find nearest online driver (prioritizing 24/7 Pharmacy Zone riders)
			var driverUserID uuid.UUID
			if mInfo.Lat != 0 || mInfo.Lng != 0 {
				_ = s.db.WithContext(bgCtx).Raw(`
					SELECT user_id FROM drivers
					WHERE is_online = true AND is_available = true AND deleted_at IS NULL
					  AND current_location IS NOT NULL
					  AND ST_DWithin(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 15000)
					ORDER BY is_pharmacy_24_7 DESC,
					         ST_Distance(current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) ASC
					LIMIT 1
				`, mInfo.Lng, mInfo.Lat, mInfo.Lng, mInfo.Lat).Scan(&driverUserID).Error
			} else {
				_ = s.db.WithContext(bgCtx).Raw(`
					SELECT user_id FROM drivers
					WHERE is_online = true AND is_available = true AND deleted_at IS NULL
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
							fmt.Sprintf("Order %s (%s) — rider alerted directly.", ord.OrderNumber, mInfo.BusinessName),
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

// AdminUpdateStatus applies an admin status override through the same lifecycle graph, row lock,
// refund and stock handling as every other actor. externalCarrier marks orders handed to a 3PL
// courier, which satisfy the "rider assigned" requirement for pickup/delivery.
func (s *orderService) AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error {
	target := strings.ToLower(strings.TrimSpace(status))
	if !validOrderStatuses[target] {
		return fmt.Errorf("invalid order status: %q", status)
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}
	hasRider := externalCarrier || (o.DriverID != nil && *o.DriverID != uuid.Nil)
	if err := validateStatusTransitionFor(actorAdmin, o.OrderType, o.Status, target, hasRider); err != nil {
		return err
	}
	return s.UpdateStatus(ctx, orderID, target, actorID, notes)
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

func (s *orderService) ValidateCoupon(ctx context.Context, code string, amountBDT float64) (*CouponInfo, float64, error) {
	amountPaisa := ToPaisa(amountBDT)
	coupon, discountPaisa, err := s.repo.ValidateCoupon(ctx, code, amountPaisa)
	if err != nil {
		return nil, 0, err
	}
	return CouponInfoFromModel(coupon), FromPaisa(discountPaisa), nil
}

func (s *orderService) CreateReview(ctx context.Context, customerID uuid.UUID, req *CreateReviewRequest) (*models.Review, error) {
	if !s.getSettingBool(ctx, "products", "allow_customer_reviews", true) {
		return nil, errors.New("customer reviews are currently disabled")
	}

	order, err := s.repo.FindByID(ctx, req.OrderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}

	if order.UserID != customerID {
		return nil, errors.New("unauthorized to review this order")
	}

	// products.verified_purchase_only: when on, only delivered orders can be reviewed; when off,
	// any order that was not cancelled/refunded may be (it is then stored as unverified).
	verifiedOnly := s.getSettingBool(ctx, "products", "verified_purchase_only", true)
	if verifiedOnly && order.Status != StatusDelivered {
		return nil, errors.New("only delivered orders can be reviewed")
	}
	if order.Status == StatusCancelled || order.Status == StatusRefunded {
		return nil, errors.New("cancelled or refunded orders cannot be reviewed")
	}

	targetType := "merchant"
	targetID := order.MerchantID
	if req.MerchantID != uuid.Nil && req.MerchantID != order.MerchantID {
		return nil, errors.New("This restaurant does not belong to the order")
	}

	review := &models.Review{
		UserID:     customerID,
		OrderID:    req.OrderID,
		MerchantID: &targetID,
		TargetType: &targetType,
		TargetID:   targetID,
		Rating:     float64(req.StoreRating),
		Comment:    StrPtr(req.Comment),
		IsVerified: order.Status == StatusDelivered,
	}

	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	// A single review form also lets the customer rate the delivery rider —
	// stored as its own review row (target_type "driver") so it feeds the
	// same admin moderation list and the rider's own "my reviews" page.
	if req.RiderRating > 0 && order.DriverID != nil {
		driverTargetType := "driver"
		driverReview := &models.Review{
			UserID:     customerID,
			OrderID:    req.OrderID,
			DriverID:   order.DriverID,
			TargetType: &driverTargetType,
			TargetID:   *order.DriverID,
			Rating:     float64(req.RiderRating),
			Comment:    StrPtr(req.Comment),
			IsVerified: order.Status == StatusDelivered,
		}
		if err := s.repo.CreateReview(ctx, driverReview); err != nil && !errors.Is(err, ErrReviewExists) {
			return nil, fmt.Errorf("failed to create rider review: %w", err)
		}
	}

	// Lets the order list flag this order as "already rated" without a
	// separate lookup (orders.rating_customer was previously unused).
	_ = s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", order.ID).
		Update("rating_customer", float64(req.StoreRating))

	return review, nil
}

func (s *orderService) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	return s.repo.GetActiveFlashSales(ctx)
}

func (s *orderService) GetActiveCampaigns(ctx context.Context) ([]models.Coupon, error) {
	var campaigns []models.Coupon
	now := time.Now()
	err := s.db.WithContext(ctx).
		Where("is_active = ? AND starts_at <= ? AND expires_at >= ?", true, now, now).
		Order("created_at DESC").
		Limit(20).
		Find(&campaigns).Error
	return campaigns, err
}

func (s *orderService) CreateSupportTicket(ctx context.Context, userID uuid.UUID, req *CreateSupportTicketRequest) (*models.SupportTicket, error) {
	ticketNumber := fmt.Sprintf("TKT-%s-%s", time.Now().Format("060102"), security.GenerateCryptoNumber(6))
	ticket := &models.SupportTicket{
		TicketNumber: ticketNumber,
		UserID:       userID,
		OrderID:      req.OrderID,
		Subject:      StrPtr(req.Subject),
		Description:  StrPtr(req.Description),
		Status:       TicketStatusOpen,
		Priority:     "normal",
	}
	if req.Category != "" {
		ticket.Category = &req.Category
	}
	if err := s.repo.CreateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create support ticket: %w", err)
	}
	return ticket, nil
}

func (s *orderService) GetCustomerTickets(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, error) {
	return s.repo.GetSupportTicketsByUser(ctx, userID, limit, offset)
}

func (s *orderService) GetTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	return s.repo.GetSupportTicketByID(ctx, id)
}

func (s *orderService) GetAllTickets(ctx context.Context, status *string, limit, offset int) ([]models.SupportTicket, error) {
	return s.repo.GetAllSupportTickets(ctx, status, limit, offset)
}

func (s *orderService) UpdateTicket(ctx context.Context, id uuid.UUID, req *UpdateSupportTicketRequest) (*models.SupportTicket, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, id)
	if err != nil || ticket == nil {
		return nil, errors.New("ticket not found")
	}
	if req.Status != "" {
		ticket.Status = req.Status
	}
	if req.AssignedTo != nil {
		ticket.AssignedTo = req.AssignedTo
	}
	if req.Priority != "" {
		ticket.Priority = req.Priority
	}
	if err := s.repo.UpdateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to update ticket: %w", err)
	}
	return ticket, nil
}

func (s *orderService) CreateRefundClaim(ctx context.Context, userID uuid.UUID, req *CreateRefundClaimRequest) (*RefundClaim, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, req.SupportTicketID)
	if err != nil || ticket == nil {
		return nil, errors.New("support ticket not found")
	}
	if ticket.UserID != userID {
		return nil, errors.New("unauthorized to create refund for this ticket")
	}

	claim := &RefundClaim{
		SupportTicketID: req.SupportTicketID,
		OrderID:         req.OrderID,
		UserID:          userID,
		RequestedAmount: ToPaisa(req.RequestedAmount),
		Reason:          StrPtr(req.Reason),
		Status:          RefundStatusPending,
	}
	if err := s.repo.CreateRefundClaim(ctx, claim); err != nil {
		return nil, fmt.Errorf("failed to create refund claim: %w", err)
	}
	return claim, nil
}

func (s *orderService) GetRefundClaims(ctx context.Context, status *string, limit, offset int) ([]RefundClaim, error) {
	return s.repo.GetAllRefundClaims(ctx, status, limit, offset)
}

// checkClaimStatusChange keeps this path from moving money state: approving credits the wallet and
// must go through the admin review (PUT /admin/refund-claims/{id}/review), which does both together.
func checkClaimStatusChange(current, next string) error {
	if next != "rejected" {
		return errors.New("approve refunds from the admin refund review, which also credits the money")
	}
	if current != "pending" {
		return errors.New("this refund claim has already been processed")
	}
	return nil
}

func (s *orderService) UpdateRefundClaim(ctx context.Context, id uuid.UUID, req *UpdateRefundClaimRequest, approvedByID uuid.UUID) (*RefundClaim, error) {
	var claim RefundClaim
	if err := s.db.WithContext(ctx).First(&claim, "id = ?", id).Error; err != nil {
		return nil, errors.New("refund claim not found")
	}
	if err := checkClaimStatusChange(claim.Status, req.Status); err != nil {
		return nil, err
	}

	claim.Status = req.Status
	claim.ApprovedByID = &approvedByID

	if err := s.repo.UpdateRefundClaim(ctx, &claim); err != nil {
		return nil, fmt.Errorf("failed to update refund claim: %w", err)
	}
	return &claim, nil
}

func (s *orderService) CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error {
	orderRecord, err := s.repo.FindByID(ctx, orderID)
	if err != nil || orderRecord == nil {
		return errors.New("order not found")
	}
	callerRole := strings.ToLower(strings.TrimSpace(role))
	callerIsAdmin := callerRole == "admin" || callerRole == "super_admin"
	callerIsOrderMerchant := callerRole == "merchant" && s.CanAccessMerchant(ctx, userID, role, orderRecord.MerchantID)
	callerIsAssignedRider := false
	if orderRecord.DriverID != nil && *orderRecord.DriverID != uuid.Nil && s.db != nil {
		var drv struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := s.db.WithContext(ctx).Table("drivers").Select("id").Where("user_id = ? AND deleted_at IS NULL", userID).Take(&drv).Error; err == nil {
			if drv.ID == *orderRecord.DriverID {
				callerIsAssignedRider = true
			}
		}
	}

	if !callerIsAdmin && !callerIsOrderMerchant && !callerIsAssignedRider && orderRecord.UserID != userID {
		return errors.New("unauthorized to cancel this order")
	}

	isStaffOrRider := callerIsAdmin || callerIsOrderMerchant || callerIsAssignedRider
	if !isStaffOrRider {
		// Once a rider has accepted/been assigned to this order, customer can no longer cancel directly.
		// Customer should call the rider or contact support; rider or admin can cancel it.
		if orderRecord.DriverID != nil && *orderRecord.DriverID != uuid.Nil {
			return &TransitionError{From: orderRecord.Status, To: StatusCancelled,
				Msg: "Rider is already confirmed for this order. Please call your rider or contact support to request cancellation."}
		}
		switch orderRecord.Status {
		case "pending", "placed", "confirmed", "PLACED":
			// allowed
		default:
			return fmt.Errorf("order cannot be cancelled once status is %s", orderRecord.Status)
		}
		// order-settings.customer_cancel_window_min: once a merchant has accepted the order, a customer
		// may only cancel within this many minutes of placing it. Pending orders stay freely cancellable.
		if orderRecord.Status != StatusPending && orderRecord.Status != "placed" && orderRecord.Status != "PLACED" {
			window := s.getSettingInt64(ctx, "order-settings", "customer_cancel_window_min", 5)
			if window >= 0 && time.Since(orderRecord.CreatedAt) > time.Duration(window)*time.Minute {
				return fmt.Errorf("the %d-minute free cancellation window has passed, please contact support", window)
			}
		}
	} else {
		// Admin, assigned rider, or merchant can cancel any active non-terminal order
		switch orderRecord.Status {
		case StatusDelivered, StatusCancelled, StatusRefunded:
			return fmt.Errorf("order cannot be cancelled once status is %s", orderRecord.Status)
		}
	}

	now := time.Now().UTC()
	if reason == "" {
		if callerIsAssignedRider {
			reason = "Cancelled by rider (customer requested)"
		} else if callerIsAdmin {
			reason = "Cancelled by admin"
		} else {
			reason = "Cancelled by customer"
		}
	}
	cancelledBy := role
	if callerIsAssignedRider && !callerIsAdmin {
		cancelledBy = "rider"
	} else if cancelledBy == "" {
		cancelledBy = "customer"
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(
			`UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = ?, updated_at = ?
			 WHERE id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')`,
			now, reason, cancelledBy, now, orderID,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return &TransitionError{From: orderRecord.Status, To: StatusCancelled,
				Msg: "The order status just changed and it can no longer be cancelled"}
		}
		return refundWalletForOrder(tx, orderID)
	}); err != nil {
		return err
	}

	// Restore tracked stock for cancelled order items
	var items []models.OrderItem
	if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error; err == nil && len(items) > 0 {
		s.adjustTrackedStockForOrder(ctx, orderRecord.MerchantID, orderRecord.OrderNumber, items, false)
	}
	return nil
}

// adjustTrackedStockForOrder atomically decrements (deduct=true) or restores (deduct=false)
// products with track_stock = true and records merchant_stock_logs entries.
func (s *orderService) adjustTrackedStockForOrder(ctx context.Context, merchantID uuid.UUID, orderNumber string, items []models.OrderItem, deduct bool) {
	if s.db == nil || merchantID == uuid.Nil || len(items) == 0 {
		return
	}
	for _, it := range items {
		if it.ProductID == uuid.Nil || it.Quantity <= 0 {
			continue
		}
		pid := it.ProductID
		delta := it.Quantity
		reason := "return"
		note := fmt.Sprintf("Restored from cancelled order #%s", orderNumber)
		if deduct {
			delta = -it.Quantity
			reason = "order"
			note = fmt.Sprintf("Customer order #%s", orderNumber)
		}

		res := s.db.WithContext(ctx).Exec(`
			UPDATE products
			SET stock_quantity = GREATEST(0, COALESCE(stock_quantity, 0) + ?),
			    is_available = CASE
			        WHEN GREATEST(0, COALESCE(stock_quantity, 0) + ?) <= 0 THEN false
			        ELSE true
			    END,
			    updated_at = NOW()
			WHERE id = ? AND merchant_id = ? AND track_stock = true AND deleted_at IS NULL`,
			delta, delta, pid, merchantID,
		)
		if res.Error == nil && res.RowsAffected > 0 {
			_ = s.db.WithContext(ctx).Exec(`
				INSERT INTO merchant_stock_logs (id, product_id, merchant_id, change_qty, reason, reference_id, notes, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, NOW())`,
				pid, merchantID, delta, reason, orderNumber, note,
			)
		}
	}
}

func (s *orderService) AddTip(ctx context.Context, orderID, userID uuid.UUID, tipBDT float64) (*models.Order, error) {
	orderRecord, err := s.repo.FindByID(ctx, orderID)
	if err != nil || orderRecord == nil {
		return nil, errors.New("order not found")
	}
	if orderRecord.UserID != userID {
		return nil, errors.New("unauthorized to tip on this order")
	}
	tipPaisa := ToPaisa(tipBDT)
	if tipPaisa <= 0 {
		return nil, errors.New("tip must be positive")
	}
	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET tip_amount = tip_amount + ?, total_amount = total_amount + ?, updated_at = ? WHERE id = ?`,
		tipPaisa, tipPaisa, now, orderID,
	).Error; err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, orderID)
}

func (s *orderService) UploadDeliveryPhoto(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, photoURL string) error {
	var o struct {
		ID       uuid.UUID  `gorm:"column:id"`
		DriverID *uuid.UUID `gorm:"column:driver_id"`
	}
	if err := s.db.WithContext(ctx).Table("orders").Select("id, driver_id").Where("id = ?", orderID).Take(&o).Error; err != nil {
		return errors.New("order not found")
	}

	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" {
		var drv struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := s.db.WithContext(ctx).Table("drivers").Select("id").Where("user_id = ? AND deleted_at IS NULL", callerUserID).Take(&drv).Error; err != nil || o.DriverID == nil || *o.DriverID != drv.ID {
			return errors.New("unauthorized: only the assigned rider or admin can upload delivery proof")
		}
	}

	now := time.Now().UTC()
	return s.db.WithContext(ctx).Exec(
		`UPDATE orders SET delivery_photo_url = ?, updated_at = ? WHERE id = ?`,
		photoURL, now, orderID,
	).Error
}

func (s *orderService) GetReorderPayload(ctx context.Context, orderID, userID uuid.UUID) (*OrderResponse, error) {
	orderRecord, err := s.repo.FindByID(ctx, orderID)
	if err != nil || orderRecord == nil {
		return nil, errors.New("order not found")
	}
	if orderRecord.UserID != userID {
		return nil, errors.New("unauthorized to reorder this order")
	}
	return ToOrderResponse(orderRecord), nil
}

func (s *orderService) AutoCancelStalePendingOrders(ctx context.Context) (int, error) {
	if s.db == nil {
		return 0, errors.New("database not configured")
	}
	// order-settings.auto_cancel_minutes: a value <= 0 disables auto-cancellation.
	minutes := s.getSettingInt64(ctx, "order-settings", "auto_cancel_minutes", 15)
	if minutes <= 0 {
		return 0, nil
	}
	now := time.Now().UTC()
	cutoff := now.Add(-time.Duration(minutes) * time.Minute)

	// Scheduled orders are timed from their scheduled slot, not from when they were placed.
	var stale []models.Order
	if err := s.db.WithContext(ctx).
		Where("status = ? AND COALESCE(scheduled_at, created_at) < ?", StatusPending, cutoff).
		Order("created_at ASC").Limit(200).
		Find(&stale).Error; err != nil {
		return 0, err
	}

	reason := fmt.Sprintf("Auto-cancelled: merchant did not respond within %d minutes", minutes)
	cancelled := 0
	for _, o := range stale {
		// Re-check status in the UPDATE so a merchant accepting at the same moment wins the race.
		var rows int64
		txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			res := tx.Exec(
				`UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = ?, updated_at = ? WHERE id = ? AND status = ?`,
				now, reason, "system", now, o.ID, StatusPending,
			)
			if res.Error != nil {
				return res.Error
			}
			rows = res.RowsAffected
			if rows == 0 {
				return nil
			}
			return refundWalletForOrder(tx, o.ID)
		})
		if txErr != nil || rows == 0 {
			continue
		}
		cancelled++

		var items []models.OrderItem
		if err := s.db.WithContext(ctx).Where("order_id = ?", o.ID).Find(&items).Error; err == nil && len(items) > 0 {
			s.adjustTrackedStockForOrder(ctx, o.MerchantID, o.OrderNumber, items, false)
		}
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, o.ID.String(), events.OrderStatusPayload{
				OrderID:   o.ID.String(),
				OldStatus: StatusPending,
				NewStatus: StatusCancelled,
			})
		}
	}
	return cancelled, nil
}

// AwardDeliveryLoyaltyPoints credits reward points for a delivered order using the admin-configured
// earn rate (reward-points.points_per_100_bdt). It is idempotent per order and a no-op until a
// loyalty service has been attached via SetLoyaltyService.
func (s *orderService) AwardDeliveryLoyaltyPoints(ctx context.Context, orderID uuid.UUID) error {
	if s.loyalty == nil || s.db == nil {
		return nil
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}
	if o.Status != StatusDelivered {
		return nil
	}
	per100 := s.getSettingInt64(ctx, "reward-points", "points_per_100_bdt", 10)
	if per100 <= 0 {
		return nil
	}
	points := int(o.TotalAmount * per100 / 10000) // total is in paisa: ৳100 == 10000 paisa
	if points <= 0 {
		return nil
	}

	var already int64
	if err := s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*)::bigint FROM loyalty_transactions WHERE reference_id = ? AND type = 'earn'`, o.ID,
	).Scan(&already).Error; err != nil {
		return err
	}
	if already > 0 {
		return nil
	}
	return s.loyalty.EarnPoints(ctx, o.UserID, points, "order_delivered", &o.ID)
}

// ─── Delivery Time Control ────────────────────────────────────────

func (s *orderService) UpdateDeliveryTime(ctx context.Context, orderID, actorID uuid.UUID, actorRole string, req *UpdateDeliveryTimeRequest) (*models.OrderTimeExtension, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).Where("id = ?", orderID).First(&o).Error; err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	// Only allow changes on active orders
	if o.Status == "delivered" || o.Status == "cancelled" {
		return nil, errors.New("cannot change delivery time for completed or cancelled orders")
	}

	prevETA := 0
	if o.EstimatedDeliveryTime != nil {
		prevETA = *o.EstimatedDeliveryTime
	}
	newETA := prevETA + req.ExtraMinutes

	status := "rider_update"
	var driverID *uuid.UUID
	var adminID *uuid.UUID
	var adminNotes *string

	if actorRole == "admin" || actorRole == "super_admin" {
		status = "admin_override"
		adminID = &actorID
		if req.AdminNotes != "" {
			adminNotes = &req.AdminNotes
		}
	} else {
		driverID = &actorID
	}

	ext := models.OrderTimeExtension{
		ID:                 uuid.New(),
		OrderID:            orderID,
		DriverID:           driverID,
		ExtraMinutes:       req.ExtraMinutes,
		Reason:             req.Reason,
		Status:             status,
		PreviousETAMinutes: &prevETA,
		NewETAMinutes:      &newETA,
		AdminID:            adminID,
		AdminNotes:         adminNotes,
	}

	if err := s.db.WithContext(ctx).Create(&ext).Error; err != nil {
		return nil, fmt.Errorf("failed to create time extension: %w", err)
	}

	// Update the order's ETA fields
	totalExtended := 0
	if o.ETAExtendedMinutes != nil {
		totalExtended = *o.ETAExtendedMinutes
	}
	totalExtended += req.ExtraMinutes

	updates := map[string]interface{}{
		"eta_extended_minutes": totalExtended,
		"eta_extension_reason": req.Reason,
	}
	if status == "admin_override" {
		overrideTime := time.Now().Add(time.Duration(newETA) * time.Minute)
		updates["admin_eta_override"] = overrideTime
	}

	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update order ETA: %w", err)
	}

	// Notify customer about ETA change
	if s.notifier != nil {
		etaText := fmt.Sprintf("ডেলিভারি সময় %d মিনিট বাড়ানো হয়েছে। কারণ: %s / Delivery time extended by %d minutes. Reason: %s", req.ExtraMinutes, req.Reason, req.ExtraMinutes, req.Reason)
		s.notifier.Notify(ctx, o.UserID, "order_eta_updated", "ডেলিভারি সময় আপডেট", etaText, map[string]interface{}{
			"order_id":      orderID.String(),
			"extra_minutes": req.ExtraMinutes,
			"reason":        req.Reason,
			"new_eta":       newETA,
		})
	}

	return &ext, nil
}

func (s *orderService) GetDeliveryTimeLogs(ctx context.Context, orderID uuid.UUID) ([]models.OrderTimeExtension, error) {
	var logs []models.OrderTimeExtension
	if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (s *orderService) UpdateMerchantDeliveryTime(ctx context.Context, merchantID uuid.UUID, req *MerchantDeliveryTimeRequest) error {
	updates := map[string]interface{}{}
	if req.ManualDeliveryTimeMin != nil {
		updates["manual_delivery_time_min"] = *req.ManualDeliveryTimeMin
	}
	if req.ManualDeliveryTimeMax != nil {
		updates["manual_delivery_time_max"] = *req.ManualDeliveryTimeMax
	}
	if len(updates) == 0 {
		return errors.New("no delivery time values provided")
	}
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(updates).Error
}

// UpdateDropoffMode lets the order owner (or an admin) switch dropoff preference while the order is active.
func (s *orderService) UpdateDropoffMode(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, mode string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(mode))
	switch raw {
	case DropoffMeetAtDoor, DropoffMeetOutside, DropoffLeaveAtDoor:
	default:
		return "", errors.New("invalid dropoff_mode: must be meet_at_door, meet_outside, or leave_at_door")
	}

	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return "", errors.New("order not found")
	}
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" && o.UserID != callerUserID {
		return "", errors.New("unauthorized: you cannot update this order")
	}
	switch o.Status {
	case StatusDelivered, StatusCancelled, StatusRefunded:
		return "", errors.New("dropoff mode cannot be changed after order completion or cancellation")
	}

	if err := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET dropoff_mode = ?, updated_at = ? WHERE id = ?`,
		raw, time.Now().UTC(), orderID,
	).Error; err != nil {
		return "", err
	}
	return raw, nil
}

// normalizeDropoffMode validates and returns a known dropoff mode; defaults to meet_at_door.
func normalizeDropoffMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case DropoffMeetAtDoor:
		return DropoffMeetAtDoor
	case DropoffMeetOutside:
		return DropoffMeetOutside
	case DropoffLeaveAtDoor:
		return DropoffLeaveAtDoor
	default:
		return DropoffMeetAtDoor
	}
}

// ChangeAddress updates the delivery address, coordinates, fee, total, and ETA for an active delivery order.
func (s *orderService) ChangeAddress(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req ChangeAddressRequest) (*ChangeAddressResponse, error) {
	if !req.PinConfirmed {
		return nil, errors.New("pin_confirmed must be true to change delivery address")
	}
	newAddr := strings.TrimSpace(req.NewAddress)
	if newAddr == "" {
		return nil, errors.New("new_address is required")
	}
	if req.NewLat < -90 || req.NewLat > 90 || req.NewLng < -180 || req.NewLng > 180 {
		return nil, errors.New("invalid coordinates")
	}

	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return nil, errors.New("order not found")
	}
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" && o.UserID != callerUserID {
		return nil, errors.New("unauthorized: you cannot update this order")
	}
	switch o.Status {
	case StatusDelivered, StatusCancelled, StatusRefunded:
		return nil, errors.New("delivery address cannot be changed after order completion or cancellation")
	}
	if o.OrderType != "" && o.OrderType != OrderTypeDelivery {
		return nil, errors.New("delivery address can only be changed for delivery orders")
	}

	var distanceDeltaKm float64
	if o.DeliveryLocation != nil && (o.DeliveryLocation.Lat != 0 || o.DeliveryLocation.Lng != 0) {
		distanceDeltaKm = haversineKm(o.DeliveryLocation.Lat, o.DeliveryLocation.Lng, req.NewLat, req.NewLng)
	}

	extraMinutes := 0
	var extraChargePaisa int64
	if distanceDeltaKm >= 0.05 {
		extraMinutes = int(math.Ceil(distanceDeltaKm * 3.0))
		// 15 BDT/km (1500 paisa/km) + 2 BDT/min (200 paisa/min)
		extraChargePaisa = int64(math.Round(distanceDeltaKm*1500)) + int64(extraMinutes)*200
	}

	prevETA := 30
	if o.EstimatedDeliveryTime != nil && *o.EstimatedDeliveryTime > 0 {
		prevETA = *o.EstimatedDeliveryTime
	}
	newETA := prevETA + extraMinutes
	newDeliveryFee := o.DeliveryFee + extraChargePaisa
	newTotalAmount := o.TotalAmount + extraChargePaisa

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"delivery_address":        newAddr,
		"delivery_location":       models.NewGeoPoint(req.NewLat, req.NewLng),
		"delivery_fee":            newDeliveryFee,
		"total_amount":            newTotalAmount,
		"estimated_delivery_time": newETA,
		"updated_at":              now,
	}
	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return nil, err
	}

	if s.notifier != nil {
		payload := map[string]interface{}{
			"order_id":      o.ID.String(),
			"order_number":  o.OrderNumber,
			"new_address":   newAddr,
			"new_lat":       req.NewLat,
			"new_lng":       req.NewLng,
			"extra_minutes": extraMinutes,
		}
		if o.DriverID != nil && *o.DriverID != uuid.Nil {
			s.notifier.Notify(ctx, *o.DriverID, "order_address_changed", "Delivery Address Updated",
				fmt.Sprintf("Order #%s dropoff changed to %s (ETA +%d min)", o.OrderNumber, newAddr, extraMinutes), payload)
		}
		if o.MerchantID != uuid.Nil {
			s.notifier.Notify(ctx, o.MerchantID, "order_address_changed", "Delivery Address Updated",
				fmt.Sprintf("Order #%s delivery address updated to %s", o.OrderNumber, newAddr), payload)
		}
	}

	minEta := newETA - 2
	if minEta < 1 {
		minEta = 1
	}
	maxEta := newETA + 5

	return &ChangeAddressResponse{
		OrderID:              o.ID.String(),
		NewAddress:           newAddr,
		NewLat:               req.NewLat,
		NewLng:               req.NewLng,
		DistanceDeltaKm:      math.Round(distanceDeltaKm*100) / 100,
		ExtraCharge:          FromPaisa(extraChargePaisa),
		ExtraMinutes:         extraMinutes,
		NewDeliveryFee:       FromPaisa(newDeliveryFee),
		NewTotalAmount:       FromPaisa(newTotalAmount),
		NewEstimatedMinutes:  newETA,
		EstimatedDeliveryMin: &minEta,
		EstimatedDeliveryMax: &maxEta,
	}, nil
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}
