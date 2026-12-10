<script lang="ts">
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Sparkles, Send, Loader2, BarChart3 } from 'lucide-svelte';
	import { i18n, t, formatPrice } from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);

	let question = $state('');
	let loading = $state(false);
	let result = $state<any>(null);

	const SAMPLES_BN = [
		'What are total orders and delivered GMV, and how can we grow them further?',
		'How is our active merchant to rider ratio looking?',
		'Give me an executive summary of the current business state'
	];

	const SAMPLES_EN = [
		'What is total orders and delivered GMV, and how to scale further?',
		'What is our active merchant and rider ratio currently?',
		'Give an executive summary of current business performance'
	];

	let samples = $derived(isBn ? SAMPLES_BN : SAMPLES_EN);

	async function askBI(q?: string) {
		const text = (q || question).trim();
		if (!text) return;
		question = text;
		loading = true;
		try {
			const res = await api.post('/ai/admin/nl-query', { question: text });
			if (res.success) result = res.data;
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>{t('ai_bi_insights')} | KAZI Admin</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
			<BarChart3 class="w-6 h-6 text-[#5B4DFF]" />
			{t('natural_language_ai_bi_dashboard')}
		</h1>
		<p class="text-xs text-slate-500 mt-1">
			{t('ask_questions_in_bengali_or_english_get_instant_ex')}
		</p>
	</div>

	<div class="flex flex-wrap gap-2">
		{#each samples as s}
			<button
				type="button"
				onclick={() => askBI(s)}
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold bg-violet-50 text-[#5B4DFF] border border-violet-200 hover:bg-violet-100 cursor-pointer transition-colors"
			>
				<Sparkles class="w-3.5 h-3.5 shrink-0" />
				<span>{s}</span>
			</button>
		{/each}
	</div>

	<div class="flex gap-2">
		<input
			bind:value={question}
			onkeydown={(e) => e.key === 'Enter' && askBI()}
			placeholder={t('ask_any_business_intelligence_question')}
			class="flex-1 h-12 px-4 rounded-2xl border border-slate-200 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
		/>
		<Button
			onclick={() => askBI()}
			disabled={loading}
			class="h-12 px-6 rounded-2xl bg-[#5B4DFF] hover:bg-[#4d3ee0] text-white font-bold text-xs cursor-pointer shadow-sm"
		>
			{#if loading}
				<Loader2 class="w-4 h-4 animate-spin" />
			{:else}
				<Send class="w-4 h-4 mr-1.5" />
				{t('analyze')}
			{/if}
		</Button>
	</div>

	{#if result}
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{t('ord_detail_total_orders')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">{result.metrics?.total_orders ?? 0}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{t('delivered_gmv')}</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">{formatPrice(result.gmv_bdt || 0)}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{t('merchants')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">{result.metrics?.total_merchants ?? 0}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{t('active_riders')}</p>
					<p class="text-2xl font-black text-[#5B4DFF] mt-1">{result.metrics?.active_drivers ?? 0}</p>
				</CardContent>
			</Card>
		</div>
		<Card class="rounded-3xl border-violet-200 bg-violet-50/30 shadow-xs">
			<CardContent class="p-6 space-y-2">
				<div class="text-xs font-bold text-[#5B4DFF] flex items-center gap-1.5">
					<Sparkles class="w-4 h-4" />
					{t('ai_executive_answer')}
				</div>
				<p class="text-sm text-slate-800 whitespace-pre-line leading-relaxed">{result.answer}</p>
			</CardContent>
		</Card>
	{/if}
</div>