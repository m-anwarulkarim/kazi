<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatDistanceLabel } from '$lib/utils/delivery-eta';
	import { mediaUrl } from '$lib/utils/media-url';
	import { merchantBannerUrl, merchantLogoUrl } from '$lib/utils/brand-media';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import SmartProductImage from '$lib/components/shared/SmartProductImage.svelte';
	import ScopedCatalogue from '$lib/components/home/scoped-catalogue.svelte';
	import OutOfZoneState from '$lib/components/shared/OutOfZoneState.svelte';
	import PromoClaimStrip from '$lib/components/shared/PromoClaimStrip.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Zap,
		ShoppingBag,
		Clock,
		Star,
		Upload,
		Search,
		Store,
		CheckCircle2,
		MapPin,
		Pill,
		Package,
		ArrowRight,
		Lock,
		ShieldCheck,
		Truck,
		X
	} from 'lucide-svelte';
	import SearchField from '$lib/components/shared/search-field.svelte';
	import VerticalAiHero, { type VerticalPromptPill } from '$lib/components/shared/VerticalAiHero.svelte';
	import DynamicCatalogFilterButton, {
		type CatalogFilterItem
	} from '$lib/components/shared/DynamicCatalogFilterButton.svelte';

	interface CategoryOption {
		key: string;
		en: string;
		bn: string;
	}

	let {
		vertical,
		title,
		titleBn = '',
		subtitle,
		subtitleBn = '',
		badgeText,
		badgeTextBn = '',
		accent = 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
		allowPrescription = false,
		categories = [] as Array<string | CategoryOption>,
		initialCategory = 'all'
	}: {
		vertical: 'turbo_mart' | 'grocery' | 'pharmacy' | 'retail' | string;
		title: string;
		titleBn?: string;
		subtitle: string;
		subtitleBn?: string;
		badgeText: string;
		badgeTextBn?: string;
		accent?: string;
		allowPrescription?: boolean;
		categories?: Array<string | CategoryOption>;
		initialCategory?: string;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let displayTitle = $derived(isBn && titleBn ? titleBn : title);
	let displaySubtitle = $derived(isBn && subtitleBn ? subtitleBn : subtitle);
	let displayBadge = $derived(isBn && badgeTextBn ? badgeTextBn : badgeText);
	/** the business type this page's catalogue is filtered to (turbo mart sells the grocery_mart type) */
	let catalogueType = $derived(vertical === 'turbo_mart' ? 'grocery_mart' : vertical);
	let filterVertical = $derived(vertical === 'turbo_mart' ? 'grocery' : vertical);

	let stores = $state<any[]>([]);
	let activeCatalogFilters = $state<string[]>([]);
	let activeCatalogFilterItems = $state<CatalogFilterItem[]>([]);
	let filterOpenNow = $state(false);
	let filterFreeDelivery = $state(false);
	let filterTopRated = $state(false);
	let hasActiveStoreFilters = $derived(
		activeCatalogFilters.length > 0 || filterOpenNow || filterFreeDelivery || filterTopRated
	);
	let loading = $state(true);
	let loadingProducts = $state(false);
	let query = $state('');
	let selectedCat = $state(initialCategory);
	let uploadingRx = $state(false);
	let scanningRx = $state(false);
	let rxUrl = $state('');
	let rxDigitalText = $state('');
	let rxOrderOpen = $state(false);
	let rxOrderStoreId = $state('');
	let rxOrderAddress = $state('');
	let rxOrderNotes = $state('');
	let rxGuestName = $state('');
	let rxGuestPhone = $state('');
	let submittingRxOrder = $state(false);
	let brokenImages = $state<Record<string, boolean>>({});
	let visibilityRules = $state<Array<{ vertical: string; country: string; enabled: boolean }>>([]);
	let verticalPausedInCountry = $derived.by(() => {
		const code = (country.code || 'BD').toUpperCase();
		const match = visibilityRules.find(
			(r) => r.vertical === vertical && (r.country === code || r.country === 'ALL')
		);
		return Boolean(match && match.enabled === false);
	});

	interface PharmacyProduct {
		id: string;
		name: string;
		description: string;
		price: number;
		imageUrl: string;
		categoryName: string;
		categorySlug: string;
		storeId: string;
		storeSlug: string;
		storeName: string;
		isAvailable: boolean;
		dietaryTags?: string[];
	}

	let pharmacyProducts = $state<PharmacyProduct[]>([]);

	let normalizedCats = $derived<CategoryOption[]>(
		categories.map((c) =>
			typeof c === 'string' ? { key: c.toLowerCase(), en: c, bn: c } : c
		)
	);

	let displayCats = $derived.by<CategoryOption[]>(() => {
		if (vertical !== 'pharmacy' || pharmacyProducts.length === 0) {
			return normalizedCats;
		}
		const merged = [...normalizedCats];
		const seen = new Set(
			merged.flatMap((c) => [c.key.toLowerCase(), c.en.toLowerCase()])
		);
		for (const p of pharmacyProducts) {
			const catKey = (p.categorySlug || p.categoryName).toLowerCase();
			const catNameLower = p.categoryName.toLowerCase();
			if (catKey && !seen.has(catKey) && !seen.has(catNameLower)) {
				seen.add(catKey);
				seen.add(catNameLower);
				merged.push({ key: catKey, en: p.categoryName, bn: p.categoryName });
			}
		}
		return merged;
	});

	let filteredPharmacyProducts = $derived.by(() => {
		let out = pharmacyProducts.filter((p) => {
			const catLower = selectedCat.toLowerCase();
			const matchCat =
				catLower === 'all' ||
				p.categorySlug === catLower ||
				p.categoryName.toLowerCase() === catLower ||
				p.categoryName.toLowerCase().includes(catLower) ||
				p.name.toLowerCase().includes(catLower);
			const q = query.trim().toLowerCase();
			const matchQ =
				!q ||
				p.name.toLowerCase().includes(q) ||
				p.description.toLowerCase().includes(q) ||
				p.storeName.toLowerCase().includes(q) ||
				p.categoryName.toLowerCase().includes(q);
			return matchCat && matchQ;
		});

		if (activeCatalogFilterItems.length > 0) {
			const tags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'dietary' || f.filter_type === 'attribute')
				.map((f) => f.tag_value.toLowerCase());
			if (tags.length > 0) {
				out = out.filter((p) => {
					const hay = `${p.name} ${p.description} ${p.categoryName} ${p.storeName} ${(p.dietaryTags || []).join(' ')}`.toLowerCase();
					return tags.some((tg) => hay.includes(tg.replace(/_/g, ' ')) || hay.includes(tg));
				});
			}
			const sortTags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'sort')
				.map((f) => f.tag_value.toLowerCase());
			if (sortTags.some((s) => s.includes('price_asc') || s.includes('low'))) {
				out = [...out].sort((a, b) => a.price - b.price);
			} else if (sortTags.some((s) => s.includes('price_desc') || s.includes('high'))) {
				out = [...out].sort((a, b) => b.price - a.price);
			}
		}

		return out;
	});

	let filteredStores = $derived.by(() => {
		let out = [...stores];
		if (filterOpenNow) {
			out = out.filter((st) => st.is_open !== false && !st.is_paused);
		}
		if (filterFreeDelivery) {
			out = out.filter(
				(st) => st.delivery_fee === 0 || (st.free_delivery_radius != null && Number(st.free_delivery_radius) > 0)
			);
		}
		if (filterTopRated) {
			out = out.filter((st) => (Number(st.rating_avg) || 0) >= 4);
		}
		if (activeCatalogFilterItems.length > 0) {
			const tags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'dietary' || f.filter_type === 'attribute')
				.map((f) => f.tag_value.toLowerCase());
			if (tags.length > 0) {
				out = out.filter((st) => {
					const rawTags = [
						...(Array.isArray(st.tags) ? st.tags : []),
						...(Array.isArray(st.dietary_tags) ? st.dietary_tags : []),
						...(Array.isArray(st.cuisines) ? st.cuisines : [])
					].join(' ');
					const hay = `${st.business_name || ''} ${st.name || ''} ${st.description || ''} ${st.business_type || ''} ${rawTags}`.toLowerCase();
					return tags.some((tg) => hay.includes(tg.replace(/_/g, ' ')) || hay.includes(tg));
				});
			}
			const sortTags = activeCatalogFilterItems
				.filter((f) => f.filter_type === 'sort')
				.map((f) => f.tag_value.toLowerCase());
			if (sortTags.some((s) => s.includes('rating') || s.includes('top'))) {
				out.sort((a, b) => (Number(b.rating_avg) || 0) - (Number(a.rating_avg) || 0));
			} else if (sortTags.some((s) => s.includes('popular') || s.includes('trending'))) {
				out.sort(
					(a, b) =>
						(Number(b.total_orders || b.order_count || b.rating_count || b.rating_avg) || 0) -
						(Number(a.total_orders || a.order_count || a.rating_count || a.rating_avg) || 0)
				);
			} else if (sortTags.some((s) => s.includes('fast') || s.includes('delivery') || s.includes('prep'))) {
				out.sort((a, b) => (Number(a.prep_time_avg) || 99) - (Number(b.prep_time_avg) || 99));
			} else if (sortTags.some((s) => s.includes('near') || s.includes('distance'))) {
				out.sort((a, b) => (Number(a.distance_km) || 999) - (Number(b.distance_km) || 999));
			}
		}
		return out;
	});

	let lastCoords = '';

	async function loadPharmacyProducts(loadedStores: any[]) {
		if (vertical !== 'pharmacy' || loadedStores.length === 0) {
			pharmacyProducts = [];
			return;
		}
		loadingProducts = true;
		try {
			const targetStores = loadedStores.slice(0, 8);
			const results = await Promise.allSettled(
				targetStores.map(async (st) => {
					const res = await api.get<any[]>(`/restaurants/${st.id}/menu`);
					return { store: st, categories: res.success && Array.isArray(res.data) ? res.data : [] };
				})
			);
			const collected: PharmacyProduct[] = [];
			const seenIds = new Set<string>();
			for (const r of results) {
				if (r.status !== 'fulfilled') continue;
				const { store, categories: cats } = r.value;
				const storeName = store.business_name || store.name || displayTitle;
				const storeSlug = store.slug || store.id;
				for (const cat of cats) {
					const prods = Array.isArray(cat.products)
						? cat.products
						: Array.isArray(cat.items)
							? cat.items
							: [];
					const catName = cat.name || (t('medicine'));
					const catSlug = (cat.slug || catName).toLowerCase();
					for (const p of prods) {
						if (!p?.id || seenIds.has(p.id)) continue;
						seenIds.add(p.id);
						const rawImg = p.image_url || p.image_urls?.[0] || '';
						collected.push({
							id: p.id,
							name: p.name || '',
							description: p.description || '',
							price: Math.round((p.price || 0) / 100),
							imageUrl: mediaUrl(rawImg),
							categoryName: catName,
							categorySlug: catSlug,
							storeId: store.id,
							storeSlug,
							storeName,
							isAvailable: p.is_available !== false,
							dietaryTags: Array.isArray(p.dietary_tags) ? p.dietary_tags : []
						});
					}
				}
			}
			pharmacyProducts = collected;
		} finally {
			loadingProducts = false;
		}
	}

	async function loadStores() {
		if (userLocation.isServiceable === false) {
			// Known out-of-zone: don't call the API at all, let the OutOfZoneState markup handle it.
			stores = [];
			loading = false;
			return;
		}
		loading = true;
		try {
			const lat = userLocation.lat;
			const lng = userLocation.lng;
			const bt = vertical === 'turbo_mart' ? 'grocery_mart' : vertical;
			const cc = encodeURIComponent((country.code || 'BD').toUpperCase());
			const city = encodeURIComponent(userLocation.areaName || '');
			const res = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&business_type=${encodeURIComponent(bt)}&country=${cc}&city=${city}`);
			if (res.success && Array.isArray(res.data)) {
				stores = res.data;
				if (vertical === 'pharmacy') {
					await loadPharmacyProducts(res.data);
				}
			}
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		const cc = country.code || 'BD';
		const city = userLocation.areaName || '';
		const serviceable = userLocation.isServiceable;
		const key = `${lat.toFixed(4)},${lng.toFixed(4)}_${cc}_${city}_${vertical}_${serviceable}`;
		if (key !== lastCoords) {
			lastCoords = key;
			loadStores();
		}
	});

	function addPharmacyProduct(p: PharmacyProduct) {
		if (!p.isAvailable) {
			toast.error(t('ui_this_item_is_currently_out_of_stock'));
			return;
		}
		const ok = cart.addItem(
			p.storeId,
			p.storeName,
			{ id: p.id, name: p.name, price: p.price, image: p.imageUrl },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			isFoodVertical((p as any).businessType || (p as any).vertical || (typeof vertical === 'string' ? vertical : ''))
		);
		if (ok) {
			toast.success(t('ui_added_to_cart_2', { p0: p.name }));
		}
	}

	function markImageBroken(key: string) {
		brokenImages = { ...brokenImages, [key]: true };
	}

	async function handleRxUpload(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingRx = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=prescriptions', fd);
			if (res.success && res.data?.url) {
				rxUrl = res.data.url;
				if (typeof localStorage !== 'undefined') {
					localStorage.setItem('kazi_uploaded_rx', JSON.stringify({ url: rxUrl, digital: '' }));
				}
				toast.success(
					t('prescription_uploaded_our_licensed_pharmacist_will')
				);
				scanningRx = true;
				try {
					const scanRes = await api.post<{ digital_text?: string }>('/ai/scan-prescription', { image_url: rxUrl });
					if (scanRes.success && scanRes.data?.digital_text) {
						rxDigitalText = scanRes.data.digital_text;
						if (typeof localStorage !== 'undefined') {
							localStorage.setItem('kazi_uploaded_rx', JSON.stringify({ url: rxUrl, digital: rxDigitalText }));
						}
					}
				} catch {
					// non-fatal
				} finally {
					scanningRx = false;
				}
			}
		} catch {
			toast.error(t('prescription_upload_failed'));
		} finally {
			uploadingRx = false;
			input.value = '';
		}
	}

	function removeRxImage() {
		rxUrl = '';
		rxDigitalText = '';
		rxOrderOpen = false;
		if (typeof localStorage !== 'undefined') {
			localStorage.removeItem('kazi_uploaded_rx');
		}
		toast.info(t('ui_prescription_image_removed'));
	}

	function openRxOrderModal() {
		if (!rxUrl) return;
		if (!rxOrderStoreId || !stores.some((s) => s.id === rxOrderStoreId)) {
			rxOrderStoreId = stores[0]?.id || '';
		}
		if (!rxOrderAddress.trim()) {
			rxOrderAddress = userLocation.address || userLocation.areaName || '';
		}
		rxOrderOpen = true;
	}

	async function submitRxOrder(e: Event) {
		e.preventDefault();
		if (!rxUrl) return;
		const targetMerchant = rxOrderStoreId || stores[0]?.id;
		if (!targetMerchant) {
			toast.error(
				t('ui_no_verified_pharmacy_is_currently_availabl')
			);
			return;
		}
		if (!rxOrderAddress.trim()) {
			toast.error(t('ui_please_enter_your_delivery_address'));
			return;
		}
		if (!auth.isLoggedIn && !rxGuestPhone.trim()) {
			toast.error(t('ui_please_enter_your_phone_number'));
			return;
		}

		submittingRxOrder = true;
		try {
			const payload: Record<string, unknown> = {
				merchant_id: targetMerchant,
				order_type: 'delivery',
				items: [],
				prescription_url: rxUrl,
				prescription_digital: rxDigitalText,
				delivery_address: rxOrderAddress.trim(),
				delivery_lat: userLocation.lat,
				delivery_lng: userLocation.lng,
				special_instructions:
					rxOrderNotes.trim() ||
					'Prescription medicine order — pharmacist to review & confirm price',
				payment_method: 'cod'
			};
			if (!auth.isLoggedIn) {
				payload.customer_name = rxGuestName.trim() || 'Guest Customer';
				payload.customer_phone = rxGuestPhone.trim();
			}

			const res = await api.post<{
				id: string;
				order_number: string;
				access_token?: string;
				refresh_token?: string;
				user?: any;
			}>('/orders', payload);

			if (res.success && res.data) {
				if (res.data.access_token && res.data.user) {
					auth.setSession({
						access_token: res.data.access_token,
						refresh_token: res.data.refresh_token,
						user: res.data.user
					});
				}
				rxOrderOpen = false;
				rxUrl = '';
				rxDigitalText = '';
				if (typeof localStorage !== 'undefined') {
					localStorage.removeItem('kazi_uploaded_rx');
				}
				toast.success(
					`Prescription order #${res.data.order_number || ''} placed! A pharmacist will review and confirm.`
				);
				await goto(`/orders/${res.data.id}`);
			} else {
				toast.error(
					res.error ||
						(t('ui_could_not_place_prescription_order'))
				);
			}
		} catch (err: any) {
			toast.error(
				err?.message ||
					(t('ui_failed_to_submit_prescription_order'))
			);
		} finally {
			submittingRxOrder = false;
		}
	}

	onMount(async () => {
		if (typeof localStorage !== 'undefined') {
			try {
				const raw = localStorage.getItem('kazi_uploaded_rx');
				if (raw) {
					const parsed = JSON.parse(raw);
					if (parsed?.url) rxUrl = parsed.url;
					if (parsed?.digital) rxDigitalText = parsed.digital;
				}
			} catch {
				// ignore
			}
		}
		try {
			const vis = await api.get<{ rules?: Array<{ vertical: string; country: string; enabled: boolean }> }>('/ai/vertical-visibility');
			if (vis.success && Array.isArray(vis.data?.rules)) {
				visibilityRules = vis.data.rules;
			}
		} catch {
			// default enabled
		}
		await loadStores();
	});
	let heroAccent = $derived<'teal' | 'emerald' | 'indigo'>(
		vertical === 'pharmacy' ? 'teal' : vertical === 'retail' ? 'indigo' : 'emerald'
	);

	let heroPrompts = $derived.by<VerticalPromptPill[]>(() => {
		const cats = displayCats.slice(0, 2);
		const pills: VerticalPromptPill[] = cats.map((c, idx) => ({
			emoji: vertical === 'pharmacy' ? (idx === 0 ? '💊' : '🩺') : idx === 0 ? '🛒' : '⚡',
			mobileLabel: (isBn ? c.bn : c.en).split(' ')[0],
			label: isBn ? c.bn : c.en,
			onClick: () => {
				selectedCat = c.key;
				const el = document.getElementById('vertical-storefront-content');
				if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
			}
		}));
		pills.push({
			emoji: '🏪',
			mobileLabel: isBn ? 'সব স্টোর' : 'All Stores',
			label: isBn ? 'সব স্টোর দেখুন' : 'Browse all nearby stores',
			highlight: true,
			onClick: () => {
				selectedCat = 'all';
				query = '';
				const el = document.getElementById('vertical-storefront-content');
				if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
			}
		});
		return pills;
	});
</script>

<VerticalAiHero
	badgeTitle={displayBadge}
	badgeDetail={userLocation.areaName || country.current?.name || 'Your area'}
	title={displayTitle}
	subtitle={displaySubtitle}
	accent={heroAccent}
	compact
	bind:query={query}
	placeholder={vertical === 'pharmacy'
		? (isBn ? 'ওষুধ, ফার্মেসি বা হেলথ প্রোডাক্ট খুঁজুন...' : 'Search medicines, pharmacies, or health essentials...')
		: (isBn ? 'স্টোর বা প্রোডাক্ট খুঁজুন...' : 'Search stores or products...')}
	ctaLabel={isBn ? 'খুঁজুন' : 'Search'}
	onSearchSubmit={() => {
		const el = document.getElementById('vertical-storefront-content');
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}}
	prompts={heroPrompts}
>
	{#snippet extraActions()}
		{#if allowPrescription}
			<label class="px-4 py-2 rounded-full bg-[#059669] hover:bg-[#047857] text-white font-bold text-xs flex items-center justify-center gap-1.5 shadow-sm shadow-emerald-600/25 cursor-pointer transition-all">
				<input type="file" accept="image/*,.pdf" class="hidden" onchange={handleRxUpload} />
				<Upload class="w-3.5 h-3.5" />
				<span>
					{uploadingRx
						? t('uploading')
						: rxUrl
							? t('prescription_uploaded')
							: t('upload_prescription')}
				</span>
			</label>
		{/if}
		{#if vertical === 'pharmacy'}
			<span class="px-3 py-1.5 rounded-full bg-white/90 dark:bg-slate-900/85 border border-slate-200/90 dark:border-slate-700/80 text-[11px] sm:text-xs font-semibold text-slate-700 dark:text-slate-200 inline-flex items-center gap-1.5">
				<Lock class="w-3.5 h-3.5 text-teal-600 dark:text-teal-400" /> {t('ui_encrypted_prescription_privacy')}
			</span>
			<span class="hidden sm:inline-flex px-3 py-1.5 rounded-full bg-white/90 dark:bg-slate-900/85 border border-slate-200/90 dark:border-slate-700/80 text-xs font-semibold text-slate-700 dark:text-slate-200 items-center gap-1.5">
				<ShieldCheck class="w-3.5 h-3.5 text-teal-600 dark:text-teal-400" /> {t('ui_verified_pharmacies')}
			</span>
		{/if}
	{/snippet}
</VerticalAiHero>

<div id="vertical-storefront-content" class="max-w-7xl mx-auto px-4 py-7 space-y-8">

	{#if userLocation.isServiceable !== false}
		<PromoClaimStrip verticalSlug={vertical} />
	{/if}

	{#if userLocation.isServiceable === false}
		<OutOfZoneState />
	{:else if verticalPausedInCountry}
		<div class="p-6 rounded-2xl bg-amber-50 border border-amber-200 text-amber-900 text-center space-y-1">
			<p class="text-sm font-black">{t('ui_this_service_is_currently_paused_in_your_r')}</p>
			<p class="text-xs opacity-80">{t('ui_please_check_back_later_or_switch_region')}</p>
		</div>
	{/if}

	{#if rxUrl}
		<div class="p-4 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 space-y-3">
			<div class="flex flex-col sm:flex-row sm:items-center gap-4">
				<a href={rxUrl} target="_blank" rel="noopener noreferrer" class="w-24 h-24 rounded-xl overflow-hidden border border-emerald-300 bg-white shrink-0 block shadow-xs">
					<img src={rxUrl} alt="Prescription preview" class="w-full h-full object-cover" />
				</a>
				<div class="flex-1 min-w-0 space-y-1.5">
					<div class="flex items-center gap-2 text-emerald-800 dark:text-emerald-300 text-xs font-bold">
						<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
						<span>{t('your_prescription_has_been_safely_received_a_verif')}</span>
					</div>
					{#if scanningRx}
						<p class="text-[11px] text-emerald-700/80 animate-pulse">
							{t('ui_digitizing_prescription_with_ai')}
						</p>
					{:else if rxDigitalText}
						<div class="text-[11px] text-slate-700 dark:text-slate-200 bg-white/80 dark:bg-slate-900/70 border border-emerald-200/80 rounded-xl p-2.5 whitespace-pre-line max-h-28 overflow-y-auto">
							{rxDigitalText}
						</div>
					{/if}
				</div>
				<div class="flex flex-wrap sm:flex-col gap-2 shrink-0">
					<button
						type="button"
						onclick={openRxOrderModal}
						class="px-4 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] text-xs font-black cursor-pointer transition-all shadow-md shadow-[#00EB79]/20 flex items-center justify-center gap-1.5"
					>
						<ShoppingBag class="w-3.5 h-3.5" />
						<span>{t('ui_order_prescription')}</span>
					</button>
					<label class="px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-emerald-300 text-emerald-700 dark:text-emerald-300 text-[11px] font-bold cursor-pointer hover:bg-emerald-100/60 text-center">
						<input type="file" accept="image/*,.pdf" class="hidden" onchange={handleRxUpload} />
						{t('ui_edit_replace')}
					</label>
					<button
						type="button"
						onclick={removeRxImage}
						class="px-3 py-2 rounded-xl bg-rose-50 border border-rose-200 text-rose-600 text-[11px] font-bold cursor-pointer hover:bg-rose-100"
					>
						{t('admin_delete')}
					</button>
				</div>
			</div>
		</div>
	{/if}

	{#if vertical === 'pharmacy'}
	<!-- Search & Category Filter -->
	<div class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center justify-between">
		<div class="flex-1 max-w-lg">
			<SearchField bind:value={query} variant="premium" placeholder={t('search_products')} />
		</div>
		<div class="flex items-center gap-2 overflow-x-auto pb-1">
			<button
				type="button"
				onclick={() => (selectedCat = 'all')}
				class="px-3.5 py-1.5 rounded-full text-xs font-bold shrink-0 cursor-pointer transition-all {selectedCat === 'all'
					? 'bg-[#00EB79] text-[#04110D]'
					: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
			>
				{t('ref_tab_all')}
			</button>
			{#each displayCats as cat}
				<button
					type="button"
					onclick={() => (selectedCat = cat.key)}
					class="px-3.5 py-1.5 rounded-full text-xs font-bold shrink-0 cursor-pointer transition-all {selectedCat === cat.key
						? 'bg-[#00EB79] text-[#04110D]'
						: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
				>
					{isBn ? cat.bn : cat.en}
				</button>
			{/each}
		</div>
		<div class="shrink-0">
			<DynamicCatalogFilterButton
				vertical={filterVertical}
				bind:selectedSlugs={activeCatalogFilters}
				onchange={(_slugs, items) => {
					activeCatalogFilterItems = items;
				}}
			/>
		</div>
	</div>
	{/if}

	{#if vertical === 'pharmacy'}
		<!-- Real Pharmacy Products Grid -->
		<div class="space-y-4">
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Pill class="w-5 h-5 text-[#00EB79]" />
					{t('ui_pharmacy_medicines_products')}
				</h2>
				{#if filteredPharmacyProducts.length > 0}
					<span class="text-xs font-semibold text-slate-500 dark:text-slate-400">
						{filteredPharmacyProducts.length} {t('ui_items_3')}
					</span>
				{/if}
			</div>

			{#if loading || loadingProducts}
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
					{#each Array(10) as _}
						<div class="rounded-2xl border border-slate-200/80 dark:border-white/10 bg-white dark:bg-slate-900 overflow-hidden animate-pulse">
							<div class="h-36 bg-slate-200 dark:bg-white/10"></div>
							<div class="p-3.5 space-y-2.5">
								<div class="h-3 bg-slate-200 dark:bg-white/10 rounded w-1/2"></div>
								<div class="h-4 bg-slate-200 dark:bg-white/10 rounded w-5/6"></div>
								<div class="h-3 bg-slate-200 dark:bg-white/10 rounded w-2/3"></div>
								<div class="h-8 bg-slate-200 dark:bg-white/10 rounded-xl mt-2"></div>
							</div>
						</div>
					{/each}
				</div>
			{:else if filteredPharmacyProducts.length > 0}
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-4">
					{#each filteredPharmacyProducts as prod (prod.id)}
						{@const prodImgKey = `prod-${prod.id}`}
						{@const hasProdImg = Boolean(prod.imageUrl) && !brokenImages[prodImgKey]}
						<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 hover:shadow-md transition-all overflow-hidden flex flex-col justify-between group {prod.isAvailable ? '' : 'opacity-65'}">
							<a
								href="/restaurants/{prod.storeSlug}?product={prod.id}"
								class="block relative h-36 w-full overflow-hidden"
							>
								<SmartProductImage
									src={hasProdImg ? prod.imageUrl : ''}
									alt={prod.name}
									mode="smart"
									fallbackIcon={vertical === 'pharmacy' ? 'pill' : 'bag'}
									class="w-full h-full"
									imgClass="group-hover:scale-105"
									onerror={() => markImageBroken(prodImgKey)}
								/>
								<Badge
									variant="outline"
									class="absolute top-2.5 left-2.5 bg-white/90 dark:bg-slate-950/85 backdrop-blur-md border-slate-200/80 dark:border-white/10 text-[10px] font-bold text-slate-700 dark:text-slate-200 max-w-[80%] truncate"
								>
									{prod.categoryName}
								</Badge>
								{#if !prod.isAvailable}
									<Badge class="absolute top-2.5 right-2.5 bg-rose-500/90 text-white border-0 text-[10px] font-bold">
										{t('out_of_stock')}
									</Badge>
								{/if}
							</a>

							<CardContent class="p-3.5 flex flex-col justify-between flex-1 space-y-3">
								<div class="space-y-1">
									<a href="/restaurants/{prod.storeSlug}?product={prod.id}" class="block">
										<h3 class="font-bold text-xs sm:text-sm text-slate-900 dark:text-white leading-snug line-clamp-2 group-hover:text-[#00EB79] transition-colors">
											{prod.name}
										</h3>
									</a>
									<a
										href="/restaurants/{prod.storeSlug}"
										class="inline-flex items-center gap-1 text-[11px] text-slate-500 dark:text-slate-400 hover:text-emerald-600 dark:hover:text-emerald-400 transition-colors max-w-full"
									>
										<Store class="w-3 h-3 shrink-0 text-emerald-500" />
										<span class="truncate">{prod.storeName}</span>
									</a>
								</div>

								<div class="flex items-center justify-between gap-2 pt-2 border-t border-slate-100 dark:border-white/10">
									<span class="font-black text-sm text-[#00EB79] font-mono">{formatPrice(prod.price)}</span>
									<Button
										size="sm"
										disabled={!prod.isAvailable}
										onclick={() => addPharmacyProduct(prod)}
										class="h-8 px-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-[11px] font-bold cursor-pointer disabled:opacity-50"
									>
										<ShoppingBag class="w-3 h-3 mr-1" /> {t('add')}
									</Button>
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{:else}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-white/10 bg-white/60 dark:bg-white/[0.02] p-8 text-center space-y-2">
					<Package class="w-8 h-8 text-emerald-500/70 mx-auto" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{t('ui_no_pharmacy_products_found')}
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{query || selectedCat !== 'all'
							? (t('ui_try_clearing_your_search_or_selecting_anot'))
							: (t('ui_browse_verified_pharmacies_below_to_order_'))}
					</p>
				</div>
			{/if}
		</div>
	{/if}

	<!-- Partner Stores Nearby -->
	{#if stores.length > 0}
		<div class="space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Store class="w-5 h-5 text-[#00EB79]" />
					{t('verified_stores_nearby')}
				</h2>
				<div class="flex items-center gap-3">
					<span class="text-xs font-semibold text-slate-500 dark:text-slate-400">
						{filteredStores.length} {t('ui_stores')}
					</span>
					{#if vertical !== 'pharmacy'}
						<DynamicCatalogFilterButton
							vertical={filterVertical}
							bind:selectedSlugs={activeCatalogFilters}
							onchange={(_slugs, items) => {
								activeCatalogFilterItems = items;
							}}
						/>
					{/if}
				</div>
			</div>
			<!-- Quick-Filter Chips -->
			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (filterOpenNow = !filterOpenNow)}
					aria-pressed={filterOpenNow}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterOpenNow
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
				>
					<Clock class="w-3.5 h-3.5" />
					<span>Open Now</span>
				</button>
				<button
					type="button"
					onclick={() => (filterFreeDelivery = !filterFreeDelivery)}
					aria-pressed={filterFreeDelivery}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterFreeDelivery
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
				>
					<Truck class="w-3.5 h-3.5" />
					<span>Free Delivery</span>
				</button>
				<button
					type="button"
					onclick={() => (filterTopRated = !filterTopRated)}
					aria-pressed={filterTopRated}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterTopRated
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
				>
					<Star class="w-3.5 h-3.5 {filterTopRated ? 'fill-[#04110D]' : 'text-amber-500'}" />
					<span>4.0+ Rated</span>
				</button>
			</div>
			{#if filteredStores.length === 0 && hasActiveStoreFilters}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-white/10 bg-white/60 dark:bg-white/[0.02] p-6 text-center space-y-2">
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
						No stores match your selected filters.
					</p>
					<button
						type="button"
						onclick={() => {
							activeCatalogFilters = [];
							activeCatalogFilterItems = [];
							filterOpenNow = false;
							filterFreeDelivery = false;
							filterTopRated = false;
						}}
						class="px-3.5 py-1.5 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer"
					>
						Reset Filters
					</button>
				</div>
			{:else if filteredStores.length === 0 && !loading}
				<div class="rounded-3xl border border-dashed border-slate-200 dark:border-white/10 bg-white/80 dark:bg-white/[0.03] p-8 text-center space-y-3">
					<Store class="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto" />
					<p class="text-sm font-black text-slate-800 dark:text-slate-100">
						No stores available in this category for {country.current.name} yet
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 max-w-md mx-auto">
						Try searching KAZI Verified Sourcing for global &amp; local items, or browse all open stores nearby.
					</p>
					<div class="flex flex-wrap items-center justify-center gap-2.5 pt-1">
						<a
							href="/search"
							class="inline-flex items-center gap-1.5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] px-4 py-2 text-xs font-black text-[#04110D] shadow-xs transition-colors"
						>
							Search Verified Sourcing →
						</a>
						<a
							href="/"
							class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 py-2 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 transition-colors"
						>
							Browse All Stores →
						</a>
					</div>
				</div>
			{:else}
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
				{#each filteredStores.slice(0, 9) as st}
					{@const coverUrl = merchantBannerUrl(st.cover_image_url || st.banner_url, st.business_type || vertical, st.slug || st.business_name || st.name)}
					{@const logoSrc = merchantLogoUrl(st.logo_url, st.business_type || vertical, st.slug || st.business_name || st.name)}
					{@const coverKey = `store-cover-${st.id}`}
					{@const logoKey = `store-logo-${st.id}`}
					{@const hasCover = Boolean(coverUrl) && !brokenImages[coverKey]}
					{@const hasLogo = Boolean(logoSrc) && !brokenImages[logoKey]}
					<a href="/{vertical === 'pharmacy' ? 'pharmacy/store' : 'restaurants'}/{st.slug || st.id}" class="block group">
						<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 hover:shadow-lg transition-all overflow-hidden h-full flex flex-col justify-between bg-white dark:bg-slate-900/90">
							<!-- Top Cover / Banner -->
							<div class="relative h-40 w-full overflow-hidden bg-gradient-to-br from-teal-600 via-emerald-700 to-emerald-950">
								{#if hasCover}
									<img
										src={coverUrl}
										alt={st.business_name || st.name}
										class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
										onerror={() => markImageBroken(coverKey)}
									/>
								{:else}
									<div class="w-full h-full flex items-center justify-center bg-gradient-to-br from-teal-500/30 via-emerald-600/30 to-emerald-950/60">
										{#if vertical === 'pharmacy'}
											<Pill class="w-12 h-12 text-white/45" />
										{:else}
											<Store class="w-12 h-12 text-white/45" />
										{/if}
									</div>
								{/if}
								<div class="absolute inset-0 bg-gradient-to-t from-slate-950/45 via-transparent to-transparent pointer-events-none"></div>

								<!-- Delivery ETA & Verified Badges -->
								<div class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none">
									<Badge class="bg-black/65 backdrop-blur-md text-white border-0 text-[10px] font-bold">
										<Clock class="w-3 h-3 text-emerald-400 mr-1" />
										{t('ui_min', { p0: st.prep_time_avg || 20 })}
									</Badge>
									{#if st.distance_km != null && Number.isFinite(Number(st.distance_km))}
										<Badge class="bg-black/55 backdrop-blur-md text-white border-0 text-[10px] font-bold">
											{formatDistanceLabel(Number(st.distance_km))}
										</Badge>
									{/if}
								</div>

								<!-- Rating Pill -->
								<div class="absolute top-3 right-3 flex items-center gap-1 px-2 py-1 rounded-xl bg-black/65 backdrop-blur-md text-amber-400 text-xs font-bold">
									<Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
									<span>{st.rating_avg ? Number(st.rating_avg).toFixed(1) : t('new_3')}</span>
								</div>
							</div>

							<CardContent class="p-4 space-y-3 flex-1 flex flex-col justify-between">
								<div class="flex items-start gap-3">
									<!-- Store Logo Badge -->
									<div class="w-11 h-11 rounded-2xl overflow-hidden border border-slate-200 dark:border-white/15 bg-emerald-50 dark:bg-emerald-950/60 flex items-center justify-center shrink-0 shadow-xs">
										{#if hasLogo}
											<img
												src={logoSrc}
												alt={st.business_name || st.name}
												class="w-full h-full object-cover"
												onerror={() => markImageBroken(logoKey)}
											/>
										{:else if vertical === 'pharmacy'}
											<Pill class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
										{:else}
											<Store class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
										{/if}
									</div>

									<div class="min-w-0 flex-1">
										<h3 class="font-black text-sm sm:text-base text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] transition-colors">
											{st.business_name || st.name}
										</h3>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 mt-0.5 truncate">
											<MapPin class="w-3 h-3 shrink-0 text-emerald-500" />
											<span class="truncate">{st.full_address || st.city || country.current.name}</span>
										</p>
									</div>
								</div>

								<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-white/10 text-[11px]">
									<span class="text-emerald-600 dark:text-emerald-400 font-semibold flex items-center gap-1">
										<Clock class="w-3 h-3" />
										{t('ui_min_delivery', { p0: st.prep_time_avg || 20 })}
									</span>
									<span class="font-bold text-slate-700 dark:text-slate-200 inline-flex items-center gap-1 group-hover:text-[#00EB79] transition-colors">
										{t('ui_visit_store')}
										<ArrowRight class="w-3 h-3" />
									</span>
								</div>
							</CardContent>
						</Card>
					</a>
				{/each}
			</div>
			{/if}
		</div>
	{/if}
</div>

<!-- Local -> Global -> Collection. The pharmacy page already lists its local products and stores above,
     so it only continues with Global and Collection. -->
<ScopedCatalogue businessType={catalogueType} service={vertical === 'pharmacy' ? 'pharmacy' : ''} scopes={vertical === 'pharmacy' ? ['global', 'collection'] : ['local', 'global', 'collection']} />

{#if rxOrderOpen}
	<div
		class="fixed inset-0 z-50 bg-black/70 backdrop-blur-xs flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-label={t('ui_order_prescription_medicines')}
	>
		<div class="w-full max-w-lg rounded-3xl bg-white dark:bg-[#081A14] border border-slate-200 dark:border-[#00EB79]/25 shadow-2xl overflow-hidden">
			<div class="flex items-center justify-between px-5 py-4 border-b border-slate-200 dark:border-white/10">
				<div class="flex items-center gap-2.5">
					<div class="w-9 h-9 rounded-xl bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center">
						<Pill class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-base font-black text-slate-900 dark:text-white">
							{t('ui_order_prescription_medicines_2')}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{t('ui_a_verified_pharmacist_will_review_your_pre')}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (rxOrderOpen = false)}
					class="p-2 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={submitRxOrder} class="p-5 space-y-4 max-h-[80vh] overflow-y-auto">
				{#if rxDigitalText}
					<div class="rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 p-3 space-y-1">
						<p class="text-[11px] font-bold text-emerald-600 dark:text-[#00EB79]">
							{t('ui_detected_medicines')}
						</p>
						<div class="text-xs text-slate-700 dark:text-slate-200 whitespace-pre-line max-h-28 overflow-y-auto">
							{rxDigitalText}
						</div>
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="rx-store-select" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{t('ui_select_verified_pharmacy')}
					</label>
					{#if stores.length > 0}
						<select
							id="rx-store-select"
							bind:value={rxOrderStoreId}
							class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
						>
							{#each stores as st (st.id)}
								<option value={st.id}>
									{st.business_name || st.name} {st.city ? `— ${st.city}` : ''}
								</option>
							{/each}
						</select>
					{:else}
						<p class="text-xs text-amber-600 dark:text-amber-400 bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800 rounded-xl px-3 py-2.5">
							{t('ui_no_verified_pharmacy_found_near_your_curre')}
						</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<label for="rx-delivery-address" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{t('p4_delivery_address')}
					</label>
					<input
						id="rx-delivery-address"
						type="text"
						required
						bind:value={rxOrderAddress}
						placeholder={t('ui_house_road_and_area_details')}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
					/>
				</div>

				{#if !auth.isLoggedIn}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div class="space-y-1.5">
							<label for="rx-guest-name" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								{t('ui_your_name')}
							</label>
							<input
								id="rx-guest-name"
								type="text"
								bind:value={rxGuestName}
								placeholder={t('ui_full_name_2')}
								class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
							/>
						</div>
						<div class="space-y-1.5">
							<label for="rx-guest-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								{t('ui_phone_number')}
							</label>
							<input
								id="rx-guest-phone"
								type="tel"
								required
								bind:value={rxGuestPhone}
								placeholder="01XXXXXXXXX"
								class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white"
							/>
						</div>
					</div>
				{/if}

				<div class="space-y-1.5">
					<label for="rx-order-notes" class="block text-xs font-bold text-slate-700 dark:text-slate-200">
						{t('ui_instructions_for_pharmacist_optional')}
					</label>
					<textarea
						id="rx-order-notes"
						rows="2"
						bind:value={rxOrderNotes}
						placeholder={t('ui_e_g_send_full_course_or_call_to_confirm_pr')}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0D261D] text-sm text-slate-900 dark:text-white resize-none"
					></textarea>
				</div>

				<div class="flex items-center justify-between gap-3 pt-2">
					<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						{t('ui_payment_cash_on_delivery')}
					</span>
					<div class="flex items-center gap-2">
						<button
							type="button"
							onclick={() => (rxOrderOpen = false)}
							class="px-4 py-2.5 rounded-xl border border-slate-200 dark:border-white/15 text-xs font-bold text-slate-600 dark:text-slate-300 cursor-pointer"
						>
							{t('p4_cancel')}
						</button>
						<button
							type="submit"
							disabled={submittingRxOrder || stores.length === 0}
							class="px-5 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d46d] disabled:opacity-50 text-[#04110D] text-xs font-black cursor-pointer transition-all"
						>
							{submittingRxOrder
								? t('ui_submitting_2')
								: t('ui_confirm_prescription_order')}
						</button>
					</div>
				</div>
			</form>
		</div>
	</div>
{/if}
