package validator

import "testing"

func TestSnake(t *testing.T) {
	cases := map[string]string{
		"OrderID":       "order_id",
		"RestaurantID":  "restaurant_id",
		"UnitPrice":     "unit_price",
		"Email":         "email",
		"HTTPStatus":    "http_status",
		"RiderUserID2":  "rider_user_id2",
		"MerchantIDStr": "merchant_id_str",
	}
	for in, want := range cases {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
}
