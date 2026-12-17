import { describe, it, expect } from 'vitest';
import { classifyHeroIntent, isAllServicesQuery, mergeBehaviorSlots } from './navbar-intent.svelte';

const UK_SLUGS = new Set([
	'food',
	'rides',
	'turbo-mart',
	'parcel',
	'pharmacy',
	'kazi-pay',
	'grocery',
	'retail',
	'school-rides',
	'dine-in',
	'global-shopping',
	'home-services',
	'beauty-salon',
	'laundry',
	'telehealth-lab',
	'flowers-events'
]);

describe('classifyHeroIntent', () => {
	it('detects food intent in English and Bengali', () => {
		const en = classifyHeroIntent('Craving hot biryani near me', 'auto', false, UK_SLUGS);
		expect(en?.label).toBe('Order Food');
		expect(en?.href).toBe('/food');

		const bn = classifyHeroIntent('গরম বিরিয়ানি খাবো', 'auto', false, UK_SLUGS);
		expect(bn?.label).toBe('Order Food');
		expect(bn?.href).toBe('/food');
	});

	it('detects grocery and turbo mart intents cleanly', () => {
		const milk = classifyHeroIntent('fresh milk and eggs', 'auto', false, UK_SLUGS);
		expect(milk?.label).toBe('Order Grocery');
		expect(milk?.href).toBe('/grocery');

		const bnGrocery = classifyHeroIntent('তাজা সবজি ও দুধ', 'auto', false, UK_SLUGS);
		expect(bnGrocery?.label).toBe('Order Grocery');

		const turbo = classifyHeroIntent('turbo mart 15 min', 'auto', false, UK_SLUGS);
		expect(turbo?.label).toBe('Turbo Mart');
		expect(turbo?.href).toBe('/turbo-mart');
	});

	it('detects pharmacy, rides, and parcel intents', () => {
		expect(classifyHeroIntent('paracetamol pharmacy', 'auto', false, UK_SLUGS)?.href).toBe('/pharmacy');
		expect(classifyHeroIntent('ওষুধ লাগবে', 'auto', false, UK_SLUGS)?.label).toBe('Order Pharmacy');
		expect(classifyHeroIntent('airport taxi ride', 'auto', false, UK_SLUGS)?.href).toBe('/rides');
		expect(classifyHeroIntent('send urgent parcel courier', 'auto', false, UK_SLUGS)?.href).toBe('/parcel');
	});

	it('routes global scope and photo sourcing to Global Sourcing', () => {
		const g = classifyHeroIntent('', 'global', false, UK_SLUGS);
		expect(g?.label).toBe('Global Sourcing');
		expect(g?.href).toBe('/global');

		const photo = classifyHeroIntent('', 'auto', true, UK_SLUGS);
		expect(photo?.label).toBe('Global Sourcing');
	});

	it('never emits a dead vertical link when a service is inactive in activeSlugs', () => {
		const foodOnly = new Set(['food']);
		expect(classifyHeroIntent('paracetamol pharmacy', 'auto', false, foodOnly)).toBeNull();
		expect(classifyHeroIntent('airport taxi', 'auto', false, foodOnly)).toBeNull();
		expect(classifyHeroIntent('hot burger', 'auto', false, foodOnly)?.href).toBe('/food');
	});

	it('detects all services unlock queries in English and Bengali', () => {
		expect(isAllServicesQuery('Show all services in my area')).toBe(true);
		expect(isAllServicesQuery('সব সার্ভিস দেখাও')).toBe(true);
		expect(classifyHeroIntent('Show all services in my area', 'auto', false, UK_SLUGS)).toBeNull();
	});

	it('maintains up to 2 behavior-learned navbar slots without duplicating pinned food/rides', () => {
		const food = classifyHeroIntent('biryani', 'auto', false, UK_SLUGS);
		const pharmacy = classifyHeroIntent('paracetamol pharmacy', 'auto', false, UK_SLUGS);
		const grocery = classifyHeroIntent('fresh milk', 'auto', false, UK_SLUGS);
		const parcel = classifyHeroIntent('send parcel', 'auto', false, UK_SLUGS);

		let slots = mergeBehaviorSlots([], food, 2);
		expect(slots).toHaveLength(0); // food is already pinned

		slots = mergeBehaviorSlots(slots, pharmacy, 2);
		expect(slots.map((s) => s.slug)).toEqual(['pharmacy']);

		slots = mergeBehaviorSlots(slots, grocery, 2);
		expect(slots.map((s) => s.slug)).toEqual(['grocery', 'pharmacy']);

		slots = mergeBehaviorSlots(slots, parcel, 2);
		expect(slots.map((s) => s.slug)).toEqual(['parcel', 'grocery']); // capped at 2
	});
});
