package ai

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

func TestResolveCopilotCallerRoleIsolation(t *testing.T) {
	svc := NewAIService(nil)
	userID := uuid.New()

	// Customer cannot open admin, merchant, or rider portals
	for _, portal := range []string{"admin", "merchant", "rider"} {
		if _, err := svc.ResolveCopilotCaller(context.Background(), userID, "customer", portal, "/", "", nil, nil); err == nil {
			t.Fatalf("expected 403 error for customer accessing %s portal, got nil", portal)
		}
	}

	// Guest can access customer portal
	caller, err := svc.ResolveCopilotCaller(context.Background(), uuid.Nil, "", "customer", "/", "", nil, nil)
	if err != nil {
		t.Fatalf("expected guest customer portal to succeed, got %v", err)
	}
	if caller.Portal != "customer" {
		t.Fatalf("expected portal=customer, got %s", caller.Portal)
	}

	// Merchant cannot access admin portal
	if _, err := svc.ResolveCopilotCaller(context.Background(), userID, "merchant", "admin", "/admin", "", nil, nil); err == nil {
		t.Fatal("expected merchant accessing admin portal to fail")
	}
}

func TestCopilotPrepareProductDraftAndHITLConfirm(t *testing.T) {
	mock := aicore.NewMockProvider()
	callCount := 0
	mock.ToolHandler = func(ctx context.Context, req aicore.ToolChatRequest) (*aicore.ToolChatResponse, error) {
		callCount++
		if callCount == 1 {
			return &aicore.ToolChatResponse{
				ToolCalls: []aicore.ToolCall{
					{
						Name: "prepare_product_draft",
						Args: map[string]any{
							"name":        "Chicken Korma",
							"description": "Creamy mild royal chicken curry",
							"price":       12.50,
							"spice_level": "mild",
							"allergens":   []string{"dairy", "nuts"},
						},
					},
				},
				Model: "mock-gemini",
			}, nil
		}
		return &aicore.ToolChatResponse{
			Content: "I have prepared your Chicken Korma draft. Click Confirm to publish it.",
			Model:   "mock-gemini",
		}, nil
	}

	svc := NewAIServiceWithProvider(nil, mock, nil, nil)
	ownerID := uuid.New()
	otherUserID := uuid.New()
	merchantID := uuid.New()

	caller := CopilotCallerContext{
		UserID:         ownerID,
		Role:           "merchant",
		Portal:         "merchant",
		MerchantID:     merchantID,
		MerchantName:   "Spice House",
		CurrencyCode:   "GBP",
		CurrencySymbol: "£",
		Timezone:       "Europe/London",
	}

	resp, err := svc.HandleCopilotChat(context.Background(), caller, CopilotChatRequest{
		Message: "Draft Chicken Korma at 12.50 mild with dairy and nuts allergens",
		Portal:  "merchant",
	})
	if err != nil {
		t.Fatalf("HandleCopilotChat failed: %v", err)
	}
	if len(resp.ConfirmationCards) != 1 {
		t.Fatalf("expected 1 confirmation card, got %d", len(resp.ConfirmationCards))
	}
	card := resp.ConfirmationCards[0]
	if card.ActionType != "product_draft" {
		t.Fatalf("expected product_draft, got %s", card.ActionType)
	}
	if !strings.Contains(card.Summary, "£12.50") {
		t.Fatalf("expected GBP formatted price in summary, got %q", card.Summary)
	}

	// Non-owner cannot confirm -> 403 Forbidden
	otherCaller := caller
	otherCaller.UserID = otherUserID
	_, err = svc.ConfirmCopilotAction(context.Background(), otherCaller, card.ActionID)
	var actErr *CopilotActionError
	if !errors.As(err, &actErr) || actErr.Status != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for non-owner confirm, got %v", err)
	}

	// Owner confirms -> succeeds
	confirmRes, err := svc.ConfirmCopilotAction(context.Background(), caller, card.ActionID)
	if err != nil || !confirmRes.Success {
		t.Fatalf("expected owner confirm to succeed, got res=%+v err=%v", confirmRes, err)
	}

	// Replay attempt -> 404 Not Found (strictly single-use)
	_, err = svc.ConfirmCopilotAction(context.Background(), caller, card.ActionID)
	if !errors.As(err, &actErr) || actErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404 NotFound on replay, got %v", err)
	}
}

func TestCopilotPreparePauseStoreAndCancel(t *testing.T) {
	mock := aicore.NewMockProvider()
	callCount := 0
	mock.ToolHandler = func(ctx context.Context, req aicore.ToolChatRequest) (*aicore.ToolChatResponse, error) {
		callCount++
		if callCount == 1 {
			return &aicore.ToolChatResponse{
				ToolCalls: []aicore.ToolCall{
					{
						Name: "prepare_pause_store",
						Args: map[string]any{"mode": "30m"},
					},
				},
			}, nil
		}
		return &aicore.ToolChatResponse{Content: "Ready to pause your store for 30 minutes."}, nil
	}

	svc := NewAIServiceWithProvider(nil, mock, nil, nil)
	ownerID := uuid.New()
	caller := CopilotCallerContext{
		UserID:       ownerID,
		Role:         "merchant",
		Portal:       "merchant",
		MerchantID:   uuid.New(),
		MerchantName: "Bistro 24",
		Timezone:     "Asia/Dhaka",
	}

	resp, err := svc.HandleCopilotChat(context.Background(), caller, CopilotChatRequest{
		Message: "Pause orders for 30 minutes",
		Portal:  "merchant",
	})
	if err != nil {
		t.Fatalf("HandleCopilotChat failed: %v", err)
	}
	if len(resp.ConfirmationCards) != 1 || resp.ConfirmationCards[0].ActionType != "pause_store" {
		t.Fatalf("expected pause_store confirmation card, got %+v", resp.ConfirmationCards)
	}
	actionID := resp.ConfirmationCards[0].ActionID

	// Non-owner cancel fails with 403
	other := caller
	other.UserID = uuid.New()
	if err := svc.CancelCopilotAction(other, actionID); err == nil {
		t.Fatal("expected non-owner cancel to fail")
	}

	// Owner cancels cleanly
	if err := svc.CancelCopilotAction(caller, actionID); err != nil {
		t.Fatalf("expected owner cancel to succeed, got %v", err)
	}

	// Confirming after cancel fails with 404
	if _, err := svc.ConfirmCopilotAction(context.Background(), caller, actionID); err == nil {
		t.Fatal("expected confirm after cancel to fail")
	}
}
