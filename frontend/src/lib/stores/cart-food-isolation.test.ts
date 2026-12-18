import { describe, it, expect, beforeEach } from 'vitest';
import { CartStore } from './cart.svelte';
import { isFoodVertical } from '$lib/utils/food-vertical';

describe('Food vs Non-Food Cart & Checkout Isolation', () => {
	let store: CartStore;

	beforeEach(() => {
		store = new CartStore();
		store.clear();
	});

	it('classifies food restaurant verticals accurately', () => {
		expect(isFoodVertical('restaurant')).toBe(true);
		expect(isFoodVertical('food')).toBe(true);
		expect(isFoodVertical('food_delivery')).toBe(true);
		expect(isFoodVertical('dine-in')).toBe(true);
		expect(isFoodVertical('bakery-cafe')).toBe(true);
		expect(isFoodVertical('pharmacy')).toBe(false);
		expect(isFoodVertical('grocery')).toBe(false);
		expect(isFoodVertical('retail')).toBe(false);
	});

	it('blocks silent mixing of Restaurant B when Restaurant A is in food cart, without touching non-food baskets', () => {
		// 1. Add a non-food Pharmacy product
		expect(
			store.addItem(
				'pharm-1',
				'Kazi Care Pharmacy',
				{ id: 'napa-1', name: 'Napa Extend', price: 24, currency: 'BDT' },
				1,
				[],
				[],
				'country-bd',
				'BD',
				null,
				false
			)
		).toBe(true);

		// 2. Add a cooked food dish from Restaurant A
		expect(
			store.addItem(
				'rest-a',
				'Haq Plus',
				{ id: 'burger-1', name: 'Smoky BBQ Burger', price: 280, currency: 'BDT' },
				1,
				[],
				[],
				'country-bd',
				'BD',
				null,
				true
			)
		).toBe(true);

		expect(store.foodBasket?.restaurantId).toBe('rest-a');
		expect(store.shoppingBaskets).toHaveLength(1);

		// 3. Attempt to add a dish from Restaurant B -> blocked with pendingFoodConflict
		let confirmedCallbackRan = false;
		const added = store.addItem(
			'rest-b',
			'Sultan Kitchen',
			{ id: 'biryani-1', name: 'Kacchi Biryani', price: 350, currency: 'BDT' },
			1,
			[],
			[],
			'country-bd',
			'BD',
			null,
			true,
			() => {
				confirmedCallbackRan = true;
			}
		);

		expect(added).toBe(false);
		expect(store.pendingFoodConflict?.existingRestaurantId).toBe('rest-a');
		expect(store.pendingFoodConflict?.nextRestaurantId).toBe('rest-b');
		expect(store.shoppingBaskets).toHaveLength(1); // Non-food basket untouched!

		// 4. Confirm replacing Restaurant A with Restaurant B
		store.confirmReplaceFoodBasket();
		expect(confirmedCallbackRan).toBe(true);
		expect(store.pendingFoodConflict).toBeNull();
		expect(store.foodBasket?.restaurantId).toBe('rest-b');
		expect(store.foodBasket?.items[0].name).toBe('Kacchi Biryani');
		expect(store.shoppingBaskets).toHaveLength(1); // Pharmacy basket still intact!
		expect(store.shoppingBaskets[0].restaurantId).toBe('pharm-1');
	});

	it('isolates food checkout exclusively to the single food restaurant and preserves shopping baskets on clearActiveMode', () => {
		store.addItem('pharm-1', 'Kazi Care Pharmacy', { id: 'napa-1', name: 'Napa', price: 24 }, 2, [], [], null, null, null, false);
		store.addItem('groc-1', 'Fresh Mart', { id: 'milk-1', name: 'Milk', price: 90 }, 1, [], [], null, null, null, false);
		store.addItem('rest-a', 'Haq Plus', { id: 'burger-1', name: 'Burger', price: 280 }, 1, [], [], null, null, null, true);

		// Food checkout mode sees ONLY Restaurant A (strictly 1 restaurant, never multi-merchant)
		store.setCheckoutMode('food');
		expect(store.effectiveCheckoutMode).toBe('food');
		expect(store.isActiveMultiMerchant).toBe(false);
		expect(store.activeBaskets).toHaveLength(1);
		expect(store.activeBaskets[0].restaurantId).toBe('rest-a');
		expect(store.activeItemsTotal).toBe(280);

		// Completing food checkout clears ONLY foodBasket; both non-food baskets survive intact!
		store.clearActiveMode();
		expect(store.foodBasket).toBeNull();
		expect(store.shoppingBaskets).toHaveLength(2);
		expect(store.effectiveCheckoutMode).toBe('shopping');
		expect(store.isActiveMultiMerchant).toBe(true);
		expect(store.activeItemsTotal).toBe(24 * 2 + 90);
	});
});
