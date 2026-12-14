<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import InlineEditableField from '$lib/components/shared/InlineEditableField.svelte';
	import ImageUploadField from '$lib/components/shared/ImageUploadField.svelte';
	import AddressMapPicker from '$lib/components/map/AddressMapPicker.svelte';
	import DeleteStoreModal from '../_components/DeleteStoreModal.svelte';
	import { BUSINESS_TYPES, STATUS_META } from '../_lib/constants';
	import { extractArray, getErrorMessage } from '../_lib/helpers';
	import type { AdminStoreItem, CountryOption, GlobalCategoryOption, ZoneOption } from '../_lib/types';
	import { FOOD_SERVICE_SLUGS, PHARMACY_SERVICE_SLUGS } from '$lib/config/vertical-form-schemas';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		RefreshCw,
		Store,
		Pencil,
		Power,
		Trash2,
		ExternalLink,
		MapPin,
		ShieldCheck,
		ShieldAlert,
		UserPlus,
		Sparkles,
		Clock,
		Package,
		ShoppingBag,
		Star,
		Save,
		Check,
		Banknote,
		Image as ImageIcon,
		Truck,
		Tag,
		KeyRound,
		Eye,
		EyeOff,
		X,
		Plus,
		Loader2
	} from 'lucide-svelte';

	const storeId = $derived(page.params.id ?? '');
	const canEdit = $derived(auth.hasPermission('merchants.edit'));
	const canDelete = $derived(auth.hasPermission('merchants.delete'));

	let loading = $state(true);
	let store = $state<AdminStoreItem | null>(null);
	let zones = $state<ZoneOption[]>([]);
	let countries = $state<CountryOption[]>([]);
	let globalCategories = $state<GlobalCategoryOption[]>([]);
	let cuisines = $state<GlobalCategoryOption[]>([]);
	let serviceCatalog = $state<{ slug: string; label: string }[]>(
		BUSINESS_TYPES.map((b) => ({ slug: b.value, label: b.label }))
	);

	let editMode = $state(false);
	let togglingStatus = $state(false);
	let savingToggle = $state(false);
	let justSavedToggle = $state(false);
	let savedToggleTimer: ReturnType<typeof setTimeout> | undefined;
	function markToggleSaved() {
		justSavedToggle = true;
		if (savedToggleTimer) clearTimeout(savedToggleTimer);
		savedToggleTimer = setTimeout(() => (justSavedToggle = false), 2500);
	}
	let savingLocation = $state(false);
	let showDeleteModal = $state(false);
	let deletingStore = $state(false);

	// Reset owner password modal
	let showResetPwd = $state(false);
	let newPassword = $state('');
	let showPwdText = $state(false);
	let resettingPwd = $state(false);
	let logoFailed = $state(false);

	// Assign dedicated merchant owner modal
	let showAssignOwner = $state(false);
	let assignOwnerPhone = $state('');
	let assignOwnerEmail = $state('');
	let assignOwnerPassword = $state('');
	let showAssignPwd = $state(false);
	let assigningOwner = $state(false);

	const isAdminOwner = $derived(
		store?.owner_role === 'super_admin' || store?.owner_role === 'admin'
	);

	function openAssignOwnerModal() {
		assignOwnerPhone = store?.phone || '';
		assignOwnerEmail = store?.email || '';
		assignOwnerPassword = '';
		showAssignPwd = false;
		showAssignOwner = true;
	}

	async function handleAssignMerchantOwner(e: SubmitEvent) {
		e.preventDefault();
		if (!store || assigningOwner) return;
		if (!assignOwnerPhone.trim() && !assignOwnerEmail.trim()) {
			toast.error('Enter an owner login phone or email');
			return;
		}
		if (assignOwnerPassword.trim() && assignOwnerPassword.trim().length < 6) {
			toast.error('Password must be at least 6 characters');
			return;
		}
		assigningOwner = true;
		try {
			const res = await api.post<AdminStoreItem>(`/admin/merchants/${store.id}/assign-owner`, {
				owner_name: store.owner_name || store.business_name,
				owner_phone: assignOwnerPhone.trim(),
				owner_email: assignOwnerEmail.trim(),
				owner_password: assignOwnerPassword.trim()
			});
			if (res.success) {
				if (res.data && 'business_name' in res.data) {
					store = res.data;
				} else {
					await loadAll();
				}
				toast.success('Dedicated merchant owner assigned successfully');
				showAssignOwner = false;
				assignOwnerPassword = '';
			} else {
				toast.error(res.message || 'Failed to assign merchant owner');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to assign merchant owner');
		} finally {
			assigningOwner = false;
		}
	}

	// Map state synced from store
	let mapLat = $state<number | null>(null);
	let mapLng = $state<number | null>(null);
	let mapAddress = $state('');
	let mapPostcode = $state('');
	let mapCity = $state('');
	const mapDirty = $derived(
		Boolean(store) &&
			(mapLat !== (typeof store?.latitude === 'number' && !Number.isNaN(store.latitude) ? store.latitude : null) ||
				mapLng !== (typeof store?.longitude === 'number' && !Number.isNaN(store.longitude) ? store.longitude : null) ||
				mapAddress !== (store?.full_address || '') ||
				mapPostcode !== (store?.postcode || '') ||
				mapCity !== (store?.city_name || ''))
	);

	const BUSINESS_MODEL_OPTIONS = ['B2C', 'B2B', 'C2C', 'D2C'] as const;
	const COD_STATUS_OPTIONS = [
		{ value: 'disabled', label: 'Disabled' },
		{ value: 'pending_approval', label: 'Pending Approval' },
		{ value: 'approved', label: 'Approved (Active)' },
		{ value: 'rejected', label: 'Rejected' }
	];
	const STATUS_OPTIONS = [
		{ value: 'active', label: 'Active' },
		{ value: 'pending', label: 'Pending' },
		{ value: 'suspended', label: 'Suspended' },
		{ value: 'closed', label: 'Closed' }
	];

	const zoneSelectOptions = $derived([
		{ value: '', label: 'Auto / Unassigned' },
		...zones.map((z) => ({
			value: z.id,
			label: z.city_name ? `${z.name} (${z.city_name})` : z.name
		}))
	]);

	const countrySelectOptions = $derived([
		{ value: '', label: 'Unassigned' },
		...countries.map((c) => ({
			value: c.id,
			label: `${c.name} (${c.code})`
		}))
	]);

	const storeCountryObj = $derived.by(() => {
		if (store?.country_id && countries.length > 0) {
			const found = countries.find((c) => c.id === store?.country_id);
			if (found) return found;
		}
		return {
			id: country.current.id,
			code: country.current.code,
			name: country.current.name,
			currency_symbol: country.current.currency_symbol,
			distance_unit: country.current.distance_unit,
			minor_units_per_major: country.current.config?.minor_units_per_major ?? 100
		};
	});
	const activeCurrencySymbol = $derived(
		storeCountryObj.currency_symbol || country.current.currency_symbol || '৳'
	);
	const activeCurrencyCode = $derived(
		(storeCountryObj as { currency_code?: string }).currency_code ||
			(country.current as { currency_code?: string; currency?: string }).currency_code ||
			(country.current as { currency?: string }).currency ||
			'BDT'
	);
	const primaryServiceSlugs = $derived.by(() => {
		if (!store) return [];
		if (Array.isArray(store.primary_service_ids) && store.primary_service_ids.length > 0) {
			return store.primary_service_ids;
		}
		return store.business_type ? [store.business_type] : [];
	});
	const serviceLabelBySlug = $derived.by(() => {
		const m = new Map<string, string>();
		for (const s of serviceCatalog) m.set(s.slug, s.label);
		return m;
	});
	const activeMinorFactor = $derived(storeCountryObj.minor_units_per_major || 100);
	const activeDistanceUnit = $derived(
		storeCountryObj.distance_unit === 'miles' || storeCountryObj.distance_unit === 'mi'
			? 'mi'
			: 'km'
	);

	function serviceSlugToVertical(slug: string): string {
		const s = slug.toLowerCase().trim();
		if (FOOD_SERVICE_SLUGS.has(s)) return 'food';
		if (PHARMACY_SERVICE_SLUGS.has(s)) return 'pharmacy';
		if (s === 'fashion') return 'fashion';
		if (s === 'electronics') return 'electronics';
		if (s === 'retail') return 'retail';
		return 'grocery';
	}

	function categoryMatchesVertical(cat: GlobalCategoryOption, verticalKey: string): boolean {
		const cv = (cat.vertical || '').toLowerCase().trim();
		if (!cv) return true;
		if (cv === verticalKey) return true;
		if (verticalKey === 'food' && FOOD_SERVICE_SLUGS.has(cv)) return true;
		if (
			verticalKey === 'grocery' &&
			[
				'grocery',
				'grocery_mart',
				'supermarket',
				'super_store',
				'convenience_store',
				'corner_shop',
				'pound_store',
				'retail'
			].includes(cv)
		) {
			return true;
		}
		if ((verticalKey === 'fashion' || verticalKey === 'electronics') && cv === 'retail') {
			return true;
		}
		return false;
	}

	const filteredGlobalCategories = $derived.by(() => {
		const slugs =
			Array.isArray(store?.service_ids) && store.service_ids.length > 0
				? store.service_ids
				: [store?.business_type || 'restaurant'];
		const verticals = Array.from(new Set(slugs.map(serviceSlugToVertical)));
		return globalCategories.filter((cat) =>
			verticals.some((v) => categoryMatchesVertical(cat, v))
		);
	});

	const businessTypeOptions = $derived.by(() => {
		const map = new Map<string, string>();
		for (const s of serviceCatalog) map.set(s.slug, s.label);
		if (store?.business_type && !map.has(store.business_type)) {
			map.set(store.business_type, store.business_type);
		}
		return Array.from(map.entries()).map(([value, label]) => ({ value, label }));
	});

	const isFoodStore = $derived.by(() => {
		const bt = (store?.business_type || '').toLowerCase();
		const slugs = (store?.service_ids || []).map((s) => s.toLowerCase());
		return (
			['restaurant', 'cloud_kitchen', 'bakery', 'cafe', 'home_kitchen'].includes(bt) ||
			slugs.some((s) => ['restaurant', 'cloud_kitchen', 'bakery', 'cafe', 'home_kitchen'].includes(s))
		);
	});

	const prepTimeLabel = $derived(isFoodStore ? 'Average Prep Time (min)' : 'Average Packaging Time (min)');

	function syncMapFromStore(s: AdminStoreItem) {
		mapLat = typeof s.latitude === 'number' && !Number.isNaN(s.latitude) ? s.latitude : null;
		mapLng = typeof s.longitude === 'number' && !Number.isNaN(s.longitude) ? s.longitude : null;
		mapAddress = s.full_address || '';
		mapPostcode = s.postcode || '';
		mapCity = s.city_name || '';
	}

	async function loadAll() {
		if (!storeId) return;
		loading = true;
		try {
			const [storeRes, zonesRes, treeRes, countriesRes, globalCatsRes, cuisinesRes] = await Promise.allSettled([
				api.get<AdminStoreItem>(`/admin/stores/${storeId}`),
				api.get<unknown>('/admin/zones'),
				api.get<unknown>('/admin/verticals-tree'),
				api.get<unknown>('/admin/countries'),
				api.get<unknown>('/admin/catalog/global-categories'),
				api.get<unknown>('/admin/cuisines')
			]);

			if (storeRes.status === 'fulfilled' && storeRes.value.success && storeRes.value.data) {
				store = storeRes.value.data;
				syncMapFromStore(store);
			} else {
				store = null;
			}

			if (zonesRes.status === 'fulfilled' && zonesRes.value.success) {
				zones = extractArray<ZoneOption>(zonesRes.value.data, ['zones', 'items', 'data']);
			}

			if (countriesRes.status === 'fulfilled' && countriesRes.value.success) {
				const rawCountries = extractArray<Record<string, unknown>>(countriesRes.value.data, [
					'countries',
					'items',
					'data'
				]);
				countries = rawCountries
					.filter((c) => c.is_active !== false)
					.map((c) => {
						const cfg =
							c.config && typeof c.config === 'object'
								? (c.config as Record<string, unknown>)
								: {};
						return {
							id: String(c.id ?? ''),
							code: String(c.code ?? ''),
							name: String(c.name ?? c.code ?? ''),
							currency_symbol:
								typeof c.currency_symbol === 'string' ? c.currency_symbol : undefined,
							currency_code:
								typeof c.currency_code === 'string'
									? c.currency_code
									: typeof c.currency === 'string'
										? c.currency
										: undefined,
							distance_unit: typeof c.distance_unit === 'string' ? c.distance_unit : undefined,
							minor_units_per_major:
								typeof cfg.minor_units_per_major === 'number' ? cfg.minor_units_per_major : 100
						};
					})
					.filter((c) => c.id);
			}

			if (globalCatsRes.status === 'fulfilled' && globalCatsRes.value.success) {
				globalCategories = extractArray<GlobalCategoryOption>(globalCatsRes.value.data, [
					'categories',
					'global_categories',
					'items',
					'data'
				]);
			}

			if (cuisinesRes.status === 'fulfilled' && cuisinesRes.value.success) {
				cuisines = extractArray<GlobalCategoryOption>(cuisinesRes.value.data, [
					'cuisines',
					'categories',
					'items',
					'data'
				]);
			}

			if (treeRes.status === 'fulfilled' && treeRes.value.success && treeRes.value.data) {
				const raw = treeRes.value.data as any;
				const verticals = Array.isArray(raw) ? raw : Array.isArray(raw?.verticals) ? raw.verticals : [];
				const found: { slug: string; label: string }[] = [];
				const seen = new Set<string>();
				for (const v of verticals) {
					const svcs = Array.isArray(v?.services) ? v.services : [];
					for (const s of svcs) {
						if (s?.slug && !seen.has(s.slug)) {
							seen.add(s.slug);
							found.push({ slug: s.slug, label: s.name || s.slug });
						}
					}
				}
				for (const b of BUSINESS_TYPES) {
					if (!seen.has(b.value)) {
						seen.add(b.value);
						found.push({ slug: b.value, label: b.label });
					}
				}
				if (found.length > 0) serviceCatalog = found;
			}
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to load store profile'));
		} finally {
			loading = false;
		}
	}

	/**
	 * Safely merges a partial update into the full store payload so PUT /admin/stores/{id}
	 * never clears omitted fields.
	 */
	async function saveStore(overrides: Record<string, unknown>, successMsg = 'Store updated') {
		if (!store) return;
		const fullPayload: Record<string, unknown> = {
			business_name: store.business_name,
			business_type: store.business_type || 'restaurant',
			description: store.description ?? '',
			phone: store.phone ?? '',
			email: store.email ?? '',
			owner_name: store.owner_name ?? '',
			tax_id: store.tax_id ?? '',
			drug_license_number: store.drug_license_number ?? '',
			full_address: store.full_address ?? '',
			postcode: store.postcode ?? '',
			city_name: store.city_name ?? '',
			landmark: store.landmark ?? '',
			country_id: store.country_id || null,
			zone_id: store.zone_id || null,
			latitude: store.latitude ?? null,
			longitude: store.longitude ?? null,
			commission_rate: Number(store.commission_rate ?? 0),
			prep_time_avg: Number(store.prep_time_avg ?? 20),
			free_delivery_radius: Number(store.free_delivery_radius ?? 0),
			free_delivery_min_order: Number(store.free_delivery_min_order ?? 0),
			extra_per_mile_charge: Number(store.extra_per_mile_charge ?? 0),
			max_delivery_radius: store.max_delivery_radius ?? null,
			vat_rate_override: store.vat_rate_override ?? null,
			status: store.status,
			is_verified: Boolean(store.is_verified),
			is_featured: Boolean(store.is_featured),
			is_busy: Boolean(store.is_busy),
			logo_url: store.logo_url ?? '',
			cover_image_url: store.cover_image_url ?? '',
			business_models:
				Array.isArray(store.business_models) && store.business_models.length > 0
					? store.business_models
					: ['B2C'],
			service_ids:
				Array.isArray(store.service_ids) && store.service_ids.length > 0
					? store.service_ids
					: [store.business_type || 'restaurant'],
			primary_service_ids:
				Array.isArray(store.primary_service_ids) && store.primary_service_ids.length > 0
					? store.primary_service_ids
					: [store.business_type || 'restaurant'],
			global_category_ids: Array.isArray(store.global_category_ids) ? store.global_category_ids : [],
			cod_enabled: Boolean(store.cod_enabled),
			cod_status: store.cod_status || 'disabled',
			...overrides
		};

		const res = await api.put<AdminStoreItem>(`/admin/stores/${store.id}`, fullPayload);
		if (!res.success || !res.data) {
			throw new Error(res.message || res.error || 'Failed to save changes');
		}
		store = res.data;
		logoFailed = false;
		syncMapFromStore(res.data);
		toast.success(successMsg);
	}

	async function toggleStoreStatus() {
		if (!store || !canEdit || togglingStatus) return;
		togglingStatus = true;
		const nextStatus = store.status === 'active' ? 'suspended' : 'active';
		try {
			const res = await api.put<AdminStoreItem>(`/admin/stores/${store.id}/status`, {
				status: nextStatus
			});
			if (res.success && res.data) {
				store = res.data;
				toast.success(nextStatus === 'active' ? 'Store activated' : 'Store suspended');
			} else {
				toast.error(res.message || 'Failed to update status');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to update status');
		} finally {
			togglingStatus = false;
		}
	}

	async function toggleBusinessModel(model: string) {
		if (!store || !canEdit || savingToggle) return;
		const current =
			Array.isArray(store.business_models) && store.business_models.length > 0
				? [...store.business_models]
				: ['B2C'];
		let next: string[];
		if (current.includes(model)) {
			if (current.length <= 1) {
				toast.error('At least one business model must remain selected');
				return;
			}
			next = current.filter((m) => m !== model);
		} else {
			next = [...current, model];
		}
		savingToggle = true;
		try {
			await saveStore({ business_models: next }, 'Business models updated');
			markToggleSaved();
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update business models'));
		} finally {
			savingToggle = false;
		}
	}

	async function toggleServiceSlug(slug: string) {
		if (!store || !canEdit || savingToggle) return;
		const current =
			Array.isArray(store.service_ids) && store.service_ids.length > 0
				? [...store.service_ids]
				: [store.business_type || 'restaurant'];
		let next: string[];
		if (current.includes(slug)) {
			if (current.length <= 1) {
				toast.error('A store must have at least one service');
				return;
			}
			next = current.filter((s) => s !== slug);
		} else {
			next = [...current, slug];
		}
		const currentPrimaries =
			Array.isArray(store.primary_service_ids) && store.primary_service_ids.length > 0
				? store.primary_service_ids.filter((p) => next.includes(p))
				: [store.business_type];
		const nextPrimaries = currentPrimaries.length > 0 ? currentPrimaries : [next[0]];
		const nextPrimary = nextPrimaries[0];
		savingToggle = true;
		try {
			await saveStore(
				{ service_ids: next, primary_service_ids: nextPrimaries, business_type: nextPrimary },
				'Store services updated'
			);
			markToggleSaved();
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update services'));
		} finally {
			savingToggle = false;
		}
	}

	async function togglePrimaryServiceSlug(slug: string) {
		if (!store || !canEdit || savingToggle) return;
		const svcs =
			Array.isArray(store.service_ids) && store.service_ids.length > 0
				? [...store.service_ids]
				: [store.business_type || 'restaurant'];
		if (!svcs.includes(slug)) svcs.push(slug);
		const curPrimaries =
			Array.isArray(store.primary_service_ids) && store.primary_service_ids.length > 0
				? [...store.primary_service_ids]
				: [store.business_type || svcs[0]];
		let nextPrimaries: string[];
		if (curPrimaries.includes(slug)) {
			if (curPrimaries.length <= 1) {
				toast.error('At least one primary service must remain starred');
				return;
			}
			nextPrimaries = curPrimaries.filter((s) => s !== slug);
		} else {
			nextPrimaries = [...curPrimaries, slug];
		}
		savingToggle = true;
		try {
			await saveStore(
				{ service_ids: svcs, primary_service_ids: nextPrimaries, business_type: nextPrimaries[0] },
				'Primary services updated'
			);
			markToggleSaved();
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update primary services'));
		} finally {
			savingToggle = false;
		}
	}

	async function toggleGlobalCategory(catId: string) {
		if (!store || !canEdit || savingToggle) return;
		const current = Array.isArray(store.global_category_ids) ? [...store.global_category_ids] : [];
		const next = current.includes(catId)
			? current.filter((id) => id !== catId)
			: [...current, catId];
		savingToggle = true;
		try {
			await saveStore({ global_category_ids: next }, 'Homepage categories updated');
			markToggleSaved();
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update categories'));
		} finally {
			savingToggle = false;
		}
	}

	async function handleResetOwnerPassword(e: SubmitEvent) {
		e.preventDefault();
		if (!store?.id || resettingPwd || newPassword.length < 6) {
			toast.error('Password must be at least 6 characters');
			return;
		}
		if (isAdminOwner) {
			toast.error('Assign a dedicated Merchant owner before resetting the store password');
			return;
		}
		resettingPwd = true;
		try {
			const res = await api.post(`/admin/merchants/${store.id}/reset-password`, {
				new_password: newPassword
			});
			if (res.success) {
				toast.success('Store owner password reset successfully');
				showResetPwd = false;
				newPassword = '';
			} else {
				toast.error(res.message || 'Failed to reset password');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to reset password');
		} finally {
			resettingPwd = false;
		}
	}

	async function toggleBoolFlag(field: 'is_verified' | 'is_featured' | 'is_busy', value: boolean) {
		if (!store || !canEdit || savingToggle) return;
		savingToggle = true;
		try {
			await saveStore({ [field]: value }, 'Store setting updated');
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update setting'));
		} finally {
			savingToggle = false;
		}
	}

	async function handleSaveMapLocation() {
		if (!store || !canEdit || savingLocation) return;
		savingLocation = true;
		try {
			await saveStore(
				{
					latitude: mapLat,
					longitude: mapLng,
					full_address: mapAddress,
					postcode: mapPostcode,
					city_name: mapCity
				},
				'Store location updated'
			);
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to update location'));
		} finally {
			savingLocation = false;
		}
	}

	async function confirmDeleteStore() {
		if (!store || deletingStore) return;
		deletingStore = true;
		try {
			const res = await api.delete(`/admin/stores/${store.id}`);
			if (res.success) {
				toast.success(`"${store.business_name}" deleted`);
				showDeleteModal = false;
				await goto('/admin/stores');
			} else {
				toast.error(res.message || 'Failed to delete store');
			}
		} catch (err) {
			toast.error(getErrorMessage(err, 'Failed to delete store'));
		} finally {
			deletingStore = false;
		}
	}

	onMount(() => {
		if (page.url.searchParams.get('edit') === '1' && canEdit) {
			editMode = true;
		}
		void loadAll();
	});
</script>

<svelte:head>
	<title>{store ? `${store.business_name} — Store Profile` : 'Store Profile'} | KAZI Admin</title>
</svelte:head>

<div class="w-full min-w-0 max-w-6xl mx-auto space-y-6 pb-12">
	<!-- Top Back & Refresh Bar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<a
			href="/admin/stores"
			class="inline-flex items-center gap-2 text-xs font-bold text-slate-500 hover:text-slate-900 dark:hover:text-white transition-colors"
		>
			<ArrowLeft class="w-4 h-4" />
			<span>Back to All Merchants</span>
		</a>
		<div class="flex items-center gap-2">
			{#if canEdit && store}
				<Button
					variant={editMode ? 'default' : 'outline'}
					size="sm"
					onclick={() => (editMode = !editMode)}
					class="h-8.5 px-3 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {editMode
						? 'bg-[#5B4DFF] hover:bg-[#493CE8] text-white'
						: 'border-slate-200 dark:border-slate-700'}"
				>
					<Pencil class="w-3.5 h-3.5" />
					<span>{editMode ? 'Exit Edit Mode' : 'Edit Mode'}</span>
				</Button>
			{/if}
			<Button
				variant="outline"
				size="sm"
				onclick={() => void loadAll()}
				disabled={loading}
				class="h-8.5 px-3 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>Refresh</span>
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-16 text-center text-slate-400">
			<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
			<p class="text-xs font-semibold">Loading store profile...</p>
		</div>
	{:else if !store}
		<div class="mx-auto max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center space-y-4">
			<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
				<Store class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-base font-black text-slate-900 dark:text-white">Store Not Found</h1>
				<p class="text-xs text-slate-500 mt-1">This store may have been removed or the ID is invalid.</p>
			</div>
			<a href="/admin/stores">
				<Button size="sm" class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold">
					Return to Stores
				</Button>
			</a>
		</div>
	{:else}
		{@const statusMeta = STATUS_META[store.status] ?? STATUS_META.pending}
		<!-- Hero Header Card -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs">
			{#if store.cover_image_url}
				<div class="h-28 sm:h-36 w-full bg-slate-100 dark:bg-slate-800 overflow-hidden border-b border-slate-100 dark:border-slate-800">
					<img
						src={mediaUrl(store.cover_image_url)}
						alt="{store.business_name} cover"
						class="w-full h-full object-cover"
					/>
				</div>
			{/if}
			<div class="p-5 space-y-4">
			<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
				<div class="flex items-start gap-4 min-w-0">
					{#if store.logo_url && !logoFailed}
						<img
							src={mediaUrl(store.logo_url)}
							alt={store.business_name}
							onerror={() => (logoFailed = true)}
							class="w-14 h-14 rounded-2xl object-cover border border-slate-200 dark:border-slate-700 shrink-0"
						/>
					{:else}
						<div class="w-14 h-14 rounded-2xl bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] flex items-center justify-center shrink-0">
							<Store class="w-7 h-7" />
						</div>
					{/if}
					<div class="min-w-0 space-y-1.5">
						<div class="flex flex-wrap items-center gap-2">
							<h1 class="text-xl font-black text-slate-900 dark:text-white truncate">
								{store.business_name}
							</h1>
							<Badge variant="outline" class="text-[11px] font-bold {statusMeta.badgeClass}">
								{statusMeta.label}
							</Badge>
							{#if store.is_verified}
								<Badge variant="outline" class="text-[11px] font-bold bg-sky-50 text-sky-700 border-sky-200 gap-1">
									<ShieldCheck class="w-3 h-3" />
									Verified
								</Badge>
							{/if}
							{#if store.is_featured}
								<Badge variant="outline" class="text-[11px] font-bold bg-amber-50 text-amber-700 border-amber-200 gap-1">
									<Sparkles class="w-3 h-3" />
									Featured
								</Badge>
							{/if}
						</div>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{editMode
								? 'Edit Mode is ON — click any highlighted field to edit & save instantly.'
								: 'Double-click any field (or enable Edit Mode) to update store details inline.'}
						</p>
					</div>
				</div>

				<!-- Header Actions -->
				<div class="flex flex-wrap items-center gap-2">
					<a
						href="/admin/catalog/products/create?merchant_id={store.id}"
						class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold shadow-xs transition-colors"
					>
						<Plus class="w-3.5 h-3.5" />
						<span>Add Product</span>
					</a>

					<a
						href="/restaurants/{store.id}"
						target="_blank"
						rel="noopener noreferrer"
						class="inline-flex items-center gap-1.5 h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
					>
						<ExternalLink class="w-3.5 h-3.5" />
						<span>View Storefront</span>
					</a>

					{#if canEdit && store.user_id}
						{#if isAdminOwner}
							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={openAssignOwnerModal}
								class="h-9 px-3 rounded-xl border-amber-300 bg-amber-50 text-amber-800 hover:bg-amber-100 text-xs font-bold gap-1.5 cursor-pointer"
							>
								<UserPlus class="w-3.5 h-3.5" />
								<span>Assign Merchant Owner</span>
							</Button>
						{:else}
							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={() => (showResetPwd = true)}
								class="h-9 px-3 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
							>
								<KeyRound class="w-3.5 h-3.5" />
								<span>Reset Password</span>
							</Button>
						{/if}
					{/if}

					{#if canEdit}
						<Button
							variant="outline"
							size="sm"
							disabled={togglingStatus}
							onclick={toggleStoreStatus}
							class="h-9 px-3 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {store.status === 'active'
								? 'border-amber-300 text-amber-700 bg-amber-50 hover:bg-amber-100'
								: 'border-emerald-300 text-emerald-700 bg-emerald-50 hover:bg-emerald-100'}"
						>
							<Power class="w-3.5 h-3.5" />
							<span>{store.status === 'active' ? 'Suspend' : 'Activate'}</span>
						</Button>
					{/if}

					{#if canDelete}
						<Button
							variant="outline"
							size="sm"
							onclick={() => (showDeleteModal = true)}
							class="h-9 px-3 rounded-xl border-rose-300 text-rose-700 bg-rose-50 hover:bg-rose-100 text-xs font-bold gap-1.5 cursor-pointer"
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>Delete</span>
						</Button>
					{/if}
				</div>
			</div>

			{#if store.owner_phone || store.owner_email || store.owner_role}
				<div
					class="flex flex-wrap items-center justify-between gap-2 rounded-xl border px-3.5 py-2 text-xs {isAdminOwner
						? 'border-amber-300 bg-amber-50/90 text-amber-900 dark:border-amber-700/60 dark:bg-amber-950/30 dark:text-amber-200'
						: 'border-slate-200/80 bg-slate-50/80 text-slate-700 dark:border-slate-800 dark:bg-slate-900/60 dark:text-slate-300'}"
				>
					<div class="flex flex-wrap items-center gap-2">
						{#if isAdminOwner}
							<ShieldAlert class="w-4 h-4 text-amber-600 shrink-0" />
							<span class="font-bold">Linked to Admin Account ({store.owner_role}):</span>
						{:else}
							<KeyRound class="w-3.5 h-3.5 text-slate-400 shrink-0" />
							<span class="font-bold">Portal Login:</span>
						{/if}
						<span class="font-mono font-semibold">
							{store.owner_phone || store.owner_email || '—'}
						</span>
						{#if store.owner_phone && store.owner_email}
							<span class="text-slate-400">·</span>
							<span class="font-mono text-[11px]">{store.owner_email}</span>
						{/if}
						{#if store.owner_role}
							<Badge variant="outline" class="text-[10px] font-bold uppercase">
								{store.owner_role}
							</Badge>
						{/if}
					</div>
					{#if canEdit}
						<button
							type="button"
							onclick={openAssignOwnerModal}
							class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
						>
							{isAdminOwner ? 'Assign Dedicated Merchant Owner' : 'Change Owner'}
						</button>
					{/if}
				</div>
			{/if}

			<!-- Quick Metrics & 30d SLA Strip -->
			<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<Package class="w-3.5 h-3.5" />
						<span>Products</span>
					</div>
					<p class="text-base font-black text-slate-900 dark:text-white mt-0.5">{store.product_count ?? 0}</p>
				</div>
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<ShoppingBag class="w-3.5 h-3.5" />
						<span>Orders</span>
					</div>
					<p class="text-base font-black text-slate-900 dark:text-white mt-0.5">{store.order_count ?? 0}</p>
				</div>
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<Star class="w-3.5 h-3.5 text-amber-500" />
						<span>Rating</span>
					</div>
					<p class="text-base font-black text-slate-900 dark:text-white mt-0.5">
						{(store.rating_avg ?? 0).toFixed(1)}
						<span class="text-xs font-medium text-slate-400">({store.rating_count ?? 0})</span>
					</p>
				</div>
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<Clock class="w-3.5 h-3.5" />
						<span>Commission</span>
					</div>
					<p class="text-base font-black text-slate-900 dark:text-white mt-0.5">{store.commission_rate ?? 0}%</p>
				</div>
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<Check class="w-3.5 h-3.5 text-emerald-500" />
						<span>30d Accept</span>
					</div>
					<p
						class="text-base font-black mt-0.5 {(store.acceptance_rate ?? 100) >= 90
							? 'text-emerald-600 dark:text-emerald-400'
							: (store.acceptance_rate ?? 100) >= 75
								? 'text-amber-600 dark:text-amber-400'
								: 'text-rose-600 dark:text-rose-400'}"
					>
						{(store.acceptance_rate ?? 100).toFixed(1)}%
					</p>
				</div>
				<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3.5 py-2.5">
					<div class="flex items-center gap-1.5 text-[11px] font-bold text-slate-400 uppercase">
						<ShieldCheck class="w-3.5 h-3.5 text-rose-500" />
						<span>30d Cancel</span>
					</div>
					<p
						class="text-base font-black mt-0.5 {(store.cancellation_rate ?? 0) <= 5
							? 'text-slate-900 dark:text-white'
							: (store.cancellation_rate ?? 0) <= 15
								? 'text-amber-600 dark:text-amber-400'
								: 'text-rose-600 dark:text-rose-400'}"
					>
						{(store.cancellation_rate ?? 0).toFixed(1)}%
					</p>
				</div>
			</div>

			<!-- Quick Oversight Cross-Links -->
			<div class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
				<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 mr-1">Oversight:</span>
				<a
					href="/admin/catalog/products?merchant_id={store.id}"
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-indigo-50 hover:text-[#5B4DFF] transition-colors"
				>
					Products →
				</a>
				<a
					href="/admin/orders?search={encodeURIComponent(store.business_name)}"
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-indigo-50 hover:text-[#5B4DFF] transition-colors"
				>
					Orders →
				</a>
				<a
					href="/admin/finance?search={encodeURIComponent(store.business_name)}"
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-indigo-50 hover:text-[#5B4DFF] transition-colors"
				>
					Finance &amp; Payouts →
				</a>
				<a
					href="/admin/merchant-changes?search={encodeURIComponent(store.business_name)}"
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-indigo-50 hover:text-[#5B4DFF] transition-colors"
				>
					Change Requests →
				</a>
				<a
					href="/admin/commission-rules?merchant_id={store.id}"
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-100 transition-colors"
				>
					Commission Rules →
				</a>
			</div>
			</div>
		</div>

		<!-- Main 2-Column Content Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6 min-w-0">
			<!-- Left 2 Columns -->
			<div class="lg:col-span-2 min-w-0 space-y-6">
				<!-- Store Profile & Identity -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
					<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Store class="w-4 h-4 text-[#5B4DFF]" />
						<span>Store Profile & Identity</span>
					</h2>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<InlineEditableField
							label="Store Name"
							value={store.business_name}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => {
								if (!v) throw new Error('Store name is required');
								await saveStore({ business_name: v }, 'Store name updated');
							}}
						/>
						<!-- Multi-Primary Services (synced two-way with starred Services Offered) -->
						<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 px-3 py-2 space-y-1.5">
							<div class="flex items-center justify-between gap-2">
								<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400">
									Primary Services / Business Types
								</span>
								<span class="text-[10px] text-slate-400">
									{primaryServiceSlugs.length} primary
								</span>
							</div>
							<div class="flex flex-wrap gap-1.5">
								{#each primaryServiceSlugs as slug (slug)}
									<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-50 dark:bg-amber-950/50 border border-amber-200/80 dark:border-amber-800 text-amber-800 dark:text-amber-200 text-xs font-bold">
										<Star class="w-3 h-3 fill-amber-400 text-amber-500 shrink-0" />
										<span>{serviceLabelBySlug.get(slug) || slug}</span>
										{#if canEdit && primaryServiceSlugs.length > 1}
											<button
												type="button"
												disabled={savingToggle}
												onclick={() => void togglePrimaryServiceSlug(slug)}
												title="Remove from primary services"
												aria-label="Remove {serviceLabelBySlug.get(slug) || slug} from primary"
												class="ml-0.5 text-amber-600/70 hover:text-amber-900 dark:hover:text-amber-100 cursor-pointer"
											>
												<X class="w-3 h-3" />
											</button>
										{/if}
									</span>
								{/each}
								{#if canEdit}
									{@const addablePrimaries = serviceCatalog.filter((s) => !primaryServiceSlugs.includes(s.slug))}
									{#if addablePrimaries.length > 0}
										<Select.Root
											type="single"
											disabled={savingToggle}
											value=""
											onValueChange={(v) => {
												if (v) void togglePrimaryServiceSlug(v);
											}}
										>
											<Select.Trigger
												size="sm"
												aria-label="Add primary service"
												class="h-7 rounded-lg border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-[11px] font-semibold text-slate-600 dark:text-slate-300 hover:border-[#5B4DFF] hover:text-[#5B4DFF] cursor-pointer"
											>
												<span>+ Add primary...</span>
											</Select.Trigger>
											<Select.Content class="rounded-xl border-slate-200 dark:border-slate-700 p-1">
												{#each addablePrimaries as opt (opt.slug)}
													<Select.Item value={opt.slug} label={opt.label} class="rounded-lg text-xs font-semibold">
														{opt.label}
													</Select.Item>
												{/each}
											</Select.Content>
										</Select.Root>
									{/if}
								{/if}
							</div>
						</div>
						<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 px-3 py-2 flex items-center justify-between gap-2">
							<div>
								<span class="block text-[10px] font-bold uppercase tracking-wider text-slate-400">
									Store Currency
								</span>
								<span class="text-xs font-extrabold text-slate-900 dark:text-white font-mono">
									{activeCurrencyCode} ({activeCurrencySymbol})
								</span>
							</div>
							<Badge variant="outline" class="text-[10px] font-bold border-emerald-200 bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-800">
								{storeCountryObj.code || country.current.code}
							</Badge>
						</div>
						<InlineEditableField
							label="Owner Name"
							value={store.owner_name}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ owner_name: v }, 'Owner name updated')}
						/>
						<InlineEditableField
							label="Status"
							type="select"
							value={store.status}
							options={STATUS_OPTIONS}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ status: v }, 'Status updated')}
						/>
						<InlineEditableField
							label="Tax / VAT ID"
							value={store.tax_id}
							mono={true}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ tax_id: v }, 'Tax ID updated')}
						/>
						<InlineEditableField
							label="Drug License Number"
							value={store.drug_license_number}
							mono={true}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ drug_license_number: v }, 'Drug license updated')}
						/>
						<div class="sm:col-span-2">
							<InlineEditableField
								label="Description"
								type="textarea"
								value={store.description}
								{editMode}
								disabled={!canEdit}
								onSave={async (v) => saveStore({ description: v }, 'Description updated')}
							/>
						</div>
					</div>
				</section>

				<!-- Business Models & Services Offered -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5">
					<div class="space-y-2.5">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-sm font-black text-slate-900 dark:text-white">Business Models</h2>
							{#if savingToggle}
								<span class="inline-flex items-center gap-1 text-[11px] font-bold text-indigo-600 dark:text-indigo-400">
									<Loader2 class="w-3 h-3 animate-spin" />
									Saving...
								</span>
							{:else if justSavedToggle}
								<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
									<Check class="w-3 h-3" />
									Saved
								</span>
							{:else}
								<span class="text-[11px] font-medium text-slate-400">Auto-saves on click</span>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2">
							{#each BUSINESS_MODEL_OPTIONS as model (model)}
								{@const active = (store.business_models ?? ['B2C']).includes(model)}
								<button
									type="button"
									disabled={!canEdit || savingToggle}
									onclick={() => void toggleBusinessModel(model)}
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold border transition-colors cursor-pointer disabled:opacity-60 {active
										? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
										: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
								>
									{#if active}
										<Check class="w-3.5 h-3.5" />
									{/if}
									<span>{model}</span>
								</button>
							{/each}
						</div>
					</div>

					<div class="space-y-2.5 pt-3 border-t border-slate-100 dark:border-slate-800">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h2 class="text-sm font-black text-slate-900 dark:text-white">Services Offered</h2>
							<span class="text-[11px] text-slate-400">Star multiple services to mark as Primary</span>
						</div>
						<div class="flex flex-wrap gap-2">
							{#each serviceCatalog as svc (svc.slug)}
								{@const active = (store.service_ids ?? [store.business_type]).includes(svc.slug)}
								{@const isPrimary = (store.primary_service_ids?.length ? store.primary_service_ids : [store.business_type]).includes(svc.slug)}
								<div
									class="inline-flex items-center rounded-xl border transition-colors {active
										? 'bg-emerald-600 text-white border-emerald-600'
										: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-emerald-400'}"
								>
									<button
										type="button"
										disabled={!canEdit || savingToggle}
										onclick={() => void toggleServiceSlug(svc.slug)}
										class="inline-flex items-center gap-1.5 pl-3 pr-2 py-1.5 text-xs font-bold cursor-pointer disabled:opacity-60"
									>
										{#if active}
											<Check class="w-3.5 h-3.5" />
										{/if}
										<span>{svc.label}</span>
									</button>
									{#if active}
										<button
											type="button"
											disabled={!canEdit || savingToggle}
											onclick={() => void togglePrimaryServiceSlug(svc.slug)}
											title={isPrimary ? 'Primary service (click to unstar)' : 'Mark as Primary service'}
											aria-label="Toggle {svc.label} primary"
											class="pr-2.5 pl-1 py-1.5 cursor-pointer disabled:opacity-60 transition-transform hover:scale-110"
										>
											<Star class="w-3.5 h-3.5 {isPrimary ? 'fill-amber-300 text-amber-300' : 'text-white/60 hover:text-amber-200'}" />
										</button>
									{/if}
								</div>
							{/each}
						</div>
					</div>

					<!-- Homepage Global Categories -->
					<div class="space-y-2.5 pt-3 border-t border-slate-100 dark:border-slate-800">
						<div class="flex items-center justify-between gap-2">
							<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-1.5">
								<Tag class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>Homepage Global Categories</span>
							</h2>
							<span class="text-[11px] text-slate-400">
								{(store.global_category_ids ?? []).length} selected
							</span>
						</div>
						{#if filteredGlobalCategories.length > 0}
							<div class="flex flex-wrap gap-2">
								{#each filteredGlobalCategories as cat (cat.id)}
									{@const active = (store.global_category_ids ?? []).includes(cat.id)}
									<button
										type="button"
										disabled={!canEdit || savingToggle}
										onclick={() => void toggleGlobalCategory(cat.id)}
										class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold border transition-colors cursor-pointer disabled:opacity-60 {active
											? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
											: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
									>
										{#if active}
											<Check class="w-3.5 h-3.5" />
										{/if}
										<span>{cat.name || cat.name_bn}</span>
									</button>
								{/each}
							</div>
						{:else}
							<p class="text-xs text-slate-400 italic">
								No global categories matched for the selected store services.
							</p>
						{/if}
					</div>

					<!-- Cuisines (Food Stores Only) -->
					{#if isFoodStore && cuisines.length > 0}
						{@const selectedCuisineCount = cuisines.filter((c) => (store?.global_category_ids ?? []).includes(c.id)).length}
						<div class="space-y-2.5 pt-3 border-t border-slate-100 dark:border-slate-800">
							<div class="flex items-center justify-between gap-2">
								<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-1.5">
									<Tag class="w-3.5 h-3.5 text-emerald-600" />
									<span>Cuisines</span>
								</h2>
								<span class="text-[11px] font-semibold {selectedCuisineCount > 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-slate-400'}">
									{selectedCuisineCount} selected
								</span>
							</div>
							<div class="flex flex-wrap gap-2">
								{#each cuisines as cui (cui.id)}
									{@const active = (store.global_category_ids ?? []).includes(cui.id)}
									<button
										type="button"
										disabled={!canEdit || savingToggle}
										onclick={() => void toggleGlobalCategory(cui.id)}
										class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer disabled:opacity-60 {active
											? 'bg-emerald-600 text-white border-emerald-600 shadow-xs ring-2 ring-emerald-500/20'
											: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-emerald-500/50'}"
									>
										{#if active}
											<Check class="w-3.5 h-3.5 shrink-0" />
										{/if}
										<span>{cui.name || cui.name_bn}</span>
									</button>
								{/each}
							</div>
						</div>
					{/if}
				</section>

				<!-- Contact, Address, Landmark & Live Map -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
					<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<MapPin class="w-4 h-4 text-[#5B4DFF]" />
						<span>Contact, Address & Location</span>
					</h2>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<InlineEditableField
							label="Phone"
							type="tel"
							value={store.phone}
							mono={true}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ phone: v }, 'Phone updated')}
						/>
						<InlineEditableField
							label="Email"
							type="email"
							value={store.email}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ email: v }, 'Email updated')}
						/>
						{#if countries.length > 0}
							<InlineEditableField
								label="Country"
								type="select"
								value={store.country_id || ''}
								options={countrySelectOptions}
								{editMode}
								disabled={!canEdit}
								onSave={async (v) => saveStore({ country_id: v || null }, 'Country updated')}
							/>
						{/if}
						<InlineEditableField
							label="Service Zone"
							type="select"
							value={store.zone_id || ''}
							options={zoneSelectOptions}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ zone_id: v || null }, 'Service zone updated')}
						/>
						<InlineEditableField
							label="City"
							value={store.city_name}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ city_name: v }, 'City updated')}
						/>
						<InlineEditableField
							label="Postcode"
							value={store.postcode}
							mono={true}
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ postcode: v.toUpperCase() }, 'Postcode updated')}
						/>
						<InlineEditableField
							label="Landmark"
							value={store.landmark}
							placeholder="Nearby mosque, gate, or road..."
							{editMode}
							disabled={!canEdit}
							onSave={async (v) => saveStore({ landmark: v }, 'Landmark updated')}
						/>
						<div class="sm:col-span-2">
							<InlineEditableField
								label="Full Address"
								type="address"
								value={store.full_address}
								{editMode}
								disabled={!canEdit}
								onSelectPlace={async (p) =>
									saveStore(
										{
											full_address: p.display_name,
											...(p.city ? { city_name: p.city } : {}),
											...(p.postcode ? { postcode: p.postcode.toUpperCase() } : {}),
											latitude: p.lat,
											longitude: p.lng
										},
										'Address & Location updated'
									)}
								onSave={async (v) => saveStore({ full_address: v }, 'Address updated')}
							/>
						</div>
					</div>

					<!-- Inline AddressMapPicker -->
					<div class="pt-3 border-t border-slate-100 dark:border-slate-800 space-y-3">
						<div class="flex items-center justify-between gap-2">
							<span class="text-xs font-bold text-slate-600 dark:text-slate-300">
								Store Pin Coordinates
								{#if mapLat !== null && mapLng !== null}
									<span class="font-mono text-[11px] text-slate-400 ml-1.5">
										({mapLat.toFixed(5)}, {mapLng.toFixed(5)})
									</span>
								{/if}
							</span>
							{#if canEdit && mapDirty}
								<Button
									size="sm"
									disabled={savingLocation}
									onclick={handleSaveMapLocation}
									class="h-8 px-3 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer"
								>
									<Save class="w-3.5 h-3.5" />
									<span>{savingLocation ? 'Saving...' : 'Save Pin Location'}</span>
								</Button>
							{/if}
						</div>

						<AddressMapPicker
							countryCode={storeCountryObj.code || country.code || 'BD'}
							bind:lat={mapLat}
							bind:lng={mapLng}
							bind:address={mapAddress}
							bind:postcode={mapPostcode}
							bind:city={mapCity}
						/>
					</div>
				</section>
			</div>

			<!-- Right Sidebar Column -->
			<div class="min-w-0 space-y-6">
				<!-- Pricing, Commission, Prep Time & COD -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3.5">
					<div class="flex items-center justify-between gap-2">
						<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
							<Banknote class="w-4 h-4 text-[#5B4DFF]" />
							<span>Operations, Pricing & COD</span>
						</h2>
						<a
							href="/admin/commission-rules?merchant_id={store.id}"
							class="text-[11px] font-bold text-[#5B4DFF] hover:underline shrink-0"
						>
							Commission Rules →
						</a>
					</div>

					<InlineEditableField
						label="Commission Rate (%)"
						type="number"
						value={store.commission_rate}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const n = Number(v);
							if (Number.isNaN(n) || n < 0 || n > 100) throw new Error('Enter a value between 0 and 100');
							await saveStore({ commission_rate: n }, 'Commission rate updated');
						}}
					/>

					<InlineEditableField
						label={prepTimeLabel}
						type="number"
						value={store.prep_time_avg}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const n = Math.max(0, Math.round(Number(v)));
							if (Number.isNaN(n)) throw new Error('Enter valid minutes');
							await saveStore({ prep_time_avg: n }, 'Preparation time updated');
						}}
					/>

					<InlineEditableField
						label="VAT Rate Override (% — empty to inherit)"
						type="number"
						value={store.vat_rate_override ?? ''}
						placeholder="Inherit country VAT"
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const parsed = v.trim() === '' ? null : Number(v);
							if (parsed !== null && (Number.isNaN(parsed) || parsed < 0 || parsed > 100)) {
								throw new Error('VAT must be 0–100 or empty');
							}
							await saveStore({ vat_rate_override: parsed }, 'VAT override updated');
						}}
					/>

					<InlineEditableField
						label="Cash on Delivery (COD) Approval"
						type="select"
						value={store.cod_status || (store.cod_enabled ? 'approved' : 'disabled')}
						options={COD_STATUS_OPTIONS}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) =>
							saveStore({ cod_status: v, cod_enabled: v === 'approved' }, 'COD approval status updated')
						}
					/>
				</section>

				<!-- Delivery & Radius Pricing -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3.5">
					<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Truck class="w-4 h-4 text-[#5B4DFF]" />
						<span>Delivery & Radius Pricing</span>
					</h2>

					<InlineEditableField
						label="Free Delivery Radius ({activeDistanceUnit})"
						type="number"
						value={store.free_delivery_radius ?? 0}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const n = Number(v);
							if (Number.isNaN(n) || n < 0) throw new Error('Enter a valid non-negative distance');
							await saveStore({ free_delivery_radius: n }, 'Free delivery radius updated');
						}}
					/>

					<InlineEditableField
						label="Free Delivery Min Order ({activeCurrencySymbol})"
						type="number"
						value={((store.free_delivery_min_order ?? 0) / activeMinorFactor).toFixed(2)}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const n = Number(v);
							if (Number.isNaN(n) || n < 0) throw new Error('Enter a valid amount');
							await saveStore(
								{ free_delivery_min_order: Math.round(n * activeMinorFactor) },
								'Free delivery min order updated'
							);
						}}
					/>

					<InlineEditableField
						label="Extra Charge per {activeDistanceUnit} ({activeCurrencySymbol})"
						type="number"
						value={((store.extra_per_mile_charge ?? 0) / activeMinorFactor).toFixed(2)}
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const n = Number(v);
							if (Number.isNaN(n) || n < 0) throw new Error('Enter a valid amount');
							await saveStore(
								{ extra_per_mile_charge: Math.round(n * activeMinorFactor) },
								'Extra per-unit delivery charge updated'
							);
						}}
					/>

					<InlineEditableField
						label="Max Delivery Radius ({activeDistanceUnit} — empty for unlimited)"
						type="number"
						value={store.max_delivery_radius ?? ''}
						placeholder="Unlimited"
						{editMode}
						disabled={!canEdit}
						onSave={async (v) => {
							const parsed = v.trim() === '' ? null : Number(v);
							if (parsed !== null && (Number.isNaN(parsed) || parsed <= 0)) {
								throw new Error('Enter a positive distance or leave blank');
							}
							await saveStore({ max_delivery_radius: parsed }, 'Max delivery radius updated');
						}}
					/>
				</section>

				<!-- Visibility & Badges -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Visibility & Badges</h2>

					<div class="space-y-3">
						<div class="flex items-center justify-between gap-3">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Verified Badge</p>
								<p class="text-[11px] text-slate-500">Show verified trust badge on storefront</p>
							</div>
							<Switch
								checked={store.is_verified}
								disabled={!canEdit || savingToggle}
								onCheckedChange={(v) => void toggleBoolFlag('is_verified', v)}
							/>
						</div>

						<div class="flex items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Homepage Featured</p>
								<p class="text-[11px] text-slate-500">Highlight store in top discovery listings</p>
							</div>
							<Switch
								checked={store.is_featured}
								disabled={!canEdit || savingToggle}
								onCheckedChange={(v) => void toggleBoolFlag('is_featured', v)}
							/>
						</div>

						<div class="flex items-center justify-between gap-3 pt-2 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Busy Mode</p>
								<p class="text-[11px] text-slate-500">Temporarily signal high order volume</p>
							</div>
							<Switch
								checked={store.is_busy}
								disabled={!canEdit || savingToggle}
								onCheckedChange={(v) => void toggleBoolFlag('is_busy', v)}
							/>
						</div>
					</div>
				</section>

				<!-- Store Media (Logo & Cover) -->
				<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
					<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<ImageIcon class="w-4 h-4 text-[#5B4DFF]" />
						<span>Store Media</span>
					</h2>

					<div class="space-y-4">
						<ImageUploadField
							label="Store Logo"
							value={store.logo_url ?? ''}
							folder="stores"
							aspect="square"
							disabled={!canEdit}
							hint="Recommended: 512×512px square (PNG/JPG/WebP, max 2MB)"
							onUploaded={async (url) => saveStore({ logo_url: url }, url ? 'Store logo updated' : 'Store logo removed')}
						/>

						<ImageUploadField
							label="Cover / Banner Image"
							value={store.cover_image_url ?? ''}
							folder="stores"
							aspect="banner"
							disabled={!canEdit}
							hint="Recommended: 1200×400px landscape (PNG/JPG/WebP)"
							onUploaded={async (url) => saveStore({ cover_image_url: url }, url ? 'Cover image updated' : 'Cover image removed')}
						/>
					</div>
				</section>
			</div>
		</div>
	{/if}
</div>

<DeleteStoreModal
	deleteTarget={showDeleteModal ? store : null}
	{deletingStore}
	closeDeleteModal={() => (showDeleteModal = false)}
	{confirmDeleteStore}
/>

{#if showResetPwd}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
		<form
			onsubmit={handleResetOwnerPassword}
			class="w-full max-w-sm rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xl"
		>
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Reset Store Owner Password</h3>
				<button
					type="button"
					onclick={() => (showResetPwd = false)}
					class="text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-950/60 p-3 text-xs space-y-1">
				<div class="flex items-center justify-between gap-2">
					<span class="text-slate-500 font-semibold">Merchant Login</span>
					{#if store?.owner_role}
						<Badge variant="outline" class="text-[10px] font-bold uppercase">{store.owner_role}</Badge>
					{/if}
				</div>
				<div class="font-mono font-bold text-slate-900 dark:text-white">
					{store?.owner_phone || store?.owner_email || '—'}
				</div>
				{#if store?.owner_phone && store?.owner_email}
					<div class="font-mono text-[11px] text-slate-500">{store.owner_email}</div>
				{/if}
			</div>
			{#if isAdminOwner}
				<div class="rounded-xl border border-amber-300 bg-amber-50 p-3 text-xs text-amber-900 space-y-2">
					<p class="font-bold">Cannot reset an Admin account from here.</p>
					<p>Assign a dedicated Merchant owner user first so this store has its own login.</p>
					<Button
						type="button"
						size="sm"
						onclick={() => { showResetPwd = false; openAssignOwnerModal(); }}
						class="bg-amber-600 hover:bg-amber-700 text-white text-xs"
					>
						Assign Merchant Owner
					</Button>
				</div>
			{:else}
				<div class="relative">
					<Input
						type={showPwdText ? 'text' : 'password'}
						bind:value={newPassword}
						placeholder="New password (min 6 chars)"
						class="pr-10"
						required
					/>
					<button
						type="button"
						onclick={() => (showPwdText = !showPwdText)}
						class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer"
					>
						{#if showPwdText}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
					</button>
				</div>
				<div class="flex justify-end gap-2">
					<Button type="button" variant="outline" size="sm" onclick={() => (showResetPwd = false)}>
						Cancel
					</Button>
					<Button type="submit" size="sm" disabled={resettingPwd} class="bg-[#5B4DFF] text-white">
						{resettingPwd ? 'Saving...' : 'Reset Password'}
					</Button>
				</div>
			{/if}
		</form>
	</div>
{/if}

{#if showAssignOwner}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
		<form
			onsubmit={handleAssignMerchantOwner}
			class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xl"
		>
			<div class="flex items-center justify-between">
				<div>
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Assign Dedicated Merchant Owner</h3>
					<p class="text-[11px] text-slate-500">Create a new merchant login or link an existing non-admin user</p>
				</div>
				<button
					type="button"
					onclick={() => (showAssignOwner = false)}
					class="text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="space-y-3">
				<div class="space-y-1">
					<label for="assign-owner-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Owner Login Phone
					</label>
					<Input
						id="assign-owner-phone"
						type="tel"
						bind:value={assignOwnerPhone}
						placeholder={getCountryPlaceholders(countries.find((c) => c.id === store?.country_id)?.code || country.code, country.current).phone}
					/>
				</div>
				<div class="space-y-1">
					<label for="assign-owner-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Owner Login Email (optional)
					</label>
					<Input
						id="assign-owner-email"
						type="email"
						bind:value={assignOwnerEmail}
						placeholder="owner@store.com"
					/>
				</div>
				<div class="space-y-1">
					<label for="assign-owner-pwd" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Initial Password (min 6 chars for new user)
					</label>
					<div class="relative">
						<Input
							id="assign-owner-pwd"
							type={showAssignPwd ? 'text' : 'password'}
							bind:value={assignOwnerPassword}
							placeholder="Leave blank to link an existing merchant user"
							class="pr-10"
						/>
						<button
							type="button"
							onclick={() => (showAssignPwd = !showAssignPwd)}
							class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer"
						>
							{#if showAssignPwd}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
						</button>
					</div>
				</div>
			</div>

			<div class="flex justify-end gap-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (showAssignOwner = false)}>
					Cancel
				</Button>
				<Button type="submit" size="sm" disabled={assigningOwner} class="bg-[#5B4DFF] text-white">
					{assigningOwner ? 'Assigning...' : 'Assign Owner'}
				</Button>
			</div>
		</form>
	</div>
{/if}
