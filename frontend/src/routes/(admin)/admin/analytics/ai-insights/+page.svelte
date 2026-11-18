<script lang="ts">
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Sparkles, Send, Loader2, BarChart3 } from 'lucide-svelte';

	let question = $state('');
	let loading = $state(false);
	let result = $state<any>(null);

	const SAMPLES = [
		'মোট অর্ডার ও ডেলিভার্ড GMV কত এবং কীভাবে আরও বাড়ানো যাবে?',
		'আমাদের সক্রিয় মার্চেন্ট ও রাইডার রেশিও কেমন আছে?',
		'ব্যবসার বর্তমান অবস্থার একটি এক্সিকিউটিভ সামারি দাও'
	];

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

<svelte:head><title>AI BI ইনসাইটস | KAZI Admin</title></svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><BarChart3 class="w-6 h-6 text-[#5B4DFF]" /> ন্যাচারাল ল্যাঙ্গুয়েজ AI BI ড্যাশবোর্ড</h1>
		<p class="text-xs text-slate-500 mt-1">বাংলা বা ইংরেজিতে প্রশ্ন করুন — লাইভ ডাটাবেজ মেট্রিক্স থেকে তাৎক্ষণিক এক্সিকিউটিভ বিশ্লেষণ পান</p>
	</div>

	<div class="flex flex-wrap gap-2">
		{#each SAMPLES as s}
			<button type="button" onclick={() => askBI(s)} class="px-3 py-1.5 rounded-full text-xs font-bold bg-violet-50 text-[#5B4DFF] border border-violet-200 hover:bg-violet-100 cursor-pointer">
				✨ {s}
			</button>
		{/each}
	</div>

	<div class="flex gap-2">
		<input bind:value={question} onkeydown={(e) => e.key === 'Enter' && askBI()} placeholder="যেকোনো বিজনেস প্রশ্ন লিখুন..." class="flex-1 h-12 px-4 rounded-2xl border border-slate-200 text-sm bg-white" />
		<Button onclick={() => askBI()} disabled={loading} class="h-12 px-6 rounded-2xl bg-[#5B4DFF] text-white font-bold text-xs cursor-pointer">
			{#if loading}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Send class="w-4 h-4 mr-1.5" /> বিশ্লেষণ করুন{/if}
		</Button>
	</div>

	{#if result}
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">মোট অর্ডার</p><p class="text-2xl font-black">{result.metrics?.total_orders ?? 0}</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">ডেলিভার্ড GMV</p><p class="text-2xl font-black text-emerald-600">৳{(result.gmv_bdt || 0).toLocaleString()}</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">মার্চেন্ট</p><p class="text-2xl font-black">{result.metrics?.total_merchants ?? 0}</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">সক্রিয় রাইডার</p><p class="text-2xl font-black text-[#5B4DFF]">{result.metrics?.active_drivers ?? 0}</p></CardContent></Card>
		</div>
		<Card class="rounded-3xl border-violet-200 bg-violet-50/30">
			<CardContent class="p-6 space-y-2">
				<div class="text-xs font-bold text-[#5B4DFF] flex items-center gap-1.5"><Sparkles class="w-4 h-4" /> AI এক্সিকিউটিভ উত্তর</div>
				<p class="text-sm text-slate-800 whitespace-pre-line leading-relaxed">{result.answer}</p>
			</CardContent>
		</Card>
	{/if}
</div>
