<script lang="ts">
	import { onDestroy } from 'svelte';
	import { fly } from 'svelte/transition';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { heroShowcaseStore, type HeroAIPrompt } from '$lib/stores/hero-showcase.svelte';
	import { Sparkles, X } from 'lucide-svelte';

	interface Props {
		enabled?: boolean;
		dockSide?: 'left' | 'right';
		onSelectPrompt: (promptText: string) => void;
	}

	let { enabled = true, dockSide = 'right', onSelectPrompt }: Props = $props();

	let muted = $state(false);
	let activePrompt = $state<HeroAIPrompt | null>(null);
	let promptCursor = 0;

	let startTimer: ReturnType<typeof setTimeout> | null = null;
	let hideTimer: ReturnType<typeof setTimeout> | null = null;
	let nextTimer: ReturnType<typeof setTimeout> | null = null;

	function clearAll() {
		if (startTimer) { clearTimeout(startTimer); startTimer = null; }
		if (hideTimer) { clearTimeout(hideTimer); hideTimer = null; }
		if (nextTimer) { clearTimeout(nextTimer); nextTimer = null; }
	}

	function showNextPrompt() {
		if (!enabled || muted) return;
		const cfg = heroShowcaseStore.config;
		if (!cfg || !cfg.ai_prompt_enabled || !cfg.ai_prompts?.length) {
			activePrompt = null;
			return;
		}
		const list = cfg.ai_prompts;
		activePrompt = list[promptCursor % list.length];
		promptCursor = (promptCursor + 1) % list.length;

		const displayMs = Math.max(3, cfg.ai_prompt_display_seconds || 7) * 1000;
		const gapMs = Math.max(8, cfg.ai_prompt_interval_seconds || 24) * 1000;

		hideTimer = setTimeout(() => {
			activePrompt = null;
			nextTimer = setTimeout(() => showNextPrompt(), gapMs);
		}, displayMs);
	}

	$effect(() => {
		if (!enabled) return;
		const cc = (country.code || '').toUpperCase();
		void heroShowcaseStore.load(cc);
	});

	$effect(() => {
		const cfg = heroShowcaseStore.config;
		if (!enabled || muted || !cfg || !cfg.ai_prompt_enabled || !cfg.ai_prompts?.length) {
			clearAll();
			activePrompt = null;
			return;
		}
		clearAll();
		const initMs = Math.max(1, cfg.ai_prompt_initial_delay_seconds || 4) * 1000;
		startTimer = setTimeout(() => showNextPrompt(), initMs);
		return () => clearAll();
	});

	onDestroy(() => {
		clearAll();
	});

	function handleClick() {
		if (!activePrompt) return;
		const toSend = (activePrompt.send_prompt || activePrompt.text).trim();
		activePrompt = null;
		clearAll();
		onSelectPrompt(toSend);
	}

	function handleMute(e: MouseEvent) {
		e.stopPropagation();
		muted = true;
		activePrompt = null;
		clearAll();
	}

	const displayText = $derived.by(() => {
		if (!activePrompt) return '';
		return i18n.isBangla && activePrompt.text_bn ? activePrompt.text_bn : activePrompt.text;
	});
</script>

{#if enabled && !muted && activePrompt && displayText}
	<div
		transition:fly={{ y: 10, duration: 220 }}
		class="fixed z-30 bottom-[136px] lg:bottom-[92px] {dockSide === 'left' ? 'left-4 sm:left-6' : 'right-4 sm:right-6'} max-w-[260px] sm:max-w-[290px] print:hidden"
	>
		<div class="relative rounded-2xl bg-white/96 dark:bg-slate-900/96 backdrop-blur-xl border border-indigo-200/90 dark:border-indigo-500/40 shadow-[0_14px_36px_-10px_rgba(91,77,255,0.32)] p-3 pr-8">
			<button
				type="button"
				onclick={handleMute}
				aria-label="Dismiss AI suggestion"
				class="absolute top-2 right-2 w-5 h-5 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-700 dark:hover:text-white flex items-center justify-center transition-colors cursor-pointer"
			>
				<X class="w-3 h-3" />
			</button>

			<button
				type="button"
				onclick={handleClick}
				class="w-full text-left flex items-start gap-2 cursor-pointer group"
			>
				<span class="mt-0.5 w-6 h-6 rounded-full bg-gradient-to-br from-[#5B4DFF] to-emerald-400 text-white flex items-center justify-center shrink-0 shadow-xs">
					<Sparkles class="w-3.5 h-3.5" />
				</span>
				<span class="min-w-0">
					<span class="block text-[10px] font-extrabold uppercase tracking-wider text-indigo-600 dark:text-indigo-300 mb-0.5">
						KAZI AI
					</span>
					<span class="block text-xs font-semibold text-slate-800 dark:text-slate-100 leading-snug group-hover:text-indigo-600 dark:group-hover:text-emerald-300 transition-colors">
						{displayText}
					</span>
				</span>
			</button>
		</div>
	</div>
{/if}
