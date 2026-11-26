<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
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
			toast.error(isBn ? 'প্রাইসিং ইন্টেল লোড করতে ব্যর্থ' : 'Failed to load pricing intelligence');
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
					isBn
						? `${res.data?.generated ?? 0}টি নতুন ডাইনামিক প্রাইস পরামর্শ তৈরি হয়েছে`
						: `Generated ${res.data?.generated ?? 0} AI dynamic pricing suggestions`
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
			toast.success(isBn ? 'নতুন দাম মেনুতে অ্যাপ্লাই হয়েছে!' : 'New price applied to product!');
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
				toast.success(isBn ? 'সারপ্লাস ফুড রেসকিউতে লাইভ হয়েছে!' : 'Published to Surplus Rescue (/sustainability)!');
				await loadIntel();
			}
		} finally {
			publishingWaste = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'AI ডাইনামিক প্রাইসিং ও ওয়েস্ট রেসকিউ | KAZI Merchant' : 'AI Pricing & Waste Rescue | KAZI Merchant'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-12">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-3xl bg-gradient-to-r from-slate-900 via-indigo-950 to-emerald-950 p-6 text-white shadow-lg">
		<div>
			<Badge class="border-indigo-400/30 bg-indigo-500/20 text-indigo-200">
				<Sparkles class="mr-1 h-3.5 w-3.5" /> Merchant AI Growth OS
			</Badge>
			<h1 class="mt-2 text-2xl font-black tracking-tight">
				{isBn ? 'AI ডাইনামিক প্রাইসিং, কম্পিটিটর ইন্টেল ও ওয়েস্ট রেসকিউ' : 'AI Dynamic Pricing, Competitor Intel & Waste Rescue'}
			</h1>
			<p class="mt-1 text-xs text-slate-300">
				{isBn ? 'আবহাওয়া ও চাহিদা অনুযায়ী স্মার্ট দাম, পাশের দোকানের দামের তুলনা এবং অবিক্রীত খাবার ফ্ল্যাশ ডিসকাউন্ট' : 'Optimize margins with weather/demand pricing, benchmark local competitors & rescue expiring inventory'}
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<select bind:value={weather} class="h-9 rounded-xl border border-white/20 bg-slate-900 px-3 text-xs font-bold text-white">
				<option value="clear">{isBn ? 'স্বাভাবিক আবহাওয়া' : 'Clear Weather'}</option>
				<option value="rainy">{isBn ? 'বৃষ্টি / সার্জ ডিমান্ড' : 'Rainy / Surge Demand'}</option>
				<option value="peak_heat">{isBn ? 'তীব্র গরম / ড্রিংকস ডিমান্ড' : 'Peak Heat'}</option>
			</select>
			<Button class="bg-emerald-500 font-bold text-slate-950 hover:bg-emerald-400" disabled={generating} onclick={generateRules}>
				<TrendingUp class="mr-1.5 h-4 w-4" />
				{generating ? (isBn ? 'বিশ্লেষণ হচ্ছে...' : 'Analyzing...') : (isBn ? 'AI প্রাইস সাজেশন নিন' : 'Generate AI Prices')}
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="h-48 animate-pulse rounded-2xl bg-slate-200"></div>
	{:else}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
			<!-- Dynamic Pricing Suggestions -->
			<section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
				<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-slate-900">
					<Flame class="h-4 w-4 text-amber-500" />
					{isBn ? 'AI ডাইনামিক প্রাইস পরামর্শ' : 'AI Dynamic Menu Pricing Suggestions'}
				</h2>
				{#if rules.length === 0}
					<p class="py-8 text-center text-xs text-slate-400">
						{isBn ? 'উপরের বাটনে ক্লিক করে AI ডাইনামিক প্রাইস সাজেশন তৈরি করুন।' : 'Click "Generate AI Prices" above to compute demand-based pricing.'}
					</p>
				{:else}
					<div class="max-h-96 space-y-2.5 overflow-y-auto pr-1">
						{#each rules as rule (rule.id)}
							<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3.5">
								<div class="min-w-0 flex-1">
									<div class="flex items-center gap-2">
										<p class="truncate text-sm font-bold text-slate-900">{rule.product_name}</p>
										<Badge class={rule.status === 'applied' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}>
											{rule.status}
										</Badge>
									</div>
									<p class="mt-0.5 text-xs text-slate-500">{rule.reason}</p>
									<div class="mt-1.5 flex items-center gap-2 text-xs">
										<span class="text-slate-400 line-through">{formatPrice(Math.round(rule.current_price / 100))}</span>
										<span class="font-black text-indigo-700">→ {formatPrice(Math.round(rule.suggested_price / 100))}</span>
										<span class="text-[10px] text-slate-400">({rule.weather_factor})</span>
									</div>
								</div>
								{#if rule.status === 'pending'}
									<Button size="sm" class="shrink-0 bg-indigo-600 text-xs font-bold text-white hover:bg-indigo-500" onclick={() => applyRule(rule.id)}>
										<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> {isBn ? 'অ্যাপ্লাই' : 'Apply'}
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
					{isBn ? 'মেয়াদ ও সারপ্লাস ফুড রেসকিউ (/sustainability)' : 'Expiry & Surplus Waste Rescue'}
				</h2>
				<div class="space-y-3 rounded-xl border border-emerald-200 bg-white p-4">
					<div>
						<label class="mb-1 block text-xs font-bold text-slate-700" for="wr-prod">{isBn ? 'পণ্য নির্বাচন করুন' : 'Select Product'}</label>
						<select id="wr-prod" bind:value={wasteProductId} class="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-xs">
							{#each products as p (p.id)}
								<option value={p.id}>{p.name} ({formatPrice(Math.round(p.price / 100))})</option>
							{/each}
						</select>
					</div>
					<div class="grid grid-cols-3 gap-2">
						<div>
							<label class="mb-1 block text-[11px] font-bold text-slate-600" for="wr-disc">{isBn ? 'ডিসকাউন্ট (%)' : 'Discount %'}</label>
							<Input id="wr-disc" type="number" bind:value={wasteDiscountPct} min={10} max={85} />
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-bold text-slate-600" for="wr-qty">{isBn ? 'পরিমাণ' : 'Qty'}</label>
							<Input id="wr-qty" type="number" bind:value={wasteQuantity} min={1} />
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-bold text-slate-600" for="wr-hrs">{isBn ? 'সময় (ঘণ্টা)' : 'Hours Valid'}</label>
							<Input id="wr-hrs" type="number" bind:value={wasteHoursValid} min={1} max={48} />
						</div>
					</div>
					<Button class="w-full bg-emerald-600 font-bold text-white hover:bg-emerald-500" disabled={publishingWaste} onclick={publishWaste}>
						<Leaf class="mr-1.5 h-4 w-4" />
						{publishingWaste ? (isBn ? 'পাবলিশ হচ্ছে...' : 'Publishing...') : (isBn ? 'সারপ্লাস রেসকিউতে পাবলিশ করুন' : 'Publish Flash Surplus Deal')}
					</Button>
				</div>

				{#if surplusListings.length > 0}
					<div class="mt-4 space-y-2">
						<p class="text-xs font-bold text-emerald-900">{isBn ? 'সক্রিয় সারপ্লাস ডিল' : 'Active Surplus Listings'}</p>
						{#each surplusListings as s (s.id)}
							<div class="flex items-center justify-between rounded-xl bg-white px-3 py-2 text-xs shadow-2xs">
								<span class="font-bold text-slate-800">{s.product_name} (x{s.quantity})</span>
								<span>
									<span class="text-slate-400 line-through">{formatPrice(Math.round(s.original_price / 100))}</span>
									<b class="ml-1.5 text-emerald-700">{formatPrice(Math.round(s.discounted_price / 100))}</b>
								</span>
							</div>
						{/each}
					</div>
				{/if}
			</section>
		</div>

		<!-- Competitor Price Intelligence -->
		<section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
			<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-slate-900">
				<BarChart3 class="h-4 w-4 text-indigo-600" />
				{isBn ? 'কম্পিটিটর প্রাইস ইন্টেলিজেন্স (সমজাতীয় মার্চেন্টের সাথে তুলনা)' : 'Competitor Price Intelligence (Same Category Market Benchmark)'}
			</h2>
			<div class="overflow-x-auto">
				<table class="w-full text-left text-xs">
					<thead>
						<tr class="border-b border-slate-200 text-slate-500">
							<th class="py-2.5 pr-4 font-bold">{isBn ? 'পণ্য' : 'Product'}</th>
							<th class="py-2.5 pr-4 font-bold">{isBn ? 'আপনার দাম' : 'My Price'}</th>
							<th class="py-2.5 pr-4 font-bold">{isBn ? 'বাজার গড়' : 'Market Avg'}</th>
							<th class="py-2.5 pr-4 font-bold">{isBn ? 'সর্বনিম্ন - সর্বোচ্চ' : 'Min - Max'}</th>
							<th class="py-2.5 font-bold">{isBn ? 'অবস্থান' : 'Position'}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100">
						{#each intel as row (row.product_id)}
							<tr>
								<td class="py-3 pr-4 font-bold text-slate-900">{row.product_name}</td>
								<td class="py-3 pr-4 font-extrabold text-indigo-700">{formatPrice(Math.round(row.my_price / 100))}</td>
								<td class="py-3 pr-4 font-semibold text-slate-700">{formatPrice(Math.round(row.market_avg_price / 100))}</td>
								<td class="py-3 pr-4 text-slate-500">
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
