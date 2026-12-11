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
	location?: { lat?: number; lng?: number };
	is_default?: boolean;
}

export type QuoteStatus ='idle' | 'loading' | 'ok' | 'unavailable' | 'error';

export interface MerchantInfo {
	id: string;
	lat: number | null;
	lng: number | null;
	prepTimeMin: number;
	isPharmacy?: boolean;
}

export function money(paisa: number, currency?: string): string {
	return formatPrice(Number((paisa / 100).toFixed(2)), currency);
}

// Server messages are formatted "Bangla | English"; show the half for the active language.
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
			if (lower.includes('radius') || lower.includes('delivery area') || lower.includes('outside this') || lower.includes(' km')) {
				return t('co_out_of_range_generic');
			}
			return t('co_err_item');
		}
		if (raw && !raw.startsWith('Request failed')) {
			return raw;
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

const CHECKOUT_STORAGE_KEY = 'kazi_checkout_details';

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
	prescriptionUrl = $state('');
	isPriority = $state(false);
	dropoffMode = $state<'meet_at_door' | 'meet_outside' | 'leave_at_door'>('meet_at_door');
	tip = $state(0);
	paymentMethod = $state('CASH_ON_DELIVERY');

	quote = $state<Quote | null>(null);
	quoteStatus = $state<QuoteStatus>('idle');
	quoteMessage = $state('');

	private timer: ReturnType<typeof setTimeout> | null = null;
	private seq = 0;
	private idemSig = '';
	private idemKey = '';

	constructor() {
		this.restore();
	}

	restore() {
		if (typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(CHECKOUT_STORAGE_KEY);
			if (saved) {
				const d = JSON.parse(saved);
				if (typeof d.guestName === 'string') this.guestName = d.guestName;
				if (typeof d.guestPhone === 'string') this.guestPhone = d.guestPhone;
				if (typeof d.guestEmail === 'string') this.guestEmail = d.guestEmail;
				if (typeof d.address === 'string' && d.address.trim()) this.address = d.address;
				if (typeof d.prescriptionUrl === 'string' && d.prescriptionUrl.trim()) {
					this.prescriptionUrl = d.prescriptionUrl;
				}
				if (typeof d.lat === 'number') this.lat = d.lat;
				if (typeof d.lng === 'number') this.lng = d.lng;
				if (typeof d.pinConfirmed === 'boolean') this.pinConfirmed = d.pinConfirmed;
				if (typeof d.restaurantNote === 'string') this.restaurantNote = d.restaurantNote;
				if (typeof d.noCutlery === 'boolean') this.noCutlery = d.noCutlery;
				if (typeof d.deliveryNotes === 'string') this.deliveryNotes = d.deliveryNotes;
				if (typeof d.scheduledAt === 'string') this.scheduledAt = d.scheduledAt;
				if (typeof d.isPriority === 'boolean') this.isPriority = d.isPriority;
				if (d.dropoffMode === 'meet_at_door' || d.dropoffMode === 'meet_outside' || d.dropoffMode === 'leave_at_door') {
					this.dropoffMode = d.dropoffMode;
				}
				if (typeof d.tip === 'number') this.tip = d.tip;
				if (typeof d.paymentMethod === 'string' && d.paymentMethod) this.paymentMethod = d.paymentMethod;
			}
			if (!this.prescriptionUrl) {
				const rxRaw = localStorage.getItem('kazi_uploaded_rx');
				if (rxRaw) {
					const rx = JSON.parse(rxRaw);
					if (typeof rx?.url === 'string' && rx.url.trim()) this.prescriptionUrl = rx.url;
				}
			}
		} catch {}
	}

	persist() {
		if (typeof window === 'undefined') return;
		try {
			localStorage.setItem(
				CHECKOUT_STORAGE_KEY,
				JSON.stringify({
					guestName: this.guestName,
					guestPhone: this.guestPhone,
					guestEmail: this.guestEmail,
					address: this.address,
					prescriptionUrl: this.prescriptionUrl,
					lat: this.lat,
					lng: this.lng,
					pinConfirmed: this.pinConfirmed,
					restaurantNote: this.restaurantNote,
					noCutlery: this.noCutlery,
					deliveryNotes: this.deliveryNotes,
					scheduledAt: this.scheduledAt,
					isPriority: this.isPriority,
					dropoffMode: this.dropoffMode,
					tip: this.tip,
					paymentMethod: this.paymentMethod
				})
			);
		} catch {}
	}

	clearPersisted() {
		if (typeof window === 'undefined') return;
		try {
			localStorage.removeItem(CHECKOUT_STORAGE_KEY);
		} catch {}
		this.restaurantNote = '';
		this.noCutlery = false;
		this.deliveryNotes = '';
		this.scheduledAt = '';
		this.isPriority = false;
		this.tip = 0;
	}

	setPin(lat: number, lng: number, address?: string) {
		this.lat = lat;
		this.lng = lng;
		if (address) this.address = address;
		this.pinConfirmed = true;
		this.persist();
	}

	editAddressText(value: string) {
		this.address = value;
		// pinConfirmed is NOT reset here. When a user already has a confirmed pin
		// on the map (via suggestion pick, map tap, or geolocation), editing the
		// address text just refines the label (e.g. adding flat/floor number).
		// The actual delivery coordinates remain valid. To change the pin itself,
		// the user picks a new suggestion or taps the map — both call setPin().
		this.persist();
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

export const checkout = new CheckoutState();
