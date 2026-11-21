<script lang="ts">
	import { tick } from 'svelte';
	import { ChevronDown, Search, Loader2, Star, MapPin, Sparkles, AlertTriangle, RefreshCw, Check } from 'lucide-svelte';
	import { dispatchApi } from '../_lib/http';
	import { driverCapacityLabel, driverStatusColor, driverStatusLabel, driverWorkload, extractErrorMessage, formatDigits, locationAgeLabel, localizedMessage } from '../_lib/helpers';
	import type { DispatchDriver, EntityType } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		entityType,
		entityId,
		value = $bindable(),
		fallbackDrivers = [],
		disabled = false,
		compact = false,
		placeholder
	}: {
		entityType: EntityType;
		entityId: string;
		value?: string;
		/** Overview drivers, used for the selected name and as a fallback when the picker endpoint fails. */
		fallbackDrivers?: DispatchDriver[];
		disabled?: boolean;
		compact?: boolean;
		placeholder?: string;
	} = $props();

	const uid = `drv-${Math.random().toString(36).slice(2, 8)}`;

	let open = $state(false);
	let loading = $state(false);
	let loadError = $state('');
	let usingFallback = $state(false);
	let list = $state<DispatchDriver[]>([]);
	let query = $state('');
	let activeIndex = $state(0);
	let trigger = $state<HTMLButtonElement | null>(null);
	let searchInput = $state<HTMLInputElement | null>(null);
	let panelEl = $state<HTMLDivElement | null>(null);
	let panelStyle = $state('');
	let sheet = $state(false);
	let seq = 0;

	let selected = $derived(list.find((d) => d.id === value) ?? fallbackDrivers.find((d) => d.id === value) ?? null);

	let visible = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return list;
		return list.filter((d) => [d.full_name, d.phone, d.vehicle_type, d.vehicle_number].some((f) => String(f ?? '').toLowerCase().includes(q)));
	});

	let bestMatch = $derived(list.find((d) => d.assignable !== false) ?? null);

	async function load() {
		const id = ++seq;
		loading = true;
		loadError = '';
		try {
			const res = await dispatchApi.get<{ drivers: DispatchDriver[] }>(
				`/admin/dispatch/drivers?entity_type=${encodeURIComponent(entityType)}&entity_id=${encodeURIComponent(entityId)}`
			);
			if (id !== seq) return;
			list = res.data?.drivers ?? [];
			usingFallback = false;
		} catch (err) {
			if (id !== seq) return;
			loadError = extractErrorMessage(err, isBn ? 'রাইডারদের তালিকা লোড করা যায়নি' : 'Could not load riders');
			// degrade gracefully: workload-sorted overview list without distance
			list = [...fallbackDrivers].sort((a, b) => driverWorkload(a) - driverWorkload(b));
			usingFallback = true;
		} finally {
			if (id === seq) loading = false;
		}
	}

	function place() {
		if (!trigger) return;
		const r = trigger.getBoundingClientRect();
		sheet = window.innerWidth < 640;
		if (sheet) {
			panelStyle = '';
			return;
		}
		const width = Math.min(380, window.innerWidth - 16);
		const left = Math.max(8, Math.min(r.left, window.innerWidth - width - 8));
		const spaceBelow = window.innerHeight - r.bottom;
		const up = spaceBelow < 320 && r.top > spaceBelow;
		panelStyle = up
			? `left:${left}px;width:${width}px;bottom:${window.innerHeight - r.top + 4}px;max-height:${Math.min(420, r.top - 12)}px`
			: `left:${left}px;width:${width}px;top:${r.bottom + 4}px;max-height:${Math.min(420, spaceBelow - 12)}px`;
	}

	async function openPanel() {
		if (disabled) return;
		place();
		open = true;
		query = '';
		activeIndex = 0;
		void load();
		await tick();
		searchInput?.focus();
	}

	function closePanel(refocus = true) {
		open = false;
		if (refocus) trigger?.focus();
	}

	function choose(d: DispatchDriver) {
		if (d.assignable === false) return;
		value = d.id;
		closePanel();
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			closePanel();
		} else if (e.key === 'ArrowDown') {
			e.preventDefault();
			activeIndex = Math.min(visible.length - 1, activeIndex + 1);
			scrollActive();
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			activeIndex = Math.max(0, activeIndex - 1);
			scrollActive();
		} else if (e.key === 'Enter') {
			e.preventDefault();
			const d = visible[activeIndex];
			if (d) choose(d);
		}
	}

	async function scrollActive() {
		await tick();
		document.getElementById(`${uid}-opt-${activeIndex}`)?.scrollIntoView({ block: 'nearest' });
	}

	$effect(() => {
		if (!open) return;
		// Phone bottom-sheet: it is anchored to the viewport, so page scroll must not close it, and the
		// on-screen keyboard (which fires resize + scroll when the search box is focused) must not either.
		const startWidth = window.innerWidth;
		const onResize = () => {
			if (window.innerWidth === startWidth) return; // height-only change = keyboard / URL bar
			closePanel(false);
		};
		const onScroll = (e: Event) => {
			// scrolling inside the list is fine; page / container scroll would detach the fixed desktop popover
			if (panelEl && e.target instanceof Node && panelEl.contains(e.target)) return;
			closePanel(false);
		};
		window.addEventListener('resize', onResize);
		if (!sheet) window.addEventListener('scroll', onScroll, true);
		return () => {
			window.removeEventListener('resize', onResize);
			window.removeEventListener('scroll', onScroll, true);
		};
	});
</script>

<button
	bind:this={trigger}
	type="button"
	{disabled}
	onclick={openPanel}
	aria-haspopup="listbox"
	aria-expanded={open}
	aria-label={isBn ? 'রাইডার নির্বাচন করুন' : 'Choose a rider'}
	class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed max-w-full text-left {compact
		? 'h-7 px-2 text-[10px] min-w-[120px]'
		: 'h-9 px-3 text-xs min-w-[200px]'}"
>
	{#if selected}
		<span class="w-2 h-2 rounded-full shrink-0 {driverStatusColor(selected.status)}"></span>
		<span class="truncate flex-1 font-semibold">{selected.full_name}</span>
		{#if typeof selected.distance_km === 'number'}
			<span class="text-[10px] text-[#5B4DFF] dark:text-indigo-400 font-bold shrink-0">{formatDigits(selected.distance_km.toFixed(1))} km</span>
		{/if}
	{:else}
		<span class="truncate flex-1 text-slate-500 dark:text-slate-400">{placeholder ?? (isBn ? 'রাইডার নির্বাচন করুন' : 'Choose rider')}</span>
	{/if}
	<ChevronDown class="w-3 h-3 shrink-0 text-slate-400" />
</button>

{#if open}
	<button type="button" tabindex="-1" aria-label={isBn ? 'বন্ধ করুন' : 'Close'} class="fixed inset-0 z-[55] {sheet ? 'bg-black/40' : 'cursor-default'}" onclick={() => closePanel()}></button>
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		bind:this={panelEl}
		role="dialog"
		aria-label={isBn ? 'রাইডার নির্বাচন' : 'Rider picker'}
		tabindex="-1"
		onkeydown={onKey}
		style={panelStyle}
		class="fixed z-[56] flex flex-col bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 shadow-2xl overflow-hidden {sheet
			? 'inset-x-0 bottom-0 max-h-[80vh] rounded-t-3xl'
			: 'rounded-2xl'}"
	>
		<div class="p-2.5 border-b border-slate-100 dark:border-slate-800 space-y-2">
			<div class="relative">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					bind:this={searchInput}
					bind:value={query}
					oninput={() => (activeIndex = 0)}
					role="combobox"
					aria-expanded="true"
					aria-controls="{uid}-list"
					aria-activedescendant="{uid}-opt-{activeIndex}"
					aria-label={isBn ? 'রাইডার খুঁজুন' : 'Search riders'}
					placeholder={isBn ? 'নাম, ফোন বা গাড়ির নম্বর...' : 'Name, phone or plate...'}
					class="h-9 w-full pl-8 pr-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40"
				/>
			</div>
			<button
				type="button"
				disabled={!bestMatch}
				onclick={() => bestMatch && choose(bestMatch)}
				class="w-full h-8 rounded-xl bg-[#5B4DFF]/10 hover:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 text-[11px] font-black inline-flex items-center justify-center gap-1.5 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
			>
				<Sparkles class="w-3.5 h-3.5" />
				{#if bestMatch}
					{isBn ? 'সেরা মিল' : 'Best match'}: {bestMatch.full_name}{typeof bestMatch.distance_km === 'number' ? ` · ${formatDigits(bestMatch.distance_km.toFixed(1))} km` : ''}
				{:else}
					{isBn ? 'সেরা মিল (কেউ নেই)' : 'Best match (none available)'}
				{/if}
			</button>
		</div>

		{#if loadError}
			<div class="px-3 py-2 text-[10px] text-amber-700 dark:text-amber-300 bg-amber-50 dark:bg-amber-950/50 flex items-center gap-1.5">
				<AlertTriangle class="w-3 h-3 shrink-0" />
				<span class="flex-1">{loadError}{usingFallback ? (isBn ? ' — দূরত্ব ছাড়া তালিকা দেখানো হচ্ছে' : ' — showing list without distances') : ''}</span>
				<button type="button" onclick={load} class="underline font-bold cursor-pointer inline-flex items-center gap-0.5"><RefreshCw class="w-3 h-3" />{isBn ? 'আবার' : 'Retry'}</button>
			</div>
		{/if}

		<div id="{uid}-list" role="listbox" aria-label={isBn ? 'রাইডার তালিকা' : 'Riders'} class="overflow-y-auto flex-1 min-h-[80px]">
			{#if loading && list.length === 0}
				<div class="py-8 text-center text-xs text-slate-500"><Loader2 class="w-5 h-5 animate-spin mx-auto text-[#5B4DFF]" /></div>
			{:else if visible.length === 0}
				<div class="py-8 px-4 text-center text-xs text-slate-500 dark:text-slate-400">
					{query ? (isBn ? 'কোনো রাইডার মেলেনি' : 'No rider matches your search') : isBn ? 'কোনো রাইডার নেই' : 'No riders available'}
				</div>
			{:else}
				{#each visible as d, i (d.id)}
					{@const disabledRow = d.assignable === false}
					<button
						type="button"
						id="{uid}-opt-{i}"
						role="option"
						aria-selected={d.id === value}
						aria-disabled={disabledRow}
						onclick={() => choose(d)}
						onmousemove={() => (activeIndex = i)}
						class="w-full text-left px-3 py-2 border-b border-slate-100 dark:border-slate-800 last:border-0 flex items-start gap-2 {disabledRow
							? 'opacity-55 cursor-not-allowed'
							: 'cursor-pointer'} {i === activeIndex ? 'bg-[#5B4DFF]/8 dark:bg-indigo-950/40' : ''} {d.id === value ? 'bg-emerald-50/60 dark:bg-emerald-950/30' : ''}"
					>
						<span class="mt-1 w-2.5 h-2.5 rounded-full shrink-0 {driverStatusColor(d.status)}" title={driverStatusLabel(d.status)}></span>
						<span class="min-w-0 flex-1">
							<span class="flex items-center gap-1.5 flex-wrap">
								<span class="text-xs font-bold text-slate-900 dark:text-white truncate">{d.full_name}</span>
								<span class="text-[10px] text-slate-500 dark:text-slate-400">{driverStatusLabel(d.status)}</span>
								{#if d.id === value}<Check class="w-3 h-3 text-emerald-600" />{/if}
							</span>
							<span class="flex items-center gap-x-2.5 gap-y-0.5 flex-wrap text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">
								<span>{d.vehicle_type}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''}</span>
								<span class="inline-flex items-center gap-0.5"><Star class="w-2.5 h-2.5 text-amber-500 fill-amber-400" />{Number(d.rating_avg || 0).toFixed(1)}</span>
								<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-semibold {d.available_capacity === 0 ? 'bg-purple-50 text-purple-700 border border-purple-200 dark:bg-purple-950/40 dark:text-purple-300' : (d.active_total ?? 0) === 0 ? 'bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300' : 'bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-950/40 dark:text-amber-300'}">
									<span>{isBn ? 'ক্যাপাসিটি' : 'Cap'}:</span>
									<b>{driverCapacityLabel(d)}</b>
								</span>
								{#if typeof d.distance_km === 'number'}
									<span class="inline-flex items-center gap-0.5 font-bold text-[#5B4DFF] dark:text-indigo-300"><MapPin class="w-2.5 h-2.5" />{formatDigits(d.distance_km.toFixed(1))} {isBn ? 'কিমি' : 'km'}</span>
								{/if}
								<span>{isBn ? 'লোকেশন' : 'Location'}: {locationAgeLabel(d.location_age_sec)}</span>
							</span>
							{#if disabledRow}
								<span class="block text-[10px] font-bold text-rose-600 dark:text-rose-400 mt-0.5">
									{localizedMessage(d.unassignable_reason, isBn) || (isBn ? 'অ্যাসাইন করা যাবে না' : 'Cannot be assigned')}
								</span>
							{/if}
						</span>
					</button>
				{/each}
			{/if}
		</div>
	</div>
{/if}
