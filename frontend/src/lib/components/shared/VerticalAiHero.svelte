<script lang="ts">
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { imageFromClipboard } from '$lib/utils/clipboard-image';
	import { Camera, ChevronDown, MapPin, Mic, Search, Sparkles, X } from 'lucide-svelte';

	export interface VerticalPromptPill {
		emoji?: string;
		mobileLabel: string;
		label: string;
		highlight?: boolean;
		onClick: () => void;
	}

	export type VerticalAccent = 'emerald' | 'indigo' | 'teal' | 'sky';

	interface Props {
		badgeTitle: string;
		badgeDetail: string;
		title: string;
		titleAccent?: string;
		subtitle?: string;
		accent?: VerticalAccent;
		compact?: boolean;
		showSearch?: boolean;
		query?: string;
		placeholder?: string;
		ctaLabel?: string;
		showAssistButtons?: boolean;
		locationLabel?: string;
		onLocationClick?: () => void;
		onSearchSubmit?: (q: string) => void;
		onClearSearch?: () => void;
		prompts?: VerticalPromptPill[];
		customConsole?: Snippet;
		extraActions?: Snippet;
	}

	let {
		badgeTitle,
		badgeDetail,
		title,
		titleAccent = '',
		subtitle = '',
		accent = 'emerald',
		compact = false,
		showSearch = true,
		query = $bindable(''),
		placeholder = 'Ask KAZI or search...',
		ctaLabel = 'Ask KAZI',
		showAssistButtons = true,
		locationLabel = '',
		onLocationClick,
		onSearchSubmit,
		onClearSearch,
		prompts = [],
		customConsole,
		extraActions
	}: Props = $props();

	const auroraLeft = $derived.by(() => {
		if (accent === 'indigo') return 'bg-indigo-200/45 dark:bg-indigo-500/14';
		if (accent === 'teal') return 'bg-teal-200/45 dark:bg-teal-500/14';
		if (accent === 'sky') return 'bg-sky-200/45 dark:bg-sky-500/14';
		return 'bg-emerald-200/45 dark:bg-emerald-500/12';
	});

	const auroraRight = $derived.by(() => {
		if (accent === 'indigo') return 'bg-emerald-200/35 dark:bg-emerald-500/12';
		if (accent === 'teal') return 'bg-indigo-200/35 dark:bg-indigo-500/14';
		if (accent === 'sky') return 'bg-indigo-200/40 dark:bg-indigo-500/14';
		return 'bg-indigo-200/40 dark:bg-indigo-500/14';
	});

	const dotClass = $derived.by(() => {
		if (accent === 'indigo') return 'bg-indigo-500';
		if (accent === 'teal') return 'bg-teal-500';
		if (accent === 'sky') return 'bg-sky-500';
		return 'bg-[#10B981]';
	});

	const pingClass = $derived.by(() => {
		if (accent === 'indigo') return 'bg-indigo-400';
		if (accent === 'teal') return 'bg-teal-400';
		if (accent === 'sky') return 'bg-sky-400';
		return 'bg-emerald-400';
	});

	const ringGradient = $derived.by(() => {
		if (accent === 'indigo') return 'from-indigo-400/50 via-violet-300/40 to-emerald-300/45 dark:from-indigo-500/45 dark:via-slate-700/60 dark:to-emerald-500/35';
		if (accent === 'teal') return 'from-teal-300/55 via-emerald-200/40 to-indigo-300/45 dark:from-teal-500/40 dark:via-slate-700/60 dark:to-indigo-500/40';
		if (accent === 'sky') return 'from-sky-300/55 via-indigo-200/40 to-emerald-300/45 dark:from-sky-500/40 dark:via-slate-700/60 dark:to-indigo-500/40';
		return 'from-emerald-300/55 via-teal-200/40 to-indigo-300/50 dark:from-emerald-500/40 dark:via-slate-700/60 dark:to-indigo-500/40';
	});

	const accentTextClass = $derived.by(() => {
		if (accent === 'indigo') return 'text-indigo-600 dark:text-indigo-400';
		if (accent === 'teal') return 'text-teal-600 dark:text-teal-400';
		if (accent === 'sky') return 'text-sky-600 dark:text-sky-400';
		return 'text-[#059669] dark:text-[#00EB79]';
	});

	function handleFormSubmit(e: Event) {
		e.preventDefault();
		if (onSearchSubmit) {
			onSearchSubmit(query);
		} else {
			const q = query.trim();
			void goto(q ? `/search?q=${encodeURIComponent(q)}` : '/search');
		}
	}

	function handlePaste(e: ClipboardEvent) {
		const imgFile = imageFromClipboard(e);
		if (!imgFile) return;
		e.preventDefault();
		searchModal.openWithImageFile(imgFile);
	}

	function handleClear() {
		query = '';
		onClearSearch?.();
	}
</script>

<section
	class="relative w-full overflow-x-clip bg-[#FAFBFE] dark:bg-[#060D14] border-b border-slate-200/70 dark:border-slate-800/80 {compact ? 'py-7 sm:py-10' : 'py-8 sm:py-14 lg:py-16'} px-4 sm:px-6 lg:px-8"
>
	<!-- Layer 1: Architectural Micro-Grid with intersection dots + radial fade -->
	<div
		aria-hidden="true"
		class="pointer-events-none absolute inset-0 opacity-90 dark:opacity-45"
		style="
			background-image:
				radial-gradient(circle, rgba(148, 163, 184, 0.34) 1px, transparent 1px),
				linear-gradient(to right, rgba(148, 163, 184, 0.12) 1px, transparent 1px),
				linear-gradient(to bottom, rgba(148, 163, 184, 0.12) 1px, transparent 1px);
			background-size: 40px 40px;
			mask-image: radial-gradient(ellipse 85% 80% at 50% 45%, #000 55%, transparent 100%);
			-webkit-mask-image: radial-gradient(ellipse 85% 80% at 50% 45%, #000 55%, transparent 100%);
		"
	></div>

	<!-- Ambient Radial Aurora Glows -->
	<div
		aria-hidden="true"
		class="pointer-events-none absolute -top-16 left-1/2 -translate-x-[68%] h-[300px] w-[380px] rounded-full {auroraLeft} blur-[95px]"
	></div>
	<div
		aria-hidden="true"
		class="pointer-events-none absolute top-10 left-1/2 translate-x-[12%] h-[300px] w-[380px] rounded-full {auroraRight} blur-[105px]"
	></div>

	<div class="relative z-10 max-w-5xl mx-auto flex flex-col items-center text-center">
		<!-- Layer 2: Status Pill -->
		<div
			class="inline-flex items-center gap-2 rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white/88 dark:bg-slate-900/82 backdrop-blur-md px-3 sm:px-3.5 py-1 sm:py-1.5 text-[11px] sm:text-xs font-medium text-slate-600 dark:text-slate-300 shadow-[0_4px_18px_-6px_rgba(16,185,129,0.2)] mb-3.5 sm:mb-5 max-w-full"
		>
			<span class="relative flex h-2 w-2 shrink-0">
				<span class="animate-ping absolute inline-flex h-full w-full rounded-full {pingClass} opacity-75"></span>
				<span class="relative inline-flex rounded-full h-2 w-2 {dotClass}"></span>
			</span>
			<span class="truncate">
				<strong class="font-bold text-slate-800 dark:text-white">{badgeTitle}</strong>
				{#if badgeDetail}
					<span class="mx-1 text-slate-300 dark:text-slate-600">·</span>
					{badgeDetail}
				{/if}
			</span>
		</div>

		<!-- Layer 3: Editorial Headline -->
		<h1 class="{compact ? 'text-[24px] sm:text-4xl lg:text-[42px]' : 'text-[26px] sm:text-5xl lg:text-[50px]'} font-extrabold tracking-tight text-slate-900 dark:text-white leading-[1.13] max-w-3xl">
			{title}{#if titleAccent}{' '}<span class={accentTextClass}>{titleAccent}</span>{/if}
		</h1>

		{#if subtitle}
			<p class="mt-2.5 sm:mt-3 text-xs sm:text-[15px] text-slate-600 dark:text-slate-300/90 max-w-2xl leading-relaxed font-medium">
				{subtitle}
			</p>
		{/if}

		<!-- Layer 4: Elevated AI Command Console (Custom or Standard) -->
		{#if customConsole}
			<div class="w-full max-w-3xl mx-auto mt-5 sm:mt-7">
				{@render customConsole()}
			</div>
		{:else if showSearch}
			<div class="w-full max-w-3xl mx-auto mt-5 sm:mt-7">
				<div class="relative rounded-2xl p-[1.5px] bg-gradient-to-r {ringGradient} shadow-[0_14px_40px_-14px_rgba(15,23,42,0.14)] dark:shadow-[0_16px_44px_-14px_rgba(0,0,0,0.6)]">
					<form
						onsubmit={handleFormSubmit}
						role="search"
						class="rounded-[14.5px] bg-white/95 dark:bg-slate-900/95 backdrop-blur-xl px-2.5 sm:px-3.5 py-2 sm:py-2.5 flex items-center gap-1.5 sm:gap-2"
					>
						{#if locationLabel && onLocationClick}
							<button
								type="button"
								onclick={onLocationClick}
								class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl bg-slate-100/90 dark:bg-slate-800 hover:bg-emerald-50 dark:hover:bg-emerald-500/15 border border-slate-200/80 dark:border-slate-700 text-slate-800 dark:text-slate-100 text-xs font-semibold shrink-0 transition-colors cursor-pointer"
							>
								<MapPin class="w-3.5 h-3.5 text-[#059669] dark:text-[#00EB79] shrink-0" />
								<span class="truncate max-w-[78px] sm:max-w-[120px]">{locationLabel}</span>
								<ChevronDown class="w-3 h-3 text-slate-400 shrink-0" />
							</button>
							<span class="w-px h-5 bg-slate-200 dark:bg-slate-700 shrink-0 hidden sm:block" aria-hidden="true"></span>
						{:else}
							<Sparkles class="w-4 h-4 sm:w-[18px] sm:h-[18px] text-indigo-500 dark:text-emerald-400 shrink-0 ml-1" />
						{/if}

						<input
							type="text"
							bind:value={query}
							onpaste={handlePaste}
							{placeholder}
							class="flex-1 min-w-0 bg-transparent border-0 outline-none text-xs sm:text-[15px] font-medium text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 px-1.5 py-1.5"
						/>

						{#if query}
							<button
								type="button"
								onclick={handleClear}
								aria-label="Clear search"
								class="w-7 h-7 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-700 dark:hover:text-white flex items-center justify-center shrink-0 cursor-pointer"
							>
								<X class="w-3.5 h-3.5" />
							</button>
						{/if}

						{#if showAssistButtons}
							<button
								type="button"
								onclick={() => searchModal.openWithVoice()}
								aria-label="Voice search"
								title="Voice search"
								class="hidden sm:inline-flex items-center gap-1 h-9 px-2.5 rounded-xl border border-slate-200/90 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:border-emerald-300 text-slate-600 dark:text-slate-200 text-xs font-semibold transition-colors cursor-pointer shrink-0"
							>
								<Mic class="w-3.5 h-3.5" />
								<span class="hidden md:inline">Voice</span>
							</button>
							<button
								type="button"
								onclick={() => searchModal.open()}
								aria-label="Photo search"
								title="Photo search"
								class="hidden sm:inline-flex items-center gap-1 h-9 px-2.5 rounded-xl border border-slate-200/90 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:border-indigo-300 text-slate-600 dark:text-slate-200 text-xs font-semibold transition-colors cursor-pointer shrink-0"
							>
								<Camera class="w-3.5 h-3.5" />
								<span class="hidden md:inline">Photo</span>
							</button>
						{/if}

						<button
							type="submit"
							class="h-9 sm:h-10 px-3 sm:px-4 rounded-xl bg-gradient-to-r from-[#059669] to-[#047857] hover:from-[#047857] hover:to-[#065F46] text-white font-bold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 shadow-sm shadow-emerald-600/25 active:scale-[0.98] transition-all shrink-0 cursor-pointer"
						>
							<Search class="w-3.5 h-3.5 sm:w-4 sm:h-4" />
							<span class="hidden sm:inline">{ctaLabel}</span>
						</button>
					</form>
				</div>
			</div>
		{/if}

		<!-- Layer 5: 3 Prompt Pills (Zero horizontal scrollbar on mobile!) -->
		{#if prompts.length > 0}
			<div class="mt-4 w-full max-w-3xl mx-auto grid grid-cols-3 sm:flex sm:flex-wrap items-center sm:justify-center gap-1.5 sm:gap-2.5">
				{#each prompts.slice(0, 3) as p}
					<button
						type="button"
						onclick={p.onClick}
						class="justify-center whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-full border {p.highlight
							? 'border-indigo-300/80 bg-indigo-50/80 text-indigo-700 dark:border-indigo-500/40 dark:bg-indigo-500/15 dark:text-indigo-200'
							: 'border-slate-200/90 dark:border-slate-700/80 bg-white/92 dark:bg-slate-900/85 text-slate-700 dark:text-slate-200'} hover:border-emerald-300 dark:hover:border-emerald-500/50 hover:-translate-y-0.5 px-2 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-semibold shadow-2xs transition-all cursor-pointer"
					>
						{#if p.emoji}<span aria-hidden="true">{p.emoji}</span>{/if}
						<span class="sm:hidden truncate">{p.mobileLabel}</span>
						<span class="hidden sm:inline">{p.label}</span>
					</button>
				{/each}
			</div>
		{/if}

		{#if extraActions}
			<div class="mt-4 flex flex-wrap items-center justify-center gap-2.5">
				{@render extraActions()}
			</div>
		{/if}
	</div>
</section>
