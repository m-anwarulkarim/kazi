package main

import (
	"context"
	"errors"
	"strings"

	"github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/modules/order"
)

// wireAIOrdering connects the AI agent to the platform's real checkout so agent orders go through the
// exact same pricing, stock, fee, fraud and event pipeline as orders placed from the app.
func wireAIOrdering(aiSvc *ai.AIService, orders order.OrderService) {
	build := func(in ai.AgentOrderInput) *order.CreateOrderRequest {
		items := make([]order.OrderItemRequest, 0, len(in.Items))
		for _, it := range in.Items {
			items = append(items, order.OrderItemRequest{ProductID: it.ProductID, ItemName: it.Name, Quantity: it.Quantity})
		}
		return &order.CreateOrderRequest{
			MerchantID:          in.MerchantID,
			OrderType:           order.OrderTypeFood,
			PaymentMethod:       order.PaymentMethodCOD,
			DeliveryAddress:     in.Address,
			DeliveryLat:         in.Lat,
			DeliveryLng:         in.Lng,
			SpecialInstructions: in.Note,
			IdempotencyKey:      in.IdempotencyKey,
			Items:               items,
		}
	}

	aiSvc.SetOrderQuoter(func(ctx context.Context, in ai.AgentOrderInput) (*ai.AgentQuote, error) {
		q, err := orders.QuoteOrder(ctx, in.UserID, build(in))
		if err != nil {
			return nil, err
		}
		reason := q.Reason
		if len(q.ItemErrors) > 0 && reason == "" {
			reason = "some items are unavailable"
		}
		return &ai.AgentQuote{
			SubtotalBDT: float64(q.Subtotal) / 100.0,
			DeliveryBDT: float64(q.DeliveryFee+q.ServiceFee) / 100.0,
			TotalBDT:    float64(q.Total) / 100.0,
			Deliverable: q.Deliverable && len(q.ItemErrors) == 0,
			Reason:      reason,
		}, nil
	})

	aiSvc.SetOrderPlacer(func(ctx context.Context, in ai.AgentOrderInput) (*ai.AgentOrderResult, error) {
		if strings.TrimSpace(in.Address) == "" {
			return nil, errors.New("delivery address is required")
		}
		o, err := orders.CreateOrder(ctx, in.UserID, build(in), "", "kazi-ai-agent")
		if err != nil {
			return nil, err
		}
		return &ai.AgentOrderResult{OrderID: o.ID, OrderNumber: o.OrderNumber, TotalBDT: float64(o.TotalAmount) / 100.0}, nil
	})
}
