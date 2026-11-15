package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID uint, req *CreateOrderRequest, visitorIP, userAgent string) (*Order, error)
	GetOrderByID(ctx context.Context, id uint) (*Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*Order, error)
	GetCustomerOrders(ctx context.Context, customerID uint, limit, offset int) ([]Order, error)
	GetRestaurantActiveOrders(ctx context.Context, restaurantID uint) ([]Order, error)
	UpdateStatus(ctx context.Context, orderID uint, status OrderStatus, changedByID *uint, notes string) error
	UpdateStaffNotes(ctx context.Context, orderID uint, staffNotes, callStatus string) error
	ValidateCoupon(ctx context.Context, code string, amount float64) (*Coupon, float64, error)
	CreateReview(ctx context.Context, customerID uint, req *CreateReviewRequest) (*Review, error)

	// Promo Banners
	GetActiveBanners(ctx context.Context, position BannerPosition) ([]PromoBanner, error)
	CreateBanner(ctx context.Context, req *CreatePromoBannerRequest) (*PromoBanner, error)
	UpdateBanner(ctx context.Context, id uint, req *UpdatePromoBannerRequest) (*PromoBanner, error)
	DeleteBanner(ctx context.Context, id uint) error
	TrackBannerClick(ctx context.Context, id uint) error

	// Promo Campaigns
	GetActiveCampaigns(ctx context.Context) ([]PromoCampaign, error)
	CreateCampaign(ctx context.Context, req *CreatePromoCampaignRequest) (*PromoCampaign, error)

	// Support Tickets
	CreateSupportTicket(ctx context.Context, customerID uint, req *CreateSupportTicketRequest) (*SupportTicket, error)
	GetCustomerTickets(ctx context.Context, customerID uint, limit, offset int) ([]SupportTicket, error)
	GetTicketByID(ctx context.Context, id uint) (*SupportTicket, error)
	GetAllTickets(ctx context.Context, status *TicketStatus, limit, offset int) ([]SupportTicket, error)
	UpdateTicket(ctx context.Context, id uint, req *UpdateSupportTicketRequest) (*SupportTicket, error)

	// Refund Claims
	CreateRefundClaim(ctx context.Context, customerID uint, req *CreateRefundClaimRequest) (*RefundClaim, error)
	GetRefundClaims(ctx context.Context, status *RefundStatus, limit, offset int) ([]RefundClaim, error)
	UpdateRefundClaim(ctx context.Context, id uint, req *UpdateRefundClaimRequest, approvedByID uint) (*RefundClaim, error)
}

type orderService struct {
	repo     OrderRepository
	authRepo auth.UserRepository
	db       *gorm.DB
}

func NewOrderService(repo OrderRepository, authRepo auth.UserRepository, db *gorm.DB) OrderService {
	return &orderService{repo: repo, authRepo: authRepo, db: db}
}

func (s *orderService) CreateOrder(ctx context.Context, customerID uint, req *CreateOrderRequest, visitorIP, userAgent string) (*Order, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("cannot create order with zero items")
	}

	// 1. Calculate item subtotal and build items slice
	var itemsTotal float64
	var orderItems []OrderItem

	for _, itemReq := range req.Items {
		itemSubtotal := itemReq.UnitPrice * float64(itemReq.Quantity)
		var itemAddons []OrderItemAddon

		for _, addonReq := range itemReq.Addons {
			itemSubtotal += addonReq.Price * float64(itemReq.Quantity)
			itemAddons = append(itemAddons, OrderItemAddon{
				AddonOptionID: addonReq.AddonOptionID,
				AddonName:     addonReq.AddonName,
				Price:         addonReq.Price,
				CreatedAt:     time.Now().UTC(),
			})
		}

		itemsTotal += itemSubtotal
		orderItems = append(orderItems, OrderItem{
			MenuItemID: itemReq.MenuItemID,
			ItemName:   itemReq.ItemName,
			Quantity:   itemReq.Quantity,
			UnitPrice:  itemReq.UnitPrice,
			TotalPrice: itemSubtotal,
			Notes:      itemReq.Notes,
			CreatedAt:  time.Now().UTC(),
			Addons:     itemAddons,
		})
	}

	// 2. Base pricing & Delivery fee
	deliveryFee := 30.00 // Default base delivery fee
	platformFee := 5.00  // Platform maintenance fee

	// Check if customer has active VIP / Pandapro membership (Free Delivery)
	customer, _ := s.authRepo.FindByID(ctx, customerID)
	if customer != nil && customer.IsVIP {
		if customer.VIPExpiresAt == nil || customer.VIPExpiresAt.After(time.Now()) {
			deliveryFee = 0.00 // VIP Perk: Free delivery!
		}
	}

	// 3. Coupon validation & discount calculation
	var discountAmount float64
	if req.CouponCode != "" {
		coupon, discount, err := s.repo.ValidateCoupon(ctx, req.CouponCode, itemsTotal)
		if err != nil {
			return nil, fmt.Errorf("coupon error: %w", err)
		}
		discountAmount = discount

		// Check per-user usage limit
		if coupon.PerUserLimit > 0 {
			var userUsedCount int64
			s.db.WithContext(ctx).Model(&Order{}).
				Where("customer_id = ? AND coupon_code = ? AND status != 'CANCELLED'", customerID, req.CouponCode).
				Count(&userUsedCount)
			if int(userUsedCount) >= coupon.PerUserLimit {
				return nil, errors.New("you have already reached the maximum usage limit for this coupon")
			}
		}
	}

	grandTotal := itemsTotal + deliveryFee + platformFee + req.RiderTip - discountAmount
	if grandTotal < 0 {
		grandTotal = 0
	}

	// 4. Generate order number and security verification codes (Uber Eats standard)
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

	orderRecord := &Order{
		OrderNumber:        orderNumber,
		CustomerID:         customerID,
		RestaurantID:       req.RestaurantID,
		ZoneID:             req.ZoneID,
		OrderType:          orderType,
		Status:             StatusPlaced,
		ItemsTotal:         itemsTotal,
		DeliveryFee:        deliveryFee,
		PlatformFee:        platformFee,
		CouponCode:         req.CouponCode,
		DiscountAmount:     discountAmount,
		RiderTip:           req.RiderTip,
		GrandTotal:         grandTotal,
		PaymentMethod:      payMethod,
		PaymentStatus:      PaymentStatusUnpaid,
		HandoverPIN:        handoverPIN,
		DeliveryOTP:        deliveryOTP,
		DeliveryAddress:    req.DeliveryAddress,
		DeliveryLat:        req.DeliveryLat,
		DeliveryLng:        req.DeliveryLng,
		DeliveryNotes:      req.DeliveryNotes,
		CallStatus:         "PENDING",
		VisitorIP:          visitorIP,
		UserAgent:          userAgent,
		ScheduledAt:        req.ScheduledAt,
		PrepTimeMinutes:    25,
		IsPriorityDelivery: req.IsPriorityDelivery,
		CreatedAt:          time.Now().UTC(),
	}

	// 5. Persist order with atomic ACID transaction
	if err := s.repo.CreateOrderWithItems(ctx, orderRecord, orderItems); err != nil {
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	return orderRecord, nil
}

func (s *orderService) GetOrderByID(ctx context.Context, id uint) (*Order, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *orderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*Order, error) {
	return s.repo.FindByOrderNumber(ctx, orderNumber)
}

func (s *orderService) GetCustomerOrders(ctx context.Context, customerID uint, limit, offset int) ([]Order, error) {
	return s.repo.FindOrdersByCustomer(ctx, customerID, limit, offset)
}

func (s *orderService) GetRestaurantActiveOrders(ctx context.Context, restaurantID uint) ([]Order, error) {
	return s.repo.FindActiveOrdersByRestaurant(ctx, restaurantID)
}

func (s *orderService) UpdateStatus(ctx context.Context, orderID uint, status OrderStatus, changedByID *uint, notes string) error {
	return s.repo.UpdateStatus(ctx, orderID, status, changedByID, notes)
}

func (s *orderService) UpdateStaffNotes(ctx context.Context, orderID uint, staffNotes, callStatus string) error {
	updates := map[string]interface{}{}
	if staffNotes != "" {
		updates["staff_notes"] = staffNotes
	}
	if callStatus != "" {
		updates["call_status"] = callStatus
	}
	return s.db.WithContext(ctx).Model(&Order{}).Where("id = ?", orderID).Updates(updates).Error
}

func (s *orderService) ValidateCoupon(ctx context.Context, code string, amount float64) (*Coupon, float64, error) {
	coupon, discount, err := s.repo.ValidateCoupon(ctx, code, amount)
	if err != nil {
		return nil, 0, err
	}
	return coupon, discount, nil
}

func (s *orderService) CreateReview(ctx context.Context, customerID uint, req *CreateReviewRequest) (*Review, error) {
	order, err := s.repo.FindByID(ctx, req.OrderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}

	if order.CustomerID != customerID {
		return nil, errors.New("unauthorized to review this order")
	}

	if order.Status != StatusDelivered {
		return nil, errors.New("only delivered orders can be reviewed")
	}

	review := &Review{
		OrderID:      req.OrderID,
		CustomerID:   customerID,
		RestaurantID: order.RestaurantID,
		RiderID:      order.RiderID,
		StoreRating:  req.StoreRating,
		RiderRating:  req.RiderRating,
		Comment:      req.Comment,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	return review, nil
}

// ========================================================================
// Promo Banner Service Methods
// ========================================================================

func (s *orderService) GetActiveBanners(ctx context.Context, position BannerPosition) ([]PromoBanner, error) {
	return s.repo.GetActiveBanners(ctx, position)
}

func (s *orderService) CreateBanner(ctx context.Context, req *CreatePromoBannerRequest) (*PromoBanner, error) {
	banner := &PromoBanner{
		Title:      req.Title,
		Subtitle:   req.Subtitle,
		ImageURL:   req.ImageURL,
		LinkURL:    req.LinkURL,
		CouponCode: req.CouponCode,
		Position:   req.Position,
		BgGradient: req.BgGradient,
		Priority:   req.Priority,
		IsActive:   req.IsActive,
		StartsAt:   req.StartsAt,
		EndsAt:     req.EndsAt,
	}
	if err := s.repo.CreateBanner(ctx, banner); err != nil {
		return nil, fmt.Errorf("failed to create banner: %w", err)
	}
	return banner, nil
}

func (s *orderService) UpdateBanner(ctx context.Context, id uint, req *UpdatePromoBannerRequest) (*PromoBanner, error) {
	banner, err := s.repo.GetBannerByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("banner not found: %w", err)
	}
	if req.Title != "" {
		banner.Title = req.Title
	}
	if req.Subtitle != "" {
		banner.Subtitle = req.Subtitle
	}
	if req.ImageURL != "" {
		banner.ImageURL = req.ImageURL
	}
	if req.LinkURL != "" {
		banner.LinkURL = req.LinkURL
	}
	if req.CouponCode != "" {
		banner.CouponCode = req.CouponCode
	}
	if req.Position != "" {
		banner.Position = req.Position
	}
	if req.BgGradient != "" {
		banner.BgGradient = req.BgGradient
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

func (s *orderService) DeleteBanner(ctx context.Context, id uint) error {
	return s.repo.DeleteBanner(ctx, id)
}

func (s *orderService) TrackBannerClick(ctx context.Context, id uint) error {
	return s.repo.IncrementBannerClick(ctx, id)
}

// ========================================================================
// Promo Campaign Service Methods
// ========================================================================

func (s *orderService) GetActiveCampaigns(ctx context.Context) ([]PromoCampaign, error) {
	return s.repo.GetActiveCampaigns(ctx)
}

func (s *orderService) CreateCampaign(ctx context.Context, req *CreatePromoCampaignRequest) (*PromoCampaign, error) {
	campaign := &PromoCampaign{
		Name:                 req.Name,
		Description:          req.Description,
		CampaignType:         req.CampaignType,
		DiscountType:         req.DiscountType,
		DiscountValue:        req.DiscountValue,
		MaxDiscount:          req.MaxDiscount,
		MinOrderAmount:       req.MinOrderAmount,
		ApplicableStoreTypes: req.ApplicableStoreTypes,
		BannerURL:            req.BannerURL,
		IsActive:             req.IsActive,
		StartsAt:             req.StartsAt,
		EndsAt:               req.EndsAt,
		MaxRedemptions:       req.MaxRedemptions,
	}
	if err := s.repo.CreateCampaign(ctx, campaign); err != nil {
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}
	return campaign, nil
}

// ========================================================================
// Support Ticket Service Methods
// ========================================================================

func (s *orderService) CreateSupportTicket(ctx context.Context, customerID uint, req *CreateSupportTicketRequest) (*SupportTicket, error) {
	ticketNumber := fmt.Sprintf("TKT-%s-%s", time.Now().Format("20060102"), security.GenerateCryptoNumber(4))

	ticket := &SupportTicket{
		TicketNumber: ticketNumber,
		CustomerID:   customerID,
		OrderID:      req.OrderID,
		Category:     req.Category,
		Subject:      req.Subject,
		Description:  req.Description,
		PhotoURL1:    req.PhotoURL1,
		PhotoURL2:    req.PhotoURL2,
		Status:       TicketStatusOpen,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.CreateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create support ticket: %w", err)
	}
	return ticket, nil
}

func (s *orderService) GetCustomerTickets(ctx context.Context, customerID uint, limit, offset int) ([]SupportTicket, error) {
	return s.repo.GetSupportTicketsByCustomer(ctx, customerID, limit, offset)
}

func (s *orderService) GetTicketByID(ctx context.Context, id uint) (*SupportTicket, error) {
	return s.repo.GetSupportTicketByID(ctx, id)
}

func (s *orderService) GetAllTickets(ctx context.Context, status *TicketStatus, limit, offset int) ([]SupportTicket, error) {
	return s.repo.GetAllSupportTickets(ctx, status, limit, offset)
}

func (s *orderService) UpdateTicket(ctx context.Context, id uint, req *UpdateSupportTicketRequest) (*SupportTicket, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ticket not found: %w", err)
	}
	if req.Status != "" {
		ticket.Status = req.Status
	}
	if req.AssignedToID != nil {
		ticket.AssignedToID = req.AssignedToID
	}
	if req.AdminNotes != "" {
		ticket.AdminNotes = req.AdminNotes
	}
	if err := s.repo.UpdateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to update ticket: %w", err)
	}
	return ticket, nil
}

// ========================================================================
// Refund Claim Service Methods
// ========================================================================

func (s *orderService) CreateRefundClaim(ctx context.Context, customerID uint, req *CreateRefundClaimRequest) (*RefundClaim, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, req.SupportTicketID)
	if err != nil {
		return nil, fmt.Errorf("support ticket not found: %w", err)
	}
	if ticket.CustomerID != customerID {
		return nil, errors.New("unauthorized to create refund for this ticket")
	}

	claim := &RefundClaim{
		SupportTicketID: req.SupportTicketID,
		OrderID:         req.OrderID,
		CustomerID:      customerID,
		RequestedAmount: req.RequestedAmount,
		Reason:          req.Reason,
		Status:          RefundStatusPending,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.repo.CreateRefundClaim(ctx, claim); err != nil {
		return nil, fmt.Errorf("failed to create refund claim: %w", err)
	}
	return claim, nil
}

func (s *orderService) GetRefundClaims(ctx context.Context, status *RefundStatus, limit, offset int) ([]RefundClaim, error) {
	return s.repo.GetAllRefundClaims(ctx, status, limit, offset)
}

func (s *orderService) UpdateRefundClaim(ctx context.Context, id uint, req *UpdateRefundClaimRequest, approvedByID uint) (*RefundClaim, error) {
	var claim RefundClaim
	if err := s.db.WithContext(ctx).First(&claim, id).Error; err != nil {
		return nil, fmt.Errorf("refund claim not found: %w", err)
	}

	claim.Status = req.Status
	claim.ApprovedAmount = req.ApprovedAmount
	claim.ApprovedByID = &approvedByID

	if err := s.repo.UpdateRefundClaim(ctx, &claim); err != nil {
		return nil, fmt.Errorf("failed to update refund claim: %w", err)
	}
	return &claim, nil
}
