<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { CheckCircle2, Star } from "lucide-svelte";
  import { formatBDT } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";

  interface Props {
    completedToRate: RideTrip | null;
    selectedRating: number;
    submitRating: (...args: any[]) => any;
    submittingRating: boolean;
  }

  let {
    completedToRate = $bindable(),
    selectedRating = $bindable(),
    submitRating,
    submittingRating,
  }: Props = $props();
</script>

		<!-- Post-trip 5-Star Rating Card -->
		{#if completedToRate}
			<Card class="rounded-3xl border-emerald-500/40 bg-emerald-50/50 shadow-lg">
				<CardContent class="p-6 flex flex-col md:flex-row items-center justify-between gap-4">
					<div class="space-y-1 text-center md:text-left">
						<div class="inline-flex items-center gap-1.5 text-emerald-600 dark:text-[#00EB79] text-xs font-black">
							<CheckCircle2 class="w-4 h-4" /> যাত্রা সম্পন্ন হয়েছে ({formatBDT(completedToRate.total_fare)})
						</div>
						<h3 class="text-lg font-black text-slate-900 dark:text-white">
							{completedToRate.driver?.user?.full_name || 'আপনার ড্রাইভার'}-এর সাথে যাত্রা কেমন ছিল?
						</h3>
						<p class="text-xs text-slate-500">
							{completedToRate.pickup_address} → {completedToRate.dropoff_address}
						</p>
					</div>
					<div class="flex items-center gap-3 flex-wrap justify-center">
						<div class="flex items-center gap-1">
							{#each [1, 2, 3, 4, 5] as star}
								<button
									type="button"
									onclick={() => (selectedRating = star)}
									class="p-1.5 cursor-pointer transition-transform hover:scale-110"
									aria-label="{star} star"
								>
									<Star
										class="w-6 h-6 {star <= selectedRating
											? 'fill-amber-400 text-amber-400'
											: 'text-slate-300 dark:text-white/25'}"
									/>
								</button>
							{/each}
						</div>
						<Button
							onclick={() => completedToRate && submitRating(completedToRate.id)}
							disabled={submittingRating}
							class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs cursor-pointer"
						>
							{submittingRating ? 'সাবমিট হচ্ছে...' : 'রেটিং সাবমিট করুন'}
						</Button>
						<button
							type="button"
							onclick={() => (completedToRate = null)}
							class="text-xs text-slate-400 hover:text-slate-600 cursor-pointer"
						>
							পরে
						</button>
					</div>
				</CardContent>
			</Card>
		{/if}
