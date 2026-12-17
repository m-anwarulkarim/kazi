<script lang="ts">
	import { goto } from '$app/navigation';
	import { untrack } from 'svelte';
	import AiCommandConsole, { type HeroScope } from '$lib/components/home/hero/AiCommandConsole.svelte';

	/**
	 * The home hero's search (Local / Worldwide, voice, photo) as a slim band for inner pages, so a
	 * visitor can search the same way from anywhere. Searches open /search, exactly as the hero does.
	 */
	let { scope: startScope = 'auto' }: { scope?: HeroScope } = $props();

	let scope = $state<HeroScope>(untrack(() => startScope));
	let query = $state('');

	function submit(raw: string, active: HeroScope) {
		const q = raw.trim();
		if (!q) {
			void goto(active === 'local' ? '/food' : active === 'global' ? '/search?scope=global' : '/search');
			return;
		}
		const params = new URLSearchParams({ q });
		if (active !== 'auto') params.set('scope', active);
		void goto(`/search?${params}`);
	}
</script>

<section
	aria-label="Search KAZI"
	class="relative w-full overflow-hidden border-b border-slate-200/70 bg-[#FAFBFE] px-4 py-4 sm:px-6 sm:py-6 dark:border-slate-800/80 dark:bg-[#060D14]"
>
	<div
		aria-hidden="true"
		class="pointer-events-none absolute inset-0 opacity-80 dark:opacity-40"
		style="
			background-image: radial-gradient(circle, rgba(148, 163, 184, 0.3) 1px, transparent 1px);
			background-size: 32px 32px;
			mask-image: radial-gradient(ellipse 80% 90% at 50% 50%, #000 40%, transparent 100%);
			-webkit-mask-image: radial-gradient(ellipse 80% 90% at 50% 50%, #000 40%, transparent 100%);
		"
	></div>
	<div class="relative z-10 mx-auto flex max-w-4xl justify-center">
		<AiCommandConsole
			{scope}
			{query}
			onScopeChange={(next) => (scope = next)}
			onQueryChange={(next) => (query = next)}
			onSubmitQuery={submit}
		/>
	</div>
</section>
