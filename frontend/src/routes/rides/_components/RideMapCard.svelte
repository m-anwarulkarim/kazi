<script lang="ts">
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import LeafletMap from "$lib/components/map/leaflet-map.svelte";
  import { LocateFixed, MapPin, RefreshCw } from "lucide-svelte";
  import { DHAKA_PRESETS } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";

  interface Props {
    activeRide: RideTrip | null;
    applyPreset: (...args: any[]) => any;
    dropoff: [number, number] | null;
    handleMapClick: (...args: any[]) => any;
    isBn: any;
    mapCenter: any;
    markers: any;
    pickup: [number, number] | null;
    pinMode: 'pickup' | 'dropoff';
    polyline: any;
    syncActiveRide: (...args: any[]) => any;
    useMyLocation: (...args: any[]) => any;
  }

  let {
    activeRide,
    applyPreset,
    dropoff,
    handleMapClick,
    isBn,
    mapCenter,
    markers,
    pickup,
    pinMode = $bindable(),
    polyline,
    syncActiveRide,
    useMyLocation,
  }: Props = $props();
</script>

			<!-- Left: Interactive Route Map -->
			<Card class="lg:col-span-7 rounded-3xl border-slate-200/80 dark:border-white/10 overflow-hidden shadow-xs">
				<CardHeader class="pb-2 flex flex-row items-center justify-between flex-wrap gap-2">
					<CardTitle class="text-sm font-bold flex items-center gap-2">
						<MapPin class="w-4 h-4 text-[#00EB79]" />
						<span>{isBn ? 'লাইভ রুট ম্যাপ' : 'Live Route Map'}</span>
					</CardTitle>
					{#if !activeRide}
						<div class="flex items-center gap-1.5 flex-wrap">
							<button
								type="button"
								onclick={useMyLocation}
								class="px-2.5 py-1 rounded-full text-[11px] font-bold bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200 hover:bg-slate-200 dark:hover:bg-white/20 flex items-center gap-1 cursor-pointer transition-colors"
							>
								<LocateFixed class="w-3 h-3" /> {isBn ? 'আমার GPS' : 'My GPS'}
							</button>
							<button
								type="button"
								onclick={() => (pinMode = 'pickup')}
								class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-colors {pinMode === 'pickup'
									? 'bg-[#00EB79] text-[#04110D]'
									: 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-white/15'}"
							>
								{isBn ? 'পিকআপ পিন' : 'Pickup Pin'}
							</button>
							<button
								type="button"
								onclick={() => (pinMode = 'dropoff')}
								class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-colors {pinMode === 'dropoff'
									? 'bg-emerald-600 dark:bg-[#00EB79] text-white dark:text-[#04110D]'
									: 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-white/15'}"
							>
								{isBn ? 'গন্তব্য পিন' : 'Dropoff Pin'}
							</button>
						</div>
					{:else}
						<button
							type="button"
							onclick={() => syncActiveRide(false)}
							class="inline-flex items-center gap-1 text-[11px] font-bold text-[#00EB79] hover:underline cursor-pointer"
						>
							<RefreshCw class="w-3 h-3" /> লাইভ আপডেট
						</button>
					{/if}
				</CardHeader>
				<CardContent class="p-3 space-y-3">
					<LeafletMap
						center={mapCenter}
						zoom={13}
						{markers}
						{polyline}
						height="h-[280px] sm:h-[350px] lg:h-[440px]"
						onMapClick={handleMapClick}
					/>
					{#if !activeRide}
						<div class="px-1">
							<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400 mb-1.5">
								{isBn
									? `দ্রুত নির্বাচন করুন (${pinMode === 'pickup' ? 'পিকআপ' : 'গন্তব্য'}):`
									: `Quick pick (${pinMode}):`}
							</p>
							<div class="flex flex-wrap gap-1.5">
								{#each DHAKA_PRESETS as preset}
									<button
										type="button"
										onclick={() => applyPreset(preset)}
										class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-slate-100 dark:bg-white/5 hover:bg-[#00EB79]/20 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-[#00EB79] border border-slate-200 dark:border-white/10 transition-colors cursor-pointer"
									>
										{isBn ? preset.label : preset.labelEn}
									</button>
								{/each}
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>
