import { api, ApiError } from '$lib/api';
import { t, formatPrice, i18n } from '$lib/i18n/index.svelte.js';
import { userLocation } from '$lib/stores/location.svelte';

export interface Quote {
	subtotal: number;
	delivery_fee: number;
	service_fee: number;
	priority_fee: number;
	tax: number;
	tax_added?: number;
	discount: number;
	tip: number;
	total: number;
	country_code?: string;
	currency?: string;
	distance_km?: number | null;
	delivery_radius_km?: number | null;
	deliverable?: boolean;
	reason?: string;
	free_delivery_remaining?: number | null;
	coupon_error?: string;
	item_errors?: { product_id: string; reason?: string }[];
	payment_options_allowed?: string[];
}

export interface UserAddress {
	id: string;
	label: string;
	full_address: string;
	latitude?: number;
	longitude?: number;
	is_default?: boolean;
}

export type QuoteStatus ='idle' | 'loading' | 'ok' | 'unavailable' | 'error';

export interface MerchantInfo {
	id: string;
	lat: number | null;
	lng: number | null;
	prepTimeMin: number;
}

export function money(paisa: number, currency?: string): string {
	return formatPrice(Number((paisa / 100).toFixed(2)), currency);
}

// Server messages are formatted "বাংলা | English"; show the half for the active language.
export function pickLocale(msg: string): string {
	if (!msg.includes('|')) return msg;
	const [bn, en] = msg.split('|').map((s) => s.trim());
	return i18n.isBangla ? bn || en : en || bn;
}

export function checkoutErrorMessage(err: unknown): string {
	if (err instanceof ApiError) {
		const raw = err.message || '';
		if (err.status === 0) return t('co_err_network');
		if (err.status === 402) return t('co_err_wallet');
		if (raw.includes('|')) return pickLocale(raw);
		if (err.status === 409) return t('co_err_open_orders');
		if (err.status === 422) {
			const lower = raw.toLowerCase();
			if (lower.includes('radius') || lower.includes('delivery area') || lower.includes(' km')) {
				return t('co_out_of_range_generic');
			}
			return t('co_err_item');
		}
	}
	return t('co_err_generic');
}

function uuid(): string {
	if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
		return crypto.randomUUID();
	}
	return 'k-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 12);
}

export class CheckoutState {
	step = $state(1);

	guestName = $state('');
	guestPhone = $state('');
	guestEmail = $state('');

	address = $state(userLocation.address || '');
	lat = $state<number>(userLocation.lat);
	lng = $state<number>(userLocation.lng);
	pinConfirmed = $state<boolean>(userLocation.locationDetected && !!userLocation.address);

	restaurantNote = $state('');
	noCutlery = $state(false);
	deliveryNotes = $state('');
	scheduledAt = $state('');
	isPriority = $state(false);
	tip = $state(0);
	paymentMethod = $state('CASH_ON_DELIVERY');

	quote = $state<Quote | null>(null);
	quoteStatus = $state<QuoteStatus>('idle');
	quoteMessage = $state('');

	private timer: ReturnType<typeof setTimeout> | null = null;
	private seq = 0;
	private idemSig = '';
	private idemKey = '';

	setPin(lat: number, lng: number, address?: string) {
		this.lat = lat;
		this.lng = lng;
		if (address) this.address = address;
		this.pinConfirmed = true;
	}

	editAddressText(value: string) {
		this.address = value;
		this.pinConfirmed = false;
	}

	requestQuote(body: Record<string, unknown> | null) {
		if (this.timer) clearTimeout(this.timer);
		if (!body) {
			this.seq++;
			this.quote = null;
			this.quoteStatus = 'idle';
			return;
		}
		this.quoteStatus = 'loading';
		const id = ++this.seq;
		this.timer = setTimeout(async () => {
			try {
				const res = await api.post<Quote>('/orders/quote', body);
				if (id !== this.seq) return;
				if (res.success && res.data) {
					this.quote = res.data;
					this.quoteStatus = 'ok';
					this.quoteMessage = '';
				} else {
					this.quote = null;
					this.quoteStatus = 'unavailable';
				}
			} catch (e) {
				if (id !== this.seq) return;
				this.quote = null;
				if (e instanceof ApiError && e.status >= 400 && e.status < 500 && ![404, 405, 408, 429].includes(e.status)) {
					this.quoteStatus = 'error';
					this.quoteMessage = checkoutErrorMessage(e);
				} else {
					this.quoteStatus = 'unavailable';
				}
			}
		}, 300);
	}

	// Same cart + inputs reuse one key (safe retry); any change mints a new one.
	idempotencyKeyFor(payload: unknown): string {
		const sig = JSON.stringify(payload);
		if (!this.idemKey || sig !== this.idemSig) {
			this.idemSig = sig;
			this.idemKey = uuid();
		}
		return this.idemKey;
	}

	resetIdempotency() {
		this.idemSig = '';
		this.idemKey = '';
	}
}
