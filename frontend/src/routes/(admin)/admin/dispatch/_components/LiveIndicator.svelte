<script lang="ts">
	import { onMount } from 'svelte';
	import { Radio, WifiOff, PauseCircle, RefreshCw } from 'lucide-svelte';
	import { formatDigits } from '../_lib/helpers';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		failed,
		hidden,
		autoRefresh,
		lastUpdated,
		errorMessage = '',
		onretry
	}: { failed: boolean; hidden: boolean; autoRefresh: boolean; lastUpdated: number | null; errorMessage?: string; onretry: () => void } = $props();

	let now = $state(Date.now());
	onMount(() => {
		const t = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(t);
	});

	let ageSec = $derived(lastUpdated ? Math.max(0, Math.floor((now - lastUpdated) / 1000)) : null);
	let ageText = $derived.by(() => {
		if (ageSec === null) return '';
		if (ageSec < 60) return isBn ? `${formatDigits(ageSec)} সেকেন্ড আগে` : `${ageSec}s ago`;
		const m = Math.floor(ageSec / 60);
		return isBn ? `${formatDigits(m)} মিনিট আগে` : `${m}m ago`;
	});
</script>

<div class="inline-flex items-center gap-2 text-[11px] font-bold" role="status" aria-live="polite">
	{#if failed}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800" title={errorMessage}>
			<WifiOff class="w-3.5 h-3.5" />
			{isBn ? 'সংযোগ সমস্যা – ডাটা পুরনো হতে পারে' : 'Connection problem – data may be stale'}
			<button type="button" onclick={onretry} class="underline inline-flex items-center gap-0.5 cursor-pointer">
				<RefreshCw class="w-3 h-3" />{isBn ? 'আবার চেষ্টা' : 'Retry'}
			</button>
		</span>
	{:else if !autoRefresh}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
			<PauseCircle class="w-3.5 h-3.5" />
			{isBn ? 'অটো-রিফ্রেশ বন্ধ' : 'Auto-refresh off'}{ageText ? ` • ${isBn ? 'আপডেট' : 'updated'} ${ageText}` : ''}
		</span>
	{:else if hidden}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
			<PauseCircle class="w-3.5 h-3.5" />{isBn ? 'ট্যাব নিষ্ক্রিয় – বিরতি' : 'Tab hidden – paused'}
		</span>
	{:else}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
			<Radio class="w-3.5 h-3.5 animate-pulse" />
			{isBn ? 'লাইভ' : 'Live'}{ageText ? ` • ${isBn ? 'আপডেট' : 'updated'} ${ageText}` : ''}
		</span>
	{/if}
</div>
