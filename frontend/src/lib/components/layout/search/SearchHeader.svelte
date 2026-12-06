<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Camera, Flame, Loader, Mic, MicOff, Search, X } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import VoiceGuidePopover from "$lib/components/shared/voice-guide-popover.svelte";
  import type { RestaurantItem } from "./types";

  interface Props {
    detectedFoods: string[];
    handleClose: (...args: any[]) => any;
    handleSearchSubmit: (...args: any[]) => any;
    inputEl: HTMLInputElement | null;
    isApiSearching: boolean;
    isImageSearching: boolean;
    isListening: boolean;
    restaurants: RestaurantItem[];
    searchQuery: string;
    startVoice: (...args: any[]) => any;
    stopVoice: (...args: any[]) => any;
    triggerImageUpload: (...args: any[]) => any;
    voiceSupported: boolean;
    imagePreviewUrl?: string | null;
    onClearImage?: () => void;
  }

  let {
    detectedFoods = $bindable(),
    handleClose,
    handleSearchSubmit,
    inputEl = $bindable(),
    isApiSearching,
    isImageSearching,
    isListening,
    restaurants,
    searchQuery = $bindable(),
    startVoice,
    stopVoice,
    triggerImageUpload,
    voiceSupported,
    imagePreviewUrl = null,
    onClearImage,
  }: Props = $props();

  let showVoiceGuide = $state(false);
  let hideGuideTimer: ReturnType<typeof setTimeout> | null = null;

  function openVoiceGuide() {
    if (hideGuideTimer) {
      clearTimeout(hideGuideTimer);
      hideGuideTimer = null;
    }
    showVoiceGuide = true;
  }

  function scheduleHideVoiceGuide() {
    if (hideGuideTimer) clearTimeout(hideGuideTimer);
    hideGuideTimer = setTimeout(() => {
      showVoiceGuide = false;
      hideGuideTimer = null;
    }, 260);
  }

  function closeVoiceGuideNow() {
    if (hideGuideTimer) {
      clearTimeout(hideGuideTimer);
      hideGuideTimer = null;
    }
    showVoiceGuide = false;
  }
</script>

		<!-- ── HEADER: Polished Search Bar + Paste-Ready Visual Search + Voice + Close ── -->
		<div class="p-3.5 sm:p-4 bg-white dark:bg-[#071913] border-b border-slate-100 dark:border-white/10 space-y-2 shrink-0">
			<div class="flex items-center gap-2">
				<!-- Search pill -->
				<div
					class="flex-1 min-w-0 relative flex items-center bg-slate-100/90 hover:bg-slate-100 dark:bg-white/[0.06] dark:hover:bg-white/[0.09] focus-within:bg-white dark:focus-within:bg-white/[0.09] focus-within:border-[#00EB79] focus-within:ring-2 focus-within:ring-[#00EB79]/25 rounded-2xl border border-slate-200/90 dark:border-white/15 transition-all px-3 py-2 shadow-2xs"
				>
					{#if imagePreviewUrl}
						<div class="relative mr-2 shrink-0 group">
							<img
								src={imagePreviewUrl}
								alt="Pasted food"
								class="w-7 h-7 rounded-lg object-cover border border-[#00EB79]/60 shadow-xs"
							/>
							{#if isImageSearching}
								<div class="absolute inset-0 rounded-lg bg-black/50 flex items-center justify-center">
									<Loader class="w-3.5 h-3.5 text-[#00EB79] animate-spin" />
								</div>
							{:else if onClearImage}
								<button
									type="button"
									onclick={onClearImage}
									aria-label="Remove image"
									class="absolute -top-1.5 -right-1.5 w-4 h-4 rounded-full bg-slate-900 text-white border border-white/20 flex items-center justify-center opacity-90 hover:bg-rose-600 cursor-pointer"
								>
									<X class="w-2.5 h-2.5" />
								</button>
							{/if}
						</div>
					{:else}
						<div
							class="w-7 h-7 rounded-xl bg-gradient-to-tr from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/30 text-[#00EB79] flex items-center justify-center shrink-0 shadow-2xs mr-2.5"
						>
							<Flame class="w-3.5 h-3.5" />
						</div>
					{/if}

					<input
						bind:this={inputEl}
						type="text"
						bind:value={searchQuery}
						oninput={() => {
							if (detectedFoods.length > 0) detectedFoods = [];
						}}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								handleSearchSubmit();
							}
						}}
						placeholder={i18n.isBangla
							? 'খাবার খুঁজুন বা ছবি পেস্ট করুন (Ctrl+V)...'
							: 'Search food, stores or paste image (Ctrl+V)...'}
						class="w-full min-w-0 bg-transparent text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-400/80 focus:outline-none"
					/>

					<div class="flex items-center gap-1 ml-1.5 shrink-0">
						{#if isApiSearching}
							<Loader class="w-4 h-4 text-[#00EB79] animate-spin mr-1" />
						{:else if searchQuery}
							<button
								type="button"
								onclick={() => {
									searchQuery = '';
									detectedFoods = [];
									onClearImage?.();
									inputEl?.focus();
								}}
								aria-label="Clear query"
								class="w-6 h-6 rounded-full bg-slate-200 dark:bg-white/10 hover:bg-slate-300 dark:hover:bg-white/20 text-slate-600 dark:text-slate-300 flex items-center justify-center transition-colors cursor-pointer"
							>
								<X class="w-3 h-3" />
							</button>

							<button
								type="button"
								onclick={() => handleSearchSubmit()}
								aria-label="Search"
								title={t('search_enter')}
								class="w-7 h-7 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] flex items-center justify-center transition-all cursor-pointer shadow-xs"
							>
								<Search class="w-3.5 h-3.5" />
							</button>
						{/if}

						<!-- Inline Visual Search button -->
						<button
							type="button"
							onclick={triggerImageUpload}
							disabled={isImageSearching}
							title={i18n.isBangla ? 'ছবি আপলোড বা Ctrl+V পেস্ট করুন' : 'Upload or Ctrl+V paste photo'}
							aria-label="Image search"
							class={[
								'h-8 px-2.5 rounded-xl flex items-center gap-1.5 text-xs font-bold transition-all cursor-pointer border',
								isImageSearching
									? 'bg-[#00EB79]/15 border-[#00EB79]/40 text-emerald-700 dark:text-[#00EB79]'
									: 'bg-white dark:bg-white/[0.07] border-slate-200/80 dark:border-white/10 text-slate-600 dark:text-slate-200 hover:border-[#00EB79]/50 hover:text-emerald-700 dark:hover:text-[#00EB79]'
							].join(' ')}
						>
							{#if isImageSearching}
								<Loader class="w-3.5 h-3.5 animate-spin text-[#00EB79]" />
							{:else}
								<Camera class="w-3.5 h-3.5" />
							{/if}
							<span class="hidden sm:inline">{i18n.isBangla ? 'ছবি' : 'Photo'}</span>
						</button>

						<!-- Inline Voice button with Guided Popover -->
						{#if voiceSupported}
							<div
								class="relative inline-flex"
								onmouseenter={openVoiceGuide}
								onmouseleave={scheduleHideVoiceGuide}
								onfocusin={openVoiceGuide}
								onfocusout={scheduleHideVoiceGuide}
							>
								<button
									type="button"
									onclick={isListening ? stopVoice : startVoice}
									aria-label="Voice search"
									class={[
										'w-8 h-8 rounded-xl flex items-center justify-center transition-all cursor-pointer border',
										isListening
											? 'bg-red-500 border-red-500 text-white animate-pulse shadow-md shadow-red-500/30'
											: 'bg-white dark:bg-white/[0.07] border-slate-200/80 dark:border-white/10 text-slate-500 dark:text-slate-300 hover:border-[#00EB79]/50 hover:text-emerald-700 dark:hover:text-[#00EB79]'
									].join(' ')}
								>
									{#if isListening}
										<MicOff class="w-3.5 h-3.5" />
									{:else}
										<Mic class="w-3.5 h-3.5" />
									{/if}
								</button>
								{#if showVoiceGuide || isListening}
									<VoiceGuidePopover
										align="right"
										onstart={isListening ? stopVoice : startVoice}
										onclose={closeVoiceGuideNow}
									/>
								{/if}
							</div>
						{/if}
					</div>
				</div>

				<!-- Close button -->
				<button
					type="button"
					onclick={handleClose}
					aria-label="Close search"
					class="w-10 h-10 rounded-2xl bg-slate-100 dark:bg-white/[0.07] hover:bg-slate-200 dark:hover:bg-white/15 border border-slate-200/70 dark:border-white/10 text-slate-500 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white flex items-center justify-center transition-colors shrink-0 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Subtle quick tip strip -->
			{#if !isImageSearching && !imagePreviewUrl && !searchQuery}
				<div class="flex items-center justify-between gap-2 px-1 text-[11px] text-slate-400 dark:text-slate-400/80">
					<span class="truncate">
						{i18n.isBangla
							? 'যেকোনো খাবারের ছবি কপি করে এখানে Ctrl+V চাপুন বা ড্র্যাগ করে ছাড়ুন'
							: 'Tip: Copy any food image and press Ctrl+V, or drag & drop it here'}
					</span>
					<kbd class="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded-md bg-slate-100 dark:bg-white/10 border border-slate-200 dark:border-white/15 text-[10px] font-mono text-slate-500 dark:text-slate-300 shrink-0">
						Ctrl+V
					</kbd>
				</div>
			{/if}
		</div>

