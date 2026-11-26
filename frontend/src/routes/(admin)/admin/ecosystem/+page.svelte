<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Boxes, CheckCircle2, XCircle, Lock, Zap } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let miniApps = $state<any[]>([]);
	let lockers = $state<any[]>([]);
	let ecosystem = $state<any>(null);

	onMount(loadAll);

	async function loadAll() {
		const [mRes, lRes, eRes] = await Promise.all([
			api.get<{ mini_apps: any[] }>('/admin/mini-apps').catch(() => null),
			api.get<{ lockers: any[] }>('/lockers').catch(() => null),
			api.get<any>('/iot/ecosystem').catch(() => null)
		]);
		if (mRes?.success && mRes.data?.mini_apps) miniApps = mRes.data.mini_apps;
		if (lRes?.success && lRes.data?.lockers) lockers = lRes.data.lockers;
		if (eRes?.success && eRes.data) ecosystem = eRes.data;
	}

	async function reviewApp(id: string, status: 'approved' | 'rejected') {
		const res = await api.put(`/admin/mini-apps/${id}/review`, { status });
		if (res.success) {
			toast.success(`Mini-App ${status}`);
			await loadAll();
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'ইকোসিস্টেম, মিনি-অ্যাপ ও IoT | KAZI Admin' : 'Ecosystem & Mini-Apps | KAZI Admin'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-10">
	<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
		<h1 class="text-xl font-black text-slate-900">{isBn ? 'মিনি-অ্যাপ গভর্ন্যান্স, স্মার্ট লকার ও EV ইকোসিস্টেম' : 'Mini-App Governance, Smart Lockers & EV Telemetry'}</h1>
		<p class="text-xs text-slate-500">{isBn ? 'থার্ড-পার্টি মিনি-অ্যাপ অনুমোদন ও স্মার্ট সিটি অবকাঠামো মনিটর করুন' : 'Approve submitted Mini-Apps and monitor Smart Parcel Lockers & EV Swap Hubs'}</p>
	</div>

	<section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
		<h2 class="mb-3 flex items-center gap-2 text-base font-extrabold text-slate-900">
			<Boxes class="h-4 w-4 text-indigo-600" /> Mini-App Review Queue ({miniApps.length})
		</h2>
		<div class="space-y-2.5">
			{#each miniApps as app (app.id)}
				<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3.5 text-xs">
					<div>
						<div class="flex items-center gap-2">
							<span class="font-extrabold text-slate-900">{app.name}</span>
							<Badge>{app.status}</Badge>
						</div>
						<p class="text-slate-500">{app.app_url} • {formatNumber(app.install_count)} installs</p>
					</div>
					<div class="flex gap-2">
						<Button size="sm" class="bg-emerald-600 text-white" onclick={() => reviewApp(app.id, 'approved')}>
							<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> Approve
						</Button>
						<Button size="sm" variant="outline" class="text-rose-600" onclick={() => reviewApp(app.id, 'rejected')}>
							<XCircle class="mr-1 h-3.5 w-3.5" /> Reject
						</Button>
					</div>
				</div>
			{:else}
				<p class="py-6 text-center text-xs text-slate-400">No Mini-Apps submitted yet.</p>
			{/each}
		</div>
	</section>

	<div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
		<section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
			<h2 class="mb-3 flex items-center gap-2 text-sm font-extrabold text-slate-900"><Lock class="h-4 w-4 text-indigo-600" /> Smart Lockers ({lockers.length})</h2>
			{#each lockers as l (l.id)}
				<div class="mb-2 flex justify-between rounded-xl bg-slate-50 px-3 py-2 text-xs">
					<span class="font-bold">{l.location_name}</span>
					<span class="font-mono text-emerald-700">{l.available_compartments}/{l.total_compartments} free</span>
				</div>
			{/each}
		</section>
		<section class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
			<h2 class="mb-3 flex items-center gap-2 text-sm font-extrabold text-slate-900"><Zap class="h-4 w-4 text-emerald-600" /> EV Swap Stations ({ecosystem?.ev_stations?.length || 0})</h2>
			{#each ecosystem?.ev_stations || [] as st (st.id)}
				<div class="mb-2 flex justify-between rounded-xl bg-slate-50 px-3 py-2 text-xs">
					<span class="font-bold">{st.station_name}</span>
					<span class="font-mono text-emerald-700">{st.available_batteries}/{st.total_slots} charged</span>
				</div>
			{/each}
		</section>
	</div>
</div>
