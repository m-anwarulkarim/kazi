package order

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type GroupOrderService interface {
	CreateGroupOrder(ctx context.Context, masterUserID uuid.UUID, req *CreateGroupOrderRequest) (*models.GroupOrder, error)
	GetGroupOrder(ctx context.Context, id uuid.UUID) (*models.GroupOrder, error)
	GetGroupOrderByCode(ctx context.Context, shareCode string) (*models.GroupOrder, error)
	JoinGroupOrder(ctx context.Context, shareCode string, req *JoinGroupOrderRequest) (*models.GroupOrderMember, error)
	AddItem(ctx context.Context, memberID uuid.UUID, req *AddGroupItemRequest) (*models.GroupOrderItem, error)
	UpdateItem(ctx context.Context, itemID uuid.UUID, req *UpdateGroupItemRequest) (*models.GroupOrderItem, error)
	RemoveItem(ctx context.Context, itemID, memberID uuid.UUID) error
	MemberReady(ctx context.Context, memberID uuid.UUID) (*models.GroupOrderMember, error)
	LockGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) (*models.GroupOrder, error)
	UnlockGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) (*models.GroupOrder, error)
	FinalizeGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID, req *FinalizeGroupOrderRequest) (*models.GroupOrder, error)
	ChangeMaster(ctx context.Context, groupOrderID, currentMasterID, newMasterID uuid.UUID) (*models.GroupOrder, error)
	RemoveMember(ctx context.Context, groupOrderID, masterUserID, memberID uuid.UUID) error
	CancelGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) error
	GetUserGroupOrders(ctx context.Context, userID uuid.UUID, status *string, limit, offset int) ([]models.GroupOrder, error)
	RecalcTotals(ctx context.Context, groupOrderID uuid.UUID) error
	AdminListGroupOrders(ctx context.Context, status *string, search string, limit, offset int) ([]models.GroupOrder, int64, error)
	AdminCancelGroupOrder(ctx context.Context, groupOrderID uuid.UUID) error
	ResolveMasterUserID(ctx context.Context, groupOrderID, memberID uuid.UUID) (uuid.UUID, error)
}

type groupOrderService struct {
	db       *gorm.DB
	notifier OrderNotifier
}

func NewGroupOrderService(db *gorm.DB, notifier OrderNotifier) GroupOrderService {
	return &groupOrderService{db: db, notifier: notifier}
}

// --- Request/Response types ---

type CreateGroupOrderRequest struct {
	MerchantID      uuid.UUID `json:"merchant_id" validate:"required"`
	OrderType       string    `json:"order_type" validate:"oneof=delivery pickup"`
	BillSplitMode   string    `json:"bill_split_mode" validate:"oneof=single equal per_item"`
	AddressID       *uuid.UUID `json:"address_id,omitempty"`
	DeliveryAddress *string   `json:"delivery_address,omitempty"`
	DeliveryNote    *string   `json:"delivery_note,omitempty"`
	Latitude        *float64  `json:"latitude,omitempty"`
	Longitude       *float64  `json:"longitude,omitempty"`
	Deadline        *time.Time `json:"deadline,omitempty"`
	MaxMembers      *int       `json:"max_members,omitempty"`
	GuestName       *string    `json:"guest_name,omitempty"`
	GuestPhone      *string    `json:"guest_phone,omitempty"`
}

type JoinGroupOrderRequest struct {
	UserID           *uuid.UUID `json:"user_id,omitempty"`
	GuestName        *string    `json:"guest_name,omitempty"`
	GuestPhone       *string    `json:"guest_phone,omitempty"`
	DeviceFingerprint *string   `json:"device_fingerprint,omitempty"`
	DeviceInfo       map[string]interface{} `json:"device_info,omitempty"`
	ReferralSource   *string    `json:"referral_source,omitempty"`
}

type AddGroupItemRequest struct {
	ProductID           uuid.UUID  `json:"product_id" validate:"required"`
	VariantID           *uuid.UUID `json:"variant_id,omitempty"`
	ProductName         string     `json:"product_name" validate:"required"`
	ProductNameBn       *string    `json:"product_name_bn,omitempty"`
	ProductImageURL     *string    `json:"product_image_url,omitempty"`
	Quantity            int        `json:"quantity" validate:"min=1"`
	UnitPrice           int64      `json:"unit_price" validate:"min=0"`
	SpecialInstructions *string    `json:"special_instructions,omitempty"`
	Addons              interface{} `json:"addons,omitempty"`
}

type UpdateGroupItemRequest struct {
	Quantity            *int    `json:"quantity,omitempty" validate:"omitempty,min=1"`
	SpecialInstructions *string `json:"special_instructions,omitempty"`
}

type FinalizeGroupOrderRequest struct {
	BillSplitMode string `json:"bill_split_mode" validate:"oneof=single equal per_item"`
}

// --- Service methods ---

func (s *groupOrderService) CreateGroupOrder(ctx context.Context, masterUserID uuid.UUID, req *CreateGroupOrderRequest) (*models.GroupOrder, error) {
	isGuestHost := false
	guestHostName := "Group Host"
	if req.GuestName != nil && strings.TrimSpace(*req.GuestName) != "" {
		guestHostName = strings.TrimSpace(*req.GuestName)
	}
	if masterUserID == uuid.Nil {
		isGuestHost = true
		guestUser := models.User{
			ID:       uuid.New(),
			Phone:    fmt.Sprintf("g-%s", uuid.NewString()[:12]),
			FullName: guestHostName,
			Role:     "customer",
			Status:   "active",
		}
		if err := s.db.WithContext(ctx).Create(&guestUser).Error; err != nil {
			return nil, fmt.Errorf("failed to create guest host: %w", err)
		}
		masterUserID = guestUser.ID
	}

	code, err := generateShareCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate share code: %w", err)
	}

	maxMembers := 10
	if req.MaxMembers != nil && *req.MaxMembers > 0 {
		maxMembers = *req.MaxMembers
	}

	splitMode := "single"
	if req.BillSplitMode != "" {
		splitMode = req.BillSplitMode
	}

	orderType := "delivery"
	if req.OrderType != "" {
		orderType = req.OrderType
	}

	go_ := models.GroupOrder{
		MerchantID:      req.MerchantID,
		MasterUserID:    masterUserID,
		ShareCode:       code,
		OrderType:       orderType,
		Status:          "open",
		AddressID:       req.AddressID,
		DeliveryAddress: req.DeliveryAddress,
		DeliveryNote:    req.DeliveryNote,
		BillSplitMode:   splitMode,
		Deadline:        req.Deadline,
		MaxMembers:      maxMembers,
	}

	if req.Latitude != nil && req.Longitude != nil {
		go_.DeliveryLocation = &models.GeoPoint{Lat: *req.Latitude, Lng: *req.Longitude}
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&go_).Error; err != nil {
			return fmt.Errorf("failed to create group order: %w", err)
		}

		master := models.GroupOrderMember{
			GroupOrderID: go_.ID,
			UserID:       &masterUserID,
			Role:         "master",
			Status:       "browsing",
		}
		if isGuestHost {
			master.GuestName = &guestHostName
			if req.GuestPhone != nil && strings.TrimSpace(*req.GuestPhone) != "" {
				gp := strings.TrimSpace(*req.GuestPhone)
				master.GuestPhone = &gp
			}
		}

		var orderCount int64
		tx.Model(&models.Order{}).Where("user_id = ? AND status = 'delivered'", masterUserID).Count(&orderCount)
		master.OrderCount = int(orderCount)
		master.IsTrusted = orderCount > 0

		if err := tx.Create(&master).Error; err != nil {
			return fmt.Errorf("failed to create master member: %w", err)
		}

		go_.Members = []models.GroupOrderMember{master}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.GetGroupOrder(ctx, go_.ID)
}

func (s *groupOrderService) ResolveMasterUserID(ctx context.Context, groupOrderID, memberID uuid.UUID) (uuid.UUID, error) {
	var row struct {
		MasterUserID uuid.UUID `gorm:"column:master_user_id"`
	}
	err := s.db.WithContext(ctx).Raw(`
		SELECT go.master_user_id
		FROM group_orders go
		JOIN group_order_members gm ON gm.group_order_id = go.id
		WHERE go.id = ? AND gm.id = ? AND gm.role = 'master' AND gm.status != 'removed'
		LIMIT 1
	`, groupOrderID, memberID).Scan(&row).Error
	if err != nil || row.MasterUserID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("unauthorized")
	}
	return row.MasterUserID, nil
}

func (s *groupOrderService) GetGroupOrder(ctx context.Context, id uuid.UUID) (*models.GroupOrder, error) {
	var go_ models.GroupOrder
	err := s.db.WithContext(ctx).
		Preload("Members.Items").
		Preload("Members.User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "full_name", "phone", "avatar_url")
		}).
		Preload("Merchant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "business_name", "logo_url")
		}).
		First(&go_, "id = ?", id).Error
	if err != nil {
		return nil, fmt.Errorf("group order not found: %w", err)
	}
	return &go_, nil
}

func (s *groupOrderService) GetGroupOrderByCode(ctx context.Context, shareCode string) (*models.GroupOrder, error) {
	var go_ models.GroupOrder
	err := s.db.WithContext(ctx).
		Preload("Members.Items").
		Preload("Members.User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "full_name", "phone", "avatar_url")
		}).
		Preload("Merchant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "business_name", "logo_url")
		}).
		First(&go_, "share_code = ?", shareCode).Error
	if err != nil {
		return nil, fmt.Errorf("group order not found: %w", err)
	}
	return &go_, nil
}

func (s *groupOrderService) JoinGroupOrder(ctx context.Context, shareCode string, req *JoinGroupOrderRequest) (*models.GroupOrderMember, error) {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).
		Preload("Members").
		First(&go_, "share_code = ?", shareCode).Error; err != nil {
		return nil, fmt.Errorf("group order not found: %w", err)
	}

	if go_.Status != "open" {
		return nil, fmt.Errorf("group order is %s, cannot join", go_.Status)
	}

	if len(go_.Members) >= go_.MaxMembers {
		return nil, fmt.Errorf("group order is full (max %d members)", go_.MaxMembers)
	}

	if req.UserID != nil {
		for _, m := range go_.Members {
			if m.UserID != nil && *m.UserID == *req.UserID {
				// Update guest phone/name/device if newly provided
				updates := map[string]interface{}{}
				if req.GuestPhone != nil && strings.TrimSpace(*req.GuestPhone) != "" {
					updates["guest_phone"] = strings.TrimSpace(*req.GuestPhone)
				}
				if req.GuestName != nil && strings.TrimSpace(*req.GuestName) != "" {
					updates["guest_name"] = strings.TrimSpace(*req.GuestName)
				}
				if req.DeviceFingerprint != nil && strings.TrimSpace(*req.DeviceFingerprint) != "" {
					updates["device_fingerprint"] = strings.TrimSpace(*req.DeviceFingerprint)
				}
				if len(updates) > 0 {
					_ = s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).Where("id = ?", m.ID).Updates(updates).Error
				}
				return &m, nil
			}
		}
		if req.GuestPhone == nil || strings.TrimSpace(*req.GuestPhone) == "" {
			var uRow struct {
				FullName string
				Phone    string
			}
			if err := s.db.WithContext(ctx).Raw(`SELECT full_name, phone FROM users WHERE id = ?`, *req.UserID).Scan(&uRow).Error; err == nil {
				if uRow.Phone != "" {
					p := uRow.Phone
					req.GuestPhone = &p
				}
				if (req.GuestName == nil || strings.TrimSpace(*req.GuestName) == "") && uRow.FullName != "" {
					n := uRow.FullName
					req.GuestName = &n
				}
			}
		}
	}

	member := models.GroupOrderMember{
		GroupOrderID:      go_.ID,
		UserID:            req.UserID,
		GuestName:         req.GuestName,
		GuestPhone:        req.GuestPhone,
		Role:              "member",
		Status:            "browsing",
		DeviceFingerprint: req.DeviceFingerprint,
		ReferralSource:    req.ReferralSource,
	}

	if req.UserID != nil {
		var orderCount int64
		s.db.WithContext(ctx).Model(&models.Order{}).Where("user_id = ? AND status = 'delivered'", *req.UserID).Count(&orderCount)
		member.OrderCount = int(orderCount)
		member.IsTrusted = orderCount > 0
	}

	if err := s.db.WithContext(ctx).Create(&member).Error; err != nil {
		return nil, fmt.Errorf("failed to join group order: %w", err)
	}

	if s.notifier != nil {
		s.notifier.Notify(ctx, go_.MasterUserID, "GROUP_MEMBER_JOINED",
			"New member joined!",
			fmt.Sprintf("Someone joined your group order at %s", go_.ShareCode),
			map[string]interface{}{"group_order_id": go_.ID, "member_id": member.ID})
	}

	return &member, nil
}

func (s *groupOrderService) AddItem(ctx context.Context, memberID uuid.UUID, req *AddGroupItemRequest) (*models.GroupOrderItem, error) {
	var member models.GroupOrderMember
	if err := s.db.WithContext(ctx).First(&member, "id = ?", memberID).Error; err != nil {
		return nil, fmt.Errorf("member not found: %w", err)
	}

	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ?", member.GroupOrderID).Error; err != nil {
		return nil, fmt.Errorf("group order not found: %w", err)
	}
	if go_.Status != "open" {
		return nil, fmt.Errorf("group order is %s, cannot add items", go_.Status)
	}

	qty := req.Quantity
	if qty < 1 {
		qty = 1
	}

	item := models.GroupOrderItem{
		GroupOrderID:        member.GroupOrderID,
		MemberID:            memberID,
		ProductID:           req.ProductID,
		VariantID:           req.VariantID,
		ProductName:         req.ProductName,
		ProductNameBn:       req.ProductNameBn,
		ProductImageURL:     req.ProductImageURL,
		Quantity:            qty,
		UnitPrice:           req.UnitPrice,
		TotalPrice:          req.UnitPrice * int64(qty),
		SpecialInstructions: req.SpecialInstructions,
	}

	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, fmt.Errorf("failed to add item: %w", err)
	}

	_ = s.recalcMemberSubtotal(ctx, memberID)
	_ = s.RecalcTotals(ctx, member.GroupOrderID)

	return &item, nil
}

func (s *groupOrderService) UpdateItem(ctx context.Context, itemID uuid.UUID, req *UpdateGroupItemRequest) (*models.GroupOrderItem, error) {
	var item models.GroupOrderItem
	if err := s.db.WithContext(ctx).First(&item, "id = ?", itemID).Error; err != nil {
		return nil, fmt.Errorf("item not found: %w", err)
	}

	if req.Quantity != nil && *req.Quantity > 0 {
		item.Quantity = *req.Quantity
		item.TotalPrice = item.UnitPrice * int64(*req.Quantity)
	}
	if req.SpecialInstructions != nil {
		item.SpecialInstructions = req.SpecialInstructions
	}

	if err := s.db.WithContext(ctx).Save(&item).Error; err != nil {
		return nil, fmt.Errorf("failed to update item: %w", err)
	}

	_ = s.recalcMemberSubtotal(ctx, item.MemberID)
	_ = s.RecalcTotals(ctx, item.GroupOrderID)

	return &item, nil
}

func (s *groupOrderService) RemoveItem(ctx context.Context, itemID, memberID uuid.UUID) error {
	var item models.GroupOrderItem
	if err := s.db.WithContext(ctx).First(&item, "id = ? AND member_id = ?", itemID, memberID).Error; err != nil {
		return fmt.Errorf("item not found: %w", err)
	}

	groupOrderID := item.GroupOrderID
	if err := s.db.WithContext(ctx).Delete(&item).Error; err != nil {
		return fmt.Errorf("failed to remove item: %w", err)
	}

	_ = s.recalcMemberSubtotal(ctx, memberID)
	_ = s.RecalcTotals(ctx, groupOrderID)

	return nil
}

func (s *groupOrderService) MemberReady(ctx context.Context, memberID uuid.UUID) (*models.GroupOrderMember, error) {
	var member models.GroupOrderMember
	if err := s.db.WithContext(ctx).Preload("Items").First(&member, "id = ?", memberID).Error; err != nil {
		return nil, fmt.Errorf("member not found: %w", err)
	}

	if len(member.Items) == 0 {
		return nil, fmt.Errorf("cannot mark ready with no items")
	}

	now := time.Now()
	member.Status = "ready"
	member.ReadyAt = &now
	if err := s.db.WithContext(ctx).Save(&member).Error; err != nil {
		return nil, fmt.Errorf("failed to update member status: %w", err)
	}

	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ?", member.GroupOrderID).Error; err == nil && s.notifier != nil {
		s.notifier.Notify(ctx, go_.MasterUserID, "GROUP_MEMBER_READY",
			"Member is ready!",
			"A member has finished selecting items",
			map[string]interface{}{"group_order_id": go_.ID, "member_id": member.ID})
	}

	return &member, nil
}

func (s *groupOrderService) LockGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) (*models.GroupOrder, error) {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ? AND master_user_id = ?", groupOrderID, masterUserID).Error; err != nil {
		return nil, fmt.Errorf("group order not found or unauthorized: %w", err)
	}

	if go_.Status != "open" {
		return nil, fmt.Errorf("group order is %s, can only lock from open", go_.Status)
	}

	go_.Status = "locked"
	if err := s.db.WithContext(ctx).Save(&go_).Error; err != nil {
		return nil, fmt.Errorf("failed to lock group order: %w", err)
	}

	return &go_, nil
}

func (s *groupOrderService) UnlockGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) (*models.GroupOrder, error) {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ? AND master_user_id = ?", groupOrderID, masterUserID).Error; err != nil {
		return nil, fmt.Errorf("group order not found or unauthorized: %w", err)
	}

	if go_.Status != "locked" {
		return nil, fmt.Errorf("group order is %s, can only unlock from locked", go_.Status)
	}

	go_.Status = "open"
	if err := s.db.WithContext(ctx).Save(&go_).Error; err != nil {
		return nil, fmt.Errorf("failed to unlock group order: %w", err)
	}

	return s.GetGroupOrder(ctx, groupOrderID)
}

func (s *groupOrderService) FinalizeGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID, req *FinalizeGroupOrderRequest) (*models.GroupOrder, error) {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).
		Preload("Members.Items").
		First(&go_, "id = ? AND master_user_id = ?", groupOrderID, masterUserID).Error; err != nil {
		return nil, fmt.Errorf("group order not found or unauthorized: %w", err)
	}

	if go_.Status != "open" && go_.Status != "locked" {
		return nil, fmt.Errorf("group order is %s, cannot finalize", go_.Status)
	}

	if req.BillSplitMode != "" {
		go_.BillSplitMode = req.BillSplitMode
	}

	_ = s.RecalcTotals(ctx, groupOrderID)
	s.db.WithContext(ctx).First(&go_, "id = ?", groupOrderID)

	s.calculateShares(ctx, &go_)

	// Create a real Order record so group orders enter the standard restaurant/tracking/thank-you flow.
	if go_.OrderID == nil {
		var groupItems []models.GroupOrderItem
		s.db.WithContext(ctx).Where("group_order_id = ?", groupOrderID).Find(&groupItems)

		if len(groupItems) > 0 {
			countryCode := "BD"
			currency := "BDT"
			var merchantRow struct {
				UserID      uuid.UUID
				CountryCode *string
				Currency    *string
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT m.user_id, c.code AS country_code, c.currency_code AS currency
				FROM merchants m
				LEFT JOIN countries c ON c.id = m.country_id
				WHERE m.id = ?
				LIMIT 1
			`, go_.MerchantID).Scan(&merchantRow).Error
			if merchantRow.CountryCode != nil && strings.TrimSpace(*merchantRow.CountryCode) != "" {
				countryCode = strings.ToUpper(strings.TrimSpace(*merchantRow.CountryCode))
			}
			if merchantRow.Currency != nil && strings.TrimSpace(*merchantRow.Currency) != "" {
				currency = strings.ToUpper(strings.TrimSpace(*merchantRow.Currency))
			}

			orderType := go_.OrderType
			if strings.TrimSpace(orderType) == "" {
				orderType = "delivery"
			}
			orderID := uuid.New()
			orderNumber := fmt.Sprintf("GRP-%s", strings.ToUpper(orderID.String()[:8]))
			codMethod := "cod"
			now := time.Now()

			newOrder := models.Order{
				ID:               orderID,
				CreatedAt:        now,
				UpdatedAt:        now,
				OrderNumber:      orderNumber,
				UserID:           go_.MasterUserID,
				MerchantID:       go_.MerchantID,
				AddressID:        go_.AddressID,
				CountryCode:      countryCode,
				Currency:         currency,
				Status:           "pending",
				OrderType:        orderType,
				PaymentStatus:    "pending",
				PaymentMethod:    &codMethod,
				DeliveryLocation: go_.DeliveryLocation,
				DeliveryAddress:  go_.DeliveryAddress,
				DeliveryNote:     go_.DeliveryNote,
				Subtotal:         go_.Subtotal,
				DeliveryFee:      go_.DeliveryFee,
				ServiceFee:       go_.ServiceFee,
				TaxAmount:        go_.TaxAmount,
				DiscountAmount:   go_.DiscountAmount,
				TotalAmount:      go_.TotalAmount,
			}

			if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				if err := tx.Create(&newOrder).Error; err != nil {
					return err
				}
				orderItems := make([]models.OrderItem, 0, len(groupItems))
				for _, gi := range groupItems {
					orderItems = append(orderItems, models.OrderItem{
						ID:                  uuid.New(),
						OrderID:             orderID,
						ProductID:           gi.ProductID,
						ProductName:         gi.ProductName,
						Quantity:            gi.Quantity,
						UnitPrice:           gi.UnitPrice,
						TotalPrice:          gi.TotalPrice,
						SpecialInstructions: gi.SpecialInstructions,
						SelectedAddons:      gi.Addons,
						Status:              "pending",
						CreatedAt:           now,
					})
				}
				if err := tx.Create(&orderItems).Error; err != nil {
					return err
				}
				go_.OrderID = &orderID
				go_.Status = "submitted"
				return tx.Save(&go_).Error
			}); err != nil {
				return nil, fmt.Errorf("failed to create order for group order: %w", err)
			}

			if s.notifier != nil && merchantRow.UserID != uuid.Nil {
				s.notifier.Notify(ctx, merchantRow.UserID, "new_order", "New Group Order", fmt.Sprintf("Group order %s has been submitted", orderNumber), map[string]interface{}{
					"order_id":       orderID.String(),
					"order_number":   orderNumber,
					"group_order_id": go_.ID.String(),
				})
			}

			// Notify every participating member with their split share & payment link when split mode is active
			if s.notifier != nil && (go_.BillSplitMode == "equal" || go_.BillSplitMode == "per_item") {
				var updatedMembers []models.GroupOrderMember
				_ = s.db.WithContext(ctx).Where("group_order_id = ? AND status != 'removed'", groupOrderID).Find(&updatedMembers).Error
				for _, m := range updatedMembers {
					if m.UserID != nil && *m.UserID != uuid.Nil {
						payURL := fmt.Sprintf("/pay/%s?member=%s", orderID.String(), m.ID.String())
						s.notifier.Notify(ctx, *m.UserID, "GROUP_SPLIT_PAYMENT",
							"Group Order Payment Link",
							fmt.Sprintf("Order %s submitted! Your share is %d %s. Tap to pay.", orderNumber, m.ShareAmount, currency),
							map[string]interface{}{
								"order_id":       orderID.String(),
								"group_order_id": go_.ID.String(),
								"member_id":      m.ID.String(),
								"share_amount":   m.ShareAmount,
								"payment_url":    payURL,
								"cod_allowed":    m.OrderCount > 0 || m.IsTrusted,
							})
					}
				}
			}

			return s.GetGroupOrder(ctx, groupOrderID)
		}
	}

	go_.Status = "submitted"
	if err := s.db.WithContext(ctx).Save(&go_).Error; err != nil {
		return nil, fmt.Errorf("failed to finalize group order: %w", err)
	}

	return s.GetGroupOrder(ctx, groupOrderID)
}

func (s *groupOrderService) ChangeMaster(ctx context.Context, groupOrderID, currentMasterID, newMasterID uuid.UUID) (*models.GroupOrder, error) {
	return nil, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var go_ models.GroupOrder
		if err := tx.First(&go_, "id = ? AND master_user_id = ?", groupOrderID, currentMasterID).Error; err != nil {
			return fmt.Errorf("group order not found or unauthorized: %w", err)
		}

		if err := tx.Model(&models.GroupOrderMember{}).
			Where("group_order_id = ? AND user_id = ?", groupOrderID, currentMasterID).
			Update("role", "member").Error; err != nil {
			return fmt.Errorf("failed to demote current master: %w", err)
		}

		if err := tx.Model(&models.GroupOrderMember{}).
			Where("group_order_id = ? AND user_id = ?", groupOrderID, newMasterID).
			Update("role", "master").Error; err != nil {
			return fmt.Errorf("failed to promote new master: %w", err)
		}

		go_.MasterUserID = newMasterID
		return tx.Save(&go_).Error
	})
}

func (s *groupOrderService) RemoveMember(ctx context.Context, groupOrderID, masterUserID, memberID uuid.UUID) error {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ? AND master_user_id = ?", groupOrderID, masterUserID).Error; err != nil {
		return fmt.Errorf("group order not found or unauthorized: %w", err)
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("member_id = ? AND group_order_id = ?", memberID, groupOrderID).
			Delete(&models.GroupOrderItem{}).Error; err != nil {
			return fmt.Errorf("failed to remove member items: %w", err)
		}

		if err := tx.Model(&models.GroupOrderMember{}).
			Where("id = ? AND group_order_id = ?", memberID, groupOrderID).
			Update("status", "removed").Error; err != nil {
			return fmt.Errorf("failed to remove member: %w", err)
		}

		_ = s.RecalcTotals(ctx, groupOrderID)
		return nil
	})
}

func (s *groupOrderService) CancelGroupOrder(ctx context.Context, groupOrderID, masterUserID uuid.UUID) error {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ? AND master_user_id = ?", groupOrderID, masterUserID).Error; err != nil {
		return fmt.Errorf("group order not found or unauthorized: %w", err)
	}

	if go_.Status == "completed" {
		return fmt.Errorf("cannot cancel a completed group order")
	}

	go_.Status = "cancelled"
	return s.db.WithContext(ctx).Save(&go_).Error
}

func (s *groupOrderService) GetUserGroupOrders(ctx context.Context, userID uuid.UUID, status *string, limit, offset int) ([]models.GroupOrder, error) {
	var memberGroupIDs []uuid.UUID
	q := s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).
		Select("group_order_id").
		Where("user_id = ?", userID)

	if err := q.Pluck("group_order_id", &memberGroupIDs).Error; err != nil {
		return nil, fmt.Errorf("failed to get member groups: %w", err)
	}

	query := s.db.WithContext(ctx).
		Preload("Members.User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "full_name", "avatar_url")
		}).
		Preload("Merchant", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "business_name", "logo_url")
		}).
		Where("id IN ?", memberGroupIDs).
		Order("created_at DESC")

	if status != nil && *status != "" {
		query = query.Where("status = ?", *status)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	var orders []models.GroupOrder
	if err := query.Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("failed to get group orders: %w", err)
	}
	return orders, nil
}

func (s *groupOrderService) RecalcTotals(ctx context.Context, groupOrderID uuid.UUID) error {
	var items []models.GroupOrderItem
	s.db.WithContext(ctx).Where("group_order_id = ?", groupOrderID).Find(&items)

	var subtotal int64
	for _, item := range items {
		subtotal += item.TotalPrice
	}

	return s.db.WithContext(ctx).Model(&models.GroupOrder{}).
		Where("id = ?", groupOrderID).
		Updates(map[string]interface{}{
			"subtotal":     subtotal,
			"total_amount": subtotal,
		}).Error
}

// --- Internal helpers ---

func (s *groupOrderService) recalcMemberSubtotal(ctx context.Context, memberID uuid.UUID) error {
	var items []models.GroupOrderItem
	s.db.WithContext(ctx).Where("member_id = ?", memberID).Find(&items)

	var subtotal int64
	for _, item := range items {
		subtotal += item.TotalPrice
	}

	return s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).
		Where("id = ?", memberID).
		Update("subtotal", subtotal).Error
}

func (s *groupOrderService) calculateShares(ctx context.Context, go_ *models.GroupOrder) {
	activeMembers := make([]models.GroupOrderMember, 0)
	for _, m := range go_.Members {
		if m.Status != "removed" {
			activeMembers = append(activeMembers, m)
		}
	}

	switch go_.BillSplitMode {
	case "equal":
		if len(activeMembers) == 0 {
			return
		}
		share := int64(math.Ceil(float64(go_.TotalAmount) / float64(len(activeMembers))))
		for _, m := range activeMembers {
			s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).
				Where("id = ?", m.ID).
				Update("share_amount", share)
		}

	case "per_item":
		for _, m := range activeMembers {
			s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).
				Where("id = ?", m.ID).
				Update("share_amount", m.Subtotal)
		}

	default:
		if len(activeMembers) > 0 {
			s.db.WithContext(ctx).Model(&models.GroupOrderMember{}).
				Where("id = ? AND group_order_id = ?", activeMembers[0].ID, go_.ID).
				Update("share_amount", go_.TotalAmount)
		}
	}
}

func (s *groupOrderService) AdminListGroupOrders(ctx context.Context, status *string, search string, limit, offset int) ([]models.GroupOrder, int64, error) {
	q := s.db.WithContext(ctx).Model(&models.GroupOrder{})
	if status != nil && *status != "" {
		q = q.Where("status = ?", *status)
	}
	if search != "" {
		q = q.Where("share_code ILIKE ? OR id::text ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count group orders: %w", err)
	}

	var orders []models.GroupOrder
	if err := q.Preload("Members").Preload("Members.User").Preload("Merchant").Preload("Master").
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list group orders: %w", err)
	}
	return orders, total, nil
}

func (s *groupOrderService) AdminCancelGroupOrder(ctx context.Context, groupOrderID uuid.UUID) error {
	var go_ models.GroupOrder
	if err := s.db.WithContext(ctx).First(&go_, "id = ?", groupOrderID).Error; err != nil {
		return fmt.Errorf("group order not found: %w", err)
	}
	if go_.Status == "cancelled" || go_.Status == "completed" {
		return fmt.Errorf("group order is already %s", go_.Status)
	}
	return s.db.WithContext(ctx).Model(&go_).Update("status", "cancelled").Error
}

func generateShareCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
