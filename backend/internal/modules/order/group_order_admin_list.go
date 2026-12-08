package order

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	groupListDefaultLimit = 20
	groupListMaxLimit     = 100
	groupSearchMax        = 80
	groupListMemberShown  = 5
)

var (
	groupStatuses  = map[string]bool{"open": true, "locked": true, "submitted": true, "completed": true, "cancelled": true}
	groupSplits    = map[string]bool{"single": true, "equal": true, "per_item": true}
	groupOrderKind = map[string]bool{"delivery": true, "pickup": true}
)

// GroupListFilter is what the admin list can be narrowed by.
type GroupListFilter struct {
	Status    string
	Split     string
	OrderType string
	Search    string
	From      *time.Time // inclusive
	To        *time.Time // exclusive
	Overdue   bool       // still open or locked although the deadline has passed
	AtRisk    bool       // deadline within 15 minutes, or at/near capacity, and not yet submitted
	Trash     bool       // show only soft-deleted rows (ignores Status)
	Page      int
	Limit     int
}

// AdminGroupRow is one line of the admin list. It deliberately carries only what the screen shows:
// no guest phone numbers, device fingerprints or full user records.
type AdminGroupRow struct {
	ID            uuid.UUID          `json:"id"`
	ShareCode     string             `json:"share_code"`
	Status        string             `json:"status"`
	OrderType     string             `json:"order_type"`
	BillSplitMode string             `json:"bill_split_mode"`
	TotalAmount   int64              `json:"total_amount"` // minor units
	Currency      string             `json:"currency"`
	MaxMembers    int                `json:"max_members"`
	Deadline      *time.Time         `json:"deadline,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
	OrderID       *uuid.UUID         `json:"order_id,omitempty"`
	MerchantName  string             `json:"merchant_name"`
	MerchantLogo  string             `json:"merchant_logo"`
	HostName      string             `json:"host_name"`
	HostPhone     string             `json:"host_phone"`
	MemberCount   int                `json:"member_count" gorm:"-"`
	Members       []AdminGroupMember `json:"members" gorm:"-"`
	DeletedAt     *time.Time         `json:"deleted_at,omitempty"`
	DeletedBy     string             `json:"deleted_by_name,omitempty"`
	DeleteReason  string             `json:"delete_reason,omitempty"`
}

type AdminGroupMember struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type CurrencyTotal struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
}

// AdminGroupStats feeds the summary cards and the status tab counts.
type AdminGroupStats struct {
	ByStatus   map[string]int64 `json:"by_status"`
	Total      int64            `json:"total"`
	Active     int64            `json:"active"` // open or locked
	Overdue    int64            `json:"overdue"`
	AtRisk     int64            `json:"at_risk"`
	Today      int64            `json:"today"`
	TodaySales []CurrencyTotal  `json:"today_sales"` // submitted or completed, per currency (never mixed)
	Trash      int64            `json:"trash"`
}

func parseGroupListFilter(q url.Values) GroupListFilter {
	f := GroupListFilter{Page: 1, Limit: groupListDefaultLimit}
	if v := q.Get("status"); groupStatuses[v] {
		f.Status = v
	}
	if v := q.Get("split"); groupSplits[v] {
		f.Split = v
	}
	if v := q.Get("order_type"); groupOrderKind[v] {
		f.OrderType = v
	}
	f.Overdue = q.Get("overdue") == "1"
	f.AtRisk = q.Get("at_risk") == "1"
	f.Trash = q.Get("status") == "trash"
	if v, err := strconv.Atoi(q.Get("page")); err == nil && v > 0 {
		f.Page = v
	}
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		f.Limit = min(v, groupListMaxLimit)
	}
	if t, err := time.Parse(time.RFC3339, q.Get("from")); err == nil {
		f.From = &t
	}
	if t, err := time.Parse(time.RFC3339, q.Get("to")); err == nil {
		f.To = &t
	}
	search := []rune(strings.TrimSpace(q.Get("search")))
	if len(search) > groupSearchMax {
		search = search[:groupSearchMax]
	}
	f.Search = string(search)
	return f
}

// escapeLike makes % and _ typed by the admin match themselves.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

const groupListFrom = `group_orders g
	LEFT JOIN merchants m ON m.id = g.merchant_id
	LEFT JOIN countries c ON c.id = m.country_id
	LEFT JOIN users u ON u.id = g.master_user_id
	LEFT JOIN users du ON du.id = g.deleted_by`

const groupCurrencyExpr = `COALESCE(NULLIF(c.currency, ''), 'BDT')`

func applyGroupFilter(q *gorm.DB, f GroupListFilter) *gorm.DB {
	if f.Status != "" {
		q = q.Where("g.status = ?", f.Status)
	}
	if f.Split != "" {
		q = q.Where("g.bill_split_mode = ?", f.Split)
	}
	if f.OrderType != "" {
		q = q.Where("g.order_type = ?", f.OrderType)
	}
	if f.Overdue {
		q = q.Where("g.status IN ('open','locked') AND g.deadline IS NOT NULL AND g.deadline < now()")
	}
	if f.AtRisk {
		q = q.Where(`g.status IN ('open','locked')
			AND ((g.deadline IS NOT NULL AND g.deadline < now() + interval '15 minutes')
				OR (SELECT COUNT(*) FROM group_order_members gm WHERE gm.group_order_id = g.id AND gm.status <> 'removed') >= g.max_members)`)
	}
	if f.Trash {
		q = q.Where("g.deleted_at IS NOT NULL")
	} else {
		q = q.Where("g.deleted_at IS NULL")
	}
	if f.From != nil {
		q = q.Where("g.created_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("g.created_at < ?", *f.To)
	}
	if f.Search != "" {
		like := "%" + escapeLike(f.Search) + "%"
		q = q.Where("(g.share_code ILIKE ? OR g.id::text ILIKE ? OR m.business_name ILIKE ? OR u.full_name ILIKE ? OR u.phone ILIKE ?)",
			like, like, like, like, like)
	}
	return q
}

// AdminListGroupOrders returns one page of lean rows plus the number of rows matching the filter.
func (s *groupOrderService) AdminListGroupOrders(ctx context.Context, f GroupListFilter) ([]AdminGroupRow, int64, error) {
	base := func() *gorm.DB {
		return applyGroupFilter(s.db.WithContext(ctx).Table(groupListFrom), f)
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count group orders: %w", err)
	}

	rows := []AdminGroupRow{}
	err := base().
		Select(`g.id, g.share_code, g.status, g.order_type, g.bill_split_mode, g.total_amount, ` + groupCurrencyExpr + ` AS currency,
			g.max_members, g.deadline, g.created_at, g.order_id,
			COALESCE(m.business_name, '') AS merchant_name, COALESCE(m.logo_url, '') AS merchant_logo,
			COALESCE(u.full_name, '') AS host_name, COALESCE(u.phone, '') AS host_phone,
			g.deleted_at, COALESCE(du.full_name, '') AS deleted_by, COALESCE(g.delete_reason, '') AS delete_reason`).
		Order("g.created_at DESC, g.id").
		Limit(f.Limit).Offset((f.Page - 1) * f.Limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list group orders: %w", err)
	}
	if len(rows) == 0 {
		return rows, total, nil
	}

	ids := make([]uuid.UUID, len(rows))
	index := make(map[uuid.UUID]int, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
		index[rows[i].ID] = i
		rows[i].Members = []AdminGroupMember{}
	}
	var members []struct {
		GroupOrderID uuid.UUID
		Name         string
		Role         string
	}
	err = s.db.WithContext(ctx).Raw(`
		SELECT gm.group_order_id, COALESCE(NULLIF(u.full_name, ''), gm.guest_name, '') AS name, gm.role
		FROM group_order_members gm
		LEFT JOIN users u ON u.id = gm.user_id
		WHERE gm.group_order_id IN ? AND gm.status <> 'removed'
		ORDER BY gm.joined_at`, ids).Scan(&members).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list group members: %w", err)
	}
	for _, m := range members {
		i := index[m.GroupOrderID]
		rows[i].MemberCount++
		if len(rows[i].Members) < groupListMemberShown {
			rows[i].Members = append(rows[i].Members, AdminGroupMember{Name: m.Name, Role: m.Role})
		}
	}
	return rows, total, nil
}

// AdminGroupStats counts everything the header of the admin screen needs. dayStart is the admin's local midnight.
func (s *groupOrderService) AdminGroupStats(ctx context.Context, dayStart time.Time) (*AdminGroupStats, error) {
	stats := &AdminGroupStats{ByStatus: map[string]int64{}, TodaySales: []CurrencyTotal{}}
	db := s.db.WithContext(ctx)

	var byStatus []struct {
		Status string
		N      int64
	}
	if err := db.Raw(`SELECT status, COUNT(*) AS n FROM group_orders WHERE deleted_at IS NULL GROUP BY status`).Scan(&byStatus).Error; err != nil {
		return nil, fmt.Errorf("group status counts: %w", err)
	}
	for _, r := range byStatus {
		stats.ByStatus[r.Status] = r.N
		stats.Total += r.N
	}
	stats.Active = stats.ByStatus["open"] + stats.ByStatus["locked"]

	if err := db.Raw(`SELECT COUNT(*) FROM group_orders WHERE deleted_at IS NULL AND status IN ('open','locked') AND deadline IS NOT NULL AND deadline < now()`).
		Scan(&stats.Overdue).Error; err != nil {
		return nil, fmt.Errorf("overdue group count: %w", err)
	}
	if err := db.Raw(`SELECT COUNT(*) FROM group_orders g WHERE g.deleted_at IS NULL AND g.status IN ('open','locked')
			AND ((g.deadline IS NOT NULL AND g.deadline < now() + interval '15 minutes')
				OR (SELECT COUNT(*) FROM group_order_members gm WHERE gm.group_order_id = g.id AND gm.status <> 'removed') >= g.max_members)`).
		Scan(&stats.AtRisk).Error; err != nil {
		return nil, fmt.Errorf("at-risk group count: %w", err)
	}
	if err := db.Raw(`SELECT COUNT(*) FROM group_orders WHERE deleted_at IS NULL AND created_at >= ?`, dayStart).Scan(&stats.Today).Error; err != nil {
		return nil, fmt.Errorf("today group count: %w", err)
	}
	if err := db.Raw(`SELECT COUNT(*) FROM group_orders WHERE deleted_at IS NOT NULL`).Scan(&stats.Trash).Error; err != nil {
		return nil, fmt.Errorf("trash group count: %w", err)
	}
	if err := db.Raw(`
		SELECT `+groupCurrencyExpr+` AS currency, COALESCE(SUM(g.total_amount), 0) AS amount
		FROM group_orders g
		LEFT JOIN merchants m ON m.id = g.merchant_id
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE g.deleted_at IS NULL AND g.created_at >= ? AND g.status IN ('submitted','completed')
		GROUP BY 1 ORDER BY 2 DESC`, dayStart).Scan(&stats.TodaySales).Error; err != nil {
		return nil, fmt.Errorf("today group sales: %w", err)
	}
	return stats, nil
}
