<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Bike, Car, ChevronRight, History, MapPin, Navigation, RotateCcw, ShieldCheck, Star, User } from "lucide-svelte";
  import { i18n, t} from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { toBengaliNum } from "../_lib/profile-data";
  import { formatBDT } from "../../rides/_lib/ride-data";
  import type { FoodpandaTab, RideTrip } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    rides: RideTrip[];
    onRefreshRides?: () => Promise<void>;
  }

  let {
    activeTab,
    rides = [],
    onRefreshRides,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);

  let filterStatus = $state<'all' | 'completed' | 'cancelled' | 'active'>('all');
  let ratingModalTrip = $state<RideTrip | null>(null);
  let selectedRating = $state(5);
  let ratingComment = $state('');
  let isRatingSubmitting = $state(false);
  let showRatingThanks = $state(false);

  let filteredRides = $derived.by(() => {
    if (filterStatus === 'all') return rides;
    if (filterStatus === 'completed') return rides.filter(r => r.status === 'completed');
    if (filterStatus === 'cancelled') return rides.filter(r => r.status === 'cancelled');
    if (filterStatus === 'active') return rides.filter(r => !['completed', 'cancelled'].includes(r.status));
    return rides;
  });

  function statusLabel(status: string): string {
    switch (status) {
      case 'completed': return t('ref_tab_completed');
      case 'cancelled': return t('cancelled');
      case 'in_progress': return t('in_progress');
      case 'picked_up': return t('on_trip');
      case 'arrived': return t('driver_arrived');
      case 'accepted': return t('driver_assigned');
      case 'pending': return t('searching');
      default: return status;
    }
  }

  function vehicleLabel(type: string): string {
    const vt = (type || '').toLowerCase();
    if (vt.includes('bike')) return t('bike_express');
    if (vt.includes('comfort')) return t('comfort_ac');
    if (vt.includes('executive')) return t('executive');
    if (vt.includes('max')) return t('max_7seater');
    return type?.toUpperCase() || t('ride');
  }

  function vehicleIcon(type: string) {
    const t = (type || '').toLowerCase();
    if (t.includes('bike')) return Bike;
    return Car;
  }

  function paymentLabel(method?: string): string {
    const m = (method || 'cash').toLowerCase();
    if (m === 'wallet') return t('kazi_wallet');
    if (m === 'bkash') return t('pm_bkash');
    if (m === 'card') return t('pm_card');
    return t('cash_on_dropoff');
  }

  function formatTripDate(dateStr: string): string {
    if (!dateStr) return '';
    const d = new Date(dateStr);
    return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  }

  async function submitRating() {
    if (!ratingModalTrip) return;
    try {
      isRatingSubmitting = true;
      const res = await api.post(`/logistics/rides/${ratingModalTrip.id}/rate`, {
        rating: selectedRating,
        comment: ratingComment.trim() || undefined
      });
      if (res.success) {
        if (onRefreshRides) await onRefreshRides();
        ratingModalTrip = null;
        ratingComment = '';
        showRatingThanks = true;
      } else {
        toast.error(res.message || (t('failed_to_submit_rating')));
      }
    } catch {
      toast.error(t('network_error_submitting_rating'));
    } finally {
      isRatingSubmitting = false;
    }
  }
</script>

{#if activeTab === 'rides'}
  <div class="bg-white dark:bg-slate-900 rounded-3xl p-4 sm:p-6 lg:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
    
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
      <div>
        <h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
          <Car class="w-5 h-5 text-[#00EB79]" />
          <span>{t('my_rides_trip_history')}</span>
        </h2>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {t('all_your_past_bike_car_taxi_trips_rebook_your_freq')}
        </p>
      </div>

      <div class="flex items-center gap-2 self-start sm:self-center">
        <Badge variant="outline" class="border-[#00EB79]/30 bg-[#00EB79]/10 text-[#00EB79] text-xs font-bold px-2.5 py-1">
          {toBengaliNum(rides.length, isBn)} {t('trips_141')}
        </Badge>
        <a href="/rides">
          <Button size="sm" class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-black rounded-xl text-xs h-8 px-3 cursor-pointer shadow-xs">
            {t('new_ride')}
          </Button>
        </a>
      </div>
    </div>

    <!-- Filter Pills -->
    {#if rides.length > 0}
      <div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1">
        <button
          type="button"
          onclick={() => filterStatus = 'all'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'all'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {t('all_trips')} ({toBengaliNum(rides.length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'completed'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'completed'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {t('ref_tab_completed')} ({toBengaliNum(rides.filter(r => r.status === 'completed').length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'active'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'active'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {t('active')} ({toBengaliNum(rides.filter(r => !['completed', 'cancelled'].includes(r.status)).length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'cancelled'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'cancelled'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {t('cancelled')} ({toBengaliNum(rides.filter(r => r.status === 'cancelled').length, isBn)})
        </button>
      </div>
    {/if}

    <!-- Content List -->
    {#if rides.length === 0}
      <!-- Empty State -->
      <div class="py-14 text-center space-y-3">
        <div class="w-14 h-14 rounded-2xl bg-emerald-500/10 text-[#00EB79] flex items-center justify-center mx-auto">
          <Car class="w-7 h-7" />
        </div>
        <h3 class="text-sm sm:text-base font-bold text-slate-700 dark:text-slate-200">
          {t('no_rides_booked_yet')}
        </h3>
        <p class="text-xs text-slate-400 max-w-sm mx-auto leading-relaxed">
          {t('enjoy_dhakas_fastest_and_most_affordable_rides_rea')}
        </p>
        <a href="/rides">
          <Button class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-black rounded-xl text-xs h-10 px-6 mt-2 cursor-pointer shadow-sm">
            {t('book_a_ride_now')}
          </Button>
        </a>
      </div>
    {:else if filteredRides.length === 0}
      <div class="py-12 text-center text-xs text-slate-400">
        {t('no_trips_found_in_this_category')}
      </div>
    {:else}
      <div class="space-y-4">
        {#each filteredRides as trip (trip.id)}
          {@const VIcon = vehicleIcon(trip.vehicle_type)}
          {@const isCompleted = trip.status === 'completed'}
          {@const isCancelled = trip.status === 'cancelled'}
          {@const isActive = !isCompleted && !isCancelled}

          <div class="p-4 sm:p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 hover:border-[#00EB79]/40 transition-all space-y-3.5">
            
            <!-- Top Summary Header -->
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 pb-2.5 border-b border-slate-200/60 dark:border-slate-700">
              <div class="flex items-center gap-2.5 flex-wrap">
                <div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-[#00EB79] flex items-center justify-center shrink-0">
                  <VIcon class="w-4 h-4" />
                </div>
                <div>
                  <div class="flex items-center gap-2 flex-wrap">
                    <span class="font-black text-xs sm:text-sm text-slate-900 dark:text-white">
                      {vehicleLabel(trip.vehicle_type)}
                    </span>
                    <span class="px-2 py-0.5 rounded-full text-[10px] font-bold border {isCompleted
                      ? 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800'
                      : isCancelled
                        ? 'bg-rose-50 dark:bg-rose-950/30 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-800'
                        : 'bg-blue-50 dark:bg-blue-950/30 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-800 animate-pulse'}">
                      {statusLabel(trip.status)}
                    </span>
                    {#if trip.rating_by_rider}
                      <span class="inline-flex items-center gap-0.5 text-[11px] font-black text-amber-500">
                        <Star class="w-3 h-3 fill-amber-400 text-amber-400" />
                        {toBengaliNum(trip.rating_by_rider, isBn)}
                      </span>
                    {/if}
                  </div>
                  <div class="text-[11px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
                    {formatTripDate(trip.created_at)}
                  </div>
                </div>
              </div>

              <!-- Fare & Payment Info -->
              <div class="flex items-baseline justify-between sm:block sm:text-right">
                <span class="text-base font-black text-slate-900 dark:text-white font-mono">
                  {formatBDT(trip.total_fare)}
                </span>
                <span class="text-[11px] font-semibold text-slate-500 block">
                  {paymentLabel(trip.payment_method)}
                </span>
              </div>
            </div>

            <!-- Route Details (Pickup -> Dropoff) -->
            <div class="space-y-2 text-xs">
              <div class="flex items-start gap-2.5">
                <span class="w-3.5 h-3.5 rounded-full bg-emerald-500/20 text-emerald-600 flex items-center justify-center shrink-0 mt-0.5">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
                </span>
                <div class="min-w-0">
                  <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wide block">
                    {t('otype_pickup')}
                  </span>
                  <span class="font-bold text-slate-800 dark:text-slate-200 line-clamp-1">
                    {trip.pickup_address || (t('pickup_point_164'))}
                  </span>
                </div>
              </div>

              <div class="flex items-start gap-2.5">
                <span class="w-3.5 h-3.5 rounded-full bg-rose-500/20 text-rose-600 flex items-center justify-center shrink-0 mt-0.5">
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>
                </span>
                <div class="min-w-0">
                  <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wide block">
                    {t('dropoff')}
                  </span>
                  <span class="font-bold text-slate-800 dark:text-slate-200 line-clamp-1">
                    {trip.dropoff_address || (t('dropoff_point'))}
                  </span>
                </div>
              </div>
            </div>

            <!-- Driver & Action Footer -->
            <div class="pt-2 flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-t border-slate-200/50 dark:border-slate-700/60 text-xs">
              <div>
                {#if trip.driver?.user?.full_name}
                  <div class="flex items-center gap-1.5 text-slate-600 dark:text-slate-400">
                    <User class="w-3.5 h-3.5 text-slate-400" />
                    <span>{t('captain')} <b class="text-slate-800 dark:text-slate-200">{trip.driver.user.full_name}</b></span>
                    {#if trip.driver.vehicle_number}
                      <span class="text-slate-400">• {trip.driver.vehicle_number}</span>
                    {/if}
                  </div>
                {:else}
                  <span class="text-slate-400 italic text-[11px]">
                    {isCancelled ? (t('trip_was_cancelled')) : (t('automated_ride_assignment'))}
                  </span>
                {/if}
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <!-- If active, button to track live in /rides -->
                {#if isActive}
                  <a href="/rides">
                    <Button size="sm" class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-xs font-bold h-8 px-3 cursor-pointer shadow-xs gap-1.5">
                      <Navigation class="w-3.5 h-3.5 animate-spin" />
                      <span>{t('track_live')}</span>
                    </Button>
                  </a>
                {/if}

                <!-- If completed and unrated, button to rate -->
                {#if isCompleted && !trip.rating_by_rider}
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => {
                      ratingModalTrip = trip;
                      selectedRating = 5;
                    }}
                    class="rounded-xl text-xs font-bold border-amber-300 text-amber-700 dark:text-amber-400 hover:bg-amber-50 h-8 px-3 cursor-pointer gap-1"
                  >
                    <Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
                    <span>{t('rate')}</span>
                  </Button>
                {/if}

                <!-- Rebook Action: Takes user to /rides with prefilled query params -->
                <a
                  href={`/rides?pickup=${encodeURIComponent(trip.pickup_address || '')}&dropoff=${encodeURIComponent(trip.dropoff_address || '')}&type=${encodeURIComponent(trip.vehicle_type || 'bike')}`}
                >
                  <Button
                    variant="outline"
                    size="sm"
                    class="rounded-xl text-xs font-bold border-slate-300 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-200 h-8 px-3 cursor-pointer gap-1.5"
                  >
                    <RotateCcw class="w-3.5 h-3.5 text-[#00EB79]" />
                    <span>{t('rebook')}</span>
                  </Button>
                </a>
              </div>
            </div>

          </div>
        {/each}
      </div>
    {/if}

  </div>
{/if}

<!-- Inline Simple Rating Modal -->
{#if ratingModalTrip}
  <div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
    <div class="bg-white dark:bg-slate-900 rounded-3xl p-6 max-w-sm w-full border border-slate-200 dark:border-slate-800 shadow-xl space-y-4">
      <div class="text-center space-y-1">
        <h3 class="text-base font-black text-slate-900 dark:text-white">
          {t('rate_your_ride')}
        </h3>
        <p class="text-xs text-slate-400">
          {ratingModalTrip.driver?.user?.full_name ? `${ratingModalTrip.driver.user.full_name}-এর সেবা কেমন ছিল?` : (t('how_was_your_trip_experience'))}
        </p>
      </div>

      <!-- 5-Star selector -->
      <div class="flex items-center justify-center gap-2 py-2">
        {#each [1, 2, 3, 4, 5] as star}
          <button
            type="button"
            onclick={() => selectedRating = star}
            class="p-1 hover:scale-125 transition-transform cursor-pointer"
          >
            <Star class="w-8 h-8 {star <= selectedRating ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}" />
          </button>
        {/each}
      </div>

      <div>
        <textarea
          bind:value={ratingComment}
          maxlength={500}
          rows={3}
          placeholder={isBn ? 'আপনার অভিজ্ঞতা লিখুন (ঐচ্ছিক)...' : 'Write about your experience (optional)...'}
          class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 text-xs text-slate-800 dark:text-slate-100 placeholder:text-slate-400 resize-none focus:outline-none focus:ring-2 focus:ring-[#00EB79]/40"
        ></textarea>
      </div>

      <div class="flex items-center gap-2 pt-2">
        <Button
          variant="outline"
          class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200"
          onclick={() => { ratingModalTrip = null; ratingComment = ''; }}
          disabled={isRatingSubmitting}
        >
          {t('cancel')}
        </Button>
        <Button
          class="flex-1 rounded-xl text-xs font-bold h-10 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D]"
          onclick={submitRating}
          disabled={isRatingSubmitting}
        >
          {isRatingSubmitting ? (t('submitting')) : (t('submit'))}
        </Button>
      </div>
    </div>
  </div>
{/if}

<!-- Thank-you confirmation popup (replaces a silent toast-only submit) -->
{#if showRatingThanks}
  <div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4">
    <div class="bg-white dark:bg-slate-900 rounded-3xl p-6 max-w-xs w-full border border-slate-200 dark:border-slate-800 shadow-xl text-center space-y-3">
      <div class="w-12 h-12 rounded-full bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center mx-auto">
        <Star class="w-6 h-6 fill-current" />
      </div>
      <h3 class="text-sm font-black text-slate-900 dark:text-white">
        {isBn ? 'ধন্যবাদ!' : 'Thank you!'}
      </h3>
      <p class="text-xs text-slate-500 dark:text-slate-400">
        {isBn ? 'আপনার রেটিং সফলভাবে জমা হয়েছে।' : 'Your rating has been submitted successfully.'}
      </p>
      <Button
        class="w-full rounded-xl text-xs font-bold h-10 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D]"
        onclick={() => (showRatingThanks = false)}
      >
        {t('ok')}
      </Button>
    </div>
  </div>
{/if}
