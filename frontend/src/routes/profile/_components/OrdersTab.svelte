<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Car, ExternalLink, Package, RotateCcw, Receipt, Star } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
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

  // ── Rate this order (store + rider, with a comment) ──────────────
  let ratingModalOrder = $state<CustomerOrder | null>(null);
  let storeRating = $state(5);
  let riderRating = $state(5);
  let reviewComment = $state('');
  let isSubmittingReview = $state(false);
  let showReviewThanks = $state(false);

  function openRatingModal(ord: CustomerOrder) {
    ratingModalOrder = ord;
    storeRating = 5;
    riderRating = 5;
    reviewComment = '';
  }

  async function submitOrderReview() {
    if (!ratingModalOrder) return;
    try {
      isSubmittingReview = true;
      const res = await api.post<{ id: string }>('/reviews', {
        order_id: ratingModalOrder.id,
        merchant_id: ratingModalOrder.merchant_id || undefined,
        store_rating: storeRating,
        rider_rating: ratingModalOrder.driver_id ? riderRating : undefined,
        comment: reviewComment.trim() || undefined
      });
      if (res.success) {
        ratingModalOrder.rating_customer = storeRating;
        ratingModalOrder = null;
        reviewComment = '';
        showReviewThanks = true;
      } else {
        toast.error(res.error || (isBn ? 'রিভিউ জমা দেওয়া যায়নি' : 'Failed to submit review'));
      }
    } catch (err: any) {
      toast.error(err?.message || (isBn ? 'নেটওয়ার্ক সমস্যা, আবার চেষ্টা করুন' : 'Network error, please try again'));
    } finally {
      isSubmittingReview = false;
    }
  }
</script>

<!-- ================================================ -->
<!-- TAB 1: ORDERS & 1-CLICK REORDER                  -->
<!-- ================================================ -->
{#if activeTab === 'orders'}
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{t('my_orders_reorder')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('all_your_previous_food_mart_orders_reorder_your_fa')}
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
						<span>{t('ride_history_163')}</span>
					</button>
				{/if}
				<a
					href="/dine-in"
					class="inline-flex items-center gap-1.5 px-3 py-1 rounded-xl text-xs font-bold text-slate-600 dark:text-slate-300 bg-slate-100 dark:bg-slate-800 hover:bg-[#00EB79]/15 hover:text-[#00EB79] transition-all"
				>
					<span>{isBn ? 'টেবিল বুকিং' : 'Table Bookings'}</span>
				</a>
				<Badge variant="outline" class="border-[#00EB79]/30 bg-[#00EB79]/10 text-[#00EB79] text-xs font-bold px-2.5 py-1">
					{toBengaliNum(orders.length, isBn)} {t('orders_count_badge')}
				</Badge>
			</div>
		</div>

		{#if orders.length === 0}
			<div class="py-14 text-center space-y-3">
				<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
					<Package class="w-6 h-6" />
				</div>
				<h3 class="text-sm font-bold text-slate-700 dark:text-slate-300">
					{t('no_orders_placed_yet')}
				</h3>
				<p class="text-xs text-slate-400 max-w-xs mx-auto">
					{t('discover_your_favorite_restaurants_and_enjoy_insta')}
				</p>
				<a href="/">
					<Button class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-10 px-5 mt-2 cursor-pointer shadow-xs">
						{t('browse_food')}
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
									<div class="flex items-center gap-2 flex-wrap">
										<span class="font-black text-sm text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
										<span class="px-2 py-0.5 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-100 text-emerald-800' : 'bg-blue-100 text-blue-800'}">
											{ord.status === 'DELIVERED' ? (t('delivered')) : ord.status}
										</span>
										<span class="text-[10px] font-mono text-slate-500 bg-slate-100 dark:bg-slate-700/60 px-1.5 py-0.5 rounded font-semibold">
											{ord.invoice_number || `INV-KZ-${ord.order_number}`}
										</span>
									</div>
									<div class="text-[11px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
										{formatDate(ord.created_at, isBn)} • {ord.delivery_address || (t('dhaka_bangladesh'))}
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
								<div class="text-slate-400">{t('food_grocery_item')}</div>
							{/if}
						</div>

						<!-- 1-Click Reorder & Track Actions -->
						<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex flex-wrap items-center justify-between gap-3">
							<div class="flex items-center gap-3 text-[11px] text-slate-500 font-mono">
								{#if ord.delivery_otp}
									<span>{t('delivery_otp')}: <strong class="text-[#00EB79]">{ord.delivery_otp}</strong></span>
								{/if}
								{#if ord.handover_pin}
									<span>{t('handover_pin')}: <strong class="text-slate-800 dark:text-slate-200">{ord.handover_pin}</strong></span>
								{/if}
							</div>

							<div class="flex items-center gap-2 w-full sm:w-auto flex-wrap">
								<a href={`/orders/track/${ord.id}`} class="flex-1 sm:flex-none">
									<Button variant="outline" size="sm" class="w-full text-xs h-9 px-3 rounded-xl gap-1 border-slate-200 dark:border-slate-700 cursor-pointer">
										<ExternalLink class="w-3.5 h-3.5" />
										<span>{t('track_order')}</span>
									</Button>
								</a>

								<a href={`/orders/${ord.id}/invoice`} target="_blank" rel="noopener noreferrer" class="flex-1 sm:flex-none">
									<Button variant="outline" size="sm" class="w-full text-xs h-9 px-3 rounded-xl gap-1 border-slate-200 dark:border-slate-700 hover:border-emerald-400 hover:text-emerald-700 dark:hover:text-emerald-400 cursor-pointer">
										<Receipt class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
										<span>{isBn ? 'ইনভয়েস' : 'Invoice'}</span>
									</Button>
								</a>

								<Button
									size="sm"
									class="flex-1 sm:flex-none bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs h-9 px-4 rounded-xl gap-1.5 shadow-2xs cursor-pointer"
									onclick={() => handleReorder(ord)}
								>
									<RotateCcw class="w-3.5 h-3.5" />
									<span>{t('1click_reorder')}</span>
								</Button>

								{#if ord.status === 'DELIVERED'}
									{#if ord.rating_customer}
										<span class="flex items-center gap-1 text-[11px] font-bold text-amber-600 px-2">
											<Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
											{isBn ? 'রেটেড' : 'Rated'} {toBengaliNum(ord.rating_customer, isBn)}
										</span>
									{:else}
										<Button
											variant="outline"
											size="sm"
											class="flex-1 sm:flex-none text-xs h-9 px-3 rounded-xl gap-1 border-amber-300 text-amber-700 hover:bg-amber-50 cursor-pointer"
											onclick={() => openRatingModal(ord)}
										>
											<Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
											<span>{isBn ? 'রেটিং দিন' : 'Rate'}</span>
										</Button>
									{/if}
								{/if}
							</div>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
{/if}

<!-- Rate this order modal: store rating + rider rating (if any) + comment -->
{#if ratingModalOrder}
	<div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 max-w-sm w-full border border-slate-200 dark:border-slate-800 shadow-xl space-y-4">
			<div class="text-center space-y-1">
				<h3 class="text-base font-black text-slate-900 dark:text-white">
					{isBn ? 'অর্ডার রেট করুন' : 'Rate this order'}
				</h3>
				<p class="text-xs text-slate-400 font-mono">{ratingModalOrder.order_number}</p>
			</div>

			<div class="space-y-1.5">
				<div class="text-xs font-bold text-slate-700 dark:text-slate-300 text-center">
					{isBn ? 'রেস্টুরেন্ট/স্টোর' : 'Restaurant/Store'}{ratingModalOrder.merchant?.business_name ? ` — ${ratingModalOrder.merchant.business_name}` : ''}
				</div>
				<div class="flex items-center justify-center gap-2 py-1">
					{#each [1, 2, 3, 4, 5] as star}
						<button type="button" onclick={() => (storeRating = star)} class="p-1 hover:scale-125 transition-transform cursor-pointer">
							<Star class="w-7 h-7 {star <= storeRating ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}" />
						</button>
					{/each}
				</div>
			</div>

			{#if ratingModalOrder.driver_id}
				<div class="space-y-1.5">
					<div class="text-xs font-bold text-slate-700 dark:text-slate-300 text-center">
						{isBn ? 'ডেলিভারি রাইডার' : 'Delivery Rider'}
					</div>
					<div class="flex items-center justify-center gap-2 py-1">
						{#each [1, 2, 3, 4, 5] as star}
							<button type="button" onclick={() => (riderRating = star)} class="p-1 hover:scale-125 transition-transform cursor-pointer">
								<Star class="w-7 h-7 {star <= riderRating ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}" />
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<textarea
				bind:value={reviewComment}
				maxlength={500}
				rows={3}
				placeholder={isBn ? 'আপনার অভিজ্ঞতা লিখুন (ঐচ্ছিক)...' : 'Write about your experience (optional)...'}
				class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 text-xs text-slate-800 dark:text-slate-100 placeholder:text-slate-400 resize-none focus:outline-none focus:ring-2 focus:ring-[#00EB79]/40"
			></textarea>

			<div class="flex items-center gap-2 pt-1">
				<Button
					variant="outline"
					class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200"
					onclick={() => (ratingModalOrder = null)}
					disabled={isSubmittingReview}
				>
					{t('cancel')}
				</Button>
				<Button
					class="flex-1 rounded-xl text-xs font-bold h-10 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D]"
					onclick={submitOrderReview}
					disabled={isSubmittingReview}
				>
					{isSubmittingReview ? t('submitting') : t('submit')}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- Thank-you confirmation popup -->
{#if showReviewThanks}
	<div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 max-w-xs w-full border border-slate-200 dark:border-slate-800 shadow-xl text-center space-y-3">
			<div class="w-12 h-12 rounded-full bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center mx-auto">
				<Star class="w-6 h-6 fill-current" />
			</div>
			<h3 class="text-sm font-black text-slate-900 dark:text-white">
				{isBn ? 'ধন্যবাদ!' : 'Thank you!'}
			</h3>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				{isBn ? 'আপনার রিভিউ সফলভাবে জমা হয়েছে।' : 'Your review has been submitted successfully.'}
			</p>
			<Button
				class="w-full rounded-xl text-xs font-bold h-10 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D]"
				onclick={() => (showReviewThanks = false)}
			>
				{t('ok')}
			</Button>
		</div>
	</div>
{/if}
