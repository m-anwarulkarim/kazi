package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"gorm.io/gorm"
)

type mockApprovalRepo struct {
	AdminRepository
	requests map[uuid.UUID]*ApprovalRequest
	votes    map[uuid.UUID][]ApprovalVote
}

func newMockApprovalRepo() *mockApprovalRepo {
	return &mockApprovalRepo{
		requests: make(map[uuid.UUID]*ApprovalRequest),
		votes:    make(map[uuid.UUID][]ApprovalVote),
	}
}

func (m *mockApprovalRepo) GetDB() *gorm.DB { return nil }

func (m *mockApprovalRepo) CreateApprovalRequest(_ context.Context, req *ApprovalRequest) error {
	if req.ID == uuid.Nil {
		req.ID = uuid.New()
	}
	cp := *req
	m.requests[req.ID] = &cp
	return nil
}

func (m *mockApprovalRepo) GetApprovalRequestByID(_ context.Context, id uuid.UUID) (*ApprovalRequest, error) {
	req, ok := m.requests[id]
	if !ok {
		return nil, ErrApprovalNotFound
	}
	cp := *req
	cp.Votes = append([]ApprovalVote(nil), m.votes[id]...)
	return &cp, nil
}

func (m *mockApprovalRepo) CastApprovalVote(_ context.Context, vote *ApprovalVote) (*ApprovalRequest, error) {
	req, ok := m.requests[vote.RequestID]
	if !ok {
		return nil, ErrApprovalNotFound
	}
	now := time.Now().UTC()
	if req.Status == "pending" && req.ExpiresAt != nil && req.ExpiresAt.Before(now) {
		req.Status = "expired"
		req.ResolvedAt = &now
		return nil, ErrApprovalNotPending
	}
	if req.Status != "pending" {
		return nil, ErrApprovalNotPending
	}
	if req.RequestedBy == vote.VoterID {
		return nil, ErrSelfApprovalForbidden
	}
	for _, existing := range m.votes[vote.RequestID] {
		if existing.VoterID == vote.VoterID {
			return nil, ErrDuplicateApprovalVote
		}
	}
	if vote.ID == uuid.Nil {
		vote.ID = uuid.New()
	}
	m.votes[vote.RequestID] = append(m.votes[vote.RequestID], *vote)
	if vote.Vote == "approve" {
		req.CurrentApprovals++
		if req.CurrentApprovals >= req.RequiredApprovals {
			req.Status = "approved"
			req.ResolvedAt = &now
		}
	} else {
		req.Status = "rejected"
		req.ResolvedAt = &now
	}
	return m.GetApprovalRequestByID(context.Background(), req.ID)
}

func (m *mockApprovalRepo) CancelApprovalRequest(_ context.Context, requestID, actorID uuid.UUID, isSuperAdmin bool) (*ApprovalRequest, error) {
	req, ok := m.requests[requestID]
	if !ok {
		return nil, ErrApprovalNotFound
	}
	if req.Status != "pending" {
		return nil, ErrApprovalNotPending
	}
	if req.RequestedBy != actorID && !isSuperAdmin {
		return nil, ErrApprovalCancelForbidden
	}
	now := time.Now().UTC()
	req.Status = "cancelled"
	req.ResolvedAt = &now
	return m.GetApprovalRequestByID(context.Background(), req.ID)
}

func (m *mockApprovalRepo) CreateActivity(_ context.Context, _ *ActivityLog) error { return nil }
func (m *mockApprovalRepo) GetUserDisplay(_ context.Context, _ uuid.UUID) (string, string) {
	return "Admin Tester", "admin"
}

func doVoteHTTP(t *testing.T, h *AdminHandler, reqID, voterID uuid.UUID, vote, comment string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(VoteApprovalRequest{Vote: vote, Comment: comment})
	r := httptest.NewRequest(http.MethodPost, "/approvals/"+reqID.String()+"/vote", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", reqID.String())
	ctx := context.WithValue(r.Context(), chi.RouteCtxKey, rctx)
	ctx = context.WithValue(ctx, middleware.UserIDKey, voterID)
	r = r.WithContext(ctx)
	w := httptest.NewRecorder()
	h.VoteApproval(w, r)
	return w
}

func TestApprovalMakerCheckerWorkflow(t *testing.T) {
	repo := newMockApprovalRepo()
	svc := &adminService{repo: repo}
	h := &AdminHandler{service: svc}

	makerID := uuid.New()
	checker1 := uuid.New()
	checker2 := uuid.New()

	ar, err := svc.CreateApprovalRequest(context.Background(), &CreateApprovalRequest{
		RequestType:       "payout_release",
		Title:             "Release weekly settlement payout",
		Description:       "Verified merchant payout batch",
		Amount:            150000,
		RequiredApprovals: 2,
	}, makerID, nil, "GBP")
	if err != nil {
		t.Fatalf("CreateApprovalRequest failed: %v", err)
	}
	if ar.CurrencyCode != "GBP" {
		t.Fatalf("expected currency GBP, got %s", ar.CurrencyCode)
	}

	// 1. Self-approval MUST fail with 403 Forbidden
	wSelf := doVoteHTTP(t, h, ar.ID, makerID, "approve", "trying self approve")
	if wSelf.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for self-approval, got %d (%s)", wSelf.Code, wSelf.Body.String())
	}

	// 2. First checker approves -> 200 OK, still pending (1/2)
	w1 := doVoteHTTP(t, h, ar.ID, checker1, "approve", "looks good")
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 for checker1 vote, got %d (%s)", w1.Code, w1.Body.String())
	}
	after1, _ := repo.GetApprovalRequestByID(context.Background(), ar.ID)
	if after1.Status != "pending" || after1.CurrentApprovals != 1 {
		t.Fatalf("expected pending 1/2, got %s %d/%d", after1.Status, after1.CurrentApprovals, after1.RequiredApprovals)
	}

	// 3. Duplicate vote by checker1 MUST fail with 409 Conflict
	wDup := doVoteHTTP(t, h, ar.ID, checker1, "approve", "second vote attempt")
	if wDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate vote, got %d (%s)", wDup.Code, wDup.Body.String())
	}

	// 4. Second checker approves -> 200 OK, transitions to approved (2/2) with ResolvedAt
	w2 := doVoteHTTP(t, h, ar.ID, checker2, "approve", "final sign-off")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 for checker2 vote, got %d (%s)", w2.Code, w2.Body.String())
	}
	after2, _ := repo.GetApprovalRequestByID(context.Background(), ar.ID)
	if after2.Status != "approved" || after2.CurrentApprovals != 2 || after2.ResolvedAt == nil {
		t.Fatalf("expected approved 2/2 with resolved_at, got status=%s count=%d resolved=%v", after2.Status, after2.CurrentApprovals, after2.ResolvedAt)
	}

	// 5. Voting on an already-approved request MUST fail with 409 Conflict
	wLate := doVoteHTTP(t, h, ar.ID, uuid.New(), "approve", "late vote")
	if wLate.Code != http.StatusConflict {
		t.Fatalf("expected 409 for vote on resolved request, got %d", wLate.Code)
	}
}

func TestApprovalCancelPermissions(t *testing.T) {
	repo := newMockApprovalRepo()
	svc := &adminService{repo: repo}

	makerID := uuid.New()
	otherAdmin := uuid.New()

	ar, err := svc.CreateApprovalRequest(context.Background(), &CreateApprovalRequest{
		RequestType:       "large_refund",
		Title:             "Refund duplicate charge",
		Amount:            50000,
		RequiredApprovals: 2,
	}, makerID, nil, "BDT")
	if err != nil {
		t.Fatalf("CreateApprovalRequest failed: %v", err)
	}

	// Non-maker regular admin cannot cancel
	if _, err := svc.CancelApprovalRequest(context.Background(), ar.ID, otherAdmin, false); err != ErrApprovalCancelForbidden {
		t.Fatalf("expected ErrApprovalCancelForbidden, got %v", err)
	}

	// Original maker can withdraw cleanly
	cancelled, err := svc.CancelApprovalRequest(context.Background(), ar.ID, makerID, false)
	if err != nil {
		t.Fatalf("expected maker cancel to succeed, got %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Fatalf("expected status cancelled, got %s", cancelled.Status)
	}
}
