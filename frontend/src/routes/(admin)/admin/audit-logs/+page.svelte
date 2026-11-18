<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldCheck, RefreshCw } from 'lucide-svelte';

	let logs = $state<any[]>([]);
	let loading = $state(true);

	async function loadLogs() {
		loading = true;
		try {
			const res = await api.get<any[]>('/admin/audit-logs?limit=100');
			if (res.success && Array.isArray(res.data)) logs = res.data;
		} finally {
			loading = false;
		}
	}

	onMount(loadLogs);
</script>

<svelte:head><title>অডিট লগস | KAZI Admin</title></svelte:head>

<div class="max-w-6xl mx-auto space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><ShieldCheck class="w-6 h-6 text-[#5B4DFF]" /> অপরিবর্তনীয় অডিট লগস (Immutable Audit Trail)</h1>
			<p class="text-xs text-slate-500 mt-1">সিস্টেমের সকল অ্যাডমিন অ্যাকশন, সেটিংস পরিবর্তন ও সেটেলমেন্ট ইতিহাস</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadLogs} class="rounded-xl text-xs cursor-pointer"><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ</Button>
	</div>

	<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
		<CardContent class="p-0 divide-y divide-slate-100">
			{#if logs.length === 0}
				<p class="p-10 text-center text-xs text-slate-400">কোনো অডিট লগ এখনো রেকর্ড হয়নি — সেটিংস বা সেটেলমেন্ট আপডেট করলে এখানে দেখা যাবে।</p>
			{:else}
				{#each logs as row}
					<div class="p-4 flex flex-wrap items-center justify-between gap-2 text-xs">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Badge class="bg-violet-50 text-[#5B4DFF] font-mono">{row.action}</Badge>
								<span class="font-bold text-slate-900">{row.user_name}</span>
								<span class="text-slate-400">• {row.resource_type}</span>
							</div>
							<p class="text-[11px] text-slate-500">IP: {row.ip_address || 'internal'}</p>
						</div>
						<span class="font-mono text-[11px] text-slate-400">{new Date(row.created_at).toLocaleString('bn-BD')}</span>
					</div>
				{/each}
			{/if}
		</CardContent>
	</Card>
</div>
