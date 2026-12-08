<script lang="ts">
  import { ArrowRight, RefreshCw, Wallet, X } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toBengaliNum } from "../_lib/profile-data";

  interface Props {
    handleExecuteTopup: (...args: any[]) => any;
    isTopupLoading: boolean;
    showTopupModal: boolean;
    topupAmount: number;
    topupMethod: 'bkash' | 'card';
  }

  let {
    handleExecuteTopup,
    isTopupLoading,
    showTopupModal = $bindable(),
    topupAmount = $bindable(),
    topupMethod = $bindable(),
  }: Props = $props();
</script>

<!-- ============================================================ -->
<!-- TOPUP MODAL (KAZIPAY WALLET)                                 -->
<!-- ============================================================ -->
{#if showTopupModal}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150">
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-7 max-w-md w-full shadow-2xl border border-slate-200 dark:border-slate-700 space-y-5">
			<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="flex items-center gap-2">
					<Wallet class="w-5 h-5 text-[#00EB79]" />
					<h3 class="font-black text-slate-900 dark:text-white text-base">KaziPay Wallet Top-Up</h3>
				</div>
				<button
					type="button"
					onclick={() => (showTopupModal = false)}
					class="w-8 h-8 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center text-slate-400 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Amount Selection -->
			<div>
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-2">Choose Amount</span>
				<div class="grid grid-cols-3 gap-2 mb-2">
					{#each [100, 500, 1000] as amt}
						<button
							type="button"
							onclick={() => (topupAmount = amt)}
							class="py-2.5 rounded-xl text-xs font-black transition-all cursor-pointer {topupAmount === amt
								? 'bg-[#00EB79] text-[#04110D] shadow-xs'
								: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}"
						>
							৳{toBengaliNum(amt)}
						</button>
					{/each}
				</div>
				<input
					type="number"
					bind:value={topupAmount}
					min="10"
					placeholder="Or enter another amount"
					class="w-full px-3.5 py-2 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs font-bold text-slate-900 dark:text-white focus:outline-none focus:border-[#00EB79]"
				/>
			</div>

			<!-- Method Selection -->
			<div>
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-2">Payment Gateway</span>
				<div class="grid grid-cols-2 gap-2">
					<button
						type="button"
						onclick={() => (topupMethod = 'bkash')}
						class="p-2.5 rounded-xl border text-center transition-all cursor-pointer {topupMethod === 'bkash'
							? 'border-pink-500 bg-pink-50 text-pink-700 dark:bg-pink-950/40'
							: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600'}"
					>
						<div class="text-xs font-bold">bKash</div>
						<div class="text-[10px] text-slate-400 mt-0.5">Direct bKash</div>
					</button>
					<button
						type="button"
						onclick={() => (topupMethod = 'card')}
						class="p-2.5 rounded-xl border text-center transition-all cursor-pointer {topupMethod === 'card'
							? 'border-emerald-500 bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40'
							: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600'}"
					>
						<div class="text-xs font-bold">Card / Mobile Banking</div>
						<div class="text-[10px] text-slate-400 mt-0.5">SSLCommerz (Nagad, Card)</div>
					</button>
				</div>
			</div>

			<Button
				disabled={isTopupLoading}
				onclick={handleExecuteTopup}
				class="w-full bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-11 text-xs font-bold shadow-md shadow-[#00EB79]/25 gap-2 cursor-pointer"
			>
				{#if isTopupLoading}
					<RefreshCw class="w-4 h-4 animate-spin" />
					<span>Completing top-up...</span>
				{:else}
					<span>Confirm ৳{toBengaliNum(topupAmount)} Top-Up</span>
					<ArrowRight class="w-4 h-4" />
				{/if}
			</Button>
		</div>
	</div>
{/if}
