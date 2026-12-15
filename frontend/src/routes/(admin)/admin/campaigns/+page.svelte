<script lang="ts">
	import { onMount } from 'svelte';
	import { page as pageStore } from '$app/state';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ClaimableOffersTab from './_components/ClaimableOffersTab.svelte';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import ConfirmDialog from '../dispatch/_components/ConfirmDialog.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { cleanMojibake } from '$lib/utils/clean-mojibake';
	import { normalizeCouponPercent } from '$lib/utils/voucher-format';
	import { i18n, t, formatNumber } from '$lib/i18n';
	import { country } from '$lib/stores/country.svelte';
	import {
		BadgeDollarSign,
		RefreshCw,
		PlusCircle,
		Tag,
		Clock,
		TrendingUp,
		Users,
		Copy,
		Search,
		Pencil,
		Trash2,
		Sparkles,
		Globe,
		X,
		Calendar
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let view = $state<'campaigns' | 'offers'>('campaigns');

	interface CouponCountryMeta {
		id?: string;
		code?: string;
		currency_code?: string;
		currency_symbol?: string;
		currency_decimals?: number;
	}

	interface Coupon {
		id: string;
		code: string;
		title: string;
		title_bn?: string;
		description?: string;
		type: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
		max_uses_total?: number;
		max_uses_per_user: number;
		used_count: number;
		applicable_to?: string;
		starts_at: string;
		expires_at: string;
		is_active: boolean;
		country_id?: string | null;
		country?: CouponCountryMeta | null;
	}

	interface AdminCampaign {
		id: string;
		name: string;
		campaign_type: string;
		description?: string | null;
		discount_type: string;
		discount_value: number;
		min_order: number; // paisa
		max_discount?: number | null; // paisa
		budget: number; // paisa
		spent: number; // paisa
		usage_limit?: number | null;
		used_count: number;
		coupon_code?: string | null;
		target_audience?: string;
		is_active: boolean;
		starts_at: string;
		ends_at: string;
		created_at: string;
	}

	interface CouponListResponse {
		coupons: Coupon[];
		total: number;
	}

	let coupons = $state<Coupon[]>([]);
	let adminCampaigns = $state<AdminCampaign[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let page = $state(1);
	const limit = 25;

	type DiscountKind = 'percentage' | 'fixed' | 'free_delivery' | 'bogo' | 'cashback';

	// Search & filters
	let searchQuery = $state('');
	let statusTab = $state<'all' | 'active' | 'paused' | 'expired'>('all');
	let typeFilter = $state<'all' | DiscountKind>('all');

	const typeFilterOptions = $derived<FilterOption[]>([
		{ value: 'percentage', label: t('percentage'), dotColor: 'indigo' },
		{ value: 'fixed', label: t('ui_flat_amount'), dotColor: 'emerald' },
		{ value: 'free_delivery', label: t('free_delivery'), dotColor: 'slate' },
		{ value: 'bogo', label: t('bogo_discount'), dotColor: 'amber' },
		{ value: 'cashback', label: t('cashback_reward'), dotColor: 'emerald' }
	]);

	async function toggleCampaign(camp: AdminCampaign) {
		const next = !camp.is_active;
		try {
			const res = await api.put(`/admin/campaigns/${camp.id}`, { is_active: next });
			if (res.success) {
				camp.is_active = next;
				adminCampaigns = [...adminCampaigns];
				// Also reflect immediately in synced coupon row if present
				if (camp.coupon_code) {
					const upper = camp.coupon_code.toUpperCase();
					coupons = coupons.map((cp) =>
						cp.code.toUpperCase() === upper ? { ...cp, is_active: next } : cp
					);
				}
				toast.success(next ? t('campaign_activated') : t('campaign_deactivated'));
			}
		} catch {
			toast.error(t('status_update_failed'));
		}
	}

	async function toggleCouponActive(coupon: Coupon) {
		const next = !coupon.is_active;
		try {
			const res = await api.put(`/admin/coupons/${coupon.id}/active`, { active: next });
			if (res.success) {
				coupon.is_active = next;
				coupons = [...coupons];
				toast.success(
					next
						? t('ui_coupon_activated', { p0: coupon.code })
						: t('ui_coupon_deactivated', { p0: coupon.code })
				);
			}
		} catch {
			toast.error(t('failed_to_deactivate_coupon'));
		}
	}

	// Styled confirmation for deleting a campaign
	type Pending = { kind: 'campaign'; id: string; name: string };
	let pending = $state<Pending | null>(null);
	let pendingBusy = $state(false);

	function deleteCampaign(camp: AdminCampaign) {
		pending = { kind: 'campaign', id: camp.id, name: camp.name || camp.coupon_code || '' };
	}

	async function confirmPending() {
		const p = pending;
		if (!p || pendingBusy) return;
		pendingBusy = true;
		try {
			const res = await api.delete(`/admin/campaigns/${p.id}`);
			if (res.success) {
				toast.success(t('campaign_deleted_successfully'));
				pending = null;
				await loadCoupons();
			}
		} catch {
			toast.error(t('failed_to_delete'));
		} finally {
			pendingBusy = false;
		}
	}

	function isExpired(iso?: string | null): boolean {
		if (!iso) return false;
		const ts = Date.parse(iso);
		return Number.isFinite(ts) && ts < Date.now();
	}

	function isLiveNow(active: boolean, startsAt?: string | null, endsAt?: string | null): boolean {
		if (!active) return false;
		const now = Date.now();
		if (startsAt && Date.parse(startsAt) > now) return false;
		if (endsAt && Date.parse(endsAt) < now) return false;
		return true;
	}

	const campaignCodeSet = $derived(
		new Set(
			adminCampaigns
				.map((c) => (c.coupon_code || '').trim().toUpperCase())
				.filter(Boolean)
		)
	);

	// KPI metrics
	const liveCampaignsCount = $derived(
		adminCampaigns.filter((c) => isLiveNow(c.is_active, c.starts_at, c.ends_at)).length +
			coupons.filter(
				(c) =>
					!campaignCodeSet.has(c.code.toUpperCase()) &&
					isLiveNow(c.is_active, c.starts_at, c.expires_at)
			).length
	);
	const totalUsed = $derived(
		adminCampaigns.reduce((sum, c) => sum + (c.used_count || 0), 0) +
			coupons
				.filter((c) => !campaignCodeSet.has(c.code.toUpperCase()))
				.reduce((sum, c) => sum + (c.used_count || 0), 0)
	);
	const totalBudgetBDT = $derived(
		Math.round(adminCampaigns.reduce((sum, c) => sum + (c.budget || 0), 0) / 100)
	);
	const inactiveOrExpiredCount = $derived(
		adminCampaigns.filter((c) => !c.is_active || isExpired(c.ends_at)).length +
			coupons.filter(
				(c) =>
					!campaignCodeSet.has(c.code.toUpperCase()) &&
					(!c.is_active || isExpired(c.expires_at))
			).length
	);

	function normalizeDiscountType(raw?: string): DiscountKind {
		const v = (raw || '').toLowerCase().trim();
		if (v === 'free_delivery') return 'free_delivery';
		if (v === 'fixed' || v === 'flat') return 'fixed';
		if (v === 'bogo' || v === 'buy_one_get_one' || v === 'buy_1_get_1') return 'bogo';
		if (v === 'cashback' || v === 'percentage_cashback') return 'cashback';
		return 'percentage';
	}

	function couponSymbol(c: Coupon): string {
		if (c.country?.currency_symbol) return c.country.currency_symbol;
		const match = c.country_id
			? country.countries.find((x) => x.id === c.country_id)
			: null;
		return match?.currency_symbol || country.current.currency_symbol;
	}

	function formatMinorMajor(minor: number | undefined | null): string {
		const val = Number(minor || 0) / 100;
		if (!Number.isFinite(val)) return '0';
		return Number.isInteger(val) ? formatNumber(val) : val.toFixed(2);
	}

	const filteredCampaigns = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return adminCampaigns.filter((c) => {
			const exp = isExpired(c.ends_at);
			if (statusTab === 'active' && (!c.is_active || exp)) return false;
			if (statusTab === 'paused' && (c.is_active || exp)) return false;
			if (statusTab === 'expired' && !exp) return false;
			if (typeFilter !== 'all' && normalizeDiscountType(c.discount_type) !== typeFilter) return false;
			if (!q) return true;
			return (
				(c.name || '').toLowerCase().includes(q) ||
				(c.coupon_code || '').toLowerCase().includes(q) ||
				cleanMojibake(c.description || '').toLowerCase().includes(q)
			);
		});
	});

	const filteredCoupons = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return coupons.filter((c) => {
			const exp = isExpired(c.expires_at);
			if (statusTab === 'active' && (!c.is_active || exp)) return false;
			if (statusTab === 'paused' && (c.is_active || exp)) return false;
			if (statusTab === 'expired' && !exp) return false;
			if (typeFilter !== 'all' && normalizeDiscountType(c.type) !== typeFilter) return false;
			if (!q) return true;
			return (
				(c.code || '').toLowerCase().includes(q) ||
				cleanMojibake(c.title || '').toLowerCase().includes(q) ||
				cleanMojibake(c.title_bn || '').toLowerCase().includes(q) ||
				cleanMojibake(c.description || '').toLowerCase().includes(q)
			);
		});
	});

	async function loadCoupons() {
		try {
			loading = true;
			const offset = (page - 1) * limit;
			const [couponRes, campRes] = await Promise.all([
				api.get<CouponListResponse>(`/promotions/coupons?limit=${limit}&offset=${offset}`),
				api.get<AdminCampaign[]>('/admin/campaigns')
			]);
			if (couponRes.success && couponRes.data) {
				coupons = couponRes.data.coupons || [];
				total = couponRes.data.total || 0;
			}
			if (campRes.success && Array.isArray(campRes.data)) {
				adminCampaigns = campRes.data;
			}
		} catch (err: any) {
			toast.error(err?.message || t('failed_to_load_campaigns'));
		} finally {
			loading = false;
		}
	}

	function typeLabel(type: string): { label: string; cls: string } {
		const norm = normalizeDiscountType(type);
		if (norm === 'bogo')
			return {
				label: t('bogo_discount'),
				cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-500/20'
			};
		if (norm === 'cashback')
			return {
				label: t('cashback_reward'),
				cls: 'bg-teal-500/10 text-teal-700 dark:text-teal-300 border-teal-500/20'
			};
		if (norm === 'percentage')
			return {
				label: t('discount_14'),
				cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-300 border-violet-500/20'
			};
		if (norm === 'fixed')
			return {
				label: t('flat_discount'),
				cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-500/20'
			};
		return {
			label: t('free_delivery'),
			cls: 'bg-blue-500/10 text-blue-700 dark:text-blue-300 border-blue-500/20'
		};
	}

	function formatCouponValue(c: Coupon): string {
		const norm = normalizeDiscountType(c.type);
		const sym = couponSymbol(c);
		if (norm === 'bogo') {
			return t('bogo_discount');
		}
		if (norm === 'cashback') {
			const pct = normalizeCouponPercent(c.value);
			return `${formatNumber(pct)}% ${t('cashback_reward')}`;
		}
		if (norm === 'percentage') {
			const pct = normalizeCouponPercent(c.value);
			return `${formatNumber(pct)}% OFF`;
		}
		if (norm === 'free_delivery') return t('free_delivery');
		return `${sym} ${formatMinorMajor(c.value)} OFF`;
	}

	function formatCampaignValue(c: AdminCampaign): string {
		const norm = normalizeDiscountType(c.discount_type);
		if (norm === 'bogo') return t('bogo_discount');
		if (norm === 'cashback') return `${formatNumber(c.discount_value || 0)}% ${t('cashback_reward')}`;
		if (norm === 'free_delivery') return t('free_delivery');
		if (norm === 'fixed') return `${country.current.currency_symbol} ${formatNumber(c.discount_value || 0)} OFF`;
		return `${formatNumber(c.discount_value || 0)}% OFF`;
	}

	function copyCode(code: string) {
		navigator.clipboard.writeText(code).then(() => {
			toast.success(t('ui_code_copied', { p0: code }));
		});
	}

	function fmtDate(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', {
			day: '2-digit',
			month: 'short',
			year: 'numeric'
		});
	}

	onMount(() => {
		const v = pageStore.url.searchParams.get('view');
		if (v === 'offers') view = 'offers';
	});

	$effect(() => {
		void country.code;
		void country.isGlobalView;
		void loadCoupons();
	});
</script>

<svelte:head>
	<title>{t('campaign_management')} | KAZI Admin</title>
</svelte:head>

<div class="flex items-center gap-2 max-w-7xl mx-auto mb-1">
	<button
		type="button"
		onclick={() => (view = 'campaigns')}
		class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors {view === 'campaigns'
			? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
			: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
	>
		{t('campaigns_and_coupons')}
	</button>
	<button
		type="button"
		onclick={() => (view = 'offers')}
		class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors {view === 'offers'
			? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
			: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
	>
		Claimable Offers & Mystery Banners
	</button>
</div>

{#if view === 'campaigns'}
<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Executive Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-start gap-3">
			<div
				class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-violet-600 text-white flex items-center justify-center shadow-md shadow-[#5B4DFF]/25 shrink-0"
			>
				<BadgeDollarSign class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{t('campaigns_and_coupons')}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('ui_campaigns_automatically_sync_to_live_custo')}
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				class="h-10 rounded-xl border-slate-200 dark:border-slate-700 font-bold text-xs cursor-pointer"
				onclick={loadCoupons}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{t('admin_refresh')}
			</Button>
			<a href="/admin/campaigns/new">
				<Button
					size="sm"
					class="h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-xs shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
				>
					<PlusCircle class="w-4 h-4 mr-1.5" />
					{t('new_campaign')}
				</Button>
			</a>
		</div>
	</div>

	<!-- 4 Interactive KPI Summary Cards -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
		<button
			type="button"
			onclick={() => (statusTab = statusTab === 'active' ? 'all' : 'active')}
			class="text-left p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-emerald-400 transition-all cursor-pointer {statusTab ===
			'active'
				? 'border-emerald-500 ring-1 ring-emerald-500/30'
				: 'border-slate-200/80 dark:border-slate-800'}"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
					{t('ui_live_active')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<Globe class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-emerald-600 dark:text-emerald-400">
				{formatNumber(liveCampaignsCount)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{t('ui_active_in_storefront_checkout')}
			</p>
		</button>

		<div class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
					{t('total_used')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-indigo-500/10 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center">
					<Users class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-slate-900 dark:text-white">
				{formatNumber(totalUsed)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{t('ui_total_coupon_redemptions')}
			</p>
		</div>

		<div class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
					{t('ui_total_budget')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center">
					<TrendingUp class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-slate-900 dark:text-white">
				{country.current.currency_symbol} {formatNumber(totalBudgetBDT)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{t('ui_across_campaigns', { p0: adminCampaigns.length })}
			</p>
		</div>

		<button
			type="button"
			onclick={() => (statusTab = statusTab === 'expired' ? 'all' : 'expired')}
			class="text-left p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-rose-400 transition-all cursor-pointer {statusTab ===
			'expired'
				? 'border-rose-500 ring-1 ring-rose-500/30'
				: 'border-slate-200/80 dark:border-slate-800'}"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
					{t('ui_paused_expired')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-rose-500/10 text-rose-600 dark:text-rose-400 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-slate-900 dark:text-white">
				{formatNumber(inactiveOrExpiredCount)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{t('ui_click_to_inspect_expired')}
			</p>
		</button>
	</div>

	<!-- Search & Filter Toolbar -->
	<div
		class="p-3 sm:p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs flex flex-col lg:flex-row items-stretch lg:items-center justify-between gap-3"
	>
		<div class="relative flex-1 max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
			<input
				bind:value={searchQuery}
				placeholder={t('ui_search_by_campaign_name_or_coupon_code')}
				class="w-full h-10 pl-10 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/60 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
			/>
			{#if searchQuery.trim()}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<div class="flex items-center gap-1 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
				{#each [
					{ k: 'all', label: 'All' },
					{ k: 'active', label: 'Active' },
					{ k: 'paused', label: 'Paused' },
					{ k: 'expired', label: 'Expired' }
				] as tab (tab.k)}
					<button
						type="button"
						onclick={() => (statusTab = tab.k as any)}
						class="px-2.5 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {statusTab === tab.k
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
							: 'text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
					>
						{tab.label}
					</button>
				{/each}
			</div>

			<FilterDropdown
				value={typeFilter === 'all' ? 'ALL' : typeFilter}
				options={typeFilterOptions}
				allLabel={t('ui_all_discount_types')}
				searchable={false}
				icon={Tag}
				widthClass="w-48"
				menuWidthClass="w-56"
				onchange={(val) => (typeFilter = val === 'ALL' ? 'all' : (val as DiscountKind))}
			/>
		</div>
	</div>

	<!-- Admin Campaigns Table -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-2xs overflow-hidden">
		<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<Sparkles class="w-4 h-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					{t('admin_campaigns')}
				</h2>
				<span class="px-2 py-0.5 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF] text-[10px] font-black font-mono">
					{formatNumber(filteredCampaigns.length)}
				</span>
			</div>
			<span class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 inline-flex items-center gap-1">
				<span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
				{t('ui_auto_synced_to_checkout')}
			</span>
		</div>

		{#if loading && adminCampaigns.length === 0}
			<div class="p-10 text-center text-xs text-slate-400">
				{t('ui_loading_campaigns')}
			</div>
		{:else if filteredCampaigns.length === 0}
			<div class="p-10 text-center space-y-2">
				<div class="w-11 h-11 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
					<Tag class="w-5 h-5" />
				</div>
				<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
					{t('ui_no_campaigns_found')}
				</p>
				<p class="text-xs text-slate-400">
					{t('ui_create_a_campaign_and_its_coupon_code_will')}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80 dark:bg-slate-800/60 hover:bg-slate-50/80 text-[11px] uppercase tracking-wider">
							<Table.Head class="font-bold text-slate-500">{t('campaign')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('coupon_code')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('discount')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('ui_usage_budget')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('validity')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('admin_col_status')}</Table.Head>
							<Table.Head class="font-bold text-slate-500 text-right">{t('admin_col_action')}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredCampaigns as camp (camp.id)}
							{@const exp = isExpired(camp.ends_at)}
							{@const live = isLiveNow(camp.is_active, camp.starts_at, camp.ends_at)}
							{@const tinfo = typeLabel(camp.discount_type)}
							<Table.Row class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition-colors">
								<Table.Cell class="max-w-[220px]">
									<div class="font-bold text-sm text-slate-900 dark:text-white truncate">{cleanMojibake(camp.name)}</div>
									{#if camp.description}
										<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">{cleanMojibake(camp.description)}</div>
									{/if}
								</Table.Cell>

								<Table.Cell>
									{#if camp.coupon_code}
										<div class="flex items-center gap-1.5">
											<span class="font-mono font-black text-xs px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 border border-[#5B4DFF]/20">
												{camp.coupon_code}
											</span>
											<button
												type="button"
												onclick={() => copyCode(camp.coupon_code!)}
												class="p-1.5 rounded-lg text-slate-400 hover:text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40 cursor-pointer"
												title={t('ord_detail_copy')}
											>
												<Copy class="w-3.5 h-3.5" />
											</button>
										</div>
									{:else}
										<span class="text-xs text-slate-400">—</span>
									{/if}
								</Table.Cell>

								<Table.Cell>
									<div class="flex items-center gap-1.5">
										<span class="font-mono font-black text-xs text-slate-900 dark:text-white">
											{formatCampaignValue(camp)}
										</span>
										<Badge class="{tinfo.cls} border text-[10px] font-bold">{tinfo.label}</Badge>
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5 flex items-center gap-2">
										{#if camp.min_order > 0}
											<span>{t('min_26')} {country.current.currency_symbol} {Math.round(camp.min_order / 100)}</span>
										{/if}
										{#if camp.max_discount && camp.max_discount > 0}
											<span>• {t('max')} {country.current.currency_symbol} {Math.round(camp.max_discount / 100)}</span>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell>
									<div class="text-xs font-bold text-slate-800 dark:text-slate-200 font-mono">
										{formatNumber(camp.used_count || 0)}
										{#if camp.usage_limit}
											<span class="text-slate-400 font-normal">/ {formatNumber(camp.usage_limit)}</span>
										{/if}
									</div>
									{#if camp.usage_limit && camp.usage_limit > 0}
										<div class="w-24 h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full mt-1 overflow-hidden">
											<div
												class="h-full rounded-full bg-[#5B4DFF]"
												style="width: {Math.min(100, ((camp.used_count || 0) / camp.usage_limit) * 100)}%"
											></div>
										</div>
									{/if}
									{#if camp.budget > 0}
										<div class="text-[10px] text-slate-400 mt-0.5 font-mono">
											{t('budget')}: {country.current.currency_symbol} {formatNumber(Math.round(camp.budget / 100))}
										</div>
									{/if}
								</Table.Cell>

								<Table.Cell class="whitespace-nowrap">
									<div class="text-xs font-semibold flex items-center gap-1 {exp ? 'text-rose-600' : 'text-slate-700 dark:text-slate-300'}">
										<Calendar class="w-3 h-3 shrink-0" />
										<span>{fmtDate(camp.ends_at)}</span>
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5">
										{t('starts')} {fmtDate(camp.starts_at)}
									</div>
								</Table.Cell>

								<Table.Cell>
									<div class="flex items-center gap-2">
										<Switch checked={camp.is_active} onCheckedChange={() => toggleCampaign(camp)} />
										{#if live}
											<Badge class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border border-emerald-500/20 text-[10px] font-bold">
												{t('live')}
											</Badge>
										{:else if exp}
											<Badge class="bg-rose-500/10 text-rose-700 dark:text-rose-300 border border-rose-500/20 text-[10px] font-bold">
												{t('expired')}
											</Badge>
										{:else}
											<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 text-[10px] font-bold">
												{t('ui_paused_2')}
											</Badge>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell class="text-right">
									<div class="inline-flex items-center gap-1">
										<a
											href={`/admin/campaigns/${encodeURIComponent(camp.id)}/edit`}
											class="p-2 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer inline-flex items-center justify-center"
											title={t('co_edit')}
										>
											<Pencil class="w-4 h-4" />
										</a>
										<button
											type="button"
											onclick={() => deleteCampaign(camp)}
											class="p-2 rounded-xl text-rose-500 hover:bg-rose-500/10 transition-colors cursor-pointer"
											title={t('ui_delete')}
										>
											<Trash2 class="w-4 h-4" />
										</button>
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>

	<!-- All Public Storefront Coupons Table -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-2xs overflow-hidden">
		<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<Tag class="w-4 h-4 text-emerald-600" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					{t('ui_storefront_checkout_coupons')}
				</h2>
				<span class="px-2 py-0.5 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-[10px] font-black font-mono">
					{formatNumber(filteredCoupons.length)}
				</span>
			</div>
		</div>

		{#if loading && coupons.length === 0}
			<div class="p-10 text-center text-xs text-slate-400">
				{t('ui_loading_coupons')}
			</div>
		{:else if filteredCoupons.length === 0}
			<div class="p-10 text-center text-xs text-slate-400">
				{t('no_coupons_found')}
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80 dark:bg-slate-800/60 hover:bg-slate-50/80 text-[11px] uppercase tracking-wider">
							<Table.Head class="font-bold text-slate-500">{t('code')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('title')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('admin_col_type')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('value')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('usage')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('validity')}</Table.Head>
							<Table.Head class="font-bold text-slate-500 text-right">{t('admin_col_status')}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredCoupons as coupon (coupon.id)}
							{@const exp = isExpired(coupon.expires_at)}
							{@const tinfo = typeLabel(coupon.type)}
							{@const synced = campaignCodeSet.has(coupon.code.toUpperCase())}
							<Table.Row class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30 transition-colors">
								<Table.Cell>
									<div class="flex items-center gap-1.5">
										<span class="font-mono font-black text-xs px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white border border-slate-200 dark:border-slate-700">
											{coupon.code}
										</span>
										<button
											type="button"
											onclick={() => copyCode(coupon.code)}
											class="p-1 rounded-lg text-slate-400 hover:text-[#5B4DFF] cursor-pointer"
											title={t('ord_detail_copy')}
										>
											<Copy class="w-3.5 h-3.5" />
										</button>
										{#if synced}
											<span class="px-1.5 py-0.5 rounded bg-indigo-500/10 text-indigo-600 dark:text-indigo-300 text-[9px] font-bold">
												{t('ui_synced')}
											</span>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell>
									<div class="font-semibold text-sm text-slate-800 dark:text-slate-200">{cleanMojibake(coupon.title)}</div>
									{#if coupon.title_bn}
										<div class="text-[11px] text-slate-400">{cleanMojibake(coupon.title_bn)}</div>
									{:else if coupon.description}
										<div class="text-[11px] text-slate-400 truncate max-w-[260px]">{cleanMojibake(coupon.description)}</div>
									{/if}
								</Table.Cell>

								<Table.Cell>
									<Badge class="{tinfo.cls} border text-[10px] font-bold">{tinfo.label}</Badge>
								</Table.Cell>

								<Table.Cell>
									{@const csym = couponSymbol(coupon)}
									<div class="font-mono font-black text-xs text-slate-900 dark:text-white">
										{formatCouponValue(coupon)}
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5 flex items-center gap-1.5">
										{#if coupon.min_order_amount}
											<span>{t('min_order_30')} {csym} {formatMinorMajor(coupon.min_order_amount)}</span>
										{/if}
										{#if coupon.max_discount}
											<span>• {t('max')} {csym} {formatMinorMajor(coupon.max_discount)}</span>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell>
									<div class="text-xs font-bold text-slate-800 dark:text-slate-200 font-mono">
										{formatNumber(coupon.used_count)}
										{#if coupon.max_uses_total}
											<span class="text-slate-400 font-normal">/ {formatNumber(coupon.max_uses_total)}</span>
										{/if}
									</div>
									{#if coupon.max_uses_total}
										<div class="w-20 h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full mt-1 overflow-hidden">
											<div
												class="h-full rounded-full bg-emerald-500"
												style="width: {Math.min(100, (coupon.used_count / coupon.max_uses_total) * 100)}%"
											></div>
										</div>
									{/if}
								</Table.Cell>

								<Table.Cell class="whitespace-nowrap">
									<div class="text-xs flex items-center gap-1 {exp ? 'text-rose-600 font-semibold' : 'text-slate-700 dark:text-slate-300'}">
										<Clock class="w-3 h-3" />
										<span>{fmtDate(coupon.expires_at)}</span>
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5">
										{t('starts')} {fmtDate(coupon.starts_at)}
									</div>
								</Table.Cell>

								<Table.Cell class="text-right">
									<div class="inline-flex items-center gap-2">
										<Switch checked={coupon.is_active} onCheckedChange={() => toggleCouponActive(coupon)} />
										{#if exp}
											<Badge class="bg-rose-500/10 text-rose-700 dark:text-rose-300 border border-rose-500/20 text-[10px] font-bold">
												{t('expired')}
											</Badge>
										{:else if coupon.is_active}
											<Badge class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border border-emerald-500/20 text-[10px] font-bold">
												{t('status_active')}
											</Badge>
										{:else}
											<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 text-[10px] font-bold">
												{t('status_inactive')}
											</Badge>
										{/if}
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>
</div>
{:else}
<div class="max-w-7xl mx-auto">
	<ClaimableOffersTab />
</div>
{/if}

<ConfirmDialog
	open={pending !== null}
	title={t('ui_delete_campaign_2')}
	tone="danger"
	confirmLabel={t('ui_yes_delete')}
	busy={pendingBusy}
	onconfirm={confirmPending}
	oncancel={() => (pending = null)}
>
	<p>
		Deleting "{pending?.name}" will also deactivate its coupon code in public checkout.
	</p>
</ConfirmDialog>
