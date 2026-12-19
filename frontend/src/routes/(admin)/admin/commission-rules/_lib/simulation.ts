import type { ApiResponse } from '$lib/api';
import type { SimulationResult } from '../types';

export interface SimulationBasketItem {
	name: string;
	product_id: string;
	product_category_id: string;
	quantity: number;
	unit_price_major: number;
}

export interface SimulationInputs {
	amount: number;
	merchantId: string;
	zoneId: string;
	categoryId: string;
	items: SimulationBasketItem[];
}

export interface SimulationPayload {
	order_amount_paisa: number;
	merchant_id?: string;
	zone_id?: string;
	category_id?: string;
	items?: {
		name: string;
		product_id?: string;
		product_category_id?: string;
		quantity: number;
		unit_price: number;
	}[];
}

/** `outdated`: a result or request existed, but it belongs to inputs that are no longer selected. */
export type SimulationState =
	| { status: 'idle' | 'loading' | 'outdated' }
	| { status: 'success'; result: SimulationResult }
	| { status: 'error'; error: string };

/** The request body for the current inputs, or null when there is no positive order amount. */
export function buildSimulationPayload(inputs: SimulationInputs): SimulationPayload | null {
	const items = inputs.items.filter((it) => it.quantity > 0 && it.unit_price_major > 0);
	const amount =
		items.length > 0
			? items.reduce((sum, it) => sum + it.quantity * it.unit_price_major, 0)
			: Number(inputs.amount);
	if (!Number.isFinite(amount) || amount <= 0) return null;

	const payload: SimulationPayload = { order_amount_paisa: Math.round(amount * 100) };
	if (inputs.merchantId) payload.merchant_id = inputs.merchantId;
	if (inputs.zoneId) payload.zone_id = inputs.zoneId;
	if (inputs.categoryId) payload.category_id = inputs.categoryId;
	if (items.length > 0) {
		payload.items = items.map((it) => ({
			name: it.name || 'Item',
			product_id: it.product_id || undefined,
			product_category_id: it.product_category_id || undefined,
			quantity: Math.max(1, Math.round(it.quantity)),
			unit_price: Math.round(it.unit_price_major * 100)
		}));
	}
	return payload;
}

/** Identifies what a result was calculated for; `context` holds anything outside the form. */
export function simulationKey(inputs: SimulationInputs, context: (string | number)[]): string {
	return JSON.stringify([buildSimulationPayload(inputs), ...context]);
}

export function createSimulationRunner(options: {
	send: (payload: SimulationPayload) => Promise<ApiResponse<SimulationResult>>;
	onState: (state: SimulationState) => void;
	onError: (message: string) => void;
	fallbackError: () => string;
}) {
	let key: string | undefined;
	// Only the response to the latest, still-valid request may be shown.
	let latest = 0;
	let hasRun = false;

	function fail(message: string) {
		options.onState({ status: 'error', error: message });
		options.onError(message);
	}

	return {
		setKey(next: string) {
			if (next === key) return;
			key = next;
			latest++;
			if (hasRun) options.onState({ status: 'outdated' });
		},

		async run(payload: SimulationPayload) {
			const request = ++latest;
			hasRun = true;
			options.onState({ status: 'loading' });
			try {
				const res = await options.send(payload);
				if (request !== latest) return;
				if (res.success && res.data) {
					options.onState({ status: 'success', result: res.data });
				} else {
					fail(res.error || res.message || options.fallbackError());
				}
			} catch (err: unknown) {
				if (request !== latest) return;
				fail(err instanceof Error ? err.message : options.fallbackError());
			}
		}
	};
}
