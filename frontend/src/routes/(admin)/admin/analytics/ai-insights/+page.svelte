<script lang="ts">
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Sparkles, Send, Loader2, BarChart3 } from 'lucide-svelte';
	import { i18n } from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);

	let question = $state('');
	let loading = $state(false);
	let result = $state<any>(null);

	const SAMPLES_BN = [
		'মোট অর্ডার ও ডেলিভার্ড GMV কত এবং কীভাবে আরও বাড়ানো যাবে?',
		'আমাদের সক্রিয় মার্চেন্ট ও রাইডার রেশিও কেমন আছে?',
		'ব্যবসার বর্তমান অবস্থার একটি এক্সিকিউটিভ সামারি দাও'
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
	<title>{isBn ? 'AI BI ইনসাইটস' : 'AI BI Insights'} | KAZI Admin</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
			<BarChart3 class="w-6 h-6 text-[#5B4DFF]" />
			{isBn ? 'ন্যাচারাল ল্যাঙ্গুয়েজ AI BI ড্যাশবোর্ড' : 'Natural Language AI BI Dashboard'}
		</h1>
		<p class="text-xs text-slate-500 mt-1">
			{isBn
				? 'বাংলা বা ইংরেজিতে প্রশ্ন করুন — লাইভ ডাটাবেজ মেট্রিক্স থেকে তাৎক্ষণিক এক্সিকিউটিভ বিশ্লেষণ পান'
				: 'Ask questions in Bengali or English — get instant executive insights from live database metrics'}
		</p>
	</div>

	<div class="flex flex-wrap gap-2">
		{#each samples as s}
			<button
				type="button"
				onclick={() => askBI(s)}
				class="px-3 py-1.5 rounded-full text-xs font-bold bg-violet-50 text-[#5B4DFF] border border-violet-200 hover:bg-violet-100 cursor-pointer transition-colors"
			>
				✨ {s}
			</button>
		{/each}
	</div>

	<div class="flex gap-2">
		<input
			bind:value={question}
			onkeydown={(e) => e.key === 'Enter' && askBI()}
			placeholder={isBn ? 'যেকোনো বিজনেস প্রশ্ন লিখুন...' : 'Ask any business intelligence question...'}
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
				{isBn ? 'বিশ্লেষণ করুন' : 'Analyze'}
			{/if}
		</Button>
	</div>

	{#if result}
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'মোট অর্ডার' : 'Total Orders'}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">{result.metrics?.total_orders ?? 0}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'ডেলিভার্ড GMV' : 'Delivered GMV'}</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">৳{(result.gmv_bdt || 0).toLocaleString()}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'মার্চেন্ট' : 'Merchants'}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">{result.metrics?.total_merchants ?? 0}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4">
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'সক্রিয় রাইডার' : 'Active Riders'}</p>
					<p class="text-2xl font-black text-[#5B4DFF] mt-1">{result.metrics?.active_drivers ?? 0}</p>
				</CardContent>
			</Card>
		</div>
		<Card class="rounded-3xl border-violet-200 bg-violet-50/30 shadow-xs">
			<CardContent class="p-6 space-y-2">
				<div class="text-xs font-bold text-[#5B4DFF] flex items-center gap-1.5">
					<Sparkles class="w-4 h-4" />
					{isBn ? 'AI এক্সিকিউটিভ উত্তর' : 'AI Executive Answer'}
				</div>
				<p class="text-sm text-slate-800 whitespace-pre-line leading-relaxed">{result.answer}</p>
			</CardContent>
		</Card>
	{/if}
</div>