package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest, visitorIP, userAgent string) (*models.Order, error)
	GetOrderByID(ctx context.Context, id uuid.UUID) (*models.Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	GetCustomerOrders(ctx context.Context, customerID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	GetMerchantActiveOrders(ctx context.Context, merchantID uuid.UUID) ([]models.Order, error)
	GetMerchantAllOrders(ctx context.Context, merchantID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	UpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string) error
	UpdateStaffNotes(ctx context.Context, orderID uuid.UUID, staffNotes, callStatus string) error
	CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error
	AddTip(ctx context.Context, orderID, userID uuid.UUID, tipBDT float64) (*models.Order, error)
	UploadDeliveryPhoto(ctx context.Context, orderID uuid.UUID, photoURL string) error
	GetReorderPayload(ctx context.Context, orderID, userID uuid.UUID) (*OrderResponse, error)
	ValidateCoupon(ctx context.Context, code string, amountBDT float64) (*CouponInfo, float64, error)
	CreateReview(ctx context.Context, customerID uuid.UUID, req *CreateReviewRequest) (*models.Review, error)

	GetActiveBanners(ctx context.Context, position string) ([]PromoBanner, error)
	CreateBanner(ctx context.Context, req *CreatePromoBannerRequest) (*PromoBanner, error)
	UpdateBanner(ctx context.Context, id uuid.UUID, req *UpdatePromoBannerRequest) (*PromoBanner, error)
	DeleteBanner(ctx context.Context, id uuid.UUID) error
	TrackBannerClick(ctx context.Context, id uuid.UUID) error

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
	SetMailer(mailer email.Mailer)
}

type orderService struct {
	repo     OrderRepository
	db       *gorm.DB
	producer *events.Producer
	mailer   email.Mailer
}

func NewOrderService(repo OrderRepository, db *gorm.DB, producer *events.Producer) OrderService {
	return &orderService{repo: repo, db: db, producer: producer}
}

func (s *orderService) SetMailer(mailer email.Mailer) {
	s.mailer = mailer
}

func (s *orderService) CreateOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest, visitorIP, userAgent string) (*models.Order, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("cannot create order with zero items")
	}

	var subtotalPaisa int64
	var orderItems []models.OrderItem

	for _, itemReq := range req.Items {
		unitPricePaisa := ToPaisa(itemReq.UnitPrice)
		itemTotal := unitPricePaisa * int64(itemReq.Quantity)

		var selectedOpts []SelectedOption
		for _, addon := range itemReq.Addons {
			addonPaisa := ToPaisa(addon.Price)
			itemTotal += addonPaisa * int64(itemReq.Quantity)
			selectedOpts = append(selectedOpts, SelectedOption{
				AddonID:   addon.AddonID,
				AddonName: addon.AddonName,
				Price:     addonPaisa,
			})
		}

		subtotalPaisa += itemTotal

		var optsJSON models.JSON
		if len(selectedOpts) > 0 {
			data, _ := json.Marshal(selectedOpts)
			optsJSON = models.JSON(data)
		}

		orderItems = append(orderItems, models.OrderItem{
			ProductID:           itemReq.ProductID,
			ProductName:         itemReq.ItemName,
			Quantity:            itemReq.Quantity,
			UnitPrice:           unitPricePaisa,
			TotalPrice:          itemTotal,
			SpecialInstructions: StrPtr(itemReq.Notes),
			SelectedAddons:      optsJSON,
		})
	}

	deliveryFeePaisa := int64(3000)
	if req.IsPriority {
		deliveryFeePaisa += 2500 // ৳25 Priority Express Delivery
	}
	serviceFeePaisa := int64(500)
	tipPaisa := ToPaisa(req.Tip)

	var discountPaisa int64
	var couponID *uuid.UUID
	if req.CouponCode != "" {
		coupon, discount, err := s.repo.ValidateCoupon(ctx, req.CouponCode, subtotalPaisa)
		if err != nil {
			return nil, fmt.Errorf("coupon error: %w", err)
		}
		discountPaisa = discount
		couponID = &coupon.ID

		if coupon.MaxUsesPerUser > 0 {
			usageCount, _ := s.repo.GetCouponUsageCount(ctx, coupon.ID, customerID)
			if int(usageCount) >= coupon.MaxUsesPerUser {
				return nil, errors.New("you have already reached the maximum usage limit for this coupon")
			}
		}
	}

	totalPaisa := subtotalPaisa + deliveryFeePaisa + serviceFeePaisa + tipPaisa - discountPaisa
	if totalPaisa < 0 {
		totalPaisa = 0
	}

	orderNumber := fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), security.GenerateCryptoNumber(4))
	handoverPIN := security.GenerateCryptoNumber(4)
	deliveryOTP := security.GenerateCryptoNumber(4)

	orderType := req.OrderType
	if orderType == "" {
		orderType = OrderTypeFood
	}

	payMethod := req.PaymentMethod
	if payMethod == "" {
		payMethod = PaymentMethodCOD
	}

	meta := OrderMetadata{
		HandoverPIN: handoverPIN,
		DeliveryOTP: deliveryOTP,
		VisitorIP:   visitorIP,
		UserAgent:   userAgent,
		CallStatus:  "PENDING",
		IsPriority:  req.IsPriority,
	}
	metaJSON, _ := json.Marshal(meta)

	orderRecord := &models.Order{
		ID:               uuid.New(),
		UserID:           customerID,
		MerchantID:       req.MerchantID,
		CouponID:         couponID,
		OrderNumber:      orderNumber,
		OrderType:        orderType,
		Status:           StatusPending,
		Subtotal:         subtotalPaisa,
		DeliveryFee:      deliveryFeePaisa,
		ServiceFee:       serviceFeePaisa,
		DiscountAmount:   discountPaisa,
		TipAmount:        tipPaisa,
		TotalAmount:      totalPaisa,
		PaymentMethod:    &payMethod,
		PaymentStatus:    PaymentStatusPending,
		DeliveryAddress:  &req.DeliveryAddress,
		DeliveryLocation: models.NewGeoPoint(req.DeliveryLat, req.DeliveryLng),
		DeliveryNote:     StrPtr(req.SpecialInstructions),
		ScheduledAt:      req.ScheduledAt,
		Metadata:         models.JSON(metaJSON),
	}

	if err := s.repo.CreateOrderWithItems(ctx, orderRecord, orderItems); err != nil {
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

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

func (s *orderService) UpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string) error {
	old, _ := s.repo.FindByID(ctx, orderID)
	oldStatus := ""
	if old != nil {
		oldStatus = old.Status
	}

	if err := s.repo.UpdateStatus(ctx, orderID, status, actorID, notes); err != nil {
		return err
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: oldStatus,
			NewStatus: status,
		})
	}

	return nil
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
	order, err := s.repo.FindByID(ctx, req.OrderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}

	if order.UserID != customerID {
		return nil, errors.New("unauthorized to review this order")
	}

	if order.Status != StatusDelivered {
		return nil, errors.New("only delivered orders can be reviewed")
	}

	targetType := "merchant"
	targetID := order.MerchantID
	if req.MerchantID != uuid.Nil {
		targetID = req.MerchantID
	}

	review := &models.Review{
		UserID:     customerID,
		OrderID:    req.OrderID,
		MerchantID: &targetID,
		TargetType: &targetType,
		TargetID:   targetID,
		Rating:     float64(req.StoreRating),
		Comment:    StrPtr(req.Comment),
		IsVerified: true,
	}

	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	return review, nil
}

func (s *orderService) GetActiveBanners(ctx context.Context, position string) ([]PromoBanner, error) {
	return s.repo.GetActiveBanners(ctx, position)
}

func (s *orderService) CreateBanner(ctx context.Context, req *CreatePromoBannerRequest) (*PromoBanner, error) {
	banner := &PromoBanner{
		Title:    req.Title,
		Subtitle: StrPtr(req.Subtitle),
		ImageURL: req.ImageURL,
		LinkURL:  StrPtr(req.LinkURL),
		CouponCode: StrPtr(req.CouponCode),
		Position:   req.Position,
		BgGradient: StrPtr(req.BgGradient),
		Priority:   req.Priority,
		IsActive:   req.IsActive,
		StartsAt:   req.StartsAt,
		EndsAt:     req.EndsAt,
	}
	if banner.Position == "" {
		banner.Position = BannerPositionHero
	}
	if err := s.repo.CreateBanner(ctx, banner); err != nil {
		return nil, fmt.Errorf("failed to create banner: %w", err)
	}
	return banner, nil
}

func (s *orderService) UpdateBanner(ctx context.Context, id uuid.UUID, req *UpdatePromoBannerRequest) (*PromoBanner, error) {
	banner, err := s.repo.GetBannerByID(ctx, id)
	if err != nil || banner == nil {
		return nil, errors.New("banner not found")
	}
	if req.Title != "" {
		banner.Title = req.Title
	}
	if req.ImageURL != "" {
		banner.ImageURL = req.ImageURL
	}
	if req.Subtitle != "" {
		banner.Subtitle = &req.Subtitle
	}
	if req.LinkURL != "" {
		banner.LinkURL = &req.LinkURL
	}
	if req.Position != "" {
		banner.Position = req.Position
	}
	if req.Priority != nil {
		banner.Priority = *req.Priority
	}
	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}
	if req.StartsAt != nil {
		banner.StartsAt = req.StartsAt
	}
	if req.EndsAt != nil {
		banner.EndsAt = req.EndsAt
	}
	if err := s.repo.UpdateBanner(ctx, banner); err != nil {
		return nil, fmt.Errorf("failed to update banner: %w", err)
	}
	return banner, nil
}

func (s *orderService) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteBanner(ctx, id)
}

func (s *orderService) TrackBannerClick(ctx context.Context, id uuid.UUID) error {
	return s.repo.IncrementBannerClick(ctx, id)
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

func (s *orderService) UpdateRefundClaim(ctx context.Context, id uuid.UUID, req *UpdateRefundClaimRequest, approvedByID uuid.UUID) (*RefundClaim, error) {
	var claim RefundClaim
	if err := s.db.WithContext(ctx).First(&claim, "id = ?", id).Error; err != nil {
		return nil, errors.New("refund claim not found")
	}

	claim.Status = req.Status
	claim.ApprovedAmount = ToPaisa(req.ApprovedAmount)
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
	if role != "admin" && role != "super_admin" && role != "merchant" && orderRecord.UserID != userID {
		return errors.New("unauthorized to cancel this order")
	}
	switch orderRecord.Status {
	case "pending", "placed", "confirmed", "PLACED":
		// allowed
	default:
		return fmt.Errorf("order cannot be cancelled once status is %s", orderRecord.Status)
	}

	now := time.Now().UTC()
	if reason == "" {
		reason = "Cancelled by customer"
	}
	cancelledBy := role
	if cancelledBy == "" {
		cancelledBy = "customer"
	}
	return s.db.WithContext(ctx).Exec(
		`UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = ?, updated_at = ? WHERE id = ?`,
		now, reason, cancelledBy, now, orderID,
	).Error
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

func (s *orderService) UploadDeliveryPhoto(ctx context.Context, orderID uuid.UUID, photoURL string) error {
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
