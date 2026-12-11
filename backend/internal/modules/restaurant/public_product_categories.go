package restaurant

import (
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type PublicProductCategoryNode struct {
	ID            uuid.UUID                   `json:"id"`
	ParentID      *uuid.UUID                  `json:"parent_id,omitempty"`
	MerchantID    uuid.UUID                   `json:"merchant_id"`
	Name          string                      `json:"name"`
	NameBn        string                      `json:"name_bn"`
	Slug          string                      `json:"slug"`
	IconURL       string                      `json:"icon_url"`
	Priority      int                         `json:"priority"`
	IsActive      bool                        `json:"is_active"`
	ChildrenCount int                         `json:"children_count"`
	Children      []PublicProductCategoryNode `json:"children,omitempty"`
}

// GetPublicProductCategoriesTree returns active store product_categories (not cuisines)
// for a business_type (default "food"), assembled into a multi-level hierarchy when tree=1.
func (h *RestaurantHandler) GetPublicProductCategoriesTree(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Product categories", []PublicProductCategoryNode{})
		return
	}

	bt := strings.TrimSpace(r.URL.Query().Get("business_type"))
	serviceSlug := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("service_slug")))
	if bt == "" && serviceSlug == "" {
		bt = "food"
	}
	var slugs []string
	if bt != "" {
		slugs = resolveBusinessTypeSlugs(ctx, db, bt)
	}

	type rawRow struct {
		ID         uuid.UUID
		ParentID   *uuid.UUID
		MerchantID uuid.UUID
		Name       string
		NameBn     string
		Slug       string
		IconURL    string
		SortOrder  int
		IsActive   bool
	}
	var rows []rawRow
	q := db.WithContext(ctx).Table("product_categories pc").
		Select(`DISTINCT pc.id, pc.parent_id, pc.merchant_id, COALESCE(pc.name, '') AS name,
			COALESCE(pc.name_bn, '') AS name_bn, COALESCE(pc.slug, '') AS slug,
			COALESCE(pc.icon_url, '') AS icon_url, COALESCE(pc.sort_order, 0) AS sort_order,
			COALESCE(pc.is_active, true) AS is_active`).
		Joins("JOIN merchants m ON m.id = pc.merchant_id").
		Where("pc.is_active = true AND m.deleted_at IS NULL AND m.status IN ('active', 'closed')")
	if serviceSlug != "" {
		q = q.Where(`(LOWER(m.business_type) = ? OR EXISTS (
			SELECT 1 FROM merchant_services ms
			JOIN services sv ON sv.id = ms.service_id
			WHERE ms.merchant_id = m.id AND LOWER(sv.slug) = ?
		))`, serviceSlug, serviceSlug)
	} else if len(slugs) > 0 {
		q = q.Where("m.business_type IN ?", slugs)
	}
	if err := q.Order("pc.sort_order ASC, pc.name ASC").Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load categories")
		return
	}

	nodes := make(map[uuid.UUID]*PublicProductCategoryNode, len(rows))
	order := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		slug := strings.TrimSpace(r.Slug)
		if slug == "" {
			slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(r.Name), " ", "-"))
		}
		nodes[r.ID] = &PublicProductCategoryNode{
			ID:         r.ID,
			ParentID:   r.ParentID,
			MerchantID: r.MerchantID,
			Name:       r.Name,
			NameBn:     r.NameBn,
			Slug:       slug,
			IconURL:    r.IconURL,
			Priority:   r.SortOrder,
			IsActive:   r.IsActive,
		}
		order = append(order, r.ID)
	}

	childMap := make(map[uuid.UUID][]uuid.UUID)
	rootIDs := make([]uuid.UUID, 0)
	for _, id := range order {
		n := nodes[id]
		if n.ParentID != nil {
			if _, ok := nodes[*n.ParentID]; ok {
				childMap[*n.ParentID] = append(childMap[*n.ParentID], id)
				continue
			}
		}
		rootIDs = append(rootIDs, id)
	}

	var build func(id uuid.UUID, depth int) PublicProductCategoryNode
	build = func(id uuid.UUID, depth int) PublicProductCategoryNode {
		node := *nodes[id]
		if depth >= 6 {
			return node
		}
		kids := childMap[id]
		if len(kids) > 0 {
			node.Children = make([]PublicProductCategoryNode, 0, len(kids))
			for _, cid := range kids {
				node.Children = append(node.Children, build(cid, depth+1))
			}
			node.ChildrenCount = len(node.Children)
		}
		return node
	}

	tree := make([]PublicProductCategoryNode, 0, len(rootIDs))
	for _, rid := range rootIDs {
		tree = append(tree, build(rid, 0))
	}

	// Put rich visual categories (with image & children) first so the top category bar looks crisp
	sort.SliceStable(tree, func(i, j int) bool {
		iHasImg := strings.TrimSpace(tree[i].IconURL) != ""
		jHasImg := strings.TrimSpace(tree[j].IconURL) != ""
		if iHasImg != jHasImg {
			return iHasImg
		}
		if (tree[i].ChildrenCount > 0) != (tree[j].ChildrenCount > 0) {
			return tree[i].ChildrenCount > 0
		}
		if tree[i].Priority != tree[j].Priority {
			return tree[i].Priority < tree[j].Priority
		}
		return tree[i].Name < tree[j].Name
	})

	response.Success(w, http.StatusOK, "Product categories retrieved", tree)
}
