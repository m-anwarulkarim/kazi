<script lang="ts">
	import { onMount } from 'svelte';
	import { Capacitor } from '@capacitor/core';
	import { Download, X } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	const STORAGE_KEY = 'kazi_known_app_build';

	let updateUrl = $state<string | null>(null);
	let latestBuild = $state<number | null>(null);
	let dismissed = $state(false);

	onMount(async () => {
		if (!Capacitor.isNativePlatform()) return;
		try {
			const res = await fetch('https://kaziai.tech/downloads/version.json', { cache: 'no-store' });
			if (!res.ok) return;
			const data = await res.json();
			const buildNum = Number(data?.build || 0);
			if (!buildNum) return;

			const known = Number(localStorage.getItem(STORAGE_KEY) || '0');
			if (known === 0) {
				localStorage.setItem(STORAGE_KEY, String(buildNum));
				return;
			}
			if (buildNum > known) {
				latestBuild = buildNum;
				const isRider = window.location.pathname.startsWith('/rider');
				updateUrl = isRider ? data.rider_apk : data.customer_apk;
			}
		} catch {
			/* ignore offline/network errors */
		}
	});

	function handleUpdate() {
		if (!updateUrl) return;
		if (latestBuild) {
			localStorage.setItem(STORAGE_KEY, String(latestBuild));
		}
		window.open(updateUrl, '_blank', 'noopener,noreferrer');
		dismissed = true;
	}
</script>

{#if updateUrl && !dismissed}
	<div class="fixed bottom-4 left-4 right-4 z-[9999] max-w-md mx-auto bg-slate-900 text-white rounded-2xl p-3.5 shadow-2xl border border-emerald-500/40 flex items-center justify-between gap-3">
		<div class="min-w-0">
			<p class="text-xs font-extrabold text-emerald-400">
				{i18n.isBangla ? 'নতুন অ্যাপ আপডেট পাওয়া গেছে!' : 'New App Update Available!'}
			</p>
			<p class="text-[11px] text-slate-300 truncate">
				{i18n.isBangla ? `বিল্ড #${latestBuild} ডাউনলোড করুন` : `Download build #${latestBuild}`}
			</p>
		</div>
		<div class="flex items-center gap-1.5 shrink-0">
			<button
				type="button"
				onclick={handleUpdate}
				class="px-3 py-1.5 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-extrabold flex items-center gap-1 cursor-pointer"
			>
				<Download class="w-3.5 h-3.5" />
				{i18n.isBangla ? 'আপডেট' : 'Update'}
			</button>
			<button
				type="button"
				onclick={() => (dismissed = true)}
				class="p-1.5 rounded-lg text-slate-400 hover:text-white cursor-pointer"
				aria-label="Dismiss"
			>
				<X class="w-4 h-4" />
			</button>
		</div>
	</div>
{/if}
