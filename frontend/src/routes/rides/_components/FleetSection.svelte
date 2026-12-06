<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';

  interface Props {
    FLEET_ITEMS: any;
    activeFleetPill: string;
    isBn: any;
    scrollToElement: (...args: any[]) => any;
    selectAndBook: (...args: any[]) => any;
  }

  let {
    FLEET_ITEMS,
    activeFleetPill = $bindable(),
    isBn,
    scrollToElement,
    selectAndBook,
  }: Props = $props();
</script>

	<!-- ================================================================= -->
	<!-- 4. "OUR CAR FLEET" — PILL SELECTOR + ALTERNATING SHOWCASE CARDS   -->
	<!--    (Screenshots 4, 5 & 6)                                         -->
	<!-- ================================================================= -->
	<section class="max-w-6xl mx-auto px-4 sm:px-6 py-12 space-y-6">
		<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
			{t('our_car_fleet')}
		</h2>

		<!-- Horizontal Fleet Pill Strip -->
		<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
			{#each FLEET_ITEMS as fleet}
				{@const selected = activeFleetPill === fleet.id}
				<button
					type="button"
					onclick={() => {
						activeFleetPill = fleet.id;
						scrollToElement(`fleet-card-${fleet.id}`);
					}}
					class="flex items-center gap-3 p-3.5 rounded-2xl border text-left transition-all cursor-pointer {selected
						? 'bg-emerald-50 dark:bg-[#00EB79]/12 border-[#00EB79] shadow-xs'
						: 'bg-white dark:bg-[#091d16] border-slate-200/80 dark:border-white/10 hover:border-emerald-300 dark:hover:border-[#00EB79]/40'}"
				>
					<div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-white/10 flex items-center justify-center shrink-0 overflow-hidden">
						<img src={fleet.image} alt={fleet.name} class="w-full h-full object-cover" />
					</div>
					<div class="min-w-0">
						<div class="text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white truncate">
							{fleet.name}
						</div>
						<div class="text-[11px] text-slate-500 dark:text-[#8fb8a8] truncate">
							{fleet.pillSub}
						</div>
					</div>
				</button>
			{/each}
		</div>

		<!-- Alternating Left/Right Large Fleet Feature Cards -->
		<div class="space-y-6 pt-2">
			{#each FLEET_ITEMS as fleet, idx}
				{@const imageOnLeft = idx % 2 === 0}
				<article
					id="fleet-card-{fleet.id}"
					class="scroll-mt-24 rounded-[28px] bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 p-5 sm:p-8 shadow-xs hover:shadow-md transition-shadow"
				>
					<div class="grid grid-cols-1 md:grid-cols-12 gap-6 md:gap-10 items-center">
						<!-- Photo Column -->
						<div class="md:col-span-6 {imageOnLeft ? 'md:order-1' : 'md:order-2'}">
							<div class="rounded-2xl overflow-hidden aspect-[16/10] bg-slate-100 dark:bg-[#04110D]">
								<img
									src={fleet.image}
									alt={fleet.name}
									loading="lazy"
									class="w-full h-full object-cover object-center hover:scale-[1.03] transition-transform duration-500"
								/>
							</div>
						</div>

						<!-- Copy + CTA Column -->
						<div class="md:col-span-6 {imageOnLeft ? 'md:order-2 md:pl-4' : 'md:order-1 md:pr-4'} space-y-4">
							<h3 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
								{fleet.name}
							</h3>
							<p class="text-sm sm:text-[15px] text-slate-600 dark:text-[#9dc2b5] leading-relaxed max-w-md">
								{fleet.desc}
							</p>
							{#if Array.isArray(fleet.badges) && fleet.badges.length > 0}
								<div class="flex flex-wrap gap-2 pt-0.5">
									{#each fleet.badges as b}
										<span class="px-2.5 py-1 rounded-full text-[11px] font-bold bg-[#00EB79]/12 text-emerald-700 dark:text-[#00EB79] border border-[#00EB79]/30">
											{b}
										</span>
									{/each}
								</div>
							{/if}
							<div class="pt-1">
								<button
									type="button"
									onclick={() => selectAndBook(fleet.vehicle, fleet.name)}
									class="inline-flex items-center justify-center px-6 py-3 rounded-xl border border-slate-300 dark:border-white/20 bg-white dark:bg-white/5 hover:border-[#00EB79] hover:bg-[#00EB79] text-slate-900 dark:text-white hover:text-[#04110D] text-sm font-bold transition-all cursor-pointer shadow-2xs"
								>
									{fleet.cta}
								</button>
							</div>
						</div>
					</div>
				</article>
			{/each}
		</div>
	</section>
