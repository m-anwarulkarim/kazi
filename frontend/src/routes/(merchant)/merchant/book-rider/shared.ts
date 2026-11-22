import { toast } from 'svelte-sonner';
import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';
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
	{ key: 'placed', en: 'Finding', bn: 'খোঁজা' },
	{ key: 'rider_assigned', en: 'Confirmed', bn: 'নিশ্চিত' },
	{ key: 'picked_up', en: 'Picked up', bn: 'পিকআপ' },
	{ key: 'in_transit', en: 'On the way', bn: 'পথে' },
	{ key: 'delivered', en: 'Delivered', bn: 'ডেলিভারি' }
];

export function stepIndex(status: string): number {
	return STEPS.findIndex((s) => s.key === status);
}

export const isActive = (s: string) => s !== 'delivered' && s !== 'cancelled';

export function vehicleLabel(t: string): string {
	switch (t.toLowerCase()) {
		case 'bike':
		case 'motorcycle':
			return tr('Bike', 'বাইক');
		case 'cycle':
		case 'bicycle':
			return tr('Bicycle', 'সাইকেল');
		case 'car':
			return tr('Car', 'গাড়ি');
		case 'van':
			return tr('Van', 'ভ্যান');
		default:
			return t;
	}
}

export function km(n: number): string {
	return i18n.isBangla ? `${formatNumber(n.toFixed(1))} কিমি` : `${n.toFixed(1)} km`;
}

export function statusBadge(s: string): { label: string; cls: string } {
	switch (s) {
		case 'placed':
			return { label: tr('Finding a rider', 'রাইডার খোঁজা হচ্ছে'), cls: 'bg-amber-50 text-amber-700 border-amber-200' };
		case 'rider_assigned':
			return { label: tr('Rider confirmed', 'রাইডার নিশ্চিত'), cls: 'bg-blue-50 text-blue-700 border-blue-200' };
		case 'picked_up':
			return { label: tr('Picked up', 'পিকআপ সম্পন্ন'), cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
		case 'in_transit':
			return { label: tr('On the way', 'পথে আছে'), cls: 'bg-violet-50 text-violet-700 border-violet-200' };
		case 'delivered':
			return { label: tr('Delivered', 'ডেলিভারি সম্পন্ন'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
		case 'cancelled':
			return { label: tr('Cancelled', 'বাতিল'), cls: 'bg-rose-50 text-rose-700 border-rose-200' };
		default:
			return { label: tr('In progress', 'চলমান'), cls: 'bg-slate-100 text-slate-600 border-slate-200' };
	}
}

export async function copy(value: string, label: string) {
	try {
		await navigator.clipboard.writeText(value);
		toast.success(tr(`${label} copied`, `${label} কপি হয়েছে`));
	} catch {
		toast.error(tr('Could not copy — select and copy it manually', 'কপি করা যায়নি — হাতে সিলেক্ট করে কপি করুন'));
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
	return tr(
		`Your delivery OTP from ${store}: ${otp}. Tell it to the KAZI rider only when you receive the parcel. Tracking #${tracking}`,
		`${store} থেকে আপনার ডেলিভারি ওটিপি: ${otp}। পার্সেল হাতে পেলে শুধু KAZI রাইডারকে এটি বলুন। ট্র্যাকিং #${tracking}`
	);
}
