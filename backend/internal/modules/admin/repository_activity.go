package admin

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// Activity & performance analytics for /admin/my-activity.
//
// Attribution rules (kept honest on purpose):
//   - storewide scope: order KPIs describe every order created in the range;
//   - "my" scope: order KPIs describe the orders THIS admin moved through a status
//     (order_status_history.changed_by), because orders carry no creating admin.
//     "created" therefore means "orders I handled" in that scope.
const (
	activityMaxCustomDays = 92
	activityHeatmapSample = 5000
	activityActorLimit    = 25
	activityMaxSearchLen  = 100
	// Safe constants only: this string is concatenated into SQL, never user input.
	activityConfirmedSQL = `'confirmed','preparing','ready','assigned','picked_up','on_the_way','delivered'`
)

var activityEntityRe = regexp.MustCompile(`^[A-Za-z_]{1,30}$`)

type activityOrderRow struct {
	Created   int64
	Confirmed int64
	Delivered int64
	Cancelled int64
	Returned  int64
	Revenue   int64
}

type activityDayRow struct {
	D       int
	Orders  int64
	Revenue int64
}

type activityActRow struct {
	D int
	N int64
}

type activityTypeRow struct {
	K string
	N int64
}

type activityActorRow struct {
	ID   uuid.UUID
	Name string
	Role string
	N    int64
}

func resolveActivityBounds(q ActivityQuery) (time.Time, time.Time) {
	if strings.EqualFold(strings.TrimSpace(q.Range), "custom") {
		loc := time.Now().Location()
		from, errFrom := time.ParseInLocation("2006-01-02", q.From, loc)
		to, errTo := time.ParseInLocation("2006-01-02", q.To, loc)
		if errFrom == nil && errTo == nil && !to.Before(from) {
			end := to.AddDate(0, 0, 1)
			if end.Sub(from) > activityMaxCustomDays*24*time.Hour {
				from = end.AddDate(0, 0, -activityMaxCustomDays)
			}
			return from, end
		}
	}
	return resolveRangeBounds(q.Range)
}

func activityLikePattern(s string) string {
	r := []rune(strings.ToLower(strings.TrimSpace(s)))
	if len(r) > activityMaxSearchLen {
		r = r[:activityMaxSearchLen]
	}
	esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(string(r))
	return "%" + esc + "%"
}

// activityBase returns a fresh activity_logs query limited to the range and the caller's filters.
func (r *adminRepo) activityBase(ctx context.Context, start, end time.Time, mine bool, userID, actor uuid.UUID, entity string) *gorm.DB {
	db := r.db.WithContext(ctx).Model(&ActivityLog{}).Where("created_at >= ? AND created_at < ?", start, end)
	switch {
	case mine && userID == uuid.Nil:
		db = db.Where("1 = 0") // never fall back to storewide data for an unknown caller
	case mine:
		db = db.Where("user_id = ?", userID)
	case actor != uuid.Nil:
		db = db.Where("user_id = ?", actor)
	}
	if entity != "" {
		db = db.Where("UPPER(entity_type) = ?", entity)
	}
	return db
}

func (r *adminRepo) activityOrderStats(ctx context.Context, start, end time.Time, mine bool, userID uuid.UUID) (ActivitySummary, error) {
	var row activityOrderRow
	var out ActivitySummary

	if mine {
		if userID == uuid.Nil {
			return out, nil
		}
		err := r.db.WithContext(ctx).Table("order_status_history AS h").
			Select(`COUNT(DISTINCT h.order_id) AS created,
				COUNT(DISTINCT h.order_id) FILTER (WHERE h.status IN (`+activityConfirmedSQL+`)) AS confirmed,
				COUNT(DISTINCT h.order_id) FILTER (WHERE h.status = 'delivered') AS delivered,
				COUNT(DISTINCT h.order_id) FILTER (WHERE h.status = 'cancelled') AS cancelled,
				COUNT(DISTINCT h.order_id) FILTER (WHERE h.status = 'refunded') AS returned`).
			Where("h.changed_by = ? AND h.created_at >= ? AND h.created_at < ?", userID, start, end).
			Scan(&row).Error
		if err != nil {
			return out, fmt.Errorf("activity order stats (mine): %w", err)
		}
		delivered := r.db.WithContext(ctx).Table("order_status_history").
			Select("DISTINCT order_id").
			Where("changed_by = ? AND status = 'delivered' AND created_at >= ? AND created_at < ?", userID, start, end)
		if err := r.db.WithContext(ctx).Model(&models.Order{}).
			Where("id IN (?)", delivered).
			Select("COALESCE(SUM(total_amount), 0)").
			Scan(&row.Revenue).Error; err != nil {
			return out, fmt.Errorf("activity revenue (mine): %w", err)
		}
	} else {
		err := r.db.WithContext(ctx).Model(&models.Order{}).
			Select(`COUNT(*) AS created,
				COUNT(*) FILTER (WHERE status IN (` + activityConfirmedSQL + `)) AS confirmed,
				COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
				COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled,
				COUNT(*) FILTER (WHERE status = 'refunded') AS returned,
				COALESCE(SUM(total_amount) FILTER (WHERE status NOT IN ('cancelled', 'refunded')), 0) AS revenue`).
			Where("created_at >= ? AND created_at < ?", start, end).
			Scan(&row).Error
		if err != nil {
			return out, fmt.Errorf("activity order stats: %w", err)
		}
	}

	out.OrdersCreated = row.Created
	out.OrdersConfirmed = row.Confirmed
	out.OrdersDelivered = row.Delivered
	out.OrdersCancelled = row.Cancelled
	out.OrdersReturned = row.Returned
	out.TotalRevenue = FromPaisa(row.Revenue)
	return out, nil
}

func (r *adminRepo) activitySummary(ctx context.Context, start, end time.Time, mine bool, userID uuid.UUID) (ActivitySummary, error) {
	sum, err := r.activityOrderStats(ctx, start, end, mine, userID)
	if err != nil {
		return sum, err
	}
	base := r.activityBase(ctx, start, end, mine, userID, uuid.Nil, "")
	if err := base.Count(&sum.TotalActivities).Error; err != nil {
		return sum, fmt.Errorf("activity count: %w", err)
	}
	calls := r.activityBase(ctx, start, end, mine, userID, uuid.Nil, "").
		Where("UPPER(entity_type) = 'CALL' OR LOWER(action) LIKE '%call%'")
	if err := calls.Count(&sum.CallsVerified).Error; err != nil {
		return sum, fmt.Errorf("activity calls: %w", err)
	}
	return sum, nil
}

func (r *adminRepo) activityTimeline(ctx context.Context, start, end time.Time, mine bool, userID, actor uuid.UUID, entity string) ([]ActivityTimelinePoint, error) {
	const day = 24 * time.Hour
	days := int((end.Sub(start) + day - 1) / day)
	if days < 1 {
		days = 1
	}
	startEpoch := start.Unix()
	const bucketOrders = "CAST(FLOOR((EXTRACT(EPOCH FROM created_at) - ?) / 86400) AS integer)"

	var orderRows []activityDayRow
	if mine {
		if userID != uuid.Nil {
			err := r.db.WithContext(ctx).Raw(`
				SELECT CAST(FLOOR((EXTRACT(EPOCH FROM h.created_at) - ?) / 86400) AS integer) AS d,
					COUNT(DISTINCT h.order_id) AS orders,
					COALESCE(SUM(o.total_amount) FILTER (WHERE h.status = 'delivered'), 0) AS revenue
				FROM order_status_history h
				JOIN orders o ON o.id = h.order_id
				WHERE h.changed_by = ? AND h.created_at >= ? AND h.created_at < ?
				GROUP BY d`, startEpoch, userID, start, end).Scan(&orderRows).Error
			if err != nil {
				return nil, fmt.Errorf("activity timeline orders (mine): %w", err)
			}
		}
	} else {
		err := r.db.WithContext(ctx).Model(&models.Order{}).
			Select(bucketOrders+" AS d, COUNT(*) AS orders, COALESCE(SUM(total_amount), 0) AS revenue", startEpoch).
			Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", start, end).
			Group("d").Scan(&orderRows).Error
		if err != nil {
			return nil, fmt.Errorf("activity timeline orders: %w", err)
		}
	}

	var actRows []activityActRow
	if err := r.activityBase(ctx, start, end, mine, userID, actor, entity).
		Select(bucketOrders+" AS d, COUNT(*) AS n", startEpoch).
		Group("d").Scan(&actRows).Error; err != nil {
		return nil, fmt.Errorf("activity timeline logs: %w", err)
	}

	points := make([]ActivityTimelinePoint, days)
	for i := range points {
		d := start.AddDate(0, 0, i)
		points[i] = ActivityTimelinePoint{ISO: d.Format("2006-01-02"), Date: d.Format("Jan 2")}
	}
	for _, o := range orderRows {
		if o.D >= 0 && o.D < days {
			points[o.D].Orders = o.Orders
			points[o.D].Count = o.Orders
			points[o.D].Revenue = FromPaisa(o.Revenue)
		}
	}
	for _, a := range actRows {
		if a.D >= 0 && a.D < days {
			points[a.D].Activities = a.N
		}
	}
	for i := range points {
		points[i].IsHighlight = points[i].Orders > 0 || points[i].Activities > 0
	}
	return points, nil
}

func (r *adminRepo) GetActivities(ctx context.Context, q ActivityQuery) (*ActivityResponse, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 20
	}
	offset := (q.Page - 1) * q.Limit

	mine := strings.EqualFold(strings.TrimSpace(q.Scope), "my")
	scope := "storewide"
	if mine {
		scope = "my"
	}
	entity := strings.ToUpper(strings.TrimSpace(q.EntityType))
	if entity != "" && !activityEntityRe.MatchString(entity) {
		entity = ""
	}
	actor := uuid.Nil
	if !mine && q.Actor != "" {
		if id, err := uuid.Parse(q.Actor); err == nil {
			actor = id
		}
	}
	start, end := resolveActivityBounds(q)

	feed := r.activityBase(ctx, start, end, mine, q.UserID, actor, entity)
	if s := strings.TrimSpace(q.Search); s != "" {
		p := activityLikePattern(s)
		feed = feed.Where(
			`LOWER(action) LIKE ? ESCAPE '\' OR LOWER(details) LIKE ? ESCAPE '\' OR LOWER(user_name) LIKE ? ESCAPE '\' OR LOWER(entity_id) LIKE ? ESCAPE '\'`,
			p, p, p, p)
	}

	var total int64
	if err := feed.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("activity feed count: %w", err)
	}
	var activities []ActivityLog
	if err := feed.Order("created_at DESC").Limit(q.Limit).Offset(offset).Find(&activities).Error; err != nil {
		return nil, fmt.Errorf("activity feed: %w", err)
	}
	if activities == nil {
		activities = []ActivityLog{}
	}

	summary, err := r.activitySummary(ctx, start, end, mine, q.UserID)
	if err != nil {
		return nil, err
	}
	summary.TotalActivities = total // matches the active filters, like the feed

	span := end.Sub(start)
	prev, err := r.activitySummary(ctx, start.Add(-span), start, mine, q.UserID)
	if err != nil {
		return nil, err
	}

	timeline, err := r.activityTimeline(ctx, start, end, mine, q.UserID, actor, entity)
	if err != nil {
		return nil, err
	}

	var typeRows []activityTypeRow
	if err := r.activityBase(ctx, start, end, mine, q.UserID, actor, "").
		Select("UPPER(COALESCE(NULLIF(entity_type, ''), 'OTHER')) AS k, COUNT(*) AS n").
		Group("k").Order("n DESC").Scan(&typeRows).Error; err != nil {
		return nil, fmt.Errorf("activity by type: %w", err)
	}
	byType := make([]ActivityTypeCount, 0, len(typeRows))
	for _, tr := range typeRows {
		byType = append(byType, ActivityTypeCount{Type: tr.K, Count: tr.N})
	}

	var stamps []time.Time
	if err := r.activityBase(ctx, start, end, mine, q.UserID, actor, entity).
		Order("created_at DESC").Limit(activityHeatmapSample).Pluck("created_at", &stamps).Error; err != nil {
		return nil, fmt.Errorf("activity heatmap: %w", err)
	}
	var heat [7][24]int
	loc := time.Now().Location()
	for _, ts := range stamps {
		lt := ts.In(loc)
		heat[(int(lt.Weekday())+6)%7][lt.Hour()]++
	}

	actors := []ActivityActor{}
	if !mine {
		var rows []activityActorRow
		if err := r.activityBase(ctx, start, end, false, uuid.Nil, uuid.Nil, "").
			Where("user_id IS NOT NULL").
			Select("user_id AS id, MAX(user_name) AS name, MAX(user_role) AS role, COUNT(*) AS n").
			Group("user_id").Order("n DESC").Limit(activityActorLimit).Scan(&rows).Error; err != nil {
			return nil, fmt.Errorf("activity actors: %w", err)
		}
		for _, a := range rows {
			actors = append(actors, ActivityActor{ID: a.ID.String(), Name: a.Name, Role: a.Role, Count: a.N})
		}
	}

	return &ActivityResponse{
		Activities: activities,
		Timeline:   timeline,
		Summary:    summary,
		Total:      total,
		Previous:   &prev,
		ByType:     byType,
		Heatmap:    heat,
		Actors:     actors,
		Page:       q.Page,
		Limit:      q.Limit,
		HasMore:    int64(offset+len(activities)) < total,
		From:       start.Format(time.RFC3339),
		To:         end.Format(time.RFC3339),
		Scope:      scope,
	}, nil
}
