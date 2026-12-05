<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Save, Search, RotateCcw, ToggleLeft, ToggleRight, Shield, X, Info } from 'lucide-svelte';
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
		live_kds: {
			en: 'Main merchant dashboard & live incoming orders (/merchant)',
			bn: 'মূল মার্চেন্ট ড্যাশবোর্ড ও লাইভ ইনকামিং অর্ডার (/merchant)'
		},
		kanban_kds: {
			en: 'Dedicated kitchen/packing Kanban board (/merchant/kds)',
			bn: 'আলাদা কিচেন / প্যাকিং কানবান বোর্ড (/merchant/kds)'
		},
		orders: {
			en: 'Past & active order list, filters, and receipts (/merchant/orders)',
			bn: 'চলমান ও পূর্ববর্তী অর্ডার তালিকা ও রিসিপ্ট (/merchant/orders)'
		},
		book_rider: {
			en: 'On-demand courier / delivery partner dispatch (/merchant/deliveries)',
			bn: 'অর্ডার ও পার্সেলের জন্য কুরিয়ার / ডেলিভারি বয় বুকিং (/merchant/deliveries)'
		},
		menu: {
			en: 'Catalog items, prices, modifiers & stock toggles (/merchant/menu)',
			bn: 'আইটেম, দাম, অপশন ও স্টক চালু/বন্ধ (/merchant/menu)'
		},
		dine_in: {
			en: 'Table reservations & QR dine-in ordering (/merchant/reservations)',
			bn: 'টেবিল রিজার্ভেশন ও QR ডাইন-ইন অর্ডার (/merchant/reservations)'
		},
		floor_live: {
			en: 'Real-time table occupancy & dine-in service view (/merchant/floor-live)',
			bn: 'লাইভ টেবিল স্ট্যাটাস ও ডাইন-ইন সার্ভিস ভিউ (/merchant/floor-live)'
		},
		floor_plan: {
			en: 'Visual floor layout & table designer (/merchant/floor-plan)',
			bn: 'ফ্লোর লেআউট ও টেবিল ডিজাইনার (/merchant/floor-plan)'
		},
		prescription_vault: {
			en: 'Rx prescription upload & pharmacist verification (/merchant/prescription-vault)',
			bn: 'প্রেসক্রিপশন আপলোড ও ফার্মাসিস্ট যাচাই (/merchant/prescription-vault)'
		},
		returns: {
			en: 'Return requests, inspection & refund approvals (/merchant/returns)',
			bn: 'রিটার্ন রিকোয়েস্ট, যাচাই ও রিফান্ড অনুমোদন (/merchant/returns)'
		},
		subscriptions: {
			en: 'Recurring boxes, meal plans & allergen tags (/merchant/subscriptions)',
			bn: 'সাবস্ক্রিপশন বক্স, মিল প্ল্যান ও অ্যালার্জেন (/merchant/subscriptions)'
		},
		reels: {
			en: 'Short product videos & live shopping streams (/merchant/reels)',
			bn: 'শর্ট ভিডিও রিলস ও লাইভ শপিং (/merchant/reels)'
		},
		ads: {
			en: 'Sponsored search & feed ad campaigns (/merchant/ads)',
			bn: 'স্পনসরড অ্যাড ক্যাম্পেইন ও ROAS (/merchant/ads)'
		},
		pricing_ai: {
			en: 'Dynamic AI pricing & surplus waste rescue (/merchant/pricing-ai)',
			bn: 'AI ডাইনামিক প্রাইসিং ও ওয়েস্ট রেসকিউ (/merchant/pricing-ai)'
		},
		copilot: {
			en: 'AI business assistant for copy, insights & replies (/merchant/ai-copilot)',
			bn: 'AI অ্যাসিস্ট্যান্ট — ইনসাইট, কপি ও রিভিউ রিপ্লাই (/merchant/ai-copilot)'
		},
		promotions: {
			en: 'Coupons, discounts & flash deals (/merchant/promotions)',
			bn: 'কুপন, ডিসকাউন্ট ও ফ্ল্যাশ অফার (/merchant/promotions)'
		},
		analytics: {
			en: 'Sales, conversion & revenue reports (/merchant/analytics)',
			bn: 'সেলস, কনভার্সন ও রেভিনিউ রিপোর্ট (/merchant/analytics)'
		},
		tutorials: {
			en: 'Merchant onboarding & training videos (/merchant/tutorials)',
			bn: 'মার্চেন্ট ট্রেনিং ও গাইড ভিডিও (/merchant/tutorials)'
		},
		payouts: {
			en: 'Settlement ledger, balance & withdrawal requests (/merchant/payouts)',
			bn: 'পেআউট ব্যালেন্স, লেজার ও উইথড্র (/merchant/payouts)'
		},
		inventory: {
			en: 'SKU stock levels, alerts & replenishment (/merchant/inventory)',
			bn: 'স্টক লেভেল, লো-স্টক অ্যালার্ট ও ইনভেন্টরি (/merchant/inventory)'
		},
		reviews: {
			en: 'Customer ratings & merchant replies (/merchant/reviews)',
			bn: 'কাস্টমার রেটিং ও রিভিউ রিপ্লাই (/merchant/reviews)'
		},
		staff: {
			en: 'Team members & role-based portal access (/merchant/staff)',
			bn: 'স্টাফ অ্যাকাউন্ট ও রোল-ভিত্তিক অ্যাক্সেস (/merchant/staff)'
		},
		import_export: {
			en: 'Bulk CSV/Excel catalog import & export (/merchant/import-export)',
			bn: 'বাল্ক CSV/Excel ক্যাটালগ ইমপোর্ট ও এক্সপোর্ট (/merchant/import-export)'
		},
		global_shipping: {
			en: 'Cross-border shipping zones & customs (/merchant/global-shipping)',
			bn: 'আন্তর্জাতিক শিপিং জোন ও রেট (/merchant/global-shipping)'
		},
		settings: {
			en: 'Store profile, hours, delivery & print settings (/merchant/settings)',
			bn: 'স্টোর প্রোফাইল, সময়সূচি ও প্রিন্ট সেটিংস (/merchant/settings)'
		},
		support: {
			en: 'Partner helpdesk tickets & helpline (/merchant/support)',
			bn: 'পার্টনার সাপোর্ট টিকেট ও হেল্পলাইন (/merchant/support)'
		},
		onboarding: {
			en: 'KYC documents & verification checklist (/merchant/onboarding)',
			bn: 'KYC ডকুমেন্ট ও ভেরিফিকেশন ধাপ (/merchant/onboarding)'
		}
	};

	function featureLabel(key: string): string {
		const lbl = FEATURE_LABELS[key];
		if (!lbl) return key;
		return isBn ? lbl.bn : lbl.en;
	}

	function featureDescription(key: string): string {
		const desc = FEATURE_DESCRIPTIONS[key];
		if (!desc) return '';
		return isBn ? desc.bn : desc.en;
	}

	// ─── State ───

	type Tab = 'type_defaults' | 'merchant_override';
	let activeTab = $state<Tab>('type_defaults');

	const businessTypes = $derived(getAllBusinessTypes());
	let selectedTypeId = $state(businessTypes[0]?.id ?? 'restaurant');

	let typeFlags = $state<Record<string, boolean>>({});
	let typeFlagsLoading = $state(false);
	let typeFlagsSaving = $state(false);
	let typeFlagsDirty = $state(false);

	let merchantSearch = $state('');
	let merchantResults = $state<Array<{ id: string; business_name: string; business_type: string }>>([]);
	let merchantSearching = $state(false);
	let selectedMerchant = $state<{ id: string; business_name: string; business_type: string } | null>(null);
	let merchantOverrides = $state<Record<string, boolean | null>>({});
	let merchantOverridesLoading = $state(false);
	let merchantOverridesSaving = $state(false);
	let addOverrideKey = $state('');

	// ─── Tab 1: Business Type Defaults ───

	async function loadTypeFlags(typeId: string) {
		typeFlagsLoading = true;
		typeFlagsDirty = false;
		try {
			const res = await api.get<any>(`/admin/feature-flags?business_type=${typeId}`);
			if (res.success && Array.isArray(res.data)) {
				const map: Record<string, boolean> = {};
				for (const f of res.data) {
					map[f.feature_key] = f.enabled;
				}
				typeFlags = map;
			} else {
				buildDefaultFlags(typeId);
			}
		} catch {
			buildDefaultFlags(typeId);
			toast.warning(isBn ? 'ফিচার ফ্ল্যাগ লোড করা যায়নি, ডিফল্ট দেখানো হচ্ছে' : 'Could not load feature flags, showing defaults');
		} finally {
			typeFlagsLoading = false;
		}
	}

	function buildDefaultFlags(typeId: string) {
		const config = getBusinessTypeConfig(typeId);
		const allKeys = FEATURE_GROUPS.flatMap((g) => g.keys);
		const hiddenSet = new Set(
			config.hiddenMenuPaths.map((p) => {
				const map: Record<string, string> = {
					'/merchant/reservations': 'dine_in',
					'/merchant/floor-live': 'floor_live',
					'/merchant/floor-plan': 'floor_plan',
					'/merchant/subscriptions': 'subscriptions'
				};
				return map[p] ?? '';
			}).filter(Boolean)
		);
		const map: Record<string, boolean> = {};
		for (const key of allKeys) {
			map[key] = !hiddenSet.has(key);
		}
		typeFlags = map;
	}

	function toggleTypeFlag(key: string) {
		typeFlags = { ...typeFlags, [key]: !typeFlags[key] };
		typeFlagsDirty = true;
	}

	async function saveTypeFlags() {
		typeFlagsSaving = true;
		try {
			for (const [key, enabled] of Object.entries(typeFlags)) {
				await api.put('/admin/feature-flags', {
					business_type: selectedTypeId,
					feature_key: key,
					enabled
				});
			}
			typeFlagsDirty = false;
			toast.success(isBn ? 'ফিচার ফ্ল্যাগ সেভ হয়েছে' : 'Feature flags saved');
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
		if (merchantSearch.trim().length < 2) {
			merchantResults = [];
			return;
		}
		searchTimer = setTimeout(() => searchMerchants(), 400);
	}

	async function searchMerchants() {
		merchantSearching = true;
		try {
			const res = await api.get<any>(`/admin/merchants?search=${encodeURIComponent(merchantSearch.trim())}&limit=10`);
			if (res.success && Array.isArray(res.data)) {
				merchantResults = res.data.map((m: any) => ({
					id: m.id,
					business_name: m.business_name ?? m.name ?? 'Unknown',
					business_type: m.business_type ?? 'restaurant'
				}));
			}
		} catch {
			toast.warning(isBn ? 'মার্চেন্ট সার্চ ব্যর্থ' : 'Merchant search failed');
		} finally {
			merchantSearching = false;
		}
	}

	async function selectMerchant(m: { id: string; business_name: string; business_type: string }) {
		selectedMerchant = m;
		merchantResults = [];
		merchantSearch = '';
		merchantOverridesLoading = true;
		try {
			const res = await api.get<any>(`/admin/merchants/${m.id}/features`);
			if (res.success && Array.isArray(res.data)) {
				const map: Record<string, boolean | null> = {};
				for (const f of res.data) {
					map[f.feature_key] = f.enabled;
				}
				merchantOverrides = map;
			} else {
				merchantOverrides = {};
			}
		} catch {
			merchantOverrides = {};
			toast.warning(isBn ? 'ওভাররাইড লোড করা যায়নি' : 'Could not load overrides');
		} finally {
			merchantOverridesLoading = false;
		}
	}

	function clearMerchant() {
		selectedMerchant = null;
		merchantOverrides = {};
	}

	function addOverride() {
		if (!addOverrideKey || addOverrideKey in merchantOverrides) return;
		merchantOverrides = { ...merchantOverrides, [addOverrideKey]: true };
		addOverrideKey = '';
	}

	function toggleOverride(key: string) {
		const current = merchantOverrides[key];
		merchantOverrides = { ...merchantOverrides, [key]: current === true ? false : true };
	}

	async function removeOverride(key: string) {
		if (!selectedMerchant) return;
		try {
			await api.delete(`/admin/merchants/${selectedMerchant.id}/features/${key}`);
			const { [key]: _, ...rest } = merchantOverrides;
			merchantOverrides = rest;
			toast.success(isBn ? 'ওভাররাইড রিমুভ হয়েছে' : 'Override removed');
		} catch {
			toast.error(isBn ? 'রিমুভ ব্যর্থ' : 'Failed to remove');
		}
	}

	async function saveMerchantOverrides() {
		if (!selectedMerchant) return;
		merchantOverridesSaving = true;
		try {
			for (const [key, enabled] of Object.entries(merchantOverrides)) {
				if (enabled !== null) {
					await api.put(`/admin/merchants/${selectedMerchant.id}/features`, {
						feature_key: key,
						enabled
					});
				}
			}
			toast.success(isBn ? 'ওভাররাইড সেভ হয়েছে' : 'Overrides saved');
		} catch {
			toast.error(isBn ? 'সেভ করতে ব্যর্থ' : 'Failed to save');
		} finally {
			merchantOverridesSaving = false;
		}
	}

	let availableOverrideKeys = $derived(
		FEATURE_GROUPS.flatMap((g) => g.keys).filter((k) => !(k in merchantOverrides))
	);

	// ─── Lifecycle ───

	onMount(() => {
		businessTypeRegistry.load(true);
		loadTypeFlags(selectedTypeId);
	});

	function switchType(typeId: string) {
		selectedTypeId = typeId;
		loadTypeFlags(typeId);
	}
</script>

<svelte:head>
	<title>{isBn ? 'ফিচার ম্যানেজমেন্ট' : 'Feature Management'} - Admin</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 p-4 sm:p-6">
	<!-- Header -->
	<div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
				<Shield class="mr-2 inline-block h-6 w-6 text-emerald-600" />
				{isBn ? 'ফিচার ম্যানেজমেন্ট' : 'Feature Management'}
			</h1>
			<p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
				{isBn ? 'বিজনেস টাইপ অনুযায়ী ফিচার কন্ট্রোল করুন' : 'Control features by business type and per merchant'}
			</p>
		</div>
	</div>

	<!-- Tabs -->
	<div class="flex gap-1 rounded-lg border border-slate-200 bg-slate-50 p-1 dark:border-slate-700 dark:bg-slate-800">
		<button
			class="flex-1 rounded-md px-4 py-2 text-sm font-medium transition-all {activeTab === 'type_defaults'
				? 'bg-white text-emerald-700 shadow-sm dark:bg-slate-700 dark:text-emerald-400'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'}"
			onclick={() => (activeTab = 'type_defaults')}
		>
			{isBn ? 'টাইপ ডিফল্ট' : 'Type Defaults'}
		</button>
		<button
			class="flex-1 rounded-md px-4 py-2 text-sm font-medium transition-all {activeTab === 'merchant_override'
				? 'bg-white text-emerald-700 shadow-sm dark:bg-slate-700 dark:text-emerald-400'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white'}"
			onclick={() => (activeTab = 'merchant_override')}
		>
			{isBn ? 'মার্চেন্ট ওভাররাইড' : 'Merchant Override'}
		</button>
	</div>

	<!-- Tab 1: Type Defaults -->
	{#if activeTab === 'type_defaults'}
		<Card>
			<CardHeader>
				<CardTitle>{isBn ? 'বিজনেস টাইপ সিলেক্ট করুন' : 'Select Business Type'}</CardTitle>
			</CardHeader>
			<CardContent>
				<div class="flex flex-wrap gap-2">
					{#each businessTypes as bt}
						<button
							class="inline-flex items-center gap-2 rounded-lg border px-4 py-2.5 text-sm font-medium transition-all {selectedTypeId === bt.id
								? 'border-emerald-500 bg-emerald-50 text-emerald-700 shadow-sm dark:border-emerald-600 dark:bg-emerald-950 dark:text-emerald-300'
								: 'border-slate-200 bg-white text-slate-700 hover:border-slate-300 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'}"
							onclick={() => switchType(bt.id)}
						>
							<bt.icon class="h-4 w-4" />
							{isBn ? bt.labelBn : bt.labelEn}
						</button>
					{/each}
				</div>
			</CardContent>
		</Card>

		{#if typeFlagsLoading}
			<div class="flex items-center justify-center py-12">
				<div class="h-8 w-8 animate-spin rounded-full border-4 border-emerald-200 border-t-emerald-600"></div>
			</div>
		{:else}
			<div class="space-y-4">
				{#each FEATURE_GROUPS as group}
					<Card>
						<CardHeader class="pb-3">
							<CardTitle class="text-base">{isBn ? group.labelBn : group.labelEn}</CardTitle>
						</CardHeader>
						<CardContent>
							<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
								{#each group.keys as key}
									<button
										class="flex items-start justify-between gap-3 rounded-lg border px-4 py-3 text-left transition-all {typeFlags[key]
											? 'border-emerald-200 bg-emerald-50 dark:border-emerald-800 dark:bg-emerald-950'
											: 'border-rose-200 bg-rose-50 dark:border-rose-800 dark:bg-rose-950'}"
										onclick={() => toggleTypeFlag(key)}
									>
										<div class="min-w-0">
											<span class="block text-sm font-medium {typeFlags[key] ? 'text-emerald-800 dark:text-emerald-200' : 'text-rose-800 dark:text-rose-200'}">
												{featureLabel(key)}
											</span>
											{#if featureDescription(key)}
												<span class="mt-0.5 block text-[11px] leading-snug {typeFlags[key] ? 'text-emerald-700/80 dark:text-emerald-300/80' : 'text-rose-700/80 dark:text-rose-300/80'}">
													{featureDescription(key)}
												</span>
											{/if}
										</div>
										{#if typeFlags[key]}
											<ToggleRight class="mt-0.5 h-5 w-5 shrink-0 text-emerald-600 dark:text-emerald-400" />
										{:else}
											<ToggleLeft class="mt-0.5 h-5 w-5 shrink-0 text-rose-400 dark:text-rose-500" />
										{/if}
									</button>
								{/each}
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>

			<div class="flex items-center justify-between rounded-lg border border-slate-200 bg-white p-4 dark:border-slate-700 dark:bg-slate-800">
				<div class="flex items-center gap-2">
					{#if typeFlagsDirty}
						<Badge class="bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300">
							{isBn ? 'পরিবর্তন আছে' : 'Unsaved changes'}
						</Badge>
					{/if}
				</div>
				<div class="flex gap-2">
					<Button variant="outline" size="sm" onclick={() => loadTypeFlags(selectedTypeId)} disabled={typeFlagsSaving}>
						<RotateCcw class="mr-1.5 h-4 w-4" />
						{isBn ? 'রিসেট' : 'Reset'}
					</Button>
					<Button size="sm" onclick={saveTypeFlags} disabled={typeFlagsSaving || !typeFlagsDirty}>
						{#if typeFlagsSaving}
							<div class="mr-1.5 h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></div>
						{:else}
							<Save class="mr-1.5 h-4 w-4" />
						{/if}
						{isBn ? 'সেভ করুন' : 'Save'}
					</Button>
				</div>
			</div>
		{/if}
	{/if}

	<!-- Tab 2: Merchant Override -->
	{#if activeTab === 'merchant_override'}
		<div class="flex items-start gap-3 rounded-xl border border-sky-200 bg-sky-50/80 p-4 text-sky-900 dark:border-sky-800 dark:bg-sky-950/60 dark:text-sky-100">
			<Info class="mt-0.5 h-5 w-5 shrink-0 text-sky-600 dark:text-sky-400" />
			<div class="space-y-1 text-xs leading-relaxed">
				<p class="font-semibold text-sm">
					{isBn ? 'মার্চেন্ট ওভাররাইড কীভাবে কাজ করে?' : 'How per-merchant overrides work'}
				</p>
				<p class="text-sky-800/90 dark:text-sky-200/90">
					{isBn
						? 'মার্চেন্ট ওভাররাইড বিজনেস টাইপের ডিফল্ট সেটিংসকে অতিক্রম করে। কোনো হিডেন ফিচার চালু (ON) করলে সেটি এই মার্চেন্টের সাইডবারে দেখা যাবে ও ব্যবহার করা যাবে; বন্ধ (OFF) করলে সাইডবার থেকে লুকিয়ে যাবে এবং সরাসরি URL অ্যাক্সেসও ব্লক হবে। ওভাররাইড মুছে ফেললে আবার টাইপ ডিফল্ট প্রযোজ্য হবে।'
						: 'Per-merchant overrides take priority over Business Type Defaults. Turning a feature ON unlocks it in the merchant sidebar even if hidden by their business type; turning it OFF hides it from the sidebar and blocks direct URL access. Removing an override restores the business-type default.'}
				</p>
			</div>
		</div>

		<Card>
			<CardHeader>
				<CardTitle>{isBn ? 'মার্চেন্ট সার্চ' : 'Search Merchant'}</CardTitle>
			</CardHeader>
			<CardContent>
				{#if selectedMerchant}
					<div class="flex items-center justify-between rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 dark:border-emerald-800 dark:bg-emerald-950">
						<div>
							<span class="font-medium text-emerald-800 dark:text-emerald-200">{selectedMerchant.business_name}</span>
							<Badge class="ml-2 bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-300">{selectedMerchant.business_type}</Badge>
						</div>
						<button onclick={clearMerchant} class="rounded p-1 text-slate-400 hover:text-rose-500">
							<X class="h-4 w-4" />
						</button>
					</div>
				{:else}
					<div class="relative">
						<Search class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
						<input
							type="text"
							class="w-full rounded-lg border border-slate-200 bg-white py-2.5 pl-10 pr-4 text-sm focus:border-emerald-500 focus:outline-none focus:ring-1 focus:ring-emerald-500 dark:border-slate-600 dark:bg-slate-800 dark:text-white"
							placeholder={isBn ? 'নাম বা ফোন দিয়ে সার্চ করুন...' : 'Search by name or phone...'}
							bind:value={merchantSearch}
							oninput={onSearchInput}
						/>
						{#if merchantSearching}
							<div class="absolute right-3 top-1/2 -translate-y-1/2">
								<div class="h-4 w-4 animate-spin rounded-full border-2 border-emerald-300 border-t-emerald-600"></div>
							</div>
						{/if}
					</div>

					{#if merchantResults.length > 0}
						<div class="mt-2 max-h-60 overflow-y-auto rounded-lg border border-slate-200 bg-white dark:border-slate-700 dark:bg-slate-800">
							{#each merchantResults as m}
								<button
									class="flex w-full items-center justify-between border-b border-slate-100 px-4 py-3 text-left text-sm transition-colors last:border-0 hover:bg-slate-50 dark:border-slate-700 dark:hover:bg-slate-700"
									onclick={() => selectMerchant(m)}
								>
									<span class="font-medium text-slate-800 dark:text-slate-200">{m.business_name}</span>
									<Badge class="bg-slate-100 text-slate-500 dark:bg-slate-600 dark:text-slate-300">{m.business_type}</Badge>
								</button>
							{/each}
						</div>
					{/if}
				{/if}
			</CardContent>
		</Card>

		{#if selectedMerchant}
			{#if merchantOverridesLoading}
				<div class="flex items-center justify-center py-12">
					<div class="h-8 w-8 animate-spin rounded-full border-4 border-emerald-200 border-t-emerald-600"></div>
				</div>
			{:else}
				<Card>
					<CardHeader class="pb-3">
						<div class="flex items-center justify-between">
							<CardTitle class="text-base">
								{isBn ? 'ফিচার ওভাররাইড' : 'Feature Overrides'}
								{#if Object.keys(merchantOverrides).length > 0}
									<Badge class="ml-2 bg-emerald-100 text-emerald-700 dark:bg-emerald-900 dark:text-emerald-300">{Object.keys(merchantOverrides).length}</Badge>
								{/if}
							</CardTitle>
						</div>
						<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
							{isBn ? 'খালি = টাইপ ডিফল্ট ব্যবহার হবে। ওভাররাইড যোগ করলে সেটা প্রাধান্য পাবে।' : 'No override = uses type default. Added overrides take priority.'}
						</p>
					</CardHeader>
					<CardContent>
						{#if Object.keys(merchantOverrides).length === 0}
							<p class="py-6 text-center text-sm text-slate-400 dark:text-slate-500">
								{isBn ? 'কোনো ওভাররাইড নেই। নিচ থেকে যোগ করুন।' : 'No overrides. Add one below.'}
							</p>
						{:else}
							<div class="space-y-2">
								{#each Object.entries(merchantOverrides) as [key, enabled]}
									<div class="flex items-center justify-between gap-3 rounded-lg border px-4 py-3 {enabled ? 'border-emerald-200 bg-emerald-50 dark:border-emerald-800 dark:bg-emerald-950' : 'border-rose-200 bg-rose-50 dark:border-rose-800 dark:bg-rose-950'}">
										<div class="min-w-0">
											<span class="block text-sm font-medium {enabled ? 'text-emerald-800 dark:text-emerald-200' : 'text-rose-800 dark:text-rose-200'}">
												{featureLabel(key)}
											</span>
											{#if featureDescription(key)}
												<span class="mt-0.5 block text-[11px] leading-snug {enabled ? 'text-emerald-700/80 dark:text-emerald-300/80' : 'text-rose-700/80 dark:text-rose-300/80'}">
													{featureDescription(key)}
												</span>
											{/if}
										</div>
										<div class="flex items-center gap-2">
											<button onclick={() => toggleOverride(key)} class="rounded p-1 transition-colors hover:bg-white/50 dark:hover:bg-black/20">
												{#if enabled}
													<ToggleRight class="h-5 w-5 text-emerald-600 dark:text-emerald-400" />
												{:else}
													<ToggleLeft class="h-5 w-5 text-rose-400 dark:text-rose-500" />
												{/if}
											</button>
											<button onclick={() => removeOverride(key)} class="rounded p-1 text-slate-400 transition-colors hover:text-rose-500">
												<X class="h-4 w-4" />
											</button>
										</div>
									</div>
								{/each}
							</div>
						{/if}

						<div class="mt-4 flex gap-2">
							<select
								class="flex-1 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none dark:border-slate-600 dark:bg-slate-800 dark:text-white"
								bind:value={addOverrideKey}
							>
								<option value="">{isBn ? 'ফিচার সিলেক্ট করুন...' : 'Select feature...'}</option>
								{#each availableOverrideKeys as key}
									<option value={key}>{featureLabel(key)}</option>
								{/each}
							</select>
							<Button variant="outline" size="sm" onclick={addOverride} disabled={!addOverrideKey}>
								{isBn ? '+ যোগ করুন' : '+ Add'}
							</Button>
						</div>
					</CardContent>
				</Card>

				<div class="flex justify-end">
					<Button size="sm" onclick={saveMerchantOverrides} disabled={merchantOverridesSaving || Object.keys(merchantOverrides).length === 0}>
						{#if merchantOverridesSaving}
							<div class="mr-1.5 h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></div>
						{:else}
							<Save class="mr-1.5 h-4 w-4" />
						{/if}
						{isBn ? 'সেভ করুন' : 'Save Overrides'}
					</Button>
				</div>
			{/if}
		{:else}
			<div class="flex flex-col items-center justify-center py-16 text-slate-400 dark:text-slate-500">
				<Search class="mb-3 h-10 w-10" />
				<p class="text-sm">{isBn ? 'উপরে সার্চ করে একটি মার্চেন্ট সিলেক্ট করুন' : 'Search and select a merchant above'}</p>
			</div>
		{/if}
	{/if}
</div>
