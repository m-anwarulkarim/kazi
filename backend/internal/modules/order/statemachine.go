package order

import (
	"fmt"
	"strings"
)

type statusActor int

const (
	actorAdmin statusActor = iota
	actorMerchant
	actorDriver
)

var actorNames = map[statusActor]string{actorAdmin: "admin", actorMerchant: "merchant", actorDriver: "rider"}

// transitions each actor may perform through PUT /orders/{id}/status.
// Rider pickup (handover PIN) and delivery (customer OTP) are only possible through the
// logistics endpoints that verify those codes, so they are deliberately absent for riders.
var transitionRules = map[statusActor]map[string][]string{
	actorMerchant: {
		StatusPending:     {StatusConfirmed, StatusPreparing, StatusCancelled, StatusNegotiating},
		StatusNegotiating: {StatusConfirmed, StatusCancelled},
		StatusConfirmed:   {StatusPreparing, StatusCancelled},
		StatusPreparing:   {StatusReady, StatusCancelled},
		StatusReady:       {StatusPickedUp},
	},
	actorDriver: {
		StatusPickedUp: {StatusOnTheWay},
	},
	actorAdmin: {
		StatusPending:     {StatusConfirmed, StatusPreparing, StatusReady, StatusCancelled, StatusNegotiating},
		StatusNegotiating: {StatusConfirmed, StatusCancelled},
		StatusConfirmed:   {StatusPreparing, StatusReady, StatusPickedUp, StatusOnTheWay, StatusCancelled},
		StatusPreparing:   {StatusReady, StatusPickedUp, StatusOnTheWay, StatusCancelled},
		StatusReady:       {StatusPickedUp, StatusOnTheWay, StatusDelivered, StatusCancelled},
		StatusPickedUp:    {StatusOnTheWay, StatusDelivered, StatusCancelled},
		StatusOnTheWay:    {StatusDelivered, StatusCancelled},
		StatusDelivered:   {StatusRefunded},
	},
}

func needsRider(to string) bool {
	return to == StatusPickedUp || to == StatusOnTheWay || to == StatusDelivered
}

// orderFixRequiresRider reports whether an order of this type is fulfilled by a rider.
// pickup and dine_in orders are handed over at the counter, never by a rider.
func orderFixRequiresRider(orderType string) bool {
	switch strings.ToLower(strings.TrimSpace(orderType)) {
	case OrderTypePickup, OrderTypeDineIn:
		return false
	}
	return true
}

// orderFixAllowedTargets returns the targets an actor may move an order of the given type to.
// Rider-less orders skip the rider legs (picked_up / on_the_way) and complete straight from
// ready -> delivered ("collected") by the merchant or an admin.
func orderFixAllowedTargets(actor statusActor, orderType, from string) []string {
	base := transitionRules[actor][from]
	if orderFixRequiresRider(orderType) {
		return base
	}
	if actor == actorDriver {
		return nil
	}
	out := make([]string, 0, len(base)+1)
	for _, t := range base {
		if t == StatusPickedUp || t == StatusOnTheWay {
			continue
		}
		out = append(out, t)
	}
	if from == StatusReady && (actor == actorMerchant || actor == actorAdmin) {
		hasDelivered := false
		for _, t := range out {
			if t == StatusDelivered {
				hasDelivered = true
			}
		}
		if !hasDelivered {
			out = append(out, StatusDelivered)
		}
	}
	return out
}

// validateStatusTransition enforces the lifecycle of a rider-fulfilled (delivery) order.
func validateStatusTransition(actor statusActor, from, to string, hasRider bool) error {
	return validateStatusTransitionFor(actor, OrderTypeDelivery, from, to, hasRider)
}

// validateStatusTransitionFor enforces the order lifecycle for a given actor and order type.
func validateStatusTransitionFor(actor statusActor, orderType, from, to string, hasRider bool) error {
	riderOrder := orderFixRequiresRider(orderType)
	if from == to {
		return &TransitionError{From: from, To: to, Msg: fmt.Sprintf("অর্ডার ইতিমধ্যে %s অবস্থায় আছে | Order is already %s", from, from)}
	}
	if from == StatusCancelled || from == StatusRefunded {
		return &TransitionError{From: from, To: to, Msg: fmt.Sprintf("সম্পন্ন বা বাতিল অর্ডার আর পরিবর্তন করা যায় না (%s) | Order is final (%s) and cannot be changed", from, from)}
	}
	for _, allowed := range orderFixAllowedTargets(actor, orderType, from) {
		if allowed != to {
			continue
		}
		if riderOrder && needsRider(to) && !hasRider {
			return &TransitionError{From: from, To: to, Msg: "রাইডার নিয়োগ ছাড়া অর্ডার পিকআপ বা ডেলিভারি করা যায় না | Order cannot be picked up or delivered without an assigned rider"}
		}
		return nil
	}
	if actor == actorDriver && (to == StatusPickedUp || to == StatusDelivered) {
		return &TransitionError{From: from, To: to, Msg: "পিকআপে হ্যান্ডওভার পিন এবং ডেলিভারিতে কাস্টমার ওটিপি লাগবে, রাইডার অ্যাপের পিকআপ/ডেলিভারি অপশন ব্যবহার করুন | Pickup needs the handover PIN and delivery needs the customer OTP, use the rider app pickup/delivery action"}
	}
	return &TransitionError{From: from, To: to, Msg: fmt.Sprintf("%s এই অর্ডারকে %s থেকে %s এ নিতে পারে না | A %s cannot move this order from %s to %s", actorNames[actor], from, to, actorNames[actor], from, to)}
}

// isTerminalTransitionBlocked is the DB-level guard (applied under a row lock) that stops any
// actor, including admins, from reopening a finished order.
func isTerminalTransitionBlocked(from, to string) bool {
	if from == to {
		return true
	}
	switch from {
	case StatusCancelled, StatusRefunded:
		return true
	case StatusDelivered:
		return to != StatusRefunded
	}
	return false
}
