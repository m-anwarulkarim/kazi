<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Wallet, Check, CheckCircle2, Zap, X, Loader2 } from 'lucide-svelte';
	import { formatMoney, getMethodLabel } from '../helpers';

	let { payouts, selectedMethod, accountNumber, accountName, bankName, saveAccount, showConfirmModal, submitting, walletBalancePaisa, activeMethodConfig, parsedAmountPaisa, activeFeePercent, estimatedFeePaisa, estimatedNetPaisa, projectedWalletBalancePaisa, submitPayout, closeModals } = $props();
</script>

{#if showConfirmModal}
	{@const ReviewIcon = activeMethodConfig.icon}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={t('close_modal')}
			onclick={closeModals}
			class="fixed inset-0 bg-background/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="payout-review-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-border bg-background shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-border flex items-center justify-between gap-2"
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
							class="text-base font-black text-foreground dark:text-white"
						>
							{t('confirm_payout_request')}
						</h2>
						<p class="text-[11px] text-muted-foreground">
							{t('please_verify_amount_fee_and_destination_details')}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={t('close')}
					class="p-1.5 rounded-xl text-muted-foreground hover:text-foreground dark:hover:text-muted-foreground hover:bg-muted cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-border/80 bg-muted/80/70 p-4 space-y-2.5 text-xs"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="text-muted-foreground font-semibold">
							{t('payment')}
						</span>
						<span class="font-bold text-foreground dark:text-white inline-flex items-center gap-1.5">
							{getMethodLabel(activeMethodConfig)}
							<span class="text-[10px] font-semibold text-muted-foreground inline-flex items-center gap-0.5">
								({i18n.isBangla ? activeMethodConfig.etaBn : activeMethodConfig.etaEn}{#if activeMethodConfig.value === 'wallet'}<Zap class="w-2.5 h-2.5 text-primary dark:text-violet-300 shrink-0" />{/if})
							</span>
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-muted-foreground font-semibold">
							{t('gross_amount')}
						</span>
						<span class="font-mono font-bold text-foreground dark:text-white">
							{formatMoney(parsedAmountPaisa)}
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-muted-foreground font-semibold">
							{t('ui_processing_fee_2', { p0: activeFeePercent })}
						</span>
						<span
							class="font-mono font-bold {estimatedFeePaisa > 0
								? 'text-rose-600 dark:text-rose-400'
								: 'text-emerald-600 dark:text-emerald-400'}"
						>
							{estimatedFeePaisa > 0
								? `-${formatMoney(estimatedFeePaisa)}`
								: t('ui_lbl_0')}
						</span>
					</div>

					<div
						class="pt-2.5 border-t border-border/80 flex items-center justify-between gap-2"
					>
						<span class="font-bold text-foreground">
							{t('net_receivable_115')}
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
						<Zap class="w-4 h-4 text-primary dark:text-violet-300 shrink-0 mt-0.5" />
						<div class="space-y-1">
							<p class="font-bold">
								{t('kazi_wallet_instant_credit_0_fee')}
							</p>
							<p class="text-[11px] font-mono opacity-90">
								{formatMoney(walletBalancePaisa)} → <strong>{formatMoney(projectedWalletBalancePaisa)}</strong>
							</p>
						</div>
					</div>
				{:else}
					<div
						class="rounded-2xl border border-border/80 bg-background p-3.5 space-y-1.5 text-xs"
					>
						{#if selectedMethod === 'bank' && bankName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-muted-foreground">
									{t('bank')}
								</span>
								<span class="font-bold text-foreground dark:text-white">{bankName.trim()}</span>
							</div>
						{/if}
						<div class="flex items-center justify-between gap-2">
							<span class="text-muted-foreground">
								{t('paymentMethods.accountNumber')}
							</span>
							<span class="font-mono font-bold text-foreground dark:text-white">
								{accountNumber.trim()}
							</span>
						</div>
						{#if accountName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-muted-foreground">
									{t('account_name')}
								</span>
								<span class="font-bold text-foreground dark:text-white">{accountName.trim()}</span>
							</div>
						{/if}
						{#if saveAccount}
							<p class="text-[10px] font-semibold text-primary dark:text-violet-400 pt-1 inline-flex items-center gap-1">
								<Check class="w-3 h-3 shrink-0" />
								<span>{t('account_will_be_saved_for_future_payouts')}</span>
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
						class="rounded-xl text-xs font-bold cursor-pointer"
					>
						{t('back')}
					</Button>
					<Button
						type="button"
						onclick={submitPayout}
						disabled={submitting}
						class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold cursor-pointer"
					>
						{#if submitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						<span>
							{submitting
								? t('submitting')
								: t('confirm_payout')}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
