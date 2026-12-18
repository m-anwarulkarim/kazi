package ai

import (
	"testing"

	"github.com/google/uuid"
)

func TestShouldAIReply(t *testing.T) {
	allOn := LiveChatPolicy{
		AIAutoReplyCustomer:     true,
		AIAutoReplyMerchant:     true,
		AIAutoReplyRider:        true,
		AutoPauseAIOnAdminReply: true,
	}

	if !ShouldAIReply("customer", true, "ai", allOn) {
		t.Fatal("expected AI reply enabled when global and thread are ON")
	}
	if ShouldAIReply("customer", false, "ai", allOn) {
		t.Fatal("per-thread ai_enabled=false must override global true")
	}
	if ShouldAIReply("merchant", true, "human_admin", allOn) {
		t.Fatal("handled_by=human_admin must pause AI auto-reply")
	}

	custOff := allOn
	custOff.AIAutoReplyCustomer = false
	if ShouldAIReply("customer", true, "ai", custOff) {
		t.Fatal("global ai_auto_reply_customer=false must skip AI for customer portal")
	}
	if !ShouldAIReply("merchant", true, "ai", custOff) {
		t.Fatal("merchant portal should stay enabled when only customer toggle is OFF")
	}

	riderOff := allOn
	riderOff.AIAutoReplyRider = false
	if ShouldAIReply("rider", true, "ai", riderOff) {
		t.Fatal("global ai_auto_reply_rider=false must skip AI for rider portal")
	}
}

func TestCanAccessThread_IDORProtection(t *testing.T) {
	ownerID := uuid.New()
	otherUserID := uuid.New()

	// Authenticated user thread
	if !CanAccessThread(&ownerID, "", ownerID, "customer", "") {
		t.Fatal("owner should access own thread")
	}
	if CanAccessThread(&ownerID, "", otherUserID, "customer", "") {
		t.Fatal("different customer must be denied (IDOR)")
	}
	if CanAccessThread(&ownerID, "", uuid.Nil, "", "some-guest-key") {
		t.Fatal("guest must not access authenticated user thread")
	}
	if !CanAccessThread(&ownerID, "", otherUserID, "admin", "") {
		t.Fatal("admin must be allowed to inspect thread")
	}

	// Guest thread with session_key
	if !CanAccessThread(nil, "guest_abc123", uuid.Nil, "", "guest_abc123") {
		t.Fatal("guest with matching session_key should access own thread")
	}
	if CanAccessThread(nil, "guest_abc123", uuid.Nil, "", "guest_wrong") {
		t.Fatal("guest with wrong session_key must be denied (403 IDOR)")
	}
	if CanAccessThread(nil, "guest_abc123", uuid.Nil, "", "") {
		t.Fatal("guest with empty session_key must be denied")
	}
}

func TestNormalizeConversationUUID(t *testing.T) {
	id := uuid.New()
	if got := NormalizeConversationUUID("cop_" + id.String()); got != id {
		t.Fatalf("expected %s, got %s", id, got)
	}
	if got := NormalizeConversationUUID(id.String()); got != id {
		t.Fatalf("expected %s, got %s", id, got)
	}
	if got := NormalizeConversationUUID("not-a-uuid"); got == uuid.Nil {
		t.Fatal("expected generated valid UUID for invalid input")
	}
}
