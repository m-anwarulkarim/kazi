<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { ShieldCheck, ShieldAlert, ArrowLeft, Thermometer, MapPin, Hash } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let code = $derived(page.params.code || '');
	let loading = $state(true);
	let proof = $state<any>(null);

	onMount(async () => {
		try {
			const res = await api.get<any>(`/ledger/verify/${encodeURIComponent(code)}`);
			if (res.success && res.data) proof = res.data;
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Verify {code} | KAZI Ledger</title>
</svelte:head>

<div class="mx-auto max-w-3xl space-y-6 px-4 py-10">
	<a href="/verify" class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-900">
		<ArrowLeft class="h-3.5 w-3.5" /> {isBn ? 'ভেরিফায়ারে ফিরুন' : 'Back to Verifier'}
	</a>

	{#if loading}
		<div class="h-56 animate-pulse rounded-3xl bg-slate-200"></div>
	{:else if !proof}
		<div class="rounded-3xl border border-rose-200 bg-rose-50 p-10 text-center">
			<ShieldAlert class="mx-auto mb-3 h-12 w-12 text-rose-500" />
			<h1 class="text-xl font-black text-rose-900">Verification Code Not Found</h1>
			<p class="mt-1 font-mono text-xs text-rose-700">{code}</p>
		</div>
	{:else}
		<div class="rounded-3xl border border-emerald-200 bg-white p-6 shadow-lg sm:p-8">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-5">
				<div class="flex items-center gap-3">
					<div class="grid h-12 w-12 place-items-center rounded-2xl bg-emerald-100 text-emerald-700">
						<ShieldCheck class="h-7 w-7" />
					</div>
					<div>
						<Badge class="bg-emerald-500 text-slate-950">{proof.verified ? 'CRYPTOGRAPHICALLY VERIFIED' : 'INVALID'}</Badge>
						<h1 class="mt-1 font-mono text-lg font-black text-slate-900">{proof.verification_code}</h1>
					</div>
				</div>
				<Badge variant="outline" class="uppercase">{proof.entity_type}</Badge>
			</div>

			<div class="mt-5 grid grid-cols-1 gap-4 text-sm sm:grid-cols-3">
				<div class="rounded-2xl bg-slate-50 p-4">
					<p class="text-xs text-slate-500">Product</p>
					<p class="mt-1 font-extrabold text-slate-900">{proof.product_name || 'Verified Parcel'}</p>
				</div>
				<div class="rounded-2xl bg-slate-50 p-4">
					<p class="flex items-center gap-1 text-xs text-slate-500"><MapPin class="h-3.5 w-3.5" /> Origin / Batch</p>
					<p class="mt-1 font-extrabold text-slate-900">{proof.origin_farm || proof.batch_lot || 'Dhaka Hub'}</p>
				</div>
				<div class="rounded-2xl bg-slate-50 p-4">
					<p class="flex items-center gap-1 text-xs text-slate-500"><Thermometer class="h-3.5 w-3.5" /> Cold-Chain</p>
					<p class="mt-1 font-extrabold text-slate-900">{proof.temperature_c != null ? `${proof.temperature_c} °C` : 'Ambient'}</p>
				</div>
			</div>

			<div class="mt-5 space-y-2 rounded-2xl bg-slate-950 p-4 font-mono text-[11px] text-emerald-400">
				<p class="flex items-center gap-1.5 text-slate-400"><Hash class="h-3.5 w-3.5" /> SHA-256 Hash Chain</p>
				<p class="break-all"><span class="text-slate-400">Prev Hash:  </span>{proof.prev_hash}</p>
				<p class="break-all"><span class="text-slate-400">Block Hash: </span>{proof.block_hash}</p>
			</div>
		</div>
	{/if}
</div>
