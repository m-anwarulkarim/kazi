<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Zap, ShoppingBag, Clock, Star, Upload, Search, Store, CheckCircle2 } from 'lucide-svelte';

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
		vertical: 'turbo_mart' | 'grocery' | 'pharmacy';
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

	let stores = $state<any[]>([]);
	let loading = $state(true);
	let query = $state('');
	let selectedCat = $state(initialCategory);
	let uploadingRx = $state(false);
	let rxUrl = $state('');

	interface CuratedItem {
		id: string;
		name: string;
		nameBn: string;
		unit: string;
		unitBn: string;
		price: number;
		catKey: string;
		catEn: string;
		catBn: string;
	}

	const CURATED_ITEMS: Record<string, CuratedItem[]> = {
		turbo_mart: [
			{ id: 'tm-1', name: 'Aarong Pasteurized Milk', nameBn: 'আড়ং পাস্তুরিত দুধ', unit: '1 Litre', unitBn: '১ লিটার', price: 95, catKey: 'dairy', catEn: 'Dairy', catBn: 'ডেইরি' },
			{ id: 'tm-2', name: 'Fresh Brown Bread', nameBn: 'ফ্রেশ ব্রাউন ব্রেড', unit: '400 g', unitBn: '৪০০ গ্রাম', price: 85, catKey: 'bakery', catEn: 'Bakery', catBn: 'বেকারি' },
			{ id: 'tm-3', name: 'Farm Fresh Eggs (12 pcs)', nameBn: 'দেশি ডিম (১২ পিস)', unit: '1 Dozen', unitBn: '১ ডজন', price: 165, catKey: 'dairy', catEn: 'Dairy', catBn: 'ডেইরি' },
			{ id: 'tm-4', name: 'Coca-Cola Zero', nameBn: 'কোকাকোলা জিরো', unit: '1.25 Litre', unitBn: '১.২৫ লিটার', price: 90, catKey: 'drinks', catEn: 'Drinks', catBn: 'পানীয়' },
			{ id: 'tm-5', name: 'PRAN Potato Crackers (4 Pack)', nameBn: 'প্রাণ পটেটো ক্র্যাকার্স (৪ প্যাক)', unit: 'Combo', unitBn: 'কম্বো', price: 80, catKey: 'snacks', catEn: 'Snacks', catBn: 'স্ন্যাকস' },
			{ id: 'tm-6', name: 'Miniket Premium Rice', nameBn: 'মিনিকেট প্রিমিয়াম চাল', unit: '5 kg', unitBn: '৫ কেজি', price: 390, catKey: 'essentials', catEn: 'Essentials', catBn: 'নিত্যপণ্য' },
			{ id: 'tm-7', name: 'Fresh Local Tomato & Cucumber', nameBn: 'তাজা দেশি টমেটো ও শসা', unit: '1 kg', unitBn: '১ কেজি', price: 90, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'tm-8', name: 'Lux Soap & Sunsilk Shampoo Combo', nameBn: 'লাক্স সাবান ও সানসিল্ক শ্যাম্পু কম্বো', unit: 'Combo', unitBn: 'কম্বো', price: 220, catKey: 'personal_care', catEn: 'Personal Care', catBn: 'পার্সোনাল কেয়ার' }
		],
		grocery: [
			{ id: 'gr-1', name: 'Fresh Local Red Onion', nameBn: 'টাটকা দেশি পেঁয়াজ', unit: '1 kg', unitBn: '১ কেজি', price: 95, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'gr-2', name: 'Rui Fish (Cut & Cleaned)', nameBn: 'রুই মাছ (কাটা ও পরিষ্কার)', unit: '1 kg', unitBn: '১ কেজি', price: 380, catKey: 'fish_meat', catEn: 'Fish & Meat', catBn: 'মাছ ও মাংস' },
			{ id: 'gr-3', name: 'Sonali Chicken (Dressed)', nameBn: 'সোনালি মুরগি (ড্রেসড)', unit: '1 kg', unitBn: '১ কেজি', price: 340, catKey: 'fish_meat', catEn: 'Fish & Meat', catBn: 'মাছ ও মাংস' },
			{ id: 'gr-4', name: 'Fresh Tomato & Green Chili', nameBn: 'তাজা টমেটো ও কাঁচামরিচ', unit: '1 kg', unitBn: '১ কেজি', price: 110, catKey: 'vegetables', catEn: 'Vegetables', catBn: 'সবজি' },
			{ id: 'gr-5', name: 'Seasonal Ripe Mango / Fruits', nameBn: 'দেশি পাকা আম / মৌসুমি ফল', unit: '1 kg', unitBn: '১ কেজি', price: 180, catKey: 'fruits', catEn: 'Fruits', catBn: 'ফলমূল' },
			{ id: 'gr-6', name: 'Pure Mustard Oil', nameBn: 'খাঁটি সরিষার তেল', unit: '1 Litre', unitBn: '১ লিটার', price: 290, catKey: 'oil_spices', catEn: 'Oil & Spices', catBn: 'তেল ও মসলা' }
		],
		pharmacy: []
	};

	let normalizedCats = $derived<CategoryOption[]>(
		categories.map((c) =>
			typeof c === 'string' ? { key: c.toLowerCase(), en: c, bn: c } : c
		)
	);

	let items = $derived(
		(CURATED_ITEMS[vertical] || []).filter((i) => {
			const matchCat = selectedCat === 'all' || i.catKey === selectedCat || i.catEn.toLowerCase() === selectedCat;
			const q = query.trim().toLowerCase();
			const matchQ = !q || i.name.toLowerCase().includes(q) || i.nameBn.toLowerCase().includes(q);
			return matchCat && matchQ;
		})
	);

	let lastCoords = '';

	async function loadStores() {
		loading = true;
		try {
			const lat = userLocation.lat;
			const lng = userLocation.lng;
			const bt = vertical === 'turbo_mart' ? 'grocery_mart' : vertical;
			const res = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&business_type=${bt}`);
			if (res.success && Array.isArray(res.data)) {
				stores = res.data;
			}
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		const key = `${lat.toFixed(4)},${lng.toFixed(4)}_${vertical}`;
		if (key !== lastCoords) {
			lastCoords = key;
			loadStores();
		}
	});

	function quickAdd(item: CuratedItem) {
		const targetRestId = stores[0]?.id || 'b0000000-0000-0000-0000-000000000099';
		const label = isBn ? item.nameBn : item.name;
		cart.addItem(targetRestId, displayTitle, { id: item.id, name: label, price: item.price }, 1, []);
		toast.success(isBn ? `"${label}" কার্টে যোগ হয়েছে!` : `"${label}" added to cart!`);
	}

	async function handleRxUpload(e: Event) {
		const file = (e.target as HTMLInputElement).files?.[0];
		if (!file) return;
		uploadingRx = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=prescriptions', fd);
			if (res.success && res.data?.url) {
				rxUrl = res.data.url;
				toast.success(
					t('prescription_uploaded_our_licensed_pharmacist_will')
				);
			}
		} catch {
			toast.error(t('prescription_upload_failed'));
		} finally {
			uploadingRx = false;
		}
	}

	onMount(loadStores);
</script>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-8">
	<!-- Hero Banner -->
	<div class="rounded-3xl bg-gradient-to-r {accent} text-white p-6 sm:p-10 shadow-lg flex flex-col md:flex-row md:items-center justify-between gap-6">
		<div class="space-y-2 max-w-2xl">
			<Badge class="bg-white/20 text-white border-white/30 text-xs font-bold">
				<Zap class="w-3.5 h-3.5 mr-1" /> {displayBadge}
			</Badge>
			<h1 class="text-2xl sm:text-4xl font-black tracking-tight">{displayTitle}</h1>
			<p class="text-sm text-white/90">{displaySubtitle}</p>
		</div>
		{#if allowPrescription}
			<label class="px-5 py-3.5 rounded-2xl bg-white text-slate-900 font-bold text-xs flex items-center gap-2 shadow-md cursor-pointer hover:bg-slate-50 shrink-0">
				<input type="file" accept="image/*,.pdf" class="hidden" onchange={handleRxUpload} />
				<Upload class="w-4 h-4 text-emerald-600" />
				<span>
					{uploadingRx
						? t('uploading')
						: rxUrl
							? t('prescription_uploaded')
							: t('upload_prescription')}
				</span>
			</label>
		{/if}
	</div>

	{#if rxUrl}
		<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs flex items-center gap-2 font-semibold">
			<CheckCircle2 class="w-4 h-4 text-emerald-600" />
			<span>
				{t('your_prescription_has_been_safely_received_a_verif')}
			</span>
		</div>
	{/if}

	<!-- Search & Category Filter -->
	<div class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center justify-between">
		<div class="relative flex-1 max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
			<input
				bind:value={query}
				placeholder={t('search_products')}
				class="w-full h-11 pl-10 pr-4 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm"
			/>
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
			{#each normalizedCats as cat}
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
	</div>

	<!-- Express Items Grid -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4">
		{#each items as item}
			<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:border-[#00EB79]/50 transition-all">
				<CardContent class="p-4 flex flex-col justify-between h-full space-y-3">
					<div>
						<Badge variant="outline" class="text-[10px] mb-2">{isBn ? item.catBn : item.catEn}</Badge>
						<h3 class="font-bold text-xs text-slate-900 dark:text-white leading-snug">{isBn ? item.nameBn : item.name}</h3>
						<p class="text-[11px] text-slate-400 mt-0.5">{isBn ? item.unitBn : item.unit}</p>
					</div>
					<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-white/10">
						<span class="font-black text-sm text-[#00EB79] font-mono">{formatPrice(item.price)}</span>
						<Button size="sm" onclick={() => quickAdd(item)} class="h-8 px-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-[11px] font-bold cursor-pointer">
							<ShoppingBag class="w-3 h-3 mr-1" /> {t('add')}
						</Button>
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>

	<!-- Partner Stores Nearby -->
	{#if stores.length > 0}
		<div class="space-y-4">
			<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Store class="w-5 h-5 text-[#00EB79]" />
				{t('verified_stores_nearby')}
			</h2>
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
				{#each stores.slice(0, 4) as st}
					<a href="/restaurants/{st.id}" class="block">
						<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 hover:shadow-md transition-all">
							<CardContent class="p-4 space-y-2">
								<div class="flex items-center justify-between gap-2">
									<h3 class="font-bold text-sm text-slate-900 dark:text-white truncate">{st.business_name || st.name}</h3>
									<span class="text-xs font-bold text-amber-500 inline-flex items-center gap-0.5 shrink-0">
										<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" /> {st.rating_avg ? st.rating_avg.toFixed(1) : (t('new_3'))}
									</span>
								</div>
								<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{st.full_address || 'Dhaka, Bangladesh'}</p>
								<div class="text-[11px] text-emerald-500 font-semibold flex items-center gap-1">
									<Clock class="w-3 h-3" />
									{isBn ? `${st.prep_time_avg || 20} মিনিটে ডেলিভারি` : `${st.prep_time_avg || 20} min delivery`}
								</div>
							</CardContent>
						</Card>
					</a>
				{/each}
			</div>
		</div>
	{/if}
</div>
