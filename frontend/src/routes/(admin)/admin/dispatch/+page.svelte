<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import {
		Bike,
		Car,
		Package,
		ShoppingBag,
		Radio,
		RefreshCw,
		Plus,
		Phone,
		MapPin,
		Star,
		CheckCircle2,
		UserCheck,
		UserMinus,
		Search,
		X,
		KeyRound,
		Clock,
		Loader2,
		Map as MapIcon,
		Zap,
		AlertTriangle,
		Navigation,
		XCircle,
		Play,
		Check,
		ShieldCheck,
		FileText,
		ChevronUp,
		ChevronDown,
		LayoutList,
		LayoutGrid
	} from 'lucide-svelte';

	interface DispatchDriver {
		id: string;
		user_id?: string;
		full_name: string;
		phone: string;
		status: string;
		is_verified?: boolean;
		vehicle_type: string;
		vehicle_number: string;
		rating_avg: number;
		total_deliveries: number;
		lat?: number | null;
		lng?: number | null;
		active_orders?: number;
		active_rides?: number;
		active_parcels?: number;
		active_total?: number;
	}

	interface DispatchStats {
		online_drivers: number;
		busy_drivers: number;
		offline_drivers: number;
		total_drivers: number;
		unassigned_orders: number;
		unassigned_rides: number;
		unassigned_parcels: number;
	}

	type VerticalTab = 'orders' | 'rides' | 'parcels';
	type EntityType = 'order' | 'ride' | 'parcel';
	type StatusFilter = 'all' | 'unassigned' | 'active' | 'done' | 'cancelled';

	let isBn = $derived(i18n.isBangla);

	interface DhakaPreset {
		nameBn: string;
		nameEn: string;
		addressBn: string;
		addressEn: string;
		lat: number;
		lng: number;
		aliases: string[];
	}

	const DHAKA_PRESETS: DhakaPreset[] = [
		{ nameBn: 'ধানমন্ডি ২৭', nameEn: 'Dhanmondi 27', addressBn: 'ধানমন্ডি ২৭, ঢাকা', addressEn: 'Dhanmondi 27, Dhaka', lat: 23.7512, lng: 90.3742, aliases: ['ধানমন্ডি', 'dhanmondi'] },
		{ nameBn: 'গুলশান ১', nameEn: 'Gulshan 1', addressBn: 'গুলশান ১, ঢাকা', addressEn: 'Gulshan 1, Dhaka', lat: 23.7808, lng: 90.4168, aliases: ['গুলশান ১', 'গুলশান 1', 'gulshan 1', 'gulshan-1'] },
		{ nameBn: 'গুলশান ২', nameEn: 'Gulshan 2', addressBn: 'গুলশান ২, ঢাকা', addressEn: 'Gulshan 2, Dhaka', lat: 23.7925, lng: 90.4078, aliases: ['গুলশান ২', 'গুলশান 2', 'gulshan 2', 'gulshan-2'] },
		{ nameBn: 'বনানী ১১', nameEn: 'Banani 11', addressBn: 'বনানী ১১, ঢাকা', addressEn: 'Banani 11, Dhaka', lat: 23.7937, lng: 90.4066, aliases: ['বনানী', 'banani'] },
		{ nameBn: 'মিরপুর ১০', nameEn: 'Mirpur 10', addressBn: 'মিরপুর ১০, ঢাকা', addressEn: 'Mirpur 10, Dhaka', lat: 23.8069, lng: 90.3687, aliases: ['মিরপুর', 'mirpur'] },
		{ nameBn: 'উত্তরা সেক্টর ৭', nameEn: 'Uttara Sector 7', addressBn: 'উত্তরা সেক্টর ৭, ঢাকা', addressEn: 'Uttara Sector 7, Dhaka', lat: 23.8682, lng: 90.4003, aliases: ['উত্তরা', 'uttara'] },
		{ nameBn: 'মতিঝিল', nameEn: 'Motijheel', addressBn: 'মতিঝিল, ঢাকা', addressEn: 'Motijheel, Dhaka', lat: 23.733, lng: 90.4172, aliases: ['মতিঝিল', 'motijheel'] },
		{ nameBn: 'বসুন্ধরা R/A', nameEn: 'Bashundhara R/A', addressBn: 'বসুন্ধরা R/A, ঢাকা', addressEn: 'Bashundhara R/A, Dhaka', lat: 23.8151, lng: 90.4255, aliases: ['বসুন্ধরা', 'bashundhara'] },
		{ nameBn: 'মোহাম্মদপুর', nameEn: 'Mohammadpur', addressBn: 'মোহাম্মদপুর, ঢাকা', addressEn: 'Mohammadpur, Dhaka', lat: 23.7662, lng: 90.3589, aliases: ['মোহাম্মদপুর', 'mohammadpur'] },
		{ nameBn: 'পুরান ঢাকা', nameEn: 'Old Dhaka', addressBn: 'পুরান ঢাকা, ঢাকা', addressEn: 'Old Dhaka, Dhaka', lat: 23.7104, lng: 90.4074, aliases: ['পুরান ঢাকা', 'old dhaka', 'puran dhaka', 'সদরঘাট'] }
	];

	const STATUS_CHIPS: { key: StatusFilter; labelBn: string; labelEn: string }[] = [
		{ key: 'all', labelBn: 'সব', labelEn: 'All' },
		{ key: 'unassigned', labelBn: 'অ্যাসাইন বাকি', labelEn: 'Unassigned' },
		{ key: 'active', labelBn: 'অ্যাক্টিভ', labelEn: 'Active' },
		{ key: 'done', labelBn: 'সম্পন্ন', labelEn: 'Done' },
		{ key: 'cancelled', labelBn: 'বাতিল', labelEn: 'Cancelled' }
	];

	const PARCEL_CATEGORIES: Record<string, { bn: string; en: string }> = {
		document: { bn: 'ডকুমেন্ট', en: 'Document' },
		food: { bn: 'খাবার', en: 'Food' },
		electronics: { bn: 'ইলেকট্রনিক্স', en: 'Electronics' },
		medicine: { bn: 'ওষুধ', en: 'Medicine' },
		clothing: { bn: 'পোশাক', en: 'Clothing' },
		other: { bn: 'অন্যান্য', en: 'Other' }
	};

	const BN_DIGITS = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];

	function formatDigits(val: number | string): string {
		if (!isBn) return String(val);
		return String(val).replace(/\d/g, (d) => BN_DIGITS[Number(d)] ?? d);
	}
	const toBnDigits = formatDigits;

	function escapeHtml(str: unknown): string {
		return String(str ?? '')
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/"/g, '&quot;')
			.replace(/'/g, '&#39;');
	}

	function extractErrorMessage(err: unknown, fallback: string): string {
		if (err instanceof ApiError && err.message) return err.message;
		if (err instanceof Error && err.message) return err.message;
		return fallback;
	}

	function createDefaultRideForm() {
		return {
			customer_phone: '',
			vehicle_type: 'bike',
			pickup_address: isBn ? 'ধানমন্ডি ২৭, ঢাকা' : 'Dhanmondi 27, Dhaka',
			pickup_lat: 23.7512,
			pickup_lng: 90.3742,
			dropoff_address: isBn ? 'বনানী ১১, ঢাকা' : 'Banani 11, Dhaka',
			dropoff_lat: 23.7937,
			dropoff_lng: 90.4066,
			payment_method: 'cash',
			driver_id: ''
		};
	}

	function createDefaultParcelForm() {
		return {
			sender_name: '',
			sender_phone: '',
			pickup_address: isBn ? 'ধানমন্ডি ২৭, ঢাকা' : 'Dhanmondi 27, Dhaka',
			pickup_lat: 23.7512,
			pickup_lng: 90.3742,
			receiver_name: '',
			receiver_phone: '',
			dropoff_address: isBn ? 'গুলশান ২, ঢাকা' : 'Gulshan 2, Dhaka',
			dropoff_lat: 23.7925,
			dropoff_lng: 90.4078,
			parcel_category: 'document',
			weight_kg: 1.0,
			cod_amount_bdt: 0,
			is_fragile: false,
			driver_id: '',
			notes: ''
		};
	}

	let loading = $state(true);
	let refreshing = $state(false);
	let autoRefresh = $state(true);
	let showMapPanel = $state(true);
	let fleetStatusFilter = $state<'all' | 'online' | 'busy' | 'offline'>('all');
	let activeTab = $state<VerticalTab>('orders');
	let statusFilter = $state<StatusFilter>('all');
	let searchQuery = $state('');
	let viewMode = $state<'table' | 'cards'>('table');
	let expandedRowId = $state<string | null>(null);
	let nowTick = $state(Date.now());

	let stats = $state<DispatchStats>({
		online_drivers: 0,
		busy_drivers: 0,
		offline_drivers: 0,
		total_drivers: 0,
		unassigned_orders: 0,
		unassigned_rides: 0,
		unassigned_parcels: 0
	});
	let drivers = $state<DispatchDriver[]>([]);
	let orders = $state<any[]>([]);
	let rides = $state<any[]>([]);
	let parcels = $state<any[]>([]);

	// Selected driver per entity ID for 1-click assignment
	let selectedDriverMap = $state<Record<string, string>>({});
	let lastServerDriverMap: Record<string, string | null> = {};
	let busyActionMap = $state<Record<string, string>>({});

	// Manual Booking Modal
	let showBookModal = $state(false);
	let bookMode = $state<'ride' | 'parcel'>('ride');
	let bookingSubmitting = $state(false);
	let rideForm = $state(createDefaultRideForm());
	let parcelForm = $state(createDefaultParcelForm());

	// Cancel Confirmation Modal
	let cancelConfirm = $state<{
		entityType: EntityType;
		entityId: string;
		label: string;
		reason: string;
	} | null>(null);

	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let clockTimer: ReturnType<typeof setInterval> | null = null;

	function formatBDT(paisa?: number): string {
		if (isBn) {
			return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('bn-BD');
		}
		return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('en-US');
	}

	function formatBDTPlain(bdt?: number): string {
		if (isBn) {
			return '৳' + Math.round(Number(bdt || 0)).toLocaleString('bn-BD');
		}
		return '৳' + Math.round(Number(bdt || 0)).toLocaleString('en-US');
	}

	function driverWorkload(d: DispatchDriver): number {
		if (typeof d.active_total === 'number' && Number.isFinite(d.active_total)) {
			return d.active_total;
		}
		return Number(d.active_orders || 0) + Number(d.active_rides || 0) + Number(d.active_parcels || 0);
	}

	function driverOptionLabel(d: DispatchDriver): string {
		const icon = d.status === 'online' ? '🟢' : d.status === 'busy' ? '🟡' : '⚪';
		const load = driverWorkload(d);
		const plate = d.vehicle_number ? ` · ${d.vehicle_number}` : '';
		const actLabel = isBn ? 'অ্যাক্টিভ' : 'Active';
		return `${icon} ${d.full_name} (${d.vehicle_type}${plate}) ★${Number(d.rating_avg || 5).toFixed(1)} (${actLabel}: ${formatDigits(load)})`;
	}

	function timeAgo(iso?: string, referenceMs = nowTick): string {
		if (!iso) return '';
		const ts = Date.parse(iso);
		if (!Number.isFinite(ts)) return '';
		const diffSec = Math.max(0, Math.floor((referenceMs - ts) / 1000));
		if (diffSec < 60) return isBn ? 'এইমাত্র' : 'Just now';
		const diffMin = Math.floor(diffSec / 60);
		if (diffMin < 60) return isBn ? `${formatDigits(diffMin)} মি. আগে` : `${diffMin}m ago`;
		const diffHr = Math.floor(diffMin / 60);
		if (diffHr < 24) return isBn ? `${formatDigits(diffHr)} ঘণ্টা আগে` : `${diffHr}h ago`;
		const diffDay = Math.floor(diffHr / 24);
		return isBn ? `${formatDigits(diffDay)} দিন আগে` : `${diffDay}d ago`;
	}
	const timeAgoBn = timeAgo;

	function isSlaDelayed(iso?: string, isUnassigned = false, referenceMs = nowTick): boolean {
		if (!isUnassigned || !iso) return false;
		const ts = Date.parse(iso);
		if (!Number.isFinite(ts)) return false;
		return referenceMs - ts > 15 * 60 * 1000;
	}

	function toValidCoord(lat: unknown, lng: unknown): [number, number] | null {
		if (lat === null || lat === undefined || lng === null || lng === undefined) return null;
		const nLat = Number(lat);
		const nLng = Number(lng);
		if (!Number.isFinite(nLat) || !Number.isFinite(nLng)) return null;
		if (nLat === 0 && nLng === 0) return null;
		if (Math.abs(nLat) > 90 || Math.abs(nLng) > 180) return null;
		return [nLat, nLng];
	}

	function haversineKm(lat1: number, lng1: number, lat2: number, lng2: number): number {
		const R = 6371;
		const toRad = (deg: number) => (deg * Math.PI) / 180;
		const dLat = toRad(lat2 - lat1);
		const dLng = toRad(lng2 - lng1);
		const a =
			Math.sin(dLat / 2) * Math.sin(dLat / 2) +
			Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLng / 2) * Math.sin(dLng / 2);
		return 2 * R * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
	}

	function matchDhakaPreset(input: string): DhakaPreset | null {
		const normalized = input.trim().toLowerCase();
		if (!normalized) return null;
		// Check specific aliases first (e.g., গুলশান ২ before গুলশান ১)
		for (const p of DHAKA_PRESETS) {
			if (normalized.includes(p.nameBn.toLowerCase()) || normalized.includes(p.nameEn.toLowerCase())) return p;
			for (const alias of p.aliases) {
				if (normalized.includes(alias.toLowerCase())) return p;
			}
		}
		return null;
	}

	function applyRidePreset(field: 'pickup' | 'dropoff', preset: DhakaPreset) {
		if (field === 'pickup') {
			rideForm.pickup_address = isBn ? preset.addressBn : preset.addressEn;
			rideForm.pickup_lat = preset.lat;
			rideForm.pickup_lng = preset.lng;
		} else {
			rideForm.dropoff_address = isBn ? preset.addressBn : preset.addressEn;
			rideForm.dropoff_lat = preset.lat;
			rideForm.dropoff_lng = preset.lng;
		}
	}

	function applyParcelPreset(field: 'pickup' | 'dropoff', preset: DhakaPreset) {
		if (field === 'pickup') {
			parcelForm.pickup_address = isBn ? preset.addressBn : preset.addressEn;
			parcelForm.pickup_lat = preset.lat;
			parcelForm.pickup_lng = preset.lng;
		} else {
			parcelForm.dropoff_address = isBn ? preset.addressBn : preset.addressEn;
			parcelForm.dropoff_lat = preset.lat;
			parcelForm.dropoff_lng = preset.lng;
		}
	}

	function syncRideAddressCoords(field: 'pickup' | 'dropoff') {
		const text = field === 'pickup' ? rideForm.pickup_address : rideForm.dropoff_address;
		const matched = matchDhakaPreset(text);
		if (matched) {
			if (field === 'pickup') {
				rideForm.pickup_lat = matched.lat;
				rideForm.pickup_lng = matched.lng;
			} else {
				rideForm.dropoff_lat = matched.lat;
				rideForm.dropoff_lng = matched.lng;
			}
		}
	}

	function syncParcelAddressCoords(field: 'pickup' | 'dropoff') {
		const text = field === 'pickup' ? parcelForm.pickup_address : parcelForm.dropoff_address;
		const matched = matchDhakaPreset(text);
		if (matched) {
			if (field === 'pickup') {
				parcelForm.pickup_lat = matched.lat;
				parcelForm.pickup_lng = matched.lng;
			} else {
				parcelForm.dropoff_lat = matched.lat;
				parcelForm.dropoff_lng = matched.lng;
			}
		}
	}

	function statusBadgeClass(status?: string): string {
		const st = (status || '').toLowerCase();
		if (['delivered', 'completed'].includes(st)) {
			return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800';
		}
		if (['cancelled', 'refunded'].includes(st)) {
			return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800';
		}
		if (['picked_up', 'in_transit', 'out_for_delivery', 'in_progress'].includes(st)) {
			return 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800';
		}
		if (['confirmed', 'preparing', 'ready', 'accepted', 'arrived', 'rider_assigned'].includes(st)) {
			return 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800';
		}
		return 'bg-amber-50 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800';
	}

	function driverStatusLabel(status?: string): string {
		const st = (status || '').toLowerCase();
		if (st === 'online') return isBn ? 'অনলাইন' : 'Online';
		if (st === 'busy') return isBn ? 'ব্যস্ত' : 'Busy';
		return isBn ? 'অফলাইন' : 'Offline';
	}

	function getOrderNextAction(status?: string): { status: string; label: string } | null {
		const st = (status || '').toLowerCase();
		if (st === 'pending') return { status: 'confirmed', label: isBn ? 'কনফার্ম' : 'Confirm' };
		if (st === 'confirmed') return { status: 'preparing', label: isBn ? 'প্রস্তুতি' : 'Preparing' };
		if (st === 'preparing') return { status: 'ready', label: isBn ? 'প্রস্তুত' : 'Ready' };
		if (st === 'ready') return { status: 'picked_up', label: isBn ? 'পিকআপ' : 'Pickup' };
		if (['picked_up', 'in_transit', 'out_for_delivery'].includes(st)) {
			return { status: 'delivered', label: isBn ? 'ডেলিভারড' : 'Delivered' };
		}
		return null;
	}

	function isOrderTerminal(o: any): boolean {
		const st = (o.status || '').toLowerCase();
		return ['delivered', 'cancelled', 'refunded'].includes(st);
	}

	function isOrderUnassigned(o: any): boolean {
		return !o.driver_id && !isOrderTerminal(o);
	}

	function isRideTerminal(r: any): boolean {
		const st = (r.status || '').toLowerCase();
		return ['completed', 'cancelled'].includes(st);
	}

	function isRideUnassigned(r: any): boolean {
		return !r.driver_id && (r.status || '').toLowerCase() === 'requested';
	}

	function isParcelTerminal(p: any): boolean {
		const st = (p.status || '').toLowerCase();
		return ['delivered', 'cancelled'].includes(st);
	}

	function isParcelUnassigned(p: any): boolean {
		return !p.driver_id && (p.status || '').toLowerCase() === 'placed';
	}

	let driverById = $derived.by(() => {
		const map: Record<string, DispatchDriver> = {};
		for (const d of drivers) {
			map[d.id] = d;
		}
		return map;
	});

	function getSelectionWarnings(driverId?: string, rideVehicleType?: string): string[] {
		if (!driverId) return [];
		const drv = driverById[driverId];
		if (!drv) return [];
		const warns: string[] = [];
		if ((drv.status || '').toLowerCase() === 'offline') {
			warns.push(isBn ? 'নির্বাচিত রাইডার অফলাইন আছেন' : 'Selected rider is currently offline');
		}
		if (rideVehicleType) {
			const reqV = rideVehicleType.toLowerCase();
			const drvV = (drv.vehicle_type || '').toLowerCase();
			if (['car', 'premium'].includes(reqV) && ['bicycle', 'motorcycle', 'bike'].includes(drvV)) {
				warns.push(isBn ? `যানবাহন অমিল: ${reqV} রাইডে ${drvV} রাইডার` : `Vehicle mismatch: ${drvV} rider for ${reqV} ride`);
			}
		}
		return warns;
	}

	let offlineDriverCount = $derived(
		typeof stats.offline_drivers === 'number' && stats.offline_drivers >= 0
			? stats.offline_drivers
			: Math.max(0, stats.total_drivers - stats.online_drivers - stats.busy_drivers)
	);

	let filteredFleetDrivers = $derived.by(() => {
		if (fleetStatusFilter === 'all') return drivers;
		return drivers.filter((d) => {
			const st = (d.status || '').toLowerCase();
			if (fleetStatusFilter === 'offline') return st !== 'online' && st !== 'busy';
			return st === fleetStatusFilter;
		});
	});

	let mapMarkers = $derived.by<MapMarker[]>(() => {
		const list: MapMarker[] = [];

		// 1. All drivers with valid GPS coordinates
		for (const d of drivers) {
			const coord = toValidCoord(d.lat, d.lng);
			if (!coord) continue;
			const st = (d.status || '').toLowerCase();
			const color = st === 'online' ? '#10B981' : st === 'busy' ? '#F59E0B' : '#94A3B8';
			const load = driverWorkload(d);
			const phoneHtml = d.phone
				? `<div style="margin-top:4px;"><a href="tel:${escapeHtml(d.phone)}" style="color:#5B4DFF;font-weight:700;text-decoration:underline;">📞 ${escapeHtml(d.phone)}</a></div>`
				: '';
			const plate = d.vehicle_number ? ` · ${escapeHtml(d.vehicle_number)}` : '';
			list.push({
				id: `driver-${d.id}`,
				lat: coord[0],
				lng: coord[1],
				kind: 'rider',
				color,
				label: d.full_name,
				popup: `<div style="font-size:12px;line-height:1.45;min-width:160px;">
					<div style="font-weight:800;color:#0f172a;">${escapeHtml(d.full_name)}</div>
					<div style="color:#475569;margin-top:2px;">${isBn ? 'স্ট্যাটাস' : 'Status'}: <b>${escapeHtml(driverStatusLabel(d.status))}</b></div>
					<div style="color:#475569;">${isBn ? 'যানবাহন' : 'Vehicle'}: ${escapeHtml(d.vehicle_type)}${plate}</div>
					<div style="color:#475569;">${isBn ? 'অ্যাক্টিভ কাজ' : 'Active Tasks'}: <b>${escapeHtml(formatDigits(load))}</b> (${isBn ? 'অর্ডার' : 'Orders'}: ${escapeHtml(formatDigits(d.active_orders ?? 0))}, ${isBn ? 'রাইড' : 'Rides'}: ${escapeHtml(formatDigits(d.active_rides ?? 0))}, ${isBn ? 'পার্সেল' : 'Parcels'}: ${escapeHtml(formatDigits(d.active_parcels ?? 0))})</div>
					${phoneHtml}
				</div>`
			});
		}

		// 2. Active / unassigned order pickup & dropoff markers
		for (const o of orders) {
			if (isOrderTerminal(o)) continue;
			const pickupCoord = toValidCoord(o.merchant_lat ?? o.pickup_lat, o.merchant_lng ?? o.pickup_lng);
			if (pickupCoord) {
				list.push({
					id: `order-p-${o.id}`,
					lat: pickupCoord[0],
					lng: pickupCoord[1],
					kind: 'restaurant',
					label: `#${o.order_number}`,
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#5B4DFF;">${isBn ? 'অর্ডার' : 'Order'} #${escapeHtml(o.order_number)} (${isBn ? 'পিকআপ' : 'Pickup'})</div>
						<div>${isBn ? 'মার্চেন্ট' : 'Merchant'}: <b>${escapeHtml(o.merchant_name)}</b></div>
						<div>${isBn ? 'স্ট্যাটাস' : 'Status'}: ${escapeHtml(o.status)}</div>
					</div>`
				});
			}
			const dropCoord = toValidCoord(o.delivery_lat ?? o.dropoff_lat, o.delivery_lng ?? o.dropoff_lng);
			if (dropCoord) {
				list.push({
					id: `order-d-${o.id}`,
					lat: dropCoord[0],
					lng: dropCoord[1],
					kind: 'customer',
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#059669;">${isBn ? 'অর্ডার' : 'Order'} #${escapeHtml(o.order_number)} (${isBn ? 'ডেলিভারি' : 'Delivery'})</div>
						<div>${isBn ? 'কাস্টমার' : 'Customer'}: <b>${escapeHtml(o.customer_name)}</b></div>
						<div>${escapeHtml(o.delivery_address)}</div>
					</div>`
				});
			}
		}

		// 3. Active / unassigned ride pickup & dropoff markers
		for (const r of rides) {
			if (isRideTerminal(r)) continue;
			const pickupCoord = toValidCoord(r.pickup_lat, r.pickup_lng);
			if (pickupCoord) {
				list.push({
					id: `ride-p-${r.id}`,
					lat: pickupCoord[0],
					lng: pickupCoord[1],
					kind: 'restaurant',
					color: '#6366F1',
					label: `${isBn ? 'রাইড' : 'Ride'} · ${r.passenger_name}`,
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#4F46E5;">${isBn ? 'প্যাসেঞ্জার রাইড পিকআপ' : 'Passenger Ride Pickup'}</div>
						<div>${isBn ? 'প্যাসেঞ্জার' : 'Passenger'}: <b>${escapeHtml(r.passenger_name)}</b></div>
						<div>${escapeHtml(r.pickup_address)}</div>
					</div>`
				});
			}
			const dropCoord = toValidCoord(r.dropoff_lat, r.dropoff_lng);
			if (dropCoord) {
				list.push({
					id: `ride-d-${r.id}`,
					lat: dropCoord[0],
					lng: dropCoord[1],
					kind: 'customer',
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#059669;">${isBn ? 'রাইড গন্তব্য' : 'Ride Destination'}</div>
						<div>${escapeHtml(r.dropoff_address)}</div>
					</div>`
				});
			}
		}

		// 4. Active / unassigned parcel pickup & dropoff markers
		for (const p of parcels) {
			if (isParcelTerminal(p)) continue;
			const pickupCoord = toValidCoord(p.pickup_lat, p.pickup_lng);
			if (pickupCoord) {
				list.push({
					id: `parcel-p-${p.id}`,
					lat: pickupCoord[0],
					lng: pickupCoord[1],
					kind: 'restaurant',
					color: '#EC4899',
					label: `#${p.tracking_code}`,
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#DB2777;">${isBn ? 'পার্সেল' : 'Parcel'} #${escapeHtml(p.tracking_code)} (${isBn ? 'পিকআপ' : 'Pickup'})</div>
						<div>${isBn ? 'প্রেরক' : 'Sender'}: <b>${escapeHtml(p.sender_name)}</b></div>
						<div>${escapeHtml(p.pickup_address)}</div>
					</div>`
				});
			}
			const dropCoord = toValidCoord(p.dropoff_lat, p.dropoff_lng);
			if (dropCoord) {
				list.push({
					id: `parcel-d-${p.id}`,
					lat: dropCoord[0],
					lng: dropCoord[1],
					kind: 'customer',
					popup: `<div style="font-size:12px;line-height:1.45;">
						<div style="font-weight:800;color:#059669;">${isBn ? 'পার্সেল' : 'Parcel'} #${escapeHtml(p.tracking_code)} (${isBn ? 'ড্রপ-অফ' : 'Drop-off'})</div>
						<div>${isBn ? 'প্রাপক' : 'Receiver'}: <b>${escapeHtml(p.receiver_name)}</b></div>
						<div>${escapeHtml(p.dropoff_address)}</div>
					</div>`
				});
			}
		}

		return list;
	});

	let mapCounts = $derived.by(() => {
		let ridersOnMap = 0;
		let pickupsOnMap = 0;
		let dropoffsOnMap = 0;
		for (const m of mapMarkers) {
			if (m.kind === 'rider') ridersOnMap++;
			else if (m.kind === 'restaurant') pickupsOnMap++;
			else if (m.kind === 'customer') dropoffsOnMap++;
		}
		return { ridersOnMap, pickupsOnMap, dropoffsOnMap };
	});

	function matchesOrderStatus(o: any, filter: StatusFilter): boolean {
		const st = (o.status || '').toLowerCase();
		if (filter === 'all') return true;
		if (filter === 'unassigned') return isOrderUnassigned(o);
		if (filter === 'active') return !isOrderTerminal(o);
		if (filter === 'done') return st === 'delivered';
		if (filter === 'cancelled') return st === 'cancelled' || st === 'refunded';
		return true;
	}

	function matchesRideStatus(r: any, filter: StatusFilter): boolean {
		const st = (r.status || '').toLowerCase();
		if (filter === 'all') return true;
		if (filter === 'unassigned') return isRideUnassigned(r);
		if (filter === 'active') return !isRideTerminal(r);
		if (filter === 'done') return st === 'completed';
		if (filter === 'cancelled') return st === 'cancelled';
		return true;
	}

	function matchesParcelStatus(p: any, filter: StatusFilter): boolean {
		const st = (p.status || '').toLowerCase();
		if (filter === 'all') return true;
		if (filter === 'unassigned') return isParcelUnassigned(p);
		if (filter === 'active') return !isParcelTerminal(p);
		if (filter === 'done') return st === 'delivered';
		if (filter === 'cancelled') return st === 'cancelled';
		return true;
	}

	let filteredOrders = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return orders.filter((o) => {
			if (!matchesOrderStatus(o, statusFilter)) return false;
			if (!q) return true;
			return (
				String(o.order_number || '').toLowerCase().includes(q) ||
				String(o.customer_name || '').toLowerCase().includes(q) ||
				String(o.customer_phone || '').toLowerCase().includes(q) ||
				String(o.merchant_name || '').toLowerCase().includes(q) ||
				String(o.delivery_address || '').toLowerCase().includes(q) ||
				String(o.driver_name || '').toLowerCase().includes(q) ||
				String(o.handover_pin || '').toLowerCase().includes(q) ||
				String(o.delivery_otp || '').toLowerCase().includes(q)
			);
		});
	});

	let filteredRides = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return rides.filter((r) => {
			if (!matchesRideStatus(r, statusFilter)) return false;
			if (!q) return true;
			return (
				String(r.passenger_name || '').toLowerCase().includes(q) ||
				String(r.passenger_phone || '').toLowerCase().includes(q) ||
				String(r.pickup_address || '').toLowerCase().includes(q) ||
				String(r.dropoff_address || '').toLowerCase().includes(q) ||
				String(r.driver_name || '').toLowerCase().includes(q) ||
				String(r.start_pin || '').toLowerCase().includes(q)
			);
		});
	});

	let filteredParcels = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return parcels.filter((p) => {
			if (!matchesParcelStatus(p, statusFilter)) return false;
			if (!q) return true;
			return (
				String(p.tracking_code || '').toLowerCase().includes(q) ||
				String(p.sender_name || '').toLowerCase().includes(q) ||
				String(p.sender_phone || '').toLowerCase().includes(q) ||
				String(p.receiver_name || '').toLowerCase().includes(q) ||
				String(p.receiver_phone || '').toLowerCase().includes(q) ||
				String(p.pickup_address || '').toLowerCase().includes(q) ||
				String(p.dropoff_address || '').toLowerCase().includes(q) ||
				String(p.driver_name || '').toLowerCase().includes(q) ||
				String(p.pickup_pin || '').toLowerCase().includes(q) ||
				String(p.delivery_otp || '').toLowerCase().includes(q)
			);
		});
	});

	let activeTabStatusCounts = $derived.by<Record<StatusFilter, number>>(() => {
		const counts: Record<StatusFilter, number> = {
			all: 0,
			unassigned: 0,
			active: 0,
			done: 0,
			cancelled: 0
		};
		if (activeTab === 'orders') {
			counts.all = orders.length;
			for (const o of orders) {
				if (matchesOrderStatus(o, 'unassigned')) counts.unassigned++;
				if (matchesOrderStatus(o, 'active')) counts.active++;
				if (matchesOrderStatus(o, 'done')) counts.done++;
				if (matchesOrderStatus(o, 'cancelled')) counts.cancelled++;
			}
		} else if (activeTab === 'rides') {
			counts.all = rides.length;
			for (const r of rides) {
				if (matchesRideStatus(r, 'unassigned')) counts.unassigned++;
				if (matchesRideStatus(r, 'active')) counts.active++;
				if (matchesRideStatus(r, 'done')) counts.done++;
				if (matchesRideStatus(r, 'cancelled')) counts.cancelled++;
			}
		} else {
			counts.all = parcels.length;
			for (const p of parcels) {
				if (matchesParcelStatus(p, 'unassigned')) counts.unassigned++;
				if (matchesParcelStatus(p, 'active')) counts.active++;
				if (matchesParcelStatus(p, 'done')) counts.done++;
				if (matchesParcelStatus(p, 'cancelled')) counts.cancelled++;
			}
		}
		return counts;
	});

	// Live Ride & Parcel Booking Estimate Previews
	let rideEstimate = $derived.by(() => {
		const rawDist = haversineKm(
			rideForm.pickup_lat,
			rideForm.pickup_lng,
			rideForm.dropoff_lat,
			rideForm.dropoff_lng
		);
		const distKm = rawDist < 0.5 ? 1.5 : rawDist;
		let base = 25;
		let perKm = 12;
		if (rideForm.vehicle_type === 'car') {
			base = 60;
			perKm = 20;
		} else if (rideForm.vehicle_type === 'premium') {
			base = 100;
			perKm = 35;
		} else if (rideForm.vehicle_type === 'shuttle') {
			base = 15;
			perKm = 8;
		}
		const fareBDT = Math.round(base + distKm * perKm);
		const durationMin = Math.max(5, Math.round(distKm * 3.5));
		return { distKm, fareBDT, durationMin };
	});

	let parcelEstimate = $derived.by(() => {
		const distKm = haversineKm(
			parcelForm.pickup_lat,
			parcelForm.pickup_lng,
			parcelForm.dropoff_lat,
			parcelForm.dropoff_lng
		);
		const weight = Math.max(0.5, Number(parcelForm.weight_kg) || 1.0);
		let feeBDT = Math.round(60 + Math.max(0, distKm - 3.0) * 8.0 + Math.max(0, weight - 1.0) * 20.0);
		if (feeBDT < 60) feeBDT = 60;
		if (parcelForm.is_fragile) feeBDT += 30;
		return { distKm, feeBDT, weight };
	});

	function pickBestDefaultDriver(list: DispatchDriver[]): string {
		if (!list.length) return '';
		const online = list
			.filter((d) => (d.status || '').toLowerCase() === 'online')
			.sort((a, b) => {
				const diff = driverWorkload(a) - driverWorkload(b);
				if (diff !== 0) return diff;
				return Number(b.rating_avg || 0) - Number(a.rating_avg || 0);
			});
		if (online.length > 0) return online[0].id;

		const sorted = [...list].sort((a, b) => {
			const diff = driverWorkload(a) - driverWorkload(b);
			if (diff !== 0) return diff;
			return Number(b.rating_avg || 0) - Number(a.rating_avg || 0);
		});
		return sorted[0]?.id || '';
	}

	async function loadOverview(silent = false) {
		if (!silent) refreshing = true;
		try {
			const res = await api.get<any>('/admin/dispatch/overview');
			if (res.success && res.data) {
				const incomingStats = res.data.stats || {};
				const totalDrivers = Number(incomingStats.total_drivers ?? (res.data.drivers || []).length);
				const onlineDrivers = Number(incomingStats.online_drivers ?? 0);
				const busyDrivers = Number(incomingStats.busy_drivers ?? 0);
				stats = {
					online_drivers: onlineDrivers,
					busy_drivers: busyDrivers,
					offline_drivers:
						incomingStats.offline_drivers !== undefined
							? Number(incomingStats.offline_drivers)
							: Math.max(0, totalDrivers - onlineDrivers - busyDrivers),
					total_drivers: totalDrivers,
					unassigned_orders: Number(incomingStats.unassigned_orders ?? 0),
					unassigned_rides: Number(incomingStats.unassigned_rides ?? 0),
					unassigned_parcels: Number(incomingStats.unassigned_parcels ?? 0)
				};

				drivers = res.data.drivers || [];
				orders = res.data.orders || [];
				rides = res.data.rides || [];
				parcels = res.data.parcels || [];
				nowTick = Date.now();

				const defaultDriverId = pickBestDefaultDriver(drivers);
				const validDriverIds = new Set(drivers.map((d) => d.id));
				const allItems = [...orders, ...rides, ...parcels];
				for (const item of allItems) {
					const serverDriverId = item.driver_id ? String(item.driver_id) : '';
					if (serverDriverId) {
						// Always sync server assignment so concurrent updates reflect immediately
						selectedDriverMap[item.id] = serverDriverId;
					} else {
						const currentSel = selectedDriverMap[item.id];
						const wasAssignedOnServer = Boolean(lastServerDriverMap[item.id]);
						if (!currentSel || !validDriverIds.has(currentSel) || wasAssignedOnServer) {
							selectedDriverMap[item.id] = defaultDriverId;
						}
					}
					lastServerDriverMap[item.id] = serverDriverId || null;
				}
			}
		} catch (err) {
			if (!silent) toast.error(extractErrorMessage(err, isBn ? 'ডিসপ্যাচ ডাটা লোড করা যায়নি' : 'Failed to load dispatch data'));
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function assignRider(entityType: EntityType, entityId: string) {
		const driverId = selectedDriverMap[entityId];
		if (!driverId) {
			toast.error(isBn ? 'অনুগ্রহ করে একজন রাইডার নির্বাচন করুন' : 'Please select a rider');
			return;
		}
		busyActionMap[entityId] = 'assign';
		try {
			const res = await api.post('/admin/dispatch/assign', {
				entity_type: entityType,
				entity_id: entityId,
				driver_id: driverId
			});
			if (res.success) {
				toast.success(res.message || (isBn ? 'রাইডার সফলভাবে অ্যাসাইন হয়েছে!' : 'Rider assigned successfully!'));
				await loadOverview(true);
			} else {
				toast.error(res.error || res.message || (isBn ? 'রাইডার অ্যাসাইন করা যায়নি' : 'Failed to assign rider'));
			}
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'রাইডার অ্যাসাইন করা যায়নি' : 'Failed to assign rider'));
		} finally {
			delete busyActionMap[entityId];
		}
	}

	async function autoAssignRider(entityType: EntityType, entityId: string) {
		busyActionMap[entityId] = 'auto';
		try {
			const res = await api.post('/admin/dispatch/auto-assign', {
				entity_type: entityType,
				entity_id: entityId
			});
			if (res.success) {
				toast.success(res.message || (isBn ? 'অটো রাইডার অ্যাসাইন সফল হয়েছে!' : 'Auto-dispatch successfully assigned rider!'));
				await loadOverview(true);
			} else {
				toast.error(res.error || res.message || (isBn ? 'অটো অ্যাসাইন করা যায়নি' : 'Failed to auto-assign rider'));
			}
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'অটো অ্যাসাইন করা যায়নি' : 'Failed to auto-assign rider'));
		} finally {
			delete busyActionMap[entityId];
		}
	}

	async function unassignRider(entityType: EntityType, entityId: string) {
		busyActionMap[entityId] = 'unassign';
		try {
			const res = await api.post('/admin/dispatch/unassign', {
				entity_type: entityType,
				entity_id: entityId
			});
			if (res.success) {
				toast.success(res.message || (isBn ? 'রাইডার আন-অ্যাসাইন করা হয়েছে' : 'Rider unassigned successfully'));
				await loadOverview(true);
			} else {
				toast.error(res.error || res.message || (isBn ? 'আন-অ্যাসাইন করা যায়নি' : 'Failed to unassign rider'));
			}
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'আন-অ্যাসাইন করা যায়নি' : 'Failed to unassign rider'));
		} finally {
			delete busyActionMap[entityId];
		}
	}

	async function updateStatus(entityType: EntityType, entityId: string, status: string, reason = '') {
		busyActionMap[entityId] = `status:${status}`;
		try {
			const res = await api.put('/admin/dispatch/status', {
				entity_type: entityType,
				entity_id: entityId,
				status,
				reason: reason.trim() || undefined
			});
			if (res.success) {
				toast.success(res.message || (isBn ? 'স্ট্যাটাস সফলভাবে আপডেট হয়েছে!' : 'Status updated successfully!'));
				await loadOverview(true);
			} else {
				toast.error(res.error || res.message || (isBn ? 'স্ট্যাটাস আপডেট করা যায়নি' : 'Failed to update status'));
			}
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'স্ট্যাটাস আপডেট করা যায়নি' : 'Failed to update status'));
		} finally {
			delete busyActionMap[entityId];
		}
	}

	function requestCancel(entityType: EntityType, entityId: string, label: string) {
		cancelConfirm = { entityType, entityId, label, reason: '' };
	}

	async function confirmCancelAction() {
		if (!cancelConfirm) return;
		const { entityType, entityId, reason } = cancelConfirm;
		cancelConfirm = null;
		await updateStatus(entityType, entityId, 'cancelled', reason);
	}

	function closeBookModal() {
		if (bookingSubmitting) return;
		showBookModal = false;
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			if (cancelConfirm) {
				cancelConfirm = null;
			} else if (showBookModal) {
				closeBookModal();
			}
		}
	}

	async function submitManualBooking() {
		bookingSubmitting = true;
		try {
			if (bookMode === 'ride') {
				if (!rideForm.pickup_address.trim() || !rideForm.dropoff_address.trim()) {
					toast.error(isBn ? 'পিকআপ ও গন্তব্যের ঠিকানা দিন' : 'Please provide pickup and destination address');
					return;
				}
				const res = await api.post<any>('/admin/dispatch/book-ride', {
					customer_phone: rideForm.customer_phone.trim(),
					vehicle_type: rideForm.vehicle_type,
					pickup_address: rideForm.pickup_address.trim(),
					pickup_lat: rideForm.pickup_lat,
					pickup_lng: rideForm.pickup_lng,
					dropoff_address: rideForm.dropoff_address.trim(),
					dropoff_lat: rideForm.dropoff_lat,
					dropoff_lng: rideForm.dropoff_lng,
					payment_method: rideForm.payment_method,
					driver_id: rideForm.driver_id
				});
				if (res.success && res.data) {
					toast.success(isBn ? `রাইড বুকিং সফল! স্টার্ট PIN: ${res.data.start_pin}` : `Ride booked successfully! Start PIN: ${res.data.start_pin}`);
					rideForm = createDefaultRideForm();
					showBookModal = false;
					activeTab = 'rides';
					statusFilter = 'all';
					await loadOverview(true);
				} else {
					toast.error(res.error || res.message || (isBn ? 'রাইড বুক করা যায়নি' : 'Failed to book ride'));
				}
			} else {
				if (!parcelForm.pickup_address.trim() || !parcelForm.receiver_name.trim() || !parcelForm.receiver_phone.trim() || !parcelForm.dropoff_address.trim()) {
					toast.error(isBn ? 'পিকআপ ঠিকানা এবং প্রাপকের নাম, ফোন ও ঠিকানা দিন' : 'Please provide pickup address and receiver name, phone & address');
					return;
				}
				const res = await api.post<any>('/admin/dispatch/book-parcel', {
					sender_name: parcelForm.sender_name.trim(),
					sender_phone: parcelForm.sender_phone.trim(),
					pickup_address: parcelForm.pickup_address.trim(),
					pickup_lat: parcelForm.pickup_lat,
					pickup_lng: parcelForm.pickup_lng,
					receiver_name: parcelForm.receiver_name.trim(),
					receiver_phone: parcelForm.receiver_phone.trim(),
					dropoff_address: parcelForm.dropoff_address.trim(),
					dropoff_lat: parcelForm.dropoff_lat,
					dropoff_lng: parcelForm.dropoff_lng,
					parcel_category: parcelForm.parcel_category,
					weight_kg: Number(parcelForm.weight_kg) || 1.0,
					cod_amount_bdt: Number(parcelForm.cod_amount_bdt) || 0,
					is_fragile: Boolean(parcelForm.is_fragile),
					driver_id: parcelForm.driver_id,
					notes: parcelForm.notes.trim()
				});
				if (res.success && res.data) {
					toast.success(isBn ? `পার্সেল বুকিং সফল (#${res.data.tracking_code})! পিকআপ PIN: ${res.data.pickup_pin}` : `Parcel booked successfully (#${res.data.tracking_code})! Pickup PIN: ${res.data.pickup_pin}`);
					parcelForm = createDefaultParcelForm();
					showBookModal = false;
					activeTab = 'parcels';
					statusFilter = 'all';
					await loadOverview(true);
				} else {
					toast.error(res.error || res.message || (isBn ? 'পার্সেল বুক করা যায়নি' : 'Failed to book parcel'));
				}
			}
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'ম্যানুয়াল বুকিং সম্পন্ন করা যায়নি' : 'Failed to complete manual booking'));
		} finally {
			bookingSubmitting = false;
		}
	}

	onMount(async () => {
		await loadOverview(false);
		pollTimer = setInterval(() => {
			if (autoRefresh) loadOverview(true);
		}, 8000);
		clockTimer = setInterval(() => {
			nowTick = Date.now();
		}, 30000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
		if (clockTimer) clearInterval(clockTimer);
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
	<title>{isBn ? 'অ্যাডমিন ডিসপ্যাচ কন্ট্রোল সেন্টার | KAZI Admin' : 'Admin Dispatch Control Center | KAZI Admin'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Top Command Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800">
		<div>
			<h1 class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<Bike class="w-7 h-7 text-[#5B4DFF]" />
				<span>{isBn ? 'অ্যাডমিন ডিসপ্যাচ কন্ট্রোল সেন্টার' : 'Admin Dispatch Control Center'}</span>
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				{isBn ? 'ফুড অর্ডার, প্যাসেঞ্জার রাইড ও পার্সেল — সব ভার্টিক্যালে ১-ক্লিক অটো/ম্যানুয়াল ডিসপ্যাচ, লাইভ ম্যাপ ও ফোন বুকিং' : 'Food orders, passenger rides & parcels — 1-click auto/manual dispatch, live map & phone booking across all verticals'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				onclick={() => (showBookModal = true)}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black h-9 px-4 cursor-pointer shadow-sm"
			>
				<Plus class="w-4 h-4 mr-1.5" /> {isBn ? "নতুন রাইডার বুক করুন" : "Book New Rider"}
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (showMapPanel = !showMapPanel)}
				class="rounded-xl text-xs font-bold h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800 {showMapPanel
					? 'border-[#5B4DFF]/50 text-[#5B4DFF] bg-[#5B4DFF]/5 dark:border-[#5B4DFF]/60 dark:text-indigo-300'
					: ''}"
			>
				<MapIcon class="w-3.5 h-3.5 mr-1.5" />
				{isBn ? 'ম্যাপ ও ফ্লিট' : 'Map & Fleet'}
				{#if showMapPanel}
					<ChevronUp class="w-3.5 h-3.5 ml-1" />
				{:else}
					<ChevronDown class="w-3.5 h-3.5 ml-1" />
				{/if}
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (autoRefresh = !autoRefresh)}
				class="rounded-xl text-xs h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" /> {isBn ? 'অটো' : 'Auto'}: {autoRefresh ? (isBn ? 'চালু' : 'ON') : (isBn ? 'বন্ধ' : 'OFF')}
			</Button>
			<Button
				variant="outline"
				size="icon"
				onclick={() => loadOverview(false)}
				disabled={refreshing}
				class="h-9 w-9 rounded-xl cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
				aria-label={isBn ? "ডাটা রিফ্রেশ করুন" : "Refresh data"}
			>
				<RefreshCw class="w-4 h-4 {refreshing ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- 5 Clickable Live KPI Cards -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3.5">
		<button
			type="button"
			onclick={() => {
				showMapPanel = !showMapPanel;
				if (showMapPanel) fleetStatusFilter = 'online';
			}}
			class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-emerald-200/80 bg-emerald-50/50 hover:bg-emerald-50 dark:border-emerald-900/70 dark:bg-emerald-950/30 dark:hover:bg-emerald-950/50 {showMapPanel && fleetStatusFilter !== 'busy'
				? 'ring-2 ring-emerald-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
				: ''}"
		>
			<p class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400 flex items-center gap-1">
				<Radio class="w-3.5 h-3.5 animate-pulse" /> {isBn ? "অনলাইন রাইডার" : "Online Riders"}
			</p>
			<p class="text-2xl font-black text-emerald-700 dark:text-emerald-300 font-mono mt-1">{stats.online_drivers}</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">
				{isBn ? `মোট: ${formatDigits(stats.total_drivers)} · অফলাইন: ${formatDigits(offlineDriverCount)}` : `Total: ${stats.total_drivers} · Offline: ${offlineDriverCount}`}
			</p>
		</button>

		<button
			type="button"
			onclick={() => {
				showMapPanel = !showMapPanel;
				if (showMapPanel) fleetStatusFilter = 'busy';
			}}
			class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-amber-200/80 bg-amber-50/50 hover:bg-amber-50 dark:border-amber-900/70 dark:bg-amber-950/30 dark:hover:bg-amber-950/50 {showMapPanel && fleetStatusFilter === 'busy'
				? 'ring-2 ring-amber-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
				: ''}"
		>
			<p class="text-[11px] font-bold text-amber-700 dark:text-amber-400">{isBn ? 'ব্যস্ত রাইডার' : 'Busy Riders'}</p>
			<p class="text-2xl font-black text-amber-700 dark:text-amber-300 font-mono mt-1">{stats.busy_drivers}</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? 'ট্রিপ/ডেলিভারিতে আছে' : 'On trip / delivery'}</p>
		</button>

		<button
			type="button"
			onclick={() => {
				activeTab = 'orders';
				statusFilter = 'unassigned';
			}}
			class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-[#5B4DFF]/50 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-[#5B4DFF]/60 {activeTab === 'orders' && statusFilter === 'unassigned'
				? 'ring-2 ring-[#5B4DFF] ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
				: ''}"
		>
			<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি অর্ডার' : 'Unassigned Orders'}</p>
			<p class="text-2xl font-black text-[#5B4DFF] dark:text-indigo-400 font-mono mt-1">{stats.unassigned_orders}</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `মোট: ${formatDigits(orders.length)}` : `Total: ${orders.length}`}</p>
		</button>

		<button
			type="button"
			onclick={() => {
				activeTab = 'rides';
				statusFilter = 'unassigned';
			}}
			class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-indigo-400 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-indigo-500 {activeTab === 'rides' && statusFilter === 'unassigned'
				? 'ring-2 ring-indigo-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
				: ''}"
		>
			<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি রাইড' : 'Unassigned Rides'}</p>
			<p class="text-2xl font-black text-indigo-600 dark:text-indigo-400 font-mono mt-1">{stats.unassigned_rides}</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `মোট: ${formatDigits(rides.length)}` : `Total: ${rides.length}`}</p>
		</button>

		<button
			type="button"
			onclick={() => {
				activeTab = 'parcels';
				statusFilter = 'unassigned';
			}}
			class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-rose-400 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-rose-500 {activeTab === 'parcels' && statusFilter === 'unassigned'
				? 'ring-2 ring-rose-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
				: ''}"
		>
			<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি পার্সেল' : 'Unassigned Parcels'}</p>
			<p class="text-2xl font-black text-rose-600 dark:text-rose-400 font-mono mt-1">{stats.unassigned_parcels}</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `মোট: ${formatDigits(parcels.length)}` : `Total: ${parcels.length}`}</p>
		</button>
	</div>

	<!-- Collapsible Live Fleet & Dispatch Map Panel -->
	{#if showMapPanel}
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
			<!-- Live Dispatch Map -->
			<Card class="lg:col-span-2 rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 overflow-hidden">
				<CardContent class="p-4 space-y-3">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div class="flex items-center gap-2">
							<Navigation class="w-4 h-4 text-[#5B4DFF]" />
							<h2 class="text-sm font-black text-slate-900 dark:text-white">{isBn ? "লাইভ ফ্লিট ও ডিসপ্যাচ ম্যাপ" : "Live Fleet & Dispatch Map"}</h2>
						</div>
						<div class="flex items-center gap-2 text-[11px] font-bold flex-wrap">
							<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
								🏍️ {isBn ? 'রাইডার' : 'Riders'} ({formatDigits(mapCounts.ridersOnMap)})
							</span>
							<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-indigo-50 text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300">
								🍽️ {isBn ? 'পিকআপ' : 'Pickups'} ({formatDigits(mapCounts.pickupsOnMap)})
							</span>
							<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-teal-50 text-teal-700 dark:bg-teal-950/60 dark:text-teal-300">
								🏠 {isBn ? 'ড্রপ-অফ' : 'Drop-offs'} ({formatDigits(mapCounts.dropoffsOnMap)})
							</span>
						</div>
					</div>
					<LeafletMap markers={mapMarkers} height="h-[340px]" zoom={12} fitBounds={true} />
				</CardContent>
			</Card>

			<!-- Rider Fleet Status List -->
			<Card class="lg:col-span-1 rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900">
				<CardContent class="p-4 flex flex-col h-full">
					<div class="flex items-center justify-between gap-2 pb-2.5 border-b border-slate-100 dark:border-slate-800">
						<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-1.5">
							<Radio class="w-4 h-4 text-emerald-500" />
							{isBn ? 'রাইডার ফ্লিট স্ট্যাটাস' : 'Rider Fleet Status'}
						</h2>
						<span class="text-[11px] font-mono font-bold text-slate-500 dark:text-slate-400">
							{filteredFleetDrivers.length}/{drivers.length}
						</span>
					</div>

					<div class="flex items-center gap-1.5 py-2 flex-wrap">
						{#each [
							{ k: 'all', l: isBn ? 'সব' : 'All' },
							{ k: 'online', l: isBn ? 'অনলাইন' : 'Online' },
							{ k: 'busy', l: isBn ? 'ব্যস্ত' : 'Busy' },
							{ k: 'offline', l: isBn ? 'অফলাইন' : 'Offline' }
						] as tab (tab.k)}
							<button
								type="button"
								onclick={() => (fleetStatusFilter = tab.k as 'all' | 'online' | 'busy' | 'offline')}
								class="px-2.5 py-1 rounded-lg text-[10px] font-bold cursor-pointer transition-colors {fleetStatusFilter === tab.k
									? 'bg-[#5B4DFF] text-white'
									: 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'}"
							>
								{tab.l}
							</button>
						{/each}
					</div>

					<div class="space-y-2 overflow-y-auto max-h-[296px] pr-1">
						{#if filteredFleetDrivers.length === 0}
							<div class="py-10 text-center text-xs text-slate-500 dark:text-slate-400">
								{isBn ? 'কোনো রাইডার পাওয়া যায়নি।' : 'No riders found.'}
							</div>
						{:else}
							{#each filteredFleetDrivers as d (d.id)}
								{@const st = (d.status || '').toLowerCase()}
								<div class="p-2.5 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 space-y-1.5">
									<div class="flex items-start justify-between gap-2">
										<div class="min-w-0">
											<div class="flex items-center gap-1.5">
												<span
													class="w-2.5 h-2.5 rounded-full shrink-0 {st === 'online'
														? 'bg-emerald-500'
														: st === 'busy'
															? 'bg-amber-500'
															: 'bg-slate-400'}"
													title={driverStatusLabel(d.status)}
												></span>
												<span class="text-xs font-black text-slate-900 dark:text-white truncate">
													{d.full_name}
												</span>
												{#if d.is_verified}
													<ShieldCheck class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
												{/if}
											</div>
											<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">
												{d.vehicle_type}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''} ·
												<Star class="w-3 h-3 inline text-amber-500 -mt-0.5" />
												{Number(d.rating_avg || 5).toFixed(1)}
												<span class="text-[10px] opacity-75">({d.total_deliveries || 0})</span>
											</p>
										</div>

										{#if d.phone}
											<a
												href="tel:{d.phone}"
												class="shrink-0 inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/70 dark:text-emerald-300 dark:hover:bg-emerald-900/70 text-[10px] font-bold border border-emerald-200/80 dark:border-emerald-800"
												title={isBn ? "রাইডারকে কল করুন" : "Call rider"}
											>
												<Phone class="w-3 h-3" /> {isBn ? "কল" : "Call"}
											</a>
										{/if}
									</div>

									<div class="flex items-center gap-1.5 flex-wrap text-[10px] font-bold">
										<span class="px-2 py-0.5 rounded-md bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300">
											{isBn ? `অর্ডার: ${formatDigits(d.active_orders ?? 0)} · রাইড: ${formatDigits(d.active_rides ?? 0)} · পার্সেল: ${formatDigits(d.active_parcels ?? 0)}` : `Orders: ${d.active_orders ?? 0} · Rides: ${d.active_rides ?? 0} · Parcels: ${d.active_parcels ?? 0}`}
										</span>
										{#if toValidCoord(d.lat, d.lng)}
											<span class="text-[10px] text-emerald-600 dark:text-emerald-400 font-semibold">GPS</span>
										{/if}
									</div>
								</div>
							{/each}
						{/if}
					</div>
				</CardContent>
			</Card>
		</div>
	{/if}

	<!-- Tabs + Search + Status Filter Chips -->
	<div class="space-y-3">
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
			<div class="flex items-center gap-2 flex-wrap">
				<button
					type="button"
					onclick={() => (activeTab = 'orders')}
					class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'orders'
						? 'bg-[#5B4DFF] text-white shadow-sm'
						: 'bg-white text-slate-700 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-200 dark:border-slate-800 dark:hover:bg-slate-800'}"
				>
					<ShoppingBag class="w-3.5 h-3.5" /> {isBn ? `ফুড অর্ডার (${formatDigits(orders.length)})` : `Food Orders (${orders.length})`}
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'rides')}
					class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'rides'
						? 'bg-[#5B4DFF] text-white shadow-sm'
						: 'bg-white text-slate-700 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-200 dark:border-slate-800 dark:hover:bg-slate-800'}"
				>
					<Car class="w-3.5 h-3.5" /> {isBn ? `প্যাসেঞ্জার রাইডস (${formatDigits(rides.length)})` : `Passenger Rides (${rides.length})`}
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'parcels')}
					class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'parcels'
						? 'bg-[#5B4DFF] text-white shadow-sm'
						: 'bg-white text-slate-700 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-200 dark:border-slate-800 dark:hover:bg-slate-800'}"
				>
					<Package class="w-3.5 h-3.5" /> {isBn ? `পার্সেল ও মার্চেন্ট (${formatDigits(parcels.length)})` : `Parcels & 3PL (${parcels.length})`}
				</button>
			</div>

			<div class="relative w-full md:w-72">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					bind:value={searchQuery}
					placeholder={isBn ? "সার্চ (নম্বর, ফোন, নাম, ঠিকানা, PIN/OTP)..." : "Search (number, phone, name, address, PIN/OTP)..."}
					class="h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs w-full focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40"
				/>
				{#if searchQuery}
					<button
						type="button"
						onclick={() => (searchQuery = '')}
						class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer"
						aria-label={isBn ? "সার্চ মুছুন" : "Clear search"}
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<!-- View Mode Toggle (Table / Card) -->
			<div class="flex items-center gap-1 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
				<button
					type="button"
					onclick={() => (viewMode = 'table')}
					class="p-1.5 px-2.5 rounded-lg text-xs font-bold transition-all flex items-center gap-1.5 cursor-pointer {viewMode === 'table'
						? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
						: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
					title={isBn ? 'টেবিল ভিউ (এক লাইনে)' : 'Table View'}
				>
					<LayoutList class="w-3.5 h-3.5" />
					<span class="text-[11px]">{isBn ? 'টেবিল' : 'Table'}</span>
				</button>
				<button
					type="button"
					onclick={() => (viewMode = 'cards')}
					class="p-1.5 px-2.5 rounded-lg text-xs font-bold transition-all flex items-center gap-1.5 cursor-pointer {viewMode === 'cards'
						? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
						: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
					title={isBn ? 'কার্ড ভিউ' : 'Card View'}
				>
					<LayoutGrid class="w-3.5 h-3.5" />
					<span class="text-[11px]">{isBn ? 'কার্ড' : 'Cards'}</span>
				</button>
			</div>
		</div>

		<!-- Status Filter Chips -->
		<div class="flex items-center gap-2 flex-wrap">
			{#each STATUS_CHIPS as chip (chip.key)}
				<button
					type="button"
					onclick={() => (statusFilter = chip.key)}
					class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all flex items-center gap-1.5 {statusFilter === chip.key
						? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900 shadow-xs'
						: 'bg-white text-slate-600 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-300 dark:border-slate-800 dark:hover:bg-slate-800'}"
				>
					<span>{isBn ? chip.labelBn : chip.labelEn}</span>
					<span
						class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {statusFilter === chip.key
							? 'bg-white/20 text-white dark:bg-slate-900/15 dark:text-slate-900'
							: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'}"
					>
						{activeTabStatusCounts[chip.key]}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Operations Lists -->
	{#if loading}
		<div class="py-16 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800">
			<Loader2 class="w-8 h-8 animate-spin text-[#5B4DFF] mx-auto" />
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-2">{isBn ? "ডিসপ্যাচ বোর্ড লোড হচ্ছে..." : "Loading dispatch board..."}</p>
		</div>
	{:else if activeTab === 'orders'}
		{#if filteredOrders.length === 0}
			<div class="py-12 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400">
				{isBn ? 'কোনো অর্ডার পাওয়া যায়নি।' : 'No orders found.'}
			</div>
		{:else if viewMode === 'table'}
			<!-- SEEDBD LINE-BY-LINE TABLE FOR FOOD ORDERS -->
			<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden">
				<!-- Desktop Table View (≥ lg) -->
				<div class="hidden lg:block overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
							<tr>
								<th class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'অর্ডার নং ও সময়' : 'Order ID & Time'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'স্টোর ও ড্রপঅফ' : 'Store & Dropoff'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'বিল ও পিন' : 'Bill & Codes'}</th>
								<th class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'নির্ধারিত রাইডার' : 'Assigned Rider'}</th>
								<th class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredOrders as o (o.id)}
								{@const isTerminal = isOrderTerminal(o)}
								{@const isUnassigned = isOrderUnassigned(o)}
								{@const delayed = isSlaDelayed(o.created_at, isUnassigned)}
								{@const nextStep = getOrderNextAction(o.status)}
								{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[o.id]) : []}
								{@const busy = Boolean(busyActionMap[o.id])}
								{@const isExpanded = expandedRowId === o.id}
								<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
									<!-- Order # & Time -->
									<td class="py-3 px-3.5 align-top">
										<div class="flex items-center gap-1.5 flex-wrap">
											<a href="/admin/orders/{o.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">
												#{o.order_number}
											</a>
											{#if delayed}
												<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" title={isBn ? "বিলম্বিত" : "Delayed"}></span>
											{/if}
										</div>
										<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{timeAgoBn(o.created_at)}</span>
										</div>
									</td>

									<!-- Store & Customer -->
									<td class="py-3 px-3 align-top max-w-[260px]">
										<div class="font-bold text-slate-900 dark:text-white truncate" title={o.merchant_name}>
											{o.merchant_name}
										</div>
										<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate flex items-center gap-1 mt-0.5" title={o.delivery_address}>
											<MapPin class="w-3 h-3 text-slate-400 shrink-0" />
											<span class="truncate">{o.delivery_address}</span>
										</div>
										<div class="text-[10px] text-slate-600 dark:text-slate-400 mt-0.5 flex items-center gap-1">
											<span class="font-medium text-slate-800 dark:text-slate-200">{o.customer_name}</span>
											{#if o.customer_phone}
												<a href="tel:{o.customer_phone}" class="text-[#5B4DFF] dark:text-indigo-400 hover:underline font-mono inline-flex items-center gap-0.5">
													<Phone class="w-2.5 h-2.5" />{o.customer_phone}
												</a>
											{/if}
										</div>
									</td>

									<!-- Bill Amount & Verification Codes -->
									<td class="py-3 px-3 align-top whitespace-nowrap">
										<div class="font-black font-mono text-slate-900 dark:text-white">
											{formatBDT(o.total_amount)}
										</div>
										<div class="flex items-center gap-1 flex-wrap mt-1">
											{#if o.handover_pin}
												<span class="text-[9px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-1.5 py-0.5 rounded font-bold">
													PIN: {o.handover_pin}
												</span>
											{/if}
											{#if o.delivery_otp}
												<span class="text-[9px] font-mono bg-indigo-50 dark:bg-indigo-950/60 text-indigo-800 dark:text-indigo-300 px-1.5 py-0.5 rounded font-bold">
													OTP: {o.delivery_otp}
												</span>
											{/if}
										</div>
									</td>

									<!-- Status -->
									<td class="py-3 px-3 align-top text-center whitespace-nowrap">
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(o.status)}">
											{o.status}
										</Badge>
										{#if delayed}
											<div class="mt-1">
												<span class="text-[9px] font-bold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300">
													{isBn ? "বিলম্বিত" : "Delayed"}
												</span>
											</div>
										{/if}
									</td>

									<!-- Assigned Rider & Selector -->
									<td class="py-3 px-3 align-top">
										{#if o.driver_id}
											<div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300">
												<CheckCircle2 class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
												<span class="truncate max-w-[110px]">{o.driver_name || 'Assigned'}</span>
												{#if o.driver_phone}
													<a href="tel:{o.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline">
														<Phone class="w-2.5 h-2.5" />
													</a>
												{/if}
											</div>
										{:else}
											<span class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-bold bg-rose-50 text-rose-600 border border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800">
												{isBn ? 'রাইডার নেই' : 'No Rider'}
											</span>
										{/if}

										{#if !isTerminal}
											<div class="mt-1.5 flex items-center gap-1">
												<select
													bind:value={selectedDriverMap[o.id]}
													class="h-7 px-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-[10px] max-w-[130px]"
												>
													<option value="">{isBn ? 'রাইডার...' : 'Driver...'}</option>
													{#each drivers as d (d.id)}
														<option value={d.id}>{d.full_name} ({d.vehicle_type})</option>
													{/each}
												</select>
												<Button
													size="sm"
													onclick={() => assignRider('order', o.id)}
													disabled={busy}
													class="h-7 px-2 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-[10px] font-bold cursor-pointer"
													title={isBn ? 'অ্যাসাইন করুন' : 'Assign'}
												>
													{#if busyActionMap[o.id] === 'assign'}
														<Loader2 class="w-3 h-3 animate-spin" />
													{:else}
														<UserCheck class="w-3 h-3" />
													{/if}
												</Button>
												{#if o.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => unassignRider('order', o.id)}
														disabled={busy}
														class="h-7 px-1.5 rounded-lg border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-[10px] font-bold cursor-pointer"
														title={isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
													>
														<UserMinus class="w-3 h-3" />
													</Button>
												{/if}
											</div>
											{#if warnings.length > 0}
												<div class="text-[9px] text-amber-600 dark:text-amber-400 mt-0.5 flex items-center gap-1 truncate max-w-[180px]">
													<AlertTriangle class="w-2.5 h-2.5 shrink-0" />
													<span class="truncate">{warnings[0]}</span>
												</div>
											{/if}
										{/if}
									</td>

									<!-- Action Buttons & Drawer Toggle -->
									<td class="py-3 px-3.5 align-top text-right whitespace-nowrap">
										<div class="flex items-center justify-end gap-1.5">
											{#if !isTerminal}
												{#if !o.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => autoAssignRider('order', o.id)}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 text-[10px] font-black cursor-pointer"
														title={isBn ? 'স্বয়ংক্রিয় অ্যাসাইন' : 'Auto Assign'}
													>
														{#if busyActionMap[o.id] === 'auto'}
															<Loader2 class="w-3 h-3 animate-spin mr-0.5" />
														{:else}
															<Zap class="w-3 h-3 mr-0.5" />
														{/if}
														{isBn ? 'অটো' : 'Auto'}
													</Button>
												{/if}

												{#if nextStep}
													<Button
														size="sm"
														variant="outline"
														onclick={() => updateStatus('order', o.id, nextStep.status)}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold cursor-pointer"
													>
														<Check class="w-3 h-3 mr-0.5" /> {nextStep.label}
													</Button>
												{/if}

												<Button
													size="sm"
													variant="outline"
													onclick={() => requestCancel('order', o.id, isBn ? `অর্ডার #${o.order_number}` : `Order #${o.order_number}`)}
													disabled={busy}
													class="h-7 px-1.5 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 text-[10px] font-bold cursor-pointer"
													title={isBn ? 'বাতিল করুন' : 'Cancel'}
												>
													<XCircle class="w-3 h-3" />
												</Button>
											{/if}

											<button
												type="button"
												onclick={() => (expandedRowId = isExpanded ? null : o.id)}
												class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
												title={isExpanded ? 'সংক্ষেপ করুন' : 'বিস্তারিত দেখুন'}
											>
												{#if isExpanded}
													<ChevronUp class="w-4 h-4" />
												{:else}
													<ChevronDown class="w-4 h-4" />
												{/if}
											</button>
										</div>
									</td>
								</tr>

								<!-- Expandable Details Drawer Row -->
								{#if isExpanded}
									<tr class="bg-slate-50/50 dark:bg-slate-800/30">
										<td colspan="6" class="p-3.5 border-t border-slate-100 dark:border-slate-800">
											<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'পিকআপ ও ডেলিভারি বিস্তারিত:' : 'Delivery Details:'}</div>
													<div class="text-slate-500 dark:text-slate-400">
														<div><b>{isBn ? 'দোকান:' : 'Store:'}</b> {o.merchant_name}</div>
														<div><b>{isBn ? 'ঠিকানা:' : 'Address:'}</b> {o.delivery_address}</div>
														<div><b>{isBn ? 'গ্রাহক:' : 'Customer:'}</b> {o.customer_name} ({o.customer_phone || 'N/A'})</div>
													</div>
												</div>
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'নিরাপত্তা ও কোড:' : 'Security & Verification:'}</div>
													<div class="flex items-center gap-2 flex-wrap">
														{#if o.handover_pin}
															<span class="px-2 py-1 rounded bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200 font-mono font-bold text-[11px]">
																Handover PIN: {o.handover_pin}
															</span>
														{/if}
														{#if o.delivery_otp}
															<span class="px-2 py-1 rounded bg-indigo-100 text-indigo-800 dark:bg-indigo-950 dark:text-indigo-200 font-mono font-bold text-[11px]">
																Delivery OTP: {o.delivery_otp}
															</span>
														{/if}
													</div>
												</div>
												<div class="space-y-1 text-right">
													<a
														href="/admin/orders/{o.id}"
														class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-slate-900 text-white dark:bg-white dark:text-slate-900 font-bold text-xs hover:opacity-90 transition-opacity"
													>
														<span>{isBn ? 'সম্পূর্ণ অর্ডার পেজ দেখুন' : 'View Full Order'}</span>
														<span>→</span>
													</a>
												</div>
											</div>
										</td>
									</tr>
								{/if}
							{/each}
						</tbody>
					</table>
				</div>

				<!-- Mobile Micro-Rows (< lg) -->
				<div class="lg:hidden divide-y divide-slate-100 dark:divide-slate-800">
					{#each filteredOrders as o (o.id)}
						{@const isTerminal = isOrderTerminal(o)}
						{@const isUnassigned = isOrderUnassigned(o)}
						{@const delayed = isSlaDelayed(o.created_at, isUnassigned)}
						{@const nextStep = getOrderNextAction(o.status)}
						{@const busy = Boolean(busyActionMap[o.id])}
						<div class="p-3 flex flex-col gap-2 hover:bg-slate-50/60 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/20 dark:bg-rose-950/10' : ''}">
							<div class="flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5 flex-wrap min-w-0">
									<a href="/admin/orders/{o.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400">#{o.order_number}</a>
									<Badge variant="outline" class="text-[9px] uppercase font-bold {statusBadgeClass(o.status)}">
										{o.status}
									</Badge>
									{#if delayed}
										<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>
									{/if}
								</div>
								<div class="font-black font-mono text-xs text-slate-900 dark:text-white">
									{formatBDT(o.total_amount)}
								</div>
							</div>
							<div class="text-[11px] text-slate-600 dark:text-slate-300 truncate">
								<b>{o.merchant_name}</b> → {o.customer_name} ({o.delivery_address})
							</div>
							<div class="flex items-center justify-between gap-2 pt-1 border-t border-slate-100 dark:border-slate-800">
								<div class="text-[10px] text-slate-500 dark:text-slate-400">
									{o.driver_name ? `Rider: ${o.driver_name}` : (isBn ? 'রাইডার নেই' : 'No Rider')}
								</div>
								<div class="flex items-center gap-1">
									{#if !isTerminal && nextStep}
										<Button
											size="sm"
											variant="outline"
											onclick={() => updateStatus('order', o.id, nextStep.status)}
											disabled={busy}
											class="h-6 px-2 rounded-md border-emerald-300 bg-emerald-50 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300 text-[9px] font-bold"
										>
											{nextStep.label}
										</Button>
									{/if}
									<a href="/admin/orders/{o.id}" class="text-[10px] font-bold text-[#5B4DFF] dark:text-indigo-400">
										{isBn ? 'ডিটেইলস' : 'Details'} →
									</a>
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="space-y-3">
				{#each filteredOrders as o (o.id)}
					{@const isTerminal = isOrderTerminal(o)}
					{@const isUnassigned = isOrderUnassigned(o)}
					{@const delayed = isSlaDelayed(o.created_at, isUnassigned)}
					{@const nextStep = getOrderNextAction(o.status)}
					{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[o.id]) : []}
					{@const busy = Boolean(busyActionMap[o.id])}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 shadow-xs {delayed ? 'border-rose-300 dark:border-rose-800/80' : ''}">
						<CardContent class="p-4 flex flex-col gap-3">
							<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
								<div class="space-y-1.5 min-w-0 flex-1">
									<div class="flex items-center gap-2 flex-wrap">
										<a href="/admin/orders/{o.id}" class="font-mono text-sm font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">
											#{o.order_number}
										</a>
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(o.status)}">
											{o.status}
										</Badge>
										<span class="text-xs font-black font-mono text-slate-800 dark:text-slate-100">
											{formatBDT(o.total_amount)}
										</span>
										{#if o.handover_pin}
											<span class="text-[10px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-2 py-0.5 rounded-md font-bold">
												PIN: {o.handover_pin}
											</span>
										{/if}
										{#if o.delivery_otp}
											<span class="text-[10px] font-mono bg-indigo-50 dark:bg-indigo-950/60 text-indigo-800 dark:text-indigo-300 px-2 py-0.5 rounded-md font-bold">
												OTP: {o.delivery_otp}
											</span>
										{/if}
										{#if o.created_at}
											<span class="text-[10px] text-slate-500 dark:text-slate-400 inline-flex items-center gap-1">
												<Clock class="w-3 h-3" /> {timeAgoBn(o.created_at)}
											</span>
										{/if}
										{#if delayed}
											<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300 border border-rose-300 dark:border-rose-800 inline-flex items-center gap-1 animate-pulse">
												<AlertTriangle class="w-3 h-3" /> {isBn ? "বিলম্বিত" : "Delayed"}
											</span>
										{/if}
									</div>
									<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
										<b class="text-slate-900 dark:text-white">{o.merchant_name}</b>
										<span>→</span>
										<b class="text-slate-900 dark:text-white">{o.customer_name}</b>
										{#if o.customer_phone}
											<a
												href="tel:{o.customer_phone}"
												class="inline-flex items-center gap-1 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline"
											>
												<Phone class="w-3 h-3" /> {o.customer_phone}
											</a>
										{/if}
									</p>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 text-slate-400 shrink-0" /> {o.delivery_address}
									</p>
								</div>

								<div class="flex flex-col items-stretch lg:items-end gap-2 shrink-0">
									<div class="flex items-center gap-2 flex-wrap">
										{#if o.driver_id}
											<div class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300 flex items-center gap-1.5">
												<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
												<span>{o.driver_name || 'Assigned'}</span>
												{#if o.driver_phone}
													<a href="tel:{o.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline ml-1 inline-flex items-center gap-0.5">
														<Phone class="w-3 h-3" />
													</a>
												{/if}
											</div>
										{:else}
											<Badge class="bg-rose-50 text-rose-600 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800 text-[10px] font-bold">
												{isBn ? 'রাইডার নেই' : 'No Rider'}
											</Badge>
										{/if}

										{#if !isTerminal}
											{#if !o.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => autoAssignRider('order', o.id)}
													disabled={busy}
													class="h-8 rounded-xl border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 dark:hover:bg-amber-950 text-xs font-black cursor-pointer"
												>
													{#if busyActionMap[o.id] === 'auto'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<Zap class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'অটো' : 'Auto'}
												</Button>
											{/if}

											{#if nextStep}
												<Button
													size="sm"
													variant="outline"
													onclick={() => updateStatus('order', o.id, nextStep.status)}
													disabled={busy}
													class="h-8 rounded-xl border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-950 text-xs font-bold cursor-pointer"
												>
													<Check class="w-3.5 h-3.5 mr-1" /> {nextStep.label}
												</Button>
											{/if}

											<Button
												size="sm"
												variant="outline"
												onclick={() => requestCancel('order', o.id, isBn ? `অর্ডার #${o.order_number}` : `Order #${o.order_number}`)}
												disabled={busy}
												class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60 text-xs font-bold cursor-pointer"
											>
												<XCircle class="w-3.5 h-3.5 mr-1" /> {isBn ? "বাতিল" : "Cancel"}
											</Button>
										{/if}
									</div>

									{#if !isTerminal}
										<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
											<select
												bind:value={selectedDriverMap[o.id]}
												class="h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-xs max-w-[260px]"
											>
												<option value="">{isBn ? 'রাইডার নির্বাচন করুন' : 'Select a rider'}</option>
												{#each drivers as d (d.id)}
													<option value={d.id}>{driverOptionLabel(d)}</option>
												{/each}
											</select>
											<Button
												size="sm"
												onclick={() => assignRider('order', o.id)}
												disabled={busy}
												class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
											>
												{#if busyActionMap[o.id] === 'assign'}
													<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
												{:else}
													<UserCheck class="w-3.5 h-3.5 mr-1" />
												{/if}
												{o.driver_id ? (isBn ? 'পরিবর্তন' : 'Change') : (isBn ? 'অ্যাসাইন' : 'Assign')}
											</Button>
											{#if o.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => unassignRider('order', o.id)}
													disabled={busy}
													class="h-9 rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-bold cursor-pointer"
												>
													{#if busyActionMap[o.id] === 'unassign'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<UserMinus class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
												</Button>
											{/if}
										</div>
										{#if warnings.length > 0}
											<div class="flex items-center gap-1.5 flex-wrap">
												{#each warnings as w}
													<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-amber-50 dark:bg-amber-950/70 border border-amber-200 dark:border-amber-800 text-[10px] font-bold text-amber-800 dark:text-amber-300">
														<AlertTriangle class="w-3 h-3 shrink-0" /> {w}
													</span>
												{/each}
											</div>
										{/if}
									{/if}
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else if activeTab === 'rides'}
		{#if filteredRides.length === 0}
			<div class="py-12 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400">
				{isBn ? 'কোনো প্যাসেঞ্জার রাইড পাওয়া যায়নি।' : 'No passenger rides found.'}
			</div>
		{:else if viewMode === 'table'}
			<!-- SEEDBD LINE-BY-LINE TABLE FOR RIDES -->
			<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden">
				<!-- Desktop Table View (≥ lg) -->
				<div class="hidden lg:block overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
							<tr>
								<th class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'ট্রিপ আইডি ও ক্লাস' : 'Trip ID & Class'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্যাসেঞ্জার' : 'Passenger'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'রুট ও দূরত্ব' : 'Route & Distance'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'ভাড়া ও পিন' : 'Fare & PIN'}</th>
								<th class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'ড্রাইভার' : 'Driver'}</th>
								<th class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredRides as r (r.id)}
								{@const st = (r.status || '').toLowerCase()}
								{@const isTerminal = isRideTerminal(r)}
								{@const isUnassigned = isRideUnassigned(r)}
								{@const delayed = isSlaDelayed(r.created_at, isUnassigned)}
								{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[r.id], r.vehicle_type) : []}
								{@const busy = Boolean(busyActionMap[r.id])}
								{@const isExpanded = expandedRowId === r.id}
								<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
									<!-- Trip ID & Vehicle -->
									<td class="py-3 px-3.5 align-top">
										<div class="flex items-center gap-1.5 flex-wrap">
											<span class="font-mono text-xs font-black text-slate-900 dark:text-white">
												#{r.id.slice(0, 8)}
											</span>
											<Badge class="bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[9px] uppercase font-bold">
												{r.vehicle_type}
											</Badge>
											{#if delayed}
												<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" title={isBn ? "বিলম্বিত" : "Delayed"}></span>
											{/if}
										</div>
										<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{timeAgoBn(r.created_at)}</span>
										</div>
									</td>

									<!-- Passenger -->
									<td class="py-3 px-3 align-top whitespace-nowrap">
										<div class="font-bold text-slate-900 dark:text-white">{r.passenger_name}</div>
										{#if r.passenger_phone}
											<div class="text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 mt-0.5">
												<a href="tel:{r.passenger_phone}" class="hover:underline inline-flex items-center gap-1">
													<Phone class="w-2.5 h-2.5" />{r.passenger_phone}
												</a>
											</div>
										{/if}
									</td>

									<!-- Route & Distance -->
									<td class="py-3 px-3 align-top max-w-[240px]">
										<div class="text-[11px] text-slate-700 dark:text-slate-300 truncate" title={`${r.pickup_address} → ${r.dropoff_address}`}>
											<span class="font-semibold">{r.pickup_address}</span>
											<span class="text-slate-400 mx-1">→</span>
											<span class="text-slate-500 dark:text-slate-400">{r.dropoff_address}</span>
										</div>
										{#if Number(r.distance_meters) > 0}
											<div class="text-[10px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
												{isBn ? `${formatDigits((Number(r.distance_meters) / 1000).toFixed(1))} কিমি` : `${(Number(r.distance_meters) / 1000).toFixed(1)} km`}
											</div>
										{/if}
									</td>

									<!-- Fare & Start PIN -->
									<td class="py-3 px-3 align-top whitespace-nowrap">
										<div class="font-black font-mono text-emerald-700 dark:text-emerald-400">
											{formatBDT(r.total_fare)}
										</div>
										{#if r.start_pin}
											<div class="mt-1">
												<span class="text-[9px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-1.5 py-0.5 rounded font-bold">
													PIN: {r.start_pin}
												</span>
											</div>
										{/if}
									</td>

									<!-- Status -->
									<td class="py-3 px-3 align-top text-center whitespace-nowrap">
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(r.status)}">
											{r.status}
										</Badge>
										{#if delayed}
											<div class="mt-1">
												<span class="text-[9px] font-bold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300">
													{isBn ? "বিলম্বিত" : "Delayed"}
												</span>
											</div>
										{/if}
									</td>

									<!-- Driver & Selector -->
									<td class="py-3 px-3 align-top">
										{#if r.driver_id}
											<div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300">
												<CheckCircle2 class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
												<span class="truncate max-w-[100px]">{r.driver_name || 'Assigned'}</span>
												{#if r.driver_vehicle_number}
													<span class="text-[9px] font-mono opacity-75">({r.driver_vehicle_number})</span>
												{/if}
												{#if r.driver_phone}
													<a href="tel:{r.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline">
														<Phone class="w-2.5 h-2.5" />
													</a>
												{/if}
											</div>
										{:else}
											<span class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-bold bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800">
												{isBn ? 'ড্রাইভার অপেক্ষমাণ' : 'Awaiting Driver'}
											</span>
										{/if}

										{#if !isTerminal}
											<div class="mt-1.5 flex items-center gap-1">
												<select
													bind:value={selectedDriverMap[r.id]}
													class="h-7 px-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-[10px] max-w-[130px]"
												>
													<option value="">{isBn ? 'ড্রাইভার...' : 'Driver...'}</option>
													{#each drivers as d (d.id)}
														<option value={d.id}>{d.full_name} ({d.vehicle_type})</option>
													{/each}
												</select>
												<Button
													size="sm"
													onclick={() => assignRider('ride', r.id)}
													disabled={busy}
													class="h-7 px-2 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-[10px] font-bold cursor-pointer"
													title={isBn ? 'অ্যাসাইন করুন' : 'Assign'}
												>
													{#if busyActionMap[r.id] === 'assign'}
														<Loader2 class="w-3 h-3 animate-spin" />
													{:else}
														<UserCheck class="w-3 h-3" />
													{/if}
												</Button>
												{#if r.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => unassignRider('ride', r.id)}
														disabled={busy}
														class="h-7 px-1.5 rounded-lg border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-[10px] font-bold cursor-pointer"
														title={isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
													>
														<UserMinus class="w-3 h-3" />
													</Button>
												{/if}
											</div>
											{#if warnings.length > 0}
												<div class="text-[9px] text-amber-600 dark:text-amber-400 mt-0.5 flex items-center gap-1 truncate max-w-[180px]">
													<AlertTriangle class="w-2.5 h-2.5 shrink-0" />
													<span class="truncate">{warnings[0]}</span>
												</div>
											{/if}
										{/if}
									</td>

									<!-- Action Buttons & Drawer Toggle -->
									<td class="py-3 px-3.5 align-top text-right whitespace-nowrap">
										<div class="flex items-center justify-end gap-1.5">
											{#if !isTerminal}
												{#if !r.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => autoAssignRider('ride', r.id)}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 text-[10px] font-black cursor-pointer"
														title={isBn ? 'স্বয়ংক্রিয় অ্যাসাইন' : 'Auto Assign'}
													>
														{#if busyActionMap[r.id] === 'auto'}
															<Loader2 class="w-3 h-3 animate-spin mr-0.5" />
														{:else}
															<Zap class="w-3 h-3 mr-0.5" />
														{/if}
														{isBn ? 'অটো' : 'Auto'}
													</Button>
												{/if}

												{#if ['accepted', 'arrived'].includes(st)}
													<Button
														size="sm"
														variant="outline"
														onclick={() => updateStatus('ride', r.id, 'in_progress')}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 dark:border-indigo-800 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold cursor-pointer"
													>
														<Play class="w-3 h-3 mr-0.5" /> {isBn ? "শুরু" : "Start"}
													</Button>
												{/if}

												{#if ['accepted', 'arrived', 'in_progress'].includes(st)}
													<Button
														size="sm"
														variant="outline"
														onclick={() => updateStatus('ride', r.id, 'completed')}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold cursor-pointer"
													>
														<Check class="w-3 h-3 mr-0.5" /> {isBn ? "সম্পন্ন" : "Done"}
													</Button>
												{/if}

												<Button
													size="sm"
													variant="outline"
													onclick={() => requestCancel('ride', r.id, isBn ? `${r.passenger_name}-এর রাইড` : `Ride for ${r.passenger_name}`)}
													disabled={busy}
													class="h-7 px-1.5 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 text-[10px] font-bold cursor-pointer"
													title={isBn ? 'বাতিল করুন' : 'Cancel'}
												>
													<XCircle class="w-3 h-3" />
												</Button>
											{/if}

											<button
												type="button"
												onclick={() => (expandedRowId = isExpanded ? null : r.id)}
												class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
												title={isExpanded ? 'সংক্ষেপ করুন' : 'বিস্তারিত দেখুন'}
											>
												{#if isExpanded}
													<ChevronUp class="w-4 h-4" />
												{:else}
													<ChevronDown class="w-4 h-4" />
												{/if}
											</button>
										</div>
									</td>
								</tr>

								<!-- Expandable Details Drawer Row -->
								{#if isExpanded}
									<tr class="bg-slate-50/50 dark:bg-slate-800/30">
										<td colspan="7" class="p-3.5 border-t border-slate-100 dark:border-slate-800">
											<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'যাত্রার বিবরণ:' : 'Trip Details:'}</div>
													<div class="text-slate-500 dark:text-slate-400">
														<div><b>{isBn ? 'পিকআপ:' : 'Pickup:'}</b> {r.pickup_address}</div>
														<div><b>{isBn ? 'গন্তব্য:' : 'Dropoff:'}</b> {r.dropoff_address}</div>
														<div><b>{isBn ? 'যানবাহনের শ্রেণি:' : 'Ride Class:'}</b> {r.vehicle_type}</div>
													</div>
												</div>
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'প্যাসেঞ্জার ও কোড:' : 'Passenger & Security:'}</div>
													<div class="text-slate-500 dark:text-slate-400 space-y-1">
														<div><b>{isBn ? 'প্যাসেঞ্জার:' : 'Passenger:'}</b> {r.passenger_name} ({r.passenger_phone || 'N/A'})</div>
														{#if r.start_pin}
															<span class="inline-block px-2 py-0.5 rounded bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200 font-mono font-bold text-[11px]">
																Safety Start PIN: {r.start_pin}
															</span>
														{/if}
													</div>
												</div>
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'ড্রাইভার ইনফো:' : 'Driver Info:'}</div>
													<div class="text-slate-500 dark:text-slate-400">
														{#if r.driver_id}
															<div><b>{isBn ? 'নাম:' : 'Name:'}</b> {r.driver_name}</div>
															{#if r.driver_vehicle_number}<div><b>{isBn ? 'যানবাহন নং:' : 'Vehicle #:'}</b> {r.driver_vehicle_number}</div>{/if}
															{#if r.driver_phone}<div><b>{isBn ? 'ফোন:' : 'Phone:'}</b> {r.driver_phone}</div>{/if}
														{:else}
															<div class="text-amber-600 dark:text-amber-400">{isBn ? 'এখনো কোনো ড্রাইভার নির্ধারণ করা হয়নি।' : 'No driver assigned yet.'}</div>
														{/if}
													</div>
												</div>
											</div>
										</td>
									</tr>
								{/if}
							{/each}
						</tbody>
					</table>
				</div>

				<!-- Mobile Micro-Rows (< lg) -->
				<div class="lg:hidden divide-y divide-slate-100 dark:divide-slate-800">
					{#each filteredRides as r (r.id)}
						{@const st = (r.status || '').toLowerCase()}
						{@const isTerminal = isRideTerminal(r)}
						{@const delayed = isSlaDelayed(r.created_at, isRideUnassigned(r))}
						{@const busy = Boolean(busyActionMap[r.id])}
						<div class="p-3 flex flex-col gap-2 hover:bg-slate-50/60 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/20 dark:bg-rose-950/10' : ''}">
							<div class="flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5 flex-wrap min-w-0">
									<span class="font-mono text-xs font-black text-slate-900 dark:text-white">#{r.id.slice(0, 8)}</span>
									<Badge class="text-[9px] uppercase font-bold">{r.vehicle_type}</Badge>
									<Badge variant="outline" class="text-[9px] uppercase font-bold {statusBadgeClass(r.status)}">{r.status}</Badge>
									{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>{/if}
								</div>
								<div class="font-black font-mono text-xs text-emerald-700 dark:text-emerald-400">
									{formatBDT(r.total_fare)}
								</div>
							</div>
							<div class="text-[11px] text-slate-600 dark:text-slate-300 truncate">
								<b>{r.passenger_name}</b>: {r.pickup_address} → {r.dropoff_address}
							</div>
							<div class="flex items-center justify-between gap-2 pt-1 border-t border-slate-100 dark:border-slate-800">
								<div class="text-[10px] text-slate-500 dark:text-slate-400">
									{r.driver_name ? `Driver: ${r.driver_name}` : (isBn ? 'ড্রাইভার নেই' : 'No Driver')}
								</div>
								<div class="flex items-center gap-1">
									{#if !isTerminal && ['accepted', 'arrived'].includes(st)}
										<Button
											size="sm"
											variant="outline"
											onclick={() => updateStatus('ride', r.id, 'in_progress')}
											disabled={busy}
											class="h-6 px-2 rounded-md border-indigo-300 bg-indigo-50 text-indigo-800 dark:bg-indigo-950 dark:text-indigo-300 text-[9px] font-bold"
										>
											{isBn ? 'শুরু' : 'Start'}
										</Button>
									{/if}
									{#if !isTerminal && ['accepted', 'arrived', 'in_progress'].includes(st)}
										<Button
											size="sm"
											variant="outline"
											onclick={() => updateStatus('ride', r.id, 'completed')}
											disabled={busy}
											class="h-6 px-2 rounded-md border-emerald-300 bg-emerald-50 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300 text-[9px] font-bold"
										>
											{isBn ? 'সম্পন্ন' : 'Done'}
										</Button>
									{/if}
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="space-y-3">
				{#each filteredRides as r (r.id)}
					{@const st = (r.status || '').toLowerCase()}
					{@const isTerminal = isRideTerminal(r)}
					{@const isUnassigned = isRideUnassigned(r)}
					{@const delayed = isSlaDelayed(r.created_at, isUnassigned)}
					{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[r.id], r.vehicle_type) : []}
					{@const busy = Boolean(busyActionMap[r.id])}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 shadow-xs {delayed ? 'border-rose-300 dark:border-rose-800/80' : ''}">
						<CardContent class="p-4 flex flex-col gap-3">
							<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
								<div class="space-y-1.5 min-w-0 flex-1">
									<div class="flex items-center gap-2 flex-wrap">
										<Badge class="bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 text-[10px] uppercase font-black">
											{r.vehicle_type}
										</Badge>
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(r.status)}">
											{r.status}
										</Badge>
										<span class="text-xs font-black font-mono text-emerald-700 dark:text-emerald-400">
											{formatBDT(r.total_fare)}
										</span>
										{#if Number(r.distance_meters) > 0}
											<span class="text-[10px] font-mono bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-2 py-0.5 rounded-md font-bold">
												{isBn ? `${formatDigits((Number(r.distance_meters) / 1000).toFixed(1))} কিমি` : `${(Number(r.distance_meters) / 1000).toFixed(1)} km`}
											</span>
										{/if}
										{#if r.start_pin}
											<span class="text-[10px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-2 py-0.5 rounded-md font-bold">
												<KeyRound class="w-3 h-3 inline mr-0.5" />PIN: {r.start_pin}
											</span>
										{/if}
										{#if r.created_at}
											<span class="text-[10px] text-slate-500 dark:text-slate-400 inline-flex items-center gap-1">
												<Clock class="w-3 h-3" /> {timeAgoBn(r.created_at)}
											</span>
										{/if}
										{#if delayed}
											<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300 border border-rose-300 dark:border-rose-800 inline-flex items-center gap-1 animate-pulse">
												<AlertTriangle class="w-3 h-3" /> {isBn ? "বিলম্বিত" : "Delayed"}
											</span>
										{/if}
									</div>
									<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
										<span>{isBn ? 'প্যাসেঞ্জার' : 'Passenger'}: <b class="text-slate-900 dark:text-white">{r.passenger_name}</b></span>
										{#if r.passenger_phone}
											<a
												href="tel:{r.passenger_phone}"
												class="inline-flex items-center gap-1 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline"
											>
												<Phone class="w-3 h-3" /> {r.passenger_phone}
											</a>
										{:else}
											<span class="text-slate-400">(N/A)</span>
										{/if}
									</p>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 text-slate-400 shrink-0" /> {r.pickup_address} → {r.dropoff_address}
									</p>
								</div>

								<div class="flex flex-col items-stretch lg:items-end gap-2 shrink-0">
									<div class="flex items-center gap-2 flex-wrap">
										{#if r.driver_id}
											<div class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300 flex items-center gap-1.5">
												<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
												<span>{r.driver_name || 'Assigned'}</span>
												{#if r.driver_vehicle_number}
													<span class="text-[10px] font-mono opacity-80">({r.driver_vehicle_number})</span>
												{/if}
												{#if r.driver_phone}
													<a href="tel:{r.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline ml-0.5 inline-flex items-center">
														<Phone class="w-3 h-3" />
													</a>
												{/if}
											</div>
										{:else}
											<Badge class="bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800 text-[10px] font-bold">
												{isBn ? 'ড্রাইভার অপেক্ষমাণ' : 'Awaiting Driver'}
											</Badge>
										{/if}

										{#if !isTerminal}
											{#if !r.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => autoAssignRider('ride', r.id)}
													disabled={busy}
													class="h-8 rounded-xl border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 dark:hover:bg-amber-950 text-xs font-black cursor-pointer"
												>
													{#if busyActionMap[r.id] === 'auto'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<Zap class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'অটো' : 'Auto'}
												</Button>
											{/if}

											{#if ['accepted', 'arrived'].includes(st)}
												<Button
													size="sm"
													variant="outline"
													onclick={() => updateStatus('ride', r.id, 'in_progress')}
													disabled={busy}
													class="h-8 rounded-xl border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 dark:border-indigo-800 dark:bg-indigo-950/60 dark:text-indigo-300 dark:hover:bg-indigo-950 text-xs font-bold cursor-pointer"
												>
													<Play class="w-3.5 h-3.5 mr-1" /> {isBn ? "যাত্রা শুরু" : "Start Trip"}
												</Button>
											{/if}

											{#if ['accepted', 'arrived', 'in_progress'].includes(st)}
												<Button
													size="sm"
													variant="outline"
													onclick={() => updateStatus('ride', r.id, 'completed')}
													disabled={busy}
													class="h-8 rounded-xl border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-950 text-xs font-bold cursor-pointer"
												>
													<Check class="w-3.5 h-3.5 mr-1" /> {isBn ? "সম্পন্ন" : "Complete"}
												</Button>
											{/if}

											<Button
												size="sm"
												variant="outline"
												onclick={() => requestCancel('ride', r.id, isBn ? `${r.passenger_name}-এর রাইড` : `Ride for ${r.passenger_name}`)}
												disabled={busy}
												class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60 text-xs font-bold cursor-pointer"
											>
												<XCircle class="w-3.5 h-3.5 mr-1" /> {isBn ? "বাতিল" : "Cancel"}
											</Button>
										{/if}
									</div>

									{#if !isTerminal}
										<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
											<select
												bind:value={selectedDriverMap[r.id]}
												class="h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-xs max-w-[260px]"
											>
												<option value="">{isBn ? 'ড্রাইভার নির্বাচন করুন' : 'Select a driver'}</option>
												{#each drivers as d (d.id)}
													<option value={d.id}>{driverOptionLabel(d)}</option>
												{/each}
											</select>
											<Button
												size="sm"
												onclick={() => assignRider('ride', r.id)}
												disabled={busy}
												class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
											>
												{#if busyActionMap[r.id] === 'assign'}
													<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
												{:else}
													<UserCheck class="w-3.5 h-3.5 mr-1" />
												{/if}
												{r.driver_id ? (isBn ? 'পরিবর্তন' : 'Change') : (isBn ? 'অ্যাসাইন' : 'Assign')}
											</Button>
											{#if r.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => unassignRider('ride', r.id)}
													disabled={busy}
													class="h-9 rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-bold cursor-pointer"
												>
													{#if busyActionMap[r.id] === 'unassign'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<UserMinus class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
												</Button>
											{/if}
										</div>
										{#if warnings.length > 0}
											<div class="flex items-center gap-1.5 flex-wrap">
												{#each warnings as w}
													<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-amber-50 dark:bg-amber-950/70 border border-amber-200 dark:border-amber-800 text-[10px] font-bold text-amber-800 dark:text-amber-300">
														<AlertTriangle class="w-3 h-3 shrink-0" /> {w}
													</span>
												{/each}
											</div>
										{/if}
									{/if}
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else}
		{#if filteredParcels.length === 0}
			<div class="py-12 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400">
				{isBn ? 'কোনো পার্সেল পাওয়া যায়নি।' : 'No parcels found.'}
			</div>
		{:else if viewMode === 'table'}
			<!-- SEEDBD LINE-BY-LINE TABLE FOR PARCELS -->
			<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden">
				<!-- Desktop Table View (≥ lg) -->
				<div class="hidden lg:block overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
							<tr>
								<th class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'ট্র্যাকিং কোড ও ক্যাটাগরি' : 'Tracking & Category'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্রেরক ও পিকআপ' : 'Sender & Pickup'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্রাপক ও ড্রপঅফ' : 'Receiver & Dropoff'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'ফি ও সিওডি' : 'Fee & COD'}</th>
								<th class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3 whitespace-nowrap">{isBn ? 'রাইডার' : 'Rider'}</th>
								<th class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredParcels as p (p.id)}
								{@const st = (p.status || '').toLowerCase()}
								{@const isTerminal = isParcelTerminal(p)}
								{@const isUnassigned = isParcelUnassigned(p)}
								{@const delayed = isSlaDelayed(p.created_at, isUnassigned)}
								{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[p.id]) : []}
								{@const busy = Boolean(busyActionMap[p.id])}
								{@const isExpanded = expandedRowId === p.id}
								<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
									<!-- Tracking Code & Category -->
									<td class="py-3 px-3.5 align-top">
										<div class="flex items-center gap-1.5 flex-wrap">
											<a href="/parcel/track/{p.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">
												#{p.tracking_code}
											</a>
											{#if p.is_fragile}
												<span class="text-[9px] font-black bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 border border-rose-200 dark:border-rose-800 px-1.5 py-0.2 rounded">
													{isBn ? 'ভঙ্গুর' : 'Fragile'}
												</span>
											{/if}
											{#if delayed}
												<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" title={isBn ? "বিলম্বিত" : "Delayed"}></span>
											{/if}
										</div>
										<div class="text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">
											{(isBn ? PARCEL_CATEGORIES[p.parcel_category]?.bn : PARCEL_CATEGORIES[p.parcel_category]?.en) || p.parcel_category || (isBn ? 'পার্সেল' : 'Parcel')} · {isBn ? `${formatDigits(p.weight_kg ?? 1)} কেজি` : `${p.weight_kg ?? 1} kg`}
										</div>
										<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{timeAgoBn(p.created_at)}</span>
										</div>
									</td>

									<!-- Sender & Pickup -->
									<td class="py-3 px-3 align-top max-w-[200px]">
										<div class="font-bold text-slate-900 dark:text-white truncate">{p.sender_name}</div>
										{#if p.sender_phone}
											<div class="text-[10px] font-mono text-[#5B4DFF] dark:text-indigo-400">
												<a href="tel:{p.sender_phone}" class="hover:underline inline-flex items-center gap-0.5">
													<Phone class="w-2.5 h-2.5" />{p.sender_phone}
												</a>
											</div>
										{/if}
										<div class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5" title={p.pickup_address}>
											{p.pickup_address}
										</div>
										{#if p.pickup_pin}
											<div class="mt-1">
												<span class="text-[9px] font-mono bg-sky-50 dark:bg-sky-950/60 text-sky-800 dark:text-sky-300 px-1.5 py-0.5 rounded font-bold">
													PIN: {p.pickup_pin}
												</span>
											</div>
										{/if}
									</td>

									<!-- Receiver & Dropoff -->
									<td class="py-3 px-3 align-top max-w-[200px]">
										<div class="font-bold text-slate-900 dark:text-white truncate">{p.receiver_name}</div>
										{#if p.receiver_phone}
											<div class="text-[10px] font-mono text-[#5B4DFF] dark:text-indigo-400">
												<a href="tel:{p.receiver_phone}" class="hover:underline inline-flex items-center gap-0.5">
													<Phone class="w-2.5 h-2.5" />{p.receiver_phone}
												</a>
											</div>
										{/if}
										<div class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5" title={p.dropoff_address}>
											{p.dropoff_address}
										</div>
										{#if p.delivery_otp}
											<div class="mt-1">
												<span class="text-[9px] font-mono bg-indigo-50 dark:bg-indigo-950/60 text-indigo-800 dark:text-indigo-300 px-1.5 py-0.5 rounded font-bold">
													OTP: {p.delivery_otp}
												</span>
											</div>
										{/if}
									</td>

									<!-- Fee & COD -->
									<td class="py-3 px-3 align-top whitespace-nowrap">
										<div class="font-black font-mono text-emerald-700 dark:text-emerald-400">
											{formatBDT(p.delivery_fee)}
										</div>
										{#if Number(p.cod_amount) > 0}
											<div class="mt-1">
												<span class="text-[9px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-1.5 py-0.5 rounded font-bold">
													COD: {formatBDT(p.cod_amount)}
												</span>
											</div>
										{/if}
									</td>

									<!-- Status -->
									<td class="py-3 px-3 align-top text-center whitespace-nowrap">
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(p.status)}">
											{p.status}
										</Badge>
										{#if delayed}
											<div class="mt-1">
												<span class="text-[9px] font-bold px-1.5 py-0.5 rounded bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300">
													{isBn ? "বিলম্বিত" : "Delayed"}
												</span>
											</div>
										{/if}
									</td>

									<!-- Driver & Selector -->
									<td class="py-3 px-3 align-top">
										{#if p.driver_id}
											<div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300">
												<CheckCircle2 class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
												<span class="truncate max-w-[100px]">{p.driver_name || 'Assigned'}</span>
												{#if p.driver_phone}
													<a href="tel:{p.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline">
														<Phone class="w-2.5 h-2.5" />
													</a>
												{/if}
											</div>
										{:else}
											<span class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-bold bg-rose-50 text-rose-600 border border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800">
												{isBn ? 'রাইডার নেই' : 'No Rider'}
											</span>
										{/if}

										{#if !isTerminal}
											<div class="mt-1.5 flex items-center gap-1">
												<select
													bind:value={selectedDriverMap[p.id]}
													class="h-7 px-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-[10px] max-w-[130px]"
												>
													<option value="">{isBn ? 'রাইডার...' : 'Driver...'}</option>
													{#each drivers as d (d.id)}
														<option value={d.id}>{d.full_name} ({d.vehicle_type})</option>
													{/each}
												</select>
												<Button
													size="sm"
													onclick={() => assignRider('parcel', p.id)}
													disabled={busy}
													class="h-7 px-2 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-[10px] font-bold cursor-pointer"
													title={isBn ? 'অ্যাসাইন করুন' : 'Assign'}
												>
													{#if busyActionMap[p.id] === 'assign'}
														<Loader2 class="w-3 h-3 animate-spin" />
													{:else}
														<UserCheck class="w-3 h-3" />
													{/if}
												</Button>
												{#if p.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => unassignRider('parcel', p.id)}
														disabled={busy}
														class="h-7 px-1.5 rounded-lg border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-[10px] font-bold cursor-pointer"
														title={isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
													>
														<UserMinus class="w-3 h-3" />
													</Button>
												{/if}
											</div>
											{#if warnings.length > 0}
												<div class="text-[9px] text-amber-600 dark:text-amber-400 mt-0.5 flex items-center gap-1 truncate max-w-[180px]">
													<AlertTriangle class="w-2.5 h-2.5 shrink-0" />
													<span class="truncate">{warnings[0]}</span>
												</div>
											{/if}
										{/if}
									</td>

									<!-- Action Buttons & Drawer Toggle -->
									<td class="py-3 px-3.5 align-top text-right whitespace-nowrap">
										<div class="flex items-center justify-end gap-1.5">
											{#if !isTerminal}
												{#if !p.driver_id}
													<Button
														size="sm"
														variant="outline"
														onclick={() => autoAssignRider('parcel', p.id)}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 text-[10px] font-black cursor-pointer"
														title={isBn ? 'স্বয়ংক্রিয় অ্যাসাইন' : 'Auto Assign'}
													>
														{#if busyActionMap[p.id] === 'auto'}
															<Loader2 class="w-3 h-3 animate-spin mr-0.5" />
														{:else}
															<Zap class="w-3 h-3 mr-0.5" />
														{/if}
														{isBn ? 'অটো' : 'Auto'}
													</Button>
												{/if}

												{#if st === 'rider_assigned' || (st === 'placed' && p.driver_id)}
													<Button
														size="sm"
														variant="outline"
														onclick={() => updateStatus('parcel', p.id, 'picked_up')}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 dark:border-indigo-800 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold cursor-pointer"
													>
														<Play class="w-3 h-3 mr-0.5" /> {isBn ? "পিকআপ" : "Pickup"}
													</Button>
												{/if}

												{#if ['picked_up', 'in_transit'].includes(st)}
													<Button
														size="sm"
														variant="outline"
														onclick={() => updateStatus('parcel', p.id, 'delivered')}
														disabled={busy}
														class="h-7 px-2 rounded-lg border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold cursor-pointer"
													>
														<Check class="w-3 h-3 mr-0.5" /> {isBn ? "ডেলিভারড" : "Delivered"}
													</Button>
												{/if}

												<Button
													size="sm"
													variant="outline"
													onclick={() => requestCancel('parcel', p.id, isBn ? `পার্সেল #${p.tracking_code}` : `Parcel #${p.tracking_code}`)}
													disabled={busy}
													class="h-7 px-1.5 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 text-[10px] font-bold cursor-pointer"
													title={isBn ? 'বাতিল করুন' : 'Cancel'}
												>
													<XCircle class="w-3 h-3" />
												</Button>
											{/if}

											<button
												type="button"
												onclick={() => (expandedRowId = isExpanded ? null : p.id)}
												class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
												title={isExpanded ? 'সংক্ষেপ করুন' : 'বিস্তারিত দেখুন'}
											>
												{#if isExpanded}
													<ChevronUp class="w-4 h-4" />
												{:else}
													<ChevronDown class="w-4 h-4" />
												{/if}
											</button>
										</div>
									</td>
								</tr>

								<!-- Expandable Details Drawer Row -->
								{#if isExpanded}
									<tr class="bg-slate-50/50 dark:bg-slate-800/30">
										<td colspan="7" class="p-3.5 border-t border-slate-100 dark:border-slate-800">
											<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'পার্সেল বিবরণ:' : 'Parcel Details:'}</div>
													<div class="text-slate-500 dark:text-slate-400">
														<div><b>{isBn ? 'ক্যাটাগরি:' : 'Category:'}</b> {(isBn ? PARCEL_CATEGORIES[p.parcel_category]?.bn : PARCEL_CATEGORIES[p.parcel_category]?.en) || p.parcel_category || 'General'}</div>
														<div><b>{isBn ? 'ওজন:' : 'Weight:'}</b> {p.weight_kg ?? 1} kg</div>
														{#if p.notes}<div><b>{isBn ? 'নোট:' : 'Notes:'}</b> {p.notes}</div>{/if}
													</div>
												</div>
												<div class="space-y-1">
													<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'যোগাযোগ ও নিরাপত্তা:' : 'Contacts & Security:'}</div>
													<div class="text-slate-500 dark:text-slate-400 space-y-1">
														<div><b>{isBn ? 'প্রেরক:' : 'Sender:'}</b> {p.sender_name} ({p.sender_phone || 'N/A'})</div>
														<div><b>{isBn ? 'প্রাপক:' : 'Receiver:'}</b> {p.receiver_name} ({p.receiver_phone || 'N/A'})</div>
														<div class="flex items-center gap-2 flex-wrap mt-1">
															{#if p.pickup_pin}
																<span class="px-2 py-0.5 rounded bg-sky-100 text-sky-800 dark:bg-sky-950 dark:text-sky-200 font-mono font-bold text-[10px]">
																	Pickup PIN: {p.pickup_pin}
																</span>
															{/if}
															{#if p.delivery_otp}
																<span class="px-2 py-0.5 rounded bg-indigo-100 text-indigo-800 dark:bg-indigo-950 dark:text-indigo-200 font-mono font-bold text-[10px]">
																	Delivery OTP: {p.delivery_otp}
																</span>
															{/if}
														</div>
													</div>
												</div>
												<div class="space-y-1 text-right">
													<a
														href="/parcel/track/{p.id}"
														class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-slate-900 text-white dark:bg-white dark:text-slate-900 font-bold text-xs hover:opacity-90 transition-opacity"
													>
														<span>{isBn ? 'লাইভ ট্র্যাকিং পেজ' : 'Live Tracking Page'}</span>
														<span>→</span>
													</a>
												</div>
											</div>
										</td>
									</tr>
								{/if}
							{/each}
						</tbody>
					</table>
				</div>

				<!-- Mobile Micro-Rows (< lg) -->
				<div class="lg:hidden divide-y divide-slate-100 dark:divide-slate-800">
					{#each filteredParcels as p (p.id)}
						{@const st = (p.status || '').toLowerCase()}
						{@const isTerminal = isParcelTerminal(p)}
						{@const delayed = isSlaDelayed(p.created_at, isParcelUnassigned(p))}
						{@const busy = Boolean(busyActionMap[p.id])}
						<div class="p-3 flex flex-col gap-2 hover:bg-slate-50/60 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/20 dark:bg-rose-950/10' : ''}">
							<div class="flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5 flex-wrap min-w-0">
									<a href="/parcel/track/{p.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400">#{p.tracking_code}</a>
									<Badge variant="outline" class="text-[9px] uppercase font-bold {statusBadgeClass(p.status)}">{p.status}</Badge>
									{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>{/if}
								</div>
								<div class="font-black font-mono text-xs text-emerald-700 dark:text-emerald-400">
									{formatBDT(p.delivery_fee)}
								</div>
							</div>
							<div class="text-[11px] text-slate-600 dark:text-slate-300 truncate">
								<b>{p.sender_name}</b> → {p.receiver_name}
							</div>
							<div class="flex items-center justify-between gap-2 pt-1 border-t border-slate-100 dark:border-slate-800">
								<div class="text-[10px] text-slate-500 dark:text-slate-400">
									{p.driver_name ? `Rider: ${p.driver_name}` : (isBn ? 'রাইডার নেই' : 'No Rider')}
								</div>
								<div class="flex items-center gap-1">
									{#if !isTerminal && (st === 'rider_assigned' || (st === 'placed' && p.driver_id))}
										<Button
											size="sm"
											variant="outline"
											onclick={() => updateStatus('parcel', p.id, 'picked_up')}
											disabled={busy}
											class="h-6 px-2 rounded-md border-indigo-300 bg-indigo-50 text-indigo-800 dark:bg-indigo-950 dark:text-indigo-300 text-[9px] font-bold"
										>
											{isBn ? 'পিকআপ' : 'Pickup'}
										</Button>
									{/if}
									{#if !isTerminal && ['picked_up', 'in_transit'].includes(st)}
										<Button
											size="sm"
											variant="outline"
											onclick={() => updateStatus('parcel', p.id, 'delivered')}
											disabled={busy}
											class="h-6 px-2 rounded-md border-emerald-300 bg-emerald-50 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300 text-[9px] font-bold"
										>
											{isBn ? 'ডেলিভারড' : 'Delivered'}
										</Button>
									{/if}
									<a href="/parcel/track/{p.id}" class="text-[10px] font-bold text-[#5B4DFF] dark:text-indigo-400">
										{isBn ? 'ট্র্যাক' : 'Track'} →
									</a>
								</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="space-y-3">
				{#each filteredParcels as p (p.id)}
					{@const st = (p.status || '').toLowerCase()}
					{@const isTerminal = isParcelTerminal(p)}
					{@const isUnassigned = isParcelUnassigned(p)}
					{@const delayed = isSlaDelayed(p.created_at, isUnassigned)}
					{@const warnings = !isTerminal ? getSelectionWarnings(selectedDriverMap[p.id]) : []}
					{@const busy = Boolean(busyActionMap[p.id])}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 shadow-xs {delayed ? 'border-rose-300 dark:border-rose-800/80' : ''}">
						<CardContent class="p-4 flex flex-col gap-3">
							<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
								<div class="space-y-1.5 min-w-0 flex-1">
									<div class="flex items-center gap-2 flex-wrap">
										<a href="/parcel/track/{p.id}" class="font-mono text-sm font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">
											#{p.tracking_code}
										</a>
										<Badge variant="outline" class="text-[10px] uppercase font-bold dark:border-slate-700 dark:text-slate-300">
											{p.booked_by_role || 'customer'}
										</Badge>
										<Badge variant="outline" class="text-[10px] uppercase font-bold {statusBadgeClass(p.status)}">
											{p.status}
										</Badge>
										<span class="text-xs font-black font-mono text-emerald-700 dark:text-emerald-400">
											{isBn ? 'ফি' : 'Fee'}: {formatBDT(p.delivery_fee)}
										</span>
										{#if Number(p.cod_amount) > 0}
											<span class="text-[10px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-2 py-0.5 rounded-md font-bold">
												COD: {formatBDT(p.cod_amount)}
											</span>
										{/if}
										{#if p.pickup_pin}
											<span class="text-[10px] font-mono bg-sky-50 dark:bg-sky-950/60 text-sky-800 dark:text-sky-300 px-2 py-0.5 rounded-md font-bold">
												{isBn ? 'পিকআপ PIN' : 'Pickup PIN'}: {p.pickup_pin}
											</span>
										{/if}
										{#if p.delivery_otp}
											<span class="text-[10px] font-mono bg-indigo-50 dark:bg-indigo-950/60 text-indigo-800 dark:text-indigo-300 px-2 py-0.5 rounded-md font-bold">
												{isBn ? 'ডেলিভারি OTP' : 'Delivery OTP'}: {p.delivery_otp}
											</span>
										{/if}
										{#if p.parcel_category || p.weight_kg}
											<span class="text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-2 py-0.5 rounded-md font-bold">
												{(isBn ? PARCEL_CATEGORIES[p.parcel_category]?.bn : PARCEL_CATEGORIES[p.parcel_category]?.en) || p.parcel_category || (isBn ? 'পার্সেল' : 'Parcel')} · {isBn ? `${formatDigits(p.weight_kg ?? 1)} কেজি` : `${p.weight_kg ?? 1} kg`}
											</span>
										{/if}
										{#if p.is_fragile}
											<span class="text-[10px] font-black bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 border border-rose-200 dark:border-rose-800 px-2 py-0.5 rounded-md">
												{isBn ? 'ভঙ্গুর' : 'Fragile'}
											</span>
										{/if}
										{#if p.created_at}
											<span class="text-[10px] text-slate-500 dark:text-slate-400 inline-flex items-center gap-1">
												<Clock class="w-3 h-3" /> {timeAgoBn(p.created_at)}
											</span>
										{/if}
										{#if delayed}
											<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300 border border-rose-300 dark:border-rose-800 inline-flex items-center gap-1 animate-pulse">
												<AlertTriangle class="w-3 h-3" /> {isBn ? "বিলম্বিত" : "Delayed"}
											</span>
										{/if}
									</div>
									<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
										<b class="text-slate-900 dark:text-white">{p.sender_name}</b>
										{#if p.sender_phone}
											<a href="tel:{p.sender_phone}" class="inline-flex items-center gap-0.5 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline">
												<Phone class="w-3 h-3" /> {p.sender_phone}
											</a>
										{/if}
										<span>→</span>
										<b class="text-slate-900 dark:text-white">{p.receiver_name}</b>
										{#if p.receiver_phone}
											<a href="tel:{p.receiver_phone}" class="inline-flex items-center gap-0.5 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline">
												<Phone class="w-3 h-3" /> {p.receiver_phone}
											</a>
										{/if}
									</p>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 text-slate-400 shrink-0" /> {p.pickup_address} → {p.dropoff_address}
									</p>
									{#if p.notes}
										<p class="text-[11px] text-slate-600 dark:text-slate-400 flex items-center gap-1 italic">
											<FileText class="w-3 h-3 text-slate-400 shrink-0" /> {isBn ? 'নোট' : 'Notes'}: {p.notes}
										</p>
									{/if}
								</div>

								<div class="flex flex-col items-stretch lg:items-end gap-2 shrink-0">
									<div class="flex items-center gap-2 flex-wrap">
										{#if p.driver_id}
											<div class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300 flex items-center gap-1.5">
												<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
												<span>{p.driver_name || 'Assigned'}</span>
												{#if p.driver_phone}
													<a href="tel:{p.driver_phone}" class="text-emerald-700 dark:text-emerald-300 hover:underline ml-0.5 inline-flex items-center">
														<Phone class="w-3 h-3" />
													</a>
												{/if}
											</div>
										{:else}
											<Badge class="bg-rose-50 text-rose-600 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800 text-[10px] font-bold">
												{isBn ? 'রাইডার নেই' : 'No Rider'}
											</Badge>
										{/if}

										{#if !isTerminal}
											{#if !p.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => autoAssignRider('parcel', p.id)}
													disabled={busy}
													class="h-8 rounded-xl border-amber-300 bg-amber-50 hover:bg-amber-100 text-amber-800 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300 dark:hover:bg-amber-950 text-xs font-black cursor-pointer"
												>
													{#if busyActionMap[p.id] === 'auto'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<Zap class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'অটো' : 'Auto'}
												</Button>
											{/if}

											{#if st === 'rider_assigned' || (st === 'placed' && p.driver_id)}
												<Button
													size="sm"
													variant="outline"
													onclick={() => updateStatus('parcel', p.id, 'picked_up')}
													disabled={busy}
													class="h-8 rounded-xl border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 dark:border-indigo-800 dark:bg-indigo-950/60 dark:text-indigo-300 dark:hover:bg-indigo-950 text-xs font-bold cursor-pointer"
												>
													<Play class="w-3.5 h-3.5 mr-1" /> {isBn ? "পিকআপ" : "Pickup"}
												</Button>
											{/if}

											{#if ['picked_up', 'in_transit'].includes(st)}
												<Button
													size="sm"
													variant="outline"
													onclick={() => updateStatus('parcel', p.id, 'delivered')}
													disabled={busy}
													class="h-8 rounded-xl border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-950 text-xs font-bold cursor-pointer"
												>
													<Check class="w-3.5 h-3.5 mr-1" /> {isBn ? "ডেলিভারড" : "Delivered"}
												</Button>
											{/if}

											<Button
												size="sm"
												variant="outline"
												onclick={() => requestCancel('parcel', p.id, isBn ? `পার্সেল #${p.tracking_code}` : `Parcel #${p.tracking_code}`)}
												disabled={busy}
												class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60 text-xs font-bold cursor-pointer"
											>
												<XCircle class="w-3.5 h-3.5 mr-1" /> {isBn ? "বাতিল" : "Cancel"}
											</Button>
										{/if}
									</div>

									{#if !isTerminal}
										<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
											<select
												bind:value={selectedDriverMap[p.id]}
												class="h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 text-xs max-w-[260px]"
											>
												<option value="">{isBn ? 'রাইডার নির্বাচন করুন' : 'Select a rider'}</option>
												{#each drivers as d (d.id)}
													<option value={d.id}>{driverOptionLabel(d)}</option>
												{/each}
											</select>
											<Button
												size="sm"
												onclick={() => assignRider('parcel', p.id)}
												disabled={busy}
												class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
											>
												{#if busyActionMap[p.id] === 'assign'}
													<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
												{:else}
													<UserCheck class="w-3.5 h-3.5 mr-1" />
												{/if}
												{p.driver_id ? (isBn ? 'পরিবর্তন' : 'Change') : (isBn ? 'অ্যাসাইন' : 'Assign')}
											</Button>
											{#if p.driver_id}
												<Button
													size="sm"
													variant="outline"
													onclick={() => unassignRider('parcel', p.id)}
													disabled={busy}
													class="h-9 rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-bold cursor-pointer"
												>
													{#if busyActionMap[p.id] === 'unassign'}
														<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />
													{:else}
														<UserMinus class="w-3.5 h-3.5 mr-1" />
													{/if}
													{isBn ? 'আন-অ্যাসাইন' : 'Unassign'}
												</Button>
											{/if}
										</div>
										{#if warnings.length > 0}
											<div class="flex items-center gap-1.5 flex-wrap">
												{#each warnings as w}
													<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-amber-50 dark:bg-amber-950/70 border border-amber-200 dark:border-amber-800 text-[10px] font-bold text-amber-800 dark:text-amber-300">
														<AlertTriangle class="w-3 h-3 shrink-0" /> {w}
													</span>
												{/each}
											</div>
										{/if}
									{/if}
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{/if}
</div>

<!-- CANCEL CONFIRMATION MODAL -->
{#if cancelConfirm}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-labelledby="cancel-dialog-title">
		<button
			type="button"
			aria-label={isBn ? "বন্ধ করুন" : "Close"}
			onclick={() => (cancelConfirm = null)}
			class="absolute inset-0 w-full h-full bg-black/50 backdrop-blur-xs cursor-default"
		></button>
		<div class="relative z-10 bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full max-w-md overflow-hidden">
			<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<h2 id="cancel-dialog-title" class="text-sm font-black text-rose-600 dark:text-rose-400 flex items-center gap-2">
					<AlertTriangle class="w-4 h-4" /> {isBn ? "বাতিল নিশ্চিত করুন" : "Confirm Cancellation"}
				</h2>
				<button
					type="button"
					onclick={() => (cancelConfirm = null)}
					class="w-8 h-8 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center cursor-pointer text-slate-500 dark:text-slate-400"
					aria-label={isBn ? "মডাল বন্ধ করুন" : "Close modal"}
				>
					<X class="w-4 h-4" />
				</button>
			</div>
			<div class="p-5 space-y-4 text-xs">
				<p class="text-slate-700 dark:text-slate-300">
					{isBn ? 'আপনি কি নিশ্চিতভাবে' : 'Are you sure you want to cancel'} <b class="text-slate-900 dark:text-white">{cancelConfirm.label}</b>{isBn ? ' বাতিল করতে চান? অ্যাসাইন করা রাইডার স্বয়ংক্রিয়ভাবে মুক্ত হয়ে যাবেন।' : '? The assigned rider will be automatically unassigned.'}
				</p>
				<div>
					<label for="cancel-reason-input" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
						{isBn ? 'বাতিলের কারণ (ঐচ্ছিক)' : 'Cancellation reason (optional)'}
					</label>
					<input
						id="cancel-reason-input"
						bind:value={cancelConfirm.reason}
						placeholder={isBn ? "যেমন: কাস্টমার অনুরোধ, রাইডার পাওয়া যায়নি..." : "E.g., Customer request, rider unavailable..."}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
					/>
				</div>
				<div class="flex gap-2 pt-1">
					<Button
						variant="outline"
						onclick={() => (cancelConfirm = null)}
						class="flex-1 h-9 rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700 dark:text-slate-200"
					>
						{isBn ? 'ফিরে যান' : 'Go Back'}
					</Button>
					<Button
						onclick={confirmCancelAction}
						class="flex-1 h-9 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-black cursor-pointer"
					>
						{isBn ? 'হ্যাঁ, বাতিল করুন' : 'Yes, Cancel'}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- ADMIN MANUAL BOOKING MODAL -->
{#if showBookModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-labelledby="book-modal-title">
		<button
			type="button"
			aria-label={isBn ? "মডাল বন্ধ করুন" : "Close modal"}
			onclick={closeBookModal}
			class="absolute inset-0 w-full h-full bg-black/50 backdrop-blur-xs cursor-default"
		></button>
		<div class="relative z-10 bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full max-w-xl max-h-[90vh] flex flex-col overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between shrink-0">
				<h2 id="book-modal-title" class="text-base font-black text-slate-900 dark:text-white">
					{isBn ? 'অ্যাডমিন ম্যানুয়াল রাইডার বুকিং' : 'Admin Manual Rider Booking'}
				</h2>
				<button
					type="button"
					onclick={closeBookModal}
					class="w-8 h-8 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center cursor-pointer text-slate-500 dark:text-slate-400"
					aria-label={isBn ? "বন্ধ করুন" : "Close"}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-6 space-y-4 text-xs overflow-y-auto">
				<div class="grid grid-cols-2 gap-2">
					<button
						type="button"
						onclick={() => (bookMode = 'ride')}
						class="py-2.5 rounded-xl font-black cursor-pointer transition-colors {bookMode === 'ride'
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300'}"
					>
						<Car class="w-4 h-4 inline mr-1" /> {isBn ? "প্যাসেঞ্জার রাইড" : "Passenger Ride"}
					</button>
					<button
						type="button"
						onclick={() => (bookMode = 'parcel')}
						class="py-2.5 rounded-xl font-black cursor-pointer transition-colors {bookMode === 'parcel'
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300'}"
					>
						<Package class="w-4 h-4 inline mr-1" /> {isBn ? "পার্সেল রাইডার" : "Parcel Rider"}
					</button>
				</div>

				{#if bookMode === 'ride'}
					<div class="space-y-3">
						<div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
							<input
								bind:value={rideForm.customer_phone}
								placeholder={isBn ? "কাস্টমারের ফোন (ঐচ্ছিক)" : "Customer phone (optional)"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<select
								bind:value={rideForm.vehicle_type}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white"
							>
								<option value="bike">{isBn ? 'বাইক' : 'Bike'}</option>
								<option value="car">{isBn ? 'কার' : 'Car'}</option>
								<option value="premium">{isBn ? 'প্রিমিয়াম' : 'Premium'}</option>
								<option value="shuttle">{isBn ? 'শাটল' : 'Shuttle'}</option>
							</select>
							<select
								bind:value={rideForm.payment_method}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white"
							>
								<option value="cash">{isBn ? 'নগদ (Cash)' : 'Cash'}</option>
								<option value="bkash">{isBn ? 'বিকাশ (bKash)' : 'bKash'}</option>
								<option value="nagad">{isBn ? 'নগদ MFS (Nagad)' : 'Nagad'}</option>
								<option value="wallet">{isBn ? 'ওয়ালেট (Wallet)' : 'Wallet'}</option>
							</select>
						</div>

						<!-- Pickup with Dhaka Presets -->
						<div class="space-y-1.5">
							<label for="ride-pickup" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block">
								{isBn ? 'পিকআপ ঠিকানা *' : 'Pickup Address *'}
							</label>
							<input
								id="ride-pickup"
								bind:value={rideForm.pickup_address}
								oninput={() => syncRideAddressCoords('pickup')}
								placeholder={isBn ? "পিকআপ ঠিকানা *" : "Pickup Address *"}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<div class="flex flex-wrap gap-1">
								{#each DHAKA_PRESETS as preset (preset.nameEn)}
									<button
										type="button"
										onclick={() => applyRidePreset('pickup', preset)}
										class="px-2 py-0.5 rounded-lg text-[10px] font-bold cursor-pointer border transition-colors {rideForm.pickup_address === (isBn ? preset.addressBn : preset.addressEn)
											? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
											: 'bg-slate-100 text-slate-600 border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 dark:hover:bg-slate-700'}"
									>
										{isBn ? preset.nameBn : preset.nameEn}
									</button>
								{/each}
							</div>
						</div>

						<!-- Dropoff with Dhaka Presets -->
						<div class="space-y-1.5">
							<label for="ride-dropoff" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block">
								{isBn ? 'গন্তব্য ঠিকানা *' : 'Destination Address *'}
							</label>
							<input
								id="ride-dropoff"
								bind:value={rideForm.dropoff_address}
								oninput={() => syncRideAddressCoords('dropoff')}
								placeholder={isBn ? "গন্তব্য ঠিকানা *" : "Destination Address *"}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<div class="flex flex-wrap gap-1">
								{#each DHAKA_PRESETS as preset (preset.nameEn)}
									<button
										type="button"
										onclick={() => applyRidePreset('dropoff', preset)}
										class="px-2 py-0.5 rounded-lg text-[10px] font-bold cursor-pointer border transition-colors {rideForm.dropoff_address === (isBn ? preset.addressBn : preset.addressEn)
											? 'bg-emerald-600 text-white border-emerald-600'
											: 'bg-slate-100 text-slate-600 border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 dark:hover:bg-slate-700'}"
									>
										{isBn ? preset.nameBn : preset.nameEn}
									</button>
								{/each}
							</div>
						</div>

						<!-- Live Ride Estimate Preview -->
						<div class="rounded-2xl border border-indigo-200 dark:border-indigo-900/80 bg-indigo-50/70 dark:bg-indigo-950/40 p-3 flex items-center justify-between gap-3">
							<div class="space-y-0.5">
								<p class="text-[10px] font-bold text-indigo-700 dark:text-indigo-300 uppercase">{isBn ? 'আনুমানিক দূরত্ব ও সময়' : 'Estimated Distance & Time'}</p>
								<p class="text-xs font-black text-slate-900 dark:text-white font-mono">
									{isBn ? `${formatDigits(rideEstimate.distKm.toFixed(1))} কিমি · ~${formatDigits(rideEstimate.durationMin)} মিনিট` : `${rideEstimate.distKm.toFixed(1)} km · ~${rideEstimate.durationMin} min`}
								</p>
							</div>
							<div class="text-right">
								<p class="text-[10px] font-bold text-emerald-700 dark:text-emerald-400">{isBn ? 'আনুমানিক ভাড়া' : 'Estimated Fare'}</p>
								<p class="text-lg font-black text-emerald-700 dark:text-emerald-300 font-mono">
									{formatBDTPlain(rideEstimate.fareBDT)}
								</p>
							</div>
						</div>

						<div>
							<label for="adm-ride-drv" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
								{isBn ? 'সরাসরি ড্রাইভার অ্যাসাইন করুন (ঐচ্ছিক)' : 'Directly Assign Driver (Optional)'}
							</label>
							<select
								id="adm-ride-drv"
								bind:value={rideForm.driver_id}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white"
							>
								<option value="">{isBn ? 'অটো কিউ (সব অনলাইন ড্রাইভার দেখতে পাবে)' : 'Auto Queue (Visible to all online drivers)'}</option>
								{#each drivers as d (d.id)}
									<option value={d.id}>{driverOptionLabel(d)}</option>
								{/each}
							</select>
						</div>
					</div>
				{:else}
					<div class="space-y-2.5">
						<div class="grid grid-cols-2 gap-2">
							<input
								bind:value={parcelForm.sender_name}
								placeholder={isBn ? "প্রেরকের নাম" : "Sender name"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<input
								bind:value={parcelForm.sender_phone}
								placeholder={isBn ? "প্রেরকের ফোন" : "Sender phone"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
						</div>

						<div class="space-y-1.5">
							<input
								bind:value={parcelForm.pickup_address}
								oninput={() => syncParcelAddressCoords('pickup')}
								placeholder={isBn ? "পিকআপ ঠিকানা *" : "Pickup Address *"}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<div class="flex flex-wrap gap-1">
								{#each DHAKA_PRESETS as preset (preset.nameEn)}
									<button
										type="button"
										onclick={() => applyParcelPreset('pickup', preset)}
										class="px-2 py-0.5 rounded-lg text-[10px] font-bold cursor-pointer border transition-colors {parcelForm.pickup_address === (isBn ? preset.addressBn : preset.addressEn)
											? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
											: 'bg-slate-100 text-slate-600 border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 dark:hover:bg-slate-700'}"
									>
										{isBn ? preset.nameBn : preset.nameEn}
									</button>
								{/each}
							</div>
						</div>

						<div class="grid grid-cols-2 gap-2">
							<input
								bind:value={parcelForm.receiver_name}
								placeholder={isBn ? "প্রাপকের নাম *" : "Receiver name *"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<input
								bind:value={parcelForm.receiver_phone}
								placeholder={isBn ? "প্রাপকের ফোন *" : "Receiver phone *"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
						</div>

						<div class="space-y-1.5">
							<input
								bind:value={parcelForm.dropoff_address}
								oninput={() => syncParcelAddressCoords('dropoff')}
								placeholder={isBn ? "ড্রপ-অফ ঠিকানা *" : "Drop-off address *"}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<div class="flex flex-wrap gap-1">
								{#each DHAKA_PRESETS as preset (preset.nameEn)}
									<button
										type="button"
										onclick={() => applyParcelPreset('dropoff', preset)}
										class="px-2 py-0.5 rounded-lg text-[10px] font-bold cursor-pointer border transition-colors {parcelForm.dropoff_address === (isBn ? preset.addressBn : preset.addressEn)
											? 'bg-emerald-600 text-white border-emerald-600'
											: 'bg-slate-100 text-slate-600 border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 dark:hover:bg-slate-700'}"
									>
										{isBn ? preset.nameBn : preset.nameEn}
									</button>
								{/each}
							</div>
						</div>

						<div class="grid grid-cols-3 gap-2">
							<select
								bind:value={parcelForm.parcel_category}
								class="h-10 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white"
							>
								<option value="document">{isBn ? 'ডকুমেন্ট' : 'Document'}</option>
								<option value="food">{isBn ? 'খাবার' : 'Food'}</option>
								<option value="electronics">{isBn ? 'ইলেকট্রনিক্স' : 'Electronics'}</option>
								<option value="medicine">{isBn ? 'ওষুধ' : 'Medicine'}</option>
								<option value="clothing">{isBn ? 'পোশাক' : 'Clothing'}</option>
								<option value="other">{isBn ? 'অন্যান্য' : 'Other'}</option>
							</select>
							<input
								type="number"
								min="0.5"
								step="0.5"
								bind:value={parcelForm.weight_kg}
								placeholder={isBn ? "ওজন (কেজি)" : "Weight (kg)"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
							<input
								type="number"
								min="0"
								step="10"
								bind:value={parcelForm.cod_amount_bdt}
								placeholder={isBn ? "COD (৳)" : "COD (৳)"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-center">
							<label class="inline-flex items-center gap-2 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold cursor-pointer">
								<input type="checkbox" bind:checked={parcelForm.is_fragile} class="rounded" />
								<span>{isBn ? 'ভঙ্গুর' : 'Fragile'} পণ্য (+৳৩০)</span>
							</label>
							<input
								bind:value={parcelForm.notes}
								placeholder={isBn ? "অতিরিক্ত নোট (ঐচ্ছিক)" : "Additional notes (optional)"}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
							/>
						</div>

						<!-- Live Parcel Estimate Preview -->
						<div class="rounded-2xl border border-rose-200 dark:border-rose-900/70 bg-rose-50/70 dark:bg-rose-950/40 p-3 flex items-center justify-between gap-3">
							<div class="space-y-0.5">
								<p class="text-[10px] font-bold text-rose-700 dark:text-rose-300 uppercase">{isBn ? 'আনুমানিক দূরত্ব ও পার্সেল' : 'Estimated Distance & Parcel'}</p>
								<p class="text-xs font-black text-slate-900 dark:text-white font-mono">
									{isBn
										? `${formatDigits(parcelEstimate.distKm.toFixed(1))} কিমি · ${formatDigits(parcelEstimate.weight)} কেজি${parcelForm.is_fragile ? ' · ভঙ্গুর' : ''}`
										: `${parcelEstimate.distKm.toFixed(1)} km · ${parcelEstimate.weight} kg${parcelForm.is_fragile ? ' · Fragile' : ''}`}
								</p>
							</div>
							<div class="text-right">
								<p class="text-[10px] font-bold text-emerald-700 dark:text-emerald-400">{isBn ? 'আনুমানিক ডেলিভারি ফি' : 'Estimated Delivery Fee'}</p>
								<p class="text-lg font-black text-emerald-700 dark:text-emerald-300 font-mono">
									{formatBDTPlain(parcelEstimate.feeBDT)}
								</p>
							</div>
						</div>

						<div>
							<label for="adm-par-drv" class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
								{isBn ? 'সরাসরি রাইডার অ্যাসাইন করুন (ঐচ্ছিক)' : 'Directly Assign Rider (Optional)'}
							</label>
							<select
								id="adm-par-drv"
								bind:value={parcelForm.driver_id}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white"
							>
								<option value="">{isBn ? 'অটো কিউ (সব অনলাইন রাইডার দেখতে পাবে)' : 'Auto Queue (Visible to all online riders)'}</option>
								{#each drivers as d (d.id)}
									<option value={d.id}>{driverOptionLabel(d)}</option>
								{/each}
							</select>
						</div>
					</div>
				{/if}

				<div class="flex gap-2 pt-2">
					<Button
						variant="outline"
						onclick={closeBookModal}
						class="flex-1 h-10 rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700 dark:text-slate-200"
					>
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button
						onclick={submitManualBooking}
						disabled={bookingSubmitting}
						class="flex-1 h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black cursor-pointer"
					>
						{bookingSubmitting ? (isBn ? 'বুকিং হচ্ছে...' : 'Booking...') : (isBn ? 'কনফার্ম বুকিং' : 'Confirm Booking')}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
