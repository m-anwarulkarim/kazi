package admin

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"net"
	"strings"
	"time"
)

func sanitizeClientIP(raw string) *string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if idx := strings.Index(s, ","); idx != -1 {
		s = strings.TrimSpace(s[:idx])
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return nil
	}
	canonical := ip.String()
	return &canonical
}

func insertAuditLog(tx *gorm.DB, actorID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, oldVal, newVal interface{}, clientIP, userAgent string) error {
	if actorID == uuid.Nil {
		return nil
	}
	var oldJSON, newJSON interface{}
	if oldVal != nil {
		if b, err := json.Marshal(oldVal); err == nil {
			oldJSON = string(b)
		}
	}
	if newVal != nil {
		if b, err := json.Marshal(newVal); err == nil {
			newJSON = string(b)
		}
	}
	var resTypePtr *string
	if t := strings.TrimSpace(resourceType); t != "" {
		if len(t) > 30 {
			t = t[:30]
		}
		resTypePtr = &t
	}
	if len(action) > 50 {
		action = action[:50]
	}
	ipPtr := sanitizeClientIP(clientIP)
	var uaPtr *string
	if ua := strings.TrimSpace(userAgent); ua != "" {
		uaPtr = &ua
	}

	return tx.Exec(`
		INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, old_value, new_value, ip_address, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?::inet, ?, ?)
	`, uuid.New(), actorID, action, resTypePtr, resourceID, oldJSON, newJSON, ipPtr, uaPtr, time.Now().UTC()).Error
}

func (r *adminRepo) WriteAuditLog(ctx context.Context, actorID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, oldVal, newVal interface{}, clientIP, userAgent string) error {
	return insertAuditLog(r.db.WithContext(ctx), actorID, action, resourceType, resourceID, oldVal, newVal, clientIP, userAgent)
}
