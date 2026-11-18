package push

import (
	"context"
	"os"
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
