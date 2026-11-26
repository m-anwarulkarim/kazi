package admin

import (
	"context"
	"strings"
	"time"
)

// Activity Logs, Visitor Analytics & Bot Intelligence (100% Real DB Telemetry)

func (r *adminRepo) CreateActivity(ctx context.Context, act *ActivityLog) error {
	return r.db.WithContext(ctx).Create(act).Error
}

func (r *adminRepo) RecordVisitorEvent(ctx context.Context, log *VisitorLog) error {
	if log.EventType == "" {
		log.EventType = "PAGEVIEW"
	}
	if log.TrafficSource == "" {
		log.TrafficSource = "Direct"
	}
	if log.DeviceType == "" {
		log.DeviceType = "Desktop"
	}
	if log.Location == "" {
		log.Location = "Unknown"
	}
	if log.Country == "" {
		log.Country = "Unknown"
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *adminRepo) GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	query := r.db.WithContext(ctx).Model(&VisitorLog{}).Where("is_bot = false")
	if rangeFilter != "" {
		rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)
		query = query.Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}
	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(ip_address) LIKE ? OR LOWER(path_name) LIKE ? OR LOWER(path_url) LIKE ? OR LOWER(location) LIKE ? OR LOWER(traffic_source) LIKE ?", s, s, s, s, s)
	}
	var logs []VisitorLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	if logs == nil {
		return []VisitorLog{}, nil
	}

	// Sync live blocked status against blocked_ips table
	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool, len(blockedIPs))
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}
	for i := range logs {
		logs[i].IsBlocked = blockedMap[logs[i].IPAddress]
	}

	return logs, nil
}
