/**
 * Automated verification test for Merchant Portal vertical adaptation.
 * Run: npx tsx src/lib/config/merchant-vertical-config.test.ts
 *  or: node --experimental-strip-types src/lib/config/merchant-vertical-config.test.ts
 */
import assert from 'node:assert/strict';
import {
	MERCHANT_VERTICAL_CONFIG,
	getMerchantVerticalConfig,
	pickVerticalText,
	resolveMerchantVertical,
	resolveMultiServicePaths,
	resolveSlugToVertical,
	type MerchantVerticalKey
} from './merchant-vertical-config.ts';

const FOOD_ONLY_REGEX = /\b(KDS|Kitchen|Cooking|Chef|Dish|Dishes|Allergens|Dine-In|Dine In|KOT)\b/i;

function collectStrings(obj: unknown, out: string[] = []): string[] {
	if (typeof obj === 'string') {
		out.push(obj);
	} else if (typeof obj === 'function') {
		// Call toast formatters with sample order number
		const res = (obj as (n: string) => unknown)('1042');
		if (typeof res === 'string') out.push(res);
	} else if (Array.isArray(obj)) {
		for (const item of obj) collectStrings(item, out);
	} else if (obj && typeof obj === 'object') {
		for (const [k, v] of Object.entries(obj)) {
			// Skip path keys (e.g. '/merchant/kds') — only inspect user-visible copy
			if (k === 'hiddenPaths' || k === 'extraPaths' || k === 'actionIconKey' || k === 'key') continue;
			collectStrings(v, out);
		}
	}
	return out;
}

let passed = 0;
function test(name: string, fn: () => void) {
	fn();
	passed++;
	console.log(`  PASS  ${name}`);
}

console.log('Running Merchant Vertical Config Verification...');

// 1. Slug resolution & alias coverage
test('Food aliases resolve to "food"', () => {
	for (const slug of ['food', 'food_delivery', 'restaurant', 'cloud_kitchen', 'bakery', 'cafe', 'fast_food']) {
		assert.equal(resolveSlugToVertical(slug), 'food', `Expected ${slug} -> food`);
	}
});

test('Grocery aliases resolve to "grocery_mart"', () => {
	for (const slug of ['grocery', 'grocery_mart', 'grocery_convenience', 'supermarket', 'mart', 'mini_mart', 'superstore', 'turbo_mart']) {
		assert.equal(resolveSlugToVertical(slug), 'grocery_mart', `Expected ${slug} -> grocery_mart`);
	}
});

test('Pharmacy aliases resolve to "pharmacy"', () => {
	for (const slug of ['pharmacy', 'pharmacy_health', 'medicine', 'medical', 'health', 'chemist']) {
		assert.equal(resolveSlugToVertical(slug), 'pharmacy', `Expected ${slug} -> pharmacy`);
	}
});

test('Retail aliases resolve to "retail"', () => {
	for (const slug of ['retail', 'retail_shopping', 'convenience', 'pound_store', 'fashion', 'electronics', 'beauty', 'books']) {
		assert.equal(resolveSlugToVertical(slug), 'retail', `Expected ${slug} -> retail`);
	}
});

test('Unknown / empty / future slugs safely default to "retail" (NEVER "food")', () => {
	for (const slug of ['', undefined, null, 'future_vertical_xyz', 'hardware_depot', 'florist_shop']) {
		assert.equal(resolveSlugToVertical(slug), 'retail', `Expected ${String(slug)} -> retail`);
		assert.equal(resolveMerchantVertical(slug, []), 'retail', `Expected ${String(slug)} -> retail`);
	}
});

// 2. Zero food-only keyword leakage on non-food verticals
for (const vKey of ['grocery_mart', 'pharmacy', 'retail'] as MerchantVerticalKey[]) {
	test(`ZERO food-only keywords in "${vKey}" user-visible labels, badges, actions & prompts`, () => {
		const cfg = MERCHANT_VERTICAL_CONFIG[vKey];
		const allStrings = collectStrings(cfg);
		const leaks = allStrings.filter((s) => FOOD_ONLY_REGEX.test(s));
		assert.deepEqual(leaks, [], `Found food-only keyword leaks in ${vKey}: ${JSON.stringify(leaks)}`);
		assert.notEqual(cfg.orderLabels.actionIconKey, 'cooking-pot', `${vKey} must not use cooking-pot icon`);
	});
}

// 3. Food vertical retains expected restaurant/KDS terminology
test('"food" vertical retains Live KDS, Kanban KDS, Start Cooking, KOT & cooking-pot icon', () => {
	const food = getMerchantVerticalConfig('restaurant');
	assert.equal(food.key, 'food');
	assert.equal(food.navOverrides['/merchant'].title.en, 'Live KDS');
	assert.equal(food.navOverrides['/merchant/kds'].title.en, 'Kanban KDS');
	assert.equal(food.navOverrides['/merchant/kds'].badge, 'KDS');
	assert.equal(food.orderLabels.startAction.en, 'Start Cooking');
	assert.equal(food.orderLabels.printTicketPrefix, 'KOT');
	assert.equal(food.orderLabels.actionIconKey, 'cooking-pot');
	assert.ok(food.hiddenPaths.includes('/merchant/prescription-vault'));
});

// 4. Pharmacy vertical includes Prescription Vault & hides dine-in / boxes & allergens
test('"pharmacy" vertical surfaces Prescription Vault and hides Dine-In / Floor Plan / Subscriptions', () => {
	const res = resolveMultiServicePaths('pharmacy', ['pharmacy']);
	assert.equal(res.primaryVertical, 'pharmacy');
	assert.equal(res.hasPharmacy, true);
	assert.equal(res.hasFood, false);
	assert.ok(res.extraPaths.has('/merchant/prescription-vault'));
	assert.ok(res.hiddenPaths.has('/merchant/reservations'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-plan'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-live'));
	assert.ok(res.hiddenPaths.has('/merchant/subscriptions'));
});

// 5. Retail (e.g. Trolley) gets clean store labels & hides food-only paths
test('"retail" / "convenience" store (e.g. Trolley) hides Dine-In / Floor Plan / Boxes & Allergens', () => {
	const res = resolveMultiServicePaths('retail', ['retail', 'convenience']);
	assert.equal(res.primaryVertical, 'retail');
	assert.equal(res.hasFood, false);
	assert.equal(res.primaryConfig.navOverrides['/merchant'].title.en, 'Live Orders');
	assert.equal(res.primaryConfig.navOverrides['/merchant/kds'].title.en, 'Dispatch Queue');
	assert.equal(res.primaryConfig.navOverrides['/merchant/kds'].badge, 'PACK');
	assert.equal(res.primaryConfig.navOverrides['/merchant/menu'].title.en, 'Products & Stock');
	assert.ok(res.hiddenPaths.has('/merchant/reservations'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-plan'));
	assert.ok(res.hiddenPaths.has('/merchant/subscriptions'));
	assert.ok(res.hiddenPaths.has('/merchant/prescription-vault'));
});

// 6. Cloud Kitchen hides dine-in/floor-plan while keeping food KDS
test('"cloud_kitchen" keeps food KDS but hides dine-in & floor-plan routes', () => {
	const res = resolveMultiServicePaths('cloud_kitchen', ['cloud_kitchen']);
	assert.equal(res.primaryVertical, 'food');
	assert.equal(res.hasFood, true);
	assert.ok(res.hiddenPaths.has('/merchant/reservations'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-plan'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-live'));
});

// 7. Multi-service combo: Grocery + Pharmacy Superstore
test('Multi-service ["grocery", "pharmacy"] unions Prescription Vault & still hides Dine-In', () => {
	const res = resolveMultiServicePaths('grocery_mart', ['grocery', 'pharmacy']);
	assert.equal(res.primaryVertical, 'grocery_mart');
	assert.equal(res.hasFood, false);
	assert.equal(res.hasPharmacy, true);
	assert.ok(res.extraPaths.has('/merchant/prescription-vault'));
	assert.ok(res.hiddenPaths.has('/merchant/reservations'));
	assert.ok(res.hiddenPaths.has('/merchant/floor-plan'));
	assert.ok(!res.hiddenPaths.has('/merchant/prescription-vault'));
});

// 8. Bilingual EN + BN non-empty coverage across all 4 verticals
test('All 4 verticals have non-empty EN and BN strings for navOverrides & orderLabels', () => {
	for (const key of ['food', 'grocery_mart', 'pharmacy', 'retail'] as MerchantVerticalKey[]) {
		const cfg = MERCHANT_VERTICAL_CONFIG[key];
		assert.ok(pickVerticalText(cfg.label, false).length > 0);
		assert.ok(pickVerticalText(cfg.label, true).length > 0);
		for (const [path, ov] of Object.entries(cfg.navOverrides)) {
			assert.ok(pickVerticalText(ov.title, false).length > 0, `${key}:${path} missing EN title`);
			assert.ok(pickVerticalText(ov.title, true).length > 0, `${key}:${path} missing BN title`);
		}
		assert.ok(pickVerticalText(cfg.orderLabels.startAction, false).length > 0);
		assert.ok(pickVerticalText(cfg.orderLabels.startAction, true).length > 0);
	}
});

console.log(`\nALL ${passed} VERTICAL VERIFICATION TESTS PASSED.`);
