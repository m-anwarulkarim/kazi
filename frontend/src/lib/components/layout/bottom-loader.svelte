<script lang="ts">
	import { navigating } from '$app/state';
	import { globalLoader } from '$lib/loader';
	import { onMount, untrack } from 'svelte';

	let progress = $state(0);
	let visible = $state(false);

	// Trigger on route navigation
	$effect(() => {
		const isNav = Boolean(navigating.to);
		untrack(() => {
			if (isNav) {
				globalLoader.start(true);
			} else {
				globalLoader.done(true);
			}
		});
	});

	// Trigger on initial page load / hydration & sync with global loader state
	onMount(() => {
		if (typeof window === 'undefined') return;

		const unsubscribe = globalLoader.subscribe((state) => {
			visible = state.active || state.progress === 100;
			progress = state.progress;
		});

		globalLoader.start(true);
		const timer = setTimeout(() => {
			globalLoader.done(true);
		}, 400);

		return () => {
			unsubscribe();
			clearTimeout(timer);
		};
	});
</script>

<!-- Mobile Capsule Loading Progress Bar at the bottom of the navigation bar (Matching user screenshot) -->
<div class="w-full flex justify-center items-center pt-1.5 pb-1 select-none pointer-events-none">
	<div
		class="w-36 sm:w-44 h-1.5 rounded-full bg-slate-200/90 overflow-hidden relative shadow-2xs"
		role="progressbar"
		aria-valuemin="0"
		aria-valuemax="100"
		aria-valuenow={Math.round(progress)}
	>
		<!-- Real-time Loading Progress Thumb tied to real page loading & network speed -->
		<div
			class="h-full rounded-full transition-all ease-out {visible
				? 'bg-gradient-to-r from-[#00EB79] via-indigo-500 to-emerald-400'
				: 'bg-slate-300'}"
			style="
				width: {visible ? Math.max(progress, 15) : 38}%;
				opacity: {visible ? 1 : 0.65};
				transition: width {progress === 100 ? '120ms' : '160ms'} ease-out, opacity 250ms ease-out;
				box-shadow: {visible ? '0 0 8px rgba(91, 77, 255, 0.7)' : 'none'};
			"
		></div>
	</div>
</div>
