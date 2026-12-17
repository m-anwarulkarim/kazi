<script lang="ts">
	import { goto } from '$app/navigation';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import AiCommandConsole, { type HeroScope } from './AiCommandConsole.svelte';
	import HeroCapabilityCards from './HeroCapabilityCards.svelte';
	import { Compass, ScanSearch } from 'lucide-svelte';

	interface Props {
		serviceTitles: string[];
		serviceCount: number;
		showAllServices: boolean;
		onRevealServices: () => void;
		onToggleServices: () => void;
	}

	let {
		serviceTitles,
		serviceCount,
		showAllServices,
		onRevealServices,
		onToggleServices
	}: Props = $props();

	let scope = $state<HeroScope>('auto');
	let query = $state('');
	let consoleRef = $state<AiCommandConsole | null>(null);

	const areaLabel = $derived.by(() => {
		const city = (userLocation.areaName || '').trim();
		if (city) return city;
		const countryName = (country.current?.name || '').trim();
		if (countryName) return countryName;
		return 'your area';
	});

	const conciergeServicesSummary = $derived.by(() => {
		const cleaned = serviceTitles.map((s) => s.trim()).filter(Boolean);
		if (cleaned.length >= 3) {
			const top = cleaned.slice(0, 3).join(', ');
			return `${top} & Global Sourcing`;
		}
		return 'Food, Grocery, Pharmacy & Global Sourcing';
	});

	function handleSubmitQuery(rawQuery: string, activeScope: HeroScope) {
		const q = rawQuery.trim();
		if (/\b(all services|services in my area|show.*services)\b/i.test(q)) {
			onRevealServices();
			return;
		}
		if (!q) {
			if (activeScope === 'local') {
				void goto('/food');
			} else if (activeScope === 'global') {
				void goto('/search?scope=global');
			} else {
				void goto('/search');
			}
			return;
		}
		const params = new URLSearchParams({ q });
		if (activeScope === 'local') params.set('scope', 'local');
		if (activeScope === 'global') params.set('scope', 'global');
		void goto(`/search?${params.toString()}`);
	}

	function handlePromptBiryani() {
		scope = 'local';
		query = 'Hot biryani near me';
		handleSubmitQuery('biryani', 'local');
	}

	function handlePromptPhotoSource() {
		scope = 'global';
		consoleRef?.openPhotoPicker();
	}

	function handleCardLocal() {
		scope = 'local';
		if (query.trim()) {
			handleSubmitQuery(query, 'local');
		} else {
			void goto('/food');
		}
	}

	function handleCardGlobal() {
		scope = 'global';
		consoleRef?.focusInput();
	}
</script>

<section
	aria-label="KAZI AI Concierge Hero"
	class="relative w-full overflow-hidden bg-[#FAFBFE] dark:bg-[#060D14] border-b border-slate-200/70 dark:border-slate-800/80 py-12 sm:py-16 lg:py-20 px-4 sm:px-6 lg:px-8"
>
	<!-- Layer 0: Subtle Holistic SuperApp Overhead Flat-Lay Backdrop -->
	<div aria-hidden="true" class="pointer-events-none select-none absolute inset-0 overflow-hidden">
		<img
			src="/images/hero-superapp-bg.webp"
			alt=""
			decoding="async"
			fetchpriority="high"
			class="w-full h-full object-cover object-center opacity-[0.08] sm:opacity-[0.15] lg:opacity-[0.17] blur-[1px] saturate-[0.72] dark:opacity-[0.07] dark:mix-blend-luminosity"
		/>
		<!-- Light Mode Center Safe-Zone Radial Mask (Whisper-Soft Editorial Veil) -->
		<div
			class="absolute inset-0 dark:hidden"
			style="background: radial-gradient(ellipse 56% 72% at 50% 48%, rgba(248,250,252,0.98) 30%, rgba(248,250,252,0.74) 70%, rgba(248,250,252,0.46) 100%);"
		></div>
		<!-- Dark Mode Center Safe-Zone Radial Mask -->
		<div
			class="hidden dark:block absolute inset-0"
			style="background: radial-gradient(ellipse 56% 72% at 50% 48%, rgba(6,13,20,0.95) 28%, rgba(6,13,20,0.72) 70%, rgba(6,13,20,0.45) 100%);"
		></div>
		<!-- Gentle Bottom Fade Into Page Background -->
		<div class="absolute inset-x-0 bottom-0 h-24 bg-gradient-to-t from-[#F8F9FD] dark:from-[#04110D] to-transparent"></div>
	</div>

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

	<!-- Ambient Radial Aurora Glows (Soft Mint-Emerald + Soft Lavender-Indigo) -->
	<div
		aria-hidden="true"
		class="pointer-events-none absolute -top-16 left-1/2 -translate-x-[68%] h-[340px] w-[420px] rounded-full bg-emerald-200/40 dark:bg-emerald-500/12 blur-[100px]"
	></div>
	<div
		aria-hidden="true"
		class="pointer-events-none absolute top-16 left-1/2 translate-x-[12%] h-[340px] w-[420px] rounded-full bg-indigo-200/40 dark:bg-indigo-500/14 blur-[110px]"
	></div>

	<div class="relative z-10 max-w-6xl mx-auto flex flex-col items-center text-center">
		<!-- Layer 2: Top AI Concierge Status Pill -->
		<div
			class="inline-flex items-center gap-2 rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white/85 dark:bg-slate-900/80 backdrop-blur-md px-3.5 py-1.5 text-[11px] sm:text-xs font-medium text-slate-600 dark:text-slate-300 shadow-[0_4px_18px_-6px_rgba(16,185,129,0.22)] mb-5 sm:mb-6 max-w-full"
		>
			<span class="relative flex h-2 w-2 shrink-0">
				<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
				<span class="relative inline-flex rounded-full h-2 w-2 bg-[#10B981]"></span>
			</span>
			<span class="truncate">
				<strong class="font-bold text-slate-800 dark:text-white">AI Concierge</strong>
				<span class="mx-1 text-slate-300 dark:text-slate-600">·</span>
				Available in your area: {conciergeServicesSummary}
			</span>
		</div>

		<!-- Layer 3: Editorial Hero Headline -->
		<h1 class="text-3xl sm:text-5xl lg:text-[52px] font-extrabold tracking-tight text-slate-900 dark:text-white leading-[1.12] max-w-3xl mb-7 sm:mb-8">
			What can KAZI find or deliver
			<br class="hidden sm:inline" />
			for you today?
		</h1>

		<!-- Layer 4: Multi-Row Elevated AI Command Console -->
		<AiCommandConsole
			bind:this={consoleRef}
			{scope}
			{query}
			onScopeChange={(next) => (scope = next)}
			onQueryChange={(next) => (query = next)}
			onSubmitQuery={handleSubmitQuery}
		/>

		<!-- Layer 5: Three Conversational Prompt Suggestion Pills (Single Line on Mobile & Desktop) -->
		<div class="mt-4 sm:mt-5 w-full max-w-3xl mx-auto flex flex-nowrap items-center justify-start sm:justify-center gap-1.5 sm:gap-2.5 overflow-x-auto pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
			<button
				type="button"
				onclick={handlePromptBiryani}
				class="shrink-0 whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white/92 dark:bg-slate-900/85 hover:border-emerald-300 dark:hover:border-emerald-500/50 hover:-translate-y-0.5 px-2.5 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-semibold text-slate-700 dark:text-slate-200 shadow-2xs transition-all cursor-pointer"
			>
				<span aria-hidden="true">🍜</span>
				<span>Craving hot biryani near me</span>
			</button>

			<button
				type="button"
				onclick={handlePromptPhotoSource}
				class="shrink-0 whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white/92 dark:bg-slate-900/85 hover:border-indigo-300 dark:hover:border-indigo-500/50 hover:-translate-y-0.5 px-2.5 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-semibold text-slate-700 dark:text-slate-200 shadow-2xs transition-all cursor-pointer"
			>
				<ScanSearch class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
				<span>Source this item by photo</span>
			</button>

			<button
				type="button"
				onclick={onRevealServices}
				class="shrink-0 whitespace-nowrap inline-flex items-center gap-1 sm:gap-1.5 rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white/92 dark:bg-slate-900/85 hover:border-indigo-300 dark:hover:border-indigo-500/50 hover:-translate-y-0.5 px-2.5 sm:px-3.5 py-1.5 text-[11px] sm:text-xs font-semibold text-slate-700 dark:text-slate-200 shadow-2xs transition-all cursor-pointer"
			>
				<Compass class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
				<span>Show all services in my area</span>
			</button>
		</div>

		<!-- Layer 6: Three Rich Capability Preview Cards -->
		<HeroCapabilityCards
			{areaLabel}
			serviceCount={serviceCount || 12}
			{showAllServices}
			onSelectLocal={handleCardLocal}
			onSelectGlobal={handleCardGlobal}
			onToggleAllServices={onToggleServices}
		/>
	</div>
</section>
