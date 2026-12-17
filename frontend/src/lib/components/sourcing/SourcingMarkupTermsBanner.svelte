<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { ShieldAlert } from 'lucide-svelte';

	let clause = $state('');
	let maxMarkupPct = $state<number>(35);

	onMount(async () => {
		try {
			const res = await api.get<{
				max_merchant_markup_pct?: number;
				excessive_markup_terms_clause?: string;
			}>('/sourcing/merchant-terms');
			if (res.success && res.data) {
				if (res.data.excessive_markup_terms_clause) {
					clause = res.data.excessive_markup_terms_clause;
				}
				if (typeof res.data.max_merchant_markup_pct === 'number' && res.data.max_merchant_markup_pct > 0) {
					maxMarkupPct = res.data.max_merchant_markup_pct;
				}
			}
		} catch {
			// keep quiet on network error
		}
	});
</script>

{#if clause}
	<div class="rounded-2xl border border-amber-200/90 dark:border-amber-500/35 bg-amber-50/80 dark:bg-amber-950/30 p-3.5 flex items-start gap-2.5 text-xs text-amber-950 dark:text-amber-100">
		<ShieldAlert class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
		<div class="space-y-0.5">
			<div class="font-bold text-amber-900 dark:text-amber-200">
				Fair Pricing &amp; Sourcing Terms (Max Markup Guideline: {maxMarkupPct}%)
			</div>
			<p class="leading-relaxed opacity-90">{clause}</p>
		</div>
	</div>
{/if}
