package push

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestFCMSenderInit(t *testing.T) {
	data, err := os.ReadFile("../../serviceAccountKey.json")
	if err != nil {
		t.Skip("credential file not found")
	}
	sender, err := NewFCMSender(context.Background(), "kazi-superapp", data)
	if err != nil {
		t.Fatalf("NewFCMSender failed: %v", err)
	}
	if sender == nil {
		t.Fatal("sender is nil")
	}
	t.Log("FCM v1 sender successfully initialized with downloaded service account JSON!")
}

func TestBuildFCMV1RequestHighPriorityLoud(t *testing.T) {
	token := "sample_device_fcm_token_123456"
	title := "নতুন ডেলিভারি জব! | New Delivery Job!"
	body := "অর্ডার #ORD-101 পিকআপের জন্য প্রস্তুত"
	data := map[string]string{
		"type":     "delivery_available",
		"order_id": "e0000000-0000-0000-0000-000000000001",
		"link_url": "/rider",
	}

	req := BuildFCMV1Request(token, title, body, data)
	if req == nil || req.Message == nil {
		t.Fatal("expected non-nil request and message")
	}

	// 1. Android High Priority & Loud Sound Checks
	if req.Message.Android == nil {
		t.Fatal("expected Android config to be populated")
	}
	if req.Message.Android.Priority != "HIGH" {
		t.Errorf("expected Android priority 'HIGH', got %q", req.Message.Android.Priority)
	}
	notif := req.Message.Android.Notification
	if notif == nil {
		t.Fatal("expected Android notification config to be populated")
	}
	if notif.ChannelID != "kazi_urgent" {
		t.Errorf("expected ChannelID 'kazi_urgent', got %q", notif.ChannelID)
	}
	if notif.Sound != "default" {
		t.Errorf("expected Sound 'default', got %q", notif.Sound)
	}
	if notif.Priority != "PRIORITY_MAX" {
		t.Errorf("expected Priority 'PRIORITY_MAX', got %q", notif.Priority)
	}
	if !notif.DefaultSound {
		t.Error("expected DefaultSound to be true")
	}
	if !notif.DefaultVibrateTimings {
		t.Error("expected DefaultVibrateTimings to be true")
	}
	if notif.Tag != "kazi-delivery_available" {
		t.Errorf("expected Tag 'kazi-delivery_available', got %q", notif.Tag)
	}

	// 2. Webpush Loud & Persistent Interaction Checks
	if req.Message.Webpush == nil {
		t.Fatal("expected Webpush config to be populated")
	}
	if req.Message.Webpush.Headers["Urgency"] != "high" {
		t.Errorf("expected Webpush Urgency 'high', got %q", req.Message.Webpush.Headers["Urgency"])
	}
	wnotif := req.Message.Webpush.Notification
	if wnotif == nil {
		t.Fatal("expected Webpush notification config to be populated")
	}
	if !wnotif.RequireInteraction {
		t.Error("expected RequireInteraction to be true")
	}
	if len(wnotif.Vibrate) == 0 {
		t.Error("expected non-empty Vibrate timing array")
	}
	if !wnotif.Renotify {
		t.Error("expected Renotify to be true")
	}
	if wnotif.Silent {
		t.Error("expected Silent to be false")
	}
	if req.Message.Webpush.FCMOptions == nil || req.Message.Webpush.FCMOptions.Link != "/rider" {
		t.Errorf("expected link '/rider', got %+v", req.Message.Webpush.FCMOptions)
	}

	// 3. JSON Serialization validation
	marshalled, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal FCM request: %v", err)
	}
	if len(marshalled) == 0 {
		t.Fatal("empty marshalled output")
	}
}

func TestFCMLiveAuthReachability(t *testing.T) {
	if os.Getenv("KAZI_LIVE_FCM_TEST") != "1" {
		t.Skip("set KAZI_LIVE_FCM_TEST=1 to probe Google FCM HTTP v1 auth live")
	}
	data, err := os.ReadFile("../../serviceAccountKey.json")
	if err != nil {
		t.Skip("credential file not found")
	}
	sender, err := NewFCMSender(context.Background(), "kazi-superapp", data)
	if err != nil {
		t.Fatalf("NewFCMSender failed: %v", err)
	}
	err = sender.Send(context.Background(), "invalid_probe_token_12345", "Probe", "Auth Check", map[string]string{"type": "test"})
	if err == nil {
		return
	}
	msg := err.Error()
	// 400 INVALID_ARGUMENT proves OAuth2 token minting + FCM API authorization succeeded (only token is synthetic).
	if strings.Contains(msg, "401") || strings.Contains(msg, "403") || strings.Contains(msg, "PERMISSION_DENIED") || strings.Contains(msg, "UNAUTHENTICATED") {
		t.Fatalf("FCM v1 authentication/permission failed: %v", err)
	}
	if !strings.Contains(msg, "INVALID_ARGUMENT") && !strings.Contains(msg, "fcm returned 400") {
		t.Fatalf("unexpected FCM v1 response: %v", err)
	}
	t.Logf("FCM v1 live OAuth2 + endpoint verified (%s)", msg)
}

