<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Ticket,
		RefreshCw,
		Wallet,
		Clock,
		CheckCircle2,
		XCircle,
		AlertCircle,
		ChevronRight,
		Search,
		TrendingDown
	} from 'lucide-svelte';

	interface Refund {
		id: string;
		refund_number?: string;
		order_id: string;
		order_number?: string;
		amount: number;
		reason: string;
		status: string;
		refund_method?: string;
		created_at: string;
		processed_at?: string;
		notes?: string;
	}

	interface RefundListResponse {
		refunds: Refund[];
		total: number;
	}

	let refunds = $state<Refund[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let reviewingId = $state<string | null>(null);

	async function reviewRefund(refund: Refund, decision: 'approved' | 'rejected') {
		reviewingId = refund.id;
		try {
			const res = await api.put(`/admin/refund-claims/${refund.id}/review`, {
				status: decision,
				review_notes: decision === 'approved' ? 'অ্যাডমিন কর্তৃক অনুমোদিত' : 'অ্যাডমিন কর্তৃক প্রত্যাখ্যাত'
			});
			if (res.success) {
				refund.status = decision;
				toast.success(decision === 'approved' ? 'রিফান্ড অনুমোদিত হয়েছে!' : 'রিফান্ড প্রত্যাখ্যান করা হয়েছে');
			} else {
				toast.error(res.error || 'প্রক্রিয়াকরণ ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			reviewingId = null;
		}
	}
	let activeFilter = $state<'all' | 'pending' | 'approved' | 'processed' | 'rejected'>('all');
	let searchQuery = $state('');

	let pendingCount = $derived(refunds.filter((r) => r.status === 'pending').length);
	let approvedCount = $derived(refunds.filter((r) => r.status === 'approved').length);
	let processedCount = $derived(refunds.filter((r) => r.status === 'processed').length);
	let totalRefundAmount = $derived(
		refunds.filter((r) => r.status === 'processed').reduce((sum, r) => sum + r.amount, 0)
	);

	let filteredRefunds = $derived.by(() => {
		let result = [...refunds];
		if (activeFilter !== 'all') result = result.filter((r) => r.status === activeFilter);
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			result = result.filter(
				(r) =>
					r.reason.toLowerCase().includes(q) ||
					(r.order_number ?? r.order_id).toLowerCase().includes(q) ||
					(r.refund_number ?? '').toLowerCase().includes(q)
			);
		}
		return result;
	});

	async function loadRefunds() {
		try {
			loading = true;
			const res = await api.get<Refund[] | RefundListResponse>('/admin/refund-claims');
			if (res.success && res.data) {
				if (Array.isArray(res.data)) {
					refunds = res.data;
					total = res.data.length;
				} else {
					refunds = res.data.refunds ?? [];
					total = res.data.total ?? refunds.length;
				}
			}
		} catch {
			toast.error('রিফান্ড ক্লেইম লোড করতে সমস্যা হয়েছে');
			refunds = [];
			total = 0;
		} finally {
			loading = false;
		}
	}

	function statusInfo(status: string): { label: string; cls: string } {
		const map: Record<string, { label: string; cls: string }> = {
			pending: { label: 'বিচারাধীন', cls: 'bg-amber-50 text-amber-700 border-amber-200' },
			approved: { label: 'অনুমোদিত', cls: 'bg-blue-50 text-blue-700 border-blue-200' },
			processed: { label: 'প্রদান হয়েছে', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
			rejected: { label: 'প্রত্যাখ্যাত', cls: 'bg-rose-50 text-rose-700 border-rose-200' }
		};
		return map[status] ?? { label: status, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	onMount(loadRefunds);
</script>

<svelte:head>
	<title>রিফান্ড ক্লেইম | KAZI Admin</title>
</svelte:head>

<div class="space-y-7 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-xl font-extrabold text-slate-900 tracking-tight flex items-center gap-2">
				<Ticket class="w-6 h-6 text-[#5B4DFF]" />
				রিফান্ড ক্লেইম ম্যানেজমেন্ট
			</h1>
			<p class="text-sm text-slate-500 mt-1">গ্রাহকদের রিফান্ড অনুরোধ পর্যালোচনা করুন এবং প্রক্রিয়া করুন</p>
		</div>
		<Button
			variant="outline"
			class="rounded-xl border-slate-200 h-10 px-4 text-xs gap-2 self-start"
			onclick={loadRefunds}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			রিফ্রেশ
		</Button>
	</div>

	<!-- Stats -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">মোট ক্লেইম</span>
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Ticket class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 font-mono">{total}</div>
		</div>

		<button
			type="button"
			onclick={() => (activeFilter = 'pending')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeFilter === 'pending' ? 'border-amber-400 ring-2 ring-amber-100' : 'border-slate-200/80'} shadow-xs"
		>
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">বিচারাধীন</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono">{pendingCount}</div>
			{#if pendingCount > 0}
				<span class="text-[11px] text-amber-600 font-semibold flex items-center gap-1 mt-1">
					<span class="w-1.5 h-1.5 rounded-full bg-amber-500 animate-ping"></span>
					তাৎক্ষণিক মনোযোগ প্রয়োজন
				</span>
			{/if}
		</button>

		<button
			type="button"
			onclick={() => (activeFilter = 'processed')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeFilter === 'processed' ? 'border-emerald-400 ring-2 ring-emerald-100' : 'border-slate-200/80'} shadow-xs"
		>
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">প্রদান হয়েছে</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{processedCount}</div>
		</button>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">মোট রিফান্ড</span>
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-500 flex items-center justify-center">
					<TrendingDown class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-rose-500 font-mono">৳{(totalRefundAmount / 100).toFixed(0)}</div>
			<div class="text-[11px] text-slate-400 mt-1">সম্পন্ন রিফান্ডের যোগফল</div>
		</div>
	</div>

	<!-- Table -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<div class="p-5 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
			<!-- Filter tabs -->
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each [['all','সব'], ['pending','বিচারাধীন'], ['approved','অনুমোদিত'], ['processed','প্রদান হয়েছে'], ['rejected','প্রত্যাখ্যাত']] as [val, label]}
					<button
						type="button"
						onclick={() => (activeFilter = val as typeof activeFilter)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all {activeFilter === val ? 'bg-[#5B4DFF] text-white shadow-sm' : 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
					>
						{label}
					</button>
				{/each}
			</div>

			<div class="relative">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<input
					bind:value={searchQuery}
					type="text"
					placeholder="রিফান্ড খুঁজুন..."
					class="pl-9 pr-4 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] focus:bg-white w-52 transition-all"
				/>
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
				<p class="text-xs text-slate-500">রিফান্ড ক্লেইম লোড হচ্ছে...</p>
			</div>
		{:else if filteredRefunds.length === 0}
			<div class="py-20 text-center space-y-3">
				<Ticket class="w-12 h-12 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-600">
					{searchQuery ? 'অনুসন্ধানে কোনো রিফান্ড পাওয়া যায়নি' : 'এই বিভাগে কোনো রিফান্ড ক্লেইম নেই'}
				</p>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					গ্রাহকরা রিফান্ড অনুরোধ করলে এখানে দেখাবে
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-xs font-bold text-slate-600">রিফান্ড নম্বর</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">অর্ডার</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">কারণ</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">পরিমাণ</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">পদ্ধতি</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">স্ট্যাটাস</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">তারিখ</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredRefunds as refund (refund.id)}
							{@const st = statusInfo(refund.status)}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<Table.Cell>
									<span class="font-mono text-xs font-bold text-slate-800">
										{refund.refund_number ?? refund.id.slice(0, 8).toUpperCase()}
									</span>
								</Table.Cell>
								<Table.Cell>
									<span class="font-mono text-xs text-[#5B4DFF] font-bold">
										{refund.order_number ?? refund.order_id.slice(0, 8)}
									</span>
								</Table.Cell>
								<Table.Cell>
									<p class="text-xs text-slate-700 max-w-[160px] truncate">{refund.reason}</p>
								</Table.Cell>
								<Table.Cell>
									<span class="font-mono font-black text-sm text-slate-900">৳{(refund.amount / 100).toFixed(0)}</span>
								</Table.Cell>
								<Table.Cell>
									<Badge variant="outline" class="border-slate-200 text-slate-600 text-[10px]">
										{refund.refund_method ?? 'ওয়ালেট'}
									</Badge>
								</Table.Cell>
								<Table.Cell>
									<Badge class="{st.cls} text-[10px] font-bold">{st.label}</Badge>
								</Table.Cell>
								<Table.Cell>
									<span class="text-xs text-slate-500 font-mono">
										{new Date(refund.created_at).toLocaleDateString('bn-BD')}
									</span>
								</Table.Cell>
								<Table.Cell class="text-right">
									{#if refund.status === 'pending'}
										<div class="inline-flex items-center gap-1.5">
											<button
												type="button"
												disabled={reviewingId === refund.id}
												onclick={() => reviewRefund(refund, 'approved')}
												class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer"
											>
												অনুমোদন
											</button>
											<button
												type="button"
												disabled={reviewingId === refund.id}
												onclick={() => reviewRefund(refund, 'rejected')}
												class="px-2.5 py-1 rounded-lg bg-rose-100 hover:bg-rose-200 text-rose-700 text-[11px] font-bold cursor-pointer"
											>
												বাতিল
											</button>
										</div>
									{:else}
										<span class="text-xs text-slate-400 font-semibold">সম্পন্ন</span>
									{/if}
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>
</div>
