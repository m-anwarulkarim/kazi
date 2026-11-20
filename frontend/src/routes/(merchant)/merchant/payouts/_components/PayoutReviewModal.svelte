<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Wallet, CheckCircle2, Zap, X, Loader2 } from 'lucide-svelte';
	import { formatMoney, getMethodLabel } from '../helpers';

	let { payouts, selectedMethod, accountNumber, accountName, bankName, saveAccount, showConfirmModal, submitting, walletBalancePaisa, activeMethodConfig, parsedAmountPaisa, activeFeePercent, estimatedFeePaisa, estimatedNetPaisa, projectedWalletBalancePaisa, submitPayout, closeModals } = $props();
</script>

{#if showConfirmModal}
	{@const ReviewIcon = activeMethodConfig.icon}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={i18n.isBangla ? 'মডাল বন্ধ করুন' : 'Close modal'}
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="payout-review-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
			>
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl {activeMethodConfig.iconBg} text-white flex items-center justify-center shrink-0"
					>
						<ReviewIcon class="w-4 h-4" />
					</div>
					<div>
						<h2
							id="payout-review-title"
							class="text-base font-black text-slate-900 dark:text-white"
						>
							{i18n.isBangla ? 'পেআউট নিশ্চিত করুন' : 'Confirm Payout Request'}
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? 'জমা দেওয়ার আগে পরিমাণ, ফি ও অ্যাকাউন্ট যাচাই করুন'
								: 'Please verify amount, fee, and destination details'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/70 p-4 space-y-2.5 text-xs"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla ? 'পেমেন্ট মাধ্যম' : 'Payment Method'}
						</span>
						<span class="font-bold text-slate-900 dark:text-white inline-flex items-center gap-1.5">
							{getMethodLabel(activeMethodConfig)}
							<span class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
								({i18n.isBangla ? activeMethodConfig.etaBn : activeMethodConfig.etaEn})
							</span>
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla ? 'উত্তোলন পরিমাণ (Gross)' : 'Gross Amount'}
						</span>
						<span class="font-mono font-bold text-slate-900 dark:text-white">
							{formatMoney(parsedAmountPaisa)}
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla
								? `প্রসেসিং ফি (${formatNumber(activeFeePercent)}%)`
								: `Processing Fee (${activeFeePercent}%)`}
						</span>
						<span
							class="font-mono font-bold {estimatedFeePaisa > 0
								? 'text-rose-600 dark:text-rose-400'
								: 'text-emerald-600 dark:text-emerald-400'}"
						>
							{estimatedFeePaisa > 0
								? `-${formatMoney(estimatedFeePaisa)}`
								: i18n.isBangla
									? '৳০'
									: '৳0'}
						</span>
					</div>

					<div
						class="pt-2.5 border-t border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-2"
					>
						<span class="font-bold text-slate-800 dark:text-slate-200">
							{i18n.isBangla ? 'নেট প্রাপ্য (Net Receivable)' : 'Net Receivable'}
						</span>
						<span class="text-lg font-black font-mono text-emerald-600 dark:text-emerald-400">
							{formatMoney(estimatedNetPaisa)}
						</span>
					</div>
				</div>

				{#if selectedMethod === 'wallet'}
					<div
						class="rounded-2xl border border-violet-200/80 dark:border-violet-500/30 bg-violet-50/70 dark:bg-violet-500/15 p-3.5 flex items-start gap-2.5 text-xs text-violet-900 dark:text-violet-200"
					>
						<Zap class="w-4 h-4 text-[#5B4DFF] dark:text-violet-300 shrink-0 mt-0.5" />
						<div class="space-y-1">
							<p class="font-bold">
								{i18n.isBangla
									? 'কাজী ওয়ালেট তাৎক্ষণিক ক্রেডিট • ০% ফি'
									: 'KAZI Wallet Instant Credit • 0% Fee'}
							</p>
							<p class="text-[11px] font-mono opacity-90">
								{formatMoney(walletBalancePaisa)} → <strong>{formatMoney(projectedWalletBalancePaisa)}</strong>
							</p>
						</div>
					</div>
				{:else}
					<div
						class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950 p-3.5 space-y-1.5 text-xs"
					>
						{#if selectedMethod === 'bank' && bankName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-slate-500 dark:text-slate-400">
									{i18n.isBangla ? 'ব্যাংক' : 'Bank'}
								</span>
								<span class="font-bold text-slate-900 dark:text-white">{bankName.trim()}</span>
							</div>
						{/if}
						<div class="flex items-center justify-between gap-2">
							<span class="text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number'}
							</span>
							<span class="font-mono font-bold text-slate-900 dark:text-white">
								{accountNumber.trim()}
							</span>
						</div>
						{#if accountName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-slate-500 dark:text-slate-400">
									{i18n.isBangla ? 'অ্যাকাউন্ট নাম' : 'Account Name'}
								</span>
								<span class="font-bold text-slate-900 dark:text-white">{accountName.trim()}</span>
							</div>
						{/if}
						{#if saveAccount}
							<p class="text-[10px] font-semibold text-[#5B4DFF] dark:text-violet-400 pt-1">
								✓ {i18n.isBangla
									? 'পরবর্তী বারের জন্য অ্যাকাউন্ট সেভ করা হবে'
									: 'Account will be saved for future payouts'}
							</p>
						{/if}
					</div>
				{/if}

				<div class="flex items-center justify-end gap-2 pt-1">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={submitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'ফিরে যান' : 'Back'}
					</Button>
					<Button
						type="button"
						onclick={submitPayout}
						disabled={submitting}
						class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
					>
						{#if submitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						<span>
							{submitting
								? i18n.isBangla
									? 'প্রসেস হচ্ছে...'
									: 'Submitting...'
								: i18n.isBangla
									? 'নিশ্চিত করুন'
									: 'Confirm Payout'}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
