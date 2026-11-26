<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Key, Webhook, Boxes, Plus, Trash2, Copy, Send, CheckCircle2, Terminal } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let keys = $state<any[]>([]);
	let webhooks = $state<any[]>([]);
	let logs = $state<any[]>([]);
	let newSecretKey = $state('');

	let keyName = $state('');
	let creatingKey = $state(false);
	let pingKey = $state('');
	let pingResult = $state<any>(null);

	let hookUrl = $state('https://example.com/kazi-webhook');
	let creatingHook = $state(false);

	let appName = $state('');
	let appUrl = $state('https://kazi-miniapp.example.com');
	let appDesc = $state('');
	let appCat = $state('utility');
	let submittingApp = $state(false);

	onMount(async () => {
		if (auth.isLoggedIn) await loadAll();
	});

	async function loadAll() {
		const [kRes, wRes] = await Promise.all([
			api.get<{ keys: any[] }>('/developer/keys').catch(() => null),
			api.get<{ webhooks: any[]; logs: any[] }>('/developer/webhooks').catch(() => null)
		]);
		if (kRes?.success && kRes.data?.keys) keys = kRes.data.keys;
		if (wRes?.success && wRes.data) {
			webhooks = wRes.data.webhooks || [];
			logs = wRes.data.logs || [];
		}
	}

	async function generateKey() {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'API কী তৈরি করতে লগইন করুন' : 'Sign in to generate API keys');
			return;
		}
		if (!keyName.trim()) return;
		creatingKey = true;
		try {
			const res = await api.post<any>('/developer/keys', { name: keyName.trim() });
			if (res.success && res.data?.secret_key) {
				newSecretKey = res.data.secret_key;
				pingKey = res.data.secret_key;
				keyName = '';
				toast.success(isBn ? 'নতুন API কী তৈরি হয়েছে! কপি করে সংরক্ষণ করুন।' : 'API Key generated! Save it safely.');
				await loadAll();
			}
		} finally {
			creatingKey = false;
		}
	}

	async function revokeKey(id: string) {
		await api.delete(`/developer/keys/${id}`);
		toast.info(isBn ? 'API কী বাতিল করা হয়েছে' : 'API key revoked');
		await loadAll();
	}

	async function testPOSPing() {
		if (!pingKey.trim()) return;
		const r = await fetch('/api/v1/pos/ping', { headers: { 'X-API-Key': pingKey.trim() } });
		pingResult = await r.json();
	}

	async function registerWebhook() {
		if (!hookUrl.trim()) return;
		creatingHook = true;
		try {
			const res = await api.post('/developer/webhooks', { url: hookUrl.trim(), events: ['order.created', 'order.delivered'] });
			if (res.success) {
				toast.success(isBn ? 'ওয়েবহুক যুক্ত হয়েছে' : 'Webhook registered');
				await loadAll();
			} else {
				toast.error(res.message || 'Merchant profile required');
			}
		} finally {
			creatingHook = false;
		}
	}

	async function testWebhook(id: string) {
		const res = await api.post(`/developer/webhooks/${id}/test`, {});
		if (res.success) {
			toast.success('Sandbox webhook delivered (HTTP 200)');
			await loadAll();
		}
	}

	async function submitMiniApp() {
		if (!auth.isLoggedIn || !appName.trim() || !appUrl.trim()) return;
		submittingApp = true;
		try {
			const res = await api.post('/mini-apps', {
				name: appName.trim(),
				app_url: appUrl.trim(),
				description: appDesc.trim(),
				category: appCat
			});
			if (res.success) {
				toast.success(isBn ? 'মিনি-অ্যাপ রিভিউয়ের জন্য জমা হয়েছে!' : 'Mini-App submitted for review!');
				appName = '';
				appDesc = '';
			} else {
				toast.error(res.message || 'Submission failed');
			}
		} finally {
			submittingApp = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'ডেভেলপার পোর্টাল ও POS API | KAZI' : 'Developer Portal & POS API | KAZI'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-8 px-4 py-8 sm:px-6">
	<div class="rounded-3xl bg-gradient-to-br from-slate-900 via-indigo-950 to-slate-950 p-6 text-white shadow-xl sm:p-8">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div>
				<Badge class="border-indigo-400/30 bg-indigo-500/20 text-indigo-200">
					<Terminal class="mr-1.5 h-3.5 w-3.5" /> Open Ecosystem • Phase 8
				</Badge>
				<h1 class="mt-2 text-2xl font-black sm:text-3xl">
					{isBn ? 'ডেভেলপার পোর্টাল, POS API ও মিনি-অ্যাপ SDK' : 'Developer Portal, POS API Keys & Mini-App Studio'}
				</h1>
				<p class="mt-1 text-xs text-slate-300">
					{isBn ? 'কাস্টম POS ইন্টিগ্রেশন, ওয়েবহুক ডেলিভারি লগ এবং থার্ড-পার্টি মিনি-অ্যাপ পাবলিশ করুন' : 'Generate SHA-256 API keys for POS sync, monitor webhook deliveries & publish Mini-Apps'}
				</p>
			</div>
			<div class="flex gap-2">
				<a href="/mini-apps" class="rounded-xl bg-emerald-500 px-4 py-2 text-xs font-extrabold text-slate-950 hover:bg-emerald-400">Mini-App Store</a>
				<a href="/ecosystem" class="rounded-xl bg-white/10 px-4 py-2 text-xs font-bold text-white hover:bg-white/20">IoT & EV Hub</a>
			</div>
		</div>
	</div>

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
		<!-- API Keys -->
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
			<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
				<Key class="h-5 w-5 text-indigo-600" /> {isBn ? 'API কী ম্যানেজার' : 'API Keys & POS Auth'}
			</h2>
			<div class="flex gap-2">
				<Input bind:value={keyName} placeholder="POS Terminal #1" />
				<Button class="bg-indigo-600 text-white hover:bg-indigo-500" disabled={creatingKey} onclick={generateKey}>
					<Plus class="mr-1 h-4 w-4" /> Generate
				</Button>
			</div>

			{#if newSecretKey}
				<div class="rounded-2xl border border-emerald-300 bg-emerald-50 p-3.5 text-xs">
					<p class="font-bold text-emerald-900">Copy your secret key now (shown once):</p>
					<div class="mt-1 flex items-center justify-between gap-2 font-mono text-emerald-800">
						<span class="truncate">{newSecretKey}</span>
						<button type="button" onclick={() => { void navigator.clipboard?.writeText(newSecretKey); toast.success('Copied'); }} class="rounded bg-emerald-200 px-2 py-1 font-bold">
							<Copy class="h-3.5 w-3.5" />
						</button>
					</div>
				</div>
			{/if}

			<div class="space-y-2">
				{#each keys as k (k.id)}
					<div class="flex items-center justify-between rounded-xl border border-slate-100 bg-slate-50 px-3.5 py-2.5 text-xs">
						<div>
							<p class="font-bold text-slate-900">{k.name}</p>
							<p class="font-mono text-[11px] text-slate-500">{k.key_prefix}•••••••• • Limit {k.rate_limit}/hr</p>
						</div>
						<button type="button" onclick={() => revokeKey(k.id)} class="rounded-lg p-1.5 text-rose-500 hover:bg-rose-50">
							<Trash2 class="h-4 w-4" />
						</button>
					</div>
				{:else}
					<p class="text-xs text-slate-400">No active API keys.</p>
				{/each}
			</div>

			<div class="space-y-2 border-t border-slate-100 pt-3">
				<p class="text-xs font-bold text-slate-700">Live POS Ping Tester (`GET /api/v1/pos/ping`)</p>
				<div class="flex gap-2">
					<Input bind:value={pingKey} placeholder="Paste kz_live_... key" class="font-mono text-xs" />
					<Button variant="outline" size="sm" onclick={testPOSPing}>Ping POS</Button>
				</div>
				{#if pingResult}
					<pre class="overflow-x-auto rounded-xl bg-slate-950 p-3 text-[11px] text-emerald-400">{JSON.stringify(pingResult, null, 2)}</pre>
				{/if}
			</div>
		</section>

		<!-- Webhooks & Mini-App Submission -->
		<div class="space-y-6">
			<section class="space-y-3 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
				<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
					<Webhook class="h-5 w-5 text-emerald-600" /> {isBn ? 'ওয়েবহুক ডেলিভারি কনসোল' : 'Webhooks & Delivery Logs'}
				</h2>
				<div class="flex gap-2">
					<Input bind:value={hookUrl} placeholder="https://your-pos.com/webhook" />
					<Button class="bg-emerald-600 text-white" disabled={creatingHook} onclick={registerWebhook}>Add</Button>
				</div>
				{#each webhooks as wh (wh.id)}
					<div class="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2 text-xs">
						<span class="truncate font-mono">{wh.url}</span>
						<Button size="sm" variant="outline" onclick={() => testWebhook(wh.id)}>
							<Send class="mr-1 h-3 w-3" /> Test
						</Button>
					</div>
				{/each}
				{#if logs.length > 0}
					<div class="max-h-32 space-y-1.5 overflow-y-auto pt-2 text-[11px]">
						{#each logs as l (l.id)}
							<div class="flex items-center justify-between rounded-lg bg-slate-100 px-2.5 py-1.5">
								<span class="font-bold text-slate-700">{l.event_type}</span>
								<Badge class="bg-emerald-100 text-emerald-800"><CheckCircle2 class="mr-1 h-3 w-3" /> HTTP {l.response_status}</Badge>
							</div>
						{/each}
					</div>
				{/if}
			</section>

			<section class="space-y-3 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
				<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
					<Boxes class="h-5 w-5 text-amber-500" /> {isBn ? 'নতুন মিনি-অ্যাপ সাবমিট করুন' : 'Publish a Mini-App'}
				</h2>
				<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
					<Input bind:value={appName} placeholder="Mini-App Name" />
					<Input bind:value={appUrl} placeholder="https://..." />
				</div>
				<div class="flex gap-2">
					<Input bind:value={appDesc} placeholder="Short description" class="flex-1" />
					<select bind:value={appCat} class="h-9 rounded-md border border-slate-200 px-3 text-xs">
						<option value="utility">Utility</option>
						<option value="games">Games</option>
						<option value="finance">Finance</option>
						<option value="travel">Travel</option>
					</select>
				</div>
				<Button class="w-full bg-amber-500 font-bold text-slate-950 hover:bg-amber-400" disabled={submittingApp} onclick={submitMiniApp}>
					{submittingApp ? '...' : (isBn ? 'রিভিউয়ের জন্য জমা দিন' : 'Submit Mini-App for Approval')}
				</Button>
			</section>
		</div>
	</div>
</div>
