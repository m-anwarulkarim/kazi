<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Bike, Car, ChevronRight, History, MapPin, Navigation, RotateCcw, ShieldCheck, Star, User } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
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
  let isRatingSubmitting = $state(false);

  let filteredRides = $derived.by(() => {
    if (filterStatus === 'all') return rides;
    if (filterStatus === 'completed') return rides.filter(r => r.status === 'completed');
    if (filterStatus === 'cancelled') return rides.filter(r => r.status === 'cancelled');
    if (filterStatus === 'active') return rides.filter(r => !['completed', 'cancelled'].includes(r.status));
    return rides;
  });

  function statusLabel(status: string): string {
    switch (status) {
      case 'completed': return isBn ? 'ট্রিপ সম্পন্ন' : 'Completed';
      case 'cancelled': return isBn ? 'বাতিল' : 'Cancelled';
      case 'in_progress': return isBn ? 'চলমান ট্রিপ' : 'In Progress';
      case 'picked_up': return isBn ? 'যাত্রী নিয়ে রওনা' : 'On Trip';
      case 'arrived': return isBn ? 'ড্রাইভার উপস্থিত' : 'Driver Arrived';
      case 'accepted': return isBn ? 'ড্রাইভার পথে' : 'Driver Assigned';
      case 'pending': return isBn ? 'রাইডার খোঁজা হচ্ছে' : 'Searching';
      default: return status;
    }
  }

  function vehicleLabel(type: string): string {
    const t = (type || '').toLowerCase();
    if (t.includes('bike')) return isBn ? 'বাইক এক্সপ্রেস' : 'Bike Express';
    if (t.includes('comfort')) return isBn ? 'কমফোর্ট এসি কার' : 'Comfort AC';
    if (t.includes('executive')) return isBn ? 'এক্সিকিউটিভ প্রিমিয়ার' : 'Executive';
    if (t.includes('max')) return isBn ? 'ম্যাক্স ৭-সিটার' : 'Max 7-Seater';
    return type?.toUpperCase() || (isBn ? 'রাইড' : 'Ride');
  }

  function vehicleIcon(type: string) {
    const t = (type || '').toLowerCase();
    if (t.includes('bike')) return Bike;
    return Car;
  }

  function paymentLabel(method?: string): string {
    const m = (method || 'cash').toLowerCase();
    if (m === 'wallet') return isBn ? 'কাজী ওয়ালেট' : 'Kazi Wallet';
    if (m === 'bkash') return isBn ? 'বিকাশ' : 'bKash';
    if (m === 'card') return isBn ? 'কার্ড' : 'Card';
    return isBn ? 'ক্যাশ অন ড্রপঅফ' : 'Cash on Dropoff';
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
        rating: selectedRating
      });
      if (res.success) {
        toast.success(isBn ? 'রেটিং সফলভাবে জমা দেওয়া হয়েছে!' : 'Rating submitted successfully!');
        if (onRefreshRides) await onRefreshRides();
        ratingModalTrip = null;
      } else {
        toast.error(res.message || (isBn ? 'রেটিং জমা দিতে ব্যর্থ' : 'Failed to submit rating'));
      }
    } catch {
      toast.error(isBn ? 'রেটিং জমা দিতে সমস্যা হয়েছে' : 'Network error submitting rating');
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
          <span>{isBn ? 'আমার রাইডস ও ট্রিপ হিস্ট্রি' : 'My Rides & Trip History'}</span>
        </h2>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {isBn
            ? 'আপনার পূর্ববর্তী সকল বাইক, কার ও ট্যাক্সি ট্রিপের বিস্তারিত রেকর্ড। পছন্দের রুটে ১-ক্লিকেই পুনরায় রাইড বুক করুন।'
            : 'All your past bike, car & taxi trips. Rebook your frequent routes in one click.'}
        </p>
      </div>

      <div class="flex items-center gap-2 self-start sm:self-center">
        <Badge variant="outline" class="border-[#00EB79]/30 bg-[#00EB79]/10 text-[#00EB79] text-xs font-bold px-2.5 py-1">
          {toBengaliNum(rides.length, isBn)} {isBn ? 'টি ট্রিপ' : 'trips'}
        </Badge>
        <a href="/rides">
          <Button size="sm" class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-black rounded-xl text-xs h-8 px-3 cursor-pointer shadow-xs">
            {isBn ? '+ নতুন রাইড' : '+ New Ride'}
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
          {isBn ? 'সকল ট্রিপ' : 'All Trips'} ({toBengaliNum(rides.length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'completed'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'completed'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {isBn ? 'সম্পন্ন' : 'Completed'} ({toBengaliNum(rides.filter(r => r.status === 'completed').length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'active'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'active'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {isBn ? 'চলমান' : 'Active'} ({toBengaliNum(rides.filter(r => !['completed', 'cancelled'].includes(r.status)).length, isBn)})
        </button>
        <button
          type="button"
          onclick={() => filterStatus = 'cancelled'}
          class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {filterStatus === 'cancelled'
            ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
            : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200'}"
        >
          {isBn ? 'বাতিল' : 'Cancelled'} ({toBengaliNum(rides.filter(r => r.status === 'cancelled').length, isBn)})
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
          {isBn ? 'এখনো কোনো রাইড বুক করা হয়নি' : 'No rides booked yet'}
        </h3>
        <p class="text-xs text-slate-400 max-w-sm mx-auto leading-relaxed">
          {isBn
            ? 'ঢাকার দ্রুততম ও সবচেয়ে সাশ্রয়ী রাইড সার্ভিস উপভোগ করুন। বাইক এক্সপ্রেস অথবা প্রিমিয়াম এসি কার বুক করতে প্রস্তুত?'
            : 'Enjoy Dhaka’s fastest and most affordable rides. Ready to book Bike Express or Comfort AC Cars?'}
        </p>
        <a href="/rides">
          <Button class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-black rounded-xl text-xs h-10 px-6 mt-2 cursor-pointer shadow-sm">
            {isBn ? 'কাজী রাইডস বুক করুন' : 'Book a Ride Now'}
          </Button>
        </a>
      </div>
    {:else if filteredRides.length === 0}
      <div class="py-12 text-center text-xs text-slate-400">
        {isBn ? 'এই ক্যাটাগরিতে কোনো ট্রিপ নেই' : 'No trips found in this category'}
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
                    {isBn ? 'পিকআপ' : 'Pickup'}
                  </span>
                  <span class="font-bold text-slate-800 dark:text-slate-200 line-clamp-1">
                    {trip.pickup_address || (isBn ? 'পিকআপ পয়েন্ট' : 'Pickup point')}
                  </span>
                </div>
              </div>

              <div class="flex items-start gap-2.5">
                <span class="w-3.5 h-3.5 rounded-full bg-rose-500/20 text-rose-600 flex items-center justify-center shrink-0 mt-0.5">
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>
                </span>
                <div class="min-w-0">
                  <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wide block">
                    {isBn ? 'গন্তব্য' : 'Dropoff'}
                  </span>
                  <span class="font-bold text-slate-800 dark:text-slate-200 line-clamp-1">
                    {trip.dropoff_address || (isBn ? 'গন্তব্য ঠিকানা' : 'Dropoff point')}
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
                    <span>{isBn ? 'ক্যাপ্টেন:' : 'Captain:'} <b class="text-slate-800 dark:text-slate-200">{trip.driver.user.full_name}</b></span>
                    {#if trip.driver.vehicle_number}
                      <span class="text-slate-400">• {trip.driver.vehicle_number}</span>
                    {/if}
                  </div>
                {:else}
                  <span class="text-slate-400 italic text-[11px]">
                    {isCancelled ? (isBn ? 'ট্রিপটি বাতিল হয়েছিল' : 'Trip was cancelled') : (isBn ? 'স্বয়ংক্রিয় রাইড অ্যাসাইনমেন্ট' : 'Automated ride assignment')}
                  </span>
                {/if}
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <!-- If active, button to track live in /rides -->
                {#if isActive}
                  <a href="/rides">
                    <Button size="sm" class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-xs font-bold h-8 px-3 cursor-pointer shadow-xs gap-1.5">
                      <Navigation class="w-3.5 h-3.5 animate-spin" />
                      <span>{isBn ? 'লাইভ ট্র্যাক করুন' : 'Track Live'}</span>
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
                    <span>{isBn ? 'রেটিং দিন' : 'Rate'}</span>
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
                    <span>{isBn ? 'আবার বুক করুন' : 'Rebook'}</span>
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
          {isBn ? 'ক্যাপ্টেনকে রেটিং দিন' : 'Rate Your Ride'}
        </h3>
        <p class="text-xs text-slate-400">
          {ratingModalTrip.driver?.user?.full_name ? `${ratingModalTrip.driver.user.full_name}-এর সেবা কেমন ছিল?` : (isBn ? 'আপনার ট্রিপের অভিজ্ঞতা কেমন ছিল?' : 'How was your trip experience?')}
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

      <div class="flex items-center gap-2 pt-2">
        <Button
          variant="outline"
          class="flex-1 rounded-xl text-xs font-bold h-10 border-slate-200"
          onclick={() => ratingModalTrip = null}
          disabled={isRatingSubmitting}
        >
          {isBn ? 'বাতিল' : 'Cancel'}
        </Button>
        <Button
          class="flex-1 rounded-xl text-xs font-bold h-10 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D]"
          onclick={submitRating}
          disabled={isRatingSubmitting}
        >
          {isRatingSubmitting ? (isBn ? 'জমা হচ্ছে...' : 'Submitting...') : (isBn ? 'জমা দিন' : 'Submit')}
        </Button>
      </div>
    </div>
  </div>
{/if}
