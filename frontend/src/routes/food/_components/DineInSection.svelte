<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { UtensilsCrossed, Star, MapPin, ArrowRight, Users, Clock, Sparkles } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let restaurants = $state<any[]>([]);
	let loading = $state(true);

	function localISO(d: Date) {
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
	}

	async function loadDineIn() {
		loading = true;
		try {
			const q = new URLSearchParams({ limit: '6', date: localISO(new Date()), party: '2' });
			const res = await api.get<any>(`/dine-in/restaurants?${q}`);
			if (res.success && res.data) {
				restaurants = (res.data.restaurants || []).slice(0, 6);
			}
		} catch {
			// silent fail
		} finally {
			loading = false;
		}
	}

	onMount(loadDineIn);
</script>

{#if !loading && restaurants.length > 0}
	<section class="space-y-4">
		<!-- Header -->
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-2">
				<div class="w-9 h-9 rounded-xl bg-gradient-to-br from-[#00EB79] to-emerald-500 flex items-center justify-center shadow-md shadow-emerald-500/20">
					<UtensilsCrossed class="w-5 h-5 text-white" />
				</div>
				<div>
					<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
						{isBn ? 'ডাইন-ইন বুকিং' : 'Dine-In Booking'}
					</h2>
					<p class="text-[11px] text-slate-500">{isBn ? 'এখনই টেবিল রিজার্ভ করুন' : 'Book a table right now'}</p>
				</div>
			</div>
			<button
				onclick={() => goto('/dine-in')}
				class="flex items-center gap-1 text-xs font-bold text-[#00B860] hover:text-emerald-600 cursor-pointer transition-colors"
			>
				{isBn ? 'সব দেখুন' : 'See all'} <ArrowRight class="w-3.5 h-3.5" />
			</button>
		</div>

		<!-- Restaurant Scroll Row -->
		<div class="flex gap-3 overflow-x-auto pb-2 -mx-4 px-4 scroll-smooth snap-x snap-mandatory" style="scrollbar-width: none;">
			{#each restaurants as r (r.id)}
				<button
					onclick={() => goto(`/restaurants/${r.id}?book=1`)}
					class="group snap-start shrink-0 w-56 rounded-2xl bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 overflow-hidden shadow-sm hover:shadow-lg hover:border-[#00EB79]/30 transition-all duration-300 cursor-pointer text-left"
				>
					<!-- Image -->
					<div class="relative h-28 bg-gradient-to-br from-emerald-50 to-teal-50 dark:from-slate-800 dark:to-slate-800 overflow-hidden">
						{#if r.cover_image}
							<img src={r.cover_image} alt={r.business_name} class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500" loading="lazy" />
						{:else if r.logo}
							<div class="w-full h-full flex items-center justify-center">
								<img src={r.logo} alt={r.business_name} class="w-14 h-14 object-contain rounded-xl" loading="lazy" />
							</div>
						{:else}
							<div class="w-full h-full flex items-center justify-center">
								<UtensilsCrossed class="w-10 h-10 text-emerald-200 dark:text-slate-700" />
							</div>
						{/if}
						{#if r.available_slots > 0}
							<div class="absolute top-2 right-2 bg-[#00EB79] text-[#04110D] text-[9px] font-black px-2 py-0.5 rounded-full shadow-sm">
								{r.available_slots} {isBn ? 'খালি' : 'open'}
							</div>
						{/if}
					</div>

					<!-- Info -->
					<div class="p-3 space-y-1">
						<h3 class="text-xs font-extrabold text-slate-900 dark:text-white truncate group-hover:text-[#00B860]">{r.business_name}</h3>
						{#if r.full_address}
							<p class="text-[10px] text-slate-400 truncate flex items-center gap-0.5"><MapPin class="w-3 h-3 shrink-0" />{r.full_address}</p>
						{/if}
						<div class="flex items-center justify-between pt-1">
							{#if r.rating}
								<span class="flex items-center gap-0.5 text-[10px] font-bold text-amber-600">
									<Star class="w-3 h-3 fill-amber-500 text-amber-500" />{r.rating}
								</span>
							{:else}
								<span></span>
							{/if}
							<span class="text-[10px] font-bold text-[#00B860] flex items-center gap-0.5">
								<Sparkles class="w-3 h-3" />{isBn ? 'বুক' : 'Book'}
							</span>
						</div>
					</div>
				</button>
			{/each}
		</div>
	</section>
{/if}
