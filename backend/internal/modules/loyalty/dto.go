package loyalty

import "github.com/google/uuid"

type EarnPointsRequest struct {
	Points      int    `json:"points" validate:"required,min=1"`
	Reason      string `json:"reason" validate:"required"`
	ReferenceID string `json:"reference_id,omitempty"`
}

type RedeemPointsRequest struct {
	Points int `json:"points" validate:"required,min=1"`
}

type LoyaltyAccountResponse struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	TotalPoints     int       `json:"total_points"`
	AvailablePoints int       `json:"available_points"`
	LifetimePoints  int       `json:"lifetime_points"`
	TierName        string    `json:"tier_name,omitempty"`
}

type ChallengeResponse struct {
	ID           uuid.UUID `json:"id"`
	Title        string    `json:"title"`
	TitleBn      string    `json:"title_bn,omitempty"`
	Description  string    `json:"description,omitempty"`
	TargetValue  int       `json:"target_value"`
	RewardPoints int       `json:"reward_points"`
	CurrentValue int       `json:"current_value"`
	IsCompleted  bool      `json:"is_completed"`
	EndsAt       string    `json:"ends_at,omitempty"`
}
