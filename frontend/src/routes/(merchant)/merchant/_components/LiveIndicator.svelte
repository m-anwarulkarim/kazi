<script lang="ts">
	/**
	 * "Live • updated 5s ago" / "Connection problem — retry" / "Tab hidden — paused" pill.
	 * Feed it the fields of a `Poller` (or `MerchantOrderStore.poller`):
	 *   <LiveIndicator failed={p.failed} hidden={p.hidden} paused={p.paused} lastUpdated={p.lastUpdated}
	 *                  errorMessage={p.errorMessage} onretry={() => p.refresh(true)} />
	 */
	import { onMount } from 'svelte';
	import { Radio, WifiOff, PauseCircle, RefreshCw } from 'lucide-svelte';
	import { clock } from '../_lib/clock.svelte';
	import { formatAge, tr } from '../_lib/format';

	let {
		failed,
		hidden = false,
		paused = false,
		lastUpdated,
		errorMessage = '',
		onretry
	}: {
		failed: boolean;
		hidden?: boolean;
		paused?: boolean;
		lastUpdated: number | null;
		errorMessage?: string;
		onretry: () => void;
	} = $props();

	onMount(() => clock.retain());

	const age = $derived(lastUpdated ? formatAge(Math.max(0, Math.floor((clock.now - lastUpdated) / 1000))) : '');
	const updated = $derived(age ? ` • ${tr('updated', 'আপডেট')} ${age}` : '');
</script>

<div class="inline-flex items-center gap-2 text-[11px] font-bold" role="status" aria-live="polite">
	{#if failed}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-full bg-rose-50 text-rose-700 border border-rose-200" title={errorMessage}>
			<WifiOff class="w-3.5 h-3.5" />
			{tr('Connection problem — data may be stale', 'সংযোগ সমস্যা — তথ্য পুরনো হতে পারে')}{updated}
			<button type="button" onclick={onretry} class="underline inline-flex items-center gap-0.5 cursor-pointer min-h-6">
				<RefreshCw class="w-3 h-3" />{tr('Retry', 'আবার চেষ্টা')}
			</button>
		</span>
	{:else if paused}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-full bg-slate-100 text-slate-600">
			<PauseCircle class="w-3.5 h-3.5" />{tr('Auto-refresh off', 'অটো-রিফ্রেশ বন্ধ')}{updated}
		</span>
	{:else if hidden}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-full bg-slate-100 text-slate-600">
			<PauseCircle class="w-3.5 h-3.5" />{tr('Tab hidden — paused', 'ট্যাব নিষ্ক্রিয় — বিরতি')}
		</span>
	{:else}
		<span class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-full bg-emerald-50 text-emerald-700">
			<Radio class="w-3.5 h-3.5 animate-pulse" />{tr('Live', 'লাইভ')}{updated}
		</span>
	{/if}
</div>
