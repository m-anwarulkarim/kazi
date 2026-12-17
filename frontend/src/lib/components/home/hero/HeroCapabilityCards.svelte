<script lang="ts">
	import { Zap, MapPin, Globe, LayoutGrid, Pill, ShoppingBag, Truck, UtensilsCrossed } from 'lucide-svelte';

	interface Props {
		areaLabel: string;
		serviceCount: number;
		showAllServices: boolean;
		onSelectLocal: () => void;
		onSelectGlobal: () => void;
		onToggleAllServices: () => void;
	}

	let {
		areaLabel,
		serviceCount,
		showAllServices,
		onSelectLocal,
		onSelectGlobal,
		onToggleAllServices
	}: Props = $props();
</script>

<!-- Desktop/Tablet 3-Card Capability Grid (Hidden on mobile so the mobile hero stays ultra-clean & uncluttered) -->
<div class="hidden md:grid md:grid-cols-3 gap-4 w-full max-w-5xl mx-auto mt-10 text-left">
	<!-- Card 1: Instant Local Dining & Grocery -->
	<button
		type="button"
		onclick={onSelectLocal}
		class="group relative overflow-hidden rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white/95 dark:bg-slate-900/85 p-3 sm:p-5 text-left shadow-[0_8px_28px_-12px_rgba(15,23,42,0.08)] hover:shadow-[0_14px_34px_-12px_rgba(16,185,129,0.22)] hover:border-emerald-300/80 dark:hover:border-emerald-500/40 transition-all duration-200 hover:-translate-y-0.5 cursor-pointer flex flex-col justify-between min-h-[112px] sm:min-h-[126px]"
	>
		<!-- Decorative corner street-map grid + glowing green pin SVG -->
		<svg
			class="pointer-events-none absolute -right-2 -bottom-2 w-28 h-24 opacity-90 dark:opacity-55 transition-transform duration-300 group-hover:scale-105"
			viewBox="0 0 120 100"
			fill="none"
			aria-hidden="true"
		>
			<g transform="rotate(-14 60 50)">
				<rect x="8" y="10" width="110" height="84" rx="10" fill="currentColor" class="text-slate-100/90 dark:text-slate-800/80" />
				<path d="M8 34H118M8 58H118M8 80H118M36 10V94M68 10V94M96 10V94" stroke="white" stroke-width="4" class="dark:stroke-slate-900" />
				<path d="M22 22L54 44L92 32" stroke="#10B981" stroke-opacity="0.35" stroke-width="2.5" stroke-dasharray="4 3" />
			</g>
			<circle cx="68" cy="54" r="13" fill="#10B981" fill-opacity="0.18" />
			<circle cx="68" cy="54" r="5.5" fill="#10B981" stroke="white" stroke-width="2" />
		</svg>

		<div class="relative z-10 flex items-start justify-between gap-1.5 sm:gap-2 text-left">
			<div class="flex items-start gap-1.5 sm:gap-2 min-w-0 text-left">
				<span class="w-2 h-2 rounded-full bg-emerald-500 shrink-0 mt-1 sm:mt-1.5"></span>
				<h3 class="text-left text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white leading-snug">
					Instant Local Dining &amp; Grocery
				</h3>
			</div>
			<span class="hidden sm:inline-flex shrink-0 whitespace-nowrap rounded-full bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200/80 dark:border-emerald-500/30 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
				~22 min ETA
			</span>
		</div>

		<p class="relative z-10 text-[11px] sm:text-xs text-slate-500 dark:text-slate-400 mt-1 sm:pr-14 line-clamp-2">
			On-demand delivery across {areaLabel}
		</p>

		<div class="relative z-10 flex flex-wrap items-center gap-1 sm:gap-1.5 mt-3 sm:mt-4">
			<span class="inline-flex items-center gap-1 rounded-full border border-slate-200/90 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-2 py-0.5 text-[10px] font-semibold text-slate-600 dark:text-slate-300">
				<Zap class="w-3 h-3 text-emerald-600 dark:text-emerald-400" /> Fast Delivery
			</span>
			<span class="hidden sm:inline-flex items-center gap-1 rounded-full border border-slate-200/90 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-2 py-0.5 text-[10px] font-semibold text-slate-600 dark:text-slate-300">
				<MapPin class="w-3 h-3 text-emerald-600 dark:text-emerald-400" /> Local
			</span>
		</div>
	</button>

	<!-- Card 2: AI Visual Global Sourcing (Desktop/Tablet only; mobile keeps 2 side-by-side cards in 1 row) -->
	<button
		type="button"
		onclick={onSelectGlobal}
		class="hidden md:flex group relative overflow-hidden rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white/95 dark:bg-slate-900/85 p-4 sm:p-5 text-left shadow-[0_8px_28px_-12px_rgba(15,23,42,0.08)] hover:shadow-[0_14px_34px_-12px_rgba(59,130,246,0.22)] hover:border-sky-300/80 dark:hover:border-sky-500/40 transition-all duration-200 hover:-translate-y-0.5 cursor-pointer flex-col justify-between min-h-[126px]"
	>
		<!-- Decorative pale-blue wireframe/shaded globe arc in bottom-right -->
		<svg
			class="pointer-events-none absolute -right-4 -bottom-5 w-28 h-28 opacity-90 dark:opacity-50 transition-transform duration-300 group-hover:scale-105"
			viewBox="0 0 120 120"
			fill="none"
			aria-hidden="true"
		>
			<circle cx="72" cy="74" r="42" fill="#DBEAFE" class="dark:fill-sky-900/40" />
			<circle cx="72" cy="74" r="42" stroke="#93C5FD" stroke-width="1.5" class="dark:stroke-sky-500/40" />
			<ellipse cx="72" cy="74" rx="22" ry="42" stroke="#93C5FD" stroke-width="1.2" class="dark:stroke-sky-500/35" />
			<path d="M32 62H112M32 86H112M72 32V116" stroke="#93C5FD" stroke-width="1.2" class="dark:stroke-sky-500/35" />
			<path d="M52 54C58 49 68 51 73 57C78 63 86 60 92 67C88 78 78 86 65 84C54 82 48 66 52 54Z" fill="#93C5FD" fill-opacity="0.55" class="dark:fill-sky-400/30" />
		</svg>

		<div class="relative z-10 flex items-start justify-between gap-2 text-left">
			<div class="flex items-start gap-2 min-w-0 text-left">
				<span class="w-2 h-2 rounded-full bg-sky-500 shrink-0 mt-1.5"></span>
				<h3 class="text-left text-[13px] sm:text-sm font-extrabold text-slate-900 dark:text-white leading-snug">
					AI Visual Global Sourcing
				</h3>
			</div>
			<span class="shrink-0 whitespace-nowrap rounded-full bg-sky-50 dark:bg-sky-500/15 border border-sky-200/80 dark:border-sky-500/30 px-2 py-0.5 text-[10px] font-bold text-sky-700 dark:text-sky-300">
				Price-matched suppliers
			</span>
		</div>

		<p class="relative z-10 text-xs text-slate-500 dark:text-slate-400 mt-1 pr-14">
			Direct wholesale &amp; manufacturer network
		</p>

		<div class="relative z-10 flex flex-wrap items-center gap-1.5 mt-4">
			<span class="inline-flex items-center gap-1 rounded-full border border-slate-200/90 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-2 py-0.5 text-[10px] font-semibold text-slate-600 dark:text-slate-300">
				<Globe class="w-3 h-3 text-sky-600 dark:text-sky-400" /> Global Network
			</span>
		</div>
	</button>

	<!-- Card 3: Highlighted Indigo/Violet Explore All Area Services -->
	<button
		type="button"
		onclick={onToggleAllServices}
		aria-expanded={showAllServices}
		class="group relative overflow-hidden rounded-2xl border-2 border-indigo-400/75 dark:border-indigo-500/65 bg-white/95 dark:bg-slate-900/90 p-3 sm:p-5 text-left shadow-[0_10px_30px_-10px_rgba(99,102,241,0.22)] hover:shadow-[0_16px_38px_-10px_rgba(99,102,241,0.34)] hover:ring-2 hover:ring-indigo-300/50 dark:hover:ring-indigo-500/35 transition-all duration-200 hover:-translate-y-0.5 cursor-pointer flex flex-col justify-between min-h-[112px] sm:min-h-[126px]"
	>
		<div class="relative z-10 flex items-start justify-between gap-1.5 sm:gap-2 text-left">
			<div class="flex items-start gap-1.5 sm:gap-2 min-w-0 text-left">
				<span class="w-2 h-2 rounded-full bg-indigo-500 shrink-0 mt-1 sm:mt-1.5"></span>
				<h3 class="text-left text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white leading-snug">
					Explore All {serviceCount} Area Services →
				</h3>
			</div>
			<span class="hidden sm:inline-flex shrink-0 whitespace-nowrap rounded-full bg-indigo-50 dark:bg-indigo-500/20 border border-indigo-200/80 dark:border-indigo-500/35 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
				All Services
			</span>
		</div>

		<p class="relative z-10 text-[11px] sm:text-xs text-slate-500 dark:text-slate-400 mt-1 line-clamp-2">
			Pharmacy, courier, personal concierge &amp; more
		</p>

		<div class="relative z-10 flex items-center justify-between gap-2 mt-3 sm:mt-4">
			<span class="inline-flex items-center gap-1 rounded-full border border-indigo-200/80 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
				<LayoutGrid class="w-3 h-3" /> {serviceCount} Services
			</span>

			<!-- 4 mini line icons in soft-violet pill -->
			<div class="hidden sm:inline-flex items-center gap-1.5 rounded-xl bg-indigo-50/90 dark:bg-indigo-950/70 border border-indigo-200/70 dark:border-indigo-500/30 px-2.5 py-1.5 text-indigo-600 dark:text-indigo-300">
				<Pill class="w-3.5 h-3.5" />
				<ShoppingBag class="w-3.5 h-3.5" />
				<Truck class="w-3.5 h-3.5" />
				<UtensilsCrossed class="w-3.5 h-3.5" />
			</div>
		</div>
	</button>
</div>
