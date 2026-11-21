<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import {
		Tag,
		Plus,
		Trash2,
		Pencil,
		RotateCw,
		Search,
		X,
		Percent,
		Gift,
		Truck,
		Calendar,
		Clock,
		Users,
		TrendingUp,
		AlertCircle,
		CheckCircle2,
		Coins,
		Loader2
	} from 'lucide-svelte';
	import {
		getPromoTypeConfig,
		getDiscountBadgeText,
		getPromoStatus,
		formatTaka,
		type Promotion,
		type PromoType
	} from './_lib/promotions';

	type StatusFilter = 'all' | 'active' | 'scheduled' | 'expired' | 'inactive';

	let loading = $state(true);
	let promos = $state<Promotion[]>([]);
	let searchQuery = $state('');
	let statusFilter = $state<StatusFilter>('all');
	let togglingId = $state<string | null>(null);
	let deletingId = $state<string | null>(null);

	const isBn = $derived(i18n.isBangla);

	async function loadPromos() {
		loading = true;
		try {
			const res = await api.get<Promotion[]>('/restaurants/my/promotions');
			if (res.success && Array.isArray(res.data)) {
				promos = res.data;
			} else {
				promos = [];
			}
		} catch {
			toast.error(isBn ? 'প্রমোশন লোড করতে সমস্যা হয়েছে' : 'Failed to load promotions');
		} finally {
			loading = false;
		}
	}

	async function togglePromo(id: string, currentActive: boolean) {
		togglingId = id;
		try {
			const res = await api.put(`/restaurants/my/promotions/${id}/toggle`, { active: !currentActive });
			if (res.success) {
				toast.success(
					currentActive
						? (isBn ? 'প্রমোশন নিষ্ক্রিয় করা হয়েছে' : 'Promotion deactivated')
						: (isBn ? 'প্রমোশন সক্রিয় করা হয়েছে' : 'Promotion activated')
				);
				await loadPromos();
			} else {
				toast.error(res.error || (isBn ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to update status'));
			}
		} catch {
			toast.error(isBn ? 'সমস্যা হয়েছে' : 'An error occurred');
		} finally {
			togglingId = null;
		}
	}

	async function deletePromo(id: string, title: string) {
		if (!confirm(isBn ? `"${title}" প্রমোশনটি মুছে ফেলতে চান?` : `Are you sure you want to delete "${title}"?`)) {
			return;
		}
		deletingId = id;
		try {
			const res = await api.delete(`/restaurants/my/promotions/${id}`);
			if (res.success) {
				toast.success(isBn ? 'প্রমোশন মুছে ফেলা হয়েছে' : 'Promotion deleted successfully');
				await loadPromos();
			} else {
				toast.error(res.error || (isBn ? 'মুছে ফেলা যায়নি' : 'Failed to delete'));
			}
		} catch {
			toast.error(isBn ? 'মুছে ফেলা যায়নি' : 'Failed to delete');
		} finally {
			deletingId = null;
		}
	}

	// 4 Stats Calculations
	const stats = $derived.by(() => {
		let active = 0;
		let scheduled = 0;
		let expired = 0;
		let inactive = 0;
		let totalUsed = 0;

		for (const p of promos) {
			totalUsed += p.used_count || 0;
			const st = getPromoStatus(p);
			if (st === 'active') active++;
			else if (st === 'scheduled') scheduled++;
			else if (st === 'expired') expired++;
			else if (st === 'inactive') inactive++;
		}

		return {
			total: promos.length,
			active,
			scheduled,
			expired,
			inactive,
			totalUsed
		};
	});

	// Filtered list
	const filteredPromos = $derived.by(() => {
		let list = promos;
		if (statusFilter !== 'all') {
			list = list.filter((p) => getPromoStatus(p) === statusFilter);
		}
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(p) =>
					p.title.toLowerCase().includes(q) ||
					p.promo_type.toLowerCase().includes(q) ||
					(p.applies_to && p.applies_to.toLowerCase().includes(q))
			);
		}
		return list;
	});

	function formatDate(iso: string): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
	}

	onMount(loadPromos);
</script>

<svelte:head>
	<title>{isBn ? 'অফার ও প্রমোশন ম্যানেজমেন্ট' : 'Promotions & Special Offers'} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Top Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Tag class="w-5 h-5" />
				</div>
				<span>{isBn ? 'অফার ও প্রমোশন ম্যানেজমেন্ট' : 'Promotions & Special Offers'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{isBn
					? 'ডিসকাউন্ট কুপন, ক্যাশব্যাক ও স্পেশাল অফার তৈরি করে গ্রাহকদের আকর্ষণ করুন'
					: 'Create discount coupons and special offers to attract more hungry customers'}
			</p>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				size="sm"
				onclick={loadPromos}
				disabled={loading}
				class="rounded-2xl border-slate-200 text-slate-700 hover:bg-slate-50 h-10 px-4 text-xs font-bold gap-1.5 cursor-pointer shadow-2xs"
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>

			<Button
				onclick={() => goto('/merchant/promotions/new')}
				class="rounded-2xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white h-10 px-5 text-xs font-bold gap-2 cursor-pointer shadow-md shadow-[#5B4DFF]/20"
			>
				<Plus class="w-4 h-4" />
				<span>{isBn ? 'নতুন প্রমোশন তৈরি করুন' : 'New Promotion'}</span>
			</Button>
		</div>
	</div>

	<!-- 4 KPI Stat Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- Active -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
						{isBn ? 'সক্রিয় প্রমোশন' : 'Active Promotions'}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1 font-mono">
						{formatNumber(stats.active)}
					</p>
					<p class="text-[11px] text-emerald-600 font-semibold mt-0.5">
						{isBn ? 'গ্রাহকদের জন্য লাইভ' : 'Live for customers'}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Total Used -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
						{isBn ? 'মোট রিডেম্পশন' : 'Total Redemptions'}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1 font-mono">
						{formatNumber(stats.totalUsed)}
					</p>
					<p class="text-[11px] text-[#5B4DFF] font-semibold mt-0.5">
						{isBn ? 'অর্ডারে কুপন ব্যবহৃত' : 'Orders with promo applied'}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<TrendingUp class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Scheduled -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
						{isBn ? 'আসন্ন অফার' : 'Upcoming / Scheduled'}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1 font-mono">
						{formatNumber(stats.scheduled)}
					</p>
					<p class="text-[11px] text-amber-600 font-semibold mt-0.5">
						{isBn ? 'ভবিষ্যতের জন্য নির্ধারিত' : 'Starting soon'}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Expired / Inactive -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
						{isBn ? 'মেয়াদোত্তীর্ণ / অফ' : 'Expired / Inactive'}
					</p>
					<p class="text-2xl font-black text-slate-900 mt-1 font-mono">
						{formatNumber(stats.expired + stats.inactive)}
					</p>
					<p class="text-[11px] text-slate-400 font-semibold mt-0.5">
						{isBn ? 'বর্তমানে বন্ধ রয়েছে' : 'Not currently active'}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-slate-100 text-slate-600 flex items-center justify-center">
					<Tag class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Search & Filter Tabs -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<!-- Search -->
		<div class="relative flex-1 sm:max-w-xs">
			<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={isBn ? 'প্রমোশনের নাম বা ধরণ খুঁজুন…' : 'Search promotions…'}
				class="w-full pl-9 pr-9 h-10 text-xs bg-white border border-slate-200 rounded-2xl focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF]"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<!-- Status Filter Tabs -->
		<div class="flex items-center gap-1 p-1 bg-slate-100 rounded-2xl border border-slate-200/60 overflow-x-auto text-xs font-bold">
			{#each [
				{ key: 'all', labelBn: 'সকল', labelEn: 'All', count: stats.total },
				{ key: 'active', labelBn: 'সক্রিয়', labelEn: 'Active', count: stats.active },
				{ key: 'scheduled', labelBn: 'আসন্ন', labelEn: 'Scheduled', count: stats.scheduled },
				{ key: 'expired', labelBn: 'মেয়াদোত্তীর্ণ', labelEn: 'Expired', count: stats.expired },
				{ key: 'inactive', labelBn: 'নিষ্ক্রিয়', labelEn: 'Inactive', count: stats.inactive }
			] as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.key as StatusFilter)}
					class="px-3 py-1.5 rounded-xl transition-all whitespace-nowrap cursor-pointer flex items-center gap-1.5 {statusFilter === tab.key ? 'bg-white text-slate-900 shadow-2xs' : 'text-slate-500 hover:text-slate-800'}"
				>
					<span>{isBn ? tab.labelBn : tab.labelEn}</span>
					<span class="text-[10px] font-mono px-1.5 py-0.2 rounded-md {statusFilter === tab.key ? 'bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'bg-slate-200/60 text-slate-500'}">
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Promotions Cards List -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-3xl border border-slate-200/80 shadow-xs">
			<Loader2 class="w-8 h-8 text-[#5B4DFF] animate-spin mx-auto mb-3" />
			<p class="text-xs font-bold text-slate-500">{isBn ? 'প্রমোশন তালিকা লোড হচ্ছে…' : 'Loading promotions…'}</p>
		</div>
	{:else if filteredPromos.length === 0}
		<div class="p-16 rounded-3xl border border-slate-200/80 bg-white text-center space-y-4 shadow-xs">
			<div class="w-16 h-16 rounded-3xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
				<Tag class="w-8 h-8" />
			</div>
			<div>
				<h3 class="text-base font-black text-slate-800">
					{searchQuery
						? (isBn ? 'সার্চের সাথে কোনো প্রমোশন মিলেনি' : 'No promotions match your search')
						: (isBn ? 'কোনো প্রমোশন পাওয়া যায়নি' : 'No promotions found')}
				</h3>
				<p class="text-xs text-slate-500 mt-1 max-w-sm mx-auto">
					{isBn
						? 'নতুন একটি অফার তৈরি করে গ্রাহকদের আকর্ষণ করুন এবং বিক্রির পরিমাণ বৃদ্ধি করুন'
						: 'Create your first special offer or coupon discount to drive customer sales.'}
				</p>
			</div>
			<Button
				onclick={() => goto('/merchant/promotions/new')}
				class="rounded-2xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white px-5 h-10 text-xs font-bold cursor-pointer gap-2"
			>
				<Plus class="w-4 h-4" />
				<span>{isBn ? 'প্রথম প্রমোশন তৈরি করুন' : 'Create First Promotion'}</span>
			</Button>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
			{#each filteredPromos as promo (promo.id)}
				{@const typeConfig = getPromoTypeConfig(promo.promo_type)}
				{@const Icon = typeConfig.icon}
				{@const status = getPromoStatus(promo)}
				{@const isBusy = togglingId === promo.id || deletingId === promo.id}

				<div class="bg-white rounded-3xl border border-slate-200/80 shadow-xs hover:shadow-md transition-all p-5 space-y-4 flex flex-col justify-between">
					<div class="space-y-3">
						<!-- Card Top: Type Badge & Status / Switch -->
						<div class="flex items-start justify-between gap-3">
							<div class="flex items-center gap-2.5">
								<div class="w-10 h-10 rounded-2xl {typeConfig.badgeBg} {typeConfig.badgeText} flex items-center justify-center shrink-0">
									<Icon class="w-5 h-5" />
								</div>
								<div>
									<div class="flex items-center gap-2 flex-wrap">
										<span class="text-[10px] font-black uppercase tracking-wider px-2 py-0.5 rounded-lg {typeConfig.badgeBg} {typeConfig.badgeText}">
											{getDiscountBadgeText(promo.promo_type, promo.discount_value, isBn)}
										</span>

										<!-- Status Badge -->
										{#if status === 'active'}
											<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
												{isBn ? 'সক্রিয়' : 'Active'}
											</Badge>
										{:else if status === 'scheduled'}
											<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
												{isBn ? 'আসন্ন' : 'Scheduled'}
											</Badge>
										{:else if status === 'expired'}
											<Badge class="bg-slate-100 text-slate-600 border-slate-200 text-[10px] font-bold">
												{isBn ? 'মেয়াদ শেষ' : 'Expired'}
											</Badge>
										{:else}
											<Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-bold">
												{isBn ? 'বন্ধ' : 'Inactive'}
											</Badge>
										{/if}
									</div>
									<h2 class="text-sm font-black text-slate-900 mt-1 line-clamp-1">
										{promo.title}
									</h2>
								</div>
							</div>

							<!-- Quick Toggle Button -->
							<button
								type="button"
								onclick={() => togglePromo(promo.id, promo.is_active)}
								disabled={isBusy}
								title={promo.is_active ? (isBn ? 'নিষ্ক্রিয় করুন' : 'Deactivate') : (isBn ? 'সক্রিয় করুন' : 'Activate')}
								class="w-8 h-8 rounded-xl flex items-center justify-center transition-all cursor-pointer {promo.is_active ? 'bg-emerald-50 text-emerald-600 hover:bg-emerald-100' : 'bg-slate-100 text-slate-400 hover:bg-slate-200'}"
							>
								{#if togglingId === promo.id}
									<Loader2 class="w-4 h-4 animate-spin" />
								{:else}
									<CheckCircle2 class="w-4 h-4 {promo.is_active ? 'text-emerald-600' : 'text-slate-400'}" />
								{/if}
							</button>
						</div>

						<!-- Details Box -->
						<div class="bg-slate-50/70 rounded-2xl p-3.5 space-y-2 text-xs">
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-slate-500">{isBn ? 'ন্যূনতম অর্ডার:' : 'Min. Order:'}</span>
								<span class="font-bold text-slate-800">
									{promo.min_order > 0 ? formatTaka(promo.min_order) : (isBn ? 'যেকোনো অর্ডার' : 'No minimum')}
								</span>
							</div>

							{#if promo.max_discount}
								<div class="flex items-center justify-between text-[11px]">
									<span class="text-slate-500">{isBn ? 'সর্বোচ্চ ছাড়:' : 'Max Discount:'}</span>
									<span class="font-bold text-emerald-600">{formatTaka(promo.max_discount)}</span>
								</div>
							{/if}

							<!-- Usage Progress -->
							<div class="space-y-1 pt-1">
								<div class="flex items-center justify-between text-[11px]">
									<span class="text-slate-500">{isBn ? 'ব্যবহার সংখ্যা:' : 'Redemptions:'}</span>
									<span class="font-bold text-slate-800">
										{formatNumber(promo.used_count || 0)} {promo.usage_limit ? `/ ${formatNumber(promo.usage_limit)}` : (isBn ? 'বার' : 'times')}
									</span>
								</div>
								{#if promo.usage_limit}
									{@const pct = Math.min(100, Math.round(((promo.used_count || 0) / promo.usage_limit) * 100))}
									<div class="w-full h-1.5 bg-slate-200 rounded-full overflow-hidden">
										<div class="h-full bg-[#5B4DFF] rounded-full transition-all" style="width: {pct}%"></div>
									</div>
								{/if}
							</div>

							<!-- Validity Dates -->
							<div class="flex items-center justify-between text-[11px] pt-1 border-t border-slate-200/60 text-slate-500">
								<span class="flex items-center gap-1">
									<Calendar class="w-3.5 h-3.5 text-slate-400" />
									{formatDate(promo.starts_at)} – {formatDate(promo.ends_at)}
								</span>
							</div>
						</div>
					</div>

					<!-- Card Actions (Edit & Delete) -->
					<div class="flex items-center justify-between pt-3 border-t border-slate-100">
						<Button
							variant="outline"
							size="sm"
							onclick={() => goto(`/merchant/promotions/${promo.id}/edit`)}
							class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 px-3.5 text-xs font-bold gap-1.5 cursor-pointer"
						>
							<Pencil class="w-3.5 h-3.5 text-slate-500" />
							<span>{isBn ? 'এডিট করুন' : 'Edit'}</span>
						</Button>

						<Button
							variant="ghost"
							size="sm"
							onclick={() => deletePromo(promo.id, promo.title)}
							disabled={isBusy}
							class="rounded-xl text-rose-600 hover:bg-rose-50 hover:text-rose-700 h-9 px-3 text-xs font-bold gap-1 cursor-pointer"
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>{isBn ? 'মুছুন' : 'Delete'}</span>
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
