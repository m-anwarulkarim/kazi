<script lang="ts">
	import { ArrowRight, Globe, MapPin, PackageCheck } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';

	/** A call-to-action card for the Collection catalogue (every local and worldwide product in one place). */
	let { title, subtitle = '', href = '/food?mode=collection' }: { title: string; subtitle?: string; href?: string } = $props();
	const isBn = $derived(i18n.isBangla);
</script>

<section class="mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-10 lg:px-8" aria-label={title}>
	<div class="teaser relative overflow-hidden rounded-[1.75rem] border p-6 sm:p-8">
		<div class="relative z-10 flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex items-start gap-4">
				<span class="teaser-icon" aria-hidden="true"><PackageCheck class="h-6 w-6" /></span>
				<div class="min-w-0">
					<h2 class="text-xl font-black tracking-tight text-foreground sm:text-2xl">{title}</h2>
					{#if subtitle}<p class="mt-1 max-w-lg text-sm text-muted-foreground">{subtitle}</p>{/if}
					<div class="mt-3 flex flex-wrap gap-2 text-[11px] font-bold">
						<span class="teaser-pill"><MapPin class="h-3 w-3" aria-hidden="true" />{isBn ? 'লোকাল' : 'Local'}</span>
						<span class="teaser-pill"><Globe class="h-3 w-3" aria-hidden="true" />{isBn ? 'গ্লোবাল' : 'Global'}</span>
					</div>
				</div>
			</div>
			<Button {href} class="h-11 shrink-0 gap-2 self-start rounded-full px-6 font-bold sm:self-auto">
				{isBn ? 'কালেকশন দেখুন' : 'Explore collection'}<ArrowRight class="h-4 w-4" aria-hidden="true" />
			</Button>
		</div>
	</div>
</section>

<style>
	.teaser {
		background: var(
			--glass-fill,
			linear-gradient(135deg, color-mix(in oklab, var(--color-primary) 14%, var(--color-card)), var(--color-card) 65%)
		);
		border-color: var(--glass-line, color-mix(in oklab, var(--color-primary) 25%, var(--color-border)));
		box-shadow: var(--glass-sheen, none);
	}
	.teaser::after {
		content: '';
		position: absolute;
		right: -4rem;
		top: -4rem;
		width: 16rem;
		height: 16rem;
		border-radius: 9999px;
		background: radial-gradient(closest-side, color-mix(in oklab, var(--color-primary) 22%, transparent), transparent);
		pointer-events: none;
	}
	.teaser-icon {
		display: grid;
		place-items: center;
		flex: none;
		width: 3rem;
		height: 3rem;
		border-radius: 1rem;
		color: var(--color-primary-foreground);
		background: var(--color-primary);
	}
	.teaser-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.25rem 0.625rem;
		border-radius: 9999px;
		color: var(--color-primary);
		background: color-mix(in oklab, var(--color-primary) 12%, transparent);
		border: 1px solid color-mix(in oklab, var(--color-primary) 25%, transparent);
	}
</style>
