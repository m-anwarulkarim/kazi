<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldAlert, CheckCircle2, XCircle, Zap } from 'lucide-svelte';

	let alerts = $state<any[]>([]);
	let sim = $state({ amount_bdt: 6500, payment_method: 'cod', orders_last_10m: 3, new_device: true, geo_distance_km: 12 });
	let scoreResult = $state<any>(null);

	async function loadAlerts() {
		const res = await api.get<any[]>('/admin/fraud/alerts');
		if (res.success && Array.isArray(res.data)) alerts = res.data;
	}

	async function resolveAlert(id: string, status: string) {
		const res = await api.put(`/admin/fraud/alerts/${id}`, { status });
		if (res.success) {
			toast.success(`অ্যালার্ট ${status} হয়েছে`);
			await loadAlerts();
		}
	}

	async function runScorer() {
		const res = await api.post('/admin/fraud/score', sim);
		if (res.success) scoreResult = res.data;
	}

	onMount(loadAlerts);
</script>

<svelte:head><title>ফ্রড ডিটেকশন ও রিস্ক ইঞ্জিন | KAZI Admin</title></svelte:head>

<div class="max-w-6xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><ShieldAlert class="w-6 h-6 text-rose-600" /> ফ্রড ডিটেকশন ও রিস্ক স্কোরিং ইঞ্জিন</h1>
		<p class="text-xs text-slate-500 mt-1">ভেলোসিটি, কুপন অপব্যবহার, জিও-মিসম্যাচ এবং হাই-ভ্যালু COD রিস্ক মনিটরিং</p>
	</div>

	<Card class="rounded-3xl border-rose-200/80 bg-rose-50/20">
		<CardHeader class="pb-3"><CardTitle class="text-sm font-bold flex items-center gap-2"><Zap class="w-4 h-4 text-rose-600" /> ৫-রুল লাইভ ফ্রড স্কোর সিমুলেটর</CardTitle></CardHeader>
		<CardContent class="space-y-4">
			<div class="grid grid-cols-2 sm:grid-cols-5 gap-3 text-xs">
				<div><label for="f-amt" class="font-bold block mb-1">অর্ডার (৳)</label><input id="f-amt" type="number" bind:value={sim.amount_bdt} class="w-full h-9 px-2.5 rounded-xl border bg-white" /></div>
				<div><label for="f-pm" class="font-bold block mb-1">পেমেন্ট</label><select id="f-pm" bind:value={sim.payment_method} class="w-full h-9 px-2 rounded-xl border bg-white"><option value="cod">COD</option><option value="bkash">bKash</option><option value="card">Card</option></select></div>
				<div><label for="f-vel" class="font-bold block mb-1">১০ মি. অর্ডার</label><input id="f-vel" type="number" bind:value={sim.orders_last_10m} class="w-full h-9 px-2.5 rounded-xl border bg-white" /></div>
				<div><label for="f-geo" class="font-bold block mb-1">জিও দূরত্ব (km)</label><input id="f-geo" type="number" bind:value={sim.geo_distance_km} class="w-full h-9 px-2.5 rounded-xl border bg-white" /></div>
				<div class="flex items-end"><Button onclick={runScorer} class="w-full h-9 rounded-xl bg-rose-600 text-white text-xs font-bold cursor-pointer">স্কোর যাচাই করুন</Button></div>
			</div>
			{#if scoreResult}
				<div class="p-4 rounded-2xl bg-white border border-rose-200 flex flex-wrap items-center justify-between gap-3">
					<div>
						<span class="text-xs font-bold text-slate-500">রিস্ক স্কোর:</span>
						<span class="text-2xl font-black ml-2 {scoreResult.risk_score >= 75 ? 'text-rose-600' : scoreResult.risk_score >= 45 ? 'text-amber-600' : 'text-emerald-600'}">{scoreResult.risk_score}/100 ({scoreResult.verdict.toUpperCase()})</span>
					</div>
					<div class="text-xs text-slate-600">{(scoreResult.reasons || []).join(' · ') || 'কোনো ঝুঁকি নেই'}</div>
				</div>
			{/if}
		</CardContent>
	</Card>

	<div class="space-y-3">
		{#each alerts as al}
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-4 flex flex-wrap items-center justify-between gap-3">
					<div>
						<div class="flex items-center gap-2">
							<Badge class="bg-rose-100 text-rose-700 font-bold">{al.alert_type}</Badge>
							<span class="font-mono text-xs font-black text-rose-600">Risk {al.risk_score}/100</span>
							<Badge variant="outline" class="text-[10px]">{al.status}</Badge>
						</div>
						<p class="text-[11px] font-mono text-slate-500 mt-1">{JSON.stringify(al.details)}</p>
					</div>
					{#if al.status === 'open' || al.status === 'investigating'}
						<div class="flex gap-2">
							<Button size="sm" variant="outline" onclick={() => resolveAlert(al.id, 'resolved')} class="rounded-xl text-xs text-emerald-700 cursor-pointer"><CheckCircle2 class="w-3.5 h-3.5 mr-1" /> সমাধান</Button>
							<Button size="sm" variant="outline" onclick={() => resolveAlert(al.id, 'dismissed')} class="rounded-xl text-xs text-slate-500 cursor-pointer"><XCircle class="w-3.5 h-3.5 mr-1" /> বাতিল</Button>
						</div>
					{/if}
				</CardContent>
			</Card>
		{/each}
	</div>
</div>
