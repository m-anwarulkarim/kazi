<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { errorCode, errorText, tr } from '../_lib/format';
	import { searchPlaces } from '../_lib/places';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import InviteWidget from '$lib/components/shared/invite-widget.svelte';
	import MerchantCuisineSelector from '../_components/MerchantCuisineSelector.svelte';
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
		AlertCircle,
		Loader2,
		Trash2,
		Star,
		Lock,
		Info,
		Printer,
		Zap,
		Crosshair,
		Search
	} from 'lucide-svelte';
	import { silentAutoPrint, generateTestKOT } from '$lib/utils/print';

	interface RestaurantDetails {
		id: string;
		business_name: string;
		description: string;
		full_address: string;
		logo_url: string;
		cover_image_url?: string;
		banner_url?: string;
		prep_time_avg?: number;
		avg_prep_time?: number;
		min_order_amount?: number;
		config?: { min_order_amount?: number; needs_location?: boolean };
		location?: { lat: number; lng: number };
		auto_accept_orders?: boolean;
		auto_print_orders?: boolean;
		auto_print_format?: 'kot' | 'receipt' | 'both';
		auto_print_copies?: number;
		commission_rate: number;
		is_featured?: boolean;
		status?: string;
	}

	type PayoutMethod = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';

	interface MerchantPayoutAccount {
		default_method?: string; // 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet'
		bkash_number?: string;
		nagad_number?: string;
		rocket_number?: string;
		bank_name?: string;
		bank_branch?: string;
		bank_account_number?: string;
		bank_account_name?: string;
		routing_number?: string;
	}

	const PAYOUT_METHODS: {
		id: PayoutMethod;
		labelBn: string;
		labelEn: string;
		hintBn: string;
		hintEn: string;
		accent: string;
	}[] = [
		{
			id: 'bkash',
			labelBn: 'বিকাশ',
			labelEn: 'bKash',
			hintBn: '১১ ডিজিট নম্বর',
			hintEn: '11-digit MFS',
			accent: 'border-pink-500 bg-pink-50/80 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/60'
		},
		{
			id: 'nagad',
			labelBn: 'নগদ',
			labelEn: 'Nagad',
			hintBn: '১১ ডিজিট নম্বর',
			hintEn: '11-digit MFS',
			accent: 'border-orange-500 bg-orange-50/80 text-orange-700 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/60'
		},
		{
			id: 'rocket',
			labelBn: 'রকেট',
			labelEn: 'Rocket',
			hintBn: '১১–১২ ডিজিট',
			hintEn: '11–12 digits',
			accent: 'border-purple-500 bg-purple-50/80 text-purple-700 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/60'
		},
		{
			id: 'bank',
			labelBn: 'ব্যাংক ট্রান্সফার',
			labelEn: 'Bank Transfer',
			hintBn: 'সরাসরি ব্যাংক',
			hintEn: 'Direct EFT/NPSB',
			accent: 'border-indigo-500 bg-indigo-50/80 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/60'
		},
		{
			id: 'wallet',
			labelBn: 'কাজী ওয়ালেট',
			labelEn: 'KAZI Wallet',
			hintBn: 'তাৎক্ষণিক ক্রেডিট',
			hintEn: 'Instant balance',
			accent: 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300 dark:border-violet-400/60'
		}
	];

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
	let description = $state('');
	let autoAccept = $state(false);
	let autoPrint = $state(false);
	let autoPrintFormat = $state<'kot' | 'receipt' | 'both'>('kot');
	let autoPrintCopies = $state<number>(1);
	let testPrinting = $state(false);
	let fullAddress = $state('');
	let latitude = $state('');
	let longitude = $state('');
	let geocodingAddress = $state(false);

	// Store Schedule & Slots
	const WEEK_DAYS = [
		{ key: 'Mon', en: 'Mon', bn: 'সোম' },
		{ key: 'Tue', en: 'Tue', bn: 'মঙ্গল' },
		{ key: 'Wed', en: 'Wed', bn: 'বুধ' },
		{ key: 'Thu', en: 'Thu', bn: 'বৃহঃ' },
		{ key: 'Fri', en: 'Fri', bn: 'শুক্র' },
		{ key: 'Sat', en: 'Sat', bn: 'শনি' },
		{ key: 'Sun', en: 'Sun', bn: 'রবি' }
	];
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
				toast.success(tr('Store schedule saved successfully', 'স্টোরের সময়সূচী সফলভাবে সংরক্ষিত হয়েছে'));
			} else {
				toast.error(res.error || tr('Failed to save schedule', 'সময়সূচী সংরক্ষণ করা যায়নি'));
			}
		} catch {
			toast.error(t('unable_to_connect_to_the_server'));
		} finally {
			savingSchedule = false;
		}
	}
	/** values as loaded from the server, so only what really changed is sent */
	let saved = $state({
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
		latitude: '',
		longitude: ''
	});
	let formErrors = $state<{ prep?: string; min?: string; desc?: string }>({});
	const DESC_MAX = 5000;
	const dirty = $derived(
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
			latitude.trim() !== saved.latitude ||
			longitude.trim() !== saved.longitude
	);
	const storeStatus = $derived(String(restaurant?.status ?? merchantStore.profile?.status ?? '').toLowerCase());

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
				fullAddress = data.full_address || '';
				latitude = data.location?.lat !== undefined ? String(data.location.lat) : '';
				longitude = data.location?.lng !== undefined ? String(data.location.lng) : '';
				saved = {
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
					latitude: latitude.trim(),
					longitude: longitude.trim()
				};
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
		if (description.length > DESC_MAX) e.desc = tr(`Maximum ${DESC_MAX} characters`, `সর্বোচ্চ ${DESC_MAX} অক্ষর`);
		formErrors = e;
		return !e.prep && !e.min && !e.desc;
	}

	async function geocodeStoreAddress(showToast = true) {
		const q = fullAddress.trim();
		if (q.length < 2) {
			if (showToast) toast.error(tr('Enter an address first', 'আগে একটি ঠিকানা লিখুন'));
			return false;
		}
		geocodingAddress = true;
		try {
			const res = await searchPlaces(q, i18n.isBangla);
			if (res.length > 0 && isValidCoordinate(res[0].lat, res[0].lng)) {
				latitude = res[0].lat.toFixed(6);
				longitude = res[0].lng.toFixed(6);
				if (showToast) {
					toast.success(tr(`Coordinates found (${latitude}, ${longitude})`, `লোকেশন পাওয়া গেছে (${latitude}, ${longitude})`));
				}
				return true;
			}
			if (showToast) toast.error(tr('Could not find coordinates for this address', 'এই ঠিকানার কোঅর্ডিনেট খুঁজে পাওয়া যায়নি'));
		} catch {
			if (showToast) toast.error(tr('Location lookup failed', 'লোকেশন খোঁজা ব্যর্থ হয়েছে'));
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
				toast.success(tr(`GPS coordinates captured (${latitude}, ${longitude})`, `জিপিএস লোকেশন নেওয়া হয়েছে (${latitude}, ${longitude})`));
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
		if (latitude.trim() !== saved.latitude || longitude.trim() !== saved.longitude) {
			const latNum = Number(latitude);
			const lngNum = Number(longitude);
			if (!isValidCoordinate(latNum, lngNum)) {
				toast.error(tr('Please enter valid Latitude and Longitude coordinates', 'সঠিক Latitude ও Longitude দিন'));
				return;
			}
			body.latitude = latNum;
			body.longitude = lngNum;
		}
		// NOTE: `is_featured` is never sent: only an admin may change it (403 admin_only_field).
		try {
			saving = true;
			await api.put(`/restaurants/${merchantId}`, body);
			saved = {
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
				latitude: latitude.trim(),
				longitude: longitude.trim()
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
				auto_print_copies: autoPrintCopies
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
					toast.success(tr('Bank account details saved successfully', 'ব্যাংক অ্যাকাউন্টের তথ্য সফলভাবে সংরক্ষিত হয়েছে'));
				} else if (hasMfs) {
					toast.success(tr('Mobile banking (MFS) payout saved successfully', 'মোবাইল ব্যাংকিং (MFS) পেআউট সফলভাবে সংরক্ষিত হয়েছে'));
				} else {
					toast.success(tr('Default payout method saved (no bank or MFS details entered)', 'ডিফল্ট পেআউট মেথড সংরক্ষিত হয়েছে (কোনো ব্যাংক বা MFS তথ্য দেওয়া হয়নি)'));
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
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
	>
		<div>
			<h1
				class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5"
			>
				<div
					class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
				>
					<Settings class="w-5 h-5" />
				</div>
				<span>{t('store_operations_settings')}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('prep_time_minimum_order_autoaccept_and_payout_acco')}
			</p>
		</div>

		<Button
			class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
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
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400" role="status">{t('loading_settings')}</p>
		</div>
	{:else if restaurant}
		<MerchantCuisineSelector />
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<!-- Store Info Card -->
			<div
				class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5"
			>
				<div
					class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white border-b border-slate-100 dark:border-slate-800 pb-3"
				>
					<Store class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
					<span>{t('restaurant_profile_info')}</span>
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
						class="relative w-20 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer shrink-0"
					>
						{#if restaurant.logo_url}
							<img src={restaurant.logo_url} alt={t('store_logo')} class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-slate-50 dark:bg-slate-800 flex items-center justify-center"
							>
								<Store class="w-6 h-6 text-slate-300 dark:text-slate-600" />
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
						class="relative flex-1 h-20 rounded-2xl overflow-hidden border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-violet-400 transition-colors group cursor-pointer"
					>
						{#if restaurant.banner_url}
							<img src={restaurant.banner_url} alt={t('cover_banner')} class="w-full h-full object-cover" />
						{:else}
							<div
								class="w-full h-full bg-slate-50 dark:bg-slate-800 flex flex-col items-center justify-center gap-1"
							>
								<ImagePlus class="w-5 h-5 text-slate-300 dark:text-slate-600" />
								<span class="text-[10px] text-slate-400 dark:text-slate-500 font-medium"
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
				<div class="text-[11px] text-slate-400 dark:text-slate-500 space-y-0.5">
					<p>{t('logo_on_the_left_11_ratio_cover_banner_on_the_righ')}</p>
					<p class="font-medium">{tr('Max 5 MB · JPG, PNG, WebP, GIF · Logo: 200×200px recommended · Banner: 1200×400px recommended', 'সর্বোচ্চ ৫ MB · JPG, PNG, WebP, GIF · লোগো: ২০০×২০০px প্রস্তাবিত · ব্যানার: ১২০০×৪০০px প্রস্তাবিত')}</p>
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

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>{t('business_store_name')}</span
					>
					<div
						class="text-sm font-bold text-slate-900 dark:text-white p-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200/60 dark:border-slate-800 flex items-center gap-2"
					>
						<Building2 class="w-4 h-4 text-slate-400 dark:text-slate-500 shrink-0" />
						<span>{restaurant.business_name}</span>
					</div>
				</div>

				<div class="space-y-2">
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-medium text-slate-500 dark:text-slate-400"
							>{t('address_location_25')}</span
						>
						<div class="flex items-center gap-1.5">
							<button
								type="button"
								onclick={() => geocodeStoreAddress(true)}
								disabled={geocodingAddress}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold bg-indigo-50 text-indigo-700 hover:bg-indigo-100 dark:bg-indigo-500/15 dark:text-indigo-300 cursor-pointer disabled:opacity-50"
							>
								<Search class="w-3 h-3" />
								<span>{tr('Find Coordinates', 'লোকেশন খুঁজুন')}</span>
							</button>
							<button
								type="button"
								onclick={detectStoreGps}
								disabled={geocodingAddress}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-500/15 dark:text-emerald-300 cursor-pointer disabled:opacity-50"
							>
								<Crosshair class="w-3 h-3" />
								<span>{tr('Use GPS', 'GPS নিন')}</span>
							</button>
						</div>
					</div>
					<Input
						type="text"
						bind:value={fullAddress}
						placeholder={tr('Full store address (e.g. street, city, postcode)', 'দোকানের পূর্ণ ঠিকানা লিখুন')}
						class="h-10 text-xs rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-800"
					/>
					<div class="grid grid-cols-2 gap-2">
						<div>
							<span class="text-[10px] font-semibold text-slate-500 block mb-1">Latitude</span>
							<Input
								type="text"
								bind:value={latitude}
								placeholder="e.g. 51.6016"
								class="h-9 text-xs font-mono rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-800"
							/>
						</div>
						<div>
							<span class="text-[10px] font-semibold text-slate-500 block mb-1">Longitude</span>
							<Input
								type="text"
								bind:value={longitude}
								placeholder="e.g. 0.2133"
								class="h-9 text-xs font-mono rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-800"
							/>
						</div>
					</div>
				</div>

				<div class="space-y-1.5">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400 block"
						>{t('platform_commission_rate')}</span
					>
					<div
						class="text-xs font-mono font-bold text-emerald-700 dark:text-emerald-300 p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-500/15 border border-emerald-100 dark:border-emerald-500/30 flex items-center gap-2"
					>
						<Percent class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
						<span>{restaurant.commission_rate}% ({t('standard_merchant_partner_tier')})</span>
					</div>
				</div>
			</div>

			<!-- Operational Parameters -->
			<div class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5">
				<div class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white border-b border-slate-100 dark:border-slate-800 pb-3">
					<Clock class="w-4 h-4 text-amber-500" />
					<span>{t('operations')}</span>
				</div>

				<div>
					<label for="prep-time-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5">
						{tr('Kitchen Prep Time (Internal — Rider Dispatch)', 'রান্নার প্রস্তুতির সময় (ইন্টারনাল — রাইডার ডাকার হিসাব)')}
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
						class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.prep ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					/>
					<p id="prep-time-help" class="text-[11px] mt-1.5 {formErrors.prep ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
						{formErrors.prep ??
							tr('Internal kitchen time used to decide when to dispatch a delivery rider.', 'এটি ইন্টারনাল সময় — খাবার তৈরি হওয়ার ঠিক আগে রাইডারকে ডাকার জন্য ব্যবহৃত হয়।')}
					</p>
				</div>

				<!-- Manual Delivery Time Range -->
				<div class="sm:col-span-2">
					<label class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5">
						{tr('Customer Delivery Time Range (Total Minutes Shown to Customer)', 'ডেলিভারি সময়সীমা (কাস্টমারের কাছে দেখানো মোট সময়)')}
					</label>
					<div class="flex items-center gap-3">
						<div class="flex-1">
							<label for="manual-dt-min" class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold block mb-1">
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
								class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
							/>
						</div>
						<span class="text-slate-400 font-bold mt-5">—</span>
						<div class="flex-1">
							<label for="manual-dt-max" class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold block mb-1">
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
								class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
							/>
						</div>
					</div>
					<p class="text-[11px] mt-1.5 text-slate-400 dark:text-slate-500">
						{t('override_the_autocalculated_delivery_time_customer')}
					</p>
				</div>

				<div>
					<label for="min-order-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold block mb-1.5">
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
						class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm font-medium text-slate-900 dark:text-white focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.min ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					/>
					<p id="min-order-help" class="text-[11px] mt-1.5 {formErrors.min ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
						{formErrors.min ??
							t('customers_cannot_check_out_below_this_amount_leave')}
					</p>
				</div>

				<div>
					<label for="desc-input" class="text-xs text-slate-700 dark:text-slate-300 font-bold flex items-center justify-between mb-1.5">
						<span>{t('store_description')}</span>
						<span class="font-mono text-[10px] font-semibold {description.length > DESC_MAX ? 'text-rose-600' : 'text-slate-400'}">{description.length}/{DESC_MAX}</span>
					</label>
					<textarea
						id="desc-input"
						rows="3"
						bind:value={description}
						oninput={() => (formErrors = { ...formErrors, desc: undefined })}
						aria-invalid={formErrors.desc ? 'true' : undefined}
						aria-describedby="desc-help"
						placeholder={t('tell_customers_about_your_store')}
						class="w-full px-3 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-950 border text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 {formErrors.desc ? 'border-rose-400' : 'border-slate-200 dark:border-slate-700'}"
					></textarea>
					<div class="flex items-center justify-between gap-2 mt-1.5">
						<p id="desc-help" class="text-[11px] {formErrors.desc ? 'text-rose-600 font-semibold' : 'text-slate-400 dark:text-slate-500'}">
							{formErrors.desc ?? t('empty_the_box_and_save_to_remove_the_description')}
						</p>
						{#if description}
							<button type="button" onclick={() => (description = '')} class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer min-h-8 shrink-0">
								{t('clear')}
							</button>
						{/if}
					</div>
				</div>

				<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-2">
					<div class="flex items-center justify-between gap-4">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Zap class="w-4 h-4 text-amber-500 dark:text-amber-400" aria-hidden="true" />
								<div id="auto-accept-label" class="text-xs font-bold text-slate-900 dark:text-white">
									{t('autoaccept_orders')}
								</div>
								{#if autoAccept}
									<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[10px] font-black bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300">
										<span class="w-1.5 h-1.5 rounded-full bg-amber-500 animate-pulse"></span>
										{t('pm_active')}
									</span>
								{/if}
							</div>
							<div id="auto-accept-help" class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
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
				<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-3">
					<div class="flex items-center justify-between gap-4">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Printer class="w-4 h-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
								<div id="auto-print-label" class="text-xs font-bold text-slate-900 dark:text-white">
									{t('autoprint_orders_pos_kot')}
								</div>
								{#if autoPrint}
									<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[10px] font-black bg-emerald-100 text-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300">
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
										{t('pm_active')}
									</span>
								{/if}
							</div>
							<div id="auto-print-help" class="text-[11px] text-slate-500 dark:text-slate-400">
								{t('automatically_prints_kitchen_ticket_kot_or_custome')}
							</div>
						</div>
						<Switch checked={autoPrint} onCheckedChange={(v) => (autoPrint = v)} aria-labelledby="auto-print-label" aria-describedby="auto-print-help" />
					</div>

					{#if autoPrint}
						<div class="p-3.5 rounded-2xl bg-slate-50/80 dark:bg-slate-900/60 border border-slate-200/80 dark:border-slate-800 space-y-3.5 transition-all">
							<!-- Format Selector -->
							<div>
								<div class="text-[11px] font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
									{t('print_format')}
								</div>
								<div class="grid grid-cols-3 gap-2">
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'kot')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'kot'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">KOT</div>
										<div class="text-[10px] opacity-80">{t('kitchen_ticket')}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'receipt')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'receipt'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">{t('receipt')}</div>
										<div class="text-[10px] opacity-80">{t('customer_bill')}</div>
									</button>
									<button
										type="button"
										onclick={() => (autoPrintFormat = 'both')}
										class="px-2.5 py-2 rounded-xl text-xs font-semibold border text-center transition-all cursor-pointer {autoPrintFormat === 'both'
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs'
											: 'bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300'}"
									>
										<div class="font-bold">{t('both')}</div>
										<div class="text-[10px] opacity-80">{t('kot_receipt')}</div>
									</button>
								</div>
							</div>

							<!-- Copies & Test Print Row -->
							<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-200/60 dark:border-slate-800/80">
								<div class="flex items-center gap-2">
									<span class="text-[11px] font-semibold text-slate-700 dark:text-slate-300">
										{t('copies_per_order')}
									</span>
									<div class="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 p-0.5 bg-white dark:bg-slate-800">
										<button
											type="button"
											onclick={() => (autoPrintCopies = 1)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 1
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
										>
											১টি
										</button>
										<button
											type="button"
											onclick={() => (autoPrintCopies = 2)}
											class="px-2.5 py-0.5 text-xs font-bold rounded-md transition-all cursor-pointer {autoPrintCopies === 2
												? 'bg-emerald-600 text-white shadow-xs'
												: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
										>
											২টি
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
								<code class="block font-mono text-[10px] bg-white/80 dark:bg-slate-900 px-2 py-1 rounded-md text-blue-950 dark:text-blue-200 border border-blue-200 dark:border-blue-800 select-all overflow-x-auto">
									chrome.exe --kiosk --kiosk-printing http://localhost:3000/merchant/orders
								</code>
							</div>
						</div>
					{/if}
				</div>

				<div class="pt-4 border-t border-slate-100 dark:border-slate-800">
					<div class="flex items-center gap-2 text-xs font-bold text-slate-900 dark:text-white">
						<Star class="w-4 h-4 text-amber-500" aria-hidden="true" />
						<span>{t('featured_placement')}</span>
						<span class="ml-auto inline-flex items-center gap-1 text-[10px] font-black px-2 py-0.5 rounded-full {restaurant.is_featured ? 'bg-amber-100 text-amber-800' : 'bg-slate-100 text-slate-500'}">
							<Lock class="w-3 h-3" aria-hidden="true" />
							{restaurant.is_featured ? t('featured') : t('not_featured')}
						</span>
					</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
						{t('contact_admin_to_feature_your_store_this_cannot_be')}
					</p>
				</div>
			</div>
		</div>

		<!-- Store Schedule & Time Slots Card -->
		<section class="p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-5">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white">
					<Clock class="w-4 h-4 text-[#5B4DFF]" />
					<span>{tr('Store Schedule & Time Slots', 'স্টোর শিডিউল ও টাইম স্লট')}</span>
				</div>
				<div class="flex flex-wrap items-center gap-2">
					<button
						type="button"
						onclick={() => (is247 = !is247)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {is247
							? 'bg-emerald-600 text-white border-emerald-600'
							: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
					>
						{is247 ? tr('24/7 Active', '২৪/৭ চালু') : tr('Enable 24/7', '২৪/৭ চালু করুন')}
					</button>
					<button type="button" onclick={() => applySlotPreset(2)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
						{tr('2 Slots', '২ স্লট')}
					</button>
					<button type="button" onclick={() => applySlotPreset(3)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
						{tr('3 Slots', '৩ স্লট')}
					</button>
					<button type="button" onclick={() => applySlotPreset(4)} class="px-2.5 py-1.5 rounded-xl text-[11px] font-semibold border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
						{tr('4 Slots', '৪ স্লট')}
					</button>
					<button type="button" onclick={addCustomSlot} class="px-2.5 py-1.5 rounded-xl text-[11px] font-bold bg-indigo-50 text-indigo-700 border border-indigo-200 hover:bg-indigo-100 cursor-pointer">
						+ {tr('Custom Slot', 'কাস্টম স্লট')}
					</button>
				</div>
			</div>

			<!-- Weekly Open Days -->
			<div class="space-y-2">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
					{tr('Weekly Open Days', 'সপ্তাহের যে দিনগুলো খোলা থাকবে')}
				</span>
				<div class="flex flex-wrap gap-2">
					{#each WEEK_DAYS as d (d.key)}
						<button
							type="button"
							onclick={() => toggleOpenDay(d.key)}
							class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {openDays.includes(d.key)
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
								: 'bg-slate-50 dark:bg-slate-800 text-slate-500 border-slate-200 dark:border-slate-700'}"
						>
							{i18n.isBangla ? d.bn : d.en}
						</button>
					{/each}
				</div>
			</div>

			{#if !is247}
				<div class="space-y-2.5">
					{#each scheduleSlots as sl, idx (idx)}
						<div class="grid grid-cols-1 sm:grid-cols-4 gap-2 items-center p-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200/80 dark:border-slate-800">
							<Input
								type="text"
								bind:value={sl.slot}
								placeholder={tr('Slot name (e.g. Lunch)', 'স্লটের নাম')}
								class="h-9 text-xs bg-white dark:bg-slate-900"
							/>
							<Input type="time" bind:value={sl.open} class="h-9 text-xs bg-white dark:bg-slate-900 font-mono" />
							<Input type="time" bind:value={sl.close} class="h-9 text-xs bg-white dark:bg-slate-900 font-mono" />
							<div class="flex justify-end">
								{#if scheduleSlots.length > 1}
									<button
										type="button"
										onclick={() => (scheduleSlots = scheduleSlots.filter((_, i) => i !== idx))}
										class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold text-rose-600 hover:bg-rose-50 cursor-pointer"
									>
										{tr('Remove', 'সরান')}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{:else}
				<div class="p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 text-xs text-emerald-800 dark:text-emerald-300 font-semibold">
					{tr('Store is configured to stay open 24/7 on all selected days.', 'নির্বাচিত দিনগুলোতে স্টোর ২৪ ঘণ্টা খোলা থাকবে।')}
				</div>
			{/if}

			<div class="flex justify-end">
				<Button
					type="button"
					onclick={saveStoreSchedule}
					disabled={savingSchedule}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold h-9 px-4 cursor-pointer"
				>
					{savingSchedule ? tr('Saving...', 'সংরক্ষণ হচ্ছে...') : tr('Save Schedule', 'শিডিউল সেভ করুন')}
				</Button>
			</div>
		</section>

		<!-- Payout & Bank Account Configuration Card -->
		<section
			id="payout-accounts"
			class="scroll-mt-24 p-6 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs space-y-6"
		>
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4"
			>
				<div class="flex items-start gap-3">
					<div
						class="w-10 h-10 rounded-xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
					>
						<Wallet class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">
							{t('payout_bank_accounts')}
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('save_your_preferred_payout_method_mfs_numbers_and')}
						</p>
					</div>
				</div>

				<a
					href="/merchant/payouts"
					class="inline-flex items-center justify-center gap-1.5 px-3.5 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:hover:text-violet-300 transition-colors shrink-0"
				>
					<span>{t('go_to_payouts')}</span>
					<ArrowUpRight class="w-3.5 h-3.5" />
				</a>
			</div>

			<!-- Default Payout Method Selector -->
			<div class="space-y-2.5">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
					{t('default_payout_method')}
				</span>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
					{#each PAYOUT_METHODS as method (method.id)}
						{@const isSelected = defaultMethod === method.id}
						<button
							type="button"
							aria-pressed={isSelected}
							onclick={() => (defaultMethod = method.id)}
							class="p-3 rounded-xl border-2 text-left transition-all cursor-pointer {isSelected
								? method.accent + ' shadow-xs'
								: 'border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 text-slate-700 dark:text-slate-300 hover:border-slate-300 dark:hover:border-slate-700'}"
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
			<div class="space-y-3">
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Smartphone class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
					<span>
						{t('mobile_financial_services_mfs_numbers')}
					</span>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<!-- bKash -->
					<div class="space-y-1.5">
						<label
							for="payout-bkash-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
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
							placeholder="017XXXXXXXX"
							bind:value={bkashNumber}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {bkashInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if bkashInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_11digit_bd_number_01x')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{t('11digit_personal_or_merchant_number')}
							</p>
						{/if}
					</div>

					<!-- Nagad -->
					<div class="space-y-1.5">
						<label
							for="payout-nagad-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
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
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {nagadInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if nagadInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_11digit_bd_number_01x')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{t('11digit_nagad_account_number')}
							</p>
						{/if}
					</div>

					<!-- Rocket -->
					<div class="space-y-1.5">
						<label
							for="payout-rocket-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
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
							placeholder="017XXXXXXXXX"
							bind:value={rocketNumber}
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-950 font-mono text-xs text-slate-900 dark:text-white {rocketInvalid
								? 'border-rose-400 dark:border-rose-500 focus:border-rose-500'
								: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF]'}"
						/>
						{#if rocketInvalid}
							<p class="text-[11px] text-rose-600 dark:text-rose-400 flex items-center gap-1">
								<AlertCircle class="w-3 h-3 shrink-0" />
								<span>
									{t('enter_a_valid_1112_digit_rocket_number')}
								</span>
							</p>
						{:else}
							<p class="text-[10px] text-slate-400 dark:text-slate-500">
								{t('11_or_12digit_rocket_number')}
							</p>
						{/if}
					</div>
				</div>
			</div>

			<!-- Bank Account Details Subgroup -->
			<div
				class="p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 space-y-4"
			>
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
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
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{t('bank_name')}
						</label>
						<Input
							id="payout-bank-name"
							type="text"
							placeholder={t('eg_dutchbangla_bank')}
							bind:value={bankName}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-branch"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{t('branch_name')}
						</label>
						<Input
							id="payout-bank-branch"
							type="text"
							placeholder={t('eg_dhanmondi_branch')}
							bind:value={bankBranch}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5">
						<label
							for="payout-bank-routing"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{t('routing_number_optional')}
						</label>
						<Input
							id="payout-bank-routing"
							type="text"
							inputmode="numeric"
							placeholder="090261188"
							bind:value={routingNumber}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 font-mono text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-1 lg:col-span-1">
						<label
							for="payout-bank-acc-num"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{t('bank_account_number_125')}
						</label>
						<Input
							id="payout-bank-acc-num"
							type="text"
							placeholder="1234567890123"
							bind:value={bankAccountNumber}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 font-mono text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-1.5 sm:col-span-2 lg:col-span-2">
						<label
							for="payout-bank-acc-name"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
						>
							{t('account_holder_name_126')}
						</label>
						<Input
							id="payout-bank-acc-name"
							type="text"
							placeholder={t('registered_account_holder_or_business_name')}
							bind:value={bankAccountName}
							class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF]"
						/>
					</div>
				</div>
			</div>

			<!-- Footer Action Bar -->
			<div
				class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800"
			>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{t('saved_payout_details_will_automatically_prefill_on')}
				</p>

				<div class="flex items-center gap-2 shrink-0">
					<a
						href="/merchant/payouts"
						class="inline-flex items-center justify-center gap-1.5 px-4 h-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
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
	{/if}
</div>
