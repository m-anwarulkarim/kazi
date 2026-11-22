<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Wallet, CheckCircle2, AlertTriangle, Zap, ArrowRight, X, Info, Clock } from 'lucide-svelte';
	import { BANK_SUGGESTIONS } from '../constants';
	import { formatMoney, getMethodLabel } from '../helpers';

	let { selectedMethod, amountInput = $bindable(), accountNumber = $bindable(), accountName = $bindable(), bankName = $bindable(), saveAccount = $bindable(), availableBalancePaisa, walletBalancePaisa, minCashoutPaisa, dailyRemainingPaisa, activeMethodConfig, parsedAmountPaisa, projectedWalletBalancePaisa, amountFeedback, setAmountFromTaka, setPercentageAmount } = $props();

	let dynamicPresets = $derived((() => {
		const availTaka = Math.floor(availableBalancePaisa / 100);
		const dailyTaka = Math.floor(dailyRemainingPaisa / 100);
		const maxTaka = Math.min(availTaka, dailyTaka);
		const minTaka = Math.ceil(minCashoutPaisa / 100);
		if (maxTaka < minTaka) return [] as number[];
		const steps = [100, 500, 1000, 2000, 5000];
		const filtered = steps.filter(p => p >= minTaka && p < maxTaka);
		return filtered.length >= 4 ? filtered.slice(0, 4) : [...filtered, maxTaka];
	})());
</script>

<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
	<!-- Amount Column -->
	<div class="lg:col-span-5 space-y-2.5">
		<div class="flex items-center justify-between gap-2">
			<label
				for="cashout-amount"
				class="text-xs font-bold text-slate-700 dark:text-slate-300"
			>
				{i18n.isBangla ? 'উত্তোলনের পরিমাণ (৳)' : 'Withdrawal Amount (৳)'}
				<span class="text-rose-500">*</span>
			</label>
			<span class="text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
				{i18n.isBangla ? 'উপলব্ধ:' : 'Available:'} {formatMoney(availableBalancePaisa)}
			</span>
		</div>

		<div class="relative">
			<span
				class="absolute left-3.5 top-1/2 -translate-y-1/2 text-base font-black text-slate-400 dark:text-slate-500 pointer-events-none"
			>
				৳
			</span>
			<input
				id="cashout-amount"
				type="text"
				inputmode="decimal"
				autocomplete="off"
				bind:value={amountInput}
				placeholder={i18n.isBangla
					? `যেমন: ${formatNumber(Math.round(minCashoutPaisa / 100))}`
					: `e.g. ${Math.round(minCashoutPaisa / 100)}`}
				class="w-full h-12 pl-9 pr-10 rounded-xl border bg-slate-50 dark:bg-slate-950 text-base font-black font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 transition-colors {amountFeedback.tone ===
				'error'
					? 'border-rose-400 dark:border-rose-500/70 focus:ring-rose-500/20'
					: amountFeedback.tone === 'warn'
						? 'border-amber-400 dark:border-amber-500/70 focus:ring-amber-500/20'
						: amountFeedback.tone === 'ok'
							? 'border-emerald-400 dark:border-emerald-500/60 focus:ring-emerald-500/20'
							: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF] focus:ring-[#5B4DFF]/20'}"
			/>
			{#if amountInput}
				<button
					type="button"
					onclick={() => (amountInput = '')}
					aria-label={i18n.isBangla ? 'পরিমাণ মুছুন' : 'Clear amount'}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			{/if}
		</div>

		<!-- Live Validation Feedback -->
		<p
			class="text-[11px] font-semibold flex items-center gap-1.5 {amountFeedback.tone === 'error'
				? 'text-rose-600 dark:text-rose-400'
				: amountFeedback.tone === 'warn'
					? 'text-amber-600 dark:text-amber-400'
					: amountFeedback.tone === 'ok'
						? 'text-emerald-600 dark:text-emerald-400'
						: 'text-slate-500 dark:text-slate-400'}"
		>
			{#if amountFeedback.tone === 'error' || amountFeedback.tone === 'warn'}
				<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
			{:else if amountFeedback.tone === 'ok'}
				<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
			{:else}
				<Info class="w-3.5 h-3.5 shrink-0" />
			{/if}
			<span>{amountFeedback.text}</span>
		</p>

		{#if amountFeedback.tone === 'ok'}
			<div class="rounded-xl bg-emerald-50 dark:bg-emerald-500/10 border border-emerald-200 dark:border-emerald-500/25 px-4 py-3 flex items-center justify-between gap-3">
				<div>
					<div class="text-[10px] font-black uppercase tracking-widest text-emerald-600 dark:text-emerald-400">{i18n.isBangla ? 'আপনি পাবেন' : 'You will receive'}</div>
					<div class="text-xl font-black font-mono text-emerald-700 dark:text-emerald-300 mt-0.5">{formatMoney(parsedAmountPaisa)}</div>
					<div class="text-[10px] text-emerald-600/80 dark:text-emerald-400/80 mt-0.5">{i18n.isBangla ? 'ফি: ৳০ — সম্পূর্ণ পরিমাণ পাবেন' : 'Fee: ৳0 — full amount credited'}</div>
				</div>
				<CheckCircle2 class="w-7 h-7 text-emerald-500 shrink-0" />
			</div>
		{/if}

		<!-- Quick Preset Chips -->
		<div class="flex items-center flex-wrap gap-1.5 pt-1">
			{#each dynamicPresets as preset (preset)}
				{@const disabled = preset * 100 > availableBalancePaisa || preset * 100 > dailyRemainingPaisa}
				{@const isActive = parsedAmountPaisa === preset * 100}
				<button
					type="button"
					{disabled}
					onclick={() => setAmountFromTaka(preset)}
					class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {disabled
						? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
						: isActive
							? 'border-[#5B4DFF] bg-[#5B4DFF] text-white cursor-pointer shadow-xs'
							: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF]/50 hover:bg-[#5B4DFF]/5 cursor-pointer'}"
				>
					৳{formatNumber(preset.toLocaleString('en-US'))}
				</button>
			{/each}

			<button
				type="button"
				disabled={Math.floor(availableBalancePaisa * 0.5) < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa}
				onclick={() => setPercentageAmount(50)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {Math.floor(
					availableBalancePaisa * 0.5
				) < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa
					? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
					: 'border-indigo-200 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/10 text-indigo-700 dark:text-indigo-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/20 cursor-pointer'}"
			>
				{i18n.isBangla ? '৫০%' : '50%'}
			</button>

			<button
				type="button"
				disabled={availableBalancePaisa < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa}
				onclick={() => setPercentageAmount(100)}
				class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {availableBalancePaisa <
					minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa
					? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
					: 'border-[#5B4DFF]/40 bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 hover:bg-[#5B4DFF]/15 dark:hover:bg-[#5B4DFF]/30 cursor-pointer'}"
			>
				{i18n.isBangla ? 'সব ব্যালেন্স' : 'All Balance'}
			</button>
		</div>
	</div>

	<!-- Dynamic Method Details Column -->
	<div class="lg:col-span-7 space-y-4">
		<div class="flex items-center gap-2 text-[11px] font-bold bg-slate-50 dark:bg-slate-950 border border-slate-100 dark:border-slate-800 rounded-xl px-3 py-2 text-slate-600 dark:text-slate-300">
			{#if selectedMethod === 'wallet'}
				<Zap class="w-3.5 h-3.5 text-violet-500 shrink-0" />
				<span>{i18n.isBangla ? 'পাওয়ার সময়:' : 'Processing time:'}</span>
				<span class="font-black text-violet-600 dark:text-violet-300">{i18n.isBangla ? 'তাৎক্ষণিক ক্রেডিট' : 'Instant credit'}</span>
			{:else}
				<Clock class="w-3.5 h-3.5 text-amber-500 shrink-0" />
				<span>{i18n.isBangla ? 'পাওয়ার সময়:' : 'Processing time:'}</span>
				<span class="font-black text-slate-700 dark:text-slate-200">{activeMethodConfig?.badgeBn || activeMethodConfig?.badgeEn || '—'}</span>
			{/if}
		</div>
		{#if selectedMethod === 'wallet'}
			<div
				class="rounded-2xl border border-violet-200/90 dark:border-violet-500/30 bg-gradient-to-br from-violet-50/90 via-indigo-50/60 to-white dark:from-violet-500/15 dark:via-indigo-500/10 dark:to-slate-950 p-5 space-y-4"
			>
				<div class="flex items-start gap-3">
					<div
						class="w-10 h-10 rounded-xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-sm shadow-[#5B4DFF]/30"
					>
						<Zap class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-sm font-black text-slate-900 dark:text-white">
							{i18n.isBangla
								? 'আপনার কাজী ওয়ালেটে তাৎক্ষণিকভাবে টাকা যুক্ত হবে — কোনো অপেক্ষা নেই!'
								: 'Funds will be credited to your KAZI Wallet instantly — no waiting!'}
						</h3>
						<p class="text-xs text-slate-600 dark:text-slate-300 mt-1">
							{i18n.isBangla
								? 'কোনো অ্যাকাউন্ট নম্বর লাগবে না। আপনার রাইডার অ্যাকাউন্টের সাথে সংযুক্ত কাজী ওয়ালেটে সাথে সাথেই ব্যালেন্স যুক্ত হবে।'
								: 'No account number needed. Balance is instantly added to your linked KAZI Wallet.'}
						</p>
					</div>
				</div>

				<div
					class="rounded-xl bg-white/90 dark:bg-slate-900/80 border border-violet-200/70 dark:border-violet-500/20 p-3.5 flex items-center justify-between gap-3 flex-wrap"
				>
					<div>
						<p class="text-[10px] font-bold uppercase text-slate-500 dark:text-slate-400">
							{i18n.isBangla ? 'বর্তমান ওয়ালেট ব্যালেন্স' : 'Current Wallet Balance'}
						</p>
						<p class="text-base font-black font-mono text-slate-800 dark:text-slate-200 mt-0.5">
							{formatMoney(walletBalancePaisa)}
						</p>
					</div>

					<div
						class="w-8 h-8 rounded-full bg-violet-100 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
					>
						<ArrowRight class="w-4 h-4" />
					</div>

					<div class="text-right">
						<p class="text-[10px] font-bold uppercase text-emerald-600 dark:text-emerald-400">
							{i18n.isBangla ? 'ট্রান্সফারের পর নতুন ব্যালেন্স' : 'Projected New Balance'}
						</p>
						<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
							{formatMoney(projectedWalletBalancePaisa)}
						</p>
					</div>
				</div>
			</div>
		{:else if selectedMethod === 'bank'}
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
				<div class="space-y-1.5 sm:col-span-2">
					<label
						for="cashout-bank-name"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{i18n.isBangla ? 'ব্যাংকের নাম' : 'Bank Name'}
						<span class="text-rose-500">*</span>
					</label>
					<input
						id="cashout-bank-name"
						type="text"
						bind:value={bankName}
						placeholder={i18n.isBangla
							? 'যেমন: BRAC Bank / Dutch-Bangla / Islami Bank'
							: 'e.g. BRAC Bank / Dutch-Bangla / Islami Bank'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
					<div class="flex items-center flex-wrap gap-1.5 pt-0.5">
						{#each BANK_SUGGESTIONS as bankOpt (bankOpt)}
							<button
								type="button"
								onclick={() => (bankName = bankOpt)}
								class="px-2 py-0.5 rounded-lg border text-[10px] font-semibold transition-colors cursor-pointer {bankName ===
								bankOpt
									? 'border-blue-500 bg-blue-50 dark:bg-blue-500/20 text-blue-700 dark:text-blue-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
							>
								{bankOpt}
							</button>
						{/each}
					</div>
				</div>

				<div class="space-y-1.5">
					<label
						for="cashout-bank-account"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Bank Account Number'}
						<span class="text-rose-500">*</span>
					</label>
					<input
						id="cashout-bank-account"
						type="text"
						bind:value={accountNumber}
						placeholder={i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট নম্বর' : 'Enter account number'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5">
					<label
						for="cashout-bank-holder"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম' : 'Account Holder Name'}
						<span class="text-rose-500">*</span>
					</label>
					<input
						id="cashout-bank-holder"
						type="text"
						bind:value={accountName}
						placeholder={i18n.isBangla ? 'ব্যাংক অ্যাকাউন্টে থাকা নাম' : 'Full name on bank account'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>
			</div>
		{:else}
			<!-- bKash / Nagad / Rocket -->
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
				<div class="space-y-1.5">
					<label
						for="cashout-mfs-number"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{i18n.isBangla
							? `${getMethodLabel(activeMethodConfig)} অ্যাকাউন্ট নম্বর`
							: `${getMethodLabel(activeMethodConfig)} Account Number`}
						<span class="text-rose-500">*</span>
					</label>
					<input
						id="cashout-mfs-number"
						type="tel"
						inputmode="numeric"
						bind:value={accountNumber}
						placeholder={selectedMethod === 'rocket' ? '017XXXXXXXXX' : '017XXXXXXXX'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{#if selectedMethod === 'rocket'}
							{i18n.isBangla
								? '১১ বা ১২ ডিজিটের রকেট নম্বর (যেমন: 017112233445)'
								: '11 or 12-digit Rocket number (e.g. 017112233445)'}
						{:else}
							{i18n.isBangla
								? '১১ ডিজিটের পার্সোনাল নম্বর (013–019)'
								: '11-digit BD personal mobile number (013–019)'}
						{/if}
					</p>
				</div>

				<div class="space-y-1.5">
					<label
						for="cashout-mfs-name"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{i18n.isBangla
							? 'অ্যাকাউন্ট হোল্ডারের নাম (ঐচ্ছিক)'
							: 'Account Holder Name (Optional)'}
					</label>
					<input
						id="cashout-mfs-name"
						type="text"
						bind:value={accountName}
						placeholder={i18n.isBangla ? 'আপনার নাম লিখুন' : 'Enter account name'}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>
			</div>
		{/if}

		{#if selectedMethod !== 'wallet'}
			<div class="pt-1">
				<label
					for="save-payout-account"
					class="inline-flex items-center gap-2.5 cursor-pointer select-none"
				>
					<input
						id="save-payout-account"
						type="checkbox"
						bind:checked={saveAccount}
						class="w-4 h-4 rounded border-slate-300 dark:border-slate-600 text-[#5B4DFF] focus:ring-[#5B4DFF]"
					/>
					<span class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{i18n.isBangla
							? 'পরবর্তী বারের জন্য এই পেআউট অ্যাকাউন্ট সেভ রাখুন'
							: 'Save this payout account for future cashouts'}
					</span>
				</label>
			</div>
		{/if}
	</div>
</div>
