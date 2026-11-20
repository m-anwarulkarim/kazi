package admin

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"math"
	"strings"
	"time"
)

func formatBandwidthKB(kb float64) string {
	if kb <= 0 {
		return "0 KB"
	}
	if kb < 1024 {
		return fmt.Sprintf("%.1f KB", kb)
	}
	return fmt.Sprintf("%.2f MB", kb/1024.0)
}

func (r *adminRepo) GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error) {
	if rangeFilter == "" {
		rangeFilter = "7days"
	}
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&BotActivityLog{}).
			Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}

	var totalVisits, uniqueBots, searchEngines, aiCrawlers, scrapers, blockedVisits, allowedVisits int64
	var totalBandwidthKB float64

	base().Count(&totalVisits)
	base().Distinct("bot_name").Count(&uniqueBots)
	base().Where("bot_type = 'SEARCH_ENGINE'").Count(&searchEngines)
	base().Where("bot_type = 'AI_CRAWLER'").Count(&aiCrawlers)
	base().Where("bot_type = 'SCRAPER'").Count(&scrapers)
	base().Where("action_taken = 'BLOCKED'").Count(&blockedVisits)
	base().Where("action_taken = 'ALLOWED'").Count(&allowedVisits)
	base().Select("COALESCE(SUM(bandwidth_kb), 0)").Scan(&totalBandwidthKB)

	dailyChart := make([]BotDailyPoint, 0, 7)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	maxVisits := int64(0)
	for i := 6; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)
		var cnt int64
		r.db.WithContext(ctx).Model(&BotActivityLog{}).
			Where("created_at >= ? AND created_at < ?", dayStart, dayEnd).
			Count(&cnt)
		if cnt > maxVisits {
			maxVisits = cnt
		}
		dailyChart = append(dailyChart, BotDailyPoint{
			Date:   dayStart.Format("Jan 2"),
			Visits: cnt,
		})
	}
	for i := range dailyChart {
		if maxVisits > 0 && dailyChart[i].Visits > 0 {
			pct := int(math.Round((float64(dailyChart[i].Visits) / float64(maxVisits)) * 100.0))
			if pct < 8 {
				pct = 8
			}
			dailyChart[i].HeightPct = pct
		} else {
			dailyChart[i].HeightPct = 0
		}
	}

	return &BotMetricsResponse{
		TotalVisits:   totalVisits,
		UniqueBots:    uniqueBots,
		SearchEngines: searchEngines,
		AICrawlers:    aiCrawlers,
		Scrapers:      scrapers,
		BlockedVisits: blockedVisits,
		AllowedVisits: allowedVisits,
		BandwidthKB:   math.Round(totalBandwidthKB*100) / 100,
		Bandwidth:     formatBandwidthKB(totalBandwidthKB),
		DailyChart:    dailyChart,
	}, nil
}

func (r *adminRepo) GetBotLogs(ctx context.Context, limit int, botType, rangeFilter, search string) ([]BotActivityLog, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	query := r.db.WithContext(ctx).Model(&BotActivityLog{})
	if rangeFilter != "" {
		rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)
		query = query.Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}
	if botType != "" && botType != "ALL" {
		query = query.Where("bot_type = ?", botType)
	}
	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(bot_name) LIKE ? OR LOWER(ip_address) LIKE ? OR LOWER(path_url) LIKE ? OR LOWER(user_agent) LIKE ?", s, s, s, s)
	}
	var logs []BotActivityLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	if logs == nil {
		return []BotActivityLog{}, nil
	}

	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool, len(blockedIPs))
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}
	for i := range logs {
		if blockedMap[logs[i].IPAddress] {
			logs[i].ActionTaken = "BLOCKED"
		}
	}

	return logs, nil
}

func (r *adminRepo) GetBotPolicies(ctx context.Context) ([]BotCrawlerPolicy, error) {
	var policies []BotCrawlerPolicy
	err := r.db.WithContext(ctx).Order("id ASC").Find(&policies).Error
	return policies, err
}

func (r *adminRepo) UpdateBotPolicy(ctx context.Context, key string, isAllowed bool) error {
	return r.db.WithContext(ctx).Model(&BotCrawlerPolicy{}).
		Where("bot_key = ?", key).
		Updates(map[string]interface{}{
			"is_allowed": isAllowed,
			"updated_at": time.Now(),
		}).Error
}

func (r *adminRepo) ClearBotLogs(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM bot_activity_logs;").Error
}
