<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError, formatApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { toast } from 'svelte-sonner';
	import DocumentCard from '$lib/components/onboarding/DocumentCard.svelte';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import OnboardingStepper, { type Step } from '$lib/components/onboarding/OnboardingStepper.svelte';
	import SubmitReviewBar from '$lib/components/onboarding/SubmitReviewBar.svelte';
	import ConfirmSubmitModal from '$lib/components/onboarding/ConfirmSubmitModal.svelte';
	import DynamicKycForm, { type KycDocRecord } from '$lib/components/shared/DynamicKycForm.svelte';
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
	import { loadAreaPresets } from '$lib/data/service-areas.svelte';
	import { getAllBusinessTypes } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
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

	/** Minimal shape of GET /services/tree, country-scoped — each service's `config` is the
	 * admin-authored `country_services.config` JSONB, which may carry `kyc_documents`. */
	interface KycDocConfig {
		key: string;
		label: string;
		required: boolean;
	}
	interface OnboardingTreeService {
		slug: string;
		config?: { kyc_documents?: KycDocConfig[] };
	}
	interface OnboardingTreeVertical {
		slug: string;
		services: OnboardingTreeService[];
	}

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
	let dynamicKycDocs = $state<Record<string, KycDocRecord>>({});

	async function handleDynamicKycUpload(doc: KycDocRecord) {
		if (!application) return;
		try {
			await api.post('/restaurants/onboarding/docs', {
				doc_type: doc.doc_code,
				file_url: doc.file_url,
				document_number: doc.document_number,
				issued_at: doc.issued_at,
				expires_at: doc.expires_at
			});
		} catch {
			// saved locally in dynamicKycDocs until application exists
		}
	}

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

	// MFS (bKash/Nagad/Rocket) is a Bangladesh-only mobile-wallet rail; hide it entirely for other
	// countries rather than showing irrelevant local payment providers to a UK/US merchant.
	const supportsMfs = $derived.by(() => (form.country_code || country.code || 'BD') === 'BD');
	// Pharmacy stores need a Drug License on top of the normal trade-license/ID set, in every
	// country; every other vertical is unaffected (doc list unchanged).
	const isPharmacyType = $derived.by(() => form.business_type === 'pharmacy');

	// Super-Admin-configured KYC document requirements, scoped to the selected country +
	// business type/service. Loaded from the public services tree (same endpoint the
	// merchant registration page already uses) so a country/service without any configured
	// `kyc_documents` falls back to the hardcoded country defaults below unchanged.
	let kycServiceTree = $state<OnboardingTreeVertical[]>([]);
	let kycTreeFetchSeq = 0;
	async function loadKycServiceTree(countryCode: string) {
		const seq = ++kycTreeFetchSeq;
		try {
			const res = await api.get<OnboardingTreeVertical[]>('/services/tree', {
				'X-Country-Code': (countryCode || 'BD').toUpperCase()
			});
			if (seq !== kycTreeFetchSeq) return;
			kycServiceTree = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			if (seq === kycTreeFetchSeq) kycServiceTree = [];
		}
	}
	$effect(() => {
		const code = form.country_code || country.code || 'BD';
		loadKycServiceTree(code);
	});

	/** Admin-configured docs for the currently selected service, merged by `key` (a doc
	 * required by any matching service is required overall — relevant once multi-service
	 * stores can select more than one business type here). */
	const adminKycDocs = $derived.by((): { key: string; label: string; mandatory: boolean }[] => {
		const slug = form.business_type;
		if (!slug) return [];
		const merged = new Map<string, { key: string; label: string; mandatory: boolean }>();
		for (const vertical of kycServiceTree) {
			for (const svc of vertical.services || []) {
				if (svc.slug !== slug) continue;
				for (const doc of svc.config?.kyc_documents || []) {
					if (!doc?.key) continue;
					const existing = merged.get(doc.key);
					merged.set(doc.key, {
						key: doc.key,
						label: doc.label || existing?.label || doc.key,
						mandatory: Boolean(doc.required) || Boolean(existing?.mandatory)
					});
				}
			}
		}
		return Array.from(merged.values());
	});

	const DOC_TYPES = $derived.by(() => {
		if (adminKycDocs.length > 0) {
			// Admin-configured list takes over entirely once set for this service — still
			// layering the pharmacy drug-license requirement on top if it wasn't already
			// included explicitly, since that rule applies platform-wide regardless of config.
			const hasDrugLicense = adminKycDocs.some((d) => d.key === 'drug_license');
			const drugLicenseDoc =
				isPharmacyType && !hasDrugLicense
					? [{ key: 'drug_license', label: t('drug_license_certificate') || 'Drug License Certificate', mandatory: true }]
					: [];
			return [...adminKycDocs, ...drugLicenseDoc];
		}
		const c = form.country_code || country.code || 'BD';
		const drugLicenseDoc = isPharmacyType
			? [{ key: 'drug_license', label: t('drug_license_certificate') || 'Drug License Certificate', mandatory: true }]
			: [];
		if (c === 'GB') {
			return [
				{ key: 'trade_license', label: 'Company / Food Business Registration (UK)', mandatory: true },
				{ key: 'nid_front', label: 'Director ID / Passport (Front)', mandatory: true },
				{ key: 'nid_back', label: 'Director ID / Driving Licence (Back)', mandatory: true },
				...drugLicenseDoc,
				{ key: 'tin_cert', label: 'UTR / HMRC VAT Certificate', mandatory: false },
				{ key: 'store_photo', label: t('store_kitchen_photo'), mandatory: false }
			];
		}
		if (c === 'US') {
			return [
				{ key: 'trade_license', label: 'Business License / Health Permit (US)', mandatory: true },
				{ key: 'nid_front', label: "Owner Driver's License / State ID (Front)", mandatory: true },
				{ key: 'nid_back', label: "Owner Driver's License / State ID (Back)", mandatory: true },
				...drugLicenseDoc,
				{ key: 'tin_cert', label: 'IRS EIN Confirmation Letter (CP 575)', mandatory: false },
				{ key: 'store_photo', label: t('store_kitchen_photo'), mandatory: false }
			];
		}
		return [
			{ key: 'trade_license', label: t('trade_license_copy'), mandatory: true },
			{ key: 'nid_front', label: t('nid_front'), mandatory: true },
			{ key: 'nid_back', label: t('nid_back'), mandatory: true },
			...drugLicenseDoc,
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
					t('ui_gps_locked_2', { p0: lat.toFixed(4), p1: lng.toFixed(4) })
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

	// Admin-managed list (same source as the register page); includes the merchant's current
	// type even if an admin later deactivated it, so editing never silently changes it.
	const businessTypes = $derived.by(() => {
		const list = getAllBusinessTypes().map((c) => ({
			value: c.id,
			label: i18n.isBangla ? c.labelBn : c.labelEn
		}));
		const current = form.business_type;
		if (current && !list.some((b) => b.value === current)) list.push({ value: current, label: current });
		return list;
	});

	const COUNTRY_OPTIONS = [
		{ value: 'BD', label: 'BD · Bangladesh (BDT · ৳)' },
		{ value: 'GB', label: 'UK · United Kingdom (GBP · £)' },
		{ value: 'US', label: 'US · United States (USD · $)' }
	];
	const MFS_OPTIONS = [
		{ value: 'bkash', label: 'bKash' },
		{ value: 'nagad', label: 'Nagad' },
		{ value: 'rocket', label: 'Rocket' }
	];

	function getStatusConfig(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'documents_uploaded':
				return { label: t('documents_uploaded'), color: 'bg-blue-100 text-blue-700 border-blue-200', icon: FileText };
			case 'under_review':
				return { label: t('under_review'), color: 'bg-purple-100 text-purple-700 border-purple-200', icon: Clock };
			case 'changes_requested':
				return { label: t('ui_changes_requested'), color: 'bg-amber-100 text-amber-800 border-amber-300', icon: AlertTriangle };
			case 'approved':
				return { label: t('ref_tab_approved'), color: 'bg-emerald-100 text-emerald-700 border-emerald-200', icon: CheckCircle2 };
			case 'rejected':
				return { label: t('ref_tab_rejected'), color: 'bg-rose-100 text-rose-700 border-rose-200', icon: XCircle };
			default:
				return { label: t('ref_tab_pending'), color: 'bg-amber-100 text-amber-700 border-amber-200', icon: Clock };
		}
	}

	// ── Change requests (approved merchants edit via admin approval) ──
	interface ChangeRequest {
		id: string;
		status: 'pending' | 'approved' | 'rejected';
		changes: Record<string, { old: string; new: string }>;
		rejection_reason?: string | null;
		created_at: string;
	}
	let changeRequest = $state<ChangeRequest | null>(null);
	let withdrawing = $state(false);
	const isApprovedEdit = $derived(application?.status === 'approved');
	const hasPendingChange = $derived(changeRequest?.status === 'pending');

	const FIELD_LABELS: Record<string, string> = {
		business_name: 'Business name',
		business_type: 'Business type',
		country_code: 'Country',
		store_phone: 'Store phone',
		full_address: 'Address',
		postal_code: 'Postal code',
		state_code: 'State',
		latitude: 'Latitude',
		longitude: 'Longitude',
		logo_url: 'Logo',
		store_photo_url: 'Store photo',
		trade_license: 'Trade license',
		tin_number: 'TIN',
		nid_number: 'NID',
		bank_name: 'Bank',
		bank_account: 'Bank account',
		bank_routing: 'Routing',
		mfs_provider: 'MFS provider',
		mfs_number: 'MFS number'
	};
	const fieldLabel = (k: string) => FIELD_LABELS[k] ?? k;
	const changeEntries = $derived(
		Object.entries(changeRequest?.changes ?? {}).filter(([k]) => k !== 'longitude')
	);

	async function loadChangeRequest() {
		try {
			const res = await api.get<ChangeRequest | null>('/restaurants/onboarding/change-request');
			changeRequest = res.success ? (res.data ?? null) : null;
		} catch {
			/* keep the last known state */
		}
	}

	async function withdrawChangeRequest() {
		withdrawing = true;
		try {
			const res = await api.delete('/restaurants/onboarding/change-request');
			if (res.success) {
				changeRequest = null;
				toast.success(t('ui_request_withdrawn'));
			} else {
				toast.error(formatApiError(res.error || res.message, t('server_error')));
			}
		} catch (err) {
			toast.error(formatApiError(err, t('server_error')));
		} finally {
			withdrawing = false;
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
					void loadChangeRequest();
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
		// Re-opening a pending request starts from what the merchant already proposed.
		if (application?.status === 'approved' && changeRequest?.status === 'pending') {
			for (const [k, c] of Object.entries(changeRequest.changes)) {
				if (k in form) (form as Record<string, unknown>)[k] = k === 'latitude' || k === 'longitude' ? Number(c.new) : c.new;
			}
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
			if (application?.status === 'approved') {
				const crRes = await api.post<ChangeRequest>('/restaurants/onboarding/change-request', payload);
				if (crRes.success && crRes.data) {
					changeRequest = crRes.data;
					toast.success(t('ui_change_request_sent_for_admin_approval'));
					showReapplyForm = false;
					currentStep = 1;
				} else {
					toast.error(formatApiError(crRes.error || crRes.message, t('failed_to_submit_application')));
				}
				return;
			}
			const isEditing = Boolean(application && application.status !== 'approved');
			const res = isEditing
				? await api.patch<MerchantApp>('/restaurants/onboarding', payload)
				: await api.post<MerchantApp>('/restaurants/onboarding', payload);
			if (res.success && res.data) {
				toast.success(
					isEditing
						? (t('ui_application_details_updated'))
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
		businessTypeRegistry.load();
		void loadAreaPresets();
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
			<h1 class="text-2xl font-black text-foreground tracking-tight">
				{t('merchant_onboarding_verification')}
			</h1>
			<p class="text-xs text-muted-foreground mt-1">
				{t('complete_business_registration_and_kyb_verificatio')}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2 self-start sm:self-auto">
			{#if auth.isMerchant}
				<Button variant="ghost" size="sm" onclick={goToMerchantDashboard} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					{t('ui_skip_for_now_view_dashboard')}
					<ArrowRight class="w-3.5 h-3.5" />
				</Button>
			{/if}
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadStatus(false)}
				disabled={loading}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	{#if auth.isMerchant && (!application || application.status !== 'approved')}
		<Alert.Root>
			<Clock class="h-4 w-4" />
			<Alert.Title>{t('ui_verification_is_optional_but_required_to_o')}</Alert.Title>
			<Alert.Description>
				{t('ui_you_can_browse_the_whole_dashboard_meanwhi')}
			</Alert.Description>
		</Alert.Root>
	{/if}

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
					{t('ui_applying_for_merchant_from_your_rider_acco')}
				</p>
				<p class="text-sky-700 leading-relaxed">
					{t('ui_once_approved_you_ll_hold_both_rider_merch')}
				</p>
			</div>
			<a
				href="/merchant/register"
				class="px-3.5 py-2 rounded-xl bg-background border border-sky-200 hover:border-sky-300 text-sky-800 font-bold shrink-0 text-center transition-colors"
			>
				{t('ui_use_a_separate_phone')}
			</a>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-20" role="status">
			<div class="w-8 h-8 border-4 border-primary border-t-transparent rounded-full animate-spin"></div>
		</div>

	{:else if application && !showReapplyForm}
		{@const sc = getStatusConfig(application.status)}
		{@const ScIcon = sc.icon}

		<div class="space-y-5">
			<!-- Status Hero -->
			<section class="relative overflow-hidden rounded-3xl border border-border bg-background p-5 shadow-xs sm:p-7">
				<div class="pointer-events-none absolute -right-16 -top-16 h-52 w-52 rounded-full bg-primary/10 blur-3xl"></div>
				<div class="relative flex flex-wrap items-start justify-between gap-3">
					<div class="flex min-w-0 items-center gap-3.5">
						<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-primary to-indigo-500 text-white shadow-lg shadow-primary/25">
							<Building2 class="h-6 w-6" />
						</span>
						<div class="min-w-0">
							<p class="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">{t('your_application')}</p>
							<h2 class="truncate text-xl font-black text-foreground">{application.business_name}</h2>
							<p class="text-xs capitalize text-muted-foreground">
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
							<Button variant="outline" size="sm" onclick={startReapply} class="h-8 px-3 rounded-xl text-xs font-bold border-border hover:border-primary/40 hover:text-primary gap-1.5 cursor-pointer">
								<Pencil class="w-3.5 h-3.5" />
								<span>{t('ui_edit_details')}</span>
							</Button>
						{:else}
							<Button variant="outline" size="sm" onclick={startReapply} class="h-8 px-3 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
								<Pencil class="w-3.5 h-3.5" />
								<span>
									{hasPendingChange
										? (t('ui_edit_your_request'))
										: (t('ui_request_changes_2'))}
								</span>
							</Button>
						{/if}
					</div>
				</div>
				<div class="relative mt-7">
					<OnboardingStepper {steps} ariaLabel={t('onboarding_progress')} />
				</div>
			</section>

			{#if application.status === 'approved' && hasPendingChange && changeRequest}
				<Alert.Root class="border-amber-300 bg-amber-50 text-amber-900">
					<Clock class="h-4 w-4" />
					<Alert.Title>{t('ui_your_changes_are_waiting_for_admin_approva')}</Alert.Title>
					<Alert.Description class="space-y-3">
						<p>
							{t('ui_your_store_keeps_running_on_the_current_de')}
						</p>
						<ul class="divide-y rounded-xl border border-amber-200 bg-background/70 text-xs">
							{#each changeEntries as [key, c] (key)}
								<li class="flex flex-wrap items-center gap-x-3 gap-y-0.5 px-3 py-2">
									<span class="w-28 shrink-0 font-bold">{fieldLabel(key)}</span>
									<span class="text-muted-foreground line-through">{c.old || '—'}</span>
									<ArrowRight class="h-3 w-3 shrink-0" />
									<span class="font-semibold text-foreground">{c.new || '—'}</span>
								</li>
							{/each}
						</ul>
						<div class="flex flex-wrap gap-2">
							<Button size="sm" variant="outline" onclick={startReapply} class="gap-1.5"><Pencil class="h-3.5 w-3.5" />{t('ui_edit_request')}</Button>
							<Button size="sm" variant="ghost" onclick={withdrawChangeRequest} disabled={withdrawing} class="gap-1.5 text-rose-600">
								{#if withdrawing}<Loader2 class="h-3.5 w-3.5 animate-spin" />{/if}{t('ui_withdraw')}
							</Button>
						</div>
					</Alert.Description>
				</Alert.Root>
			{:else if application.status === 'approved' && changeRequest?.status === 'rejected'}
				<Alert.Root variant="destructive">
					<AlertTriangle class="h-4 w-4" />
					<Alert.Title>{t('ui_your_change_request_was_not_approved')}</Alert.Title>
					<Alert.Description class="space-y-2">
						{#if changeRequest.rejection_reason}<p class="font-semibold">{changeRequest.rejection_reason}</p>{/if}
						<p>{t('ui_your_store_is_unchanged_you_can_fix_it_and')}</p>
						<Button size="sm" variant="outline" onclick={startReapply} class="gap-1.5"><Pencil class="h-3.5 w-3.5" />{t('ui_send_a_new_request')}</Button>
					</Alert.Description>
				</Alert.Root>
			{/if}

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
								{t('ui_action_needed_please_update_your_applicati')}
							</h3>
							{#if application.correction_note}
								<p class="text-xs font-semibold text-amber-800 mt-1 bg-background/80 p-2.5 rounded-lg border border-amber-200">
									{application.correction_note}
								</p>
							{/if}
						</div>
					</div>
					<Button onclick={startReapply} class="bg-amber-600 hover:bg-amber-700 text-white font-bold text-xs h-10 px-4 rounded-xl shadow-md shadow-amber-500/20 shrink-0 gap-1.5 cursor-pointer">
						<Pencil class="w-3.5 h-3.5" />
						<span>{t('ui_edit_resubmit')}</span>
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
								<p class="text-xs font-semibold text-rose-700 mt-1 bg-background/70 p-2.5 rounded-lg border border-rose-200">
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
			<section class="rounded-3xl border border-border bg-background p-5 shadow-xs sm:p-6">
				<div class="mb-4">
					<h3 class="flex items-center gap-2 text-base font-black text-foreground">
						<Upload class="h-4 w-4 text-primary" />
						{t('kyb_verification_documents')}
					</h3>
					<p class="mt-0.5 text-xs text-muted-foreground">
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
			<section class="rounded-3xl border border-border bg-background p-5 shadow-xs sm:p-6">
				<h3 class="mb-3 text-base font-black text-foreground">{t('business_details')}</h3>
				<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3">
					<div class="bg-muted border border-border/80 rounded-xl p-3.5">
						<p class="text-[10px] text-muted-foreground font-bold uppercase">{t('business_name')}</p>
						<p class="text-sm font-bold text-foreground mt-0.5 truncate">{application.business_name}</p>
					</div>
					<div class="bg-muted border border-border/80 rounded-xl p-3.5">
						<p class="text-[10px] text-muted-foreground font-bold uppercase">{t('business_type')}</p>
						<p class="text-sm font-bold text-foreground mt-0.5 capitalize">{application.business_type}</p>
					</div>
					<div class="bg-muted border border-border/80 rounded-xl p-3.5">
						<p class="text-[10px] text-muted-foreground font-bold uppercase">{t('store_phone')}</p>
						<p class="text-sm font-bold text-foreground mt-0.5 font-mono truncate">{application.store_phone || '—'}</p>
					</div>
					<div class="bg-muted border border-border/80 rounded-xl p-3.5 md:col-span-2">
						<p class="text-[10px] text-muted-foreground font-bold uppercase">{t('store_address')}</p>
						<p class="text-sm font-bold text-foreground mt-0.5 truncate">
							{application.full_address || '—'}
							{#if application.latitude && application.longitude}
								<span class="text-xs font-mono font-normal text-muted-foreground ml-1">({application.latitude.toFixed(4)}, {application.longitude.toFixed(4)})</span>
							{/if}
						</p>
					</div>
					<div class="bg-muted border border-border/80 rounded-xl p-3.5">
						<p class="text-[10px] text-muted-foreground font-bold uppercase">{t('submitted')}</p>
						<p class="text-sm font-bold text-foreground mt-0.5">{new Date(application.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}</p>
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
		<div class="bg-background rounded-2xl border border-border shadow-xs overflow-hidden">

			<!-- Wizard Header -->
			<div class="flex items-center justify-between gap-3 px-6 pt-5 pb-4 border-b border-border">
				<div>
					<h2 class="text-base font-bold text-foreground">
						{showReapplyForm
							? (t('submit_new_application'))
							: (t('new_merchant_application'))}
					</h2>
					<p class="text-xs text-muted-foreground mt-0.5">
						{t('fill_in_steps_go_back_any_time_without_losing_your')}
					</p>
				</div>
				{#if showReapplyForm}
					<Button type="button" variant="ghost" size="sm" onclick={cancelReapply} class="text-xs text-muted-foreground hover:text-foreground cursor-pointer shrink-0">
						{t('back_to_status')}
					</Button>
				{/if}
			</div>

			{#if isApprovedEdit}
				<div class="px-6 pt-4">
					<Alert.Root>
						<Clock class="h-4 w-4" />
						<Alert.Title>{t('ui_these_changes_need_admin_approval')}</Alert.Title>
						<Alert.Description>
							{t('ui_your_store_keeps_running_on_the_current_de_2')}
						</Alert.Description>
					</Alert.Root>
				</div>
			{/if}

			<!-- Step Progress Bar -->
			<div class="px-6 py-4 bg-muted/60 border-b border-border">
				<div class="flex items-center">
					{#each stepMeta as step, idx}
						{@const StepIcon = step.icon}
						{@const isActive = currentStep === step.n}
						{@const isDone = currentStep > step.n}
						<div class="flex items-center {idx < stepMeta.length - 1 ? 'flex-1' : ''}">
							<button
								type="button"
								onclick={() => { currentStep = step.n; }}
								title={step.label}
								class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs font-semibold transition-all whitespace-nowrap
									{isActive ? 'bg-primary text-white shadow-sm' : ''}
									{isDone ? 'bg-emerald-50 text-emerald-700 border border-emerald-200 cursor-pointer hover:bg-emerald-100' : ''}
									{!isActive && !isDone ? 'text-muted-foreground cursor-pointer hover:bg-muted' : ''}"
								aria-current={isActive ? 'step' : undefined}
							>
								{#if isDone}
									<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
								{:else}
									<div class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0
										{isActive ? 'border-white/70 bg-background/20' : 'border-border'}">
										<span class="text-[9px] font-black leading-none">{step.n}</span>
									</div>
								{/if}
								<span class="hidden sm:inline">{step.label}</span>
							</button>
							{#if idx < stepMeta.length - 1}
								<div class="flex-1 h-px mx-1.5 {isDone ? 'bg-emerald-300' : 'bg-muted'}"></div>
							{/if}
						</div>
					{/each}
				</div>
				<p class="text-[11px] text-muted-foreground mt-2.5 font-medium">
					{t('step')} {currentStep} / {TOTAL_STEPS} —
					<span class="text-primary font-bold">{stepMeta[currentStep - 1].label}</span>
					<span class="text-muted-foreground"> · {stepMeta[currentStep - 1].sublabel}</span>
				</p>
			</div>

			<!-- Admin notice -->
			{#if isAdminUser}
				<div class="mx-6 mt-4 p-3.5 rounded-xl bg-violet-50/80 border border-violet-200 flex items-center gap-3 text-xs text-primary">
					<Building2 class="w-4 h-4 shrink-0" />
					<span>
						<span class="font-bold">{t('platform_admin_mode')}</span>
						<span class="ml-1 text-muted-foreground">{t('applying_as_administrator_full_admin_privileges_re')}</span>
					</span>
				</div>
			{/if}

			<!-- Step Content -->
			<div class="p-6 min-h-[300px]">

				{#if currentStep === 1}
					<!-- ── Step 1: Business Info ── -->
					<div class="space-y-5">
						<div>
							<Label for="merchant-country" class="mb-1.5 text-xs font-bold text-foreground/80">
								{t('ui_operating_country_market')}
							</Label>
							<Select.Root type="single" bind:value={form.country_code} onValueChange={() => country.select(form.country_code)}>
							<Select.Trigger id="merchant-country" class="h-11 w-full text-sm">
								{COUNTRY_OPTIONS.find((c) => c.value === form.country_code)?.label ?? form.country_code}
							</Select.Trigger>
							<Select.Content>
								{#each COUNTRY_OPTIONS as c (c.value)}
									<Select.Item value={c.value} label={c.label}>{c.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						</div>

						<div>
							<Label for="merchant-biz-name" class="mb-1.5 text-xs font-bold text-foreground/80">
								{t('business_name_102')}
							</Label>
							<Input
								id="merchant-biz-name"
								type="text"
								bind:value={form.business_name}
								oninput={() => (fieldErrors = { ...fieldErrors, business_name: undefined })}
								placeholder={form.country_code === 'GB' ? 'e.g. Soho Burger Kitchen London' : form.country_code === 'US' ? 'e.g. Brooklyn Tacos NYC' : t('eg_kacchi_bhai_dhanmondi')} class="h-11" aria-invalid={!!fieldErrors.business_name} />
							{#if fieldErrors.business_name}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.business_name}</p>
							{/if}
						</div>

						<div>
							<Label for="merchant-biz-type" class="mb-1.5 text-xs font-bold text-foreground/80">
								{t('business_type_103')}
							</Label>
							<Select.Root type="single" bind:value={form.business_type}>
							<Select.Trigger id="merchant-biz-type" class="h-11 w-full text-sm">
								{businessTypes.find((b) => b.value === form.business_type)?.label ?? form.business_type}
							</Select.Trigger>
							<Select.Content>
								{#each businessTypes as bt (bt.value)}
									<Select.Item value={bt.value} label={bt.label}>{bt.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						</div>

						<div>
							<Label for="merchant-store-phone" class="mb-1.5 text-xs font-bold text-foreground/80">
								{t('store_mobile_number_for_orders_riders')}
							</Label>
							<div class="relative">
								<Phone class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
								<Input
									id="merchant-store-phone"
									type="tel"
									bind:value={form.store_phone}
									oninput={() => { fieldErrors = { ...fieldErrors, store_phone: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? '+44 7123 456789' : form.country_code === 'US' ? '+1 (202) 555-0123' : '01XXXXXXXXX'} class="h-11 pl-9 font-mono" aria-invalid={!!fieldErrors.store_phone} />
							</div>
							{#if fieldErrors.store_phone}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.store_phone}</p>
							{:else}
								<p class="text-[10px] text-muted-foreground mt-1">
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
								<Label for="merchant-full-address" class="mb-1.5 text-xs font-bold text-foreground/80">
									{t('store_full_address_map_location')}
								</Label>
								<button
									type="button"
									onclick={detectGpsLocation}
									disabled={detectingLocation}
									class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-primary/10 text-primary hover:bg-primary/20 text-xs font-bold transition-all cursor-pointer"
								>
									<Crosshair class="w-3.5 h-3.5 {detectingLocation ? 'animate-spin' : ''}" />
									<span>{detectingLocation ? (t('detecting')) : (t('autodetect_gps'))}</span>
								</button>
							</div>
							<div class="relative">
								<div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-muted-foreground">
									{#if searchingPlaces}
										<Loader2 class="w-4 h-4 animate-spin text-primary" />
									{:else}
										<Search class="w-4 h-4" />
									{/if}
								</div>
								<Input
									id="merchant-full-address"
									type="text"
									bind:value={form.full_address}
									oninput={onAddressInput}
									onfocus={() => { if (suggestions.length > 0) suggOpen = true; }}
									placeholder={t('type_address_eg_domar_nilphamari_or_london')} class="h-11 pl-9" aria-invalid={!!fieldErrors.full_address} />
							</div>
							{#if fieldErrors.full_address}
								<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.full_address}</p>
							{/if}

							{#if suggOpen && suggestions.length > 0}
								<div class="absolute z-30 top-full left-0 right-0 mt-1 bg-background border border-border rounded-xl shadow-xl max-h-64 overflow-y-auto divide-y divide-border ring-1 ring-black/5">
									<div class="px-3 py-1.5 bg-muted text-[10px] font-bold text-muted-foreground uppercase tracking-wider flex items-center justify-between">
										<span>{t('suggested_locations_click_to_select')}</span>
										<span class="text-primary">{suggestions.length} {t('found')}</span>
									</div>
									{#each suggestions as sugg}
										<button type="button" onclick={() => pickSuggestion(sugg)} class="w-full text-left px-3.5 py-2.5 hover:bg-violet-50/80 flex items-start gap-2.5 transition-colors cursor-pointer group">
											<MapPin class="w-4 h-4 text-primary group-hover:scale-110 shrink-0 mt-0.5 transition-transform" />
											<div class="min-w-0">
												<p class="text-xs font-semibold text-foreground leading-snug group-hover:text-primary">{sugg.display_name}</p>
												<p class="text-[10px] text-muted-foreground font-mono mt-0.5">Lat: {sugg.lat.toFixed(4)}, Lng: {sugg.lng.toFixed(4)}</p>
											</div>
										</button>
									{/each}
								</div>
							{/if}
						</div>

						{#if form.country_code === 'GB' || form.country_code === 'US'}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<Label for="merchant-postal-code" class="mb-1.5 text-xs font-bold text-foreground/80">
										{form.country_code === 'GB' ? 'Postcode' : 'ZIP Code'}
									</Label>
									<Input
										id="merchant-postal-code"
										type="text"
										bind:value={form.postal_code}
										placeholder={form.country_code === 'GB' ? 'SW1A 1AA' : '10001'} class="h-11 font-mono" />
								</div>
								{#if form.country_code === 'US'}
									<div>
										<Label for="merchant-state-code" class="mb-1.5 text-xs font-bold text-foreground/80">
											State
										</Label>
										<Input
											id="merchant-state-code"
											type="text"
											bind:value={form.state_code}
											placeholder="NY" class="h-11 uppercase" />
									</div>
								{/if}
							</div>
						{/if}

						<div class="space-y-2">
							<span class="text-[10px] font-bold text-muted-foreground uppercase tracking-wide">{t('quick_select_popular_area')}</span>
							<div class="flex flex-wrap gap-1.5">
								{#each AREA_PRESETS as preset}
									<button
										type="button"
										onclick={() => pickPreset(preset)}
										class="px-2.5 py-1 rounded-lg text-xs font-semibold border transition-all cursor-pointer {form.latitude === preset.lat && form.longitude === preset.lng
											? 'bg-primary text-white border-primary shadow-xs'
											: 'bg-background text-foreground border-border hover:border-primary/50 hover:bg-muted'}"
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
						<p class="text-xs text-muted-foreground leading-relaxed p-3.5 bg-muted rounded-xl border border-border">
							{t('these_fields_are_optional_but_speed_up_approval_do')}
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<Label for="form-trade-license" class="mb-1.5 text-xs font-bold text-foreground/80">
									{form.country_code === 'GB' ? 'Company / Food Registration No.' : form.country_code === 'US' ? 'Business License / Health Permit No.' : t('trade_license_number')}
								</Label>
								<Input
									id="form-trade-license"
									type="text"
									bind:value={form.trade_license}
									oninput={() => { fieldErrors = { ...fieldErrors, trade_license: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? 'UK-CO-12345678' : form.country_code === 'US' ? 'NYC-FD-987654' : 'TRAD/DNCC/12345/2026'} class="h-11" aria-invalid={!!fieldErrors.trade_license} />
								{#if fieldErrors.trade_license}
									<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.trade_license}</p>
								{/if}
							</div>
							<div>
								<Label for="form-tin-number" class="mb-1.5 text-xs font-bold text-foreground/80">
									{form.country_code === 'GB' ? 'UTR / VAT Number' : form.country_code === 'US' ? 'EIN (Federal Tax ID)' : t('tin_number')}
								</Label>
								<Input
									id="form-tin-number"
									type="text"
									bind:value={form.tin_number}
									placeholder={form.country_code === 'GB' ? 'GB123456789' : form.country_code === 'US' ? '12-3456789' : '123456789012'} class="h-11" />
							</div>
							<div class="sm:col-span-2">
								<Label for="form-nid-number" class="mb-1.5 text-xs font-bold text-foreground/80">
									{form.country_code === 'GB' ? 'Owner Passport / Driving Licence No.' : form.country_code === 'US' ? "Owner Driver's License / State ID No." : t('owner_nid_number')}
								</Label>
								<Input
									id="form-nid-number"
									type="text"
									bind:value={form.nid_number}
									oninput={() => { fieldErrors = { ...fieldErrors, nid_number: undefined }; checkAvailabilityLive(); }}
									placeholder={form.country_code === 'GB' ? 'Passport / Licence ID' : form.country_code === 'US' ? 'State ID / DL Number' : t('10_or_17_digit_nid_number')} class="h-11" aria-invalid={!!fieldErrors.nid_number} />
								{#if fieldErrors.nid_number}
									<p class="text-[11px] text-rose-600 font-semibold mt-1">{fieldErrors.nid_number}</p>
								{/if}
							</div>
						</div>
						<div class="pt-3 border-t border-border space-y-2.5">
							<div class="text-xs font-bold text-foreground">
								Country &amp; Vertical Compliance Documents ({form.country_code || 'BD'})
							</div>
							<DynamicKycForm
								countryCode={form.country_code || 'BD'}
								verticals={[form.business_type || 'restaurant']}
								bind:documents={dynamicKycDocs}
								onUploadDoc={handleDynamicKycUpload}
							/>
						</div>
					</div>

				{:else if currentStep === 4}
					<!-- ── Step 4: Payout / Banking ── -->
					<div class="space-y-6">
						<div class="space-y-3">
							<div class="flex items-center gap-2 text-xs font-bold text-foreground">
								<CreditCard class="w-4 h-4 text-primary" />
								<span>{t('bank_account_information')}</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<Label for="form-bank-name" class="mb-1.5 text-xs font-bold text-foreground/80">{t('bank_name')}</Label>
									<Input id="form-bank-name" type="text" bind:value={form.bank_name} placeholder="City Bank, BRAC Bank" class="h-11" />
								</div>
								<div>
									<Label for="form-bank-account" class="mb-1.5 text-xs font-bold text-foreground/80">{t('paymentMethods.accountNumber')}</Label>
									<Input id="form-bank-account" type="text" bind:value={form.bank_account} placeholder="1234567890" class="h-11 font-mono" />
								</div>
								<div class="sm:col-span-2">
									<Label for="form-bank-routing" class="mb-1.5 text-xs font-bold text-foreground/80">{t('routing_number')}</Label>
									<Input id="form-bank-routing" type="text" bind:value={form.bank_routing} placeholder="225272635" class="h-11 font-mono" />
								</div>
							</div>
						</div>

						{#if supportsMfs}
							<div class="space-y-3">
								<div class="flex items-center gap-2 text-xs font-bold text-foreground">
									<Smartphone class="w-4 h-4 text-primary" />
									<span>{t('mobile_financial_services_mfs')}</span>
								</div>
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
									<div>
										<Label for="form-mfs-provider" class="mb-1.5 text-xs font-bold text-foreground/80">{t('mfs_provider')}</Label>
										<Select.Root type="single" bind:value={form.mfs_provider}>
											<Select.Trigger id="form-mfs-provider" class="h-11 w-full text-sm">
												{MFS_OPTIONS.find((m) => m.value === form.mfs_provider)?.label ?? t('common.selectProvider')}
											</Select.Trigger>
											<Select.Content>
												{#each MFS_OPTIONS as m (m.value)}
													<Select.Item value={m.value} label={m.label}>{m.label}</Select.Item>
												{/each}
											</Select.Content>
										</Select.Root>
									</div>
									<div>
										<Label for="form-mfs-number" class="mb-1.5 text-xs font-bold text-foreground/80">{t('mfs_mobile_number')}</Label>
										<Input id="form-mfs-number" type="text" bind:value={form.mfs_number} placeholder="01XXXXXXXXX" class="h-11 font-mono" />
									</div>
								</div>
							</div>
						{/if}

						<!-- Pre-submit summary -->
						<div class="p-4 bg-muted rounded-xl border border-border space-y-2">
							<p class="text-[11px] font-bold text-muted-foreground uppercase tracking-wide">{t('summary_before_submission')}</p>
							<div class="grid grid-cols-2 gap-x-4 gap-y-1.5 text-xs">
								<div class="text-muted-foreground">{t('business')}</div>
								<div class="font-semibold text-foreground truncate">{form.business_name || '—'}</div>
								<div class="text-muted-foreground">{t('admin_col_type')}</div>
								<div class="font-semibold text-foreground capitalize">{form.business_type}</div>
								<div class="text-muted-foreground">{t('phone_51')}</div>
								<div class="font-mono text-foreground">{form.store_phone || '—'}</div>
								<div class="text-muted-foreground">{t('address_104')}</div>
								<div class="text-foreground truncate">{form.full_address || '—'}</div>
							</div>
						</div>
					</div>
				{/if}

			</div>

			<!-- Step Navigation Footer -->
			<div class="flex items-center justify-between gap-3 px-6 py-4 border-t border-border bg-muted/40">
				{#if currentStep > 1}
					<Button
						type="button"
						variant="outline"
						onclick={goPrevStep}
						class="h-10 px-4 rounded-xl border-border text-foreground text-xs font-semibold gap-1.5 cursor-pointer hover:bg-muted"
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
						class="h-10 px-5 rounded-xl bg-primary hover:bg-[#4F3FE6] text-white text-xs font-bold gap-1.5 cursor-pointer shadow-xs"
					>
						{t('next_step')}
						<ChevronRight class="w-3.5 h-3.5" />
					</Button>
				{:else}
					<Button
						type="button"
						onclick={() => (showApplyConfirm = true)}
						disabled={submitting}
						class="h-10 px-5 rounded-xl bg-primary hover:bg-[#4F3FE6] text-white text-xs font-bold gap-1.5 cursor-pointer shadow-xs"
					>
						{#if submitting}
							<div class="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
						{/if}
						{isApprovedEdit ? (t('ui_send_for_approval')) : t('submit_application')}
					</Button>
				{/if}
			</div>

		</div>
	{/if}
</div>

<ConfirmSubmitModal
	open={showApplyConfirm}
	title={isApprovedEdit ? (t('ui_send_changes_for_approval')) : t('submit_your_application')}
	description={t('your_restaurant_details_will_go_to_the_admin_team')}
	loading={submitting}
	onConfirm={() => { showApplyConfirm = false; submitApplication(); }}
	onCancel={() => (showApplyConfirm = false)}
/>
