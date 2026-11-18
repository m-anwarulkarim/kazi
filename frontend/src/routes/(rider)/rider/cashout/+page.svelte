<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Wallet,
		ArrowDownToLine,
		Clock,
		CheckCircle2,
		XCircle,
		Banknote,
		Smartphone,
		Building2,
		History,
		AlertTriangle
	} from 'lucide-svelte';

	interface CashoutSummary {
		available_balance: number;
		pending_cashouts: number;
		total_cashed_out: number;
	}

	interface CashoutRequest {
		id: string;
		amount: number;
		method: string;
		account_number: string;
		status: string;
		created_at: string;
	}

	const METHODS = [
		{ value: 'bkash', label: 'বিকাশ', icon: Smartphone, color: 'bg-pink-500' },
		{ value: 'nagad', label: 'নগদ', icon: Smartphone, color: 'bg-orange-500' },
		{ value: 'bank', label: 'ব্যাংক', icon: Building2, color: 'bg-blue-500' },
		{ value: 'wallet', label: 'ওয়ালেট', icon: Wallet, color: 'bg-[#5B4DFF]' }
	];

	let summary = $state<CashoutSummary | null>(null);
	let history = $state<CashoutRequest[]>([]);
	let loading = $state(true);
	let submitting = $state(false);

	let selectedMethod = $state('bkash');
	let amount = $state(0);
	let accountNumber = $state('');
	let accountName = $state('');

	function formatMoney(paisa: number): string {
		return '৳' + (paisa / 100).toLocaleString('bn-BD');
	}

	const statusMap: Record<string, { color: string; label: string }> = {
		pending: { color: 'bg-amber-50 text-amber-700 border-amber-200', label: 'প্রক্রিয়াধীন' },
		processing: { color: 'bg-blue-50 text-blue-700 border-blue-200', label: 'প্রসেসিং' },
		completed: { color: 'bg-emerald-50 text-emerald-700 border-emerald-200', label: 'সম্পন্ন' },
		failed: { color: 'bg-rose-50 text-rose-700 border-rose-200', label: 'ব্যর্থ' }
	};

	async function loadData() {
		try {
			const [sumRes, histRes] = await Promise.all([
				api.get<CashoutSummary>('/logistics/drivers/cashout/summary'),
				api.get<CashoutRequest[]>('/logistics/drivers/cashout/history')
			]);
			if (sumRes.success && sumRes.data) summary = sumRes.data;
			if (histRes.success && histRes.data) history = histRes.data;
		} catch {
			toast.error('ডাটা লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	async function requestCashout() {
		const amountPaisa = Math.round(Number(amount) * 100);
		if (!Number.isFinite(amountPaisa) || amountPaisa < 5000) {
			toast.error('সর্বনিম্ন ক্যাশআউট ৳৫০');
			return;
		}
		if (summary && amountPaisa > summary.available_balance) {
			toast.error(`আপনার উপলব্ধ ব্যালেন্সের অতিরিক্ত পরিমাণ তোলা যাবে না (সর্বোচ্চ: ${formatMoney(summary.available_balance)})`);
			return;
		}
		if (!accountNumber || accountNumber.length < 5) {
			toast.error('সঠিক অ্যাকাউন্ট নম্বর দিন');
			return;
		}
		submitting = true;
		try {
			const res = await api.post('/logistics/drivers/cashout', {
				amount: amountPaisa,
				method: selectedMethod,
				account_number: accountNumber,
				account_name: accountName || undefined
			});
			if (res.success) {
				toast.success('ক্যাশআউট রিকোয়েস্ট সফল হয়েছে!');
				amount = 0;
				accountNumber = '';
				accountName = '';
				await loadData();
			} else {
				toast.error(res.error || 'ক্যাশআউট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে সমস্যা');
		} finally {
			submitting = false;
		}
	}

	onMount(loadData);
</script>

<svelte:head>
	<title>ইনস্ট্যান্ট ক্যাশআউট | KAZI রাইডার</title>
</svelte:head>

<div class="space-y-6">
	<div>
		<h1 class="text-xl font-bold text-slate-900">ইনস্ট্যান্ট ক্যাশআউট</h1>
		<p class="text-sm text-slate-500 mt-1">আয় তাৎক্ষণিকভাবে বিকাশ, নগদ বা ব্যাংকে নিন</p>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else}
		{#if summary}
			<div class="grid grid-cols-3 gap-3">
				<div class="bg-white rounded-2xl border border-slate-200/80 p-4 text-center">
					<Wallet class="w-5 h-5 text-emerald-500 mx-auto mb-1" />
					<p class="text-[10px] text-slate-500 font-semibold uppercase">উপলব্ধ ব্যালেন্স</p>
					<p class="text-base font-bold text-emerald-600 mt-0.5">{formatMoney(summary.available_balance)}</p>
				</div>
				<div class="bg-white rounded-2xl border border-slate-200/80 p-4 text-center">
					<Clock class="w-5 h-5 text-amber-500 mx-auto mb-1" />
					<p class="text-[10px] text-slate-500 font-semibold uppercase">পেন্ডিং</p>
					<p class="text-base font-bold text-amber-600 mt-0.5">{formatMoney(summary.pending_cashouts)}</p>
				</div>
				<div class="bg-white rounded-2xl border border-slate-200/80 p-4 text-center">
					<CheckCircle2 class="w-5 h-5 text-[#5B4DFF] mx-auto mb-1" />
					<p class="text-[10px] text-slate-500 font-semibold uppercase">মোট ক্যাশআউট</p>
					<p class="text-base font-bold text-[#5B4DFF] mt-0.5">{formatMoney(summary.total_cashed_out)}</p>
				</div>
			</div>
		{/if}

		<div class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5">
			<h2 class="text-base font-bold text-slate-900">নতুন ক্যাশআউট</h2>

			<div class="space-y-2">
				<label class="text-sm font-semibold text-slate-700">পেমেন্ট মাধ্যম</label>
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
					{#each METHODS as m}
						<button
							type="button"
							class="p-3 rounded-xl border-2 text-center transition-all {selectedMethod === m.value
								? 'border-[#5B4DFF] bg-[#5B4DFF]/5'
								: 'border-slate-200 hover:border-slate-300'}"
							onclick={() => (selectedMethod = m.value)}
						>
							<div class="w-8 h-8 rounded-lg {m.color} mx-auto flex items-center justify-center mb-1.5">
								<svelte:component this={m.icon} class="w-4 h-4 text-white" />
							</div>
							<span class="text-xs font-bold text-slate-800">{m.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5">
					<label for="cashout_amount" class="text-sm font-semibold text-slate-700">পরিমাণ (৳)</label>
					<Input id="cashout_amount" type="number" bind:value={amount} placeholder="৫০" min="50" />
					<div class="flex items-center justify-between text-[10px] text-slate-400">
						<span>সর্বনিম্ন ৳৫০</span>
						{#if summary}
							<span class="text-emerald-600 font-semibold">উপলব্ধ: {formatMoney(summary.available_balance)}</span>
						{/if}
					</div>
					<div class="flex items-center gap-1.5 flex-wrap pt-1">
						{#each [100, 500, 1000, 2000] as preset}
							<button
								type="button"
								class="px-2 py-0.5 rounded-lg border border-slate-200 text-[11px] font-semibold text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
								onclick={() => (amount = preset)}
							>
								৳{preset}
							</button>
						{/each}
						{#if summary && summary.available_balance >= 5000}
							<button
								type="button"
								class="px-2 py-0.5 rounded-lg border border-[#5B4DFF]/30 bg-[#5B4DFF]/5 text-[11px] font-bold text-[#5B4DFF] hover:bg-[#5B4DFF]/10 transition-colors cursor-pointer"
								onclick={() => (amount = Math.floor((summary?.available_balance ?? 0) / 100))}
							>
								সব ব্যালেন্স
							</button>
						{/if}
					</div>
				</div>
				<div class="space-y-1.5">
					<label for="cashout_account" class="text-sm font-semibold text-slate-700">অ্যাকাউন্ট নম্বর</label>
					<Input id="cashout_account" bind:value={accountNumber} placeholder="01XXXXXXXXX" />
				</div>
				<div class="space-y-1.5 sm:col-span-2">
					<label for="cashout_name" class="text-sm font-semibold text-slate-700">অ্যাকাউন্ট নাম (ঐচ্ছিক)</label>
					<Input id="cashout_name" bind:value={accountName} placeholder="নাম লিখুন" />
				</div>
			</div>

			<Button onclick={requestCashout} class="w-full bg-[#5B4DFF] text-white h-11 text-sm font-bold" disabled={submitting}>
				{#if submitting}
					<div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
				{/if}
				<ArrowDownToLine class="w-4 h-4 mr-2" />
				ক্যাশআউট রিকোয়েস্ট
			</Button>
		</div>

		{#if history.length > 0}
			<div class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-4">
				<div class="flex items-center gap-2">
					<History class="w-4 h-4 text-slate-400" />
					<h2 class="text-base font-bold text-slate-900">ক্যাশআউট ইতিহাস</h2>
				</div>
				<div class="space-y-2">
					{#each history as req}
						{@const st = statusMap[req.status] || statusMap.pending}
						<div class="flex items-center justify-between p-3 rounded-xl bg-slate-50 border border-slate-200/80">
							<div>
								<p class="text-sm font-bold text-slate-900">{formatMoney(req.amount)}</p>
								<p class="text-[10px] text-slate-500 mt-0.5">
									{req.method.toUpperCase()} • {req.account_number} • {new Date(req.created_at).toLocaleDateString('bn-BD')}
								</p>
							</div>
							<Badge class="{st.color} text-[10px] font-bold">{st.label}</Badge>
						</div>
					{/each}
				</div>
			</div>
		{/if}
	{/if}
</div>
