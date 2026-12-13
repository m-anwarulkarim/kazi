<script lang="ts">
  import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { t } from '$lib/i18n/index.svelte.js';
  import { ArrowUpRight, Car, Loader2, MapPin, Mic, MicOff, Search } from "lucide-svelte";
  import { DHAKA_PRESETS, statusBadgeText, type RidePreset } from "../_lib/ride-data";
  import { country } from "$lib/stores/country.svelte";
  import type { RideTrip, LocationSuggestion } from "../_lib/types";
  import { startSpeech, speechErrorMessage, isSpeechSupported, type SpeechSession } from "$lib/utils/speech";
  import { toast } from "svelte-sonner";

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
    presets?: RidePreset[];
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
    presets = DHAKA_PRESETS.slice(0, 8),
    scrollToElement,
    selectHeroSuggestion,
    showHeroSuggestions = $bindable(),
  }: Props = $props();

  let isListeningHero = $state(false);
  let heroVoiceSession: SpeechSession | null = null;

  async function toggleHeroVoice() {
    if (isListeningHero) {
      heroVoiceSession?.stop();
      isListeningHero = false;
      return;
    }
    isListeningHero = true;
    toast.info(t('ui_speak_your_destination'));
    heroVoiceSession = await startSpeech({
      lang: isBn ? 'bn-BD' : 'en-US',
      onPartial: (text) => {
        heroSearchQuery = text;
        showHeroSuggestions = true;
        handleHeroSearchInput(text);
      },
      onFinal: (text) => {
        isListeningHero = false;
        heroSearchQuery = text;
        showHeroSuggestions = true;
        handleHeroSearchInput(text);
        toast.success(t('ui_heard', { p0: text }));
      },
      onError: (code, detail) => {
        isListeningHero = false;
        toast.error(speechErrorMessage(code, isBn, detail));
      },
      onEnd: () => {
        isListeningHero = false;
        heroVoiceSession = null;
      }
    });
  }

  function parseAddress(displayName: string): { title: string; subtitle: string } {
    if (!displayName) return { title: '', subtitle: '' };
    const parts = displayName.split(',').map((p) => p.trim()).filter(Boolean);
    if (parts.length <= 1) {
      return { title: parts[0] || displayName, subtitle: '' };
    }
    return {
      title: parts[0],
      subtitle: parts.slice(1).join(', ')
    };
  }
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
			loading="eager"
			decoding="async"
			onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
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
		<div class="relative z-10 w-full max-w-4xl mx-auto px-4 sm:px-6 text-center flex flex-col items-center">
			<!-- Eyebrow Badge -->
			<div class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-[#00EB79] tracking-wide mb-3 drop-shadow">
				<Car class="w-4 h-4" />
				<span>{t('rides')}</span>
			</div>

			<!-- Big Display Title -->
			<h1 class="text-4xl sm:6xl md:text-[68px] font-black tracking-tight leading-[1.08] mb-7 drop-shadow-[0_6px_24px_rgba(0,0,0,0.55)]">
				<span class="text-white">{t('book_168')}</span>
				<span class="text-[#00EB79]"> {t('rides_taxis')}</span>
			</h1>

			<!-- Careem Signature White Pill Search Bar ("Where to?") -->
			<div class="relative w-full max-w-xl sm:max-w-2xl lg:max-w-3xl mx-auto">
				<form
					onsubmit={handleHeroSearchSubmit}
					data-keep-light
					class="w-full h-14 sm:h-[64px] rounded-full bg-white shadow-[0_20px_55px_rgba(0,0,0,0.55)] flex items-center pl-6 sm:pl-7 pr-2.5 border-2 border-white/95 focus-within:border-[#00EB79] focus-within:ring-4 focus-within:ring-[#00EB79]/25 transition-all"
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
						placeholder={t('where_to')}
						data-keep-light
						class="hero-search-input flex-1 bg-transparent border-0 outline-none text-base sm:text-lg font-semibold text-slate-900 placeholder:text-slate-400"
					/>
					<div class="flex items-center gap-1.5 shrink-0">
						{#if isSpeechSupported()}
							<button
								type="button"
								onclick={toggleHeroVoice}
								title={isListeningHero ? (t('ui_stop_voice')) : (t('ui_search_by_voice'))}
								aria-label="Voice search destination"
								class="w-10 h-10 sm:w-11 sm:h-11 rounded-full flex items-center justify-center transition-all shrink-0 cursor-pointer {isListeningHero ? 'bg-red-500 text-white animate-pulse shadow-md shadow-red-500/30' : 'bg-slate-100 hover:bg-emerald-50 text-slate-600 hover:text-emerald-700'}"
							>
								{#if isListeningHero}
									<MicOff class="w-4.5 h-4.5" />
								{:else}
									<Mic class="w-4.5 h-4.5" />
								{/if}
							</button>
						{/if}
						<button
							type="submit"
							aria-label="Search destination"
							class="w-11 h-11 sm:w-12 sm:h-12 rounded-full bg-[#064E3B] hover:bg-[#00EB79] text-white hover:text-[#04110D] flex items-center justify-center transition-colors shrink-0 cursor-pointer shadow-md"
						>
							<Search class="w-5 h-5 sm:w-5 sm:h-5" />
						</button>
					</div>
				</form>

				<!-- Instant Destination Suggestions Dropdown -->
				{#if showHeroSuggestions}
					<div
						data-keep-light
						class="hero-suggestion-dropdown absolute left-0 right-0 top-[calc(100%+12px)] rounded-3xl bg-white shadow-[0_25px_65px_-10px_rgba(0,0,0,0.55)] border border-slate-200/90 p-3 sm:p-4 z-40 text-left max-h-[380px] sm:max-h-[460px] overflow-y-auto"
					>
						{#if isSearchingHero}
							<div class="py-6 px-4 text-sm text-slate-700 flex items-center justify-center gap-3">
								<Loader2 class="w-5 h-5 animate-spin text-emerald-600" />
								<span class="suggestion-main-text font-semibold">{t('searching_address')}...</span>
							</div>
						{:else if heroSuggestions.length > 0}
							<div class="flex items-center justify-between px-3 py-2 border-b border-slate-100 mb-2">
								<span class="suggestion-header-text text-[11px] font-extrabold uppercase tracking-wider text-slate-600">
									{t('search_results')}
								</span>
								<span class="suggestion-badge-text text-[11px] font-bold text-emerald-700 bg-emerald-50 px-2.5 py-0.5 rounded-full border border-emerald-100">
									{heroSuggestions.length} {t('ui_results')}
								</span>
							</div>
							<div class="space-y-1.5">
								{#each heroSuggestions as item}
									{@const parsed = parseAddress(item.display_name)}
									<button
										type="button"
										onmousedown={() => selectHeroSuggestion(item)}
										data-keep-light
										class="group w-full flex items-center gap-3.5 px-3.5 py-3 rounded-2xl bg-white hover:bg-emerald-50/70 border border-transparent hover:border-emerald-200/80 transition-all cursor-pointer text-left"
									>
										<div class="w-9 h-9 sm:w-10 sm:h-10 rounded-xl bg-emerald-50 text-emerald-700 flex items-center justify-center shrink-0 group-hover:bg-emerald-600 group-hover:text-white transition-colors shadow-xs">
											<MapPin class="w-4 h-4 sm:w-5 sm:h-5" />
										</div>
										<div class="flex-1 min-w-0">
											<div class="suggestion-main-text text-sm sm:text-base font-bold text-slate-900 truncate">
												{parsed.title}
											</div>
											{#if parsed.subtitle}
												<div class="suggestion-sub-text text-xs text-slate-600 font-medium truncate mt-0.5">
													{parsed.subtitle}
												</div>
											{/if}
										</div>
										<ArrowUpRight class="w-4 h-4 text-slate-400 group-hover:text-emerald-700 shrink-0 transition-colors ml-1" />
									</button>
								{/each}
							</div>
						{:else}
							<div class="px-3 py-2 border-b border-slate-100 mb-2.5">
								<span class="suggestion-header-text text-[11px] font-extrabold uppercase tracking-wider text-slate-600">
									{t('ui_popular_destinations_in', { p0: country.current.name })}
								</span>
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
								{#each presets as preset}
									<button
										type="button"
										onmousedown={() => pickHeroPreset(preset)}
										data-keep-light
										class="group flex items-center gap-3 px-3.5 py-2.5 rounded-2xl bg-slate-50/80 hover:bg-emerald-50 border border-slate-200/60 hover:border-emerald-200 text-left transition-all cursor-pointer"
									>
										<div class="w-8 h-8 rounded-xl bg-emerald-100/70 text-emerald-800 flex items-center justify-center shrink-0 group-hover:bg-emerald-600 group-hover:text-white transition-colors">
											<MapPin class="w-4 h-4" />
										</div>
										<div class="flex-1 min-w-0">
											<div class="suggestion-main-text text-xs sm:text-sm font-bold text-slate-900 truncate">
												{isBn ? preset.labelBn : preset.label}
											</div>
										</div>
										<ArrowUpRight class="w-3.5 h-3.5 text-slate-400 group-hover:text-emerald-700 shrink-0" />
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
					<span>View active ride ({statusBadgeText(activeRide.status)}) →</span>
				</button>
			{/if}
		</div>

		<!-- Bottom Explore Indicator -->
		<button
			type="button"
			onclick={() => scrollToElement('ride-services')}
			class="absolute bottom-6 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-2 text-white/85 hover:text-[#00EB79] transition-colors cursor-pointer"
		>
			<span class="text-xs font-semibold tracking-wider">{t('explore_169')}</span>
			<span class="w-[1.5px] h-7 bg-gradient-to-b from-[#00EB79] to-transparent"></span>
		</button>
	</section>

<style>
	:global(.hero-suggestion-dropdown) {
		background-color: #ffffff !important;
		color: #0f172a !important;
	}
	:global(.hero-suggestion-dropdown button) {
		background-color: #ffffff !important;
		color: #0f172a !important;
	}
	:global(.hero-suggestion-dropdown button:hover) {
		background-color: #ecfdf5 !important;
	}
	:global(.suggestion-main-text) {
		color: #0f172a !important;
		font-weight: 700 !important;
	}
	:global(.suggestion-sub-text) {
		color: #334155 !important;
		font-weight: 500 !important;
	}
	:global(.suggestion-header-text) {
		color: #1e293b !important;
		font-weight: 800 !important;
	}
	:global(.suggestion-badge-text) {
		color: #047857 !important;
		font-weight: 700 !important;
	}
	:global(.hero-search-input) {
		color: #0f172a !important;
	}
	:global(.hero-search-input::placeholder) {
		color: #64748b !important;
	}
</style>


