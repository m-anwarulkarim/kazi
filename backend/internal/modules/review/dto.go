package review

type CreateReviewRequest struct {
	OrderID    string   `json:"order_id" validate:"required,uuid"`
	MerchantID *string  `json:"merchant_id,omitempty" validate:"omitempty,uuid"`
	DriverID   *string  `json:"driver_id,omitempty" validate:"omitempty,uuid"`
	TargetType string   `json:"target_type" validate:"required,oneof=merchant driver"`
	Rating     float64  `json:"rating" validate:"required,min=1,max=5"`
	Comment    *string  `json:"comment,omitempty"`
	ImageURLs  []string `json:"image_urls,omitempty"`
}

type UpdateReviewRequest struct {
	Rating  *float64 `json:"rating,omitempty" validate:"omitempty,min=1,max=5"`
	Comment *string  `json:"comment,omitempty"`
}

type ReviewResponse struct {
	ID         string   `json:"id"`
	OrderID    string   `json:"order_id"`
	TargetType string   `json:"target_type"`
	TargetID   string   `json:"target_id"`
	Rating     float64  `json:"rating"`
	Comment    *string  `json:"comment,omitempty"`
	ImageURLs  []string `json:"image_urls,omitempty"`
	UserName   string   `json:"user_name"`
	UserAvatar string   `json:"user_avatar,omitempty"`
	IsVerified bool     `json:"is_verified"`
	Reply      *string  `json:"reply,omitempty"`
	CreatedAt  string   `json:"created_at"`
}

type ReviewSummary struct {
	AverageRating float64          `json:"average_rating"`
	TotalReviews  int64            `json:"total_reviews"`
	Distribution  map[int]int64    `json:"distribution"`
}
