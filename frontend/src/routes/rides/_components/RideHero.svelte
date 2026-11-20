<script lang="ts">
  import { Car, Loader2, MapPin, Search } from "lucide-svelte";
  import { DHAKA_PRESETS, statusBadgeText } from "../_lib/ride-data";
  import type { RideTrip, LocationSuggestion } from "../_lib/types";

  interface Props {
    activeRide: RideTrip | null;
    booking: boolean;
    handleHeroSearchInput: (...args: any[]) => any;
    handleHeroSearchSubmit: (...args: any[]) => any;
    heroSearchQuery: string;
    heroSuggestions: LocationSuggestion[];
    isBn: any;
    isSearchingHero: boolean;
    pickHeroPreset: (...args: any[]) => any;
    scrollToElement: (...args: any[]) => any;
    selectHeroSuggestion: (...args: any[]) => any;
    showHeroSuggestions: boolean;
  }

  let {
    activeRide,
    booking,
    handleHeroSearchInput,
    handleHeroSearchSubmit,
    heroSearchQuery = $bindable(),
    heroSuggestions,
    isBn,
    isSearchingHero,
    pickHeroPreset,
    scrollToElement,
    selectHeroSuggestion,
    showHeroSuggestions = $bindable(),
  }: Props = $props();
</script>

	<!-- ================================================================= -->
	<!-- 1. FULL-BLEED CINEMATIC NIGHT HERO (Careem-style Screenshot 1)    -->
	<!-- ================================================================= -->
	<section
		class="kazi-hero-always-dark relative w-full h-[calc(100vh-4rem)] min-h-[540px] max-h-[820px] bg-[#04110D] text-white overflow-hidden flex flex-col items-center justify-center"
	>
		<!-- Luxury Night Sedan Background -->
		<img
			src="/images/rides/hero-car.jpg"
			alt="KAZI Rides & Taxis"
			class="absolute inset-0 w-full h-full object-cover object-center scale-[1.01] select-none pointer-events-none"
		/>

		<!-- Rich Cinematic Vignette -->
		<div
			class="absolute inset-0 bg-gradient-to-b from-[#04110D]/70 via-[#04110D]/35 to-[#04110D]/85 pointer-events-none"
		></div>
		<div
			class="absolute inset-0 pointer-events-none"
			style="background: radial-gradient(circle at 50% 48%, rgba(4, 17, 13, 0.45) 0%, rgba(4, 17, 13, 0.15) 55%, rgba(4, 17, 13, 0.72) 100%);"
		></div>

		<!-- Centered Eyebrow + Headline + "Where to?" Pill Search -->
		<div class="relative z-10 w-full max-w-3xl mx-auto px-5 text-center flex flex-col items-center">
			<!-- Eyebrow Badge -->
			<div class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-[#00EB79] tracking-wide mb-3 drop-shadow">
				<Car class="w-4 h-4" />
				<span>{isBn ? 'কাজী রাইডস' : 'Rides'}</span>
			</div>

			<!-- Big Display Title -->
			<h1 class="text-4xl sm:text-6xl md:text-[68px] font-black tracking-tight leading-[1.08] mb-7 drop-shadow-[0_6px_24px_rgba(0,0,0,0.55)]">
				<span class="text-white">{isBn ? 'বুক করুন' : 'Book'}</span>
				<span class="text-[#00EB79]"> {isBn ? 'রাইডস ও ট্যাক্সি' : 'Rides & Taxis'}</span>
			</h1>

			<!-- Careem Signature White Pill Search Bar ("Where to?") -->
			<div class="relative w-full max-w-[540px]">
				<form
					onsubmit={handleHeroSearchSubmit}
					data-keep-light
					class="w-full h-14 sm:h-[60px] rounded-full bg-white shadow-[0_18px_45px_rgba(0,0,0,0.45)] flex items-center pl-6 pr-2 border border-white/80 focus-within:ring-4 focus-within:ring-[#00EB79]/35 transition-all"
				>
					<input
						type="text"
						bind:value={heroSearchQuery}
						onfocus={() => (showHeroSuggestions = true)}
						oninput={() => {
							showHeroSuggestions = true;
							handleHeroSearchInput(heroSearchQuery);
						}}
						onblur={() => setTimeout(() => (showHeroSuggestions = false), 220)}
						placeholder={isBn ? 'কোথায় যাবেন? (যেমন: বনানী ১১, মিরপুর ২, এয়ারপোর্ট...)' : 'Where to?'}
						data-keep-light
						class="flex-1 bg-transparent border-0 outline-none text-sm sm:text-base font-medium text-slate-800 placeholder:text-slate-400"
					/>
					<button
						type="submit"
						aria-label="Search destination"
						class="w-11 h-11 rounded-full bg-[#064E3B] hover:bg-[#00EB79] text-white hover:text-[#04110D] flex items-center justify-center transition-colors shrink-0 cursor-pointer shadow-sm"
					>
						<Search class="w-5 h-5" />
					</button>
				</form>

				<!-- Instant Destination Suggestions Dropdown -->
				{#if showHeroSuggestions}
					<div
						data-keep-light
						class="absolute left-0 right-0 top-[calc(100%+10px)] rounded-2xl bg-white text-slate-900 shadow-2xl border border-slate-100 p-2 z-30 text-left max-h-72 overflow-y-auto"
					>
						{#if isSearchingHero}
							<div class="p-3 text-xs text-slate-400 flex items-center gap-2">
								<Loader2 class="w-3.5 h-3.5 animate-spin text-emerald-600" />
								<span>{isBn ? 'ঠিকানা খোঁজা হচ্ছে...' : 'Searching address...'}</span>
							</div>
						{:else if heroSuggestions.length > 0}
							<p class="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
								{isBn ? 'অনুসন্ধান ফলাফল' : 'Search Results'}
							</p>
							<div class="space-y-1">
								{#each heroSuggestions as item}
									<button
										type="button"
										onmousedown={() => selectHeroSuggestion(item)}
										class="w-full flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-emerald-50 text-xs font-semibold text-slate-700 hover:text-emerald-800 transition-colors cursor-pointer text-left"
									>
										<MapPin class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
										<span class="truncate">{item.display_name}</span>
									</button>
								{/each}
							</div>
						{:else}
							<p class="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
								{isBn ? 'জনপ্রিয় গন্তব্য (ঢাকা)' : 'Popular destinations in Dhaka'}
							</p>
							<div class="grid grid-cols-2 gap-1">
								{#each DHAKA_PRESETS as preset}
									<button
										type="button"
										onmousedown={() => pickHeroPreset(preset)}
										class="flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-emerald-50 text-xs font-semibold text-slate-700 hover:text-emerald-800 transition-colors cursor-pointer"
									>
										<MapPin class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
										<span class="truncate">{isBn ? preset.label : preset.labelEn}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</div>

			{#if activeRide}
				<button
					type="button"
					onclick={() => scrollToElement('ride-booking-studio')}
					class="mt-5 inline-flex items-center gap-2 px-4 py-2 rounded-full bg-[#00EB79] text-[#04110D] text-xs font-black shadow-lg hover:bg-[#00d16b] transition-colors cursor-pointer"
				>
					<span class="w-2 h-2 rounded-full bg-[#04110D] animate-ping"></span>
					<span>চলমান রাইড দেখুন ({statusBadgeText(activeRide.status)}) →</span>
				</button>
			{/if}
		</div>

		<!-- Bottom Explore Indicator -->
		<button
			type="button"
			onclick={() => scrollToElement('ride-services')}
			class="absolute bottom-6 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-2 text-white/85 hover:text-[#00EB79] transition-colors cursor-pointer"
		>
			<span class="text-xs font-semibold tracking-wider">{isBn ? 'এক্সপ্লোর করুন' : 'Explore'}</span>
			<span class="w-[1.5px] h-7 bg-gradient-to-b from-[#00EB79] to-transparent"></span>
		</button>
	</section>

