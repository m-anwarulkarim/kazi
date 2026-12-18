<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		TrendingUp,
		Gift,
		ShoppingBag,
		Loader2,
		CheckCircle2,
		Wallet
	} from 'lucide-svelte';

	interface CategoryStat {
		category: string;
		total_bdt: number;
		orders: number;
		share_pct: number;
	}

	interface CoachOverview {
		spent_30d_bdt: number;
		prev_30d_bdt: number;
		monthly_budget_bdt: number;
		budget_used_pct: number;
		order_count_30d: number;
		avg_order_bdt: number;
		discount_saved_bdt: number;
		delivery_fees_bdt: number;
		category_breakdown: CategoryStat[];
		tips: string[];
		coach_summary: string;
	}

	interface BundleItem {
		product_id: string;
		merchant_id: string;
		merchant_name: string;
		name: string;
		quantity: number;
		price_bdt: number;
		image_url?: string;
		allergens?: string[];
	}

	interface CustomBundle {
		id: string;
		occasion: string;
		title: string;
		summary: string;
		budget_bdt: number;
		total_bdt: number;
		items: BundleItem[];
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let coach = $state<CoachOverview | null>(null);
	let budgetInput = $state(15000);
	let savingBudget = $state(false);

	let bundles = $state<CustomBundle[]>([]);
	let occasion = $state('Family Dinner & Hangout');
	let bundleBudget = $state(1200);
	let generating = $state(false);

	const OCCASIONS = [
		{ id: 'Family Dinner & Hangout', bn: '' },
		{ id: 'Office Party Snacks', bn: '' },
		{ id: 'Weekly Healthy Grocery', bn: '' },
		{ id: 'Birthday Gift Basket', bn: '' }
	];

	async function loadAll() {
		loading = true;
		try {
			const [cRes, bRes] = await Promise.all([
				api.get<CoachOverview>('/ai/spending-coach'),
				api.get<CustomBundle[]>('/ai/bundles')
			]);
			if (cRes.success && cRes.data) {
				coach = cRes.data;
				budgetInput = cRes.data.monthly_budget_bdt || 15000;
			}
			if (bRes.success && Array.isArray(bRes.data)) {
				bundles = bRes.data;
			}
		} catch {
			// quiet
		} finally {
			loading = false;
		}
	}

	async function saveBudget() {
		if (budgetInput < 100) {
			toast.error(t('p4_minimum_budget_is_100'));
			return;
		}
		savingBudget = true;
		try {
			const res = await api.put('/ai/spending-coach/budget', { monthly_budget_bdt: Number(budgetInput) });
			if (res.success) {
				toast.success(t('p4_monthly_budget_target_updated'));
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to update budget');
			}
		} finally {
			savingBudget = false;
		}
	}

	async function generateBundle() {
		generating = true;
		try {
			const res = await api.post<CustomBundle>('/ai/bundles/generate', {
				occasion,
				budget_bdt: Number(bundleBudget) || 1200,
				guest_count: 4
			});
			if (res.success && res.data) {
				bundles = [res.data, ...bundles];
				toast.success(t('p4_ai_custom_bundle_generated'));
			} else {
				toast.error(res.error || 'Could not generate bundle');
			}
		} catch {
			toast.error(t('p4_failed_to_generate_bundle'));
		} finally {
			generating = false;
		}
	}

	function addBundleToCart(b: CustomBundle) {
		if (!b.items || b.items.length === 0) return;
		for (const it of b.items) {
			cart.addItem(
				it.merchant_id,
				it.merchant_name || 'KAZI Partner',
				{ id: it.product_id, name: it.name, price: it.price_bdt },
				it.quantity || 1,
				[],
				[],
				undefined,
				undefined,
				undefined,
				isFoodVertical((it as any).business_type, (it as any).vertical)
			);
		}
		toast.success(t('p4_all_items_from_p0_added_to', { p0: b.title }));
	}

	onMount(loadAll);
</script>

<div class="space-y-6">
	{#if loading}
		<div class="py-12 flex items-center justify-center gap-2 text-slate-400 text-sm">
			<Loader2 class="w-5 h-5 animate-spin text-[#00EB79]" />
			<span>{t('p4_loading_ai_spending_coach')}</span>
		</div>
	{:else if coach}
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
			<Card class="lg:col-span-7 rounded-3xl border-slate-200/80 dark:border-slate-800 shadow-sm">
				<CardHeader class="pb-2">
					<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<TrendingUp class="w-5 h-5 text-[#00EB79]" />
						<span>{t('p4_ai_spending_coach_last_30_days')}</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-5">
					<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
						<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
							<p class="text-[11px] font-bold text-slate-500">{t('p4_30d_spent')}</p>
							<p class="text-lg font-black text-slate-900 dark:text-white mt-0.5">{formatPrice(coach.spent_30d_bdt)}</p>
						</div>
						<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
							<p class="text-[11px] font-bold text-slate-500">{t('p4_orders')}</p>
							<p class="text-lg font-black text-slate-900 dark:text-white mt-0.5">{coach.order_count_30d}</p>
						</div>
						<div class="p-3 rounded-2xl bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800/50">
							<p class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400">{t('p4_saved')}</p>
							<p class="text-lg font-black text-emerald-700 dark:text-[#00EB79] mt-0.5">{formatPrice(coach.discount_saved_bdt)}</p>
						</div>
						<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
							<p class="text-[11px] font-bold text-slate-500">{t('p4_del_fees')}</p>
							<p class="text-lg font-black text-slate-900 dark:text-white mt-0.5">{formatPrice(coach.delivery_fees_bdt)}</p>
						</div>
					</div>

					<div class="space-y-2">
						<div class="flex items-center justify-between text-xs font-bold">
							<span class="text-slate-600 dark:text-slate-300">
								{t('p4_monthly_budget_usage')} ({coach.budget_used_pct.toFixed(1)}%)
							</span>
							<span class="text-slate-900 dark:text-white">
								{formatPrice(coach.spent_30d_bdt)} / {formatPrice(coach.monthly_budget_bdt)}
							</span>
						</div>
						<div class="h-3 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
							<div
								class={`h-full rounded-full transition-all ${coach.budget_used_pct > 90 ? 'bg-rose-500' : 'bg-[#00EB79]'}`}
								style={`width: ${Math.min(100, coach.budget_used_pct)}%`}
							></div>
						</div>
					</div>

					<div class="p-4 rounded-2xl bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-200/80 dark:border-emerald-800/40 space-y-2">
						<p class="text-xs font-black text-emerald-800 dark:text-[#00EB79] flex items-center gap-1.5">
							<Sparkles class="w-4 h-4" />
							{t('p4_ai_coach_recommendation')}
						</p>
						<p class="text-xs sm:text-sm text-slate-700 dark:text-slate-200 leading-relaxed">{coach.coach_summary}</p>
					</div>

					{#if coach.category_breakdown?.length > 0}
						<div class="space-y-2 pt-1">
							<p class="text-xs font-bold uppercase tracking-wider text-slate-400">
								{t('p4_spend_by_vertical')}
							</p>
							<div class="space-y-2">
								{#each coach.category_breakdown as cat}
									<div class="flex items-center gap-3 text-xs">
										<span class="w-24 font-bold capitalize text-slate-700 dark:text-slate-300">{cat.category}</span>
										<div class="flex-1 h-2 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
											<div class="h-full bg-[#00EB79]" style={`width: ${Math.min(100, cat.share_pct)}%`}></div>
										</div>
										<span class="w-24 text-right font-bold text-slate-800 dark:text-slate-200">{formatPrice(cat.total_bdt)} ({cat.share_pct}%)</span>
									</div>
								{/each}
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>

			<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-slate-800 shadow-sm">
				<CardHeader class="pb-2">
					<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Wallet class="w-5 h-5 text-[#00EB79]" />
						<span>{t('p4_set_monthly_budget_goal')}</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-4">
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{t('p4_set_your_monthly_delivery_target_so')}
					</p>
					<div class="flex gap-2">
						<input
							type="number"
							min="100"
							step="500"
							bind:value={budgetInput}
							class="flex-1 px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm font-bold text-slate-900 dark:text-white"
						/>
						<Button
							type="button"
							onclick={saveBudget}
							disabled={savingBudget}
							class="bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold text-xs rounded-xl px-4 h-10 cursor-pointer"
						>
							{#if savingBudget}<Loader2 class="w-4 h-4 animate-spin" />{:else}{t('p4_save')}{/if}
						</Button>
					</div>
				</CardContent>
			</Card>
		</div>
	{/if}

	<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800 shadow-sm">
		<CardHeader class="pb-3">
			<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Gift class="w-5 h-5 text-[#00EB79]" />
				<span>{t('p4_ai_generative_custom_bundle_builder')}</span>
			</CardTitle>
		</CardHeader>
		<CardContent class="space-y-5">
			<div class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end">
				<div class="sm:col-span-5 space-y-1">
					<label for="bundle-occ" class="block text-xs font-bold text-slate-600 dark:text-slate-300">
						{t('p4_occasion_theme')}
					</label>
					<select
						id="bundle-occ"
						bind:value={occasion}
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs sm:text-sm font-semibold text-slate-900 dark:text-white"
					>
						{#each OCCASIONS as occ}
							<option value={occ.id}>{isBn ? occ.bn : occ.id}</option>
						{/each}
					</select>
				</div>
				<div class="sm:col-span-4 space-y-1">
					<label for="bundle-bgt" class="block text-xs font-bold text-slate-600 dark:text-slate-300">
						{t('p4_max_budget_bdt')}
					</label>
					<input
						id="bundle-bgt"
						type="number"
						min="100"
						step="100"
						bind:value={bundleBudget}
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs sm:text-sm font-bold text-slate-900 dark:text-white"
					/>
				</div>
				<div class="sm:col-span-3">
					<Button
						type="button"
						onclick={generateBundle}
						disabled={generating}
						class="w-full h-10 rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-xs gap-1.5 cursor-pointer"
					>
						{#if generating}
							<Loader2 class="w-4 h-4 animate-spin" />
							<span>{t('p4_building')}</span>
						{:else}
							<Sparkles class="w-4 h-4" />
							<span>{t('p4_generate_bundle')}</span>
						{/if}
					</Button>
				</div>
			</div>

			{#if bundles.length > 0}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					{#each bundles as b}
						<div class="rounded-2xl p-4 bg-slate-50/80 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700 space-y-3 flex flex-col justify-between">
							<div class="space-y-2">
								<div class="flex items-start justify-between gap-2">
									<div>
										<span class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950/60 text-emerald-700 dark:text-[#00EB79]">
											{b.occasion}
										</span>
										<h4 class="text-sm font-black text-slate-900 dark:text-white mt-1.5">{b.title}</h4>
									</div>
									<span class="text-sm font-black text-[#00c766] shrink-0">{formatPrice(b.total_bdt)}</span>
								</div>
								<p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">{b.summary}</p>
								<ul class="space-y-1 pt-1">
									{#each b.items || [] as item}
										<li class="flex items-center justify-between text-xs text-slate-700 dark:text-slate-200">
											<span class="truncate pr-2 inline-flex items-center gap-1">
												<CheckCircle2 class="w-3 h-3 text-[#00c766] shrink-0" />
												{item.name}
											</span>
											<span class="font-bold shrink-0">{formatPrice(item.price_bdt)}</span>
										</li>
									{/each}
								</ul>
							</div>
							<Button
								type="button"
								onclick={() => addBundleToCart(b)}
								class="w-full h-9 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] font-bold text-xs gap-1.5 cursor-pointer"
							>
								<ShoppingBag class="w-3.5 h-3.5" />
								<span>{t('p4_add_whole_bundle_to_cart')}</span>
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
