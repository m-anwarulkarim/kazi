<script lang="ts">
  import { ArrowRight } from "lucide-svelte";
  import type { CategoryTabKey } from "../_lib/types";

  interface Props {
    CATEGORY_TABS: any;
    RIDE_NEEDS: any;
    SCHOOL_HIGHLIGHTS: any;
    activeCategory: CategoryTabKey;
    currentTab: any;
    isBn: any;
    selectAndBook: (...args: any[]) => any;
  }

  let {
    CATEGORY_TABS,
    RIDE_NEEDS,
    SCHOOL_HIGHLIGHTS,
    activeCategory = $bindable(),
    currentTab,
    isBn,
    selectAndBook,
  }: Props = $props();
</script>

	<!-- ================================================================= -->
	<!-- 2. CATEGORY TABS + ANGLED SPLIT BANNER + RIDES FOR EVERY NEED     -->
	<!--    (Screenshots 2 & 3)                                            -->
	<!-- ================================================================= -->
	<section id="ride-services" class="max-w-6xl mx-auto px-4 sm:px-6 pt-12 pb-10 space-y-6">
		<!-- 4 Rounded Category Selector Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
			{#each CATEGORY_TABS as tab}
				{@const isActive = activeCategory === tab.key}
				<button
					type="button"
					onclick={() => (activeCategory = tab.key)}
					class="text-left p-4 sm:p-5 rounded-2xl border transition-all cursor-pointer {isActive
						? 'bg-emerald-50 dark:bg-[#00EB79]/12 border-[#00EB79] shadow-sm'
						: 'bg-white dark:bg-[#091d16] border-slate-200/80 dark:border-white/10 hover:border-emerald-300 dark:hover:border-[#00EB79]/40'}"
				>
					<h3
						class="text-base sm:text-lg font-extrabold tracking-tight {isActive
							? 'text-[#052e22] dark:text-[#00EB79]'
							: 'text-slate-900 dark:text-white'}"
					>
						{tab.title}
					</h3>
					<p class="text-xs text-slate-500 dark:text-[#8fb8a8] mt-1 leading-snug">
						{tab.subtitle}
					</p>
				</button>
			{/each}
		</div>

		<!-- Iconic Careem Angled Split Feature Banner -->
		<div
			class="kazi-hero-always-dark relative rounded-[28px] overflow-hidden bg-[#061813] text-white min-h-[290px] sm:min-h-[340px] shadow-xl border border-white/10 grid grid-cols-1 md:grid-cols-12"
		>
			<!-- Right Side Full-Bleed Lifestyle Photo -->
			<div class="relative md:col-span-7 md:col-start-6 h-56 md:h-auto order-1 md:order-2 overflow-hidden">
				<img
					src={currentTab.bannerImage}
					alt={currentTab.title}
					class="w-full h-full object-cover object-center transition-all duration-500"
				/>
			</div>

			<!-- Left Side Obsidian-Emerald Panel with Diagonal Chevron Edge -->
			<div
				class="relative z-10 md:col-span-6 md:row-start-1 md:col-start-1 order-2 md:order-1 bg-[#061813] px-7 sm:px-11 py-8 sm:py-12 flex flex-col justify-center items-start md:pr-20 kazi-banner-wedge"
			>
				{#if currentTab.showTitleInBanner}
					<h2 class="text-3xl sm:text-5xl font-black text-[#00EB79] tracking-tight mb-3">
						{currentTab.bannerTitle}
					</h2>
				{/if}
				<p class="text-sm sm:text-base text-white/90 leading-relaxed max-w-md font-medium">
					{currentTab.bannerDesc}
				</p>
				<button
					type="button"
					onclick={() => selectAndBook(currentTab.vehicle, currentTab.title)}
					class="mt-6 inline-flex items-center gap-2 px-5 py-2.5 rounded-full bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] text-xs sm:text-sm font-black transition-all cursor-pointer shadow-md"
				>
					<span>{isBn ? 'এখনই বুক করুন' : 'Book now'}</span>
					<ArrowRight class="w-4 h-4" />
				</button>
			</div>
		</div>

		<!-- Dynamic Below-Banner Section: School 3-Card Highlights OR 4-Card "Rides for every need" -->
		{#if activeCategory === 'school'}
			<div class="grid grid-cols-1 md:grid-cols-3 gap-4 pt-2">
				{#each SCHOOL_HIGHLIGHTS as item}
					<div
						class="p-6 sm:p-7 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 text-center space-y-2 shadow-xs"
					>
						<h3 class="text-sm sm:text-base font-extrabold text-slate-900 dark:text-white">
							{item.title}
						</h3>
						<p class="text-xs sm:text-[13px] text-slate-500 dark:text-[#8fb8a8] leading-relaxed">
							{item.desc}
						</p>
					</div>
				{/each}
			</div>
		{:else}
			<div class="pt-4 space-y-5">
				<h2 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{isBn ? 'সকল প্রয়োজনের জন্য রাইড' : 'Rides for every need'}
				</h2>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
					{#each RIDE_NEEDS as card}
						<button
							type="button"
							onclick={() => selectAndBook(card.vehicle, card.title, card.presetDropoff)}
							class="group relative h-[280px] sm:h-[310px] rounded-2xl overflow-hidden text-left shadow-md border border-slate-200/60 dark:border-white/10 cursor-pointer"
						>
							<img
								src={card.image}
								alt={card.title}
								class="absolute inset-0 w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-500"
							/>
							<div
								class="absolute inset-0 bg-gradient-to-b from-[#04110D]/85 via-[#04110D]/35 to-[#04110D]/70"
							></div>
							<div class="relative z-10 p-5 flex flex-col justify-between h-full text-white">
								<div>
									<h3 class="text-lg font-extrabold leading-snug drop-shadow-sm">
										{card.title}
									</h3>
									<p class="text-xs text-white/85 mt-2 leading-relaxed">
										{card.desc}
									</p>
								</div>
								<span
									class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] group-hover:translate-x-1 transition-transform"
								>
									<span>{isBn ? 'বুক করুন' : 'Book ride'}</span>
									<ArrowRight class="w-3.5 h-3.5" />
								</span>
							</div>
						</button>
					{/each}
				</div>
			</div>
		{/if}
	</section>

<style>
	@media (min-width: 768px) {
		.kazi-banner-wedge {
			clip-path: polygon(0 0, 84% 0, 100% 50%, 84% 100%, 0 100%);
		}
	}
</style>
