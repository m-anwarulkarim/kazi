<script lang="ts">
	import './layout.css';
	import favicon from '$lib/assets/favicon.svg';
	import Navbar from '$lib/components/layout/navbar.svelte';
	import Footer from '$lib/components/layout/footer.svelte';
	import TopLoader from '$lib/components/layout/top-loader.svelte';
	import { ModeWatcher } from 'mode-watcher';
	import { page } from '$app/state';
	import { Toaster } from '$lib/components/ui/sonner/index.js';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { notifications } from '$lib/stores/notification.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let isStandalonePortal = $derived(
		page.url.pathname.startsWith('/admin') ||
		page.url.pathname.startsWith('/merchant') ||
		page.url.pathname.startsWith('/rider')
	);

	onMount(() => {
		if (auth.isLoggedIn) {
			notifications.fetch();
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<ModeWatcher />
<TopLoader />
<Toaster position="top-right" richColors />

{#if isStandalonePortal}
	{@render children()}
{:else}
	<div class="min-h-screen flex flex-col bg-slate-50/50 dark:bg-slate-950">
		<Navbar />
		<main class="flex-1">
			{@render children()}
		</main>
		<Footer />
	</div>
{/if}
