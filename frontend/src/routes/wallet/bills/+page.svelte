<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Zap, Flame, Droplets, Wifi, Smartphone, ArrowLeft, CheckCircle2 } from 'lucide-svelte';

	const BILLERS = [
		{ id: 'electricity', label: 'বিদ্যুৎ বিল', providers: ['DESCO', 'DPDC', 'NESCO', 'Palli Bidyut'], icon: Zap },
		{ id: 'gas', label: 'গ্যাস বিল', providers: ['Titas Gas', 'Karnaphuli Gas', 'Jalalabad Gas'], icon: Flame },
		{ id: 'water', label: 'পানি বিল', providers: ['Dhaka WASA', 'Chattogram WASA'], icon: Droplets },
		{ id: 'internet', label: 'ইন্টারনেট / WiFi', providers: ['Link3', 'AmberIT', 'Carnival', 'Dot Internet'], icon: Wifi },
		{ id: 'mobile', label: 'মোবাইল রিচার্জ', providers: ['Grameenphone', 'Robi', 'Banglalink', 'Teletalk'], icon: Smartphone }
	];

	let selectedType = $state('electricity');
	let provider = $state('DESCO');
	let accountNumber = $state('');
	let amountBdt = $state(500);
	let paying = $state(false);
	let receipt = $state<any>(null);
	let balance = $state(0);

	let activeBiller = $derived(BILLERS.find((b) => b.id === selectedType) || BILLERS[0]);

	async function loadBalance() {
		const res = await api.get<{ balance_bdt?: number }>('/wallet/balance');
		if (res.success && res.data) balance = res.data.balance_bdt ?? 0;
	}

	async function payBill() {
		if (!accountNumber.trim() || amountBdt < 10) {
			toast.error('মিটার/অ্যাকাউন্ট নম্বর এবং সঠিক পরিমাণ দিন');
			return;
		}
		paying = true;
		try {
			const res = await api.post('/wallet/bills', {
				biller_type: selectedType,
				provider_name: provider,
				account_number: accountNumber.trim(),
				amount_bdt: amountBdt
			});
			if (res.success) {
				receipt = res.data;
				toast.success('বিল পেমেন্ট সফলভাবে সম্পন্ন হয়েছে!');
				await loadBalance();
			} else toast.error(res.error || 'বিল পেমেন্ট ব্যর্থ');
		} finally {
			paying = false;
		}
	}

	onMount(loadBalance);
</script>

<svelte:head><title>ইউটিলিটি বিল পেমেন্ট | KAZI Wallet</title></svelte:head>

<div class="max-w-3xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center justify-between">
		<a href="/wallet" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline"><ArrowLeft class="w-3.5 h-3.5" /> ওয়ালেটে ফিরুন</a>
		<span class="text-xs font-bold text-slate-600">ব্যালেন্স: <b class="text-[#00EB79]">৳{balance.toFixed(0)}</b></span>
	</div>

	<h1 class="text-2xl font-black text-slate-900 dark:text-white">ইউটিলিটি বিল পেমেন্ট ও রিচার্জ</h1>

	<div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
		{#each BILLERS as b}
			<button
				type="button"
				onclick={() => { selectedType = b.id; provider = b.providers[0]; }}
				class="p-3.5 rounded-2xl border flex flex-col items-center gap-1.5 text-xs font-bold cursor-pointer transition-all {selectedType === b.id ? 'bg-violet-50 border-[#00EB79] text-[#00EB79]' : 'bg-white border-slate-200 text-slate-700'}"
			>
				<b.icon class="w-5 h-5" />
				<span>{b.label}</span>
			</button>
		{/each}
	</div>

	<Card class="rounded-3xl border-slate-200/80">
		<CardContent class="p-6 space-y-4 text-xs">
			<div>
				<label for="b-prov" class="font-bold block mb-1">প্রতিষ্ঠান বেছে নিন</label>
				<select id="b-prov" bind:value={provider} class="w-full h-11 px-3 rounded-xl border bg-white text-sm">
					{#each activeBiller.providers as p}<option value={p}>{p}</option>{/each}
				</select>
			</div>
			<div>
				<label for="b-acc" class="font-bold block mb-1">অ্যাকাউন্ট / মিটার / মোবাইল নম্বর *</label>
				<input id="b-acc" bind:value={accountNumber} placeholder="যেমন: 1409283712" class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" />
			</div>
			<div>
				<label for="b-amt" class="font-bold block mb-1">বিলের পরিমাণ (৳) *</label>
				<input id="b-amt" type="number" min="10" bind:value={amountBdt} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm font-bold" />
			</div>
			<Button onclick={payBill} disabled={paying} class="w-full h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
				{paying ? 'পেমেন্ট হচ্ছে...' : `৳${amountBdt} বিল পরিশোধ করুন`}
			</Button>
			{#if receipt}
				<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 flex items-center gap-2 font-bold">
					<CheckCircle2 class="w-5 h-5 text-emerald-600" /> রিসিপ্ট #{receipt.receipt_no} — {receipt.provider} (৳{receipt.amount_bdt}) পরিশোধিত!
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
