<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import ConfirmDialog from '../dispatch/_components/ConfirmDialog.svelte';
	import {
		Save,
		Search,
		RotateCcw,
		Shield,
		X,
		Info,
		Store,
		Phone,
		CheckCircle2,
		XCircle,
		Sliders,
		Sparkles,
		Loader2,
		RefreshCw,
		Table2,
		Copy,
		History,
		AlertTriangle,
		CheckSquare,
		ChevronLeft,
		ChevronRight,
		ChevronDown,
		UtensilsCrossed,
		LayoutGrid,
		Sparkle,
		Megaphone,
		Briefcase
	} from 'lucide-svelte';
	import { getAllBusinessTypes, getBusinessTypeConfig } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import {
		createTypeFlagsLoader,
		mergeTypeFlagRows,
		type TypeFlagsState
	} from '$lib/config/type-feature-flags';
	import { Alert, AlertTitle, AlertDescription } from '$lib/components/ui/alert/index.js';
	import { Skeleton } from '$lib/components/ui/skeleton/index.js';

	let isBn = $derived(i18n.isBangla);

	// ─── Feature metadata ───

	const FEATURE_GROUPS = [
		{
			labelEn: 'Kitchen & Orders',
			labelBn: '',
			keys: ['live_kds', 'kanban_kds', 'orders', 'book_rider', 'menu']
		},
		{
			labelEn: 'Dine-In & Floor',
			labelBn: '',
			keys: ['dine_in', 'floor_live', 'floor_plan']
		},
		{
			labelEn: 'Special',
			labelBn: '',
			keys: ['prescription_vault', 'returns', 'subscriptions']
		},
		{
			labelEn: 'Marketing & Growth',
			labelBn: '',
			keys: ['reels', 'ads', 'pricing_ai', 'copilot', 'promotions', 'analytics', 'tutorials']
		},
		{
			labelEn: 'Finance & Operations',
			labelBn: '',
			keys: ['payouts', 'inventory', 'reviews', 'staff', 'import_export', 'global_shipping', 'settings', 'support', 'onboarding']
		}
	];

	const ALL_FEATURE_KEYS = FEATURE_GROUPS.flatMap((g) => g.keys);

	const FEATURE_LABELS: Record<string, { en: string; bn: string }> = {
		live_kds: { en: 'Live KDS', bn: '' },
		kanban_kds: { en: 'Kanban KDS', bn: '' },
		orders: { en: 'Order History', bn: '' },
		book_rider: { en: 'Book Courier / Delivery', bn: '' },
		menu: { en: 'Menu & Stock', bn: '' },
		dine_in: { en: 'Dine-In & QR', bn: '' },
		floor_live: { en: 'Live Floor', bn: '' },
		floor_plan: { en: 'Floor Plan', bn: '' },
		prescription_vault: { en: 'Prescription Vault', bn: '' },
		returns: { en: 'Returns & Refunds', bn: '' },
		subscriptions: { en: 'Boxes & Allergens', bn: '' },
		reels: { en: 'Reels & Live', bn: '' },
		ads: { en: 'Sponsored Ads', bn: '' },
		pricing_ai: { en: 'AI Pricing', bn: '' },
		copilot: { en: 'AI Copilot', bn: '' },
		promotions: { en: 'Promotions', bn: '' },
		analytics: { en: 'Analytics', bn: '' },
		tutorials: { en: 'Video Academy', bn: '' },
		payouts: { en: 'Payouts', bn: '' },
		inventory: { en: 'Inventory', bn: '' },
		reviews: { en: 'Reviews', bn: '' },
		staff: { en: 'Staff', bn: '' },
		import_export: { en: 'Import/Export', bn: '' },
		global_shipping: { en: 'Global Shipping', bn: '' },
		settings: { en: 'Settings', bn: '' },
		support: { en: 'Support', bn: '' },
		onboarding: { en: 'Onboarding', bn: '' }
	};

	const FEATURE_DESCRIPTIONS: Record<string, { en: string; bn: string }> = {
		live_kds: { en: 'Real-time kitchen display for incoming orders', bn: '' },
		kanban_kds: { en: 'Drag-and-drop kanban board for order prep', bn: '' },
		orders: { en: 'Order history, receipts & status tracking', bn: '' },
		book_rider: { en: 'Direct courier / rider dispatch booking', bn: '' },
		menu: { en: 'Products, variants, add-ons & stock control', bn: '' },
		dine_in: { en: 'Table reservations & QR table ordering', bn: '' },
		floor_live: { en: 'Live table occupancy & waiter monitoring', bn: '' },
		floor_plan: { en: 'Visual floor map & table layout editor', bn: '' },
		prescription_vault: { en: 'Rx uploads & pharmacist verification vault', bn: '' },
		returns: { en: 'Return requests, claims & refund handling', bn: '' },
		subscriptions: { en: 'Recurring meal boxes & allergen labels', bn: '' },
		reels: { en: 'Short video reels & live shopping', bn: '' },
		ads: { en: 'Sponsored listings & banner ad campaigns', bn: '' },
		pricing_ai: { en: 'AI dynamic pricing & surge recommendations', bn: '' },
		copilot: { en: 'AI assistant for store growth & operations', bn: '' },
		promotions: { en: 'Store coupons, combos & flash deals', bn: '' },
		analytics: { en: 'Sales reports, top items & peak hours', bn: '' },
		tutorials: { en: 'Training videos & partner guides', bn: '' },
		payouts: { en: 'Earnings, settlements & withdrawal requests', bn: '' },
		inventory: { en: 'Low-stock alerts & batch inventory control', bn: '' },
		reviews: { en: 'Customer ratings & merchant replies', bn: '' },
		staff: { en: 'Team members & role-based portal access', bn: '' },
		import_export: { en: 'Bulk CSV/Excel catalog import & export', bn: '' },
		global_shipping: { en: 'Cross-border shipping zones & customs', bn: '' },
		settings: { en: 'Store profile, hours & print settings', bn: '' },
		support: { en: 'Partner helpdesk tickets & helpline', bn: '' },
		onboarding: { en: 'KYC documents & verification checklist', bn: '' }
	};

	function featureLabel(key: string): string {
		const lbl = FEATURE_LABELS[key];
		return lbl ? (isBn && lbl.bn ? lbl.bn : lbl.en) : key;
	}

	function featureDescription(key: string): string {
		const desc = FEATURE_DESCRIPTIONS[key];
		return desc ? (isBn && desc.bn ? desc.bn : desc.en) : '';
	}

	function formatBusinessTypeSlug(raw?: string): string {
		const s = (raw || '').trim();
		if (!s) return 'Store';
		const found = businessTypes.find((b) => b.id.toLowerCase() === s.toLowerCase());
		if (found) return isBn && found.labelBn ? found.labelBn : found.labelEn;
		return s
			.replace(/[_-]+/g, ' ')
			.replace(/\b\w/g, (c) => c.toUpperCase());
	}

	const GROUP_ICONS: Record<string, typeof UtensilsCrossed> = {
		'Kitchen & Orders': UtensilsCrossed,
		'Dine-In & Floor': LayoutGrid,
		Special: Sparkle,
		'Marketing & Growth': Megaphone,
		'Finance & Operations': Briefcase
	};

	interface MerchantItem {
		id: string;
		business_name: string;
		business_type: string;
		phone?: string;
		logo_url?: string;
		status?: string;
		override_count: number;
	}

	interface AuditItem {
		id: string;
		user_name: string;
		action: string;
		details: string;
		created_at: string;
	}

	// ─── State ───

	type Tab = 'type_defaults' | 'merchant_override' | 'matrix';
	const TAB_TO_PARAM: Record<Tab, string> = {
		type_defaults: 'defaults',
		merchant_override: 'overrides',
		matrix: 'matrix'
	};
	function paramToTab(raw: string | null): Tab {
		if (raw === 'overrides' || raw === 'merchant_override') return 'merchant_override';
		if (raw === 'matrix') return 'matrix';
		return 'type_defaults';
	}
	let activeTab = $state<Tab>('type_defaults');

	// Vertical filters for Tab 1 (Type Defaults) & Tab 3 (Compare Matrix)
	let defaultsVerticalFilter = $state<string>('all');
	let matrixVerticalFilter = $state<string>('all');
	let mobilePickerOpen = $state<boolean>(true);

	// Services pulled from the live `services` JOIN `verticals` tree
	// (/admin/feature-flags/services) so a service created in
	// /admin/verticals-tree shows up here without a frontend redeploy.
	// Falls back to the static business-types registry alone when the
	// request fails (offline / older backend).
	interface FeatureMgmtService {
		slug: string;
		name: string;
		vertical_slug: string;
		vertical_name: string;
		icon: string;
		merchant_count: number;
	}
	let apiServices = $state<FeatureMgmtService[]>([]);
	const verticalNameBySlug = $derived.by(() => {
		const m: Record<string, string> = {};
		for (const s of apiServices) m[s.slug] = s.vertical_name;
		return m;
	});

	async function loadServicesList() {
		try {
			const res = await api.get<FeatureMgmtService[]>('/admin/feature-flags/services');
			if (res.success && Array.isArray(res.data)) {
				apiServices = res.data;
			}
		} catch {
			// fall back silently to the static registry below
		}
	}

	const businessTypes = $derived.by(() => {
		const base = getAllBusinessTypes();
		const existingIds = new Set(base.map((b) => b.id));
		const extra = apiServices
			.filter((s) => !existingIds.has(s.slug))
			.map((s) => ({
				id: s.slug,
				labelEn: s.name,
				labelBn: '',
				icon: Store,
				descEn: '',
				descBn: '',
				registrationFields: [],
				hiddenMenuPaths: [],
				extraMenuItems: [],
				menuOverrides: {}
			}));
		return [...base, ...extra];
	});

	function inferVerticalBucket(slug: string): { key: string; label: string } {
		const apiMatch = apiServices.find((s) => s.slug === slug);
		if (apiMatch?.vertical_slug) {
			return {
				key: apiMatch.vertical_slug,
				label: apiMatch.vertical_name || formatBusinessTypeSlug(apiMatch.vertical_slug)
			};
		}
		const s = slug.toLowerCase();
		if (/(restaurant|cloud_kitchen|bakery|cafe|coffee|fast_food|sweet|food|catering|home_kitchen|butcher|fish|meat)/.test(s)) {
			return { key: 'food_delivery', label: 'Food & Dining' };
		}
		if (/(pharmacy|pharma|health|clinic|optical|medical)/.test(s)) {
			return { key: 'pharmacy_health', label: 'Pharmacy & Health' };
		}
		if (/(ride|taxi|cab|shuttle|mobility|car_rental)/.test(s)) {
			return { key: 'rides_mobility', label: 'Rides & Mobility' };
		}
		if (/(parcel|courier|logistics|moving)/.test(s)) {
			return { key: 'parcel_courier', label: 'Parcel & Courier' };
		}
		if (/(fashion|cloth|electronic|hardware|book|pet|flower|retail|beauty|cosmetic)/.test(s)) {
			return { key: 'retail', label: 'Retail & Shopping' };
		}
		if (/(grocery|super|mart|shop|store|pound|corner|convenience)/.test(s)) {
			return { key: 'grocery', label: 'Grocery & Convenience' };
		}
		return { key: 'services', label: 'Services & Other' };
	}

	const verticalFilterOptions = $derived.by(() => {
		const map = new Map<string, { key: string; label: string; count: number }>();
		for (const bt of businessTypes) {
			const v = inferVerticalBucket(bt.id);
			const prev = map.get(v.key);
			if (prev) prev.count += 1;
			else map.set(v.key, { key: v.key, label: v.label, count: 1 });
		}
		return [
			{ key: 'all', label: 'All Verticals', count: businessTypes.length },
			...Array.from(map.values())
		];
	});

	const filteredDefaultsBusinessTypes = $derived.by(() => {
		if (defaultsVerticalFilter === 'all') return businessTypes;
		return businessTypes.filter((bt) => inferVerticalBucket(bt.id).key === defaultsVerticalFilter);
	});

	const filteredMatrixBusinessTypes = $derived.by(() => {
		if (matrixVerticalFilter === 'all') return businessTypes;
		return businessTypes.filter((bt) => inferVerticalBucket(bt.id).key === matrixVerticalFilter);
	});

	const selectedTypeObj = $derived(
		businessTypes.find((b) => b.id === selectedTypeId) ?? businessTypes[0]
	);
	let selectedTypeId = $state(businessTypes[0]?.id ?? 'restaurant');
	let featureSearch = $state('');

	let typeFlags = $state<Record<string, boolean>>({});
	let initialTypeFlags = $state<Record<string, boolean>>({});
	let typeFlagsSaving = $state(false);
	// Raw so each load is a distinct object: "did the selection change meanwhile?" is an identity check.
	let typeState = $state.raw<TypeFlagsState>({ status: 'loading', typeId: '' });
	let copyingInto = $state.raw<TypeFlagsState | null>(null);
	const typeReady = $derived(typeState.status === 'ready' && typeState.typeId === selectedTypeId);
	const canEditType = $derived(typeReady && !typeFlagsSaving && copyingInto !== typeState);
	let typeFlagsDirty = $state(false);

	// Summary: per-type merchant counts + audit trail
	let merchantCountsByType = $state<Record<string, number>>({});
	let recentChanges = $state<AuditItem[]>([]);
	let showImpactConfirm = $state(false);
	let disabledDiffKeys = $state<string[]>([]);

	// Matrix state (all business types x all features)
	let matrixMap = $state<Record<string, Record<string, boolean>>>({});
	let matrixLoading = $state(false);
	// Unknown is not "everything ON": a failed load shows an error, never the built-in defaults as saved values.
	let matrixFailed = $state(false);
	let matrixLoadSeq = 0;
	let matrixBusyCell = $state<string | null>(null);
	let matrixScrollEl = $state<HTMLDivElement | null>(null);
	let matrixScrollAtStart = $state(true);
	let matrixScrollAtEnd = $state(false);

	function updateMatrixScrollState() {
		const el = matrixScrollEl;
		if (!el) return;
		matrixScrollAtStart = el.scrollLeft <= 0;
		matrixScrollAtEnd = el.scrollLeft + el.clientWidth >= el.scrollWidth - 1;
	}

	function scrollMatrix(delta: number) {
		matrixScrollEl?.scrollBy({ left: delta, behavior: 'smooth' });
		setTimeout(updateMatrixScrollState, 350);
	}

	// Copy from type
	let copyFromTypeId = $state('');

	// Merchant override state
	let merchantSearch = $state('');
	let onlyOverridden = $state(false);
	let merchantResults = $state<MerchantItem[]>([]);
	let merchantSearching = $state(false);
	let selectedMerchant = $state<MerchantItem | null>(null);
	let merchantTypeDefaults = $state<Record<string, boolean>>({});
	let merchantOverrides = $state<Record<string, boolean>>({});
	let merchantOverridesLoading = $state(false);
	let busyOverrideKey = $state<string | null>(null);
	let resettingAll = $state(false);

	// Bulk merchant override selection
	let checkedMerchantIds = $state<string[]>([]);
	let bulkFeatureKey = $state('reels');
	let bulkApplying = $state(false);

	const filteredGroups = $derived.by(() => {
		const q = featureSearch.trim().toLowerCase();
		if (!q) return FEATURE_GROUPS;
		return FEATURE_GROUPS.map((g) => ({
			...g,
			keys: g.keys.filter((k) => {
				const l = FEATURE_LABELS[k];
				const d = FEATURE_DESCRIPTIONS[k];
				return (
					k.includes(q) ||
					(l?.en || '').toLowerCase().includes(q) ||
					(l?.bn || '').toLowerCase().includes(q) ||
					(d?.en || '').toLowerCase().includes(q) ||
					(d?.bn || '').toLowerCase().includes(q)
				);
			})
		})).filter((g) => g.keys.length > 0);
	});

	const enabledTypeCount = $derived(ALL_FEATURE_KEYS.filter((k) => typeFlags[k] !== false).length);
	const disabledTypeCount = $derived(ALL_FEATURE_KEYS.length - enabledTypeCount);
	const activeOverrideCount = $derived(Object.keys(merchantOverrides).length);

	// ─── Tab 1: Business Type Defaults ───

	const PHARMACY_SERVICE_SLUGS = new Set(['pharmacy']);
	const NON_FOOD_SERVICE_SLUGS = new Set([
		'grocery',
		'grocery_mart',
		'supermarket',
		'retail',
		'super_store',
		'corner_shop',
		'convenience_store',
		'pound_store',
		'pharmacy',
		'fashion',
		'electronics'
	]);

	function computeDefaultFlags(typeId: string): Record<string, boolean> {
		const config = getBusinessTypeConfig(typeId);
		const hiddenSet = new Set(
			config.hiddenMenuPaths
				.map((p) => {
					const map: Record<string, string> = {
						'/merchant/reservations': 'dine_in',
						'/merchant/floor-live': 'floor_live',
						'/merchant/floor-plan': 'floor_plan',
						'/merchant/subscriptions': 'subscriptions'
					};
					return map[p] ?? '';
				})
				.filter(Boolean)
		);
		const map: Record<string, boolean> = {};
		for (const key of ALL_FEATURE_KEYS) {
			map[key] = !hiddenSet.has(key);
		}
		// prescription_vault defaults ON only for pharmacy-related types.
		map.prescription_vault = PHARMACY_SERVICE_SLUGS.has(typeId);
		// Dine-in & KDS features never make sense for non-food verticals.
		if (NON_FOOD_SERVICE_SLUGS.has(typeId)) {
			map.dine_in = false;
			map.floor_live = false;
			map.floor_plan = false;
			map.live_kds = false;
			map.kanban_kds = false;
		}
		return map;
	}

	/** Saved flags for a type over the built-in defaults. Throws when the server cannot be read. */
	async function fetchSavedFlagsForType(typeId: string): Promise<Record<string, boolean>> {
		const res = await api.get<unknown>(`/admin/feature-flags?business_type=${encodeURIComponent(typeId)}`);
		return mergeTypeFlagRows(computeDefaultFlags(typeId), res);
	}

	// Merchant Override tab: keeps showing built-in defaults when the request fails.
	async function fetchFlagsMapForType(typeId: string): Promise<Record<string, boolean>> {
		try {
			return await fetchSavedFlagsForType(typeId);
		} catch {
			return computeDefaultFlags(typeId);
		}
	}

	const runTypeFlagsLoad = createTypeFlagsLoader(fetchSavedFlagsForType, (next) => {
		typeState = next;
		const flags = next.status === 'ready' ? next.flags : {};
		typeFlags = flags;
		initialTypeFlags = { ...flags };
	});

	function loadTypeFlags(typeId: string) {
		typeFlagsDirty = false;
		showImpactConfirm = false;
		copyFromTypeId = '';
		return runTypeFlagsLoad(typeId);
	}

	function toggleTypeFlag(key: string) {
		typeFlags = { ...typeFlags, [key]: !typeFlags[key] };
		typeFlagsDirty = true;
	}

	function setGroupFlags(keys: string[], value: boolean) {
		const next = { ...typeFlags };
		for (const k of keys) next[k] = value;
		typeFlags = next;
		typeFlagsDirty = true;
	}

	function discardTypeChanges() {
		typeFlags = { ...initialTypeFlags };
		typeFlagsDirty = false;
	}

	async function loadSummary() {
		try {
			const res = await api.get<{
				merchant_counts: Record<string, number>;
				recent_changes: AuditItem[];
			}>('/admin/feature-flags/summary');
			if (res.success && res.data) {
				merchantCountsByType = res.data.merchant_counts || {};
				recentChanges = res.data.recent_changes || [];
			}
		} catch {
			// non-blocking
		}
	}

	async function loadMatrix() {
		const mine = ++matrixLoadSeq;
		matrixLoading = true;
		matrixFailed = false;
		try {
			const base: Record<string, Record<string, boolean>> = {};
			for (const bt of businessTypes) {
				base[bt.id] = computeDefaultFlags(bt.id);
			}
			const res = await api.get<Array<{ business_type: string; feature_key: string; enabled: boolean }>>(
				'/admin/feature-flags/types'
			);
			if (!res.success || !Array.isArray(res.data)) throw new Error('Feature matrix response was not usable');
			for (const f of res.data) {
				if (!base[f.business_type]) base[f.business_type] = computeDefaultFlags(f.business_type);
				base[f.business_type][f.feature_key] = Boolean(f.enabled);
			}
			// A newer load (the admin left and came back to the tab) owns the table now.
			if (mine === matrixLoadSeq) matrixMap = base;
		} catch {
			if (mine === matrixLoadSeq) {
				matrixFailed = true;
				toast.error(t('ui_failed_to_load_matrix'));
			}
		} finally {
			if (mine === matrixLoadSeq) {
				matrixLoading = false;
				setTimeout(updateMatrixScrollState, 50);
			}
		}
	}

	async function toggleMatrixCell(btId: string, key: string) {
		const cellId = `${btId}:${key}`;
		if (matrixBusyCell || matrixLoading || matrixFailed) return;
		matrixBusyCell = cellId;
		const next = !(matrixMap[btId]?.[key] !== false);
		try {
			const res = await api.put('/admin/feature-flags', {
				business_type: btId,
				feature_key: key,
				enabled: next
			});
			if (res.success) {
				matrixMap = {
					...matrixMap,
					[btId]: { ...(matrixMap[btId] || {}), [key]: next }
				};
				if (btId === selectedTypeId) {
					if (typeReady) {
						typeFlags = { ...typeFlags, [key]: next };
						initialTypeFlags = { ...initialTypeFlags, [key]: next };
					} else {
						// A load for this type began before the write and may bring back the old value.
						void loadTypeFlags(btId);
					}
				}
				void loadSummary();
			} else {
				toast.error(res.error || res.message || t('ui_failed_to_update_flag'));
			}
		} catch {
			toast.error(t('ui_failed_to_update_flag'));
		} finally {
			matrixBusyCell = null;
		}
	}

	async function copyFlagsFromType() {
		if (!canEditType || !copyFromTypeId || copyFromTypeId === selectedTypeId) return;
		const sourceId = copyFromTypeId;
		const target = typeState;
		copyingInto = target;
		try {
			const src = await fetchSavedFlagsForType(sourceId);
			// The admin picked another type while this was in flight: leave that one alone.
			if (typeState !== target) return;
			typeFlags = src;
			typeFlagsDirty = true;
			toast.info(t('ui_copied_defaults_from_click_save_to_apply', { p0: sourceId }));
		} catch {
			if (typeState === target) toast.error(t('ui_could_not_load_feature_flags'));
		} finally {
			if (copyingInto === target) copyingInto = null;
			if (typeState === target) copyFromTypeId = '';
		}
	}

	function applyPreset(preset: 'minimal' | 'standard' | 'pro') {
		const minimalKeys = new Set(['orders', 'menu', 'payouts', 'settings', 'support', 'onboarding']);
		const proOnlyKeys = new Set(['reels', 'ads', 'pricing_ai', 'copilot', 'global_shipping', 'subscriptions']);
		const next: Record<string, boolean> = {};
		for (const k of ALL_FEATURE_KEYS) {
			if (preset === 'minimal') next[k] = minimalKeys.has(k);
			else if (preset === 'pro') next[k] = true;
			else next[k] = !proOnlyKeys.has(k);
		}
		typeFlags = next;
		typeFlagsDirty = true;
	}

	function requestSaveTypeFlags() {
		if (!canEditType) return;
		const newlyDisabled = ALL_FEATURE_KEYS.filter(
			(k) => initialTypeFlags[k] !== false && typeFlags[k] === false
		);
		const affected = merchantCountsByType[selectedTypeId] || 0;
		if (newlyDisabled.length > 0 && affected > 0) {
			disabledDiffKeys = newlyDisabled;
			showImpactConfirm = true;
			return;
		}
		void saveTypeFlags();
	}

	async function saveTypeFlags() {
		showImpactConfirm = false;
		if (!canEditType) return;
		const target = typeState;
		const flags = { ...typeFlags };
		typeFlagsSaving = true;
		try {
			const res = await api.put('/admin/feature-flags/bulk', {
				business_type: target.typeId,
				flags
			});
			if (res.success) {
				if (typeState === target) {
					initialTypeFlags = flags;
					typeFlagsDirty = false;
				}
				toast.success(t('ui_all_feature_flags_saved'));
				void loadSummary();
			} else {
				toast.error(res.error || (t('p4_failed_to_save')));
			}
		} catch {
			toast.error(t('p4_failed_to_save'));
		} finally {
			typeFlagsSaving = false;
		}
	}

	function toggleCheckMerchant(id: string) {
		checkedMerchantIds = checkedMerchantIds.includes(id)
			? checkedMerchantIds.filter((x) => x !== id)
			: [...checkedMerchantIds, id];
	}

	async function applyBulkMerchantOverride(mode: 'on' | 'off' | 'default') {
		if (checkedMerchantIds.length === 0 || !bulkFeatureKey || bulkApplying) return;
		bulkApplying = true;
		try {
			const res = await api.post('/admin/feature-flags/merchants/bulk', {
				merchant_ids: checkedMerchantIds,
				feature_key: bulkFeatureKey,
				mode
			});
			if (res.success) {
				toast.success(
					t('ui_updated_for_merchant_s', { p0: checkedMerchantIds.length, p1: featureLabel(bulkFeatureKey) })
				);
				checkedMerchantIds = [];
				await loadMerchants();
				if (selectedMerchant) await selectMerchant(selectedMerchant);
				void loadSummary();
			} else {
				toast.error(res.error || 'Bulk update failed');
			}
		} catch {
			toast.error(t('ui_bulk_update_failed'));
		} finally {
			bulkApplying = false;
		}
	}

	// ─── Tab 2: Per-Merchant Override ───

	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function onSearchInput() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadMerchants(), 300);
	}

	async function loadMerchants() {
		merchantSearching = true;
		try {
			const params = new URLSearchParams({ limit: '30' });
			if (merchantSearch.trim()) params.set('search', merchantSearch.trim());
			if (onlyOverridden) params.set('overridden', '1');
			const res = await api.get<MerchantItem[]>(`/admin/feature-flags/merchants?${params.toString()}`);
			if (res.success && Array.isArray(res.data)) {
				merchantResults = res.data;
				return;
			}
			merchantResults = [];
		} catch {
			// Graceful fallback to /admin/merchants so list works even if local backend hasn't restarted yet
			try {
				const fbParams = new URLSearchParams({ limit: '30' });
				if (merchantSearch.trim()) fbParams.set('search', merchantSearch.trim());
				const fb = await api.get<any>(`/admin/merchants?${fbParams.toString()}`);
				const rawList: any[] = Array.isArray(fb.data)
					? fb.data
					: Array.isArray(fb.data?.merchants)
						? fb.data.merchants
						: Array.isArray(fb.data?.items)
							? fb.data.items
							: [];
				if (fb.success && rawList.length > 0) {
					merchantResults = rawList.map((m: any) => ({
						id: m.id,
						business_name: m.business_name || 'Unnamed Store',
						business_type: m.business_type || 'restaurant',
						phone: m.phone || m.user?.phone || '',
						logo_url: m.logo_url || '',
						status: m.status || 'active',
						override_count: Number(m.override_count || 0)
					}));
					return;
				}
			} catch {
				// fall through to toast
			}
			toast.error(t('ui_failed_to_load_merchants'));
		} finally {
			merchantSearching = false;
		}
	}

	async function selectMerchant(m: MerchantItem) {
		selectedMerchant = m;
		merchantOverridesLoading = true;
		try {
			const [defaults, ovRes] = await Promise.all([
				fetchFlagsMapForType(m.business_type || 'restaurant'),
				api.get<Array<{ feature_key: string; enabled: boolean }>>(`/admin/merchants/${m.id}/features`)
			]);
			merchantTypeDefaults = defaults;
			const map: Record<string, boolean> = {};
			if (ovRes.success && Array.isArray(ovRes.data)) {
				for (const f of ovRes.data) {
					map[f.feature_key] = Boolean(f.enabled);
				}
			}
			merchantOverrides = map;
		} catch {
			merchantOverrides = {};
			toast.error(t('ui_could_not_load_merchant_overrides'));
		} finally {
			merchantOverridesLoading = false;
		}
	}

	function syncMerchantOverrideCount(merchantId: string, count: number) {
		merchantResults = merchantResults.map((m) =>
			m.id === merchantId ? { ...m, override_count: count } : m
		);
		if (selectedMerchant?.id === merchantId) {
			selectedMerchant = { ...selectedMerchant, override_count: count };
		}
	}

	/** 3-state control: 'default' removes override; 'on' forces true; 'off' forces false. */
	async function setOverrideState(key: string, mode: 'default' | 'on' | 'off') {
		if (!selectedMerchant || busyOverrideKey) return;
		const mId = selectedMerchant.id;
		busyOverrideKey = key;
		try {
			if (mode === 'default') {
				if (!(key in merchantOverrides)) return;
				await api.delete(`/admin/merchants/${mId}/features/${encodeURIComponent(key)}`);
				const { [key]: _, ...rest } = merchantOverrides;
				merchantOverrides = rest;
				syncMerchantOverrideCount(mId, Object.keys(rest).length);
				toast.success(t('ui_restored_to_default', { p0: featureLabel(key) }));
			} else {
				const enabled = mode === 'on';
				await api.put(`/admin/merchants/${mId}/features`, { feature_key: key, enabled });
				const next = { ...merchantOverrides, [key]: enabled };
				merchantOverrides = next;
				syncMerchantOverrideCount(mId, Object.keys(next).length);
				toast.success(
					`${featureLabel(key)} forced ${enabled ? 'ON' : 'OFF'}`
				);
			}
		} catch {
			toast.error(t('ui_failed_to_update_override'));
		} finally {
			busyOverrideKey = null;
		}
	}

	async function resetAllOverrides() {
		if (!selectedMerchant || resettingAll) return;
		const mId = selectedMerchant.id;
		resettingAll = true;
		try {
			await api.delete(`/admin/merchants/${mId}/features`);
			merchantOverrides = {};
			syncMerchantOverrideCount(mId, 0);
			toast.success(t('ui_all_overrides_reset_to_business_type_defau'));
		} catch {
			toast.error(t('ui_failed_to_reset_overrides'));
		} finally {
			resettingAll = false;
		}
	}

	function switchTab(tab: Tab, syncUrl = true) {
		activeTab = tab;
		if (tab === 'merchant_override' && merchantResults.length === 0) {
			void loadMerchants();
		} else if (tab === 'matrix') {
			void loadMatrix();
		}
		if (syncUrl) {
			const nextParam = TAB_TO_PARAM[tab];
			const curParam = page.url.searchParams.get('tab');
			if (curParam !== nextParam) {
				const url = new URL(page.url.href);
				url.searchParams.set('tab', nextParam);
				void goto(`${url.pathname}${url.search}`, { replaceState: true });
			}
		}
	}

	$effect(() => {
		const tabFromUrl = paramToTab(page.url.searchParams.get('tab'));
		if (tabFromUrl !== activeTab) {
			switchTab(tabFromUrl, false);
		}
	});

	onMount(async () => {
		const initialTab = paramToTab(page.url.searchParams.get('tab'));
		activeTab = initialTab;
		await businessTypeRegistry.load?.();
		const tasks: Promise<unknown>[] = [loadTypeFlags(selectedTypeId), loadSummary(), loadServicesList()];
		if (initialTab === 'merchant_override') tasks.push(loadMerchants());
		if (initialTab === 'matrix') tasks.push(loadMatrix());
		await Promise.all(tasks);
	});
</script>

<svelte:head>
	<title>{t('ui_feature_management_kazi_admin')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-20">
	<!-- Executive Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-start gap-3">
			<div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white flex items-center justify-center shadow-md shadow-emerald-500/20 shrink-0">
				<Shield class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{t('ui_feature_management_2')}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('ui_control_merchant_portal_features_by_busine')}
				</p>
			</div>
		</div>

		<!-- Segmented Tab Switcher -->
		<div class="inline-flex p-1 rounded-xl bg-slate-100 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700 self-start sm:self-auto">
			<button
				type="button"
				onclick={() => switchTab('type_defaults')}
				class="px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'type_defaults'
					? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 dark:text-slate-300 hover:text-slate-900'}"
			>
				<Sliders class="w-3.5 h-3.5" />
				<span>{t('ui_type_defaults')}</span>
			</button>
			<button
				type="button"
				onclick={() => switchTab('merchant_override')}
				class="px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'merchant_override'
					? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 dark:text-slate-300 hover:text-slate-900'}"
			>
				<Store class="w-3.5 h-3.5" />
				<span>{t('ui_merchant_override')}</span>
			</button>
			<button
				type="button"
				onclick={() => switchTab('matrix')}
				class="px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'matrix'
					? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 dark:text-slate-300 hover:text-slate-900'}"
			>
				<Table2 class="w-3.5 h-3.5" />
				<span>{t('ui_compare_matrix')}</span>
			</button>
		</div>
	</div>

	{#if activeTab === 'type_defaults'}
		<!-- Vertical Filter + Business Type Selector Card -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 sm:p-5 space-y-4">
				<!-- Row 1: Vertical Filter Pill Strip -->
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
					<div class="flex items-center gap-1.5 overflow-x-auto pb-1 sm:pb-0 no-scrollbar">
						{#each verticalFilterOptions as vf (vf.key)}
							{@const isVActive = defaultsVerticalFilter === vf.key}
							<button
								type="button"
								disabled={typeFlagsSaving}
								onclick={() => {
									defaultsVerticalFilter = vf.key;
									const nextList = vf.key === 'all' ? businessTypes : businessTypes.filter((b) => inferVerticalBucket(b.id).key === vf.key);
									if (nextList.length > 0 && !nextList.some((b) => b.id === selectedTypeId)) {
										selectedTypeId = nextList[0].id;
										void loadTypeFlags(nextList[0].id);
									}
								}}
								class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-[11px] font-bold whitespace-nowrap transition-all cursor-pointer border {isVActive
									? 'bg-slate-900 dark:bg-white text-white dark:text-slate-900 border-slate-900 dark:border-white shadow-2xs'
									: 'bg-slate-50 dark:bg-slate-800/80 text-slate-600 dark:text-slate-300 border-slate-200/80 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800'}"
							>
								<span>{vf.label}</span>
								<span class="px-1.5 py-0.2 rounded-full text-[10px] font-mono {isVActive ? 'bg-white/20 text-white dark:bg-slate-900/15 dark:text-slate-900' : 'bg-slate-200/80 dark:bg-slate-700 text-slate-500 dark:text-slate-300'}">
									{vf.count}
								</span>
							</button>
						{/each}
					</div>

					{#if selectedTypeObj}
						<div class="inline-flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-200 shrink-0 bg-[#5B4DFF]/8 border border-[#5B4DFF]/20 px-3 py-1.5 rounded-xl">
							<Store class="w-3.5 h-3.5 text-[#5B4DFF]" />
							<span>{isBn && selectedTypeObj.labelBn ? selectedTypeObj.labelBn : selectedTypeObj.labelEn}</span>
							{#if merchantCountsByType[selectedTypeObj.id]}
								<span class="text-[10px] font-mono text-[#5B4DFF]">
									({merchantCountsByType[selectedTypeObj.id]} stores)
								</span>
							{/if}
						</div>
					{/if}
				</div>

				<!-- Row 2: Mobile Dropdown (< md) / Compact Horizontal Scroll Selector (md+) -->
				<div class="md:hidden">
					<label for="mobile-bt-select" class="text-[11px] font-bold uppercase tracking-wider text-slate-400 block mb-1.5">
						Business Type
					</label>
					<select
						id="mobile-bt-select"
						value={selectedTypeId}
						disabled={typeFlagsSaving}
						onchange={(e) => {
							const nextId = (e.currentTarget as HTMLSelectElement).value;
							selectedTypeId = nextId;
							void loadTypeFlags(nextId);
						}}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-bold text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
					>
						{#each filteredDefaultsBusinessTypes as bt (bt.id)}
							<option value={bt.id}>
								{isBn && bt.labelBn ? bt.labelBn : bt.labelEn}{merchantCountsByType[bt.id] ? ` (${merchantCountsByType[bt.id]} stores)` : ''}
							</option>
						{/each}
					</select>
				</div>

				<div class="hidden md:flex items-center gap-1.5 flex-wrap pt-1 border-t border-slate-100 dark:border-slate-800/80">
					{#each filteredDefaultsBusinessTypes as bt (bt.id)}
						{@const active = selectedTypeId === bt.id}
						<button
							type="button"
							disabled={typeFlagsSaving}
							aria-pressed={active}
							onclick={() => {
								selectedTypeId = bt.id;
								void loadTypeFlags(bt.id);
							}}
							class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1.5 {active
								? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
								: 'bg-slate-100/90 dark:bg-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
						>
							<span>{isBn && bt.labelBn ? bt.labelBn : bt.labelEn}</span>
							{#if merchantCountsByType[bt.id]}
								<span class="px-1.5 py-0.2 rounded-md text-[10px] font-mono {active ? 'bg-white/20 text-white' : 'bg-white dark:bg-slate-900 text-slate-500'}">
									{merchantCountsByType[bt.id]}
								</span>
							{/if}
						</button>
					{/each}
				</div>
			</CardContent>
		</Card>

		<!-- Balanced Action Toolbar right above Feature Groups -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 py-3 shadow-2xs flex flex-col xl:flex-row xl:items-center justify-between gap-3">
			<div class="flex items-center gap-2 flex-wrap text-xs font-bold">
				{#if typeReady}
					<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300">
						<CheckCircle2 class="w-3.5 h-3.5" />
						{enabledTypeCount} {t('on')}
					</span>
					<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500">
						<XCircle class="w-3.5 h-3.5" />
						{disabledTypeCount} {t('ui_off')}
					</span>
				{:else if typeState.status === 'error'}
					<span class="px-2.5 py-1 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500">
						— {t('on')} · — {t('ui_off')}
					</span>
				{:else}
					<Skeleton class="h-6 w-16 rounded-full" />
					<Skeleton class="h-6 w-16 rounded-full" />
				{/if}
				{#if merchantCountsByType[selectedTypeId]}
					<span class="text-[11px] font-semibold text-slate-400">
						· {merchantCountsByType[selectedTypeId]} {t('ui_stores_affected')}
					</span>
				{/if}
			</div>

			<div class="flex flex-col sm:flex-row sm:items-center gap-2.5">
				<!-- Quick Presets -->
				<div class="inline-flex items-center gap-1 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl self-start sm:self-auto">
					<button type="button" disabled={!canEditType} onclick={() => applyPreset('minimal')} class="disabled:opacity-50 disabled:cursor-not-allowed px-2.5 py-1 rounded-lg text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-900 cursor-pointer transition-colors">
						{t('ui_basic')}
					</button>
					<button type="button" disabled={!canEditType} onclick={() => applyPreset('standard')} class="disabled:opacity-50 disabled:cursor-not-allowed px-2.5 py-1 rounded-lg text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-900 cursor-pointer transition-colors">
						{t('ui_standard')}
					</button>
					<button type="button" disabled={!canEditType} onclick={() => applyPreset('pro')} class="disabled:opacity-50 disabled:cursor-not-allowed px-2.5 py-1 rounded-lg text-[11px] font-bold text-[#5B4DFF] hover:bg-white dark:hover:bg-slate-900 cursor-pointer transition-colors">
						{t('ui_full_pro')}
					</button>
				</div>

				<!-- Copy From Another Type -->
				<select
					bind:value={copyFromTypeId}
					onchange={copyFlagsFromType}
					disabled={!canEditType}
					aria-label="Copy defaults from another type"
					class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-200 outline-none focus:border-[#5B4DFF] cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
				>
					<option value="">{t('ui_copy_from_type')}</option>
					{#each businessTypes.filter((b) => b.id !== selectedTypeId) as b (b.id)}
						<option value={b.id}>{isBn && b.labelBn ? b.labelBn : b.labelEn}</option>
					{/each}
				</select>

				<!-- Filter Features -->
				<div class="relative w-full sm:w-56">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<input
						bind:value={featureSearch}
						placeholder={t('ui_filter_features_e_g_kds_reels')}
						class="w-full h-9 pl-8 pr-7 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
					/>
					{#if featureSearch}
						<button
							type="button"
							onclick={() => (featureSearch = '')}
							class="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
						>
							<X class="w-3.5 h-3.5" />
						</button>
					{/if}
				</div>
			</div>
		</div>

		{#if typeState.status === 'error'}
			<Alert variant="destructive" class="rounded-2xl p-4">
				<AlertTriangle />
				<AlertTitle>{t('ui_could_not_load_feature_flags')}</AlertTitle>
				<AlertDescription>
					<p>{t('ui_feature_flags_not_loaded_hint')}</p>
					<Button
						type="button"
						variant="outline"
						size="sm"
						class="mt-2 w-fit cursor-pointer"
						onclick={() => loadTypeFlags(selectedTypeId)}
					>
						<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
						{t('ui_retry')}
					</Button>
				</AlertDescription>
			</Alert>
		{:else if !typeReady}
			<div role="status" aria-busy="true" class="space-y-3">
				<div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
					<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					<span>{t('ui_loading_feature_flags')}</span>
				</div>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					{#each { length: 6 } as _, i (i)}
						<Skeleton class="h-[76px] rounded-xl" />
					{/each}
				</div>
			</div>
		{:else}
			<div class="space-y-4">
				{#each filteredGroups as group (group.labelEn)}
					{@const groupEnabled = group.keys.filter((k) => typeFlags[k] !== false).length}
					{@const GroupIcon = GROUP_ICONS[group.labelEn] ?? Shield}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
						<div class="px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 flex items-center justify-between gap-2">
							<div class="flex items-center gap-2.5">
								<div class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
									<GroupIcon class="w-3.5 h-3.5" />
								</div>
								<h2 class="text-sm font-black text-slate-900 dark:text-white">
									{isBn && group.labelBn ? group.labelBn : group.labelEn}
								</h2>
								<span class="px-2 py-0.5 rounded-full bg-slate-200/70 dark:bg-slate-700 text-[10px] font-mono font-bold text-slate-600 dark:text-slate-300">
									{groupEnabled}/{group.keys.length}
								</span>
							</div>
							<div class="flex items-center gap-1.5">
								<button
									type="button"
									disabled={!canEditType}
									onclick={() => setGroupFlags(group.keys, true)}
									class="px-2.5 py-1 rounded-lg text-[11px] font-bold bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-500/20 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
								>
									{t('ui_all_on')}
								</button>
								<button
									type="button"
									disabled={!canEditType}
									onclick={() => setGroupFlags(group.keys, false)}
									class="px-2.5 py-1 rounded-lg text-[11px] font-bold bg-slate-200/70 dark:bg-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-300/70 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
								>
									{t('ui_all_off')}
								</button>
							</div>
						</div>

						<div class="p-4 grid grid-cols-1 md:grid-cols-2 gap-3">
							{#each group.keys as key (key)}
								{@const isOn = typeFlags[key] !== false}
								<div class="p-3.5 rounded-xl border transition-all flex items-start justify-between gap-3 {isOn
									? 'border-emerald-200/70 dark:border-emerald-900/50 bg-emerald-50/20 dark:bg-emerald-950/10 hover:border-emerald-300'
									: 'border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-700'}">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5 flex-wrap">
											<p class="text-xs font-bold text-slate-900 dark:text-white">{featureLabel(key)}</p>
											<span class="text-[10px] font-mono text-slate-400">({key})</span>
										</div>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-relaxed">
											{featureDescription(key)}
										</p>
									</div>
									<Switch
										checked={isOn}
										disabled={!canEditType}
										aria-label={featureLabel(key)}
										onCheckedChange={() => toggleTypeFlag(key)}
									/>
								</div>
							{/each}
						</div>
					</Card>
				{/each}
			</div>
		{/if}

		<!-- Sticky Unsaved Changes Bar -->
		{#if typeFlagsDirty && typeReady}
			<div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-40 w-[92%] max-w-xl rounded-2xl bg-slate-900 dark:bg-slate-800 text-white px-5 py-3.5 shadow-2xl border border-slate-700 flex items-center justify-between gap-3">
				<div class="flex items-center gap-2 text-xs font-bold">
					<span class="w-2 h-2 rounded-full bg-amber-400 animate-pulse"></span>
					<span>{t('ui_you_have_unsaved_feature_changes')}</span>
				</div>
				<div class="flex items-center gap-2">
					<Button
						type="button"
						variant="ghost"
						size="sm"
						onclick={discardTypeChanges}
						class="text-slate-300 hover:text-white hover:bg-white/10 text-xs font-bold rounded-xl cursor-pointer"
					>
						<RotateCcw class="w-3.5 h-3.5 mr-1" />
						{t('ui_discard')}
					</Button>
					<Button
						type="button"
						size="sm"
						disabled={!canEditType}
						onclick={requestSaveTypeFlags}
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold rounded-xl cursor-pointer"
					>
						{#if typeFlagsSaving}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<Save class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{t('ui_save_changes_2')}
					</Button>
				</div>
			</div>
		{/if}
	{:else if activeTab === 'merchant_override'}
		<!-- Tab 2: Merchant Override -->
		{#if checkedMerchantIds.length > 0}
			<div class="p-3.5 rounded-2xl border border-[#5B4DFF]/30 bg-[#5B4DFF]/10 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div class="flex items-center gap-2 text-xs font-bold text-[#312E81] dark:text-indigo-200">
					<CheckSquare class="w-4 h-4 text-[#5B4DFF]" />
					<span>
						{t('ui_merchant_s_selected_bulk_override', { p0: checkedMerchantIds.length })}
					</span>
				</div>
				<div class="flex items-center gap-2 flex-wrap">
					<select
						bind:value={bulkFeatureKey}
						class="h-8 px-2.5 rounded-lg border border-indigo-200 bg-white dark:bg-slate-900 text-xs font-bold text-slate-800 dark:text-slate-200"
					>
						{#each ALL_FEATURE_KEYS as k (k)}
							<option value={k}>{featureLabel(k)}</option>
						{/each}
					</select>
					<Button type="button" size="sm" disabled={bulkApplying} onclick={() => applyBulkMerchantOverride('on')} class="h-8 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer">
						Force ON
					</Button>
					<Button type="button" size="sm" disabled={bulkApplying} onclick={() => applyBulkMerchantOverride('off')} class="h-8 rounded-lg bg-rose-600 hover:bg-rose-700 text-white text-[11px] font-bold cursor-pointer">
						Force OFF
					</Button>
					<Button type="button" variant="outline" size="sm" disabled={bulkApplying} onclick={() => applyBulkMerchantOverride('default')} class="h-8 rounded-lg text-[11px] font-bold cursor-pointer">
						{t('default')}
					</Button>
					<button type="button" onclick={() => (checkedMerchantIds = [])} class="p-1 text-slate-500 hover:text-slate-800 cursor-pointer">
						<X class="w-4 h-4" />
					</button>
				</div>
			</div>
		{/if}
		<div class="p-3.5 rounded-2xl border border-sky-200/80 dark:border-sky-900/50 bg-sky-50/70 dark:bg-sky-950/20 flex items-start gap-3 text-xs text-sky-900 dark:text-sky-200">
			<Info class="w-4 h-4 text-sky-600 shrink-0 mt-0.5" />
			<p class="leading-relaxed">
				{t('ui_per_merchant_overrides_take_priority_over_')}
			</p>
		</div>

		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
			<!-- Left Column: Live Merchant Picker (collapsible on < lg) -->
			<Card class="lg:col-span-4 rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
				<div class="p-4 border-b border-slate-100 dark:border-slate-800 space-y-3">
					<div class="flex items-center justify-between gap-2">
						<button
							type="button"
							onclick={() => (mobilePickerOpen = !mobilePickerOpen)}
							class="flex items-center gap-2 text-xs font-black uppercase tracking-wider text-slate-600 dark:text-slate-300 lg:pointer-events-none cursor-pointer"
						>
							<span>{t('comm_field_merchant')} ({merchantResults.length})</span>
							<ChevronDown class="w-4 h-4 lg:hidden transition-transform {mobilePickerOpen ? 'rotate-180' : ''}" />
						</button>
						<button
							type="button"
							onclick={loadMerchants}
							disabled={merchantSearching}
							class="text-slate-400 hover:text-[#5B4DFF] cursor-pointer"
							title="Refresh"
						>
							<RefreshCw class="w-3.5 h-3.5 {merchantSearching ? 'animate-spin' : ''}" />
						</button>
					</div>

					<div class="{mobilePickerOpen ? 'block' : 'hidden lg:block'} space-y-3">

					<div class="relative">
						<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
						<input
							bind:value={merchantSearch}
							oninput={onSearchInput}
							placeholder={t('ui_search_by_name_phone_or_type')}
							class="w-full h-10 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
						{#if merchantSearch}
							<button
								type="button"
								onclick={() => {
									merchantSearch = '';
									void loadMerchants();
								}}
								class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
							>
								<X class="w-3.5 h-3.5" />
							</button>
						{/if}
					</div>

					<div class="flex items-center gap-1.5">
						<button
							type="button"
							onclick={() => {
								onlyOverridden = false;
								void loadMerchants();
							}}
							class="flex-1 py-1.5 rounded-lg text-[11px] font-bold transition-colors cursor-pointer {!onlyOverridden
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF]'
								: 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
						>
							{t('ui_all_stores')}
						</button>
						<button
							type="button"
							onclick={() => {
								onlyOverridden = true;
								void loadMerchants();
							}}
							class="flex-1 py-1.5 rounded-lg text-[11px] font-bold transition-colors cursor-pointer {onlyOverridden
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF]'
								: 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
						>
							{t('ui_with_overrides')}
						</button>
					</div>
					</div>
				</div>

				<div class="{mobilePickerOpen ? 'block' : 'hidden lg:block'} max-h-[380px] lg:max-h-[540px] overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
					{#if merchantSearching && merchantResults.length === 0}
						<div class="p-8 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
							<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
							<span>{t('ui_loading_merchants')}</span>
						</div>
					{:else if merchantResults.length === 0}
						<div class="p-8 text-center text-xs text-slate-400">
							{t('ui_no_merchants_found')}
						</div>
					{:else}
						{#each merchantResults as m (m.id)}
							{@const isPicked = selectedMerchant?.id === m.id}
							{@const isChecked = checkedMerchantIds.includes(m.id)}
							<div
								class="flex items-center gap-2 pr-3 transition-colors {isPicked
									? 'bg-[#5B4DFF]/10 border-l-4 border-[#5B4DFF]'
									: 'hover:bg-slate-50 dark:hover:bg-slate-800/40'}"
							>
								<label class="pl-3 py-3.5 cursor-pointer flex items-center">
									<input
										type="checkbox"
										checked={isChecked}
										onchange={() => toggleCheckMerchant(m.id)}
										class="w-3.5 h-3.5 accent-[#5B4DFF] rounded cursor-pointer"
									/>
								</label>
								<button
									type="button"
									onclick={() => {
										selectMerchant(m);
										mobilePickerOpen = false;
									}}
									class="flex-1 text-left py-3.5 flex items-center justify-between gap-2.5 min-w-0 cursor-pointer"
								>
									<div class="min-w-0">
										<div class="font-bold text-xs text-slate-900 dark:text-white truncate">
											{m.business_name}
										</div>
										<div class="flex items-center gap-1.5 mt-1 flex-wrap">
											<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px] font-semibold text-slate-600 dark:text-slate-300">
												{formatBusinessTypeSlug(m.business_type)}
											</span>
											{#if m.phone}
												<span class="text-[10px] font-mono text-slate-400 inline-flex items-center gap-0.5">
													<Phone class="w-2.5 h-2.5" />
													{m.phone}
												</span>
											{/if}
										</div>
									</div>
									{#if m.override_count > 0}
										<span class="px-2 py-0.5 rounded-full bg-[#5B4DFF] text-white text-[10px] font-bold shrink-0">
											{m.override_count}
										</span>
									{/if}
								</button>
							</div>
						{/each}
					{/if}
				</div>
			</Card>

			<!-- Right Column: Selected Merchant 3-State Feature Matrix -->
			<div class="lg:col-span-8 space-y-4">
				{#if !selectedMerchant}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-12 text-center space-y-2 shadow-2xs">
						<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
							<Store class="w-6 h-6" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							{t('ui_select_a_merchant_from_the_list')}
						</p>
						<p class="text-xs text-slate-400 max-w-sm mx-auto">
							{t('ui_once_selected_you_can_toggle_any_feature_b')}
						</p>
					</Card>
				{:else}
					<!-- Selected Merchant Header -->
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-2xs">
						<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
							<div class="min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<h2 class="text-base font-black text-slate-900 dark:text-white truncate">
										{selectedMerchant.business_name}
									</h2>
									<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 text-[10px] font-bold">
										{formatBusinessTypeSlug(selectedMerchant.business_type)}
									</Badge>
									{#if activeOverrideCount > 0}
										<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 text-[10px] font-bold">
											<Sparkles class="w-3 h-3 mr-1" />
											{activeOverrideCount} {t('ui_custom_overrides')}
										</Badge>
									{/if}
								</div>
								{#if selectedMerchant.phone}
									<p class="text-xs font-mono text-slate-500 mt-0.5">{selectedMerchant.phone}</p>
								{/if}
							</div>

							<div class="flex items-center gap-2 shrink-0">
								<div class="relative w-44">
									<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2" />
									<input
										bind:value={featureSearch}
										placeholder={t('ui_filter_features')}
										class="w-full h-9 pl-8 pr-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs outline-none focus:border-[#5B4DFF]"
									/>
								</div>
								{#if activeOverrideCount > 0}
									<Button
										type="button"
										variant="outline"
										size="sm"
										disabled={resettingAll}
										onclick={resetAllOverrides}
										class="h-9 rounded-xl text-xs font-bold text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer"
									>
										<RotateCcw class="w-3.5 h-3.5 mr-1" />
										{t('ui_reset_all')}
									</Button>
								{/if}
							</div>
						</div>
					</Card>

					{#if merchantOverridesLoading}
						<div class="py-16 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
							<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
							<span>{t('ui_loading_overrides')}</span>
						</div>
					{:else}
						<div class="space-y-4">
							{#each filteredGroups as group (group.labelEn)}
								<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
									<div class="px-4 py-3 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40">
										<h3 class="text-xs font-black uppercase tracking-wider text-slate-600 dark:text-slate-300">
											{isBn && group.labelBn ? group.labelBn : group.labelEn}
										</h3>
									</div>
									<div class="divide-y divide-slate-100 dark:divide-slate-800">
										{#each group.keys as key (key)}
											{@const hasOv = key in merchantOverrides}
											{@const ovVal = merchantOverrides[key]}
											{@const defVal = merchantTypeDefaults[key] !== false}
											{@const currentMode = !hasOv ? 'default' : ovVal ? 'on' : 'off'}
											{@const isBusy = busyOverrideKey === key}
											<div class="p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 {hasOv ? 'bg-[#5B4DFF]/[0.03]' : ''}">
												<div class="min-w-0">
													<div class="flex items-center gap-2">
														<span class="text-xs font-bold text-slate-900 dark:text-white">{featureLabel(key)}</span>
														{#if hasOv}
															<span class="px-1.5 py-0.5 rounded text-[9px] font-bold {ovVal ? 'bg-emerald-500/15 text-emerald-700' : 'bg-rose-500/15 text-rose-700'}">
																{ovVal ? 'Forced ON' : 'Forced OFF'}
															</span>
														{/if}
													</div>
													<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
														{featureDescription(key)}
													</p>
												</div>

												<!-- 3-State Segmented Control -->
												<div class="inline-flex items-center p-0.5 rounded-xl bg-slate-100 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700 shrink-0 self-start sm:self-center">
													<button
														type="button"
														disabled={isBusy}
														onclick={() => setOverrideState(key, 'default')}
														class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold transition-all cursor-pointer disabled:opacity-50 {currentMode === 'default'
															? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
															: 'text-slate-500 hover:text-slate-800'}"
													>
														{t('default')} ({defVal ? 'ON' : 'OFF'})
													</button>
													<button
														type="button"
														disabled={isBusy}
														onclick={() => setOverrideState(key, 'on')}
														class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold transition-all cursor-pointer disabled:opacity-50 {currentMode === 'on'
															? 'bg-emerald-600 text-white shadow-xs'
															: 'text-slate-500 hover:text-emerald-600'}"
													>
														ON
													</button>
													<button
														type="button"
														disabled={isBusy}
														onclick={() => setOverrideState(key, 'off')}
														class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold transition-all cursor-pointer disabled:opacity-50 {currentMode === 'off'
															? 'bg-rose-600 text-white shadow-xs'
															: 'text-slate-500 hover:text-rose-600'}"
													>
														OFF
													</button>
												</div>
											</div>
										{/each}
									</div>
								</Card>
							{/each}
						</div>
					{/if}
				{/if}
			</div>
		</div>
	{:else}
		<!-- Tab 3: Cross-Type Comparison Matrix -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
			<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 space-y-3">
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div>
						<h2 class="text-sm font-black text-slate-900 dark:text-white">
							{t('ui_cross_type_feature_matrix')}
						</h2>
						<p class="text-[11px] text-slate-500">
							{t('ui_click_any_cell_to_toggle_a_feature_immedia')}
						</p>
					</div>
					<div class="flex items-center gap-2">
						<div class="relative w-full sm:w-64">
							<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								bind:value={featureSearch}
								placeholder={t('ui_filter_features_2')}
								class="w-full h-9 pl-8 pr-7 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs outline-none focus:border-[#5B4DFF]"
							/>
						</div>
						<div class="flex items-center gap-1 shrink-0">
							<button
								type="button"
								aria-label="Scroll matrix left"
								disabled={matrixScrollAtStart}
								onclick={() => scrollMatrix(-320)}
								class="h-9 w-9 flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 disabled:opacity-30 disabled:cursor-not-allowed hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer"
							>
								<ChevronLeft class="w-4 h-4" />
							</button>
							<button
								type="button"
								aria-label="Scroll matrix right"
								disabled={matrixScrollAtEnd}
								onclick={() => scrollMatrix(320)}
								class="h-9 w-9 flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 disabled:opacity-30 disabled:cursor-not-allowed hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer"
							>
								<ChevronRight class="w-4 h-4" />
							</button>
						</div>
					</div>
				</div>

				<!-- Vertical Filter Strip for Matrix Columns -->
				<div class="flex items-center gap-1.5 overflow-x-auto pb-0.5 no-scrollbar">
					{#each verticalFilterOptions as vf (vf.key)}
						{@const active = matrixVerticalFilter === vf.key}
						<button
							type="button"
							onclick={() => {
								matrixVerticalFilter = vf.key;
								setTimeout(updateMatrixScrollState, 50);
							}}
							class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold whitespace-nowrap transition-all cursor-pointer border {active
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-2xs'
								: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100'}"
						>
							<span>{vf.label}</span>
							<span class="px-1.5 py-0.2 rounded-full text-[10px] font-mono {active ? 'bg-white/20 text-white' : 'bg-slate-200/80 dark:bg-slate-700 text-slate-500'}">
								{vf.count}
							</span>
						</button>
					{/each}
				</div>
			</div>

			{#if matrixLoading}
				<div class="py-16 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
					<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					<span>{t('ui_loading_matrix')}</span>
				</div>
			{:else if matrixFailed}
				<div class="p-4">
					<Alert variant="destructive" class="rounded-2xl p-4">
						<AlertTriangle />
						<AlertTitle>{t('ui_failed_to_load_matrix')}</AlertTitle>
						<AlertDescription>
							<p>{t('ui_feature_flags_not_loaded_hint')}</p>
							<Button type="button" variant="outline" size="sm" class="mt-2 w-fit cursor-pointer" onclick={loadMatrix}>
								<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
								{t('ui_retry')}
							</Button>
						</AlertDescription>
					</Alert>
				</div>
			{:else}
				<div bind:this={matrixScrollEl} onscroll={updateMatrixScrollState} class="overflow-x-auto scroll-smooth">
					<table class="w-full min-w-max text-left border-collapse text-xs">
						<thead>
							<tr class="bg-slate-50/95 dark:bg-slate-800/90 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<th class="py-3 px-4 sticky left-0 z-20 bg-slate-50 dark:bg-slate-800 min-w-[220px] border-r border-slate-200/80 dark:border-slate-700 shadow-[4px_0_12px_-4px_rgba(15,23,42,0.08)]">
									{t('ui_feature')}
								</th>
								{#each filteredMatrixBusinessTypes as bt (bt.id)}
									<th class="py-3 px-3 text-center whitespace-nowrap min-w-[140px]">
										<div class="text-slate-800 dark:text-slate-100">{isBn && bt.labelBn ? bt.labelBn : bt.labelEn}</div>
										{#if verticalNameBySlug[bt.id]}
											<div class="text-[9px] text-slate-400 font-semibold normal-case">{verticalNameBySlug[bt.id]}</div>
										{/if}
										{#if merchantCountsByType[bt.id]}
											<div class="text-[9px] font-mono text-slate-400 font-semibold">{merchantCountsByType[bt.id]} stores</div>
										{/if}
									</th>
								{/each}
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredGroups as group (group.labelEn)}
								<tr class="bg-slate-50/70 dark:bg-slate-800/40">
									<td class="py-2 px-4 sticky left-0 z-10 bg-slate-50 dark:bg-slate-800/90 text-[10px] font-black uppercase tracking-wider text-slate-500 border-r border-slate-200/70 dark:border-slate-700 shadow-[4px_0_12px_-4px_rgba(15,23,42,0.06)]">
										{isBn && group.labelBn ? group.labelBn : group.labelEn}
									</td>
									<td colspan={filteredMatrixBusinessTypes.length} class="py-2 px-4"></td>
								</tr>
								{#each group.keys as key (key)}
									<tr class="hover:bg-slate-50/60 dark:hover:bg-slate-800/20">
										<td class="py-2.5 px-4 sticky left-0 z-10 bg-white dark:bg-slate-900 border-r border-slate-200/80 dark:border-slate-800 shadow-[4px_0_12px_-4px_rgba(15,23,42,0.08)]">
											<div class="font-bold text-slate-900 dark:text-white">{featureLabel(key)}</div>
											<div class="text-[10px] font-mono text-slate-400">{key}</div>
										</td>
										{#each filteredMatrixBusinessTypes as bt (bt.id)}
											{@const on = matrixMap[bt.id]?.[key] !== false}
											{@const busy = matrixBusyCell === `${bt.id}:${key}`}
											<td class="py-2.5 px-3 text-center min-w-[140px]">
												<button
													type="button"
													disabled={busy}
													onclick={() => toggleMatrixCell(bt.id, key)}
													class="w-14 h-7 rounded-full text-[10px] font-black transition-all cursor-pointer disabled:opacity-40 {on
														? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30 hover:bg-emerald-500/25'
														: 'bg-slate-100 dark:bg-slate-800 text-slate-400 border border-slate-200 dark:border-slate-700 hover:bg-slate-200'}"
												>
													{on ? 'ON' : 'OFF'}
												</button>
											</td>
										{/each}
									</tr>
								{/each}
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</Card>
	{/if}

	<!-- Recent Changes Audit Trail -->
	{#if recentChanges.length > 0}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
			<div class="px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div class="flex items-center gap-2">
					<History class="w-4 h-4 text-[#5B4DFF]" />
					<h2 class="text-xs font-black uppercase tracking-wider text-slate-600 dark:text-slate-300">
						{t('ui_recent_feature_changes_audit_trail')}
					</h2>
				</div>
				<span class="text-[11px] font-mono text-slate-400">{recentChanges.length}</span>
			</div>
			<div class="divide-y divide-slate-100 dark:divide-slate-800 max-h-60 overflow-y-auto">
				{#each recentChanges as log (log.id)}
					<div class="px-5 py-2.5 flex items-center justify-between gap-3 text-xs">
						<div class="min-w-0">
							<span class="font-bold text-slate-900 dark:text-white">{log.user_name}</span>
							<span class="text-slate-500 dark:text-slate-400 ml-1.5">{log.details}</span>
						</div>
						<span class="text-[10px] font-mono text-slate-400 whitespace-nowrap shrink-0">
							{new Date(log.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-GB', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })}
						</span>
					</div>
				{/each}
			</div>
		</Card>
	{/if}
</div>

<!-- Impact Confirmation Dialog when disabling Type Defaults -->
<ConfirmDialog
	open={showImpactConfirm}
	title={t('ui_confirm_disabling_features')}
	tone="warn"
	confirmLabel={t('ui_yes_save_changes')}
	busy={typeFlagsSaving}
	onconfirm={saveTypeFlags}
	oncancel={() => (showImpactConfirm = false)}
>
	<div class="space-y-2 text-xs">
		<p>
			{t('ui_you_are_turning_off_feature_s_for_this_wil', { p0: selectedTypeId, p1: disabledDiffKeys.length, p2: merchantCountsByType[selectedTypeId] || 0 })}
		</p>
		<div class="flex flex-wrap gap-1.5 pt-1">
			{#each disabledDiffKeys as dk (dk)}
				<span class="px-2 py-0.5 rounded-md bg-amber-500/15 text-amber-800 dark:text-amber-300 font-bold text-[11px]">
					{featureLabel(dk)}
				</span>
			{/each}
		</div>
	</div>
</ConfirmDialog>
