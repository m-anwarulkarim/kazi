// Maps an order's vertical/service to the badge, icon, pickup-point label, ready-status copy,
// and pickup-arrival checks a rider should see. Built so the rider UI never hardcodes
// "restaurant" / "food is ready" / prep-time copy for a grocery, pharmacy, retail or parcel
// delivery -- each vertical gets its own, correct wording, while unrecognized/missing data
// safely falls back to the original food-forward copy (so existing food orders look unchanged).
import { UtensilsCrossed, ShoppingBag, Pill, Package, Car, type Icon } from 'lucide-svelte';
import { t } from '$lib/i18n/index.svelte.js';

export type VerticalSlug =
	| 'food_delivery'
	| 'grocery_retail'
	| 'pharmacy_health'
	| 'parcel_courier'
	| 'rides_mobility';

export interface VerticalDeliveryConfig {
	slug: VerticalSlug;
	icon: typeof Icon;
	/** Short badge label shown on job cards / filter chips. */
	badgeLabel: string;
	/** Label for the pickup location (merchant/store/pharmacy/sender). */
	pickupLabel: string;
	/** What to call the thing being delivered (an order, a package, a ride). */
	itemLabel: string;
	/** Copy shown once the merchant/sender has confirmed it's ready for pickup. */
	readyStatusText: string;
	/** Label for the "Prep time" / "Pickup window" field on job cards. */
	prepTimeLabel: string;
	/** Whether this vertical has a kitchen-style prep time at all (only food really does). */
	hasPrepTime: boolean;
}

// Raw i18n keys/literals per vertical -- resolved through t() at call time (not at module load)
// so labels stay correct if the rider switches language after this module has loaded.
interface RawConfig {
	slug: VerticalSlug;
	icon: typeof Icon;
	badgeKey: string;
	pickupKey: string;
	itemLabel: string; // a couple of these have no good bare i18n key yet; see comment below.
	readyKey: string;
	prepTimeKey: string;
	hasPrepTime: boolean;
}

const RAW_CONFIGS: Record<VerticalSlug, RawConfig> = {
	food_delivery: {
		slug: 'food_delivery',
		icon: UtensilsCrossed,
		badgeKey: 'food',
		pickupKey: 'restaurant_pickup',
		itemLabel: '', // resolved via t('order') below
		readyKey: 'ui_arrived_food_is_ready_for_pickup',
		prepTimeKey: 'ui_prep',
		hasPrepTime: true
	},
	grocery_retail: {
		slug: 'grocery_retail',
		icon: ShoppingBag,
		badgeKey: 'grocery',
		pickupKey: 'ui_store_pickup',
		itemLabel: '',
		readyKey: 'ui_arrived_order_is_ready_for_pickup',
		prepTimeKey: 'ui_pickup_window',
		hasPrepTime: false
	},
	pharmacy_health: {
		slug: 'pharmacy_health',
		icon: Pill,
		badgeKey: 'pharmacy',
		pickupKey: 'ui_pharmacy_pickup',
		itemLabel: '',
		readyKey: 'ui_arrived_order_is_ready_for_pickup',
		prepTimeKey: 'ui_pickup_window',
		hasPrepTime: false
	},
	parcel_courier: {
		slug: 'parcel_courier',
		icon: Package,
		badgeKey: 'parcel_label',
		pickupKey: 'ui_sender_pickup',
		// `ui_parcel` is templated ("Parcel #{p0}"), not a bare label, so this vertical uses a
		// plain literal here rather than risking an unreplaced "{p0}" showing in the UI.
		itemLabel: 'Parcel',
		readyKey: 'ui_arrived_parcel_is_ready_for_pickup',
		prepTimeKey: 'ui_pickup_window',
		hasPrepTime: false
	},
	rides_mobility: {
		slug: 'rides_mobility',
		icon: Car,
		badgeKey: 'ui_ride',
		pickupKey: 'ui_passenger_pickup',
		itemLabel: '',
		readyKey: 'ui_passenger_is_ready',
		prepTimeKey: 'ui_pickup_window',
		hasPrepTime: false
	}
};

/** Same config, keyed by the leaf *service* slug (restaurant, pharmacy, grocery, ...) seeded alongside verticals. */
const SERVICE_TO_VERTICAL: Record<string, VerticalSlug> = {
	restaurant: 'food_delivery',
	cloud_kitchen: 'food_delivery',
	bakery: 'food_delivery',
	grocery: 'grocery_retail',
	supermarket: 'grocery_retail',
	fashion: 'grocery_retail',
	electronics: 'grocery_retail',
	pharmacy: 'pharmacy_health',
	ride: 'rides_mobility',
	parcel: 'parcel_courier'
};

function resolve(raw: RawConfig): VerticalDeliveryConfig {
	return {
		slug: raw.slug,
		icon: raw.icon,
		badgeLabel: t(raw.badgeKey),
		pickupLabel: t(raw.pickupKey),
		itemLabel: raw.itemLabel || t('order'),
		readyStatusText: t(raw.readyKey),
		prepTimeLabel: t(raw.prepTimeKey),
		hasPrepTime: raw.hasPrepTime
	};
}

/**
 * Resolves the right vertical config for an order. Accepts whatever the order response gives us
 * -- a top-level `vertical_slug`, a nested `vertical.slug`, or a leaf `service_slug` -- and falls
 * back to `food_delivery` (the original, pre-multi-vertical behavior) when none of those are
 * present, so older orders/responses that predate this field keep showing the same copy as
 * before this helper existed. Labels are resolved fresh on every call (not cached), so they stay
 * correct if the rider switches language mid-session.
 */
export function getVerticalConfig(order: {
	vertical_slug?: string | null;
	vertical?: { slug?: string | null } | null;
	service_slug?: string | null;
} | null | undefined): VerticalDeliveryConfig {
	const raw = order?.vertical_slug || order?.vertical?.slug || '';
	if (raw && raw in RAW_CONFIGS) {
		return resolve(RAW_CONFIGS[raw as VerticalSlug]);
	}
	const fromService = order?.service_slug ? SERVICE_TO_VERTICAL[order.service_slug] : undefined;
	if (fromService) {
		return resolve(RAW_CONFIGS[fromService]);
	}
	return resolve(RAW_CONFIGS.food_delivery);
}

export function isFoodVertical(order: Parameters<typeof getVerticalConfig>[0]): boolean {
	return getVerticalConfig(order).slug === 'food_delivery';
}
