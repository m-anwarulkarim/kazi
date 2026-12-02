<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError, formatApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import DocumentCard from '$lib/components/onboarding/DocumentCard.svelte';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import OnboardingStepper, { type Step } from '$lib/components/onboarding/OnboardingStepper.svelte';
	import SubmitReviewBar from '$lib/components/onboarding/SubmitReviewBar.svelte';
	import ConfirmSubmitModal from '$lib/components/onboarding/ConfirmSubmitModal.svelte';
	import { DocUploader } from '$lib/onboarding/doc-uploader.svelte';
	import {
		Upload,
		FileText,
		CheckCircle2,
		XCircle,
		Clock,
		Building2,
		CreditCard,
		Smartphone,
		ArrowRight,
		ArrowLeft,
		AlertTriangle,
		RefreshCw,
		ShieldAlert,
		MapPin,
		Search,
		Phone,
		Loader2,
		ChevronRight,
		Crosshair,
		Pencil
	} from 'lucide-svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { normalizePhone, normalizePhoneForCountry } from '$lib/auth/phone';
	import {
		AREA_PRESETS,
		isValidCoordinate,
		normalizeBdPhone,
		presetText,
		matchPresets,
		searchPlaces,
		type PlaceSuggestion
	} from '../_lib/places';

	interface MerchantApp {
		id: string;
		status: string;
		business_name: string;
		business_type: string;
		country_code?: string;
		store_phone?: string;
		full_address?: string;
		postal_code?: string;
		state_code?: string;
		latitude?: number;
		longitude?: number;
		logo_url?: string;
		store_photo_url?: string;
		trade_license?: string;
		tin_number?: string;
		nid_number?: string;
		bank_name?: string;
		bank_account?: string;
		bank_routing?: string;
		mfs_provider?: string;
		mfs_number?: string;
		documents?: Record<string, string>;
		missing?: string[];
		rejection_reason?: string;
		correction_note?: string;
		reviewed_at?: string;
		created_at: string;
	}

	let loading = $state(true);
	let submitting = $state(false);
	let application = $state<MerchantApp | null>(null);
	let showReapplyForm = $state(false);
	let pollFailed = $state(false);
	let submittingReview = $state(false);
	let showApplyConfirm = $state(false);
	let lightboxIndex = $state<number | null>(null);

	// ── Multi-step wizard ──
	let currentStep = $state(1);
	const TOTAL_STEPS = 4;

	const stepMeta = $derived([
		{
			n: 1,
			icon: Building2,
			label: t('business_info'),
			sublabel: t('name_type_phone')
		},
		{
			n: 2,
			icon: MapPin,
			label: t('location'),
			sublabel: t('address_map')
		},
		{
			n: 3,
			icon: FileText,
			label: t('documents'),
			sublabel: t('license_nid_tin')
		},
		{
			n: 4,
			icon: CreditCard,
			label: t('payout_info'),
			sublabel: t('bank_mfs')
		}
	]);

	const uploader = new DocUploader({
		folder: 'kyb',
		saveEndpoint: '/restaurants/onboarding/docs',
		onSaved: () => loadStatus(true)
	});

	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let searchTimer: ReturnType<typeof setTimeout> | null = null;
	let searchAbort: AbortController | null = null;
	let suggestions = $state<PlaceSuggestion[]>([]);
	let searchingPlaces = $state(false);
	let suggOpen = $state(false);

	let fieldErrors = $state<{
		business_name?: string;
		store_phone?: string;
		trade_license?: string;
		nid_number?: string;
		full_address?: string;
		location?: string;
	}>({});

	let isDriver = $derived(auth.user?.role === 'driver' || auth.hasApprovedRole('driver'));
	let isAdminUser = $derived(auth.user?.role === 'super_admin' || auth.user?.role === 'admin');

	let checkingAvailability = $state(false);
	let availabilityTimer: ReturnType<typeof setTimeout> | null = null;

	function checkAvailabilityLive() {
		if (availabilityTimer) clearTimeout(availabilityTimer);
		const phone = form.store_phone.trim();
		const trade = form.trade_license.trim();
		const nid = form.nid_number.trim();
		if (!phone && !trade && !nid) return;

		availabilityTimer = setTimeout(async () => {
			checkingAvailability = true;
			try {
				const params = new URLSearchParams();
				if (phone) params.set('phone', phone);
				if (trade) params.set('trade_license', trade);
				if (nid) params.set('nid', nid);
				const res = await api.get<{
					phone_taken: boolean;
					phone_message?: string;
					trade_license_taken: boolean;
					trade_license_msg?: string;
					nid_taken?: boolean;
				}>(`/restaurants/onboarding/check-availability?${params.toString()}`);

				if (res.success && res.data) {
					if (res.data.nid_taken) {
						fieldErrors.nid_number = t('this_nid_is_already_registered_to_another_approved');
					}
					if (res.data.phone_taken) {
						fieldErrors.store_phone = t('this_phone_number_is_already_registered_to_another');
					}
					if (res.data.trade_license_taken) {
						fieldErrors.trade_license = t('this_trade_license_is_already_registered_to_anothe');
					}
				}
			} catch {
				/* ignore background check error */
			} finally {
				checkingAvailability = false;
			}
		}, 400);
	}

	const DOC_TYPES = $derived.by(() => {
		const c = form.country_code || country.code || 'BD';
		if (c === 'GB') {
			return [
				{ key: 'trade_license', label: 'Company / Food Business Registration (UK)', mandatory: true },
				{ key: 'nid_front', label: 'Director ID / Passport (Front)', mandatory: true },
				{ key: 'nid_back', label: 'Director ID / Driving Licence (Back)', mandatory: true },
				{ key: 'tin_cert', label: 'UTR / HMRC VAT Certificate', mandatory: false },
				{ key: 'store_photo', label: t('store_kitchen_photo'), mandatory: false }
			];
		}
		if (c === 'US') {
			return [
				{ key: 'trade_license', label: 'Business License / Health Permit (US)', mandatory: true },
				{ key: 'nid_front', label: "Owner Driver's License / State ID (Front)", mandatory: true },
				{ key: 'nid_back', label: "Owner Driver's License / State ID (Back)", mandatory: true },
				{ key: 'tin_cert', label: 'IRS EIN Confirmation Letter (CP 575)', mandatory: false },
				{ key: 'store_photo', label: t('store_kitchen_photo'), mandatory: false }
			];
		}
		return [
			{ key: 'trade_license', label: t('trade_license_copy'), mandatory: true },
			{ key: 'nid_front', label: t('nid_front'), mandatory: true },
			{ key: 'nid_back', label: t('nid_back'), mandatory: true },
			{ key: 'tin_cert', label: t('tin_certificate'), mandatory: false },
			{ key: 'store_photo', label: t('store_kitchen_photo'), mandatory: false }
		];
	});

	const docUrl = (key: string): string | undefined => application?.documents?.[key] || undefined;
	const requiredDocs = $derived(DOC_TYPES.filter((d) => d.mandatory));
	const uploadedRequired = $derived(requiredDocs.filter((d) => docUrl(d.key)).length);
	const missingLabels = $derived(requiredDocs.filter((d) => !docUrl(d.key)).map((d) => d.label));
	const lightboxItems = $derived(
		DOC_TYPES.filter((d) => docUrl(d.key)).map((d) => ({ key: d.key, label: d.label, url: docUrl(d.key) as string }))
	);

	const steps = $derived.by((): Step[] => {
		const status = application?.status ?? 'pending';
		const docsDone = missingLabels.length === 0;
		const reviewing = status === 'under_review';
		const approved = status === 'approved';
		const rejected = status === 'rejected';
		const bn = i18n.isBangla;
		return [
			{ id: 'applied', label: t('applied'), state: 'done' },
			{ id: 'documents', label: t('documents'), state: docsDone ? 'done' : 'current' },
			{
				id: 'review',
				label: rejected ? (t('ref_tab_rejected')) : t('review'),
				state: rejected ? 'failed' : approved ? 'done' : reviewing || docsDone ? 'current' : 'todo'
			},
			{ id: 'approved', label: t('ref_tab_approved'), state: approved ? 'done' : 'todo' }
		];
	});

	let form = $state({
		business_name: '',
		business_type: 'restaurant',
		country_code: country.code || 'BD',
		store_phone: '',
		full_address: '',
		postal_code: '',
		state_code: '',
		latitude: null as number | null,
		longitude: null as number | null,
		logo_url: '',
		store_photo_url: '',
		trade_license: '',
		tin_number: '',
		nid_number: '',
		bank_name: '',
		bank_account: '',
		bank_routing: '',
		mfs_provider: '',
		mfs_number: ''
	});

	function formatStorePhone(raw: string, cCode: string): string | null {
		const byCountry = normalizePhoneForCountry(raw, cCode);
		if (byCountry) {
			return byCountry.startsWith('+') ? byCountry : `+88${byCountry}`;
		}
		const fallback = normalizePhone(raw);
		if (!fallback) return null;
		return fallback.startsWith('+') ? fallback : `+88${fallback}`;
	}

	// ── Step validation — only validates the CURRENT step before advancing ──
	function validateStep(step: number): boolean {
		const errors: typeof fieldErrors = {};

		if (step === 1) {
			if (!form.business_name.trim()) {
				errors.business_name = t('enter_business_name');
			}
			const cleanPhone = formatStorePhone(form.store_phone, form.country_code);
			if (!cleanPhone) {
				errors.store_phone = t('enter_a_valid_mobile_number_for_your_country');
			}
		}

		if (step === 2) {
			if (!form.full_address.trim()) {
				errors.full_address = t('enter_store_full_address');
			}
			// Auto-resolve coordinates if missing but address typed!
			if (form.latitude === null || form.longitude === null) {
				if (suggestions.length > 0) {
					form.latitude = suggestions[0].lat;
					form.longitude = suggestions[0].lng;
				} else {
					const matched = matchPresets(form.full_address, i18n.isBangla);
					if (matched.length > 0) {
						form.latitude = matched[0].lat;
						form.longitude = matched[0].lng;
					}
				}
			}
			if (
				form.latitude === null ||
				form.longitude === null ||
				!isValidCoordinate(form.latitude, form.longitude)
			) {
				errors.location = t('select_a_valid_store_location');
			}
		}

		if (Object.keys(errors).length > 0) {
			fieldErrors = errors;
			toast.error(t('please_fill_in_all_required_fields'));
			return false;
		}

		fieldErrors = {};
		return true;
	}

	async function resolveCoordinatesFromAddress() {
		if (form.latitude !== null && form.longitude !== null && isValidCoordinate(form.latitude, form.longitude)) {
			return;
		}
		if (suggestions.length > 0) {
			form.latitude = suggestions[0].lat;
			form.longitude = suggestions[0].lng;
			return;
		}
		const q = form.full_address.trim();
		if (q.length < 2) return;
		const matched = matchPresets(q, i18n.isBangla);
		if (matched.length > 0) {
			form.latitude = matched[0].lat;
			form.longitude = matched[0].lng;
			return;
		}
		try {
			const remote = await searchPlaces(q, i18n.isBangla);
			if (remote.length > 0 && isValidCoordinate(remote[0].lat, remote[0].lng)) {
				form.latitude = remote[0].lat;
				form.longitude = remote[0].lng;
			}
		} catch {
			// ignore geocoder failure; validation will prompt user
		}
	}

	// Back never validates — data is kept in $state and survives step changes
	async function goNextStep() {
		if (currentStep === 2) {
			await resolveCoordinatesFromAddress();
		}
		if (!validateStep(currentStep)) return;
		currentStep = Math.min(currentStep + 1, TOTAL_STEPS);
	}

	function goPrevStep() {
		currentStep = Math.max(currentStep - 1, 1);
	}

	let detectingLocation = $state(false);

	async function detectGpsLocation() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(t('geolocation_is_not_supported'));
			return;
		}
		detectingLocation = true;
		navigator.geolocation.getCurrentPosition(
			async (pos) => {
				const lat = pos.coords.latitude;
				const lng = pos.coords.longitude;
				form.latitude = lat;
				form.longitude = lng;
				try {
					const rev = await userLocation.reverseGeocode(lat, lng);
					if (rev.address && !rev.address.includes(`${lat.toFixed(2)}`)) {
						form.full_address = rev.address;
					} else if (rev.area && !rev.area.includes(`${lat.toFixed(2)}`)) {
						form.full_address = rev.area;
					}
				} catch (e) {
					console.warn('Reverse geocode notice:', e);
				}
				fieldErrors = { ...fieldErrors, full_address: undefined, location: undefined };
				detectingLocation = false;
				toast.success(
					i18n.isBangla
						? `জিপিএস স্থানাঙ্ক লক করা হয়েছে (${lat.toFixed(4)}, ${lng.toFixed(4)})`
						: `GPS locked (${lat.toFixed(4)}, ${lng.toFixed(4)})`
				);
			},
			(err) => {
				detectingLocation = false;
				toast.error(t('please_allow_location_permission'));
			},
			{ enableHighAccuracy: true, timeout: 10000 }
		);
	}

	function onAddressInput() {
		form.latitude = null;
		form.longitude = null;
		fieldErrors = { ...fieldErrors, full_address: undefined, location: undefined };

		if (searchTimer) clearTimeout(searchTimer);
		searchAbort?.abort();

		const q = form.full_address.trim();
		if (q.length < 2) {
			suggestions = [];
			suggOpen = false;
			return;
		}

		// Instant local preset & dictionary match so user sees suggestions immediately!
		const instant = matchPresets(q, i18n.isBangla);
		if (instant.length > 0) {
			suggestions = instant;
			suggOpen = true;
		}

		searchTimer = setTimeout(async () => {
			const ac = new AbortController();
			searchAbort = ac;
			searchingPlaces = true;
			try {
				const items = await searchPlaces(q, i18n.isBangla, ac.signal);
				if (ac.signal.aborted) return;
				suggestions = items;
				suggOpen = items.length > 0;
			} catch {
				/* aborted */
			} finally {
				if (searchAbort === ac) searchingPlaces = false;
			}
		}, 200);
	}

	function pickPreset(preset: typeof AREA_PRESETS[0]) {
		form.full_address = presetText(preset, i18n.isBangla);
		form.latitude = preset.lat;
		form.longitude = preset.lng;
		fieldErrors = { ...fieldErrors, full_address: undefined, location: undefined };
		suggOpen = false;
	}

	function pickSuggestion(sugg: PlaceSuggestion) {
		form.full_address = sugg.display_name;
		form.latitude = sugg.lat;
		form.longitude = sugg.lng;
		fieldErrors = { ...fieldErrors, full_address: undefined, location: undefined };
		suggOpen = false;
	}

	const businessTypes = $derived([
		{ value: 'restaurant', label: t('restaurant') },
		{ value: 'grocery', label: t('grocery') },
		{ value: 'pharmacy', label: t('pharmacy') },
		{ value: 'fashion', label: t('fashion') },
		{ value: 'electronics', label: t('electronics') },
		{ value: 'retail', label: t('retail') },
		{ value: 'cloud_kitchen', label: t('cloud_kitchen') }
	]);

	function getStatusConfig(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'documents_uploaded':
				return { label: t('documents_uploaded'), color: 'bg-blue-100 text-blue-700 border-blue-200', icon: FileText };
			case 'under_review':
				return { label: t('under_review'), color: 'bg-purple-100 text-purple-700 border-purple-200', icon: Clock };
			case 'changes_requested':
				return { label: i18n.isBangla ? 'সংশোধন প্রয়োজন' : 'Changes Requested', color: 'bg-amber-100 text-amber-800 border-amber-300', icon: AlertTriangle };
			case 'approved':
				return { label: t('ref_tab_approved'), color: 'bg-emerald-100 text-emerald-700 border-emerald-200', icon: CheckCircle2 };
			case 'rejected':
				return { label: t('ref_tab_rejected'), color: 'bg-rose-100 text-rose-700 border-rose-200', icon: XCircle };
			default:
				return { label: t('ref_tab_pending'), color: 'bg-amber-100 text-amber-700 border-amber-200', icon: Clock };
		}
	}

	async function loadStatus(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<MerchantApp | null>('/restaurants/onboarding/status');
			if (res.success && res.data) {
				application = res.data;
				pollFailed = false;
				if (application.status === 'approved') {
					auth.refreshProfile().catch(() => {});
				}
			} else {
				application = null;
				pollFailed = false;
			}
		} catch {
			if (application) {
				pollFailed = true;
			}
		} finally {
			if (!silent) loading = false;
		}
	}

	function startReapply() {
		if (application) {
			form.business_name = application.business_name || '';
			form.business_type = application.business_type || 'restaurant';
			form.country_code = application.country_code || country.code || 'BD';
			form.store_phone = application.store_phone || '';
			form.full_address = application.full_address || '';
			form.postal_code = application.postal_code || '';
			form.state_code = application.state_code || '';
			form.latitude = application.latitude ?? null;
			form.longitude = application.longitude ?? null;
			form.logo_url = application.logo_url || '';
			form.store_photo_url = application.store_photo_url || '';
			form.trade_license = application.trade_license || '';
			form.tin_number = application.tin_number || '';
			form.nid_number = application.nid_number || '';
			form.bank_name = application.bank_name || '';
			form.bank_account = application.bank_account || '';
			form.bank_routing = application.bank_routing || '';
			form.mfs_provider = application.mfs_provider || '';
			form.mfs_number = application.mfs_number || '';
		}
		fieldErrors = {};
		currentStep = 1;
		showReapplyForm = true;
	}

	function cancelReapply() {
		showReapplyForm = false;
		currentStep = 1;
		fieldErrors = {};
	}

	async function goToMerchantDashboard() {
		try {
			await auth.refreshProfile();
		} catch (e) {
			console.warn('Failed to refresh profile before navigating to merchant portal', e);
		}
		goto('/merchant');
	}

	async function submitApplication() {
		fieldErrors = {};
		const allErrors: typeof fieldErrors = {};

		await resolveCoordinatesFromAddress();

		if (!form.business_name.trim()) allErrors.business_name = t('enter_business_name');
		const cleanPhone = formatStorePhone(form.store_phone, form.country_code);
		if (!cleanPhone) allErrors.store_phone = t('enter_a_valid_mobile_number');
		if (!form.full_address.trim()) allErrors.full_address = t('enter_store_address');
		if (form.latitude === null || form.longitude === null || !isValidCoordinate(form.latitude, form.longitude)) {
			allErrors.location = t('select_a_valid_location');
		}

		if (cleanPhone || form.trade_license.trim() || form.nid_number.trim()) {
			try {
				const params = new URLSearchParams();
				if (cleanPhone) params.set('phone', cleanPhone);
				if (form.trade_license.trim()) params.set('trade_license', form.trade_license.trim());
				if (form.nid_number.trim()) params.set('nid', form.nid_number.trim());
				const checkRes = await api.get<{
					phone_taken: boolean;
					trade_license_taken: boolean;
					nid_taken?: boolean;
				}>(`/restaurants/onboarding/check-availability?${params.toString()}`);
				if (checkRes.success && checkRes.data) {
					if (checkRes.data.nid_taken) allErrors.nid_number = t('this_nid_is_already_registered');
					if (checkRes.data.phone_taken) allErrors.store_phone = t('this_phone_is_already_registered');
					if (checkRes.data.trade_license_taken) allErrors.trade_license = t('this_trade_license_is_already_registered');
				}
			} catch {
				/* ignore and let backend validate */
			}
		}

		if (Object.keys(allErrors).length > 0) {
			fieldErrors = allErrors;
			// Jump to the step that has the first error
			if (allErrors.business_name || allErrors.store_phone) {
				currentStep = 1;
			} else if (allErrors.full_address || allErrors.location) {
				currentStep = 2;
			} else if (allErrors.nid_number || allErrors.trade_license) {
				currentStep = 3;
			}
			toast.error(t('please_correct_the_highlighted_errors'));
			return;
		}

		submitting = true;
		try {
			const payload = {
				...form,
				store_phone: cleanPhone || form.store_phone.trim(),
				full_address: form.full_address.trim(),
				postal_code: form.postal_code.trim(),
				state_code: form.state_code.trim()
			};
			const isEditing = Boolean(application && application.status !== 'approved');
			const res = isEditing
				? await api.patch<MerchantApp>('/restaurants/onboarding', payload)
				: await api.post<MerchantApp>('/restaurants/onboarding', payload);
			if (res.success && res.data) {
				toast.success(
					isEditing
						? (i18n.isBangla ? 'আবেদনের তথ্য আপডেট করা হয়েছে' : 'Application details updated')
						: t('application_submitted')
				);
				application = res.data;
				showReapplyForm = false;
				currentStep = 1;
			} else {
				toast.error(formatApiError(res.error || res.message, t('failed_to_submit_application')));
			}
		} catch (err) {
			toast.error(formatApiError(err, t('server_error')));
		} finally {
			submitting = false;
		}
	}

	async function submitForReview() {
		if (submittingReview) return;
		submittingReview = true;
		try {
			const res = await api.post<MerchantApp>('/restaurants/onboarding/submit', {});
			if (res.success && res.data) {
				application = res.data;
				toast.success(t('application_submitted_for_review'));
			} else {
				toast.error(formatApiError(res.error || res.message, t('could_not_submit')));
			}
		} catch (err) {
			if (err instanceof ApiError && err.code === 'documents_missing') {
				toast.error(t('upload_every_required_document_first'));
				await loadStatus(true);
			} else {
				toast.error(formatApiError(err, t('server_error')));
			}
		} finally {
			submittingReview = false;
		}
	}

	function handleVisibility() {
		if (typeof document !== 'undefined' && !document.hidden) {
			loadStatus(true);
		}
	}

	onMount(() => {
		if (!auth.isLoggedIn) {
			goto('/merchant/register');
			return;
		}
		loadStatus();
		pollTimer = setInterval(() => {
			if (typeof document !== 'undefined' && !document.hidden) {
				loadStatus(true);
			}
		}, 30000);
		if (typeof document !== 'undefined') {
			document.addEventListener('visibilitychange', handleVisibility);
		}
	});

	onDestroy(() => {
		uploader.dispose();
		if (availabilityTimer) { clearTimeout(availabilityTimer); availabilityTimer = null; }
		if (pollTimer) { clearInterval(pollTimer); pollTimer = null; }
		if (searchTimer) { clearTimeout(searchTimer); searchTimer = null; }
		searchAbort?.abort();
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', handleVisibility);
		}
	});
</script>

<svelte:head>
	<title>{t('merchant_onboarding')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight">
				{t('merchant_onboarding_verification')}
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{t('complete_business_registration_and_kyb_verificatio')}
			</p>
		</div>
		<Button
			variant="outline"
			size="sm"
			onclick={() => loadStatus(false)}
			disabled={loading}
			class="rounded-xl text-xs font-bold border-slate-200 cursor-pointer self-start sm:self-auto"
		>
			<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
			{t('refresh')}
		</Button>
	</div>

	<!-- Offline notice -->
	{#if pollFailed && application}
		<div class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between gap-3" role="status" aria-live="polite">
			<div class="flex items-center gap-2 text-xs text-amber-800">
				<ShieldAlert class="w-4 h-4 text-amber-600 shrink-0" />
				<span>{t('connection_lost_showing_last_known_status')}</span>
			</div>
			<Button variant="outline" size="sm" onclick={() => loadStatus(true)} class="h-7 px-2.5 text-[11px] rounded-lg border-amber-300 text-amber-900 hover:bg-amber-100 cursor-pointer">
				{t('pm_retry')}
			</Button>
		</div>
	{/if}

	{#if isDriver && !application}
		<!-- Helpful multi-role notice for existing Riders applying for Merchant -->
		<div class="p-4 rounded-2xl bg-sky-50 border border-sky-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs text-sky-900">
			<div class="space-y-1">
				<p class="font-extrabold">
					{i18n.isBangla
						? 'রাইডার অ্যাকাউন্ট থেকেই মার্চেন্ট হিসেবে আবেদন করছেন'
						: 'Applying for Merchant from your Rider account'}
				</p>
				<p class="text-sky-700 leading-relaxed">
					{i18n.isBangla
						? 'অনুমোদিত হলে একই অ্যাকাউন্টে রাইডার ও মার্চেন্ট উভয় রোলই ব্যবহার করতে পারবেন।'
						: "Once approved, you'll hold both Rider & Merchant roles on this account and can switch portals anytime."}
				</p>
			</div>
			<a
				href="/merchant/register"
				class="px-3.5 py-2 rounded-xl bg-white border border-sky-200 hover:border-sky-300 text-sky-800 font-bold shrink-0 text-center transition-colors"
			>
				{i18n.isBangla ? 'আলাদা নাম্বারে আবেদন করুন' : 'Use a separate phone'}
			</a>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-20" role="status">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>

	{:else if application && !showReapplyForm}
		{@const sc = getStatusConfig(application.status)}
		{@const ScIcon = sc.icon}

		<div class="space-y-5">
			<!-- Status Hero -->
			<section class="relative overflow-hidden rounded-3xl border border-slate-200 bg-white p-5 shadow-xs sm:p-7">
				<div class="pointer-events-none absolute -right-16 -top-16 h-52 w-52 rounded-full bg-[#5B4DFF]/10 blur-3xl"></div>
				<div class="relative flex flex-wrap items-start justify-between gap-3">
					<div class="flex min-w-0 items-center gap-3.5">
						<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-500 text-white shadow-lg shadow-[#5B4DFF]/25">
							<Building2 class="h-6 w-6" />
						</span>
						<div class="min-w-0">
							<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{t('your_application')}</p>
							<h2 class="truncate text-xl font-black text-slate-900">{application.business_name}</h2>
							<p class="text-xs capitalize text-slate-500">
								{application.business_type} · {new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-2 flex-wrap">
						<Badge class="{sc.color} flex items-center gap-1.5 px-3 py-1 text-xs font-bold">
							<ScIcon class="h-3.5 w-3.5" />
							<span>{sc.label}</span>
						</Badge>
						{#if application.status !== 'approved'}
							<Button variant="outline" size="sm" onclick={startReapply} class="h-8 px-3 rounded-xl text-xs font-bold border-slate-200 hover:border-[#5B4DFF]/40 hover:text-[#5B4DFF] gap-1.5 cursor-pointer">
								<Pencil class="w-3.5 h-3.5" />
								<span>{i18n.isBangla ? 'তথ্য এডিট করুন' : 'Edit Details'}</span>
							</Button>
						{/if}
					</div>
				</div>
				<div class="relative mt-7">
					<OnboardingStepper {steps} ariaLabel={t('onboarding_progress')} />
				</div>
			</section>

			{#if application.status === 'approved'}
				<div class="p-5 rounded-2xl bg-gradient-to-r from-emerald-50 via-teal-50 to-emerald-50 border border-emerald-300 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="status" aria-live="polite">
					<div class="space-y-1">
						<div class="flex items-center gap-2 text-emerald-800 font-black text-base">
							<CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0" />
							<span>{t('congratulations_your_merchant_application_is_appro')}</span>
						</div>
						<p class="text-xs text-emerald-700 leading-relaxed">
							{t('your_business_is_ready_open_your_merchant_portal_t')}
						</p>
					</div>
					<Button onclick={goToMerchantDashboard} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs h-10 px-5 rounded-xl shadow-md shadow-emerald-500/20 shrink-0 gap-2 cursor-pointer">
						<span>{t('go_to_merchant_portal')}</span>
						<ArrowRight class="w-4 h-4" />
					</Button>
				</div>
			{/if}

			{#if application.status === 'changes_requested'}
				<div class="p-5 rounded-2xl bg-amber-50 border border-amber-300 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="alert" aria-live="polite">
					<div class="flex items-start gap-3">
						<AlertTriangle class="w-5 h-5 text-amber-600 mt-0.5 shrink-0" />
						<div>
							<h3 class="text-sm font-black text-amber-900">
								{i18n.isBangla ? 'সংশোধন প্রয়োজন' : 'Action Needed: Please Update Your Application'}
							</h3>
							{#if application.correction_note}
								<p class="text-xs font-semibold text-amber-800 mt-1 bg-white/80 p-2.5 rounded-lg border border-amber-200">
									{application.correction_note}
								</p>
							{/if}
						</div>
					</div>
					<Button onclick={startReapply} class="bg-amber-600 hover:bg-amber-700 text-white font-bold text-xs h-10 px-4 rounded-xl shadow-md shadow-amber-500/20 shrink-0 gap-1.5 cursor-pointer">
						<Pencil class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'এডিট ও রিসাবমিট' : 'Edit & Resubmit'}</span>
					</Button>
				</div>
			{/if}

			{#if application.status === 'rejected'}
				<div class="p-5 rounded-2xl bg-rose-50 border border-rose-300 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="alert" aria-live="assertive">
					<div class="flex items-start gap-3">
						<AlertTriangle class="w-5 h-5 text-rose-600 mt-0.5 shrink-0" />
						<div>
							<h3 class="text-sm font-black text-rose-900">{t('application_rejected_101')}</h3>
							{#if application.rejection_reason}
								<p class="text-xs font-semibold text-rose-700 mt-1 bg-white/70 p-2.5 rounded-lg border border-rose-200">
									<span class="font-bold text-rose-900">{t('reason')}</span>
									{application.rejection_reason}
								</p>
							{/if}
							<p class="text-xs text-rose-600 mt-2">{t('update_your_details_and_resubmit')}</p>
						</div>
					</div>
					<Button onclick={startReapply} class="bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs h-10 px-4 rounded-xl shadow-md shadow-rose-500/20 shrink-0 cursor-pointer">
						{t('reapply')}
					</Button>
				</div>
			{/if}

			<SubmitReviewBar
				status={application.status}
				uploaded={uploadedRequired}
				total={requiredDocs.length}
				{missingLabels}
				submitting={submittingReview}
				onSubmit={submitForReview}
			/>

			<!-- Documents upload -->
			<section class="rounded-3xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6">
				<div class="mb-4">
					<h3 class="flex items-center gap-2 text-base font-black text-slate-900">
						<Upload class="h-4 w-4 text-[#5B4DFF]" />
						{t('kyb_verification_documents')}
					</h3>
					<p class="mt-0.5 text-xs text-slate-500">
						{t('use_clear_photos_items_marked_are_required')}
					</p>
				</div>
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each DOC_TYPES as doc (doc.key)}
						<DocumentCard
							label={doc.label}
							mandatory={doc.mandatory}
							url={docUrl(doc.key)}
							previewUrl={uploader.previews[doc.key]}
							uploading={uploader.uploading === doc.key}
							error={uploader.errors[doc.key]}
							retryable={uploader.retryable[doc.key]}
							canUpload={application.status !== 'approved'}
							busy={uploader.uploading !== null}
							onFile={(file) => uploader.upload(doc.key, file)}
							onRetry={() => uploader.retry(doc.key)}
							onView={() => (lightboxIndex = lightboxItems.findIndex((i) => i.key === doc.key))}
						/>
					{/each}
				</div>
			</section>

			<!-- Business details summary -->
			<section class="rounded-3xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6">
				<h3 class="mb-3 text-base font-black text-slate-900">{t('business_details')}</h3>
				<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{t('business_name')}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 truncate">{application.business_name}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{t('business_type')}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 capitalize">{application.business_type}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{t('store_phone')}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 font-mono truncate">{application.store_phone || '—'}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5 md:col-span-2">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{t('store_address')}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 truncate">
							{application.full_address || '—'}
							{#if application.latitude && application.longitude}
								<span class="text-xs font-mono font-normal text-slate-500 ml-1">({application.latitude.toFixed(4)}, {application.longitude.toFixed(4)})</span>
							{/if}
						</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{t('submitted')}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5">{new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}</p>
					</div>
				</div>
			</section>
		</div>

		<ImageLightbox
			items={lightboxItems}
			index={lightboxIndex !== null && lightboxIndex >= 0 ? lightboxIndex : null}
			onClose={() => (lightboxIndex = null)}
			onIndexChange={(i) => (lightboxIndex = i)}
		/>

	{:else}
		<!-- ══════════════════════════════════════
		     MULTI-STEP APPLICATION WIZARD
		══════════════════════════════════════ -->
		<div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">

			<!-- Wizard Header -->
			<div class="flex items-center justify-between gap-3 px-6 pt-5 pb-4 border-b border-slate-100">
				<div>
					<h2 class="text-base font-bold text-slate-900">
						{showReapplyForm
							? (t('submit_new_application'))
							: (t('new_merchant_application'))}
					</h2>
					<p class="text-xs text-slate-400 mt-0.5">
						{t('fill_in_steps_go_back_any_time_without_losing_your')}
					</p>
				</div>
				{#if showReapplyForm}
					<Button type="button" variant="ghost" size="sm" onclick={cancelReapply} class="text-xs text-slate-500 hover:text-slate-800 cursor-pointer shrink-0">
						{t('back_to_status')}
					</Button>
				{/if}
			</div>

			<!-- Step Progress Bar -->
			<div class="px-6 py-4 bg-slate-50/60 border-b border-slate-100">
				<div class="flex items-center">
					{#each stepMeta as step, idx}
						{@const StepIcon = step.icon}
						{@const isActive = currentStep === step.n}
						{@const isDone = currentStep > step.n}
						<div class="flex items-center {idx < stepMeta.length - 1 ? 'flex-1' : ''}">
							<button
								type="button"
								onclick={() => { if (isDone) currentStep = step.n; }}
								disabled={!isDone}
								title={isDone ? (t('go_back_to_this_step')) : undefined}
								class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs font-semibold transition-all whitespace-nowrap
									{isActive ? 'bg-[#5B4DFF] text-white shadow-sm' : ''}
									{isDone ? 'bg-emerald-50 text-emerald-700 border border-emerald-200 cursor-pointer hover:bg-emerald-100' : ''}
									{!isActive && !isDone ? 'text-slate-400 cursor-default' : ''}"
								aria-current={isActive ? 'step' : undefined}
							>
								{#if isDone}
									<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
								{:else}
									<div class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0
										{isActive ? 'border-white/70 bg-white/20' : 'border-slate-300'}">
										<span class="text-[9px] font-black leading-none">{step.n}</span>
									</div>
								{/if}
								<span class="hidden sm:inline">{step.label}</span>
							</button>
							{#if idx < stepMeta.length - 1}
								<div class="flex-1 h-px mx-1.5 {isDone ? 'bg-emerald-300' : 'bg-slate-200'}"></div>
							{/if}
						</div>
					{/each}
				</div>
				<p class="text-[11px] text-slate-500 mt-2.5 font-medium">
					{t('step')} {currentStep} / {TOTAL_STEPS} —
					<span class="text-[#5B4DFF] font-bold">{stepMeta[currentStep - 1].label}</span>
					<span class="text-slate-400"> · {stepMeta[currentStep - 1].sublabel}</span>
				</p>
			</div>

			<!-- Admin notice -->
			{#if isAdminUser}
				<div class="mx-6 mt-4 p-3.5 rounded-xl bg-violet-50/80 border border-violet-200 flex items-center gap-3 text-xs text-[#5B4DFF]">
					<Building2 class="w-4 h-4 shrink-0" />
					<span>
						<span class="font-bold">{t('platform_admin_mode')}</span>
						<span class="ml-1 text-slate-600">{t('applying_as_administrator_full_admin_privileges_re')}</span>
					</span>
				</div>
			{/if}

			<!-- Step Content -->
			<div class="p-6 min-h-[300px]">

				{#if currentStep === 1}
					<!-- ── Step 1: Business Info ── -->
					<div class="space-y-5">
						<div>
							<label for="merchant-country" class="block text-xs font-bold text-slate-700 mb-1.5">
								{i18n.isBangla ? 'ব্যবসার দেশ ও মুদ্রা' : 'Operating Country & Market'}
							</label>
							<select
								id="merchant-country"
								bind:value={form.country_code}
								onchange={() => country.select(form.country_code)}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none bg-white"
							>
								<option value="BD">BD · Bangladesh (BDT · ৳)</option>
								<option value="GB">UK · United Kingdom (GBP · £)</option>
								<option value="US">US · United States (USD · $)</option>
							</select>
						</div>

						<div>
							<label for="merchant-biz-name" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('business_name_102')}
							</label>
							<input
								id="merchant-biz-name"
								type="text"
								bind:value={form.business_name}
								oninput={() => (fieldErrors = { ...fieldErrors, business_name: undefined })}
								placeholder={form.country_code === 'GB' ? 'e.g. Soho Burger Kitchen London' : form.country_code === 'US' ? 'e.g. Brooklyn Tacos NYC' : t('eg_kacchi_bhai_dhanmondi')}
								class="w-full px-3.5 py-2.5 rounded-xl border text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none {fieldErrors.business_name ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
							/>
							{#if fieldErrors.business_name}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.business_name}</p>
							{/if}
						</div>

						<div>
							<label for="merchant-biz-type" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('business_type_103')}
							</label>
							<select
								id="merchant-biz-type"
								bind:value={form.business_type}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none bg-white"
							>
								{#each businessTypes as bt}
									<option value={bt.value}>{bt.label}</option>
								{/each}
							</select>
						</div>

						<div>
							<label for="merchant-store-phone" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('store_mobile_number_for_orders_riders')}
							</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
								<input
									id="merchant-store-phone"
									type="tel"
									bind:value={form.store_phone}
									oninput={() => { fieldErrors = { ...fieldErrors, store_phone: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? '+44 7123 456789' : form.country_code === 'US' ? '+1 (202) 555-0123' : '01XXXXXXXXX'}
									class="w-full pl-9 pr-3 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-mono {fieldErrors.store_phone ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
								/>
							</div>
							{#if fieldErrors.store_phone}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.store_phone}</p>
							{:else}
								<p class="text-[10px] text-slate-500 mt-1">
									{form.country_code === 'GB'
										? 'UK mobile or business number (e.g. 07123456789 or +447123456789)'
										: form.country_code === 'US'
											? 'US phone number (e.g. (202) 555-0123 or +12025550123)'
											: t('11digit_bangladeshi_mobile_number_eg_017xxxxxxxx')}
								</p>
							{/if}
						</div>
					</div>

				{:else if currentStep === 2}
					<!-- ── Step 2: Location ── -->
					<div class="space-y-4">
						<div class="relative">
							<div class="flex items-center justify-between mb-1.5">
								<label for="merchant-full-address" class="block text-xs font-bold text-slate-700">
									{t('store_full_address_map_location')}
								</label>
								<button
									type="button"
									onclick={detectGpsLocation}
									disabled={detectingLocation}
									class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] hover:bg-[#5B4DFF]/20 text-xs font-bold transition-all cursor-pointer"
								>
									<Crosshair class="w-3.5 h-3.5 {detectingLocation ? 'animate-spin' : ''}" />
									<span>{detectingLocation ? (t('detecting')) : (t('autodetect_gps'))}</span>
								</button>
							</div>
							<div class="relative">
								<div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-slate-400">
									{#if searchingPlaces}
										<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
									{:else}
										<Search class="w-4 h-4" />
									{/if}
								</div>
								<input
									id="merchant-full-address"
									type="text"
									bind:value={form.full_address}
									oninput={onAddressInput}
									onfocus={() => { if (suggestions.length > 0) suggOpen = true; }}
									placeholder={t('type_address_eg_domar_nilphamari_or_london')}
									class="w-full pl-9 pr-3 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] {fieldErrors.full_address ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
								/>
							</div>
							{#if fieldErrors.full_address}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.full_address}</p>
							{/if}

							{#if suggOpen && suggestions.length > 0}
								<div class="absolute z-30 top-full left-0 right-0 mt-1 bg-white border border-slate-200 rounded-xl shadow-xl max-h-64 overflow-y-auto divide-y divide-slate-100 ring-1 ring-black/5">
									<div class="px-3 py-1.5 bg-slate-50 text-[10px] font-bold text-slate-500 uppercase tracking-wider flex items-center justify-between">
										<span>{t('suggested_locations_click_to_select')}</span>
										<span class="text-[#5B4DFF]">{suggestions.length} {t('found')}</span>
									</div>
									{#each suggestions as sugg}
										<button type="button" onclick={() => pickSuggestion(sugg)} class="w-full text-left px-3.5 py-2.5 hover:bg-violet-50/80 flex items-start gap-2.5 transition-colors cursor-pointer group">
											<MapPin class="w-4 h-4 text-[#5B4DFF] group-hover:scale-110 shrink-0 mt-0.5 transition-transform" />
											<div class="min-w-0">
												<p class="text-xs font-semibold text-slate-800 leading-snug group-hover:text-[#5B4DFF]">{sugg.display_name}</p>
												<p class="text-[10px] text-slate-400 font-mono mt-0.5">Lat: {sugg.lat.toFixed(4)}, Lng: {sugg.lng.toFixed(4)}</p>
											</div>
										</button>
									{/each}
								</div>
							{/if}
						</div>

						{#if form.country_code === 'GB' || form.country_code === 'US'}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label for="merchant-postal-code" class="block text-xs font-bold text-slate-700 mb-1.5">
										{form.country_code === 'GB' ? 'Postcode' : 'ZIP Code'}
									</label>
									<input
										id="merchant-postal-code"
										type="text"
										bind:value={form.postal_code}
										placeholder={form.country_code === 'GB' ? 'SW1A 1AA' : '10001'}
										class="w-full px-3.5 py-2 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono"
									/>
								</div>
								{#if form.country_code === 'US'}
									<div>
										<label for="merchant-state-code" class="block text-xs font-bold text-slate-700 mb-1.5">
											State
										</label>
										<input
											id="merchant-state-code"
											type="text"
											bind:value={form.state_code}
											placeholder="NY"
											class="w-full px-3.5 py-2 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white uppercase"
										/>
									</div>
								{/if}
							</div>
						{/if}

						<div class="space-y-2">
							<span class="text-[10px] font-bold text-slate-500 uppercase tracking-wide">{t('quick_select_popular_area')}</span>
							<div class="flex flex-wrap gap-1.5">
								{#each AREA_PRESETS as preset}
									<button
										type="button"
										onclick={() => pickPreset(preset)}
										class="px-2.5 py-1 rounded-lg text-xs font-semibold border transition-all cursor-pointer {form.latitude === preset.lat && form.longitude === preset.lng
											? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
											: 'bg-white text-slate-700 border-slate-200 hover:border-[#5B4DFF]/50 hover:bg-slate-50'}"
									>
										{presetText(preset, i18n.isBangla)}
									</button>
								{/each}
							</div>
						</div>

						{#if form.latitude !== null && form.longitude !== null && isValidCoordinate(form.latitude, form.longitude)}
							<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 flex items-center justify-between text-xs text-emerald-800">
								<div class="flex items-center gap-2">
									<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
									<span class="font-bold">{t('location_verified')}:</span>
									<span class="font-mono text-[11px]">Lat: {form.latitude.toFixed(6)}, Lng: {form.longitude.toFixed(6)}</span>
								</div>
								<Badge variant="outline" class="bg-emerald-100 text-emerald-800 border-emerald-300 text-[10px] font-bold">{t('verified_location')}</Badge>
							</div>
						{:else}
							<div class="p-3 rounded-xl border {fieldErrors.location ? 'bg-rose-50 border-rose-300 text-rose-800' : 'bg-amber-50/60 border-amber-200 text-amber-800'} text-xs flex items-center gap-2">
								<AlertTriangle class="w-4 h-4 {fieldErrors.location ? 'text-rose-600' : 'text-amber-600'} shrink-0" />
								<span>{fieldErrors.location || (t('type_address_to_pick_from_suggestions_or_use_gps_b'))}</span>
							</div>
						{/if}
					</div>

				{:else if currentStep === 3}
					<!-- ── Step 3: Business Documents ── -->
					<div class="space-y-5">
						<p class="text-xs text-slate-500 leading-relaxed p-3.5 bg-slate-50 rounded-xl border border-slate-200">
							{t('these_fields_are_optional_but_speed_up_approval_do')}
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label for="form-trade-license" class="block text-xs font-bold text-slate-700 mb-1.5">
									{form.country_code === 'GB' ? 'Company / Food Registration No.' : form.country_code === 'US' ? 'Business License / Health Permit No.' : t('trade_license_number')}
								</label>
								<input
									id="form-trade-license"
									type="text"
									bind:value={form.trade_license}
									oninput={() => { fieldErrors = { ...fieldErrors, trade_license: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? 'UK-CO-12345678' : form.country_code === 'US' ? 'NYC-FD-987654' : 'TRAD/DNCC/12345/2026'}
									class="w-full px-3.5 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white {fieldErrors.trade_license ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200'}"
								/>
								{#if fieldErrors.trade_license}
									<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.trade_license}</p>
								{/if}
							</div>
							<div>
								<label for="form-tin-number" class="block text-xs font-bold text-slate-700 mb-1.5">
									{form.country_code === 'GB' ? 'UTR / VAT Number' : form.country_code === 'US' ? 'EIN (Federal Tax ID)' : t('tin_number')}
								</label>
								<input
									id="form-tin-number"
									type="text"
									bind:value={form.tin_number}
									placeholder={form.country_code === 'GB' ? 'GB123456789' : form.country_code === 'US' ? '12-3456789' : '123456789012'}
									class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white"
								/>
							</div>
							<div class="sm:col-span-2">
								<label for="form-nid-number" class="block text-xs font-bold text-slate-700 mb-1.5">
									{form.country_code === 'GB' ? 'Owner Passport / Driving Licence No.' : form.country_code === 'US' ? "Owner Driver's License / State ID No." : t('owner_nid_number')}
								</label>
								<input
									id="form-nid-number"
									type="text"
									bind:value={form.nid_number}
									oninput={() => { fieldErrors = { ...fieldErrors, nid_number: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? 'Passport / Licence ID' : form.country_code === 'US' ? 'State ID / DL Number' : t('10_or_17_digit_nid_number')}
									class="w-full px-3.5 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white {fieldErrors.nid_number ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200'}"
								/>
								{#if fieldErrors.nid_number}
									<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.nid_number}</p>
								{/if}
							</div>
						</div>
					</div>

				{:else if currentStep === 4}
					<!-- ── Step 4: Payout / Banking ── -->
					<div class="space-y-6">
						<div class="space-y-3">
							<div class="flex items-center gap-2 text-xs font-bold text-slate-700">
								<CreditCard class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('bank_account_information')}</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label for="form-bank-name" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{t('bank_name')}</label>
									<input id="form-bank-name" type="text" bind:value={form.bank_name} placeholder="City Bank, BRAC Bank"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white" />
								</div>
								<div>
									<label for="form-bank-account" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{t('paymentMethods.accountNumber')}</label>
									<input id="form-bank-account" type="text" bind:value={form.bank_account} placeholder="1234567890"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
								<div class="sm:col-span-2">
									<label for="form-bank-routing" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{t('routing_number')}</label>
									<input id="form-bank-routing" type="text" bind:value={form.bank_routing} placeholder="225272635"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
							</div>
						</div>

						<div class="space-y-3">
							<div class="flex items-center gap-2 text-xs font-bold text-slate-700">
								<Smartphone class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('mobile_financial_services_mfs')}</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label for="form-mfs-provider" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{t('mfs_provider')}</label>
									<select id="form-mfs-provider" bind:value={form.mfs_provider}
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white">
										<option value="">{t('common.selectProvider')}</option>
										<option value="bkash">বিকাশ (bKash)</option>
										<option value="nagad">নগদ (Nagad)</option>
										<option value="rocket">রকেট (Rocket)</option>
									</select>
								</div>
								<div>
									<label for="form-mfs-number" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{t('mfs_mobile_number')}</label>
									<input id="form-mfs-number" type="text" bind:value={form.mfs_number} placeholder="01XXXXXXXXX"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
							</div>
						</div>

						<!-- Pre-submit summary -->
						<div class="p-4 bg-slate-50 rounded-xl border border-slate-200 space-y-2">
							<p class="text-[11px] font-bold text-slate-600 uppercase tracking-wide">{t('summary_before_submission')}</p>
							<div class="grid grid-cols-2 gap-x-4 gap-y-1.5 text-xs">
								<div class="text-slate-500">{t('business')}</div>
								<div class="font-semibold text-slate-900 truncate">{form.business_name || '—'}</div>
								<div class="text-slate-500">{t('admin_col_type')}</div>
								<div class="font-semibold text-slate-900 capitalize">{form.business_type}</div>
								<div class="text-slate-500">{t('phone_51')}</div>
								<div class="font-mono text-slate-900">{form.store_phone || '—'}</div>
								<div class="text-slate-500">{t('address_104')}</div>
								<div class="text-slate-900 truncate">{form.full_address || '—'}</div>
							</div>
						</div>
					</div>
				{/if}

			</div>

			<!-- Step Navigation Footer -->
			<div class="flex items-center justify-between gap-3 px-6 py-4 border-t border-slate-100 bg-slate-50/40">
				{#if currentStep > 1}
					<Button
						type="button"
						variant="outline"
						onclick={goPrevStep}
						class="h-10 px-4 rounded-xl border-slate-200 text-slate-700 text-xs font-semibold gap-1.5 cursor-pointer hover:bg-slate-100"
					>
						<ArrowLeft class="w-3.5 h-3.5" />
						{t('back')}
					</Button>
				{:else}
					<div></div>
				{/if}

				{#if currentStep < TOTAL_STEPS}
					<Button
						type="button"
						onclick={goNextStep}
						class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white text-xs font-bold gap-1.5 cursor-pointer shadow-xs"
					>
						{t('next_step')}
						<ChevronRight class="w-3.5 h-3.5" />
					</Button>
				{:else}
					<Button
						type="button"
						onclick={() => (showApplyConfirm = true)}
						disabled={submitting}
						class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white text-xs font-bold gap-1.5 cursor-pointer shadow-xs"
					>
						{#if submitting}
							<div class="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
						{/if}
						{t('submit_application')}
					</Button>
				{/if}
			</div>

		</div>
	{/if}
</div>

<ConfirmSubmitModal
	open={showApplyConfirm}
	title={t('submit_your_application')}
	description={t('your_restaurant_details_will_go_to_the_admin_team')}
	loading={submitting}
	onConfirm={() => { showApplyConfirm = false; submitApplication(); }}
	onCancel={() => (showApplyConfirm = false)}
/>
