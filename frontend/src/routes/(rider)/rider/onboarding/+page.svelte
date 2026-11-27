<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, formatApiError, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { normalizePhoneForCountry } from '$lib/auth/phone';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import DocumentCard from '$lib/components/onboarding/DocumentCard.svelte';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import OnboardingStepper, { type Step } from '$lib/components/onboarding/OnboardingStepper.svelte';
	import SubmitReviewBar from '$lib/components/onboarding/SubmitReviewBar.svelte';
	import ConfirmSubmitModal from '$lib/components/onboarding/ConfirmSubmitModal.svelte';
	import { DocUploader } from '$lib/onboarding/doc-uploader.svelte';
	import {
		FileCheck,
		Upload,
		CheckCircle2,
		Clock,
		XCircle,
		Bike,
		Car,
		Truck,
		Camera,
		CreditCard,
		Shield,
		AlertTriangle,
		RefreshCw,
		ExternalLink,
		ArrowRight,
		ShieldAlert,
		Pencil
	} from 'lucide-svelte';

	interface CityOption {
		id: string;
		name: string;
	}

	interface OnboardingApp {
		id: string;
		status: string;
		city_id?: string;
		city?: { id: string; name: string };
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_front_url?: string;
		nid_back_url?: string;
		license_url?: string;
		vehicle_photo_url?: string;
		selfie_url?: string;
		missing?: string[];
		rejection_reason?: string;
		correction_note?: string;
		reviewed_at?: string;
		created_at: string;
	}

	interface ExistingDriver {
		id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		is_verified: boolean;
		nid_verified?: boolean;
		created_at: string;
	}

	type DocKey = 'nid_front' | 'nid_back' | 'license' | 'vehicle_photo' | 'selfie';

	const VEHICLE_TYPES = $derived([
		{ value: 'motorcycle', label: t('motorcycle'), icon: Bike },
		{ value: 'bicycle', label: t('bicycle'), icon: Bike },
		{ value: 'ev_bike', label: t('ev_bike'), icon: Bike },
		{ value: 'car', label: t('car'), icon: Car },
		{ value: 'ev_car', label: t('ev_car'), icon: Car },
		{ value: 'van', label: t('van'), icon: Truck },
		{ value: 'truck', label: t('truck'), icon: Truck }
	]);

	const DOC_TYPES = $derived<{ key: DocKey; label: string; icon: typeof CreditCard }[]>([
		{ key: 'nid_front', label: t('nid_front'), icon: CreditCard },
		{ key: 'nid_back', label: t('nid_back'), icon: CreditCard },
		{ key: 'license', label: t('driving_license'), icon: FileCheck },
		{ key: 'vehicle_photo', label: t('vehicle_photo'), icon: Camera },
		{ key: 'selfie', label: t('verification_selfie'), icon: Camera }
	]);

	let application = $state<OnboardingApp | null>(null);
	let existingDriver = $state<ExistingDriver | null>(null);
	let cities = $state<CityOption[]>([]);
	let loading = $state(true);
	let submitting = $state(false);
	let showReapplyForm = $state(false);
	let pollFailed = $state(false);
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	let cityId = $state('');
	let vehicleType = $state('motorcycle');
	let vehicleNumber = $state('');
	let licenseNumber = $state('');
	let licenseExpiry = $state('');
	let nidNumber = $state('');

	let submittingReview = $state(false);
	let showApplyConfirm = $state(false);
	let lightboxIndex = $state<number | null>(null);
	let checkingNid = $state(false);
	let nidCheckTimer: ReturnType<typeof setTimeout> | null = null;

	// ── Wizard state ───────────────────────────────────────────────────
	let wizardStep = $state(1); // 1=Vehicle, 2=Identity, 3=Review & Submit

	function goNextStep() {
		if (wizardStep === 1) {
			const errs: Partial<Record<FormField, string>> = {};
			if (!VEHICLE_TYPES.some((v) => v.value === vehicleType)) {
				errs.vehicleType = serverFieldError('invalid_vehicle_type')!.message;
			}
			if (vehicleType !== 'bicycle' && vehicleNumber.trim() === '') {
				errs.vehicleNumber = serverFieldError('invalid_vehicle_number')!.message;
			}
			if (Object.keys(errs).length) { fieldErrors = errs; return; }
			fieldErrors = {};
			wizardStep = 2;
			return;
		}
		if (wizardStep === 2) {
			const errs: Partial<Record<FormField, string>> = {};
			const nidRaw = toAsciiDigits(nidNumber).replace(/[\s-]/g, '').trim();
			const isBdMarket = country.isBd && !(auth.user?.phone?.startsWith('+44') || auth.user?.phone?.startsWith('+1'));
			if (nidRaw !== '') {
				if (isBdMarket && !/^(\d{10}|\d{13}|\d{17})$/.test(nidRaw)) {
					errs.nid = serverFieldError('invalid_nid')!.message;
				} else if (!isBdMarket && !/^[A-Za-z0-9]{6,30}$/.test(nidRaw)) {
					errs.nid = 'Driving Licence / Passport / ID number must be 6–30 letters/digits';
				}
			}
			const expiry = licenseExpiry.trim();
			if (expiry !== '') {
				if (!/^\d{4}-\d{2}-\d{2}$/.test(expiry)) {
					errs.licenseExpiry = serverFieldError('invalid_license_expiry')!.message;
				} else if (expiry < localIsoDate()) {
					errs.licenseExpiry = serverFieldError('license_expired')!.message;
				}
			}
			if (fieldErrors.nid) errs.nid = fieldErrors.nid;
			if (Object.keys(errs).length) { fieldErrors = errs; return; }
			fieldErrors = {};
			wizardStep = 3;
			return;
		}
	}

	function startReapplyAtStep(step: number = 1) {
		if (application) {
			vehicleType = application.vehicle_type || 'motorcycle';
			vehicleNumber = application.vehicle_number || '';
			licenseNumber = application.license_number || '';
			licenseExpiry = application.license_expiry ? application.license_expiry.slice(0, 10) : '';
			nidNumber = application.nid_number || '';
			if (application.city_id) cityId = application.city_id;
		}
		wizardStep = step;
		showReapplyForm = true;
	}

	const uploader = new DocUploader({
		folder: 'onboarding',
		saveEndpoint: '/logistics/onboarding/upload-doc',
		onSaved: (data) => {
			if (data) application = data as OnboardingApp;
			else return loadStatus(true);
		}
	});

	const docUrl = (key: DocKey): string | undefined => (application ? getDocUrl(application, key) : undefined);
	const uploadedRequired = $derived(DOC_TYPES.filter((d) => docUrl(d.key)).length);
	const missingLabels = $derived(DOC_TYPES.filter((d) => !docUrl(d.key)).map((d) => d.label));
	const lightboxItems = $derived(
		DOC_TYPES.filter((d) => docUrl(d.key)).map((d) => ({ key: d.key as string, label: d.label, url: docUrl(d.key) as string }))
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

	// ── Field-level validation (mirrors the backend rules) ─────────────────────
	type FormField = 'vehicleType' | 'city' | 'vehicleNumber' | 'licenseExpiry' | 'nid';
	let fieldErrors = $state<Partial<Record<FormField, string>>>({});
	let accountError = $state('');
	let fixPhoneInput = $state('');
	let fixPhoneError = $state('');
	let savingPhone = $state(false);

	async function savePhoneAndRetry() {
		fixPhoneError = '';
		const normalized = normalizePhoneForCountry(fixPhoneInput, country.code);
		if (!normalized) {
			fixPhoneError = t('enter_a_valid_mobile_number_for_your_country');
			return;
		}
		savingPhone = true;
		try {
			const res = await api.put('/auth/me', {
				phone: normalized,
				country_code: country.code
			});
			if (!res.success) {
				fixPhoneError = formatApiError(res.error || res.message, t('failed_to_update_phone_number'));
				return;
			}
			await auth.refreshProfile();
			accountError = '';
			toast.success(i18n.isBangla ? 'ফোন নম্বর আপডেট হয়েছে, আবেদন পাঠানো হচ্ছে...' : 'Phone updated! Retrying submission...');
			await submitApplication();
		} catch (err) {
			fixPhoneError = formatApiError(err, t('server_connection_error'));
		} finally {
			savingPhone = false;
		}
	}

	const tr = (en: string, bn: string) => (i18n.isBangla ? bn : en);

	function toAsciiDigits(v: string): string {
		return v.replace(/[০-৯]/g, (d) => String('০১২৩৪৫৬৭৮৯'.indexOf(d)));
	}

	function localIsoDate(): string {
		const d = new Date();
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
	}

	/** Backend error code -> the form field it belongs to and a bilingual message. */
	function serverFieldError(code?: string): { field?: FormField; message: string } | null {
		switch (code) {
			case 'invalid_vehicle_type':
				return { field: 'vehicleType', message: t('choose_a_supported_vehicle_type') };
			case 'invalid_vehicle_number':
				return { field: 'vehicleNumber', message: t('enter_a_valid_vehicle_registration_number') };
			case 'invalid_nid':
				return { field: 'nid', message: t('nid_must_be_10_13_or_17_digits') };
			case 'invalid_license_expiry':
				return { field: 'licenseExpiry', message: t('enter_a_valid_licence_expiry_date') };
			case 'license_expired':
				return { field: 'licenseExpiry', message: t('your_driving_licence_has_expired') };
			case 'invalid_city':
				return { field: 'city', message: t('choose_an_active_city') };
			case 'invalid_phone':
				return {
					message: country.isBd
						? t('your_account_needs_a_valid_bangladeshi_mobile_numb')
						: 'Please ensure your account has a valid mobile number for your country'
				};
			case 'nid_in_use':
				return {
					field: 'nid',
					message: t('this_nid_number_is_already_registered_to_another_a')
				};
			default:
				return null;
		}
	}

	function checkNidLive() {
		if (nidCheckTimer) clearTimeout(nidCheckTimer);
		const raw = toAsciiDigits(nidNumber).replace(/[\s-]/g, '');
		if (raw.length < 10) {
			checkingNid = false;
			return;
		}
		nidCheckTimer = setTimeout(async () => {
			checkingNid = true;
			try {
				const res = await api.get<{ nid_taken: boolean; nid_message?: string }>(
					`/logistics/onboarding/check-nid?nid=${encodeURIComponent(raw)}`
				);
				if (res.success && res.data?.nid_taken) {
					fieldErrors = {
						...fieldErrors,
						nid: t('this_nid_is_already_registered_to_another_approved')
					};
				}
			} catch {
				/* ignore background check errors */
			} finally {
				checkingNid = false;
			}
		}, 500);
	}

	function validateForm(): boolean {
		const errs: Partial<Record<FormField, string>> = {};
		if (!VEHICLE_TYPES.some((v) => v.value === vehicleType)) {
			errs.vehicleType = serverFieldError('invalid_vehicle_type')!.message;
		}
		if (vehicleType !== 'bicycle' && vehicleNumber.trim() === '') {
			errs.vehicleNumber = serverFieldError('invalid_vehicle_number')!.message;
		}
		const nid = toAsciiDigits(nidNumber).replace(/[\s-]/g, '');
		const isBdMarket = country.isBd && !(auth.user?.phone?.startsWith('+44') || auth.user?.phone?.startsWith('+1'));
		if (nid !== '') {
			if (isBdMarket && !/^(\d{10}|\d{13}|\d{17})$/.test(nid)) {
				errs.nid = serverFieldError('invalid_nid')!.message;
			} else if (!isBdMarket && !/^[A-Za-z0-9]{6,30}$/.test(nid)) {
				errs.nid = 'Driving Licence / Passport / ID number must be 6–30 letters/digits';
			}
		}
		const expiry = licenseExpiry.trim();
		if (expiry !== '') {
			if (!/^\d{4}-\d{2}-\d{2}$/.test(expiry)) {
				errs.licenseExpiry = serverFieldError('invalid_license_expiry')!.message;
			} else if (expiry < localIsoDate()) {
				errs.licenseExpiry = serverFieldError('license_expired')!.message;
			}
		}
		fieldErrors = errs;
		return Object.keys(errs).length === 0;
	}

	function getDocUrl(app: OnboardingApp, key: DocKey): string | undefined {
		switch (key) {
			case 'nid_front':
				return app.nid_front_url;
			case 'nid_back':
				return app.nid_back_url;
			case 'license':
				return app.license_url;
			case 'vehicle_photo':
				return app.vehicle_photo_url;
			case 'selfie':
				return app.selfie_url;
		}
	}

	let uploadedDocCount = $derived(
		application
			? (['nid_front', 'nid_back', 'license', 'vehicle_photo', 'selfie'] as DocKey[]).filter(
					(k) => Boolean(getDocUrl(application!, k))
				).length
			: 0
	);

	function statusInfo(status: string): { color: string; icon: typeof CheckCircle2; label: string } {
		const bn = i18n.isBangla;
		switch (status) {
			case 'documents_uploaded':
				return {
					color: 'bg-blue-50 text-blue-700 border-blue-200',
					icon: Upload,
					label: t('documents_uploaded')
				};
			case 'under_review':
				return {
					color: 'bg-indigo-50 text-indigo-700 border-indigo-200',
					icon: Shield,
					label: t('under_review')
				};
			case 'changes_requested':
				return {
					color: 'bg-amber-50 text-amber-800 border-amber-300',
					icon: AlertTriangle,
					label: i18n.isBangla ? 'সংশোধন প্রয়োজন' : 'Changes Requested'
				};
			case 'approved':
				return {
					color: 'bg-emerald-50 text-emerald-700 border-emerald-200',
					icon: CheckCircle2,
					label: t('ref_tab_approved')
				};
			case 'rejected':
				return {
					color: 'bg-rose-50 text-rose-700 border-rose-200',
					icon: XCircle,
					label: t('ref_tab_rejected')
				};
			default:
				return {
					color: 'bg-amber-50 text-amber-700 border-amber-200',
					icon: Clock,
					label: t('ref_tab_pending')
				};
		}
	}

	function vehicleLabel(v?: string): string {
		const found = VEHICLE_TYPES.find((vt) => vt.value === (v || '').toLowerCase());
		return found ? found.label : v || '-';
	}

	function docName(key: string): string {
		const d = DOC_TYPES.find((x) => x.key === key);
		if (d) return d.label;
		if (key === 'nid_front') return t('nid_front');
		if (key === 'nid_back') return t('nid_back');
		if (key === 'license') return t('driving_license');
		if (key === 'vehicle_photo') return t('vehicle_photo');
		if (key === 'selfie') return t('selfie');
		return key;
	}

	async function loadStatus(silent = false) {
		if (!silent) loading = true;
		try {
			const [statusRes, driverRes, citiesRes] = await Promise.all([
				api.get<OnboardingApp | null>('/logistics/onboarding/status'),
				api.get<ExistingDriver>('/logistics/drivers/profile').catch(() => ({ success: false, data: null })),
				api.get<CityOption[]>('/logistics/cities').catch(() => ({ success: false, data: [] }))
			]);

			if (statusRes.success && statusRes.data) {
				application = statusRes.data;
				pollFailed = false;
				if (application.status === 'approved') {
					auth.refreshProfile().catch(() => {});
				}
			} else {
				application = null;
				pollFailed = false;
			}
			if (driverRes.success && driverRes.data) {
				existingDriver = driverRes.data;
			}
			if (citiesRes.success && Array.isArray(citiesRes.data)) {
				cities = citiesRes.data;
				if (!cityId && cities.length > 0) cityId = cities[0].id;
			}
		} catch {
			if (application) {
				pollFailed = true;
			}
		} finally {
			if (!silent) loading = false;
		}
	}

	async function goToRiderDashboard() {
		try {
			await auth.refreshProfile();
		} catch (e) {
			console.warn('Failed to refresh profile before navigating to rider dashboard', e);
		}
		goto('/rider');
	}

	function startReapply() {
		startReapplyAtStep(1);
	}

	async function submitApplication() {
		if (submitting) return;
		accountError = '';
		if (!validateForm()) {
			toast.error(t('please_fix_the_highlighted_fields'));
			return;
		}
		submitting = true;
		try {
			const payload = {
				city_id: cityId || undefined,
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim() || undefined,
				license_number: licenseNumber.trim() || undefined,
				license_expiry: licenseExpiry.trim() || undefined,
				nid_number: toAsciiDigits(nidNumber).replace(/[\s-]/g, '') || undefined
			};
			const isEditing = Boolean(application && application.status !== 'approved');
			const res = isEditing
				? await api.patch<OnboardingApp>('/logistics/onboarding/apply', payload)
				: await api.post<OnboardingApp>('/logistics/onboarding/apply', payload);
			if (res.success && res.data) {
				application = res.data;
				showReapplyForm = false;
				wizardStep = 1;
				fieldErrors = {};
				toast.success(
					isEditing
						? (i18n.isBangla ? 'রাইডার আবেদনের তথ্য আপডেট করা হয়েছে' : 'Rider application details updated')
						: t('application_submitted_now_upload_your_verification')
				);
			} else {
				toast.error(formatApiError(res.error || res.message, t('failed_to_submit_application')));
			}
		} catch (err) {
			handleSubmitError(err);
		} finally {
			submitting = false;
		}
	}

	function handleSubmitError(err: unknown) {
		const code = err instanceof ApiError ? err.code : undefined;
		if (code === 'application_exists' || code === 'application_approved' || code === 'already_driver') {
			toast.info(formatApiError(err, t('you_already_have_an_application')));
			showReapplyForm = false;
			loadStatus(true);
			return;
		}
		const mapped = serverFieldError(code);
		if (mapped?.field) {
			fieldErrors = { ...fieldErrors, [mapped.field]: mapped.message };
			// navigate to the step that owns the error
			if (mapped.field === 'vehicleType' || mapped.field === 'vehicleNumber' || mapped.field === 'city') wizardStep = 1;
			else if (mapped.field === 'nid' || mapped.field === 'licenseExpiry') wizardStep = 2;
			return;
		}
		if (mapped) {
			accountError = mapped.message;
			if (code === 'invalid_phone' && !fixPhoneInput) {
				fixPhoneInput = auth.user?.phone || '';
			}
			return;
		}
		toast.error(formatApiError(err, t('server_connection_error')));
	}

	async function submitForReview() {
		if (submittingReview) return;
		submittingReview = true;
		try {
			const res = await api.post<OnboardingApp>('/logistics/onboarding/submit', {});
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
			goto('/rider/register');
			return;
		}
		try {
			const prefVeh = localStorage.getItem('kazi_rider_pref_vehicle');
			if (prefVeh) vehicleType = prefVeh;
			const prefCity = localStorage.getItem('kazi_rider_pref_city');
			if (prefCity) cityId = prefCity;
		} catch {}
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
		if (pollTimer) {
			clearInterval(pollTimer);
			pollTimer = null;
		}
		if (nidCheckTimer) {
			clearTimeout(nidCheckTimer);
			nidCheckTimer = null;
		}
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', handleVisibility);
		}
	});
</script>

<svelte:head>
	<title>{t('rider_onboarding')} | KAZI Rider</title>
</svelte:head>

<div class="min-h-screen bg-slate-50/50">
<div class="max-w-2xl mx-auto px-4 py-8 space-y-6">

	<!-- Page Header -->
	<div class="text-center space-y-1">
		<div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-500 shadow-lg shadow-[#5B4DFF]/25 mb-3">
			<Bike class="w-7 h-7 text-white" />
		</div>
		<h1 class="text-2xl font-black text-slate-900 tracking-tight">
			{t('rider_onboarding')}
		</h1>
		<p class="text-sm text-slate-500">
			{t('complete_your_application_in_3_easy_steps')}
		</p>
	</div>

	<!-- Stale Notice -->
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

	{#if loading}
		<!-- Loading -->
		<div class="flex flex-col items-center justify-center py-24 gap-4" role="status" aria-label="Loading">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
			<p class="text-sm text-slate-500 font-medium">{t('loading')}</p>
		</div>

	{:else if application && !showReapplyForm}
		<!-- ═══ APPLICATION EXISTS ═══ -->
		{@const cfg = statusInfo(application.status)}
		{@const StatusIcon = cfg.icon}

		<!-- Status Hero Card -->
		<div class="bg-white rounded-3xl border border-slate-200 shadow-sm overflow-hidden">
			<div class="h-1.5 w-full {application.status === 'approved' ? 'bg-gradient-to-r from-emerald-400 to-teal-400' : application.status === 'rejected' ? 'bg-gradient-to-r from-rose-400 to-pink-400' : application.status === 'under_review' ? 'bg-gradient-to-r from-indigo-400 to-violet-400' : 'bg-gradient-to-r from-amber-400 to-orange-400'}"></div>
			<div class="p-6">
				<div class="flex flex-wrap items-start justify-between gap-3 mb-6">
					<div class="flex items-center gap-3.5">
						<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-500 text-white shadow-md shadow-[#5B4DFF]/20">
							<Bike class="h-5 w-5" />
						</span>
						<div>
							<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{t('rider_application')}</p>
							<h2 class="text-lg font-black text-slate-900">{vehicleLabel(application.vehicle_type)}{application.vehicle_number ? ` · ${application.vehicle_number}` : ''}</h2>
							<p class="text-[11px] text-slate-400">{new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'long', year: 'numeric' })}</p>
						</div>
					</div>
					<div class="flex items-center gap-2 flex-wrap">
						<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold border {cfg.color}">
							<StatusIcon class="h-3.5 w-3.5" />
							{cfg.label}
						</span>
						{#if application.status !== 'approved'}
							<Button variant="outline" size="sm" onclick={() => startReapplyAtStep(1)} class="h-8 px-3 rounded-xl text-xs font-bold border-slate-200 hover:border-[#5B4DFF]/40 hover:text-[#5B4DFF] gap-1.5 cursor-pointer">
								<Pencil class="w-3.5 h-3.5" />
								<span>{i18n.isBangla ? 'তথ্য এডিট করুন' : 'Edit Details'}</span>
							</Button>
						{/if}
					</div>
				</div>
				<OnboardingStepper {steps} ariaLabel={t('onboarding_progress')} />
			</div>
		</div>

		<!-- Approved Banner -->
		{#if application.status === 'approved'}
			<div class="p-5 rounded-2xl bg-gradient-to-r from-emerald-50 via-teal-50 to-emerald-50 border border-emerald-200 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="status" aria-live="polite">
				<div class="space-y-1">
					<div class="flex items-center gap-2 text-emerald-800 font-black text-sm">
						<CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0" />
						{t('congratulations_your_rider_account_is_approved')}
					</div>
					<p class="text-xs text-emerald-700 leading-relaxed">
						{t('your_rider_profile_is_fully_verified_open_your_das')}
					</p>
				</div>
				<Button onclick={goToRiderDashboard} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs h-10 px-5 rounded-xl shadow-md shadow-emerald-500/20 shrink-0 flex items-center gap-2 cursor-pointer">
					{t('go_to_rider_portal')}
					<ArrowRight class="w-4 h-4" />
				</Button>
			</div>
		{/if}

		<!-- Changes Requested Banner -->
		{#if application.status === 'changes_requested'}
			<div class="bg-white rounded-2xl border border-amber-300 overflow-hidden shadow-sm">
				<div class="p-5 border-b border-amber-200 bg-amber-50/70">
					<div class="flex items-start gap-3">
						<div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-amber-100">
							<AlertTriangle class="w-5 h-5 text-amber-600" />
						</div>
						<div>
							<h3 class="text-sm font-black text-amber-900">
								{i18n.isBangla ? 'সংশোধন প্রয়োজন' : 'Action Needed: Please Update Your Application'}
							</h3>
							{#if application.correction_note}
								<p class="text-xs text-amber-800 mt-1 leading-relaxed bg-white/80 p-2 rounded-lg border border-amber-200">
									{application.correction_note}
								</p>
							{/if}
						</div>
					</div>
				</div>
				<div class="p-4 flex flex-col sm:flex-row gap-2.5">
					<Button onclick={() => startReapplyAtStep(1)} class="flex-1 bg-amber-600 hover:bg-amber-700 text-white rounded-xl text-xs font-bold h-10 cursor-pointer">
						{t('fix_vehicle_info')}
					</Button>
					<Button onclick={() => startReapplyAtStep(2)} variant="outline" class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200 cursor-pointer">
						{t('fix_identity_info')}
					</Button>
				</div>
			</div>
		{/if}

		<!-- Rejection Box -->
		{#if application.status === 'rejected'}
			<div class="bg-white rounded-2xl border border-rose-200 overflow-hidden shadow-sm">
				<div class="p-5 border-b border-rose-100 bg-rose-50/50">
					<div class="flex items-start gap-3">
						<div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-rose-100">
							<XCircle class="w-5 h-5 text-rose-600" />
						</div>
						<div>
							<h3 class="text-sm font-black text-rose-900">{t('application_rejected_101')}</h3>
							{#if application.rejection_reason}
								<p class="text-xs text-rose-700 mt-1 leading-relaxed">
									<span class="font-bold">{t('reason')}</span>{application.rejection_reason}
								</p>
							{/if}
							<p class="text-xs text-rose-600 mt-2">{t('correct_the_details_and_reapply')}</p>
						</div>
					</div>
				</div>
				<div class="p-4 flex flex-col sm:flex-row gap-2.5">
					<Button onclick={() => startReapplyAtStep(1)} class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 cursor-pointer">
						{t('fix_vehicle_info')}
					</Button>
					<Button onclick={() => startReapplyAtStep(2)} variant="outline" class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200 cursor-pointer">
						{t('fix_identity_info')}
					</Button>
				</div>
			</div>
		{/if}

		<!-- Submit for review bar -->
		<SubmitReviewBar
			status={application.status}
			uploaded={uploadedRequired}
			total={DOC_TYPES.length}
			{missingLabels}
			submitting={submittingReview}
			onSubmit={submitForReview}
		/>

		<!-- Documents Grid -->
		<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-5 sm:p-6">
			<div class="flex items-center justify-between mb-4">
				<div>
					<h3 class="flex items-center gap-2 text-base font-black text-slate-900">
						<Upload class="h-4 w-4 text-[#5B4DFF]" />
						{t('verification_documents')}
					</h3>
					<p class="mt-0.5 text-xs text-slate-500">{t('all_five_are_required_use_clear_welllit_photos')}</p>
				</div>
				<div class="flex items-center gap-1 px-3 py-1 rounded-full bg-slate-100 text-xs font-bold text-slate-600">
					<span class="text-[#5B4DFF]">{uploadedDocCount}</span>/<span>{DOC_TYPES.length}</span>
				</div>
			</div>

			<!-- Progress bar -->
			<div class="h-1.5 bg-slate-100 rounded-full mb-5 overflow-hidden">
				<div
					class="h-full bg-gradient-to-r from-[#5B4DFF] to-indigo-400 rounded-full transition-all duration-500"
					style="width: {(uploadedDocCount / DOC_TYPES.length) * 100}%"
				></div>
			</div>

			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each DOC_TYPES as doc (doc.key)}
					<DocumentCard
						label={doc.label}
						mandatory={true}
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
		</div>

		<!-- Application Details -->
		<div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5">
			<h3 class="text-sm font-black text-slate-800 mb-3">{t('application_details')}</h3>
			<div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
				{#each [
					{ label: t('vehicle_type'), value: vehicleLabel(application.vehicle_type) },
					application.vehicle_number ? { label: t('reg_number'), value: application.vehicle_number } : null,
					application.license_number ? { label: t('license_no_31'), value: application.license_number } : null,
					application.city?.name ? { label: t('city_32'), value: application.city.name } : null,
					{ label: t('applied_on'), value: new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US') },
					{ label: t('reviewed_on_33'), value: application.reviewed_at ? new Date(application.reviewed_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US') : t('ref_tab_pending') }
				].filter(Boolean) as item}
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
						<p class="text-[10px] font-bold uppercase tracking-wide text-slate-400 mb-0.5">{item!.label}</p>
						<p class="text-xs font-bold text-slate-900">{item!.value}</p>
					</div>
				{/each}
			</div>
		</div>

		<!-- Refresh -->
		<div class="text-center">
			<Button variant="ghost" size="sm" onclick={() => loadStatus(false)} disabled={loading} class="text-xs text-slate-500 cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh_status')}
			</Button>
		</div>

		<ImageLightbox
			items={lightboxItems}
			index={lightboxIndex !== null && lightboxIndex >= 0 ? lightboxIndex : null}
			onClose={() => (lightboxIndex = null)}
			onIndexChange={(i) => (lightboxIndex = i)}
		/>

	{:else if existingDriver && !showReapplyForm}
		<!-- ═══ EXISTING DRIVER ═══ -->
		<div class="bg-white rounded-3xl border border-emerald-200 p-8 text-center space-y-4 shadow-sm">
			<div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-emerald-100">
				<CheckCircle2 class="w-8 h-8 text-emerald-600" />
			</div>
			<div>
				<h2 class="text-xl font-black text-slate-900">{t('you_are_already_a_registered_rider')}</h2>
				<p class="text-sm text-slate-500 mt-1 max-w-sm mx-auto leading-relaxed">
					{t('your_rider_account_is_active_update_your_vehicle_l')}
				</p>
			</div>
			<div class="flex items-center justify-center gap-2.5 flex-wrap">
				<Button onclick={goToRiderDashboard} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-sm font-bold cursor-pointer">
					{t('go_to_rider_portal')}
					<ArrowRight class="w-4 h-4 ml-1.5" />
				</Button>
				<a href="/rider/profile">
					<Button variant="outline" class="rounded-xl text-sm font-bold border-slate-200/80 cursor-pointer">
						{t('manage_rider_profile')}
					</Button>
				</a>
			</div>
		</div>

	{:else}
		<!-- ═══ WIZARD FORM ═══ -->

		{#if auth.user?.role === 'merchant' || auth.hasApprovedRole('merchant')}
			<div class="p-4 rounded-2xl bg-amber-50 border border-amber-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs text-amber-900">
				<div class="space-y-1">
					<p class="font-extrabold">
						{i18n.isBangla
							? 'মার্চেন্ট অ্যাকাউন্ট থেকেই রাইডার হিসেবে আবেদন করছেন'
							: 'Applying for Rider from your Merchant account'}
					</p>
					<p class="text-amber-800 leading-relaxed">
						{i18n.isBangla
							? 'অনুমোদিত হলে একই অ্যাকাউন্টে মার্চেন্ট ও রাইডার উভয় রোলই ব্যবহার করতে পারবেন।'
							: "Once approved, you'll hold both Merchant & Rider roles on this account and can switch portals anytime."}
					</p>
				</div>
				<a
					href="/rider/register"
					class="px-3.5 py-2 rounded-xl bg-white border border-amber-200 hover:border-amber-300 text-amber-900 font-bold shrink-0 text-center transition-colors"
				>
					{i18n.isBangla ? 'আলাদা নাম্বারে আবেদন করুন' : 'Use a separate phone'}
				</a>
			</div>
		{:else}
			<div class="flex items-center justify-between gap-3 px-4 py-2.5 rounded-xl bg-slate-100/80 border border-slate-200/80 text-xs text-slate-600">
				<span>
					{i18n.isBangla
						? 'অন্য মোবাইল নাম্বার দিয়ে আলাদা রাইডার অ্যাকাউন্ট খুলতে চান?'
						: 'Prefer applying with a separate phone number?'}
				</span>
				<a href="/rider/register" class="font-bold text-[#5B4DFF] hover:underline shrink-0">
					{i18n.isBangla ? 'নতুন নাম্বারে রেজিস্টার →' : 'Register another number →'}
				</a>
			</div>
		{/if}

		<!-- Wizard Step Indicator -->
		<div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5">
			<div class="flex items-center">
				{#each [
					{ n: 1, label: t('vehicle_49') },
					{ n: 2, label: t('identity') },
					{ n: 3, label: t('review') }
				] as s, i}
					{#if i > 0}
						<div class="flex-1 h-0.5 mx-1 {wizardStep > i ? 'bg-[#5B4DFF]' : 'bg-slate-200'} transition-colors duration-300"></div>
					{/if}
					<div class="flex flex-col items-center gap-1 shrink-0">
						<div class="w-9 h-9 rounded-full flex items-center justify-center text-sm font-black transition-all duration-300 {wizardStep === s.n ? 'bg-[#5B4DFF] text-white shadow-lg shadow-[#5B4DFF]/30 ring-4 ring-[#5B4DFF]/15' : wizardStep > s.n ? 'bg-emerald-500 text-white' : 'bg-slate-100 text-slate-400'}">
							{#if wizardStep > s.n}
								<CheckCircle2 class="w-4 h-4" />
							{:else}
								{s.n}
							{/if}
						</div>
						<span class="text-[10px] font-bold {wizardStep === s.n ? 'text-[#5B4DFF]' : wizardStep > s.n ? 'text-emerald-600' : 'text-slate-400'}">{s.label}</span>
					</div>
				{/each}
			</div>
		</div>

		{#if accountError}
			<div class="flex items-start gap-2.5 p-4 rounded-xl bg-rose-50 border border-rose-200 text-sm text-rose-800" role="alert">
				<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
				<div class="flex-1 space-y-2.5">
					<p class="font-semibold">{accountError}</p>
					<div class="flex flex-wrap items-center gap-2">
						<CountrySwitcher class="scale-95 origin-left" />
						<div class="relative flex-1 min-w-[180px]">
							<span class="absolute left-2.5 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-500 select-none pointer-events-none">
								{country.current.config.phone_prefix ?? '+880'}
							</span>
							<input
								type="tel"
								bind:value={fixPhoneInput}
								placeholder={country.current.config.phone_example ?? '01XXXXXXXXX'}
								class="w-full pl-12 pr-3 py-1.5 rounded-lg bg-white border border-rose-200 text-xs font-medium text-slate-900 focus:outline-none focus:border-[#5B4DFF]"
							/>
						</div>
						<Button
							size="sm"
							onclick={savePhoneAndRetry}
							disabled={savingPhone || submitting}
							class="h-8 px-3 rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
						>
							{savingPhone ? (i18n.isBangla ? 'সেভ হচ্ছে...' : 'Saving...') : (i18n.isBangla ? 'সেভ করে আবার চেষ্টা করুন' : 'Save & Retry')}
						</Button>
					</div>
					{#if fixPhoneError}
						<p class="text-xs font-semibold text-rose-700">{fixPhoneError}</p>
					{/if}
					<a href="/profile" class="text-xs font-bold underline text-rose-700 inline-block">{t('update_in_profile')}</a>
				</div>
			</div>
		{/if}

		<!-- ─── Step 1: Vehicle Info ─── -->
		{#if wizardStep === 1}
			<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-6 space-y-6">
				<div>
					<h2 class="text-lg font-black text-slate-900">{t('vehicle_information')}</h2>
					<p class="text-xs text-slate-500 mt-0.5">{t('what_type_of_vehicle_will_you_be_using')}</p>
				</div>

				<!-- Vehicle Type Cards -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-slate-700">{t('vehicle_type')} <span class="text-rose-500">*</span></span>
					<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
						{#each VEHICLE_TYPES as vt}
							{@const VtIcon = vt.icon}
							<button
								type="button"
								onclick={() => { vehicleType = vt.value; fieldErrors = { ...fieldErrors, vehicleType: undefined }; }}
								class="group relative p-4 rounded-2xl border-2 text-center transition-all duration-200 cursor-pointer {vehicleType === vt.value ? 'bg-[#5B4DFF]/8 border-[#5B4DFF] shadow-sm shadow-[#5B4DFF]/10' : 'bg-slate-50 border-slate-200 hover:border-slate-300 hover:bg-white'}"
							>
								{#if vehicleType === vt.value}
									<div class="absolute top-2 right-2 w-4 h-4 rounded-full bg-[#5B4DFF] flex items-center justify-center">
										<svg class="w-2.5 h-2.5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M5 13l4 4L19 7"/></svg>
									</div>
								{/if}
								<VtIcon class="w-6 h-6 mx-auto mb-1.5 {vehicleType === vt.value ? 'text-[#5B4DFF]' : 'text-slate-400 group-hover:text-slate-600'}" />
								<span class="text-xs font-bold {vehicleType === vt.value ? 'text-[#5B4DFF]' : 'text-slate-600'}">{vt.label}</span>
							</button>
						{/each}
					</div>
					{#if fieldErrors.vehicleType}
						<p class="text-[11px] font-semibold text-rose-600 flex items-center gap-1" role="alert">
							<svg class="w-3 h-3 shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/></svg>
							{fieldErrors.vehicleType}
						</p>
					{/if}
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- City -->
					{#if cities.length > 0}
						<div class="space-y-1.5">
							<label for="onboarding-city" class="text-xs font-bold text-slate-700">
								{t('operating_city')} <span class="text-rose-500">*</span>
							</label>
							<div class="relative">
								<select
									id="onboarding-city"
									bind:value={cityId}
									class="w-full h-11 pl-3 pr-9 rounded-xl bg-slate-50 border border-slate-200 text-sm font-semibold text-slate-900 focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF] appearance-none transition-colors {fieldErrors.city ? 'border-rose-400 bg-rose-50/30' : ''}"
								>
									{#each cities as c}
										<option value={c.id}>{c.name}</option>
									{/each}
								</select>
								<svg class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
							</div>
							{#if fieldErrors.city}
								<p class="text-[11px] font-semibold text-rose-600" role="alert">{fieldErrors.city}</p>
							{/if}
						</div>
					{/if}

					<!-- Vehicle Number -->
					<div class="space-y-1.5">
						<label for="vehicle_number" class="text-xs font-bold text-slate-700">
							{t('vehicle_registration_number')}
							{#if vehicleType !== 'bicycle'}<span class="text-rose-500">*</span>{/if}
						</label>
						<Input
							id="vehicle_number"
							bind:value={vehicleNumber}
							aria-invalid={fieldErrors.vehicleNumber ? 'true' : undefined}
							placeholder={country.isUk ? 'e.g. AB12 CDE' : country.isUs ? 'e.g. ABC-1234' : t('eg_dhaka_metrola123456')}
							class="h-11 rounded-xl text-sm {fieldErrors.vehicleNumber ? 'border-rose-400' : 'border-slate-200'}"
							oninput={() => { fieldErrors = { ...fieldErrors, vehicleNumber: undefined }; }}
						/>
						{#if vehicleType === 'bicycle'}
							<p class="text-[11px] text-slate-400">{t('optional_for_bicycles')}</p>
						{/if}
						{#if fieldErrors.vehicleNumber}
							<p class="text-[11px] font-semibold text-rose-600 flex items-center gap-1" role="alert">
								<svg class="w-3 h-3 shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/></svg>
								{fieldErrors.vehicleNumber}
							</p>
						{/if}
					</div>
				</div>

				<Button onclick={goNextStep} class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-12 rounded-xl text-sm font-bold cursor-pointer flex items-center justify-center gap-2">
					{t('next_step')}
					<ArrowRight class="w-4 h-4" />
				</Button>
			</div>
		{/if}

		<!-- ─── Step 2: Identity & License ─── -->
		{#if wizardStep === 2}
			<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-6 space-y-6">
				<div>
					<h2 class="text-lg font-black text-slate-900">{t('identity_license')}</h2>
					<p class="text-xs text-slate-500 mt-0.5">{t('enter_your_national_id_and_driving_license_details')}</p>
				</div>

				<div class="space-y-4">
					<!-- NID Number -->
					<div class="space-y-1.5">
						<label for="nid_number" class="text-xs font-bold text-slate-700 flex items-center gap-2">
							<CreditCard class="w-3.5 h-3.5 text-slate-400" />
							{country.isBd ? t('national_id_nid_number') : 'Passport / Driving Licence / National ID'}
							{#if checkingNid}
								<span class="inline-flex items-center gap-1 text-[10px] text-[#5B4DFF] font-semibold">
									<span class="w-3 h-3 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></span>
									{t('checking')}
								</span>
							{/if}
						</label>
						<Input
							id="nid_number"
							bind:value={nidNumber}
							inputmode={country.isBd ? 'numeric' : 'text'}
							aria-invalid={fieldErrors.nid ? 'true' : undefined}
							placeholder={country.isUk ? 'e.g. UK-DL-998877 / Passport No.' : country.isUs ? 'e.g. DL-12345678 / SSN Last 4' : t('10_13_or_17_digit_nid_number')}
							class="h-11 rounded-xl text-sm font-mono {fieldErrors.nid ? 'border-rose-400 bg-rose-50/30' : 'border-slate-200'}"
							oninput={() => { fieldErrors = { ...fieldErrors, nid: undefined }; checkNidLive(); }}
						/>
						<p class="text-[11px] text-slate-400">{t('used_for_identity_verification_only_kept_secure')}</p>
						{#if fieldErrors.nid}
							<p class="text-[11px] font-semibold text-rose-600 flex items-center gap-1" role="alert">
								<svg class="w-3 h-3 shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/></svg>
								{fieldErrors.nid}
							</p>
						{/if}
					</div>

					<!-- License Number -->
					<div class="space-y-1.5">
						<label for="license_number" class="text-xs font-bold text-slate-700 flex items-center gap-2">
							<FileCheck class="w-3.5 h-3.5 text-slate-400" />
							{t('driving_license_number')}
						</label>
						<Input
							id="license_number"
							bind:value={licenseNumber}
							placeholder="e.g. DL-1234567890"
							class="h-11 rounded-xl text-sm font-mono border-slate-200"
						/>
					</div>

					<!-- License Expiry -->
					<div class="space-y-1.5">
						<label for="license_expiry" class="text-xs font-bold text-slate-700 flex items-center gap-2">
							<Clock class="w-3.5 h-3.5 text-slate-400" />
							{t('license_expiry_date')}
						</label>
						<Input
							id="license_expiry"
							type="date"
							bind:value={licenseExpiry}
							min={localIsoDate()}
							aria-invalid={fieldErrors.licenseExpiry ? 'true' : undefined}
							class="h-11 rounded-xl text-sm font-mono {fieldErrors.licenseExpiry ? 'border-rose-400 bg-rose-50/30' : 'border-slate-200'}"
							oninput={() => { fieldErrors = { ...fieldErrors, licenseExpiry: undefined }; }}
						/>
						{#if fieldErrors.licenseExpiry}
							<p class="text-[11px] font-semibold text-rose-600 flex items-center gap-1" role="alert">
								<svg class="w-3 h-3 shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/></svg>
								{fieldErrors.licenseExpiry}
							</p>
						{/if}
					</div>
				</div>

				<div class="flex gap-3 pt-2">
					<Button type="button" variant="outline" onclick={() => { wizardStep = 1; fieldErrors = {}; }} class="flex-1 h-12 rounded-xl text-sm font-bold border-slate-200 cursor-pointer">
						{t('back')}
					</Button>
					<Button onclick={goNextStep} class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-12 rounded-xl text-sm font-bold cursor-pointer flex items-center justify-center gap-2">
						{t('next_step')}
						<ArrowRight class="w-4 h-4" />
					</Button>
				</div>
			</div>
		{/if}

		<!-- ─── Step 3: Review & Submit ─── -->
		{#if wizardStep === 3}
			<div class="space-y-4">
				<!-- Summary review card -->
				<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-6 space-y-4">
					<div>
						<h2 class="text-lg font-black text-slate-900">{t('review_your_information')}</h2>
						<p class="text-xs text-slate-500 mt-0.5">{t('check_everything_before_submitting')}</p>
					</div>

					<div class="divide-y divide-slate-100 rounded-xl border border-slate-200 overflow-hidden">
						<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
							<span class="text-xs text-slate-500 font-semibold">{t('vehicle_type')}</span>
							<span class="text-xs font-bold text-slate-900">{vehicleLabel(vehicleType)}</span>
						</div>
						{#if cities.length > 0 && cityId}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{t('city_32')}</span>
								<span class="text-xs font-bold text-slate-900">{cities.find(c => c.id === cityId)?.name || cityId}</span>
							</div>
						{/if}
						{#if vehicleNumber}
							<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
								<span class="text-xs text-slate-500 font-semibold">{t('vehicle_number')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{vehicleNumber}</span>
							</div>
						{/if}
						{#if licenseNumber}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{t('license_number')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{licenseNumber}</span>
							</div>
						{/if}
						{#if licenseExpiry}
							<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
								<span class="text-xs text-slate-500 font-semibold">{t('license_expiry')}</span>
								<span class="text-xs font-bold text-slate-900">{new Date(licenseExpiry).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'long', year: 'numeric' })}</span>
							</div>
						{/if}
						{#if nidNumber}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{t('nid_number')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{'*'.repeat(Math.max(0, toAsciiDigits(nidNumber).replace(/[\s-]/g, '').length - 4)) + toAsciiDigits(nidNumber).replace(/[\s-]/g, '').slice(-4)}</span>
							</div>
						{/if}
					</div>

					<div class="flex gap-3">
						<button onclick={() => { wizardStep = 1; fieldErrors = {}; }} class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer">
							{t('edit_vehicle')}
						</button>
						<span class="text-slate-200 select-none">|</span>
						<button onclick={() => { wizardStep = 2; fieldErrors = {}; }} class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer">
							{t('edit_identity')}
						</button>
					</div>
				</div>

				<!-- Info notice -->
				<div class="flex items-start gap-3 p-4 rounded-xl bg-blue-50 border border-blue-200">
					<Shield class="w-4 h-4 text-blue-600 mt-0.5 shrink-0" />
					<p class="text-xs text-blue-800 leading-relaxed">
						{t('after_submitting_youll_upload_5_documents_nid_fron')}
					</p>
				</div>

				<div class="flex gap-3">
					<Button type="button" variant="outline" onclick={() => { wizardStep = 2; fieldErrors = {}; }} class="flex-none h-12 px-5 rounded-xl text-sm font-bold border-slate-200 cursor-pointer">
						{t('back')}
					</Button>
					<Button
						onclick={() => (showApplyConfirm = true)}
						disabled={submitting}
						class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-12 rounded-xl text-sm font-bold cursor-pointer flex items-center justify-center gap-2 disabled:opacity-60"
					>
						{t('submit_application')}
					</Button>
				</div>

				{#if showReapplyForm}
					<div class="text-center">
						<button onclick={() => (showReapplyForm = false)} class="text-xs text-slate-400 hover:text-slate-600 cursor-pointer">
							{t('cancel')}
						</button>
					</div>
				{/if}
			</div>
		{/if}

	{/if}

</div>

<ConfirmSubmitModal
	open={showApplyConfirm}
	title={t('submit_your_application')}
	description={t('after_submitting_youll_need_to_upload_5_verificati')}
	loading={submitting}
	onConfirm={() => { showApplyConfirm = false; submitApplication(); }}
	onCancel={() => (showApplyConfirm = false)}
/>
</div>
