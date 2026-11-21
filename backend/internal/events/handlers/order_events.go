package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type OrderEventHandler struct {
	db       *gorm.DB
	producer *events.Producer
	log      *zap.Logger
	notifier *Notifier
	// OnDelivered runs after an order reaches "delivered" (idempotent hooks such as
	// loyalty points). It is optional.
	OnDelivered func(ctx context.Context, orderID uuid.UUID)
}

// NewOrderEventHandler keeps its original signature; the legacy hub argument is
// ignored because realtime frames now travel through Notifier -> Redis -> API hub.
func NewOrderEventHandler(db *gorm.DB, producer *events.Producer, log *zap.Logger, _ NotifHubSender) *OrderEventHandler {
	return &OrderEventHandler{db: db, producer: producer, log: log}
}

func (h *OrderEventHandler) SetNotifier(n *Notifier) { h.notifier = n }

// orderEligibleForRiders reports whether riders may already pick the order up.
func orderEligibleForRiders(status string) bool {
	return status == "confirmed" || status == "preparing" || status == "ready"
}

// orderNeedsRider reports whether an order type requires a rider for fulfillment.
func orderNeedsRider(orderType string) bool {
	switch strings.ToLower(strings.TrimSpace(orderType)) {
	case "pickup", "dine_in":
		return false
	}
	return true
}

type orderRow struct {
	UserID        uuid.UUID `gorm:"column:user_id"`
	MerchantID    uuid.UUID `gorm:"column:merchant_id"`
	DriverID      *uuid.UUID
	Status        string
	Number        string  `gorm:"column:order_number"`
	OrderType     string  `gorm:"column:order_type"`
	PaymentMethod string  `gorm:"column:payment_method"`
	PaymentStatus string  `gorm:"column:payment_status"`
	MLat          float64 `gorm:"column:mlat"`
	MLng          float64 `gorm:"column:mlng"`
}

func (h *OrderEventHandler) loadOrder(ctx context.Context, orderID string) (*orderRow, error) {
	var o orderRow
	err := h.db.WithContext(ctx).Raw(`
		SELECT o.user_id, o.merchant_id, o.driver_id, o.status, o.order_number,
		       COALESCE(o.order_type, 'delivery') AS order_type,
		       COALESCE(o.payment_method, '') AS payment_method,
		       COALESCE(o.payment_status, 'pending') AS payment_status,
		       COALESCE(ST_Y(m.location::geometry), 0) AS mlat,
		       COALESCE(ST_X(m.location::geometry), 0) AS mlng
		FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.id = ?`, orderID).Scan(&o).Error
	if err != nil {
		return nil, err
	}
	if o.UserID == uuid.Nil {
		return nil, fmt.Errorf("order %s not found", orderID)
	}
	return &o, nil
}

// notifyRidersOfOpenOrder alerts the nearest online riders that an order is up for grabs.
// If no online riders are available, it falls back to alerting nearby offline riders.
func (h *OrderEventHandler) notifyRidersOfOpenOrder(ctx context.Context, orderID string, o *orderRow) {
	if h.notifier == nil || o.DriverID != nil || !orderNeedsRider(o.OrderType) {
		return
	}
	riders := h.notifier.NearbyDriverUsers(ctx, o.MLat, o.MLng, 8, uuid.Nil)
	if len(riders) > 0 {
		body := fmt.Sprintf("New delivery job: order #%s is being prepared | নতুন ডেলিভারি জব: অর্ডার #%s তৈরি হচ্ছে", o.Number, o.Number)
		if o.Status == "ready" {
			body = fmt.Sprintf("New delivery job: order #%s is ready for pickup | নতুন ডেলিভারি জব: অর্ডার #%s পিকআপের জন্য প্রস্তুত", o.Number, o.Number)
		}
		h.notifier.NotifyMany(ctx, riders, "delivery_available", "নতুন ডেলিভারি জব! | New Delivery Job!",
			body,
			map[string]interface{}{"entity_type": "order", "entity_id": orderID, "link_url": "/rider"})
		return
	}

	// Offline rider fallback when no online riders are in range
	offlineRiders := h.notifier.NearbyOfflineDriverUsers(ctx, o.MLat, o.MLng, 5, uuid.Nil)
	if len(offlineRiders) > 0 {
		fallbackTitle := "কাছেই নতুন ডেলিভারি সুযোগ! | New Delivery Opportunity Nearby!"
		fallbackBody := fmt.Sprintf("অর্ডার #%s প্রস্তুত বা তৈরি হচ্ছে। এখনই অনলাইনে গিয়ে অর্ডারটি গ্রহণ করুন! | Order #%s is available nearby. Go online now to accept!", o.Number, o.Number)
		if o.Status == "ready" {
			fallbackBody = fmt.Sprintf("অর্ডার #%s পিকআপের জন্য প্রস্তুত। এখনই অনলাইনে গিয়ে অর্ডারটি গ্রহণ করুন! | Order #%s is ready for pickup. Go online now to accept!", o.Number, o.Number)
		}
		h.notifier.NotifyMany(ctx, offlineRiders, "job_opportunity", fallbackTitle,
			fallbackBody,
			map[string]interface{}{
				"entity_type": "order",
				"entity_id":   orderID,
				"link_url":    "/rider",
				"is_fallback": "true",
			})
	}
}

func (h *OrderEventHandler) HandleOrderPlaced(ctx context.Context, event events.Event) error {
	var payload events.OrderPlacedPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("order.placed",
		zap.String("order_id", payload.OrderID),
		zap.String("user_id", payload.UserID),
		zap.String("merchant_id", payload.MerchantID),
		zap.Int64("total", payload.Total),
	)
	if h.notifier == nil {
		return nil
	}

	data := map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID}
	h.notifier.Notify(ctx, uuidParse(payload.UserID), "ORDER", "অর্ডার গৃহীত! | Order Received!",
		"আপনার অর্ডার পাঠানো হয়েছে। কনফার্মেশনের অপেক্ষায় আছি। | Your order has been placed. Waiting for merchant confirmation.", data)

	// Merchant notifications must go to the merchant's owner/staff USER ids — the
	// merchant id itself is not a user id and violates notifications.user_id's FK.
	h.notifier.NotifyMany(ctx, h.notifier.MerchantRecipients(ctx, uuidParse(payload.MerchantID)),
		"ORDER", "নতুন অর্ডার! | New Order!", "নতুন অর্ডার এসেছে। | A new order arrived. Please confirm quickly.", data)

	// Notify Admins about the new incoming order
	if o, err := h.loadOrder(ctx, payload.OrderID); err == nil {
		h.notifier.NotifyMany(ctx, h.notifier.AdminRecipients(ctx),
			"ORDER", "নতুন অর্ডার | New Order Placed",
			fmt.Sprintf("অর্ডার #%s (মোট: ৳%.2f) | Order #%s placed (Total: ৳%.2f)", o.Number, float64(payload.Total)/100.0, o.Number, float64(payload.Total)/100.0), data)

		// Orders that skip the confirmation step (auto-confirm) are immediately rider-visible.
		if orderNeedsRider(o.OrderType) && orderEligibleForRiders(o.Status) {
			h.notifyRidersOfOpenOrder(ctx, payload.OrderID, o)
		}
	}
	return nil
}

func (h *OrderEventHandler) HandleOrderStatusChanged(ctx context.Context, event events.Event) error {
	var payload events.OrderStatusPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("order.status_changed",
		zap.String("order_id", payload.OrderID),
		zap.String("old", payload.OldStatus),
		zap.String("new", payload.NewStatus),
	)

	if payload.NewStatus == "delivered" && h.OnDelivered != nil {
		if id, err := uuid.Parse(payload.OrderID); err == nil {
			h.OnDelivered(ctx, id)
		}
	}
	if h.notifier == nil {
		return nil
	}

	o, err := h.loadOrder(ctx, payload.OrderID)
	if err != nil {
		h.log.Warn("could not look up order for notification", zap.String("order_id", payload.OrderID), zap.Error(err))
		return nil
	}

	hasRider := o.DriverID != nil && *o.DriverID != uuid.Nil
	if title, body := statusNotificationText(payload.NewStatus, o.OrderType, hasRider, o.Number); title != "" {
		h.notifier.Notify(ctx, o.UserID, "ORDER", title, body, map[string]interface{}{
			"entity_type": "order", "order_id": payload.OrderID, "status": payload.NewStatus})
	}

	// Rider alert: fires once, when the order first becomes pickable.
	if orderNeedsRider(o.OrderType) && orderEligibleForRiders(payload.NewStatus) && !orderEligibleForRiders(payload.OldStatus) {
		h.notifyRidersOfOpenOrder(ctx, payload.OrderID, o)
	}

	// When NewStatus == "ready" and the order has a driver and orderNeedsRider: notify that driver's user
	if payload.NewStatus == "ready" && o.DriverID != nil && orderNeedsRider(o.OrderType) {
		var driverUsers []uuid.UUID
		_ = h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, *o.DriverID).Scan(&driverUsers).Error
		h.notifier.NotifyMany(ctx, driverUsers, "ORDER", "খাবার রেডি! | Order Ready!",
			fmt.Sprintf("অর্ডার #%s পিকআপের জন্য প্রস্তুত — এখনই যান। | Order #%s is ready — please pick it up now.", o.Number, o.Number),
			map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID, "status": "ready"})
	}

	if payload.NewStatus == "cancelled" {
		data := map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID, "status": "cancelled"}
		cancelBody := fmt.Sprintf("আপনার অর্ডার #%s বাতিল করা হয়েছে। | Your order #%s has been cancelled.", o.Number, o.Number)
		if strings.ToLower(strings.TrimSpace(o.PaymentStatus)) == "paid" {
			cancelBody = fmt.Sprintf("আপনার অর্ডার #%s বাতিল করা হয়েছে। রিফান্ড প্রক্রিয়া হবে। | Your order #%s has been cancelled. Refund will be processed soon.", o.Number, o.Number)
		}
		h.notifier.Notify(ctx, o.UserID, "ORDER", "অর্ডার বাতিল | Order Cancelled", cancelBody, data)
		h.notifier.NotifyMany(ctx, h.notifier.MerchantRecipients(ctx, o.MerchantID), "ORDER",
			"অর্ডার বাতিল | Order Cancelled", fmt.Sprintf("অর্ডার #%s বাতিল হয়েছে। | Order #%s has been cancelled.", o.Number, o.Number), data)
	}

	// Keep the assigned rider informed if the order is cancelled under them.
	if payload.NewStatus == "cancelled" && o.DriverID != nil {
		var riderUsers []uuid.UUID
		_ = h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, *o.DriverID).Scan(&riderUsers).Error
		h.notifier.NotifyMany(ctx, riderUsers, "ORDER", "অর্ডার বাতিল | Order Cancelled",
			fmt.Sprintf("অর্ডার #%s বাতিল। পিকআপে যাওয়ার প্রয়োজন নেই। | Order #%s cancelled. No need to go to pickup.", o.Number, o.Number),
			map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID})
	}
	return nil
}

func (h *OrderEventHandler) HandleOrderCancelled(ctx context.Context, event events.Event) error {
	var payload events.OrderStatusPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("order.cancelled", zap.String("order_id", payload.OrderID))
	if h.notifier == nil {
		return nil
	}
	o, err := h.loadOrder(ctx, payload.OrderID)
	if err != nil {
		return nil
	}
	data := map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID, "status": "cancelled"}
	cancelBody := fmt.Sprintf("আপনার অর্ডার #%s বাতিল করা হয়েছে। | Your order #%s has been cancelled.", o.Number, o.Number)
	if strings.ToLower(strings.TrimSpace(o.PaymentStatus)) == "paid" {
		cancelBody = fmt.Sprintf("আপনার অর্ডার #%s বাতিল করা হয়েছে। রিফান্ড প্রক্রিয়া হবে। | Your order #%s has been cancelled. Refund will be processed soon.", o.Number, o.Number)
	}
	h.notifier.Notify(ctx, o.UserID, "ORDER", "অর্ডার বাতিল | Order Cancelled", cancelBody, data)
	h.notifier.NotifyMany(ctx, h.notifier.MerchantRecipients(ctx, o.MerchantID), "ORDER",
		"অর্ডার বাতিল | Order Cancelled", fmt.Sprintf("অর্ডার #%s বাতিল হয়েছে। | Order #%s has been cancelled.", o.Number, o.Number), data)
	return nil
}

func statusNotificationText(status, orderType string, hasRider bool, orderNumber string) (string, string) {
	normType := strings.ToLower(strings.TrimSpace(orderType))
	switch status {
	case "confirmed":
		return "অর্ডার কনফার্মড | Order Confirmed", "মার্চেন্ট আপনার অর্ডার গ্রহণ করেছে। | The restaurant has accepted your order."
	case "preparing":
		return "রান্না হচ্ছে | Preparing", "আপনার অর্ডার প্রস্তুত হচ্ছে। | Your order is being prepared."
	case "ready":
		switch normType {
		case "pickup":
			return "আপনার খাবার প্রস্তুত! | Your food is ready!",
				fmt.Sprintf("কাউন্টারে এসে অর্ডার #%s সংগ্রহ করুন। | Please collect order #%s at the counter.", orderNumber, orderNumber)
		case "dine_in":
			return "আপনার খাবার প্রস্তুত! | Your food is ready!",
				fmt.Sprintf("আপনার টেবিলে অর্ডার #%s পরিবেশন করা হচ্ছে। | Order #%s is being served at your table.", orderNumber, orderNumber)
		default:
			if hasRider {
				return "খাবার রেডি! | Food is ready!",
					fmt.Sprintf("রাইডার রেস্তোরাঁয় যাচ্ছেন — অর্ডার #%s | Rider is heading to the restaurant — order #%s", orderNumber, orderNumber)
			}
			return "খাবার তৈরি! | Food is ready!",
				fmt.Sprintf("আমরা রাইডার খুঁজছি — অর্ডার #%s | Looking for a nearby rider — order #%s", orderNumber, orderNumber)
		}
	case "picked_up":
		return "রাইডার পিকআপ করেছে | Picked Up", "আপনার অর্ডার রাইডারের কাছে, আসছে। | Your order is with the rider and on the way."
	case "on_the_way":
		return "খাবার আসছে! | On the Way!", "রাইডার আপনার ঠিকানায় যাচ্ছে। | The rider is heading to your address."
	case "delivered":
		switch normType {
		case "pickup", "dine_in":
			return "সম্পন্ন! | Completed!",
				fmt.Sprintf("অর্ডার #%s সম্পন্ন হয়েছে। কাজী ব্যবহার করার জন্য ধন্যবাদ! | Order #%s is completed. Thank you for using KAZI!", orderNumber, orderNumber)
		default:
			return "ডেলিভারি সম্পন্ন! | Delivered!",
				fmt.Sprintf("অর্ডার #%s সফলভাবে ডেলিভারি হয়েছে। কাজী ব্যবহার করার জন্য ধন্যবাদ! | Order #%s has been delivered successfully. Thank you for choosing KAZI!", orderNumber, orderNumber)
		}
	default:
		return "", ""
	}
}

func uuidParse(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func strPtr(s string) *string {
	return &s
}
