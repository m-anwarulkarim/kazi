package referral

type ApplyReferralRequest struct {
	Code string `json:"code" validate:"required"`
}

type ReferralStats struct {
	TotalReferrals     int `json:"total_referrals"`
	CompletedReferrals int `json:"completed_referrals"`
	TotalPointsEarned  int `json:"total_points_earned"`
}
