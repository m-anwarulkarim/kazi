<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { ArrowRight, ChevronDown, ChevronUp, Loader2, MapPin, Package, Search, Handshake, Radio, ShieldAlert, Sparkles, Phone, AlertTriangle } from "lucide-svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { formatNumber, formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { notificationSound } from "$lib/utils/notification-sound";
  import type { Order, EarningsSummary } from "../_lib/types";
  import { jobEta } from "../_lib/rider-format";
  import { formatDistanceLabel } from "$lib/utils/delivery-eta";
  import { getVerticalConfig } from "../_lib/vertical-delivery";
  import AcceptHandoverModal from "./AcceptHandoverModal.svelte";

  interface Props {
    acceptOrder: (...args: any[]) => any;
    acceptingOrderId: string | null;
    availableOrders: Order[];
    earnings: EarningsSummary | null;
    expandedNearbyId: string | null;
    filteredAvailableOrders: any;
    isOnline: boolean;
    jobTab: 'food' | 'parcel';
    loading: boolean;
    nearbyCodCount: any;
    nearbyFilterType: 'all' | 'cod' | 'short';
    nearbySearchQuery: string;
    nearbyShortCount: any;
    parcelCounts: any;
  }

  let {
    acceptOrder,
    acceptingOrderId,
    availableOrders,
    earnings,
    expandedNearbyId = $bindable(),
    filteredAvailableOrders,
    isOnline,
    jobTab = $bindable(),
    loading,
    nearbyCodCount,
    nearbyFilterType = $bindable(),
    nearbySearchQuery = $bindable(),
    nearbyShortCount,
    parcelCounts,
  }: Props = $props();

  let activeRescueHandovers = $state<any[]>([]);
  let showAcceptModal = $state(false);
  let initialAcceptPin = $state("");
  let initialAcceptHandoverId = $state("");
  let acceptCoords = $state<{ lat: number; lng: number } | null>(null);
  let rescueTimer: ReturnType<typeof setInterval> | null = null;
  let previousRescueCount = 0;

  async function loadRescues() {
    if (!isOnline) {
      activeRescueHandovers = [];
      previousRescueCount = 0;
      return;
    }
    try {
      const res = await api.get<any[]>("/logistics/drivers/emergency/rescues/available");
      if (res.success && Array.isArray(res.data)) {
        if (res.data.length > previousRescueCount) {
          notificationSound.playUrgentAlert();
          if (typeof navigator !== "undefined" && navigator.vibrate) {
            navigator.vibrate([300, 150, 300]);
          }
        }
        previousRescueCount = res.data.length;
        activeRescueHandovers = res.data;
      } else {
        previousRescueCount = 0;
        activeRescueHandovers = [];
      }
    } catch {
      activeRescueHandovers = [];
    }
  }

  onMount(() => {
    loadRescues();
    rescueTimer = setInterval(loadRescues, 12000);
  });

  onDestroy(() => {
    if (rescueTimer) clearInterval(rescueTimer);
  });
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 4. AVAILABLE ORDERS MARKETPLACE                                 -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	{#if isOnline}
		<div class="space-y-4">
			<!-- Emergency Colleague Rescue Banner -->
			{#if activeRescueHandovers.length > 0}
				<div class="p-4 rounded-2xl bg-gradient-to-r from-rose-500/10 via-amber-500/10 to-rose-500/10 border-2 border-rose-400 dark:border-rose-600 space-y-3 shadow-md animate-in fade-in duration-200">
					<div class="flex items-center justify-between gap-3">
						<div class="flex items-center gap-3">
							<div class="w-10 h-10 rounded-2xl bg-rose-500 text-white flex items-center justify-center shrink-0 shadow-md shadow-rose-500/25 animate-pulse">
								<ShieldAlert class="w-5 h-5" />
							</div>
							<div>
								<div class="flex items-center gap-2">
									<h3 class="text-xs sm:text-sm font-black text-rose-950 dark:text-rose-100 uppercase tracking-wider inline-flex items-center gap-1.5">
										<AlertTriangle class="w-4 h-4 text-rose-600 dark:text-rose-400 shrink-0" />
										<span>{t('ui_emergency_colleague_rescue')}</span>
									</h3>
									<span class="px-2 py-0.5 rounded-full text-[10px] bg-rose-600 text-white font-black animate-pulse">
										{activeRescueHandovers.length} {t('ui_nearby')}
									</span>
								</div>
								<p class="text-[11px] text-muted-foreground dark:text-muted-foreground/70 mt-0.5">
									{t('ui_a_colleague_is_unwell_or_had_an_accident_a')}
								</p>
							</div>
						</div>
					</div>

					<div class="grid grid-cols-1 md:grid-cols-2 gap-3 pt-1">
						{#each activeRescueHandovers as rescue}
							<div class="p-3.5 rounded-2xl bg-background border border-rose-200 dark:border-rose-900/60 shadow-xs flex flex-col justify-between gap-2.5">
								<div class="space-y-1.5">
									<div class="flex items-center justify-between gap-2">
										<Badge class="bg-rose-100 text-rose-800 dark:bg-rose-900/50 dark:text-rose-300 text-[10px] font-black uppercase">
											# {rescue.order_number}
										</Badge>
										<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full">
											<Sparkles class="w-3 h-3" />
											<span>{t('ui_lbl_20_rescue_bonus')}</span>
										</span>
									</div>
									<div class="text-xs font-bold text-foreground dark:text-white flex items-center gap-1.5">
										<span>{rescue.from_driver_name}</span>
										{#if rescue.from_driver_phone}
											<a href={`tel:${rescue.from_driver_phone}`} class="text-[11px] text-indigo-600 hover:underline flex items-center gap-0.5">
												<Phone class="w-2.5 h-2.5" /> {rescue.from_driver_phone}
											</a>
										{/if}
									</div>
									<div class="text-[11px] text-muted-foreground dark:text-muted-foreground flex items-center gap-1 min-w-0">
										<MapPin class="w-3 h-3 text-rose-500 shrink-0" />
										<span class="truncate">{rescue.merchant_name}</span>
										<ArrowRight class="w-3 h-3 text-muted-foreground shrink-0" />
										<span class="truncate">{rescue.customer_address}</span>
									</div>
									<div class="text-[10px] text-amber-700 dark:text-amber-400 font-medium">
										{`Distance: ~${formatDistanceLabel(rescue.distance_km)} | Reason: ${rescue.reason === 'sudden_illness' ? 'Sudden Illness' : rescue.reason === 'accident' ? 'Accident' : rescue.reason === 'vehicle_breakdown' ? 'Vehicle Breakdown' : rescue.reason}`}
									</div>
								</div>
								<Button
									size="sm"
									class="w-full h-9 rounded-xl bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-700 hover:to-teal-700 text-white font-bold text-xs gap-1.5 shadow-xs cursor-pointer"
									onclick={() => {
										initialAcceptHandoverId = rescue.handover_id;
										initialAcceptPin = "";
										acceptCoords = (rescue.latitude && rescue.longitude) ? { lat: rescue.latitude, lng: rescue.longitude } : null;
										showAcceptModal = true;
									}}
								>
									<Handshake class="w-3.5 h-3.5" />
									<span>{t('ui_accept_handover')}</span>
								</Button>
							</div>
						{/each}
					</div>
				</div>
			{/if}

			<!-- Available Parcels Notice Banner when on Food Tab -->
			{#if parcelCounts.available > 0}
				<div class="p-4 rounded-2xl bg-amber-50 border border-amber-300 flex items-center justify-between gap-3 shadow-xs">
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0">
							<Package class="w-5 h-5" />
						</div>
						<div>
							<p class="text-xs font-black text-amber-950">
								{t('ui_nearby_on_demand_parcel_pickups_available', { p0: parcelCounts.available })}
							</p>
							<p class="text-[11px] text-amber-700 mt-0.5">
								{t('pick_up_and_deliver_parcels_to_increase_your_daily')}
							</p>
						</div>
					</div>
					<button
						type="button"
						onclick={() => (jobTab = 'parcel')}
						class="px-3.5 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold shrink-0 cursor-pointer shadow-xs transition-colors"
					>
						{t('accept_parcels')}
					</button>
				</div>
			{/if}

			<!-- Section Header & Filter Toolbar (seedbd Line-Table Style) -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div class="flex items-center gap-2">
					<h2 class="text-sm font-black text-foreground dark:text-white flex items-center gap-2">
						<Package class="w-4 h-4 text-primary" />
						<span>{t('nearby_delivery_opportunities')}</span>
						{#if availableOrders.length > 0}
							<Badge class="bg-primary/10 text-primary border-primary/20 text-[10px] font-bold">
								{formatNumber(availableOrders.length)}
							</Badge>
						{/if}
					</h2>
					<span class="text-[11px] text-muted-foreground">({t('within_radius', { radius: formatNumber(10) })})</span>
				</div>

				<div class="flex items-center gap-2 flex-wrap">
					<!-- Accept Handover Button -->
					<Button
						variant="outline"
						size="sm"
						onclick={() => {
							initialAcceptPin = "";
							initialAcceptHandoverId = "";
							showAcceptModal = true;
						}}
						class="h-8.5 px-3 rounded-xl border-emerald-500/30 bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 text-xs font-bold gap-1.5 shadow-2xs hover:bg-emerald-100 transition-colors cursor-pointer"
					>
						<Handshake class="w-3.5 h-3.5 text-emerald-600" />
						<span>{t('ui_take_handover')}</span>
					</Button>

					<!-- Search Box -->
					<div class="relative w-full sm:w-56">
						<Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
						<input
							bind:value={nearbySearchQuery}
							placeholder={t('search_order_store_area')}
							class="w-full h-8.5 pl-8 pr-2.5 text-xs rounded-xl border border-border dark:border-white/10 bg-background dark:bg-background/5 text-foreground dark:text-white placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-primary"
						/>
					</div>

					<!-- Filter Pills with Live Badges (seedbd style) -->
					<div class="flex items-center gap-1 bg-muted dark:bg-background/5 p-1 rounded-xl text-xs font-semibold">
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'all')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'all'
								? 'bg-background dark:bg-[#071912] text-foreground dark:text-white font-bold shadow-2xs'
								: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
						>
							<span>{t('ref_tab_all')}</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'all' ? 'bg-primary/10 text-primary' : 'bg-slate-200/70 dark:bg-background/10 text-muted-foreground'}">
								{formatNumber(availableOrders.length)}
							</span>
						</button>
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'short')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'short'
								? 'bg-background dark:bg-[#071912] text-foreground dark:text-white font-bold shadow-2xs'
								: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
						>
							<span>{formatDistanceLabel(3)}</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'short' ? 'bg-primary/10 text-primary' : 'bg-slate-200/70 dark:bg-background/10 text-muted-foreground'}">
								{formatNumber(nearbyShortCount)}
							</span>
						</button>
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'cod')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'cod'
								? 'bg-background dark:bg-[#071912] text-foreground dark:text-white font-bold shadow-2xs'
								: 'text-muted-foreground hover:text-foreground dark:hover:text-white'}"
						>
							<span>COD</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'cod' ? 'bg-orange-500/10 text-orange-600' : 'bg-slate-200/70 dark:bg-background/10 text-muted-foreground'}">
								{formatNumber(nearbyCodCount)}
							</span>
						</button>
					</div>
				</div>
			</div>

			{#if availableOrders.length === 0}
				<div class="p-8 rounded-2xl bg-background dark:bg-background/5 border border-border dark:border-white/10 text-center shadow-xs">
					<Package class="w-8 h-8 text-muted-foreground/70 dark:text-muted-foreground mx-auto mb-2" />
					<p class="text-xs font-semibold text-muted-foreground dark:text-muted-foreground">{t('no_pending_orders_nearby')}</p>
					<p class="text-[11px] text-muted-foreground dark:text-muted-foreground mt-1">{t('new_orders_auto_show')}</p>
				</div>
			{:else if filteredAvailableOrders.length === 0}
				<div class="p-8 rounded-2xl bg-background dark:bg-background/5 border border-border dark:border-white/10 text-center shadow-xs">
					<Search class="w-6 h-6 text-muted-foreground/70 dark:text-muted-foreground mx-auto mb-1.5" />
					<p class="text-xs font-semibold text-muted-foreground dark:text-muted-foreground/70">
						{t('no_available_orders_match_your_filter')}
					</p>
				</div>
			{:else}
				<!-- SEEDBD LINE-BY-LINE TABLE CONTAINER -->
				<div class="rounded-2xl border border-border dark:border-white/10 bg-background dark:bg-background/5 shadow-xs overflow-hidden">
					<!-- Desktop Table View (≥ md) -->
					<div class="hidden md:block overflow-x-auto">
						<table class="w-full text-left border-collapse text-xs">
							<thead class="bg-muted/90 dark:bg-background/5 border-b border-border dark:border-white/10 text-[11px] font-bold text-muted-foreground dark:text-muted-foreground uppercase tracking-wider">
								<tr>
									<th class="py-3 px-3.5 whitespace-nowrap">{t('order_id')}</th>
									<th class="py-3 px-3 whitespace-nowrap">{t('pickup_store')}</th>
									<th class="py-3 px-3 whitespace-nowrap">{t('dropoff_address')}</th>
									<th class="py-3 px-2.5 text-center whitespace-nowrap">{t('distance')}</th>
									<th class="py-3 px-3 whitespace-nowrap">{t('customer_bill')}</th>
									<th class="py-3 px-3 text-right whitespace-nowrap">{t('your_est_pay')}</th>
									<th class="py-3 px-3.5 text-right whitespace-nowrap">{t('admin_col_action')}</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-border dark:divide-white/5">
								{#each filteredAvailableOrders as job (job.id)}
									{@const jobTotal = job.grand_total ?? job.total_amount ?? 0}
									{@const jobFee = Math.max(job.delivery_fee ?? 0, 8000)}
									{@const isExpanded = expandedNearbyId === job.id}

									<tr class="hover:bg-muted/80 dark:hover:bg-background/5 transition-colors group">
										<!-- Col 1: Order # -->
										<td class="py-3 px-3.5 font-mono font-bold text-foreground dark:text-white whitespace-nowrap">
											<div class="flex items-center gap-1.5">
												<button
													type="button"
													onclick={() => (expandedNearbyId = isExpanded ? null : job.id)}
													class="text-muted-foreground hover:text-foreground dark:hover:text-white cursor-pointer"
													title={isExpanded ? 'Collapse' : 'View details'}
												>
													{#if isExpanded}
														<ChevronUp class="w-3.5 h-3.5" />
													{:else}
														<ChevronDown class="w-3.5 h-3.5" />
													{/if}
												</button>
												<span>#{job.order_number}</span>
											</div>
										</td>

										<!-- Col 2: Pickup Store -->
										<td class="py-3 px-3 min-w-[150px] max-w-[200px]">
											<div class="font-bold text-foreground truncate flex items-center gap-1">
												{#if getVerticalConfig(job).icon}
													{@const JobIcon = getVerticalConfig(job).icon}
													<JobIcon class="w-3 h-3 text-primary shrink-0" />
												{/if}
												<span class="truncate">{job.merchant?.business_name || 'Store'}</span>
											</div>
											{#if job.merchant?.full_address || job.merchant?.address}
												<div class="text-[11px] text-muted-foreground truncate mt-0.5">
													{job.merchant.full_address || job.merchant.address}
												</div>
											{/if}
										</td>

										<!-- Col 3: Dropoff Address -->
										<td class="py-3 px-3 min-w-[180px] max-w-[240px]">
											<div class="text-foreground dark:text-muted-foreground/70 truncate flex items-center gap-1">
												<MapPin class="w-3 h-3 text-emerald-500 shrink-0" />
												<span class="truncate">{job.delivery_address}</span>
											</div>
										</td>

										<!-- Col 4: Distance -->
										<td class="py-3 px-2.5 text-center whitespace-nowrap">
											{#if jobEta(job.distance_km)}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold text-muted-foreground dark:text-muted-foreground/70 bg-muted dark:bg-background/10 px-2 py-0.5 rounded-full">
													{jobEta(job.distance_km)?.dist}
													<span class="text-primary">· {formatNumber(jobEta(job.distance_km)?.mins ?? 0)} {t('min')}</span>
												</span>
											{:else}
												<span class="text-muted-foreground text-[10px]">—</span>
											{/if}
										</td>

										<!-- Col 5: Bill / Method -->
										<td class="py-3 px-3 font-mono text-foreground dark:text-muted-foreground/70 whitespace-nowrap">
											<div class="font-bold">{formatPrice(Math.round(jobTotal / 100))}</div>
											<div class="text-[10px]">
												{#if job.payment_method === 'cod'}
													<span class="text-orange-600 font-bold uppercase">{t('cod_tag')}</span>
												{:else}
													<span class="text-muted-foreground uppercase">{job.payment_method || 'Online'}</span>
												{/if}
											</div>
										</td>

										<!-- Col 6: Rider Pay -->
										<td class="py-3 px-3 text-right whitespace-nowrap font-mono">
											<div class="font-black text-emerald-600 dark:text-[#00EB79] text-sm">
												{formatPrice(Math.round(jobFee / 100))}
											</div>
											<div class="text-[10px] text-muted-foreground">
												{t('net_pay')}
											</div>
										</td>

										<!-- Col 7: Action -->
										<td class="py-3 px-3.5 text-right whitespace-nowrap">
											<Button
												size="sm"
												class="bg-primary hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-8 px-3 gap-1 shadow-xs shadow-primary/20 cursor-pointer"
												disabled={acceptingOrderId === job.id}
												onclick={() => acceptOrder(job.id)}
											>
												{#if acceptingOrderId === job.id}
													<Loader2 class="w-3.5 h-3.5 animate-spin" />
													<span>{t('loading')}</span>
												{:else}
													<span>{t('accept_job')}</span>
													<ArrowRight class="w-3 h-3" />
												{/if}
											</Button>
										</td>
									</tr>

									<!-- Optional Inline Details Expansion Row -->
									{#if isExpanded}
										<tr class="bg-muted/50 dark:bg-background/5 border-b border-border dark:border-white/5">
											<td colspan={7} class="p-3.5">
												<div class="text-xs grid grid-cols-1 sm:grid-cols-2 gap-3 bg-background dark:bg-[#071912] p-3 rounded-xl border border-border/60 dark:border-white/10">
													<div>
														<p class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider mb-1">
															{t('pickup_details')}
														</p>
														<p class="font-bold text-foreground dark:text-white">{job.merchant?.business_name}</p>
														<p class="text-muted-foreground text-[11px] mt-0.5">{job.merchant?.full_address || job.merchant?.address}</p>
													</div>
													<div>
														<p class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider mb-1">
															{t('dropoff_details')}
														</p>
														<p class="text-foreground">{job.delivery_address}</p>
														<p class="text-[10px] text-muted-foreground mt-1">
															Payment: <b class="text-foreground dark:text-white uppercase">{job.payment_method || 'Online'}</b> · Total Bill: {formatPrice(Math.round(jobTotal / 100))}
														</p>
													</div>
												</div>
											</td>
										</tr>
									{/if}
								{/each}
							</tbody>
						</table>
					</div>

					<!-- Mobile View (< md): High-Density Micro-Rows (seedbd style) -->
					<div class="md:hidden divide-y divide-border dark:divide-white/5">
						{#each filteredAvailableOrders as job (job.id)}
							{@const jobTotal = job.grand_total ?? job.total_amount ?? 0}
							{@const jobFee = Math.max(job.delivery_fee ?? 0, 8000)}

							<div class="p-3.5 flex items-center justify-between gap-3 hover:bg-muted/60 dark:hover:bg-background/5 transition-colors">
								<!-- Left: Store, Dropoff & Details -->
								<div class="min-w-0 flex-1 space-y-1">
									<div class="flex items-center gap-2 flex-wrap">
										<span class="font-mono text-xs font-bold text-foreground dark:text-white">#{job.order_number}</span>
										{#if job.merchant?.business_name}
											<span class="text-xs font-bold text-primary truncate max-w-[130px]">{job.merchant.business_name}</span>
										{/if}
										{#if jobEta(job.distance_km)}
											<span class="text-[10px] font-bold text-muted-foreground dark:text-muted-foreground/70 bg-muted dark:bg-background/10 px-1.5 py-0.2 rounded-md">
												{jobEta(job.distance_km)?.dist} · {formatNumber(jobEta(job.distance_km)?.mins ?? 0)} {t('min')}
											</span>
										{/if}
									</div>

									<p class="text-xs text-muted-foreground dark:text-muted-foreground/70 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 text-emerald-500 shrink-0" />
										<span class="truncate">{job.delivery_address}</span>
									</p>

									<div class="flex items-center gap-3 text-[11px] text-muted-foreground dark:text-muted-foreground pt-0.5">
										<span>Bill: {formatPrice(Math.round(jobTotal / 100))} {#if job.payment_method === 'cod'}<b class="text-orange-600">({t('cod_tag')})</b>{/if}</span>
										<span>•</span>
										<span>Earnings: <b class="text-emerald-600 dark:text-[#00EB79] font-mono text-xs">{formatPrice(Math.round(jobFee / 100))}</b></span>
									</div>
								</div>

								<!-- Right: Accept Button -->
								<div class="shrink-0">
									<Button
										size="sm"
										class="bg-primary hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-8 px-3 gap-1 shadow-xs cursor-pointer"
										disabled={acceptingOrderId === job.id}
										onclick={() => acceptOrder(job.id)}
									>
										{#if acceptingOrderId === job.id}
											<Loader2 class="w-3.5 h-3.5 animate-spin" />
										{:else}
											<span>{t('accept_job')}</span>
											<ArrowRight class="w-3 h-3" />
										{/if}
									</Button>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}

	<!-- Accept Handover Modal -->
	<AcceptHandoverModal
		isOpen={showAcceptModal}
		initialPin={initialAcceptPin}
		initialHandoverId={initialAcceptHandoverId}
		initialCoords={acceptCoords}
		onClose={() => (showAcceptModal = false)}
		onSuccess={() => {
			loadRescues();
			window.location.reload();
		}}
	/>
