<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { CheckCircle2, MessageSquare, Star } from "lucide-svelte";
  import { formatBDT } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";

  interface Props {
    completedToRate: RideTrip | null;
    selectedRating: number;
    reviewComment?: string;
    submitRating: (rideId: string, comment?: string) => any;
    submittingRating: boolean;
  }

  let {
    completedToRate = $bindable(),
    selectedRating = $bindable(),
    reviewComment = $bindable(''),
    submitRating,
    submittingRating,
  }: Props = $props();
</script>

		<!-- Post-trip 5-Star Rating & Review Feedback Card -->
		{#if completedToRate}
			<Card class="rounded-3xl border-emerald-500/40 bg-emerald-50/50 dark:bg-emerald-950/20 shadow-lg">
				<CardContent class="p-6 sm:p-7 space-y-4">
					<div class="space-y-1 text-center sm:text-left">
						<div class="inline-flex items-center gap-1.5 text-emerald-600 dark:text-[#00EB79] text-xs font-black">
							<CheckCircle2 class="w-4 h-4" /> যাত্রা সম্পন্ন হয়েছে ({formatBDT(completedToRate.total_fare)})
						</div>
						<h3 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white">
							{completedToRate.driver?.user?.full_name || 'আপনার ড্রাইভার'}-এর সাথে যাত্রা কেমন ছিল?
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{completedToRate.pickup_address} → {completedToRate.dropoff_address}
						</p>
					</div>

					<!-- Star Rating Selection -->
					<div class="flex items-center justify-center sm:justify-start gap-1 py-1">
						{#each [1, 2, 3, 4, 5] as star}
							<button
								type="button"
								onclick={() => (selectedRating = star)}
								class="p-2 cursor-pointer transition-transform hover:scale-125 active:scale-95"
								aria-label="{star} star"
							>
								<Star
									class="w-8 h-8 sm:w-9 sm:h-9 transition-colors {star <= selectedRating
										? 'fill-amber-400 text-amber-400 drop-shadow-xs'
										: 'text-slate-300 dark:text-white/20'}"
								/>
							</button>
						{/each}
						<span class="ml-2 font-black text-sm text-amber-500">
							{selectedRating === 5 ? 'চমৎকার! (5/5)' : selectedRating === 4 ? 'ভালো (4/5)' : selectedRating === 3 ? 'মোটামুটি (3/5)' : selectedRating === 2 ? 'সন্তোষজনক নয় (2/5)' : 'খারাপ (1/5)'}
						</span>
					</div>

					<!-- Written Review Input Box -->
					<div class="space-y-1.5">
						<label for="ride-review-text" class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
							<MessageSquare class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79]" />
							<span>আপনার অভিজ্ঞতা ও মতামত লিখুন (ঐচ্ছিক):</span>
						</label>
						<textarea
							id="ride-review-text"
							bind:value={reviewComment}
							rows={3}
							placeholder="ড্রাইভারের ব্যবহার, ড্রাইভিং মান বা কোনো পরামর্শ থাকলে এখানে লিখুন..."
							class="w-full p-3 rounded-2xl bg-white dark:bg-[#071913] border border-slate-200 dark:border-white/10 focus:border-[#00EB79] dark:focus:border-[#00EB79] outline-none text-xs text-slate-900 dark:text-white placeholder:text-slate-400 resize-none transition-colors"
						></textarea>
					</div>

					<!-- Action Buttons -->
					<div class="flex items-center justify-between gap-3 pt-1">
						<button
							type="button"
							onclick={() => (completedToRate = null)}
							class="text-xs text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer font-semibold px-2 py-1"
						>
							পরে দেব
						</button>
						<Button
							onclick={() => completedToRate && submitRating(completedToRate.id, reviewComment)}
							disabled={submittingRating}
							class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-xs h-10 px-6 cursor-pointer shadow-sm"
						>
							{submittingRating ? 'সাবমিট হচ্ছে...' : 'মতামত ও রেটিং সাবমিট করুন'}
						</Button>
					</div>
				</CardContent>
			</Card>
		{/if}
