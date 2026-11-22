<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { CheckCircle2, Wallet, Plus, ArrowUpRight, ShieldCheck } from "lucide-svelte";
  import { walletStore } from "$lib/stores/wallet.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    showTopupModal: boolean;
  }

  let {
    activeTab,
    showTopupModal = $bindable(),
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
</script>

<!-- ================================================ -->
<!-- TAB 4: WALLET & PAYMENT METHODS                  -->
<!-- ================================================ -->
{#if activeTab === 'wallet'}
	<div class="space-y-5">
		<!-- KaziPay Balance Card -->
		<div class="bg-gradient-to-br from-emerald-600 via-teal-800 to-slate-900 dark:from-[#00EB79]/20 dark:via-emerald-950/40 dark:to-slate-900 rounded-3xl p-5 sm:p-7 text-white shadow-xl border border-emerald-500/30 flex flex-col sm:flex-row sm:items-center justify-between gap-5 relative overflow-hidden">
			<!-- Ambient Soft Glow -->
			<div class="absolute -right-10 -bottom-10 w-44 h-44 bg-[#00EB79]/20 rounded-full blur-3xl pointer-events-none"></div>

			<div class="space-y-1 relative z-10">
				<div class="flex items-center gap-2">
					<div class="w-6 h-6 rounded-lg bg-white/15 backdrop-blur-xs flex items-center justify-center">
						<Wallet class="w-3.5 h-3.5 text-[#00EB79]" />
					</div>
					<span class="text-xs uppercase font-extrabold tracking-wider text-emerald-100">
						{isBn ? 'কাজী ওয়ালেট ব্যালেন্স (KaziPay)' : 'KAZIPAY WALLET BALANCE'}
					</span>
				</div>
				<div class="text-3xl sm:text-4xl font-black tracking-tight pt-1 text-white">
					{walletStore.balanceFormatted}
				</div>
				<div class="flex items-center gap-1.5 text-xs text-emerald-100/90 pt-0.5">
					<ShieldCheck class="w-3.5 h-3.5 text-[#00EB79]" />
					<span>{isBn ? 'ইনস্ট্যান্ট ক্যাশব্যাক, রিফান্ড ও দ্রুত ১-ট্যাপ চেকআউট' : 'Instant cashback, refunds & quick 1-tap checkout'}</span>
				</div>
			</div>

			<div class="flex items-center gap-2.5 relative z-10 shrink-0">
				<Button
					onclick={() => (showTopupModal = true)}
					class="w-full sm:w-auto bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-black text-xs sm:text-sm h-11 px-5 rounded-2xl shadow-lg shadow-[#00EB79]/25 flex items-center justify-center gap-1.5 cursor-pointer active:scale-95 transition-all"
				>
					<Plus class="w-4 h-4 stroke-[3]" />
					<span>{isBn ? 'ব্যালেন্স যোগ করুন' : 'Add Balance'}</span>
				</Button>
			</div>
		</div>

		<!-- Transactions History -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-4">
			<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
				<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">
					{isBn ? 'লেনদেন বিবরণী (Transactions)' : 'Transaction History'}
				</h3>
				<span class="text-xs text-slate-400 font-semibold">
					{toBengaliNum(walletStore.transactions.length, isBn)} {isBn ? 'টি রেকর্ড' : 'records'}
				</span>
			</div>

			{#if walletStore.transactions.length === 0}
				<div class="text-center py-10 space-y-2">
					<Wallet class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
					<div class="text-xs text-slate-400 font-medium">
						{isBn ? 'কোনো লেনদেন রেকর্ড পাওয়া যায়নি।' : 'No transaction records found.'}
					</div>
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each walletStore.transactions as tx}
						<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700 flex items-center justify-between gap-3">
							<div class="flex items-center gap-3 min-w-0">
								<div class="w-9 h-9 rounded-xl {tx.amount > 0 ? 'bg-emerald-500/10 text-emerald-600' : 'bg-rose-500/10 text-rose-500'} flex items-center justify-center shrink-0">
									{#if tx.amount > 0}
										<CheckCircle2 class="w-4 h-4" />
									{:else}
										<ArrowUpRight class="w-4 h-4" />
									{/if}
								</div>
								<div class="min-w-0">
									<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{tx.description || tx.type}</div>
									<div class="text-[10px] text-slate-400 font-mono mt-0.5">
										{new Date(tx.created_at).toLocaleDateString(isBn ? 'bn-BD' : 'en-US')} • {tx.id.slice(0, 8)}
									</div>
								</div>
							</div>
							<span class="text-xs sm:text-sm font-black shrink-0 {tx.amount > 0 ? 'text-emerald-600 dark:text-[#00EB79]' : 'text-rose-600'}">
								{tx.amount > 0 ? '+' : ''}৳{toBengaliNum((Math.abs(tx.amount) / 100).toFixed(2), isBn)}
							</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>
{/if}
