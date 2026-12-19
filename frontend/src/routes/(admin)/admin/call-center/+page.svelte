<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowUpRight, Headset } from 'lucide-svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';

	const callCenterUrl = 'https://call.kaziai.tech/admin';

	onMount(() => {
		window.location.replace(callCenterUrl);
	});
</script>

<svelte:head>
	<title>Open Call Center | KAZI Admin</title>
</svelte:head>

<div class="mx-auto flex min-h-[60vh] max-w-xl items-center px-4 py-8">
	<Card class="w-full border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-950">
		<CardContent class="space-y-5 p-6 sm:p-8">
			<div class="flex size-12 items-center justify-center rounded-2xl bg-indigo-50 text-indigo-600 dark:bg-indigo-500/10 dark:text-indigo-300">
				<Headset class="size-6" />
			</div>
			<div class="space-y-2">
				<h1 class="text-xl font-semibold text-slate-950 dark:text-white">Opening KAZI Call Center</h1>
				<p class="text-sm leading-6 text-slate-600 dark:text-slate-300">
					Live calls, operators, routing and call history are managed in the central call center.
				</p>
			</div>
			<a
				href={callCenterUrl}
				class="inline-flex min-h-10 items-center gap-2 rounded-xl bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600"
			>
				Open Call Center <ArrowUpRight class="size-4" />
			</a>
		</CardContent>
	</Card>
</div>
