<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ChevronDown } from "lucide-svelte";

  interface Props {
    FAQS: any;
    isBn: any;
    openFaqIndex: number | null;
  }

  let {
    FAQS,
    isBn,
    openFaqIndex = $bindable(),
  }: Props = $props();
</script>

	<!-- ================================================================= -->
	<!-- 5. FREQUENTLY ASKED QUESTIONS ACCORDION (Screenshot 7)            -->
	<!-- ================================================================= -->
	<section class="max-w-6xl mx-auto px-4 sm:px-6 pt-6 pb-20 space-y-5">
		<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
			{t('frequently_asked_questions')}
		</h2>

		<div
			class="rounded-3xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 divide-y divide-slate-200/80 dark:divide-white/10 overflow-hidden shadow-xs"
		>
			{#each FAQS as faq, i}
				{@const isOpen = openFaqIndex === i}
				<div>
					<button
						type="button"
						onclick={() => (openFaqIndex = isOpen ? null : i)}
						class="w-full px-6 py-5 flex items-center justify-between gap-4 text-left hover:bg-slate-50/70 dark:hover:bg-white/[0.03] transition-colors cursor-pointer"
					>
						<span class="text-sm sm:text-base font-bold text-slate-900 dark:text-white">
							{faq.q}
						</span>
						<ChevronDown
							class="w-5 h-5 text-slate-400 shrink-0 transition-transform duration-200 {isOpen ? 'rotate-180 text-[#00EB79]' : ''}"
						/>
					</button>
					{#if isOpen}
						<div class="px-6 pb-5 text-sm text-slate-600 dark:text-[#9dc2b5] leading-relaxed">
							{faq.a}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</section>
