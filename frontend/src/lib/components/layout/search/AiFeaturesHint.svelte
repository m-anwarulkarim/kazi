<script lang="ts">
  import { Camera, Mic, Search, Sparkles } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    isListening: boolean;
    recognition: any;
    startVoice: (...args: any[]) => any;
    stopVoice: (...args: any[]) => any;
    triggerImageUpload: (...args: any[]) => any;
  }

  let {
    isListening,
    recognition,
    startVoice,
    stopVoice,
    triggerImageUpload,
  }: Props = $props();
</script>

				<!-- AI features hint (shown on initial state) -->
				<div class="p-4 bg-gradient-to-r from-violet-50 to-indigo-50 dark:from-emerald-950/40 dark:to-teal-950/40 mx-3 mb-3 rounded-2xl border border-violet-100 dark:border-emerald-900/40">
					<div class="text-xs font-bold text-[#00EB79] mb-2 flex items-center gap-1.5">
						<Sparkles class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'AI দিয়ে খুঁজুন' : 'Search with AI'}
					</div>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							onclick={isListening ? stopVoice : startVoice}
							class="flex items-center gap-2 p-2.5 bg-white dark:bg-slate-900 rounded-xl border border-violet-200 dark:border-slate-700 hover:border-[#00EB79] hover:shadow-sm transition-all group"
						>
							<div class="w-7 h-7 rounded-lg bg-[#00EB79]/10 text-[#00EB79] flex items-center justify-center shrink-0">
								<Mic class="w-3.5 h-3.5" />
							</div>
							<div class="text-left">
								<div class="text-[11px] font-bold text-slate-800 dark:text-white">{i18n.isBangla ? 'ভয়েসে বলুন' : 'Voice Search'}</div>
								<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'বাংলায় বলুন' : 'Speak naturally'}</div>
							</div>
						</button>
						<button
							type="button"
							onclick={triggerImageUpload}
							class="flex items-center gap-2 p-2.5 bg-white dark:bg-slate-900 rounded-xl border border-violet-200 dark:border-slate-700 hover:border-[#00EB79] hover:shadow-sm transition-all group"
						>
							<div class="w-7 h-7 rounded-lg bg-[#00EB79]/10 text-[#00EB79] flex items-center justify-center shrink-0">
								<Camera class="w-3.5 h-3.5" />
							</div>
							<div class="text-left">
								<div class="text-[11px] font-bold text-slate-800 dark:text-white">{i18n.isBangla ? 'ছবি দিয়ে খুঁজুন' : 'Photo Search'}</div>
								<div class="text-[10px] text-slate-400">{i18n.isBangla ? 'AI চিনবে' : 'AI recognition'}</div>
							</div>
						</button>
					</div>
				</div>
