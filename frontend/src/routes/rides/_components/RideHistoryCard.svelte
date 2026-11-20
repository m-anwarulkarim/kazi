<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { History, Star } from "lucide-svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { formatBDT } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";

  interface Props {
    completedToRate: RideTrip | null;
    isBn: any;
    paymentMethodLabel: (...args: any[]) => any;
    rideHistory: RideTrip[];
    showHistory: boolean;
    statusLabelBn: (...args: any[]) => any;
  }

  let {
    completedToRate = $bindable(),
    isBn,
    paymentMethodLabel,
    rideHistory,
    showHistory = $bindable(),
    statusLabelBn,
  }: Props = $props();
</script>

		<!-- Expandable Trip History -->
		{#if showHistory && auth.isLoggedIn}
			<Card class="rounded-3xl border-slate-200/80 dark:border-white/10">
				<CardHeader class="pb-3 flex flex-row items-center justify-between">
					<CardTitle class="text-base font-black flex items-center gap-2">
						<History class="w-4 h-4 text-[#00EB79]" />
						<span>{isBn ? 'সাম্প্রতিক রাইড হিস্ট্রি' : 'Recent Ride History'}</span>
					</CardTitle>
					<button
						type="button"
						onclick={() => (showHistory = false)}
						class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-white cursor-pointer"
					>
						{isBn ? 'বন্ধ করুন ✕' : 'Close ✕'}
					</button>
				</CardHeader>
				<CardContent>
					{#if rideHistory.length === 0}
						<p class="text-xs text-slate-500 dark:text-slate-400 text-center py-6">{isBn ? 'এখনো কোনো রাইড হিস্ট্রি নেই।' : 'No ride history found.'}</p>
					{:else}
						<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
							{#each rideHistory as trip}
								<div class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 flex items-center justify-between gap-3">
									<div class="min-w-0 space-y-1">
										<div class="flex items-center gap-2 flex-wrap">
											<Badge class="text-[10px] uppercase font-bold">{trip.vehicle_type}</Badge>
											<Badge
												class="text-[10px] font-bold {trip.status === 'completed'
													? 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30'
													: trip.status === 'cancelled'
														? 'bg-rose-50 dark:bg-rose-950/30 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-500/30'
														: 'bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30'}"
											>
												{statusLabelBn(trip.status)}
											</Badge>
											<span class="text-[10px] text-slate-500 dark:text-slate-400">
												{paymentMethodLabel(trip.payment_method)}
											</span>
										</div>
										<p class="text-xs font-bold text-slate-900 dark:text-white truncate">
											{trip.pickup_address || 'পিকআপ'} → {trip.dropoff_address || 'গন্তব্য'}
										</p>
										<p class="text-[11px] text-slate-500 dark:text-slate-400">
											{trip.driver?.user?.full_name ? `ড্রাইভার: ${trip.driver.user.full_name} · ` : ''}
											{new Date(trip.created_at).toLocaleString('bn-BD')}
										</p>
									</div>
									<div class="text-right shrink-0 space-y-1">
										<div class="text-sm font-black font-mono text-emerald-600 dark:text-[#00EB79]">{formatBDT(trip.total_fare)}</div>
										{#if trip.rating_by_rider}
											<div class="text-[11px] text-amber-500 font-bold flex items-center justify-end gap-0.5">
												<Star class="w-3 h-3 fill-amber-400" /> {trip.rating_by_rider}
											</div>
										{:else if trip.status === 'completed'}
											<button
												type="button"
												onclick={() => (completedToRate = trip)}
												class="text-[10px] font-bold text-emerald-600 dark:text-[#00EB79] hover:underline cursor-pointer"
											>
												{isBn ? 'রেটিং দিন' : 'Rate Ride'}
											</button>
										{/if}
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>
		{/if}
