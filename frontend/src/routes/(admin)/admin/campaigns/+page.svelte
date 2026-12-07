<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import ConfirmDialog from '../dispatch/_components/ConfirmDialog.svelte';
	import { i18n, t, formatNumber } from '$lib/i18n';
	import {
		BadgeDollarSign,
		RefreshCw,
		PlusCircle,
		Tag,
		Clock,
		Percent,
		TrendingUp,
		Users,
		CheckCircle2,
		XCircle,
		Copy,
		Truck,
		Search,
		Pencil,
		Trash2,
		Sparkles,
		Wand2,
		Globe,
		X,
		Calendar
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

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

	// Search & filters
	let searchQuery = $state('');
	let statusTab = $state<'all' | 'active' | 'paused' | 'expired'>('all');
	let typeFilter = $state<'all' | 'percentage' | 'fixed' | 'free_delivery'>('all');

	// Create / Edit Modal
	let showModal = $state(false);
	let editingCampaignId = $state<string | null>(null);
	let savingCampaign = $state(false);

	function toDateInput(d: Date): string {
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		return `${y}-${m}-${day}`;
	}

	function defaultForm() {
		const now = new Date();
		const nextMonth = new Date(now.getTime() + 30 * 24 * 60 * 60 * 1000);
		return {
			name: '',
			title_bn: '',
			description: '',
			code: '',
			discount_type: 'percentage' as 'percentage' | 'fixed' | 'free_delivery',
			discount_value: 15,
			min_order_bdt: 200,
			max_discount_bdt: 150,
			budget_bdt: 10000,
			usage_limit: 500,
			applicable_to: 'all' as 'all' | 'food' | 'grocery' | 'pharmacy',
			starts_at: toDateInput(now),
			ends_at: toDateInput(nextMonth),
			is_active: true
		};
	}

	let campForm = $state(defaultForm());

	function openCreateModal() {
		editingCampaignId = null;
		campForm = defaultForm();
		showModal = true;
	}

	function openEditModal(camp: AdminCampaign) {
		editingCampaignId = camp.id;
		const dt =
			camp.discount_type === 'flat' || camp.discount_type === 'fixed'
				? 'fixed'
				: camp.discount_type === 'free_delivery'
					? 'free_delivery'
					: 'percentage';
		const linkedCoupon = coupons.find(
			(cp) => camp.coupon_code && cp.code.toUpperCase() === camp.coupon_code.toUpperCase()
		);
		campForm = {
			name: camp.name || '',
			title_bn: linkedCoupon?.title_bn || '',
			description: camp.description || '',
			code: camp.coupon_code || '',
			discount_type: dt,
			discount_value: camp.discount_value || 0,
			min_order_bdt: Math.round((camp.min_order || 0) / 100),
			max_discount_bdt: camp.max_discount ? Math.round(camp.max_discount / 100) : 0,
			budget_bdt: Math.round((camp.budget || 0) / 100),
			usage_limit: camp.usage_limit ?? 0,
			applicable_to: (linkedCoupon?.applicable_to as any) || 'all',
			starts_at: camp.starts_at ? toDateInput(new Date(camp.starts_at)) : toDateInput(new Date()),
			ends_at: camp.ends_at
				? toDateInput(new Date(camp.ends_at))
				: toDateInput(new Date(Date.now() + 30 * 86400000)),
			is_active: camp.is_active
		};
		showModal = true;
	}

	function generateCode() {
		const prefix =
			campForm.discount_type === 'free_delivery'
				? 'FREEDEL'
				: campForm.discount_type === 'fixed'
					? `SAVE${campForm.discount_value || 50}`
					: `KAZI${campForm.discount_value || 15}`;
		const suffix = Math.random().toString(36).substring(2, 5).toUpperCase();
		campForm.code = `${prefix}${suffix}`;
	}

	async function saveCampaign(e?: Event) {
		e?.preventDefault();
		if (!campForm.name.trim() || !campForm.code.trim()) {
			toast.error(t('enter_campaign_name_and_coupon_code'));
			return;
		}
		if (campForm.starts_at && campForm.ends_at && campForm.starts_at > campForm.ends_at) {
			toast.error(isBn ? 'শুরুর তারিখ শেষের তারিখের পরে হতে পারবে না' : 'Start date cannot be after end date');
			return;
		}
		savingCampaign = true;
		try {
			const startsAtIso = campForm.starts_at
				? new Date(`${campForm.starts_at}T00:00:00`).toISOString()
				: new Date().toISOString();
			const endsAtIso = campForm.ends_at
				? new Date(`${campForm.ends_at}T23:59:59`).toISOString()
				: new Date(Date.now() + 30 * 86400000).toISOString();

			const payload: Record<string, any> = {
				name: campForm.name.trim(),
				title_bn: campForm.title_bn.trim(),
				description: campForm.description.trim(),
				coupon_code: campForm.code.trim().toUpperCase().replace(/\s+/g, ''),
				campaign_type: campForm.discount_type === 'free_delivery' ? 'free_delivery' : 'discount',
				discount_type: campForm.discount_type,
				discount_value:
					campForm.discount_type === 'free_delivery' ? 0 : Math.max(0, Number(campForm.discount_value) || 0),
				min_order: Math.max(0, Math.round((Number(campForm.min_order_bdt) || 0) * 100)),
				max_discount:
					campForm.discount_type === 'percentage' && Number(campForm.max_discount_bdt) > 0
						? Math.round(Number(campForm.max_discount_bdt) * 100)
						: null,
				budget: Math.max(0, Math.round((Number(campForm.budget_bdt) || 0) * 100)),
				usage_limit: Number(campForm.usage_limit) > 0 ? Math.round(Number(campForm.usage_limit)) : null,
				applicable_to: campForm.applicable_to,
				starts_at: startsAtIso,
				ends_at: endsAtIso,
				is_active: campForm.is_active
			};

			const res = editingCampaignId
				? await api.put(`/admin/campaigns/${editingCampaignId}`, payload)
				: await api.post('/admin/campaigns', payload);

			if (res.success) {
				toast.success(
					editingCampaignId
						? isBn
							? 'ক্যাম্পেইন আপডেট হয়েছে ও চেকআউটে সিঙ্ক হয়েছে'
							: 'Campaign updated & synced to checkout'
						: isBn
							? 'নতুন ক্যাম্পেইন তৈরি হয়েছে ও চেকআউটে লাইভ হয়েছে'
							: 'Campaign created & live in checkout'
				);
				showModal = false;
				editingCampaignId = null;
				await loadCoupons();
			} else {
				toast.error(res.error || t('failed_to_create_campaign'));
			}
		} catch {
			toast.error(t('server_error'));
		} finally {
			savingCampaign = false;
		}
	}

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
						? isBn
							? `কুপন ${coupon.code} সক্রিয় করা হয়েছে`
							: `Coupon ${coupon.code} activated`
						: isBn
							? `কুপন ${coupon.code} নিষ্ক্রিয় করা হয়েছে`
							: `Coupon ${coupon.code} deactivated`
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

	function normalizeDiscountType(raw?: string): 'percentage' | 'fixed' | 'free_delivery' {
		const v = (raw || '').toLowerCase();
		if (v === 'free_delivery') return 'free_delivery';
		if (v === 'fixed' || v === 'flat') return 'fixed';
		return 'percentage';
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
				(c.description || '').toLowerCase().includes(q)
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
				(c.title || '').toLowerCase().includes(q) ||
				(c.title_bn || '').toLowerCase().includes(q)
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
		if (c.type === 'percentage') {
			const pct = c.value > 100 ? c.value / 100 : c.value;
			return `${pct}% OFF`;
		}
		if (c.type === 'free_delivery') return isBn ? 'ফ্রি ডেলিভারি' : 'Free Delivery';
		return `৳${Math.round((c.value || 0) / 100)} OFF`;
	}

	function formatCampaignValue(c: AdminCampaign): string {
		const norm = normalizeDiscountType(c.discount_type);
		if (norm === 'free_delivery') return isBn ? 'ফ্রি ডেলিভারি' : 'Free Delivery';
		if (norm === 'fixed') return `৳${formatNumber(c.discount_value || 0)} OFF`;
		return `${formatNumber(c.discount_value || 0)}% OFF`;
	}

	function copyCode(code: string) {
		navigator.clipboard.writeText(code).then(() => {
			toast.success(isBn ? `কোড "${code}" কপি করা হয়েছে` : `Code "${code}" copied`);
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

	onMount(loadCoupons);
</script>

<svelte:head>
	<title>{t('campaign_management')} | KAZI Admin</title>
</svelte:head>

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
					{isBn
						? 'ক্যাম্পেইন তৈরি বা আপডেট করলেই তা অটোমেটিক কাস্টমার চেকআউট ও পাবলিক অফারে লাইভ হয়ে যায়'
						: 'Campaigns automatically sync to live customer checkout & storefront offers'}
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
			<Button
				size="sm"
				class="h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-xs shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
				onclick={openCreateModal}
			>
				<PlusCircle class="w-4 h-4 mr-1.5" />
				{t('new_campaign')}
			</Button>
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
					{isBn ? 'লাইভ ক্যাম্পেইন' : 'Live & Active'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<Globe class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-emerald-600 dark:text-emerald-400">
				{formatNumber(liveCampaignsCount)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{isBn ? 'কাস্টমার চেকআউটে চালু আছে' : 'Active in storefront checkout'}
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
				{isBn ? 'মোট কুপন ব্যবহার হয়েছে' : 'Total coupon redemptions'}
			</p>
		</div>

		<div class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
					{isBn ? 'মোট বাজেট' : 'Total Budget'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center">
					<TrendingUp class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-slate-900 dark:text-white">
				৳{formatNumber(totalBudgetBDT)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{isBn
					? `${formatNumber(adminCampaigns.length)}টি ক্যাম্পেইনে বরাদ্দ`
					: `Across ${adminCampaigns.length} campaigns`}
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
					{isBn ? 'পজ / মেয়াদোত্তীর্ণ' : 'Paused / Expired'}
				</span>
				<div class="w-8 h-8 rounded-xl bg-rose-500/10 text-rose-600 dark:text-rose-400 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-2 text-2xl font-black font-mono text-slate-900 dark:text-white">
				{formatNumber(inactiveOrExpiredCount)}
			</div>
			<p class="text-[10px] text-slate-400 mt-1">
				{isBn ? 'ক্লিক করে ফিল্টার করুন' : 'Click to inspect expired'}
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
				placeholder={isBn ? 'ক্যাম্পেইনের নাম বা কুপন কোড দিয়ে খুঁজুন...' : 'Search by campaign name or coupon code...'}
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
					{ k: 'all', bn: 'সব', en: 'All' },
					{ k: 'active', bn: 'সক্রিয়', en: 'Active' },
					{ k: 'paused', bn: 'পজ করা', en: 'Paused' },
					{ k: 'expired', bn: 'মেয়াদোত্তীর্ণ', en: 'Expired' }
				] as tab (tab.k)}
					<button
						type="button"
						onclick={() => (statusTab = tab.k as any)}
						class="px-2.5 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {statusTab === tab.k
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
							: 'text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
					>
						{isBn ? tab.bn : tab.en}
					</button>
				{/each}
			</div>

			<select
				bind:value={typeFilter}
				aria-label="Filter by discount type"
				class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-800 dark:text-slate-200 outline-none focus:border-[#5B4DFF] cursor-pointer"
			>
				<option value="all">{isBn ? 'সব ডিসকাউন্ট ধরন' : 'All Discount Types'}</option>
				<option value="percentage">{isBn ? 'শতাংশ (%)' : 'Percentage (%)'}</option>
				<option value="fixed">{isBn ? 'ফ্ল্যাট (৳)' : 'Flat Amount (৳)'}</option>
				<option value="free_delivery">{isBn ? 'ফ্রি ডেলিভারি' : 'Free Delivery'}</option>
			</select>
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
				{isBn ? 'চেকআউটে অটো-সিঙ্ক চালু' : 'Auto-synced to Checkout'}
			</span>
		</div>

		{#if loading && adminCampaigns.length === 0}
			<div class="p-10 text-center text-xs text-slate-400">
				{isBn ? 'লোড হচ্ছে...' : 'Loading campaigns...'}
			</div>
		{:else if filteredCampaigns.length === 0}
			<div class="p-10 text-center space-y-2">
				<div class="w-11 h-11 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
					<Tag class="w-5 h-5" />
				</div>
				<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
					{isBn ? 'কোনো ক্যাম্পেইন পাওয়া যায়নি' : 'No campaigns found'}
				</p>
				<p class="text-xs text-slate-400">
					{isBn ? 'নতুন ক্যাম্পেইন তৈরি করলে সেটি সাথে সাথে কাস্টমার চেকআউটে চালু হয়ে যাবে।' : 'Create a campaign and its coupon code will immediately work at checkout.'}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header>
						<Table.Row class="bg-slate-50/80 dark:bg-slate-800/60 hover:bg-slate-50/80 text-[11px] uppercase tracking-wider">
							<Table.Head class="font-bold text-slate-500">{isBn ? 'ক্যাম্পেইন' : 'Campaign'}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('coupon_code')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{t('discount')}</Table.Head>
							<Table.Head class="font-bold text-slate-500">{isBn ? 'ব্যবহার ও বাজেট' : 'Usage & Budget'}</Table.Head>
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
									<div class="font-bold text-sm text-slate-900 dark:text-white truncate">{camp.name}</div>
									{#if camp.description}
										<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">{camp.description}</div>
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
											<span>{isBn ? 'সর্বনিম্ন' : 'Min'} ৳{Math.round(camp.min_order / 100)}</span>
										{/if}
										{#if camp.max_discount && camp.max_discount > 0}
											<span>• {isBn ? 'সর্বোচ্চ' : 'Max'} ৳{Math.round(camp.max_discount / 100)}</span>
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
											{isBn ? 'বাজেট' : 'Budget'}: ৳{formatNumber(Math.round(camp.budget / 100))}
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
												{isBn ? 'লাইভ' : 'Live'}
											</Badge>
										{:else if exp}
											<Badge class="bg-rose-500/10 text-rose-700 dark:text-rose-300 border border-rose-500/20 text-[10px] font-bold">
												{t('expired')}
											</Badge>
										{:else}
											<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 text-[10px] font-bold">
												{isBn ? 'পজ করা' : 'Paused'}
											</Badge>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell class="text-right">
									<div class="inline-flex items-center gap-1">
										<button
											type="button"
											onclick={() => openEditModal(camp)}
											class="p-2 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
											title={isBn ? 'এডিট' : 'Edit'}
										>
											<Pencil class="w-4 h-4" />
										</button>
										<button
											type="button"
											onclick={() => deleteCampaign(camp)}
											class="p-2 rounded-xl text-rose-500 hover:bg-rose-500/10 transition-colors cursor-pointer"
											title={isBn ? 'ডিলিট' : 'Delete'}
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
					{isBn ? 'পাবলিক চেকআউট কুপন তালিকা' : 'Storefront Checkout Coupons'}
				</h2>
				<span class="px-2 py-0.5 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-[10px] font-black font-mono">
					{formatNumber(filteredCoupons.length)}
				</span>
			</div>
		</div>

		{#if loading && coupons.length === 0}
			<div class="p-10 text-center text-xs text-slate-400">
				{isBn ? 'কুপন লোড হচ্ছে...' : 'Loading coupons...'}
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
												{isBn ? 'সিঙ্কড' : 'Synced'}
											</span>
										{/if}
									</div>
								</Table.Cell>

								<Table.Cell>
									<div class="font-semibold text-sm text-slate-800 dark:text-slate-200">{coupon.title}</div>
									{#if coupon.title_bn}
										<div class="text-[11px] text-slate-400">{coupon.title_bn}</div>
									{/if}
								</Table.Cell>

								<Table.Cell>
									<Badge class="{tinfo.cls} border text-[10px] font-bold">{tinfo.label}</Badge>
								</Table.Cell>

								<Table.Cell>
									<div class="font-mono font-black text-xs text-slate-900 dark:text-white">
										{formatCouponValue(coupon)}
									</div>
									<div class="text-[10px] text-slate-400 mt-0.5 flex items-center gap-1.5">
										{#if coupon.min_order_amount}
											<span>{t('min_order_30')} ৳{Math.round(coupon.min_order_amount / 100)}</span>
										{/if}
										{#if coupon.max_discount}
											<span>• {t('max')} ৳{Math.round(coupon.max_discount / 100)}</span>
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

<!-- Create / Edit Campaign Modal -->
{#if showModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="Close modal"
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
			onclick={() => (showModal = false)}
		></button>

		<div class="relative z-10 w-full max-w-2xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[92vh] flex flex-col">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div>
					<h2 class="text-base font-black text-slate-900 dark:text-white">
						{editingCampaignId
							? isBn ? 'ক্যাম্পেইন এডিট করুন' : 'Edit Campaign'
							: isBn ? 'নতুন প্রোমোশনাল ক্যাম্পেইন তৈরি করুন' : 'Create Promotional Campaign'}
					</h2>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{isBn ? 'সেভ করলেই কাস্টমার চেকআউট ও পাবলিক অফারে সাথে সাথে চালু হবে' : 'Automatically synced to public checkout & offers upon saving'}
					</p>
				</div>
				<button
					type="button"
					onclick={() => (showModal = false)}
					class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={saveCampaign} class="p-6 space-y-4 overflow-y-auto">
				<!-- Live Customer Preview -->
				<div class="p-3.5 rounded-xl bg-gradient-to-r from-[#5B4DFF]/10 via-violet-500/10 to-emerald-500/10 border border-[#5B4DFF]/20 flex items-center justify-between gap-3">
					<div class="min-w-0">
						<span class="text-[10px] font-bold uppercase tracking-wider text-[#5B4DFF]">
							{isBn ? 'কাস্টমার প্রিভিউ' : 'Customer Preview'}
						</span>
						<p class="text-xs font-bold text-slate-900 dark:text-white mt-0.5 truncate">
							{campForm.name.trim() || (isBn ? 'ক্যাম্পেইনের নাম' : 'Campaign Name')} —
							<span class="text-emerald-600 dark:text-emerald-400">
								{campForm.discount_type === 'free_delivery'
									? isBn ? 'ফ্রি ডেলিভারি' : 'Free Delivery'
									: campForm.discount_type === 'fixed'
										? `৳${campForm.discount_value || 0} OFF`
										: `${campForm.discount_value || 0}% OFF`}
							</span>
						</p>
						<p class="text-[10px] text-slate-500 dark:text-slate-400">
							{#if campForm.min_order_bdt > 0}{isBn ? 'সর্বনিম্ন অর্ডার' : 'Min order'} ৳{campForm.min_order_bdt}{/if}
							{#if campForm.discount_type === 'percentage' && campForm.max_discount_bdt > 0} · {isBn ? 'সর্বোচ্চ ছাড়' : 'Up to'} ৳{campForm.max_discount_bdt}{/if}
						</p>
					</div>
					<span class="font-mono font-black text-xs px-3 py-1.5 rounded-lg bg-white dark:bg-slate-900 text-[#5B4DFF] border border-[#5B4DFF]/30 shrink-0">
						{campForm.code.trim().toUpperCase() || 'CODE'}
					</span>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="camp-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'ক্যাম্পেইনের নাম (English) *' : 'Campaign Name (English) *'}
						</label>
						<input
							id="camp-name"
							bind:value={campForm.name}
							required
							placeholder="e.g. Eid Mega Feast"
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>
					<div>
						<label for="camp-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'বাংলা শিরোনাম (ঐচ্ছিক)' : 'Bangla Title (Optional)'}
						</label>
						<input
							id="camp-bn"
							bind:value={campForm.title_bn}
							placeholder="যেমন: ঈদ মেগা অফার"
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="camp-code" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{t('coupon_code_eg_eid50')}
						</label>
						<div class="flex items-center gap-2">
							<input
								id="camp-code"
								bind:value={campForm.code}
								required
								placeholder="EID50"
								class="flex-1 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono font-bold uppercase text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
							/>
							<button
								type="button"
								onclick={generateCode}
								class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:border-[#5B4DFF] text-xs font-bold text-slate-700 dark:text-slate-200 inline-flex items-center gap-1 cursor-pointer shrink-0"
								title={isBn ? 'অটো কোড তৈরি করুন' : 'Auto-generate code'}
							>
								<Wand2 class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>{isBn ? 'অটো' : 'Auto'}</span>
							</button>
						</div>
					</div>

					<div>
						<label for="camp-vertical" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'প্রযোজ্য সার্ভিস' : 'Applicable To'}
						</label>
						<select
							id="camp-vertical"
							bind:value={campForm.applicable_to}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						>
							<option value="all">{isBn ? 'সব সার্ভিস (All)' : 'All Verticals'}</option>
							<option value="food">{isBn ? 'শুধু ফুড' : 'Food Only'}</option>
							<option value="grocery">{isBn ? 'গ্রোসারি / মার্ট' : 'Grocery / Mart'}</option>
							<option value="pharmacy">{isBn ? 'ফার্মেসি' : 'Pharmacy'}</option>
						</select>
					</div>
				</div>

				<!-- Discount Type Segmented Control -->
				<div>
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
						{isBn ? 'ডিসকাউন্টের ধরন' : 'Discount Type'}
					</span>
					<div class="grid grid-cols-3 gap-2">
						{#each [
							{ k: 'percentage', bn: 'শতাংশ (%)', en: 'Percentage (%)', icon: Percent },
							{ k: 'fixed', bn: 'ফ্ল্যাট (৳)', en: 'Flat Amount (৳)', icon: Tag },
							{ k: 'free_delivery', bn: 'ফ্রি ডেলিভারি', en: 'Free Delivery', icon: Truck }
						] as opt (opt.k)}
							{@const Icon = opt.icon}
							<button
								type="button"
								onclick={() => (campForm.discount_type = opt.k as any)}
								class="p-2.5 rounded-xl border text-xs font-bold flex items-center justify-center gap-1.5 transition-all cursor-pointer {campForm.discount_type === opt.k
									? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								<Icon class="w-3.5 h-3.5" />
								<span>{isBn ? opt.bn : opt.en}</span>
							</button>
						{/each}
					</div>
				</div>

				<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
					{#if campForm.discount_type !== 'free_delivery'}
						<div>
							<label for="camp-val" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
								{campForm.discount_type === 'percentage'
									? isBn ? 'ছাড় (%)' : 'Discount (%)'
									: isBn ? 'ছাড় (৳)' : 'Discount (৳)'}
							</label>
							<input
								id="camp-val"
								type="number"
								min="1"
								max={campForm.discount_type === 'percentage' ? 100 : 100000}
								bind:value={campForm.discount_value}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono font-bold text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
							/>
						</div>
					{/if}

					<div>
						<label for="camp-min" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'সর্বনিম্ন অর্ডার (৳)' : 'Min Order (৳)'}
						</label>
						<input
							id="camp-min"
							type="number"
							min="0"
							bind:value={campForm.min_order_bdt}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>

					{#if campForm.discount_type === 'percentage'}
						<div>
							<label for="camp-max" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
								{isBn ? 'সর্বোচ্চ ছাড় (৳)' : 'Max Cap (৳)'}
							</label>
							<input
								id="camp-max"
								type="number"
								min="0"
								bind:value={campForm.max_discount_bdt}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
							/>
						</div>
					{/if}

					<div>
						<label for="camp-limit" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'ব্যবহার লিমিট' : 'Usage Limit'}
						</label>
						<input
							id="camp-limit"
							type="number"
							min="0"
							bind:value={campForm.usage_limit}
							placeholder="0 = Unlimited"
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>

					<div>
						<label for="camp-budget" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'বাজেট (৳)' : 'Budget (৳)'}
						</label>
						<input
							id="camp-budget"
							type="number"
							min="0"
							bind:value={campForm.budget_bdt}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="camp-start" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'শুরুর তারিখ' : 'Start Date'}
						</label>
						<input
							id="camp-start"
							type="date"
							bind:value={campForm.starts_at}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>
					<div>
						<label for="camp-end" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
							{isBn ? 'শেষের তারিখ' : 'End Date'}
						</label>
						<input
							id="camp-end"
							type="date"
							bind:value={campForm.ends_at}
							min={campForm.starts_at || undefined}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div>
					<label for="camp-desc" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
						{isBn ? 'বিবরণ (ঐচ্ছিক)' : 'Description (Optional)'}
					</label>
					<input
						id="camp-desc"
						bind:value={campForm.description}
						placeholder={isBn ? 'কাস্টমারদের জন্য সংক্ষিপ্ত নোট...' : 'Short promo description for customers...'}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white outline-none focus:border-[#5B4DFF]"
					/>
				</div>

				<div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
					<label class="flex items-center gap-2 cursor-pointer">
						<Switch checked={campForm.is_active} onCheckedChange={(v) => (campForm.is_active = v)} />
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{isBn ? 'সাথে সাথে লাইভ করুন' : 'Active immediately'}
						</span>
					</label>
					<div class="flex items-center gap-2">
						<Button type="button" variant="outline" size="sm" onclick={() => (showModal = false)} class="rounded-xl text-xs font-bold cursor-pointer">
							{isBn ? 'বাতিল' : 'Cancel'}
						</Button>
						<Button type="submit" size="sm" disabled={savingCampaign} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
							{savingCampaign
								? isBn ? 'সেভ হচ্ছে...' : 'Saving...'
								: editingCampaignId
									? isBn ? 'আপডেট করুন' : 'Update Campaign'
									: isBn ? 'ক্যাম্পেইন লাইভ করুন' : 'Launch Campaign'}
						</Button>
					</div>
				</div>
			</form>
		</div>
	</div>
{/if}

<ConfirmDialog
	open={pending !== null}
	title={isBn ? 'ক্যাম্পেইন ডিলিট করবেন?' : 'Delete campaign?'}
	tone="danger"
	confirmLabel={isBn ? 'হ্যাঁ, ডিলিট করুন' : 'Yes, delete'}
	busy={pendingBusy}
	onconfirm={confirmPending}
	oncancel={() => (pending = null)}
>
	<p>
		{isBn
			? `"${pending?.name}" ক্যাম্পেইনটি ডিলিট করলে এর কুপন কোডটিও পাবলিক চেকআউটে নিষ্ক্রিয় হয়ে যাবে।`
			: `Deleting "${pending?.name}" will also deactivate its coupon code in public checkout.`}
	</p>
</ConfirmDialog>
