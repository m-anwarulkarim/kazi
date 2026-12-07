<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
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
		RefreshCw
	} from 'lucide-svelte';
	import { getAllBusinessTypes, getBusinessTypeConfig } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';

	let isBn = $derived(i18n.isBangla);

	// ─── Feature metadata ───

	const FEATURE_GROUPS = [
		{
			labelEn: 'Kitchen & Orders',
			labelBn: 'কিচেন ও অর্ডার',
			keys: ['live_kds', 'kanban_kds', 'orders', 'book_rider', 'menu']
		},
		{
			labelEn: 'Dine-In & Floor',
			labelBn: 'ডাইন-ইন ও ফ্লোর',
			keys: ['dine_in', 'floor_live', 'floor_plan']
		},
		{
			labelEn: 'Special',
			labelBn: 'বিশেষ',
			keys: ['prescription_vault', 'returns', 'subscriptions']
		},
		{
			labelEn: 'Marketing & Growth',
			labelBn: 'মার্কেটিং ও গ্রোথ',
			keys: ['reels', 'ads', 'pricing_ai', 'copilot', 'promotions', 'analytics', 'tutorials']
		},
		{
			labelEn: 'Finance & Operations',
			labelBn: 'ফাইন্যান্স ও অপারেশন',
			keys: ['payouts', 'inventory', 'reviews', 'staff', 'import_export', 'global_shipping', 'settings', 'support', 'onboarding']
		}
	];

	const ALL_FEATURE_KEYS = FEATURE_GROUPS.flatMap((g) => g.keys);

	const FEATURE_LABELS: Record<string, { en: string; bn: string }> = {
		live_kds: { en: 'Live KDS', bn: 'লাইভ KDS' },
		kanban_kds: { en: 'Kanban KDS', bn: 'কানবান KDS' },
		orders: { en: 'Order History', bn: 'অর্ডার হিস্ট্রি' },
		book_rider: { en: 'Book Courier / Delivery', bn: 'কুরিয়ার / ডেলিভারি বুক' },
		menu: { en: 'Menu & Stock', bn: 'মেনু ও স্টক' },
		dine_in: { en: 'Dine-In & QR', bn: 'ডাইন-ইন ও QR' },
		floor_live: { en: 'Live Floor', bn: 'লাইভ ফ্লোর' },
		floor_plan: { en: 'Floor Plan', bn: 'ফ্লোর প্ল্যান' },
		prescription_vault: { en: 'Prescription Vault', bn: 'প্রেসক্রিপশন ভল্ট' },
		returns: { en: 'Returns & Refunds', bn: 'রিটার্ন ও রিফান্ড' },
		subscriptions: { en: 'Boxes & Allergens', bn: 'সাবস্ক্রিপশন' },
		reels: { en: 'Reels & Live', bn: 'রিলস ও লাইভ' },
		ads: { en: 'Sponsored Ads', bn: 'স্পনসরড অ্যাড' },
		pricing_ai: { en: 'AI Pricing', bn: 'AI প্রাইসিং' },
		copilot: { en: 'AI Copilot', bn: 'AI কোপাইলট' },
		promotions: { en: 'Promotions', bn: 'প্রমোশন' },
		analytics: { en: 'Analytics', bn: 'অ্যানালিটিক্স' },
		tutorials: { en: 'Video Academy', bn: 'ভিডিও একাডেমি' },
		payouts: { en: 'Payouts', bn: 'পেআউট' },
		inventory: { en: 'Inventory', bn: 'ইনভেন্টরি' },
		reviews: { en: 'Reviews', bn: 'রিভিউ' },
		staff: { en: 'Staff', bn: 'স্টাফ' },
		import_export: { en: 'Import/Export', bn: 'ইমপোর্ট/এক্সপোর্ট' },
		global_shipping: { en: 'Global Shipping', bn: 'গ্লোবাল শিপিং' },
		settings: { en: 'Settings', bn: 'সেটিংস' },
		support: { en: 'Support', bn: 'সাপোর্ট' },
		onboarding: { en: 'Onboarding', bn: 'অনবোর্ডিং' }
	};

	const FEATURE_DESCRIPTIONS: Record<string, { en: string; bn: string }> = {
		live_kds: { en: 'Real-time kitchen display for incoming orders', bn: 'লাইভ অর্ডার কিচেন ডিসপ্লে স্ক্রিন' },
		kanban_kds: { en: 'Drag-and-drop kanban board for order prep', bn: 'ড্র্যাগ-অ্যান্ড-ড্রপ কানবান অর্ডার বোর্ড' },
		orders: { en: 'Order history, receipts & status tracking', bn: 'অর্ডার হিস্ট্রি, রসিদ ও স্ট্যাটাস ট্র্যাকিং' },
		book_rider: { en: 'Direct courier / rider dispatch booking', bn: 'সরাসরি কুরিয়ার বা রাইডার বুকিং' },
		menu: { en: 'Products, variants, add-ons & stock control', bn: 'পণ্য, ভ্যারিয়েন্ট, অ্যাড-অন ও স্টক' },
		dine_in: { en: 'Table reservations & QR table ordering', bn: 'টেবিল রিজার্ভেশন ও QR অর্ডারিং' },
		floor_live: { en: 'Live table occupancy & waiter monitoring', bn: 'লাইভ ফ্লোর ও টেবিল মনিটরিং' },
		floor_plan: { en: 'Visual floor map & table layout editor', bn: 'ভিজ্যুয়াল ফ্লোর ম্যাপ ও টেবিল এডিটর' },
		prescription_vault: { en: 'Rx uploads & pharmacist verification vault', bn: 'প্রেসক্রিপশন আপলোড ও ভেরিফিকেশন' },
		returns: { en: 'Return requests, claims & refund handling', bn: 'রিটার্ন, ক্লেইম ও রিফান্ড ম্যানেজমেন্ট' },
		subscriptions: { en: 'Recurring meal boxes & allergen labels', bn: 'সাবস্ক্রিপশন বক্স ও অ্যালার্জেন ট্যাগ' },
		reels: { en: 'Short video reels & live shopping', bn: 'শর্ট ভিডিও রিলস ও লাইভ শপিং' },
		ads: { en: 'Sponsored listings & banner ad campaigns', bn: 'স্পনসরড লিস্টিং ও অ্যাড ক্যাম্পেইন' },
		pricing_ai: { en: 'AI dynamic pricing & surge recommendations', bn: 'AI ডাইনামিক প্রাইসিং সাজেশন' },
		copilot: { en: 'AI assistant for store growth & operations', bn: 'স্টোর গ্রোথের জন্য AI কোপাইলট' },
		promotions: { en: 'Store coupons, combos & flash deals', bn: 'স্টোর কুপন, কম্বো ও ফ্ল্যাশ ডিল' },
		analytics: { en: 'Sales reports, top items & peak hours', bn: 'সেলস রিপোর্ট ও পিক আওয়ার বিশ্লেষণ' },
		tutorials: { en: 'Training videos & partner guides', bn: 'ট্রেনিং ভিডিও ও পার্টনার গাইড' },
		payouts: { en: 'Earnings, settlements & withdrawal requests', bn: 'আয়, সেটেলমেন্ট ও উইথড্রয়াল' },
		inventory: { en: 'Low-stock alerts & batch inventory control', bn: 'লো-স্টক অ্যালার্ট ও ইনভেন্টরি' },
		reviews: { en: 'Customer ratings & merchant replies', bn: 'কাস্টমার রিভিউ ও রিপ্লাই' },
		staff: { en: 'Team members & role-based portal access', bn: 'স্টাফ অ্যাকাউন্ট ও রোল অ্যাক্সেস' },
		import_export: { en: 'Bulk CSV/Excel catalog import & export', bn: 'বাল্ক CSV/Excel ইমপোর্ট ও এক্সপোর্ট' },
		global_shipping: { en: 'Cross-border shipping zones & customs', bn: 'আন্তর্জাতিক শিপিং জোন ও রেট' },
		settings: { en: 'Store profile, hours & print settings', bn: 'স্টোর প্রোফাইল, সময়সূচি ও প্রিন্ট' },
		support: { en: 'Partner helpdesk tickets & helpline', bn: 'পার্টনার সাপোর্ট টিকেট ও হেল্পলাইন' },
		onboarding: { en: 'KYC documents & verification checklist', bn: 'KYC ডকুমেন্ট ও ভেরিফিকেশন' }
	};

	function featureLabel(key: string): string {
		const lbl = FEATURE_LABELS[key];
		return lbl ? (isBn ? lbl.bn : lbl.en) : key;
	}

	function featureDescription(key: string): string {
		const desc = FEATURE_DESCRIPTIONS[key];
		return desc ? (isBn ? desc.bn : desc.en) : '';
	}

	interface MerchantItem {
		id: string;
		business_name: string;
		business_type: string;
		phone?: string;
		logo_url?: string;
		status?: string;
		override_count: number;
	}

	// ─── State ───

	type Tab = 'type_defaults' | 'merchant_override';
	let activeTab = $state<Tab>('type_defaults');

	const businessTypes = $derived(getAllBusinessTypes());
	let selectedTypeId = $state(businessTypes[0]?.id ?? 'restaurant');
	let featureSearch = $state('');

	let typeFlags = $state<Record<string, boolean>>({});
	let initialTypeFlags = $state<Record<string, boolean>>({});
	let typeFlagsLoading = $state(false);
	let typeFlagsSaving = $state(false);
	let typeFlagsDirty = $state(false);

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
		return map;
	}

	async function fetchFlagsMapForType(typeId: string): Promise<Record<string, boolean>> {
		const base = computeDefaultFlags(typeId);
		try {
			const res = await api.get<any>(`/admin/feature-flags?business_type=${encodeURIComponent(typeId)}`);
			if (res.success && Array.isArray(res.data)) {
				for (const f of res.data) {
					base[f.feature_key] = Boolean(f.enabled);
				}
			}
		} catch {
			// fall back to computed defaults
		}
		return base;
	}

	async function loadTypeFlags(typeId: string) {
		typeFlagsLoading = true;
		typeFlagsDirty = false;
		try {
			const loaded = await fetchFlagsMapForType(typeId);
			typeFlags = loaded;
			initialTypeFlags = { ...loaded };
		} catch {
			const fallback = computeDefaultFlags(typeId);
			typeFlags = fallback;
			initialTypeFlags = { ...fallback };
			toast.warning(isBn ? 'ফিচার ফ্ল্যাগ লোড করা যায়নি, ডিফল্ট দেখানো হচ্ছে' : 'Could not load feature flags, showing defaults');
		} finally {
			typeFlagsLoading = false;
		}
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

	async function saveTypeFlags() {
		typeFlagsSaving = true;
		try {
			const res = await api.put('/admin/feature-flags/bulk', {
				business_type: selectedTypeId,
				flags: typeFlags
			});
			if (res.success) {
				initialTypeFlags = { ...typeFlags };
				typeFlagsDirty = false;
				toast.success(isBn ? 'সব ফিচার ফ্ল্যাগ একসাথে সেভ হয়েছে' : 'All feature flags saved');
			} else {
				toast.error(res.error || (isBn ? 'সেভ করতে ব্যর্থ' : 'Failed to save'));
			}
		} catch {
			toast.error(isBn ? 'সেভ করতে ব্যর্থ' : 'Failed to save');
		} finally {
			typeFlagsSaving = false;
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
			} else {
				merchantResults = [];
			}
		} catch {
			toast.error(isBn ? 'মার্চেন্ট তালিকা লোড ব্যর্থ' : 'Failed to load merchants');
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
			toast.error(isBn ? 'ওভাররাইড লোড করা যায়নি' : 'Could not load merchant overrides');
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
				toast.success(isBn ? `${featureLabel(key)} ডিফল্টে ফিরিয়ে আনা হয়েছে` : `${featureLabel(key)} restored to default`);
			} else {
				const enabled = mode === 'on';
				await api.put(`/admin/merchants/${mId}/features`, { feature_key: key, enabled });
				const next = { ...merchantOverrides, [key]: enabled };
				merchantOverrides = next;
				syncMerchantOverrideCount(mId, Object.keys(next).length);
				toast.success(
					isBn
						? `${featureLabel(key)} — ${enabled ? 'চালু (Override)' : 'বন্ধ (Override)'}`
						: `${featureLabel(key)} forced ${enabled ? 'ON' : 'OFF'}`
				);
			}
		} catch {
			toast.error(isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update override');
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
			toast.success(isBn ? 'সব ওভাররাইড রিসেট হয়ে ডিফল্টে ফিরেছে' : 'All overrides reset to business-type defaults');
		} catch {
			toast.error(isBn ? 'রিসেট ব্যর্থ হয়েছে' : 'Failed to reset overrides');
		} finally {
			resettingAll = false;
		}
	}

	function switchTab(tab: Tab) {
		activeTab = tab;
		if (tab === 'merchant_override' && merchantResults.length === 0) {
			void loadMerchants();
		}
	}

	onMount(async () => {
		await businessTypeRegistry.load?.();
		await loadTypeFlags(selectedTypeId);
	});
</script>

<svelte:head>
	<title>{isBn ? 'ফিচার ম্যানেজমেন্ট | KAZI Admin' : 'Feature Management | KAZI Admin'}</title>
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
					{isBn ? 'মার্চেন্ট ফিচার ম্যানেজমেন্ট' : 'Feature Management'}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn
						? 'বিজনেস টাইপ অনুযায়ী ডিফল্ট ফিচার এবং নির্দিষ্ট মার্চেন্টের জন্য কাস্টম ওভাররাইড নিয়ন্ত্রণ করুন'
						: 'Control merchant portal features by business type defaults and per-merchant overrides'}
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
				<span>{isBn ? 'টাইপ ডিফল্টস' : 'Type Defaults'}</span>
			</button>
			<button
				type="button"
				onclick={() => switchTab('merchant_override')}
				class="px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'merchant_override'
					? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 dark:text-slate-300 hover:text-slate-900'}"
			>
				<Store class="w-3.5 h-3.5" />
				<span>{isBn ? 'মার্চেন্ট ওভাররাইড' : 'Merchant Override'}</span>
			</button>
		</div>
	</div>

	{#if activeTab === 'type_defaults'}
		<!-- Business Type Selector + Quick Feature Search -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 space-y-4">
				<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
					<div class="flex items-center gap-1.5 flex-wrap">
						{#each businessTypes as bt (bt.id)}
							{@const active = selectedTypeId === bt.id}
							<button
								type="button"
								onclick={() => {
									selectedTypeId = bt.id;
									void loadTypeFlags(bt.id);
								}}
								class="px-3.5 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {active
									? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
							>
								{isBn && bt.labelBn ? bt.labelBn : bt.labelEn}
							</button>
						{/each}
					</div>

					<div class="flex items-center gap-3 flex-wrap">
						<div class="flex items-center gap-2 text-xs font-bold">
							<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300">
								<CheckCircle2 class="w-3.5 h-3.5" />
								{enabledTypeCount} {isBn ? 'চালু' : 'ON'}
							</span>
							<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500">
								<XCircle class="w-3.5 h-3.5" />
								{disabledTypeCount} {isBn ? 'বন্ধ' : 'OFF'}
							</span>
						</div>

						<div class="relative w-full sm:w-64">
							<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								bind:value={featureSearch}
								placeholder={isBn ? 'ফিচার খুঁজুন (যেমন: KDS, Reels)...' : 'Filter features (e.g. KDS, Reels)...'}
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
			</CardContent>
		</Card>

		{#if typeFlagsLoading}
			<div class="py-16 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
				<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
				<span>{isBn ? 'ফিচার ফ্ল্যাগ লোড হচ্ছে...' : 'Loading feature flags...'}</span>
			</div>
		{:else}
			<div class="space-y-4">
				{#each filteredGroups as group (group.labelEn)}
					{@const groupEnabled = group.keys.filter((k) => typeFlags[k] !== false).length}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
						<div class="px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 flex items-center justify-between gap-2">
							<div class="flex items-center gap-2">
								<h2 class="text-sm font-black text-slate-900 dark:text-white">
									{isBn ? group.labelBn : group.labelEn}
								</h2>
								<span class="text-[11px] font-mono font-bold text-slate-500">
									{groupEnabled}/{group.keys.length}
								</span>
							</div>
							<div class="flex items-center gap-1.5">
								<button
									type="button"
									onclick={() => setGroupFlags(group.keys, true)}
									class="px-2.5 py-1 rounded-lg text-[11px] font-bold bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-500/20 cursor-pointer"
								>
									{isBn ? 'সব চালু' : 'All ON'}
								</button>
								<button
									type="button"
									onclick={() => setGroupFlags(group.keys, false)}
									class="px-2.5 py-1 rounded-lg text-[11px] font-bold bg-slate-200/70 dark:bg-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-300/70 cursor-pointer"
								>
									{isBn ? 'সব বন্ধ' : 'All OFF'}
								</button>
							</div>
						</div>

						<div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 divide-y md:divide-y-0 md:gap-px bg-slate-100 dark:bg-slate-800">
							{#each group.keys as key (key)}
								{@const isOn = typeFlags[key] !== false}
								<div class="p-4 bg-white dark:bg-slate-900 flex items-start justify-between gap-3 hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition-colors">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<p class="text-xs font-bold text-slate-900 dark:text-white">{featureLabel(key)}</p>
											<span class="text-[10px] font-mono text-slate-400">({key})</span>
										</div>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-relaxed">
											{featureDescription(key)}
										</p>
									</div>
									<Switch checked={isOn} onCheckedChange={() => toggleTypeFlag(key)} />
								</div>
							{/each}
						</div>
					</Card>
				{/each}
			</div>
		{/if}

		<!-- Sticky Unsaved Changes Bar -->
		{#if typeFlagsDirty}
			<div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-40 w-[92%] max-w-xl rounded-2xl bg-slate-900 dark:bg-slate-800 text-white px-5 py-3.5 shadow-2xl border border-slate-700 flex items-center justify-between gap-3">
				<div class="flex items-center gap-2 text-xs font-bold">
					<span class="w-2 h-2 rounded-full bg-amber-400 animate-pulse"></span>
					<span>{isBn ? 'পরিবর্তনগুলো এখনও সেভ করা হয়নি' : 'You have unsaved feature changes'}</span>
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
						{isBn ? 'বাতিল' : 'Discard'}
					</Button>
					<Button
						type="button"
						size="sm"
						disabled={typeFlagsSaving}
						onclick={saveTypeFlags}
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold rounded-xl cursor-pointer"
					>
						{#if typeFlagsSaving}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<Save class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{isBn ? 'সেভ করুন' : 'Save Changes'}
					</Button>
				</div>
			</div>
		{/if}
	{:else}
		<!-- Tab 2: Merchant Override -->
		<div class="p-3.5 rounded-2xl border border-sky-200/80 dark:border-sky-900/50 bg-sky-50/70 dark:bg-sky-950/20 flex items-start gap-3 text-xs text-sky-900 dark:text-sky-200">
			<Info class="w-4 h-4 text-sky-600 shrink-0 mt-0.5" />
			<p class="leading-relaxed">
				{isBn
					? 'মার্চেন্ট ওভাররাইড বিজনেস টাইপের ডিফল্টের চেয়ে বেশি অগ্রাধিকার পায়। Force ON করলে ফিচারটি ওই মার্চেন্টের সাইডবারে আনলক হবে; Force OFF করলে হাইড ও ব্লক হবে; Default-এ রাখলে বিজনেস টাইপের ডিফল্ট কাজ করবে।'
					: 'Per-merchant overrides take priority over Business Type Defaults. Force ON unlocks a feature for this store; Force OFF hides & blocks it; Default restores the business-type setting.'}
			</p>
		</div>

		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
			<!-- Left Column: Live Merchant Picker -->
			<Card class="lg:col-span-4 rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
				<div class="p-4 border-b border-slate-100 dark:border-slate-800 space-y-3">
					<div class="flex items-center justify-between">
						<h2 class="text-xs font-black uppercase tracking-wider text-slate-500">
							{isBn ? 'মার্চেন্ট নির্বাচন করুন' : 'Select Merchant'}
						</h2>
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

					<div class="relative">
						<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
						<input
							bind:value={merchantSearch}
							oninput={onSearchInput}
							placeholder={isBn ? 'নাম, ফোন বা টাইপ দিয়ে খুঁজুন...' : 'Search by name, phone or type...'}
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
							{isBn ? 'সব মার্চেন্ট' : 'All Stores'}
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
							{isBn ? 'শুধু ওভাররাইড যুক্ত' : 'With Overrides'}
						</button>
					</div>
				</div>

				<div class="max-h-[540px] overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
					{#if merchantSearching && merchantResults.length === 0}
						<div class="p-8 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
							<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
							<span>{isBn ? 'খোঁজা হচ্ছে...' : 'Loading merchants...'}</span>
						</div>
					{:else if merchantResults.length === 0}
						<div class="p-8 text-center text-xs text-slate-400">
							{isBn ? 'কোনো মার্চেন্ট পাওয়া যায়নি' : 'No merchants found'}
						</div>
					{:else}
						{#each merchantResults as m (m.id)}
							{@const isPicked = selectedMerchant?.id === m.id}
							<button
								type="button"
								onclick={() => selectMerchant(m)}
								class="w-full text-left p-3.5 flex items-center justify-between gap-2.5 transition-colors cursor-pointer {isPicked
									? 'bg-[#5B4DFF]/10 border-l-4 border-[#5B4DFF]'
									: 'hover:bg-slate-50 dark:hover:bg-slate-800/40'}"
							>
								<div class="min-w-0">
									<div class="font-bold text-xs text-slate-900 dark:text-white truncate">
										{m.business_name}
									</div>
									<div class="flex items-center gap-1.5 mt-1 flex-wrap">
										<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px] font-semibold text-slate-600 dark:text-slate-300 capitalize">
											{m.business_type}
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
							{isBn ? 'বাম পাশ থেকে একজন মার্চেন্ট সিলেক্ট করুন' : 'Select a merchant from the list'}
						</p>
						<p class="text-xs text-slate-400 max-w-sm mx-auto">
							{isBn
								? 'মার্চেন্ট সিলেক্ট করলে তার সব ফিচারের ডিফল্ট ও কাস্টম ওভাররাইড এক ক্লিকেই কন্ট্রোল করতে পারবেন।'
								: 'Once selected, you can toggle any feature between Default, Force ON, or Force OFF in a single click.'}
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
									<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 text-[10px] font-bold capitalize">
										{selectedMerchant.business_type}
									</Badge>
									{#if activeOverrideCount > 0}
										<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 text-[10px] font-bold">
											<Sparkles class="w-3 h-3 mr-1" />
											{activeOverrideCount} {isBn ? 'কাস্টম ওভাররাইড' : 'custom overrides'}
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
										placeholder={isBn ? 'ফিচার খুঁজুন...' : 'Filter features...'}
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
										{isBn ? 'সব রিসেট' : 'Reset All'}
									</Button>
								{/if}
							</div>
						</div>
					</Card>

					{#if merchantOverridesLoading}
						<div class="py-16 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
							<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
							<span>{isBn ? 'ফিচার ওভাররাইড লোড হচ্ছে...' : 'Loading overrides...'}</span>
						</div>
					{:else}
						<div class="space-y-4">
							{#each filteredGroups as group (group.labelEn)}
								<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
									<div class="px-4 py-3 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40">
										<h3 class="text-xs font-black uppercase tracking-wider text-slate-600 dark:text-slate-300">
											{isBn ? group.labelBn : group.labelEn}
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
														{isBn ? 'ডিফল্ট' : 'Default'} ({defVal ? 'ON' : 'OFF'})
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
	{/if}
</div>
