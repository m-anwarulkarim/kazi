<script lang="ts">
	/**
	 * Kitchen Display System. Built on F1's shared lib: `Poller` (via KdsBoard), the single `sound` manager,
	 * `OrderActions` / `OrderDialogs` (accept confirm + reject reason dialog, no window.prompt), `LiveIndicator`.
	 * Statuses use `normalizeOrderStatus` (on_the_way stays its own status).
	 */
	import { onMount } from 'svelte';
	import {
		AlertTriangle,
		Bike,
		CalendarClock,
		CheckCircle2,
		CookingPot,
		Flame,
		Kanban,
		LayoutGrid,
		PackageCheck,
		RefreshCw,
		Search,
		Sun,
		ArrowUpDown,
		Volume2,
		VolumeX,
		X
	} from 'lucide-svelte';
	import { formatNumber, i18n, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { showDesktopNotification } from '$lib/utils/desktop-notification';
	import { Button } from '$lib/components/ui/button/index.js';
	import { clock } from '../_lib/clock.svelte';
	import { sound } from '../_lib/sound.svelte';
	import { tr, waitingMinutes } from '../_lib/format';
	import { KdsBoard, type KdsTicket } from '../_lib/kds.svelte';
	import LiveIndicator from '../_components/LiveIndicator.svelte';
	import OrderDialogs from '../_components/OrderDialogs.svelte';
	import KdsTicketCard from '../_components/KdsTicketCard.svelte';

	type Tab = 'all' | 'new' | 'cooking' | 'ready' | 'transit' | 'scheduled' | 'history';
	type View = 'grid' | 'kanban';
	type Filter = 'all' | 'overdue' | 'no_rider';

	const REMINDER_MS = 45000;
	const WAKELOCK_STORAGE_KEY = 'kazi_merchant_kds_wakelock';

	const board = new KdsBoard();
	const poller = board.poller;
	const isPharmacy = $derived(merchantStore.merchant?.business_type === 'pharmacy');
	const isBn = $derived(i18n.isBangla);

	let view = $state<View>('grid');
	let tab = $state<Tab>('new');
	let query = $state('');
	let filter = $state<Filter>('all');
	let fifo = $state(true);
	let wakeLockEnabled = $state(true);
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	let wakeLockSentinel: any = null;

	const isUpcoming = (t: KdsTicket) => Boolean(t.is_upcoming);
	const isNew = (t: KdsTicket) => !isUpcoming(t) && (t.status === 'PLACED' || t.status === 'ACCEPTED_BY_RESTAURANT');
	const isCooking = (t: KdsTicket) => !isUpcoming(t) && t.status === 'PREPARING';
	const isReady = (t: KdsTicket) => !isUpcoming(t) && t.status === 'READY_FOR_PICKUP';
	const isTransit = (t: KdsTicket) => !isUpcoming(t) && (t.status === 'PICKED_UP' || t.status === 'ON_THE_WAY');
	const isHistory = (t: KdsTicket) => !isUpcoming(t) && (t.status === 'DELIVERED' || t.status === 'CANCELLED' || t.status === 'REFUNDED');
	const isOverdue = (t: KdsTicket) =>
		!isUpcoming(t) &&
		(t.status === 'PREPARING' || t.status === 'ACCEPTED_BY_RESTAURANT') &&
		waitingMinutes(t.prep_started_at || t.confirmed_at || t.created_at, clock.now) > t.prep_time_min;

	const newT = $derived(board.tickets.filter(isNew));
	const cookingT = $derived(board.tickets.filter(isCooking));
	const readyT = $derived(board.tickets.filter(isReady));
	const transitT = $derived(board.tickets.filter(isTransit));
	const scheduledT = $derived(board.tickets.filter(isUpcoming));
	const historyT = $derived(board.tickets.filter(isHistory));
	const activeT = $derived(board.tickets.filter((t) => !isHistory(t) && !isUpcoming(t)));
	const overdueCount = $derived(board.tickets.filter(isOverdue).length);

	const tabs = $derived([
		{ key: 'new' as Tab, label: t('new_3'), count: newT.length, icon: CookingPot },
		{ key: 'cooking' as Tab, label: isPharmacy ? (isBn ? 'প্যাকিং' : 'Packing') : t('cooking'), count: cookingT.length, icon: Flame },
		{ key: 'ready' as Tab, label: t('ready'), count: readyT.length, icon: CheckCircle2 },
		{ key: 'transit' as Tab, label: t('on_the_way_3'), count: transitT.length, icon: Bike },
		{ key: 'scheduled' as Tab, label: t('scheduled'), count: scheduledT.length, icon: CalendarClock },
		{ key: 'history' as Tab, label: t('history_24h'), count: historyT.length, icon: PackageCheck },
		{ key: 'all' as Tab, label: t('all_active'), count: activeT.length, icon: LayoutGrid }
	]);

	function refine(list: KdsTicket[]): KdsTicket[] {
		let out = list;
		if (filter === 'overdue') out = out.filter(isOverdue);
		else if (filter === 'no_rider') out = out.filter((t) => t.requires_rider && !t.driver_id && !t.rider_id && !isHistory(t));
		const q = query.trim().toLowerCase();
		if (q) {
			out = out.filter(
				(t) =>
					t.order_number.toLowerCase().includes(q) ||
					(t.delivery_notes ?? '').toLowerCase().includes(q) ||
					t.items.some((i) => i.item_name.toLowerCase().includes(q) || (i.notes ?? '').toLowerCase().includes(q))
			);
		}
		const dir = fifo ? 1 : -1;
		return [...out].sort((a, b) => (new Date(a.created_at).getTime() - new Date(b.created_at).getTime()) * dir);
	}

	const shown = $derived(
		refine(
			{ all: activeT, new: newT, cooking: cookingT, ready: readyT, transit: transitT, scheduled: scheduledT, history: historyT }[tab]
		)
	);

	const columns = $derived([
		{ key: 'new', title: t('new_orders_2'), tone: 'border-amber-300/80 bg-amber-50/50', list: refine(newT) },
		{ key: 'cooking', title: isPharmacy ? (isBn ? 'প্যাকিং' : 'Packing') : t('cooking'), tone: 'border-violet-300/80 bg-violet-50/50', list: refine(cookingT) },
		{ key: 'ready', title: t('ready'), tone: 'border-emerald-300/80 bg-emerald-50/50', list: refine(readyT) },
		{ key: 'transit', title: t('on_the_way_3'), tone: 'border-cyan-300/80 bg-cyan-50/50', list: refine(transitT) }
	]);

	function setView(v: View) {
		view = v;
		try {
			localStorage.setItem('kazi_merchant_kds_view', v);
		} catch {
			/* storage unavailable */
		}
	}

	function readWakeLockPref(): boolean {
		try {
			return localStorage.getItem(WAKELOCK_STORAGE_KEY) !== '0';
		} catch {
			return true;
		}
	}

	async function requestWakeLock() {
		if (!wakeLockEnabled || typeof navigator === 'undefined' || !('wakeLock' in navigator)) return;
		try {
			if (wakeLockSentinel && !wakeLockSentinel.released) return;
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			wakeLockSentinel = await (navigator as any).wakeLock.request('screen');
			wakeLockSentinel?.addEventListener?.('release', () => {
				wakeLockSentinel = null;
			});
		} catch {
			wakeLockSentinel = null;
		}
	}

	function releaseWakeLock() {
		try {
			wakeLockSentinel?.release?.()?.catch?.(() => {});
		} catch {
			/* ignore */
		}
		wakeLockSentinel = null;
	}

	function toggleWakeLock() {
		wakeLockEnabled = !wakeLockEnabled;
		try {
			localStorage.setItem(WAKELOCK_STORAGE_KEY, wakeLockEnabled ? '1' : '0');
		} catch {
			/* ignore */
		}
		if (wakeLockEnabled) {
			void requestWakeLock();
		} else {
			releaseWakeLock();
		}
	}

	const onVisibilityChange = () => {
		if (typeof document !== 'undefined' && document.visibilityState === 'visible' && wakeLockEnabled) {
			void requestWakeLock();
		}
	};

	// 3.6 Reminder chime: while at least one ticket is PLACED, unpaid online and upcoming excluded
	const needsReminder = $derived(
		board.tickets.some((t) => t.status === 'PLACED' && !t.awaiting_payment && !t.is_upcoming)
	);

	let reminderTimer: ReturnType<typeof setInterval> | null = null;

	$effect(() => {
		if (needsReminder) {
			if (!reminderTimer) {
				reminderTimer = setInterval(() => {
					if (sound.enabled && !sound.blocked) {
						sound.chime();
					}
				}, REMINDER_MS);
			}
		} else {
			if (reminderTimer) {
				clearInterval(reminderTimer);
				reminderTimer = null;
			}
		}
		return () => {
			if (reminderTimer) {
				clearInterval(reminderTimer);
				reminderTimer = null;
			}
		};
	});

	let prevNewTCount = 0;
	$effect(() => {
		const count = newT.length;
		if (count > prevNewTCount) {
			showDesktopNotification(
				t('new_order_arrived'),
				{ body: i18n.isBangla ? `${count}টি অর্ডার অপেক্ষা করছে` : `${count} order(s) waiting`, tag: 'kds-new-order' }
			);
		}
		prevNewTCount = count;
	});

	onMount(() => {
		try {
			const saved = localStorage.getItem('kazi_merchant_kds_view');
			if (saved === 'grid' || saved === 'kanban') view = saved;
		} catch {
			/* ignore */
		}

		wakeLockEnabled = readWakeLockPref();
		if (wakeLockEnabled) void requestWakeLock();
		if (typeof document !== 'undefined') {
			document.addEventListener('visibilitychange', onVisibilityChange);
		}

		const release = sound.retain();
		const releaseClock = clock.retain();
		void board.start();

		return () => {
			if (typeof document !== 'undefined') {
				document.removeEventListener('visibilitychange', onVisibilityChange);
			}
			releaseWakeLock();
			if (reminderTimer) {
				clearInterval(reminderTimer);
				reminderTimer = null;
			}
			board.stop();
			releaseClock();
			release();
		};
	});

	const pill =
		'inline-flex items-center gap-1.5 px-4 min-h-11 rounded-xl text-xs font-bold border transition-colors cursor-pointer shrink-0';
</script>

<svelte:head>
	<title>{t('kitchen_display_kds_kazi_merchant')}</title>
</svelte:head>

<OrderDialogs actions={board.actions} />

<div class="space-y-5 max-w-7xl mx-auto px-2 sm:px-4 pb-12">
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4 pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<div class="w-12 h-12 rounded-2xl bg-linear-to-tr from-[#5B4DFF] to-violet-500 text-white flex items-center justify-center shadow-md shadow-[#5B4DFF]/20">
				<CookingPot class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900">{isPharmacy ? (isBn ? 'ফার্মেসি অর্ডার বোর্ড' : 'Pharmacy Order Board') : t('kitchen_display_19')}</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{isPharmacy ? (isBn ? 'লাইভ প্রেসক্রিপশন ও ওষুধ প্যাকিং এবং রাইডার হ্যান্ডওভার' : 'Live prescription & medicine queue, packing and rider handover') : t('live_tickets_prep_timers_and_rider_handover')}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<LiveIndicator
				failed={poller.failed}
				hidden={poller.hidden}
				paused={poller.paused}
				lastUpdated={poller.lastUpdated}
				errorMessage={poller.errorMessage}
				onretry={() => board.refresh()}
			/>
			<button
				type="button"
				onclick={() => sound.toggle()}
				aria-pressed={sound.enabled}
				class="{pill} {sound.enabled ? 'bg-emerald-50 border-emerald-300 text-emerald-700' : 'bg-slate-100 border-slate-300 text-slate-500'}"
				aria-label={sound.enabled ? t('mute_newticket_sound') : t('turn_on_newticket_sound')}
			>
				{#if sound.enabled}<Volume2 class="w-4 h-4" />{:else}<VolumeX class="w-4 h-4" />{/if}
				<span class="hidden sm:inline">{sound.enabled ? t('sound_on_20') : t('muted')}</span>
			</button>
			<button
				type="button"
				onclick={toggleWakeLock}
				aria-pressed={wakeLockEnabled}
				class="{pill} {wakeLockEnabled ? 'bg-amber-50 border-amber-300 text-amber-800' : 'bg-slate-100 border-slate-300 text-slate-500'}"
				aria-label={wakeLockEnabled ? t('screen_kept_awake') : t('keep_screen_awake')}
				title={t('keep_screen_on')}
			>
				<Sun class="w-4 h-4 {wakeLockEnabled ? 'text-amber-600' : 'text-slate-400'}" />
				<span class="hidden sm:inline">{t('keep_screen_on')}</span>
			</button>
			<div class="inline-flex p-1 rounded-xl bg-slate-100 border border-slate-200" role="group" aria-label={t('layout')}>
				<button
					type="button"
					onclick={() => setView('grid')}
					aria-pressed={view === 'grid'}
					class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-lg text-xs font-bold cursor-pointer {view === 'grid' ? 'bg-white text-[#5B4DFF] shadow-xs' : 'text-slate-600'}"
				>
					<LayoutGrid class="w-4 h-4" />{t('tabs_21')}
				</button>
				<button
					type="button"
					onclick={() => setView('kanban')}
					aria-pressed={view === 'kanban'}
					class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-lg text-xs font-bold cursor-pointer {view === 'kanban' ? 'bg-white text-[#5B4DFF] shadow-xs' : 'text-slate-600'}"
				>
					<Kanban class="w-4 h-4" />{t('board')}
				</button>
			</div>
			<Button
				variant="outline"
				onclick={() => board.refresh()}
				disabled={poller.refreshing}
				class="rounded-xl min-h-11 px-4 text-xs font-bold cursor-pointer gap-1.5"
				aria-label={t('refresh_tickets')}
			>
				<RefreshCw class="w-4 h-4 {poller.refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="hidden sm:inline">{t('common.refresh')}</span>
			</Button>
		</div>
	</div>

	{#if sound.enabled && sound.blocked}
		<button
			type="button"
			onclick={() => sound.unlock()}
			class="w-full min-h-12 rounded-2xl bg-amber-50 border-2 border-amber-300 text-amber-900 text-sm font-black cursor-pointer flex items-center justify-center gap-2"
		>
			<Volume2 class="w-5 h-5" />{t('tap_here_to_enable_the_neworder_sound')}
		</button>
	{/if}

	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
		<div class="p-4 rounded-2xl bg-amber-50/70 border border-amber-200">
			<div class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">{t('new_tickets')}</div>
			<div class="text-3xl font-black text-amber-950 mt-0.5">{formatNumber(newT.length)}</div>
		</div>
		<div class="p-4 rounded-2xl bg-violet-50/70 border border-violet-200">
			<div class="text-[11px] font-bold text-violet-800 uppercase tracking-wider">{isPharmacy ? (isBn ? 'প্যাকিং' : 'Packing') : t('cooking')}</div>
			<div class="text-3xl font-black text-violet-950 mt-0.5">{formatNumber(cookingT.length)}</div>
		</div>
		<div class="p-4 rounded-2xl bg-emerald-50/70 border border-emerald-200">
			<div class="text-[11px] font-bold text-emerald-800 uppercase tracking-wider">{t('ready')}</div>
			<div class="text-3xl font-black text-emerald-950 mt-0.5">{formatNumber(readyT.length)}</div>
		</div>
		<div class="p-4 rounded-2xl border {overdueCount > 0 ? 'bg-rose-50 border-rose-300 ring-2 ring-rose-200/50' : 'bg-slate-50 border-slate-200'}">
			<div class="text-[11px] font-bold uppercase tracking-wider {overdueCount > 0 ? 'text-rose-800' : 'text-slate-500'}">{t('overdue')}</div>
			<div class="text-3xl font-black mt-0.5 {overdueCount > 0 ? 'text-rose-600' : 'text-slate-700'}">{formatNumber(overdueCount)}</div>
		</div>
	</div>

	<div class="p-3 rounded-2xl bg-white border border-slate-200 flex flex-col md:flex-row gap-3 md:items-center">
		<div class="relative flex-1">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" aria-hidden="true" />
			<input
				type="search"
				bind:value={query}
				aria-label={t('search_tickets_22')}
				placeholder={t('search_order_item_or_note')}
				class="w-full pl-9 pr-10 min-h-11 rounded-xl text-sm bg-slate-50 border border-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
			/>
			{#if query}
				<button
					type="button"
					onclick={() => (query = '')}
					class="absolute right-1 top-1/2 -translate-y-1/2 w-10 h-10 flex items-center justify-center text-slate-400 hover:text-slate-700 cursor-pointer"
					aria-label={t('clear_search')}
				>
					<X class="w-4 h-4" />
				</button>
			{/if}
		</div>
		<div class="flex items-center gap-2 overflow-x-auto">
			<button
				type="button"
				aria-pressed={filter === 'overdue'}
				onclick={() => (filter = filter === 'overdue' ? 'all' : 'overdue')}
				class="{pill} {filter === 'overdue' ? 'bg-rose-50 border-rose-300 text-rose-700' : 'bg-white border-slate-200 text-slate-600'}"
			>
				<AlertTriangle class="w-4 h-4 text-rose-500" />{t('overdue_only')}
			</button>
			<button
				type="button"
				aria-pressed={filter === 'no_rider'}
				onclick={() => (filter = filter === 'no_rider' ? 'all' : 'no_rider')}
				class="{pill} {filter === 'no_rider' ? 'bg-amber-50 border-amber-300 text-amber-700' : 'bg-white border-slate-200 text-slate-600'}"
			>
				<Bike class="w-4 h-4 text-amber-600" />{t('needs_rider')}
			</button>
			<button
				type="button"
				onclick={() => (fifo = !fifo)}
				class="{pill} bg-white border-slate-200 text-slate-600"
				title={fifo ? t('oldest_tickets_first') : t('newest_tickets_first')}
			>
				<ArrowUpDown class="w-4 h-4 text-[#5B4DFF]" />{fifo ? t('oldest_first') : t('newest_first')}
			</button>
		</div>
	</div>

	{#if poller.loading}
		<div class="py-24 text-center bg-white rounded-3xl border border-slate-200" role="status">
			<div class="w-12 h-12 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-bold text-slate-500">{t('syncing_kitchen_tickets')}</p>
		</div>
	{:else if !poller.hasLoadedOnce && poller.failed}
		<div class="py-20 text-center bg-white rounded-3xl border border-rose-200 space-y-3" role="alert">
			<AlertTriangle class="w-8 h-8 text-rose-500 mx-auto" />
			<p class="text-sm font-bold text-slate-800">{poller.errorMessage || t('could_not_load_tickets')}</p>
			<Button onclick={() => board.refresh()} class="min-h-11 rounded-xl bg-[#5B4DFF] text-white font-bold cursor-pointer">
				{t('try_again')}
			</Button>
		</div>
	{:else if view === 'grid'}
		<div class="flex items-center gap-2 overflow-x-auto pb-1 border-b border-slate-200" role="tablist" aria-label={t('ticket_status')}>
			{#each tabs as t (t.key)}
				{@const Icon = t.icon}
				<button
					type="button"
					role="tab"
					id={`kds-tab-${t.key}`}
					aria-controls="kds-tabpanel"
					aria-selected={tab === t.key}
					onclick={() => (tab = t.key)}
					class="inline-flex items-center gap-2 px-4 min-h-12 rounded-2xl text-xs font-black border cursor-pointer shrink-0 {tab === t.key
						? 'bg-white border-[#5B4DFF] text-[#5B4DFF] shadow-xs'
						: 'bg-slate-50 border-transparent text-slate-600 hover:bg-slate-100'}"
				>
					<Icon class="w-4 h-4" />{t.label}
					<span class="px-2 py-0.5 rounded-full text-[11px] font-mono font-bold bg-slate-200 text-slate-700">{formatNumber(t.count)}</span>
				</button>
			{/each}
		</div>

		{#if shown.length === 0}
			<div
				id="kds-tabpanel"
				role="tabpanel"
				aria-labelledby={`kds-tab-${tab}`}
				class="py-20 text-center bg-white rounded-3xl border border-slate-200 space-y-2"
			>
				<CookingPot class="w-10 h-10 text-slate-300 mx-auto" />
				<h3 class="font-bold text-slate-800 text-sm">{t('no_kitchen_tickets_here')}</h3>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{query
						? tr(`No tickets match "${query}"`, `"${query}" এর সাথে মিলে এমন কোনো টিকিট নেই`)
						: t('new_orders_appear_here_automatically')}
				</p>
			</div>
		{:else}
			<div
				id="kds-tabpanel"
				role="tabpanel"
				aria-labelledby={`kds-tab-${tab}`}
				class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5"
			>
				{#each shown as t (t.id)}
					<KdsTicketCard ticket={t} actions={board.actions} prepBusy={board.prepBusy === t.id} onprep={(d) => board.adjustPrep(t, d)} />
				{/each}
			</div>
		{/if}
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
			{#each columns as col (col.key)}
				<section class="rounded-3xl border {col.tone} p-3.5 space-y-3 min-h-80 flex flex-col" aria-label={col.title}>
					<div class="flex items-center justify-between pb-2.5 border-b border-slate-200/70">
						<h2 class="font-black text-sm text-slate-900 truncate">{col.title}</h2>
						<span class="px-2 py-0.5 rounded-full bg-white border border-slate-200 font-mono text-xs font-bold">{formatNumber(col.list.length)}</span>
					</div>
					<div class="space-y-3 flex-1">
						{#each col.list as t (t.id)}
							<KdsTicketCard ticket={t} actions={board.actions} prepBusy={board.prepBusy === t.id} onprep={(d) => board.adjustPrep(t, d)} />
						{:else}
							<p class="py-12 text-center text-xs text-slate-400">{t('no_tickets_in_this_stage')}</p>
						{/each}
					</div>
				</section>
			{/each}
		</div>
	{/if}
</div>
