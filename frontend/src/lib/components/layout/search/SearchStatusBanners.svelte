<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Loader, Mic, Sparkles, Languages, Lock, X } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { DishItem } from "./types";

  interface Props {
    detectedFoods: string[];
    dishes: DishItem[];
    isImageSearching: boolean;
    isListening: boolean;
    isTranscribingVoice?: boolean;
    voiceAudioLevel?: number;
    micSilentWarning?: boolean;
    searchQuery?: string;
    micPermissionBlocked: boolean;
    startVoice: (...args: any[]) => any;
    stopVoice: (...args: any[]) => any;
    toggleVoiceLang: (...args: any[]) => any;
    onSelectDetectedFood?: (food: string) => void;
    voiceLang: 'bn-BD' | 'en-US';
    imagePreviewUrl?: string | null;
    onClearImage?: () => void;
  }

  let {
    detectedFoods,
    dishes,
    isImageSearching,
    isListening,
    isTranscribingVoice = false,
    voiceAudioLevel = 0,
    micSilentWarning = false,
    searchQuery = '',
    micPermissionBlocked = $bindable(),
    startVoice,
    stopVoice,
    toggleVoiceLang,
    onSelectDetectedFood,
    voiceLang,
    imagePreviewUrl = null,
    onClearImage,
  }: Props = $props();
</script>

		<!-- ── Image searching indicator with smooth preview ── -->
		{#if isImageSearching}
			<div class="px-4 py-3 bg-emerald-50 dark:bg-emerald-950/40 border-b border-emerald-100 dark:border-emerald-900/50 flex items-center gap-3 shrink-0">
				{#if imagePreviewUrl}
					<img
						src={imagePreviewUrl}
						alt="Analyzing"
						class="w-10 h-10 rounded-xl object-cover border border-[#00EB79]/60 shadow-xs shrink-0 animate-pulse"
					/>
				{/if}
				<div class="min-w-0 flex-1 space-y-1.5">
					<div class="flex items-center gap-2">
						<Loader class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79] animate-spin shrink-0" />
						<span class="text-xs text-emerald-700 dark:text-[#00EB79] font-bold truncate">
							{t('ai_is_analyzing_the_image_detecting_dishes')}
						</span>
					</div>
					<div class="h-1 w-full rounded-full bg-emerald-200/70 dark:bg-emerald-900/60 overflow-hidden">
						<div class="h-full w-1/2 rounded-full bg-[#00EB79] animate-pulse"></div>
					</div>
				</div>
			</div>
		{/if}

		<!-- ── AI-detected foods label (clickable keywords + thumbnail) ── -->
		{#if detectedFoods.length > 0}
			<div class="px-4 py-2.5 bg-emerald-50/90 dark:bg-emerald-950/40 border-b border-emerald-100 dark:border-emerald-900/50 flex items-center justify-between gap-2.5 shrink-0">
				<div class="flex items-center flex-wrap gap-2 min-w-0">
					{#if imagePreviewUrl}
						<img
							src={imagePreviewUrl}
							alt="Matched"
							class="w-8 h-8 rounded-lg object-cover border border-[#00EB79]/50 shrink-0"
						/>
					{/if}
					<Sparkles class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79] shrink-0" />
					<span class="text-xs text-emerald-700 dark:text-[#00EB79] font-semibold">{t('ai_detected')}</span>
					<div class="flex flex-wrap gap-1.5">
						{#each detectedFoods as food}
							<button
								type="button"
								onclick={() => onSelectDetectedFood?.(food)}
								class="text-[11px] bg-white dark:bg-emerald-900/50 hover:bg-[#00EB79] text-emerald-700 dark:text-[#00EB79] hover:text-[#04110D] border border-emerald-200 dark:border-emerald-700/60 font-bold px-2.5 py-0.5 rounded-full transition-colors cursor-pointer"
							>
								{food}
							</button>
						{/each}
					</div>
				</div>
				{#if onClearImage}
					<button
						type="button"
						onclick={onClearImage}
						aria-label="Clear image results"
						class="p-1 rounded-lg text-emerald-700/70 dark:text-emerald-300/70 hover:text-emerald-900 dark:hover:text-white cursor-pointer shrink-0"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>
		{/if}

		<!-- ── Voice listening / transcribing indicator ── -->
		{#if isListening || isTranscribingVoice}
			<div class="px-4 py-2.5 bg-red-50 dark:bg-red-950/40 border-b border-red-100 dark:border-red-900/50 flex items-center justify-between gap-2 shrink-0">
				<div class="flex items-center gap-2 min-w-0">
					{#if isTranscribingVoice}
						<Loader class="w-4 h-4 text-red-600 dark:text-red-400 animate-spin shrink-0" />
						<span class="text-xs text-red-600 dark:text-red-400 font-bold truncate">
							{t('processing_your_voice')}
						</span>
					{:else}
						<div class="flex items-end gap-0.5 h-4 shrink-0" aria-hidden="true">
							{#each [0.45, 0.85, 1, 0.7, 0.5] as weight}
								<span
									class="w-0.5 rounded-full bg-red-500 dark:bg-red-400 transition-all duration-100"
									style="height: {Math.max(25, Math.min(100, Math.round(25 + voiceAudioLevel * weight * 75)))}%"
								></span>
							{/each}
						</div>
						<div class="min-w-0">
							<span class="block text-xs text-red-600 dark:text-red-400 font-bold truncate">
								{#if searchQuery.trim()}
									“{searchQuery}”
								{:else}
									{voiceLang === 'bn-BD' ? t('listening_bangla_or_english') : t('listening_speak_now')}
								{/if}
							</span>
							{#if micSilentWarning}
								<span class="block text-[10px] text-amber-700 dark:text-amber-300 font-medium truncate">
									{t('no_mic_sound_detected_check_microphone')}
								</span>
							{/if}
						</div>
					{/if}
				</div>
				<div class="flex items-center gap-1.5">
					<button
						type="button"
						onclick={toggleVoiceLang}
						class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 text-[11px] font-bold border border-red-200 dark:border-red-800 text-slate-700 dark:text-slate-200 hover:bg-red-100 dark:hover:bg-red-900/40 transition-colors cursor-pointer shadow-2xs"
						title={t('click_to_switch_language')}
					>
						<Languages class="h-3.5 w-3.5" strokeWidth={2} aria-hidden="true" />{voiceLang === 'bn-BD' ? 'BN' : 'EN'}
					</button>
					<button
						type="button"
						onclick={stopVoice}
						class="px-2.5 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white text-[11px] font-bold transition-colors cursor-pointer shadow-2xs"
					>
						{t('stop')}
					</button>
				</div>
			</div>
		{/if}

		<!-- ── Mic Blocked Helper Banner ── -->
		{#if micPermissionBlocked}
			<div class="px-4 py-3 bg-amber-50 dark:bg-amber-950/40 border-b border-amber-200 dark:border-amber-800 text-xs text-amber-900 dark:text-amber-200 flex items-start justify-between gap-2.5 shrink-0">
				<div class="flex items-start gap-2.5">
					<Lock class="h-4 w-4 shrink-0 mt-0.5" strokeWidth={2} aria-hidden="true" />
					<div class="space-y-1.5">
						<p class="font-bold text-amber-900 dark:text-amber-100">
							{t('microphone_permission_required')}
						</p>
						<ol class="list-decimal list-inside text-[11px] text-amber-800 dark:text-amber-300 space-y-0.5">
							<li>{@html t('click_lock_icon_and_set_microphone_allow')}</li>
							<li>{t('or_click_the_button_below_to_grant_permission')}</li>
							<li class="text-[10px] italic text-amber-700 dark:text-amber-400 mt-1">{t('note_close_other_mic_apps_like_voip_zoom_meet')}</li>
						</ol>
						<button
							type="button"
							onclick={startVoice}
							class="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg bg-violet-600 hover:bg-violet-700 text-white font-bold text-xs shadow-xs transition-colors cursor-pointer"
						>
							<Mic class="w-3.5 h-3.5" />
							<span>{t('allow_microphone')}</span>
						</button>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (micPermissionBlocked = false)}
					class="text-amber-600 hover:text-amber-900 font-bold text-xs p-1 cursor-pointer"
					aria-label="Close message"
				>
					<X class="h-3.5 w-3.5" strokeWidth={2.4} aria-hidden="true" />
				</button>
			</div>
		{/if}
