import { toast } from 'svelte-sonner';
import { formatNumber, i18n, t} from '$lib/i18n/index.svelte.js';
import { tr } from '../_lib/format';

export interface NearbyRiders {
	online_count: number;
	busy_count: number;
	total_active_count: number;
	nearest_distance_km: number | null;
	eta_minutes: number | null;
	riders: Array<{
		id?: string;
		name?: string;
		distance_km: number;
		vehicle_type: string;
		status: string;
	}>;
}

export interface RiderRequest {
	id: string;
	tracking_code: string;
	receiver_name: string;
	receiver_phone: string;
	dropoff_address: string;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	delivery_fee: number; // paisa
	cod_amount: number; // paisa
	status: string;
	pickup_pin?: string;
	delivery_otp?: string;
	driver_id?: string;
	driver_name?: string;
	driver_vehicle_type?: string;
	driver_vehicle_number?: string;
	created_at: string;
	vehicle_type?: string;
	scheduled_at?: string | null;
}

export interface BookingResult {
	id: string;
	tracking_code: string;
	delivery_fee?: number;
	delivery_fee_bdt?: number;
	cod_amount?: number;
	distance_km?: number;
	pickup_pin?: string;
	delivery_otp?: string;
	status?: string;
	vehicle_type?: string;
	scheduled_at?: string | null;
	assigned?: boolean;
	driver?: { full_name?: string; vehicle_type?: string; vehicle_number?: string } | null;
	receiver: string;
	receiver_phone: string;
	dropoff: string;
}

/** Response of POST /restaurants/my/book-rider/estimate (same fare function as the booking). */
export interface FeeEstimate {
	delivery_fee: number; // paisa
	delivery_fee_bdt: number;
	distance_km: number;
	duration_min: number;
}

/** Progress steps of an active request, in order. */
export const STEPS: Array<{ key: string; en: string; bn: string }> = [
	{ key: 'placed', en: 'Finding', bn: 'খুঁজছে' },
	{ key: 'rider_assigned', en: 'Confirmed', bn: 'নিশ্চিত' },
	{ key: 'picked_up', en: 'Picked up', bn: 'পিক আপ হয়েছে' },
	{ key: 'in_transit', en: 'On the way', bn: 'পথে আছে' },
	{ key: 'delivered', en: 'Delivered', bn: 'ডেলিভারি হয়েছে' }
];

export function stepIndex(status: string): number {
	return STEPS.findIndex((s) => s.key === status);
}

export const isActive = (s: string) => s !== 'delivered' && s !== 'cancelled';

export function vehicleLabel(vehicleType: string): string {
	switch (vehicleType.toLowerCase()) {
		case 'bike':
		case 'motorcycle':
			return t('bike');
		case 'cycle':
		case 'bicycle':
			return t('bicycle');
		case 'car':
			return t('car');
		case 'van':
			return t('van');
		default:
			return vehicleType;
	}
}

export function km(n: number): string {
	return `${n.toFixed(1)} km`;
}

export function statusBadge(s: string): { label: string; cls: string } {
	switch (s) {
		case 'placed':
			return { label: t('finding_a_rider'), cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800' };
		case 'rider_assigned':
			return { label: t('rider_confirmed_12'), cls: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/60 dark:text-blue-300 dark:border-blue-800' };
		case 'picked_up':
			return { label: t('picked_up_13'), cls: 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800' };
		case 'in_transit':
			return { label: t('on_the_way_3'), cls: 'bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-950/60 dark:text-violet-300 dark:border-violet-800' };
		case 'delivered':
			return { label: t('status_delivered'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800' };
		case 'cancelled':
			return { label: t('status_cancelled'), cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800' };
		default:
			return { label: t('in_progress_14'), cls: 'bg-muted text-muted-foreground border-border' };
	}
}

export async function copy(value: string, label: string) {
	try {
		await navigator.clipboard.writeText(value);
		toast.success(`${label} copied`);
	} catch {
		toast.error(t('could_not_copy_select_and_copy_it_manually'));
	}
}

/** Bangladeshi number in any common format -> international digits without "+", e.g. 8801712345678. */
function intlDigits(phone: string): string {
	const d = phone.replace(/\D/g, '');
	if (d.startsWith('880')) return d;
	if (d.startsWith('0')) return `88${d}`;
	return `880${d}`;
}

export function whatsappLink(phone: string, text: string): string {
	return `https://wa.me/${intlDigits(phone)}?text=${encodeURIComponent(text)}`;
}

export function smsLink(phone: string, text: string): string {
	return `sms:+${intlDigits(phone)}?body=${encodeURIComponent(text)}`;
}

/** Message the merchant sends to the customer so they have the delivery OTP ready. */
export function otpMessage(storeName: string, otp: string, tracking: string): string {
	const store = storeName || 'KAZI';
	return `Your delivery OTP from ${store}: ${otp}. Tell it to the KAZI rider only when you receive the parcel. Tracking #${tracking}`;
}

// ---------------------------------------------------------------- config & saved data

export interface DeliveryCategory { key: string; en: string; bn: string }
export interface DeliveryVehicle { key: string; en: string; bn: string; multiplier: number }

/** GET /restaurants/my/delivery-config: everything the form offers comes from the server. */
export interface DeliveryConfig {
	categories: DeliveryCategory[];
	vehicles: DeliveryVehicle[];
	min_weight_kg: number;
	max_weight_kg: number;
	max_cod: number;
	currency: string;
	schedule: { min_lead_minutes: number; max_days_ahead: number };
	bulk_max: number;
}

export interface SavedAddress {
	id: string;
	label: string;
	receiver_name: string;
	receiver_phone: string;
	address: string;
	lat: number;
	lng: number;
}

/** An open store order that can be turned into a delivery. */
export interface OpenOrder {
	id: string;
	order_number: string;
	status: string;
	receiver_name: string;
	receiver_phone: string;
	address: string;
	lat: number | null;
	lng: number | null;
	cod_amount_bdt: number;
	created_at: string;
}

/** Builds a currency formatter from the server-provided currency (no currency is hardcoded). */
const CURRENCY_SYMBOLS: Record<string, string> = {
	BDT: '৳',
	GBP: '£',
	USD: '$',
	EUR: '€',
	INR: '₹',
	AED: 'د.إ',
	SAR: '﷼',
	CAD: 'C$',
	AUD: 'A$'
};

export function currencySymbolFor(currency: string, isBn = false): string {
	const code = (currency || '').trim().toUpperCase();
	if (!code) return '';
	if (CURRENCY_SYMBOLS[code]) return CURRENCY_SYMBOLS[code];
	try {
		return (
			new Intl.NumberFormat(isBn ? 'bn-BD' : 'en-US', {
				style: 'currency',
				currency: code,
				currencyDisplay: 'narrowSymbol'
			})
				.formatToParts(0)
				.find((x) => x.type === 'currency')?.value ?? code
		);
	} catch {
		return code;
	}
}

export function makeMoney(currency: string, isBn: boolean): (v: unknown) => string {
	const code = (currency || '').trim().toUpperCase();
	const sym = currencySymbolFor(code, isBn);
	return (v) => {
		const n = Number(v);
		const x = Number.isFinite(n) ? n : 0;
		const formatted = new Intl.NumberFormat(isBn ? 'bn-BD' : 'en-US', {
			minimumFractionDigits: 2,
			maximumFractionDigits: 2
		}).format(x);
		if (!sym) return formatted;
		return `${sym}${formatted}`;
	};
}

/** `datetime-local` value ("2026-12-05T14:30") for a Date in the user's own timezone. */
export function toLocalInput(d: Date): string {
	const p = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
}

/** What the review dialog shows before a delivery is sent. */
export interface ReviewSummary {
	store: string;
	receiver: string;
	phone: string;
	address: string;
	pinMayNotMatch: boolean;
	/** null = already paid, nothing to collect */
	cashToCollect: number | null;
	parcel: string;
	vehicle: string;
	notes: string;
	rider: string;
	/** empty = send now */
	scheduledLabel: string;
}
