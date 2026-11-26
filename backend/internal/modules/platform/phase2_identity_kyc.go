package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterPhase2IdentityRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Route("/family", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Get("/", h.GetMyFamily)
		sub.Post("/", h.UpsertFamilyAccount)
		sub.Post("/members", h.AddFamilyMember)
		sub.Put("/members/{id}", h.UpdateFamilyMember)
		sub.Delete("/members/{id}", h.RemoveFamilyMember)
	})
	r.Route("/kyc", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Get("/status", h.GetMyKYC)
		sub.Post("/submit", h.SubmitKYC)
	})
}

// ── Family Accounts & Parental Controls ──────────────────────────────

func (h *Handler) GetMyFamily(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var acct struct {
		ID            uuid.UUID `json:"id"`
		OwnerID       uuid.UUID `json:"owner_id"`
		Name          string    `json:"name"`
		MonthlyBudget int64     `json:"monthly_budget"`
		CreatedAt     time.Time `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT fa.id, fa.owner_id, COALESCE(fa.name, 'My Family') AS name, COALESCE(fa.monthly_budget, 0) AS monthly_budget, fa.created_at
		FROM family_accounts fa
		LEFT JOIN family_members fm ON fm.family_id = fa.id
		WHERE fa.owner_id = ? OR fm.user_id = ?
		ORDER BY (fa.owner_id = ?) DESC, fa.created_at DESC
		LIMIT 1`, uid, uid, uid,
	).Scan(&acct)

	if acct.ID == uuid.Nil {
		response.Success(w, http.StatusOK, "No family account yet", nil)
		return
	}

	var members []struct {
		ID             uuid.UUID `json:"id"`
		UserID         uuid.UUID `json:"user_id"`
		Role           string    `json:"role"`
		SpendingLimit  int64     `json:"spending_limit"`
		SpentThisMonth int64     `json:"spent_this_month"`
		IsApproved     bool      `json:"is_approved"`
		FullName       string    `json:"full_name"`
		Phone          string    `json:"phone"`
		Email          string    `json:"email"`
		CreatedAt      time.Time `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT fm.id, fm.user_id, COALESCE(fm.role, 'adult') AS role,
		       COALESCE(fm.spending_limit, 0) AS spending_limit,
		       COALESCE(fm.spent_this_month, 0) AS spent_this_month,
		       COALESCE(fm.is_approved, false) AS is_approved,
		       COALESCE(u.full_name, 'Member') AS full_name,
		       COALESCE(u.phone, '') AS phone,
		       COALESCE(u.email, '') AS email,
		       fm.created_at
		FROM family_members fm
		JOIN users u ON u.id = fm.user_id
		WHERE fm.family_id = ?
		ORDER BY fm.created_at ASC`, acct.ID,
	).Scan(&members)

	memList := make([]map[string]interface{}, 0, len(members))
	for _, m := range members {
		memList = append(memList, map[string]interface{}{
			"id":                 m.ID,
			"user_id":            m.UserID,
			"role":               m.Role,
			"spending_limit_bdt": float64(m.SpendingLimit) / 100.0,
			"spent_bdt":          float64(m.SpentThisMonth) / 100.0,
			"is_approved":        m.IsApproved,
			"full_name":          m.FullName,
			"phone":              m.Phone,
			"email":              m.Email,
			"is_me":              m.UserID == uid,
		})
	}

	response.Success(w, http.StatusOK, "Family account", map[string]interface{}{
		"id":                 acct.ID,
		"owner_id":           acct.OwnerID,
		"is_owner":           acct.OwnerID == uid,
		"name":               acct.Name,
		"monthly_budget_bdt": float64(acct.MonthlyBudget) / 100.0,
		"members":            memList,
		"created_at":         acct.CreatedAt,
	})
}

func (h *Handler) UpsertFamilyAccount(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name             string  `json:"name"`
		MonthlyBudgetBDT float64 `json:"monthly_budget_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Family name is required")
		return
	}
	if req.MonthlyBudgetBDT < 0 {
		req.MonthlyBudgetBDT = 10000
	}
	budgetPaisa := int64(math.Round(req.MonthlyBudgetBDT * 100))

	var existing struct {
		ID uuid.UUID
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM family_accounts WHERE owner_id = ? LIMIT 1`, uid).Scan(&existing)
	if existing.ID != uuid.Nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE family_accounts SET name = ?, monthly_budget = ? WHERE id = ?`,
			strings.TrimSpace(req.Name), budgetPaisa, existing.ID)
		response.Success(w, http.StatusOK, "Family account updated", map[string]interface{}{"id": existing.ID})
		return
	}
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO family_accounts (id, owner_id, name, monthly_budget) VALUES (?, ?, ?, ?)`,
		newID, uid, strings.TrimSpace(req.Name), budgetPaisa,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Family account created", map[string]interface{}{"id": newID})
}

func (h *Handler) AddFamilyMember(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Identifier       string  `json:"identifier"` // phone or email
		Role             string  `json:"role"`       // adult | teen | child
		SpendingLimitBDT float64 `json:"spending_limit_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Identifier) == "" {
		response.Error(w, http.StatusBadRequest, "Member phone or email required")
		return
	}
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role != "adult" && role != "teen" && role != "child" {
		role = "adult"
	}
	limitPaisa := int64(math.Round(math.Max(0, req.SpendingLimitBDT) * 100))
	ident := strings.TrimSpace(req.Identifier)

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var fam struct {
			ID uuid.UUID
		}
		if err := tx.Raw(`SELECT id FROM family_accounts WHERE owner_id = ? LIMIT 1`, uid).Scan(&fam).Error; err != nil || fam.ID == uuid.Nil {
			return fmt.Errorf("আগে একটি ফ্যামিলি অ্যাকাউন্ট তৈরি করুন")
		}
		famID := fam.ID
		var target struct {
			ID       uuid.UUID
			FullName string
		}
		if err := tx.Raw(`SELECT id, full_name FROM users WHERE phone = ? OR LOWER(email) = LOWER(?) LIMIT 1`, ident, ident).Scan(&target).Error; err != nil || target.ID == uuid.Nil {
			return fmt.Errorf("এই ফোন/ইমেইলে কোনো KAZI অ্যাকাউন্ট পাওয়া যায়নি")
		}
		if target.ID == uid {
			return fmt.Errorf("নিজেকে আলাদা মেম্বার হিসেবে যোগ করার প্রয়োজন নেই")
		}
		var dup int64
		_ = tx.Raw(`SELECT COUNT(*) FROM family_members WHERE family_id = ? AND user_id = ?`, famID, target.ID).Scan(&dup)
		if dup > 0 {
			return fmt.Errorf("এই সদস্য ইতিমধ্যে ফ্যামিলিতে যুক্ত আছেন")
		}
		autoApproved := role == "adult"
		return tx.Exec(`
			INSERT INTO family_members (id, family_id, user_id, role, spending_limit, spent_this_month, is_approved)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, 0, ?)`,
			famID, target.ID, role, limitPaisa, autoApproved,
		).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Family member added", nil)
}

func (h *Handler) UpdateFamilyMember(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	memID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid member ID")
		return
	}
	var req struct {
		Role             string  `json:"role"`
		SpendingLimitBDT float64 `json:"spending_limit_bdt"`
		IsApproved       bool    `json:"is_approved"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role != "adult" && role != "teen" && role != "child" {
		role = "adult"
	}
	limitPaisa := int64(math.Round(math.Max(0, req.SpendingLimitBDT) * 100))

	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE family_members fm SET role = ?, spending_limit = ?, is_approved = ?
		FROM family_accounts fa
		WHERE fm.family_id = fa.id AND fm.id = ? AND fa.owner_id = ?`,
		role, limitPaisa, req.IsApproved, memID, uid,
	)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Member not found or permission denied")
		return
	}
	response.Success(w, http.StatusOK, "Family member updated", nil)
}

func (h *Handler) RemoveFamilyMember(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	memID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid member ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		DELETE FROM family_members fm
		USING family_accounts fa
		WHERE fm.family_id = fa.id AND fm.id = ? AND fa.owner_id = ?`, memID, uid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Member not found")
		return
	}
	response.Success(w, http.StatusOK, "Family member removed", nil)
}

// ── KYC Verification Vault ───────────────────────────────────────────

func (h *Handler) GetMyKYC(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID              uuid.UUID  `json:"id"`
		DocumentType    string     `json:"document_type"`
		DocumentNumber  string     `json:"document_number"`
		DocumentURL     string     `json:"document_url"`
		SelfieURL       *string    `json:"selfie_url"`
		Status          string     `json:"status"`
		RejectionReason *string    `json:"rejection_reason"`
		VerifiedAt      *time.Time `json:"verified_at"`
		CreatedAt       time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, document_type, COALESCE(document_number, '') AS document_number, COALESCE(document_url, '') AS document_url,
		       selfie_url, status, rejection_reason, verified_at, created_at
		FROM kyc_verifications WHERE user_id = ? ORDER BY created_at DESC LIMIT 10`, uid,
	).Scan(&rows)
	response.Success(w, http.StatusOK, "My KYC submissions", rows)
}

func (h *Handler) SubmitKYC(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		DocumentType   string `json:"document_type"` // nid | passport | driving_license | trade_license | tin
		DocumentNumber string `json:"document_number"`
		DocumentURL    string `json:"document_url"`
		SelfieURL      string `json:"selfie_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	docType := strings.ToLower(strings.TrimSpace(req.DocumentType))
	switch docType {
	case "nid", "passport", "driving_license", "trade_license", "tin":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid document type")
		return
	}
	if strings.TrimSpace(req.DocumentNumber) == "" || strings.TrimSpace(req.DocumentURL) == "" {
		response.Error(w, http.StatusBadRequest, "Document number and document image are required")
		return
	}
	var existingPending int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM kyc_verifications WHERE user_id = ? AND document_type = ? AND status IN ('pending','verified')`, uid, docType).Scan(&existingPending)
	if existingPending > 0 {
		response.Error(w, http.StatusConflict, "এই ডকুমেন্ট ইতিমধ্যে ভেরিফায়েড অথবা রিভিউয়ের অপেক্ষায় রয়েছে")
		return
	}

	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO kyc_verifications (id, user_id, document_type, document_number, document_url, selfie_url, status)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), 'pending')`,
		id, uid, docType, strings.TrimSpace(req.DocumentNumber), strings.TrimSpace(req.DocumentURL), strings.TrimSpace(req.SelfieURL),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "KYC submitted for verification", map[string]interface{}{"id": id, "status": "pending"})
}

func (h *Handler) AdminListKYC(w http.ResponseWriter, r *http.Request) {
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	sql := `
		SELECT k.id, k.user_id, k.document_type, COALESCE(k.document_number, '') AS document_number,
		       COALESCE(k.document_url, '') AS document_url, k.selfie_url, k.status,
		       k.rejection_reason, k.verified_at, k.created_at,
		       COALESCE(u.full_name, 'User') AS user_name,
		       COALESCE(u.phone, '') AS user_phone,
		       COALESCE(u.role, 'customer') AS user_role
		FROM kyc_verifications k
		JOIN users u ON u.id = k.user_id
		WHERE 1=1`
	args := []interface{}{}
	if status != "" && status != "all" {
		sql += ` AND k.status = ?`
		args = append(args, status)
	}
	if q != "" {
		like := "%" + q + "%"
		sql += ` AND (COALESCE(u.full_name,'') ILIKE ? OR COALESCE(u.phone,'') ILIKE ? OR COALESCE(k.document_number,'') ILIKE ?)`
		args = append(args, like, like, like)
	}
	sql += ` ORDER BY CASE WHEN k.status = 'pending' THEN 0 ELSE 1 END, k.created_at DESC LIMIT 150`

	var rows []struct {
		ID              uuid.UUID  `json:"id"`
		UserID          uuid.UUID  `json:"user_id"`
		DocumentType    string     `json:"document_type"`
		DocumentNumber  string     `json:"document_number"`
		DocumentURL     string     `json:"document_url"`
		SelfieURL       *string    `json:"selfie_url"`
		Status          string     `json:"status"`
		RejectionReason *string    `json:"rejection_reason"`
		VerifiedAt      *time.Time `json:"verified_at"`
		CreatedAt       time.Time  `json:"created_at"`
		UserName        string     `json:"user_name"`
		UserPhone       string     `json:"user_phone"`
		UserRole        string     `json:"user_role"`
	}
	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "KYC verifications", rows)
}

func (h *Handler) AdminReviewKYC(w http.ResponseWriter, r *http.Request) {
	adminID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid KYC ID")
		return
	}
	var req struct {
		Status          string `json:"status"` // verified | rejected
		RejectionReason string `json:"rejection_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.Status))
	if target != "verified" && target != "rejected" {
		response.Error(w, http.StatusBadRequest, "Status must be 'verified' or 'rejected'")
		return
	}
	if target == "rejected" && strings.TrimSpace(req.RejectionReason) == "" {
		response.Error(w, http.StatusBadRequest, "Rejection reason is required")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE kyc_verifications
		SET status = ?,
		    verified_by = ?,
		    rejection_reason = CASE WHEN ? = 'rejected' THEN ? ELSE NULL END,
		    verified_at = CASE WHEN ? = 'verified' THEN now() ELSE verified_at END
		WHERE id = ?`,
		target, adminID, target, strings.TrimSpace(req.RejectionReason), target, id,
	)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "KYC record not found")
		return
	}
	h.writeAudit(r, "review_kyc", "kyc_verifications", id.String(), req)
	response.Success(w, http.StatusOK, "KYC review saved", nil)
}
