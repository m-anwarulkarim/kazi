<script lang="ts">
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Wallet, ArrowDownToLine, Zap, ArrowRight, X, Landmark, BookmarkCheck, Calculator } from 'lucide-svelte';
	import { BANK_SUGGESTIONS, PRESET_AMOUNTS } from '../constants';
	import { formatMoney, getMethodLabel } from '../helpers';

	let { payouts, selectedMethod, amountInput = $bindable(), accountNumber = $bindable(), accountName = $bindable(), bankName = $bindable(), saveAccount = $bindable(), submitting, availableBalancePaisa, walletBalancePaisa, minPayoutPaisa, activeMethodConfig, parsedAmountPaisa, activeFeePercent, estimatedFeePaisa, estimatedNetPaisa, projectedWalletBalancePaisa, amountFeedback, savedForSelected, applySavedAccount, setAmountFromTaka, setPercentageAmount } = $props();
</script>

<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
	<div class="lg:col-span-6 space-y-3">
		<label
			for="payout-amount-input"
			class="block text-xs font-bold text-foreground"
		>
			2. Withdrawal Amount ({merchantStore.currencyCode})
		</label>

		<div class="relative">
			<span
				class="absolute left-3.5 top-1/2 -translate-y-1/2 text-muted-foreground font-black text-base select-none"
			>
				{merchantStore.currencySymbol}
			</span>
			<input
				id="payout-amount-input"
				type="text"
				inputmode="decimal"
				autocomplete="off"
				bind:value={amountInput}
				placeholder={t('eg_500_or_1000')}
				class="w-full pl-9 pr-16 py-3 rounded-2xl border text-base font-black font-mono bg-background text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none transition-all {amountFeedback.tone === 'error'
					? 'border-rose-400 focus:border-rose-500 focus:ring-2 focus:ring-rose-500/20'
					: amountFeedback.tone === 'warn'
						? 'border-amber-400 focus:border-amber-500 focus:ring-2 focus:ring-amber-500/20'
						: 'border-border focus:border-primary focus:ring-2 focus:ring-primary/20'}"
			/>
			{#if amountInput}
				<button
					type="button"
					onclick={() => (amountInput = '')}
					aria-label={t('clear_amount')}
					class="absolute right-3 top-1/2 -translate-y-1/2 p-1 rounded-lg text-muted-foreground hover:text-foreground dark:hover:text-muted-foreground hover:bg-muted cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			{/if}
		</div>

		<!-- Quick Preset Chips -->
		<div class="flex flex-wrap gap-1.5">
			{#each PRESET_AMOUNTS as amt (amt)}
				{@const exceeds = amt * (merchantStore.storeCountry?.config?.minor_units_per_major ?? 100) > availableBalancePaisa}
				<button
					type="button"
					disabled={exceeds}
					onclick={() => setAmountFromTaka(amt)}
					class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold font-mono transition-colors {exceeds
						? 'border-border bg-muted/50 text-muted-foreground cursor-not-allowed'
						: 'border-border bg-muted/70 text-foreground hover:border-primary hover:text-primary dark:hover:border-violet-400 dark:hover:text-violet-300 cursor-pointer'}"
				>
					{i18n.formatPrice(amt, merchantStore.currencyCode)}
				</button>
			{/each}
			<button
				type="button"
				disabled={availableBalancePaisa < minPayoutPaisa}
				onclick={() => setPercentageAmount(50)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
				minPayoutPaisa
					? 'border-border bg-muted/50 text-muted-foreground cursor-not-allowed'
					: 'border-indigo-200 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 text-primary dark:text-violet-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/25 cursor-pointer'}"
			>
				{t('50')}
			</button>
			<button
				type="button"
				disabled={availableBalancePaisa < minPayoutPaisa}
				onclick={() => setPercentageAmount(100)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
				minPayoutPaisa
					? 'border-border bg-muted/50 text-muted-foreground cursor-not-allowed'
					: 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-500/25 cursor-pointer'}"
			>
				{t('all_balance')}
			</button>
		</div>

		<!-- Amount Feedback Line -->
		<p
			class="text-[11px] font-semibold {amountFeedback.tone === 'error'
				? 'text-rose-600 dark:text-rose-400'
				: amountFeedback.tone === 'warn'
					? 'text-amber-600 dark:text-amber-400'
					: amountFeedback.tone === 'ok'
						? 'text-emerald-600 dark:text-emerald-400'
						: 'text-muted-foreground'}"
		>
			{amountFeedback.text}
		</p>

		<!-- Live Fee & Net Receivable Preview Strip -->
		<div
			class="rounded-2xl border border-border/90 bg-muted/80/70 p-3.5 space-y-2.5"
		>
			<div class="flex items-center justify-between text-[11px] font-bold text-muted-foreground">
				<span class="inline-flex items-center gap-1.5">
					<Calculator class="w-3.5 h-3.5 text-primary dark:text-violet-400" />
					<span>
						{t('live_fee_net_preview')}
					</span>
				</span>
				<span
					class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeFeePercent > 0
						? 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
						: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'}"
				>
					{t('ui_processing_fee', { p0: activeFeePercent })}
				</span>
			</div>

			<div class="grid grid-cols-3 gap-2 pt-1 border-t border-border/70">
				<div>
					<p class="text-[10px] font-semibold text-muted-foreground">
						{t('gross_amount')}
					</p>
					<p class="text-sm font-black font-mono text-foreground dark:text-white mt-0.5">
						{formatMoney(parsedAmountPaisa)}
					</p>
				</div>
				<div>
					<p class="text-[10px] font-semibold text-muted-foreground">
						{t('ui_fee_3', { p0: activeFeePercent })}
					</p>
					<p
						class="text-sm font-black font-mono mt-0.5 {estimatedFeePaisa > 0
							? 'text-rose-600 dark:text-rose-400'
							: 'text-emerald-600 dark:text-emerald-400'}"
					>
						{estimatedFeePaisa > 0
							? `-${formatMoney(estimatedFeePaisa)}`
							: t('ui_lbl_0')}
					</p>
				</div>
				<div class="text-right">
					<p class="text-[10px] font-bold text-primary dark:text-violet-400">
						{t('net_receivable')}
					</p>
					<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
						{formatMoney(estimatedNetPaisa)}
					</p>
				</div>
			</div>
		</div>
	</div>

	<!-- Step 3: Dynamic Method-Specific Account Fields -->
	<div class="lg:col-span-6 space-y-3.5">
		<div class="flex items-center justify-between gap-2 flex-wrap">
			<span class="text-xs font-bold text-foreground">
				{t('3_destination_account_details')}
			</span>
			{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
				<button
					type="button"
					onclick={() => applySavedAccount(selectedMethod, true)}
					class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-primary/10 dark:bg-primary/20 text-primary dark:text-violet-300 hover:bg-primary/15 dark:hover:bg-primary/30 text-[11px] font-bold transition-colors cursor-pointer"
				>
					<BookmarkCheck class="w-3.5 h-3.5" />
					<span>
						{t('fill_from_saved_account')}
					</span>
				</button>
			{/if}
		</div>

		{#if selectedMethod === 'wallet'}
			<!-- KAZI Wallet Instant Credit Preview -->
			<div
				class="rounded-2xl border border-violet-200/90 dark:border-violet-500/30 bg-gradient-to-br from-violet-50/90 to-indigo-50/70 dark:from-violet-500/15 dark:to-indigo-500/10 p-4 space-y-3"
			>
				<div class="flex items-start gap-3">
					<span
						class="w-10 h-10 rounded-2xl bg-primary text-white flex items-center justify-center shrink-0 shadow-sm"
					>
						<Zap class="w-5 h-5" />
					</span>
					<div>
						<p class="text-sm font-black text-foreground dark:text-white">
							{t('kazi_wallet_instant_credit')}
						</p>
						<p class="text-xs text-muted-foreground mt-0.5 leading-relaxed">
							{t('zero_processing_fee_0_and_no_account_number_requir')}
						</p>
					</div>
				</div>

				<div
					class="rounded-xl bg-background/85/80 border border-violet-200/70 dark:border-violet-500/25 p-3 flex items-center justify-between gap-2 text-xs"
				>
					<div>
						<p class="text-[10px] font-semibold text-muted-foreground">
							{t('current_wallet_balance')}
						</p>
						<p class="text-sm font-black font-mono text-foreground dark:text-white mt-0.5">
							{formatMoney(walletBalancePaisa)}
						</p>
					</div>
					<ArrowRight class="w-4 h-4 text-primary dark:text-violet-400 shrink-0" />
					<div class="text-right">
						<p class="text-[10px] font-semibold text-violet-600 dark:text-violet-300">
							{t('new_balance')}
						</p>
						<p class="text-base font-black font-mono text-primary dark:text-violet-300 mt-0.5">
							{formatMoney(projectedWalletBalancePaisa)}
						</p>
					</div>
				</div>
			</div>
		{:else if selectedMethod === 'bank'}
			<!-- Bank Transfer Fields -->
			<div class="space-y-3">
				<div>
					<label
						for="payout-bank-name"
						class="block text-[11px] font-bold text-muted-foreground mb-1"
					>
						{t('bank_name_108')}
					</label>
					<div class="relative">
						<Landmark
							class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
						/>
						<input
							id="payout-bank-name"
							type="text"
							bind:value={bankName}
							placeholder={t('eg_brac_bank')}
							class="w-full pl-9 pr-3 py-2.5 rounded-xl border border-border bg-background text-sm text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
						/>
					</div>
					<div class="flex flex-wrap gap-1.5 mt-2">
						{#each BANK_SUGGESTIONS as bank (bank)}
							<button
								type="button"
								onclick={() => (bankName = bank)}
								class="px-2 py-1 rounded-lg border text-[10px] font-bold transition-colors cursor-pointer {bankName ===
								bank
									? 'border-blue-500 bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300'
									: 'border-border bg-muted/60 text-muted-foreground hover:border-blue-400'}"
							>
								{bank}
							</button>
						{/each}
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label
							for="payout-account-number"
							class="block text-[11px] font-bold text-muted-foreground mb-1"
						>
							{t('bank_account_number')}
						</label>
						<input
							id="payout-account-number"
							type="text"
							bind:value={accountNumber}
							placeholder={t('account_number')}
							class="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm font-mono text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
						/>
					</div>
					<div>
						<label
							for="payout-account-name"
							class="block text-[11px] font-bold text-muted-foreground mb-1"
						>
							{t('account_holder_name')}
						</label>
						<input
							id="payout-account-name"
							type="text"
							bind:value={accountName}
							placeholder={t('full_holder_name')}
							class="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
						/>
					</div>
				</div>
			</div>
		{:else}
			<!-- MFS Fields (bKash / Nagad / Rocket) -->
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div>
					<label
						for="payout-account-number"
						class="block text-[11px] font-bold text-muted-foreground mb-1"
					>
						{#if selectedMethod === 'rocket'}
							{t('rocket_number_1112_digits')}
						{:else}
							{t('ui_number_11_digits', { p0: getMethodLabel(activeMethodConfig) })}
						{/if}
					</label>
					<input
						id="payout-account-number"
						type="tel"
						inputmode="numeric"
						bind:value={accountNumber}
						placeholder={getCountryPlaceholders(country.code, country.current).phone}
						class="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm font-mono text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
					/>
				</div>
				<div>
					<label
						for="payout-account-name"
						class="block text-[11px] font-bold text-muted-foreground mb-1"
					>
						{t('account_name_optional')}
					</label>
					<input
						id="payout-account-name"
						type="text"
						bind:value={accountName}
						placeholder={t('account_holder_name_109')}
						class="w-full px-3 py-2.5 rounded-xl border border-border bg-background text-sm text-foreground dark:text-white placeholder:text-muted-foreground dark:placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
					/>
				</div>
			</div>
		{/if}

		{#if selectedMethod !== 'wallet'}
			<div class="flex items-center gap-2 pt-1">
				<input
					id="payout-save-account"
					type="checkbox"
					bind:checked={saveAccount}
					class="w-4 h-4 rounded border-border text-primary focus:ring-primary cursor-pointer"
				/>
				<label
					for="payout-save-account"
					class="text-xs font-semibold text-muted-foreground cursor-pointer select-none"
				>
					{t('save_this_account_for_future_payouts')}
				</label>
			</div>
		{/if}

		<div class="pt-2 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
			<p class="text-[11px] text-muted-foreground">
				{`Estimated time: ${activeMethodConfig.etaEn}`}
			</p>
			<Button
				type="submit"
				disabled={submitting || availableBalancePaisa < minPayoutPaisa}
				class="rounded-xl bg-primary hover:bg-primary/90 text-white font-bold h-11 px-6 shadow-md shadow-primary/20 cursor-pointer"
			>
				<ArrowDownToLine class="w-4 h-4 mr-2" />
				<span>
					{selectedMethod === 'wallet'
						? t('credit_to_wallet_instantly')
						: t('review_request_payout')}
				</span>
			</Button>
		</div>
	</div>
</div>
