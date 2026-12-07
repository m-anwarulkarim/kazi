<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Loader2 } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';
	import { dispatchAccess } from '../(admin)/admin/dispatch/_lib/access.svelte';

	let { children } = $props();

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);
	let view = $state<'checking' | 'ready' | 'denied'>('checking');

	onMount(async () => {
		if (!auth.isLoggedIn) {
			void goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`, { replace: true });
			return;
		}
		try {
			const res = await api.get<{ admin: boolean; write: boolean }>('/admin/dispatch/me');
			if (!res.data) throw new Error('no access');
			dispatchAccess.admin = res.data.admin;
			dispatchAccess.write = res.data.write;
			view = 'ready';
		} catch {
			view = 'denied';
		}
	});

	onDestroy(() => {
		dispatchAccess.admin = true;
		dispatchAccess.write = true;
	});
</script>

<div class="min-h-screen bg-background p-3 sm:p-6">
	{#if view === 'ready'}
		{#if !dispatchAccess.write}
			<p class="mx-auto mb-3 max-w-7xl text-xs text-muted-foreground">
				{tr('আপনি শুধু দেখতে পারবেন, কিছু বদলাতে পারবেন না।', 'You can view the board but not change anything.')}
			</p>
		{/if}
		{@render children()}
	{:else if view === 'checking'}
		<div class="py-24 text-center" role="status"><Loader2 class="mx-auto size-7 animate-spin text-primary" /></div>
	{:else}
		<div class="mx-auto max-w-md space-y-3 rounded-2xl border border-border bg-card p-8 text-center" role="alert">
			<p class="text-sm font-bold">{tr('আপনার ডিসপ্যাচ ব্যবহারের অনুমতি নেই', 'You do not have dispatch access')}</p>
			<Button size="sm" variant="outline" href="/">{tr('হোমে ফিরুন', 'Go home')}</Button>
		</div>
	{/if}
</div>
