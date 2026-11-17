<script lang="ts">
	import './layout.css';
	import favicon from '$lib/assets/favicon.svg';
	import Navbar from '$lib/components/layout/navbar.svelte';
	import Footer from '$lib/components/layout/footer.svelte';
	import TopLoader from '$lib/components/layout/top-loader.svelte';
	import { ModeWatcher, setMode } from 'mode-watcher';
	import { page } from '$app/state';
	import { Toaster } from '$lib/components/ui/sonner/index.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth.svelte';
	import { notifications } from '$lib/stores/notification.svelte';
	import { customization } from '$lib/stores/customization.svelte';
	import VoiceAssistant from '$lib/components/ai/voice-assistant.svelte';
	import HolographicBg from '$lib/components/ui/holographic-bg.svelte';
	import type { LayoutProps } from './$types';

	const PROTECTED_PATHS = [
		'/orders', '/profile', '/wallet', '/account',
		'/favorites', '/loyalty', '/referrals', '/notifications',
		'/scheduled-orders', '/groups', '/reviews', '/support', '/cart'
	];

	$effect(() => {
		if (typeof window === 'undefined') return;
		if (!auth.isLoggedIn) {
			notifications.disconnectWS();
			const path = page.url.pathname;
			const needsAuth = PROTECTED_PATHS.some(p => path === p || path.startsWith(p + '/'));
			if (needsAuth) {
				goto(`/auth/login?redirect=${encodeURIComponent(path)}`);
			}
		} else if (!notifications.connected) {
			notifications.fetch();
		}
	});

	let { children }: LayoutProps = $props();
	let isStandalonePortal = $derived(
		page.url.pathname.startsWith('/admin') ||
		page.url.pathname.startsWith('/merchant') ||
		page.url.pathname.startsWith('/rider')
	);

	onMount(() => {
		customization.init();
		// Default to light mode: reset previously cached 'system' or uninitialized mode
		const lightModeInitialized = localStorage.getItem('kazi-theme-initialized-v1');
		if (!lightModeInitialized) {
			setMode('light');
			localStorage.setItem('kazi-theme-initialized-v1', 'true');
		} else {
			const savedMode = localStorage.getItem('mode-watcher-mode');
			if (!savedMode || savedMode === 'system') {
				setMode('light');
			}
		}

		if (auth.isLoggedIn) {
			notifications.fetch();
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<ModeWatcher defaultMode="light" track={false} />
<TopLoader />
<Toaster position="top-right" richColors />

{#if isStandalonePortal}
	{@render children()}
{:else}
	<div class="min-h-screen flex flex-col bg-slate-50/50 dark:bg-slate-950">
		<HolographicBg />
		<Navbar />
		<main class="flex-1 pb-20 lg:pb-0">
			{@render children()}
		</main>
		<Footer />
	</div>
	<VoiceAssistant />
{/if}
