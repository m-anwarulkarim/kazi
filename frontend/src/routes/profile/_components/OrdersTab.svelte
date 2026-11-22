<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Car, ExternalLink, Package, RotateCcw } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { formatDate, toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab, CustomerOrder } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    handleReorder: (...args: any[]) => any;
    orders: CustomerOrder[];
    onSelectTab?: (tab: FoodpandaTab) => void;
  }

  let {
    activeTab,
    handleReorder,
    orders,
    onSelectTab,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
</script>

<!-- ================================================ -->
<!-- TAB 1: ORDERS & 1-CLICK REORDER                  -->
<!-- ================================================ -->
{#if activeTab === 'orders'}
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{isBn ? 'আমার অর্ডার ও রিঅর্ডার' : 'My Orders & Reorder'}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn ? 'আপনার পূর্ববর্তী সকল ফুড ও মার্ট অর্ডার। পছন্দ হলে ১-ক্লিকেই পুনরায় অর্ডার করুন।' : 'All your previous food & mart orders. Reorder your favorites in one click.'}
				</p>
			</div>
			<div class="flex items-center gap-2 self-start sm:self-center">
				{#if onSelectTab}
					<button
						type="button"
						onclick={() => onSelectTab('rides')}
						class="inline-flex items-center gap-1.5 px-3 py-1 rounded-xl text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-100 dark:bg-slate-800 hover:bg-[#00EB79]/15 hover:text-[#00EB79] transition-all cursor-pointer"
					>
						<Car class="w-3.5 h-3.5 text-[#00EB79]" />
						<span>{isBn ? 'রাইড হিস্ট্রি →' : 'Ride History →'}</span>
					</button>
				{/if}
				<Badge variant="outline" class="border-[#00EB79]/30 bg-[#00EB79]/10 text-[#00EB79] text-xs font-bold px-2.5 py-1">
					{toBengaliNum(orders.length, isBn)} {isBn ? 'টি অর্ডার' : 'orders'}
				</Badge>
			</div>
		</div>

		{#if orders.length === 0}
			<div class="py-14 text-center space-y-3">
				<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
					<Package class="w-6 h-6" />
				</div>
				<h3 class="text-sm font-bold text-slate-700 dark:text-slate-300">
					{isBn ? 'কোনো অর্ডার সম্পন্ন করা হয়নি' : 'No orders placed yet'}
				</h3>
				<p class="text-xs text-slate-400 max-w-xs mx-auto">
					{isBn ? 'আপনার পছন্দের খাবার বেছে নিয়ে অর্ডার শুরু করুন এবং ইনস্ট্যান্ট ট্র্যাকিং উপভোগ করুন।' : 'Discover your favorite restaurants and enjoy instant real-time delivery tracking.'}
				</p>
				<a href="/">
					<Button class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-10 px-5 mt-2 cursor-pointer shadow-xs">
						{isBn ? 'খাবার ব্রাউজ করুন' : 'Browse Food'}
					</Button>
				</a>
			</div>
		{:else}
			<div class="space-y-4">
				{#each orders as ord}
					<div class="p-4 sm:p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 hover:border-[#00EB79]/40 transition-all space-y-3.5">
						
						<!-- Top Order Details Header -->
						<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 pb-2.5 border-b border-slate-200/60 dark:border-slate-700">
							<div class="flex items-center gap-2.5 flex-wrap">
								<div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-[#00EB79] flex items-center justify-center shrink-0">
									<Package class="w-4 h-4" />
								</div>
								<div>
									<div class="flex items-center gap-2">
										<span class="font-black text-sm text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
										<span class="px-2 py-0.5 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-100 text-emerald-800' : 'bg-blue-100 text-blue-800'}">
											{ord.status === 'DELIVERED' ? (isBn ? 'ডেলিভারি সম্পন্ন' : 'Delivered') : ord.status}
										</span>
									</div>
									<div class="text-[11px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
										{formatDate(ord.created_at, isBn)} • {ord.delivery_address || (isBn ? 'ধানমন্ডি, ঢাকা' : 'Dhaka, Bangladesh')}
									</div>
								</div>
							</div>

							<div class="flex items-baseline justify-between sm:block sm:text-right">
								<span class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(ord.grand_total, isBn)}</span>
								<span class="text-[11px] font-semibold text-slate-500 block">({ord.payment_method})</span>
							</div>
						</div>

						<!-- Items Breakdown -->
						<div class="space-y-1.5 text-xs text-slate-700 dark:text-slate-300">
							{#if ord.items && ord.items.length > 0}
								{#each ord.items as itm}
									<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
										<span class="font-medium text-slate-800 dark:text-slate-200">{itm.item_name} × {toBengaliNum(itm.quantity, isBn)}</span>
										<span class="font-mono text-slate-900 dark:text-white font-bold">৳{toBengaliNum(itm.unit_price * itm.quantity, isBn)}</span>
									</div>
								{/each}
							{:else}
								<div class="text-slate-400">{isBn ? 'খাবার ও সুপার-অ্যাপ আইটেম' : 'Food & grocery item'}</div>
							{/if}
						</div>

						<!-- 1-Click Reorder & Track Actions -->
						<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex flex-wrap items-center justify-between gap-3">
							<div class="flex items-center gap-3 text-[11px] text-slate-500 font-mono">
								{#if ord.delivery_otp}
									<span>{isBn ? 'ডেলিভারি OTP' : 'Delivery OTP'}: <strong class="text-[#00EB79]">{ord.delivery_otp}</strong></span>
								{/if}
								{#if ord.handover_pin}
									<span>{isBn ? 'হ্যান্ডওভার PIN' : 'Handover PIN'}: <strong class="text-slate-800 dark:text-slate-200">{ord.handover_pin}</strong></span>
								{/if}
							</div>

							<div class="flex items-center gap-2 w-full sm:w-auto">
								<a href={`/orders/track/${ord.id}`} class="flex-1 sm:flex-none">
									<Button variant="outline" size="sm" class="w-full text-xs h-9 px-3 rounded-xl gap-1 border-slate-200 dark:border-slate-700 cursor-pointer">
										<ExternalLink class="w-3.5 h-3.5" />
										<span>{isBn ? 'ট্র্যাক করুন' : 'Track Order'}</span>
									</Button>
								</a>

								<Button
									size="sm"
									class="flex-1 sm:flex-none bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs h-9 px-4 rounded-xl gap-1.5 shadow-2xs cursor-pointer"
									onclick={() => handleReorder(ord)}
								>
									<RotateCcw class="w-3.5 h-3.5" />
									<span>{isBn ? '১-ক্লিকে রিঅর্ডার' : '1-Click Reorder'}</span>
								</Button>
							</div>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
{/if}
