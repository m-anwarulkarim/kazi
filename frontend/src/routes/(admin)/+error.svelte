<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
	<title>{page.status} - {isBn ? 'এডমিন পোর্টাল সমস্যা' : 'Admin Portal Error'} | KAZI Admin</title>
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
					{isBn ? 'অনুরোধকৃত পেজটি খুঁজে পাওয়া যায়নি' : 'Admin Page Not Found'}
				{:else if page.status === 403}
					{isBn ? 'এই অংশে প্রবেশের অনুমতি আপনার নেই' : 'Access Forbidden'}
				{:else}
					{isBn ? 'সার্ভারে সাময়িক সমস্যা দেখা দিয়েছে' : 'Temporary Server Error'}
				{/if}
			</h1>
			<p class="text-xs text-slate-500 mt-2 leading-relaxed">
				{page.error?.message ||
					(isBn
						? 'অনুরোধটি সম্পন্ন করার সময় একটি অনাকাঙ্ক্ষিত ত্রুটি ঘটেছে। দয়া করে পেজটি রিলোড করুন অথবা ড্যাশবোর্ডে ফিরে যান।'
						: 'An unexpected error occurred while processing this admin request. Please reload the page or return to the dashboard.')}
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
				<span>{isBn ? 'পেজ রিলোড করুন' : 'Reload Page'}</span>
			</Button>

			<a href="/admin" class="w-full sm:w-auto">
				<Button
					variant="outline"
					class="w-full sm:w-auto border-slate-200 hover:bg-slate-50 text-slate-700 rounded-xl text-xs font-bold h-11 px-5 gap-2 cursor-pointer"
				>
					<LayoutDashboard class="w-3.5 h-3.5" />
					<span>{isBn ? 'এডমিন ড্যাশবোর্ড' : 'Admin Dashboard'}</span>
				</Button>
			</a>
		</div>

		<!-- Path info -->
		<div class="pt-3 border-t border-slate-100 text-[11px] font-mono text-slate-400">
			{page.url.pathname}
		</div>
	</div>
</div>
