<script lang="ts">
	/**
	 * Universal vector SVG country flag powered by `flag-icons`.
	 * Works consistently on Windows Chrome/Edge, macOS, Linux, iOS, and Android
	 * without falling back to broken two-letter Regional Indicator text.
	 */
	let {
		code = '',
		size = 'sm',
		rounded = true,
		class: customClass = ''
	}: {
		code?: string | null;
		size?: 'xs' | 'sm' | 'md' | 'lg';
		rounded?: boolean;
		class?: string;
	} = $props();

	const cleanCode = $derived((code || '').trim().toLowerCase());
	const isValid = $derived(/^[a-z]{2}$/.test(cleanCode));

	const sizeClasses: Record<'xs' | 'sm' | 'md' | 'lg', string> = {
		xs: 'w-3.5 h-[10.5px]',
		sm: 'w-4 h-3',
		md: 'w-5 h-[15px]',
		lg: 'w-7 h-[21px]'
	};

	const fallbackTextSizes: Record<'xs' | 'sm' | 'md' | 'lg', string> = {
		xs: 'text-[8px]',
		sm: 'text-[9px]',
		md: 'text-[10px]',
		lg: 'text-[11px]'
	};
</script>

{#if isValid}
	<span
		role="img"
		aria-label={cleanCode.toUpperCase()}
		title={cleanCode.toUpperCase()}
		class="fi fi-{cleanCode} inline-block shrink-0 bg-cover bg-center ring-1 ring-black/10 dark:ring-white/20 {sizeClasses[size]} {rounded ? 'rounded-[3px]' : ''} {customClass}"
	></span>
{:else}
	<span
		role="img"
		aria-label={cleanCode ? cleanCode.toUpperCase() : 'Global'}
		class="inline-flex items-center justify-center shrink-0 font-mono font-bold uppercase bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-200 ring-1 ring-black/10 dark:ring-white/15 {sizeClasses[size]} {fallbackTextSizes[size]} {rounded ? 'rounded-[3px]' : ''} {customClass}"
	>
		{(cleanCode || '??').slice(0, 2).toUpperCase()}
	</span>
{/if}
