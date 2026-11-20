<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
			class="block text-xs font-bold text-slate-700 dark:text-slate-200"
		>
			{i18n.isBangla ? '২. উত্তোলনের পরিমাণ (টাকায়)' : '2. Withdrawal Amount (BDT)'}
		</label>

		<div class="relative">
			<span
				class="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400 dark:text-slate-500 font-black text-base select-none"
			>
				৳
			</span>
			<input
				id="payout-amount-input"
				type="text"
				inputmode="decimal"
				autocomplete="off"
				bind:value={amountInput}
				placeholder={i18n.isBangla ? 'যেমন: ৫০০ বা 1000' : 'e.g. 500 or 1000'}
				class="w-full pl-9 pr-16 py-3 rounded-2xl border text-base font-black font-mono bg-white dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none transition-all {amountFeedback.tone === 'error'
					? 'border-rose-400 focus:border-rose-500 focus:ring-2 focus:ring-rose-500/20'
					: amountFeedback.tone === 'warn'
						? 'border-amber-400 focus:border-amber-500 focus:ring-2 focus:ring-amber-500/20'
						: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20'}"
			/>
			{#if amountInput}
				<button
					type="button"
					onclick={() => (amountInput = '')}
					aria-label={i18n.isBangla ? 'পরিমাণ মুছুন' : 'Clear amount'}
					class="absolute right-3 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			{/if}
		</div>

		<!-- Quick Preset Chips -->
		<div class="flex flex-wrap gap-1.5">
			{#each PRESET_AMOUNTS as amt (amt)}
				{@const exceeds = amt * 100 > availableBalancePaisa}
				<button
					type="button"
					disabled={exceeds}
					onclick={() => setAmountFromTaka(amt)}
					class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold font-mono transition-colors {exceeds
						? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
						: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:hover:border-violet-400 dark:hover:text-violet-300 cursor-pointer'}"
				>
					৳{amt.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
				</button>
			{/each}
			<button
				type="button"
				disabled={availableBalancePaisa < minPayoutPaisa}
				onclick={() => setPercentageAmount(50)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
				minPayoutPaisa
					? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
					: 'border-indigo-200 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-violet-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/25 cursor-pointer'}"
			>
				{i18n.isBangla ? '৫০%' : '50%'}
			</button>
			<button
				type="button"
				disabled={availableBalancePaisa < minPayoutPaisa}
				onclick={() => setPercentageAmount(100)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
				minPayoutPaisa
					? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
					: 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-500/25 cursor-pointer'}"
			>
				{i18n.isBangla ? 'সব ব্যালেন্স' : 'All Balance'}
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
						: 'text-slate-500 dark:text-slate-400'}"
		>
			{amountFeedback.text}
		</p>

		<!-- Live Fee & Net Receivable Preview Strip -->
		<div
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/70 p-3.5 space-y-2.5"
		>
			<div class="flex items-center justify-between text-[11px] font-bold text-slate-600 dark:text-slate-300">
				<span class="inline-flex items-center gap-1.5">
					<Calculator class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
					<span>
						{i18n.isBangla ? 'লাইভ ফি ও নেট হিসাব' : 'Live Fee & Net Preview'}
					</span>
				</span>
				<span
					class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeFeePercent > 0
						? 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
						: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'}"
				>
					{i18n.isBangla
						? `${formatNumber(activeFeePercent)}% প্রসেসিং ফি`
						: `${activeFeePercent}% Processing Fee`}
				</span>
			</div>

			<div class="grid grid-cols-3 gap-2 pt-1 border-t border-slate-200/70 dark:border-slate-800">
				<div>
					<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'উত্তোলন পরিমাণ' : 'Gross Amount'}
					</p>
					<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
						{formatMoney(parsedAmountPaisa)}
					</p>
				</div>
				<div>
					<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
						{i18n.isBangla
							? `− ফি (${formatNumber(activeFeePercent)}%)`
							: `− Fee (${activeFeePercent}%)`}
					</p>
					<p
						class="text-sm font-black font-mono mt-0.5 {estimatedFeePaisa > 0
							? 'text-rose-600 dark:text-rose-400'
							: 'text-emerald-600 dark:text-emerald-400'}"
					>
						{estimatedFeePaisa > 0
							? `-${formatMoney(estimatedFeePaisa)}`
							: i18n.isBangla
								? '৳০'
								: '৳0'}
					</p>
				</div>
				<div class="text-right">
					<p class="text-[10px] font-bold text-[#5B4DFF] dark:text-violet-400">
						{i18n.isBangla ? '= নেট প্রাপ্য' : '= Net Receivable'}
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
			<span class="text-xs font-bold text-slate-700 dark:text-slate-200">
				{i18n.isBangla ? '৩. প্রাপক অ্যাকাউন্ট তথ্য' : '3. Destination Account Details'}
			</span>
			{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
				<button
					type="button"
					onclick={() => applySavedAccount(selectedMethod, true)}
					class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 hover:bg-[#5B4DFF]/15 dark:hover:bg-[#5B4DFF]/30 text-[11px] font-bold transition-colors cursor-pointer"
				>
					<BookmarkCheck class="w-3.5 h-3.5" />
					<span>
						{i18n.isBangla
							? 'সেভড অ্যাকাউন্ট থেকে পূরণ করুন'
							: 'Fill from saved account'}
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
						class="w-10 h-10 rounded-2xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-sm"
					>
						<Zap class="w-5 h-5" />
					</span>
					<div>
						<p class="text-sm font-black text-slate-900 dark:text-white">
							{i18n.isBangla
								? 'কাজী ওয়ালেট তাৎক্ষণিক ক্রেডিট'
								: 'KAZI Wallet Instant Credit'}
						</p>
						<p class="text-xs text-slate-600 dark:text-slate-300 mt-0.5 leading-relaxed">
							{i18n.isBangla
								? 'কোনো প্রসেসিং ফি নেই (০%) এবং কোনো অ্যাকাউন্ট নম্বরের প্রয়োজন নেই — অনুমোদনের অপেক্ষা ছাড়াই তাৎক্ষণিক ব্যালেন্স যুক্ত হবে।'
								: 'Zero processing fee (0%) and no account number required — credited immediately to your KAZI Wallet.'}
						</p>
					</div>
				</div>

				<div
					class="rounded-xl bg-white/85 dark:bg-slate-900/80 border border-violet-200/70 dark:border-violet-500/25 p-3 flex items-center justify-between gap-2 text-xs"
				>
					<div>
						<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
							{i18n.isBangla ? 'বর্তমান ওয়ালেট ব্যালেন্স' : 'Current Wallet Balance'}
						</p>
						<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
							{formatMoney(walletBalancePaisa)}
						</p>
					</div>
					<ArrowRight class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400 shrink-0" />
					<div class="text-right">
						<p class="text-[10px] font-semibold text-violet-600 dark:text-violet-300">
							{i18n.isBangla ? 'নতুন ব্যালেন্স' : 'New Balance'}
						</p>
						<p class="text-base font-black font-mono text-[#5B4DFF] dark:text-violet-300 mt-0.5">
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
						class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
					>
						{i18n.isBangla ? 'ব্যাংকের নাম *' : 'Bank Name *'}
					</label>
					<div class="relative">
						<Landmark
							class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
						/>
						<input
							id="payout-bank-name"
							type="text"
							bind:value={bankName}
							placeholder={i18n.isBangla ? 'যেমন: BRAC Bank' : 'e.g. BRAC Bank'}
							class="w-full pl-9 pr-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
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
									: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/60 text-slate-600 dark:text-slate-300 hover:border-blue-400'}"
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
							class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
						>
							{i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট নম্বর *' : 'Bank Account Number *'}
						</label>
						<input
							id="payout-account-number"
							type="text"
							bind:value={accountNumber}
							placeholder={i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account number'}
							class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
						/>
					</div>
					<div>
						<label
							for="payout-account-name"
							class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
						>
							{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম *' : 'Account Holder Name *'}
						</label>
						<input
							id="payout-account-name"
							type="text"
							bind:value={accountName}
							placeholder={i18n.isBangla ? 'হোল্ডারের পূর্ণ নাম' : 'Full holder name'}
							class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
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
						class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
					>
						{#if selectedMethod === 'rocket'}
							{i18n.isBangla ? 'রকেট নম্বর (১১–১২ ডিজিট) *' : 'Rocket Number (11–12 digits) *'}
						{:else}
							{i18n.isBangla
								? `${getMethodLabel(activeMethodConfig)} নম্বর (১১ ডিজিট) *`
								: `${getMethodLabel(activeMethodConfig)} Number (11 digits) *`}
						{/if}
					</label>
					<input
						id="payout-account-number"
						type="tel"
						inputmode="numeric"
						bind:value={accountNumber}
						placeholder={selectedMethod === 'rocket' ? '017XXXXXXXXX' : '017XXXXXXXX'}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
					/>
				</div>
				<div>
					<label
						for="payout-account-name"
						class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
					>
						{i18n.isBangla ? 'অ্যাকাউন্ট নাম (ঐচ্ছিক)' : 'Account Name (Optional)'}
					</label>
					<input
						id="payout-account-name"
						type="text"
						bind:value={accountName}
						placeholder={i18n.isBangla ? 'অ্যাকাউন্টের নাম' : 'Account holder name'}
						class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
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
					class="w-4 h-4 rounded border-slate-300 dark:border-slate-600 text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer"
				/>
				<label
					for="payout-save-account"
					class="text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer select-none"
				>
					{i18n.isBangla
						? 'পরবর্তী বারের জন্য সেভ রাখুন'
						: 'Save this account for future payouts'}
				</label>
			</div>
		{/if}

		<div class="pt-2 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{i18n.isBangla
					? `আনুমানিক সময়: ${activeMethodConfig.etaBn}`
					: `Estimated time: ${activeMethodConfig.etaEn}`}
			</p>
			<Button
				type="submit"
				disabled={submitting || availableBalancePaisa < minPayoutPaisa}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold h-11 px-6 shadow-md shadow-[#5B4DFF]/20 cursor-pointer"
			>
				<ArrowDownToLine class="w-4 h-4 mr-2" />
				<span>
					{selectedMethod === 'wallet'
						? i18n.isBangla
							? 'ওয়ালেটে তাৎক্ষণিক নিন'
							: 'Credit to Wallet Instantly'
						: i18n.isBangla
							? 'রিভিউ ও উত্তোলন করুন'
							: 'Review & Request Payout'}
				</span>
			</Button>
		</div>
	</div>
</div>
