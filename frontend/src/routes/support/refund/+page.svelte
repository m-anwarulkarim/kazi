<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
		approved_amount?: number;
		reason?: string;
		review_notes?: string;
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
			toast.error(i18n.isBangla ? 'রিফান্ড দাবি লোড করতে সমস্যা হয়েছে' : 'Failed to load refund claims');
		} finally {
			loading = false;
		}
	}

	async function createClaim() {
		if (!formOrderId.trim() || !formAmount.trim() || !formReason.trim()) {
			toast.error(i18n.isBangla ? 'অর্ডার আইডি, পরিমাণ ও কারণ আবশ্যক' : 'Order ID, amount, and reason are required');
			return;
		}

		const amount = parseFloat(formAmount);
		if (isNaN(amount) || amount < 1) {
			toast.error(i18n.isBangla ? 'রিফান্ডের পরিমাণ সর্বনিম্ন ৳১ হতে হবে' : 'Refund amount must be at least ৳1');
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
				toast.success(i18n.isBangla ? 'রিফান্ড দাবি সফলভাবে জমা হয়েছে!' : 'Refund claim submitted successfully!');
				formOrderId = '';
				formAmount = '';
				formReason = '';
				await loadClaims();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'রিফান্ড দাবি জমা করতে ব্যর্থ হয়েছে' : 'Failed to submit refund claim'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			submitting = false;
		}
	}

	function getStatusBadge(status: string): { text: string; class: string } {
		const bn = i18n.isBangla;
		switch (status.toLowerCase()) {
			case 'pending':
				return { text: bn ? 'অপেক্ষমান' : 'Pending', class: 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'approved':
			case 'processed':
			case 'completed':
				return { text: bn ? 'প্রদান হয়েছে' : 'Completed', class: 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'rejected':
				return { text: bn ? 'প্রত্যাখ্যাত' : 'Rejected', class: 'bg-rose-50 dark:bg-rose-900/30 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
			case 'credited':
				return { text: bn ? 'ওয়ালেটে জমা' : 'Credited to Wallet', class: 'bg-violet-50 dark:bg-violet-900/30 text-[#00EB79] dark:text-violet-300 border-violet-200 dark:border-violet-800' };
			default:
				return { text: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
		}
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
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
	<title>{i18n.isBangla ? 'রিফান্ড দাবি' : 'Refund Claims'} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen pb-20">
	<div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-center gap-3">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-sm shadow-amber-500/25">
					<Wallet class="w-6 h-6" />
				</div>
				<div>
					<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						{i18n.isBangla ? 'রিফান্ড দাবি' : 'Refund Claims'}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla ? 'টিকেটের বিপরীতে রিফান্ডের জন্য আবেদন করুন' : 'Submit and track refund requests for your orders'}
					</p>
				</div>
			</div>
			<a
				href="/support"
				class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-700 dark:text-slate-300 text-xs font-bold transition-colors"
			>
				<ArrowLeft class="w-3.5 h-3.5" />
				<span>{i18n.isBangla ? 'সাপোর্ট সেন্টারে ফিরুন' : 'Back to Support Center'}</span>
			</a>
		</div>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Plus class="w-4 h-4 text-amber-600" />
					{i18n.isBangla ? 'নতুন রিফান্ড দাবি জমা দিন' : 'Submit New Refund Claim'}
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
					<div class="space-y-1.5">
						<label for="orderId" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'অর্ডার আইডি *' : 'Order ID *'}
						</label>
						<Input
							id="orderId"
							type="text"
							bind:value={formOrderId}
							placeholder={i18n.isBangla ? 'অর্ডার আইডি' : 'Enter Order ID'}
							class="rounded-xl"
						/>
					</div>

					<div class="space-y-1.5">
						<label for="amount" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'রিফান্ডের পরিমাণ (৳) *' : 'Refund Amount (৳) *'}
						</label>
						<Input
							id="amount"
							type="number"
							bind:value={formAmount}
							placeholder={i18n.isBangla ? '৳ পরিমাণ' : '৳ Amount'}
							class="rounded-xl"
						/>
					</div>

					<div class="space-y-1.5">
						<label for="refundTo" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'রিফান্ড গন্তব্য' : 'Refund Destination'}
						</label>
						<select
							id="refundTo"
							bind:value={formRefundTo}
							class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:bg-white transition-all"
						>
							<option value="wallet">{i18n.isBangla ? 'ওয়ালেটে জমা' : 'KAZI Wallet (Instant)'}</option>
							<option value="original">{i18n.isBangla ? 'মূল পেমেন্ট মাধ্যমে' : 'Original Payment Method'}</option>
						</select>
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="reason" class="text-xs font-bold text-slate-700 dark:text-slate-300">
						{i18n.isBangla ? 'কারণ *' : 'Reason *'}
					</label>
					<textarea
						id="reason"
						bind:value={formReason}
						placeholder={i18n.isBangla ? 'রিফান্ডের কারণ বিস্তারিত লিখুন...' : 'Describe the reason for your refund request...'}
						rows="3"
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 dark:text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:bg-white transition-all resize-none"
					></textarea>
				</div>

				<Button
					onclick={createClaim}
					disabled={submitting}
					class="rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-bold px-6 py-2.5 shadow-sm"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						{i18n.isBangla ? 'জমা দেওয়া হচ্ছে...' : 'Submitting...'}
					{:else}
						<BanknoteArrowDown class="w-4 h-4 mr-1.5" />
						{i18n.isBangla ? 'রিফান্ড দাবি জমা দিন' : 'Submit Refund Claim'}
					{/if}
				</Button>
			</CardContent>
		</Card>

		<div class="space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Clock class="w-4.5 h-4.5 text-amber-600" />
					{i18n.isBangla ? 'আমার রিফান্ড দাবিসমূহ' : 'My Refund Claims'}
				</h2>
				<button
					onclick={loadClaims}
					class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-[#00EB79] flex items-center gap-1.5 transition-colors cursor-pointer"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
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
						<h3 class="font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'কোনো রিফান্ড দাবি নেই' : 'No Refund Claims'}
						</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">
							{i18n.isBangla ? 'আপনার কোনো রিফান্ড দাবি এখনও জমা দেওয়া হয়নি।' : 'You have not submitted any refund claims yet.'}
						</p>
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
												{i18n.isBangla ? 'রিফান্ড' : 'Refund'} #{claim.id}
											</span>
											<Badge variant="outline" class="text-[10px] font-bold {badge.class}">
												{badge.text}
											</Badge>
										</div>
										<div class="flex items-center gap-4 text-xs text-slate-600 dark:text-slate-400">
											<span>{i18n.isBangla ? 'অর্ডার' : 'Order'} #{claim.order_id}</span>
											{#if claim.refund_to}
												<span>→ {claim.refund_to === 'wallet' ? (i18n.isBangla ? 'ওয়ালেট' : 'Wallet') : (i18n.isBangla ? 'মূল মাধ্যম' : 'Original Method')}</span>
											{/if}
										</div>
										{#if claim.reason}
											<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2">{claim.reason}</p>
										{/if}
										{#if claim.review_notes}
											<p class="text-[11px] text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-800/70 px-2.5 py-1.5 rounded-lg border border-slate-200/70 dark:border-slate-700">
												<span class="font-bold">{i18n.isBangla ? 'অ্যাডমিন নোট:' : 'Admin Note:'}</span> {claim.review_notes}
											</p>
										{/if}
									</div>

									<div class="text-right shrink-0 space-y-1.5">
										<div class="space-y-0.5">
											<p class="text-xs text-slate-500 dark:text-slate-400">{i18n.isBangla ? 'দাবিকৃত' : 'Claimed'}</p>
											<p class="text-base font-black text-slate-900 dark:text-white">৳{(claim.amount / 100).toFixed(0)}</p>
										</div>
										{#if claim.status.toLowerCase() === 'rejected'}
											<div class="flex items-center gap-1 text-[11px] text-rose-600 justify-end">
												<XCircle class="w-3 h-3" />
												<span>{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}</span>
											</div>
										{/if}
										<p class="text-[10px] text-slate-400 dark:text-slate-500">{formatDate(claim.created_at)}</p>
										{#if claim.processed_at}
											<p class="text-[10px] text-emerald-500">
												{i18n.isBangla ? 'প্রসেস:' : 'Processed:'} {formatDate(claim.processed_at)}
											</p>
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
