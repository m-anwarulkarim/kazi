<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { ArrowUpRight, Loader2, MapPin, Mic, MicOff, Search, Sparkles } from 'lucide-svelte';
	import { DHAKA_PRESETS, statusBadgeText, type RidePreset } from '../_lib/ride-data';
	import { country } from '$lib/stores/country.svelte';
	import type { RideTrip, LocationSuggestion } from '../_lib/types';
	import { startSpeech, speechErrorMessage, isSpeechSupported, type SpeechSession } from '$lib/utils/speech';
	import VerticalAiHero, { type VerticalPromptPill } from '$lib/components/shared/VerticalAiHero.svelte';
	import { toast } from 'svelte-sonner';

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
		showHeroSuggestions = $bindable()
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

	let ridePrompts = $derived.by<VerticalPromptPill[]>(() => {
		const top = presets.slice(0, 2);
		const pills: VerticalPromptPill[] = top.map((p, idx) => ({
			emoji: idx === 0 ? '✈️' : '📍',
			mobileLabel: (isBn ? p.labelBn : p.label).split(' ')[0],
			label: isBn ? p.labelBn : p.label,
			onClick: () => pickHeroPreset(p)
		}));
		pills.push({
			emoji: '🚘',
			mobileLabel: isBn ? 'বুক করুন' : 'Book Ride',
			label: isBn ? 'ম্যাপে রাইড বুক করুন' : 'Open live ride map',
			highlight: true,
			onClick: () => scrollToElement('ride-booking-studio')
		});
		return pills;
	});
</script>

<VerticalAiHero
	badgeTitle="KAZI Rides AI"
	badgeDetail={isBn
		? `${country.current.name} · লাইভ GPS ও ৪-ডিজিট সেফটি পিন`
		: `${country.current.name} · Live GPS & 4-digit safety PIN`}
	title={t('book_168')}
	titleAccent={t('rides_taxis')}
	subtitle={isBn
		? 'গন্তব্য লিখুন বা ভয়েসে বলুন — সাথে সাথে ভাড়া দেখুন ও রাইড বুক করুন।'
		: 'Type or speak your destination for instant upfront fares and verified drivers.'}
	accent="sky"
	prompts={ridePrompts}
>
	{#snippet customConsole()}
		<div class="relative w-full">
			<div class="relative rounded-2xl p-[1.5px] bg-gradient-to-r from-sky-300/60 via-indigo-200/45 to-emerald-300/55 dark:from-sky-500/45 dark:via-slate-700/60 dark:to-emerald-500/40 shadow-[0_14px_40px_-14px_rgba(15,23,42,0.14)] dark:shadow-[0_16px_44px_-14px_rgba(0,0,0,0.6)]">
				<form
					onsubmit={handleHeroSearchSubmit}
					class="rounded-[14.5px] bg-white/95 dark:bg-slate-900/95 backdrop-blur-xl px-3 sm:px-4 py-2 sm:py-2.5 flex items-center gap-2"
				>
					<Sparkles class="w-4 h-4 sm:w-[18px] sm:h-[18px] text-sky-600 dark:text-sky-400 shrink-0" />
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
						class="flex-1 min-w-0 bg-transparent border-0 outline-none text-xs sm:text-[15px] font-medium text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 py-1.5"
					/>
					<div class="flex items-center gap-1.5 shrink-0">
						{#if isSpeechSupported()}
							<button
								type="button"
								onclick={toggleHeroVoice}
								title={isListeningHero ? t('ui_stop_voice') : t('ui_search_by_voice')}
								aria-label="Voice search destination"
								class="h-9 sm:h-10 px-2.5 rounded-xl border flex items-center justify-center gap-1 text-xs font-semibold transition-all shrink-0 cursor-pointer {isListeningHero
									? 'bg-red-500 border-red-500 text-white animate-pulse'
									: 'bg-white dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-200 hover:border-sky-300'}"
							>
								{#if isListeningHero}
									<MicOff class="w-3.5 h-3.5" />
								{:else}
									<Mic class="w-3.5 h-3.5" />
								{/if}
								<span class="hidden sm:inline">{isListeningHero ? 'Stop' : 'Voice'}</span>
							</button>
						{/if}
						<button
							type="submit"
							disabled={booking}
							aria-label="Search destination"
							class="h-9 sm:h-10 px-3.5 sm:px-4 rounded-xl bg-gradient-to-r from-[#059669] to-[#047857] hover:from-[#047857] hover:to-[#065F46] text-white font-bold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 shadow-sm shadow-emerald-600/25 transition-all shrink-0 cursor-pointer"
						>
							<Search class="w-3.5 h-3.5 sm:w-4 sm:h-4" />
							<span class="hidden sm:inline">{isBn ? 'খুঁজুন' : 'Find Ride'}</span>
						</button>
					</div>
				</form>
			</div>

			{#if showHeroSuggestions}
				<div
					class="absolute left-0 right-0 top-[calc(100%+10px)] rounded-2xl bg-white dark:bg-slate-900 shadow-[0_24px_60px_-12px_rgba(15,23,42,0.28)] border border-slate-200/90 dark:border-slate-700/80 p-3 sm:p-4 z-40 text-left max-h-[360px] overflow-y-auto"
				>
					{#if isSearchingHero}
						<div class="py-5 px-4 text-sm text-slate-600 dark:text-slate-300 flex items-center justify-center gap-2.5">
							<Loader2 class="w-4 h-4 animate-spin text-emerald-600" />
							<span class="font-semibold">{t('searching_address')}...</span>
						</div>
					{:else if heroSuggestions.length > 0}
						<div class="flex items-center justify-between px-2.5 py-1.5 border-b border-slate-100 dark:border-slate-800 mb-2">
							<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-500 dark:text-slate-400">
								{t('search_results')}
							</span>
							<span class="text-[11px] font-bold text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-500/15 px-2.5 py-0.5 rounded-full">
								{heroSuggestions.length} {t('ui_results')}
							</span>
						</div>
						<div class="space-y-1">
							{#each heroSuggestions as item}
								{@const parsed = parseAddress(item.display_name)}
								<button
									type="button"
									onmousedown={() => selectHeroSuggestion(item)}
									class="group w-full flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-emerald-50/70 dark:hover:bg-emerald-500/10 transition-colors cursor-pointer text-left"
								>
									<div class="w-8 h-8 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 flex items-center justify-center shrink-0">
										<MapPin class="w-4 h-4" />
									</div>
									<div class="flex-1 min-w-0">
										<div class="text-sm font-bold text-slate-900 dark:text-white truncate">{parsed.title}</div>
										{#if parsed.subtitle}
											<div class="text-xs text-slate-500 dark:text-slate-400 truncate">{parsed.subtitle}</div>
										{/if}
									</div>
									<ArrowUpRight class="w-4 h-4 text-slate-400 group-hover:text-emerald-600 shrink-0" />
								</button>
							{/each}
						</div>
					{:else}
						<div class="px-2.5 py-1.5 border-b border-slate-100 dark:border-slate-800 mb-2">
							<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-500 dark:text-slate-400">
								{t('ui_popular_destinations_in', { p0: country.current.name })}
							</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
							{#each presets as preset}
								<button
									type="button"
									onmousedown={() => pickHeroPreset(preset)}
									class="group flex items-center gap-2.5 px-3 py-2 rounded-xl bg-slate-50/80 dark:bg-slate-800/70 hover:bg-emerald-50 dark:hover:bg-emerald-500/15 border border-slate-200/60 dark:border-slate-700/60 text-left transition-colors cursor-pointer"
								>
									<MapPin class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
									<span class="flex-1 text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100 truncate">
										{isBn ? preset.labelBn : preset.label}
									</span>
									<ArrowUpRight class="w-3.5 h-3.5 text-slate-400 group-hover:text-emerald-600 shrink-0" />
								</button>
							{/each}
						</div>
					{/if}
				</div>
			{/if}
		</div>
	{/snippet}

	{#snippet extraActions()}
		{#if activeRide}
			<button
				type="button"
				onclick={() => scrollToElement('ride-booking-studio')}
				class="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-[#059669] hover:bg-[#047857] text-white text-xs font-bold shadow-sm transition-colors cursor-pointer"
			>
				<span class="w-2 h-2 rounded-full bg-white animate-ping"></span>
				<span>View active ride ({statusBadgeText(activeRide.status)}) →</span>
			</button>
		{/if}
	{/snippet}
</VerticalAiHero>
