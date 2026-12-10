<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed, QrCode, Car, Copy, RefreshCw, LayoutGrid, MonitorPlay,
		Users, Clock, ChefHat, Star, Shield, Eye, Check, X, Bell,
		ArrowUpRight, Utensils, CalendarDays, TrendingUp, UserCheck,
		Package, MessageSquare, Hash, Timer, CircleDot, ChevronRight,
		Phone, MapPin, AlertCircle, Sparkles, FileText, Handshake, Lock
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let activeTab = $state<'reservations' | 'preorders' | 'groups' | 'qr' | 'pins' | 'reviews'>('reservations');
	let statusFilter = $state('all');
	let searchQuery = $state('');

	// Data
	let reservations = $state<any[]>([]);
	let stats = $state<any>(null);
	let tables = $state<any[]>([]);
	let curbsidePath = $state('');
	let preorders = $state<any[]>([]);
	let groupOrders = $state<any[]>([]);
	let qrSessions = $state<any[]>([]);
	let staffPins = $state<any[]>([]);
	let reviews = $state<any[]>([]);

	const filteredReservations = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return reservations;
		return reservations.filter((r: any) =>
			(r.guest_name ?? '').toLowerCase().includes(q) ||
			(r.guest_phone ?? '').toLowerCase().includes(q) ||
			(r.table_code ?? '').toLowerCase().includes(q) ||
			(r.status ?? '').toLowerCase().includes(q) ||
			(r.notes ?? '').toLowerCase().includes(q) ||
			(r.seating_preference ?? '').toLowerCase().includes(q) ||
			(r.booking_type ?? '').toLowerCase().includes(q) ||
			(r.id ?? '').toLowerCase().includes(q)
		);
	});

	const filteredPreorders = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return preorders;
		return preorders.filter((po: any) =>
			(po.guest_name ?? '').toLowerCase().includes(q) ||
			(po.table_code ?? '').toLowerCase().includes(q) ||
			(po.status ?? '').toLowerCase().includes(q) ||
			(po.id ?? '').toLowerCase().includes(q)
		);
	});

	const filteredGroupOrders = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return groupOrders;
		return groupOrders.filter((go: any) =>
			(go.guest_name ?? '').toLowerCase().includes(q) ||
			(go.share_code ?? '').toLowerCase().includes(q) ||
			(go.table_code ?? '').toLowerCase().includes(q) ||
			(go.status ?? '').toLowerCase().includes(q) ||
			(go.id ?? '').toLowerCase().includes(q)
		);
	});

	const filteredQrSessions = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return qrSessions;
		return qrSessions.filter((qs: any) =>
			(qs.guest_name ?? '').toLowerCase().includes(q) ||
			(qs.table_code ?? '').toLowerCase().includes(q) ||
			(qs.status ?? '').toLowerCase().includes(q) ||
			(qs.id ?? '').toLowerCase().includes(q)
		);
	});

	const filteredStaffPins = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return staffPins;
		return staffPins.filter((pin: any) =>
			(pin.staff_name ?? '').toLowerCase().includes(q) ||
			(pin.role ?? '').toLowerCase().includes(q) ||
			(pin.pin ?? '').toLowerCase().includes(q) ||
			(pin.id ?? '').toLowerCase().includes(q)
		);
	});

	const filteredReviews = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return reviews;
		return reviews.filter((rv: any) =>
			(rv.guest_name ?? '').toLowerCase().includes(q) ||
			(rv.comment ?? '').toLowerCase().includes(q) ||
			(rv.merchant_reply ?? '').toLowerCase().includes(q) ||
			(rv.id ?? '').toLowerCase().includes(q)
		);
	});

	const activeSearchMeta = $derived.by(() => {
		switch (activeTab) {
			case 'reservations':
				return {
					placeholder: 'Search reservations by guest name, phone, table, status, or notes...',
					resultCount: filteredReservations.length,
					totalCount: reservations.length
				};
			case 'preorders':
				return {
					placeholder: 'Search pre-orders by guest name, table, or status...',
					resultCount: filteredPreorders.length,
					totalCount: preorders.length
				};
			case 'groups':
				return {
					placeholder: 'Search group orders by guest name, share code, table, or status...',
					resultCount: filteredGroupOrders.length,
					totalCount: groupOrders.length
				};
			case 'qr':
				return {
					placeholder: 'Search QR sessions by table code, guest name, or status...',
					resultCount: filteredQrSessions.length,
					totalCount: qrSessions.length
				};
			case 'pins':
				return {
					placeholder: 'Search staff PINs by staff name, role, or PIN...',
					resultCount: filteredStaffPins.length,
					totalCount: staffPins.length
				};
			case 'reviews':
				return {
					placeholder: 'Search dine-in reviews by guest name, comment, or reply...',
					resultCount: filteredReviews.length,
					totalCount: reviews.length
				};
		}
	});

	// Dialogs
	let detailOpen = $state(false);
	let detailData = $state<any>(null);
	let detailLoading = $state(false);
	let pinDialogOpen = $state(false);
	let newPinName = $state('');
	let newPinCode = $state('');
	let newPinRole = $state('waiter');
	let replyDialogOpen = $state(false);
	let replyReviewId = $state('');
	let replyText = $state('');
	let tableInputMap = $state<Record<string, string>>({});
	let rescheduleTarget = $state<any>(null);
	let rescheduleValue = $state('');
	let rescheduling = $state(false);

	const statCards = $derived(stats
		? [
				{ label: t('ui_today_s_total'), value: stats.total_today, icon: CalendarDays, color: 'text-white' },
				{ label: t('p4_pending_4'), value: stats.pending, icon: Clock, color: 'text-amber-400' },
				{ label: t('ui_confirmed'), value: stats.confirmed, icon: Check, color: 'text-blue-400' },
				{ label: t('ui_seated'), value: stats.seated, icon: UserCheck, color: 'text-emerald-400' },
				{ label: t('ui_upcoming_covers'), value: stats.upcoming_covers, icon: Users, color: 'text-purple-400' },
				{ label: t('ui_avg_rating'), value: stats.avg_rating || '—', icon: Star, color: 'text-yellow-400' }
			]
		: []);

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400',
		confirmed: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
		seated: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400',
		completed: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400',
		cancelled: 'bg-red-100 text-red-600 dark:bg-red-900/30 dark:text-red-400',
		no_show: 'bg-orange-100 text-orange-600 dark:bg-orange-900/30 dark:text-orange-400'
	};

	const statusLabels: Record<string, { en: string; bn: string }> = {
		pending: { en: 'Pending', bn: '' },
		confirmed: { en: 'Confirmed', bn: '' },
		seated: { en: 'Seated', bn: '' },
		completed: { en: 'Completed', bn: '' },
		cancelled: { en: 'Cancelled', bn: '' },
		no_show: { en: 'No Show', bn: '' }
	};

	const tabs = [
		{ key: 'reservations', icon: CalendarDays, en: 'Reservations', bn: '' },
		{ key: 'preorders', icon: Package, en: 'Pre-orders', bn: '' },
		{ key: 'groups', icon: Users, en: 'Groups', bn: '' },
		{ key: 'qr', icon: QrCode, en: 'QR Sessions', bn: '' },
		{ key: 'pins', icon: Shield, en: 'Staff PINs', bn: '' },
		{ key: 'reviews', icon: Star, en: 'Reviews', bn: '' }
	] as const;

	async function loadAll() {
		loading = true;
		try {
			const [resR, tblR, statsR] = await Promise.all([
				api.get<any[]>('/restaurants/my/reservations' + (statusFilter !== 'all' ? `?status=${statusFilter}` : '')),
				api.get<any>('/restaurants/my/dine-in/tables'),
				api.get<any>('/restaurants/my/reservations/stats')
			]);
			if (resR.success) reservations = resR.data || [];
			if (tblR.success && tblR.data) {
				tables = tblR.data.tables || [];
				curbsidePath = tblR.data.curbside_path || '';
			}
			if (statsR.success) stats = statsR.data;
		} finally {
			loading = false;
		}
	}

	async function loadTabData(tab: string) {
		try {
			if (tab === 'preorders') {
				const r = await api.get<any[]>('/restaurants/my/preorders');
				if (r.success) preorders = r.data || [];
			} else if (tab === 'groups') {
				const r = await api.get<any[]>('/restaurants/my/group-orders');
				if (r.success) groupOrders = r.data || [];
			} else if (tab === 'qr') {
				const r = await api.get<any[]>('/restaurants/my/qr-sessions');
				if (r.success) qrSessions = r.data || [];
			} else if (tab === 'pins') {
				const r = await api.get<any[]>('/restaurants/my/staff-pins');
				if (r.success) staffPins = r.data || [];
			} else if (tab === 'reviews') {
				const r = await api.get<any[]>('/restaurants/my/dinein-reviews');
				if (r.success) reviews = r.data || [];
			}
		} catch {}
	}

	async function updateStatus(id: string, status: string, reservationTime?: string) {
		const res = await api.put(`/restaurants/my/reservations/${id}/status`, {
			status,
			table_code: (tableInputMap[id] || '').trim(),
			...(reservationTime ? { reservation_time: new Date(reservationTime).toISOString() } : {})
		});
		if (res.success) {
			toast.success(`Reservation marked ${status}`);
			await loadAll();
		} else {
			toast.error(res.error || 'Update failed');
		}
	}

	function toLocalInputValue(iso: string): string {
		const d = new Date(iso);
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
	}

	function openReschedule(r: any) {
		rescheduleTarget = r;
		rescheduleValue = toLocalInputValue(r.reservation_time);
	}

	async function confirmReschedule() {
		if (!rescheduleTarget || !rescheduleValue) return;
		rescheduling = true;
		try {
			await updateStatus(rescheduleTarget.id, rescheduleTarget.status, rescheduleValue);
			rescheduleTarget = null;
		} finally {
			rescheduling = false;
		}
	}

	async function openDetail(id: string) {
		detailOpen = true;
		detailLoading = true;
		try {
			const r = await api.get<any>(`/restaurants/my/reservations/${id}/detail`);
			if (r.success) detailData = r.data;
		} finally {
			detailLoading = false;
		}
	}

	async function advanceRound(id: string, status: string) {
		const res = await api.put(`/restaurants/my/qr-rounds/${id}/status`, { status });
		if (res.success) {
			if (detailData?.reservation?.id) await openDetail(detailData.reservation.id);
			await loadTabData('qr');
		} else {
			toast.error(res.error || 'Failed');
		}
	}

	async function unlockRound(id: string) {
		const token = detailData?.qr_session?.session_token;
		if (!token) return;
		const pin = window.prompt(t('ui_enter_waiter_pin'));
		if (!pin) return;
		const res = await api.post(`/dine-in/qr/${token}/unlock`, { round_id: id, staff_pin: pin });
		if (res.success) {
			toast.success(t('ui_unlocked'));
			if (detailData?.reservation?.id) await openDetail(detailData.reservation.id);
		} else {
			toast.error(res.error || (t('ui_invalid_pin')));
		}
	}

	async function updatePreorderStatus(id: string, status: string) {
		const res = await api.put(`/restaurants/my/preorders/${id}/status`, { status });
		if (res.success) {
			toast.success(t('ui_pre_order_updated'));
			await loadTabData('preorders');
		} else {
			toast.error(res.error || 'Failed');
		}
	}

	async function createPin() {
		if (!newPinName.trim() || !newPinCode.trim()) return;
		const res = await api.post('/restaurants/my/staff-pins', {
			staff_name: newPinName.trim(),
			pin: newPinCode.trim(),
			role: newPinRole
		});
		if (res.success) {
			toast.success(t('ui_pin_created'));
			pinDialogOpen = false;
			newPinName = '';
			newPinCode = '';
			await loadTabData('pins');
		} else {
			toast.error(res.error || 'Failed');
		}
	}

	async function deletePin(id: string) {
		const res = await api.delete(`/restaurants/my/staff-pins/${id}`);
		if (res.success) {
			toast.success(t('ui_pin_deactivated'));
			await loadTabData('pins');
		}
	}

	async function replyToReview() {
		if (!replyText.trim()) return;
		const res = await api.post(`/restaurants/my/dinein-reviews/${replyReviewId}/reply`, { reply: replyText.trim() });
		if (res.success) {
			toast.success(t('ui_reply_posted'));
			replyDialogOpen = false;
			replyText = '';
			await loadTabData('reviews');
		} else {
			toast.error(res.error || 'Failed');
		}
	}

	function copyLink(path: string) {
		const full = `${window.location.origin}${path}`;
		navigator.clipboard?.writeText(full);
		toast.success(t('ui_link_copied'));
	}

	function fmtTime(d: string) {
		return new Date(d).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'short', timeStyle: 'short' });
	}

	function fmtMoney(taka: number) {
		// dinein_preorders / dinein_group_members / dinein_qr_rounds store subtotal as
		// NUMERIC(12,2) taka directly — unlike order-module amounts, these are not paisa.
		return `৳${(taka ?? 0).toFixed(0)}`;
	}

	function starCount(rating: number) {
		return Math.min(5, Math.max(0, Math.round(Number(rating) || 0)));
	}

	$effect(() => {
		if (activeTab !== 'reservations') {
			loadTabData(activeTab);
		}
	});

	// ── New-booking bell: short beep (Web Audio, no asset needed) + toast, mirroring
	// the sound alert merchants already get for incoming food orders.
	function ringBell() {
		try {
			const ctx = new (window.AudioContext || (window as any).webkitAudioContext)();
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'sine';
			osc.frequency.value = 880;
			gain.gain.setValueAtTime(0.15, ctx.currentTime);
			gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.4);
			osc.connect(gain);
			gain.connect(ctx.destination);
			osc.start();
			osc.stop(ctx.currentTime + 0.4);
			osc.onended = () => ctx.close();
		} catch {}
	}

	let seenPendingIds = new Set<string>();
	let pollTimer: ReturnType<typeof setInterval> | undefined;

	async function pollNewReservations() {
		try {
			const r = await api.get<any[]>('/restaurants/my/reservations?status=pending');
			if (!r.success) return;
			const rows = r.data || [];
			const freshIds = rows.map((x) => x.id);
			const hasNew = seenPendingIds.size > 0 && freshIds.some((id) => !seenPendingIds.has(id));
			seenPendingIds = new Set(freshIds);
			if (hasNew) {
				ringBell();
				toast.info(t('ui_new_reservation_request'));
				await loadAll();
			}
		} catch {}
	}

	onMount(() => {
		loadAll();
		pollTimer = setInterval(pollNewReservations, 20000);
		return () => clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>{t('ui_dine_in_management_kazi_merchant')}</title>
</svelte:head>

<div class="space-y-5">
	<!-- ═══ Hero Header ═══ -->
	<div class="relative overflow-hidden rounded-3xl bg-gradient-to-br from-[#04110D] via-[#062b1a] to-[#0a3d26] p-5 sm:p-7">
		<div class="absolute inset-0 opacity-20">
			<div class="absolute top-4 right-10 w-48 h-48 bg-[#00EB79] rounded-full blur-[100px]"></div>
			<div class="absolute bottom-0 left-20 w-32 h-32 bg-emerald-400 rounded-full blur-[80px]"></div>
		</div>
		<div class="relative z-10 flex flex-wrap items-center justify-between gap-3">
			<div>
				<h1 class="text-xl sm:text-2xl font-extrabold text-white flex items-center gap-2.5">
					<div class="p-2 rounded-xl bg-[#00EB79]/20 backdrop-blur-sm">
						<UtensilsCrossed class="w-5 h-5 text-[#00EB79]" />
					</div>
					{t('ui_dine_in_management')}
				</h1>
				<p class="text-xs sm:text-sm text-emerald-200/60 mt-1.5 ml-12">
					{t('ui_manage_reservations_pre_orders_qr_sessions')}
				</p>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<a href="/merchant/floor-live">
					<Button size="sm" class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]">
						<MonitorPlay class="w-3.5 h-3.5" />
						{t('ui_live_floor')}
					</Button>
				</a>
				<a href="/merchant/floor-plan">
					<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer border-emerald-700 text-emerald-200 hover:bg-emerald-900/50">
						<LayoutGrid class="w-3.5 h-3.5" />
						{t('ui_floor_plan')}
					</Button>
				</a>
				<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer border-emerald-700 text-emerald-200 hover:bg-emerald-900/50">
					<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				</Button>
			</div>
		</div>

		<!-- ═══ Stats Cards ═══ -->
		{#if stats}
			<div class="relative z-10 grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-6 gap-3 mt-5">
				{#each statCards as sc}
					<div class="rounded-2xl bg-white/5 backdrop-blur-sm border border-white/10 p-3.5">
						<div class="flex items-center gap-2 mb-1.5">
							<svelte:component this={sc.icon} class="w-3.5 h-3.5 {sc.color}" />
							<span class="text-[10px] font-medium text-emerald-200/50 uppercase tracking-wider">{sc.label}</span>
						</div>
						<div class="text-xl font-black text-white">{sc.value}</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>

	<!-- ═══ Tab Navigation ═══ -->
	<div class="flex overflow-x-auto gap-1 p-1 bg-slate-100 dark:bg-slate-900 rounded-2xl no-scrollbar">
		{#each tabs as tab}
			<button
				onclick={() => activeTab = tab.key}
				class="flex items-center gap-1.5 px-4 py-2.5 rounded-xl text-xs font-bold whitespace-nowrap transition-all cursor-pointer
					{activeTab === tab.key
						? 'bg-white dark:bg-slate-800 text-[#04110D] dark:text-white shadow-sm'
						: 'text-slate-500 hover:text-slate-700 dark:hover:text-slate-300'}"
			>
				<svelte:component this={tab.icon} class="w-3.5 h-3.5 {activeTab === tab.key ? 'text-[#00EB79]' : ''}" />
				{isBn ? tab.bn : tab.en}
				{#if tab.key === 'reservations' && stats?.pending > 0}
					<span class="ml-0.5 px-1.5 py-0.5 rounded-full text-[9px] font-black bg-amber-500 text-white">{stats.pending}</span>
				{/if}
				{#if tab.key === 'qr' && stats?.active_qr_sessions > 0}
					<span class="ml-0.5 px-1.5 py-0.5 rounded-full text-[9px] font-black bg-emerald-500 text-white">{stats.active_qr_sessions}</span>
				{/if}
				{#if tab.key === 'preorders' && stats?.preorder_count > 0}
					<span class="ml-0.5 px-1.5 py-0.5 rounded-full text-[9px] font-black bg-orange-500 text-white">{stats.preorder_count}</span>
				{/if}
			</button>
		{/each}
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder={activeSearchMeta.placeholder}
		compact
		resultCount={activeSearchMeta.resultCount}
		totalCount={activeSearchMeta.totalCount}
	/>

	<!-- ═══ Tab Content ═══ -->

	{#if activeTab === 'reservations'}
		<!-- Status Filter -->
		<div class="flex flex-wrap gap-2">
			{#each ['all', 'pending', 'confirmed', 'seated', 'completed', 'cancelled', 'no_show'] as st}
				<button
					onclick={() => { statusFilter = st; loadAll(); }}
					class="px-3 py-1.5 rounded-full text-[11px] font-bold transition-all cursor-pointer
						{statusFilter === st
							? 'bg-[#00EB79] text-[#04110D]'
							: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200 dark:hover:bg-slate-700'}"
				>
					{st === 'all' ? (t('filter_all')) : (isBn ? statusLabels[st]?.bn : statusLabels[st]?.en) || st}
				</button>
			{/each}
		</div>

		<!-- QR Table Links (compact) -->
		{#if tables.length > 0}
			<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
				<CardContent class="p-4">
					<div class="flex items-center justify-between mb-3">
						<div class="flex items-center gap-2">
							<QrCode class="w-4 h-4 text-[#00EB79]" />
							<span class="text-sm font-bold text-slate-900 dark:text-white">{t('ui_table_qr_links')}</span>
						</div>
						{#if curbsidePath}
							<button onclick={() => copyLink(curbsidePath)} class="flex items-center gap-1 text-[11px] font-bold text-indigo-600 hover:text-indigo-700 cursor-pointer">
								<Car class="w-3 h-3" /> {t('ui_curbside')}
							</button>
						{/if}
					</div>
					<div class="flex flex-wrap gap-2">
						{#each tables as t (t.table_code)}
							<button onclick={() => copyLink(t.qr_path)}
								class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700
									bg-slate-50 dark:bg-slate-900/50 hover:border-[#00EB79] hover:bg-emerald-50 dark:hover:bg-emerald-950/20
									transition-all cursor-pointer group">
								<span class="font-mono font-black text-xs text-slate-900 dark:text-white">{t.table_code}</span>
								<Copy class="w-3 h-3 text-slate-400 group-hover:text-[#00EB79]" />
							</button>
						{/each}
					</div>
				</CardContent>
			</Card>
		{/if}

		<!-- Reservations List -->
		{#if loading}
			<div class="space-y-3">
				{#each Array(4) as _}
					<div class="h-28 rounded-2xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
				{/each}
			</div>
		{:else if filteredReservations.length === 0}
			<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
				<CardContent class="py-16 text-center space-y-3">
					<CalendarDays class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
					<p class="text-sm font-medium text-slate-500">
						{searchQuery.trim().length > 0 ? 'No reservations match your search.' : t('ui_no_reservations_found')}
					</p>
					{#if searchQuery.trim().length > 0}
						<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
							Clear search
						</Button>
					{/if}
				</CardContent>
			</Card>
		{:else}
			<div class="space-y-3">
				{#each filteredReservations as r (r.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800 hover:shadow-md transition-shadow overflow-hidden">
						<CardContent class="p-0">
							<div class="flex flex-col sm:flex-row">
								<!-- Left color bar -->
								<div class="w-full sm:w-1.5 h-1.5 sm:h-auto {r.status === 'pending' ? 'bg-amber-400' : r.status === 'confirmed' ? 'bg-blue-500' : r.status === 'seated' ? 'bg-emerald-500' : r.status === 'completed' ? 'bg-slate-400' : r.status === 'cancelled' ? 'bg-red-400' : 'bg-orange-400'}"></div>

								<div class="flex-1 p-4">
									<div class="flex flex-wrap items-start justify-between gap-3">
										<!-- Guest info -->
										<div class="flex-1 min-w-0">
											<div class="flex items-center gap-2 mb-1">
												<h3 class="font-bold text-sm text-slate-900 dark:text-white truncate">{r.guest_name}</h3>
												<Badge class="{statusColors[r.status] || 'bg-slate-100'} text-[10px] font-bold px-2 py-0.5 rounded-full">
													{isBn ? statusLabels[r.status]?.bn : statusLabels[r.status]?.en || r.status}
												</Badge>
												{#if r.booking_type === 'curbside'}
													<Badge class="bg-indigo-100 text-indigo-700 dark:bg-indigo-900/30 dark:text-indigo-400 text-[10px] rounded-full">
														<Car class="w-2.5 h-2.5 mr-0.5" /> Curbside
													</Badge>
												{/if}
											</div>

											<div class="flex flex-wrap items-center gap-3 text-[11px] text-slate-500">
												<span class="flex items-center gap-1">
													<Phone class="w-3 h-3" />
												{#if r.guest_phone}
													<a href="tel:{r.guest_phone}" class="font-bold text-indigo-600 hover:underline">{r.guest_phone}</a>
												{:else}—{/if}
												</span>
												<span class="flex items-center gap-1">
													<Users class="w-3 h-3" /> {r.party_size} {t('ui_guests_3')}
												</span>
												<span class="flex items-center gap-1">
													<Clock class="w-3 h-3" /> {fmtTime(r.reservation_time)}
												</span>
												{#if r.table_code}
													<span class="flex items-center gap-1 font-mono font-bold text-emerald-600">
														<MapPin class="w-3 h-3" /> {r.table_code}
													</span>
												{/if}
												{#if r.duration_min}
													<span class="flex items-center gap-1">
														<Timer class="w-3 h-3" /> {r.duration_min}m
													</span>
												{/if}
											</div>

											{#if r.notes || r.seating_preference}
												<div class="flex flex-wrap gap-1.5 mt-2">
													{#if r.seating_preference}
														<span class="inline-flex items-center gap-0.5 px-2 py-0.5 rounded-full bg-purple-100 dark:bg-purple-900/30 text-purple-700 dark:text-purple-300 text-[10px] font-medium">
															{r.seating_preference}
														</span>
													{/if}
													{#if r.notes}
														<span class="inline-flex items-center gap-1 text-[10px] text-slate-400 italic max-w-48">
															<FileText class="w-3 h-3 shrink-0" />
															<span class="truncate">{r.notes}</span>
														</span>
													{/if}
												</div>
											{/if}
										</div>

										<!-- Actions -->
										<div class="flex flex-wrap items-center gap-1.5">
											<Button variant="ghost" size="sm" onclick={() => openDetail(r.id)}
												class="h-8 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer text-slate-500 hover:text-[#00EB79]">
												<Eye class="w-3 h-3" /> {t('ui_detail')}
											</Button>
											{#if r.status === 'pending' || r.status === 'confirmed'}
												<Button variant="ghost" size="sm" onclick={() => openReschedule(r)}
													class="h-8 px-2.5 rounded-lg text-[11px] font-bold gap-1 cursor-pointer text-slate-500 hover:text-indigo-600">
													<Clock class="w-3 h-3" /> {t('ui_reschedule')}
												</Button>
											{/if}
											{#if r.status === 'pending'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'confirmed')}
													class="h-8 px-3 rounded-lg bg-[#00EB79] text-[#04110D] text-[11px] font-bold cursor-pointer hover:bg-[#00c766]">
													<Check class="w-3 h-3 mr-0.5" /> {t('ui_confirm_2')}
												</Button>
												<Button size="sm" variant="outline" onclick={() => updateStatus(r.id, 'cancelled')}
													class="h-8 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer border-red-300 text-red-600 hover:bg-red-50">
													<X class="w-3 h-3" />
												</Button>
											{/if}
											{#if r.status === 'confirmed'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'seated')}
													class="h-8 px-3 rounded-lg bg-indigo-600 text-white text-[11px] font-bold cursor-pointer hover:bg-indigo-700">
													<UserCheck class="w-3 h-3 mr-0.5" /> {t('ui_seat_2')}
												</Button>
												<Button size="sm" variant="outline" onclick={() => updateStatus(r.id, 'no_show')}
													class="h-8 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer text-orange-600">
													{t('ui_no_show_2')}
												</Button>
											{/if}
											{#if r.status === 'seated'}
												<Button size="sm" onclick={() => updateStatus(r.id, 'completed')}
													class="h-8 px-3 rounded-lg bg-emerald-600 text-white text-[11px] font-bold cursor-pointer hover:bg-emerald-700">
													<Check class="w-3 h-3 mr-0.5" /> {t('complete')}
												</Button>
											{/if}
										</div>
									</div>
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}

	{:else if activeTab === 'preorders'}
		{#if filteredPreorders.length === 0}
			<Card class="rounded-2xl"><CardContent class="py-14 text-center space-y-3">
				<Package class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
				<p class="text-sm text-slate-500">
					{searchQuery.trim().length > 0 ? 'No pre-orders match your search.' : t('ui_no_pre_orders_yet')}
				</p>
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{/if}
			</CardContent></Card>
		{:else}
			<div class="space-y-3">
				{#each filteredPreorders as po (po.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
						<CardContent class="p-4">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div>
									<div class="flex items-center gap-2 mb-1">
										<span class="font-bold text-sm text-slate-900 dark:text-white">{po.guest_name}</span>
										<Badge class="text-[10px] rounded-full {po.status === 'pending' ? 'bg-amber-100 text-amber-700' : po.status === 'confirmed' ? 'bg-blue-100 text-blue-700' : po.status === 'preparing' ? 'bg-purple-100 text-purple-700' : po.status === 'ready' ? 'bg-emerald-100 text-emerald-700' : 'bg-red-100 text-red-700'}">{po.status}</Badge>
									</div>
									<div class="flex items-center gap-3 text-[11px] text-slate-500">
										<span><Users class="w-3 h-3 inline" /> {po.party_size}</span>
										<span><Clock class="w-3 h-3 inline" /> {fmtTime(po.reservation_time)}</span>
										{#if po.table_code}<span class="font-mono font-bold text-emerald-600">{po.table_code}</span>{/if}
										<span class="font-bold text-slate-900 dark:text-white">{fmtMoney(po.subtotal)}</span>
									</div>
									{#if po.items}
										{@const items = typeof po.items === 'string' ? JSON.parse(po.items) : po.items}
										<div class="mt-2 space-y-1">
											{#each items.slice(0, 5) as item}
												<div class="text-[11px] text-slate-600 dark:text-slate-400">
													<span class="font-medium">{item.qty || 1}×</span> {item.name || item.product_name || 'Item'}
												</div>
											{/each}
											{#if items.length > 5}
												<div class="text-[10px] text-slate-400">+{items.length - 5} more</div>
											{/if}
										</div>
									{/if}
								</div>
								<div class="flex gap-1.5">
									{#if po.status === 'pending'}
										<Button size="sm" onclick={() => updatePreorderStatus(po.id, 'confirmed')}
											class="h-7 px-2.5 rounded-lg bg-[#00EB79] text-[#04110D] text-[11px] font-bold cursor-pointer">Accept</Button>
										<Button size="sm" variant="outline" onclick={() => updatePreorderStatus(po.id, 'cancelled')}
											class="h-7 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer text-red-600">Reject</Button>
									{/if}
									{#if po.status === 'confirmed'}
										<Button size="sm" onclick={() => updatePreorderStatus(po.id, 'preparing')}
											class="h-7 px-2.5 rounded-lg bg-purple-600 text-white text-[11px] font-bold cursor-pointer">Preparing</Button>
									{/if}
									{#if po.status === 'preparing'}
										<Button size="sm" onclick={() => updatePreorderStatus(po.id, 'ready')}
											class="h-7 px-2.5 rounded-lg bg-emerald-600 text-white text-[11px] font-bold cursor-pointer">Ready</Button>
									{/if}
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}

	{:else if activeTab === 'groups'}
		{#if filteredGroupOrders.length === 0}
			<Card class="rounded-2xl"><CardContent class="py-14 text-center space-y-3">
				<Users class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
				<p class="text-sm text-slate-500">
					{searchQuery.trim().length > 0 ? 'No group orders match your search.' : t('ui_no_group_orders_yet')}
				</p>
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{/if}
			</CardContent></Card>
		{:else}
			<div class="grid gap-3 sm:grid-cols-2">
				{#each filteredGroupOrders as go2 (go2.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
						<CardContent class="p-4">
							<div class="flex items-center justify-between mb-2">
								<span class="font-bold text-sm text-slate-900 dark:text-white">{go2.guest_name}</span>
								<Badge class="text-[10px] rounded-full {go2.status === 'open' ? 'bg-emerald-100 text-emerald-700' : go2.status === 'locked' ? 'bg-blue-100 text-blue-700' : 'bg-slate-100 text-slate-600'}">{go2.status}</Badge>
							</div>
							<div class="grid grid-cols-2 gap-2 text-[11px] text-slate-500">
								<div><Users class="w-3 h-3 inline text-purple-500" /> {go2.member_count} {t('members')}</div>
								<div><Hash class="w-3 h-3 inline text-blue-500" /> {go2.share_code}</div>
								<div><Clock class="w-3 h-3 inline" /> {fmtTime(go2.reservation_time)}</div>
								<div class="font-bold text-slate-900 dark:text-white">{fmtMoney(go2.total_subtotal)}</div>
							</div>
							{#if go2.table_code}
								<div class="mt-2 font-mono text-[11px] font-bold text-emerald-600">{go2.table_code}</div>
							{/if}
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}

	{:else if activeTab === 'qr'}
		{#if filteredQrSessions.length === 0}
			<Card class="rounded-2xl"><CardContent class="py-14 text-center space-y-3">
				<QrCode class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
				<p class="text-sm text-slate-500">
					{searchQuery.trim().length > 0 ? 'No QR sessions match your search.' : t('ui_no_active_qr_sessions')}
				</p>
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{/if}
			</CardContent></Card>
		{:else}
			<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each filteredQrSessions as qs (qs.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800 {qs.status === 'active' ? 'border-l-4 border-l-emerald-500' : ''}">
						<CardContent class="p-4">
							<div class="flex items-center justify-between mb-2">
								<div class="flex items-center gap-2">
									<div class="p-1.5 rounded-lg bg-emerald-100 dark:bg-emerald-900/30">
										<QrCode class="w-4 h-4 text-emerald-600" />
									</div>
									<div>
										<div class="font-mono font-black text-sm text-slate-900 dark:text-white">{qs.table_code || '—'}</div>
										<div class="text-[10px] text-slate-500">{qs.guest_name}</div>
									</div>
								</div>
								<Badge class="text-[10px] rounded-full {qs.status === 'active' ? 'bg-emerald-100 text-emerald-700' : qs.status === 'bill_requested' ? 'bg-amber-100 text-amber-700' : 'bg-slate-100 text-slate-600'}">{qs.status === 'bill_requested' ? (t('ui_bill_requested_2')) : qs.status}</Badge>
							</div>
							<div class="grid grid-cols-3 gap-2 text-center mt-3">
								<div class="p-2 rounded-xl bg-slate-50 dark:bg-slate-900/50">
									<div class="text-lg font-black text-slate-900 dark:text-white">{qs.round_count}</div>
									<div class="text-[9px] text-slate-500 uppercase">{t('ui_rounds')}</div>
								</div>
								<div class="p-2 rounded-xl bg-slate-50 dark:bg-slate-900/50">
									<div class="text-lg font-black text-slate-900 dark:text-white">{qs.party_size}</div>
									<div class="text-[9px] text-slate-500 uppercase">{t('ui_guests_4')}</div>
								</div>
								<div class="p-2 rounded-xl bg-emerald-50 dark:bg-emerald-900/20">
									<div class="text-lg font-black text-emerald-600">{fmtMoney(qs.running_total)}</div>
									<div class="text-[9px] text-slate-500 uppercase">{t('total')}</div>
								</div>
							</div>
							<div class="mt-2 text-[10px] text-slate-400">{t('ui_started')}: {fmtTime(qs.started_at)}</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}

	{:else if activeTab === 'pins'}
		<div class="flex justify-end mb-2">
			<Button size="sm" onclick={() => { pinDialogOpen = true; }}
				class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer bg-[#00EB79] text-[#04110D] hover:bg-[#00c766]">
				<Shield class="w-3.5 h-3.5" /> {t('ui_new_pin')}
			</Button>
		</div>
		{#if filteredStaffPins.length === 0}
			<Card class="rounded-2xl"><CardContent class="py-14 text-center space-y-3">
				<Shield class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
				{#if searchQuery.trim().length > 0}
					<p class="text-sm text-slate-500">No staff PINs match your search.</p>
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{:else}
					<p class="text-sm text-slate-500">{t('ui_no_staff_pins_yet')}</p>
					<p class="text-[11px] text-slate-400 mt-1">{t('ui_add_staff_pins_to_unlock_qr_order_rounds')}</p>
				{/if}
			</CardContent></Card>
		{:else}
			<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each filteredStaffPins as pin (pin.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800 {!pin.is_active ? 'opacity-50' : ''}">
						<CardContent class="p-4">
							<div class="flex items-center justify-between">
								<div class="flex items-center gap-3">
									<div class="w-10 h-10 rounded-xl bg-gradient-to-br from-[#00EB79]/20 to-emerald-100 dark:from-[#00EB79]/10 dark:to-emerald-900/20 flex items-center justify-center">
										<Shield class="w-5 h-5 text-[#00EB79]" />
									</div>
									<div>
										<div class="font-bold text-sm text-slate-900 dark:text-white">{pin.staff_name}</div>
										<div class="flex items-center gap-2 mt-0.5">
											<span class="font-mono font-black text-[#00EB79] text-sm tracking-widest">{pin.pin}</span>
											<Badge class="text-[9px] rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600">{pin.role}</Badge>
										</div>
									</div>
								</div>
								{#if pin.is_active}
									<Button variant="ghost" size="sm" onclick={() => deletePin(pin.id)}
										class="h-7 px-2 rounded-lg text-[10px] cursor-pointer text-red-500 hover:bg-red-50">
										<X class="w-3 h-3" />
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}

	{:else if activeTab === 'reviews'}
		{#if filteredReviews.length === 0}
			<Card class="rounded-2xl"><CardContent class="py-14 text-center space-y-3">
				<Star class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
				<p class="text-sm text-slate-500">
					{searchQuery.trim().length > 0 ? 'No reviews match your search.' : t('ui_no_reviews_yet')}
				</p>
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{/if}
			</CardContent></Card>
		{:else}
			<div class="space-y-3">
				{#each filteredReviews as rv (rv.id)}
					<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
						<CardContent class="p-4">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="flex-1 min-w-0">
									<div class="flex items-center gap-2 mb-1">
										<span class="font-bold text-sm text-slate-900 dark:text-white">{rv.guest_name}</span>
										<span class="inline-flex items-center gap-0.5">
											{#each [1, 2, 3, 4, 5] as star}
												<Star class="w-3.5 h-3.5 {star <= starCount(rv.overall_rating) ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}" />
											{/each}
										</span>
										<span class="text-xs font-bold text-slate-500">{rv.overall_rating.toFixed(1)}</span>
									</div>
									<div class="flex flex-wrap gap-3 text-[11px] text-slate-500 mb-2">
										<span class="inline-flex items-center gap-1"><UtensilsCrossed class="w-3 h-3" /> Food {rv.food_rating.toFixed(1)}</span>
										<span class="inline-flex items-center gap-1"><Handshake class="w-3 h-3" /> Service {rv.service_rating.toFixed(1)}</span>
										<span class="inline-flex items-center gap-1"><Sparkles class="w-3 h-3" /> Ambience {rv.ambience_rating.toFixed(1)}</span>
										<span class="inline-flex items-center gap-1"><Clock class="w-3 h-3" /> {fmtTime(rv.created_at)}</span>
									</div>
									{#if rv.comment}
										<p class="text-xs text-slate-700 dark:text-slate-300 leading-relaxed">{rv.comment}</p>
									{/if}
									{#if rv.merchant_reply}
										<div class="mt-2 p-2.5 rounded-xl bg-emerald-50 dark:bg-emerald-900/20 border border-emerald-100 dark:border-emerald-800">
											<div class="text-[10px] font-bold text-emerald-700 dark:text-emerald-400 mb-0.5">
												{t('ui_your_reply')}
											</div>
											<p class="text-[11px] text-emerald-800 dark:text-emerald-300">{rv.merchant_reply}</p>
										</div>
									{/if}
								</div>
								{#if !rv.merchant_reply}
									<Button variant="outline" size="sm"
										onclick={() => { replyReviewId = rv.id; replyDialogOpen = true; }}
										class="h-7 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer gap-1">
										<MessageSquare class="w-3 h-3" /> {t('ui_reply')}
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{/if}
</div>

<!-- ═══ Detail Dialog ═══ -->
<Dialog.Root bind:open={detailOpen}>
	<Dialog.Content class="max-w-lg rounded-3xl p-0 overflow-hidden max-h-[85vh] overflow-y-auto">
		{#if detailLoading}
			<div class="p-8 text-center"><RefreshCw class="w-6 h-6 mx-auto animate-spin text-[#00EB79]" /></div>
		{:else if detailData}
			{@const res = detailData.reservation}
			<div class="p-5 bg-gradient-to-r from-[#04110D] to-[#0a3d26]">
				<div class="flex items-center justify-between">
					<div>
						<h3 class="text-lg font-black text-white">{res.guest_name}</h3>
						<div class="flex items-center gap-2 mt-1 text-xs text-emerald-200/60">
							<span>{res.guest_phone}</span>
							<span>·</span>
							<span>{res.party_size} {t('ui_guests_3')}</span>
							<span>·</span>
							<span>{fmtTime(res.reservation_time)}</span>
						</div>
					</div>
					<Badge class="{statusColors[res.status]} text-xs font-bold px-3 py-1 rounded-full">{res.status}</Badge>
				</div>
				{#if res.table_code}
					<div class="mt-2 inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white/10 text-xs font-mono font-bold text-[#00EB79]">
						<MapPin class="w-3 h-3" /> {res.table_code}
					</div>
				{/if}
			</div>
			<div class="p-5 space-y-4">
				<!-- Details grid -->
				{#if res.special_requests || res.bill_split_mode || res.seating_preference}
					<div class="grid gap-2 text-xs">
						{#if res.seating_preference}
							<div class="flex items-center gap-2 p-2 rounded-xl bg-purple-50 dark:bg-purple-900/20">
								<Sparkles class="w-3.5 h-3.5 text-purple-500" />
								<span class="text-purple-700 dark:text-purple-300">{t('ui_preference')}: {res.seating_preference}</span>
							</div>
						{/if}
						{#if res.special_requests}
							<div class="flex items-center gap-2 p-2 rounded-xl bg-blue-50 dark:bg-blue-900/20">
								<AlertCircle class="w-3.5 h-3.5 text-blue-500" />
								<span class="text-blue-700 dark:text-blue-300">{res.special_requests}</span>
							</div>
						{/if}
						{#if res.bill_split_mode && res.bill_split_mode !== 'single'}
							<div class="flex items-center gap-2 p-2 rounded-xl bg-teal-50 dark:bg-teal-900/20">
								<Hash class="w-3.5 h-3.5 text-teal-500" />
								<span class="text-teal-700 dark:text-teal-300">{t('ui_bill_split_2')}: {res.bill_split_mode}</span>
							</div>
						{/if}
					</div>
				{/if}

				<!-- Pre-order section -->
				{#if detailData.preorder}
					{@const po = detailData.preorder}
					<div class="border border-orange-200 dark:border-orange-800 rounded-2xl p-3">
						<div class="flex items-center gap-2 mb-2">
							<Package class="w-4 h-4 text-orange-500" />
							<span class="text-xs font-bold text-orange-700 dark:text-orange-400">{t('ui_pre_order')}</span>
							<Badge class="text-[9px] rounded-full bg-orange-100 text-orange-700">{po.status}</Badge>
							<span class="ml-auto font-bold text-xs text-slate-900 dark:text-white">{fmtMoney(po.subtotal)}</span>
						</div>
						{#if po.items}
							{@const items = typeof po.items === 'string' ? JSON.parse(po.items) : po.items}
							<div class="space-y-1">
								{#each items as item}
									<div class="text-[11px] text-slate-600 dark:text-slate-400">{item.qty || 1}× {item.name || item.product_name}</div>
								{/each}
							</div>
						{/if}
					</div>
				{/if}

				<!-- Group order section -->
				{#if detailData.group_order}
					{@const go2 = detailData.group_order}
					<div class="border border-purple-200 dark:border-purple-800 rounded-2xl p-3">
						<div class="flex items-center gap-2 mb-2">
							<Users class="w-4 h-4 text-purple-500" />
							<span class="text-xs font-bold text-purple-700 dark:text-purple-400">{t('group_order')}</span>
							<Badge class="text-[9px] rounded-full bg-purple-100 text-purple-700">{go2.status}</Badge>
							<span class="font-mono text-[11px] text-purple-600 ml-auto">{go2.share_code}</span>
						</div>
						{#if detailData.group_members}
							<div class="space-y-1">
								{#each detailData.group_members as member}
									<div class="flex items-center justify-between text-[11px]">
										<span class="text-slate-600 dark:text-slate-400">{member.guest_name}</span>
										<span class="font-bold">{fmtMoney(member.subtotal)}</span>
									</div>
								{/each}
							</div>
						{/if}
					</div>
				{/if}

				<!-- QR session section -->
				{#if detailData.qr_session}
					{@const qs = detailData.qr_session}
					<div class="border border-emerald-200 dark:border-emerald-800 rounded-2xl p-3">
						<div class="flex items-center gap-2 mb-2">
							<QrCode class="w-4 h-4 text-emerald-500" />
							<span class="text-xs font-bold text-emerald-700 dark:text-emerald-400">{t('ui_qr_session')}</span>
							<Badge class="text-[9px] rounded-full bg-emerald-100 text-emerald-700">{qs.status}</Badge>
							<span class="ml-auto font-bold text-xs text-emerald-600">{fmtMoney(qs.running_total)}</span>
						</div>
						{#if detailData.qr_rounds}
							<div class="space-y-1.5">
								{#each detailData.qr_rounds as round}
									<div class="flex items-center justify-between p-1.5 rounded-lg bg-emerald-50 dark:bg-emerald-900/20 text-[11px]">
										<span class="font-medium">{t('ui_round')} #{round.round_number}</span>
										<div class="flex items-center gap-2">
											<span class="font-bold">{fmtMoney(round.subtotal)}</span>
											<Badge class="text-[9px] rounded-full {round.status === 'sent' ? 'bg-amber-100 text-amber-700' : round.status === 'served' ? 'bg-emerald-100 text-emerald-700' : round.status === 'locked' ? 'bg-slate-200 text-slate-700' : 'bg-blue-100 text-blue-700'}">{round.status}</Badge>
											{#if round.status === 'sent'}
												<button onclick={() => advanceRound(round.id, 'preparing')} class="text-[10px] font-bold text-purple-600 cursor-pointer">{t('ui_preparing')}</button>
											{:else if round.status === 'preparing'}
												<button onclick={() => advanceRound(round.id, 'served')} class="text-[10px] font-bold text-emerald-600 cursor-pointer">{t('ui_served')}</button>
											{:else if round.status === 'served'}
												<button onclick={() => advanceRound(round.id, 'locked')} class="inline-flex items-center gap-1 text-[10px] font-bold text-slate-500 cursor-pointer"><Lock class="w-3 h-3 shrink-0" /> {t('ui_lock')}</button>
											{:else if round.status === 'locked'}
												<button onclick={() => unlockRound(round.id)} class="text-[10px] font-bold text-amber-600 cursor-pointer">{t('ui_unlock_pin')}</button>
											{/if}
										</div>
									</div>
								{/each}
							</div>
						{/if}
					</div>
				{/if}

				<!-- Review section -->
				{#if detailData.review}
					{@const rv = detailData.review}
					<div class="border border-yellow-200 dark:border-yellow-800 rounded-2xl p-3">
						<div class="flex items-center gap-2 mb-2">
							<Star class="w-4 h-4 text-yellow-500" />
							<span class="text-xs font-bold text-yellow-700 dark:text-yellow-400">{t('review')}</span>
							<span class="inline-flex items-center gap-0.5">
								{#each [1, 2, 3, 4, 5] as star}
									<Star class="w-3.5 h-3.5 {star <= starCount(rv.overall_rating) ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}" />
								{/each}
							</span>
						</div>
						{#if rv.comment}
							<p class="text-xs text-slate-700 dark:text-slate-300">{rv.comment}</p>
						{/if}
						{#if rv.merchant_reply}
							<div class="mt-2 p-2 rounded-lg bg-emerald-50 dark:bg-emerald-900/20 text-[11px] text-emerald-700 dark:text-emerald-300 flex items-start gap-1.5">
								<MessageSquare class="w-3.5 h-3.5 shrink-0 mt-0.5" />
								<span>{rv.merchant_reply}</span>
							</div>
						{/if}
					</div>
				{/if}
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- ═══ Reschedule Dialog ═══ -->
<Dialog.Root open={!!rescheduleTarget} onOpenChange={(o) => { if (!o) rescheduleTarget = null; }}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="font-bold">{t('ui_reschedule_reservation')}</Dialog.Title>
		</Dialog.Header>
		<div class="py-3 space-y-2">
			<label class="text-xs font-medium text-slate-600 block">{t('ui_new_date_time')}</label>
			<Input type="datetime-local" bind:value={rescheduleValue} class="rounded-xl" />
		</div>
		<div class="flex gap-2 mt-2">
			<Button variant="outline" onclick={() => (rescheduleTarget = null)} class="flex-1 rounded-xl cursor-pointer">{t('p4_cancel')}</Button>
			<Button onclick={confirmReschedule} disabled={rescheduling || !rescheduleValue} class="flex-1 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer hover:bg-[#00c766]">
				{t('save')}
			</Button>
		</div>
	</Dialog.Content>
</Dialog.Root>

<!-- ═══ New PIN Dialog ═══ -->
<Dialog.Root bind:open={pinDialogOpen}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="font-bold">{t('ui_new_staff_pin')}</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-3">
			<div>
				<label class="text-xs font-medium text-slate-600 mb-1 block">{t('ui_staff_name')}</label>
				<Input bind:value={newPinName} placeholder="e.g. Rahim" class="rounded-xl" />
			</div>
			<div>
				<label class="text-xs font-medium text-slate-600 mb-1 block">PIN (4-6 digits)</label>
				<Input bind:value={newPinCode} placeholder="e.g. 1234" maxlength={6} class="rounded-xl font-mono tracking-widest text-center text-lg" />
			</div>
			<div>
				<label class="text-xs font-medium text-slate-600 mb-1 block">{t('role')}</label>
				<div class="flex gap-2">
					{#each ['waiter', 'captain', 'manager'] as role}
						<button onclick={() => newPinRole = role}
							class="flex-1 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all
								{newPinRole === role
									? 'bg-[#00EB79] text-[#04110D]'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-600'}">{role}</button>
					{/each}
				</div>
			</div>
		</div>
		<div class="flex gap-2 mt-2">
			<Button variant="outline" onclick={() => pinDialogOpen = false} class="flex-1 rounded-xl cursor-pointer">{t('p4_cancel')}</Button>
			<Button onclick={createPin} class="flex-1 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer hover:bg-[#00c766]">{t('ui_create')}</Button>
		</div>
	</Dialog.Content>
</Dialog.Root>

<!-- ═══ Reply Dialog ═══ -->
<Dialog.Root bind:open={replyDialogOpen}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="font-bold">{t('ui_reply_to_review')}</Dialog.Title>
		</Dialog.Header>
		<div class="py-3">
			<textarea bind:value={replyText} placeholder={t('ui_write_your_reply')}
				class="w-full h-24 p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-transparent text-sm resize-none focus:outline-none focus:ring-2 focus:ring-[#00EB79]"></textarea>
		</div>
		<div class="flex gap-2">
			<Button variant="outline" onclick={() => replyDialogOpen = false} class="flex-1 rounded-xl cursor-pointer">{t('p4_cancel')}</Button>
			<Button onclick={replyToReview} class="flex-1 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer hover:bg-[#00c766]">{t('ui_post_reply')}</Button>
		</div>
	</Dialog.Content>
</Dialog.Root>

<style>
	.no-scrollbar::-webkit-scrollbar { display: none; }
	.no-scrollbar { -ms-overflow-style: none; scrollbar-width: none; }
</style>
