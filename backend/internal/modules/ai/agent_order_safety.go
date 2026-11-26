package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

// AgentOrderItem is one line of an order the agent wants to place.
type AgentOrderItem struct {
	ProductID uuid.UUID
	Name      string
	Quantity  int
}

// AgentOrderInput is everything the real checkout needs, supplied by the agent after the user confirmed.
type AgentOrderInput struct {
	UserID         uuid.UUID
	MerchantID     uuid.UUID
	Items          []AgentOrderItem
	Address        string
	Lat            float64
	Lng            float64
	Note           string
	IdempotencyKey string
}

// AgentOrderResult is returned by the real order service.
type AgentOrderResult struct {
	OrderID     uuid.UUID
	OrderNumber string
	TotalBDT    float64
}

// OrderPlacer creates an order through the platform's real checkout (pricing, stock, fees, events).
// It is injected from cmd/api so the ai package never depends on the order package.
type OrderPlacer func(ctx context.Context, in AgentOrderInput) (*AgentOrderResult, error)

// AgentQuote is the real price (fees, tax, discount) the checkout would charge.
type AgentQuote struct {
	SubtotalBDT float64
	DeliveryBDT float64
	TotalBDT    float64
	Deliverable bool
	Reason      string
}

// OrderQuoter prices a cart with the platform's real pricing path without creating an order.
type OrderQuoter func(ctx context.Context, in AgentOrderInput) (*AgentQuote, error)

// SetOrderQuoter wires the real pricing so cart previews show the true total.
func (s *AIService) SetOrderQuoter(q OrderQuoter) { s.orderQuoter = q }

// defaultAddressGeo returns the user's default address with coordinates (zero coords when unknown).
func (s *AIService) defaultAddressGeo(ctx context.Context, userID uuid.UUID) (string, float64, float64) {
	var row struct {
		Addr string  `gorm:"column:full_address"`
		Lat  float64 `gorm:"column:lat"`
		Lng  float64 `gorm:"column:lng"`
	}
	_ = s.db.WithContext(ctx).Raw(`
		SELECT full_address, COALESCE(ST_Y(location::geometry), 0) AS lat, COALESCE(ST_X(location::geometry), 0) AS lng
		FROM user_addresses WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY is_default DESC, created_at DESC LIMIT 1`, userID).Scan(&row).Error
	return row.Addr, row.Lat, row.Lng
}

// SetOrderPlacer wires the real checkout. Without it the agent refuses to place orders.
func (s *AIService) SetOrderPlacer(p OrderPlacer) { s.orderPlacer = p }

// ErrOrderingUnavailable is returned when no checkout has been wired in.
var ErrOrderingUnavailable = errors.New("ai ordering is not available")

// ── Allergen guard ──────────────────────────────────────────────────

// AllergenConflict describes one product that clashes with someone's allergen profile.
type AllergenConflict struct {
	ProductID   string   `json:"product_id"`
	ProductName string   `json:"product_name"`
	Allergens   []string `json:"allergens"`
	Person      string   `json:"person,omitempty"`
}

func normTag(t string) string { return strings.ToLower(strings.TrimSpace(t)) }

// matchAllergens returns the intersection of the product's allergens and the person's tags (normalised, de-duplicated).
func matchAllergens(productTags, userTags []string) []string {
	if len(productTags) == 0 || len(userTags) == 0 {
		return nil
	}
	have := make(map[string]struct{}, len(userTags))
	for _, t := range userTags {
		if n := normTag(t); n != "" {
			have[n] = struct{}{}
		}
	}
	seen := map[string]struct{}{}
	var out []string
	for _, t := range productTags {
		n := normTag(t)
		if _, ok := have[n]; ok {
			if _, dup := seen[n]; !dup {
				seen[n] = struct{}{}
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}

type eater struct {
	UserID uuid.UUID
	Label  string
	Tags   []string
}

// householdEaters returns the user plus approved family members who share a family account with the user.
// scope "self" returns only the user, "family" returns everyone in the household.
func (s *AIService) householdEaters(ctx context.Context, userID uuid.UUID, scope string) []eater {
	ids := []uuid.UUID{userID}
	labels := map[uuid.UUID]string{userID: "self"}
	if scope == "family" && s.db != nil {
		var rows []struct {
			UserID   uuid.UUID `gorm:"column:user_id"`
			FullName string    `gorm:"column:full_name"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT DISTINCT fm2.user_id, COALESCE(u.full_name, '') AS full_name
			FROM family_members fm1
			JOIN family_members fm2 ON fm2.family_id = fm1.family_id AND fm2.is_approved = true
			JOIN users u ON u.id = fm2.user_id
			WHERE fm1.user_id = ?
			UNION
			SELECT DISTINCT fm.user_id, COALESCE(u.full_name, '')
			FROM family_accounts fa
			JOIN family_members fm ON fm.family_id = fa.id AND fm.is_approved = true
			JOIN users u ON u.id = fm.user_id
			WHERE fa.owner_id = ?`, userID, userID).Scan(&rows).Error
		for _, r := range rows {
			if r.UserID == userID {
				continue
			}
			ids = append(ids, r.UserID)
			labels[r.UserID] = strings.TrimSpace(r.FullName)
		}
	}
	out := make([]eater, 0, len(ids))
	for _, id := range ids {
		var raw string
		if s.db != nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT COALESCE(allergen_tags, '[]'::jsonb)::text FROM user_food_preferences WHERE user_id = ? LIMIT 1`, id).Scan(&raw)
		}
		var tags []string
		_ = json.Unmarshal([]byte(raw), &tags)
		out = append(out, eater{UserID: id, Label: labels[id], Tags: tags})
	}
	return out
}

// CheckAgentAllergens checks products against the allergen profile of everyone who will eat the order.
// Safety is fail-closed: if the lookup itself fails the caller must not place the order.
func (s *AIService) CheckAgentAllergens(ctx context.Context, userID uuid.UUID, scope string, productIDs []uuid.UUID) ([]AllergenConflict, error) {
	if s.db == nil {
		return nil, errors.New("database unavailable")
	}
	if len(productIDs) == 0 {
		return nil, nil
	}
	eaters := s.householdEaters(ctx, userID, scope)
	hasTags := false
	for _, e := range eaters {
		if len(e.Tags) > 0 {
			hasTags = true
		}
	}
	if !hasTags {
		return nil, nil
	}
	var rows []struct {
		ID            uuid.UUID `gorm:"column:id"`
		Name          string    `gorm:"column:name"`
		AllergensJSON string    `gorm:"column:allergens_json"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(array_to_json(allergens), '[]')::text AS allergens_json
		FROM products WHERE id IN ?`, productIDs).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("allergen lookup failed: %w", err)
	}
	var conflicts []AllergenConflict
	for _, p := range rows {
		var pt []string
		_ = json.Unmarshal([]byte(p.AllergensJSON), &pt)
		for _, e := range eaters {
			if m := matchAllergens(pt, e.Tags); len(m) > 0 {
				conflicts = append(conflicts, AllergenConflict{
					ProductID: p.ID.String(), ProductName: p.Name, Allergens: m, Person: e.Label,
				})
			}
		}
	}
	return conflicts, nil
}

func cartProductIDs(cart *aicore.CartPreview) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(cart.Items))
	for _, it := range cart.Items {
		if id, err := uuid.Parse(it.ProductID); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// ── find_food_for ───────────────────────────────────────────────────

type foodCandidate struct {
	ID           uuid.UUID `gorm:"column:id"`
	Name         string    `gorm:"column:name"`
	NameBn       string    `gorm:"column:name_bn"`
	Price        int64     `gorm:"column:price"`
	MerchantID   uuid.UUID `gorm:"column:merchant_id"`
	MerchantName string    `gorm:"column:merchant_name"`
	Allergens    string    `gorm:"column:allergens_json"`
	Dietary      string    `gorm:"column:dietary_json"`
}

// toolFindFoodFor finds dishes matching the preferences, diet and allergens of the user (scope=self)
// or the whole household (scope=family), within an optional budget. Allergen-unsafe dishes are never returned.
func (s *AIService) toolFindFoodFor(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	if state.UserID == uuid.Nil {
		return aicore.ToolResult{Name: "find_food_for", Error: "login required"}, nil
	}
	scope, _ := args["scope"].(string)
	if scope != "family" {
		scope = "self"
	}
	query, _ := args["query"].(string)
	query = strings.TrimSpace(query)
	limit := intArg(args, "limit", 6)
	if limit < 1 || limit > 12 {
		limit = 6
	}
	budgetBDT := floatArg(args, "budget", 0)
	people := intArg(args, "people", 1)
	if people < 1 {
		people = 1
	}

	eaters := s.householdEaters(ctx, state.UserID, scope)

	ids := make([]uuid.UUID, 0, len(eaters))
	for _, e := range eaters {
		ids = append(ids, e.UserID)
	}
	var diets, disliked, items, cuisines []string
	var drows []struct {
		Items    string `gorm:"column:items"`
		Cuisines string `gorm:"column:cuisines"`
		Diet     string `gorm:"column:diet"`
		Disliked string `gorm:"column:disliked"`
	}
	_ = s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(preferred_items,'[]'::jsonb)::text AS items,
		       COALESCE(preferred_cuisines,'[]'::jsonb)::text AS cuisines,
		       COALESCE(dietary_restrictions,'[]'::jsonb)::text AS diet,
		       COALESCE(disliked_items,'[]'::jsonb)::text AS disliked
		FROM user_food_preferences WHERE user_id IN ?`, ids).Scan(&drows).Error
	for _, r := range drows {
		var a, b, c, d []string
		_ = json.Unmarshal([]byte(r.Items), &a)
		_ = json.Unmarshal([]byte(r.Cuisines), &b)
		_ = json.Unmarshal([]byte(r.Diet), &c)
		_ = json.Unmarshal([]byte(r.Disliked), &d)
		items = append(items, a...)
		cuisines = append(cuisines, b...)
		diets = append(diets, c...)
		disliked = append(disliked, d...)
	}

	var cands []foodCandidate
	like := "%" + strings.ToLower(query) + "%"
	q := s.db.WithContext(ctx).Table("products p").
		Select(`p.id, p.name, COALESCE(p.name_bn,'') AS name_bn, p.price, m.id AS merchant_id, m.business_name AS merchant_name,
			COALESCE(array_to_json(p.allergens),'[]')::text AS allergens_json,
			COALESCE(array_to_json(p.dietary_tags),'[]')::text AS dietary_json`).
		Joins("JOIN merchants m ON m.id = p.merchant_id").
		Where("p.is_available = true AND p.deleted_at IS NULL AND m.status = 'active'")
	if query != "" && query != "all" {
		q = q.Where("(LOWER(p.name) LIKE ? OR LOWER(COALESCE(p.name_bn,'')) LIKE ? OR LOWER(m.business_name) LIKE ?)", like, like, like)
	}
	if budgetBDT > 0 {
		q = q.Where("p.price <= ?", int64(budgetBDT*100)) // per-dish cap; total checked by build_cart
	}
	if err := q.Order("p.is_featured DESC, p.created_at DESC").Limit(80).Scan(&cands).Error; err != nil {
		return aicore.ToolResult{Name: "find_food_for", Error: "search failed"}, nil
	}

	type scored struct {
		c     foodCandidate
		score int
		why   []string
	}
	var out []scored
	skippedAllergen := 0
	for _, c := range cands {
		var pt, dt []string
		_ = json.Unmarshal([]byte(c.Allergens), &pt)
		_ = json.Unmarshal([]byte(c.Dietary), &dt)

		blocked := false
		for _, e := range eaters {
			if len(matchAllergens(pt, e.Tags)) > 0 {
				blocked = true
				break
			}
		}
		if blocked {
			skippedAllergen++
			continue
		}
		lname := strings.ToLower(c.Name + " " + c.NameBn)
		bad := false
		for _, d := range disliked {
			if n := normTag(d); n != "" && strings.Contains(lname, n) {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		// Diet restrictions (halal/vegetarian/...): when a restriction exists the dish must carry the tag.
		for _, d := range diets {
			nd := normTag(d)
			if nd == "" || !isPositiveDietTag(nd) {
				continue
			}
			okTag := false
			for _, t := range dt {
				if normTag(t) == nd {
					okTag = true
					break
				}
			}
			if !okTag {
				bad = true
				break
			}
		}
		if bad {
			continue
		}

		sc := 0
		var why []string
		for _, it := range items {
			if n := normTag(it); n != "" && strings.Contains(lname, n) {
				sc += 5
				why = append(why, "favorite")
				break
			}
		}
		for _, cu := range cuisines {
			if n := normTag(cu); n != "" && strings.Contains(lname+" "+strings.ToLower(c.MerchantName), n) {
				sc += 2
				why = append(why, "cuisine")
				break
			}
		}
		out = append(out, scored{c, sc, why})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	if len(out) > limit {
		out = out[:limit]
	}

	respItems := make([]map[string]any, 0, len(out))
	for _, o := range out {
		name := o.c.Name
		if state.Lang == "bn" && o.c.NameBn != "" {
			name = o.c.NameBn
		}
		respItems = append(respItems, map[string]any{
			"id": o.c.ID.String(), "name": name, "name_en": o.c.Name, "name_bn": o.c.NameBn,
			"price": float64(o.c.Price) / 100.0, "merchant_id": o.c.MerchantID.String(),
			"merchant_name": o.c.MerchantName, "match": o.why,
		})
	}
	meta := map[string]any{
		"scope": scope, "people": people, "eaters_checked": len(eaters),
		"skipped_for_allergens": skippedAllergen, "products": respItems,
	}
	b, _ := json.Marshal(meta)
	if len(respItems) == 0 {
		return aicore.ToolResult{Name: "find_food_for", Content: string(b)}, nil
	}
	return aicore.ToolResult{Name: "find_food_for", Content: string(b)},
		&ChatAction{Type: "show_products", Payload: map[string]any{"products": respItems}}
}

// isPositiveDietTag reports whether a dietary restriction means "must be X" (halal, vegetarian, vegan, ...)
// rather than "avoid X" (handled via allergens / disliked items).
func isPositiveDietTag(t string) bool {
	switch t {
	case "halal", "vegetarian", "vegan", "kosher", "gluten_free", "gluten-free", "dairy_free", "dairy-free", "pescatarian":
		return true
	}
	return false
}


// toolSetReplenishRule saves "reorder this every N days". auto_order=true only when the user explicitly
// pre-approved automatic ordering; otherwise the worker only sends a reminder.
func (s *AIService) toolSetReplenishRule(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	if state.UserID == uuid.Nil {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "login required"}, nil
	}
	pidStr, _ := args["product_id"].(string)
	pid, err := uuid.Parse(pidStr)
	if err != nil {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "invalid product_id"}, nil
	}
	days := intArg(args, "interval_days", 7)
	if days < 1 || days > 90 {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "interval_days must be 1-90"}, nil
	}
	qty := intArg(args, "quantity", 1)
	if qty < 1 || qty > 20 {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "quantity must be 1-20"}, nil
	}
	auto, _ := args["auto_order"].(bool)
	if auto {
		if conflicts, cerr := s.CheckAgentAllergens(ctx, state.UserID, "self", []uuid.UUID{pid}); cerr != nil || len(conflicts) > 0 {
			return aicore.ToolResult{Name: "set_replenish_rule", Error: "ALLERGEN_CONFLICT or safety check failed; rule not saved"}, nil
		}
	}
	var prod struct {
		Name       string    `gorm:"column:name"`
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT name, merchant_id FROM products WHERE id = ? AND deleted_at IS NULL`, pid).Scan(&prod).Error; err != nil || prod.MerchantID == uuid.Nil {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "product not found"}, nil
	}
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO replenish_rules (id, user_id, merchant_id, product_id, product_name, quantity, interval_days, auto_order, is_active, next_due_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, true, now() + (? || ' days')::interval)
		ON CONFLICT (user_id, product_id) DO UPDATE
		SET quantity = EXCLUDED.quantity, interval_days = EXCLUDED.interval_days, auto_order = EXCLUDED.auto_order,
		    is_active = true, next_due_at = EXCLUDED.next_due_at`,
		state.UserID, prod.MerchantID, pid, prod.Name, qty, days, auto, fmt.Sprint(days)).Error; err != nil {
		return aicore.ToolResult{Name: "set_replenish_rule", Error: "could not save rule"}, nil
	}
	b, _ := json.Marshal(map[string]any{"product": prod.Name, "every_days": days, "quantity": qty, "auto_order": auto})
	return aicore.ToolResult{Name: "set_replenish_rule", Content: string(b)}, nil
}
