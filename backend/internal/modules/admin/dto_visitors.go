package admin

// Wire types added to the visitor analytics endpoints. Kept apart from dto.go so the original
// response shapes stay easy to compare.

// SessionFunnel counts sessions by the furthest funnel step they reached (cumulative, so each
// step is <= the previous one).
type SessionFunnel struct {
	Visit    int64 `json:"visit"`
	Content  int64 `json:"content"`
	Cart     int64 `json:"cart"`
	Checkout int64 `json:"checkout"`
}

// VisitorPrevious holds the same metrics for the period of equal length right before the range.
type VisitorPrevious struct {
	UniqueVisitors    int64   `json:"unique_visitors"`
	Pageviews         int64   `json:"pageviews"`
	Orders            int64   `json:"orders"`
	ConversionRatePct float64 `json:"conversion_rate_pct"`
}

// VisitorTrendPoint is one bucket (hourly for <=36h ranges, daily otherwise).
type VisitorTrendPoint struct {
	TS        string `json:"ts"` // RFC3339 bucket start
	Pageviews int64  `json:"pageviews"`
	Sessions  int64  `json:"sessions"`
}

type VisitorEngagement struct {
	AvgSessionSec   float64 `json:"avg_session_sec"`
	BouncePct       float64 `json:"bounce_pct"` // sessions with at most one pageview
	PagesPerSession float64 `json:"pages_per_session"`
}

type NameShare struct {
	Name       string `json:"name"`
	Count      int64  `json:"count"`
	Percentage int    `json:"percentage"`
}

type EntryPageStat struct {
	Path     string `json:"path"`
	Sessions int64  `json:"sessions"`
}

// LiveVisitor intentionally carries no session id or IP address.
type LiveVisitor struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Device   string `json:"device"`
	Location string `json:"location"`
	SeenAt   string `json:"seen_at"`
}

// VisitorLogQuery filters GET /admin/visitors/events.
type VisitorLogQuery struct {
	Range   string
	Search  string
	Device  string // mobile | desktop | tablet | ""
	Source  string // exact traffic_source or ""
	Blocked string // "yes" | "no" | ""
	Page    int
	Limit   int
}

type VisitorLogsPage struct {
	Items   []VisitorLog `json:"items"`
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	Limit   int          `json:"limit"`
	HasMore bool         `json:"has_more"`
}
