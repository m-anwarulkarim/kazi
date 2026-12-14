<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import {
		Layers,
		ChevronDown,
		Sliders,
		Loader2,
		Inbox,
		RefreshCw,
		Globe,
		CheckCircle2,
		Plus,
		Pencil,
		Trash2,
		Archive,
		RotateCcw,
		MapPin,
		FileCheck2,
		X,
		Search,
		Store,
		UtensilsCrossed,
		CookingPot,
		Cake,
		Coffee,
		ShoppingBag,
		ShoppingCart,
		Shirt,
		Laptop,
		Pill,
		HeartPulse,
		Stethoscope,
		Car,
		Bike,
		Plane,
		Package,
		Truck,
		Wrench,
		Scissors,
		Sparkles,
		Gift,
		BookOpen,
		PawPrint,
		Zap,
		PoundSterling
	} from 'lucide-svelte';

	const ICON_CHOICES: { key: string; label: string; icon: any }[] = [
		{ key: 'layers', label: 'Layers', icon: Layers },
		{ key: 'store', label: 'Store', icon: Store },
		{ key: 'utensils', label: 'Food', icon: UtensilsCrossed },
		{ key: 'cooking-pot', label: 'Kitchen', icon: CookingPot },
		{ key: 'cake', label: 'Bakery', icon: Cake },
		{ key: 'coffee', label: 'Cafe', icon: Coffee },
		{ key: 'shopping-cart', label: 'Grocery', icon: ShoppingCart },
		{ key: 'shopping-bag', label: 'Retail', icon: ShoppingBag },
		{ key: 'pound-sterling', label: 'Pound', icon: PoundSterling },
		{ key: 'shirt', label: 'Fashion', icon: Shirt },
		{ key: 'cpu', label: 'Tech', icon: Laptop },
		{ key: 'pill', label: 'Pharmacy', icon: Pill },
		{ key: 'heart-pulse', label: 'Health', icon: HeartPulse },
		{ key: 'stethoscope', label: 'Lab', icon: Stethoscope },
		{ key: 'car', label: 'Car', icon: Car },
		{ key: 'bike', label: 'Bike', icon: Bike },
		{ key: 'plane', label: 'Travel', icon: Plane },
		{ key: 'package', label: 'Parcel', icon: Package },
		{ key: 'truck', label: 'Courier', icon: Truck },
		{ key: 'zap', label: 'Express', icon: Zap },
		{ key: 'wrench', label: 'Repair', icon: Wrench },
		{ key: 'scissors', label: 'Salon', icon: Scissors },
		{ key: 'sparkles', label: 'Beauty', icon: Sparkles },
		{ key: 'gift', label: 'Gifts', icon: Gift },
		{ key: 'book-open', label: 'Books', icon: BookOpen },
		{ key: 'paw-print', label: 'Pets', icon: PawPrint }
	];

	function resolveIcon(key?: string | null, fallback: any = Store) {
		const k = (key || '').toLowerCase().trim();
		if (k === 'croissant') return Cake;
		const hit = ICON_CHOICES.find((c) => c.key === k);
		return hit ? hit.icon : fallback;
	}

	type LifecycleStatus = 'active' | 'inactive' | 'suspended';

	interface ServiceTreeNode {
		id: string;
		vertical_id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		status?: LifecycleStatus;
		deleted_at?: string | null;
		country_service_id?: string | null;
		country_enabled: boolean;
		country_sort_order: number;
		country_config?: Record<string, any> | null;
		merchant_count?: number;
	}

	interface VerticalTreeNode {
		id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		status?: LifecycleStatus;
		deleted_at?: string | null;
		services: ServiceTreeNode[];
	}

	interface ZoneRow {
		id: string;
		city_id: string;
		city_name: string;
		country_id: string;
		country_code: string;
		name: string;
		is_active: boolean;
	}

	interface KycDocDef {
		key: string;
		label: string;
		required: boolean;
	}

	const KYC_DOC_PRESETS: { key: string; label: string }[] = [
		{ key: 'nid_front', label: 'NID Front' },
		{ key: 'nid_back', label: 'NID Back' },
		{ key: 'voter_id', label: 'Voter ID' },
		{ key: 'driving_license', label: 'Driving License' },
		{ key: 'trade_license', label: 'Trade / Business License' },
		{ key: 'drug_license', label: 'Drug / Pharmacy License' },
		{ key: 'tin_cert', label: 'TIN / VAT / EIN Certificate' },
		{ key: 'bank_details', label: 'Bank / Payout Proof' },
		{ key: 'store_photo', label: 'Storefront Photo' }
	];

	interface OnboardingFieldOption {
		key: string;
		label: string;
	}

	const VERTICAL_ONBOARDING_FIELDS: Record<string, OnboardingFieldOption[]> = {
		food_delivery: [
			{ key: 'cuisines', label: 'Cuisines' },
			{ key: 'prep_time', label: 'Avg Prep Time' },
			{ key: 'spice_level', label: 'Spice Level' },
			{ key: 'dietary_allergens', label: 'Dietary / Allergens' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		grocery_retail: [
			{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
			{ key: 'brand', label: 'Brand' },
			{ key: 'weight_unit', label: 'Weight / Unit' },
			{ key: 'stock_tracking', label: 'Stock Tracking' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		pharmacy_health: [
			{ key: 'drug_license', label: 'Drug License' },
			{ key: 'rx_required', label: 'Rx / Prescription Required' },
			{ key: 'expiry_tracking', label: 'Expiry Tracking' },
			{ key: 'stock_tracking', label: 'Stock Tracking' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		rides_mobility: [
			{ key: 'vehicle_type_plate', label: 'Vehicle Type & Plate' },
			{ key: 'driver_license', label: 'Driver License Verification' },
			{ key: 'vehicle_insurance', label: 'Vehicle Insurance' },
			{ key: 'zone_lock', label: 'Zone Lock' }
		],
		parcel_courier: [
			{ key: 'max_weight_dims', label: 'Max Weight / Dimensions' },
			{ key: 'cod_enabled', label: 'COD Enabled' },
			{ key: 'pickup_dropoff_verify', label: 'Pickup / Dropoff Verification' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		home_services: [
			{ key: 'service_skill', label: 'Service Category / Skill' },
			{ key: 'nid_kyc', label: 'NID / KYC Verification' },
			{ key: 'hourly_fixed_pricing', label: 'Hourly / Fixed Pricing' },
			{ key: 'service_radius', label: 'Service Radius' }
		]
	};

	const DEFAULT_ONBOARDING_FIELDS: OnboardingFieldOption[] = [
		{ key: 'kyc_verification', label: 'KYC Verification' },
		{ key: 'postcode', label: 'Postcode Required' },
		{ key: 'service_radius', label: 'Service Radius' }
	];

	function fieldsForVertical(verticalSlug: string): OnboardingFieldOption[] {
		return VERTICAL_ONBOARDING_FIELDS[verticalSlug] ?? DEFAULT_ONBOARDING_FIELDS;
	}

	function slugify(raw: string): string {
		return raw
			.trim()
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '_')
			.replace(/^_+|_+$/g, '');
	}

	// Concrete country selector (never ambiguous "All Countries" mode)
	let selectedCountryCode = $state<string>('');
	let selectedCountry = $derived.by(() => {
		const list = country.countries;
		if (!list.length) return country.current;
		return (
			list.find((c) => c.code === selectedCountryCode) ??
			(!country.isGlobalView ? list.find((c) => c.code === country.code) : undefined) ??
			list[0]
		);
	});

	let serviceTree = $state<VerticalTreeNode[]>([]);
	let loading = $state(true);
	// True single-open accordion: only 1 vertical open at a time (1st open by default, user can collapse all)
	let activeVerticalId = $state<string | null>(null);
	let didInitAccordion = $state(false);
	let showArchived = $state(false);
	let searchQuery = $state('');
	let statusFilter = $state<'all' | LifecycleStatus>('all');

	// Zone-Service overrides
	let zones = $state<ZoneRow[]>([]);
	let selectedZoneId = $state<string>('');
	let zoneOverrides = $state<Record<string, { status: LifecycleStatus; is_active: boolean; inherited: boolean }>>({});
	let zonesForSelectedCountry = $derived(
		zones.filter((z) => !selectedCountry?.code || z.country_code === selectedCountry.code)
	);

	// Onboarding fields modal
	let configDrawerService = $state<ServiceTreeNode | null>(null);
	let configDrawerVerticalSlug = $state<string>('');
	let configDrawerOnboarding = $state<Record<string, boolean>>({});
	let configDrawerMenus = $state<string[]>([]);
	let configDrawerKycDocs = $state<KycDocDef[]>([]);
	let kycCustomKey = $state('');
	let kycCustomLabel = $state('');
	let savingConfig = $state(false);

	// Vertical Create / Edit modal
	let verticalModalOpen = $state(false);
	let editingVertical = $state<VerticalTreeNode | null>(null);
	let vName = $state('');
	let vSlug = $state('');
	let vIcon = $state('layers');
	let vSortOrder = $state(10);
	let savingVertical = $state(false);

	// Service Create / Edit modal
	let serviceModalOpen = $state(false);
	let editingService = $state<ServiceTreeNode | null>(null);
	let sVerticalId = $state('');
	let sVerticalName = $state('');
	let sName = $state('');
	let sSlug = $state('');
	let sIcon = $state('store');
	let sSortOrder = $state(10);
	let sEnableInCurrentCountry = $state(true);
	let savingService = $state(false);

	// Delete confirmation modal
	let deleteTarget = $state<{ kind: 'vertical' | 'service'; id: string; name: string } | null>(null);
	let deleting = $state(false);

	let totalServices = $derived(serviceTree.reduce((sum, v) => sum + (v.services?.length || 0), 0));
	let enabledServices = $derived(
		serviceTree.reduce(
			(sum, v) => sum + (v.services || []).filter((s) => s.country_enabled).length,
			0
		)
	);

	function countryHeaders(): Record<string, string> {
		const c = selectedCountry;
		const h: Record<string, string> = {};
		if (c?.id) h['X-Country-ID'] = c.id;
		if (c?.code) h['X-Country-Code'] = c.code;
		return h;
	}

	async function loadServiceTree() {
		loading = true;
		try {
			const qs = showArchived ? '?include_deleted=true' : '';
			const res = await api.get<VerticalTreeNode[]>(`/admin/verticals-tree${qs}`, countryHeaders());
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data.map((v) => ({ ...v, services: v.services || [] }));
				if (!didInitAccordion && serviceTree.length > 0) {
					activeVerticalId = serviceTree[0].id;
					didInitAccordion = true;
				}
			} else {
				toast.error(res.error || 'Failed to load Verticals & Services');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load Verticals & Services');
		} finally {
			loading = false;
		}
		if (selectedZoneId) {
			void loadZoneServices();
		}
	}

	function toggleShowArchived() {
		showArchived = !showArchived;
		void loadServiceTree();
	}

	async function loadZones() {
		try {
			const res = await api.get<ZoneRow[]>('/admin/zones');
			if (res.success && Array.isArray(res.data)) {
				zones = res.data;
			}
		} catch (err: any) {
			// Zone list is an enhancement, not a blocker — fail quietly.
			zones = [];
		}
	}

	async function handleZoneChange(zoneId: string) {
		selectedZoneId = zoneId;
		zoneOverrides = {};
		if (zoneId) {
			await loadZoneServices();
		}
	}

	async function loadZoneServices() {
		if (!selectedZoneId) return;
		try {
			const res = await api.get<
				Array<{ service_id: string; status: LifecycleStatus; is_active: boolean; inherited_active: boolean }>
			>(`/admin/zones/${selectedZoneId}/services`, countryHeaders());
			if (res.success && Array.isArray(res.data)) {
				const map: typeof zoneOverrides = {};
				for (const row of res.data) {
					map[row.service_id] = {
						status: row.status || (row.is_active ? 'active' : 'inactive'),
						is_active: row.is_active,
						inherited: row.inherited_active
					};
				}
				zoneOverrides = map;
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not load zone service overrides');
		}
	}

	function handleCountryChange(code: string) {
		selectedCountryCode = code;
		if (!country.isGlobalView && country.code !== code) {
			country.select(code);
		}
		void loadServiceTree();
	}

	function toggleVerticalExpanded(id: string) {
		// Single-open accordion: clicking the open vertical closes it; clicking another closes the previous one
		activeVerticalId = activeVerticalId === id ? null : id;
	}

	let filteredTree = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return serviceTree
			.map((v) => {
				const verticalMatches = !q || v.name.toLowerCase().includes(q) || v.slug.toLowerCase().includes(q);
				const services = (v.services || []).filter((s) => {
					const st = effectiveServiceStatus(s);
					if (statusFilter !== 'all' && st !== statusFilter) return false;
					if (!q) return true;
					return verticalMatches || s.name.toLowerCase().includes(q) || s.slug.toLowerCase().includes(q);
				});
				if (q && !verticalMatches && services.length === 0) return null;
				if (statusFilter !== 'all' && services.length === 0) return null;
				return { ...v, services };
			})
			.filter((v): v is VerticalTreeNode => v !== null);
	});

	function isVerticalOpen(id: string): boolean {
		if (searchQuery.trim().length > 0 || statusFilter !== 'all') return true;
		return activeVerticalId === id;
	}

	function effectiveServiceStatus(svc: ServiceTreeNode): LifecycleStatus {
		if (selectedZoneId) {
			return zoneOverrides[svc.id]?.status ?? (svc.country_enabled ? 'active' : 'inactive');
		}
		return svc.status ?? (svc.country_enabled ? 'active' : 'inactive');
	}

	async function setServiceStatus(svc: ServiceTreeNode, status: LifecycleStatus) {
		const c = selectedCountry;
		if (!c?.id) {
			toast.error('Select a country first');
			return;
		}
		const isActive = status === 'active';

		if (selectedZoneId) {
			const prev = zoneOverrides[svc.id];
			zoneOverrides = { ...zoneOverrides, [svc.id]: { status, is_active: isActive, inherited: false } };
			try {
				await api.put(
					`/admin/zones/${selectedZoneId}/services/${svc.id}`,
					{ status, is_active: isActive, config: {} },
					countryHeaders()
				);
				toast.success(`${svc.name} set to ${status} for this zone`);
			} catch (err: any) {
				zoneOverrides = { ...zoneOverrides, [svc.id]: prev } as typeof zoneOverrides;
				toast.error(err?.message || 'Could not update zone service override');
			}
			return;
		}

		const prevStatus = svc.status;
		const prevEnabled = svc.country_enabled;
		svc.status = status;
		svc.country_enabled = isActive;
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: c.id,
					status,
					is_active: isActive,
					sort_order: svc.country_sort_order,
					config: svc.country_config || {}
				},
				countryHeaders()
			);
			toast.success(`${svc.name} set to ${status} for ${c.code}`);
		} catch (err: any) {
			svc.status = prevStatus;
			svc.country_enabled = prevEnabled;
			toast.error(err?.message || 'Could not update service');
		}
	}

	async function updateServiceSortOrder(svc: ServiceTreeNode, value: number) {
		const c = selectedCountry;
		if (!c?.id) return;
		svc.country_sort_order = value;
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: c.id,
					is_active: svc.country_enabled,
					sort_order: value,
					config: svc.country_config || {}
				},
				countryHeaders()
			);
		} catch (err: any) {
			toast.error(err?.message || 'Could not update sort order');
		}
	}

	const MERCHANT_SETTINGS_MODULES: { key: string; label: string; hint: string }[] = [
		{ key: 'cuisines', label: 'Cuisines Selector', hint: 'Restaurant / Cloud Kitchen / Bakery cuisines' },
		{ key: 'meal_slots', label: 'Meal Slots Schedule', hint: 'Breakfast / Lunch / Dinner presets' },
		{ key: 'avg_prep_time', label: 'Internal Avg Prep Time', hint: 'Dispatch & SLA prep time (internal)' },
		{ key: 'dine_in', label: 'Dine-In & Table Settings', hint: 'Table service & dine-in options' },
		{ key: 'pharmacy_compliance', label: 'Pharmacy Compliance', hint: 'Drug license, pharmacist reg & 24/7 Rx' },
		{ key: 'retail_policies', label: 'Retail Policies', hint: 'Return/exchange window & warranty' }
	];

	function defaultSettingsModulesForSlug(slug: string): string[] {
		const s = (slug || '').toLowerCase();
		if (['restaurant', 'cafe', 'fast_food', 'coffee_shop', 'coffee_tea', 'home_kitchen'].includes(s)) {
			return ['cuisines', 'meal_slots', 'avg_prep_time', 'dine_in'];
		}
		if (['cloud_kitchen', 'bakery', 'bakery_sweet'].includes(s)) {
			return ['cuisines', 'avg_prep_time'];
		}
		if (['pharmacy', 'pharma_distributor'].includes(s)) {
			return ['pharmacy_compliance', 'avg_prep_time'];
		}
		return ['retail_policies'];
	}

	let configDrawerSettingsModules = $state<string[]>([]);
	let configDrawerAvailabilityMode = $state<'live' | 'coming_soon' | 'maintenance'>('live');
	let configDrawerPromoBadge = $state('');
	let configDrawerAgeRestricted = $state(false);
	let configDrawerRxRequired = $state(false);

	function toggleSettingsModule(key: string) {
		if (configDrawerSettingsModules.includes(key)) {
			configDrawerSettingsModules = configDrawerSettingsModules.filter((k) => k !== key);
		} else {
			configDrawerSettingsModules = [...configDrawerSettingsModules, key];
		}
	}

	function openConfigDrawer(v: VerticalTreeNode, svc: ServiceTreeNode) {
		configDrawerService = svc;
		configDrawerVerticalSlug = v.slug;
		const cfg = svc.country_config || {};
		const fields = fieldsForVertical(v.slug);
		const onboarding: Record<string, boolean> = {};
		for (const f of fields) {
			onboarding[f.key] = !!(cfg.onboarding_fields && cfg.onboarding_fields[f.key]);
		}
		configDrawerOnboarding = onboarding;
		configDrawerMenus = Array.isArray(cfg.default_menus) ? [...cfg.default_menus] : [];
		configDrawerKycDocs = Array.isArray(cfg.kyc_documents) ? [...cfg.kyc_documents] : [];
		configDrawerSettingsModules = Array.isArray(cfg.settings_modules)
			? [...cfg.settings_modules]
			: defaultSettingsModulesForSlug(svc.slug);
		configDrawerAvailabilityMode =
			cfg.availability_mode === 'coming_soon' || cfg.availability_mode === 'maintenance'
				? cfg.availability_mode
				: 'live';
		configDrawerPromoBadge = typeof cfg.promo_badge === 'string' ? cfg.promo_badge : '';
		configDrawerAgeRestricted = Boolean(cfg.age_restricted);
		configDrawerRxRequired = Boolean(cfg.rx_required);
		kycCustomKey = '';
		kycCustomLabel = '';
	}

	function addKycPreset(preset: { key: string; label: string }) {
		if (configDrawerKycDocs.some((d) => d.key === preset.key)) return;
		configDrawerKycDocs = [...configDrawerKycDocs, { key: preset.key, label: preset.label, required: true }];
	}

	function addCustomKycDoc() {
		const key = slugify(kycCustomKey || kycCustomLabel);
		const label = kycCustomLabel.trim() || kycCustomKey.trim();
		if (!key || !label) {
			toast.error('Enter a key or label for the custom document');
			return;
		}
		if (configDrawerKycDocs.some((d) => d.key === key)) {
			toast.error('That document key is already in the list');
			return;
		}
		configDrawerKycDocs = [...configDrawerKycDocs, { key, label, required: true }];
		kycCustomKey = '';
		kycCustomLabel = '';
	}

	function toggleKycRequired(key: string) {
		configDrawerKycDocs = configDrawerKycDocs.map((d) =>
			d.key === key ? { ...d, required: !d.required } : d
		);
	}

	function removeKycDoc(key: string) {
		configDrawerKycDocs = configDrawerKycDocs.filter((d) => d.key !== key);
	}

	async function saveConfigDrawer() {
		if (!configDrawerService || !selectedCountry?.id) return;
		savingConfig = true;
		const svc = configDrawerService;
		const newConfig = {
			...(svc.country_config || {}),
			onboarding_fields: configDrawerOnboarding,
			default_menus: configDrawerMenus,
			kyc_documents: configDrawerKycDocs,
			settings_modules: configDrawerSettingsModules,
			availability_mode: configDrawerAvailabilityMode,
			promo_badge: configDrawerPromoBadge.trim(),
			age_restricted: configDrawerAgeRestricted,
			rx_required: configDrawerRxRequired
		};
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: selectedCountry.id,
					is_active: svc.country_enabled,
					sort_order: svc.country_sort_order,
					config: newConfig
				},
				countryHeaders()
			);
			svc.country_config = newConfig;
			toast.success(`Onboarding fields saved for ${svc.name} (${selectedCountry.code})`);
			configDrawerService = null;
		} catch (err: any) {
			toast.error(err?.message || 'Could not save onboarding configuration');
		} finally {
			savingConfig = false;
		}
	}

	// ── Vertical CRUD ────────────────────────────────────────────────────────
	function openCreateVertical() {
		editingVertical = null;
		vName = '';
		vSlug = '';
		vIcon = 'layers';
		vSortOrder = (serviceTree.length + 1) * 10;
		verticalModalOpen = true;
	}

	function openEditVertical(v: VerticalTreeNode, e: MouseEvent) {
		e.stopPropagation();
		editingVertical = v;
		vName = v.name;
		vSlug = v.slug;
		vIcon = v.icon || 'layers';
		vSortOrder = v.sort_order ?? 0;
		verticalModalOpen = true;
	}

	async function saveVertical() {
		const name = vName.trim();
		const slug = (vSlug.trim() || slugify(name)).toLowerCase();
		if (!name || !slug) {
			toast.error('Vertical name and slug are required');
			return;
		}
		savingVertical = true;
		try {
			if (editingVertical) {
				const res = await api.put(`/admin/verticals/${editingVertical.id}`, {
					name,
					slug,
					icon: vIcon.trim() || 'layers',
					sort_order: Number(vSortOrder) || 0
				});
				if (!res.success) throw new Error(res.error || 'Failed to update vertical');
				toast.success('Vertical updated');
			} else {
				const res = await api.post('/admin/verticals', {
					name,
					slug,
					icon: vIcon.trim() || 'layers',
					sort_order: Number(vSortOrder) || 0,
					is_active: true
				});
				if (!res.success) throw new Error(res.error || 'Failed to create vertical');
				toast.success('Vertical created');
			}
			verticalModalOpen = false;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save vertical');
		} finally {
			savingVertical = false;
		}
	}

	// ── Service CRUD ─────────────────────────────────────────────────────────
	function openCreateService(v: VerticalTreeNode, e: MouseEvent) {
		e.stopPropagation();
		editingService = null;
		sVerticalId = v.id;
		sVerticalName = v.name;
		sName = '';
		sSlug = '';
		sIcon = 'store';
		sSortOrder = ((v.services?.length || 0) + 1) * 10;
		sEnableInCurrentCountry = true;
		serviceModalOpen = true;
	}

	function openEditService(v: VerticalTreeNode, svc: ServiceTreeNode) {
		editingService = svc;
		sVerticalId = v.id;
		sVerticalName = v.name;
		sName = svc.name;
		sSlug = svc.slug;
		sIcon = svc.icon || 'store';
		sSortOrder = svc.sort_order ?? 0;
		serviceModalOpen = true;
	}

	async function saveService() {
		const name = sName.trim();
		const slug = (sSlug.trim() || slugify(name)).toLowerCase();
		if (!name || !slug || !sVerticalId) {
			toast.error('Service name and slug are required');
			return;
		}
		savingService = true;
		try {
			if (editingService) {
				const res = await api.put(`/admin/vertical-services/${editingService.id}`, {
					vertical_id: sVerticalId,
					name,
					slug,
					icon: sIcon.trim() || 'store',
					sort_order: Number(sSortOrder) || 0
				});
				if (!res.success) throw new Error(res.error || 'Failed to update service');
				toast.success('Service updated');
			} else {
				const res = await api.post('/admin/vertical-services', {
					vertical_id: sVerticalId,
					name,
					slug,
					icon: sIcon.trim() || 'store',
					sort_order: Number(sSortOrder) || 0,
					is_active: true,
					...(sEnableInCurrentCountry && selectedCountry?.id
						? { enable_in_country_id: selectedCountry.id }
						: {})
				});
				if (!res.success) throw new Error(res.error || 'Failed to create service');
				toast.success('Service created');
				activeVerticalId = sVerticalId;
			}
			serviceModalOpen = false;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save service');
		} finally {
			savingService = false;
		}
	}

	// ── Delete Vertical / Service ────────────────────────────────────────────
	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const url =
				deleteTarget.kind === 'vertical'
					? `/admin/verticals/${deleteTarget.id}`
					: `/admin/vertical-services/${deleteTarget.id}`;
			const res = await api.delete(url);
			if (!res.success) throw new Error(res.error || `Failed to delete ${deleteTarget.kind}`);
			toast.success(`${deleteTarget.kind === 'vertical' ? 'Vertical' : 'Service'} deleted`);
			deleteTarget = null;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not delete');
		} finally {
			deleting = false;
		}
	}

	async function restoreVertical(id: string) {
		try {
			const res = await api.post(`/admin/verticals/${id}/restore`, {});
			if (!res.success) throw new Error(res.error || 'Failed to restore vertical');
			toast.success('Vertical restored');
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not restore vertical');
		}
	}

	async function restoreService(id: string) {
		try {
			const res = await api.post(`/admin/vertical-services/${id}/restore`, {});
			if (!res.success) throw new Error(res.error || 'Failed to restore service');
			toast.success('Service restored');
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not restore service');
		}
	}

	onMount(async () => {
		if (!country.loaded) {
			await country.init();
		}
		selectedCountryCode =
			(!country.isGlobalView && country.code) || country.countries[0]?.code || 'BD';
		await Promise.all([loadServiceTree(), loadZones()]);
	});
</script>

<svelte:head>
	<title>Verticals & Services | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Layers class="w-5 h-5" />
				</span>
				<span>Verticals & Services</span>
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				Manage the root Vertical → Service hierarchy, toggle active services per country, set display order, and configure vertical-specific merchant onboarding fields.
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<!-- Explicit Concrete Country Selector (prevents All Countries ambiguity) -->
			<label class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/80 dark:border-emerald-800 px-2.5 py-1 text-xs font-bold text-emerald-700 dark:text-emerald-300">
				<CountryFlag code={selectedCountry?.code} size="xs" />
				<span class="hidden sm:inline text-[11px] font-semibold opacity-80">Country:</span>
				<select
					aria-label="Select country to configure"
					value={selectedCountry?.code || ''}
					onchange={(e: Event) => handleCountryChange((e.target as HTMLSelectElement).value)}
					class="bg-transparent font-extrabold text-xs focus:outline-none cursor-pointer pr-1"
				>
					{#each country.countries as c (c.code)}
						<option value={c.code} class="text-slate-900 bg-white">
							{c.name} ({c.code})
						</option>
					{/each}
				</select>
			</label>

			<!-- Optional Zone filter — scopes service status edits to one Zone/City -->
			<label class="inline-flex items-center gap-1.5 rounded-xl bg-indigo-50 dark:bg-indigo-950/50 border border-indigo-200/80 dark:border-indigo-800 px-2.5 py-1 text-xs font-bold text-indigo-700 dark:text-indigo-300">
				<MapPin class="w-3.5 h-3.5 shrink-0" />
				<span class="hidden sm:inline text-[11px] font-semibold opacity-80">Zone:</span>
				<select
					aria-label="Filter by zone"
					value={selectedZoneId}
					onchange={(e: Event) => handleZoneChange((e.target as HTMLSelectElement).value)}
					class="bg-transparent font-extrabold text-xs focus:outline-none cursor-pointer pr-1 max-w-[9rem]"
				>
					<option value="" class="text-slate-900 bg-white">All zones (country-level)</option>
					{#each zonesForSelectedCountry as z (z.id)}
						<option value={z.id} class="text-slate-900 bg-white">{z.name} — {z.city_name}</option>
					{/each}
				</select>
			</label>

			<Button
				variant="outline"
				size="sm"
				onclick={toggleShowArchived}
				class="rounded-xl text-xs font-bold {showArchived ? 'bg-slate-900 text-white hover:bg-slate-800 dark:bg-white dark:text-slate-900' : ''}"
			>
				<Archive class="w-3.5 h-3.5 mr-1.5" />
				{showArchived ? 'Showing Archived' : 'Show Archived'}
			</Button>

			<Button variant="outline" size="sm" onclick={loadServiceTree} disabled={loading} class="rounded-xl text-xs font-bold">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
			</Button>

			<Button size="sm" onclick={openCreateVertical} class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				<Plus class="w-3.5 h-3.5 mr-1" />
				Add Vertical
			</Button>
		</div>
	</div>

	{#if country.isGlobalView}
		<div class="rounded-xl border border-amber-200 dark:border-amber-800/70 bg-amber-50/80 dark:bg-amber-950/30 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-200 flex items-center justify-between gap-2">
			<span>
				Topbar is set to <strong>All Countries</strong>. Service toggles and onboarding fields are per-country, so you are editing <strong>{selectedCountry?.name} ({selectedCountry?.code})</strong> below.
			</span>
		</div>
	{/if}

	{#if selectedZoneId}
		<div class="rounded-xl border border-indigo-200 dark:border-indigo-800/70 bg-indigo-50/80 dark:bg-indigo-950/30 px-4 py-2.5 text-xs text-indigo-800 dark:text-indigo-200 flex items-center justify-between gap-2">
			<span>
				Editing status for zone <strong>{zones.find((z) => z.id === selectedZoneId)?.name}</strong> — status changes below apply only to this zone and override the country-level default.
			</span>
		</div>
	{/if}

	<!-- KPI Summary -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Root Verticals</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white mt-0.5">{serviceTree.length}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-indigo-50 dark:bg-indigo-950/50 text-indigo-600 dark:text-indigo-400 flex items-center justify-center">
					<Layers class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Total Services</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white mt-0.5">{totalServices}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center">
					<Sliders class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
						Enabled in {selectedCountry?.code || 'Country'}
					</p>
					<p class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5">{enabledServices}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
	</div>

	<!-- Search & Status Filter Toolbar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="relative flex-1 min-w-[220px] max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder="Search verticals or services (e.g. grocery, pharmacy, ride)..."
				class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:border-[#5B4DFF] focus:outline-none"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					aria-label="Clear search"
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1">
			{#each [
				{ id: 'all', label: 'All' },
				{ id: 'active', label: 'Active' },
				{ id: 'inactive', label: 'Inactive' },
				{ id: 'suspended', label: 'Suspended' }
			] as f (f.id)}
				<button
					type="button"
					onclick={() => (statusFilter = f.id as 'all' | LifecycleStatus)}
					class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition-colors cursor-pointer {statusFilter === f.id
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
				>
					{f.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Vertical -> Service Dynamic Tree (Single-Open Accordion) -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
		<CardContent class="p-4 sm:p-5 space-y-2.5">
			{#if loading}
				<div class="flex items-center justify-center py-14 text-slate-400">
					<Loader2 class="w-5 h-5 animate-spin mr-2" />
					<span class="text-xs font-semibold">Loading Verticals & Services...</span>
				</div>
			{:else if filteredTree.length === 0}
				<div class="flex flex-col items-center justify-center py-14 text-slate-400 gap-2">
					<Inbox class="w-8 h-8" />
					<p class="text-xs font-semibold">
						{searchQuery || statusFilter !== 'all' ? 'No verticals or services match your filter' : 'No verticals configured yet'}
					</p>
					{#if searchQuery || statusFilter !== 'all'}
						<Button variant="outline" size="sm" onclick={() => { searchQuery = ''; statusFilter = 'all'; }} class="rounded-xl text-xs cursor-pointer">
							Reset Filters
						</Button>
					{/if}
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each filteredTree as v (v.id)}
						{@const VIcon = resolveIcon(v.icon, Layers)}
						{@const open = isVerticalOpen(v.id)}
						<div class="rounded-xl border transition-colors overflow-hidden {open
							? 'border-[#5B4DFF]/40 dark:border-indigo-500/40 shadow-xs'
							: 'border-slate-200 dark:border-slate-700/80'} {v.deleted_at ? 'opacity-60' : ''}">
							<div
								class="w-full flex flex-wrap items-center justify-between gap-2 px-4 py-3 transition-colors {open
									? 'bg-indigo-50/50 dark:bg-indigo-950/25'
									: 'bg-slate-50/80 dark:bg-slate-800/50 hover:bg-slate-100/80 dark:hover:bg-slate-800'}"
							>
								<button
									type="button"
									onclick={() => toggleVerticalExpanded(v.id)}
									aria-expanded={open}
									aria-label="Toggle {v.name}"
									class="flex items-center gap-2.5 text-sm font-bold text-slate-900 dark:text-white cursor-pointer flex-1 text-left"
								>
									<ChevronDown class="w-4 h-4 text-slate-500 transition-transform shrink-0 {open ? '' : '-rotate-90'}" />
									<span class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center shrink-0">
										<VIcon class="w-3.5 h-3.5" />
									</span>
									<span class={v.deleted_at ? 'line-through' : ''}>{v.name}</span>
									<span class="text-[11px] font-mono font-normal text-slate-400">({v.slug})</span>
									{#if v.deleted_at}
										<span class="text-[10px] font-bold uppercase tracking-wide text-rose-500 bg-rose-50 dark:bg-rose-950/40 rounded px-1.5 py-0.5">Archived</span>
									{/if}
								</button>

								<div class="flex items-center gap-2">
									{#if !v.deleted_at}
										<span class="rounded-full bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-0.5 text-[11px] font-bold text-slate-600 dark:text-slate-300">
											{v.services.filter((s) => effectiveServiceStatus(s) === 'active').length} / {v.services.length} active
										</span>
										<Button
											type="button"
											variant="outline"
											size="sm"
											onclick={(e: MouseEvent) => openCreateService(v, e)}
											class="h-7 px-2.5 text-[11px] font-bold rounded-lg cursor-pointer"
										>
											<Plus class="w-3 h-3 mr-1" />
											Add Service
										</Button>
										<button
											type="button"
											aria-label="Edit {v.name}"
											title="Edit vertical"
											onclick={(e: MouseEvent) => openEditVertical(v, e)}
											class="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-200/70 dark:hover:bg-slate-700 cursor-pointer"
										>
											<Pencil class="w-3.5 h-3.5" />
										</button>
										<button
											type="button"
											aria-label="Delete {v.name}"
											title="Delete vertical"
											onclick={() => (deleteTarget = { kind: 'vertical', id: v.id, name: v.name })}
											class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
										>
											<Trash2 class="w-3.5 h-3.5" />
										</button>
									{:else}
										<Button
											type="button"
											variant="outline"
											size="sm"
											onclick={() => restoreVertical(v.id)}
											class="h-7 px-2.5 text-[11px] font-bold rounded-lg text-emerald-700 border-emerald-300 hover:bg-emerald-50 dark:text-emerald-400 dark:border-emerald-800 cursor-pointer"
										>
											<RotateCcw class="w-3 h-3 mr-1" />
											Restore
										</Button>
									{/if}
								</div>
							</div>

							{#if open}
								<div class="divide-y divide-slate-100 dark:divide-slate-800 bg-white dark:bg-slate-900">
									{#if v.services.length === 0}
										<div class="px-4 py-4 text-xs text-slate-400 flex items-center justify-between">
											<span>No child services under {v.name} yet.</span>
											<button
												type="button"
												onclick={(e: MouseEvent) => openCreateService(v, e)}
												class="text-[#5B4DFF] font-bold hover:underline cursor-pointer"
											>
												+ Add first service
											</button>
										</div>
									{:else}
										{#each v.services as svc (svc.id)}
											{@const SIcon = resolveIcon(svc.icon || v.icon, Store)}
											<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 hover:bg-slate-50/70 dark:hover:bg-slate-800/30 transition-colors {svc.deleted_at ? 'opacity-60' : ''}">
												<div class="flex items-center gap-2.5 min-w-0">
													<span class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0">
														<SIcon class="w-3.5 h-3.5" />
													</span>
													<div class="min-w-0">
														<div class="flex flex-wrap items-center gap-1.5">
															<span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100 {svc.deleted_at ? 'line-through' : ''}">{svc.name}</span>
															<span class="text-[11px] font-mono text-slate-400">{svc.slug}</span>
															{#if (svc.merchant_count ?? 0) > 0}
																<span class="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300">
																	<Store class="w-2.5 h-2.5" />
																	{svc.merchant_count} {svc.merchant_count === 1 ? 'store' : 'stores'}
																</span>
															{/if}
															{#if svc.deleted_at}
																<span class="text-[10px] font-bold uppercase tracking-wide text-rose-500 bg-rose-50 dark:bg-rose-950/40 rounded px-1.5 py-0.5">Archived</span>
															{:else if selectedZoneId && zoneOverrides[svc.id]?.inherited === false}
																<span class="text-[10px] font-bold uppercase tracking-wide text-indigo-500 bg-indigo-50 dark:bg-indigo-950/40 rounded px-1.5 py-0.5">Zone override</span>
															{/if}
														</div>
													</div>
												</div>
												{#if svc.deleted_at}
													<Button
														type="button"
														variant="outline"
														size="sm"
														onclick={() => restoreService(svc.id)}
														class="h-7 px-2.5 text-[11px] font-bold rounded-lg text-emerald-700 border-emerald-300 hover:bg-emerald-50 dark:text-emerald-400 dark:border-emerald-800 cursor-pointer"
													>
														<RotateCcw class="w-3 h-3 mr-1" />
														Restore
													</Button>
												{:else}
													<div class="flex flex-wrap items-center gap-2">
														<div class="flex items-center gap-1">
															<span class="text-[10px] font-semibold text-slate-400">Order</span>
															<Input
																type="number"
																value={svc.country_sort_order}
																oninput={(e: Event) => updateServiceSortOrder(svc, Number((e.target as HTMLInputElement).value) || 0)}
																class="h-7 w-14 text-center text-xs px-1"
															/>
														</div>
														<Button
															type="button"
															variant="outline"
															size="sm"
															onclick={() => openConfigDrawer(v, svc)}
															class="h-7 px-2.5 text-[11px] font-bold rounded-lg cursor-pointer"
														>
															<Sliders class="w-3 h-3 mr-1" />
															Configure
														</Button>
														<select
															aria-label="Status for {svc.name}"
															value={effectiveServiceStatus(svc)}
															onchange={(e: Event) => setServiceStatus(svc, (e.target as HTMLSelectElement).value as LifecycleStatus)}
															class="h-7 rounded-lg border text-[11px] font-bold px-2 cursor-pointer focus:outline-none {effectiveServiceStatus(svc) === 'active'
																? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400 dark:border-emerald-800'
																: effectiveServiceStatus(svc) === 'suspended'
																	? 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-400 dark:border-amber-800'
																	: 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700'}"
														>
															<option value="active">Active</option>
															<option value="inactive">Inactive</option>
															<option value="suspended">Suspended</option>
														</select>
														<button
															type="button"
															aria-label="Edit {svc.name}"
															title="Edit service"
															onclick={() => openEditService(v, svc)}
															class="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
														>
															<Pencil class="w-3.5 h-3.5" />
														</button>
														<button
															type="button"
															aria-label="Delete {svc.name}"
															title="Delete service"
															onclick={() => (deleteTarget = { kind: 'service', id: svc.id, name: svc.name })}
															class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
														>
															<Trash2 class="w-3.5 h-3.5" />
														</button>
													</div>
												{/if}
											</div>
										{/each}
									{/if}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Vertical-Aware Onboarding Fields Modal -->
<Dialog.Root open={!!configDrawerService} onOpenChange={(v) => !v && (configDrawerService = null)}>
	<Dialog.Content class="max-w-lg rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Onboarding Fields — {configDrawerService?.name}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-4 py-2 max-h-[65vh] overflow-y-auto pr-1">
			<!-- Storefront Availability, Promo Badge & Compliance Flags -->
			<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/60 p-3.5 space-y-3">
				<p class="text-[11px] font-bold uppercase tracking-wide text-slate-500">
					Storefront Availability &amp; Badges ({selectedCountry?.code})
				</p>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div class="space-y-1">
						<label for="svc-avail-mode" class="block text-[11px] font-bold text-slate-700 dark:text-slate-300">
							Availability Mode
						</label>
						<select
							id="svc-avail-mode"
							bind:value={configDrawerAvailabilityMode}
							class="w-full h-8 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-semibold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						>
							<option value="live">Live (Bookable)</option>
							<option value="coming_soon">Coming Soon (Badge Only)</option>
							<option value="maintenance">Maintenance (Temporarily Paused)</option>
						</select>
					</div>
					<div class="space-y-1">
						<label for="svc-promo-badge" class="block text-[11px] font-bold text-slate-700 dark:text-slate-300">
							Promo Badge (Optional)
						</label>
						<Input
							id="svc-promo-badge"
							bind:value={configDrawerPromoBadge}
							placeholder="e.g. NEW, 24/7, 15 min"
							class="h-8 text-xs"
						/>
					</div>
				</div>
				<div class="flex flex-wrap items-center gap-4 pt-1">
					<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
						<input type="checkbox" bind:checked={configDrawerAgeRestricted} class="accent-[#5B4DFF]" />
						<span>Age 18+ Restricted</span>
					</label>
					<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
						<input type="checkbox" bind:checked={configDrawerRxRequired} class="accent-[#5B4DFF]" />
						<span>Prescription Required (Rx)</span>
					</label>
				</div>
			</div>

			<div>
				<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400 mb-2">
					Fields shown for <span class="text-slate-700 dark:text-slate-200">{configDrawerService?.name}</span> in {selectedCountry?.name} ({selectedCountry?.code})
				</p>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
					{#each fieldsForVertical(configDrawerVerticalSlug) as f (f.key)}
						<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer rounded-lg border border-slate-100 dark:border-slate-800 px-2.5 py-2 hover:bg-slate-50 dark:hover:bg-slate-800/60">
							<input
								type="checkbox"
								checked={configDrawerOnboarding[f.key] ?? false}
								onchange={(e: Event) => (configDrawerOnboarding = { ...configDrawerOnboarding, [f.key]: (e.target as HTMLInputElement).checked })}
								class="accent-[#5B4DFF]"
							/>
							<span>{f.label}</span>
						</label>
					{/each}
				</div>
			</div>

			<div class="border-t border-slate-100 dark:border-slate-800 pt-3">
				<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400 mb-2 flex items-center gap-1.5">
					<FileCheck2 class="w-3.5 h-3.5" />
					Required KYC Documents
				</p>

				{#if configDrawerKycDocs.length > 0}
					<div class="space-y-1.5 mb-2.5">
						{#each configDrawerKycDocs as doc (doc.key)}
							<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-100 dark:border-slate-800 px-2.5 py-1.5">
								<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
									<input
										type="checkbox"
										checked={doc.required}
										onchange={() => toggleKycRequired(doc.key)}
										class="accent-[#5B4DFF]"
									/>
									<span>{doc.label}</span>
									<span class="text-[10px] font-mono text-slate-400">({doc.key})</span>
									{#if !doc.required}
										<span class="text-[10px] font-bold text-slate-400">optional</span>
									{/if}
								</label>
								<button
									type="button"
									aria-label="Remove {doc.label}"
									onclick={() => removeKycDoc(doc.key)}
									class="p-1 rounded text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
								>
									<X class="w-3.5 h-3.5" />
								</button>
							</div>
						{/each}
					</div>
				{/if}

				<p class="text-[10px] font-semibold text-slate-400 mb-1.5">Quick add:</p>
				<div class="flex flex-wrap gap-1.5 mb-2.5">
					{#each KYC_DOC_PRESETS as preset (preset.key)}
						<button
							type="button"
							disabled={configDrawerKycDocs.some((d) => d.key === preset.key)}
							onclick={() => addKycPreset(preset)}
							class="text-[11px] font-bold rounded-lg border border-slate-200 dark:border-slate-700 px-2 py-1 hover:bg-slate-50 dark:hover:bg-slate-800 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
						>
							+ {preset.label}
						</button>
					{/each}
				</div>

				<div class="flex items-center gap-1.5">
					<Input bind:value={kycCustomKey} placeholder="custom_key" class="h-7 text-[11px] font-mono" />
					<Input bind:value={kycCustomLabel} placeholder="Custom Document Label" class="h-7 text-[11px]" />
					<Button type="button" variant="outline" size="sm" onclick={addCustomKycDoc} class="h-7 px-2 text-[11px] font-bold shrink-0">
						<Plus class="w-3 h-3" />
					</Button>
				</div>
			</div>

			<!-- Merchant Settings Modules -->
			<div class="border-t border-slate-100 dark:border-slate-800 pt-3">
				<p class="text-[11px] font-bold text-slate-700 dark:text-slate-200 uppercase tracking-wider mb-1">
					Merchant Settings Modules
				</p>
				<p class="text-[11px] text-slate-500 dark:text-slate-400 mb-2.5">
					Controls which service-specific sections appear in /merchant/settings for this service in {selectedCountry?.code ?? 'this country'}.
				</p>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
					{#each MERCHANT_SETTINGS_MODULES as mod (mod.key)}
						{@const checked = configDrawerSettingsModules.includes(mod.key)}
						<label
							class="flex items-start gap-2 rounded-xl border px-2.5 py-2 text-xs cursor-pointer transition-colors {checked
								? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/5 dark:bg-violet-500/10'
								: 'border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-800/60'}"
						>
							<input
								type="checkbox"
								{checked}
								onchange={() => toggleSettingsModule(mod.key)}
								class="mt-0.5 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]"
							/>
							<span class="min-w-0">
								<span class="block font-bold text-slate-800 dark:text-slate-100 leading-tight">{mod.label}</span>
								<span class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">{mod.hint}</span>
							</span>
						</label>
					{/each}
				</div>
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (configDrawerService = null)}>
				Cancel
			</Button>
			<Button size="sm" onclick={saveConfigDrawer} disabled={savingConfig} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingConfig ? 'Saving...' : 'Save'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Create / Edit Vertical Modal -->
<Dialog.Root open={verticalModalOpen} onOpenChange={(v) => (verticalModalOpen = v)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{editingVertical ? `Edit Vertical — ${editingVertical.name}` : 'Add Root Vertical'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<div>
				<label for="v-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Name *</label>
				<Input
					id="v-name"
					bind:value={vName}
					oninput={() => { if (!editingVertical) vSlug = slugify(vName); }}
					placeholder="e.g. Pet Care"
					class="text-xs"
				/>
			</div>
			<div>
				<label for="v-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Slug *</label>
				<Input id="v-slug" bind:value={vSlug} placeholder="e.g. pet_care" class="font-mono text-xs" />
			</div>
			<div>
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">Icon</span>
				<div class="grid grid-cols-6 gap-1.5 max-h-32 overflow-y-auto p-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40">
					{#each ICON_CHOICES as ic (ic.key)}
						{@const Ic = ic.icon}
						<button
							type="button"
							title={ic.label}
							onclick={() => (vIcon = ic.key)}
							class="flex flex-col items-center justify-center gap-0.5 rounded-lg p-1.5 text-[9px] font-semibold transition-colors cursor-pointer {vIcon === ic.key
								? 'bg-[#5B4DFF] text-white'
								: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700'}"
						>
							<Ic class="w-3.5 h-3.5" />
							<span class="truncate max-w-full">{ic.label}</span>
						</button>
					{/each}
				</div>
			</div>
			<div>
				<label for="v-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Sort Order</label>
				<Input id="v-sort" type="number" bind:value={vSortOrder} class="text-xs" />
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (verticalModalOpen = false)}>Cancel</Button>
			<Button size="sm" onclick={saveVertical} disabled={savingVertical} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingVertical ? 'Saving...' : editingVertical ? 'Update' : 'Create'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Create / Edit Service Modal -->
<Dialog.Root open={serviceModalOpen} onOpenChange={(v) => (serviceModalOpen = v)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{editingService ? `Edit Service — ${editingService.name}` : `Add Service under ${sVerticalName}`}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			{#if editingService}
				<div>
					<label for="s-vertical" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Parent Vertical</label>
					<select
						id="s-vertical"
						bind:value={sVerticalId}
						class="w-full h-9 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 text-xs font-medium text-slate-900 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
					>
						{#each serviceTree.filter((x) => !x.deleted_at) as v (v.id)}
							<option value={v.id}>{v.name}</option>
						{/each}
					</select>
				</div>
			{/if}
			<div>
				<label for="s-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Service Name *</label>
				<Input
					id="s-name"
					bind:value={sName}
					oninput={() => { if (!editingService) sSlug = slugify(sName); }}
					placeholder="e.g. Butcher & Meat"
					class="text-xs"
				/>
			</div>
			<div>
				<label for="s-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Slug *</label>
				<Input id="s-slug" bind:value={sSlug} placeholder="e.g. butcher_meat" class="font-mono text-xs" />
			</div>
			<div>
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">Icon</span>
				<div class="grid grid-cols-6 gap-1.5 max-h-32 overflow-y-auto p-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40">
					{#each ICON_CHOICES as ic (ic.key)}
						{@const Ic = ic.icon}
						<button
							type="button"
							title={ic.label}
							onclick={() => (sIcon = ic.key)}
							class="flex flex-col items-center justify-center gap-0.5 rounded-lg p-1.5 text-[9px] font-semibold transition-colors cursor-pointer {sIcon === ic.key
								? 'bg-[#5B4DFF] text-white'
								: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700'}"
						>
							<Ic class="w-3.5 h-3.5" />
							<span class="truncate max-w-full">{ic.label}</span>
						</button>
					{/each}
				</div>
			</div>
			<div>
				<label for="s-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Sort Order</label>
				<Input id="s-sort" type="number" bind:value={sSortOrder} class="text-xs" />
			</div>
			{#if !editingService && selectedCountry?.id}
				<label class="flex items-center gap-2 rounded-xl border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50/60 dark:bg-emerald-950/30 px-3 py-2 text-xs font-semibold text-emerald-800 dark:text-emerald-200 cursor-pointer">
					<input type="checkbox" bind:checked={sEnableInCurrentCountry} class="accent-emerald-600" />
					<span>Enable immediately in {selectedCountry.name} ({selectedCountry.code})</span>
				</label>
			{/if}
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (serviceModalOpen = false)}>Cancel</Button>
			<Button size="sm" onclick={saveService} disabled={savingService} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingService ? 'Saving...' : editingService ? 'Update' : 'Create'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Delete Confirmation Modal -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Delete {deleteTarget?.kind === 'vertical' ? 'Vertical' : 'Service'}?
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1">
				Are you sure you want to permanently delete <strong>{deleteTarget?.name}</strong>?
				{#if deleteTarget?.kind === 'vertical'}
					Verticals with child services must have their services removed first.
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-3">
			<Button variant="outline" size="sm" onclick={() => (deleteTarget = null)} disabled={deleting}>Cancel</Button>
			<Button variant="destructive" size="sm" onclick={confirmDelete} disabled={deleting}>
				{deleting ? 'Deleting...' : 'Delete'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
