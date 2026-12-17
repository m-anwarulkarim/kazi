<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { resizeImageFile } from '$lib/utils/image-resize';
	import { mediaUrl } from '$lib/utils/media-url';
	import CameraOrFilePicker from '$lib/components/shared/CameraOrFilePicker.svelte';
	import AdminSourcingXRayPanel from './_components/AdminSourcingXRayPanel.svelte';
	import SupplierBankPanel from './_components/SupplierBankPanel.svelte';
	import QuotationNegotiationPanel from '$lib/components/sourcing/QuotationNegotiationPanel.svelte';
	import AdminImportCardSourceBar from '$lib/components/sourcing/AdminImportCardSourceBar.svelte';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Globe2,
		RefreshCw,
		Save,
		Sliders,
		ShieldCheck,
		ShieldAlert,
		BadgeDollarSign,
		Store,
		Plug,
		Plus,
		Trash2,
		Pencil,
		CheckCircle2,
		XCircle,
		AlertTriangle,
		X,
		Lock,
		Layers,
		Search,
		Calculator,
		FlaskConical,
		ExternalLink,
		Ban,
		Zap,
		Clock,
		ShoppingBag,
		Bike,
		Truck,
		Sparkles,
		ChevronDown,
		ChevronUp,
		SlidersHorizontal,
		Camera,
		Mic,
		Loader2,
		ScanSearch
	} from 'lucide-svelte';

	type ScopeType = 'global' | 'country' | 'zone' | 'merchant';
	type CommissionType = 'fixed' | 'percentage' | 'tiered';
	type ApprovalMode = 'auto_approve' | 'admin_review';
	type GapShareMode = 'percentage' | 'fixed';
	type AdvanceTierMode = 'full_payment' | 'advance' | 'admin_quote';
	type DeliveryMethod = 'seller_direct' | 'own_fleet' | 'courier_api';
	type AdapterType =
		| 'shopify'
		| 'woocommerce'
		| 'rest_json'
		| 'affiliate_feed'
		| 'serpapi_shopping'
		| 'serpapi_amazon'
		| 'custom';
	type ActiveTab = 'toggles' | 'domains' | 'pricing' | 'merchant' | 'partners' | 'tester' | 'imports' | 'orders';
	type OrderKindFilter = 'all' | 'customer_concierge' | 'merchant_stock_purchase' | 'merchant_bulk_quote';

	const DELIVERY_METHOD_OPTIONS: Array<{ value: DeliveryMethod; label: string }> = [
		{ value: 'seller_direct', label: 'Seller Direct' },
		{ value: 'own_fleet', label: 'Own Fleet' },
		{ value: 'courier_api', label: 'Courier API' }
	];

	function formatDeliveryMethod(method?: string): string {
		if (method === 'seller_direct') return 'Seller Direct';
		if (method === 'own_fleet') return 'Own Fleet';
		if (method === 'courier_api') return 'Courier API';
		return method ? method.replace(/_/g, ' ') : '';
	}

	interface AdminConciergeOrder {
		id: string;
		order_code: string;
		customer_id: string;
		customer_name: string;
		customer_phone: string;
		title: string;
		brand?: string;
		image_url?: string;
		quantity: number;
		source_tier: number;
		source_domain: string;
		source_url: string;
		source_cost_minor: number;
		commission_minor: number;
		inbound_shipping_minor: number;
		last_mile_fee_minor: number;
		delivery_charge_minor?: number;
		total_price_minor: number;
		advance_pct?: number;
		advance_mode?: AdvanceTierMode;
		requires_admin_quote?: boolean;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		advance_required_minor: number;
		advance_paid_minor: number;
		balance_on_delivery_minor: number;
		currency: string;
		payment_method: string;
		delivery_address: string;
		delivery_notes?: string;
		status: string;
		admin_notes?: string;
		driver_id?: string | null;
		rider_name?: string;
		rider_phone?: string;
		created_at: string;
		order_kind?: 'customer_concierge' | 'merchant_stock_purchase' | 'merchant_bulk_quote' | string;
		target_unit_price_minor?: number;
		merchant_id?: string;
		merchant_name?: string;
		notes?: string;
		image_urls?: string[];
		description?: string;
		candidate_key?: string;
	}

	interface RiderOption {
		id: string;
		full_name: string;
		phone: string;
		status?: string;
	}

	interface AdminSourcingImportItem {
		id: string;
		merchant_id: string;
		merchant_name: string;
		name: string;
		brand?: string;
		image_url?: string;
		price_minor: number;
		source_cost_minor: number;
		commission_minor?: number;
		delivery_charge_minor?: number;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		markup_pct: number;
		currency: string;
		source_domain: string;
		source_url: string;
		approval_status: 'pending_review' | 'approved' | 'rejected';
		rejection_reason?: string;
		is_available: boolean;
		created_at: string;
		candidate_key?: string;
		image_urls?: string[];
		description?: string;
	}

	interface TestPriceBreakdown {
		raw_source_price_minor: number;
		raw_source_shipping_minor: number;
		source_currency: string;
		target_currency: string;
		fx_rate_applied: number;
		source_cost_minor: number;
		commission_minor: number;
		inbound_shipping_minor: number;
		last_mile_fee_minor: number;
		item_price_minor?: number;
		delivery_charge_minor?: number;
		total_price_minor: number;
		advance_pct: number;
		advance_mode?: AdvanceTierMode;
		requires_admin_quote?: boolean;
		gap_sharing_applied?: boolean;
		gap_discount_minor?: number;
		advance_required_minor: number;
		balance_on_delivery_minor: number;
	}

	interface TestSourcingCandidate {
		candidate_key?: string;
		tier: number;
		source_name: string;
		source_domain: string;
		source_url?: string;
		merchant_name?: string;
		title: string;
		brand?: string;
		description?: string;
		image_url?: string;
		image_urls?: string[];
		in_stock: boolean;
		confidence_score: number;
		origin_country?: string;
		delivery_method?: string;
		eta_label?: string;
		item_price_minor?: number;
		delivery_charge_minor?: number;
		advance_mode?: AdvanceTierMode;
		requires_admin_quote?: boolean;
		gap_sharing_applied?: boolean;
		gap_discount_minor?: number;
		pricing?: TestPriceBreakdown;
	}

	interface TestFilteredCandidate {
		tier: number;
		stage: string;
		source_domain: string;
		source_url?: string;
		title?: string;
		reason: string;
	}

	interface TestSearchResponse {
		raw_query: string;
		normalized_query: string;
		core_product: string;
		excluded_terms: string[];
		target_currency: string;
		target_country: string;
		cache_hit: boolean;
		delivery_unavailable?: boolean;
		undeliverable_count?: number;
		resolved_scope?: SourcingSettingsItem;
		tier1_results: TestSourcingCandidate[];
		tier2_results: TestSourcingCandidate[];
		tier3_results: TestSourcingCandidate[];
		accepted: TestSourcingCandidate[];
		filtered: TestFilteredCandidate[];
		timings: {
			normalize_ms: number;
			tier1_ms: number;
			tier2_ms: number;
			tier3_ms: number;
			total_ms: number;
		};
	}

	interface CommissionTier {
		min_amount_minor: number;
		max_amount_minor?: number | null;
		rate_pct: number;
		flat_minor: number;
	}

	interface AdvanceTier {
		min_amount_minor: number;
		max_amount_minor?: number | null;
		advance_pct: number;
		mode: AdvanceTierMode;
	}

	interface SourcingSettingsItem {
		id: string;
		scope_type: ScopeType;
		scope_id?: string | null;
		scope_label: string;
		settings_currency?: string;
		customer_sourcing_enabled: boolean;
		merchant_import_enabled: boolean;
		tier2_partner_apis_enabled: boolean;
		tier3_web_search_enabled: boolean;
		allowed_domains: string[];
		blocked_domains: string[];
		commission_type: CommissionType;
		commission_fixed: number;
		commission_pct: number;
		commission_tiers: CommissionTier[];
		inbound_shipping_buffer: number;
		last_mile_delivery_fee: number;
		customer_advance_pct: number;
		merchant_max_markup_pct: number;
		merchant_import_approval_mode: ApprovalMode;
		auto_approve_limit_minor?: number | null;
		gap_sharing_enabled?: boolean;
		gap_share_mode?: GapShareMode;
		gap_buyer_share_pct?: number;
		gap_buyer_fixed_minor?: number;
		gap_min_margin_pct?: number;
		advance_tiers_enabled?: boolean;
		advance_tiers?: AdvanceTier[];
		deliverable_origin_countries?: string[];
		blocked_origin_countries?: string[];
		default_delivery_method?: DeliveryMethod;
		default_eta_days_min?: number;
		default_eta_days_max?: number;
		updated_at: string;
	}

	interface PartnerAPISource {
		id: string;
		name: string;
		slug: string;
		adapter_type: AdapterType;
		base_url: string;
		has_credentials: boolean;
		credentials_hint: string;
		country_codes: string[];
		is_enabled: boolean;
		sync_status: 'idle' | 'syncing' | 'healthy' | 'error';
		last_synced_at?: string | null;
		last_error?: string | null;
		priority: number;
		rate_limit_rpm: number;
	}

	interface ProbeResult {
		status: 'healthy' | 'unhealthy' | 'unreachable';
		url: string;
		latency_ms: number;
		http_status?: number;
		error?: string;
	}

	interface HealthPayload {
		searxng: ProbeResult;
		crawl4ai: ProbeResult;
		checked_at: string;
	}

	interface CountryOpt {
		id: string;
		code: string;
		name: string;
	}
	interface ZoneOpt {
		id: string;
		name: string;
		city_name?: string;
	}
	interface StoreOpt {
		id: string;
		business_name: string;
	}

	const canEdit = $derived(auth.hasPermission('settings.edit'));
	const currSymbol = $derived(country.current?.currency_symbol || '৳');
	let domainError = $state<{ allowed?: string; blocked?: string }>({});
	let markupError = $state('');
	const activeSettingsCurrency = $derived.by(() => {
		const found = allSettings.find((s) =>
			scopeType === 'global'
				? s.scope_type === 'global'
				: s.scope_type === scopeType && s.scope_id === scopeId
		);
		if (found?.settings_currency) return found.settings_currency.toUpperCase();
		if (scopeType === 'global') return 'BDT';
		return (country.current?.currency_code || 'BDT').toUpperCase();
	});
	const pricingCurrSymbol = $derived(
		activeSettingsCurrency === 'GBP'
			? '£'
			: activeSettingsCurrency === 'USD'
				? '$'
				: activeSettingsCurrency === 'EUR'
					? '€'
					: activeSettingsCurrency === 'BDT'
						? '৳'
						: `${activeSettingsCurrency} `
	);

	let loading = $state(true);
	let saving = $state(false);
	let checkingHealth = $state(false);
	let activeTab = $state<ActiveTab>('toggles');
	let pendingScrutinyCount = $state(0);
	let headerQuickUrl = $state('');
	let addingHeaderSupplier = $state(false);

	async function quickAddSupplierFromHeader() {
		if (!headerQuickUrl.trim()) return;
		addingHeaderSupplier = true;
		try {
			const res = await api.post('/admin/sourcing/suppliers', {
				url: headerQuickUrl.trim(),
				country_code: ''
			});
			if (res.success) {
				toast.success('Supplier website added (active immediately for scrutiny).');
				headerQuickUrl = '';
				pendingScrutinyCount += 1;
			} else {
				toast.error(res.error || res.message || 'Could not add supplier');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not add supplier');
		} finally {
			addingHeaderSupplier = false;
		}
	}

	let health = $state<HealthPayload | null>(null);
	let allSettings = $state<SourcingSettingsItem[]>([]);
	let partnerSources = $state<PartnerAPISource[]>([]);
	let countries = $state<CountryOpt[]>([]);
	let zones = $state<ZoneOpt[]>([]);
	let stores = $state<StoreOpt[]>([]);

	// Selected scope
	let scopeType = $state<ScopeType>('global');
	let scopeId = $state<string>('');

	// Editable draft for the active scope
	let customerSourcingEnabled = $state(false);
	let merchantImportEnabled = $state(false);
	let tier2PartnerAPIsEnabled = $state(false);
	let tier3WebSearchEnabled = $state(false);
	let allowedDomains = $state<string[]>([]);
	let blockedDomains = $state<string[]>([]);
	let allowedDomainInput = $state('');
	let blockedDomainInput = $state('');

	let commissionType = $state<CommissionType>('percentage');
	let commissionFixedMajor = $state<number>(0);
	let commissionPct = $state<number>(10);
	let commissionTiers = $state<Array<{ minMajor: number; maxMajor: string; ratePct: number; flatMajor: number }>>([]);
	let inboundBufferMajor = $state<number>(50);
	let lastMileFeeMajor = $state<number>(60);
	let customerAdvancePct = $state<number>(30);

	let merchantMaxMarkupPct = $state<number>(25);
	let merchantApprovalMode = $state<ApprovalMode>('admin_review');
	let autoApproveLimitMajor = $state<string>('');

	// Batch 3: Pricing Brain (Gap Sharing), Tiered Advance Slots, Delivery Feasibility & Origin Rules
	let gapSharingEnabled = $state(false);
	let gapShareMode = $state<GapShareMode>('percentage');
	let gapBuyerSharePct = $state<number>(50);
	let gapBuyerFixedMajor = $state<number>(0);
	let gapMinMarginPct = $state<number>(5);

	let advanceTiersEnabled = $state(false);
	let advanceTiers = $state<Array<{ minMajor: number; maxMajor: string; advancePct: number; mode: AdvanceTierMode }>>([]);

	let deliverableOriginCountries = $state<string[]>([]);
	let deliverableOriginInput = $state('');
	let blockedOriginCountries = $state<string[]>([]);
	let blockedOriginInput = $state('');
	let defaultDeliveryMethod = $state<DeliveryMethod>('own_fleet');
	let defaultEtaDaysMin = $state<number>(2);
	let defaultEtaDaysMax = $state<number>(5);

	// Live price simulator
	let simSourcePriceMajor = $state<number>(1500);

	// Partner API inline editor state (zero modals)
	let showPartnerEditor = $state(false);
	let editingPartnerId = $state<string | null>(null);
	let savingPartner = $state(false);
	let togglingPartnerId = $state<string | null>(null);
	let pName = $state('');
	let pAdapter = $state<AdapterType>('rest_json');
	let pBaseURL = $state('');
	let pCredentials = $state('');
	let pCredentialsHint = $state('');
	let pCountryCodes = $state<string[]>([]);
	let pIsEnabled = $state(true);
	let pPriority = $state<number>(100);
	let pRateLimitRPM = $state<number>(60);

	// Live Sourcing Tester state
	let testQuery = $state('');
	let testForceAllTiers = $state(true);
	let testBypassCache = $state(true);
	let runningTest = $state(false);
	let blockingDomain = $state<string | null>(null);
	let testResult = $state<TestSearchResponse | null>(null);
	let testCameraOpen = $state(false);
	let analyzingTestPhoto = $state(false);
	let listeningTestVoice = $state(false);
	let testRecognitionRef: any = null;
	let expandedTesterXRayKey = $state<string | null>(null);
	let expandedImportXRayId = $state<string | null>(null);
	let expandedOrderXRayId = $state<string | null>(null);

	async function handleTestPhotoSelected(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error('Please upload an image file (JPG, PNG, WebP)');
			return;
		}
		analyzingTestPhoto = true;
		try {
			const resized = await resizeImageFile(file);
			const fd = new FormData();
			fd.append('image', resized);
			const res = await fetch(
				`/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
				{ method: 'POST', body: fd }
			);
			const json = await res.json().catch(() => null);
			const data = json?.data;
			const detected: string[] =
				Array.isArray(data?.detected_items) && data.detected_items.length > 0
					? data.detected_items
					: Array.isArray(data?.detected_foods)
						? data.detected_foods
						: [];
			const q = (data?.query_used || detected[0] || '').trim();
			if (res.ok && q && !data?.is_fallback) {
				testQuery = q;
				toast.success(`AI identified: ${q}`);
				void runLiveTestSearch();
			} else {
				toast.error('Could not identify the product — try a clearer photo');
			}
		} catch {
			toast.error('Visual search failed — please try again');
		} finally {
			analyzingTestPhoto = false;
		}
	}

	function toggleTestVoiceSearch() {
		if (listeningTestVoice) {
			try {
				testRecognitionRef?.stop();
			} catch {}
			listeningTestVoice = false;
			return;
		}
		const SR = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
		if (!SR) {
			toast.error('Voice search is not supported in this browser');
			return;
		}
		try {
			const rec = new SR();
			rec.lang = country.code === 'BD' ? 'bn-BD' : 'en-GB';
			rec.interimResults = false;
			rec.maxAlternatives = 1;
			rec.onstart = () => {
				listeningTestVoice = true;
			};
			rec.onresult = (ev: any) => {
				const transcript = String(ev?.results?.[0]?.[0]?.transcript || '').trim();
				if (transcript) {
					testQuery = transcript;
					toast.success(`Heard: "${transcript}"`);
					void runLiveTestSearch();
				}
			};
			rec.onerror = () => {
				listeningTestVoice = false;
				toast.error('Could not capture voice — please try again');
			};
			rec.onend = () => {
				listeningTestVoice = false;
			};
			testRecognitionRef = rec;
			rec.start();
		} catch {
			listeningTestVoice = false;
			toast.error('Voice search could not start');
		}
	}

	onDestroy(() => {
		try {
			testRecognitionRef?.stop();
		} catch {}
	});

	// Merchant Import Approval Queue state
	let importFilter = $state<'pending_review' | 'approved' | 'rejected' | 'all'>('pending_review');
	let importItems = $state<AdminSourcingImportItem[]>([]);
	let pendingImportsCount = $state<number>(0);
	let loadingImports = $state(false);
	let importPriceOverrides = $state<Record<string, string>>({});
	let importRejectReasons = $state<Record<string, string>>({});
	let actingImportId = $state<string | null>(null);
	let expandedImportQuoteId = $state<string | null>(null);
	interface ImportQuoteDraft {
		overridePriceMajor: string;
		commissionMajor: string;
		deliveryChargeMajor: string;
		originCountry: string;
		deliveryMethod: DeliveryMethod;
		etaLabel: string;
	}
	let importQuoteDrafts = $state<Record<string, ImportQuoteDraft>>({});

	// Concierge & B2B Order Desk state
	let conciergeFilter = $state<string>('active');
	let orderKindFilter = $state<OrderKindFilter>('all');
	let conciergeOrders = $state<AdminConciergeOrder[]>([]);
	let activeConciergeCount = $state<number>(0);
	let loadingConcierge = $state(false);
	let riders = $state<RiderOption[]>([]);
	let statusDrafts = $state<Record<string, string>>({});
	let noteDrafts = $state<Record<string, string>>({});
	let priceOverrideDrafts = $state<Record<string, string>>({});
	let riderDrafts = $state<Record<string, string>>({});
	let actingOrderId = $state<string | null>(null);
	let expandedOrderQuoteId = $state<string | null>(null);
	interface OrderQuoteDraft {
		quotedTotalMajor: string;
		commissionMajor: string;
		deliveryChargeMajor: string;
		advancePct: string;
		originCountry: string;
		deliveryMethod: DeliveryMethod;
		etaLabel: string;
		adminNotes: string;
		requiresAdminQuote: boolean;
	}
	let orderQuoteDrafts = $state<Record<string, OrderQuoteDraft>>({});

	const CONCIERGE_STATUS_OPTIONS = [
		'quoted',
		'advance_paid',
		'purchasing',
		'inbound_transit',
		'arrived_hub',
		'out_for_delivery',
		'delivered',
		'cancelled',
		'refunded'
	];

	async function loadConciergeOrders(st = conciergeFilter, kind: OrderKindFilter = orderKindFilter) {
		loadingConcierge = true;
		try {
			const [ordRes, drvRes] = await Promise.all([
				api.get<{ items: AdminConciergeOrder[]; active_count: number }>(
					`/admin/sourcing/orders?status=${encodeURIComponent(st)}&order_kind=${encodeURIComponent(kind)}`
				),
				riders.length === 0 ? api.get<any>('/admin/fleet/drivers').catch(() => null) : Promise.resolve(null)
			]);
			if (ordRes.success && ordRes.data) {
				conciergeOrders = Array.isArray(ordRes.data.items) ? ordRes.data.items : [];
				activeConciergeCount = ordRes.data.active_count ?? 0;
				const nextSt: Record<string, string> = {};
				const nextNotes: Record<string, string> = {};
				const nextRiders: Record<string, string> = {};
				for (const o of conciergeOrders) {
					nextSt[o.id] = o.status;
					nextNotes[o.id] = o.admin_notes || '';
					nextRiders[o.id] = o.driver_id || '';
				}
				statusDrafts = nextSt;
				noteDrafts = nextNotes;
				riderDrafts = nextRiders;
			}
			if (drvRes?.success) {
				const raw = Array.isArray(drvRes.data)
					? drvRes.data
					: Array.isArray(drvRes.data?.drivers)
						? drvRes.data.drivers
						: Array.isArray(drvRes.data?.items)
							? drvRes.data.items
							: [];
				riders = raw.map((d: any) => ({
					id: d.id,
					full_name: d.full_name || d.name || d.user?.full_name || 'Rider',
					phone: d.phone || d.user?.phone || '',
					status: d.status || ''
				}));
			}
		} catch {
			// non-blocking
		} finally {
			loadingConcierge = false;
		}
	}

	async function saveConciergeOrderStatus(ord: AdminConciergeOrder, markAdvancePaid = false) {
		if (!canEdit || actingOrderId) return;
		actingOrderId = ord.id;
		try {
			const res = await api.patch(`/admin/sourcing/orders/${ord.id}/status`, {
				status: statusDrafts[ord.id] || ord.status,
				admin_notes: noteDrafts[ord.id] || '',
				mark_advance_paid: markAdvancePaid
			});
			if (res.success) {
				toast.success(`Updated ${ord.order_code}`);
				await loadConciergeOrders();
			} else {
				toast.error(res.message || 'Failed to update status');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update status');
		} finally {
			actingOrderId = null;
		}
	}

	function toggleOrderQuoteEditor(ord: AdminConciergeOrder) {
		if (expandedOrderQuoteId === ord.id) {
			expandedOrderQuoteId = null;
			return;
		}
		const deliveryMinor =
			ord.delivery_charge_minor != null
				? ord.delivery_charge_minor
				: (ord.inbound_shipping_minor || 0) + (ord.last_mile_fee_minor || 0);
		const derivedAdvPct =
			ord.advance_pct != null
				? ord.advance_pct
				: ord.total_price_minor > 0
					? Math.round((ord.advance_required_minor / ord.total_price_minor) * 100)
					: 30;
		const dm = (ord.delivery_method as DeliveryMethod) || defaultDeliveryMethod || 'own_fleet';
		orderQuoteDrafts = {
			...orderQuoteDrafts,
			[ord.id]: {
				quotedTotalMajor: ((ord.total_price_minor || 0) / 100).toFixed(2),
				commissionMajor: ((ord.commission_minor || 0) / 100).toFixed(2),
				deliveryChargeMajor: (deliveryMinor / 100).toFixed(2),
				advancePct: String(derivedAdvPct),
				originCountry: (ord.origin_country || '').toUpperCase(),
				deliveryMethod: DELIVERY_METHOD_OPTIONS.some((o) => o.value === dm) ? dm : 'own_fleet',
				etaLabel: ord.eta_label || '',
				adminNotes: noteDrafts[ord.id] ?? ord.admin_notes ?? '',
				requiresAdminQuote: Boolean(ord.requires_admin_quote)
			}
		};
		expandedOrderQuoteId = ord.id;
	}

	async function saveOrderQuoteOverride(ord: AdminConciergeOrder) {
		if (!canEdit || actingOrderId) return;
		const draft = orderQuoteDrafts[ord.id];
		if (!draft) return;
		const body: Record<string, unknown> = {
			admin_notes: draft.adminNotes.trim(),
			requires_admin_quote: draft.requiresAdminQuote,
			delivery_method: draft.deliveryMethod
		};
		if (draft.quotedTotalMajor.trim() !== '' && Number.isFinite(Number(draft.quotedTotalMajor)) && Number(draft.quotedTotalMajor) > 0) {
			body.quoted_total_minor = Math.round(Number(draft.quotedTotalMajor) * 100);
		}
		if (draft.commissionMajor.trim() !== '' && Number.isFinite(Number(draft.commissionMajor)) && Number(draft.commissionMajor) >= 0) {
			body.commission_minor = Math.round(Number(draft.commissionMajor) * 100);
		}
		if (draft.deliveryChargeMajor.trim() !== '' && Number.isFinite(Number(draft.deliveryChargeMajor)) && Number(draft.deliveryChargeMajor) >= 0) {
			body.delivery_charge_minor = Math.round(Number(draft.deliveryChargeMajor) * 100);
		}
		if (draft.advancePct.trim() !== '' && Number.isFinite(Number(draft.advancePct)) && Number(draft.advancePct) >= 0 && Number(draft.advancePct) <= 100) {
			body.advance_pct = Number(draft.advancePct);
		}
		if (draft.originCountry.trim()) {
			body.origin_country = draft.originCountry.trim().toUpperCase();
		}
		if (draft.etaLabel.trim()) {
			body.eta_label = draft.etaLabel.trim();
		}
		actingOrderId = ord.id;
		try {
			const res = await api.post(`/admin/sourcing/orders/${ord.id}/override-price`, body);
			if (res.success) {
				toast.success(`Quote saved for ${ord.order_code}`);
				expandedOrderQuoteId = null;
				await loadConciergeOrders();
			} else {
				toast.error(res.message || 'Failed to save quote override');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to save quote override');
		} finally {
			actingOrderId = null;
		}
	}

	async function overrideConciergePrice(ord: AdminConciergeOrder) {
		if (!canEdit || actingOrderId) return;
		const raw = (priceOverrideDrafts[ord.id] || '').trim();
		if (!raw || !Number.isFinite(Number(raw)) || Number(raw) <= 0) {
			toast.error('Enter a valid override total price');
			return;
		}
		actingOrderId = ord.id;
		try {
			const res = await api.post(`/admin/sourcing/orders/${ord.id}/override-price`, {
				quoted_total_minor: Math.round(Number(raw) * 100),
				admin_notes: noteDrafts[ord.id] || ''
			});
			if (res.success) {
				toast.success(`Price updated for ${ord.order_code}`);
				priceOverrideDrafts = { ...priceOverrideDrafts, [ord.id]: '' };
				await loadConciergeOrders();
			} else {
				toast.error(res.message || 'Failed to override price');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to override price');
		} finally {
			actingOrderId = null;
		}
	}

	async function assignConciergeRider(ord: AdminConciergeOrder) {
		if (!canEdit || actingOrderId) return;
		const drvId = (riderDrafts[ord.id] || '').trim();
		if (!drvId) {
			toast.error('Select a KAZI Rider first');
			return;
		}
		actingOrderId = ord.id;
		try {
			const res = await api.post(`/admin/sourcing/orders/${ord.id}/assign-rider`, {
				driver_id: drvId
			});
			if (res.success) {
				toast.success(`Rider assigned to ${ord.order_code}`);
				await loadConciergeOrders();
			} else {
				toast.error(res.message || 'Failed to assign rider');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to assign rider');
		} finally {
			actingOrderId = null;
		}
	}

	async function loadImports(status = importFilter) {
		loadingImports = true;
		try {
			const res = await api.get<{ items: AdminSourcingImportItem[]; pending_count: number }>(
				`/admin/sourcing/imports?status=${encodeURIComponent(status)}`
			);
			if (res.success && res.data) {
				importItems = Array.isArray(res.data.items) ? res.data.items : [];
				pendingImportsCount = res.data.pending_count ?? 0;
			}
		} catch {
			// non-blocking
		} finally {
			loadingImports = false;
		}
	}

	function toggleImportQuoteEditor(imp: AdminSourcingImportItem) {
		if (expandedImportQuoteId === imp.id) {
			expandedImportQuoteId = null;
			return;
		}
		const dm = (imp.delivery_method as DeliveryMethod) || defaultDeliveryMethod || 'own_fleet';
		importQuoteDrafts = {
			...importQuoteDrafts,
			[imp.id]: {
				overridePriceMajor: ((imp.price_minor || 0) / 100).toFixed(2),
				commissionMajor: imp.commission_minor != null ? (imp.commission_minor / 100).toFixed(2) : '',
				deliveryChargeMajor: imp.delivery_charge_minor != null ? (imp.delivery_charge_minor / 100).toFixed(2) : '0',
				originCountry: (imp.origin_country || '').toUpperCase(),
				deliveryMethod: DELIVERY_METHOD_OPTIONS.some((o) => o.value === dm) ? dm : 'own_fleet',
				etaLabel: imp.eta_label || ''
			}
		};
		expandedImportQuoteId = imp.id;
	}

	async function approveImport(item: AdminSourcingImportItem, useQuoteDraft = false) {
		if (!canEdit || actingImportId) return;
		actingImportId = item.id;
		try {
			const body: Record<string, unknown> = {};
			if (useQuoteDraft && importQuoteDrafts[item.id]) {
				const d = importQuoteDrafts[item.id];
				if (d.overridePriceMajor.trim() !== '' && Number.isFinite(Number(d.overridePriceMajor)) && Number(d.overridePriceMajor) > 0) {
					body.override_price_minor = Math.round(Number(d.overridePriceMajor) * 100);
				}
				if (d.commissionMajor.trim() !== '' && Number.isFinite(Number(d.commissionMajor)) && Number(d.commissionMajor) >= 0) {
					body.commission_minor = Math.round(Number(d.commissionMajor) * 100);
				}
				if (d.deliveryChargeMajor.trim() !== '' && Number.isFinite(Number(d.deliveryChargeMajor)) && Number(d.deliveryChargeMajor) >= 0) {
					body.delivery_charge_minor = Math.round(Number(d.deliveryChargeMajor) * 100);
				}
				if (d.originCountry.trim()) {
					body.origin_country = d.originCountry.trim().toUpperCase();
				}
				body.delivery_method = d.deliveryMethod;
				if (d.etaLabel.trim()) {
					body.eta_label = d.etaLabel.trim();
				}
			} else {
				const rawOv = (importPriceOverrides[item.id] || '').trim();
				if (rawOv !== '' && Number.isFinite(Number(rawOv)) && Number(rawOv) > 0) {
					body.override_price_minor = Math.round(Number(rawOv) * 100);
				}
			}
			const res = await api.post(`/admin/sourcing/imports/${item.id}/approve`, body);
			if (res.success) {
				toast.success(`Approved "${item.name}"`);
				if (expandedImportQuoteId === item.id) expandedImportQuoteId = null;
				await loadImports();
			} else {
				toast.error(res.message || 'Failed to approve import');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to approve import');
		} finally {
			actingImportId = null;
		}
	}

	async function rejectImport(item: AdminSourcingImportItem) {
		if (!canEdit || actingImportId) return;
		actingImportId = item.id;
		try {
			const reason = (importRejectReasons[item.id] || '').trim() || 'Rejected by Admin';
			const res = await api.post(`/admin/sourcing/imports/${item.id}/reject`, { reason });
			if (res.success) {
				toast.success(`Rejected "${item.name}"`);
				await loadImports();
			} else {
				toast.error(res.message || 'Failed to reject import');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to reject import');
		} finally {
			actingImportId = null;
		}
	}

	function fmtMinor(minor: number | undefined, cur?: string): string {
		const val = ((minor || 0) / 100).toFixed(2);
		const code = (cur || '').toUpperCase();
		const sym =
			code === 'GBP' ? '£' : code === 'USD' ? '$' : code === 'EUR' ? '€' : code === 'BDT' ? '৳' : currSymbol;
		return `${sym}${val}`;
	}

	async function runLiveTestSearch(e?: SubmitEvent) {
		e?.preventDefault();
		if (runningTest) return;
		if (!testQuery.trim()) {
			toast.error('Enter a product query to test (English, Bangla, or Banglish)');
			return;
		}
		runningTest = true;
		try {
			const res = await api.post<TestSearchResponse>('/admin/sourcing/test-search', {
				query: testQuery.trim(),
				scope_type: scopeType,
				scope_id: scopeType === 'global' ? '' : scopeId,
				country_code: country.current?.code || 'BD',
				force_all_tiers: testForceAllTiers,
				bypass_cache: testBypassCache,
				max_results: 8
			});
			if (res.success && res.data) {
				testResult = res.data;
			} else {
				toast.error(res.message || 'Live sourcing test failed');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Live sourcing test failed');
		} finally {
			runningTest = false;
		}
	}

	async function quickBlockDomain(domain: string) {
		if (!canEdit || !domain || domain === 'kazi.internal' || blockingDomain) return;
		blockingDomain = domain;
		try {
			const res = await api.post<{ domain: string; blocked_domains: string[] }>('/admin/sourcing/block-domain', {
				domain,
				scope_type: scopeType,
				scope_id: scopeType === 'global' ? '' : scopeId
			});
			if (res.success) {
				if (Array.isArray(res.data?.blocked_domains)) {
					blockedDomains = res.data.blocked_domains;
				} else if (!blockedDomains.includes(domain)) {
					blockedDomains = [...blockedDomains, domain];
				}
				toast.success(`Blocked ${domain}`);
				void loadAll();
			} else {
				toast.error(res.message || 'Failed to block domain');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to block domain');
		} finally {
			blockingDomain = null;
		}
	}

	const activeSavedOverride = $derived.by(() => {
		if (scopeType === 'global') {
			return allSettings.find((s) => s.scope_type === 'global') ?? null;
		}
		if (!scopeId) return null;
		return allSettings.find((s) => s.scope_type === scopeType && s.scope_id === scopeId) ?? null;
	});

	const globalBaseline = $derived(allSettings.find((s) => s.scope_type === 'global') ?? null);

	const scopeOptions = $derived.by(() => {
		if (scopeType === 'country') {
			return countries.map((c) => ({ id: c.id, label: `${c.name} (${c.code})` }));
		}
		if (scopeType === 'zone') {
			return zones.map((z) => ({ id: z.id, label: z.city_name ? `${z.name} (${z.city_name})` : z.name }));
		}
		if (scopeType === 'merchant') {
			return stores.map((s) => ({ id: s.id, label: s.business_name }));
		}
		return [];
	});

	const simulatorResult = $derived.by(() => {
		const source = Math.max(0, Number(simSourcePriceMajor) || 0);
		let commission = 0;
		if (commissionType === 'fixed') {
			commission = Math.max(0, Number(commissionFixedMajor) || 0);
		} else if (commissionType === 'percentage') {
			commission = (source * Math.max(0, Number(commissionPct) || 0)) / 100;
		} else {
			const matched = commissionTiers.find((t) => {
				const minOk = source >= (Number(t.minMajor) || 0);
				const maxVal = t.maxMajor.trim() === '' ? null : Number(t.maxMajor);
				const maxOk = maxVal === null || !Number.isFinite(maxVal) || source <= maxVal;
				return minOk && maxOk;
			});
			if (matched) {
				commission = (source * (Number(matched.ratePct) || 0)) / 100 + (Number(matched.flatMajor) || 0);
			}
		}
		const inbound = Math.max(0, Number(inboundBufferMajor) || 0);
		const lastMile = Math.max(0, Number(lastMileFeeMajor) || 0);
		const total = source + commission + inbound + lastMile;
		const advancePct = Math.min(100, Math.max(0, Number(customerAdvancePct) || 0));
		const advanceDue = (total * advancePct) / 100;
		const balanceDue = Math.max(0, total - advanceDue);
		return { source, commission, inbound, lastMile, total, advanceDue, balanceDue };
	});

	function hydrateDraft(src: SourcingSettingsItem | null) {
		const item = src ?? globalBaseline;
		if (!item) return;
		customerSourcingEnabled = Boolean(item.customer_sourcing_enabled);
		merchantImportEnabled = Boolean(item.merchant_import_enabled);
		tier2PartnerAPIsEnabled = Boolean(item.tier2_partner_apis_enabled);
		tier3WebSearchEnabled = Boolean(item.tier3_web_search_enabled);
		allowedDomains = Array.isArray(item.allowed_domains) ? [...item.allowed_domains] : [];
		blockedDomains = Array.isArray(item.blocked_domains) ? [...item.blocked_domains] : [];
		commissionType = item.commission_type || 'percentage';
		commissionFixedMajor = Number(((item.commission_fixed || 0) / 100).toFixed(2));
		commissionPct = Number(item.commission_pct ?? 10);
		commissionTiers = (item.commission_tiers || []).map((t) => ({
			minMajor: Number(((t.min_amount_minor || 0) / 100).toFixed(2)),
			maxMajor: t.max_amount_minor != null ? String(Number((t.max_amount_minor / 100).toFixed(2))) : '',
			ratePct: Number(t.rate_pct ?? 0),
			flatMajor: Number(((t.flat_minor || 0) / 100).toFixed(2))
		}));
		inboundBufferMajor = Number(((item.inbound_shipping_buffer || 0) / 100).toFixed(2));
		lastMileFeeMajor = Number(((item.last_mile_delivery_fee || 0) / 100).toFixed(2));
		customerAdvancePct = Number(item.customer_advance_pct ?? 30);
		merchantMaxMarkupPct = Number(item.merchant_max_markup_pct ?? 25);
		merchantApprovalMode = item.merchant_import_approval_mode || 'admin_review';
		autoApproveLimitMajor =
			item.auto_approve_limit_minor != null
				? String(Number((item.auto_approve_limit_minor / 100).toFixed(2)))
				: '';

		gapSharingEnabled = Boolean(item.gap_sharing_enabled);
		gapShareMode = item.gap_share_mode === 'fixed' ? 'fixed' : 'percentage';
		gapBuyerSharePct = Number(item.gap_buyer_share_pct ?? 50);
		gapBuyerFixedMajor = Number(((item.gap_buyer_fixed_minor || 0) / 100).toFixed(2));
		gapMinMarginPct = Number(item.gap_min_margin_pct ?? 5);

		advanceTiersEnabled = Boolean(item.advance_tiers_enabled);
		advanceTiers = (item.advance_tiers || []).map((t) => ({
			minMajor: Number(((t.min_amount_minor || 0) / 100).toFixed(2)),
			maxMajor: t.max_amount_minor != null ? String(Number((t.max_amount_minor / 100).toFixed(2))) : '',
			advancePct: Number(t.advance_pct ?? (t.mode === 'full_payment' ? 100 : t.mode === 'admin_quote' ? 0 : 30)),
			mode: t.mode || 'advance'
		}));

		deliverableOriginCountries = Array.isArray(item.deliverable_origin_countries)
			? [...item.deliverable_origin_countries]
			: [];
		blockedOriginCountries = Array.isArray(item.blocked_origin_countries)
			? [...item.blocked_origin_countries]
			: [];
		defaultDeliveryMethod =
			item.default_delivery_method === 'seller_direct' ||
			item.default_delivery_method === 'own_fleet' ||
			item.default_delivery_method === 'courier_api'
				? item.default_delivery_method
				: 'own_fleet';
		defaultEtaDaysMin = Number(item.default_eta_days_min ?? 2);
		defaultEtaDaysMax = Number(item.default_eta_days_max ?? 5);
	}

	function selectScope(nextType: ScopeType, nextId = '') {
		scopeType = nextType;
		scopeId = nextType === 'global' ? '' : nextId;
		const found =
			nextType === 'global'
				? allSettings.find((s) => s.scope_type === 'global') ?? null
				: nextId
					? allSettings.find((s) => s.scope_type === nextType && s.scope_id === nextId) ?? null
					: null;
		hydrateDraft(found);
	}

	function normalizeDomainInput(raw: string): string {
		let d = raw.trim().toLowerCase();
		d = d.replace(/^https?:\/\//, '').replace(/^www\./, '');
		const cut = d.search(/[/?#]/);
		if (cut >= 0) d = d.slice(0, cut);
		return d.replace(/^\.+|\.+$/g, '');
	}

	function addDomain(kind: 'allowed' | 'blocked') {
		const raw = kind === 'allowed' ? allowedDomainInput : blockedDomainInput;
		const clean = normalizeDomainInput(raw);
		if (!clean || !clean.includes('.')) {
			const msg = 'Enter a valid domain (e.g. amazon.co.uk or chaldal.com)';
			domainError = { ...domainError, [kind]: msg };
			toast.error(msg);
			return;
		}
		domainError = { ...domainError, [kind]: undefined };
		if (kind === 'allowed') {
			if (!allowedDomains.includes(clean)) allowedDomains = [...allowedDomains, clean];
			allowedDomainInput = '';
		} else {
			if (!blockedDomains.includes(clean)) blockedDomains = [...blockedDomains, clean];
			blockedDomainInput = '';
		}
	}

	function addTierRow() {
		commissionTiers = [...commissionTiers, { minMajor: 0, maxMajor: '', ratePct: 10, flatMajor: 0 }];
	}

	function removeTierRow(idx: number) {
		commissionTiers = commissionTiers.filter((_, i) => i !== idx);
	}

	function addAdvanceTierRow() {
		advanceTiers = [...advanceTiers, { minMajor: 0, maxMajor: '', advancePct: 30, mode: 'advance' }];
	}

	function removeAdvanceTierRow(idx: number) {
		advanceTiers = advanceTiers.filter((_, i) => i !== idx);
	}

	function addOriginCountries(kind: 'deliverable' | 'blocked') {
		const raw = kind === 'deliverable' ? deliverableOriginInput : blockedOriginInput;
		const parsed = raw
			.split(/[,\s]+/)
			.map((s) => s.trim().toUpperCase())
			.filter((s) => /^[A-Z]{2,3}$/.test(s));
		if (parsed.length === 0) {
			toast.error('Enter 2-letter ISO country codes (e.g. BD, GB, US, AE)');
			return;
		}
		if (kind === 'deliverable') {
			const next = [...deliverableOriginCountries];
			for (const c of parsed) if (!next.includes(c)) next.push(c);
			deliverableOriginCountries = next;
			deliverableOriginInput = '';
		} else {
			const next = [...blockedOriginCountries];
			for (const c of parsed) if (!next.includes(c)) next.push(c);
			blockedOriginCountries = next;
			blockedOriginInput = '';
		}
	}

	async function loadHealth() {
		checkingHealth = true;
		try {
			const res = await api.get<HealthPayload>('/admin/sourcing/health');
			if (res.success && res.data) health = res.data;
		} catch {
			// non-blocking
		} finally {
			checkingHealth = false;
		}
	}

	async function loadAll() {
		loading = true;
		try {
			const [setRes, partRes, cRes, zRes, sRes] = await Promise.all([
				api.get<{ items: SourcingSettingsItem[] }>('/admin/sourcing/settings'),
				api.get<{ items: PartnerAPISource[] }>('/admin/sourcing/partner-sources'),
				api.get<any>('/admin/countries').catch(() => null),
				api.get<any>('/admin/zones').catch(() => null),
				api.get<any>('/admin/stores').catch(() => null)
			]);
			if (setRes.success && Array.isArray(setRes.data?.items)) {
				allSettings = setRes.data.items;
			}
			if (partRes.success && Array.isArray(partRes.data?.items)) {
				partnerSources = partRes.data.items;
			}
			const extractList = (r: any) => {
				if (!r?.success) return [];
				if (Array.isArray(r.data)) return r.data;
				if (Array.isArray(r.data?.items)) return r.data.items;
				if (Array.isArray(r.data?.data)) return r.data.data;
				return [];
			};
			countries = extractList(cRes);
			zones = extractList(zRes);
			stores = extractList(sRes);

			hydrateDraft(activeSavedOverride);
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load sourcing configuration');
		} finally {
			loading = false;
		}
	}

	async function saveSettings() {
		if (!canEdit || saving) return;
		if (scopeType !== 'global' && !scopeId) {
			toast.error(`Please select a ${scopeType} first`);
			return;
		}
		const mPct = Number(merchantMaxMarkupPct);
		if (!Number.isFinite(mPct) || mPct < 0 || mPct > 500) {
			markupError = 'Max markup must be between 0% and 500%.';
			activeTab = 'merchant';
			toast.error(markupError);
			return;
		}
		markupError = '';
		saving = true;
		try {
			const payload = {
				scope_type: scopeType,
				scope_id: scopeType === 'global' ? null : scopeId,
				customer_sourcing_enabled: customerSourcingEnabled,
				merchant_import_enabled: merchantImportEnabled,
				tier2_partner_apis_enabled: tier2PartnerAPIsEnabled,
				tier3_web_search_enabled: tier3WebSearchEnabled,
				allowed_domains: allowedDomains,
				blocked_domains: blockedDomains,
				commission_type: commissionType,
				commission_fixed: Math.round((Number(commissionFixedMajor) || 0) * 100),
				commission_pct: Number(commissionPct) || 0,
				commission_tiers: commissionTiers.map((t) => ({
					min_amount_minor: Math.round((Number(t.minMajor) || 0) * 100),
					max_amount_minor:
						t.maxMajor.trim() === '' || !Number.isFinite(Number(t.maxMajor))
							? null
							: Math.round(Number(t.maxMajor) * 100),
					rate_pct: Number(t.ratePct) || 0,
					flat_minor: Math.round((Number(t.flatMajor) || 0) * 100)
				})),
				inbound_shipping_buffer: Math.round((Number(inboundBufferMajor) || 0) * 100),
				last_mile_delivery_fee: Math.round((Number(lastMileFeeMajor) || 0) * 100),
				customer_advance_pct: Number(customerAdvancePct) || 0,
				merchant_max_markup_pct: Number(merchantMaxMarkupPct) || 0,
				merchant_import_approval_mode: merchantApprovalMode,
				auto_approve_limit_minor:
					autoApproveLimitMajor.trim() === '' || !Number.isFinite(Number(autoApproveLimitMajor))
						? null
						: Math.max(0, Math.round(Number(autoApproveLimitMajor) * 100)),
				gap_sharing_enabled: gapSharingEnabled,
				gap_share_mode: gapShareMode,
				gap_buyer_share_pct: Math.min(100, Math.max(0, Number(gapBuyerSharePct) || 0)),
				gap_buyer_fixed_minor: Math.max(0, Math.round((Number(gapBuyerFixedMajor) || 0) * 100)),
				gap_min_margin_pct: Math.min(100, Math.max(0, Number(gapMinMarginPct) || 0)),
				advance_tiers_enabled: advanceTiersEnabled,
				advance_tiers: advanceTiers.map((t) => ({
					min_amount_minor: Math.max(0, Math.round((Number(t.minMajor) || 0) * 100)),
					max_amount_minor:
						t.maxMajor.trim() === '' || !Number.isFinite(Number(t.maxMajor))
							? null
							: Math.max(0, Math.round(Number(t.maxMajor) * 100)),
					advance_pct:
						t.mode === 'full_payment'
							? 100
							: t.mode === 'admin_quote'
								? 0
								: Math.min(100, Math.max(0, Number(t.advancePct) || 0)),
					mode: t.mode
				})),
				deliverable_origin_countries: deliverableOriginCountries,
				blocked_origin_countries: blockedOriginCountries,
				default_delivery_method: defaultDeliveryMethod,
				default_eta_days_min: Math.max(0, Math.round(Number(defaultEtaDaysMin) || 0)),
				default_eta_days_max: Math.max(
					Math.max(0, Math.round(Number(defaultEtaDaysMin) || 0)),
					Math.round(Number(defaultEtaDaysMax) || 0)
				)
			};
			const res = await api.put<SourcingSettingsItem>('/admin/sourcing/settings', payload);
			if (res.success && res.data) {
				const idx = allSettings.findIndex((s) => s.id === res.data!.id);
				if (idx >= 0) {
					allSettings = allSettings.map((s) => (s.id === res.data!.id ? res.data! : s));
				} else {
					allSettings = [...allSettings, res.data];
				}
				hydrateDraft(res.data);
				toast.success('Sourcing configuration saved');
			} else {
				toast.error(res.message || 'Failed to save sourcing configuration');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to save sourcing configuration');
		} finally {
			saving = false;
		}
	}

	async function deleteOverride(id: string) {
		if (!canEdit) return;
		try {
			const res = await api.delete(`/admin/sourcing/settings/${id}`);
			if (res.success) {
				allSettings = allSettings.filter((s) => s.id !== id);
				selectScope('global');
				toast.success('Override removed — reverted to global default');
			} else {
				toast.error(res.message || 'Failed to remove override');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to remove override');
		}
	}

	function openNewPartnerEditor() {
		editingPartnerId = null;
		pName = '';
		pAdapter = 'rest_json';
		pBaseURL = '';
		pCredentials = '';
		pCredentialsHint = '';
		pCountryCodes = [];
		pIsEnabled = true;
		pPriority = 100;
		pRateLimitRPM = 60;
		showPartnerEditor = true;
	}

	function openEditPartnerEditor(src: PartnerAPISource) {
		editingPartnerId = src.id;
		pName = src.name;
		pAdapter = src.adapter_type;
		pBaseURL = src.base_url;
		pCredentials = '';
		pCredentialsHint = src.credentials_hint || '';
		pCountryCodes = Array.isArray(src.country_codes) ? [...src.country_codes] : [];
		pIsEnabled = src.is_enabled;
		pPriority = src.priority;
		pRateLimitRPM = src.rate_limit_rpm;
		showPartnerEditor = true;
	}

	function togglePartnerCountry(code: string) {
		const cc = code.toUpperCase();
		pCountryCodes = pCountryCodes.includes(cc)
			? pCountryCodes.filter((c) => c !== cc)
			: [...pCountryCodes, cc];
	}

	async function savePartnerSource(e: SubmitEvent) {
		e.preventDefault();
		if (!canEdit || savingPartner) return;
		if (pName.trim().length < 2) {
			toast.error('Partner source name is required');
			return;
		}
		if (!/^https?:\/\//i.test(pBaseURL.trim())) {
			toast.error('Base URL must start with http:// or https://');
			return;
		}
		savingPartner = true;
		try {
			const body = {
				name: pName.trim(),
				adapter_type: pAdapter,
				base_url: pBaseURL.trim(),
				credentials: pCredentials.trim(),
				country_codes: pCountryCodes,
				is_enabled: pIsEnabled,
				priority: Math.max(0, Number(pPriority) || 100),
				rate_limit_rpm: Math.max(1, Number(pRateLimitRPM) || 60)
			};
			const res = editingPartnerId
				? await api.put<PartnerAPISource>(`/admin/sourcing/partner-sources/${editingPartnerId}`, body)
				: await api.post<PartnerAPISource>('/admin/sourcing/partner-sources', body);
			if (res.success && res.data) {
				if (editingPartnerId) {
					partnerSources = partnerSources.map((s) => (s.id === res.data!.id ? res.data! : s));
					toast.success('Partner API source updated');
				} else {
					partnerSources = [res.data, ...partnerSources];
					toast.success('Partner API source created');
				}
				showPartnerEditor = false;
				editingPartnerId = null;
				pCredentials = '';
			} else {
				toast.error(res.message || 'Failed to save partner API source');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to save partner API source');
		} finally {
			savingPartner = false;
		}
	}

	async function togglePartnerSource(src: PartnerAPISource) {
		if (!canEdit || togglingPartnerId) return;
		togglingPartnerId = src.id;
		try {
			const res = await api.patch<PartnerAPISource>(`/admin/sourcing/partner-sources/${src.id}/toggle`, {});
			if (res.success && res.data) {
				partnerSources = partnerSources.map((s) => (s.id === res.data!.id ? res.data! : s));
				toast.success(res.data.is_enabled ? `${src.name} enabled` : `${src.name} disabled`);
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to toggle partner source');
		} finally {
			togglingPartnerId = null;
		}
	}

	async function deletePartnerSource(src: PartnerAPISource) {
		if (!canEdit) return;
		try {
			const res = await api.delete(`/admin/sourcing/partner-sources/${src.id}`);
			if (res.success) {
				partnerSources = partnerSources.filter((s) => s.id !== src.id);
				if (editingPartnerId === src.id) showPartnerEditor = false;
				toast.success(`${src.name} deleted`);
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to delete partner source');
		}
	}

	async function loadSupplierScrutinySummary() {
		try {
			const res = await api.get<{ pending_scrutiny_count?: number }>('/admin/sourcing/suppliers?status=temporary_active');
			if (res.success && res.data) {
				pendingScrutinyCount = Number(res.data.pending_scrutiny_count ?? 0);
			}
		} catch {
			// non-blocking
		}
	}

	onMount(() => {
		void loadAll();
		void loadHealth();
		void loadImports('pending_review');
		void loadConciergeOrders('active');
		void loadSupplierScrutinySummary();
	});

	const tabs: Array<{ id: ActiveTab; label: string; icon: any }> = [
		{ id: 'toggles', label: 'Feature Toggles', icon: Sliders },
		{ id: 'domains', label: 'Domains', icon: ShieldCheck },
		{ id: 'pricing', label: 'Pricing & Advance', icon: BadgeDollarSign },
		{ id: 'merchant', label: 'Merchant Controls', icon: Store },
		{ id: 'partners', label: 'Partner APIs', icon: Plug },
		{ id: 'tester', label: 'Live Tester', icon: FlaskConical },
		{ id: 'imports', label: 'Merchant Imports', icon: Layers },
		{ id: 'orders', label: 'Concierge Orders', icon: ShoppingBag }
	];
</script>

<svelte:head>
	<title>Sourcing & Concierge Control Center | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-7xl space-y-5 pb-12 overflow-x-hidden">
	<!-- Header & Live Engine Health -->
	<div class="flex flex-col gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 shadow-2xs">
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex items-start gap-3 min-w-0">
				<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white shadow-sm">
					<Globe2 class="h-5 w-5" />
				</div>
				<div class="min-w-0">
					<div class="flex flex-wrap items-center gap-2">
						<h1 class="text-lg sm:text-xl font-black tracking-tight text-slate-900 dark:text-white">
							Sourcing & Concierge Engine
						</h1>
						<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 text-[10px] font-bold">
							3-TIER ZERO-MISS
						</Badge>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						Super Admin control center for Tier-2 Partner APIs, Tier-3 Web Search, pricing rules, and merchant import policies.
					</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2 shrink-0">
				<!-- SearXNG Health Pill -->
				<div
					class="inline-flex items-center gap-1.5 rounded-xl border px-2.5 py-1.5 text-[11px] font-bold {health?.searxng?.status === 'healthy'
						? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300'
						: 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-800/60 dark:bg-amber-950/40 dark:text-amber-300'}"
				>
					{#if health?.searxng?.status === 'healthy'}
						<CheckCircle2 class="h-3.5 w-3.5 shrink-0" />
					{:else}
						<AlertTriangle class="h-3.5 w-3.5 shrink-0" />
					{/if}
					<span>SearXNG</span>
					{#if health?.searxng}
						<span class="font-mono text-[10px] opacity-80">{health.searxng.latency_ms}ms</span>
					{/if}
				</div>

				<!-- Crawl4AI Health Pill -->
				<div
					class="inline-flex items-center gap-1.5 rounded-xl border px-2.5 py-1.5 text-[11px] font-bold {health?.crawl4ai?.status === 'healthy'
						? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300'
						: 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-800/60 dark:bg-amber-950/40 dark:text-amber-300'}"
				>
					{#if health?.crawl4ai?.status === 'healthy'}
						<CheckCircle2 class="h-3.5 w-3.5 shrink-0" />
					{:else}
						<AlertTriangle class="h-3.5 w-3.5 shrink-0" />
					{/if}
					<span>Crawl4AI</span>
					{#if health?.crawl4ai}
						<span class="font-mono text-[10px] opacity-80">{health.crawl4ai.latency_ms}ms</span>
					{/if}
				</div>

				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={checkingHealth}
					onclick={loadHealth}
					class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
				>
					<RefreshCw class="h-3.5 w-3.5 {checkingHealth ? 'animate-spin' : ''}" />
					<span>Check</span>
				</Button>
			</div>
		</div>

		<!-- Quick-Add Supplier Website Bar & Manager Scrutiny Pill -->
		<div class="flex flex-col gap-2 border-t border-slate-100 dark:border-slate-800 pt-3 sm:flex-row sm:items-center sm:justify-between">
			<form
				onsubmit={(e) => {
					e.preventDefault();
					void quickAddSupplierFromHeader();
				}}
				class="flex flex-1 flex-wrap items-center gap-2 max-w-xl"
			>
				<Input
					bind:value={headerQuickUrl}
					placeholder="Quick-add supplier website (e.g. www.argos.co.uk, temu.com)..."
					class="h-8 flex-1 min-w-[210px] rounded-xl text-xs"
				/>
				<Button
					type="submit"
					size="sm"
					disabled={addingHeaderSupplier || !headerQuickUrl.trim()}
					class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer"
				>
					{#if addingHeaderSupplier}
						<Loader2 class="h-3.5 w-3.5 animate-spin" />
					{:else}
						<Plus class="h-3.5 w-3.5" />
					{/if}
					<span>Quick-Add Supplier</span>
				</Button>
			</form>

			<div class="flex flex-wrap items-center gap-2 shrink-0">
				{#if pendingScrutinyCount > 0}
					<button
						type="button"
						onclick={() => (activeTab = 'domains')}
						class="inline-flex items-center gap-1.5 rounded-xl border border-amber-300 bg-amber-50 px-3 py-1.5 text-xs font-bold text-amber-900 hover:bg-amber-100 dark:border-amber-700/70 dark:bg-amber-950/50 dark:text-amber-200 dark:hover:bg-amber-950 transition-colors cursor-pointer"
					>
						<ShieldAlert class="h-3.5 w-3.5 text-amber-600 dark:text-amber-400" />
						<span>{pendingScrutinyCount} awaiting Manager confirmation</span>
					</button>
				{:else}
					<button
						type="button"
						onclick={() => (activeTab = 'domains')}
						class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 px-2.5 py-1.5 text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white transition-colors cursor-pointer"
					>
						<ShieldCheck class="h-3.5 w-3.5 text-emerald-600" />
						<span>Supplier Bank</span>
					</button>
				{/if}
			</div>
		</div>

		<!-- Scope Selector Strip -->
		{#if activeTab !== 'partners'}
			<div class="flex flex-col gap-3 border-t border-slate-100 dark:border-slate-800 pt-3 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex flex-wrap items-center gap-2 min-w-0">
					<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">Scope:</span>
					<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-0.5">
						{#each (['global', 'country', 'zone', 'merchant'] as const) as st}
							<button
								type="button"
								onclick={() => selectScope(st, '')}
								class="rounded-lg px-2.5 py-1 text-xs font-bold capitalize transition-colors cursor-pointer {scopeType === st
									? 'bg-[#5B4DFF] text-white shadow-2xs'
									: 'text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white'}"
							>
								{st}
							</button>
						{/each}
					</div>

					{#if scopeType !== 'global'}
						<Select.Root
							type="single"
							value={scopeId}
							onValueChange={(v) => selectScope(scopeType, v)}
						>
							<Select.Trigger class="h-8 min-w-[160px] max-w-full sm:max-w-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-2.5 text-xs font-semibold text-slate-800 dark:text-slate-100">
								{scopeOptions.find((o) => o.id === scopeId)?.label || `Select ${scopeType}...`}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="" label={`Select ${scopeType}...`}>Select {scopeType}...</Select.Item>
								{#each scopeOptions as opt (opt.id)}
									<Select.Item value={opt.id} label={opt.label}>{opt.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					{/if}
				</div>

				<div class="flex flex-wrap items-center gap-2 shrink-0">
					{#if activeSavedOverride && activeSavedOverride.scope_type !== 'global' && canEdit}
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => deleteOverride(activeSavedOverride.id)}
							class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold gap-1 cursor-pointer"
						>
							<Trash2 class="h-3.5 w-3.5" />
							<span>Remove Override</span>
						</Button>
					{/if}
					{#if canEdit}
						<Button
							type="button"
							size="sm"
							disabled={saving || (scopeType !== 'global' && !scopeId)}
							onclick={saveSettings}
							class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer"
						>
							<Save class="h-3.5 w-3.5" />
							<span>{saving ? 'Saving...' : 'Save Rules'}</span>
						</Button>
					{/if}
				</div>
			</div>

			{#if allSettings.length > 1}
				<div class="flex flex-wrap items-center gap-1.5">
					<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Saved Scopes:</span>
					{#each allSettings as ov (ov.id)}
						{@const isSelected =
							ov.scope_type === scopeType &&
							(ov.scope_type === 'global' || ov.scope_id === scopeId)}
						<button
							type="button"
							onclick={() => selectScope(ov.scope_type, ov.scope_id || '')}
							class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[11px] font-semibold transition-colors cursor-pointer {isSelected
								? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF] dark:bg-indigo-950/60 dark:text-indigo-300'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<span class="uppercase text-[9px] font-black opacity-70">{ov.scope_type}</span>
							<span>{ov.scope_label}</span>
						</button>
					{/each}
				</div>
			{/if}
		{/if}
	</div>

	<!-- Segmented Navigation Tabs -->
	<div class="flex flex-wrap items-center gap-1.5">
		{#each tabs as tab (tab.id)}
			{@const TabIcon = tab.icon}
			<button
				type="button"
				onclick={() => (activeTab = tab.id)}
				class="inline-flex shrink-0 items-center gap-1.5 rounded-xl border px-3.5 py-2 text-xs font-bold transition-all cursor-pointer {activeTab === tab.id
					? 'border-[#5B4DFF] bg-[#5B4DFF] text-white shadow-xs'
					: 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
			>
				<TabIcon class="h-3.5 w-3.5" />
				<span>{tab.label}</span>
				{#if tab.id === 'partners'}
					<span class="ml-0.5 rounded-full bg-white/20 px-1.5 py-0.2 text-[10px] font-black">
						{partnerSources.length}
					</span>
				{:else if tab.id === 'imports' && pendingImportsCount > 0}
					<span class="ml-0.5 rounded-full bg-amber-500 text-white px-1.5 py-0.2 text-[10px] font-black">
						{pendingImportsCount}
					</span>
				{:else if tab.id === 'orders' && activeConciergeCount > 0}
					<span class="ml-0.5 rounded-full bg-emerald-500 text-white px-1.5 py-0.2 text-[10px] font-black">
						{activeConciergeCount}
					</span>
				{/if}
			</button>
		{/each}
	</div>

	{#if loading}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-12 text-center text-xs font-semibold text-slate-400">
			Loading Sourcing Control Center...
		</div>
	{:else if activeTab === 'toggles'}
		<!-- TAB 1: Feature Toggles -->
		<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
			<div class="flex items-start justify-between gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs">
				<div class="space-y-1 min-w-0">
					<div class="flex items-center gap-2">
						<Search class="h-4 w-4 text-[#5B4DFF]" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Customer Concierge Sourcing</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Allow customers to search & request external items when local KAZI inventory returns zero matches.
					</p>
				</div>
				<Switch bind:checked={customerSourcingEnabled} disabled={!canEdit} />
			</div>

			<div class="flex items-start justify-between gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs">
				<div class="space-y-1 min-w-0">
					<div class="flex items-center gap-2">
						<Store class="h-4 w-4 text-emerald-500" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Merchant External Import</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Allow merchants to import external product listings into their store catalog with markup guardrails.
					</p>
				</div>
				<Switch bind:checked={merchantImportEnabled} disabled={!canEdit} />
			</div>

			<div class="flex items-start justify-between gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs">
				<div class="space-y-1 min-w-0">
					<div class="flex items-center gap-2">
						<Plug class="h-4 w-4 text-sky-500" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Tier-2 Partner APIs</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Query configured Partner API feeds (Shopify, WooCommerce, REST JSON) before falling back to web search.
					</p>
				</div>
				<Switch bind:checked={tier2PartnerAPIsEnabled} disabled={!canEdit} />
			</div>

			<div class="flex items-start justify-between gap-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs">
				<div class="space-y-1 min-w-0">
					<div class="flex items-center gap-2">
						<Globe2 class="h-4 w-4 text-amber-500" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Tier-3 Private Web Search</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Enable private-network SearXNG meta-search + Crawl4AI stealth extraction for zero-miss fallback.
					</p>
				</div>
				<Switch bind:checked={tier3WebSearchEnabled} disabled={!canEdit} />
			</div>
		</div>
	{:else if activeTab === 'domains'}
		<!-- TAB 2: Supplier Websites Bank & Manager Scrutiny + Domain Rules -->
		<div class="mb-5">
			<SupplierBankPanel onSummaryChange={(n) => (pendingScrutinyCount = n)} />
		</div>
		<div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-2xs">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2">
						<ShieldCheck class="h-4 w-4 text-emerald-600" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Allowed Domains (Whitelist)</h3>
					</div>
					<Badge variant="outline" class="text-[10px] font-bold">{allowedDomains.length}</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					When non-empty, Tier-3 sourcing ONLY extracts products from these domains. Leave empty to allow all non-blocked sites.
				</p>
				<div class="flex gap-2">
					<Input
						bind:value={allowedDomainInput}
						placeholder="e.g. amazon.co.uk, argos.co.uk, chaldal.com"
						disabled={!canEdit}
						aria-invalid={Boolean(domainError.allowed)}
						class={domainError.allowed ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}
						oninput={() => {
							if (domainError.allowed) domainError = { ...domainError, allowed: undefined };
						}}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								addDomain('allowed');
							}
						}}
					/>
					<Button type="button" size="sm" variant="outline" disabled={!canEdit} onclick={() => addDomain('allowed')} class="shrink-0 cursor-pointer">
						<Plus class="h-3.5 w-3.5 mr-1" /> Add
					</Button>
				</div>
				{#if domainError.allowed}
					<p class="text-xs font-medium text-rose-600 dark:text-rose-400" role="alert">{domainError.allowed}</p>
				{/if}
				<div class="flex flex-wrap gap-1.5 min-h-[2.5rem]">
					{#each allowedDomains as dom (dom)}
						<span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50 dark:border-emerald-800/60 dark:bg-emerald-950/40 px-2.5 py-1 text-xs font-semibold text-emerald-800 dark:text-emerald-200">
							<span>{dom}</span>
							{#if canEdit}
								<button
									type="button"
									onclick={() => (allowedDomains = allowedDomains.filter((d) => d !== dom))}
									aria-label={`Remove ${dom}`}
									class="text-emerald-600 hover:text-rose-600 cursor-pointer"
								>
									<X class="h-3 w-3" />
								</button>
							{/if}
						</span>
					{:else}
						<span class="text-xs text-slate-400 italic">Open mode — all non-blocked domains permitted.</span>
					{/each}
				</div>
			</section>

			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-2xs">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2">
						<ShieldAlert class="h-4 w-4 text-rose-600" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Blocked Domains (Blacklist)</h3>
					</div>
					<Badge variant="outline" class="text-[10px] font-bold">{blockedDomains.length}</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Domains listed here are strictly excluded from Tier-3 search results and scraping (overrides whitelist).
				</p>
				<div class="flex gap-2">
					<Input
						bind:value={blockedDomainInput}
						placeholder="e.g. spam-site.com, competitor.net"
						disabled={!canEdit}
						aria-invalid={Boolean(domainError.blocked)}
						class={domainError.blocked ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}
						oninput={() => {
							if (domainError.blocked) domainError = { ...domainError, blocked: undefined };
						}}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								addDomain('blocked');
							}
						}}
					/>
					<Button type="button" size="sm" variant="outline" disabled={!canEdit} onclick={() => addDomain('blocked')} class="shrink-0 cursor-pointer">
						<Plus class="h-3.5 w-3.5 mr-1" /> Add
					</Button>
				</div>
				{#if domainError.blocked}
					<p class="text-xs font-medium text-rose-600 dark:text-rose-400" role="alert">{domainError.blocked}</p>
				{/if}
				<div class="flex flex-wrap gap-1.5 min-h-[2.5rem]">
					{#each blockedDomains as dom (dom)}
						<span class="inline-flex items-center gap-1.5 rounded-full border border-rose-200 bg-rose-50 dark:border-rose-800/60 dark:bg-rose-950/40 px-2.5 py-1 text-xs font-semibold text-rose-800 dark:text-rose-200">
							<span>{dom}</span>
							{#if canEdit}
								<button
									type="button"
									onclick={() => (blockedDomains = blockedDomains.filter((d) => d !== dom))}
									aria-label={`Remove ${dom}`}
									class="text-rose-600 hover:text-rose-800 cursor-pointer"
								>
									<X class="h-3 w-3" />
								</button>
							{/if}
						</span>
					{:else}
						<span class="text-xs text-slate-400 italic">No domains blocked yet.</span>
					{/each}
				</div>
			</section>
		</div>
	{:else if activeTab === 'pricing'}
		<!-- TAB 3: Pricing, Commission & Advance Rules -->
		<div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
			<section class="lg:col-span-8 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5 shadow-2xs">
				<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70 px-3.5 py-2 text-xs">
					<span class="font-bold text-slate-700 dark:text-slate-200">
						Settings Base Currency: <span class="font-mono text-[#5B4DFF] dark:text-indigo-400">{activeSettingsCurrency} ({pricingCurrSymbol.trim()})</span>
					</span>
					<span class="text-[11px] text-slate-500 dark:text-slate-400">
						Automatically converted to each customer market's currency via live FX rates.
					</span>
				</div>
				<div class="space-y-2">
					<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Sourcing Commission Model</span>
					<div class="grid grid-cols-3 gap-2">
						{#each (['percentage', 'fixed', 'tiered'] as const) as ct}
							<button
								type="button"
								disabled={!canEdit}
								onclick={() => (commissionType = ct)}
								class="rounded-xl border px-3 py-2 text-xs font-bold capitalize transition-all cursor-pointer {commissionType === ct
									? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF] dark:bg-indigo-950/60 dark:text-indigo-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								{ct}
							</button>
						{/each}
					</div>
				</div>

				{#if commissionType === 'percentage'}
					<div class="max-w-xs space-y-1">
						<label for="s-comm-pct" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Sourcing Commission (%)
						</label>
						<Input id="s-comm-pct" type="number" min="0" max="100" step="0.1" bind:value={commissionPct} disabled={!canEdit} />
					</div>
				{:else if commissionType === 'fixed'}
					<div class="max-w-xs space-y-1">
						<label for="s-comm-fixed" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Fixed Sourcing Fee ({pricingCurrSymbol.trim()})
						</label>
						<Input id="s-comm-fixed" type="number" min="0" step="1" bind:value={commissionFixedMajor} disabled={!canEdit} />
					</div>
				{:else}
					<div class="space-y-2.5">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Commission Tiers ({pricingCurrSymbol.trim()})</span>
							{#if canEdit}
								<Button type="button" size="sm" variant="outline" onclick={addTierRow} class="h-7 text-xs cursor-pointer">
									<Plus class="h-3.5 w-3.5 mr-1" /> Add Tier
								</Button>
							{/if}
						</div>
						{#each commissionTiers as tier, idx (idx)}
							<div class="grid grid-cols-2 sm:grid-cols-5 gap-2 items-end rounded-xl border border-slate-200 dark:border-slate-800 p-2.5">
								<div>
									<span class="text-[10px] font-bold text-slate-400">Min ({pricingCurrSymbol.trim()})</span>
									<Input type="number" min="0" bind:value={tier.minMajor} disabled={!canEdit} class="h-8 text-xs" />
								</div>
								<div>
									<span class="text-[10px] font-bold text-slate-400">Max (blank=∞)</span>
									<Input type="text" bind:value={tier.maxMajor} placeholder="∞" disabled={!canEdit} class="h-8 text-xs" />
								</div>
								<div>
									<span class="text-[10px] font-bold text-slate-400">Rate (%)</span>
									<Input type="number" min="0" max="100" step="0.1" bind:value={tier.ratePct} disabled={!canEdit} class="h-8 text-xs" />
								</div>
								<div>
									<span class="text-[10px] font-bold text-slate-400">+ Flat ({pricingCurrSymbol.trim()})</span>
									<Input type="number" min="0" bind:value={tier.flatMajor} disabled={!canEdit} class="h-8 text-xs" />
								</div>
								<div class="flex justify-end">
									{#if canEdit}
										<Button type="button" size="sm" variant="ghost" onclick={() => removeTierRow(idx)} class="h-8 text-rose-600 cursor-pointer">
											<Trash2 class="h-3.5 w-3.5" />
										</Button>
									{/if}
								</div>
							</div>
						{:else}
							<p class="text-xs text-slate-400">No tiers configured yet — click "Add Tier" to define price brackets.</p>
						{/each}
					</div>
				{/if}

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-3 pt-2 border-t border-slate-100 dark:border-slate-800">
					<div class="space-y-1">
						<label for="s-inbound" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Inbound Shipping Buffer ({pricingCurrSymbol.trim()})
						</label>
						<Input id="s-inbound" type="number" min="0" step="1" bind:value={inboundBufferMajor} disabled={!canEdit} />
					</div>
					<div class="space-y-1">
						<label for="s-lastmile" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Last-Mile Delivery Fee ({pricingCurrSymbol.trim()})
						</label>
						<Input id="s-lastmile" type="number" min="0" step="1" bind:value={lastMileFeeMajor} disabled={!canEdit} />
					</div>
					<div class="space-y-1">
						<label for="s-advance" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Customer Advance Payment (%)
						</label>
						<Input id="s-advance" type="number" min="0" max="100" step="1" bind:value={customerAdvancePct} disabled={!canEdit} />
					</div>
				</div>
			</section>

			<!-- Live Price Breakdown Simulator -->
			<section class="lg:col-span-4 rounded-2xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/40 dark:bg-indigo-950/20 p-5 space-y-4">
				<div class="flex items-center gap-2">
					<Calculator class="h-4 w-4 text-[#5B4DFF]" />
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Live Quote Simulator</h3>
				</div>
				<div class="space-y-1">
					<label for="sim-price" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						External Source Cost ({pricingCurrSymbol.trim()})
					</label>
					<Input id="sim-price" type="number" min="0" step="10" bind:value={simSourcePriceMajor} class="bg-white dark:bg-slate-900" />
				</div>
				<div class="space-y-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 p-3.5 text-xs">
					<div class="flex justify-between"><span class="text-slate-500">Source Item Cost</span><span class="font-mono font-semibold">{pricingCurrSymbol}{simulatorResult.source.toFixed(2)}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">Sourcing Commission</span><span class="font-mono font-semibold">{pricingCurrSymbol}{simulatorResult.commission.toFixed(2)}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">Inbound Buffer</span><span class="font-mono font-semibold">{pricingCurrSymbol}{simulatorResult.inbound.toFixed(2)}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">Last-Mile Delivery</span><span class="font-mono font-semibold">{pricingCurrSymbol}{simulatorResult.lastMile.toFixed(2)}</span></div>
					<div class="flex justify-between border-t border-slate-100 dark:border-slate-800 pt-2 text-sm font-black text-slate-900 dark:text-white">
						<span>Customer Total</span>
						<span class="font-mono">{pricingCurrSymbol}{simulatorResult.total.toFixed(2)}</span>
					</div>
					<div class="flex justify-between text-emerald-700 dark:text-emerald-400 font-bold pt-1">
						<span>Advance Due ({customerAdvancePct}%)</span>
						<span class="font-mono">{pricingCurrSymbol}{simulatorResult.advanceDue.toFixed(2)}</span>
					</div>
					<div class="flex justify-between text-slate-500">
						<span>Balance on Delivery</span>
						<span class="font-mono">{pricingCurrSymbol}{simulatorResult.balanceDue.toFixed(2)}</span>
					</div>
				</div>
			</section>
		</div>

		<!-- Batch 3: Pricing Brain, Tiered Advance Slots & Delivery Feasibility -->
		<div class="grid grid-cols-1 gap-5 lg:grid-cols-2 mt-5">
			<!-- Pricing Brain (Purchase-History Gap Sharing) -->
			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-2xs">
				<div class="flex items-start justify-between gap-3">
					<div class="space-y-0.5">
						<div class="flex items-center gap-2">
							<Sparkles class="h-4 w-4 text-emerald-600" />
							<h3 class="text-sm font-black text-slate-900 dark:text-white">Pricing Brain (Purchase-History Gap Sharing)</h3>
						</div>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							Share procurement savings with buyers when KAZI sources below historical market price, while protecting minimum margin.
						</p>
					</div>
					<Switch bind:checked={gapSharingEnabled} disabled={!canEdit} />
				</div>

				<div class="space-y-3 {gapSharingEnabled ? '' : 'opacity-60'}">
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Gap Share Mode</span>
						<div class="grid grid-cols-2 gap-2">
							<button
								type="button"
								disabled={!canEdit}
								onclick={() => (gapShareMode = 'percentage')}
								class="rounded-xl border px-3 py-2 text-xs font-bold transition-all cursor-pointer {gapShareMode === 'percentage'
									? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF] dark:bg-indigo-950/60 dark:text-indigo-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								Percentage of Gap
							</button>
							<button
								type="button"
								disabled={!canEdit}
								onclick={() => (gapShareMode = 'fixed')}
								class="rounded-xl border px-3 py-2 text-xs font-bold transition-all cursor-pointer {gapShareMode === 'fixed'
									? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF] dark:bg-indigo-950/60 dark:text-indigo-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								Fixed Discount ({pricingCurrSymbol.trim()})
							</button>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						{#if gapShareMode === 'percentage'}
							<div class="space-y-1">
								<label for="gap-buyer-pct" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
									Buyer Share of Gap (%)
								</label>
								<Input id="gap-buyer-pct" type="number" min="0" max="100" step="1" bind:value={gapBuyerSharePct} disabled={!canEdit} />
							</div>
						{:else}
							<div class="space-y-1">
								<label for="gap-buyer-fixed" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
									Fixed Buyer Discount ({pricingCurrSymbol.trim()})
								</label>
								<Input id="gap-buyer-fixed" type="number" min="0" step="1" bind:value={gapBuyerFixedMajor} disabled={!canEdit} />
							</div>
						{/if}
						<div class="space-y-1">
							<label for="gap-min-margin" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
								Min Margin Floor (%)
							</label>
							<Input id="gap-min-margin" type="number" min="0" max="100" step="0.5" bind:value={gapMinMarginPct} disabled={!canEdit} />
						</div>
					</div>
				</div>
			</section>

			<!-- Delivery Feasibility & Origin Rules -->
			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-2xs">
				<div class="space-y-0.5">
					<div class="flex items-center gap-2">
						<Truck class="h-4 w-4 text-[#5B4DFF]" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Delivery Feasibility &amp; Origin Rules</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Control which supplier origin countries can be fulfilled, default delivery channel, and fallback ETA window.
					</p>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<!-- Deliverable Origin Countries -->
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Deliverable Origin Countries</span>
						<div class="flex gap-1.5">
							<Input
								bind:value={deliverableOriginInput}
								placeholder="e.g. BD, GB, US, AE"
								disabled={!canEdit}
								class="h-8 text-xs uppercase"
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addOriginCountries('deliverable');
									}
								}}
							/>
							<Button type="button" size="sm" variant="outline" disabled={!canEdit} onclick={() => addOriginCountries('deliverable')} class="h-8 shrink-0 text-xs cursor-pointer">
								<Plus class="h-3.5 w-3.5" />
							</Button>
						</div>
						<div class="flex flex-wrap gap-1 min-h-[1.75rem]">
							{#each deliverableOriginCountries as cc (cc)}
								<span class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 dark:border-emerald-800/60 dark:bg-emerald-950/40 px-2 py-0.5 text-[11px] font-bold text-emerald-800 dark:text-emerald-200">
									<span>{cc}</span>
									{#if canEdit}
										<button
											type="button"
											onclick={() => (deliverableOriginCountries = deliverableOriginCountries.filter((c) => c !== cc))}
											aria-label={`Remove ${cc}`}
											class="text-emerald-600 hover:text-rose-600 cursor-pointer"
										>
											<X class="h-3 w-3" />
										</button>
									{/if}
								</span>
							{:else}
								<span class="text-[11px] text-slate-400 italic">Blank = all non-blocked origins allowed</span>
							{/each}
						</div>
					</div>

					<!-- Blocked Origin Countries -->
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Blocked Origin Countries</span>
						<div class="flex gap-1.5">
							<Input
								bind:value={blockedOriginInput}
								placeholder="e.g. CN, RU"
								disabled={!canEdit}
								class="h-8 text-xs uppercase"
								onkeydown={(e) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addOriginCountries('blocked');
									}
								}}
							/>
							<Button type="button" size="sm" variant="outline" disabled={!canEdit} onclick={() => addOriginCountries('blocked')} class="h-8 shrink-0 text-xs cursor-pointer">
								<Plus class="h-3.5 w-3.5" />
							</Button>
						</div>
						<div class="flex flex-wrap gap-1 min-h-[1.75rem]">
							{#each blockedOriginCountries as cc (cc)}
								<span class="inline-flex items-center gap-1 rounded-full border border-rose-200 bg-rose-50 dark:border-rose-800/60 dark:bg-rose-950/40 px-2 py-0.5 text-[11px] font-bold text-rose-800 dark:text-rose-200">
									<span>{cc}</span>
									{#if canEdit}
										<button
											type="button"
											onclick={() => (blockedOriginCountries = blockedOriginCountries.filter((c) => c !== cc))}
											aria-label={`Remove ${cc}`}
											class="text-rose-600 hover:text-rose-800 cursor-pointer"
										>
											<X class="h-3 w-3" />
										</button>
									{/if}
								</span>
							{:else}
								<span class="text-[11px] text-slate-400 italic">No origin countries blocked</span>
							{/each}
						</div>
					</div>
				</div>

				<div class="space-y-1.5 pt-1 border-t border-slate-100 dark:border-slate-800">
					<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Default Delivery Method</span>
					<div class="grid grid-cols-3 gap-2">
						{#each DELIVERY_METHOD_OPTIONS as opt (opt.value)}
							<button
								type="button"
								disabled={!canEdit}
								onclick={() => (defaultDeliveryMethod = opt.value)}
								class="rounded-xl border px-2.5 py-2 text-xs font-bold transition-all cursor-pointer {defaultDeliveryMethod === opt.value
									? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF] dark:bg-indigo-950/60 dark:text-indigo-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								{opt.label}
							</button>
						{/each}
					</div>
				</div>

				<div class="grid grid-cols-2 gap-3">
					<div class="space-y-1">
						<label for="eta-min" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Default ETA Min (Days)</label>
						<Input id="eta-min" type="number" min="0" step="1" bind:value={defaultEtaDaysMin} disabled={!canEdit} />
					</div>
					<div class="space-y-1">
						<label for="eta-max" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Default ETA Max (Days)</label>
						<Input id="eta-max" type="number" min="0" step="1" bind:value={defaultEtaDaysMax} disabled={!canEdit} />
					</div>
				</div>
			</section>
		</div>

		<!-- Tiered Advance Payment Slots -->
		<section class="mt-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-2xs">
			<div class="flex flex-wrap items-start justify-between gap-3">
				<div class="space-y-0.5">
					<div class="flex items-center gap-2">
						<BadgeDollarSign class="h-4 w-4 text-[#5B4DFF]" />
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Tiered Advance Payment Slots</h3>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Define amount brackets ({pricingCurrSymbol.trim()}) that dynamically switch between 100% Full Payment, partial Advance %, or manual Admin Quote.
					</p>
				</div>
				<div class="flex items-center gap-3">
					{#if canEdit}
						<Button type="button" size="sm" variant="outline" onclick={addAdvanceTierRow} class="h-8 rounded-xl text-xs font-bold cursor-pointer">
							<Plus class="h-3.5 w-3.5 mr-1" /> Add Slot
						</Button>
					{/if}
					<Switch bind:checked={advanceTiersEnabled} disabled={!canEdit} />
				</div>
			</div>

			<div class="space-y-2.5 {advanceTiersEnabled ? '' : 'opacity-60'}">
				{#each advanceTiers as slot, idx (idx)}
					<div class="grid grid-cols-1 gap-2.5 lg:grid-cols-12 items-end rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40 p-3">
						<div class="lg:col-span-2">
							<span class="block text-[10px] font-bold text-slate-400 mb-0.5">Min ({pricingCurrSymbol.trim()})</span>
							<Input type="number" min="0" bind:value={slot.minMajor} disabled={!canEdit} class="h-8 text-xs font-mono" />
						</div>
						<div class="lg:col-span-2">
							<span class="block text-[10px] font-bold text-slate-400 mb-0.5">Max (blank = ∞)</span>
							<Input type="text" bind:value={slot.maxMajor} placeholder="∞" disabled={!canEdit} class="h-8 text-xs font-mono" />
						</div>
						<div class="lg:col-span-5">
							<span class="block text-[10px] font-bold text-slate-400 mb-0.5">Payment Mode</span>
							<div class="grid grid-cols-3 gap-1">
								{#each ([
									{ value: 'full_payment', label: 'Full Payment 100%' },
									{ value: 'advance', label: 'Advance %' },
									{ value: 'admin_quote', label: 'Admin Quote' }
								] as const) as modeOpt (modeOpt.value)}
									<button
										type="button"
										disabled={!canEdit}
										onclick={() => {
											slot.mode = modeOpt.value;
											if (modeOpt.value === 'full_payment') slot.advancePct = 100;
											if (modeOpt.value === 'admin_quote') slot.advancePct = 0;
										}}
										class="rounded-lg border px-2 py-1.5 text-[11px] font-bold transition-all cursor-pointer truncate {slot.mode === modeOpt.value
											? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
											: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50'}"
									>
										{modeOpt.label}
									</button>
								{/each}
							</div>
						</div>
						<div class="lg:col-span-2">
							<span class="block text-[10px] font-bold text-slate-400 mb-0.5">Advance %</span>
							<Input
								type="number"
								min="0"
								max="100"
								step="1"
								bind:value={slot.advancePct}
								disabled={!canEdit || slot.mode !== 'advance'}
								class="h-8 text-xs font-mono"
							/>
						</div>
						<div class="lg:col-span-1 flex justify-end">
							{#if canEdit}
								<Button type="button" size="sm" variant="ghost" onclick={() => removeAdvanceTierRow(idx)} class="h-8 text-rose-600 cursor-pointer">
									<Trash2 class="h-3.5 w-3.5" />
								</Button>
							{/if}
						</div>
					</div>
				{:else}
					<p class="text-xs text-slate-400 italic">No advance slots configured yet — click "+ Add Slot" to add amount-based payment rules.</p>
				{/each}
			</div>
		</section>
	{:else if activeTab === 'merchant'}
		<!-- TAB 4: Merchant Import Controls -->
		<div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3 shadow-2xs">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Merchant Max Markup Cap</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Maximum percentage a merchant is allowed to mark up above the external source price when importing a product.
				</p>
				<div class="max-w-xs space-y-1">
					<label for="m-markup" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Max Markup (%)</label>
					<Input
						id="m-markup"
						type="number"
						min="0"
						max="500"
						step="1"
						bind:value={merchantMaxMarkupPct}
						disabled={!canEdit}
						aria-invalid={Boolean(markupError)}
						class={markupError ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}
						oninput={() => {
							const v = Number(merchantMaxMarkupPct);
							markupError = !Number.isFinite(v) || v < 0 || v > 500 ? 'Max markup must be between 0% and 500%.' : '';
						}}
					/>
					{#if markupError}
						<p class="text-xs font-medium text-rose-600 dark:text-rose-400" role="alert">{markupError}</p>
					{/if}
				</div>
			</section>

			<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3 shadow-2xs">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Imported Product Approval Policy</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Decide whether merchant-imported external products go live immediately or require Admin review first.
				</p>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
					<button
						type="button"
						disabled={!canEdit}
						onclick={() => (merchantApprovalMode = 'admin_review')}
						class="rounded-xl border p-3 text-left transition-all cursor-pointer {merchantApprovalMode === 'admin_review'
							? 'border-[#5B4DFF] bg-indigo-50/80 dark:bg-indigo-950/50'
							: 'border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
					>
						<div class="text-xs font-black text-slate-900 dark:text-white">Admin Review Required</div>
						<div class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">Safer default — imported items stay pending until approved.</div>
					</button>
					<button
						type="button"
						disabled={!canEdit}
						onclick={() => (merchantApprovalMode = 'auto_approve')}
						class="rounded-xl border p-3 text-left transition-all cursor-pointer {merchantApprovalMode === 'auto_approve'
							? 'border-[#5B4DFF] bg-indigo-50/80 dark:bg-indigo-950/50'
							: 'border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
					>
						<div class="text-xs font-black text-slate-900 dark:text-white">Auto-Approve</div>
						<div class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">Publish immediately when within markup &amp; domain rules.</div>
					</button>
				</div>
			</section>

			<!-- Auto-Approve Amount Limit (Global default + Merchant override) -->
			<section class="lg:col-span-2 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3 shadow-2xs">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Auto-Approve Amount Limit</h3>
					<Badge variant="outline" class="text-[10px] font-bold">
						Scope: {scopeType === 'global' ? 'Global Default' : `${scopeType.toUpperCase()} Override`} ({activeSettingsCurrency})
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Cap the maximum selling price a merchant can auto-publish without Admin review. Items above this threshold are routed to the Admin Approval &amp; Quotation Queue.
				</p>
				<div class="max-w-sm space-y-1.5">
					<label for="m-auto-limit" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Auto-Approve Threshold ({pricingCurrSymbol.trim()})
					</label>
					<div class="relative">
						<span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-xs font-black text-slate-400">
							{pricingCurrSymbol.trim()}
						</span>
						<Input
							id="m-auto-limit"
							type="number"
							min="0"
							step="1"
							bind:value={autoApproveLimitMajor}
							placeholder="Unlimited"
							disabled={!canEdit}
							class="pl-8 font-mono"
						/>
					</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						Leave blank = Unlimited, 0 = All require Admin review, &gt; 0 = Auto-approve up to this amount
					</p>
				</div>
			</section>
		</div>
	{:else if activeTab === 'tester'}
		<!-- TAB 6: Live Sourcing Tester -->
		<div class="space-y-5">
			<form
				onsubmit={runLiveTestSearch}
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 space-y-3.5 shadow-2xs"
			>
				<div class="flex flex-col gap-2.5 sm:flex-row">
					<div class="relative flex-1 min-w-0">
						{#if analyzingTestPhoto}
							<Loader2 class="h-4 w-4 animate-spin text-[#5B4DFF] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						{:else}
							<Search class="h-4 w-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						{/if}
						<Input
							bind:value={testQuery}
							disabled={analyzingTestPhoto}
							onkeydown={(e: KeyboardEvent) => {
								if (e.key === 'Enter') {
									e.preventDefault();
									void runLiveTestSearch();
								}
							}}
							placeholder={analyzingTestPhoto ? 'Analyzing photo with KAZI AI...' : "Test any product query (e.g. 'আইফোন ১৬ প্রো ২৫৬', 'Sony WH-1000XM5', 'Napa Extra')..."}
							class="pl-9 pr-20 h-10"
						/>
						<div class="absolute right-1.5 top-1/2 -translate-y-1/2 flex items-center gap-1">
							<button
								type="button"
								onclick={() => (testCameraOpen = true)}
								disabled={analyzingTestPhoto || runningTest}
								title="Visual Photo Search"
								aria-label="Test by photo"
								class="h-7 w-7 rounded-lg flex items-center justify-center text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
							>
								<Camera class="h-4 w-4" />
							</button>
							<button
								type="button"
								onclick={toggleTestVoiceSearch}
								disabled={analyzingTestPhoto || runningTest}
								title="Voice Search"
								aria-label="Test by voice"
								class="h-7 w-7 rounded-lg flex items-center justify-center transition-colors cursor-pointer {listeningTestVoice
									? 'bg-rose-500/15 text-rose-600 animate-pulse'
									: 'text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-100 dark:hover:bg-slate-800'}"
							>
								<Mic class="h-4 w-4" />
							</button>
						</div>
					</div>
					<Button
						type="submit"
						disabled={runningTest || analyzingTestPhoto}
						class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 shrink-0 cursor-pointer"
					>
						{#if runningTest}
							<RefreshCw class="h-4 w-4 animate-spin" />
							<span>Running 3-Tier Search...</span>
						{:else}
							<FlaskConical class="h-4 w-4" />
							<span>Run Live Test</span>
						{/if}
					</Button>
				</div>

				<div class="flex flex-wrap items-center gap-4 text-xs">
					<label class="inline-flex items-center gap-2 cursor-pointer text-slate-600 dark:text-slate-300 font-semibold">
						<input type="checkbox" bind:checked={testForceAllTiers} class="rounded border-slate-300 text-[#5B4DFF]" />
						<span>Force All Tiers (test Tier 1 + 2 + 3 even if Tier 1 matches or toggles are off)</span>
					</label>
					<label class="inline-flex items-center gap-2 cursor-pointer text-slate-600 dark:text-slate-300 font-semibold">
						<input type="checkbox" bind:checked={testBypassCache} class="rounded border-slate-300 text-[#5B4DFF]" />
						<span>Bypass 30m Redis Cache</span>
					</label>
				</div>
			</form>

			{#if testResult}
				<!-- Diagnostic Summary Strip -->
				<div class="flex flex-wrap items-center gap-2 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 text-xs">
					<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 font-bold">
						Normalized: {testResult.normalized_query}
					</Badge>
					<Badge variant="outline" class="font-bold">
						Scope: {testResult.resolved_scope?.scope_label || 'Global'}
					</Badge>
					<Badge variant="outline" class="font-bold">
						Market: {testResult.target_country} ({testResult.target_currency})
					</Badge>
					<Badge
						class="font-bold {testResult.cache_hit
							? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
							: 'bg-slate-100 text-slate-700 border border-slate-200 dark:bg-slate-800 dark:text-slate-200'}"
					>
						<Zap class="h-3 w-3 mr-1" />
						{testResult.cache_hit ? 'Redis Cache HIT' : 'Live Run'}
					</Badge>
					<span class="inline-flex items-center gap-1 font-mono text-[11px] text-slate-500 ml-auto">
						<Clock class="h-3.5 w-3.5" />
						Total {testResult.timings.total_ms}ms (Norm {testResult.timings.normalize_ms}ms · T1 {testResult.timings.tier1_ms}ms · T2 {testResult.timings.tier2_ms}ms · T3 {testResult.timings.tier3_ms}ms)
					</span>
				</div>

				{#if testResult.delivery_unavailable}
					<div class="flex items-start gap-3 rounded-2xl border border-amber-300 dark:border-amber-800/70 bg-amber-50 dark:bg-amber-950/30 p-4 text-xs text-amber-900 dark:text-amber-200">
						<AlertTriangle class="h-5 w-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
						<div>
							<p class="font-black">
								Found undeliverable candidates only — customers will see 'We're currently unable to deliver this item to your area'
							</p>
							{#if (testResult.undeliverable_count ?? 0) > 0}
								<p class="mt-0.5 text-[11px] opacity-85">
									{testResult.undeliverable_count} candidate{testResult.undeliverable_count === 1 ? '' : 's'} filtered due to Origin Country / Delivery Feasibility rules.
								</p>
							{/if}
						</div>
					</div>
				{/if}

				<!-- Accepted Candidates -->
				<section class="space-y-3">
					<div class="flex items-center justify-between">
						<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
							<CheckCircle2 class="h-4 w-4 text-emerald-600" />
							<span>Accepted Matches ({(testResult.accepted ?? []).length})</span>
						</h3>
						<div class="flex flex-wrap gap-1.5 text-[11px] font-bold">
							<Badge variant="outline">T1: {(testResult.tier1_results ?? []).length}</Badge>
							<Badge variant="outline">T2: {(testResult.tier2_results ?? []).length}</Badge>
							<Badge variant="outline">T3: {(testResult.tier3_results ?? []).length}</Badge>
						</div>
					</div>

					<div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
						{#each (testResult.accepted ?? []) as item, idx (idx + (item.source_url || item.title))}
							{@const delMinor = item.pricing?.delivery_charge_minor ?? item.delivery_charge_minor}
							{@const itemPriceMinor = item.pricing?.item_price_minor ?? item.item_price_minor}
							{@const advMode = item.pricing?.advance_mode ?? item.advance_mode}
							{@const reqAdminQuote = Boolean(item.pricing?.requires_admin_quote ?? item.requires_admin_quote)}
							{@const gapApplied = Boolean(item.pricing?.gap_sharing_applied ?? item.gap_sharing_applied)}
							{@const gapDiscount = item.pricing?.gap_discount_minor ?? item.gap_discount_minor ?? 0}
							<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3 shadow-2xs">
								<div class="flex gap-3">
									{#if item.image_url}
										<img
											src={item.image_url}
											alt={item.title}
											class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-slate-50"
										/>
									{:else}
										<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
											<Globe2 class="h-6 w-6" />
										</div>
									{/if}
									<div class="min-w-0 flex-1 space-y-1">
										<div class="flex flex-wrap items-center gap-1.5">
											<Badge
												class="text-[10px] font-black {item.tier === 1
													? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
													: item.tier === 2
														? 'bg-sky-50 text-sky-700 border border-sky-200'
														: 'bg-violet-50 text-violet-700 border border-violet-200'}"
											>
												TIER {item.tier}
											</Badge>
											<Badge variant="outline" class="text-[10px] font-mono">{item.source_domain}</Badge>
											<Badge variant="outline" class="text-[10px] font-bold">
												Match {item.confidence_score}%
											</Badge>
											{#if item.origin_country}
												<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
													Origin: {item.origin_country}
												</Badge>
											{/if}
											{#if (item as any).delivery_price_unconfirmed || (item.pricing as any)?.delivery_price_unconfirmed}
												<Badge class="bg-rose-100 text-rose-700 border border-rose-300 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-700 text-[10px] font-black">
													Delivery Price Unconfirmed
												</Badge>
											{/if}
											{#if item.delivery_method}
												<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
													<Truck class="h-2.5 w-2.5" />
													{formatDeliveryMethod(item.delivery_method)}
												</Badge>
											{/if}
											{#if item.eta_label}
												<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
													<Clock class="h-2.5 w-2.5" />
													{item.eta_label}
												</Badge>
											{/if}
											{#if gapApplied}
												<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold gap-0.5">
													<Sparkles class="h-2.5 w-2.5" />
													Gap Shared{gapDiscount > 0 ? ` (-${fmtMinor(gapDiscount, item.pricing?.target_currency || testResult.target_currency)})` : ''}
												</Badge>
											{/if}
										</div>
										<p class="text-xs font-black text-slate-900 dark:text-white line-clamp-2">{item.title}</p>
										{#if item.merchant_name || item.brand}
											<p class="text-[11px] text-slate-500">{item.merchant_name || item.brand}</p>
										{/if}
									</div>
								</div>

								{#if item.pricing}
									<div class="grid grid-cols-2 sm:grid-cols-5 gap-2 rounded-xl bg-slate-50 dark:bg-slate-950/70 border border-slate-100 dark:border-slate-800 p-2.5 text-[11px]">
										<div>
											<div class="text-slate-400">Item Price</div>
											<div class="font-mono font-bold text-slate-800 dark:text-slate-100">
												{fmtMinor(
													itemPriceMinor != null && itemPriceMinor > 0
														? itemPriceMinor
														: item.pricing.source_cost_minor + item.pricing.commission_minor,
													item.pricing.target_currency
												)}
											</div>
										</div>
										<div>
											<div class="text-slate-400">Delivery</div>
											{#if delMinor === 0}
												<span class="inline-flex items-center rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-1.5 py-0.5 text-[10px] font-black text-emerald-700 dark:text-emerald-300 mt-0.5">
													Free Delivery
												</span>
											{:else}
												<div class="font-mono font-bold text-slate-800 dark:text-slate-100">
													{fmtMinor(
														delMinor ?? item.pricing.inbound_shipping_minor + item.pricing.last_mile_fee_minor,
														item.pricing.target_currency
													)}
												</div>
											{/if}
										</div>
										<div>
											<div class="text-slate-400">Commission</div>
											<div class="font-mono font-bold text-slate-800 dark:text-slate-100">
												{fmtMinor(item.pricing.commission_minor, item.pricing.target_currency)}
											</div>
										</div>
										<div>
											<div class="text-slate-400">Total Landed</div>
											<div class="font-mono font-black text-[#5B4DFF]">
												{fmtMinor(item.pricing.total_price_minor, item.pricing.target_currency)}
											</div>
										</div>
										<div>
											<div class="text-slate-400">Advance Mode</div>
											{#if reqAdminQuote || advMode === 'admin_quote'}
												<span class="inline-flex items-center rounded-md bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800 px-1.5 py-0.5 text-[10px] font-bold text-amber-800 dark:text-amber-300 mt-0.5">
													Admin Quote
												</span>
											{:else if advMode === 'full_payment' || item.pricing.advance_pct >= 100}
												<span class="inline-flex items-center rounded-md bg-indigo-50 dark:bg-indigo-950/60 border border-indigo-200 dark:border-indigo-800 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300 mt-0.5">
													100% Full Payment
												</span>
											{:else}
												<div class="font-mono font-bold text-emerald-700 dark:text-emerald-400">
													{item.pricing.advance_pct}% ({fmtMinor(item.pricing.advance_required_minor, item.pricing.target_currency)})
												</div>
											{/if}
										</div>
									</div>
								{/if}

								<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
									<div class="flex flex-wrap items-center gap-2">
										{#if item.source_url}
											<a
												href={item.source_url}
												target="_blank"
												rel="noopener noreferrer"
												class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline"
											>
												<ExternalLink class="h-3 w-3" />
												<span>Open Source URL</span>
											</a>
										{:else}
											<span class="text-[11px] text-slate-400">Internal KAZI Catalog</span>
										{/if}
										<Button
											type="button"
											size="sm"
											variant="outline"
											onclick={() => {
												const xKey = item.candidate_key || `${idx}-${item.source_url || item.title}`;
												expandedTesterXRayKey = expandedTesterXRayKey === xKey ? null : xKey;
											}}
											class="h-7 rounded-lg border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 text-[11px] font-bold gap-1 cursor-pointer"
										>
											<ScanSearch class="h-3 w-3" />
											<span>X-Ray Details</span>
										</Button>
									</div>

									{#if canEdit && item.source_domain && item.source_domain !== 'kazi.internal'}
										<Button
											type="button"
											size="sm"
											variant="outline"
											disabled={blockingDomain === item.source_domain}
											onclick={() => quickBlockDomain(item.source_domain)}
											class="h-7 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold gap-1 cursor-pointer"
										>
											<Ban class="h-3 w-3" />
											<span>Block {item.source_domain}</span>
										</Button>
									{/if}
								</div>

								{#if expandedTesterXRayKey === (item.candidate_key || `${idx}-${item.source_url || item.title}`)}
									<AdminSourcingXRayPanel
										candidateKey={item.candidate_key || ''}
										snapshot={{
											title: item.title,
											brand: item.brand,
											description: item.description,
											image_url: item.image_url,
											image_urls: item.image_urls,
											tier: item.tier,
											source_name: item.source_name,
											source_domain: item.source_domain,
											source_url: item.source_url,
											origin_country: item.origin_country,
											delivery_method: item.delivery_method,
											eta_label: item.eta_label,
											currency: item.pricing?.target_currency || testResult.target_currency,
											source_currency: item.pricing?.source_currency,
											raw_source_price_minor: item.pricing?.raw_source_price_minor,
											fx_rate_applied: item.pricing?.fx_rate_applied,
											source_cost_minor: item.pricing?.source_cost_minor,
											commission_minor: item.pricing?.commission_minor,
											delivery_charge_minor: delMinor,
											total_price_minor: item.pricing?.total_price_minor
										}}
									/>
								{/if}
							</div>
						{:else}
							<div class="lg:col-span-2 rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-400">
								No accepted matches for this query. Check the Filtered / Rejected log below for details.
							</div>
						{/each}
					</div>
				</section>

				<!-- Filtered / Rejected Candidates Log -->
				<section class="space-y-2.5">
					<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<XCircle class="h-4 w-4 text-rose-500" />
						<span>Filtered & Rejected Log ({(testResult.filtered ?? []).length})</span>
					</h3>
					{#if (testResult.filtered ?? []).length > 0}
						<div class="divide-y divide-slate-100 dark:divide-slate-800 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden">
							{#each (testResult.filtered ?? []) as f, idx (idx + (f.source_domain || '') + (f.stage || ''))}
								<div class="flex flex-col gap-2 p-3.5 sm:flex-row sm:items-center sm:justify-between text-xs">
									<div class="space-y-0.5 min-w-0">
										<div class="flex flex-wrap items-center gap-1.5">
											<Badge variant="outline" class="text-[10px] font-bold">TIER {f.tier}</Badge>
											<Badge class="bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 text-[10px] font-bold uppercase">
												{f.stage}
											</Badge>
											<span class="font-mono font-bold text-slate-700 dark:text-slate-200">{f.source_domain}</span>
										</div>
										{#if f.title}
											<p class="font-semibold text-slate-800 dark:text-slate-100 truncate">{f.title}</p>
										{/if}
										<p class="text-[11px] text-rose-600 dark:text-rose-400">{f.reason}</p>
									</div>
									{#if canEdit && f.source_domain && !['searxng', 'partner_apis', 'web_search', 'kazi.internal'].includes(f.source_domain) && f.stage !== 'domain_blacklist'}
										<Button
											type="button"
											size="sm"
											variant="outline"
											disabled={blockingDomain === f.source_domain}
											onclick={() => quickBlockDomain(f.source_domain)}
											class="h-7 shrink-0 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 text-[11px] font-bold gap-1 cursor-pointer"
										>
											<Ban class="h-3 w-3" />
											<span>Block Domain</span>
										</Button>
									{/if}
								</div>
							{/each}
						</div>
					{:else}
						<p class="text-xs text-slate-400">No items were filtered out during this run.</p>
					{/if}
				</section>
			{/if}
		</div>
	{:else if activeTab === 'imports'}
		<!-- TAB 7: Merchant Import Approval Queue -->
		<div class="space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-0.5">
					{#each ([
						{ id: 'pending_review', label: 'Pending Review' },
						{ id: 'approved', label: 'Approved' },
						{ id: 'rejected', label: 'Rejected' },
						{ id: 'all', label: 'All' }
					] as const) as f}
						<button
							type="button"
							onclick={() => {
								importFilter = f.id;
								void loadImports(f.id);
							}}
							class="rounded-lg px-3 py-1.5 text-xs font-bold transition-colors cursor-pointer {importFilter === f.id
								? 'bg-[#5B4DFF] text-white'
								: 'text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white'}"
						>
							{f.label}
						</button>
					{/each}
				</div>
				<Button type="button" size="sm" variant="outline" disabled={loadingImports} onclick={() => loadImports()} class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					<RefreshCw class="h-3.5 w-3.5 {loadingImports ? 'animate-spin' : ''}" />
					<span>Refresh</span>
				</Button>
			</div>

			{#if loadingImports}
				<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center text-xs text-slate-400">
					Loading merchant import queue...
				</div>
			{:else if importItems.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-10 text-center space-y-1.5">
					<CheckCircle2 class="h-8 w-8 text-emerald-400 mx-auto" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">No merchant imports in this view</p>
					<p class="text-xs text-slate-400">External products imported by merchants will appear here for review.</p>
				</div>
			{:else}
				<div class="space-y-3">
					{#each importItems as imp (imp.id)}
						{@const thumbSrc = mediaUrl(imp.image_url || imp.image_urls?.[0] || '')}
						<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3 shadow-2xs">
							<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
								<div class="flex gap-3 min-w-0">
									{#if thumbSrc}
										<img src={thumbSrc} alt={imp.name} class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-white" />
									{:else}
										<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
											<Globe2 class="h-5 w-5" />
										</div>
									{/if}
									<div class="min-w-0 space-y-1">
										<div class="flex flex-wrap items-center gap-1.5">
											<Badge variant="outline" class="text-[10px] font-bold">{imp.merchant_name}</Badge>
											<Badge
												class="text-[10px] font-bold uppercase {imp.approval_status === 'approved'
													? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
													: imp.approval_status === 'rejected'
														? 'bg-rose-50 text-rose-700 border border-rose-200'
														: 'bg-amber-50 text-amber-800 border border-amber-200'}"
											>
												{imp.approval_status.replace('_', ' ')}
											</Badge>
											{#if imp.source_domain}
												<Badge class="bg-slate-100 text-slate-700 border border-slate-200 dark:bg-slate-800 dark:text-slate-200 text-[10px] font-mono font-bold">
													{imp.source_domain}
												</Badge>
											{/if}
											{#if imp.brand}
												<Badge variant="outline" class="text-[10px] font-bold">{imp.brand}</Badge>
											{/if}
											{#if imp.origin_country}
												<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
													Origin: {imp.origin_country}
												</Badge>
											{/if}
											{#if imp.eta_label}
												<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
													<Clock class="h-2.5 w-2.5" />
													{imp.eta_label}
												</Badge>
											{/if}
										</div>
										<p class="text-sm font-black text-slate-900 dark:text-white">{imp.name}</p>
										<div class="flex flex-wrap items-center gap-3 text-xs text-slate-500">
											<span>Source Cost: <strong class="font-mono text-slate-800 dark:text-slate-100">{fmtMinor(imp.source_cost_minor, imp.currency)}</strong></span>
											<span>Merchant Price: <strong class="font-mono text-[#5B4DFF]">{fmtMinor(imp.price_minor, imp.currency)}</strong></span>
											<span>Markup: <strong class="font-mono">{Number(imp.markup_pct || 0).toFixed(1)}%</strong></span>
											{#if imp.delivery_charge_minor === 0}
												<span class="inline-flex items-center rounded-md bg-emerald-100 dark:bg-emerald-950/70 px-1.5 py-0.5 text-[10px] font-black text-emerald-700 dark:text-emerald-300">
													Free Delivery
												</span>
											{:else if (imp.delivery_charge_minor ?? 0) > 0}
												<span>Delivery: <strong class="font-mono text-slate-800 dark:text-slate-100">{fmtMinor(imp.delivery_charge_minor, imp.currency)}</strong></span>
											{/if}
										</div>
										<AdminImportCardSourceBar
											variant="header"
											importId={imp.id}
											title={imp.name}
											merchantId={imp.merchant_id}
											merchantName={imp.merchant_name}
											merchantPhone={(imp as any).merchant_phone || ''}
											sourceDomain={imp.source_domain}
											sourceUrl={imp.source_url}
											deliveryPriceUnconfirmed={Boolean((imp as any).delivery_price_unconfirmed)}
											linkedOrderId={(imp as any).linked_order_id || ''}
										/>
										<div class="flex flex-wrap items-center gap-2 pt-0.5">
											{#if imp.source_url}
												<a href={imp.source_url} target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline">
													<ExternalLink class="h-3 w-3" /> Inspect External Source
												</a>
											{/if}
											<button
												type="button"
												onclick={() => (expandedImportXRayId = expandedImportXRayId === imp.id ? null : imp.id)}
												class="inline-flex items-center gap-1 rounded-lg border border-indigo-200 dark:border-indigo-800 px-2 py-0.5 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40 cursor-pointer"
											>
												<ScanSearch class="h-3 w-3" />
												<span>{expandedImportXRayId === imp.id ? 'Hide X-Ray' : 'X-Ray Details'}</span>
											</button>
										</div>
										{#if imp.rejection_reason}
											<p class="text-[11px] font-semibold text-rose-600">Rejection reason: {imp.rejection_reason}</p>
										{/if}
									</div>
								</div>

								{#if canEdit}
									<div class="flex flex-col gap-2 sm:w-72 shrink-0">
										<div class="flex gap-1.5">
											<Button
												type="button"
												size="sm"
												variant="outline"
												onclick={() => toggleImportQuoteEditor(imp)}
												class="h-8 flex-1 rounded-xl border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 text-xs font-bold gap-1 cursor-pointer"
											>
												<SlidersHorizontal class="h-3.5 w-3.5" />
												<span>Edit Quote</span>
												{#if expandedImportQuoteId === imp.id}
													<ChevronUp class="h-3.5 w-3.5" />
												{:else}
													<ChevronDown class="h-3.5 w-3.5" />
												{/if}
											</Button>
											<Button
												type="button"
												size="sm"
												disabled={actingImportId === imp.id}
												onclick={() => approveImport(imp, false)}
												class="h-8 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shrink-0 cursor-pointer"
											>
												Approve
											</Button>
										</div>
										<div class="flex gap-1.5">
											<Input
												type="text"
												bind:value={importRejectReasons[imp.id]}
												placeholder="Rejection reason (optional)"
												class="h-8 text-xs"
											/>
											<Button
												type="button"
												size="sm"
												variant="outline"
												disabled={actingImportId === imp.id}
												onclick={() => rejectImport(imp)}
												class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold shrink-0 cursor-pointer"
											>
												Reject
											</Button>
										</div>
									</div>
								{/if}
							</div>

							{#if expandedImportXRayId === imp.id}
								<AdminSourcingXRayPanel
									candidateKey={imp.candidate_key || ''}
									snapshot={{
										title: imp.name,
										brand: imp.brand,
										description: imp.description,
										image_url: imp.image_url,
										image_urls: imp.image_urls,
										source_domain: imp.source_domain,
										source_url: imp.source_url,
										origin_country: imp.origin_country,
										delivery_method: imp.delivery_method,
										eta_label: imp.eta_label,
										currency: imp.currency,
										source_cost_minor: imp.source_cost_minor,
										commission_minor: imp.commission_minor,
										delivery_charge_minor: imp.delivery_charge_minor,
										total_price_minor: imp.price_minor
									}}
									onEditQuote={canEdit ? () => toggleImportQuoteEditor(imp) : undefined}
								/>
							{/if}

							{#if canEdit && expandedImportQuoteId === imp.id && importQuoteDrafts[imp.id]}
								{@const draft = importQuoteDrafts[imp.id]}
								<AdminImportCardSourceBar
									variant="quote_xray"
									importId={imp.id}
									title={imp.name}
									imageUrl={thumbSrc}
									currency={imp.currency}
									merchantId={imp.merchant_id}
									merchantName={imp.merchant_name}
									merchantPhone={(imp as any).merchant_phone || ''}
									sourceDomain={imp.source_domain}
									sourceUrl={imp.source_url}
									deliveryPriceUnconfirmed={Boolean((imp as any).delivery_price_unconfirmed)}
									supplierXRay={(imp as any).supplier_xray || null}
									linkedOrderId={(imp as any).linked_order_id || ''}
									onUpdated={() => loadImports()}
								/>
								<div class="rounded-xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/40 dark:bg-indigo-950/20 p-3.5 space-y-3">
									<div class="flex items-center justify-between">
										<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
											<SlidersHorizontal class="h-3.5 w-3.5 text-[#5B4DFF]" />
											Inline Quote &amp; Delivery Override ({imp.currency})
										</span>
										<button
											type="button"
											onclick={() => (expandedImportQuoteId = null)}
											class="text-slate-400 hover:text-slate-700 cursor-pointer"
											aria-label="Close quote editor"
										>
											<X class="h-3.5 w-3.5" />
										</button>
									</div>

									<div class="grid grid-cols-1 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
										<div class="space-y-1">
											<span class="block text-[10px] font-bold uppercase text-slate-500">Final Quoted Price</span>
											<Input type="number" min="0" step="0.01" bind:value={draft.overridePriceMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
										</div>
										<div class="space-y-1">
											<span class="block text-[10px] font-bold uppercase text-slate-500">Commission</span>
											<Input type="number" min="0" step="0.01" bind:value={draft.commissionMajor} placeholder="Auto" class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
										</div>
										<div class="space-y-1">
											<span class="block text-[10px] font-bold uppercase text-slate-500">Delivery Charge (0=Free)</span>
											<Input type="number" min="0" step="0.01" bind:value={draft.deliveryChargeMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
										</div>
										<div class="space-y-1">
											<span class="block text-[10px] font-bold uppercase text-slate-500">Origin Country</span>
											<Input type="text" bind:value={draft.originCountry} placeholder="e.g. GB, BD" class="h-8 text-xs uppercase bg-white dark:bg-slate-900" />
										</div>
										<div class="space-y-1">
											<span class="block text-[10px] font-bold uppercase text-slate-500">ETA Label</span>
											<Input type="text" bind:value={draft.etaLabel} placeholder="e.g. 2–4 days" class="h-8 text-xs bg-white dark:bg-slate-900" />
										</div>
									</div>

									<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
										<div class="flex flex-wrap items-center gap-1.5">
											<span class="text-[10px] font-bold uppercase text-slate-500 mr-1">Delivery Method:</span>
											{#each DELIVERY_METHOD_OPTIONS as opt (opt.value)}
												<button
													type="button"
													onclick={() => (draft.deliveryMethod = opt.value)}
													class="rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer {draft.deliveryMethod === opt.value
														? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
														: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
												>
													{opt.label}
												</button>
											{/each}
										</div>

										<Button
											type="button"
											size="sm"
											disabled={actingImportId === imp.id}
											onclick={() => approveImport(imp, true)}
											class="h-8 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
										>
											<CheckCircle2 class="h-3.5 w-3.5" />
											<span>Save Quote &amp; Approve</span>
										</Button>
									</div>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{:else if activeTab === 'orders'}
		<!-- TAB 8: Admin Concierge & B2B Order Desk -->
		<div class="space-y-4">
			<!-- Order Kind Filter Pills -->
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="inline-flex flex-wrap rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-0.5 gap-0.5">
					{#each ([
						{ id: 'all', label: 'All Orders' },
						{ id: 'customer_concierge', label: 'Customer Concierge' },
						{ id: 'merchant_stock_purchase', label: 'B2B Stock Orders' },
						{ id: 'merchant_bulk_quote', label: 'B2B Bulk Quotes' }
					] as const) as kindOpt}
						<button
							type="button"
							onclick={() => {
								orderKindFilter = kindOpt.id;
								void loadConciergeOrders(conciergeFilter, kindOpt.id);
							}}
							class="rounded-lg px-3 py-1.5 text-xs font-bold transition-colors cursor-pointer {orderKindFilter === kindOpt.id
								? 'bg-[#5B4DFF] text-white'
								: 'text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white'}"
						>
							{kindOpt.label}
						</button>
					{/each}
				</div>
				<Button type="button" size="sm" variant="outline" disabled={loadingConcierge} onclick={() => loadConciergeOrders()} class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					<RefreshCw class="h-3.5 w-3.5 {loadingConcierge ? 'animate-spin' : ''}" />
					<span>Refresh</span>
				</Button>
			</div>

			<div class="flex flex-wrap items-center gap-1.5">
				{#each (['active', 'all', 'quoted', 'advance_paid', 'purchasing', 'inbound_transit', 'arrived_hub', 'out_for_delivery', 'delivered', 'cancelled', 'refunded'] as const) as st}
					<button
						type="button"
						onclick={() => {
							conciergeFilter = st;
							void loadConciergeOrders(st, orderKindFilter);
						}}
						class="rounded-xl border px-2.5 py-1 text-[11px] font-bold capitalize transition-colors cursor-pointer {conciergeFilter === st
							? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
							: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
					>
						{st.replace(/_/g, ' ')}
					</button>
				{/each}
			</div>

			{#if loadingConcierge}
				<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center text-xs text-slate-400">
					Loading Concierge Order Desk...
				</div>
			{:else if conciergeOrders.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-10 text-center space-y-1.5">
					<ShoppingBag class="h-8 w-8 text-slate-300 mx-auto" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">No Concierge Sourcing orders in this view</p>
					<p class="text-xs text-slate-400">Customer Concierge Sourcing requests will appear here for full purchasing & rider fulfillment.</p>
				</div>
			{:else}
				<div class="space-y-3.5">
					{#each conciergeOrders as ord (ord.id)}
						{@const isClosedOrder = ord.status === 'cancelled' || ord.status === 'refunded'}
						<div class="rounded-2xl border p-4 sm:p-5 space-y-4 shadow-2xs {isClosedOrder ? 'border-rose-200/70 dark:border-rose-900/40 bg-slate-50/80 dark:bg-slate-900/60 opacity-85' : 'border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900'}">
							<div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
								<div class="flex gap-3 min-w-0">
									{#if ord.image_url}
										<img src={ord.image_url} alt={ord.title} class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover" />
									{/if}
									<div class="min-w-0 space-y-1">
										<div class="flex flex-wrap items-center gap-1.5">
											<span class="font-mono text-xs font-black text-[#5B4DFF]">{ord.order_code}</span>
											{#if ord.order_kind === 'merchant_bulk_quote'}
												<Badge class="bg-violet-50 text-violet-700 border border-violet-200 dark:bg-violet-950/60 dark:text-violet-300 text-[10px] font-bold">
													B2B Bulk Quote
												</Badge>
											{:else if ord.order_kind === 'merchant_stock_purchase'}
												<Badge class="bg-sky-50 text-sky-700 border border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 text-[10px] font-bold">
													B2B Stock Order
												</Badge>
											{:else}
												<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold">
													Customer Concierge
												</Badge>
											{/if}
											<Badge variant="outline" class="text-[10px] font-bold uppercase">{ord.status.replace(/_/g, ' ')}</Badge>
											<Badge variant="outline" class="text-[10px] font-bold">TIER {ord.source_tier}</Badge>
											{#if ord.source_domain}
												<Badge variant="outline" class="text-[10px] font-mono">{ord.source_domain}</Badge>
											{/if}
											{#if ord.origin_country}
												<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
													Origin: {ord.origin_country}
												</Badge>
											{/if}
											{#if ord.delivery_method}
												<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
													<Truck class="h-2.5 w-2.5" />
													{formatDeliveryMethod(ord.delivery_method)}
												</Badge>
											{/if}
											{#if ord.eta_label}
												<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
													<Clock class="h-2.5 w-2.5" />
													{ord.eta_label}
												</Badge>
											{/if}
											{#if ord.requires_admin_quote || ord.advance_mode === 'admin_quote'}
												<Badge class="bg-amber-50 text-amber-800 border border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 text-[10px] font-bold">
													Admin Quote Pending
												</Badge>
											{/if}
										</div>
										<p class="text-sm font-black text-slate-900 dark:text-white">{ord.title} × {ord.quantity}</p>
										<AdminImportCardSourceBar
											variant="header"
											importId={ord.id}
											orderCode={ord.order_code}
											title={ord.title}
											merchantId={ord.merchant_id || ''}
											merchantName={ord.merchant_name || ''}
											merchantPhone={(ord as any).vendor_phone || ''}
											sourceDomain={ord.source_domain}
											sourceUrl={ord.source_url}
											deliveryPriceUnconfirmed={Boolean((ord as any).delivery_price_unconfirmed)}
											linkedOrderId={ord.id}
										/>
										{#if ord.merchant_name}
											<p class="text-xs text-slate-600 dark:text-slate-300">
												Merchant: <strong class="text-slate-900 dark:text-white">{ord.merchant_name}</strong>
												{#if ord.target_unit_price_minor && ord.target_unit_price_minor > 0}
													· Target Unit Price: <strong class="font-mono text-violet-700 dark:text-violet-300">{fmtMinor(ord.target_unit_price_minor, ord.currency)}</strong>
												{/if}
											</p>
										{/if}
										<p class="text-xs text-slate-500">
											{ord.merchant_name ? 'Contact' : 'Customer'}: <strong class="text-slate-800 dark:text-slate-100">{ord.customer_name}</strong> ({ord.customer_phone || '—'}) · {ord.delivery_address}
										</p>
										{#if ord.notes || ord.delivery_notes}
											<p class="text-[11px] text-amber-800 dark:text-amber-300 bg-amber-50/70 dark:bg-amber-950/30 rounded-lg px-2 py-1">
												<strong>Notes:</strong> {ord.notes || ord.delivery_notes}
											</p>
										{/if}
										<div class="flex flex-wrap items-center gap-2 pt-0.5">
											{#if ord.source_url}
												<a href={ord.source_url} target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline">
													<ExternalLink class="h-3 w-3" /> Open Supplier Purchase URL
												</a>
											{/if}
											<button
												type="button"
												onclick={() => (expandedOrderXRayId = expandedOrderXRayId === ord.id ? null : ord.id)}
												class="inline-flex items-center gap-1 rounded-lg border border-indigo-200 dark:border-indigo-800 px-2 py-0.5 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40 cursor-pointer"
											>
												<ScanSearch class="h-3 w-3" />
												<span>{expandedOrderXRayId === ord.id ? 'Hide X-Ray' : 'X-Ray Details'}</span>
											</button>
										</div>
									</div>
								</div>

								<div class="grid grid-cols-2 sm:grid-cols-4 gap-2 rounded-xl bg-slate-50 dark:bg-slate-950/70 border border-slate-100 dark:border-slate-800 p-2.5 text-[11px] shrink-0">
									<div>
										<div class="text-slate-400">Source Cost</div>
										<div class="font-mono font-bold text-slate-800 dark:text-slate-100">{fmtMinor(ord.source_cost_minor, ord.currency)}</div>
									</div>
									<div>
										<div class="text-slate-400">Quoted Total</div>
										<div class="font-mono font-black text-[#5B4DFF]">{fmtMinor(ord.total_price_minor, ord.currency)}</div>
									</div>
									<div>
										<div class="text-slate-400">Advance Paid</div>
										<div class="font-mono font-bold text-emerald-700 dark:text-emerald-400">{fmtMinor(ord.advance_paid_minor, ord.currency)}</div>
									</div>
									<div>
										<div class="text-slate-400">Balance Due</div>
										<div class="font-mono font-bold text-slate-800 dark:text-slate-100">{fmtMinor(ord.balance_on_delivery_minor, ord.currency)}</div>
									</div>
								</div>
							</div>

							{#if expandedOrderXRayId === ord.id}
								<AdminSourcingXRayPanel
									candidateKey={ord.candidate_key || ''}
									snapshot={{
										title: ord.title,
										brand: ord.brand,
										description: ord.description,
										image_url: ord.image_url,
										image_urls: ord.image_urls,
										tier: ord.source_tier,
										source_domain: ord.source_domain,
										source_url: ord.source_url,
										origin_country: ord.origin_country,
										delivery_method: ord.delivery_method,
										eta_label: ord.eta_label,
										currency: ord.currency,
										source_cost_minor: ord.source_cost_minor,
										commission_minor: ord.commission_minor,
										delivery_charge_minor:
											ord.delivery_charge_minor ??
											(ord.inbound_shipping_minor || 0) + (ord.last_mile_fee_minor || 0),
										total_price_minor: ord.total_price_minor,
										notes: ord.notes || ord.delivery_notes
									}}
									onEditQuote={canEdit && !isClosedOrder ? () => toggleOrderQuoteEditor(ord) : undefined}
								/>
							{/if}

							{#if canEdit}
								<div class="grid grid-cols-1 gap-3 md:grid-cols-3 pt-3 border-t border-slate-100 dark:border-slate-800">
									<!-- Status + Notes -->
									<div class="space-y-1.5">
										<span class="block text-[10px] font-bold uppercase text-slate-400">Status & Notes</span>
										<div class="flex gap-1.5">
											<Select.Root
												type="single"
												value={statusDrafts[ord.id] || ''}
												onValueChange={(v) => (statusDrafts[ord.id] = v)}
											>
												<Select.Trigger class="h-8 flex-1 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-2 text-xs font-semibold text-slate-800 dark:text-slate-100 capitalize">
													{(statusDrafts[ord.id] || 'Select status').replace(/_/g, ' ')}
												</Select.Trigger>
												<Select.Content>
													{#each CONCIERGE_STATUS_OPTIONS as st}
														<Select.Item value={st} label={st.replace(/_/g, ' ')}>{st.replace(/_/g, ' ')}</Select.Item>
													{/each}
												</Select.Content>
											</Select.Root>
											<Button
												type="button"
												size="sm"
												disabled={actingOrderId === ord.id}
												onclick={() => saveConciergeOrderStatus(ord, false)}
												class="h-8 rounded-lg bg-[#5B4DFF] text-white text-xs font-bold shrink-0 cursor-pointer"
											>
												Update
											</Button>
										</div>
										<Input bind:value={noteDrafts[ord.id]} placeholder="Admin notes (e.g. supplier order #)" class="h-8 text-xs" />
									</div>

									<!-- Quote Editor Toggle + Quick Advance Action -->
									<div class="space-y-1.5">
										<span class="block text-[10px] font-bold uppercase text-slate-400">Quotation &amp; Pricing</span>
										{#if isClosedOrder}
											<p class="text-xs font-semibold text-rose-600 dark:text-rose-400 py-1">
												Order is {ord.status.replace(/_/g, ' ')} — quoting &amp; payment actions locked.
											</p>
										{:else}
											<div class="flex flex-wrap gap-1.5">
												<Button
													type="button"
													size="sm"
													variant="outline"
													onclick={() => toggleOrderQuoteEditor(ord)}
													class="h-8 rounded-lg border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 text-xs font-bold gap-1 cursor-pointer"
												>
													<SlidersHorizontal class="h-3.5 w-3.5" />
													<span>Edit Quote</span>
													{#if expandedOrderQuoteId === ord.id}
														<ChevronUp class="h-3.5 w-3.5" />
													{:else}
														<ChevronDown class="h-3.5 w-3.5" />
													{/if}
												</Button>
												{#if ord.status !== 'delivered' && ord.advance_paid_minor < ord.advance_required_minor}
													<Button
														type="button"
														size="sm"
														variant="outline"
														disabled={actingOrderId === ord.id}
														onclick={() => {
															statusDrafts[ord.id] = 'advance_paid';
															void saveConciergeOrderStatus(ord, true);
														}}
														class="h-8 rounded-lg border-emerald-200 text-emerald-700 hover:bg-emerald-50 text-[11px] font-bold cursor-pointer"
													>
														Mark Advance Paid
													</Button>
												{/if}
											</div>
										{/if}
									</div>

									<!-- Assign KAZI Rider -->
									<div class="space-y-1.5">
										<span class="block text-[10px] font-bold uppercase text-slate-400 flex items-center gap-1">
											<Bike class="h-3 w-3" /> Assign KAZI Rider (at Hub)
										</span>
										{#if isClosedOrder || ord.status === 'delivered'}
											<p class="text-xs font-medium text-slate-400 py-1">
												Rider assignment disabled ({ord.status.replace(/_/g, ' ')}).
											</p>
										{:else}
											<div class="flex gap-1.5">
												<Select.Root
													type="single"
													value={riderDrafts[ord.id] || ''}
													onValueChange={(v) => (riderDrafts[ord.id] = v)}
												>
													<Select.Trigger class="h-8 flex-1 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-2 text-xs font-semibold text-slate-800 dark:text-slate-100 truncate">
														{riders.find((r) => r.id === riderDrafts[ord.id])?.full_name || 'Select Rider...'}
													</Select.Trigger>
													<Select.Content>
														<Select.Item value="" label="Select Rider...">Select Rider...</Select.Item>
														{#each riders as r (r.id)}
															<Select.Item value={r.id} label={`${r.full_name}${r.phone ? ` (${r.phone})` : ''}`}>
																{r.full_name} {r.phone ? `(${r.phone})` : ''}
															</Select.Item>
														{/each}
													</Select.Content>
												</Select.Root>
												<Button
													type="button"
													size="sm"
													variant="outline"
													disabled={actingOrderId === ord.id}
													onclick={() => assignConciergeRider(ord)}
													class="h-8 rounded-lg border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 text-xs font-bold shrink-0 cursor-pointer"
												>
													Assign
												</Button>
											</div>
										{/if}
										{#if ord.rider_name}
											<p class="text-[11px] font-semibold text-emerald-700 dark:text-emerald-400">
												Assigned: {ord.rider_name} {ord.rider_phone ? `(${ord.rider_phone})` : ''}
											</p>
										{/if}
									</div>
								</div>

								{#if !isClosedOrder && expandedOrderQuoteId === ord.id && orderQuoteDrafts[ord.id]}
									{@const draft = orderQuoteDrafts[ord.id]}
									<QuotationNegotiationPanel
										role="admin"
										orderId={ord.id}
										onUpdated={() => loadConciergeOrders()}
									/>
									<div class="rounded-xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/40 dark:bg-indigo-950/20 p-3.5 space-y-3">
										<div class="flex items-center justify-between">
											<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
												<SlidersHorizontal class="h-3.5 w-3.5 text-[#5B4DFF]" />
												Inline Quote Editor — {ord.order_code} ({ord.currency})
											</span>
											<button
												type="button"
												onclick={() => (expandedOrderQuoteId = null)}
												class="text-slate-400 hover:text-slate-700 cursor-pointer"
												aria-label="Close quote editor"
											>
												<X class="h-3.5 w-3.5" />
											</button>
										</div>

										<div class="grid grid-cols-1 sm:grid-cols-3 lg:grid-cols-6 gap-2.5">
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">Final Quoted Price</span>
												<Input type="number" min="0" step="0.01" bind:value={draft.quotedTotalMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
											</div>
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">Commission</span>
												<Input type="number" min="0" step="0.01" bind:value={draft.commissionMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
											</div>
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">Delivery Charge</span>
												<Input type="number" min="0" step="0.01" bind:value={draft.deliveryChargeMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
											</div>
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">Advance (%)</span>
												<Input type="number" min="0" max="100" step="1" bind:value={draft.advancePct} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
											</div>
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">Origin Country</span>
												<Input type="text" bind:value={draft.originCountry} placeholder="e.g. GB, BD" class="h-8 text-xs uppercase bg-white dark:bg-slate-900" />
											</div>
											<div class="space-y-1">
												<span class="block text-[10px] font-bold uppercase text-slate-500">ETA Label</span>
												<Input type="text" bind:value={draft.etaLabel} placeholder="e.g. 3–5 days" class="h-8 text-xs bg-white dark:bg-slate-900" />
											</div>
										</div>

										<div class="grid grid-cols-1 lg:grid-cols-12 gap-3 items-center">
											<div class="lg:col-span-5 flex flex-wrap items-center gap-1.5">
												<span class="text-[10px] font-bold uppercase text-slate-500 mr-1">Delivery Method:</span>
												{#each DELIVERY_METHOD_OPTIONS as opt (opt.value)}
													<button
														type="button"
														onclick={() => (draft.deliveryMethod = opt.value)}
														class="rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer {draft.deliveryMethod === opt.value
															? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
															: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
													>
														{opt.label}
													</button>
												{/each}
											</div>
											<div class="lg:col-span-4">
												<Input bind:value={draft.adminNotes} placeholder="Admin quotation notes..." class="h-8 text-xs bg-white dark:bg-slate-900" />
											</div>
											<div class="lg:col-span-3 flex items-center justify-end gap-2.5">
												<label class="inline-flex items-center gap-1.5 text-[11px] font-bold text-slate-600 dark:text-slate-300 cursor-pointer">
													<Switch bind:checked={draft.requiresAdminQuote} />
													<span>Hold Quote</span>
												</label>
												<Button
													type="button"
													size="sm"
													disabled={actingOrderId === ord.id}
													onclick={() => saveOrderQuoteOverride(ord)}
													class="h-8 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1 shrink-0 cursor-pointer"
												>
													<Save class="h-3.5 w-3.5" />
													<span>Save Quote</span>
												</Button>
											</div>
										</div>
									</div>
								{/if}
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{:else}
		<!-- TAB 5: Partner API Sources (Full-Page Inline Editor — Zero Modals) -->
		<div class="space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Tier-2 Partner API Sources</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Credentials are encrypted at rest via AES-256-GCM and never exposed back to the browser.
					</p>
				</div>
				{#if canEdit}
					<Button
						type="button"
						size="sm"
						onclick={openNewPartnerEditor}
						class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer"
					>
						<Plus class="h-3.5 w-3.5" />
						<span>Add Partner Source</span>
					</Button>
				{/if}
			</div>

			{#if showPartnerEditor}
				<form
					onsubmit={savePartnerSource}
					class="rounded-2xl border-2 border-[#5B4DFF]/30 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-sm"
				>
					<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
						<h3 class="text-sm font-black text-slate-900 dark:text-white">
							{editingPartnerId ? 'Edit Partner API Source' : 'New Partner API Source'}
						</h3>
						<button
							type="button"
							onclick={() => (showPartnerEditor = false)}
							class="text-slate-400 hover:text-slate-700 cursor-pointer"
						>
							<X class="h-4 w-4" />
						</button>
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
						<div class="space-y-1">
							<label for="p-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Source Name *</label>
							<Input id="p-name" bind:value={pName} placeholder="e.g. UK Wholesale Shopify Feed" required />
						</div>
						<div class="space-y-1">
							<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Adapter Type *</span>
							<Select.Root
								type="single"
								value={pAdapter}
								onValueChange={(v) => {
									pAdapter = v as AdapterType;
									if ((v === 'serpapi_shopping' || v === 'serpapi_amazon') && !pBaseURL.trim()) {
										pBaseURL = 'https://serpapi.com/search.json';
									}
								}}
							>
								<Select.Trigger class="h-9 w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 text-xs font-semibold text-slate-800 dark:text-slate-100">
									{pAdapter || 'Select Adapter'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="serpapi_shopping" label="SerpApi (Google Shopping — UK/BD/US Retailers)">SerpApi (Google Shopping — UK/BD/US Retailers)</Select.Item>
									<Select.Item value="serpapi_amazon" label="SerpApi (Amazon UK / US / Global)">SerpApi (Amazon UK / US / Global)</Select.Item>
									<Select.Item value="rest_json" label="REST JSON API">REST JSON API</Select.Item>
									<Select.Item value="shopify" label="Shopify Storefront / Admin">Shopify Storefront / Admin</Select.Item>
									<Select.Item value="woocommerce" label="WooCommerce REST">WooCommerce REST</Select.Item>
									<Select.Item value="affiliate_feed" label="Affiliate / Catalog Feed">Affiliate / Catalog Feed</Select.Item>
									<Select.Item value="custom" label="Custom Adapter">Custom Adapter</Select.Item>
								</Select.Content>
							</Select.Root>
							{#if pAdapter === 'serpapi_shopping' || pAdapter === 'serpapi_amazon'}
								<p class="text-[11px] text-indigo-600 dark:text-indigo-400">
									Paste your SerpApi key below to unlock real-time Amazon, Argos, Currys, John Lewis &amp; major retailer prices in 1–2s (encrypted at rest).
								</p>
							{/if}
						</div>
						<div class="space-y-1">
							<label for="p-url" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Base URL *</label>
							<Input id="p-url" type="url" bind:value={pBaseURL} placeholder="https://api.partner.com/v1" required />
						</div>
						<div class="space-y-1 sm:col-span-2">
							<label for="p-creds" class="block text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
								<Lock class="h-3 w-3 text-slate-400" />
								<span>API Key / Credentials (Write-Only, Encrypted)</span>
								{#if pCredentialsHint}
									<Badge variant="outline" class="text-[10px] font-mono">{pCredentialsHint}</Badge>
								{/if}
							</label>
							<Input
								id="p-creds"
								type="password"
								bind:value={pCredentials}
								placeholder={editingPartnerId ? 'Leave blank to keep existing encrypted credentials' : 'Bearer token, API key, or JSON secret'}
							/>
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div class="space-y-1">
								<label for="p-prio" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Priority</label>
								<Input id="p-prio" type="number" min="0" bind:value={pPriority} />
							</div>
							<div class="space-y-1">
								<label for="p-rpm" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Rate (RPM)</label>
								<Input id="p-rpm" type="number" min="1" bind:value={pRateLimitRPM} />
							</div>
						</div>
					</div>

					<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="flex flex-wrap items-center gap-1.5">
							<span class="text-xs font-bold text-slate-500">Countries:</span>
							{#each countries as c (c.id)}
								{@const active = pCountryCodes.includes(c.code.toUpperCase())}
								<button
									type="button"
									onclick={() => togglePartnerCountry(c.code)}
									class="rounded-lg border px-2 py-1 text-[11px] font-bold transition-colors cursor-pointer {active
										? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
										: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
								>
									{c.code}
								</button>
							{/each}
						</div>

						<div class="flex items-center gap-2">
							<Button type="button" variant="outline" size="sm" onclick={() => (showPartnerEditor = false)}>
								Cancel
							</Button>
							<Button type="submit" size="sm" disabled={savingPartner} class="bg-[#5B4DFF] text-white cursor-pointer">
								{savingPartner ? 'Saving...' : editingPartnerId ? 'Update Source' : 'Create Source'}
							</Button>
						</div>
					</div>
				</form>
			{/if}

			<div class="grid grid-cols-1 gap-3">
				{#each partnerSources as src (src.id)}
					<div class="flex flex-col gap-3 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:flex-row sm:items-center sm:justify-between shadow-2xs">
						<div class="space-y-1 min-w-0">
							<div class="flex flex-wrap items-center gap-2">
								<span class="text-sm font-black text-slate-900 dark:text-white">{src.name}</span>
								<Badge variant="outline" class="text-[10px] font-bold uppercase">{src.adapter_type}</Badge>
								<Badge
									class="text-[10px] font-bold uppercase {src.sync_status === 'healthy'
										? 'bg-emerald-50 text-emerald-700 border-emerald-200'
										: src.sync_status === 'error'
											? 'bg-rose-50 text-rose-700 border-rose-200'
											: 'bg-slate-100 text-slate-600 border-slate-200'}"
								>
									{src.sync_status}
								</Badge>
								{#if src.has_credentials}
									<span class="inline-flex items-center gap-1 text-[10px] font-mono text-slate-500">
										<Lock class="h-3 w-3" /> {src.credentials_hint || '••••'}
									</span>
								{/if}
							</div>
							<div class="text-xs font-mono text-slate-500 truncate">{src.base_url}</div>
							<div class="flex flex-wrap items-center gap-2 text-[11px] text-slate-400">
								<span>Priority: {src.priority}</span>
								<span>·</span>
								<span>{src.rate_limit_rpm} req/min</span>
								{#if Array.isArray(src.country_codes) && src.country_codes.length > 0}
									<span>·</span>
									<span>Markets: {src.country_codes.join(', ')}</span>
								{/if}
							</div>
						</div>

						<div class="flex flex-wrap items-center gap-2 shrink-0">
							<Switch
								checked={src.is_enabled}
								disabled={!canEdit || togglingPartnerId === src.id}
								onCheckedChange={() => togglePartnerSource(src)}
							/>
							{#if canEdit}
								<Button type="button" size="sm" variant="outline" onclick={() => openEditPartnerEditor(src)} class="h-8 rounded-xl text-xs cursor-pointer">
									<Pencil class="h-3.5 w-3.5 mr-1" /> Edit
								</Button>
								<Button type="button" size="sm" variant="outline" onclick={() => deletePartnerSource(src)} class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs cursor-pointer">
									<Trash2 class="h-3.5 w-3.5" />
								</Button>
							{/if}
						</div>
					</div>
				{:else}
					<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-10 text-center space-y-2">
						<Layers class="h-8 w-8 text-slate-300 mx-auto" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">No Tier-2 Partner API Sources Yet</p>
						<p class="text-xs text-slate-400">
							Connect Shopify, WooCommerce, or REST wholesale feeds to query before Tier-3 web search.
						</p>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>

<CameraOrFilePicker bind:open={testCameraOpen} onSelectFile={(f) => void handleTestPhotoSelected(f)} />
