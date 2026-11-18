<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Send, ArrowLeft, Wallet, ShieldCheck } from 'lucide-svelte';

	let balance = $state(0);
	let recipient = $state('');
	let amountBdt = $state(100);
	let note = $state('');
	let sending = $state(false);

	async function loadBalance() {
		const res = await api.get<{ balance_bdt?: number; balance?: number }>('/wallet/balance');
		if (res.success && res.data) balance = res.data.balance_bdt ?? (res.data.balance || 0) / 100;
	}

	async function sendMoney() {
		if (!recipient.trim() || amountBdt < 10) {
			toast.error('সঠিক প্রাপক (ফোন/ইমেইল) এবং কমপক্ষে ৳১০ দিন');
			return;
		}
		sending = true;
		try {
			const res = await api.post('/wallet/transfer', { recipient: recipient.trim(), amount_bdt: amountBdt, note: note.trim() });
			if (res.success) {
				toast.success(res.message || 'টাকা সফলভাবে পাঠানো হয়েছে!');
				recipient = '';
				note = '';
				await loadBalance();
			} else toast.error(res.error || 'ট্রান্সফার ব্যর্থ হয়েছে');
		} finally {
			sending = false;
		}
	}

	onMount(loadBalance);
</script>

<svelte:head><title>P2P সেন্ড মানি | KAZI Wallet</title></svelte:head>

<div class="max-w-xl mx-auto px-4 py-8 space-y-6">
	<a href="/wallet" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline"><ArrowLeft class="w-3.5 h-3.5" /> ওয়ালেটে ফিরুন</a>
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white p-6 flex items-center justify-between">
		<div>
			<p class="text-xs text-white/80">আপনার ওয়ালেট ব্যালেন্স</p>
			<p class="text-3xl font-black font-mono mt-1">৳{balance.toFixed(2)}</p>
		</div>
		<Wallet class="w-10 h-10 text-white/80" />
	</div>

	<Card class="rounded-3xl border-slate-200/80">
		<CardContent class="p-6 space-y-4">
			<h1 class="text-lg font-black text-slate-900 dark:text-white">বন্ধু বা পরিবারের কাছে ইনস্ট্যান্ট সেন্ড মানি (P2P)</h1>
			<div class="space-y-3 text-xs">
				<div><label for="p2p-rec" class="font-bold block mb-1">প্রাপকের ফোন নম্বর বা ইমেইল *</label><input id="p2p-rec" bind:value={recipient} placeholder="+8801XXXXXXXXX অথবা email@example.com" class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="p2p-amt" class="font-bold block mb-1">পরিমাণ (৳ BDT) *</label><input id="p2p-amt" type="number" min="10" bind:value={amountBdt} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm font-bold" /></div>
				<div><label for="p2p-note" class="font-bold block mb-1">রেফারেন্স / নোট (ঐচ্ছিক)</label><input id="p2p-note" bind:value={note} placeholder="যেমন: লাঞ্চ বিল শেয়ার" class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" /></div>
			</div>
			<div class="flex items-center gap-2 text-[11px] text-emerald-700 bg-emerald-50 p-3 rounded-xl">
				<ShieldCheck class="w-4 h-4 shrink-0" /> জিরো ফি · তাৎক্ষণিক অ্যাটোমিক ওয়ালেট ট্রান্সফার
			</div>
			<Button onclick={sendMoney} disabled={sending} class="w-full h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
				<Send class="w-4 h-4 mr-1.5" /> {sending ? 'পাঠানো হচ্ছে...' : `৳${amountBdt} পাঠান`}
			</Button>
		</CardContent>
	</Card>
</div>
