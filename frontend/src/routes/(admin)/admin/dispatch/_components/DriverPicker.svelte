<script lang="ts">
	import { tick } from 'svelte';
	import { ChevronDown, Search, Loader2, Star, MapPin, Sparkles, AlertTriangle, RefreshCw, Check, Weight, CornerDownLeft, Clock } from 'lucide-svelte';
	import {
		FLEET_TYPE_META,
		RIDER_STATUS_META,
		formatEtaFreeLabel,
		isRiderReturningHome,
		normalizeFleetType,
		resolveRiderLiveStatus
	} from '$lib/components/map/rider-status';
	import { dispatchApi } from '../_lib/http';
	import { driverCapacityLabel, driverStatusColor, driverStatusLabel, driverWorkload, extractErrorMessage, formatDigits, locationAgeLabel, localizedMessage } from '../_lib/helpers';
	import type { DispatchDriver, EntityType } from '../_lib/types';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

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
			loadError = extractErrorMessage(err, t('could_not_load_riders'));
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
	aria-label={t('choose_a_rider')}
	class="inline-flex items-center gap-1.5 rounded-xl border border-border bg-muted text-foreground cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed max-w-full text-left {compact
		? 'h-7 px-2 text-[10px] min-w-[120px]'
		: 'h-9 px-3 text-xs min-w-[200px]'}"
>
	{#if selected}
		<span class="w-2 h-2 rounded-full shrink-0 {driverStatusColor(selected)}"></span>
		<span class="truncate flex-1 font-semibold">{selected.full_name}</span>
		{#if typeof selected.distance_km === 'number'}
			<span class="text-[10px] text-primary dark:text-indigo-400 font-bold shrink-0">{formatDigits(selected.distance_km.toFixed(1))} km</span>
		{/if}
	{:else}
		<span class="truncate flex-1 text-muted-foreground">{placeholder ?? (t('choose_rider'))}</span>
	{/if}
	<ChevronDown class="w-3 h-3 shrink-0 text-muted-foreground" />
</button>

{#if open}
	<button type="button" tabindex="-1" aria-label={t('close')} class="fixed inset-0 z-[55] {sheet ? 'bg-black/40' : 'cursor-default'}" onclick={() => closePanel()}></button>
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
	<div
		bind:this={panelEl}
		role="dialog"
		aria-label={t('rider_picker')}
		tabindex="-1"
		onkeydown={onKey}
		style={panelStyle}
		class="fixed z-[56] flex flex-col bg-card border border-border shadow-2xl overflow-hidden {sheet
			? 'inset-x-0 bottom-0 max-h-[80vh] rounded-t-3xl'
			: 'rounded-2xl'}"
	>
		<div class="p-2.5 border-b border-border space-y-2">
			<div class="relative">
				<Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					bind:this={searchInput}
					bind:value={query}
					oninput={() => (activeIndex = 0)}
					role="combobox"
					aria-expanded="true"
					aria-controls="{uid}-list"
					aria-activedescendant="{uid}-opt-{activeIndex}"
					aria-label={t('search_riders')}
					placeholder={t('name_phone_or_plate')}
					class="h-9 w-full pl-8 pr-2 rounded-xl border border-border bg-muted text-xs text-foreground focus:outline-none focus:ring-2 focus:ring-primary/40"
				/>
			</div>
			<button
				type="button"
				disabled={!bestMatch}
				onclick={() => bestMatch && choose(bestMatch)}
				class="w-full h-8 rounded-xl bg-primary/10 hover:bg-primary/20 text-primary dark:text-indigo-300 text-[11px] font-black inline-flex items-center justify-center gap-1.5 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
			>
				<Sparkles class="w-3.5 h-3.5" />
				{#if bestMatch}
					{t('best_match')}: {bestMatch.full_name}{typeof bestMatch.distance_km === 'number' ? ` · ${formatDigits(bestMatch.distance_km.toFixed(1))} km` : ''}
				{:else}
					{t('best_match_none_available')}
				{/if}
			</button>
		</div>

		{#if loadError}
			<div class="px-3 py-2 text-[10px] text-amber-700 dark:text-amber-300 bg-amber-50 dark:bg-amber-950/50 flex items-center gap-1.5">
				<AlertTriangle class="w-3 h-3 shrink-0" />
				<span class="flex-1">{loadError}{usingFallback ? (t('showing_list_without_distances')) : ''}</span>
				<button type="button" onclick={load} class="underline font-bold cursor-pointer inline-flex items-center gap-0.5"><RefreshCw class="w-3 h-3" />{t('pm_retry')}</button>
			</div>
		{/if}

		<div id="{uid}-list" role="listbox" aria-label={t('riders')} class="overflow-y-auto flex-1 min-h-[80px]">
			{#if loading && list.length === 0}
				<div class="py-8 text-center text-xs text-muted-foreground"><Loader2 class="w-5 h-5 animate-spin mx-auto text-primary" /></div>
			{:else if visible.length === 0}
				<div class="py-8 px-4 text-center text-xs text-muted-foreground">
					{query ? (t('no_rider_matches_your_search')) : t('no_riders_available')}
				</div>
			{:else}
				{#each visible as d, i (d.id)}
					{@const disabledRow = d.assignable === false}
					{@const liveStatus = resolveRiderLiveStatus(d)}
					{@const statusMeta = RIDER_STATUS_META[liveStatus]}
					{@const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)]}
					{@const returningHome = isRiderReturningHome(d)}
					{@const etaFree = formatEtaFreeLabel(d.eta_free_at)}
					<button
						type="button"
						id="{uid}-opt-{i}"
						role="option"
						aria-selected={d.id === value}
						aria-disabled={disabledRow}
						onclick={() => choose(d)}
						onmousemove={() => (activeIndex = i)}
						class="w-full text-left px-3 py-2 border-b border-border last:border-0 flex items-start gap-2 {disabledRow
							? 'opacity-55 cursor-not-allowed'
							: 'cursor-pointer'} {i === activeIndex ? 'bg-primary/8 dark:bg-indigo-950/40' : ''} {d.id === value ? 'bg-emerald-50/60 dark:bg-emerald-950/30' : ''}"
					>
						<span class="mt-1 w-2.5 h-2.5 rounded-full shrink-0 {statusMeta.dotClass}" title={statusMeta.label}></span>
						<span class="min-w-0 flex-1">
							<span class="flex items-center gap-1.5 flex-wrap">
								<span class="text-xs font-bold text-foreground truncate">{d.full_name}</span>
								<span class="px-1.5 py-0.5 rounded-md border text-[9px] font-bold {statusMeta.badgeClass}">{statusMeta.shortLabel}</span>
								<span class="px-1.5 py-0.5 rounded-md border text-[9px] font-bold {fleetMeta.badgeClass}">{fleetMeta.shortLabel}</span>
								{#if returningHome}
									<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md border text-[9px] font-bold bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800">
										<CornerDownLeft class="w-2.5 h-2.5" />
										Returning Home
									</span>
								{/if}
								{#if etaFree && liveStatus === 'engaged'}
									<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md border text-[9px] font-bold bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800">
										<Clock class="w-2.5 h-2.5" />
										{etaFree}
									</span>
								{/if}
								{#if d.id === value}<Check class="w-3 h-3 text-emerald-600" />{/if}
							</span>
							<span class="flex items-center gap-x-2.5 gap-y-0.5 flex-wrap text-[10px] text-muted-foreground mt-0.5">
								<span>{d.vehicle_type}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''}</span>
								{#if typeof d.max_weight_kg === 'number' && d.max_weight_kg > 0}
									<span class="inline-flex items-center gap-0.5 font-semibold"><Weight class="w-2.5 h-2.5" />{d.max_weight_kg}kg</span>
								{/if}
								<span class="inline-flex items-center gap-0.5"><Star class="w-2.5 h-2.5 text-amber-500 fill-amber-400" />{Number(d.rating_avg || 0).toFixed(1)}</span>
								<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-semibold {d.available_capacity === 0 ? 'bg-red-50 text-red-700 border border-red-200 dark:bg-red-950/40 dark:text-red-300' : (d.active_total ?? 0) === 0 ? 'bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300' : 'bg-red-50 text-red-700 border border-red-200 dark:bg-red-950/40 dark:text-red-300'}">
									<span>{t('cap')}:</span>
									<b>{driverCapacityLabel(d)}</b>
								</span>
								{#if typeof d.distance_km === 'number'}
									<span class="inline-flex items-center gap-0.5 font-bold text-primary dark:text-indigo-300"><MapPin class="w-2.5 h-2.5" />{formatDigits(d.distance_km.toFixed(1))} {t('km')}</span>
								{/if}
								<span>{t('location')}: {locationAgeLabel(d.location_age_sec)}</span>
							</span>
							{#if disabledRow}
								<span class="block text-[10px] font-bold text-rose-600 dark:text-rose-400 mt-0.5">
									{localizedMessage(d.unassignable_reason, isBn) || (t('cannot_be_assigned'))}
								</span>
							{/if}
						</span>
					</button>
				{/each}
			{/if}
		</div>
	</div>
{/if}
