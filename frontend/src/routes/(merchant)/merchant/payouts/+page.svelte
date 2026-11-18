<script lang="ts">
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Wallet, ArrowUpRight, Clock, CheckCircle2, XCircle, Banknote, Building2 } from 'lucide-svelte';

	let loading = $state(true);
	let requesting = $state(false);
	let summary = $state<any>(null);
	let payouts = $state<any[]>([]);
	let commissions = $state<any[]>([]);
	let tab = $state<'history' | 'commission'>('history');

	let payoutAmountBDT = $state(500);
	let payoutForm = $state({
		method: 'bkash',
		account_number: '01700000099',
		account_name: 'Anwarul Karim'
	});

	function paisa(amount: number): string {
		return '৳' + (amount / 100).toLocaleString('bn-BD', { minimumFractionDigits: 2 });
	}

	const statusBadge: Record<string, { label: string; class: string }> = {
		pending: { label: 'অপেক্ষমান', class: 'bg-amber-100 text-amber-700' },
		processing: { label: 'প্রক্রিয়াধীন', class: 'bg-blue-100 text-blue-700' },
		completed: { label: 'সম্পন্ন', class: 'bg-emerald-100 text-emerald-700' },
		failed: { label: 'ব্যর্থ', class: 'bg-red-100 text-red-700' }
	};

	async function loadAll() {
		loading = true;
		try {
			const [sRes, pRes, cRes] = await Promise.all([
				api.get<any>('/restaurants/my/payouts/summary'),
				api.get<any[]>('/restaurants/my/payouts/history?limit=30'),
				api.get<any[]>('/restaurants/my/payouts/commissions?limit=30')
			]);
			if (sRes.success) summary = sRes.data;
			if (pRes.success) payouts = pRes.data || [];
			if (cRes.success) commissions = cRes.data || [];
		} catch {
			toast.error('পেআউট তথ্য লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	async function requestPayout() {
		if (!payoutAmountBDT || payoutAmountBDT < 50) {
			toast.error('সর্বনিম্ন ৳৫০.০০ উত্তোলন করতে হবে');
			return;
		}
		if (summary && Math.round(payoutAmountBDT * 100) > summary.available_balance) {
			toast.error(`অপর্যাপ্ত ব্যালেন্স! আপনার সর্বোচ্চ উত্তোলনযোগ্য: ${paisa(summary.available_balance)}`);
			return;
		}
		if (!payoutForm.account_number.trim()) {
			toast.error('অ্যাকাউন্ট নম্বর দিন');
			return;
		}
		requesting = true;
		try {
			const payload = {
				amount: Math.round(payoutAmountBDT * 100),
				method: payoutForm.method,
				account_number: payoutForm.account_number.trim(),
				account_name: payoutForm.account_name.trim()
			};
			const res = await api.post<any>('/restaurants/my/payouts/request', payload);
			if (res.success) {
				toast.success('পেআউট রিকোয়েস্ট সফল!');
				payoutAmountBDT = 500;
				loadAll();
			} else {
				toast.error(res.error || res.message || 'সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		} finally {
			requesting = false;
		}
	}

	$effect(() => { loadAll(); });
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">পেআউট ও সেটলমেন্ট</h1>
			<p class="text-sm text-slate-500 mt-1">উপার্জন উত্তোলন ও কমিশন ব্রেকডাউন</p>
		</div>
		<Wallet class="w-8 h-8 text-[#5B4DFF]" />
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else}
		<!-- Balance Cards -->
		{#if summary}
			<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
				<div class="bg-gradient-to-br from-[#5B4DFF] to-indigo-600 rounded-2xl p-4 text-white">
					<p class="text-xs opacity-80">উত্তোলনযোগ্য ব্যালেন্স</p>
					<p class="text-2xl font-black mt-1">{paisa(summary.available_balance)}</p>
				</div>
				<div class="bg-white rounded-2xl border border-slate-200 p-4">
					<p class="text-[11px] text-slate-500 font-medium">অপেক্ষমান পেআউট</p>
					<p class="text-lg font-black text-amber-600 mt-1">{paisa(summary.pending_payouts)}</p>
				</div>
				<div class="bg-white rounded-2xl border border-slate-200 p-4">
					<p class="text-[11px] text-slate-500 font-medium">এই মাসের রেভিনিউ</p>
					<p class="text-lg font-black text-slate-900 mt-1">{paisa(summary.this_month_revenue)}</p>
				</div>
				<div class="bg-white rounded-2xl border border-slate-200 p-4">
					<p class="text-[11px] text-slate-500 font-medium">সর্বমোট উত্তোলিত</p>
					<p class="text-lg font-black text-emerald-600 mt-1">{paisa(summary.total_paid_out)}</p>
				</div>
			</div>
		{/if}

		<!-- Payout Request Form -->
		<div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-4">
			<h3 class="text-sm font-bold text-slate-800">নতুন উত্তোলন অনুরোধ</h3>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">উত্তোলন পরিমাণ (টাকায়)</label>
					<div class="relative">
						<span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 font-bold text-sm">৳</span>
						<input type="number" bind:value={payoutAmountBDT} min="50" step="10" placeholder="500"
							class="w-full pl-8 pr-3 py-2.5 rounded-xl border border-slate-200 text-sm font-bold outline-none focus:border-[#5B4DFF]" />
					</div>
					<p class="text-[10px] text-slate-400 mt-1">সর্বনিম্ন উত্তোলন ৳৫০.০০</p>
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">মেথড</label>
					<select bind:value={payoutForm.method}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF] bg-white">
						<option value="bkash">বিকাশ</option>
						<option value="nagad">নগদ</option>
						<option value="bank">ব্যাংক ট্রান্সফার</option>
						<option value="wallet">ওয়ালেট</option>
					</select>
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">অ্যাকাউন্ট নম্বর</label>
					<input type="text" bind:value={payoutForm.account_number} placeholder="01XXXXXXXXX"
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">অ্যাকাউন্ট নাম</label>
					<input type="text" bind:value={payoutForm.account_name} placeholder="নাম (ঐচ্ছিক)"
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]" />
				</div>
			</div>
			<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-10 px-6 rounded-xl" disabled={requesting} onclick={requestPayout}>
				{requesting ? 'প্রক্রিয়াকরণ...' : 'উত্তোলন অনুরোধ'}
			</Button>
		</div>

		<!-- Tabs -->
		<div class="flex gap-2">
			<button class="px-4 py-1.5 rounded-lg text-xs font-bold transition-all {tab === 'history' ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600'}"
				onclick={() => tab = 'history'}>পেআউট হিস্টোরি</button>
			<button class="px-4 py-1.5 rounded-lg text-xs font-bold transition-all {tab === 'commission' ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600'}"
				onclick={() => tab = 'commission'}>কমিশন ব্রেকডাউন</button>
		</div>

		{#if tab === 'history'}
			<div class="bg-white rounded-2xl border border-slate-200 divide-y divide-slate-100">
				{#each payouts as p}
					{@const sb = statusBadge[p.status] || statusBadge.pending}
					<div class="p-4 flex items-center justify-between">
						<div>
							<p class="text-sm font-bold text-slate-900">{paisa(p.net_amount)}</p>
							<p class="text-[11px] text-slate-500">{p.method} - {p.account_number || 'N/A'}</p>
							<p class="text-[10px] text-slate-400">{new Date(p.created_at).toLocaleDateString('bn-BD')}</p>
						</div>
						<Badge class="{sb.class} text-[10px] font-bold">{sb.label}</Badge>
					</div>
				{:else}
					<div class="p-8 text-center text-sm text-slate-400">কোনো পেআউট নেই</div>
				{/each}
			</div>
		{:else}
			<div class="bg-white rounded-2xl border border-slate-200 divide-y divide-slate-100">
				{#each commissions as c}
					<div class="p-4 flex items-center justify-between">
						<div>
							<p class="text-sm font-bold text-slate-900">অর্ডার: {paisa(c.order_total)}</p>
							<p class="text-[11px] text-slate-500">কমিশন {c.commission_rate}% = {paisa(c.commission_amt)}</p>
							<p class="text-[10px] text-slate-400">{new Date(c.created_at).toLocaleDateString('bn-BD')}</p>
						</div>
						<div class="text-right">
							<p class="text-sm font-bold text-emerald-600">{paisa(c.net_to_merchant)}</p>
							<p class="text-[10px] text-slate-400">নেট</p>
						</div>
					</div>
				{:else}
					<div class="p-8 text-center text-sm text-slate-400">কোনো কমিশন রেকর্ড নেই</div>
				{/each}
			</div>
		{/if}
	{/if}
</div>
