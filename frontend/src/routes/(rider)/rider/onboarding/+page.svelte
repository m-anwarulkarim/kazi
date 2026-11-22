<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, formatApiError, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		ShieldAlert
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
		{ value: 'motorcycle', label: i18n.isBangla ? 'মোটরসাইকেল' : 'Motorcycle', icon: Bike },
		{ value: 'bicycle', label: i18n.isBangla ? 'সাইকেল' : 'Bicycle', icon: Bike },
		{ value: 'ev_bike', label: i18n.isBangla ? 'ইলেকট্রিক বাইক' : 'EV Bike', icon: Bike },
		{ value: 'car', label: i18n.isBangla ? 'কার' : 'Car', icon: Car },
		{ value: 'ev_car', label: i18n.isBangla ? 'ইলেকট্রিক কার' : 'EV Car', icon: Car },
		{ value: 'van', label: i18n.isBangla ? 'ভ্যান' : 'Van', icon: Truck },
		{ value: 'truck', label: i18n.isBangla ? 'ট্রাক' : 'Truck', icon: Truck }
	]);

	const DOC_TYPES = $derived<{ key: DocKey; label: string; icon: typeof CreditCard }[]>([
		{ key: 'nid_front', label: i18n.isBangla ? 'NID সামনের দিক' : 'NID Front', icon: CreditCard },
		{ key: 'nid_back', label: i18n.isBangla ? 'NID পেছনের দিক' : 'NID Back', icon: CreditCard },
		{ key: 'license', label: i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'Driving License', icon: FileCheck },
		{ key: 'vehicle_photo', label: i18n.isBangla ? 'গাড়ির ছবি' : 'Vehicle Photo', icon: Camera },
		{ key: 'selfie', label: i18n.isBangla ? 'লাইভ সেলফি' : 'Verification Selfie', icon: Camera }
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
			const nid = toAsciiDigits(nidNumber).replace(/[\s-]/g, '');
			if (nid !== '' && !/^(\d{10}|\d{13}|\d{17})$/.test(nid)) {
				errs.nid = serverFieldError('invalid_nid')!.message;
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
			{ id: 'applied', label: bn ? 'আবেদন জমা' : 'Applied', state: 'done' },
			{ id: 'documents', label: bn ? 'ডকুমেন্ট' : 'Documents', state: docsDone ? 'done' : 'current' },
			{
				id: 'review',
				label: rejected ? (bn ? 'প্রত্যাখ্যাত' : 'Rejected') : bn ? 'রিভিউ' : 'Review',
				state: rejected ? 'failed' : approved ? 'done' : reviewing || docsDone ? 'current' : 'todo'
			},
			{ id: 'approved', label: bn ? 'অনুমোদন' : 'Approved', state: approved ? 'done' : 'todo' }
		];
	});

	// ── Field-level validation (mirrors the backend rules) ─────────────────────
	type FormField = 'vehicleType' | 'city' | 'vehicleNumber' | 'licenseExpiry' | 'nid';
	let fieldErrors = $state<Partial<Record<FormField, string>>>({});
	let accountError = $state('');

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
				return { field: 'vehicleType', message: tr('Choose a supported vehicle type.', 'একটি সমর্থিত যানবাহনের ধরন বেছে নিন।') };
			case 'invalid_vehicle_number':
				return { field: 'vehicleNumber', message: tr('Enter a valid vehicle registration number.', 'সঠিক যানবাহন নিবন্ধন নম্বর দিন।') };
			case 'invalid_nid':
				return { field: 'nid', message: tr('NID must be 10, 13 or 17 digits.', 'এনআইডি ১০, ১৩ বা ১৭ সংখ্যার হতে হবে।') };
			case 'invalid_license_expiry':
				return { field: 'licenseExpiry', message: tr('Enter a valid licence expiry date.', 'লাইসেন্সের মেয়াদের সঠিক তারিখ দিন।') };
			case 'license_expired':
				return { field: 'licenseExpiry', message: tr('Your driving licence has expired.', 'আপনার ড্রাইভিং লাইসেন্সের মেয়াদ শেষ হয়ে গেছে।') };
			case 'invalid_city':
				return { field: 'city', message: tr('Choose an active city.', 'একটি সক্রিয় শহর বেছে নিন।') };
			case 'invalid_phone':
				return {
					message: tr(
						'Your account needs a valid Bangladeshi mobile number (01XXXXXXXXX). Update it in your profile, then apply again.',
						'আপনার অ্যাকাউন্টে সঠিক বাংলাদেশী মোবাইল নম্বর (০১XXXXXXXXX) থাকতে হবে। প্রোফাইলে নম্বর হালনাগাদ করে আবার আবেদন করুন।'
					)
				};
			case 'nid_in_use':
				return {
					field: 'nid',
					message: tr(
						'This NID number is already registered to another approved partner. Use a different NID.',
						'এই এনআইডি নম্বরটি ইতিমধ্যে অন্য একজন অনুমোদিত পার্টনার ব্যবহার করছেন। ভিন্ন এনআইডি ব্যবহার করুন।'
					)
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
						nid: tr(
							'This NID is already registered to another approved partner.',
							'এই এনআইডি নম্বরটি ইতিমধ্যে অন্য একজন অনুমোদিত পার্টনার ব্যবহার করছেন।'
						)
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
		if (nid !== '' && !/^(\d{10}|\d{13}|\d{17})$/.test(nid)) {
			errs.nid = serverFieldError('invalid_nid')!.message;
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
					label: bn ? 'ডকুমেন্ট আপলোড হয়েছে' : 'Documents Uploaded'
				};
			case 'under_review':
				return {
					color: 'bg-indigo-50 text-indigo-700 border-indigo-200',
					icon: Shield,
					label: bn ? 'রিভিউ চলছে' : 'Under Review'
				};
			case 'approved':
				return {
					color: 'bg-emerald-50 text-emerald-700 border-emerald-200',
					icon: CheckCircle2,
					label: bn ? 'অনুমোদিত' : 'Approved'
				};
			case 'rejected':
				return {
					color: 'bg-rose-50 text-rose-700 border-rose-200',
					icon: XCircle,
					label: bn ? 'প্রত্যাখ্যাত' : 'Rejected'
				};
			default:
				return {
					color: 'bg-amber-50 text-amber-700 border-amber-200',
					icon: Clock,
					label: bn ? 'পেন্ডিং' : 'Pending'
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
		if (key === 'nid_front') return i18n.isBangla ? 'NID সামনের দিক' : 'NID Front';
		if (key === 'nid_back') return i18n.isBangla ? 'NID পেছনের দিক' : 'NID Back';
		if (key === 'license') return i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'Driving License';
		if (key === 'vehicle_photo') return i18n.isBangla ? 'গাড়ির ছবি' : 'Vehicle Photo';
		if (key === 'selfie') return i18n.isBangla ? 'লাইভ সেলফি' : 'Selfie';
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
			toast.error(tr('Please fix the highlighted fields.', 'চিহ্নিত ঘরগুলো ঠিক করুন।'));
			return;
		}
		submitting = true;
		try {
			const res = await api.post<OnboardingApp>('/logistics/onboarding/apply', {
				city_id: cityId || undefined,
				vehicle_type: vehicleType,
				vehicle_number: vehicleNumber.trim() || undefined,
				license_number: licenseNumber.trim() || undefined,
				license_expiry: licenseExpiry.trim() || undefined,
				nid_number: toAsciiDigits(nidNumber).replace(/[\s-]/g, '') || undefined
			});
			if (res.success && res.data) {
				application = res.data;
				showReapplyForm = false;
				wizardStep = 1;
				fieldErrors = {};
				toast.success(
					tr(
						'Application submitted! Now upload your verification documents.',
						'আবেদন জমা দেওয়া হয়েছে! এখন প্রয়োজনীয় ডকুমেন্ট আপলোড করুন।'
					)
				);
			} else {
				toast.error(formatApiError(res.error || res.message, tr('Failed to submit application', 'আবেদন জমা ব্যর্থ হয়েছে')));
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
			toast.info(formatApiError(err, tr('You already have an application.', 'আপনার একটি আবেদন আগে থেকেই আছে।')));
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
			return;
		}
		toast.error(formatApiError(err, tr('Server connection error', 'সার্ভারে সমস্যা হয়েছে')));
	}

	async function submitForReview() {
		if (submittingReview) return;
		submittingReview = true;
		try {
			const res = await api.post<OnboardingApp>('/logistics/onboarding/submit', {});
			if (res.success && res.data) {
				application = res.data;
				toast.success(tr('Application submitted for review!', 'আবেদন রিভিউয়ের জন্য জমা হয়েছে!'));
			} else {
				toast.error(formatApiError(res.error || res.message, tr('Could not submit', 'জমা দেওয়া যায়নি')));
			}
		} catch (err) {
			if (err instanceof ApiError && err.code === 'documents_missing') {
				toast.error(tr('Upload every required document first', 'আগে সব আবশ্যক ডকুমেন্ট আপলোড করুন'));
				await loadStatus(true);
			} else {
				toast.error(formatApiError(err, tr('Server error', 'সার্ভারে সমস্যা হয়েছে')));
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
	<title>{i18n.isBangla ? 'রাইডার অনবোর্ডিং' : 'Rider Onboarding'} | KAZI Rider</title>
</svelte:head>

<div class="min-h-screen bg-slate-50/50">
<div class="max-w-2xl mx-auto px-4 py-8 space-y-6">

	<!-- Page Header -->
	<div class="text-center space-y-1">
		<div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-500 shadow-lg shadow-[#5B4DFF]/25 mb-3">
			<Bike class="w-7 h-7 text-white" />
		</div>
		<h1 class="text-2xl font-black text-slate-900 tracking-tight">
			{i18n.isBangla ? 'রাইডার অনবোর্ডিং' : 'Rider Onboarding'}
		</h1>
		<p class="text-sm text-slate-500">
			{i18n.isBangla ? 'সহজ ৩টি ধাপে আবেদন সম্পন্ন করুন' : 'Complete your application in 3 easy steps'}
		</p>
	</div>

	<!-- Stale Notice -->
	{#if pollFailed && application}
		<div class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between gap-3" role="status" aria-live="polite">
			<div class="flex items-center gap-2 text-xs text-amber-800">
				<ShieldAlert class="w-4 h-4 text-amber-600 shrink-0" />
				<span>{i18n.isBangla ? 'সার্ভারের সাথে সংযোগ বিচ্ছিন্ন। পূর্ববর্তী তথ্য প্রদর্শিত হচ্ছে।' : 'Connection lost. Showing last known status.'}</span>
			</div>
			<Button variant="outline" size="sm" onclick={() => loadStatus(true)} class="h-7 px-2.5 text-[11px] rounded-lg border-amber-300 text-amber-900 hover:bg-amber-100 cursor-pointer">
				{i18n.isBangla ? 'পুনরায় চেষ্টা' : 'Retry'}
			</Button>
		</div>
	{/if}

	{#if loading}
		<!-- Loading -->
		<div class="flex flex-col items-center justify-center py-24 gap-4" role="status" aria-label="Loading">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
			<p class="text-sm text-slate-500 font-medium">{i18n.isBangla ? 'লোড হচ্ছে...' : 'Loading...'}</p>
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
							<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{tr('Rider Application', 'রাইডার আবেদন')}</p>
							<h2 class="text-lg font-black text-slate-900">{vehicleLabel(application.vehicle_type)}{application.vehicle_number ? ` · ${application.vehicle_number}` : ''}</h2>
							<p class="text-[11px] text-slate-400">{new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'long', year: 'numeric' })}</p>
						</div>
					</div>
					<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold border {cfg.color}">
						<StatusIcon class="h-3.5 w-3.5" />
						{cfg.label}
					</span>
				</div>
				<OnboardingStepper {steps} ariaLabel={tr('Onboarding progress', 'অনবোর্ডিং ধাপ')} />
			</div>
		</div>

		<!-- Approved Banner -->
		{#if application.status === 'approved'}
			<div class="p-5 rounded-2xl bg-gradient-to-r from-emerald-50 via-teal-50 to-emerald-50 border border-emerald-200 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="status" aria-live="polite">
				<div class="space-y-1">
					<div class="flex items-center gap-2 text-emerald-800 font-black text-sm">
						<CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0" />
						{i18n.isBangla ? 'অভিনন্দন! আপনার রাইডার অ্যাকাউন্ট অনুমোদিত' : 'Congratulations! Your Rider Account is Approved'}
					</div>
					<p class="text-xs text-emerald-700 leading-relaxed">
						{i18n.isBangla ? 'আপনার অ্যাকাউন্ট সক্রিয়। লাইভ ডেলিভারি শুরু করতে রাইডার পোর্টালে যান।' : 'Your rider profile is fully verified. Open your dashboard and go on-duty to accept trips.'}
					</p>
				</div>
				<Button onclick={goToRiderDashboard} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs h-10 px-5 rounded-xl shadow-md shadow-emerald-500/20 shrink-0 flex items-center gap-2 cursor-pointer">
					{i18n.isBangla ? 'রাইডার পোর্টালে যান' : 'Go to Rider Portal'}
					<ArrowRight class="w-4 h-4" />
				</Button>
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
							<h3 class="text-sm font-black text-rose-900">{i18n.isBangla ? 'আবেদন প্রত্যাখ্যাত হয়েছে' : 'Application Rejected'}</h3>
							{#if application.rejection_reason}
								<p class="text-xs text-rose-700 mt-1 leading-relaxed">
									<span class="font-bold">{i18n.isBangla ? 'কারণ: ' : 'Reason: '}</span>{application.rejection_reason}
								</p>
							{/if}
							<p class="text-xs text-rose-600 mt-2">{i18n.isBangla ? 'সঠিক তথ্য দিয়ে আবার আবেদন করুন।' : 'Correct the details and re-apply.'}</p>
						</div>
					</div>
				</div>
				<div class="p-4 flex flex-col sm:flex-row gap-2.5">
					<Button onclick={() => startReapplyAtStep(1)} class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 cursor-pointer">
						{i18n.isBangla ? 'যানবাহনের তথ্য সংশোধন করুন' : 'Fix Vehicle Info'}
					</Button>
					<Button onclick={() => startReapplyAtStep(2)} variant="outline" class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200 cursor-pointer">
						{i18n.isBangla ? 'পরিচয় তথ্য সংশোধন করুন' : 'Fix Identity Info'}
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
						{tr('Verification Documents', 'ভেরিফিকেশন ডকুমেন্ট')}
					</h3>
					<p class="mt-0.5 text-xs text-slate-500">{tr('All five are required. Use clear, well-lit photos.', 'পাঁচটিই আবশ্যক। পরিষ্কার ও আলোকিত ছবি দিন।')}</p>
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
			<h3 class="text-sm font-black text-slate-800 mb-3">{tr('Application Details', 'আবেদনের বিস্তারিত')}</h3>
			<div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
				{#each [
					{ label: tr('Vehicle Type', 'যানবাহনের ধরন'), value: vehicleLabel(application.vehicle_type) },
					application.vehicle_number ? { label: tr('Reg. Number', 'নিবন্ধন নম্বর'), value: application.vehicle_number } : null,
					application.license_number ? { label: tr('License No.', 'লাইসেন্স নম্বর'), value: application.license_number } : null,
					application.city?.name ? { label: tr('City', 'শহর'), value: application.city.name } : null,
					{ label: tr('Applied On', 'আবেদনের তারিখ'), value: new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US') },
					{ label: tr('Reviewed On', 'পর্যালোচনার তারিখ'), value: application.reviewed_at ? new Date(application.reviewed_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US') : tr('Pending', 'অপেক্ষমান') }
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
				{i18n.isBangla ? 'স্ট্যাটাস রিফ্রেশ করুন' : 'Refresh Status'}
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
				<h2 class="text-xl font-black text-slate-900">{i18n.isBangla ? 'আপনি ইতিমধ্যেই নিবন্ধিত রাইডার' : 'You Are Already a Registered Rider'}</h2>
				<p class="text-sm text-slate-500 mt-1 max-w-sm mx-auto leading-relaxed">
					{i18n.isBangla ? 'আপনার রাইডার প্রোফাইল সক্রিয়। প্রোফাইল পেজ থেকে তথ্য হালনাগাদ করুন।' : 'Your rider account is active. Update your vehicle, license, or emergency details from Rider Profile.'}
				</p>
			</div>
			<div class="flex items-center justify-center gap-2.5 flex-wrap">
				<Button onclick={goToRiderDashboard} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-sm font-bold cursor-pointer">
					{i18n.isBangla ? 'রাইডার পোর্টালে যান' : 'Go to Rider Portal'}
					<ArrowRight class="w-4 h-4 ml-1.5" />
				</Button>
				<a href="/rider/profile">
					<Button variant="outline" class="rounded-xl text-sm font-bold border-slate-200/80 cursor-pointer">
						{i18n.isBangla ? 'রাইডার প্রোফাইল দেখুন' : 'Manage Rider Profile'}
					</Button>
				</a>
			</div>
		</div>

	{:else}
		<!-- ═══ WIZARD FORM ═══ -->

		<!-- Wizard Step Indicator -->
		<div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-5">
			<div class="flex items-center">
				{#each [
					{ n: 1, label: tr('Vehicle', 'যানবাহন') },
					{ n: 2, label: tr('Identity', 'পরিচয়') },
					{ n: 3, label: tr('Review', 'পর্যালোচনা') }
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
				<div>
					<p>{accountError}</p>
					<a href="/rider/profile" class="font-bold underline text-rose-700 mt-0.5 inline-block">{tr('Update in profile →', 'প্রোফাইলে যান →')}</a>
				</div>
			</div>
		{/if}

		<!-- ─── Step 1: Vehicle Info ─── -->
		{#if wizardStep === 1}
			<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-6 space-y-6">
				<div>
					<h2 class="text-lg font-black text-slate-900">{i18n.isBangla ? 'যানবাহনের তথ্য' : 'Vehicle Information'}</h2>
					<p class="text-xs text-slate-500 mt-0.5">{i18n.isBangla ? 'আপনি কোন ধরনের যানবাহন ব্যবহার করবেন?' : 'What type of vehicle will you be using?'}</p>
				</div>

				<!-- Vehicle Type Cards -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-slate-700">{tr('Vehicle Type', 'যানবাহনের ধরন')} <span class="text-rose-500">*</span></span>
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
								{i18n.isBangla ? 'কার্যক্রমের শহর' : 'Operating City'} <span class="text-rose-500">*</span>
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
							{i18n.isBangla ? 'গাড়ির রেজিস্ট্রেশন নম্বর' : 'Vehicle Registration Number'}
							{#if vehicleType !== 'bicycle'}<span class="text-rose-500">*</span>{/if}
						</label>
						<Input
							id="vehicle_number"
							bind:value={vehicleNumber}
							aria-invalid={fieldErrors.vehicleNumber ? 'true' : undefined}
							placeholder={i18n.isBangla ? 'যেমন: ঢাকা মেট্রো-হ-১২-৩৪৫৬' : 'e.g. Dhaka Metro-LA-12-3456'}
							class="h-11 rounded-xl text-sm {fieldErrors.vehicleNumber ? 'border-rose-400' : 'border-slate-200'}"
							oninput={() => { fieldErrors = { ...fieldErrors, vehicleNumber: undefined }; }}
						/>
						{#if vehicleType === 'bicycle'}
							<p class="text-[11px] text-slate-400">{tr('Optional for bicycles', 'সাইকেলের জন্য ঐচ্ছিক')}</p>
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
					{i18n.isBangla ? 'পরবর্তী ধাপ' : 'Next Step'}
					<ArrowRight class="w-4 h-4" />
				</Button>
			</div>
		{/if}

		<!-- ─── Step 2: Identity & License ─── -->
		{#if wizardStep === 2}
			<div class="bg-white rounded-3xl border border-slate-200 shadow-sm p-6 space-y-6">
				<div>
					<h2 class="text-lg font-black text-slate-900">{i18n.isBangla ? 'পরিচয় ও লাইসেন্স' : 'Identity & License'}</h2>
					<p class="text-xs text-slate-500 mt-0.5">{i18n.isBangla ? 'আপনার জাতীয় পরিচয়পত্র ও ড্রাইভিং লাইসেন্সের তথ্য দিন' : 'Enter your national ID and driving license details'}</p>
				</div>

				<div class="space-y-4">
					<!-- NID Number -->
					<div class="space-y-1.5">
						<label for="nid_number" class="text-xs font-bold text-slate-700 flex items-center gap-2">
							<CreditCard class="w-3.5 h-3.5 text-slate-400" />
							{i18n.isBangla ? 'জাতীয় পরিচয়পত্র (NID) নম্বর' : 'National ID (NID) Number'}
							{#if checkingNid}
								<span class="inline-flex items-center gap-1 text-[10px] text-[#5B4DFF] font-semibold">
									<span class="w-3 h-3 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></span>
									{tr('Checking...', 'যাচাই করা হচ্ছে...')}
								</span>
							{/if}
						</label>
						<Input
							id="nid_number"
							bind:value={nidNumber}
							inputmode="numeric"
							aria-invalid={fieldErrors.nid ? 'true' : undefined}
							placeholder={i18n.isBangla ? '১০, ১৩ বা ১৭ ডিজিটের NID নম্বর' : '10, 13 or 17 digit NID number'}
							class="h-11 rounded-xl text-sm font-mono {fieldErrors.nid ? 'border-rose-400 bg-rose-50/30' : 'border-slate-200'}"
							oninput={() => { fieldErrors = { ...fieldErrors, nid: undefined }; checkNidLive(); }}
						/>
						<p class="text-[11px] text-slate-400">{tr('Used for identity verification only. Kept secure.', 'এনআইডি শুধুমাত্র পরিচয় যাচাইয়ের জন্য। নিরাপদ থাকবে।')}</p>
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
							{i18n.isBangla ? 'ড্রাইভিং লাইসেন্স নম্বর' : 'Driving License Number'}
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
							{i18n.isBangla ? 'লাইসেন্স মেয়াদোত্তীর্ণ তারিখ' : 'License Expiry Date'}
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
						{i18n.isBangla ? 'পূর্ববর্তী' : 'Back'}
					</Button>
					<Button onclick={goNextStep} class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-12 rounded-xl text-sm font-bold cursor-pointer flex items-center justify-center gap-2">
						{i18n.isBangla ? 'পরবর্তী ধাপ' : 'Next Step'}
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
						<h2 class="text-lg font-black text-slate-900">{i18n.isBangla ? 'তথ্য পর্যালোচনা করুন' : 'Review Your Information'}</h2>
						<p class="text-xs text-slate-500 mt-0.5">{i18n.isBangla ? 'জমা দেওয়ার আগে সব তথ্য একবার দেখুন' : 'Check everything before submitting'}</p>
					</div>

					<div class="divide-y divide-slate-100 rounded-xl border border-slate-200 overflow-hidden">
						<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
							<span class="text-xs text-slate-500 font-semibold">{tr('Vehicle Type', 'যানবাহনের ধরন')}</span>
							<span class="text-xs font-bold text-slate-900">{vehicleLabel(vehicleType)}</span>
						</div>
						{#if cities.length > 0 && cityId}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{tr('City', 'শহর')}</span>
								<span class="text-xs font-bold text-slate-900">{cities.find(c => c.id === cityId)?.name || cityId}</span>
							</div>
						{/if}
						{#if vehicleNumber}
							<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
								<span class="text-xs text-slate-500 font-semibold">{tr('Vehicle Number', 'গাড়ির নম্বর')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{vehicleNumber}</span>
							</div>
						{/if}
						{#if licenseNumber}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{tr('License Number', 'লাইসেন্স নম্বর')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{licenseNumber}</span>
							</div>
						{/if}
						{#if licenseExpiry}
							<div class="flex items-center justify-between px-4 py-3 bg-slate-50/50">
								<span class="text-xs text-slate-500 font-semibold">{tr('License Expiry', 'লাইসেন্স মেয়াদ')}</span>
								<span class="text-xs font-bold text-slate-900">{new Date(licenseExpiry).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'long', year: 'numeric' })}</span>
							</div>
						{/if}
						{#if nidNumber}
							<div class="flex items-center justify-between px-4 py-3">
								<span class="text-xs text-slate-500 font-semibold">{tr('NID Number', 'NID নম্বর')}</span>
								<span class="text-xs font-bold text-slate-900 font-mono">{'*'.repeat(Math.max(0, toAsciiDigits(nidNumber).replace(/[\s-]/g, '').length - 4)) + toAsciiDigits(nidNumber).replace(/[\s-]/g, '').slice(-4)}</span>
							</div>
						{/if}
					</div>

					<div class="flex gap-3">
						<button onclick={() => { wizardStep = 1; fieldErrors = {}; }} class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer">
							{tr('← Edit vehicle', '← যানবাহন সম্পাদন')}
						</button>
						<span class="text-slate-200 select-none">|</span>
						<button onclick={() => { wizardStep = 2; fieldErrors = {}; }} class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer">
							{tr('Edit identity →', 'পরিচয় সম্পাদন →')}
						</button>
					</div>
				</div>

				<!-- Info notice -->
				<div class="flex items-start gap-3 p-4 rounded-xl bg-blue-50 border border-blue-200">
					<Shield class="w-4 h-4 text-blue-600 mt-0.5 shrink-0" />
					<p class="text-xs text-blue-800 leading-relaxed">
						{i18n.isBangla
							? 'আবেদন জমার পরে আপনাকে ৫টি ডকুমেন্ট আপলোড করতে হবে: NID সামনে/পেছনে, ড্রাইভিং লাইসেন্স, গাড়ির ছবি ও সেলফি।'
							: "After submitting, you'll upload 5 documents: NID front/back, driving license, vehicle photo, and a selfie."}
					</p>
				</div>

				<div class="flex gap-3">
					<Button type="button" variant="outline" onclick={() => { wizardStep = 2; fieldErrors = {}; }} class="flex-none h-12 px-5 rounded-xl text-sm font-bold border-slate-200 cursor-pointer">
						{i18n.isBangla ? 'পূর্ববর্তী' : 'Back'}
					</Button>
					<Button
						onclick={() => (showApplyConfirm = true)}
						disabled={submitting}
						class="flex-1 bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-12 rounded-xl text-sm font-bold cursor-pointer flex items-center justify-center gap-2 disabled:opacity-60"
					>
						{i18n.isBangla ? 'আবেদন জমা দিন' : 'Submit Application'}
					</Button>
				</div>

				{#if showReapplyForm}
					<div class="text-center">
						<button onclick={() => (showReapplyForm = false)} class="text-xs text-slate-400 hover:text-slate-600 cursor-pointer">
							{i18n.isBangla ? 'বাতিল করুন' : 'Cancel'}
						</button>
					</div>
				{/if}
			</div>
		{/if}

	{/if}

</div>

<ConfirmSubmitModal
	open={showApplyConfirm}
	title={i18n.isBangla ? 'আবেদনটি এখন জমা দেবেন?' : 'Submit your application?'}
	description={i18n.isBangla ? 'আবেদন জমা হলে আপনাকে ৫টি ডকুমেন্ট আপলোড করতে হবে।' : "After submitting, you'll need to upload 5 verification documents."}
	loading={submitting}
	onConfirm={() => { showApplyConfirm = false; submitApplication(); }}
	onCancel={() => (showApplyConfirm = false)}
/>
</div>
