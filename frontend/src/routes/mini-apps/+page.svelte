<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Boxes, Download, Play, X, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let apps = $state<any[]>([]);
	let loading = $state(true);
	let activeSandbox = $state<any | null>(null);

	onMount(loadApps);

	async function loadApps() {
		loading = true;
		try {
			const res = await api.get<{ mini_apps: any[] }>('/mini-apps');
			if (res.success && res.data?.mini_apps) apps = res.data.mini_apps;
		} finally {
			loading = false;
		}
	}

	async function installApp(app: any) {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'ইনস্টল করতে লগইন করুন' : 'Sign in to install mini-apps');
			return;
		}
		const res = await api.post(`/mini-apps/${app.id}/install`, {});
		if (res.success) {
			app.installed = true;
			app.install_count = (app.install_count || 0) + 1;
			toast.success(`${app.name} installed!`);
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'মিনি-অ্যাপ স্টোর | KAZI SuperApp' : 'Mini-App Store | KAZI SuperApp'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 px-4 py-8 sm:px-6">
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-3xl bg-gradient-to-r from-indigo-950 via-violet-900 to-slate-900 p-6 text-white shadow-lg">
		<div>
			<h1 class="flex items-center gap-2 text-2xl font-black">
				<Boxes class="h-6 w-6 text-emerald-400" />
				{isBn ? 'KAZI মিনি-অ্যাপ স্টোর ও স্যান্ডবক্স' : 'KAZI Mini-App Store & Sandbox Runtime'}
			</h1>
			<p class="mt-1 text-xs text-slate-300">
				{isBn ? 'কোনো আলাদা ডাউনলোড ছাড়াই সুপারঅ্যাপের ভেতরেই থার্ড-পার্টি মিনি-অ্যাপ চালান' : 'Launch instant third-party Mini-Apps inside KAZI SuperApp with zero extra downloads'}
			</p>
		</div>
		<a href="/developer" class="rounded-xl bg-white/10 px-4 py-2 text-xs font-bold hover:bg-white/20">Developer Portal →</a>
	</div>

	{#if loading}
		<div class="h-44 animate-pulse rounded-2xl bg-slate-200"></div>
	{:else if apps.length === 0}
		<div class="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm text-slate-500">
			{isBn ? 'এখনো কোনো মিনি-অ্যাপ পাবলিশ হয়নি। ডেভেলপার পোর্টাল থেকে একটি যুক্ত করুন।' : 'No approved Mini-Apps yet. Submit one from the Developer Portal!'}
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each apps as app (app.id)}
				<div class="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
					<div>
						<div class="flex items-center justify-between">
							<Badge variant="outline" class="text-[10px] uppercase">{app.category}</Badge>
							<Badge class={app.status === 'approved' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}>{app.status}</Badge>
						</div>
						<h2 class="mt-3 text-base font-extrabold text-slate-900">{app.name}</h2>
						<p class="mt-1 text-xs text-slate-500">{app.description || 'Third-party KAZI Mini-App'}</p>
					</div>
					<div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
						<span class="text-xs font-semibold text-slate-400">{formatNumber(app.install_count)} installs</span>
						<div class="flex gap-2">
							{#if !app.installed}
								<Button size="sm" variant="outline" onclick={() => installApp(app)}>
									<Download class="mr-1 h-3.5 w-3.5" /> Install
								</Button>
							{:else}
								<Badge class="bg-indigo-50 text-indigo-700"><CheckCircle2 class="mr-1 h-3 w-3" /> Installed</Badge>
							{/if}
							<Button size="sm" class="bg-indigo-600 text-white" onclick={() => (activeSandbox = app)}>
								<Play class="mr-1 h-3.5 w-3.5" /> Launch
							</Button>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

{#if activeSandbox}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4 backdrop-blur-sm">
		<div class="flex h-[80vh] w-full max-w-3xl flex-col overflow-hidden rounded-3xl bg-white shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 bg-slate-900 px-5 py-3 text-white">
				<span class="text-sm font-extrabold">{activeSandbox.name} (Sandboxed Runtime)</span>
				<button type="button" onclick={() => (activeSandbox = null)} class="rounded-full p-1 hover:bg-white/10">
					<X class="h-5 w-5" />
				</button>
			</div>
			<div class="flex-1 bg-slate-50 p-4">
				<iframe
					src={activeSandbox.app_url}
					title={activeSandbox.name}
					sandbox="allow-scripts allow-forms"
					class="h-full w-full rounded-2xl border border-slate-200 bg-white"
				></iframe>
			</div>
		</div>
	</div>
{/if}
