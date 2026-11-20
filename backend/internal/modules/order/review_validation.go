package order

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

const maxReviewCommentRunes = 1000

// validateReviewRequest returns a field -> message map (empty when valid) so the client gets
// precise, bilingual errors instead of a generic failure or a raw database error.
func validateReviewRequest(req *CreateReviewRequest) map[string]string {
	errs := map[string]string{}
	if req.OrderID == uuid.Nil {
		errs["order_id"] = "অর্ডার আইডি দিন | order_id is required"
	}
	if req.StoreRating < 1 || req.StoreRating > 5 {
		errs["store_rating"] = "রেটিং ১ থেকে ৫ এর মধ্যে হতে হবে | store_rating is required and must be between 1 and 5"
	}
	if req.RiderRating != 0 && (req.RiderRating < 1 || req.RiderRating > 5) {
		errs["rider_rating"] = "রাইডার রেটিং ১ থেকে ৫ এর মধ্যে হতে হবে | rider_rating must be between 1 and 5"
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.Comment)) > maxReviewCommentRunes {
		errs["comment"] = "মন্তব্য সর্বোচ্চ ১০০০ অক্ষর | comment must be at most 1000 characters"
	}
	return errs
}
