import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";
import { i18n } from "$lib/i18n/index.svelte";

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// Delegates to the currency-aware i18n.formatPrice so this keeps working for
// whatever currency the user/merchant is set to, instead of hardcoding ৳.
export function formatCurrency(amount: number): string {
	return i18n.formatPrice(amount);
}

const backendToFrontendStatus: Record<string, string> = {
	pending: 'PLACED',
	confirmed: 'ACCEPTED_BY_RESTAURANT',
	preparing: 'PREPARING',
	ready: 'READY_FOR_PICKUP',
	picked_up: 'PICKED_UP',
	on_the_way: 'ON_THE_WAY',
	delivered: 'DELIVERED',
	cancelled: 'CANCELLED',
	refunded: 'CANCELLED'
};

export function normalizeStatus(status: string): string {
	return backendToFrontendStatus[status] ?? status.toUpperCase();
}

const frontendToBackendStatus: Record<string, string> = {
	PLACED: 'pending',
	ACCEPTED_BY_RESTAURANT: 'confirmed',
	PREPARING: 'preparing',
	READY_FOR_PICKUP: 'ready',
	RIDER_ASSIGNED: 'ready',
	PICKED_UP: 'picked_up',
	ON_THE_WAY: 'on_the_way',
	DELIVERED: 'delivered',
	CANCELLED: 'cancelled'
};

export function toBackendStatus(status: string): string {
	return frontendToBackendStatus[status] ?? status.toLowerCase();
}

// Converts ASCII numbers to Bengali numbers if isBn is true (or defaults to true)
export function toBengaliNum(num: number | string, isBn = true): string {
	if (!isBn) return String(num);
	const bengaliDigits = ['\u09E6', '\u09E7', '\u09E8', '\u09E9', '\u09EA', '\u09EB', '\u09EC', '\u09ED', '\u09EE', '\u09EF'];
	return String(num)
		.split('')
		.map((d) => bengaliDigits[Number(d)] ?? d)
		.join('');
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, "child"> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, "children"> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };
