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
	import { publicTheme } from '$lib/stores/public-theme.svelte';
	import VoiceAssistant from '$lib/components/ai/voice-assistant.svelte';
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

	// Sync dual Public Theme (Dark = Obsidian-Emerald | Light = Classic Light) without touching Admin/Merchant/Rider
	$effect(() => {
		if (typeof document === 'undefined') return;
		// Track reactive dependencies
		const _mode = publicTheme.mode;
		const _portal = isStandalonePortal;
		if (publicTheme.initialized) {
			publicTheme.applyToDocument(_portal);
		}
	});

	onMount(() => {
		customization.init();
		publicTheme.init();
		publicTheme.applyToDocument(isStandalonePortal);

		if (isStandalonePortal) {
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

<ModeWatcher defaultMode="dark" track={false} />
<TopLoader />
<Toaster position="bottom-right" richColors />

{#if isStandalonePortal}
	{@render children()}
{:else}
	<div
		class="min-h-screen flex flex-col transition-colors duration-200 {publicTheme.isDark
			? 'public-obsidian dark bg-[#04110D] text-[#F0FDF7] selection:bg-[#00EB79] selection:text-[#04110D]'
			: 'public-light bg-[#F8F9FD] text-slate-900 selection:bg-[#5B4DFF]/20 selection:text-[#5B4DFF]'}"
	>
		<Navbar />
		<main class="public-main flex-1">
			{@render children()}
		</main>
		<Footer />
	</div>
	<VoiceAssistant />
{/if}
