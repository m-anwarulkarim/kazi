<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ArrowLeft } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	/**
	 * The back button in the top bar of the admin, merchant and rider panels. It is on every page except the
	 * panel's own home. It goes to the page you came from; if you landed here directly (a bookmark, a refresh,
	 * a shared link) there is nothing to go back to, so it takes you to the panel home instead.
	 */
	let {
		home,
		compact = false,
		class: className = ''
	}: {
		/** the panel's home route, e.g. /admin */
		home: string;
		/** smaller square for the phone header */
		compact?: boolean;
		class?: string;
	} = $props();

	const isBn = $derived(i18n.isBangla);
	const label = $derived(isBn ? 'পিছনে যান' : 'Go back');
	const onHome = $derived(page.url.pathname === home || page.url.pathname === `${home}/`);

	// how many pages of this visit sit behind the current one
	let behind = $state(0);

	afterNavigate((nav) => {
		if (nav.type === 'popstate') behind = Math.max(0, behind + (nav.delta ?? -1));
		else if (nav.type === 'link' || nav.type === 'goto') behind += 1;
	});

	function goBack() {
		if (behind > 0) {
			const before = location.href;
			history.back();
			// if the browser had nothing to go back to, do not leave the person stuck
			setTimeout(() => {
				if (location.href === before) void goto(home);
			}, 350);
		} else {
			void goto(home);
		}
	}
</script>

{#if !onHome}
	<button
		type="button"
		onclick={goBack}
		title={label}
		aria-label={label}
		class="flex shrink-0 cursor-pointer items-center justify-center rounded-xl border border-slate-200/80 bg-slate-50/80 text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900 active:scale-95 {compact ? 'h-8 w-8' : 'h-9 w-9'} {className}"
	>
		<ArrowLeft class="h-4 w-4" aria-hidden="true" />
	</button>
{/if}
