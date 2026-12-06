<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { ArrowRight, ChevronDown, ChevronUp, Loader2, MapPin, Package, Search, UtensilsCrossed, Handshake, Radio, ShieldAlert, Sparkles, Phone, AlertTriangle } from "lucide-svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { formatNumber, formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { notificationSound } from "$lib/utils/notification-sound";
  import type { Order, EarningsSummary } from "../_lib/types";
  import { jobEta } from "../_lib/rider-format";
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
										<span>{i18n.isBangla ? 'সহকর্মী জরুরি উদ্ধার (Emergency Rescue)' : 'Emergency Colleague Rescue'}</span>
									</h3>
									<span class="px-2 py-0.5 rounded-full text-[10px] bg-rose-600 text-white font-black animate-pulse">
										{activeRescueHandovers.length} {i18n.isBangla ? 'টি রিকোয়েস্ট' : 'Nearby'}
									</span>
								</div>
								<p class="text-[11px] text-slate-600 dark:text-slate-300 mt-0.5">
									{i18n.isBangla ? 'সহকর্মী অসুস্থ বা সমস্যায় পড়েছেন। অর্ডারটি গ্রহণ করে সহায়তা করুন (+৳২০ রেসকিউ বোনাস পাবেন)' : 'A colleague is unwell or had an accident. Adopt order to assist (+৳20 Rescue Bonus)'}
								</p>
							</div>
						</div>
					</div>

					<div class="grid grid-cols-1 md:grid-cols-2 gap-3 pt-1">
						{#each activeRescueHandovers as rescue}
							<div class="p-3.5 rounded-2xl bg-white dark:bg-slate-900 border border-rose-200 dark:border-rose-900/60 shadow-xs flex flex-col justify-between gap-2.5">
								<div class="space-y-1.5">
									<div class="flex items-center justify-between gap-2">
										<Badge class="bg-rose-100 text-rose-800 dark:bg-rose-900/50 dark:text-rose-300 text-[10px] font-black uppercase">
											# {rescue.order_number}
										</Badge>
										<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-full">
											<Sparkles class="w-3 h-3" />
											<span>{i18n.isBangla ? "+৳২০ রেসকিউ বোনাস" : "+৳20 Rescue Bonus"}</span>
										</span>
									</div>
									<div class="text-xs font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
										<span>{rescue.from_driver_name}</span>
										{#if rescue.from_driver_phone}
											<a href={`tel:${rescue.from_driver_phone}`} class="text-[11px] text-indigo-600 hover:underline flex items-center gap-0.5">
												<Phone class="w-2.5 h-2.5" /> {rescue.from_driver_phone}
											</a>
										{/if}
									</div>
									<div class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 min-w-0">
										<MapPin class="w-3 h-3 text-rose-500 shrink-0" />
										<span class="truncate">{rescue.merchant_name}</span>
										<ArrowRight class="w-3 h-3 text-slate-400 shrink-0" />
										<span class="truncate">{rescue.customer_address}</span>
									</div>
									<div class="text-[10px] text-amber-700 dark:text-amber-400 font-medium">
										{i18n.isBangla
											? `দূরত্ব: প্রায় ${rescue.distance_km} কিমি | কারণ: ${rescue.reason === 'sudden_illness' ? 'অসুস্থতা' : rescue.reason === 'accident' ? 'দুর্ঘটনা' : rescue.reason === 'vehicle_breakdown' ? 'যানবাহন বিকল' : rescue.reason}`
											: `Distance: ~${rescue.distance_km} km | Reason: ${rescue.reason === 'sudden_illness' ? 'Sudden Illness' : rescue.reason === 'accident' ? 'Accident' : rescue.reason === 'vehicle_breakdown' ? 'Vehicle Breakdown' : rescue.reason}`}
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
									<span>{i18n.isBangla ? 'অর্ডারটি গ্রহণ করুন' : 'Accept Handover'}</span>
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
								{i18n.isBangla ? `কাছেই ${formatNumber(parcelCounts.available)}টি অন-ডিমান্ড পার্সেল পিকআপ রিকোয়েস্ট অপেক্ষা করছে!` : `${parcelCounts.available} nearby on-demand parcel pickups available!`}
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
					<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Package class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('nearby_delivery_opportunities')}</span>
						{#if availableOrders.length > 0}
							<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border-[#5B4DFF]/20 text-[10px] font-bold">
								{formatNumber(availableOrders.length)}
							</Badge>
						{/if}
					</h2>
					<span class="text-[11px] text-slate-400">({t('within_radius', { radius: formatNumber(10) })})</span>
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
						<span>{i18n.isBangla ? 'সহকর্মীর অর্ডার নিন' : 'Take Handover'}</span>
					</Button>

					<!-- Search Box -->
					<div class="relative w-full sm:w-56">
						<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
						<input
							bind:value={nearbySearchQuery}
							placeholder={t('search_order_store_area')}
							class="w-full h-8.5 pl-8 pr-2.5 text-xs rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/5 text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
						/>
					</div>

					<!-- Filter Pills with Live Badges (seedbd style) -->
					<div class="flex items-center gap-1 bg-slate-100 dark:bg-white/5 p-1 rounded-xl text-xs font-semibold">
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'all')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'all'
								? 'bg-white dark:bg-[#071912] text-slate-900 dark:text-white font-bold shadow-2xs'
								: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
						>
							<span>{t('ref_tab_all')}</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'all' ? 'bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'bg-slate-200/70 dark:bg-white/10 text-slate-500'}">
								{formatNumber(availableOrders.length)}
							</span>
						</button>
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'short')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'short'
								? 'bg-white dark:bg-[#071912] text-slate-900 dark:text-white font-bold shadow-2xs'
								: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
						>
							<span>{t('3km')}</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'short' ? 'bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'bg-slate-200/70 dark:bg-white/10 text-slate-500'}">
								{formatNumber(nearbyShortCount)}
							</span>
						</button>
						<button
							type="button"
							onclick={() => (nearbyFilterType = 'cod')}
							class="px-2.5 py-1 rounded-lg transition-all cursor-pointer flex items-center gap-1.5 {nearbyFilterType === 'cod'
								? 'bg-white dark:bg-[#071912] text-slate-900 dark:text-white font-bold shadow-2xs'
								: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
						>
							<span>COD</span>
							<span class="text-[10px] font-mono px-1 rounded-sm {nearbyFilterType === 'cod' ? 'bg-orange-500/10 text-orange-600' : 'bg-slate-200/70 dark:bg-white/10 text-slate-500'}">
								{formatNumber(nearbyCodCount)}
							</span>
						</button>
					</div>
				</div>
			</div>

			{#if availableOrders.length === 0}
				<div class="p-8 rounded-2xl bg-white dark:bg-white/5 border border-slate-200/80 dark:border-white/10 text-center shadow-xs">
					<Package class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto mb-2" />
					<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">{t('no_pending_orders_nearby')}</p>
					<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">{t('new_orders_auto_show')}</p>
				</div>
			{:else if filteredAvailableOrders.length === 0}
				<div class="p-8 rounded-2xl bg-white dark:bg-white/5 border border-slate-200/80 dark:border-white/10 text-center shadow-xs">
					<Search class="w-6 h-6 text-slate-300 dark:text-slate-600 mx-auto mb-1.5" />
					<p class="text-xs font-semibold text-slate-600 dark:text-slate-300">
						{t('no_available_orders_match_your_filter')}
					</p>
				</div>
			{:else}
				<!-- SEEDBD LINE-BY-LINE TABLE CONTAINER -->
				<div class="rounded-2xl border border-slate-200/80 dark:border-white/10 bg-white dark:bg-white/5 shadow-xs overflow-hidden">
					<!-- Desktop Table View (≥ md) -->
					<div class="hidden md:block overflow-x-auto">
						<table class="w-full text-left border-collapse text-xs">
							<thead class="bg-slate-50/90 dark:bg-white/5 border-b border-slate-200/70 dark:border-white/10 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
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
							<tbody class="divide-y divide-slate-100 dark:divide-white/5">
								{#each filteredAvailableOrders as job (job.id)}
									{@const jobTotal = job.grand_total ?? job.total_amount ?? 0}
									{@const jobFee = Math.max(job.delivery_fee ?? 0, 8000)}
									{@const isExpanded = expandedNearbyId === job.id}

									<tr class="hover:bg-slate-50/80 dark:hover:bg-white/5 transition-colors group">
										<!-- Col 1: Order # -->
										<td class="py-3 px-3.5 font-mono font-bold text-slate-900 dark:text-white whitespace-nowrap">
											<div class="flex items-center gap-1.5">
												<button
													type="button"
													onclick={() => (expandedNearbyId = isExpanded ? null : job.id)}
													class="text-slate-400 hover:text-slate-700 dark:hover:text-white cursor-pointer"
													title={isExpanded ? 'সংক্ষেপ করুন' : 'বিস্তারিত দেখুন'}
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
											<div class="font-bold text-slate-800 dark:text-slate-200 truncate flex items-center gap-1">
												<UtensilsCrossed class="w-3 h-3 text-[#5B4DFF] shrink-0" />
												<span class="truncate">{job.merchant?.business_name || 'স্টোর'}</span>
											</div>
											{#if job.merchant?.full_address || job.merchant?.address}
												<div class="text-[11px] text-slate-400 truncate mt-0.5">
													{job.merchant.full_address || job.merchant.address}
												</div>
											{/if}
										</td>

										<!-- Col 3: Dropoff Address -->
										<td class="py-3 px-3 min-w-[180px] max-w-[240px]">
											<div class="text-slate-700 dark:text-slate-300 truncate flex items-center gap-1">
												<MapPin class="w-3 h-3 text-emerald-500 shrink-0" />
												<span class="truncate">{job.delivery_address}</span>
											</div>
										</td>

										<!-- Col 4: Distance -->
										<td class="py-3 px-2.5 text-center whitespace-nowrap">
											{#if jobEta(job.distance_km)}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold text-slate-600 dark:text-slate-300 bg-slate-100 dark:bg-white/10 px-2 py-0.5 rounded-full">
													{jobEta(job.distance_km)?.dist}
													<span class="text-[#5B4DFF]">· {formatNumber(jobEta(job.distance_km)?.mins ?? 0)} {t('min')}</span>
												</span>
											{:else}
												<span class="text-slate-400 text-[10px]">—</span>
											{/if}
										</td>

										<!-- Col 5: Bill / Method -->
										<td class="py-3 px-3 font-mono text-slate-700 dark:text-slate-300 whitespace-nowrap">
											<div class="font-bold">{formatPrice(Math.round(jobTotal / 100))}</div>
											<div class="text-[10px]">
												{#if job.payment_method === 'cod'}
													<span class="text-orange-600 font-bold uppercase">{t('cod_tag')}</span>
												{:else}
													<span class="text-slate-400 uppercase">{job.payment_method || 'Online'}</span>
												{/if}
											</div>
										</td>

										<!-- Col 6: Rider Pay -->
										<td class="py-3 px-3 text-right whitespace-nowrap font-mono">
											<div class="font-black text-emerald-600 dark:text-[#00EB79] text-sm">
												{formatPrice(Math.round(jobFee / 100))}
											</div>
											<div class="text-[10px] text-slate-400">
												{t('net_pay')}
											</div>
										</td>

										<!-- Col 7: Action -->
										<td class="py-3 px-3.5 text-right whitespace-nowrap">
											<Button
												size="sm"
												class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-8 px-3 gap-1 shadow-xs shadow-[#5B4DFF]/20 cursor-pointer"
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
										<tr class="bg-slate-50/50 dark:bg-white/5 border-b border-slate-100 dark:border-white/5">
											<td colspan={7} class="p-3.5">
												<div class="text-xs grid grid-cols-1 sm:grid-cols-2 gap-3 bg-white dark:bg-[#071912] p-3 rounded-xl border border-slate-200/60 dark:border-white/10">
													<div>
														<p class="text-[10px] font-bold text-slate-400 uppercase tracking-wider mb-1">
															{t('pickup_details')}
														</p>
														<p class="font-bold text-slate-800 dark:text-white">{job.merchant?.business_name}</p>
														<p class="text-slate-500 text-[11px] mt-0.5">{job.merchant?.full_address || job.merchant?.address}</p>
													</div>
													<div>
														<p class="text-[10px] font-bold text-slate-400 uppercase tracking-wider mb-1">
															{t('dropoff_details')}
														</p>
														<p class="text-slate-700 dark:text-slate-200">{job.delivery_address}</p>
														<p class="text-[10px] text-slate-400 mt-1">
															পেমেন্ট: <b class="text-slate-700 dark:text-white uppercase">{job.payment_method || 'Online'}</b> · সর্বমোট বিল: {formatPrice(Math.round(jobTotal / 100))}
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
					<div class="md:hidden divide-y divide-slate-100 dark:divide-white/5">
						{#each filteredAvailableOrders as job (job.id)}
							{@const jobTotal = job.grand_total ?? job.total_amount ?? 0}
							{@const jobFee = Math.max(job.delivery_fee ?? 0, 8000)}

							<div class="p-3.5 flex items-center justify-between gap-3 hover:bg-slate-50/60 dark:hover:bg-white/5 transition-colors">
								<!-- Left: Store, Dropoff & Details -->
								<div class="min-w-0 flex-1 space-y-1">
									<div class="flex items-center gap-2 flex-wrap">
										<span class="font-mono text-xs font-bold text-slate-900 dark:text-white">#{job.order_number}</span>
										{#if job.merchant?.business_name}
											<span class="text-xs font-bold text-[#5B4DFF] truncate max-w-[130px]">{job.merchant.business_name}</span>
										{/if}
										{#if jobEta(job.distance_km)}
											<span class="text-[10px] font-bold text-slate-500 dark:text-slate-300 bg-slate-100 dark:bg-white/10 px-1.5 py-0.2 rounded-md">
												{jobEta(job.distance_km)?.dist} · {formatNumber(jobEta(job.distance_km)?.mins ?? 0)} {t('min')}
											</span>
										{/if}
									</div>

									<p class="text-xs text-slate-600 dark:text-slate-300 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 text-emerald-500 shrink-0" />
										<span class="truncate">{job.delivery_address}</span>
									</p>

									<div class="flex items-center gap-3 text-[11px] text-slate-500 dark:text-slate-400 pt-0.5">
										<span>বিল: {formatPrice(Math.round(jobTotal / 100))} {#if job.payment_method === 'cod'}<b class="text-orange-600">({t('cod_tag')})</b>{/if}</span>
										<span>•</span>
										<span>আয়: <b class="text-emerald-600 dark:text-[#00EB79] font-mono text-xs">{formatPrice(Math.round(jobFee / 100))}</b></span>
									</div>
								</div>

								<!-- Right: Accept Button -->
								<div class="shrink-0">
									<Button
										size="sm"
										class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-8 px-3 gap-1 shadow-xs cursor-pointer"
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
