package ai

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	SettingLiveChatAICustomer = "live_chat.ai_auto_reply_customer"
	SettingLiveChatAIMerchant = "live_chat.ai_auto_reply_merchant"
	SettingLiveChatAIRider    = "live_chat.ai_auto_reply_rider"
	SettingLiveChatAutoPause  = "live_chat.auto_pause_ai_on_admin_reply"
	SettingLiveChatHumanWait  = "live_chat.human_wait_reply"
)

const defaultHumanWaitReply = "Thanks for messaging KAZI Support! A live support agent will reply to you here shortly."

// LiveChatPolicy holds Admin-controlled global & per-role AI auto-reply toggles.
type LiveChatPolicy struct {
	AIAutoReplyCustomer     bool   `json:"ai_auto_reply_customer"`
	AIAutoReplyMerchant     bool   `json:"ai_auto_reply_merchant"`
	AIAutoReplyRider        bool   `json:"ai_auto_reply_rider"`
	AutoPauseAIOnAdminReply bool   `json:"auto_pause_ai_on_admin_reply"`
	HumanWaitReply          string `json:"human_wait_reply"`
}

// NormalizeConversationUUID accepts either a raw UUID or "cop_<uuid>" and returns a valid UUID.
func NormalizeConversationUUID(raw string) uuid.UUID {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "cop_")
	if parsed, err := uuid.Parse(s); err == nil && parsed != uuid.Nil {
		return parsed
	}
	return uuid.New()
}

// ShouldAIReply determines whether Gemini should auto-reply for this portal & thread state.
func ShouldAIReply(portal string, convAIEnabled bool, convHandledBy string, policy LiveChatPolicy) bool {
	if !convAIEnabled || strings.EqualFold(strings.TrimSpace(convHandledBy), "human_admin") {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(portal)) {
	case "customer":
		return policy.AIAutoReplyCustomer
	case "merchant":
		return policy.AIAutoReplyMerchant
	case "rider":
		return policy.AIAutoReplyRider
	default:
		return true
	}
}

// CanAccessThread enforces strict ownership / guest session_key IDOR protection.
func CanAccessThread(convUserID *uuid.UUID, convSessionKey string, callerUserID uuid.UUID, callerRole string, suppliedSessionKey string) bool {
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role == "admin" || role == "super_admin" {
		return true
	}
	if convUserID != nil && *convUserID != uuid.Nil {
		return callerUserID != uuid.Nil && callerUserID == *convUserID
	}
	cleanConv := strings.TrimSpace(convSessionKey)
	cleanSupplied := strings.TrimSpace(suppliedSessionKey)
	return cleanConv != "" && cleanSupplied != "" && cleanConv == cleanSupplied
}

// LoadLiveChatPolicy reads global live_chat.* settings from system_settings with safe defaults.
func LoadLiveChatPolicy(ctx context.Context, db *gorm.DB) LiveChatPolicy {
	p := LiveChatPolicy{
		AIAutoReplyCustomer:     true,
		AIAutoReplyMerchant:     true,
		AIAutoReplyRider:        true,
		AutoPauseAIOnAdminReply: true,
		HumanWaitReply:          defaultHumanWaitReply,
	}
	if db == nil {
		return p
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT key, value FROM system_settings WHERE setting_group = 'live_chat'
	`).Scan(&rows).Error
	parseBool := func(raw string, def bool) bool {
		v := strings.ToLower(strings.Trim(strings.TrimSpace(raw), `"`))
		if v == "false" || v == "0" || v == "off" {
			return false
		}
		if v == "true" || v == "1" || v == "on" {
			return true
		}
		return def
	}
	for _, r := range rows {
		switch r.Key {
		case SettingLiveChatAICustomer:
			p.AIAutoReplyCustomer = parseBool(r.Value, true)
		case SettingLiveChatAIMerchant:
			p.AIAutoReplyMerchant = parseBool(r.Value, true)
		case SettingLiveChatAIRider:
			p.AIAutoReplyRider = parseBool(r.Value, true)
		case SettingLiveChatAutoPause:
			p.AutoPauseAIOnAdminReply = parseBool(r.Value, true)
		case SettingLiveChatHumanWait:
			var unquoted string
			if err := json.Unmarshal([]byte(r.Value), &unquoted); err == nil && strings.TrimSpace(unquoted) != "" {
				p.HumanWaitReply = strings.TrimSpace(unquoted)
			} else if s := strings.Trim(strings.TrimSpace(r.Value), `"`); s != "" {
				p.HumanWaitReply = s
			}
		}
	}
	return p
}

// SaveLiveChatPolicy upserts global live_chat.* settings into system_settings.
func SaveLiveChatPolicy(ctx context.Context, db *gorm.DB, p LiveChatPolicy) error {
	if db == nil {
		return nil
	}
	wait := strings.TrimSpace(p.HumanWaitReply)
	if wait == "" {
		wait = defaultHumanWaitReply
	}
	waitJSON, _ := json.Marshal(wait)
	bStr := func(v bool) string {
		if v {
			return "true"
		}
		return "false"
	}
	pairs := [][2]string{
		{SettingLiveChatAICustomer, bStr(p.AIAutoReplyCustomer)},
		{SettingLiveChatAIMerchant, bStr(p.AIAutoReplyMerchant)},
		{SettingLiveChatAIRider, bStr(p.AIAutoReplyRider)},
		{SettingLiveChatAutoPause, bStr(p.AutoPauseAIOnAdminReply)},
		{SettingLiveChatHumanWait, string(waitJSON)},
	}
	for _, kv := range pairs {
		if err := db.WithContext(ctx).Exec(`
			INSERT INTO system_settings (key, value, setting_group, updated_at)
			VALUES (?, ?, 'live_chat', NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
		`, kv[0], kv[1]).Error; err != nil {
			return err
		}
	}
	return nil
}
