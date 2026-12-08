package email

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// SMTPConfig holds runtime-configurable SMTP settings.
type SMTPConfig struct {
	Enabled               bool   `json:"enabled"`
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	Username              string `json:"username"`
	Password              string `json:"password,omitempty"`
	FromEmail             string `json:"from_email"`
	FromName              string `json:"from_name"`
	Encryption            string `json:"encryption"` // "starttls", "ssl", "none"
	SendWelcome           bool   `json:"send_welcome"`
	SendOrderConfirmation bool   `json:"send_order_confirmation"`
	SendStatusUpdates     bool   `json:"send_status_updates"`
}

// OrderEmailData carries receipt details for order confirmation emails.
type OrderEmailData struct {
	CustomerName    string
	OrderNumber     string
	MerchantName    string
	DeliveryAddress string
	PaymentMethod   string
	SubtotalTaka    float64
	DeliveryFeeTaka float64
	DiscountTaka    float64
	TotalTaka       float64
	Items           []OrderEmailItem
	CreatedAt       time.Time
}

type OrderEmailItem struct {
	Name     string
	Quantity int
	Price    float64
}

// Mailer defines email delivery operations across the platform.
type Mailer interface {
	SendHTML(ctx context.Context, to, subject, htmlBody string) error
	SendTestEmail(ctx context.Context, to string) error
	SendWelcomeEmail(ctx context.Context, to, fullName string) error
	SendOrderConfirmation(ctx context.Context, to string, data OrderEmailData) error
	SendOTPEmail(ctx context.Context, to, code string) error
	GetConfig() SMTPConfig
	UpdateConfig(cfg SMTPConfig)
	IsConfigured() bool
}

type SMTPMailer struct {
	mu     sync.RWMutex
	cfg    SMTPConfig
	logger *zap.Logger
}

func NewSMTPMailer(cfg SMTPConfig, logger *zap.Logger) *SMTPMailer {
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.FromName == "" {
		cfg.FromName = "KAZI SuperApp"
	}
	if cfg.Encryption == "" {
		if cfg.Port == 465 {
			cfg.Encryption = "ssl"
		} else {
			cfg.Encryption = "starttls"
		}
	}
	return &SMTPMailer{
		cfg:    cfg,
		logger: logger,
	}
}

func (m *SMTPMailer) GetConfig() SMTPConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

func (m *SMTPMailer) UpdateConfig(cfg SMTPConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.FromName == "" {
		cfg.FromName = "KAZI SuperApp"
	}
	if cfg.Encryption == "" {
		if cfg.Port == 465 {
			cfg.Encryption = "ssl"
		} else {
			cfg.Encryption = "starttls"
		}
	}
	// Preserve existing password if caller omitted it
	if cfg.Password == "" && m.cfg.Password != "" {
		cfg.Password = m.cfg.Password
	}
	m.cfg = cfg
}

func (m *SMTPMailer) IsConfigured() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg.Enabled && strings.TrimSpace(m.cfg.Host) != "" && m.cfg.Port > 0
}

func sanitizeHeader(v string) string {
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return strings.TrimSpace(v)
}

func encodeHeaderUTF8(s string) string {
	return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(s)) + "?="
}

func (m *SMTPMailer) SendHTML(ctx context.Context, to, subject, htmlBody string) error {
	m.mu.RLock()
	cfg := m.cfg
	m.mu.RUnlock()

	to = sanitizeHeader(to)
	subject = sanitizeHeader(subject)

	if to == "" || !strings.Contains(to, "@") {
		return errors.New("invalid recipient email address")
	}
	if !cfg.Enabled || strings.TrimSpace(cfg.Host) == "" {
		if m.logger != nil {
			m.logger.Info("SMTP disabled or unconfigured — email logged locally",
				zap.String("to", to),
				zap.String("subject", subject),
			)
		}
		return errors.New("SMTP is not enabled or host is empty")
	}

	fromEmail := sanitizeHeader(cfg.FromEmail)
	if fromEmail == "" {
		fromEmail = sanitizeHeader(cfg.Username)
	}
	if fromEmail == "" {
		fromEmail = "noreply@kazisuperapp.com"
	}
	fromName := sanitizeHeader(cfg.FromName)
	if fromName == "" {
		fromName = "KAZI SuperApp"
	}

	msg := buildMIMEMessage(fromName, fromEmail, to, subject, htmlBody)
	addr := fmt.Sprintf("%s:%d", strings.TrimSpace(cfg.Host), cfg.Port)

	dialer := &net.Dialer{Timeout: 15 * time.Second}
	tlsConfig := &tls.Config{
		ServerName: strings.TrimSpace(cfg.Host),
		MinVersion: tls.VersionTLS12,
	}

	var client *smtp.Client
	enc := strings.ToLower(strings.TrimSpace(cfg.Encryption))

	if enc == "ssl" || (enc == "" && cfg.Port == 465) {
		rawConn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("SMTP SSL connect failed (%s): %w", addr, err)
		}
		tlsConn := tls.Client(rawConn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = rawConn.Close()
			return fmt.Errorf("SMTP SSL handshake failed: %w", err)
		}
		c, err := smtp.NewClient(tlsConn, strings.TrimSpace(cfg.Host))
		if err != nil {
			_ = tlsConn.Close()
			return fmt.Errorf("SMTP client init failed: %w", err)
		}
		client = c
	} else {
		rawConn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("SMTP connect failed (%s): %w", addr, err)
		}
		c, err := smtp.NewClient(rawConn, strings.TrimSpace(cfg.Host))
		if err != nil {
			_ = rawConn.Close()
			return fmt.Errorf("SMTP client init failed: %w", err)
		}
		client = c

		if enc != "none" {
			if ok, _ := client.Extension("STARTTLS"); ok {
				if err := client.StartTLS(tlsConfig); err != nil {
					_ = client.Close()
					return fmt.Errorf("SMTP STARTTLS failed: %w", err)
				}
			}
		}
	}
	defer func() {
		_ = client.Quit()
	}()

	if strings.TrimSpace(cfg.Username) != "" && cfg.Password != "" {
		auth := smtp.PlainAuth("", strings.TrimSpace(cfg.Username), cfg.Password, strings.TrimSpace(cfg.Host))
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	if err := client.Mail(fromEmail); err != nil {
		return fmt.Errorf("SMTP MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("SMTP RCPT TO failed: %w", err)
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA failed: %w", err)
	}
	if _, err := wc.Write([]byte(msg)); err != nil {
		_ = wc.Close()
		return fmt.Errorf("SMTP write failed: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("SMTP close data failed: %w", err)
	}

	if m.logger != nil {
		m.logger.Info("SMTP email sent successfully",
			zap.String("to", to),
			zap.String("subject", subject),
			zap.String("host", cfg.Host),
		)
	}
	return nil
}

func buildMIMEMessage(fromName, fromEmail, to, subject, htmlBody string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("From: %s <%s>\r\n", encodeHeaderUTF8(fromName), fromEmail))
	b.WriteString(fmt.Sprintf("To: %s\r\n", to))
	b.WriteString(fmt.Sprintf("Subject: %s\r\n", encodeHeaderUTF8(subject)))
	b.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n")
	b.WriteString("\r\n")

	encoded := base64.StdEncoding.EncodeToString([]byte(htmlBody))
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		b.WriteString(encoded[i:end])
		b.WriteString("\r\n")
	}
	return b.String()
}

func (m *SMTPMailer) SendTestEmail(ctx context.Context, to string) error {
	cfg := m.GetConfig()
	html := RenderTestEmail(cfg.Host, cfg.Port, cfg.Encryption)
	return m.SendHTML(ctx, to, "KAZI SuperApp — SMTP Test Email Successful!", html)
}

func (m *SMTPMailer) SendWelcomeEmail(ctx context.Context, to, fullName string) error {
	cfg := m.GetConfig()
	if !cfg.Enabled || !cfg.SendWelcome {
		return nil
	}
	html := RenderWelcomeEmail(fullName)
	return m.SendHTML(ctx, to, "Welcome to KAZI SuperApp!", html)
}

func (m *SMTPMailer) SendOrderConfirmation(ctx context.Context, to string, data OrderEmailData) error {
	cfg := m.GetConfig()
	if !cfg.Enabled || !cfg.SendOrderConfirmation {
		return nil
	}
	html := RenderOrderConfirmationEmail(data)
	subject := fmt.Sprintf("Order Confirmation #%s — KAZI SuperApp", data.OrderNumber)
	return m.SendHTML(ctx, to, subject, html)
}

func (m *SMTPMailer) SendOTPEmail(ctx context.Context, to, code string) error {
	cfg := m.GetConfig()
	if !cfg.Enabled {
		return nil
	}
	html := RenderOTPEmail(code)
	return m.SendHTML(ctx, to, fmt.Sprintf("Your Verification Code: %s — KAZI SuperApp", code), html)
}
