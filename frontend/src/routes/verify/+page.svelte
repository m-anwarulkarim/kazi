<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, QrCode, Search, Plus } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let lookupCode = $state('');
	let productName = $state('Dinajpur Organic Rice');
	let originFarm = $state('Padma Organic Farm #12');
	let batchLot = $state('LOT-2026-A9');
	let tempC = $state('4.5');
	let createdBlock = $state<any>(null);

	function goVerify() {
		if (!lookupCode.trim()) return;
		void goto(`/verify/${encodeURIComponent(lookupCode.trim())}`);
	}

	async function mintBlock() {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'নতুন ব্লক রেকর্ড করতে লগইন করুন' : 'Sign in to mint ledger proof');
			return;
		}
		const res = await api.post<any>('/ledger/record', {
			entity_type: 'farm_batch',
			product_name: productName,
			origin_farm: originFarm,
			batch_lot: batchLot,
			temperature_c: Number(tempC),
			payload: { certified_halal: true, pesticide_free: true }
		});
		if (res.success && res.data) {
			createdBlock = res.data;
			lookupCode = res.data.verification_code;
			toast.success(`SHA-256 Proof Created: ${res.data.verification_code}`);
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'ব্লকচেইন ও SHA-256 অরিজিন যাচাই | KAZI' : 'Supply-Chain SHA-256 Verifier | KAZI'}</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-6 px-4 py-10 sm:px-6">
	<div class="rounded-3xl bg-gradient-to-br from-slate-900 via-indigo-950 to-emerald-950 p-6 text-white shadow-xl sm:p-8">
		<Badge class="border-emerald-400/30 bg-emerald-500/20 text-emerald-300">
			<ShieldCheck class="mr-1.5 h-3.5 w-3.5" /> Cryptographic SHA-256 Proof Ledger
		</Badge>
		<h1 class="mt-2 text-2xl font-black sm:text-3xl">
			{isBn ? 'ফার্ম-টু-টেবিল অরিজিন ও ডেলিভারি প্রুফ যাচাই করুন' : 'Verify Farm-to-Table Origin & Delivery Proof'}
		</h1>
		<p class="mt-1 text-xs text-slate-300">
			{isBn ? 'প্রতিটি ডেলিভারি ও খামার ব্যাচের টেম্পার-প্রুফ SHA-256 হ্যাশ-চেইন যাচাই করুন' : 'Inspect tamper-evident SHA-256 hash-chained records for farm origin, cold-chain temp & delivery proofs'}
		</p>

		<div class="mt-5 flex gap-2">
			<Input bind:value={lookupCode} placeholder="Enter Verification Code (e.g. KAZI-VER-XXXXXXXX)" class="border-white/20 bg-white/10 font-mono text-white placeholder:text-slate-400" />
			<Button class="bg-emerald-500 font-bold text-slate-950 hover:bg-emerald-400" onclick={goVerify}>
				<Search class="mr-1.5 h-4 w-4" /> Verify
			</Button>
		</div>
	</div>

	<div class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
		<h2 class="flex items-center gap-2 text-base font-extrabold text-slate-900">
			<QrCode class="h-5 w-5 text-indigo-600" /> {isBn ? 'নতুন ক্রিপ্টোগ্রাফিক প্রুফ ব্লক যুক্ত করুন' : 'Mint New Supply-Chain Proof Block'}
		</h2>
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
			<Input bind:value={productName} placeholder="Product Name" />
			<Input bind:value={originFarm} placeholder="Origin Farm" />
			<Input bind:value={batchLot} placeholder="Batch Lot" />
			<Input bind:value={tempC} placeholder="Temp °C" />
		</div>
		<Button class="bg-indigo-600 font-bold text-white" onclick={mintBlock}>
			<Plus class="mr-1.5 h-4 w-4" /> Record SHA-256 Ledger Block
		</Button>

		{#if createdBlock}
			<div class="rounded-2xl border border-emerald-200 bg-emerald-50 p-4 text-xs">
				<p class="font-bold text-emerald-900">Code: <span class="font-mono">{createdBlock.verification_code}</span></p>
				<p class="mt-1 break-all font-mono text-[11px] text-slate-600">Block Hash: {createdBlock.block_hash}</p>
				<a href={`/verify/${createdBlock.verification_code}`} class="mt-2 inline-block font-bold text-indigo-700 underline">
					Open Public Verification Certificate →
				</a>
			</div>
		{/if}
	</div>
</div>
