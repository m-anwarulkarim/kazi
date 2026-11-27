package order

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kazi/delivery-platform/internal/models"
)

func TestMerchantCannotSkipToDelivered(t *testing.T) {
	for _, from := range []string{StatusPending, StatusConfirmed, StatusPreparing, StatusReady, StatusPickedUp, StatusOnTheWay} {
		for _, hasRider := range []bool{true, false} {
			if err := validateStatusTransition(actorMerchant, from, StatusDelivered, hasRider); err == nil {
				t.Fatalf("merchant must never reach delivered (from=%s rider=%v)", from, hasRider)
			}
			if err := validateStatusTransition(actorMerchant, from, StatusOnTheWay, hasRider); err == nil {
				t.Fatalf("merchant must never set on_the_way (from=%s)", from)
			}
		}
	}
}

func TestMerchantHappyPathAndHandover(t *testing.T) {
	steps := [][2]string{
		{StatusPending, StatusConfirmed}, {StatusConfirmed, StatusPreparing}, {StatusPreparing, StatusReady},
		{StatusPending, StatusCancelled}, {StatusPreparing, StatusCancelled},
	}
	for _, st := range steps {
		if err := validateStatusTransition(actorMerchant, st[0], st[1], false); err != nil {
			t.Fatalf("%s->%s should be allowed: %v", st[0], st[1], err)
		}
	}
	if err := validateStatusTransition(actorMerchant, StatusReady, StatusPickedUp, false); err == nil {
		t.Fatal("handover without an assigned rider must be refused")
	}
	if err := validateStatusTransition(actorMerchant, StatusReady, StatusPickedUp, true); err != nil {
		t.Fatalf("handover with rider should be allowed: %v", err)
	}
}

func TestRiderCannotBypassPinOrOtp(t *testing.T) {
	if err := validateStatusTransition(actorDriver, StatusReady, StatusPickedUp, true); err == nil {
		t.Fatal("rider pickup needs the handover PIN endpoint")
	}
	if err := validateStatusTransition(actorDriver, StatusOnTheWay, StatusDelivered, true); err == nil {
		t.Fatal("rider delivery needs the OTP endpoint")
	}
	if err := validateStatusTransition(actorDriver, StatusPickedUp, StatusOnTheWay, true); err != nil {
		t.Fatalf("picked_up -> on_the_way should be allowed: %v", err)
	}
}

func TestToOrderResponseMapsArrivalAndETARange(t *testing.T) {
	eta := 22
	meta, _ := json.Marshal(OrderMetadata{
		HandoverPIN:           "482913",
		DeliveryOTP:           "7294",
		ArrivedAtRestaurantAt: "2026-11-27T12:00:00Z",
	})
	o := &models.Order{
		ID:                    uuid.New(),
		UserID:                uuid.New(),
		MerchantID:            uuid.New(),
		OrderNumber:           "ORD-1234",
		Status:                StatusPickedUp,
		OrderType:             OrderTypeDelivery,
		DropoffMode:           DropoffLeaveAtDoor,
		EstimatedDeliveryTime: &eta,
		Metadata:              models.JSON(meta),
		CreatedAt:             time.Now().UTC(),
	}
	resp := ToOrderResponse(o)
	if resp.ArrivedAtRestaurantAt == nil || *resp.ArrivedAtRestaurantAt != "2026-11-27T12:00:00Z" {
		t.Fatalf("expected ArrivedAtRestaurantAt mapped, got %v", resp.ArrivedAtRestaurantAt)
	}
	if resp.EstimatedDeliveryMin == nil || *resp.EstimatedDeliveryMin != 20 || resp.EstimatedDeliveryMax == nil || *resp.EstimatedDeliveryMax != 27 {
		t.Fatalf("expected ETA range 20-27, got min=%v max=%v", resp.EstimatedDeliveryMin, resp.EstimatedDeliveryMax)
	}
	if resp.DropoffMode != DropoffLeaveAtDoor {
		t.Fatalf("expected dropoff_mode leave_at_door, got %s", resp.DropoffMode)
	}
}

func TestAdminOverrideRules(t *testing.T) {
	if err := validateStatusTransition(actorAdmin, StatusConfirmed, StatusDelivered, true); err == nil {
		t.Fatal("admin cannot skip straight to delivered from confirmed")
	}
	if err := validateStatusTransition(actorAdmin, StatusOnTheWay, StatusDelivered, false); err == nil {
		t.Fatal("admin delivery still needs an assigned rider")
	}
	if err := validateStatusTransition(actorAdmin, StatusOnTheWay, StatusDelivered, true); err != nil {
		t.Fatalf("admin delivery with rider should work: %v", err)
	}
	if err := validateStatusTransition(actorAdmin, StatusDelivered, StatusRefunded, true); err != nil {
		t.Fatalf("delivered -> refunded should work for admin: %v", err)
	}
}

func TestFinalOrdersAreFrozen(t *testing.T) {
	for _, actor := range []statusActor{actorAdmin, actorMerchant, actorDriver} {
		for _, from := range []string{StatusCancelled, StatusRefunded} {
			if err := validateStatusTransition(actor, from, StatusPreparing, true); err == nil {
				t.Fatalf("%s must not reopen %s", actorNames[actor], from)
			}
		}
	}
	if err := validateStatusTransition(actorMerchant, StatusPreparing, StatusPreparing, true); err == nil {
		t.Fatal("same-status transition must be rejected")
	}
	var te *TransitionError
	err := validateStatusTransition(actorMerchant, StatusPending, StatusDelivered, true)
	if !errors.As(err, &te) || !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected TransitionError, got %v", err)
	}
	if status, _ := OrderErrorStatus(err); status != http.StatusConflict {
		t.Fatalf("transition errors map to 409, got %d", status)
	}
}

func TestTerminalGuard(t *testing.T) {
	cases := []struct {
		from, to string
		blocked  bool
	}{
		{StatusCancelled, StatusConfirmed, true},
		{StatusRefunded, StatusDelivered, true},
		{StatusDelivered, StatusCancelled, true},
		{StatusDelivered, StatusRefunded, false},
		{StatusPending, StatusPending, true},
		{StatusPending, StatusConfirmed, false},
	}
	for _, c := range cases {
		if got := isTerminalTransitionBlocked(c.from, c.to); got != c.blocked {
			t.Fatalf("%s->%s blocked=%v want %v", c.from, c.to, got, c.blocked)
		}
	}
}

func baseReq() *CreateOrderRequest {
	p1, p2, a1 := uuid.New(), uuid.New(), uuid.New()
	return &CreateOrderRequest{
		MerchantID:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		PaymentMethod: "cod",
		DeliveryLat:   23.7461,
		DeliveryLng:   90.3742,
		CouponCode:    "save10",
		Items: []OrderItemRequest{
			{ProductID: p1, Quantity: 2, Addons: []OrderItemAddonRequest{{AddonID: a1}}},
			{ProductID: p2, Quantity: 1},
		},
	}
}

func TestFingerprintStableAndSensitive(t *testing.T) {
	cust := uuid.New()
	a := baseReq()
	b := *a
	b.Items = []OrderItemRequest{a.Items[1], a.Items[0]}
	if orderFingerprint(cust, a, "cod") != orderFingerprint(cust, &b, "COD") {
		t.Fatal("item order and payment-method case must not change the fingerprint")
	}
	c := *a
	c.Items = append([]OrderItemRequest{}, a.Items...)
	c.Items[0].Quantity = 3
	if orderFingerprint(cust, a, "cod") == orderFingerprint(cust, &c, "cod") {
		t.Fatal("different quantity must change the fingerprint")
	}
	if orderFingerprint(cust, a, "cod") == orderFingerprint(uuid.New(), a, "cod") {
		t.Fatal("different customer must change the fingerprint")
	}
	d := *a
	d.DeliveryLat = 23.80
	if orderFingerprint(cust, a, "cod") == orderFingerprint(cust, &d, "cod") {
		t.Fatal("different drop-off must change the fingerprint")
	}
}

func TestDeliveryDistanceAndCoordinates(t *testing.T) {
	if d := distanceKm(23.7461, 90.3742, 26.1044, 88.8354); d < 280 || d > 340 {
		t.Fatalf("Dhanmondi->Domar should be ~300 km, got %.1f", d)
	}
	if d := distanceKm(23.7461, 90.3742, 23.7512, 90.3742); d > 1 {
		t.Fatalf("nearby points should be under 1 km, got %.2f", d)
	}
	if validCoordinate(0, 0) || validCoordinate(95, 10) || validCoordinate(10, 200) {
		t.Fatal("invalid coordinates accepted")
	}
	if !validCoordinate(23.7, 90.4) {
		t.Fatal("valid coordinate rejected")
	}
	err := error(&DeliveryRangeError{DistanceKm: 300, MaxKm: 15})
	if status, _ := OrderErrorStatus(err); status != http.StatusUnprocessableEntity {
		t.Fatalf("range errors map to 422, got %d", status)
	}
}

func TestCheckoutErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{&InsufficientWalletError{Needed: 50000, Balance: 100}, http.StatusPaymentRequired},
		{fmt.Errorf("failed to save order: %w", ErrNoWallet), http.StatusPaymentRequired},
		{ErrTooManyOpenOrders, http.StatusConflict},
		{fmt.Errorf("failed to create review: %w", ErrReviewExists), http.StatusConflict},
		{&pgconn.PgError{Code: "23505", ConstraintName: "orders_pkey"}, http.StatusConflict},
		{fmt.Errorf("failed to create order item: %w", &pgconn.PgError{Code: "23503", ConstraintName: "order_items_product_id_fkey"}), http.StatusUnprocessableEntity},
		{errors.New("ERROR: insert failed (SQLSTATE 23505)"), http.StatusConflict},
		{errors.New("failed to save order: connection reset"), http.StatusInternalServerError},
		{errors.New("minimum order amount is 100"), http.StatusBadRequest},
	}
	for _, c := range cases {
		status, msg := OrderErrorStatus(c.err)
		if status != c.want {
			t.Fatalf("%v -> %d, want %d", c.err, status, c.want)
		}
		raw := strings.Contains(c.err.Error(), "SQLSTATE") || strings.HasPrefix(c.err.Error(), "failed to ")
		if raw && msg == c.err.Error() {
			t.Fatalf("raw message leaked for %v: %q", c.err, msg)
		}
	}
}

func TestReviewValidation(t *testing.T) {
	if errs := validateReviewRequest(&CreateReviewRequest{}); errs["order_id"] == "" || errs["store_rating"] == "" {
		t.Fatalf("empty review must report order_id and store_rating, got %v", errs)
	}
	if errs := validateReviewRequest(&CreateReviewRequest{OrderID: uuid.New(), StoreRating: 6}); errs["store_rating"] == "" {
		t.Fatal("rating 6 must be rejected")
	}
	if errs := validateReviewRequest(&CreateReviewRequest{OrderID: uuid.New(), StoreRating: 5, RiderRating: 9}); errs["rider_rating"] == "" {
		t.Fatal("rider rating 9 must be rejected")
	}
	long := make([]rune, 1001)
	for i := range long {
		long[i] = 'ক'
	}
	if errs := validateReviewRequest(&CreateReviewRequest{OrderID: uuid.New(), StoreRating: 5, Comment: string(long)}); errs["comment"] == "" {
		t.Fatal("over-long comment must be rejected")
	}
	if errs := validateReviewRequest(&CreateReviewRequest{OrderID: uuid.New(), StoreRating: 4, Comment: "ভালো খাবার"}); len(errs) != 0 {
		t.Fatalf("valid review rejected: %v", errs)
	}
}

func TestDuplicateOrderErrorIsTyped(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &DuplicateOrderError{})
	var dup *DuplicateOrderError
	if !errors.As(err, &dup) || !isTypedCheckoutError(err) {
		t.Fatal("duplicate error must be detectable and kept unwrapped by CreateOrder")
	}
}
