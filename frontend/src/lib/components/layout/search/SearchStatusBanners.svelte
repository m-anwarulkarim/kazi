<script lang="ts">
  import { Loader, Mic, Sparkles } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { DishItem } from "./types";

  interface Props {
    detectedFoods: string[];
    dishes: DishItem[];
    isImageSearching: boolean;
    isListening: boolean;
    micPermissionBlocked: boolean;
    startVoice: (...args: any[]) => any;
    stopVoice: (...args: any[]) => any;
    toggleVoiceLang: (...args: any[]) => any;
    voiceLang: 'bn-BD' | 'en-US';
  }

  let {
    detectedFoods,
    dishes,
    isImageSearching,
    isListening,
    micPermissionBlocked = $bindable(),
    startVoice,
    stopVoice,
    toggleVoiceLang,
    voiceLang,
  }: Props = $props();
</script>

		<!-- ── Image searching indicator ── -->
		{#if isImageSearching}
			<div class="px-4 py-2.5 bg-violet-50 dark:bg-violet-950/40 border-b border-violet-100 dark:border-violet-900/50 flex items-center gap-2 shrink-0">
				<Loader class="w-4 h-4 text-[#00EB79] dark:text-violet-400 animate-spin shrink-0" />
				<span class="text-xs text-[#00EB79] dark:text-violet-300 font-bold">
					{i18n.isBangla ? 'AI ছবি বিশ্লেষণ করছে... খাবার শনাক্ত করা হচ্ছে...' : 'AI is analyzing the image... detecting dishes...'}
				</span>
			</div>
		{/if}

		<!-- ── AI-detected foods label ── -->
		{#if detectedFoods.length > 0}
			<div class="px-4 py-2 bg-violet-50 border-b border-violet-100 flex items-center gap-2 shrink-0">
				<Sparkles class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
				<span class="text-xs text-[#00EB79] font-semibold">{i18n.isBangla ? 'AI ধরেছে:' : 'AI detected:'}</span>
				<div class="flex flex-wrap gap-1">
					{#each detectedFoods as food}
						<span class="text-[11px] bg-[#00EB79]/10 text-[#00EB79] font-bold px-2 py-0.5 rounded-full">
							{food}
						</span>
					{/each}
				</div>
			</div>
		{/if}

		<!-- ── Voice listening indicator ── -->
		{#if isListening}
			<div class="px-4 py-2.5 bg-red-50 dark:bg-red-950/40 border-b border-red-100 dark:border-red-900/50 flex items-center justify-between gap-2 shrink-0">
				<div class="flex items-center gap-2">
					<div class="w-2.5 h-2.5 rounded-full bg-red-500 animate-ping"></div>
					<span class="text-xs text-red-600 dark:text-red-400 font-bold">
						{voiceLang === 'bn-BD' ? 'শুনছি... বাংলায় বলুন' : 'Listening... Speak in English'}
					</span>
				</div>
				<div class="flex items-center gap-1.5">
					<button
						type="button"
						onclick={toggleVoiceLang}
						class="px-2.5 py-1 rounded-lg bg-white dark:bg-slate-800 text-[11px] font-bold border border-red-200 dark:border-red-800 text-slate-700 dark:text-slate-200 hover:bg-red-100 dark:hover:bg-red-900/40 transition-colors cursor-pointer shadow-2xs"
						title={i18n.isBangla ? 'ভাষা পরিবর্তন করতে ক্লিক করুন' : 'Click to switch language'}
					>
						{voiceLang === 'bn-BD' ? '🗣️ বাংলা' : '🗣️ English'}
					</button>
					<button
						type="button"
						onclick={stopVoice}
						class="px-2.5 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white text-[11px] font-bold transition-colors cursor-pointer shadow-2xs"
					>
						{i18n.isBangla ? 'থামান' : 'Stop'}
					</button>
				</div>
			</div>
		{/if}

		<!-- ── Mic Blocked Helper Banner ── -->
		{#if micPermissionBlocked}
			<div class="px-4 py-3 bg-amber-50 dark:bg-amber-950/40 border-b border-amber-200 dark:border-amber-800 text-xs text-amber-900 dark:text-amber-200 flex items-start justify-between gap-2.5 shrink-0">
				<div class="flex items-start gap-2.5">
					<span class="text-base leading-none shrink-0 mt-0.5">🔒</span>
					<div class="space-y-1.5">
						<p class="font-bold text-amber-900 dark:text-amber-100">
							{i18n.isBangla ? 'মাইক্রোফোন অনুমতি প্রয়োজন:' : 'Microphone permission required:'}
						</p>
						<ol class="list-decimal list-inside text-[11px] text-amber-800 dark:text-amber-300 space-y-0.5">
							{#if i18n.isBangla}
								<li>অ্যাড্রেস বারের শুরুতে থাকা <b>(i)</b> বা তালার আইকন থেকে <b>Microphone: Allow</b> করুন</li>
								<li>অথবা নিচের বাটনে ক্লিক করে ব্রাউজারকে সরাসরি অনুমতি দিন</li>
							{:else}
								<li>Click the <b>(i)</b> or lock icon in the address bar and set <b>Microphone: Allow</b></li>
								<li>Or click the button below to grant permission directly</li>
							{/if}
						</ol>
						<button
							type="button"
							onclick={startVoice}
							class="inline-flex items-center gap-1.5 px-3 py-1 rounded-lg bg-violet-600 hover:bg-violet-700 text-white font-bold text-xs shadow-xs transition-colors cursor-pointer"
						>
							<Mic class="w-3.5 h-3.5" />
							<span>{i18n.isBangla ? 'মাইক্রোফোন চালু করুন (Allow)' : 'Allow Microphone'}</span>
						</button>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (micPermissionBlocked = false)}
					class="text-amber-600 hover:text-amber-900 font-bold text-xs p-1 cursor-pointer"
					aria-label="Close message"
				>
					✕
				</button>
			</div>
		{/if}
