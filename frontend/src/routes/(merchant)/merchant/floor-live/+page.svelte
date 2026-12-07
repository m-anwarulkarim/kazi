<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import FloorPlan from '$lib/components/floorplan/FloorPlan.svelte';
	import {
		STATUS_META,
		featureLabel,
		minutesSince,
		pickLang,
		type DisplayStatus,
		type FloorArea,
		type FloorTable,
		type LiveStatus
	} from '$lib/components/floorplan/types';
	import {
		MonitorPlay,
		RefreshCw,
		UserPlus,
		ChevronLeft,
		ChevronRight,
		LayoutGrid,
		Hand,
		X,
		Check,
		Armchair,
		Clock,
		Loader2
	} from 'lucide-svelte';

	interface LiveReservation {
		id: string;
		guest_name: string;
		guest_phone: string;
		party_size: number;
		reservation_time: string;
		duration_min: number;
		status: string;
		table_code: string;
		table_ids: string[];
		notes: string;
		seating_preference: string;
		seated_at: string | null;
		qr_token: string;
	}

	const isBn = $derived(i18n.isBangla);

	let loading = $state(true);
	let busy = $state(false);
	let date = $state('');
	let today = $state('');
	let tz = $state('Asia/Dhaka');
	let areas = $state<FloorArea[]>([]);
	let reservations = $state<LiveReservation[]>([]);
	let counts = $state<Record<string, number>>({});
	let holdMin = $state(15);
	let areaIdx = $state(0);
	let now = $state(Date.now());
	let filter = $state<'upcoming' | 'seated' | 'all'>('upcoming');
	let focusRes = $state<string | null>(null);
	let pickingRes = $state<LiveReservation | null>(null);
	let pickingSeat = $state(false); // true when the tap should also seat the party
	let tableOpen = $state<FloorTable | null>(null);
	let walkInOpen = $state(false);
	let walkInParty = $state(2);
	let tableParty = $state(2);
	let seenPending: Set<string> | null = null;

	const area = $derived(areas[areaIdx] as FloorArea | undefined);
	const tableById = $derived(new Map(areas.flatMap((a) => a.tables).map((t) => [t.id, t])));
	const highlight = $derived.by(() => {
		const r = reservations.find((x) => x.id === (pickingRes?.id ?? focusRes));
		return r ? r.table_ids : null;
	});
	const visibleRes = $derived(
		reservations.filter((r) => {
			if (filter === 'all') return true;
			if (filter === 'seated') return r.status === 'seated';
			return r.status === 'pending' || r.status === 'confirmed';
		})
	);
	const unassigned = $derived(reservations.filter((r) => (r.status === 'pending' || r.status === 'confirmed') && r.table_ids.length === 0).length);
	const covers = $derived(
		reservations.filter((r) => r.status !== 'cancelled' && r.status !== 'no_show').reduce((s, r) => s + r.party_size, 0)
	);

	function msg(e: unknown): string {
		if (e instanceof ApiError) return pickLang(e.message, isBn);
		return t('something_went_wrong');
	}

	function fmtTime(iso: string): string {
		try {
			return new Date(iso).toLocaleTimeString(isBn ? 'bn-BD' : 'en-GB', { hour: '2-digit', minute: '2-digit', timeZone: tz });
		} catch {
			return new Date(iso).toLocaleTimeString();
		}
	}
	function fmtDate(d: string): string {
		if (!d) return '';
		const [y, m, dd] = d.split('-').map(Number);
		return new Date(Date.UTC(y, m - 1, dd, 12)).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' });
	}
	function shiftDate(d: string, days: number): string {
		const [y, m, dd] = d.split('-').map(Number);
		const t = new Date(Date.UTC(y, m - 1, dd + days, 12));
		return t.toISOString().slice(0, 10);
	}

	async function load(showSpinner = true) {
		if (showSpinner) loading = true;
		try {
			const res = await api.get<any>(`/restaurants/my/floor/live${date ? `?date=${date}` : ''}`);
			if (res.success && res.data) {
				const d = res.data;
				areas = d.areas || [];
				reservations = d.reservations || [];
				counts = d.counts || {};
				const pending = reservations.filter((r) => r.status === 'pending');
				if (seenPending && (!date || d.date === date)) {
					const fresh = pending.filter((r) => !seenPending!.has(r.id));
					if (fresh.length)
						toast.info(
							isBn
								? `নতুন বুকিং অনুরোধ: ${fresh.map((r) => `${r.guest_name} (${r.party_size} জন)`).join(', ')}`
								: `New booking request: ${fresh.map((r) => `${r.guest_name} (${r.party_size})`).join(', ')}`,
							{ duration: 8000 }
						);
				}
				seenPending = new Set(pending.map((r) => r.id));
				tz = d.timezone || tz;
				holdMin = d.settings?.hold_no_show_min ?? 15;
				if (!date) {
					date = d.date;
					today = d.date;
				}
				if (areaIdx >= areas.length) areaIdx = 0;
				if (tableOpen) tableOpen = tableById.get(tableOpen.id) ?? null;
				if (pickingRes) pickingRes = reservations.find((r) => r.id === pickingRes!.id) ?? null;
			}
		} catch (e) {
			if (showSpinner) toast.error(msg(e));
		} finally {
			loading = false;
		}
	}

	async function run(fn: () => Promise<unknown>, ok?: string) {
		busy = true;
		try {
			await fn();
			if (ok) toast.success(ok);
			await load(false);
			return true;
		} catch (e) {
			toast.error(msg(e));
			return false;
		} finally {
			busy = false;
		}
	}

	async function assign(r: LiveReservation, tableIds: string[]) {
		busy = true;
		try {
			await api.post(`/restaurants/my/reservations/${r.id}/assign`, { table_ids: tableIds });
		} catch (e) {
			if (e instanceof ApiError && (e.code === 'too_small' || e.code === 'table_conflict')) {
				if (!confirm(`${pickLang(e.message, isBn)}\n\n${t('ui_assign_here_anyway')}`)) {
					busy = false;
					return false;
				}
				try {
					await api.post(`/restaurants/my/reservations/${r.id}/assign`, { table_ids: tableIds, force: true });
				} catch (e2) {
					toast.error(msg(e2));
					busy = false;
					return false;
				}
			} else {
				toast.error(msg(e));
				busy = false;
				return false;
			}
		}
		busy = false;
		const codes = tableIds.map((id) => tableById.get(id)?.code).filter(Boolean).join(' + ');
		toast.success(isBn ? `${r.guest_name} → ${codes}` : `${r.guest_name} → ${codes}`);
		pickingRes = null;
		await load(false);
		return true;
	}

	async function setStatus(r: LiveReservation, status: string) {
		busy = true;
		try {
			try {
				await api.put(`/restaurants/my/reservations/${r.id}/status`, { status });
			} catch (e) {
				if (!(e instanceof ApiError && e.code === 'table_busy')) throw e;
				if (!confirm(`${pickLang(e.message, isBn)}\n\n${t('ui_have_the_previous_guests_left_seat_anyway')}`)) return false;
				await api.put(`/restaurants/my/reservations/${r.id}/status`, { status, force: true });
			}
			toast.success(statusToast(status, r.guest_name));
			await load(false);
			return true;
		} catch (e) {
			toast.error(msg(e));
			return false;
		} finally {
			busy = false;
		}
	}

	function statusToast(st: string, name: string): string {
		const m: Record<string, [string, string]> = {
			confirmed: ['confirmed', 'কনফার্ম হয়েছে'],
			seated: ['seated', 'বসানো হয়েছে'],
			completed: ['finished', 'শেষ হয়েছে'],
			cancelled: ['cancelled', 'বাতিল হয়েছে'],
			no_show: ['marked no-show', 'আসেননি হিসেবে চিহ্নিত']
		};
		return isBn ? `${name} ${m[st]?.[1] ?? st}` : `${name} ${m[st]?.[0] ?? st}`;
	}

	async function seatReservation(r: LiveReservation, tableId?: string) {
		if (tableId && !r.table_ids.includes(tableId)) {
			const ok = await assign(r, [tableId]);
			if (!ok) return;
		}
		if (!tableId && r.table_ids.length === 0) {
			pickingRes = r;
			pickingSeat = true;
			toast.info(t('ui_tap_a_table_on_the_map_to_seat_them'));
			return;
		}
		await setStatus(r, 'seated');
		tableOpen = null;
	}

	const setTable = (t: FloorTable, status: LiveStatus, party?: number) =>
		run(() => api.put(`/restaurants/my/floor/tables/${t.id}/live`, { status, party_size: party ?? 0 })).then((ok) => {
			if (ok) tableOpen = null;
		});

	async function walkIn(tableId?: string, party = walkInParty) {
		busy = true;
		try {
			const res = await api.post<{ table_code: string }>('/restaurants/my/floor/walk-in', {
				party_size: party,
				table_ids: tableId ? [tableId] : []
			});
			toast.success(isBn ? `ওয়াক-ইন বসানো হয়েছে: ${res.data?.table_code}` : `Walk-in seated at ${res.data?.table_code}`);
			walkInOpen = false;
			tableOpen = null;
			await load(false);
		} catch (e) {
			toast.error(msg(e));
		} finally {
			busy = false;
		}
	}

	async function onTableClick(t: FloorTable) {
		if (pickingRes) {
			const r = pickingRes;
			const seat = pickingSeat;
			pickingSeat = false;
			if ((await assign(r, [t.id])) && seat) await setStatus(r, 'seated');
			return;
		}
		tableParty = t.live_party_size || Math.min(Math.max(t.min_capacity, 2), t.max_capacity);
		tableOpen = t;
	}

	function onDrop(tableId: string, resId: string) {
		const r = reservations.find((x) => x.id === resId);
		if (r) assign(r, [tableId]);
	}

	function lateBy(r: LiveReservation): number | null {
		const m = minutesSince(r.reservation_time, now);
		return m !== null && Date.parse(r.reservation_time) < now ? m : null;
	}

	const STATUS_BADGE: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-800 dark:bg-amber-950/50 dark:text-amber-300',
		confirmed: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/50 dark:text-emerald-300',
		seated: 'bg-blue-100 text-blue-800 dark:bg-blue-950/50 dark:text-blue-300',
		completed: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300',
		cancelled: 'bg-rose-100 text-rose-700 dark:bg-rose-950/50 dark:text-rose-300',
		no_show: 'bg-rose-100 text-rose-700 dark:bg-rose-950/50 dark:text-rose-300'
	};
	const STATUS_WORD: Record<string, [string, string]> = {
		pending: ['Pending', 'অপেক্ষমাণ'],
		confirmed: ['Confirmed', 'কনফার্মড'],
		seated: ['Seated', 'বসেছে'],
		completed: ['Done', 'শেষ'],
		cancelled: ['Cancelled', 'বাতিল'],
		no_show: ['No-show', 'আসেননি']
	};
	const LEGEND: DisplayStatus[] = ['free', 'reserved', 'seated', 'ordered', 'bill', 'cleaning'];
	const chipBtn =
		'inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-[#00B860] cursor-pointer transition-colors';

	onMount(() => {
		load();
		const tick = setInterval(() => (now = Date.now()), 30_000);
		const poll = setInterval(() => {
			if (!document.hidden && !busy && !tableOpen) load(false);
		}, 30_000);
		return () => {
			clearInterval(tick);
			clearInterval(poll);
		};
	});
</script>

<svelte:head>
	<title>{t('ui_live_floor_kazi_merchant')}</title>
</svelte:head>

<div class="space-y-4">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<MonitorPlay class="w-6 h-6 text-[#00EB79]" />
				{t('ui_live_floor_2')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn
					? `${reservations.length}টি রিজার্ভেশন · ${covers} জন অতিথি${unassigned ? ` · ${unassigned}টিতে টেবিল দেওয়া বাকি` : ''}`
					: `${reservations.length} reservations · ${covers} guests${unassigned ? ` · ${unassigned} need a table` : ''}`}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<div class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900">
				<button type="button" class="p-2 cursor-pointer disabled:opacity-40" disabled={!date} onclick={() => ((date = shiftDate(date, -1)), load())} aria-label={t('ui_previous_day')}><ChevronLeft class="w-4 h-4" /></button>
				<input type="date" bind:value={date} onchange={() => load()} class="bg-transparent text-sm font-bold px-1 focus:outline-none" aria-label={t('ref_col_date')} />
				<button type="button" class="p-2 cursor-pointer disabled:opacity-40" disabled={!date} onclick={() => ((date = shiftDate(date, 1)), load())} aria-label={t('ui_next_day')}><ChevronRight class="w-4 h-4" /></button>
			</div>
			{#if date !== today}
				<button type="button" class={chipBtn} onclick={() => ((date = today), load())}>{t('ui_today')}</button>
			{/if}
			<Button onclick={() => (walkInOpen = true)} class="rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold gap-1.5 cursor-pointer h-9">
				<UserPlus class="w-4 h-4" />{t('ui_seat_walk_in')}
			</Button>
			<button type="button" class={chipBtn} onclick={() => load()} aria-label={t('refresh')}>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</button>
			<a href="/merchant/floor-plan" class={chipBtn}><LayoutGrid class="w-4 h-4" />{t('ui_edit_layout')}</a>
		</div>
	</div>

	{#if loading && areas.length === 0}
		<div class="h-[480px] rounded-3xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
	{:else if areas.length === 0}
		<div class="rounded-3xl border border-dashed border-slate-300 dark:border-slate-700 p-10 text-center space-y-3">
			<Armchair class="w-10 h-10 mx-auto text-slate-300" />
			<p class="font-bold text-slate-700 dark:text-slate-200">{t('ui_no_tables_set_up_yet')}</p>
			<a href="/merchant/floor-plan"><Button class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer">{t('ui_create_your_floor_plan')}</Button></a>
		</div>
	{:else}
		<!-- status counters -->
		<div class="flex flex-wrap gap-2">
			{#each LEGEND as st (st)}
				<span class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-bold" style="background:{STATUS_META[st].fill};border-color:{STATUS_META[st].stroke};color:{STATUS_META[st].text}">
					{isBn ? STATUS_META[st].bn : STATUS_META[st].en}
					<span class="tabular-nums">{counts[st] || 0}</span>
				</span>
			{/each}
		</div>

		{#if pickingRes}
			<div class="flex flex-wrap items-center justify-between gap-2 rounded-2xl bg-indigo-600 text-white px-4 py-3">
				<span class="text-sm font-bold flex items-center gap-2">
					<Hand class="w-4 h-4" />
					{isBn
						? `${pickingRes.guest_name} (${pickingRes.party_size} জন) — যে টেবিলে বসাবেন সেটায় ট্যাপ করুন`
						: `${pickingRes.guest_name} (${pickingRes.party_size}) — tap the table to put them on`}
				</span>
				<button type="button" class="rounded-lg bg-white/15 hover:bg-white/25 px-3 py-1 text-xs font-bold cursor-pointer" onclick={() => ((pickingRes = null), (pickingSeat = false))}>{t('p4_cancel')}</button>
			</div>
		{/if}

		<div class="grid gap-4 lg:grid-cols-[1fr_340px] items-start">
			<div class="space-y-3 min-w-0">
				{#if areas.length > 1}
					<div class="flex gap-1 overflow-x-auto">
						{#each areas as a, i (a.id)}
							{@const free = a.tables.filter((t) => t.is_active && (t.display_status || t.live_status) === 'free').length}
							<button
								type="button"
								onclick={() => (areaIdx = i)}
								class="shrink-0 rounded-xl px-3 py-1.5 text-sm font-bold cursor-pointer {i === areaIdx
									? 'bg-[#04110D] text-white dark:bg-[#00EB79] dark:text-[#04110D]'
									: 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
							>
								{isBn && a.name_bn ? a.name_bn : a.name}
								<span class="ml-1 text-[11px] opacity-75">{free}/{a.tables.filter((t) => t.is_active).length}</span>
							</button>
						{/each}
					</div>
				{/if}
				{#if area}
					<FloorPlan {area} mode="live" {now} {isBn} {highlight} timeZone={tz} selected={tableOpen ? [{ kind: 'table', id: tableOpen.id }] : []} ontableclick={onTableClick} ondropreservation={onDrop} maxHeight="74vh" />
				{/if}
				<p class="text-[11px] text-slate-500">
					{t('ui_tap_a_table_to_seat_bill_or_clear_it_drag_')}
				</p>
			</div>

			<!-- reservations -->
			<aside class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 overflow-hidden lg:sticky lg:top-4">
				<div class="flex items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 px-4 py-3">
					<h2 class="text-sm font-extrabold text-slate-900 dark:text-white">{fmtDate(date)}</h2>
					<div class="inline-flex rounded-lg bg-slate-100 dark:bg-slate-900 p-0.5">
						{#each [{ k: 'upcoming', en: 'Upcoming', bn: 'আসছে' }, { k: 'seated', en: 'Seated', bn: 'বসেছে' }, { k: 'all', en: 'All', bn: 'সব' }] as f (f.k)}
							<button
								type="button"
								onclick={() => (filter = f.k as typeof filter)}
								class="rounded-md px-2 py-1 text-[11px] font-bold cursor-pointer {filter === f.k ? 'bg-white dark:bg-slate-800 shadow-sm text-slate-900 dark:text-white' : 'text-slate-500'}"
							>
								{isBn ? f.bn : f.en}
							</button>
						{/each}
					</div>
				</div>
				<div class="max-h-[70vh] overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
					{#if visibleRes.length === 0}
						<p class="p-6 text-center text-sm text-slate-500">{t('ui_no_reservations')}</p>
					{/if}
					{#each visibleRes as r (r.id)}
						{@const late = lateBy(r)}
						{@const canSeat = r.status === 'pending' || r.status === 'confirmed'}
						<div
							class="p-3 space-y-2 transition-colors {focusRes === r.id ? 'bg-indigo-50/70 dark:bg-indigo-950/30' : ''} {canSeat || r.status === 'seated' ? 'cursor-grab active:cursor-grabbing' : ''}"
							draggable={canSeat || r.status === 'seated'}
							ondragstart={(e) => {
								e.dataTransfer?.setData('text/reservation-id', r.id);
								focusRes = r.id;
							}}
							onmouseenter={() => (focusRes = r.id)}
							onmouseleave={() => focusRes === r.id && (focusRes = null)}
							role="listitem"
						>
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<div class="flex items-center gap-2">
										<span class="font-mono font-black text-sm text-slate-900 dark:text-white">{fmtTime(r.reservation_time)}</span>
										<span class="rounded-full px-2 py-0.5 text-[10px] font-bold {STATUS_BADGE[r.status] || STATUS_BADGE.completed}">{isBn ? STATUS_WORD[r.status]?.[1] : STATUS_WORD[r.status]?.[0]}</span>
										{#if canSeat && late !== null && late > 0}
											<span class="text-[10px] font-bold {late > holdMin ? 'text-rose-600' : 'text-amber-600'} flex items-center gap-0.5"><Clock class="w-3 h-3" />{isBn ? `${late} মিনিট দেরি` : `${late}m late`}</span>
										{/if}
									</div>
									<div class="text-sm font-bold text-slate-800 dark:text-slate-100 truncate">{r.guest_name} · {r.party_size} {t('ui_guests_3')}</div>
									{#if r.guest_phone}<div class="text-[11px] text-slate-500">{r.guest_phone}</div>{/if}
								</div>
								<span class="shrink-0 rounded-lg px-2 py-1 text-xs font-black font-mono {r.table_ids.length ? 'bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-100' : 'bg-amber-100 text-amber-800 dark:bg-amber-950/50 dark:text-amber-300'}">
									{r.table_code || (t('ui_no_table'))}
								</span>
							</div>
							{#if r.notes || r.seating_preference}
								<div class="text-[11px] text-slate-500">
									{#if r.seating_preference}<span class="font-semibold text-indigo-600 dark:text-indigo-300">{featureLabel(r.seating_preference, isBn)}</span>{/if}
									{#if r.notes}{r.seating_preference ? ' · ' : ''}{r.notes}{/if}
								</div>
							{/if}
							<div class="flex flex-wrap gap-1.5">
								{#if r.status === 'pending'}
									<button type="button" class={chipBtn} disabled={busy} onclick={() => setStatus(r, 'confirmed')}><Check class="w-3.5 h-3.5" />{t('ui_confirm')}</button>
								{/if}
								{#if canSeat}
									<button type="button" class="{chipBtn} border-blue-300! text-blue-700! dark:text-blue-300!" disabled={busy} onclick={() => seatReservation(r)}><Armchair class="w-3.5 h-3.5" />{t('ui_seat')}</button>
									<button type="button" class={chipBtn} disabled={busy} onclick={() => ((pickingRes = r), (pickingSeat = false))}><Hand class="w-3.5 h-3.5" />{t('ui_move')}</button>
									{#if late !== null && late > holdMin}
										<button type="button" class="{chipBtn} text-rose-600!" disabled={busy} onclick={() => setStatus(r, 'no_show')}>{t('ui_no_show')}</button>
									{/if}
									<button type="button" class="{chipBtn} text-slate-500!" disabled={busy} onclick={() => confirm(t('ui_cancel_this_reservation')) && setStatus(r, 'cancelled')}><X class="w-3.5 h-3.5" /></button>
								{:else if r.status === 'seated'}
									<button type="button" class={chipBtn} disabled={busy} onclick={() => setStatus(r, 'completed')}><Check class="w-3.5 h-3.5" />{t('ui_finished')}</button>
									<button type="button" class={chipBtn} disabled={busy} onclick={() => ((pickingRes = r), (pickingSeat = false))}><Hand class="w-3.5 h-3.5" />{t('ui_move')}</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</aside>
		</div>
	{/if}
</div>

<!-- table actions -->
<Dialog.Root open={!!tableOpen} onOpenChange={(o) => !o && (tableOpen = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		{#if tableOpen}
			{@const t = tableOpen}
			{@const st = (t.display_status || t.live_status || 'free') as DisplayStatus}
			{@const seatedRes = t.live_reservation_id ? reservations.find((r) => r.id === t.live_reservation_id) : undefined}
			{@const nextRes = t.next_reservation ? reservations.find((r) => r.id === t.next_reservation?.id) : undefined}
			<Dialog.Header>
				<Dialog.Title class="flex items-center gap-2">
					{t('table')} {t.code}
					<span class="rounded-full border px-2 py-0.5 text-[11px] font-bold" style="background:{STATUS_META[st].fill};border-color:{STATUS_META[st].stroke};color:{STATUS_META[st].text}">{isBn ? STATUS_META[st].bn : STATUS_META[st].en}</span>
				</Dialog.Title>
				<Dialog.Description class="text-xs">
					{t.min_capacity}–{t.max_capacity} {t('ui_guests_3')}{t.features.length ? ' · ' + t.features.map((f) => featureLabel(f, isBn)).join(', ') : ''}
				</Dialog.Description>
			</Dialog.Header>

			<div class="space-y-3 text-sm">
				{#if t.live_status !== 'free' && t.live_status !== 'cleaning'}
					<div class="rounded-xl bg-blue-50 dark:bg-blue-950/30 px-3 py-2">
						<div class="font-bold text-slate-800 dark:text-slate-100">
							{seatedRes ? seatedRes.guest_name : t('ui_walk_in')} · {t.live_party_size ?? '?'} {t('ui_guests_3')}
						</div>
						<div class="text-xs text-slate-500">{isBn ? `${minutesSince(t.live_since, now) ?? 0} মিনিট ধরে বসে আছেন` : `Seated ${minutesSince(t.live_since, now) ?? 0} min ago`}</div>
					</div>
				{/if}
				{#if t.next_reservation}
					<div class="rounded-xl bg-amber-50 dark:bg-amber-950/30 px-3 py-2">
						<div class="text-xs font-bold text-amber-800 dark:text-amber-300">{t('ui_next_booking')}</div>
						<div class="font-bold text-slate-800 dark:text-slate-100">{fmtTime(t.next_reservation.time)} · {t.next_reservation.guest_name} · {t.next_reservation.party_size} {t('ui_guests_3')}</div>
					</div>
				{/if}

				{#if t.live_status === 'free' || t.live_status === 'cleaning'}
					{#if nextRes && (nextRes.status === 'pending' || nextRes.status === 'confirmed')}
						<Button disabled={busy} onclick={() => seatReservation(nextRes, t.id)} class="w-full rounded-xl bg-blue-600 hover:bg-blue-700 text-white font-bold gap-1.5 cursor-pointer">
							<Armchair class="w-4 h-4" />{isBn ? `${nextRes.guest_name}-কে বসান` : `Seat ${nextRes.guest_name}`}
						</Button>
					{/if}
					<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3 space-y-2">
						<div class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('ui_walk_in_how_many')}</div>
						<div class="flex flex-wrap gap-1">
							{#each Array.from({ length: Math.min(t.max_capacity, 10) }, (_, i) => i + 1) as n}
								<button type="button" onclick={() => (tableParty = n)} class="w-9 h-9 rounded-lg text-sm font-bold border cursor-pointer {tableParty === n ? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857]' : 'border-slate-200 dark:border-slate-700'}">{n}</button>
							{/each}
						</div>
						<Button disabled={busy} onclick={() => walkIn(t.id, tableParty)} class="w-full rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold cursor-pointer gap-1.5">
							<UserPlus class="w-4 h-4" />{t('ui_seat_here')}
						</Button>
					</div>
					{#if t.live_status === 'cleaning'}
						<Button variant="outline" disabled={busy} onclick={() => setTable(t, 'free')} class="w-full rounded-xl font-bold cursor-pointer">{t('ui_cleaned_mark_free')}</Button>
					{:else}
						<Button variant="outline" disabled={busy} onclick={() => setTable(t, 'cleaning')} class="w-full rounded-xl font-bold cursor-pointer">{t('ui_needs_cleaning')}</Button>
					{/if}
				{:else}
					<div class="grid grid-cols-2 gap-2">
						{#if t.live_status === 'seated'}
							<Button variant="outline" disabled={busy} onclick={() => setTable(t, 'ordered')} class="rounded-xl font-bold cursor-pointer">{t('ui_ordered')}</Button>
						{/if}
						{#if t.live_status !== 'bill'}
							<Button variant="outline" disabled={busy} onclick={() => setTable(t, 'bill')} class="rounded-xl font-bold cursor-pointer">{t('ui_bill_requested')}</Button>
						{/if}
						<Button disabled={busy} onclick={() => setTable(t, 'cleaning')} class="rounded-xl bg-[#04110D] text-white hover:bg-black dark:bg-[#00EB79] dark:text-[#04110D] font-bold cursor-pointer col-span-2">
							{t('ui_guests_left_clear_table')}
						</Button>
					</div>
				{/if}
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- walk-in -->
<Dialog.Root open={walkInOpen} onOpenChange={(o) => (walkInOpen = o)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('ui_walk_in_guests')}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{t('ui_tell_us_how_many_we_ll_pick_the_best_free_')}
			</Dialog.Description>
		</Dialog.Header>
		<div class="flex flex-wrap gap-1.5">
			{#each [1, 2, 3, 4, 5, 6, 7, 8, 10, 12] as n}
				<button type="button" onclick={() => (walkInParty = n)} class="w-11 h-11 rounded-xl text-sm font-bold border cursor-pointer {walkInParty === n ? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857]' : 'border-slate-200 dark:border-slate-700'}">{n}</button>
			{/each}
		</div>
		<Dialog.Footer class="pt-2">
			<Button disabled={busy} onclick={() => walkIn()} class="w-full rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold cursor-pointer gap-1.5">
				{#if busy}<Loader2 class="w-4 h-4 animate-spin" />{:else}<UserPlus class="w-4 h-4" />{/if}
				{isBn ? `${walkInParty} জনকে বসান` : `Seat ${walkInParty} now`}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
