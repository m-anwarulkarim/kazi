<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldCheck, RefreshCw } from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	let logs = $state<any[]>([]);
	let loading = $state(true);
	let searchQuery = $state('');

	const filteredLogs = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return logs;
		return logs.filter(
			(r) =>
				(r.action ?? '').toLowerCase().includes(q) ||
				(r.user_name ?? '').toLowerCase().includes(q) ||
				(r.resource_type ?? '').toLowerCase().includes(q) ||
				(r.resource_id ?? '').toString().toLowerCase().includes(q) ||
				(r.ip_address ?? '').toLowerCase().includes(q) ||
				(r.id ?? '').toString().toLowerCase().includes(q)
		);
	});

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

<svelte:head><title>Audit Logs | KAZI Admin</title></svelte:head>

<div class="max-w-6xl mx-auto space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><ShieldCheck class="w-6 h-6 text-[#5B4DFF]" /> Immutable Audit Trail</h1>
			<p class="text-xs text-slate-500 mt-1">All admin actions, settings changes, and settlement history across the system</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadLogs} class="rounded-xl text-xs cursor-pointer"><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" /> Refresh</Button>
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder="Search by action, user, resource, IP..." resultCount={filteredLogs.length} totalCount={logs.length} />

	<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
		<CardContent class="p-0 divide-y divide-slate-100">
			{#if filteredLogs.length === 0}
				<div class="p-10 flex flex-col items-center gap-2 text-center text-xs text-slate-400">
					<p>
						{searchQuery.trim()
							? 'No audit logs match your search.'
							: 'No audit logs recorded yet — updates to settings or settlements will appear here.'}
					</p>
					{#if searchQuery.trim()}
						<Button variant="outline" size="sm" class="rounded-xl text-xs" onclick={() => (searchQuery = '')}>
							Clear search
						</Button>
					{/if}
				</div>
			{:else}
				{#each filteredLogs as row}
					<div class="p-4 flex flex-wrap items-center justify-between gap-2 text-xs">
						<div class="space-y-0.5">
							<div class="flex items-center gap-2">
								<Badge class="bg-violet-50 text-[#5B4DFF] font-mono">{row.action}</Badge>
								<span class="font-bold text-slate-900">{row.user_name}</span>
								<span class="text-slate-400">• {row.resource_type}</span>
							</div>
							<p class="text-[11px] text-slate-500">IP: {row.ip_address || 'internal'}</p>
						</div>
						<span class="font-mono text-[11px] text-slate-400">{new Date(row.created_at).toLocaleString('en-US')}</span>
					</div>
				{/each}
			{/if}
		</CardContent>
	</Card>
</div>
