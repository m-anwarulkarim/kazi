import { describe, it, expect } from 'vitest';
import { getMerchantMainNavItems, isMerchantPathAllowedForServices } from './merchant-nav';
import { getVerticalTerminology } from '$lib/config/vertical-form-schemas';

function hrefsFor(primaryType: string, serviceSlugs: string[]): string[] {
	return getMerchantMainNavItems(0, 0, primaryType, serviceSlugs).map((i) => i.href);
}

function menuItemTitleFor(primaryType: string, serviceSlugs: string[], href: string): string | undefined {
	return getMerchantMainNavItems(0, 0, primaryType, serviceSlugs).find((i) => i.href === href)?.title;
}

describe('Merchant Panel Multi-Service Sidebar, Terminology & Route Guard Matrix', () => {
	it('1. Restaurant (["restaurant"]): shows food menus & Add Dish, hides Prescription Vault, allows food routes', () => {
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

	it('2. Grocery (["grocery"]): hides food menus & Prescription Vault, shows Products & Stock + Add Product, blocks /kds & /floor-plan', () => {
		const slugs = ['grocery'];
		const hrefs = hrefsFor('grocery', slugs);

		expect(hrefs).not.toContain('/merchant/kds');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');
		expect(hrefs).not.toContain('/merchant/prescription-vault');
		expect(hrefs).toContain('/merchant/menu');
		expect(menuItemTitleFor('grocery', slugs, '/merchant/menu')).toBe('Products & Stock');

		const term = getVerticalTerminology(slugs);
		expect(term.addItemLabel).toBe('Add New Product');
		expect(term.storeLabel).toBe('Store');

		// Route guard blocks direct URL access to food-only & pharmacy-only pages
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/reservations', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/floor-live', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/menu', slugs)).toBe(true);
	});

	it('3. Pharmacy (["pharmacy"]): shows Prescription Vault & Add Item, hides food menus, blocks /kds & /floor-plan', () => {
		const slugs = ['pharmacy'];
		const hrefs = hrefsFor('pharmacy', slugs);

		expect(hrefs).toContain('/merchant/prescription-vault');
		expect(hrefs).toContain('/merchant/menu');
		expect(hrefs).not.toContain('/merchant/kds');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');

		const term = getVerticalTerminology(slugs);
		expect(term.addItemLabel).toBe('Add New Medicine');
		expect(term.storeLabel).toBe('Pharmacy');

		// Route guard
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
	});

	it('4. Superstore (["grocery", "pharmacy"]): shows UNION (Products & Stock + Prescription Vault), hides food menus, blocks /kds & /floor-plan', () => {
		const slugs = ['grocery', 'pharmacy'];
		const hrefs = hrefsFor('grocery', slugs);

		expect(hrefs).toContain('/merchant/menu');
		expect(menuItemTitleFor('grocery', slugs, '/merchant/menu')).toBe('Products & Stock');
		expect(hrefs).toContain('/merchant/prescription-vault');
		expect(hrefs).not.toContain('/merchant/kds');
		expect(hrefs).not.toContain('/merchant/reservations');
		expect(hrefs).not.toContain('/merchant/floor-live');
		expect(hrefs).not.toContain('/merchant/floor-plan');

		// Route guard allows BOTH menu & prescription-vault, still blocks food-only routes
		expect(isMerchantPathAllowedForServices('/merchant/prescription-vault', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/menu', slugs)).toBe(true);
		expect(isMerchantPathAllowedForServices('/merchant/kds', slugs)).toBe(false);
		expect(isMerchantPathAllowedForServices('/merchant/floor-plan', slugs)).toBe(false);
	});
});
