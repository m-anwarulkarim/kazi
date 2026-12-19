import { afterEach, describe, it, expect } from 'vitest';
import { getMerchantMainNavItems, isMerchantPathAllowedForServices } from './merchant-nav';
import { getVerticalTerminology } from '$lib/config/vertical-form-schemas';
import { merchantStore } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';

/**
 * Dine-in pages follow the signed-in store's profile (`dine_in_enabled`, else business type = restaurant),
 * so each case states which store it is for instead of relying on an empty store.
 */
function signInAs(businessType: string) {
	merchantStore.profile = { business_type: businessType } as unknown as typeof merchantStore.profile;
}

afterEach(() => {
	merchantStore.profile = null;
});

function hrefsFor(primaryType: string, serviceSlugs: string[]): string[] {
	return getMerchantMainNavItems(0, 0, primaryType, serviceSlugs).map((i) => i.href);
}

function menuItemTitleFor(primaryType: string, serviceSlugs: string[], href: string): string | undefined {
	return getMerchantMainNavItems(0, 0, primaryType, serviceSlugs).find((i) => i.href === href)?.title;
}

describe('Merchant Panel Multi-Service Sidebar, Terminology & Route Guard Matrix', () => {
	it('1. Restaurant (["restaurant"]): shows food menus & Add Dish, hides Prescription Vault, allows food routes', () => {
		signInAs('restaurant');
		const slugs = ['restaurant'];
		const hrefs = hrefsFor('restaurant', slugs);

		expect(hrefs).toContain('/merchant/kds');
		expect(hrefs).toContain('/merchant/reservations');
		expect(hrefs).toContain('/merchant/floor-live');
		expect(hrefs).toContain('/merchant/floor-plan');
		expect(hrefs).toContain('/merchant/menu');
		expect(hrefs).not.toContain('/merchant/prescription-vault');

		const term = getVerticalTerminology(slugs);
		expect(term.addItemLabel).toBe('Add New Dish');
		expect(term.storeLabel).toBe('Restaurant');

		// Route guard
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(false);
	});

	it('2. Grocery (["grocery"]): hides food menus & Prescription Vault, shows Products & Stock + Add Product, relabels the order board, blocks /floor-plan', () => {
		signInAs('grocery_mart');
		const slugs = ['grocery'];
		const hrefs = hrefsFor('grocery', slugs);

		// The order board stays (vertical config only hides dine-in, subscriptions and the vault) but is not called a kitchen KDS.
		expect(hrefs).toContain('/merchant/kds');
		expect(menuItemTitleFor('grocery', slugs, '/merchant/kds')).toBe('Order Packing Board');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');
		expect(hrefs).not.toContain('/merchant/prescription-vault');
		expect(hrefs).toContain('/merchant/menu');
		expect(menuItemTitleFor('grocery', slugs, '/merchant/menu')).toBe('Products & Stock');

		const term = getVerticalTerminology(slugs);
		expect(term.addItemLabel).toBe('Add New Product');
		expect(term.storeLabel).toBe('Store');

		// Route guard blocks direct URL access to food-only & pharmacy-only pages, and lets the visible order board open
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/reservations', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/floor-live', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/menu', slugs)).toBe(true);
	});

	it('3. Pharmacy (["pharmacy"]): shows Prescription Vault & Add Item, hides food menus, relabels the order board, blocks /floor-plan', () => {
		signInAs('pharmacy');
		const slugs = ['pharmacy'];
		const hrefs = hrefsFor('pharmacy', slugs);

		expect(hrefs).toContain('/merchant/prescription-vault');
		expect(hrefs).toContain('/merchant/menu');
		expect(hrefs).toContain('/merchant/kds');
		expect(menuItemTitleFor('pharmacy', slugs, '/merchant/kds')).toBe('Rx & Dispatch Queue');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');

		const term = getVerticalTerminology(slugs);
		expect(term.addItemLabel).toBe('Add New Medicine');
		expect(term.storeLabel).toBe('Pharmacy');

		// Route guard
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
	});

	it('4. Superstore (["grocery", "pharmacy"]): shows UNION (Products & Stock + Prescription Vault), hides food menus, keeps the order board, blocks /floor-plan', () => {
		signInAs('grocery_mart');
		const slugs = ['grocery', 'pharmacy'];
		const hrefs = hrefsFor('grocery', slugs);

		expect(hrefs).toContain('/merchant/menu');
		expect(menuItemTitleFor('grocery', slugs, '/merchant/menu')).toBe('Products & Stock');
		expect(hrefs).toContain('/merchant/prescription-vault');
		expect(hrefs).toContain('/merchant/kds');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');

		// Route guard allows BOTH menu & prescription-vault, still blocks food-only routes
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/menu', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
	});

	it('hides every dine-in page when the signed-in store has dine-in turned off, whatever its services', () => {
		merchantStore.profile = { business_type: 'restaurant', dine_in_enabled: false } as unknown as typeof merchantStore.profile;
		const hrefs = hrefsFor('restaurant', ['restaurant']);

		for (const href of ['/merchant/reservations', '/merchant/floor-live', '/merchant/floor-plan']) {
			expect(hrefs).not.toContain(href);
			expect(isMerchantPathAllowedForServices(href, ['restaurant'])).toBe(false);
		}
		expect(hrefs).toContain('/merchant/kds');
	});
});
