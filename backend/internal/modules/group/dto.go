package group

import "github.com/google/uuid"

type CreateGroupRequest struct {
	Name         string  `json:"name" validate:"required"`
	Type         string  `json:"type" validate:"required,oneof=family corporate"`
	BudgetLimit  float64 `json:"budget_limit,omitempty"`
	BillingCycle string  `json:"billing_cycle,omitempty"`
}

type AddMemberRequest struct {
	UserID        uuid.UUID `json:"user_id" validate:"required"`
	Role          string    `json:"role,omitempty"`
	SpendingLimit float64   `json:"spending_limit,omitempty"`
}

type SetMemberLimitRequest struct {
	SpendingLimit float64 `json:"spending_limit" validate:"required,min=0"`
}

type GroupDashboard struct {
	Group        *GroupAccount `json:"group"`
	TotalSpent   int64         `json:"total_spent"`
	MemberCount  int           `json:"member_count"`
	BudgetUsed   float64       `json:"budget_used_percent"`
}
