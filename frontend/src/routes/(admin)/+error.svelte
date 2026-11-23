<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { AlertCircle, RotateCcw, LayoutDashboard, ArrowLeft } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';

	let isBn = $derived(i18n.isBangla);

	onMount(() => {
		// Automatically recover from stale Vite dev-server chunk hashes during HMR/re-optimization
		if (page.error?.message?.includes('Failed to fetch dynamically imported module')) {
			const reloadKey = 'vite_chunk_retry_' + page.url.pathname;
			const lastRetry = sessionStorage.getItem(reloadKey);
			const now = Date.now();
			if (!lastRetry || now - Number(lastRetry) > 10000) {
				sessionStorage.setItem(reloadKey, String(now));
				window.location.reload();
			}
		}
	});
</script>

<svelte:head>
	<title>{page.status} - {t('admin_portal_error')} | KAZI Admin</title>
</svelte:head>

<div class="py-16 px-4 flex items-center justify-center">
	<div class="max-w-lg w-full bg-white rounded-3xl border border-slate-200/80 shadow-md p-8 text-center space-y-5">
		<!-- Icon -->
		<div class="w-16 h-16 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200/70 flex items-center justify-center mx-auto shadow-xs">
			<AlertCircle class="w-8 h-8 stroke-[2.2]" />
		</div>

		<!-- Status Badge -->
		<div>
			<Badge variant="outline" class="border-rose-200 text-rose-600 bg-rose-50/50 font-mono text-xs font-bold px-3 py-1">
				HTTP Error {page.status}
			</Badge>
		</div>

		<!-- Title -->
		<div>
			<h1 class="text-xl font-black text-slate-900 tracking-tight">
				{#if page.status === 404}
					{t('admin_page_not_found')}
				{:else if page.status === 403}
					{t('access_forbidden')}
				{:else}
					{t('temporary_server_error')}
				{/if}
			</h1>
			<p class="text-xs text-slate-500 mt-2 leading-relaxed">
				{page.error?.message ||
					(t('an_unexpected_error_occurred_while_processing_this'))}
			</p>
		</div>

		<!-- Action Buttons -->
		<div class="pt-2 flex flex-col sm:flex-row items-center justify-center gap-3">
			<Button
				type="button"
				onclick={() => window.location.reload()}
				class="w-full sm:w-auto bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-11 px-6 shadow-md shadow-[#5B4DFF]/25 gap-2 cursor-pointer"
			>
				<RotateCcw class="w-3.5 h-3.5" />
				<span>{t('reload_page')}</span>
			</Button>

			<a href="/admin" class="w-full sm:w-auto">
				<Button
					variant="outline"
					class="w-full sm:w-auto border-slate-200 hover:bg-slate-50 text-slate-700 rounded-xl text-xs font-bold h-11 px-5 gap-2 cursor-pointer"
				>
					<LayoutDashboard class="w-3.5 h-3.5" />
					<span>{t('admin_dashboard_title')}</span>
				</Button>
			</a>
		</div>

		<!-- Path info -->
		<div class="pt-3 border-t border-slate-100 text-[11px] font-mono text-slate-400">
			{page.url.pathname}
		</div>
	</div>
</div>
