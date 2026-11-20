import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

export function formatCurrency(amount: number): string {
	return `৳${amount.toLocaleString("en-BD", { minimumFractionDigits: 0, maximumFractionDigits: 2 })}`;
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

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, "child"> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, "children"> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };
