package admin

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"strings"
	"time"
)

func (r *adminRepo) GetBlockedIPs(ctx context.Context) ([]BlockedIP, error) {
	var list []BlockedIP
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *adminRepo) GetBlockedIPList(ctx context.Context) ([]BlockedIPItem, error) {
	type Result struct {
		ID            uuid.UUID
		IPAddress     string
		PhoneNumber   string
		BlockType     string
		Reason        string
		BlockedByID   *uuid.UUID
		BlockedByName *string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
	var rows []Result
	err := r.db.WithContext(ctx).Table("blocked_ips").
		Select("blocked_ips.id, blocked_ips.ip_address, COALESCE(blocked_ips.phone_number, '') as phone_number, COALESCE(blocked_ips.block_type, 'Permanent') as block_type, blocked_ips.reason, blocked_ips.blocked_by_id, users.full_name as blocked_by_name, blocked_ips.created_at, blocked_ips.updated_at").
		Joins("LEFT JOIN users ON users.id = blocked_ips.blocked_by_id").
		Order("blocked_ips.created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]BlockedIPItem, len(rows))
	for i, row := range rows {
		name := "Automated WAF"
		if row.BlockedByName != nil && *row.BlockedByName != "" {
			name = *row.BlockedByName
		} else if row.BlockedByID != nil {
			name = "Admin Staff"
		}
		items[i] = BlockedIPItem{
			ID:            row.ID,
			IPAddress:     row.IPAddress,
			PhoneNumber:   row.PhoneNumber,
			BlockType:     row.BlockType,
			Reason:        row.Reason,
			BlockedByID:   row.BlockedByID,
			BlockedByName: name,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		}
	}
	return items, nil
}

func (r *adminRepo) GetSecurityStats(ctx context.Context, redisActive bool) (*SecurityStatsResponse, error) {
	var totalBlocked int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Count(&totalBlocked).Error

	var permanentBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type = ? OR block_type IS NULL OR block_type = ''", "Permanent").Count(&permanentBlocks).Error

	var autoFraudBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type ILIKE ?", "%Auto%").Count(&autoFraudBlocks).Error

	var manualAdminBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type ILIKE ?", "%Manual%").Count(&manualAdminBlocks).Error

	startOfDay := time.Now().Truncate(24 * time.Hour)
	var botBlocked int64
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Where("action_taken = ? AND created_at >= ?", "BLOCKED", startOfDay).Count(&botBlocked).Error
	var visitorBlocked int64
	_ = r.db.WithContext(ctx).Table("visitor_logs").Where("is_blocked = ? AND created_at >= ?", true, startOfDay).Count(&visitorBlocked).Error
	threatsToday := botBlocked + visitorBlocked

	var vHits, bHits int64
	_ = r.db.WithContext(ctx).Table("visitor_logs").Count(&vHits).Error
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Count(&bHits).Error
	totalHits := vHits + bHits

	var latest BlockedIP
	var latestIP string
	var latestAt *time.Time
	if err := r.db.WithContext(ctx).Order("created_at DESC").First(&latest).Error; err == nil {
		latestIP = latest.IPAddress
		latestAt = &latest.CreatedAt
	}

	redisStatus := "CONNECTED"
	if !redisActive {
		redisStatus = "OFFLINE"
	}

	return &SecurityStatsResponse{
		TotalBlockedIPs:     totalBlocked,
		PermanentBlocks:     permanentBlocks,
		AutoFraudBlocks:     autoFraudBlocks,
		ManualAdminBlocks:   manualAdminBlocks,
		ThreatsBlockedToday: threatsToday,
		RedisWAFStatus:      redisStatus,
		LatestBlockedIP:     latestIP,
		LatestBlockedAt:     latestAt,
		TotalInspectedHits:  totalHits,
	}, nil
}

func (r *adminRepo) CheckIPStatus(ctx context.Context, ip string, inRedis bool) (*IPCheckResponse, error) {
	var item BlockedIP
	isBlocked := false
	var blockedItem *BlockedIPItem

	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).First(&item).Error; err == nil {
		isBlocked = true
		blockedItem = &BlockedIPItem{
			ID:          item.ID,
			IPAddress:   item.IPAddress,
			Reason:      item.Reason,
			BlockedByID: item.BlockedByID,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}
	} else if inRedis {
		isBlocked = true
	}

	var visitorCount int64
	var loc string
	var v VisitorLog
	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).Order("created_at DESC").First(&v).Error; err == nil {
		loc = v.Location
		if v.Country != "" && v.Country != "Bangladesh" {
			loc = loc + ", " + v.Country
		}
	}
	_ = r.db.WithContext(ctx).Table("visitor_logs").Where("ip_address = ?", ip).Count(&visitorCount).Error

	var botCount int64
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Where("ip_address = ?", ip).Count(&botCount).Error

	riskScore := 5
	if isBlocked {
		riskScore = 95
	} else if botCount > 0 {
		riskScore = 70
	} else if visitorCount > 5 {
		riskScore = 40
	}

	riskLevel := "LOW"
	if riskScore >= 80 {
		riskLevel = "CRITICAL"
	} else if riskScore >= 60 {
		riskLevel = "HIGH"
	} else if riskScore >= 30 {
		riskLevel = "MEDIUM"
	}

	if loc == "" {
		loc = "অজানা লোকেশন"
	}

	return &IPCheckResponse{
		IPAddress:        ip,
		IsBlocked:        isBlocked,
		InRedisCache:     inRedis,
		BlockedRecord:    blockedItem,
		VisitorHitsCount: visitorCount,
		BotHitsCount:     botCount,
		Location:         loc,
		RiskScore:        riskScore,
		RiskLevel:        riskLevel,
	}, nil
}

func (r *adminRepo) GetSuspiciousIPCandidates(ctx context.Context, limit int) ([]SuspiciousIPCandidate, error) {
	if limit <= 0 {
		limit = 6
	}

	type RawCandidate struct {
		IPAddress  string
		Location   string
		UserAgent  string
		HitsCount  int64
		LastSeenAt time.Time
		IsBot      bool
	}
	var raw []RawCandidate

	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			ip_address,
			location,
			browser as user_agent,
			COUNT(*) as hits_count,
			MAX(created_at) as last_seen_at,
			bool_or(is_bot) as is_bot
		FROM visitor_logs
		WHERE ip_address IS NOT NULL AND ip_address != '' AND ip_address NOT IN ('127.0.0.1', '::1', 'localhost')
		GROUP BY ip_address, location, browser
		ORDER BY last_seen_at DESC
		LIMIT ?
	`, limit*2).Scan(&raw).Error

	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool)
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}

	var results []SuspiciousIPCandidate
	seen := make(map[string]bool)

	for _, item := range raw {
		if seen[item.IPAddress] {
			continue
		}
		seen[item.IPAddress] = true

		hint := "স্বাভাবিক ট্রাফিক"
		if item.IsBot {
			hint = "স্বয়ংক্রিয় বট স্ক্র্যাপার"
		} else if item.HitsCount > 3 {
			hint = "ঘন ঘন রিকোয়েস্ট প্যাটার্ন"
		}

		results = append(results, SuspiciousIPCandidate{
			IPAddress:  item.IPAddress,
			Location:   item.Location,
			UserAgent:  item.UserAgent,
			HitsCount:  item.HitsCount,
			IsBlocked:  blockedMap[item.IPAddress],
			ReasonHint: hint,
			LastSeenAt: item.LastSeenAt,
		})
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (r *adminRepo) AddBlockedIP(ctx context.Context, ip *BlockedIP) error {
	var existing BlockedIP
	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip.IPAddress).First(&existing).Error; err == nil {
		existing.Reason = ip.Reason
		if ip.PhoneNumber != "" {
			existing.PhoneNumber = ip.PhoneNumber
		}
		if ip.BlockType != "" {
			existing.BlockType = ip.BlockType
		}
		_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ip.IPAddress).Update("is_blocked", true).Error
		_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ip.IPAddress).Update("action_taken", "BLOCKED").Error
		return r.db.WithContext(ctx).Save(&existing).Error
	}
	if ip.BlockType == "" {
		ip.BlockType = "Permanent"
	}
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ip.IPAddress).Update("is_blocked", true).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ip.IPAddress).Update("action_taken", "BLOCKED").Error
	return r.db.WithContext(ctx).Create(ip).Error
}

func (r *adminRepo) RemoveBlockedIP(ctx context.Context, id uuid.UUID) (string, error) {
	var item BlockedIP
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		return "", err
	}
	ipStr := item.IPAddress
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ipStr).Update("is_blocked", false).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ipStr).Update("action_taken", "ALLOWED").Error
	err := r.db.WithContext(ctx).Delete(&item).Error
	return ipStr, err
}

func (r *adminRepo) RemoveBlockedIPByAddress(ctx context.Context, ip string) error {
	cleanIP := strings.TrimSpace(ip)
	if cleanIP == "" {
		return fmt.Errorf("ip address is required")
	}
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", cleanIP).Update("is_blocked", false).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", cleanIP).Update("action_taken", "ALLOWED").Error
	return r.db.WithContext(ctx).Where("ip_address = ?", cleanIP).Delete(&BlockedIP{}).Error
}
