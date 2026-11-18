<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Send, ArrowLeft, Wallet, ShieldCheck, X } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	let balance = $state(0);
	let recipient = $state('');
	let amountBdt = $state(100);
	let note = $state('');
	let sending = $state(false);
	let showConfirm = $state(false);

	async function loadBalance() {
		const res = await api.get<{ balance_bdt?: number; balance?: number }>('/wallet/balance');
		if (res.success && res.data) balance = res.data.balance_bdt ?? (res.data.balance || 0) / 100;
	}

	function isSelfTransfer(value: string): boolean {
		const target = value.trim().toLowerCase();
		if (!target) return false;
		const myPhone = auth.user?.phone?.trim().toLowerCase();
		const myEmail = auth.user?.email?.trim().toLowerCase();
		return target === myPhone || target === myEmail;
	}

	function reviewTransfer() {
		if (!recipient.trim() || amountBdt < 10) {
			toast.error(
				isBn ? 'সঠিক প্রাপক (ফোন/ইমেইল) এবং কমপক্ষে ৳১০ দিন' : 'Enter a valid recipient (phone/email) and at least ৳10'
			);
			return;
		}
		if (isSelfTransfer(recipient)) {
			toast.error(isBn ? 'আপনি নিজের কাছে টাকা পাঠাতে পারবেন না' : 'You cannot send money to yourself');
			return;
		}
		if (amountBdt > balance) {
			toast.error(isBn ? 'অপর্যাপ্ত ব্যালেন্স' : 'Insufficient balance');
			return;
		}
		showConfirm = true;
	}

	async function confirmSend() {
		sending = true;
		try {
			const res = await api.post('/wallet/transfer', { recipient: recipient.trim(), amount_bdt: amountBdt, note: note.trim() });
			if (res.success) {
				toast.success(res.message || (isBn ? 'টাকা সফলভাবে পাঠানো হয়েছে!' : 'Money sent successfully!'));
				recipient = '';
				note = '';
				showConfirm = false;
				await loadBalance();
			} else {
				toast.error(res.error || (isBn ? 'ট্রান্সফার ব্যর্থ হয়েছে' : 'Transfer failed'));
			}
		} finally {
			sending = false;
		}
	}

	function cancelConfirm() {
		showConfirm = false;
	}

	onMount(loadBalance);
</script>

<svelte:head><title>{isBn ? 'P2P সেন্ড মানি | KAZI Wallet' : 'P2P Send Money | KAZI Wallet'}</title></svelte:head>

<div class="max-w-xl mx-auto px-4 py-8 space-y-6">
	<a href="/wallet" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline"><ArrowLeft class="w-3.5 h-3.5" /> {isBn ? 'ওয়ালেটে ফিরুন' : 'Back to wallet'}</a>
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white p-6 flex items-center justify-between">
		<div>
			<p class="text-xs text-white/80">{isBn ? 'আপনার ওয়ালেট ব্যালেন্স' : 'Your wallet balance'}</p>
			<p class="text-3xl font-black font-mono mt-1">৳{balance.toFixed(2)}</p>
		</div>
		<Wallet class="w-10 h-10 text-white/80" />
	</div>

	{#if showConfirm}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-4">
				<div class="flex items-center justify-between">
					<h1 class="text-lg font-black text-slate-900 dark:text-white">{isBn ? 'ট্রান্সফার নিশ্চিত করুন' : 'Confirm transfer'}</h1>
					<button onclick={cancelConfirm} class="text-slate-400 hover:text-slate-600 cursor-pointer" aria-label={isBn ? 'বাতিল' : 'Cancel'}>
						<X class="w-5 h-5" />
					</button>
				</div>
				<div class="space-y-2 text-sm bg-slate-50 rounded-xl p-4">
					<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'প্রাপক' : 'Recipient'}</span><span class="font-bold text-slate-900">{recipient}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'পরিমাণ' : 'Amount'}</span><span class="font-bold text-slate-900">৳{amountBdt}</span></div>
					{#if note.trim()}
						<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'নোট' : 'Note'}</span><span class="font-bold text-slate-900">{note}</span></div>
					{/if}
				</div>
				<p class="text-[11px] text-amber-700 bg-amber-50 p-3 rounded-xl">
					{isBn ? 'এই ট্রান্সফারটি তাৎক্ষণিক এবং ফিরিয়ে আনা যাবে না।' : 'This transfer is instant and cannot be reversed.'}
				</p>
				<div class="flex gap-2">
					<Button onclick={cancelConfirm} disabled={sending} variant="outline" class="flex-1 h-11 rounded-2xl font-bold text-sm cursor-pointer">
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button onclick={confirmSend} disabled={sending} class="flex-1 h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
						<Send class="w-4 h-4 mr-1.5" /> {sending ? (isBn ? 'পাঠানো হচ্ছে...' : 'Sending...') : (isBn ? 'নিশ্চিত ও পাঠান' : 'Confirm & Send')}
					</Button>
				</div>
			</CardContent>
		</Card>
	{:else}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-4">
				<h1 class="text-lg font-black text-slate-900 dark:text-white">
					{isBn ? 'বন্ধু বা পরিবারের কাছে ইনস্ট্যান্ট সেন্ড মানি (P2P)' : 'Instant send money (P2P) to friends & family'}
				</h1>
				<div class="space-y-3 text-xs">
					<div>
						<label for="p2p-rec" class="font-bold block mb-1">{isBn ? 'প্রাপকের ফোন নম্বর বা ইমেইল *' : 'Recipient phone number or email *'}</label>
						<input id="p2p-rec" bind:value={recipient} placeholder="+8801XXXXXXXXX অথবা email@example.com" class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" />
					</div>
					<div>
						<label for="p2p-amt" class="font-bold block mb-1">{isBn ? 'পরিমাণ (৳ BDT) *' : 'Amount (৳ BDT) *'}</label>
						<input id="p2p-amt" type="number" min="10" bind:value={amountBdt} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm font-bold" />
					</div>
					<div>
						<label for="p2p-note" class="font-bold block mb-1">{isBn ? 'রেফারেন্স / নোট (ঐচ্ছিক)' : 'Reference / note (optional)'}</label>
						<input id="p2p-note" bind:value={note} placeholder={isBn ? 'যেমন: লাঞ্চ বিল শেয়ার' : 'e.g. lunch bill split'} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" />
					</div>
				</div>
				<div class="flex items-center gap-2 text-[11px] text-emerald-700 bg-emerald-50 p-3 rounded-xl">
					<ShieldCheck class="w-4 h-4 shrink-0" /> {isBn ? 'জিরো ফি · তাৎক্ষণিক অ্যাটোমিক ওয়ালেট ট্রান্সফার' : 'Zero fee · instant atomic wallet transfer'}
				</div>
				<Button onclick={reviewTransfer} disabled={sending} class="w-full h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
					<Send class="w-4 h-4 mr-1.5" /> {isBn ? `৳${amountBdt} পাঠান` : `Send ৳${amountBdt}`}
				</Button>
			</CardContent>
		</Card>
	{/if}
</div>
