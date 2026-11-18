package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

const emailSettingsDBKey = "email:smtp:config"

type EmailSettingsInput struct {
	Enabled               bool   `json:"enabled"`
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	Username              string `json:"username"`
	Password              string `json:"password,omitempty"`
	FromEmail             string `json:"from_email"`
	FromName              string `json:"from_name"`
	Encryption            string `json:"encryption"` // starttls, ssl, none
	SendWelcome           bool   `json:"send_welcome"`
	SendOrderConfirmation bool   `json:"send_order_confirmation"`
	SendStatusUpdates     bool   `json:"send_status_updates"`
}

type EmailSettingsResponse struct {
	Enabled               bool   `json:"enabled"`
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	Username              string `json:"username"`
	HasPassword           bool   `json:"has_password"`
	FromEmail             string `json:"from_email"`
	FromName              string `json:"from_name"`
	Encryption            string `json:"encryption"`
	SendWelcome           bool   `json:"send_welcome"`
	SendOrderConfirmation bool   `json:"send_order_confirmation"`
	SendStatusUpdates     bool   `json:"send_status_updates"`
	IsConfigured          bool   `json:"is_configured"`
}

type TestEmailRequest struct {
	To string `json:"to" validate:"required,email"`
}

// LoadEmailSettingsIntoMailer reads persisted SMTP settings from system_settings
// and applies them to the live mailer if present.
func (s *adminService) LoadEmailSettingsIntoMailer(ctx context.Context, mailer email.Mailer) {
	if mailer == nil {
		return
	}
	raw, err := s.repo.GetSetting(ctx, emailSettingsDBKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return
	}
	var saved email.SMTPConfig
	if err := json.Unmarshal([]byte(raw), &saved); err == nil {
		mailer.UpdateConfig(saved)
	}
}

func (s *adminService) GetEmailSettings(ctx context.Context, mailer email.Mailer) (*EmailSettingsResponse, error) {
	var cfg email.SMTPConfig
	if mailer != nil {
		cfg = mailer.GetConfig()
	}

	// Prefer DB record if present
	if raw, err := s.repo.GetSetting(ctx, emailSettingsDBKey); err == nil && strings.TrimSpace(raw) != "" {
		var saved email.SMTPConfig
		if json.Unmarshal([]byte(raw), &saved) == nil {
			cfg = saved
		}
	}

	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.FromName == "" {
		cfg.FromName = "KAZI SuperApp"
	}
	if cfg.Encryption == "" {
		cfg.Encryption = "starttls"
	}

	return &EmailSettingsResponse{
		Enabled:               cfg.Enabled,
		Host:                  cfg.Host,
		Port:                  cfg.Port,
		Username:              cfg.Username,
		HasPassword:           strings.TrimSpace(cfg.Password) != "",
		FromEmail:             cfg.FromEmail,
		FromName:              cfg.FromName,
		Encryption:            cfg.Encryption,
		SendWelcome:           cfg.SendWelcome,
		SendOrderConfirmation: cfg.SendOrderConfirmation,
		SendStatusUpdates:     cfg.SendStatusUpdates,
		IsConfigured:          cfg.Enabled && strings.TrimSpace(cfg.Host) != "" && cfg.Port > 0,
	}, nil
}

func (s *adminService) SaveEmailSettings(ctx context.Context, req *EmailSettingsInput, mailer email.Mailer) error {
	// Load existing password if not replaced
	existingPassword := ""
	if raw, err := s.repo.GetSetting(ctx, emailSettingsDBKey); err == nil && strings.TrimSpace(raw) != "" {
		var saved email.SMTPConfig
		if json.Unmarshal([]byte(raw), &saved) == nil {
			existingPassword = saved.Password
		}
	}
	if existingPassword == "" && mailer != nil {
		existingPassword = mailer.GetConfig().Password
	}

	pwd := strings.TrimSpace(req.Password)
	if pwd == "" {
		pwd = existingPassword
	}

	port := req.Port
	if port <= 0 {
		port = 587
	}
	enc := strings.ToLower(strings.TrimSpace(req.Encryption))
	if enc != "starttls" && enc != "ssl" && enc != "none" {
		if port == 465 {
			enc = "ssl"
		} else {
			enc = "starttls"
		}
	}
	fromName := strings.TrimSpace(req.FromName)
	if fromName == "" {
		fromName = "KAZI SuperApp"
	}

	newCfg := email.SMTPConfig{
		Enabled:               req.Enabled,
		Host:                  strings.TrimSpace(req.Host),
		Port:                  port,
		Username:              strings.TrimSpace(req.Username),
		Password:              pwd,
		FromEmail:             strings.TrimSpace(req.FromEmail),
		FromName:              fromName,
		Encryption:            enc,
		SendWelcome:           req.SendWelcome,
		SendOrderConfirmation: req.SendOrderConfirmation,
		SendStatusUpdates:     req.SendStatusUpdates,
	}

	encoded, err := json.Marshal(newCfg)
	if err != nil {
		return err
	}
	if err := s.repo.SaveSetting(ctx, emailSettingsDBKey, string(encoded), "SMTP Email Server Configuration"); err != nil {
		return err
	}
	if mailer != nil {
		mailer.UpdateConfig(newCfg)
	}
	return nil
}

func (h *AdminHandler) GetEmailSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetEmailSettings(r.Context(), h.mailer)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load email settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Email settings retrieved", settings)
}

func (h *AdminHandler) SaveEmailSettings(w http.ResponseWriter, r *http.Request) {
	var req EmailSettingsInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.SaveEmailSettings(r.Context(), &req, h.mailer); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save email settings", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "SMTP email configuration saved successfully", nil)
}

func (h *AdminHandler) SendTestEmail(w http.ResponseWriter, r *http.Request) {
	if h.mailer == nil {
		response.Error(w, http.StatusServiceUnavailable, "Mailer service is not initialized")
		return
	}
	var req TestEmailRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	if err := h.mailer.SendTestEmail(ctx, req.To); err != nil {
		response.Error(w, http.StatusBadGateway, "SMTP টেস্ট ইমেইল পাঠানো যায়নি: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "টেস্ট ইমেইল সফলভাবে পাঠানো হয়েছে!", map[string]string{
		"to": req.To,
	})
}
