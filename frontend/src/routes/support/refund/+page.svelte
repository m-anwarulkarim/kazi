<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Wallet,
		Plus,
		Clock,
		CheckCircle2,
		XCircle,
		Loader2,
		RefreshCw,
		BanknoteArrowDown
	} from 'lucide-svelte';

	interface RefundClaim {
		id: string;
		payment_id: string;
		order_id?: string;
		user_id: string;
		amount: number;
		reason?: string;
		status: string;
		approved_by?: string;
		refund_to?: string;
		processed_at?: string;
		created_at: string;
	}

	let claims = $state<RefundClaim[]>([]);
	let loading = $state(true);
	let submitting = $state(false);

	let formOrderId = $state('');
	let formAmount = $state('');
	let formReason = $state('');
	let formRefundTo = $state<'wallet' | 'original'>('wallet');

	async function loadClaims() {
		try {
			loading = true;
			const res = await api.get<{ refunds: RefundClaim[]; total: number }>('/support/refunds');
			if (res.success && res.data) {
				claims = res.data.refunds ?? [];
			}
		} catch {
			toast.error('রিফান্ড দাবি লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function createClaim() {
		if (!formOrderId.trim() || !formAmount.trim() || !formReason.trim()) {
			toast.error('অর্ডার আইডি, পরিমাণ ও কারণ আবশ্যক');
			return;
		}

		const amount = parseFloat(formAmount);
		if (isNaN(amount) || amount < 1) {
			toast.error('রিফান্ডের পরিমাণ সর্বনিম্ন ৳১ হতে হবে');
			return;
		}

		try {
			submitting = true;
			const body = {
				order_id: formOrderId.trim(),
				amount: Math.round(amount * 100),
				reason: formReason.trim(),
				refund_to: formRefundTo
			};

			const res = await api.post<RefundClaim>('/support/refunds', body);
			if (res.success) {
				toast.success('রিফান্ড দাবি সফলভাবে জমা হয়েছে!');
				formOrderId = '';
				formAmount = '';
				formReason = '';
				await loadClaims();
			} else {
				toast.error(res.message || 'রিফান্ড দাবি জমা করতে ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			submitting = false;
		}
	}

	function getStatusBadge(status: string): { text: string; class: string } {
		switch (status.toLowerCase()) {
			case 'pending':
				return { text: 'অপেক্ষমান', class: 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'approved':
			case 'processed':
				return { text: 'অনুমোদিত', class: 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'rejected':
				return { text: 'প্রত্যাখ্যাত', class: 'bg-rose-50 dark:bg-rose-900/30 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
			case 'credited':
				return { text: 'ওয়ালেটে জমা', class: 'bg-violet-50 dark:bg-violet-900/30 text-[#5B4DFF] dark:text-violet-300 border-violet-200 dark:border-violet-800' };
			default:
				return { text: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
		}
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString('bn-BD', {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	onMount(() => {
		loadClaims();
	});
</script>

<svelte:head>
	<title>রিফান্ড দাবি | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen pb-20">
	<div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
		<!-- Header -->
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-center gap-3">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-sm shadow-amber-500/25">
					<Wallet class="w-6 h-6" />
				</div>
				<div>
					<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">রিফান্ড দাবি</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">টিকেটের বিপরীতে রিফান্ডের জন্য আবেদন করুন</p>
				</div>
			</div>
			<a
				href="/support"
				class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-700 dark:text-slate-300 text-xs font-bold transition-colors"
			>
				<ArrowLeft class="w-3.5 h-3.5" />
				<span>সাপোর্ট সেন্টারে ফিরুন</span>
			</a>
		</div>

		<!-- Create Refund Claim Form -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Plus class="w-4 h-4 text-amber-600" />
					নতুন রিফান্ড দাবি জমা দিন
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
					<!-- Order ID -->
					<div class="space-y-1.5">
						<label for="orderId" class="text-xs font-bold text-slate-700 dark:text-slate-300">অর্ডার আইডি *</label>
						<Input
							id="orderId"
							type="text"
							bind:value={formOrderId}
							placeholder="অর্ডার আইডি"
							class="rounded-xl"
						/>
					</div>

					<!-- Amount -->
					<div class="space-y-1.5">
						<label for="amount" class="text-xs font-bold text-slate-700 dark:text-slate-300">রিফান্ডের পরিমাণ (৳) *</label>
						<Input
							id="amount"
							type="number"
							bind:value={formAmount}
							placeholder="৳ পরিমাণ"
							class="rounded-xl"
						/>
					</div>

					<!-- Refund To -->
					<div class="space-y-1.5">
						<label for="refundTo" class="text-xs font-bold text-slate-700 dark:text-slate-300">রিফান্ড গন্তব্য</label>
						<select
							id="refundTo"
							bind:value={formRefundTo}
							class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:bg-white transition-all"
						>
							<option value="wallet">ওয়ালেটে জমা</option>
							<option value="original">মূল পেমেন্ট মাধ্যমে</option>
						</select>
					</div>
				</div>

				<!-- Reason -->
				<div class="space-y-1.5">
					<label for="reason" class="text-xs font-bold text-slate-700 dark:text-slate-300">কারণ *</label>
					<textarea
						id="reason"
						bind:value={formReason}
						placeholder="রিফান্ডের কারণ বিস্তারিত লিখুন..."
						rows="3"
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:bg-white transition-all resize-none"
					></textarea>
				</div>

				<Button
					onclick={createClaim}
					disabled={submitting}
					class="rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-bold px-6 py-2.5 shadow-sm"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						জমা দেওয়া হচ্ছে...
					{:else}
						<BanknoteArrowDown class="w-4 h-4 mr-1.5" />
						রিফান্ড দাবি জমা দিন
					{/if}
				</Button>
			</CardContent>
		</Card>

		<!-- Claims List -->
		<div class="space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Clock class="w-4.5 h-4.5 text-amber-600" />
					আমার রিফান্ড দাবিসমূহ
				</h2>
				<button
					onclick={loadClaims}
					class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-[#5B4DFF] flex items-center gap-1.5 transition-colors"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					রিফ্রেশ
				</button>
			</div>

			{#if loading}
				<div class="space-y-3">
					{#each [1, 2, 3] as _}
						<div class="h-24 rounded-2xl bg-slate-200 animate-pulse"></div>
					{/each}
				</div>
			{:else if claims.length === 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-xs">
					<CardContent class="py-12 text-center space-y-3">
						<Wallet class="w-12 h-12 text-slate-300 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">কোনো রিফান্ড দাবি নেই</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">আপনার কোনো রিফান্ড দাবি এখনও জমা দেওয়া হয়নি।</p>
					</CardContent>
				</Card>
			{:else}
				<div class="space-y-3">
					{#each claims as claim}
						{@const badge = getStatusBadge(claim.status)}
						<Card class="rounded-2xl border-slate-200/80 shadow-xs hover:shadow-md transition-all">
							<CardContent class="p-5">
								<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
									<div class="flex-1 min-w-0 space-y-1.5">
										<div class="flex items-center gap-2 flex-wrap">
											<span class="text-xs font-mono font-bold text-amber-600">
												রিফান্ড #{claim.id}
											</span>
											<Badge variant="outline" class="text-[10px] font-bold {badge.class}">
												{badge.text}
											</Badge>
										</div>
										<div class="flex items-center gap-4 text-xs text-slate-600 dark:text-slate-400">
											<span>অর্ডার #{claim.order_id}</span>
											{#if claim.refund_to}
												<span>→ {claim.refund_to === 'wallet' ? 'ওয়ালেট' : 'মূল মাধ্যম'}</span>
											{/if}
										</div>
										{#if claim.reason}
											<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-1">{claim.reason}</p>
										{/if}
									</div>

									<div class="text-right shrink-0 space-y-1.5">
										<div class="space-y-0.5">
											<p class="text-xs text-slate-500 dark:text-slate-400">দাবিকৃত</p>
											<p class="text-base font-black text-slate-900 dark:text-white">৳{(claim.amount / 100).toFixed(0)}</p>
										</div>
										{#if claim.status.toLowerCase() === 'rejected'}
											<div class="flex items-center gap-1 text-[11px] text-rose-600 justify-end">
												<XCircle class="w-3 h-3" />
												<span>প্রত্যাখ্যাত</span>
											</div>
										{/if}
										<p class="text-[10px] text-slate-400 dark:text-slate-500">{formatDate(claim.created_at)}</p>
										{#if claim.processed_at}
											<p class="text-[10px] text-emerald-500">প্রসেস: {formatDate(claim.processed_at)}</p>
										{/if}
									</div>
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		</div>
	</div>
</div>
