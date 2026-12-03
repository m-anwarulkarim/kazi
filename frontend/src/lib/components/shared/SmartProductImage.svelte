<script lang="ts">
	import UtensilsCrossed from 'lucide-svelte/icons/utensils-crossed';
	import Pill from 'lucide-svelte/icons/pill';
	import Package from 'lucide-svelte/icons/package';
	import ShoppingBag from 'lucide-svelte/icons/shopping-bag';

	let {
		src = '',
		alt = '',
		class: className = '',
		mode = 'smart',
		fallbackIcon = 'package',
		imgClass = '',
		onerror
	}: {
		src?: string | null;
		alt?: string;
		class?: string;
		mode?: 'smart' | 'cover' | 'contain';
		fallbackIcon?: 'utensils' | 'pill' | 'package' | 'bag';
		imgClass?: string;
		onerror?: () => void;
	} = $props();

	let loaded = $state(false);
	let broken = $state(false);

	$effect(() => {
		// Reset load/broken state whenever src changes.
		void src;
		loaded = false;
		broken = false;
	});

	let cleanSrc = $derived((src || '').trim());
	let showImage = $derived(Boolean(cleanSrc) && !broken);
</script>

<div
	class="relative overflow-hidden bg-gradient-to-br from-slate-100 via-slate-50 to-slate-200/80 dark:from-slate-900 dark:via-emerald-950/30 dark:to-slate-950 {className}"
>
	{#if showImage}
		{#if !loaded}
			<div class="absolute inset-0 animate-pulse bg-slate-200/70 dark:bg-white/5"></div>
		{/if}

		{#if mode === 'smart'}
			<!-- Blurred ambient backdrop so any aspect ratio or low-res photo looks studio-framed -->
			<img
				src={cleanSrc}
				alt=""
				aria-hidden="true"
				loading="lazy"
				class="absolute inset-0 w-full h-full object-cover scale-125 blur-xl opacity-45 dark:opacity-35 pointer-events-none select-none"
			/>
			<div class="absolute inset-0 bg-white/25 dark:bg-black/25 pointer-events-none"></div>
			<img
				src={cleanSrc}
				{alt}
				loading="lazy"
				onload={() => (loaded = true)}
				onerror={() => {
					broken = true;
					onerror?.();
				}}
				class="relative z-10 w-full h-full object-contain p-1.5 drop-shadow-sm transition-all duration-300 {loaded ? 'opacity-100' : 'opacity-0'} {imgClass}"
			/>
		{:else if mode === 'contain'}
			<img
				src={cleanSrc}
				{alt}
				loading="lazy"
				onload={() => (loaded = true)}
				onerror={() => {
					broken = true;
					onerror?.();
				}}
				class="w-full h-full object-contain p-1.5 transition-all duration-300 {loaded ? 'opacity-100' : 'opacity-0'} {imgClass}"
			/>
		{:else}
			<img
				src={cleanSrc}
				{alt}
				loading="lazy"
				onload={() => (loaded = true)}
				onerror={() => {
					broken = true;
					onerror?.();
				}}
				class="w-full h-full object-cover transition-all duration-300 {loaded ? 'opacity-100' : 'opacity-0'} {imgClass}"
			/>
		{/if}
	{:else}
		<div class="w-full h-full flex items-center justify-center text-slate-400 dark:text-emerald-400/70">
			<div class="w-11 h-11 rounded-2xl bg-white/80 dark:bg-white/10 backdrop-blur-sm flex items-center justify-center shadow-xs">
				{#if fallbackIcon === 'utensils'}
					<UtensilsCrossed class="w-5 h-5" />
				{:else if fallbackIcon === 'pill'}
					<Pill class="w-5 h-5" />
				{:else if fallbackIcon === 'bag'}
					<ShoppingBag class="w-5 h-5" />
				{:else}
					<Package class="w-5 h-5" />
				{/if}
			</div>
		</div>
	{/if}
</div>
