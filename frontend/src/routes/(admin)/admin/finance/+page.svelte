<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Landmark, CheckCircle2, Clock, Wallet, TrendingUp, RefreshCw } from 'lucide-svelte';

	let summary = $state<any>(null);
	let settlements = $state<any[]>([]);
	let loading = $state(true);

	async function loadFinance() {
		loading = true;
		try {
			const [sRes, pRes] = await Promise.all([
				api.get('/admin/finance/summary'),
				api.get<any[]>('/admin/finance/settlements')
			]);
			if (sRes.success) summary = sRes.data;
			if (pRes.success && Array.isArray(pRes.data)) settlements = pRes.data;
		} finally {
			loading = false;
		}
	}

	async function updateSettlement(id: string, status: string) {
		const res = await api.put(`/admin/finance/settlements/${id}`, {
			status,
			reference_no: status === 'completed' ? `TXN-${Date.now().toString().slice(-6)}` : ''
		});
		if (res.success) {
			toast.success(`সেটেলমেন্ট ${status} আপডেট হয়েছে!`);
			await loadFinance();
		}
	}

	onMount(loadFinance);
</script>

<svelte:head><title>ফিন্যান্স ও সেটেলমেন্ট | KAZI Admin</title></svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><Landmark class="w-6 h-6 text-[#5B4DFF]" /> ফিন্যান্স, লেজার ও মার্চেন্ট সেটেলমেন্ট</h1>
			<p class="text-xs text-slate-500 mt-1">প্ল্যাটফর্ম GMV, কমিশন আয়, ওয়ালেট ফ্লোট এবং মার্চেন্ট পে-আউট অনুমোদন</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadFinance} class="rounded-xl text-xs cursor-pointer"><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ</Button>
	</div>

	{#if summary}
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">মোট ডেলিভার্ড GMV</p><p class="text-2xl font-black text-slate-900">৳{((summary.total_gmv || 0) / 100).toLocaleString()}</p></CardContent></Card>
			<Card class="rounded-2xl border-emerald-200 bg-emerald-50/30"><CardContent class="p-4"><p class="text-xs text-emerald-700">মোট কমিশন আয়</p><p class="text-2xl font-black text-emerald-700">৳{((summary.total_commission || 0) / 100).toLocaleString()}</p></CardContent></Card>
			<Card class="rounded-2xl border-amber-200 bg-amber-50/30"><CardContent class="p-4"><p class="text-xs text-amber-700">পেন্ডিং সেটেলমেন্ট</p><p class="text-2xl font-black text-amber-700">৳{((summary.pending_settlements || 0) / 100).toLocaleString()}</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">ওয়ালেট ফ্লোট</p><p class="text-2xl font-black text-[#5B4DFF]">৳{((summary.wallet_float || 0) / 100).toLocaleString()}</p></CardContent></Card>
		</div>
	{/if}

	<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
		<CardHeader class="border-b border-slate-100"><CardTitle class="text-sm font-bold">মার্চেন্ট পে-আউট ও সেটেলমেন্ট কিউ ({settlements.length})</CardTitle></CardHeader>
		<CardContent class="p-0 divide-y divide-slate-100">
			{#if settlements.length === 0}
				<p class="p-10 text-center text-xs text-slate-400">কোনো পে-আউট রিকোয়েস্ট নেই</p>
			{:else}
				{#each settlements as st}
					<div class="p-4 flex flex-wrap items-center justify-between gap-3">
						<div>
							<p class="text-sm font-bold text-slate-900">{st.merchant_name} — <span class="text-[#5B4DFF] font-mono">৳{((st.amount || 0) / 100).toLocaleString()}</span></p>
							<p class="text-[11px] text-slate-500">মাধ্যম: {st.method} · রেফারেন্স: {st.reference_no || 'অপেক্ষমাণ'} · {new Date(st.requested_at).toLocaleString('bn-BD')}</p>
						</div>
						<div class="flex items-center gap-2">
							<Badge class={st.status === 'completed' ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700'}>{st.status}</Badge>
							{#if st.status === 'pending' || st.status === 'processing'}
								<Button size="sm" onclick={() => updateSettlement(st.id, 'completed')} class="rounded-xl bg-emerald-600 text-white text-xs font-bold cursor-pointer">
									<CheckCircle2 class="w-3.5 h-3.5 mr-1" /> পেইড মার্ক করুন
								</Button>
							{/if}
						</div>
					</div>
				{/each}
			{/if}
		</CardContent>
	</Card>
</div>
