<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		TrendingUp,
		CloudRain,
		Sun,
		Flame,
		CheckCircle2,
		Leaf,
		Scale,
		BarChart3
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let generating = $state(false);
	let weather = $state<'clear' | 'rainy' | 'peak_heat'>('clear');

	let rules = $state<any[]>([]);
	let intel = $state<any[]>([]);
	let products = $state<any[]>([]);
	let surplusListings = $state<any[]>([]);

	// Waste rescue form
	let wasteProductId = $state('');
	let wasteDiscountPct = $state(40);
	let wasteQuantity = $state(5);
	let wasteHoursValid = $state(6);
	let publishingWaste = $state(false);

	onMount(loadIntel);

	async function loadIntel() {
		loading = true;
		try {
			const res = await api.get<any>('/restaurants/my/pricing-intel');
			if (res.success && res.data) {
				rules = res.data.rules || [];
				intel = res.data.competitor_intel || [];
				products = res.data.products || [];
				surplusListings = res.data.surplus_listings || [];
				if (products.length > 0 && !wasteProductId) {
					wasteProductId = products[0].id;
				}
			}
		} catch {
			toast.error(t('ui_failed_to_load_pricing_intelligence'));
		} finally {
			loading = false;
		}
	}

	async function generateRules() {
		generating = true;
		try {
			const res = await api.post<{ generated: number }>('/restaurants/my/pricing-intel/generate', { weather });
			if (res.success) {
				toast.success(
					`Generated ${res.data?.generated ?? 0} AI dynamic pricing suggestions`
				);
				await loadIntel();
			}
		} finally {
			generating = false;
		}
	}

	async function applyRule(ruleId: string) {
		const res = await api.post(`/restaurants/my/pricing-intel/${ruleId}/apply`, {});
		if (res.success) {
			toast.success(t('ui_new_price_applied_to_product'));
			await loadIntel();
		}
	}

	async function publishWaste() {
		if (!wasteProductId) return;
		publishingWaste = true;
		try {
			const res = await api.post('/restaurants/my/waste-rescue', {
				product_id: wasteProductId,
				discount_pct: Number(wasteDiscountPct),
				quantity: Number(wasteQuantity),
				hours_valid: Number(wasteHoursValid)
			});
			if (res.success) {
				toast.success(t('ui_published_to_surplus_rescue_sustainability'));
				await loadIntel();
			}
		} finally {
			publishingWaste = false;
		}
	}
</script>

<svelte:head>
	<title>{t('ui_ai_pricing_waste_rescue_kazi_merchant')}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-12">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-3xl bg-gradient-to-r from-slate-900 via-indigo-950 to-emerald-950 p-6 text-white shadow-lg">
		<div>
			<Badge class="border-indigo-400/30 bg-indigo-500/20 text-indigo-200">
				<Sparkles class="mr-1 h-3.5 w-3.5" /> Merchant AI Growth OS
			</Badge>
			<h1 class="mt-2 text-2xl font-black tracking-tight">
				{t('ui_ai_dynamic_pricing_competitor_intel_waste_')}
			</h1>
			<p class="mt-1 text-xs text-muted-foreground">
				{t('ui_optimize_margins_with_weather_demand_prici')}
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<FilterDropdown
				value={weather}
				options={[
					{ value: 'clear', label: t('ui_clear_weather'), dotColor: 'emerald' },
					{ value: 'rainy', label: t('ui_rainy_surge_demand'), dotColor: 'indigo' },
					{ value: 'peak_heat', label: t('ui_peak_heat'), dotColor: 'amber' }
				]}
				showAllOption={false}
				searchable={false}
				icon={Sun}
				widthClass="w-52"
				menuWidthClass="w-60"
				onchange={(val) => (weather = val as 'clear' | 'rainy' | 'peak_heat')}
			/>
			<Button class="bg-emerald-500 font-bold text-foreground hover:bg-emerald-400" disabled={generating} onclick={generateRules}>
				<TrendingUp class="mr-1.5 h-4 w-4" />
				{generating ? (t('ui_analyzing')) : (t('ui_generate_ai_prices'))}
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="h-48 animate-pulse rounded-2xl bg-muted"></div>
	{:else}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
			<!-- Dynamic Pricing Suggestions -->
			<section class="rounded-2xl border border-border bg-background p-5 shadow-xs">
				<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-foreground">
					<Flame class="h-4 w-4 text-amber-500" />
					{t('ui_ai_dynamic_menu_pricing_suggestions')}
				</h2>
				{#if rules.length === 0}
					<p class="py-8 text-center text-xs text-muted-foreground">
						{t('ui_click_generate_ai_prices_above_to_compute_')}
					</p>
				{:else}
					<div class="max-h-96 space-y-2.5 overflow-y-auto pr-1">
						{#each rules as rule (rule.id)}
							<div class="flex items-center justify-between gap-3 rounded-xl border border-border bg-muted p-3.5">
								<div class="min-w-0 flex-1">
									<div class="flex items-center gap-2">
										<p class="truncate text-sm font-bold text-foreground">{rule.product_name}</p>
										<Badge class={rule.status === 'applied' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}>
											{rule.status}
										</Badge>
									</div>
									<p class="mt-0.5 text-xs text-muted-foreground">{rule.reason}</p>
									<div class="mt-1.5 flex items-center gap-2 text-xs">
										<span class="text-muted-foreground line-through">{formatPrice(Math.round(rule.current_price / 100))}</span>
										<span class="font-black text-indigo-700">→ {formatPrice(Math.round(rule.suggested_price / 100))}</span>
										<span class="text-[10px] text-muted-foreground">({rule.weather_factor})</span>
									</div>
								</div>
								{#if rule.status === 'pending'}
									<Button size="sm" class="shrink-0 bg-indigo-600 text-xs font-bold text-white hover:bg-indigo-500" onclick={() => applyRule(rule.id)}>
										<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> {t('ui_apply')}
									</Button>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			</section>

			<!-- Expiry & Waste Rescue Auto-Publisher -->
			<section class="rounded-2xl border border-emerald-200 bg-emerald-50/40 p-5 shadow-xs">
				<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-emerald-950">
					<Leaf class="h-4 w-4 text-emerald-600" />
					{t('ui_expiry_surplus_waste_rescue')}
				</h2>
				<div class="space-y-3 rounded-xl border border-emerald-200 bg-background p-4">
					<div>
						<span class="mb-1 block text-xs font-bold text-foreground">{t('ui_select_product_2')}</span>
						<FilterDropdown
							bind:value={wasteProductId}
							options={products.map((p): FilterOption => ({
								value: p.id,
								label: p.name,
								badge: formatPrice(Math.round(p.price / 100))
							}))}
							showAllOption={false}
							placeholder="Search product..."
							widthClass="w-full"
							menuWidthClass="w-72"
						/>
					</div>
					<div class="grid grid-cols-3 gap-2">
						<div>
							<label class="mb-1 block text-[11px] font-bold text-muted-foreground" for="wr-disc">{t('ui_discount_3')}</label>
							<Input id="wr-disc" type="number" bind:value={wasteDiscountPct} min={10} max={85} />
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-bold text-muted-foreground" for="wr-qty">{t('ord_detail_col_qty')}</label>
							<Input id="wr-qty" type="number" bind:value={wasteQuantity} min={1} />
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-bold text-muted-foreground" for="wr-hrs">{t('ui_hours_valid')}</label>
							<Input id="wr-hrs" type="number" bind:value={wasteHoursValid} min={1} max={48} />
						</div>
					</div>
					<Button class="w-full bg-emerald-600 font-bold text-white hover:bg-emerald-500" disabled={publishingWaste} onclick={publishWaste}>
						<Leaf class="mr-1.5 h-4 w-4" />
						{publishingWaste ? (t('ui_publishing')) : (t('ui_publish_flash_surplus_deal'))}
					</Button>
				</div>

				{#if surplusListings.length > 0}
					<div class="mt-4 space-y-2">
						<p class="text-xs font-bold text-emerald-900">{t('ui_active_surplus_listings')}</p>
						{#each surplusListings as s (s.id)}
							<div class="flex items-center justify-between rounded-xl bg-background px-3 py-2 text-xs shadow-2xs">
								<span class="font-bold text-foreground">{s.product_name} (x{s.quantity})</span>
								<span>
									<span class="text-muted-foreground line-through">{formatPrice(Math.round(s.original_price / 100))}</span>
									<b class="ml-1.5 text-emerald-700">{formatPrice(Math.round(s.discounted_price / 100))}</b>
								</span>
							</div>
						{/each}
					</div>
				{/if}
			</section>
		</div>

		<!-- Competitor Price Intelligence -->
		<section class="rounded-2xl border border-border bg-background p-5 shadow-xs">
			<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-foreground">
				<BarChart3 class="h-4 w-4 text-indigo-600" />
				{t('ui_competitor_price_intelligence_same_categor')}
			</h2>
			<div class="overflow-x-auto">
				<table class="w-full text-left text-xs">
					<thead>
						<tr class="border-b border-border text-muted-foreground">
							<th class="py-2.5 pr-4 font-bold">{t('ui_product')}</th>
							<th class="py-2.5 pr-4 font-bold">{t('ui_my_price')}</th>
							<th class="py-2.5 pr-4 font-bold">{t('ui_market_avg')}</th>
							<th class="py-2.5 pr-4 font-bold">{t('ui_min_max')}</th>
							<th class="py-2.5 font-bold">{t('ui_position')}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each intel as row (row.product_id)}
							<tr>
								<td class="py-3 pr-4 font-bold text-foreground">{row.product_name}</td>
								<td class="py-3 pr-4 font-extrabold text-indigo-700">{formatPrice(Math.round(row.my_price / 100))}</td>
								<td class="py-3 pr-4 font-semibold text-foreground">{formatPrice(Math.round(row.market_avg_price / 100))}</td>
								<td class="py-3 pr-4 text-muted-foreground">
									{formatPrice(Math.round(row.market_min_price / 100))} – {formatPrice(Math.round(row.market_max_price / 100))}
								</td>
								<td class="py-3">
									<Badge class={row.position === 'below_market' ? 'bg-emerald-100 text-emerald-800' : row.position === 'premium' ? 'bg-amber-100 text-amber-800' : 'bg-blue-100 text-blue-800'}>
										{row.position.replace('_', ' ')}
									</Badge>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	{/if}
</div>
