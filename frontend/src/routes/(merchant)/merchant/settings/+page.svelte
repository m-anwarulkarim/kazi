<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { errorCode, errorText, tr } from '../_lib/format';
	import { searchPlaces } from '../_lib/places';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import InviteWidget from '$lib/components/shared/invite-widget.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import MerchantCuisineSelector from '../_components/MerchantCuisineSelector.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import BrandPicker from '$lib/components/shared/BrandPicker.svelte';
	import MerchantFxProtectionCard from '../_components/MerchantFxProtectionCard.svelte';
	import MerchantKycDocumentsCard from '../_components/MerchantKycDocumentsCard.svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import {
		Settings,
		Store,
		Clock,
		Save,
		Building2,
		MapPin,
		Percent,
		Camera,
		ImagePlus,
		RefreshCw,
		Wallet,
		Landmark,
		Smartphone,
		ArrowUpRight,
		CheckCircle2,
		ShieldCheck,
		AlertCircle,
		Loader2,
		Trash2,
		Star,
		Lock,
		Info,
		Printer,
		Zap,
		Crosshair,
		Search,
		LayoutGrid,
		X,
		Send,
		Globe2,
		Banknote,
		Briefcase,
		Check
	} from 'lucide-svelte';
	import { silentAutoPrint, generateTestKOT } from '$lib/utils/print';
	import {
		type RestaurantDetails,
		type PayoutMethod,
		type MerchantPayoutAccount,
		BUSINESS_MODEL_OPTIONS,
		PAYOUT_METHODS,
		WEEK_DAYS
	} from './_lib/constants';

	const vc = $derived(merchantStore.verticalConfig);
	const isBn = $derived(i18n.isBangla);

	let merchantId = $state<string | null>(null);
	let restaurant = $state<RestaurantDetails | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let savingPayout = $state(false);
	let uploadingLogo = $state(false);
	let uploadingBanner = $state(false);
	let logoInputEl = $state<HTMLInputElement | null>(null);
	let bannerInputEl = $state<HTMLInputElement | null>(null);
	// null = the field is empty = "clear this value" (sent deliberately as 0 / "")
	let prepTime = $state<number | null>(null);
	let manualDeliveryTimeMin = $state<number | null>(null);
	let manualDeliveryTimeMax = $state<number | null>(null);
	let minOrder = $state<number | null>(null);
	// Task 1 (Delivery Timing, Radius & Per-Mile/Km Pricing) — internal vs customer-facing ETA,
	// free-delivery radius/threshold, and the per-mile/km overage charge beyond it.
	let avgPrepTimeMins = $state<number | null>(null);
	let customerDeliveryTimeMins = $state<number | null>(null);
	let freeDeliveryRadius = $state<number | null>(null);
	// free_delivery_min_order / extra_per_mile_charge are entered here in MAJOR currency units
	// (e.g. 15.00) and converted to minor units (paisa/pence/cents) only when saving (Guardrail 1).
	let freeDeliveryMinOrderMajor = $state<number | null>(null);
	let extraPerMileChargeMajor = $state<number | null>(null);
	let maxDeliveryRadius = $state<number | null>(null);
	// Task 2 (Store-Level VAT%) — 'inherit' sends null, 'exempt' sends 0, 'custom' sends the typed %.
	let vatMode = $state<'inherit' | 'exempt' | 'custom'>('inherit');
	let vatCustomValue = $state<number | null>(null);
	// Service-driven dynamic setting modules (pharmacy_compliance, retail_policies & dine_in)
	let drugLicenseNumber = $state('');
	let isInstantPharmacy = $state(false);
	let returnWindowDays = $state<number | null>(null);
	let warrantyPolicy = $state('');
	let dineInEnabled = $state(false);
	let deliveryEnabled = $state(true);
	let pickupEnabled = $state(true);
	let description = $state('');
	let autoAccept = $state(false);
	let autoPrint = $state(false);
	let autoPrintFormat = $state<'kot' | 'receipt' | 'both'>('kot');
	let autoPrintCopies = $state<number>(1);
	let testPrinting = $state(false);
	let businessName = $state('');
	let brandId = $state<string | null>(null);
	let brandName = $state('');
	let storeSlug = $state('');
	let metaTitle = $state('');
	let metaDescription = $state('');
	let metaKeywords = $state<string[]>([]);
	let storePhone = $state('');
	let storeEmail = $state('');
	let ownerName = $state('');
	let taxId = $state('');
	let postcode = $state('');
	let cityName = $state('');
	let fullAddress = $state('');
	let landmark = $state('');
	let businessModels = $state<string[]>(['B2C']);
	let codStatus = $state<'disabled' | 'pending_approval' | 'approved' | 'rejected'>('disabled');
	let codSubmitting = $state(false);
	let latitude = $state('');
	let longitude = $state('');
	let mapLat = $state<number | null>(null);
	let mapLng = $state<number | null>(null);
	let geocodingAddress = $state(false);

	$effect(() => {
		if (mapLat != null && mapLng != null && Number.isFinite(mapLat) && Number.isFinite(mapLng)) {
			latitude = mapLat.toFixed(6);
			longitude = mapLng.toFixed(6);
		}
	});

	// Store Schedule & Slots
	let is247 = $state(false);
	let openDays = $state<string[]>(['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']);
	let scheduleSlots = $state<Array<{ slot: string; open: string; close: string }>>([
		{ slot: 'Breakfast', open: '08:00', close: '11:30' },
		{ slot: 'Lunch', open: '12:00', close: '16:00' },
		{ slot: 'Dinner', open: '18:00', close: '23:00' }
	]);
	let savingSchedule = $state(false);

	function toggleOpenDay(dayKey: string) {
		if (openDays.includes(dayKey)) {
			openDays = openDays.filter((d) => d !== dayKey);
		} else {
			openDays = [...openDays, dayKey];
		}
	}

	function applySlotPreset(count: 2 | 3 | 4) {
		is247 = false;
		if (count === 2) {
			scheduleSlots = [
				{ slot: 'Lunch', open: '11:00', close: '16:00' },
				{ slot: 'Dinner', open: '17:00', close: '23:00' }
			];
		} else if (count === 3) {
			scheduleSlots = [
				{ slot: 'Breakfast', open: '08:00', close: '11:30' },
				{ slot: 'Lunch', open: '12:00', close: '16:00' },
				{ slot: 'Dinner', open: '18:00', close: '23:00' }
			];
		} else {
			scheduleSlots = [
				{ slot: 'Breakfast', open: '07:30', close: '11:00' },
				{ slot: 'Lunch', open: '12:00', close: '15:30' },
				{ slot: 'Snacks', open: '16:00', close: '18:30' },
				{ slot: 'Dinner', open: '19:00', close: '23:30' }
			];
		}
	}

	function addCustomSlot() {
		is247 = false;
		scheduleSlots = [...scheduleSlots, { slot: 'Custom', open: '09:00', close: '22:00' }];
	}

	function applyRetailPreset(preset: 'standard' | 'extended' | 'split' | '247') {
		if (preset === '247') {
			is247 = true;
			return;
		}
		is247 = false;
		if (preset === 'standard') {
			scheduleSlots = [{ slot: 'Store Hours', open: '09:00', close: '22:00' }];
		} else if (preset === 'extended') {
			scheduleSlots = [{ slot: 'Store Hours', open: '07:00', close: '23:00' }];
		} else {
			scheduleSlots = [
				{ slot: 'Morning', open: '08:00', close: '13:00' },
				{ slot: 'Evening', open: '17:00', close: '22:00' }
			];
		}
	}

	/** Hydrates the schedule UI from `operating_hours` (one row per day/slot). Falls back to a
	 *  vertical-aware default — meal slots for food stores, a single "Store Hours" shift for
	 *  retail/grocery/pharmacy — when the merchant has never saved a schedule yet. */
	function hydrateOperatingHours(hours: RestaurantDetails['operating_hours']) {
		if (!hours || hours.length === 0) {
			if (!merchantStore.hasSettingModule('meal_slots')) {
				is247 = false;
				openDays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
				scheduleSlots = [{ slot: 'Store Hours', open: '09:00', close: '22:00' }];
			}
			return;
		}
		const openDayKeys = WEEK_DAYS.map((d) => d.key).filter((key) =>
			hours.some((h) => h.day === key && !h.closed)
		);
		openDays = openDayKeys;
		const anyFull247 = hours.some((h) => h.is_24_7);
		is247 = anyFull247;
		if (!anyFull247 && openDayKeys.length > 0) {
			const daySlots = hours.filter((h) => h.day === openDayKeys[0] && !h.closed && !h.is_24_7);
			if (daySlots.length > 0) {
				scheduleSlots = daySlots.map((h) => ({
					slot: h.slot || 'Slot',
					open: h.open,
					close: h.close
				}));
			}
		}
	}

	async function saveStoreSchedule() {
		if (!merchantId || savingSchedule) return;
		savingSchedule = true;
		try {
			const hoursPayload: Array<{ day: string; open: string; close: string; slot?: string; is_24_7?: boolean; closed?: boolean }> = [];
			for (const d of WEEK_DAYS) {
				if (!openDays.includes(d.key)) {
					hoursPayload.push({ day: d.key, open: '00:00', close: '00:00', closed: true });
				} else if (is247) {
					hoursPayload.push({ day: d.key, open: '00:00', close: '23:59', slot: '24/7', is_24_7: true });
				} else {
					for (const s of scheduleSlots) {
						hoursPayload.push({ day: d.key, open: s.open, close: s.close, slot: s.slot });
					}
				}
			}
			const res = await api.put('/restaurants/my/store-hours', { hours: hoursPayload });
			if (res.success) {
				toast.success('Store schedule saved successfully');
			} else {
				toast.error(res.error || 'Failed to save schedule');
			}
		} catch {
			toast.error(t('unable_to_connect_to_the_server'));
		} finally {
			savingSchedule = false;
		}
	}

	// ── Service / Scope change requests (verified merchant -> Super Admin approval) ──
	interface ServiceTreeNode {
		id: string;
		slug: string;
		name: string;
		icon?: string;
		services?: Array<{ id: string; slug: string; name: string; icon?: string }>;
	}
	interface CuisineOption {
		id: string;
		name: string;
		slug: string;
	}
	interface MerchantChangeRequest {
		id: string;
		request_type: 'profile' | 'services' | 'cuisines' | 'scope';
		status: 'pending' | 'approved' | 'rejected' | 'suspended';
		changes: Record<string, unknown>;
		rejection_reason?: string | null;
		created_at: string;
	}

	let crOpen = $state(false);
	let crLoading = $state(false);
	let crSaving = $state(false);
	let crWithdrawing = $state(false);
	let crServiceTree = $state<ServiceTreeNode[]>([]);
	let crCuisineOptions = $state<CuisineOption[]>([]);
	let crSelectedServiceIds = $state<string[]>([]);
	let crSelectedCuisineIds = $state<string[]>([]);
	let crOriginalCuisineIds = $state<string[]>([]);
	let crServiceScope = $state<'local' | 'national' | 'global'>('local');
	let myChangeRequests = $state<MerchantChangeRequest[]>([]);
	/** Most recent non-profile (services/cuisines/scope) request — the only kind shown as a banner here. */
	const latestScopeChangeRequest = $derived(
		myChangeRequests
			.filter((r) => r.request_type === 'services' || r.request_type === 'cuisines' || r.request_type === 'scope')
			.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())[0] ?? null
	);

	async function loadMyChangeRequests() {
		try {
			// Singular endpoint — returns the merchant's one pending request, else the most
			// recently decided one, else null (shared by profile and services/cuisines/scope requests).
			const res = await api.get<MerchantChangeRequest | null>('/restaurants/onboarding/change-request');
			myChangeRequests = res.data ? [res.data] : [];
		} catch {
			/* keep last known state — this banner is informational, never blocking */
		}
	}

	async function openChangeRequestModal() {
		crOpen = true;
		crSelectedServiceIds = [...merchantStore.serviceSlugs];
		crServiceScope = (merchantStore.profile as any)?.service_scope || 'local';
		crSelectedCuisineIds = [];
		crOriginalCuisineIds = [];
		crLoading = true;
		try {
			const calls: Promise<any>[] = [api.get<ServiceTreeNode[]>('/services/tree')];
			if (merchantStore.hasSettingModule('cuisines')) {
				calls.push(
					api.get<{ cuisine_ids?: string[]; available_cuisines?: CuisineOption[] }>('/restaurants/my/cuisines')
				);
			}
			const results = await Promise.allSettled(calls);
			if (results[0].status === 'fulfilled' && Array.isArray(results[0].value?.data)) {
				crServiceTree = results[0].value.data;
			}
			if (merchantStore.hasSettingModule('cuisines')) {
				if (results[1]?.status === 'fulfilled' && results[1].value?.data) {
					const d = results[1].value.data;
					if (Array.isArray(d.available_cuisines)) {
						crCuisineOptions = d.available_cuisines;
					} else {
						const fb = await api.get<CuisineOption[]>('/restaurants/cuisines?scope=merchant');
						crCuisineOptions = Array.isArray(fb.data) ? fb.data : [];
					}
					if (Array.isArray(d.cuisine_ids)) {
						crSelectedCuisineIds = d.cuisine_ids;
						crOriginalCuisineIds = [...d.cuisine_ids];
					}
				}
			}
		} catch {
			toast.error(t('unable_to_connect_to_the_server'));
		} finally {
			crLoading = false;
		}
	}

	function toggleCrService(slug: string) {
		crSelectedServiceIds = crSelectedServiceIds.includes(slug)
			? crSelectedServiceIds.filter((s) => s !== slug)
			: [...crSelectedServiceIds, slug];
	}
	function toggleCrCuisine(id: string) {
		crSelectedCuisineIds = crSelectedCuisineIds.includes(id)
			? crSelectedCuisineIds.filter((c) => c !== id)
			: [...crSelectedCuisineIds, id];
	}

	async function submitChangeRequest() {
		if (crSaving) return;
		const servicesChanged =
			crSelectedServiceIds.length !== merchantStore.serviceSlugs.length ||
			crSelectedServiceIds.some((s) => !merchantStore.serviceSlugs.includes(s));
		const scopeChanged = crServiceScope !== ((merchantStore.profile as any)?.service_scope || 'local');
		const cuisinesChanged =
			merchantStore.hasSettingModule('cuisines') &&
			(crSelectedCuisineIds.length !== crOriginalCuisineIds.length ||
				crSelectedCuisineIds.some((c) => !crOriginalCuisineIds.includes(c)));
		if (!servicesChanged && !scopeChanged && !cuisinesChanged) {
			toast.error(t('md_change_before_submit'));
			return;
		}
		crSaving = true;
		try {
			const body: Record<string, unknown> = {};
			if (servicesChanged) body.service_ids = crSelectedServiceIds;
			if (scopeChanged) body.service_scope = crServiceScope;
			if (cuisinesChanged) body.cuisine_ids = crSelectedCuisineIds;
			const res = await api.post<MerchantChangeRequest>('/restaurants/my/change-requests', body);
			if (res.success) {
				toast.success('Change request sent for admin approval');
				crOpen = false;
				await loadMyChangeRequests();
			} else {
				toast.error(res.error || 'Could not submit the change request');
			}
		} catch (e) {
			toast.error(errorText(e, t('unable_to_connect_to_the_server')));
		} finally {
			crSaving = false;
		}
	}

	async function withdrawChangeRequest() {
		if (!latestScopeChangeRequest || crWithdrawing) return;
		crWithdrawing = true;
		try {
			const res = await api.delete('/restaurants/onboarding/change-request');
			if (res.success) {
				toast.success(t('ui_request_withdrawn') || 'Request withdrawn');
				await loadMyChangeRequests();
			}
		} catch {
			toast.error(t('unable_to_connect_to_the_server'));
		} finally {
			crWithdrawing = false;
		}
	}

	/** values as loaded from the server, so only what really changed is sent */
	let saved = $state({
		businessName: '',
		brandId: '',
		storePhone: '',
		storeEmail: '',
		ownerName: '',
		taxId: '',
		postcode: '',
		cityName: '',
		prepTime: 0,
		minOrder: 0,
		manualDeliveryTimeMin: 0,
		manualDeliveryTimeMax: 0,
		description: '',
		autoAccept: false,
		autoPrint: false,
		autoPrintFormat: 'kot' as 'kot' | 'receipt' | 'both',
		autoPrintCopies: 1,
		fullAddress: '',
		landmark: '',
		businessModelsKey: 'B2C',
		latitude: '',
		longitude: '',
		avgPrepTimeMins: 0,
		customerDeliveryTimeMins: 0,
		freeDeliveryRadius: 0,
		freeDeliveryMinOrderMajor: 0,
		extraPerMileChargeMajor: 0,
		maxDeliveryRadius: 0,
		vatMode: 'inherit' as 'inherit' | 'exempt' | 'custom',
		vatCustomValue: 0,
		drugLicenseNumber: '',
		isInstantPharmacy: false,
		returnWindowDays: 0,
		warrantyPolicy: '',
		dineInEnabled: false,
		deliveryEnabled: true,
		pickupEnabled: true,
		storeSlug: '',
		metaTitle: '',
		metaDescription: '',
		metaKeywordsKey: ''
	});
	let formErrors = $state<{ prep?: string; min?: string; desc?: string }>({});
	const DESC_MAX = 5000;
	const dirty = $derived(
		businessName.trim() !== saved.businessName ||
			(brandId ?? '') !== saved.brandId ||
			storePhone.trim() !== saved.storePhone ||
			storeEmail.trim() !== saved.storeEmail ||
			ownerName.trim() !== saved.ownerName ||
			taxId.trim() !== saved.taxId ||
			postcode.trim().toUpperCase() !== saved.postcode ||
			cityName.trim() !== saved.cityName ||
			(prepTime ?? 0) !== saved.prepTime ||
			(minOrder ?? 0) !== saved.minOrder ||
			(manualDeliveryTimeMin ?? 0) !== saved.manualDeliveryTimeMin ||
			(manualDeliveryTimeMax ?? 0) !== saved.manualDeliveryTimeMax ||
			description.trim() !== saved.description ||
			autoAccept !== saved.autoAccept ||
			autoPrint !== saved.autoPrint ||
			autoPrintFormat !== saved.autoPrintFormat ||
			autoPrintCopies !== saved.autoPrintCopies ||
			fullAddress.trim() !== saved.fullAddress ||
			landmark.trim() !== saved.landmark ||
			[...businessModels].sort().join(',') !== saved.businessModelsKey ||
			latitude.trim() !== saved.latitude ||
			longitude.trim() !== saved.longitude ||
			(avgPrepTimeMins ?? 0) !== saved.avgPrepTimeMins ||
			(customerDeliveryTimeMins ?? 0) !== saved.customerDeliveryTimeMins ||
			(freeDeliveryRadius ?? 0) !== saved.freeDeliveryRadius ||
			(freeDeliveryMinOrderMajor ?? 0) !== saved.freeDeliveryMinOrderMajor ||
			(extraPerMileChargeMajor ?? 0) !== saved.extraPerMileChargeMajor ||
			(maxDeliveryRadius ?? 0) !== saved.maxDeliveryRadius ||
			vatMode !== saved.vatMode ||
			(vatCustomValue ?? 0) !== saved.vatCustomValue ||
			drugLicenseNumber.trim() !== saved.drugLicenseNumber ||
			isInstantPharmacy !== saved.isInstantPharmacy ||
			(returnWindowDays ?? 0) !== saved.returnWindowDays ||
			warrantyPolicy.trim() !== saved.warrantyPolicy ||
			dineInEnabled !== saved.dineInEnabled ||
			deliveryEnabled !== saved.deliveryEnabled ||
			pickupEnabled !== saved.pickupEnabled ||
			storeSlug.trim() !== saved.storeSlug ||
			metaTitle.trim() !== saved.metaTitle ||
			metaDescription.trim() !== saved.metaDescription ||
			metaKeywords.map((k) => k.trim()).filter(Boolean).join('|') !== saved.metaKeywordsKey
	);
	const storeStatus = $derived(String(restaurant?.status ?? merchantStore.profile?.status ?? '').toLowerCase());
	// MFS (bKash/Nagad/Rocket) is a Bangladesh-only mobile-wallet rail; hide it for every other
	// country rather than showing an irrelevant local payout method to a UK/US merchant.
	const supportsMfs = $derived.by(() => (merchantStore.profile?.country_code || country.code || 'BD') === 'BD');
	const visiblePayoutMethods = $derived(
		supportsMfs ? PAYOUT_METHODS : PAYOUT_METHODS.filter((m) => !['bkash', 'nagad', 'rocket'].includes(m.id))
	);

	// Payout & Bank Account state
	let defaultMethod = $state<PayoutMethod>('bkash');
	let bkashNumber = $state('');
	let nagadNumber = $state('');
	let rocketNumber = $state('');
	let bankName = $state('');
	let bankBranch = $state('');
	let bankAccountNumber = $state('');
	let bankAccountName = $state('');
	let routingNumber = $state('');

	function toggleBusinessModel(model: string) {
		if (businessModels.includes(model)) {
			if (businessModels.length <= 1) return;
			businessModels = businessModels.filter((m) => m !== model);
		} else {
			businessModels = [...businessModels, model];
		}
	}

	async function handleCodAction(enable: boolean) {
		if (codSubmitting) return;
		codSubmitting = true;
		try {
			const res = await api.post<{ cod_status?: string; cod_enabled?: boolean }>(
				'/restaurants/my/cod-request',
				{ enable }
			);
			if (res.success) {
				const nextStatus =
					(res.data?.cod_status as 'disabled' | 'pending_approval' | 'approved' | 'rejected') ||
					(enable ? 'pending_approval' : 'disabled');
				codStatus = nextStatus;
				if (restaurant) {
					restaurant = {
						...restaurant,
						cod_status: nextStatus,
						cod_enabled: nextStatus === 'approved'
					};
				}
				toast.success(
					enable
						? 'Cash on Delivery enablement request submitted for Admin approval'
						: 'Cash on Delivery disabled for your store'
				);
			} else {
				toast.error(res.error || res.message || 'Could not update Cash on Delivery status');
			}
		} catch (e) {
			toast.error(errorText(e, t('unable_to_connect_to_the_server')));
		} finally {
			codSubmitting = false;
		}
	}

	function normalizeDigits(val: string): string {
		return val.replace(/[\s-]/g, '').trim();
	}

	function isValidBd11(val: string): boolean {
		const cleaned = normalizeDigits(val);
		return /^01[3-9]\d{8}$/.test(cleaned);
	}

	function isValidRocket(val: string): boolean {
		const cleaned = normalizeDigits(val);
		return /^01[3-9]\d{8,9}$/.test(cleaned);
	}

	const bkashInvalid = $derived(
		bkashNumber.trim().length > 0 && !isValidBd11(bkashNumber)
	);
	const nagadInvalid = $derived(
		nagadNumber.trim().length > 0 && !isValidBd11(nagadNumber)
	);
	const rocketInvalid = $derived(
		rocketNumber.trim().length > 0 && !isValidRocket(rocketNumber)
	);

	function toValidPayoutMethod(val: string | undefined): PayoutMethod {
		const m = (val || '').toLowerCase();
		if (m === 'bkash' || m === 'nagad' || m === 'rocket' || m === 'bank' || m === 'wallet') {
			return m;
		}
		return 'bkash';
	}

	async function loadSettings() {
		try {
			loading = true;
			const [resResult, payoutResult] = await Promise.allSettled([
				api.get<RestaurantDetails>('/restaurants/my'),
				api.get<MerchantPayoutAccount>('/restaurants/my/payout-accounts')
			]);

			if (resResult.status === 'fulfilled' && resResult.value.success && resResult.value.data) {
				const data = resResult.value.data;
				merchantId = data.id;
				restaurant = {
					...data,
					banner_url: data.cover_image_url || data.banner_url || ''
				};
				const prep = Number(data.prep_time_avg ?? data.avg_prep_time ?? 0) || 0;
					const min = Number(data.config?.min_order_amount ?? data.min_order_amount ?? 0) || 0;
				prepTime = prep > 0 ? prep : null;
				minOrder = min > 0 ? min : null;
				const mdtMin = Number((data as any).manual_delivery_time_min ?? 0) || 0;
				const mdtMax = Number((data as any).manual_delivery_time_max ?? 0) || 0;
				manualDeliveryTimeMin = mdtMin > 0 ? mdtMin : null;
				manualDeliveryTimeMax = mdtMax > 0 ? mdtMax : null;
				description = (data.description ?? '').trim();
				autoAccept = data.auto_accept_orders ?? false;
				autoPrint = data.auto_print_orders ?? false;
				autoPrintFormat = (data.auto_print_format as 'kot' | 'receipt' | 'both') || 'kot';
				autoPrintCopies = Number(data.auto_print_copies ?? 1) || 1;
				businessName = (data.business_name ?? '').trim();
				storePhone = (data.phone ?? '').trim();
				storeEmail = (data.email ?? '').trim();
				ownerName = (data.owner_name ?? '').trim();
				taxId = (data.tax_id ?? '').trim();
				postcode = (data.postcode ?? '').trim().toUpperCase();
				cityName = (data.city_name ?? '').trim();
				fullAddress = data.full_address || '';
				landmark = (data.landmark ?? '').trim();
				businessModels =
					Array.isArray(data.business_models) && data.business_models.length > 0
						? [...data.business_models]
						: ['B2C'];
				const rawCodStatus = String(data.cod_status || '').toLowerCase();
				if (
					rawCodStatus === 'disabled' ||
					rawCodStatus === 'pending_approval' ||
					rawCodStatus === 'approved' ||
					rawCodStatus === 'rejected'
				) {
					codStatus = rawCodStatus;
				} else {
					codStatus = data.cod_enabled ? 'approved' : 'disabled';
				}
				latitude = data.location?.lat !== undefined ? String(data.location.lat) : '';
				longitude = data.location?.lng !== undefined ? String(data.location.lng) : '';
				mapLat = data.location?.lat !== undefined ? Number(data.location.lat) : null;
				mapLng = data.location?.lng !== undefined ? Number(data.location.lng) : null;

				// Task 1 — internal prep/ETA + free-delivery radius & per-mile/km pricing.
				// free_delivery_min_order / extra_per_mile_charge arrive in MINOR units (paisa/pence/
				// cents); divide by 100 to show major-unit currency in this UI (Guardrail 1).
				const apt = data.avg_prep_time_mins ?? null;
				const cdt = data.customer_delivery_time_mins ?? null;
				avgPrepTimeMins = apt !== null && apt > 0 ? apt : null;
				customerDeliveryTimeMins = cdt !== null && cdt > 0 ? cdt : null;
				const fdRadius = Number(data.free_delivery_radius ?? 0) || 0;
				freeDeliveryRadius = fdRadius > 0 ? fdRadius : null;
				const fdMinOrderMinor = Number(data.free_delivery_min_order ?? 0) || 0;
				const fdMinOrderMajor = fdMinOrderMinor / 100;
				freeDeliveryMinOrderMajor = fdMinOrderMinor > 0 ? fdMinOrderMajor : null;
				const epmMinor = Number(data.extra_per_mile_charge ?? 0) || 0;
				const epmMajor = epmMinor / 100;
				extraPerMileChargeMajor = epmMinor > 0 ? epmMajor : null;
				const maxRadius = data.max_delivery_radius ?? null;
				maxDeliveryRadius = maxRadius !== null && maxRadius > 0 ? maxRadius : null;

				// Task 2 — store VAT%: null = inherit country default, 0 = exempt, else custom (Guardrail 2).
				const vatOverride = data.vat_rate_override;
				if (vatOverride === null || vatOverride === undefined) {
					vatMode = 'inherit';
					vatCustomValue = null;
				} else if (Number(vatOverride) === 0) {
					vatMode = 'exempt';
					vatCustomValue = null;
				} else {
					vatMode = 'custom';
					vatCustomValue = Number(vatOverride);
				}

				const rawAny = data as Record<string, any>;
				const cfgObj = (rawAny.config && typeof rawAny.config === 'object' ? rawAny.config : {}) as Record<string, any>;
				drugLicenseNumber = String(rawAny.drug_license_number ?? '').trim();
				isInstantPharmacy = Boolean(rawAny.is_instant_pharmacy);
				const rw = Number(cfgObj.return_window_days ?? 0) || 0;
				returnWindowDays = rw > 0 ? rw : null;
				warrantyPolicy = String(cfgObj.warranty_policy ?? '').trim();
				dineInEnabled = Boolean(rawAny.dine_in_enabled ?? cfgObj.dine_in_enabled ?? false);
				deliveryEnabled = rawAny.delivery_enabled !== undefined ? Boolean(rawAny.delivery_enabled) : (cfgObj.delivery_enabled !== undefined ? Boolean(cfgObj.delivery_enabled) : true);
				pickupEnabled = rawAny.pickup_enabled !== undefined ? Boolean(rawAny.pickup_enabled) : (cfgObj.pickup_enabled !== undefined ? Boolean(cfgObj.pickup_enabled) : true);
				storeSlug = String(rawAny.slug ?? '').trim();
				brandId = rawAny.brand_id ? String(rawAny.brand_id) : null;
				brandName = String(rawAny.brand_name ?? '').trim();
				metaTitle = String(rawAny.meta_title ?? '').trim();
				metaDescription = String(rawAny.meta_description ?? '').trim();
				metaKeywords = Array.isArray(rawAny.meta_keywords)
					? rawAny.meta_keywords.map((k: unknown) => String(k).trim()).filter(Boolean)
					: [];

				saved = {
					businessName: businessName.trim(),
					brandId: brandId ?? '',
					storePhone: storePhone.trim(),
					storeEmail: storeEmail.trim(),
					ownerName: ownerName.trim(),
					taxId: taxId.trim(),
					postcode: postcode.trim().toUpperCase(),
					cityName: cityName.trim(),
					prepTime: prep,
					minOrder: min,
					manualDeliveryTimeMin: mdtMin,
					manualDeliveryTimeMax: mdtMax,
					description,
					autoAccept: data.auto_accept_orders ?? false,
					autoPrint: data.auto_print_orders ?? false,
					autoPrintFormat: (data.auto_print_format as 'kot' | 'receipt' | 'both') || 'kot',
					autoPrintCopies: Number(data.auto_print_copies ?? 1) || 1,
					fullAddress: fullAddress.trim(),
					landmark: landmark.trim(),
					businessModelsKey: [...businessModels].sort().join(','),
					latitude: latitude.trim(),
					longitude: longitude.trim(),
					avgPrepTimeMins: avgPrepTimeMins ?? 0,
					customerDeliveryTimeMins: customerDeliveryTimeMins ?? 0,
					freeDeliveryRadius: freeDeliveryRadius ?? 0,
					freeDeliveryMinOrderMajor: freeDeliveryMinOrderMajor ?? 0,
					extraPerMileChargeMajor: extraPerMileChargeMajor ?? 0,
					maxDeliveryRadius: maxDeliveryRadius ?? 0,
					vatMode,
					vatCustomValue: vatCustomValue ?? 0,
					drugLicenseNumber,
					isInstantPharmacy,
					returnWindowDays: returnWindowDays ?? 0,
					warrantyPolicy,
					dineInEnabled,
					deliveryEnabled,
					pickupEnabled,
					storeSlug,
					metaTitle,
					metaDescription,
					metaKeywordsKey: metaKeywords.map((k) => k.trim()).filter(Boolean).join('|')
				};
				hydrateOperatingHours(data.operating_hours);
			} else if (resResult.status === 'rejected') {
				toast.error(errorText(resResult.reason, t('could_not_load_settings')));
			}

			if (
				payoutResult.status === 'fulfilled' &&
				payoutResult.value.success &&
				payoutResult.value.data
			) {
				const p = payoutResult.value.data;
				defaultMethod = toValidPayoutMethod(p.default_method);
				bkashNumber = p.bkash_number || '';
				nagadNumber = p.nagad_number || '';
				rocketNumber = p.rocket_number || '';
				bankName = p.bank_name || '';
				bankBranch = p.bank_branch || '';
				bankAccountNumber = p.bank_account_number || '';
				bankAccountName = p.bank_account_name || '';
				routingNumber = p.routing_number || '';
			}
		} catch {
			toast.error(t('could_not_load_settings'));
		} finally {
			loading = false;
		}
	}

	function validateOps(): boolean {
		const e: { prep?: string; min?: string; desc?: string } = {};
		const prep = prepTime ?? 0;
		if (!Number.isFinite(prep) || prep < 0 || prep > 600 || !Number.isInteger(prep))
			e.prep = t('enter_whole_minutes_between_1_and_600_or_leave_emp');
		const min = minOrder ?? 0;
		if (!Number.isFinite(min) || min < 0 || min > 10_000_000)
			e.min = t('enter_a_valid_amount_or_leave_empty_for_no_minimum');
		if (description.length > DESC_MAX) e.desc = `Maximum ${DESC_MAX} characters`;
		formErrors = e;
		return !e.prep && !e.min && !e.desc;
	}

	async function geocodeStoreAddress(showToast = true) {
		const q = fullAddress.trim();
		if (q.length < 2) {
			if (showToast) toast.error(t('md_enter_address_first'));
			return false;
		}
		geocodingAddress = true;
		try {
			const res = await searchPlaces(q, i18n.isBangla);
			if (res.length > 0 && isValidCoordinate(res[0].lat, res[0].lng)) {
				latitude = res[0].lat.toFixed(6);
				longitude = res[0].lng.toFixed(6);
				if (showToast) {
					toast.success(`Coordinates found (${latitude}, ${longitude})`);
				}
				return true;
			}
			if (showToast) toast.error(t('md_coords_not_found'));
		} catch {
			if (showToast) toast.error(t('md_location_lookup_failed'));
		} finally {
			geocodingAddress = false;
		}
		return false;
	}

	function detectStoreGps() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(t('geolocation_is_not_supported'));
			return;
		}
		geocodingAddress = true;
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				latitude = pos.coords.latitude.toFixed(6);
				longitude = pos.coords.longitude.toFixed(6);
				geocodingAddress = false;
				toast.success(`GPS coordinates captured (${latitude}, ${longitude})`);
			},
			() => {
				geocodingAddress = false;
				toast.error(t('please_allow_location_permission'));
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	async function saveSettings() {
		if (!merchantId || saving || !dirty) return;
		if (!validateOps()) return;
		// Only changed fields are sent. 0 / "" are deliberate "clear" values (the backend uses pointer fields).
		const body: Record<string, unknown> = {};
		if (businessName.trim() !== saved.businessName) body.name = businessName.trim();
		if ((brandId ?? '') !== saved.brandId) body.brand_id = brandId ?? '';
		if (storePhone.trim() !== saved.storePhone) body.phone = storePhone.trim();
		if (storeEmail.trim() !== saved.storeEmail) body.email = storeEmail.trim();
		if (ownerName.trim() !== saved.ownerName) body.owner_name = ownerName.trim();
		if (taxId.trim() !== saved.taxId) body.tax_id = taxId.trim();
		if (postcode.trim().toUpperCase() !== saved.postcode) body.postcode = postcode.trim().toUpperCase();
		if (cityName.trim() !== saved.cityName) body.city_name = cityName.trim();
		if ((prepTime ?? 0) !== saved.prepTime) body.avg_prep_time = prepTime ?? 0;
		if ((manualDeliveryTimeMin ?? 0) !== saved.manualDeliveryTimeMin) body.manual_delivery_time_min = manualDeliveryTimeMin ?? 0;
		if ((manualDeliveryTimeMax ?? 0) !== saved.manualDeliveryTimeMax) body.manual_delivery_time_max = manualDeliveryTimeMax ?? 0;
		if ((minOrder ?? 0) !== saved.minOrder) body.min_order_amount = minOrder ?? 0;
		if (description.trim() !== saved.description) body.description = description.trim();
		if (autoAccept !== saved.autoAccept) body.auto_accept_orders = autoAccept;
		if (autoPrint !== saved.autoPrint) body.auto_print_orders = autoPrint;
		if (autoPrintFormat !== saved.autoPrintFormat) body.auto_print_format = autoPrintFormat;
		if (autoPrintCopies !== saved.autoPrintCopies) body.auto_print_copies = autoPrintCopies;
		if (fullAddress.trim() !== saved.fullAddress) {
			body.full_address = fullAddress.trim();
			// Auto-resolve coordinates when merchant changes address without manually editing lat/lng
			if (latitude.trim() === saved.latitude && longitude.trim() === saved.longitude) {
				await geocodeStoreAddress(false);
			}
		}
		if (landmark.trim() !== saved.landmark) body.landmark = landmark.trim();
		if ([...businessModels].sort().join(',') !== saved.businessModelsKey) {
			body.business_models = businessModels;
		}
		if (latitude.trim() !== saved.latitude || longitude.trim() !== saved.longitude) {
			const latNum = Number(latitude);
			const lngNum = Number(longitude);
			if (!isValidCoordinate(latNum, lngNum)) {
				toast.error(t('md_enter_valid_coords'));
				return;
			}
			body.latitude = latNum;
			body.longitude = lngNum;
		}

		// Task 1 — internal prep/ETA + free-delivery radius & per-mile/km pricing.
		if ((avgPrepTimeMins ?? 0) !== saved.avgPrepTimeMins) body.avg_prep_time_mins = avgPrepTimeMins ?? 0;
		if ((customerDeliveryTimeMins ?? 0) !== saved.customerDeliveryTimeMins)
			body.customer_delivery_time_mins = customerDeliveryTimeMins ?? 0;
		if ((freeDeliveryRadius ?? 0) !== saved.freeDeliveryRadius) body.free_delivery_radius = freeDeliveryRadius ?? 0;
		if ((freeDeliveryMinOrderMajor ?? 0) !== saved.freeDeliveryMinOrderMajor) {
			// Major -> minor units (e.g. 15.00 -> 1500 paisa/pence/cents) so the backend's BIGINT
			// column never receives a fractional major-unit value (Guardrail 1).
			body.free_delivery_min_order = Math.round((freeDeliveryMinOrderMajor ?? 0) * 100);
		}
		if ((extraPerMileChargeMajor ?? 0) !== saved.extraPerMileChargeMajor) {
			body.extra_per_mile_charge = Math.round((extraPerMileChargeMajor ?? 0) * 100);
		}
		if ((maxDeliveryRadius ?? 0) !== saved.maxDeliveryRadius) body.max_delivery_radius = maxDeliveryRadius ?? 0;

		// Task 2 — store VAT%: null = inherit, 0 = exempt, else the custom % (Guardrail 2).
		if (vatMode !== saved.vatMode || (vatCustomValue ?? 0) !== saved.vatCustomValue) {
			body.vat_rate_override = vatMode === 'inherit' ? null : vatMode === 'exempt' ? 0 : vatCustomValue ?? 0;
		}

		// Service-driven dynamic module fields (sent only when enabled for this store)
		if (merchantStore.hasSettingModule('pharmacy_compliance')) {
			if (drugLicenseNumber.trim() !== saved.drugLicenseNumber) {
				body.drug_license_number = drugLicenseNumber.trim();
			}
			if (isInstantPharmacy !== saved.isInstantPharmacy) {
				body.is_instant_pharmacy = isInstantPharmacy;
			}
		}
		if (merchantStore.hasSettingModule('retail_policies')) {
			if ((returnWindowDays ?? 0) !== saved.returnWindowDays) {
				body.return_window_days = returnWindowDays ?? 0;
			}
			if (warrantyPolicy.trim() !== saved.warrantyPolicy) {
				body.warranty_policy = warrantyPolicy.trim();
			}
		}
		if (deliveryEnabled !== saved.deliveryEnabled) {
			body.delivery_enabled = deliveryEnabled;
		}
		if (pickupEnabled !== saved.pickupEnabled) {
			body.pickup_enabled = pickupEnabled;
		}
		if ((merchantStore.hasSettingModule('dine_in') || saved.dineInEnabled) && dineInEnabled !== saved.dineInEnabled) {
			body.dine_in_enabled = dineInEnabled;
		}
		if (storeSlug.trim() !== saved.storeSlug) {
			body.slug = storeSlug.trim();
		}
		if (metaTitle.trim() !== saved.metaTitle) {
			body.meta_title = metaTitle.trim();
		}
		if (metaDescription.trim() !== saved.metaDescription) {
			body.meta_description = metaDescription.trim();
		}
		const currentKwKey = metaKeywords.map((k) => k.trim()).filter(Boolean).join('|');
		if (currentKwKey !== saved.metaKeywordsKey) {
			body.meta_keywords = metaKeywords.map((k) => k.trim()).filter(Boolean);
		}
		// NOTE: `is_featured` is never sent: only an admin may change it (403 admin_only_field).
		try {
			saving = true;
			const updateRes = await api.put<RestaurantDetails>(`/restaurants/${merchantId}`, body);
			if (updateRes.success && updateRes.data?.slug) {
				storeSlug = updateRes.data.slug;
			}
			saved = {
				businessName: businessName.trim(),
				brandId: brandId ?? '',
				storePhone: storePhone.trim(),
				storeEmail: storeEmail.trim(),
				ownerName: ownerName.trim(),
				taxId: taxId.trim(),
				postcode: postcode.trim().toUpperCase(),
				cityName: cityName.trim(),
				prepTime: prepTime ?? 0,
				minOrder: minOrder ?? 0,
				manualDeliveryTimeMin: manualDeliveryTimeMin ?? 0,
				manualDeliveryTimeMax: manualDeliveryTimeMax ?? 0,
				description: description.trim(),
				autoAccept,
				autoPrint,
				autoPrintFormat,
				autoPrintCopies,
				fullAddress: fullAddress.trim(),
				landmark: landmark.trim(),
				businessModelsKey: [...businessModels].sort().join(','),
				latitude: latitude.trim(),
				longitude: longitude.trim(),
				avgPrepTimeMins: avgPrepTimeMins ?? 0,
				customerDeliveryTimeMins: customerDeliveryTimeMins ?? 0,
				freeDeliveryRadius: freeDeliveryRadius ?? 0,
				freeDeliveryMinOrderMajor: freeDeliveryMinOrderMajor ?? 0,
				extraPerMileChargeMajor: extraPerMileChargeMajor ?? 0,
				maxDeliveryRadius: maxDeliveryRadius ?? 0,
				vatMode,
				vatCustomValue: vatCustomValue ?? 0,
				drugLicenseNumber: drugLicenseNumber.trim(),
				isInstantPharmacy,
				returnWindowDays: returnWindowDays ?? 0,
				warrantyPolicy: warrantyPolicy.trim(),
				dineInEnabled,
				deliveryEnabled,
				pickupEnabled,
				storeSlug: storeSlug.trim(),
				metaTitle: metaTitle.trim(),
				metaDescription: metaDescription.trim(),
				metaKeywordsKey: metaKeywords.map((k) => k.trim()).filter(Boolean).join('|')
			};
			description = description.trim();
			if (restaurant) {
				restaurant = {
					...restaurant,
					full_address: fullAddress.trim(),
					location:
						body.latitude !== undefined && body.longitude !== undefined
							? { lat: Number(body.latitude), lng: Number(body.longitude) }
							: restaurant.location,
					config:
						body.latitude !== undefined
							? { ...(restaurant.config || {}), needs_location: false }
							: restaurant.config
				};
			}
			merchantStore.patch({
				auto_accept_orders: autoAccept,
				auto_print_orders: autoPrint,
				auto_print_format: autoPrintFormat,
				auto_print_copies: autoPrintCopies,
				dine_in_enabled: dineInEnabled,
				delivery_enabled: deliveryEnabled,
				pickup_enabled: pickupEnabled
			});
			toast.success(
				body.auto_print_orders === true
					? t('saved_autoprint_is_now_active_for_new_orders')
					: body.auto_accept_orders === true
					? t('saved_new_orders_are_now_accepted_automatically')
					: t('settings_saved')
			);
		} catch (e) {
			const code = errorCode(e);
			if (code === 'admin_only_field') {
				toast.error(t('only_the_platform_admin_can_feature_a_store_contac'));
			} else if (code === 'status_locked') {
				toast.error(errorText(e, t('the_store_status_cannot_be_changed_right_now')));
			} else {
				toast.error(errorText(e, t('could_not_save_settings')));
			}
		} finally {
			saving = false;
		}
	}

	async function runTestPrint() {
		try {
			testPrinting = true;
			const sampleHtml = generateTestKOT(restaurant?.business_name || merchantStore.profile?.name || 'KAZI POS');
			await silentAutoPrint(sampleHtml, { title: 'KAZI Test Print', copies: autoPrintCopies });
			toast.success(t('test_print_command_sent_to_thermal_printer'));
		} catch (e) {
			toast.error(t('could_not_trigger_test_print'));
		} finally {
			testPrinting = false;
		}
	}

	async function savePayoutAccounts() {
		const bkash = normalizeDigits(bkashNumber);
		const nagad = normalizeDigits(nagadNumber);
		const rocket = normalizeDigits(rocketNumber);
		const bName = bankName.trim();
		const bBranch = bankBranch.trim();
		const bAccNum = bankAccountNumber.trim();
		const bAccName = bankAccountName.trim();
		const bRouting = routingNumber.trim();

		if (bkash && !isValidBd11(bkash)) {
			toast.error(
				t('please_enter_a_valid_11digit_bkash_number_eg_017xx')
			);
			return;
		}
		if (nagad && !isValidBd11(nagad)) {
			toast.error(
				t('please_enter_a_valid_11digit_nagad_number_eg_018xx')
			);
			return;
		}
		if (rocket && !isValidRocket(rocket)) {
			toast.error(
				t('please_enter_a_valid_1112_digit_rocket_number')
			);
			return;
		}

		const hasAnyPayoutData = !!(bkash || nagad || rocket || bName || bBranch || bAccNum || bAccName || bRouting);
		if (hasAnyPayoutData) {
			if (defaultMethod === 'bkash' && !bkash) {
				toast.error(
					t('bkash_is_selected_as_default_please_enter_your_bka')
				);
				return;
			}
			if (defaultMethod === 'nagad' && !nagad) {
				toast.error(
					t('nagad_is_selected_as_default_please_enter_your_nag')
				);
				return;
			}
			if (defaultMethod === 'rocket' && !rocket) {
				toast.error(
					t('rocket_is_selected_as_default_please_enter_your_ro')
				);
				return;
			}
			if (defaultMethod === 'bank' && (!bName || !bAccNum)) {
				toast.error(
					t('bank_name_and_account_number_are_required_for_bank')
				);
				return;
			}
		}

		try {
			savingPayout = true;
			const payload: MerchantPayoutAccount = {
				default_method: defaultMethod,
				bkash_number: bkash,
				nagad_number: nagad,
				rocket_number: rocket,
				bank_name: bName,
				bank_branch: bBranch,
				bank_account_number: bAccNum,
				bank_account_name: bAccName,
				routing_number: bRouting
			};

			const res = await api.put<MerchantPayoutAccount>('/restaurants/my/payout-accounts', payload);
			if (res.success) {
				bkashNumber = bkash;
				nagadNumber = nagad;
				rocketNumber = rocket;
				bankName = bName;
				bankBranch = bBranch;
				bankAccountNumber = bAccNum;
				bankAccountName = bAccName;
				routingNumber = bRouting;
				const hasBank = Boolean(bName || bAccNum || bAccName || bBranch || bRouting);
				const hasMfs = Boolean(bkash || nagad || rocket);
				if (hasBank && hasMfs) {
					toast.success(t('payout_bank_accounts_saved_successfully'));
				} else if (hasBank) {
					toast.success('Bank account details saved successfully');
				} else if (hasMfs) {
					toast.success('Mobile banking (MFS) payout saved successfully');
				} else {
					toast.success('Default payout method saved (no bank or MFS details entered)');
				}
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_save_payout_accounts'))
				);
			}
		} catch {
			toast.error(
				t('unable_to_connect_to_the_server')
			);
		} finally {
			savingPayout = false;
		}
	}

	async function handleImageUpload(event: Event, type: 'logo' | 'banner') {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !merchantId) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(t('image_must_be_5_mb_or_smaller'));
			input.value = '';
			return;
		}

		const allowed = ['image/jpeg', 'image/png', 'image/webp', 'image/gif'];
		if (!allowed.includes(file.type)) {
			toast.error(t('only_jpg_png_webp_or_gif_images_are_accepted'));
			input.value = '';
			return;
		}

		const isLogo = type === 'logo';
		if (isLogo) uploadingLogo = true;
		else uploadingBanner = true;

		try {
			const folder = isLogo ? 'restaurants' : 'banners';
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>(`/upload?folder=${folder}`, formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error(t('image_upload_failed'));
				return;
			}
			await setImage(isLogo ? 'logo_url' : 'cover_image_url', uploadRes.data.url);
			toast.success(isLogo ? t('store_logo_updated') : t('cover_banner_updated'));
		} catch (e) {
			toast.error(errorText(e, t('could_not_update_the_image')));
		} finally {
			if (isLogo) uploadingLogo = false;
			else uploadingBanner = false;
			input.value = '';
		}
	}

	/** Persist a logo / cover URL ("" clears it) and mirror it to the page and the shared merchant store. */
	async function setImage(field: 'logo_url' | 'cover_image_url', url: string) {
		if (!merchantId) return;
		await api.put(`/restaurants/${merchantId}`, { [field]: url });
		if (restaurant) {
			if (field === 'logo_url') restaurant.logo_url = url;
			else {
				restaurant.cover_image_url = url;
				restaurant.banner_url = url;
			}
		}
		merchantStore.patch(field === 'logo_url' ? { logo_url: url } : { cover_image_url: url });
	}

	let removing = $state<'logo' | 'banner' | null>(null);
	async function removeImage(type: 'logo' | 'banner') {
		if (removing) return;
		removing = type;
		try {
			await setImage(type === 'logo' ? 'logo_url' : 'cover_image_url', '');
			toast.success(type === 'logo' ? t('logo_removed') : t('banner_removed'));
		} catch (e) {
			toast.error(errorText(e, t('could_not_remove_the_image')));
		} finally {
			removing = null;
		}
	}

	onMount(() => {
		loadSettings();
		void loadMyChangeRequests();
	});
</script>

<svelte:head>
	<title>
		{t('store_settings_payout_accounts_kazi_merchant')}
	</title>
</svelte:head>

<div class="space-y-6 max-w-5xl pb-10">
	<!-- Page Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border/80"
	>
		<div>
			<h1
				class="text-2xl font-black text-foreground dark:text-white tracking-tight flex items-center gap-2.5"
			>
				<div
					class="w-10 h-10 rounded-xl bg-primary/10 dark:bg-primary/20 text-primary dark:text-violet-400 flex items-center justify-center shrink-0"
				>
					<Settings class="w-5 h-5" />
				</div>
				<span>{t('store_operations_settings')}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-1">
				{t('prep_time_minimum_order_autoaccept_and_payout_acco')}
			</p>
		</div>

		<Button
			class="bg-primary hover:bg-primary/90 text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-primary/25 cursor-pointer"
			onclick={saveSettings}
			disabled={saving || loading || !dirty}
		>
			{#if saving}
				<Loader2 class="w-4 h-4 animate-spin" />
			{:else}
				<Save class="w-4 h-4" />
			{/if}
			<span>{saving ? t('pm_saving') : dirty ? t('save_settings_24') : t('no_changes')}</span>
		</Button>
	</div>

	<InviteWidget role="merchant" compact />

	{#if storeStatus === 'pending'}
		<div class="p-4 rounded-2xl bg-amber-50 border border-amber-200 text-xs text-amber-900 flex items-start gap-2" role="status">
			<Info class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
			{t('your_store_is_awaiting_admin_approval_you_can_open')}
		</div>
	{:else if storeStatus === 'suspended'}
		<div class="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-xs text-rose-800 flex items-start gap-2" role="alert">
			<Lock class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
			{t('your_store_is_suspended_contact_support_to_reactiv')}
		</div>
	{/if}

	{#if latestScopeChangeRequest && (latestScopeChangeRequest.status === 'pending' || latestScopeChangeRequest.status === 'rejected' || latestScopeChangeRequest.status === 'suspended')}
		<div
			class="p-4 rounded-2xl text-xs flex items-start gap-2 justify-between flex-wrap {latestScopeChangeRequest.status === 'pending'
				? 'bg-indigo-50 border border-indigo-200 text-indigo-900'
				: latestScopeChangeRequest.status === 'suspended'
					? 'bg-amber-50 border border-amber-200 text-amber-900'
					: 'bg-rose-50 border border-rose-200 text-rose-800'}"
			role="status"
		>
			<div class="flex items-start gap-2">
				<Globe2 class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
				<div>
					{#if latestScopeChangeRequest.status === 'pending'}
						<span>Your service / scope change request is pending Super Admin approval.</span>
					{:else if latestScopeChangeRequest.status === 'suspended'}
						<span>Your service / scope change request has been suspended by the admin.</span>
					{:else}
						<span>Your service / scope change request was not approved.</span>
					{/if}
					{#if latestScopeChangeRequest.rejection_reason}
						<p class="font-semibold mt-0.5">{latestScopeChangeRequest.rejection_reason}</p>
					{/if}
				</div>
			</div>
			{#if latestScopeChangeRequest.status === 'pending'}
				<button
					type="button"
					onclick={withdrawChangeRequest}
					disabled={crWithdrawing}
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-bold border border-indigo-200 text-indigo-700 hover:bg-indigo-100 cursor-pointer disabled:opacity-50"
				>
					{#if crWithdrawing}<Loader2 class="w-3 h-3 animate-spin" />{/if}
					Withdraw
				</button>
			{/if}
		</div>
	{/if}

	{#if restaurant?.config?.needs_location || (!restaurant?.location?.lat && !restaurant?.location?.lng)}
		<div class="p-4 rounded-2xl bg-amber-50 dark:bg-amber-950/40 border border-amber-300 dark:border-amber-700 text-xs text-amber-900 dark:text-amber-200 flex items-start gap-3 shadow-sm" role="alert">
			<AlertCircle class="w-5 h-5 shrink-0 text-amber-600 dark:text-amber-400 mt-0.5" aria-hidden="true" />
			<div class="space-y-1">
				<p class="font-bold text-sm text-amber-950 dark:text-amber-100">
					{t('add_your_store_location_so_customers_and_riders_ca')}
				</p>
				<p class="text-amber-800 dark:text-amber-300">
					{t('your_store_needs_an_accurate_map_location_to_appea')}
				</p>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-muted-foreground" role="status">{t('loading_settings')}</p>
		</div>
	{:else if restaurant}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Store Info Card -->
			<div
				class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-5"
			>
				<div
					class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white border-b border-border pb-3"
				>
					<Store class="w-4 h-4 text-primary dark:text-violet-400" />
					<span>{merchantStore.terminology.storeLabel} Profile & Info</span>
				</div>

				<!-- Logo & Banner Upload -->
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					class="hidden"
					bind:this={logoInputEl}
					onchange={(e) => handleImageUpload(e, 'logo')}
				/>
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					class="hidden"
					bind:this={bannerInputEl}
					onchange={(e) => handleImageUpload(e, 'banner')}
				/>

				<div class="flex items-start gap-4">
					<button
						type="button"
						onclick={() => logoInputEl?.click()}
						disabled={uploadingLogo}
						aria-label={t('upload_store_logo')}
						class="relative w-20 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-border hover:border-primary dark:hover:border-violet-400 transition-colors group cursor-pointer shrink-0"
					>
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt={t('store_logo')} class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-muted flex items-center justify-center"
							>
								<Store class="w-6 h-6 text-muted-foreground" />
							</div>
						{/if}
						<div
							class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
						>
							{#if uploadingLogo}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<Camera class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>

					<button
						type="button"
						onclick={() => bannerInputEl?.click()}
						disabled={uploadingBanner}
						aria-label={t('upload_cover_banner')}
						class="relative flex-1 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-border hover:border-primary dark:hover:border-violet-400 transition-colors group cursor-pointer"
					>
						{#if restaurant.banner_url}
							<img src={restaurant.banner_url} alt={t('cover_banner')} class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-muted flex flex-col items-center justify-center gap-1"
							>
								<ImagePlus class="w-5 h-5 text-muted-foreground" />
								<span class="text-[10px] text-muted-foreground font-medium"
									>{t('upload_cover_banner')}</span
								>
							</div>
						{/if}
						<div
							class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
						>
							{#if uploadingBanner}
								<RefreshCw class="w-4 h-4 text-white animate-spin" />
							{:else}
								<ImagePlus class="w-4 h-4 text-white" />
							{/if}
						</div>
					</button>
				</div>
				<div class="text-[11px] text-muted-foreground space-y-0.5">
					<p>{t('logo_on_the_left_11_ratio_cover_banner_on_the_righ')}</p>
					<p class="font-medium">Recommended: 512×512px square (PNG/JPG/WebP, max 2MB)</p>
				</div>
				{#if restaurant.logo_url || restaurant.banner_url}
					<div class="flex flex-wrap gap-2">
						{#if restaurant.logo_url}
							<button
								type="button"
								onclick={() => removeImage('logo')}
								disabled={removing !== null}
								class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold cursor-pointer disabled:opacity-50"
								aria-label={t('remove_store_logo')}
							>
								<Trash2 class="w-3.5 h-3.5" aria-hidden="true" />{t('remove_logo')}
							</button>
						{/if}
						{#if restaurant.banner_url}
							<button
								type="button"
								onclick={() => removeImage('banner')}
								disabled={removing !== null}
								class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-xl border border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold cursor-pointer disabled:opacity-50"
								aria-label={t('remove_cover_banner')}
							>
								<Trash2 class="w-3.5 h-3.5" aria-hidden="true" />{t('remove_banner')}
							</button>
						{/if}
					</div>
				{/if}

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div class="space-y-1.5">
						<span class="text-xs font-medium text-muted-foreground block"
							>{t('business_store_name')}</span
						>
						<Input
							type="text"
							bind:value={businessName}
							placeholder="Store / Business Name"
							class="h-10 text-xs font-bold rounded-xl bg-muted border-border"
						/>
					</div>
					<div class="space-y-1.5">
						<span class="text-xs font-medium text-muted-foreground block">Owner / Contact Name</span>
						<Input
							type="text"
							bind:value={ownerName}
							placeholder="Owner or manager full name"
							class="h-10 text-xs rounded-xl bg-muted border-border"
						/>
					</div>
					<div class="space-y-1.5 sm:col-span-2">
						<span class="text-xs font-medium text-muted-foreground block">Store Brand (optional)</span>
						<BrandPicker
							endpoint="/restaurants/my/brands"
							bind:brandId
							bind:brandName
							placeholder="Link your store to a catalog brand (optional)..."
						/>
					</div>
					<div class="space-y-1.5">
						<span class="text-xs font-medium text-muted-foreground block">Store Phone</span>
						<Input
							type="tel"
							bind:value={storePhone}
							placeholder={getCountryPlaceholders(country.code, country.current).phone}
							class="h-10 text-xs font-mono rounded-xl bg-muted border-border"
						/>
					</div>
					<div class="space-y-1.5">
						<span class="text-xs font-medium text-muted-foreground block">Store Email</span>
						<Input
							type="email"
							bind:value={storeEmail}
							placeholder="store@example.com"
							class="h-10 text-xs rounded-xl bg-muted border-border"
						/>
					</div>
					<div class="space-y-1.5 sm:col-span-2">
						<span class="text-xs font-medium text-muted-foreground block">Tax / VAT Registration ID</span>
						<Input
							type="text"
							bind:value={taxId}
							placeholder="e.g. GB123456789 / BIN-123456789"
							class="h-10 text-xs font-mono rounded-xl bg-muted border-border"
						/>
					</div>
					<div class="space-y-2 sm:col-span-2">
						<div class="flex items-center justify-between gap-2">
							<span class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
								<Briefcase class="w-3.5 h-3.5 text-primary" />
								<span>Business Models</span>
							</span>
							<span class="text-[11px] text-muted-foreground">Multi-select</span>
						</div>
						<div class="flex flex-wrap gap-2">
							{#each BUSINESS_MODEL_OPTIONS as bm (bm.value)}
								{@const selected = businessModels.includes(bm.value)}
								<button
									type="button"
									onclick={() => toggleBusinessModel(bm.value)}
									aria-pressed={selected}
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
										? 'bg-primary text-white border-primary shadow-xs'
										: 'bg-muted text-foreground border-border hover:border-primary/50'}"
								>
									{#if selected}<Check class="w-3.5 h-3.5" />{/if}
									<span>{bm.label}</span>
									<span class="text-[10px] opacity-75">({bm.hint})</span>
								</button>
							{/each}
						</div>
					</div>
				</div>

				<!-- Country / zone / multi-service read-only summary — these are set at signup/by admin,
				     never editable here, so merchants always see which country, delivery zone and
				     service(s) their store is actually operating under. -->
				<div class="space-y-1.5">
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-medium text-muted-foreground block">Store Context</span>
						<button
							type="button"
							onclick={openChangeRequestModal}
							class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-primary/10 text-primary hover:bg-primary/20 dark:bg-violet-500/15 dark:text-violet-300 cursor-pointer"
						>
							<LayoutGrid class="w-3 h-3" />
							Request Service / Scope Change
						</button>
					</div>
					<div class="flex flex-wrap items-center gap-1.5 p-3 rounded-xl bg-muted border border-border/60">
						<span class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg text-[11px] font-bold bg-background border border-border text-foreground">
							<CountryFlag code={country.current?.code ?? merchantStore.profile?.country_code} size="xs" />
							{country.current?.name ?? merchantStore.profile?.country_code ?? '—'}
						</span>
						{#if merchantStore.profile?.zone_id}
							<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-background border border-border text-foreground">
								Zone assigned
							</span>
						{/if}
						{#if merchantStore.profile?.delivery_radius_km}
							<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-background border border-border text-foreground">
								{merchantStore.profile.delivery_radius_km} km radius
							</span>
						{/if}
						{#each merchantStore.serviceSlugs as slug (slug)}
							<span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-primary/10 text-primary dark:bg-violet-500/15 dark:text-violet-300">
								{slug}
							</span>
						{/each}
					</div>
				</div>

				{#if merchantStore.hasSettingModule('cuisines')}
					<MerchantCuisineSelector
						hasPendingCuisineRequest={latestScopeChangeRequest?.status === 'pending' &&
							Boolean(latestScopeChangeRequest?.changes?.cuisine_ids)}
						onChangeRequestSubmitted={() => void loadMyChangeRequests()}
					/>
				{/if}

				<div class="space-y-3">
					<AddressMapPicker
						bind:address={fullAddress}
						bind:postcode
						bind:city={cityName}
						bind:lat={mapLat}
						bind:lng={mapLng}
						countryCode={country.current?.code ?? merchantStore.profile?.country_code}
						addressPlaceholder="Full store address (e.g. street, road, building)"
					/>
					<div class="space-y-1.5">
						<label
							for="merchant-landmark-input"
							class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground"
						>
							<MapPin class="w-3.5 h-3.5 text-primary" />
							<span>Landmark</span>
						</label>
						<Input
							id="merchant-landmark-input"
							type="text"
							maxlength={255}
							bind:value={landmark}
							placeholder="e.g. Opposite City Bank / Next to Tube Station"
							class="h-10 text-xs rounded-xl bg-muted border-border"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-muted-foreground block"
						>{t('platform_commission_rate')}</span
					>
					<div
						class="text-xs font-mono font-bold text-emerald-700 dark:text-emerald-300 p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/30 flex items-center justify-between gap-2 flex-wrap"
					>
						<div class="flex items-center gap-2">
							<Percent class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
							<span>{restaurant.commission_rate}% ({t('standard_merchant_partner_tier')})</span>
						</div>
						<a
							href="/merchant/payouts?tab=rates"
							class="text-[11px] font-sans font-bold text-primary hover:underline"
						>
							View Rates & Negotiate →
						</a>
					</div>
				</div>
			</div>

			<!-- Operational Parameters -->
			<div class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-5">
				<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white border-b border-border pb-3">
					<Clock class="w-4 h-4 text-amber-500" />
					<span>{t('operations')}</span>
				</div>

				<div>
					<label for="prep-time-input" class="text-xs text-foreground font-bold block mb-1.5">
						{merchantStore.terminology.prepTimeLabel} (Internal — Rider Dispatch)
					</label>
					<input
						id="prep-time-input"
						type="number"
						min="0"
						max="600"
						step="1"
						inputmode="numeric"
						bind:value={prepTime}
						oninput={() => (formErrors = { ...formErrors, prep: undefined })}
						aria-invalid={formErrors.prep ? 'true' : undefined}
						aria-describedby="prep-time-help"
						placeholder={t('pm_secret_not_set')}
						class="w-full h-11 px-3 rounded-xl bg-muted border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30 {formErrors.prep ? 'border-rose-400' : 'border-border'}"
					/>
					<p id="prep-time-help" class="text-[11px] mt-1.5 {formErrors.prep ? 'text-rose-600 font-semibold' : 'text-muted-foreground'}">
						{formErrors.prep ??
							vc.key === 'food'
								? 'Internal kitchen time used to decide when to dispatch a delivery rider.'
								: 'Internal packing time used to decide when to dispatch a delivery rider.'}
					</p>
				</div>

				<!-- Manual Delivery Time Range -->
				<div class="sm:col-span-2">
					<label class="text-xs text-foreground font-bold block mb-1.5">
						{'Customer Delivery Time Range (Total Minutes Shown to Customer)'}
					</label>
					<div class="flex items-center gap-3">
						<div class="flex-1">
							<label for="manual-dt-min" class="text-[10px] text-muted-foreground font-semibold block mb-1">
								{t('min_26')}
							</label>
							<input
								id="manual-dt-min"
								type="number"
								min="5"
								max="180"
								step="5"
								inputmode="numeric"
								bind:value={manualDeliveryTimeMin}
								placeholder={t('eg_30')}
								class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
							/>
						</div>
						<span class="text-muted-foreground font-bold mt-5">—</span>
						<div class="flex-1">
							<label for="manual-dt-max" class="text-[10px] text-muted-foreground font-semibold block mb-1">
								{t('max')}
							</label>
							<input
								id="manual-dt-max"
								type="number"
								min="10"
								max="240"
								step="5"
								inputmode="numeric"
								bind:value={manualDeliveryTimeMax}
								placeholder={t('eg_45')}
								class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
							/>
						</div>
					</div>
					<p class="text-[11px] mt-1.5 text-muted-foreground">
						{t('override_the_autocalculated_delivery_time_customer')}
					</p>
				</div>

				<div>
					<label for="min-order-input" class="text-xs text-foreground font-bold block mb-1.5">
						{t('pm_min_amount')}
					</label>
					<input
						id="min-order-input"
						type="number"
						min="0"
						step="0.01"
						inputmode="decimal"
						bind:value={minOrder}
						oninput={() => (formErrors = { ...formErrors, min: undefined })}
						aria-invalid={formErrors.min ? 'true' : undefined}
						aria-describedby="min-order-help"
						placeholder={t('no_minimum')}
						class="w-full h-11 px-3 rounded-xl bg-muted border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30 {formErrors.min ? 'border-rose-400' : 'border-border'}"
					/>
					<p id="min-order-help" class="text-[11px] mt-1.5 {formErrors.min ? 'text-rose-600 font-semibold' : 'text-muted-foreground'}">
						{formErrors.min ??
							t('customers_cannot_check_out_below_this_amount_leave')}
					</p>
				</div>

				<div>
					<label for="desc-input" class="text-xs text-foreground font-bold flex items-center justify-between mb-1.5">
						<span>{t('store_description')}</span>
						<span class="font-mono text-[10px] font-semibold {description.length > DESC_MAX ? 'text-rose-600' : 'text-muted-foreground'}">{description.length}/{DESC_MAX}</span>
					</label>
					<textarea
						id="desc-input"
						rows="3"
						bind:value={description}
						oninput={() => (formErrors = { ...formErrors, desc: undefined })}
						aria-invalid={formErrors.desc ? 'true' : undefined}
						aria-describedby="desc-help"
						placeholder={t('tell_customers_about_your_store')}
						class="w-full px-3 py-2.5 rounded-xl bg-muted border text-sm text-foreground dark:text-white focus:outline-none focus:ring-2 focus:ring-primary/30 {formErrors.desc ? 'border-rose-400' : 'border-border'}"
					></textarea>
					<div class="flex items-center justify-between gap-2 mt-1.5">
						<p id="desc-help" class="text-[11px] {formErrors.desc ? 'text-rose-600 font-semibold' : 'text-muted-foreground'}">
							{formErrors.desc ?? t('empty_the_box_and_save_to_remove_the_description')}
						</p>
						{#if description}
							<button type="button" onclick={() => (description = '')} class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer min-h-8 shrink-0">
								{t('clear')}
							</button>
						{/if}
					</div>
				</div>

				<div class="pt-4 border-t border-border space-y-2">
					<div class="flex items-center justify-between gap-4">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Zap class="w-4 h-4 text-amber-500 dark:text-amber-400" aria-hidden="true" />
								<div id="auto-accept-label" class="text-xs font-bold text-foreground dark:text-white">
									{t('autoaccept_orders')}
								</div>
								{#if autoAccept}
									<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[10px] font-black bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300">
										<span class="w-1.5 h-1.5 rounded-full bg-amber-500 animate-pulse"></span>
										{t('pm_active')}
									</span>
								{/if}
							</div>
							<div id="auto-accept-help" class="text-[11px] text-muted-foreground mt-0.5">
								{t('new_orders_are_confirmed_instantly_onlinepayment_o')}
							</div>
						</div>
						<Switch checked={autoAccept} onCheckedChange={(v) => (autoAccept = v)} aria-labelledby="auto-accept-label" aria-describedby="auto-accept-help" />
					</div>
					{#if autoAccept}
						<p class="text-[11px] text-amber-800 bg-amber-50 border border-amber-200 rounded-xl px-3 py-2 flex items-start gap-1.5">
							<Info class="w-3.5 h-3.5 shrink-0 mt-0.5" aria-hidden="true" />
							{t('you_will_still_hear_the_neworder_sound_and_can_can')}
						</p>
					{/if}
				</div>

				<!-- Thermal Printer & Auto-Print Settings -->
				<div class="pt-4 border-t border-border space-y-3">
					<div class="flex items-center justify-between gap-4">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Printer class="w-4 h-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
								<div id="auto-print-label" class="text-xs font-bold text-foreground dark:text-white">
									{t('autoprint_orders_pos_kot')}
								</div>
								{#if autoPrint}
									<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[10px] font-black bg-emerald-100 text-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300">
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
										{t('pm_active')}
									</span>
								{/if}
							</div>
							<div id="auto-print-help" class="text-[11px] text-muted-foreground">
								{t('automatically_prints_kitchen_ticket_kot_or_custome')}
							</div>
						</div>
						<Switch checked={autoPrint} onCheckedChange={(v) => (autoPrint = v)} aria-labelledby="auto-print-label" aria-describedby="auto-print-help" />
					</div>

					{#if autoPrint}
						<div class="p-3.5 rounded-2xl bg-muted/80/60 border border-border/80 space-y-3.5 transition-all">
							<!-- Format Selector -->
							<div>
								<div class="text-[11px] font-semibold text-foreground mb-1.5">
									{t('print_format')}
								</div>
								<div class="grid grid-cols-3 gap-2">
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'kot')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'kot'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-background text-foreground border-border hover:border-border'}"
									>
										<div class="font-bold">{pickVerticalText(vc.orderLabels.printTicketShort, isBn)}</div>
										<div class="text-[10px] opacity-80">{pickVerticalText(vc.orderLabels.printTicketShortDesc, isBn)}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'receipt')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'receipt'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-background text-foreground border-border hover:border-border'}"
									>
										<div class="font-bold">{t('receipt')}</div>
										<div class="text-[10px] opacity-80">{t('customer_bill')}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'both')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'both'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-background text-foreground border-border hover:border-border'}"
									>
										<div class="font-bold">{t('both')}</div>
										<div class="text-[10px] opacity-80">{t('kot_receipt')}</div>
									</button>
								</div>
							</div>

							<!-- Copies & Test Print Row -->
							<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-border/60/80">
								<div class="flex items-center gap-2">
									<span class="text-[11px] font-semibold text-foreground">
										{t('copies_per_order')}
									</span>
									<div class="inline-flex rounded-lg border border-border p-0.5 bg-background">
										<button
											type="button"
											onclick={() => (autoPrintCopies = 1)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 1
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-muted-foreground hover:text-foreground'}"
										>
											1
										</button>
										<button
											type="button"
											onclick={() => (autoPrintCopies = 2)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 2
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-muted-foreground hover:text-foreground'}"
										>
											2
										</button>
									</div>
								</div>

								<!-- Test Print Button -->
								<Button
									type="button"
									variant="outline"
									size="sm"
									onclick={runTestPrint}
									disabled={testPrinting}
									class="h-8 text-xs font-bold border-emerald-300 text-emerald-800 dark:text-emerald-300 dark:border-emerald-800 hover:bg-emerald-50 dark:hover:bg-emerald-950/40 rounded-xl"
								>
									{#if testPrinting}
										<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />
									{:else}
										<Printer class="w-3.5 h-3.5 mr-1.5" />
									{/if}
									{t('test_print')}
								</Button>
							</div>

							<!-- Kiosk Mode Help Box -->
							<div class="p-2.5 rounded-xl bg-blue-50/70 dark:bg-blue-950/30 border border-blue-200/80 dark:border-blue-900/60 text-[11px] text-blue-900 dark:text-blue-300 space-y-1">
								<div class="font-bold flex items-center gap-1.5">
									<Info class="w-3.5 h-3.5 text-blue-600 dark:text-blue-400 shrink-0" />
									<span>{t('silent_pos_printing_chrome_kiosk_mode')}</span>
								</div>
								<p class="text-[10.5px] text-blue-800/90 dark:text-blue-300/90 leading-relaxed">
									{t('to_print_tickets_directly_without_showing_print_di')}
								</p>
								<code class="block font-mono text-[10px] bg-background/80 px-2 py-1 rounded-md text-blue-950 dark:text-blue-200 border border-blue-200 dark:border-blue-800 select-all overflow-x-auto">
									chrome.exe --kiosk --kiosk-printing http://localhost:3000/merchant/orders
								</code>
							</div>
						</div>
					{/if}
				</div>

				<div class="pt-4 border-t border-border">
					<div class="flex items-center gap-2 text-xs font-bold text-foreground dark:text-white">
						<Star class="w-4 h-4 text-amber-500" aria-hidden="true" />
						<span>{t('featured_placement')}</span>
						<span class="ml-auto inline-flex items-center gap-1 text-[10px] font-black px-2 py-0.5 rounded-full {restaurant.is_featured ? 'bg-amber-100 text-amber-800' : 'bg-muted text-muted-foreground'}">
							<Lock class="w-3 h-3" aria-hidden="true" />
							{restaurant.is_featured ? t('featured') : t('not_featured')}
						</span>
					</div>
					<p class="text-[11px] text-muted-foreground mt-1">
						{t('contact_admin_to_feature_your_store_this_cannot_be')}
					</p>
				</div>
			</div>
		</div>

		<!-- Cash on Delivery (COD) Mutual Approval Card -->
		<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-3">
				<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white">
					<Banknote class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
					<span>Cash on Delivery (COD)</span>
				</div>
				{#if codStatus === 'approved'}
					<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800">
						<CheckCircle2 class="w-3.5 h-3.5" />
						<span>Active</span>
					</span>
				{:else if codStatus === 'pending_approval'}
					<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800">
						<Clock class="w-3.5 h-3.5" />
						<span>Pending Admin Approval</span>
					</span>
				{:else if codStatus === 'rejected'}
					<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 dark:border-rose-800">
						<AlertCircle class="w-3.5 h-3.5" />
						<span>Rejected</span>
					</span>
				{:else}
					<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-muted text-muted-foreground border border-border">
						<Lock class="w-3.5 h-3.5" />
						<span>Disabled</span>
					</span>
				{/if}
			</div>

			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
				<p class="text-xs text-muted-foreground leading-relaxed">
					{#if codStatus === 'approved'}
						Cash on Delivery is currently active for your store. Customers can choose to pay in cash upon delivery. You can disable it instantly at any time.
					{:else if codStatus === 'pending_approval'}
						Your request to enable Cash on Delivery has been submitted and is awaiting Super Admin review.
					{:else if codStatus === 'rejected'}
						Your previous Cash on Delivery request was not approved. You may submit a new request for admin review.
					{:else}
						Cash on Delivery requires Super Admin approval before customers can select cash payment at checkout.
					{/if}
				</p>

				<div class="shrink-0">
					{#if codStatus === 'approved'}
						<Button
							type="button"
							variant="outline"
							disabled={codSubmitting}
							onclick={() => handleCodAction(false)}
							class="h-10 px-4 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-800 dark:text-rose-400 dark:hover:bg-rose-950/40 text-xs font-bold gap-1.5 cursor-pointer"
						>
							{#if codSubmitting}
								<Loader2 class="w-3.5 h-3.5 animate-spin" />
							{:else}
								<X class="w-3.5 h-3.5" />
							{/if}
							<span>Disable COD</span>
						</Button>
					{:else if codStatus === 'pending_approval'}
						<Button
							type="button"
							variant="outline"
							disabled
							class="h-10 px-4 rounded-xl text-xs font-bold gap-1.5 opacity-60"
						>
							<Clock class="w-3.5 h-3.5" />
							<span>Awaiting Approval</span>
						</Button>
					{:else}
						<Button
							type="button"
							disabled={codSubmitting}
							onclick={() => handleCodAction(true)}
							class="h-10 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 shadow-sm shadow-emerald-600/20 cursor-pointer"
						>
							{#if codSubmitting}
								<Loader2 class="w-3.5 h-3.5 animate-spin" />
							{:else}
								<Send class="w-3.5 h-3.5" />
							{/if}
							<span>Request COD Enablement</span>
						</Button>
					{/if}
				</div>
			</div>
		</section>

		<!-- Delivery Pricing & Radius Card (Task 1) -->
		<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-5">
			<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white border-b border-border pb-3">
				<MapPin class="w-4 h-4 text-primary dark:text-violet-400" />
				<span>Delivery Pricing &amp; Radius</span>
			</div>
			<p class="text-[11px] text-muted-foreground">
				Feeds the live checkout pricing engine — distinct from the "Operations" prep/delivery-time fields above, which only drive dispatch timing.
			</p>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				{#if merchantStore.hasSettingModule('avg_prep_time')}
					<div>
						<label for="avg-prep-mins-input" class="text-xs text-foreground font-bold block mb-1.5">
							Internal {merchantStore.terminology.prepTimeLabel} (mins)
						</label>
						<input
							id="avg-prep-mins-input"
							type="number"
							min="0"
							max="600"
							step="1"
							inputmode="numeric"
							bind:value={avgPrepTimeMins}
							placeholder="Not set"
							class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
						/>
						<p class="text-[11px] mt-1.5 text-muted-foreground">Internal-only estimate for dispatch &amp; disputes — never shown to customers.</p>
					</div>
				{/if}
				<div>
					<label for="customer-eta-mins-input" class="text-xs text-foreground font-bold block mb-1.5">
						Customer Delivery ETA (mins)
					</label>
					<input
						id="customer-eta-mins-input"
						type="number"
						min="0"
						max="600"
						step="1"
						inputmode="numeric"
						bind:value={customerDeliveryTimeMins}
						placeholder="Not set"
						class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
					<p class="text-[11px] mt-1.5 text-muted-foreground">Shown to customers at checkout.</p>
				</div>
				<div>
					<label for="free-delivery-radius-input" class="text-xs text-foreground font-bold block mb-1.5">
						Free Delivery Radius ({country.distanceUnit === 'miles' ? 'mi' : 'km'})
					</label>
					<input
						id="free-delivery-radius-input"
						type="number"
						min="0"
						step="0.1"
						inputmode="decimal"
						bind:value={freeDeliveryRadius}
						placeholder="0"
						class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
					<p class="text-[11px] mt-1.5 text-muted-foreground">Delivery is free within this radius (subject to the minimum order below).</p>
				</div>
				<div>
					<label for="free-delivery-min-order-input" class="text-xs text-foreground font-bold block mb-1.5">
						Free Delivery Min Order ({country.currencySymbol})
					</label>
					<input
						id="free-delivery-min-order-input"
						type="number"
						min="0"
						step="0.01"
						inputmode="decimal"
						bind:value={freeDeliveryMinOrderMajor}
						placeholder="0.00"
						class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
					<p class="text-[11px] mt-1.5 text-muted-foreground">Orders at or above this amount get free delivery within the radius above.</p>
				</div>
				<div>
					<label for="extra-per-mile-input" class="text-xs text-foreground font-bold block mb-1.5">
						Extra Charge per {country.distanceUnit === 'miles' ? 'Mile' : 'Km'} ({country.currencySymbol})
					</label>
					<input
						id="extra-per-mile-input"
						type="number"
						min="0"
						step="0.01"
						inputmode="decimal"
						bind:value={extraPerMileChargeMajor}
						placeholder="0.00"
						class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
					<p class="text-[11px] mt-1.5 text-muted-foreground">Charged for every {country.distanceUnit === 'miles' ? 'mile' : 'km'} beyond the free-delivery radius.</p>
				</div>
				<div>
					<label for="max-delivery-radius-input" class="text-xs text-foreground font-bold block mb-1.5">
						Max Delivery Radius ({country.distanceUnit === 'miles' ? 'mi' : 'km'})
					</label>
					<input
						id="max-delivery-radius-input"
						type="number"
						min="0"
						step="0.1"
						inputmode="decimal"
						bind:value={maxDeliveryRadius}
						placeholder={t('pm_secret_not_set')}
						class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
					<p class="text-[11px] mt-1.5 text-muted-foreground">Hard cutoff — orders beyond this distance can't be placed. Leave empty to use the platform default.</p>
				</div>
			</div>

			<!-- Store VAT Rate (Task 2) -->
			<div class="pt-4 border-t border-border space-y-2">
				<span class="text-xs text-foreground font-bold block mb-1.5">Store VAT Rate</span>
				<div class="flex flex-wrap gap-2">
					<button
						type="button"
						onclick={() => (vatMode = 'inherit')}
						class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {vatMode === 'inherit'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-foreground border-border'}"
					>
						Inherit Country Default
					</button>
					<button
						type="button"
						onclick={() => (vatMode = 'exempt')}
						class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {vatMode === 'exempt'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-foreground border-border'}"
					>
						0% (Exempt)
					</button>
					<button
						type="button"
						onclick={() => (vatMode = 'custom')}
						class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {vatMode === 'custom'
							? 'bg-primary text-white border-primary'
							: 'bg-muted text-foreground border-border'}"
					>
						Custom %
					</button>
				</div>
				{#if vatMode === 'custom'}
					<input
						id="vat-custom-input"
						type="number"
						min="0"
						max="100"
						step="0.01"
						inputmode="decimal"
						bind:value={vatCustomValue}
						placeholder="e.g. 20"
						class="w-full sm:w-48 h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
					/>
				{/if}
				<p class="text-[11px] text-muted-foreground">
					Applies to every product unless it has its own VAT override. "Inherit" leaves it to the country default; "Exempt" is explicitly 0%.
				</p>
			</div>
		</section>

		<!-- Dynamic Service-Specific Module: Pharmacy Compliance -->
		{#if merchantStore.hasSettingModule('pharmacy_compliance')}
			<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-4">
				<div class="flex items-center justify-between gap-2 border-b border-border pb-3">
					<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white">
						<ShieldCheck class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
						<span>Pharmacy Compliance &amp; Prescription Settings</span>
					</div>
					{#if merchantStore.profile?.pharmacy_code}
						<span class="px-2.5 py-1 rounded-lg bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-[11px] font-mono font-bold">
							Rx Vault: {merchantStore.profile.pharmacy_code}
						</span>
					{/if}
				</div>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 items-center">
					<div>
						<label for="drug-license-input" class="text-xs text-foreground font-bold block mb-1.5">
							Drug License / Pharmacist Registration #
						</label>
						<input
							id="drug-license-input"
							type="text"
							maxlength="100"
							bind:value={drugLicenseNumber}
							placeholder="e.g. DGDA-123456"
							class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
						/>
					</div>
					<div class="flex items-center justify-between p-3.5 rounded-xl bg-muted border border-border/80">
						<div>
							<p class="text-xs font-bold text-foreground">24/7 Instant Pharmacy</p>
							<p class="text-[11px] text-muted-foreground">Priority emergency medicine dispatch</p>
						</div>
						<input
							type="checkbox"
							bind:checked={isInstantPharmacy}
							class="h-4 w-4 rounded border-border text-primary focus:ring-primary cursor-pointer"
						/>
					</div>
				</div>
			</section>
		{/if}

		<!-- Dynamic Service-Specific Module: Retail Policies -->
		{#if merchantStore.hasSettingModule('retail_policies')}
			<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-4">
				<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white border-b border-border pb-3">
					<ShieldCheck class="w-4 h-4 text-primary dark:text-violet-400" />
					<span>Retail Return &amp; Warranty Policies</span>
				</div>
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
					<div>
						<label for="return-window-input" class="text-xs text-foreground font-bold block mb-1.5">
							Return / Exchange Window (days)
						</label>
						<input
							id="return-window-input"
							type="number"
							min="0"
							max="365"
							step="1"
							inputmode="numeric"
							bind:value={returnWindowDays}
							placeholder="e.g. 7"
							class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
						/>
					</div>
					<div class="sm:col-span-2">
						<label for="warranty-policy-input" class="text-xs text-foreground font-bold block mb-1.5">
							Warranty &amp; Replacement Terms
						</label>
						<input
							id="warranty-policy-input"
							type="text"
							maxlength="500"
							bind:value={warrantyPolicy}
							placeholder="e.g. 7-day easy replacement for unopened or defective items"
							class="w-full h-11 px-3 rounded-xl bg-muted border border-border text-sm font-medium text-foreground dark:text-white focus:bg-background dark:focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/30"
						/>
					</div>
				</div>
			</section>
		{/if}

		<!-- Dynamic Service-Specific Module: Fulfillment & Dine-In Capabilities -->
		<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-4">
			<div class="flex items-center justify-between gap-2 text-sm font-bold text-foreground dark:text-white border-b border-border pb-3">
				<span class="flex items-center gap-2">
					<Store class="w-4 h-4 text-primary dark:text-violet-400" />
					<span>Fulfillment &amp; Dine-In Capabilities</span>
				</span>
				{#if dineInEnabled && (merchantStore.hasSettingModule('dine_in') || saved.dineInEnabled)}
					<a
						href="/merchant/floor-plan"
						class="text-xs font-bold text-[#5B4DFF] hover:underline"
					>
						Configure Floor Plan &amp; Booking Rules &rarr;
					</a>
				{/if}
			</div>
			<div class="grid grid-cols-1 md:grid-cols-3 gap-3">
				<div class="flex items-center justify-between gap-3 rounded-xl border border-border bg-muted/40 px-4 py-3">
					<div>
						<div class="text-xs font-bold text-foreground">Delivery</div>
						<div class="text-[11px] text-muted-foreground">Rider delivery to customers</div>
					</div>
					<Switch bind:checked={deliveryEnabled} aria-label="Toggle Delivery" />
				</div>
				<div class="flex items-center justify-between gap-3 rounded-xl border border-border bg-muted/40 px-4 py-3">
					<div>
						<div class="text-xs font-bold text-foreground">Takeaway / Pickup</div>
						<div class="text-[11px] text-muted-foreground">Self-pickup at your counter</div>
					</div>
					<Switch bind:checked={pickupEnabled} aria-label="Toggle Takeaway / Pickup" />
				</div>
				{#if merchantStore.hasSettingModule('dine_in') || saved.dineInEnabled}
					<div class="flex items-center justify-between gap-3 rounded-xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/40 dark:bg-indigo-950/25 px-4 py-3">
						<div>
							<div class="text-xs font-bold text-foreground">Dine-In &amp; Table Booking</div>
							<div class="text-[11px] text-muted-foreground">Show table booking &amp; dine-in menu</div>
						</div>
						<Switch bind:checked={dineInEnabled} aria-label="Toggle Dine-In & Table Booking" />
					</div>
				{/if}
			</div>
		</section>

		<!-- Store SEO & Search Metadata -->
		<SeoMetadataSection
			bind:slug={storeSlug}
			bind:metaTitle
			bind:metaDescription
			bind:metaKeywords
			sourceName={businessName}
			sourceDescription={description}
			urlPrefix="/restaurants/"
		/>

		<!-- Store Schedule & Time Slots Card -->
		<section class="p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-5">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-3">
				<div class="flex items-center gap-2 text-sm font-bold text-foreground dark:text-white">
					<Clock class="w-4 h-4 text-primary" />
					<span>{'Store Schedule & Time Slots'}</span>
				</div>
				<div class="flex flex-wrap items-center gap-2">
					<button
						type="button"
						onclick={() => (is247 = !is247)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {is247
							? 'bg-emerald-600 text-white border-emerald-600'
							: 'bg-muted text-foreground border-border'}"
					>
						{is247 ? '24/7 Active' : 'Enable 24/7'}
					</button>
					{#if merchantStore.hasSettingModule('meal_slots')}
						<button type="button" onclick={() => applySlotPreset(2)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'2 Slots'}
						</button>
						<button type="button" onclick={() => applySlotPreset(3)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'3 Slots'}
						</button>
						<button type="button" onclick={() => applySlotPreset(4)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'4 Slots'}
						</button>
					{:else}
						<button type="button" onclick={() => applyRetailPreset('standard')} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'Standard (9am–10pm)'}
						</button>
						<button type="button" onclick={() => applyRetailPreset('extended')} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'Extended (7am–11pm)'}
						</button>
						<button type="button" onclick={() => applyRetailPreset('split')} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-border hover:bg-muted cursor-pointer">
							{'Split Shift (Morning & Evening)'}
						</button>
					{/if}
					<button type="button" onclick={addCustomSlot} class="px-2.5 py-1.5 rounded-xl text-[11px] font-bold bg-indigo-50 text-indigo-700 border border-indigo-200 hover:bg-indigo-100 cursor-pointer">
						+ {'Custom Slot'}
					</button>
				</div>
			</div>

			<!-- Weekly Open Days -->
			<div class="space-y-2">
				<span class="text-xs font-bold text-foreground block">
					{'Weekly Open Days'}
				</span>
				<div class="flex flex-wrap gap-2">
					{#each WEEK_DAYS as d (d.key)}
						<button
							type="button"
							onclick={() => toggleOpenDay(d.key)}
							class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {openDays.includes(d.key)
								? 'bg-primary text-white border-primary'
								: 'bg-muted text-muted-foreground border-border'}"
						>
							{i18n.isBangla ? d.bn : d.en}
						</button>
					{/each}
				</div>
			</div>

			{#if !is247}
				<div class="space-y-2.5">
					{#each scheduleSlots as sl, idx (idx)}
						<div class="grid grid-cols-1 sm:grid-cols-4 gap-2 items-center p-3 rounded-xl bg-muted border border-border/80">
							<Input
								type="text"
								bind:value={sl.slot}
								placeholder={merchantStore.hasSettingModule('meal_slots') ? 'Slot name (e.g. Lunch)' : 'Shift label (e.g. Store Hours)'}
								class="h-9 text-xs bg-background"
							/>
							<Input type="time" bind:value={sl.open} class="h-9 text-xs bg-background font-mono" />
							<Input type="time" bind:value={sl.close} class="h-9 text-xs bg-background font-mono" />
							<div class="flex justify-end">
								{#if scheduleSlots.length > 1}
									<button
										type="button"
										onclick={() => (scheduleSlots = scheduleSlots.filter((_, i) => i !== idx))}
										class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold text-rose-600 hover:bg-rose-50 cursor-pointer"
									>
										{'Remove'}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{:else}
				<div class="p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 text-xs text-emerald-800 dark:text-emerald-300 font-semibold">
					{'Store is configured to stay open 24/7 on all selected days.'}
				</div>
			{/if}

			<div class="flex justify-end">
				<Button
					type="button"
					onclick={saveStoreSchedule}
					disabled={savingSchedule}
					class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold h-9 px-4 cursor-pointer"
				>
					{savingSchedule ? 'Saving...' : 'Save Schedule'}
				</Button>
			</div>
		</section>

		<!-- Payout & Bank Account Configuration Card -->
		<section
			id="payout-accounts"
			class="scroll-mt-24 p-6 rounded-2xl border border-border/80 bg-background shadow-xs space-y-6"
		>
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-4"
			>
				<div class="flex items-start gap-3">
					<div
						class="w-10 h-10 rounded-xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
					>
						<Wallet class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-foreground dark:text-white">
							{t('payout_bank_accounts')}
						</h2>
						<p class="text-xs text-muted-foreground mt-0.5">
							{t('save_your_preferred_payout_method_mfs_numbers_and')}
						</p>
					</div>
				</div>

				<a
					href="/merchant/payouts"
					class="inline-flex items-center justify-center gap-1.5 px-3.5 h-9 rounded-xl border border-border bg-muted/80 text-xs font-bold text-foreground hover:border-primary hover:text-primary dark:hover:text-violet-300 transition-colors shrink-0"
				>
					<span>{t('go_to_payouts')}</span>
					<ArrowUpRight class="w-3.5 h-3.5" />
				</a>
			</div>

			<!-- Default Payout Method Selector -->
			<div class="space-y-2.5">
				<span class="text-xs font-bold text-foreground block">
					{t('default_payout_method')}
				</span>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
					{#each visiblePayoutMethods as method (method.id)}
						{@const isSelected = defaultMethod === method.id}
						<button
							type="button"
							aria-pressed={isSelected}
							onclick={() => (defaultMethod = method.id)}
							class="p-3 rounded-xl border-2 text-left transition-all cursor-pointer {isSelected
								? method.accent + ' shadow-xs'
								: 'border-border bg-muted/70/60 text-foreground hover:border-border dark:hover:border-border'}"
						>
							<div class="flex items-center justify-between gap-1">
								<span class="text-xs font-extrabold truncate">
									{i18n.isBangla ? method.labelBn : method.labelEn}
								</span>
								{#if isSelected}
									<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
								{/if}
							</div>
							<p class="text-[10px] opacity-75 mt-1 truncate">
								{i18n.isBangla ? method.hintBn : method.hintEn}
							</p>
						</button>
					{/each}
				</div>
			</div>

			<!-- MFS Numbers Section -->
			{#if supportsMfs}
			<div class="space-y-3">
				<div class="flex items-center gap-2 text-xs font-bold text-foreground">
					<Smartphone class="w-4 h-4 text-primary dark:text-violet-400" />
					<span>
						{t('mobile_financial_services_mfs_numbers')}
					</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<!-- bKash -->
					<div class="space-y-1.5">
						<label
							for="payout-bkash-input"
							class="text-xs font-bold text-foreground flex items-center justify-between"
						>
							<span>{t('bkash_number')}</span>
							{#if defaultMethod === 'bkash'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-pink-100 dark:bg-pink-500/20 text-pink-700 dark:text-pink-300"
								>
									{t('default')}
								</span>
							{/if}
						</label>
						<Input
							id="payout-bkash-input"
							type="tel"
							inputmode="numeric"
							maxlength={14}
							placeholder={getCountryPlaceholders(country.code, country.current).phone}
							bind:value={bkashNumber}
							class="h-10 rounded-xl bg-muted font-mono text-xs text-foreground dark:text-white {bkashInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-border focus:border-primary'}"
						/>
						{#if bkashInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_11digit_bd_number_01x')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-muted-foreground">
								{t('11digit_personal_or_merchant_number')}
							</p>
						{/if}
					</div>

					<!-- Nagad -->
					<div class="space-y-1.5">
						<label
							for="payout-nagad-input"
							class="text-xs font-bold text-foreground flex items-center justify-between"
						>
							<span>{t('nagad_number')}</span>
							{#if defaultMethod === 'nagad'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-orange-100 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300"
								>
									{t('default')}
								</span>
							{/if}
						</label>
						<Input
							id="payout-nagad-input"
							type="tel"
							inputmode="numeric"
							maxlength={14}
							placeholder="018XXXXXXXX"
							bind:value={nagadNumber}
							class="h-10 rounded-xl bg-muted font-mono text-xs text-foreground dark:text-white {nagadInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-border focus:border-primary'}"
						/>
						{#if nagadInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_11digit_bd_number_01x')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-muted-foreground">
								{t('11digit_nagad_account_number')}
							</p>
						{/if}
					</div>

					<!-- Rocket -->
					<div class="space-y-1.5">
						<label
							for="payout-rocket-input"
							class="text-xs font-bold text-foreground flex items-center justify-between"
						>
							<span>{t('rocket_number')}</span>
							{#if defaultMethod === 'rocket'}
								<span
									class="text-[10px] font-bold px-1.5 py-0.5 rounded-md bg-purple-100 dark:bg-purple-500/20 text-purple-700 dark:text-purple-300"
								>
									{t('default')}
								</span>
							{/if}
						</label>
						<Input
							id="payout-rocket-input"
							type="tel"
							inputmode="numeric"
							maxlength={15}
							placeholder={getCountryPlaceholders(country.code, country.current).phone}
							bind:value={rocketNumber}
							class="h-10 rounded-xl bg-muted font-mono text-xs text-foreground dark:text-white {rocketInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-border focus:border-primary'}"
						/>
						{#if rocketInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_1112_digit_rocket_number')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-muted-foreground">
								{t('11_or_12digit_rocket_number')}
							</p>
						{/if}
					</div>
				</div>
			</div>
			{/if}

			<!-- Bank Account Details Subgroup -->
			<div
				class="p-4 sm:p-5 rounded-2xl border border-border/80 bg-muted/70/60 space-y-4"
			>
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2 text-xs font-bold text-foreground">
						<Landmark class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
						<span>
							{t('bank_account_details_eft_npsb_transfer')}
						</span>
					</div>
					{#if defaultMethod === 'bank'}
						<span
							class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-indigo-100 dark:bg-indigo-500/20 text-indigo-700 dark:text-indigo-300"
						>
							{t('default_method')}
						</span>
					{/if}
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					<div class="space-y-1.5">
						<label
							for="payout-bank-name"
							class="text-xs font-bold text-foreground block"
						>
							{t('bank_name')}
						</label>
						<Input
							id="payout-bank-name"
							type="text"
							placeholder={t('eg_dutchbangla_bank')}
							bind:value={bankName}
							class="h-10 rounded-xl bg-background border-border text-xs text-foreground dark:text-white focus:border-primary"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-branch"
							class="text-xs font-bold text-foreground block"
						>
							{t('branch_name')}
						</label>
						<Input
							id="payout-bank-branch"
							type="text"
							placeholder={`e.g. ${getCountryPlaceholders(country.code, country.current).area} Branch`}
							bind:value={bankBranch}
							class="h-10 rounded-xl bg-background border-border text-xs text-foreground dark:text-white focus:border-primary"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-routing"
							class="text-xs font-bold text-foreground block"
						>
							{t('routing_number_optional')}
						</label>
						<Input
							id="payout-bank-routing"
							type="text"
							inputmode="numeric"
							placeholder="090261188"
							bind:value={routingNumber}
							class="h-10 rounded-xl bg-background border-border font-mono text-xs text-foreground dark:text-white focus:border-primary"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-1 lg:col-span-1">
						<label
							for="payout-bank-acc-num"
							class="text-xs font-bold text-foreground block"
						>
							{t('bank_account_number_125')}
						</label>
						<Input
							id="payout-bank-acc-num"
							type="text"
							placeholder="1234567890123"
							bind:value={bankAccountNumber}
							class="h-10 rounded-xl bg-background border-border font-mono text-xs text-foreground dark:text-white focus:border-primary"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-2 lg:col-span-2">
						<label
							for="payout-bank-acc-name"
							class="text-xs font-bold text-foreground block"
						>
							{t('account_holder_name_126')}
						</label>
						<Input
							id="payout-bank-acc-name"
							type="text"
							placeholder={t('registered_account_holder_or_business_name')}
							bind:value={bankAccountName}
							class="h-10 rounded-xl bg-background border-border text-xs text-foreground dark:text-white focus:border-primary"
						/>
					</div>
				</div>
			</div>

			<!-- Footer Action Bar -->
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-border"
			>
				<p class="text-[11px] text-muted-foreground">
					{t('saved_payout_details_will_automatically_prefill_on')}
				</p>

				<div class="flex items-center gap-2 shrink-0">
					<a
						href="/merchant/payouts"
						class="inline-flex items-center justify-center gap-1.5 px-4 h-10 rounded-xl border border-border bg-background text-xs font-bold text-foreground hover:bg-muted transition-colors"
					>
						<span>{t('go_to_payouts')}</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</a>

					<Button
						type="button"
						onclick={savePayoutAccounts}
						disabled={savingPayout || loading}
						class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-emerald-600/20 cursor-pointer"
					>
						{#if savingPayout}
							<Loader2 class="w-4 h-4 animate-spin" />
						{:else}
							<Save class="w-4 h-4" />
						{/if}
						<span>
							{savingPayout
								? t('saving')
								: t('save_payout_accounts')}
						</span>
					</Button>
				</div>
			</div>
		</section>

		<MerchantFxProtectionCard />
		<MerchantKycDocumentsCard />
	{/if}
</div>

<Dialog.Root bind:open={crOpen}>
	<Dialog.Content class="max-w-lg max-h-[85vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>Request Service / Scope Change</Dialog.Title>
			<Dialog.Description>
				Submitted for Super Admin review — your live store stays unchanged until it's approved.
			</Dialog.Description>
		</Dialog.Header>

		{#if crLoading}
			<div class="py-10 flex justify-center"><Loader2 class="w-5 h-5 animate-spin text-muted-foreground" /></div>
		{:else}
			<div class="space-y-4">
				<div>
					<span class="text-xs font-bold text-foreground block mb-1.5">Services Offered</span>
					<div class="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto p-2 rounded-xl border border-border">
						{#each crServiceTree as vertical (vertical.id)}
							{#each vertical.services || [] as svc (svc.id)}
								<button
									type="button"
									onclick={() => toggleCrService(svc.slug)}
									class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[11px] font-bold border cursor-pointer {crSelectedServiceIds.includes(svc.slug)
										? 'bg-primary text-white border-primary'
										: 'bg-background text-muted-foreground border-border'}"
								>
									{svc.name}
								</button>
							{/each}
						{/each}
					</div>
				</div>

				<div>
					<span class="text-xs font-bold text-foreground block mb-1.5">Service Scope</span>
					<div class="grid grid-cols-3 gap-2">
						{#each [['local', 'Local'], ['national', 'National'], ['global', 'Global']] as [val, label] (val)}
							<button
								type="button"
								onclick={() => (crServiceScope = val as 'local' | 'national' | 'global')}
								class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center cursor-pointer {crServiceScope === val
									? 'bg-primary text-white border-primary'
									: 'bg-background text-muted-foreground border-border'}"
							>
								{label}
							</button>
						{/each}
					</div>
				</div>

				{#if merchantStore.hasSettingModule('cuisines')}
					<div>
						<span class="text-xs font-bold text-foreground block mb-1.5">Cuisines</span>
						<div class="flex flex-wrap gap-1.5 max-h-32 overflow-y-auto p-2 rounded-xl border border-border">
							{#each crCuisineOptions as c (c.id)}
								<button
									type="button"
									onclick={() => toggleCrCuisine(c.id)}
									class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[11px] font-bold border cursor-pointer {crSelectedCuisineIds.includes(c.id)
										? 'bg-emerald-600 text-white border-emerald-600'
										: 'bg-background text-muted-foreground border-border'}"
								>
									{c.name}
								</button>
							{/each}
						</div>
					</div>
				{/if}
			</div>
		{/if}

		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (crOpen = false)}>
				<X class="h-3.5 w-3.5 mr-1" />
				{t('p4_cancel') || 'Cancel'}
			</Button>
			<Button size="sm" onclick={submitChangeRequest} disabled={crSaving || crLoading} class="bg-primary hover:bg-primary/90 text-white">
				{#if crSaving}
					<Loader2 class="h-3.5 w-3.5 mr-1 animate-spin" />
				{:else}
					<Send class="h-3.5 w-3.5 mr-1" />
				{/if}
				Submit Request
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
