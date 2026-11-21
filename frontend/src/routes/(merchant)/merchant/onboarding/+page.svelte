<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError, formatApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
		ChevronRight
	} from 'lucide-svelte';
	import {
		AREA_PRESETS,
		isInsideBangladesh,
		normalizeBdPhone,
		presetText,
		searchPlaces,
		type PlaceSuggestion
	} from '../_lib/places';

	interface MerchantApp {
		id: string;
		status: string;
		business_name: string;
		business_type: string;
		store_phone?: string;
		full_address?: string;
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
			label: i18n.isBangla ? 'ব্যবসার তথ্য' : 'Business Info',
			sublabel: i18n.isBangla ? 'নাম, ধরন ও ফোন' : 'Name, type & phone'
		},
		{
			n: 2,
			icon: MapPin,
			label: i18n.isBangla ? 'অবস্থান' : 'Location',
			sublabel: i18n.isBangla ? 'ঠিকানা ও ম্যাপ' : 'Address & map'
		},
		{
			n: 3,
			icon: FileText,
			label: i18n.isBangla ? 'কাগজপত্র' : 'Documents',
			sublabel: i18n.isBangla ? 'লাইসেন্স, NID, TIN' : 'License, NID, TIN'
		},
		{
			n: 4,
			icon: CreditCard,
			label: i18n.isBangla ? 'পেআউট তথ্য' : 'Payout Info',
			sublabel: i18n.isBangla ? 'ব্যাংক ও MFS' : 'Bank & MFS'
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

	let isDriver = $derived(auth.user?.role === 'driver');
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
						fieldErrors.nid_number = i18n.isBangla
							? 'এই এনআইডি নম্বরটি ইতিমধ্যে অন্য একজন অনুমোদিত পার্টনার ব্যবহার করছেন।'
							: 'This NID is already registered to another approved partner.';
					}
					if (res.data.phone_taken) {
						fieldErrors.store_phone = i18n.isBangla
							? 'এই ফোন নম্বরটি ইতিমধ্যে একটি রেস্তোরাঁয় ব্যবহৃত হচ্ছে।'
							: 'This phone number is already registered to another merchant.';
					}
					if (res.data.trade_license_taken) {
						fieldErrors.trade_license = i18n.isBangla
							? 'এই ট্রেড লাইসেন্স নম্বরটি ইতিমধ্যে নিবন্ধিত রয়েছে।'
							: 'This trade license is already registered to another business.';
					}
				}
			} catch {
				/* ignore background check error */
			} finally {
				checkingAvailability = false;
			}
		}, 400);
	}

	const DOC_TYPES = $derived([
		{ key: 'trade_license', label: i18n.isBangla ? 'ট্রেড লাইসেন্স কপি' : 'Trade License Copy', mandatory: true },
		{ key: 'nid_front', label: i18n.isBangla ? 'NID সামনের দিক' : 'NID Front', mandatory: true },
		{ key: 'nid_back', label: i18n.isBangla ? 'NID পেছনের দিক' : 'NID Back', mandatory: true },
		{ key: 'tin_cert', label: i18n.isBangla ? 'TIN সার্টিফিকেট' : 'TIN Certificate', mandatory: false },
		{ key: 'store_photo', label: i18n.isBangla ? 'দোকান / কিচেনের ছবি' : 'Store / Kitchen Photo', mandatory: false }
	]);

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

	let form = $state({
		business_name: '',
		business_type: 'restaurant',
		store_phone: '',
		full_address: '',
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

	// ── Step validation — only validates the CURRENT step before advancing ──
	function validateStep(step: number): boolean {
		const errors: typeof fieldErrors = {};

		if (step === 1) {
			if (!form.business_name.trim()) {
				errors.business_name = i18n.isBangla ? 'ব্যবসার নাম দিন' : 'Enter business name';
			}
			const cleanPhone = normalizeBdPhone(form.store_phone);
			if (!cleanPhone) {
				errors.store_phone = i18n.isBangla
					? 'সঠিক বাংলাদেশী মোবাইল নম্বর দিন (০১XXXXXXXXX)'
					: 'Enter a valid Bangladeshi mobile number (01XXXXXXXXX)';
			}
		}

		if (step === 2) {
			if (!form.full_address.trim()) {
				errors.full_address = i18n.isBangla ? 'স্টোরের পূর্ণ ঠিকানা দিন' : 'Enter store full address';
			}
			if (
				form.latitude === null ||
				form.longitude === null ||
				!isInsideBangladesh(form.latitude, form.longitude)
			) {
				errors.location = i18n.isBangla
					? 'বাংলাদেশের অভ্যন্তরে স্টোরের সঠিক অবস্থান নির্বাচন করুন'
					: 'Select a valid store location inside Bangladesh';
			}
		}

		if (Object.keys(errors).length > 0) {
			fieldErrors = errors;
			toast.error(i18n.isBangla ? 'অনুগ্রহ করে সকল আবশ্যকীয় তথ্য পূরণ করুন' : 'Please fill in all required fields');
			return false;
		}

		fieldErrors = {};
		return true;
	}

	// Back never validates — data is kept in $state and survives step changes
	function goNextStep() {
		if (!validateStep(currentStep)) return;
		currentStep = Math.min(currentStep + 1, TOTAL_STEPS);
	}

	function goPrevStep() {
		currentStep = Math.max(currentStep - 1, 1);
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
		}, 300);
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
		{ value: 'restaurant', label: i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurant' },
		{ value: 'grocery', label: i18n.isBangla ? 'গ্রোসারি' : 'Grocery' },
		{ value: 'pharmacy', label: i18n.isBangla ? 'ফার্মেসি' : 'Pharmacy' },
		{ value: 'fashion', label: i18n.isBangla ? 'ফ্যাশন' : 'Fashion' },
		{ value: 'electronics', label: i18n.isBangla ? 'ইলেকট্রনিক্স' : 'Electronics' },
		{ value: 'retail', label: i18n.isBangla ? 'রিটেইল' : 'Retail' },
		{ value: 'cloud_kitchen', label: i18n.isBangla ? 'ক্লাউড কিচেন' : 'Cloud Kitchen' }
	]);

	function getStatusConfig(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'documents_uploaded':
				return { label: bn ? 'ডকুমেন্ট আপলোড সম্পন্ন' : 'Documents Uploaded', color: 'bg-blue-100 text-blue-700 border-blue-200', icon: FileText };
			case 'under_review':
				return { label: bn ? 'পর্যালোচনাধীন' : 'Under Review', color: 'bg-purple-100 text-purple-700 border-purple-200', icon: Clock };
			case 'approved':
				return { label: bn ? 'অনুমোদিত' : 'Approved', color: 'bg-emerald-100 text-emerald-700 border-emerald-200', icon: CheckCircle2 };
			case 'rejected':
				return { label: bn ? 'প্রত্যাখ্যাত' : 'Rejected', color: 'bg-rose-100 text-rose-700 border-rose-200', icon: XCircle };
			default:
				return { label: bn ? 'অপেক্ষমান' : 'Pending', color: 'bg-amber-100 text-amber-700 border-amber-200', icon: Clock };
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
			form.store_phone = application.store_phone || '';
			form.full_address = application.full_address || '';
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
		if (isDriver) {
			toast.error(
				i18n.isBangla
					? 'রাইডার অ্যাকাউন্ট দিয়ে মার্চেন্ট আবেদন করা যাবে না।'
					: 'Rider accounts cannot register as merchants.'
			);
			return;
		}

		fieldErrors = {};
		const allErrors: typeof fieldErrors = {};

		if (!form.business_name.trim()) allErrors.business_name = i18n.isBangla ? 'ব্যবসার নাম দিন' : 'Enter business name';
		const cleanPhone = normalizeBdPhone(form.store_phone);
		if (!cleanPhone) allErrors.store_phone = i18n.isBangla ? 'সঠিক মোবাইল নম্বর দিন' : 'Enter a valid mobile number';
		if (!form.full_address.trim()) allErrors.full_address = i18n.isBangla ? 'ঠিকানা দিন' : 'Enter store address';
		if (form.latitude === null || form.longitude === null || !isInsideBangladesh(form.latitude, form.longitude)) {
			allErrors.location = i18n.isBangla ? 'বৈধ লোকেশন নির্বাচন করুন' : 'Select a valid location';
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
					if (checkRes.data.nid_taken) allErrors.nid_number = i18n.isBangla ? 'এই এনআইডি নম্বরটি ইতিমধ্যে নিবন্ধিত।' : 'This NID is already registered.';
					if (checkRes.data.phone_taken) allErrors.store_phone = i18n.isBangla ? 'এই ফোন নম্বরটি ইতিমধ্যে নিবন্ধিত।' : 'This phone is already registered.';
					if (checkRes.data.trade_license_taken) allErrors.trade_license = i18n.isBangla ? 'এই ট্রেড লাইসেন্সটি ইতিমধ্যে নিবন্ধিত।' : 'This trade license is already registered.';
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
			toast.error(i18n.isBangla ? 'কিছু তথ্যে সমস্যা আছে, সংশোধন করুন' : 'Please correct the highlighted errors');
			return;
		}

		submitting = true;
		try {
			const payload = {
				...form,
				store_phone: cleanPhone ? `+88${cleanPhone}` : form.store_phone.trim(),
				full_address: form.full_address.trim()
			};
			const res = await api.post<MerchantApp>('/restaurants/onboarding', payload);
			if (res.success && res.data) {
				toast.success(i18n.isBangla ? 'আবেদন জমা দেওয়া হয়েছে!' : 'Application submitted!');
				application = res.data;
				showReapplyForm = false;
				currentStep = 1;
			} else {
				toast.error(formatApiError(res.error || res.message, i18n.isBangla ? 'সমস্যা হয়েছে' : 'Failed to submit application'));
			}
		} catch (err) {
			toast.error(formatApiError(err, i18n.isBangla ? 'সার্ভারে সমস্যা হয়েছে' : 'Server error'));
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
				toast.success(i18n.isBangla ? 'আবেদন রিভিউয়ের জন্য জমা হয়েছে!' : 'Application submitted for review!');
			} else {
				toast.error(formatApiError(res.error || res.message, i18n.isBangla ? 'জমা দেওয়া যায়নি' : 'Could not submit'));
			}
		} catch (err) {
			if (err instanceof ApiError && err.code === 'documents_missing') {
				toast.error(i18n.isBangla ? 'আগে সব আবশ্যক ডকুমেন্ট আপলোড করুন' : 'Upload every required document first');
				await loadStatus(true);
			} else {
				toast.error(formatApiError(err, i18n.isBangla ? 'সার্ভারে সমস্যা হয়েছে' : 'Server error'));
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
	<title>{i18n.isBangla ? 'মার্চেন্ট অনবোর্ডিং' : 'Merchant Onboarding'} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight">
				{i18n.isBangla ? 'মার্চেন্ট অনবোর্ডিং ও ভেরিফিকেশন' : 'Merchant Onboarding & Verification'}
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'KYB ভেরিফিকেশন ও ব্যবসা নিবন্ধনের মাধ্যমে আপনার স্টোর চালু করুন'
					: 'Complete business registration and KYB verification to start selling'}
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
			{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- Offline notice -->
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

	{#if isDriver && !application}
		<!-- Driver block -->
		<div class="p-6 rounded-3xl bg-amber-50 border-2 border-amber-300 shadow-sm space-y-4">
			<div class="flex items-start gap-4">
				<div class="w-12 h-12 rounded-2xl bg-amber-100 border border-amber-300 text-amber-700 flex items-center justify-center shrink-0">
					<AlertTriangle class="w-6 h-6" />
				</div>
				<div class="space-y-1">
					<h3 class="text-base font-bold text-slate-900">{i18n.isBangla ? 'রাইডার একাউন্ট দিয়ে মার্চেন্ট আবেদন সম্ভব নয়' : 'Rider Accounts Cannot Register as Merchants'}</h3>
					<p class="text-xs text-slate-600 leading-relaxed">
						{i18n.isBangla
							? 'আপনার অ্যাকাউন্টটি বর্তমানে রাইডার হিসেবে প্ল্যাটফর্মে সক্রিয়। মার্চেন্ট বা রেস্তোরাঁ পরিচালনার জন্য পৃথক কাস্টমার অ্যাকাউন্ট আবশ্যক।'
							: 'This account is registered as a delivery rider. To manage a merchant store, sign in with a customer account.'}
					</p>
				</div>
			</div>
			<div class="flex items-center gap-3">
				<Button onclick={() => auth.logout()} class="rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold h-9">
					{i18n.isBangla ? 'লগআউট করে কাস্টমার একাউন্ট খুলুন' : 'Logout & Switch Account'}
				</Button>
				<Button variant="outline" onclick={() => goto('/')} class="rounded-xl border-slate-200 text-xs font-semibold h-9">
					{i18n.isBangla ? 'হোমপেজে ফিরে যান' : 'Back to Home'}
				</Button>
			</div>
		</div>

	{:else if loading}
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
							<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{i18n.isBangla ? 'আপনার আবেদন' : 'Your application'}</p>
							<h2 class="truncate text-xl font-black text-slate-900">{application.business_name}</h2>
							<p class="text-xs capitalize text-slate-500">
								{application.business_type} · {new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}
							</p>
						</div>
					</div>
					<Badge class="{sc.color} flex items-center gap-1.5 px-3 py-1 text-xs font-bold">
						<ScIcon class="h-3.5 w-3.5" />
						<span>{sc.label}</span>
					</Badge>
				</div>
				<div class="relative mt-7">
					<OnboardingStepper {steps} ariaLabel={i18n.isBangla ? 'অনবোর্ডিং ধাপ' : 'Onboarding progress'} />
				</div>
			</section>

			{#if application.status === 'approved'}
				<div class="p-5 rounded-2xl bg-gradient-to-r from-emerald-50 via-teal-50 to-emerald-50 border border-emerald-300 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="status" aria-live="polite">
					<div class="space-y-1">
						<div class="flex items-center gap-2 text-emerald-800 font-black text-base">
							<CheckCircle2 class="w-5 h-5 text-emerald-600 shrink-0" />
							<span>{i18n.isBangla ? 'অভিনন্দন! আপনার মার্চেন্ট আবেদন অনুমোদিত হয়েছে' : 'Congratulations! Your Merchant Application is Approved'}</span>
						</div>
						<p class="text-xs text-emerald-700 leading-relaxed">
							{i18n.isBangla ? 'আপনার অ্যাকাউন্টটি এখন মার্চেন্ট হিসেবে প্রস্তুত।' : 'Your business is ready. Open your merchant portal to manage orders and settings.'}
						</p>
					</div>
					<Button onclick={goToMerchantDashboard} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs h-10 px-5 rounded-xl shadow-md shadow-emerald-500/20 shrink-0 gap-2 cursor-pointer">
						<span>{i18n.isBangla ? 'মার্চেন্ট পোর্টালে যান' : 'Go to Merchant Portal'}</span>
						<ArrowRight class="w-4 h-4" />
					</Button>
				</div>
			{/if}

			{#if application.status === 'rejected'}
				<div class="p-5 rounded-2xl bg-rose-50 border border-rose-300 flex flex-col sm:flex-row sm:items-center justify-between gap-4" role="alert" aria-live="assertive">
					<div class="flex items-start gap-3">
						<AlertTriangle class="w-5 h-5 text-rose-600 mt-0.5 shrink-0" />
						<div>
							<h3 class="text-sm font-black text-rose-900">{i18n.isBangla ? 'আবেদনটি প্রত্যাখ্যান করা হয়েছে' : 'Application Rejected'}</h3>
							{#if application.rejection_reason}
								<p class="text-xs font-semibold text-rose-700 mt-1 bg-white/70 p-2.5 rounded-lg border border-rose-200">
									<span class="font-bold text-rose-900">{i18n.isBangla ? 'কারণ: ' : 'Reason: '}</span>
									{application.rejection_reason}
								</p>
							{/if}
							<p class="text-xs text-rose-600 mt-2">{i18n.isBangla ? 'সঠিক তথ্য ও কাগজপত্র আপডেট করে আবার আবেদন করুন।' : 'Update your details and re-submit.'}</p>
						</div>
					</div>
					<Button onclick={startReapply} class="bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs h-10 px-4 rounded-xl shadow-md shadow-rose-500/20 shrink-0 cursor-pointer">
						{i18n.isBangla ? 'আবার আবেদন করুন' : 'Re-apply'}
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
						{i18n.isBangla ? 'KYB ভেরিফিকেশন ডকুমেন্ট' : 'KYB verification documents'}
					</h3>
					<p class="mt-0.5 text-xs text-slate-500">
						{i18n.isBangla ? 'পরিষ্কার ছবি দিন। * চিহ্নিতগুলো আবশ্যক।' : 'Use clear photos. Items marked * are required.'}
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
				<h3 class="mb-3 text-base font-black text-slate-900">{i18n.isBangla ? 'ব্যবসার তথ্য' : 'Business details'}</h3>
				<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{i18n.isBangla ? 'ব্যবসার নাম' : 'Business Name'}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 truncate">{application.business_name}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{i18n.isBangla ? 'ব্যবসার ধরন' : 'Business Type'}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 capitalize">{application.business_type}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{i18n.isBangla ? 'স্টোর ফোন' : 'Store Phone'}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 font-mono truncate">{application.store_phone || '—'}</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5 md:col-span-2">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{i18n.isBangla ? 'স্টোরের ঠিকানা' : 'Store Address'}</p>
						<p class="text-sm font-bold text-slate-900 mt-0.5 truncate">
							{application.full_address || '—'}
							{#if application.latitude && application.longitude}
								<span class="text-xs font-mono font-normal text-slate-500 ml-1">({application.latitude.toFixed(4)}, {application.longitude.toFixed(4)})</span>
							{/if}
						</p>
					</div>
					<div class="bg-slate-50 border border-slate-200/80 rounded-xl p-3.5">
						<p class="text-[10px] text-slate-500 font-bold uppercase">{i18n.isBangla ? 'জমা দেওয়ার তারিখ' : 'Submitted'}</p>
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
							? (i18n.isBangla ? 'পুনরায় আবেদন জমা দিন' : 'Submit New Application')
							: (i18n.isBangla ? 'নতুন মার্চেন্ট আবেদন' : 'New Merchant Application')}
					</h2>
					<p class="text-xs text-slate-400 mt-0.5">
						{i18n.isBangla
							? 'ধাপে ধাপে তথ্য পূরণ করুন — যেকোনো সময় পেছনে ফিরে সংশোধন করা যাবে'
							: 'Fill in steps — go back any time without losing your data'}
					</p>
				</div>
				{#if showReapplyForm}
					<Button type="button" variant="ghost" size="sm" onclick={cancelReapply} class="text-xs text-slate-500 hover:text-slate-800 cursor-pointer shrink-0">
						{i18n.isBangla ? 'পূর্বের স্ট্যাটাসে ফিরুন' : 'Back to status'}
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
								title={isDone ? (i18n.isBangla ? 'এই ধাপে ফিরে যান' : 'Go back to this step') : undefined}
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
					{i18n.isBangla ? 'ধাপ' : 'Step'} {currentStep} / {TOTAL_STEPS} —
					<span class="text-[#5B4DFF] font-bold">{stepMeta[currentStep - 1].label}</span>
					<span class="text-slate-400"> · {stepMeta[currentStep - 1].sublabel}</span>
				</p>
			</div>

			<!-- Admin notice -->
			{#if isAdminUser}
				<div class="mx-6 mt-4 p-3.5 rounded-xl bg-violet-50/80 border border-violet-200 flex items-center gap-3 text-xs text-[#5B4DFF]">
					<Building2 class="w-4 h-4 shrink-0" />
					<span>
						<span class="font-bold">{i18n.isBangla ? '👑 প্ল্যাটফর্ম অ্যাডমিন মোড:' : '👑 Platform Admin Mode:'}</span>
						<span class="ml-1 text-slate-600">{i18n.isBangla ? 'আপনি অ্যাডমিন হিসেবে মার্চেন্ট স্টোরের আবেদন করছেন।' : 'Applying as administrator — full admin privileges retained after approval.'}</span>
					</span>
				</div>
			{/if}

			<!-- Step Content -->
			<div class="p-6 min-h-[300px]">

				{#if currentStep === 1}
					<!-- ── Step 1: Business Info ── -->
					<div class="space-y-5">
						<div>
							<label for="merchant-biz-name" class="block text-xs font-bold text-slate-700 mb-1.5">
								{i18n.isBangla ? 'ব্যবসার নাম *' : 'Business Name *'}
							</label>
							<input
								id="merchant-biz-name"
								type="text"
								bind:value={form.business_name}
								oninput={() => (fieldErrors = { ...fieldErrors, business_name: undefined })}
								placeholder={i18n.isBangla ? 'যেমন: কাচ্চি ভাই - ধানমন্ডি' : 'e.g. Kacchi Bhai - Dhanmondi'}
								class="w-full px-3.5 py-2.5 rounded-xl border text-sm focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] outline-none {fieldErrors.business_name ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
							/>
							{#if fieldErrors.business_name}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.business_name}</p>
							{/if}
						</div>

						<div>
							<label for="merchant-biz-type" class="block text-xs font-bold text-slate-700 mb-1.5">
								{i18n.isBangla ? 'ব্যবসার ধরন *' : 'Business Type *'}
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
								{i18n.isBangla ? 'স্টোর মোবাইল নম্বর (অর্ডার ও রাইডার যোগাযোগের জন্য) *' : 'Store Mobile Number (for orders & riders) *'}
							</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
								<input
									id="merchant-store-phone"
									type="tel"
									bind:value={form.store_phone}
									oninput={() => { fieldErrors = { ...fieldErrors, store_phone: undefined }; checkAvailabilityLive(); }}
									placeholder="01XXXXXXXXX"
									class="w-full pl-9 pr-3 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-mono {fieldErrors.store_phone ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
								/>
							</div>
							{#if fieldErrors.store_phone}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.store_phone}</p>
							{:else}
								<p class="text-[10px] text-slate-500 mt-1">{i18n.isBangla ? '১১ ডিজিটের বাংলাদেশী মোবাইল নম্বর (যেমন: 017XXXXXXXX)' : '11-digit Bangladeshi mobile number (e.g. 017XXXXXXXX)'}</p>
							{/if}
						</div>
					</div>

				{:else if currentStep === 2}
					<!-- ── Step 2: Location ── -->
					<div class="space-y-4">
						<div class="relative">
							<label for="merchant-full-address" class="block text-xs font-bold text-slate-700 mb-1.5">
								{i18n.isBangla ? 'স্টোরের পূর্ণ ঠিকানা ও ম্যাপ লোকেশন *' : 'Store Full Address & Map Location *'}
							</label>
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
									placeholder={i18n.isBangla ? 'ঠিকানা লিখুন বা এলাকা সার্চ করুন...' : 'Type address or search area...'}
									class="w-full pl-9 pr-3 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] {fieldErrors.full_address ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200 bg-white'}"
								/>
							</div>
							{#if fieldErrors.full_address}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.full_address}</p>
							{/if}

							{#if suggOpen && suggestions.length > 0}
								<div class="absolute z-20 top-full left-0 right-0 mt-1 bg-white border border-slate-200 rounded-xl shadow-lg max-h-56 overflow-y-auto divide-y divide-slate-100">
									{#each suggestions as sugg}
										<button type="button" onclick={() => pickSuggestion(sugg)} class="w-full text-left px-3.5 py-2.5 hover:bg-slate-50 flex items-start gap-2.5 transition-colors cursor-pointer">
											<MapPin class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
											<div class="min-w-0">
												<p class="text-xs font-semibold text-slate-800 leading-snug">{sugg.display_name}</p>
												<p class="text-[10px] text-slate-400 font-mono mt-0.5">Lat: {sugg.lat.toFixed(4)}, Lng: {sugg.lng.toFixed(4)}</p>
											</div>
										</button>
									{/each}
								</div>
							{/if}
						</div>

						<div class="space-y-2">
							<span class="text-[10px] font-bold text-slate-500 uppercase tracking-wide">{i18n.isBangla ? 'জনপ্রিয় এলাকা থেকে দ্রুত বাছুন:' : 'Quick Select Popular Area:'}</span>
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

						{#if form.latitude !== null && form.longitude !== null && isInsideBangladesh(form.latitude, form.longitude)}
							<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 flex items-center justify-between text-xs text-emerald-800">
								<div class="flex items-center gap-2">
									<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
									<span class="font-bold">{i18n.isBangla ? 'অবস্থান নিশ্চিত হয়েছে' : 'Location verified'}:</span>
									<span class="font-mono text-[11px]">Lat: {form.latitude.toFixed(6)}, Lng: {form.longitude.toFixed(6)}</span>
								</div>
								<Badge variant="outline" class="bg-emerald-100 text-emerald-800 border-emerald-300 text-[10px] font-bold">{i18n.isBangla ? 'বাংলাদেশ' : 'Bangladesh'}</Badge>
							</div>
						{:else}
							<div class="p-3 rounded-xl border {fieldErrors.location ? 'bg-rose-50 border-rose-300 text-rose-800' : 'bg-amber-50/60 border-amber-200 text-amber-800'} text-xs flex items-center gap-2">
								<AlertTriangle class="w-4 h-4 {fieldErrors.location ? 'text-rose-600' : 'text-amber-600'} shrink-0" />
								<span>{fieldErrors.location || (i18n.isBangla ? 'উপরের তালিকা বা সার্চ থেকে সঠিক লোকেশন নির্বাচন করুন' : 'Select a location from suggestions or presets above')}</span>
							</div>
						{/if}
					</div>

				{:else if currentStep === 3}
					<!-- ── Step 3: Business Documents ── -->
					<div class="space-y-5">
						<p class="text-xs text-slate-500 leading-relaxed p-3.5 bg-slate-50 rounded-xl border border-slate-200">
							{i18n.isBangla
								? 'এই তথ্যগুলো ঐচ্ছিক হলেও প্রদান করলে আবেদন দ্রুত অনুমোদিত হয়। ডকুমেন্টের ছবি আবেদন জমার পরে আলাদাভাবে আপলোড করা যাবে।'
								: 'These fields are optional but speed up approval. Document photos can be uploaded separately after submission.'}
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label for="form-trade-license" class="block text-xs font-bold text-slate-700 mb-1.5">
									{i18n.isBangla ? 'ট্রেড লাইসেন্স নম্বর' : 'Trade License Number'}
								</label>
								<input
									id="form-trade-license"
									type="text"
									bind:value={form.trade_license}
									oninput={() => { fieldErrors = { ...fieldErrors, trade_license: undefined }; checkAvailabilityLive(); }}
									placeholder="TRAD/DNCC/12345/2026"
									class="w-full px-3.5 py-2.5 rounded-xl border text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white {fieldErrors.trade_license ? 'border-rose-400 bg-rose-50/20' : 'border-slate-200'}"
								/>
								{#if fieldErrors.trade_license}
									<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.trade_license}</p>
								{/if}
							</div>
							<div>
								<label for="form-tin-number" class="block text-xs font-bold text-slate-700 mb-1.5">
									{i18n.isBangla ? 'TIN নম্বর' : 'TIN Number'}
								</label>
								<input
									id="form-tin-number"
									type="text"
									bind:value={form.tin_number}
									placeholder="123456789012"
									class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white"
								/>
							</div>
							<div class="sm:col-span-2">
								<label for="form-nid-number" class="block text-xs font-bold text-slate-700 mb-1.5">
									{i18n.isBangla ? 'মালিকের NID নম্বর' : 'Owner NID Number'}
								</label>
								<input
									id="form-nid-number"
									type="text"
									bind:value={form.nid_number}
									oninput={() => { fieldErrors = { ...fieldErrors, nid_number: undefined }; checkAvailabilityLive(); }}
									placeholder={i18n.isBangla ? '১০ বা ১৭ ডিজিট NID নম্বর' : '10 or 17 digit NID number'}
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
								<span>{i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট তথ্য' : 'Bank Account Information'}</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label for="form-bank-name" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{i18n.isBangla ? 'ব্যাংকের নাম' : 'Bank Name'}</label>
									<input id="form-bank-name" type="text" bind:value={form.bank_name} placeholder="City Bank, BRAC Bank"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white" />
								</div>
								<div>
									<label for="form-bank-account" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number'}</label>
									<input id="form-bank-account" type="text" bind:value={form.bank_account} placeholder="1234567890"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
								<div class="sm:col-span-2">
									<label for="form-bank-routing" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{i18n.isBangla ? 'রাউটিং নম্বর' : 'Routing Number'}</label>
									<input id="form-bank-routing" type="text" bind:value={form.bank_routing} placeholder="225272635"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
							</div>
						</div>

						<div class="space-y-3">
							<div class="flex items-center gap-2 text-xs font-bold text-slate-700">
								<Smartphone class="w-4 h-4 text-[#5B4DFF]" />
								<span>{i18n.isBangla ? 'মোবাইল ফিন্যান্সিয়াল সার্ভিস (MFS)' : 'Mobile Financial Services (MFS)'}</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label for="form-mfs-provider" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{i18n.isBangla ? 'MFS প্রোভাইডার' : 'MFS Provider'}</label>
									<select id="form-mfs-provider" bind:value={form.mfs_provider}
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white">
										<option value="">{i18n.isBangla ? 'MFS প্রোভাইডার বেছে নিন' : 'Select Provider'}</option>
										<option value="bkash">বিকাশ (bKash)</option>
										<option value="nagad">নগদ (Nagad)</option>
										<option value="rocket">রকেট (Rocket)</option>
									</select>
								</div>
								<div>
									<label for="form-mfs-number" class="block text-[11px] font-semibold text-slate-600 mb-1.5">{i18n.isBangla ? 'MFS মার্চেন্ট/পার্সোনাল নম্বর' : 'MFS Mobile Number'}</label>
									<input id="form-mfs-number" type="text" bind:value={form.mfs_number} placeholder="01XXXXXXXXX"
										class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] bg-white font-mono" />
								</div>
							</div>
						</div>

						<!-- Pre-submit summary -->
						<div class="p-4 bg-slate-50 rounded-xl border border-slate-200 space-y-2">
							<p class="text-[11px] font-bold text-slate-600 uppercase tracking-wide">{i18n.isBangla ? 'জমার আগে সংক্ষিপ্ত পর্যালোচনা' : 'Summary before submission'}</p>
							<div class="grid grid-cols-2 gap-x-4 gap-y-1.5 text-xs">
								<div class="text-slate-500">{i18n.isBangla ? 'ব্যবসার নাম' : 'Business'}</div>
								<div class="font-semibold text-slate-900 truncate">{form.business_name || '—'}</div>
								<div class="text-slate-500">{i18n.isBangla ? 'ধরন' : 'Type'}</div>
								<div class="font-semibold text-slate-900 capitalize">{form.business_type}</div>
								<div class="text-slate-500">{i18n.isBangla ? 'ফোন' : 'Phone'}</div>
								<div class="font-mono text-slate-900">{form.store_phone || '—'}</div>
								<div class="text-slate-500">{i18n.isBangla ? 'ঠিকানা' : 'Address'}</div>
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
						{i18n.isBangla ? 'পেছনে' : 'Back'}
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
						{i18n.isBangla ? 'পরবর্তী ধাপ' : 'Next Step'}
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
						{i18n.isBangla ? 'আবেদন জমা দিন' : 'Submit Application'}
					</Button>
				{/if}
			</div>

		</div>
	{/if}
</div>

<ConfirmSubmitModal
	open={showApplyConfirm}
	title={i18n.isBangla ? 'আবেদনটি এখন জমা দেবেন?' : 'Submit your application?'}
	description={i18n.isBangla ? 'আবেদন জমা হলে আপনার রেস্টুরেন্টের তথ্য রিভিউতে যাবে।' : "Your restaurant details will go to the admin team for review."}
	loading={submitting}
	onConfirm={() => { showApplyConfirm = false; submitApplication(); }}
	onCancel={() => (showApplyConfirm = false)}
/>
