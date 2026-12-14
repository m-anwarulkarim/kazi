<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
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
			toast.error(t('failed_to_load_promotions'));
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
						? (t('promotion_deactivated'))
						: (t('promotion_activated'))
				);
				await loadPromos();
			} else {
				toast.error(res.error || (t('failed_to_update_status')));
			}
		} catch {
			toast.error(t('an_error_occurred'));
		} finally {
			togglingId = null;
		}
	}

	async function deletePromo(id: string, title: string) {
		if (!confirm(t('ui_are_you_sure_you_want_to_delete', { p0: title }))) {
			return;
		}
		deletingId = id;
		try {
			const res = await api.delete(`/restaurants/my/promotions/${id}`);
			if (res.success) {
				toast.success(t('promotion_deleted_successfully'));
				await loadPromos();
			} else {
				toast.error(res.error || (t('failed_to_delete')));
			}
		} catch {
			toast.error(t('failed_to_delete'));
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
	<title>{t('promotions_special_offers')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Top Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-2xl bg-primary/10 text-primary flex items-center justify-center">
					<Tag class="w-5 h-5" />
				</div>
				<span>{t('promotions_special_offers')}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-1">
				{t('create_discount_coupons_and_special_offers_to_attr')}
			</p>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				size="sm"
				onclick={loadPromos}
				disabled={loading}
				class="rounded-2xl border-border text-foreground hover:bg-muted h-10 px-4 text-xs font-bold gap-1.5 cursor-pointer shadow-2xs"
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-primary' : ''}" />
				<span>{t('refresh')}</span>
			</Button>

			<Button
				onclick={() => goto('/merchant/promotions/new')}
				class="rounded-2xl bg-primary hover:bg-primary/90 text-white h-10 px-5 text-xs font-bold gap-2 cursor-pointer shadow-md shadow-primary/20"
			>
				<Plus class="w-4 h-4" />
				<span>{t('new_promotion')}</span>
			</Button>
		</div>
	</div>

	<!-- 4 KPI Stat Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- Active -->
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
						{t('active_promotions')}
					</p>
					<p class="text-2xl font-black text-foreground mt-1 font-mono">
						{formatNumber(stats.active)}
					</p>
					<p class="text-[11px] text-emerald-600 font-semibold mt-0.5">
						{t('live_for_customers')}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Total Used -->
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
						{t('total_redemptions')}
					</p>
					<p class="text-2xl font-black text-foreground mt-1 font-mono">
						{formatNumber(stats.totalUsed)}
					</p>
					<p class="text-[11px] text-primary font-semibold mt-0.5">
						{t('orders_with_promo_applied')}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-primary/10 text-primary flex items-center justify-center">
					<TrendingUp class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Scheduled -->
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
						{t('upcoming_scheduled')}
					</p>
					<p class="text-2xl font-black text-foreground mt-1 font-mono">
						{formatNumber(stats.scheduled)}
					</p>
					<p class="text-[11px] text-amber-600 font-semibold mt-0.5">
						{t('starting_soon')}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>

		<!-- Expired / Inactive -->
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background">
			<CardContent class="p-5 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
						{t('expired_inactive')}
					</p>
					<p class="text-2xl font-black text-foreground mt-1 font-mono">
						{formatNumber(stats.expired + stats.inactive)}
					</p>
					<p class="text-[11px] text-muted-foreground font-semibold mt-0.5">
						{t('not_currently_active')}
					</p>
				</div>
				<div class="w-11 h-11 rounded-2xl bg-muted text-muted-foreground flex items-center justify-center">
					<Tag class="w-5 h-5" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Search & Filter Tabs -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<!-- Search -->
		<div class="relative flex-1 sm:max-w-xs">
			<Search class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={t('search_promotions')}
				class="w-full pl-9 pr-9 h-10 text-xs bg-background border border-border rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-muted-foreground cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<!-- Status Filter Tabs -->
		<div class="flex items-center gap-1 p-1 bg-muted rounded-2xl border border-border/60 overflow-x-auto text-xs font-bold">
			{#each [
				{ key: 'all', labelBn: '', labelEn: 'All', count: stats.total },
				{ key: 'active', labelBn: '', labelEn: 'Active', count: stats.active },
				{ key: 'scheduled', labelBn: '', labelEn: 'Scheduled', count: stats.scheduled },
				{ key: 'expired', labelBn: '', labelEn: 'Expired', count: stats.expired },
				{ key: 'inactive', labelBn: '', labelEn: 'Inactive', count: stats.inactive }
			] as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.key as StatusFilter)}
					class="px-3 py-1.5 rounded-xl transition-all whitespace-nowrap cursor-pointer flex items-center gap-1.5 {statusFilter === tab.key ? 'bg-background text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'}"
				>
					<span>{isBn ? tab.labelBn : tab.labelEn}</span>
					<span class="text-[10px] font-mono px-1.5 py-0.2 rounded-md {statusFilter === tab.key ? 'bg-primary/10 text-primary' : 'bg-muted/60 text-muted-foreground'}">
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Promotions Cards List -->
	{#if loading}
		<div class="py-24 text-center bg-background rounded-3xl border border-border/80 shadow-xs">
			<Loader2 class="w-8 h-8 text-primary animate-spin mx-auto mb-3" />
			<p class="text-xs font-bold text-muted-foreground">{t('loading_promotions')}</p>
		</div>
	{:else if filteredPromos.length === 0}
		<div class="p-16 rounded-3xl border border-border/80 bg-background text-center space-y-4 shadow-xs">
			<div class="w-16 h-16 rounded-3xl bg-muted text-muted-foreground flex items-center justify-center mx-auto">
				<Tag class="w-8 h-8" />
			</div>
			<div>
				<h3 class="text-base font-black text-foreground">
					{searchQuery
						? (t('no_promotions_match_your_search'))
						: (t('no_promotions_found'))}
				</h3>
				<p class="text-xs text-muted-foreground mt-1 max-w-sm mx-auto">
					{t('create_your_first_special_offer_or_coupon_discount')}
				</p>
			</div>
			<Button
				onclick={() => goto('/merchant/promotions/new')}
				class="rounded-2xl bg-primary hover:bg-primary/90 text-white px-5 h-10 text-xs font-bold cursor-pointer gap-2"
			>
				<Plus class="w-4 h-4" />
				<span>{t('create_first_promotion')}</span>
			</Button>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
			{#each filteredPromos as promo (promo.id)}
				{@const typeConfig = getPromoTypeConfig(promo.promo_type)}
				{@const Icon = typeConfig.icon}
				{@const status = getPromoStatus(promo)}
				{@const isBusy = togglingId === promo.id || deletingId === promo.id}

				<div class="bg-background rounded-3xl border border-border/80 shadow-xs hover:shadow-md transition-all p-5 space-y-4 flex flex-col justify-between">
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
												{t('active')}
											</Badge>
										{:else if status === 'scheduled'}
											<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
												{t('scheduled')}
											</Badge>
										{:else if status === 'expired'}
											<Badge class="bg-muted text-muted-foreground border-border text-[10px] font-bold">
												{t('expired')}
											</Badge>
										{:else}
											<Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-bold">
												{t('inactive')}
											</Badge>
										{/if}
									</div>
									<h2 class="text-sm font-black text-foreground mt-1 line-clamp-1">
										{promo.title}
									</h2>
								</div>
							</div>

							<!-- Quick Toggle Button -->
							<button
								type="button"
								onclick={() => togglePromo(promo.id, promo.is_active)}
								disabled={isBusy}
								title={promo.is_active ? (t('deactivate')) : (t('activate'))}
								class="w-8 h-8 rounded-xl flex items-center justify-center transition-all cursor-pointer {promo.is_active ? 'bg-emerald-50 text-emerald-600 hover:bg-emerald-100' : 'bg-muted text-muted-foreground hover:bg-muted'}"
							>
								{#if togglingId === promo.id}
									<Loader2 class="w-4 h-4 animate-spin" />
								{:else}
									<CheckCircle2 class="w-4 h-4 {promo.is_active ? 'text-emerald-600' : 'text-muted-foreground'}" />
								{/if}
							</button>
						</div>

						<!-- Details Box -->
						<div class="bg-muted/70 rounded-2xl p-3.5 space-y-2 text-xs">
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-muted-foreground">{t('min_order_116')}</span>
								<span class="font-bold text-foreground">
									{promo.min_order > 0 ? formatTaka(promo.min_order) : (t('no_minimum'))}
								</span>
							</div>

							{#if promo.max_discount}
								<div class="flex items-center justify-between text-[11px]">
									<span class="text-muted-foreground">{t('max_discount')}</span>
									<span class="font-bold text-emerald-600">{formatTaka(promo.max_discount)}</span>
								</div>
							{/if}

							<!-- Usage Progress -->
							<div class="space-y-1 pt-1">
								<div class="flex items-center justify-between text-[11px]">
									<span class="text-muted-foreground">{t('redemptions_117')}</span>
									<span class="font-bold text-foreground">
										{formatNumber(promo.used_count || 0)} {promo.usage_limit ? `/ ${formatNumber(promo.usage_limit)}` : (t('times'))}
									</span>
								</div>
								{#if promo.usage_limit}
									{@const pct = Math.min(100, Math.round(((promo.used_count || 0) / promo.usage_limit) * 100))}
									<div class="w-full h-1.5 bg-muted rounded-full overflow-hidden">
										<div class="h-full bg-primary rounded-full transition-all" style="width: {pct}%"></div>
									</div>
								{/if}
							</div>

							<!-- Validity Dates -->
							<div class="flex items-center justify-between text-[11px] pt-1 border-t border-border/60 text-muted-foreground">
								<span class="flex items-center gap-1">
									<Calendar class="w-3.5 h-3.5 text-muted-foreground" />
									{formatDate(promo.starts_at)} – {formatDate(promo.ends_at)}
								</span>
							</div>
						</div>
					</div>

					<!-- Card Actions (Edit & Delete) -->
					<div class="flex items-center justify-between pt-3 border-t border-border">
						<Button
							variant="outline"
							size="sm"
							onclick={() => goto(`/merchant/promotions/${promo.id}/edit`)}
							class="rounded-xl border-border text-foreground hover:bg-muted h-9 px-3.5 text-xs font-bold gap-1.5 cursor-pointer"
						>
							<Pencil class="w-3.5 h-3.5 text-muted-foreground" />
							<span>{t('edit')}</span>
						</Button>

						<Button
							variant="ghost"
							size="sm"
							onclick={() => deletePromo(promo.id, promo.title)}
							disabled={isBusy}
							class="rounded-xl text-rose-600 hover:bg-rose-50 hover:text-rose-700 h-9 px-3 text-xs font-bold gap-1 cursor-pointer"
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>{t('delete')}</span>
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
