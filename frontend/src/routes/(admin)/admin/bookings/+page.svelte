<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { presence } from '$lib/stores/presence.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ClipboardList,
		Download,
		Pause,
		Play,
		AlertCircle,
		Bike
	} from 'lucide-svelte';
	import type { FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import JournalModal from '$lib/components/admin/journal-modal.svelte';
	import CancelGroupOrderDialog from '../group-orders/_components/CancelGroupOrderDialog.svelte';
	import DeleteGroupOrderDialog from '../group-orders/_components/DeleteGroupOrderDialog.svelte';
	import OrdersHubKpis from './_components/OrdersHubKpis.svelte';
	import OrdersHubFilters from './_components/OrdersHubFilters.svelte';
	import OrdersHubTable from './_components/OrdersHubTable.svelte';
	import {
		type KindFilter,
		type BookingsResponse,
		SERVICE_VERTICALS
	} from './_lib/constants';

	const isBn = $derived(i18n.locale === 'bn');
	const REFRESH_MS = 20000;
	const VALID_KINDS: KindFilter[] = [
		'all',
		'order',
		'food',
		'grocery_mart',
		'pharmacy',
		'retail',
		'group',
		'sourcing',
		'ride',
		'parcel',
		'service'
	];

	let pageSize = $state(30);
	let offset = $state(0);
	let data = $state<BookingsResponse | null>(null);
	let loading = $state(true);
	let exporting = $state(false);
	let error = $state('');

	// Exhaustive URL-synced filter state
	let type = $state<KindFilter>('all');
	let verticalFilter = $state('');
	let statusFilter = $state('');
	let dispatchState = $state('');
	let paymentMethod = $state('');
	let paymentStatus = $state('');
	let merchantId = $state('');
	let driverId = $state('');
	let countryCode = $state('');
	let zoneId = $state('');
	let city = $state('');
	let minAmountMajor = $state('');
	let maxAmountMajor = $state('');
	let hasPromo = $state('');
	let splitMode = $state('');
	let groupOverdue = $state(false);
	let groupAtRisk = $state(false);
	let q = $state('');
	let dateFrom = $state('');
	let dateTo = $state('');
	let showArchived = $state(false);
	let sort = $state<'newest' | 'oldest' | 'amount_desc' | 'amount_asc'>('newest');

	// Operational state
	let autoRefresh = $state(true);
	let selectedOrderIds = $state<string[]>([]);
	let bulkProcessing = $state(false);
	let journalOrderId = $state<string | null>(null);
	let cancelGroupId = $state<string | null>(null);
	let deleteGroupId = $state<string | null>(null);
	let unlockingGroupId = $state<string | null>(null);
	let restoringGroupId = $state<string | null>(null);

	// Reference lists for pickers
	let merchantOptions = $state<FilterOption[]>([]);
	let driverOptions = $state<FilterOption[]>([]);
	let zoneOptions = $state<FilterOption[]>([]);

	let timer: ReturnType<typeof setInterval> | undefined;
	let debounce: ReturnType<typeof setTimeout> | undefined;
	let activeRequestId = 0;

	const canEditOrders = $derived(auth.hasPermission('orders.edit'));
	const canDeleteOrders = $derived(auth.hasPermission('orders.delete'));

	const deleteTargetGroup = $derived(
		deleteGroupId ? (data?.items ?? []).find((b) => b.kind === 'group' && b.id === deleteGroupId) ?? null : null
	);

	const hasActiveFilters = $derived(
		type !== 'all' ||
			verticalFilter !== '' ||
			statusFilter !== '' ||
			dispatchState !== '' ||
			paymentMethod !== '' ||
			paymentStatus !== '' ||
			merchantId !== '' ||
			driverId !== '' ||
			countryCode !== '' ||
			zoneId !== '' ||
			city.trim() !== '' ||
			minAmountMajor.trim() !== '' ||
			maxAmountMajor.trim() !== '' ||
			hasPromo !== '' ||
			splitMode !== '' ||
			groupOverdue ||
			groupAtRisk ||
			q.trim() !== '' ||
			dateFrom !== '' ||
			dateTo !== '' ||
			showArchived ||
			sort !== 'newest'
	);

	function localDateStr(d: Date): string {
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		return `${y}-${m}-${day}`;
	}

	const activeDatePreset = $derived.by<'all' | 'today' | '7d' | '30d' | 'custom'>(() => {
		if (!dateFrom && !dateTo) return 'all';
		const now = new Date();
		const today = localDateStr(now);
		if (dateFrom === today && dateTo === today) return 'today';
		const d7 = new Date(now);
		d7.setDate(now.getDate() - 6);
		if (dateFrom === localDateStr(d7) && dateTo === today) return '7d';
		const d30 = new Date(now);
		d30.setDate(now.getDate() - 29);
		if (dateFrom === localDateStr(d30) && dateTo === today) return '30d';
		return 'custom';
	});

	function buildQueryParams(includePaging = true): URLSearchParams {
		const p = new URLSearchParams();
		p.set('type', type);
		if (includePaging) {
			p.set('limit', String(pageSize));
			p.set('offset', String(offset));
		}
		p.set('sort', sort);
		if (verticalFilter) p.set('vertical', verticalFilter);
		if (statusFilter) p.set('status', statusFilter);
		if (dispatchState) p.set('dispatch_state', dispatchState);
		if (paymentMethod) p.set('payment_method', paymentMethod);
		if (paymentStatus) p.set('payment_status', paymentStatus);
		if (merchantId) p.set('merchant_id', merchantId);
		if (driverId) p.set('driver_id', driverId);
		if (countryCode) p.set('country_code', countryCode);
		if (zoneId) p.set('zone_id', zoneId);
		if (city.trim()) p.set('city', city.trim());
		if (minAmountMajor.trim() && Number.isFinite(Number(minAmountMajor))) {
			p.set('min_amount', String(Math.round(Number(minAmountMajor) * 100)));
		}
		if (maxAmountMajor.trim() && Number.isFinite(Number(maxAmountMajor))) {
			p.set('max_amount', String(Math.round(Number(maxAmountMajor) * 100)));
		}
		if (hasPromo) p.set('has_promo', hasPromo);
		if (splitMode) p.set('split', splitMode);
		if (groupOverdue) p.set('overdue', '1');
		if (groupAtRisk) p.set('at_risk', '1');
		if (q.trim()) p.set('q', q.trim());
		if (dateFrom) p.set('date_from', dateFrom);
		if (dateTo) p.set('date_to', dateTo);
		if (showArchived) p.set('archived', '1');
		return p;
	}

	function syncUrl() {
		const p = new URLSearchParams();
		if (type !== 'all') p.set('type', type);
		if (verticalFilter) p.set('vertical', verticalFilter);
		if (statusFilter) p.set('status', statusFilter);
		if (dispatchState) p.set('dispatch_state', dispatchState);
		if (paymentMethod) p.set('payment_method', paymentMethod);
		if (paymentStatus) p.set('payment_status', paymentStatus);
		if (merchantId) p.set('merchant_id', merchantId);
		if (driverId) p.set('driver_id', driverId);
		if (countryCode) p.set('country_code', countryCode);
		if (zoneId) p.set('zone_id', zoneId);
		if (city.trim()) p.set('city', city.trim());
		if (minAmountMajor.trim()) p.set('min', minAmountMajor.trim());
		if (maxAmountMajor.trim()) p.set('max', maxAmountMajor.trim());
		if (hasPromo) p.set('has_promo', hasPromo);
		if (splitMode) p.set('split', splitMode);
		if (groupOverdue) p.set('overdue', '1');
		if (groupAtRisk) p.set('at_risk', '1');
		if (q.trim()) p.set('q', q.trim());
		if (dateFrom) p.set('date_from', dateFrom);
		if (dateTo) p.set('date_to', dateTo);
		if (showArchived) p.set('archived', '1');
		if (sort !== 'newest') p.set('sort', sort);
		if (offset > 0) p.set('offset', String(offset));
		if (pageSize !== 30) p.set('limit', String(pageSize));

		const qs = p.toString();
		try {
			replaceState(qs ? `/admin/bookings?${qs}` : '/admin/bookings', {});
		} catch {
			// ignore navigation race
		}
	}

	function readFiltersFromUrl() {
		const sp = page.url.searchParams;
		const rawKind = (sp.get('type') || sp.get('kind') || 'all').toLowerCase() as KindFilter;
		type = VALID_KINDS.includes(rawKind) ? rawKind : 'all';
		const v = sp.get('vertical') || '';
		verticalFilter = SERVICE_VERTICALS.some((x) => x.v === v) || ['food', 'grocery_mart', 'pharmacy', 'retail'].includes(v) ? v : '';
		statusFilter = (sp.get('status') || '').toLowerCase() === 'all' ? '' : (sp.get('status') || '').toLowerCase();
		dispatchState = sp.get('dispatch_state') || (sp.get('assigned') === 'no' ? 'unassigned' : sp.get('assigned') === 'yes' ? 'assigned' : '');
		paymentMethod = sp.get('payment_method') || '';
		paymentStatus = sp.get('payment_status') || '';
		merchantId = sp.get('merchant_id') || '';
		driverId = sp.get('driver_id') || '';
		countryCode = (sp.get('country_code') || '').toUpperCase();
		zoneId = sp.get('zone_id') || '';
		city = sp.get('city') || '';
		minAmountMajor = sp.get('min') || '';
		maxAmountMajor = sp.get('max') || '';
		hasPromo = sp.get('has_promo') || '';
		splitMode = sp.get('split') || '';
		groupOverdue = sp.get('overdue') === '1';
		groupAtRisk = sp.get('at_risk') === '1';
		q = sp.get('q') || sp.get('search') || '';
		dateFrom = sp.get('date_from') || sp.get('from') || '';
		dateTo = sp.get('date_to') || sp.get('to') || '';
		showArchived = sp.get('archived') === '1' || sp.get('archived') === 'true' || statusFilter === 'trash';
		if (statusFilter === 'trash') statusFilter = '';

		const s = sp.get('sort') || sp.get('sort_by');
		sort = s === 'oldest' || s === 'amount_desc' || s === 'amount_asc' ? s : 'newest';
		const o = parseInt(sp.get('offset') || '0', 10);
		offset = Number.isFinite(o) && o > 0 ? o : 0;
		const l = parseInt(sp.get('limit') || '30', 10);
		pageSize = [20, 30, 50, 100].includes(l) ? l : 30;
	}

	async function load(silent = false) {
		const reqId = ++activeRequestId;
		if (!silent) loading = true;
		try {
			const res = await api.get<BookingsResponse>(`/admin/bookings?${buildQueryParams(true).toString()}`);
			if (reqId !== activeRequestId) return;
			if (res.success && res.data) {
				const d = res.data;
				if (d.total > 0 && offset >= d.total) {
					offset = Math.floor((d.total - 1) / pageSize) * pageSize;
					syncUrl();
					void load(silent);
					return;
				}
				data = d;
				error = '';
				if (silent) {
					const pageIds = new Set(d.items.map((x) => x.id));
					selectedOrderIds = selectedOrderIds.filter((id) => pageIds.has(id));
				} else {
					selectedOrderIds = [];
				}
			} else {
				error = res.message || res.error || 'Failed to load orders & bookings';
			}
		} catch (e: any) {
			if (reqId !== activeRequestId) return;
			error = e?.message || 'Failed to connect to server';
		} finally {
			if (reqId === activeRequestId) loading = false;
		}
	}

	async function loadFilterOptions() {
		const [storesRes, driversRes, zonesRes] = await Promise.allSettled([
			api.get<any>('/admin/stores'),
			api.get<any[]>('/admin/fleet/drivers'),
			api.get<any[]>('/admin/fleet/zones-overlay')
		]);

		if (storesRes.status === 'fulfilled' && storesRes.value.success && storesRes.value.data) {
			const raw = Array.isArray(storesRes.value.data)
				? storesRes.value.data
				: (storesRes.value.data.stores ?? storesRes.value.data.items ?? []);
			if (Array.isArray(raw)) {
				merchantOptions = [...raw]
					.sort((a, b) => (b.order_count ?? 0) - (a.order_count ?? 0) || String(a.business_name || '').localeCompare(String(b.business_name || '')))
					.map((m) => ({
						value: m.id,
						label: m.business_name || 'Store',
						sublabel: m.business_type ? String(m.business_type).replace(/_/g, ' ') : undefined,
						badge: m.country?.code ? String(m.country.code).toUpperCase() : undefined,
						count: m.order_count ?? 0,
						imageUrl: m.logo_url || null
					}));
			}
		}

		if (driversRes.status === 'fulfilled' && driversRes.value.success && Array.isArray(driversRes.value.data)) {
			driverOptions = driversRes.value.data.map((d) => ({
				value: d.id,
				label: d.user?.full_name || `Rider #${String(d.id).slice(0, 6)}`,
				sublabel: d.user?.phone || d.vehicle_type || undefined,
				dotColor: d.status === 'online' ? 'emerald' : d.status === 'busy' ? 'amber' : 'slate'
			}));
		}

		if (zonesRes.status === 'fulfilled' && zonesRes.value.success && Array.isArray(zonesRes.value.data)) {
			zoneOptions = zonesRes.value.data.map((z) => ({
				value: z.id,
				label: z.name || 'Zone'
			}));
		}
	}

	function resetAndLoad() {
		offset = 0;
		syncUrl();
		void load();
	}

	function handleTypeChange(next: KindFilter) {
		type = next;
		showArchived = false;
		statusFilter = '';
		groupOverdue = false;
		groupAtRisk = false;
		if (next !== 'service') verticalFilter = '';
		resetAndLoad();
	}

	function handleStatusChange(next: string) {
		statusFilter = next;
		groupOverdue = false;
		groupAtRisk = false;
		resetAndLoad();
	}

	function handleSearchInput(val: string) {
		q = val;
		clearTimeout(debounce);
		debounce = setTimeout(() => resetAndLoad(), 320);
	}

	function handleDatePreset(preset: 'all' | 'today' | '7d' | '30d') {
		const now = new Date();
		if (preset === 'all') {
			dateFrom = '';
			dateTo = '';
		} else if (preset === 'today') {
			const today = localDateStr(now);
			dateFrom = today;
			dateTo = today;
		} else if (preset === '7d') {
			const from = new Date(now);
			from.setDate(now.getDate() - 6);
			dateFrom = localDateStr(from);
			dateTo = localDateStr(now);
		} else {
			const from = new Date(now);
			from.setDate(now.getDate() - 29);
			dateFrom = localDateStr(from);
			dateTo = localDateStr(now);
		}
		resetAndLoad();
	}

	function handleDateChange(from: string, to: string) {
		if (from && to && from > to) {
			toast.error(t('from_date_cannot_be_after_to_date'));
			return;
		}
		dateFrom = from;
		dateTo = to;
		resetAndLoad();
	}

	function handleFilterPatch(patch: Record<string, any>) {
		if ('verticalFilter' in patch) verticalFilter = patch.verticalFilter;
		if ('statusFilter' in patch) statusFilter = patch.statusFilter;
		if ('dispatchState' in patch) dispatchState = patch.dispatchState;
		if ('paymentMethod' in patch) paymentMethod = patch.paymentMethod;
		if ('paymentStatus' in patch) paymentStatus = patch.paymentStatus;
		if ('merchantId' in patch) merchantId = patch.merchantId;
		if ('driverId' in patch) driverId = patch.driverId;
		if ('countryCode' in patch) countryCode = patch.countryCode;
		if ('zoneId' in patch) zoneId = patch.zoneId;
		if ('hasPromo' in patch) hasPromo = patch.hasPromo;
		if ('splitMode' in patch) splitMode = patch.splitMode;
		if ('groupOverdue' in patch) groupOverdue = patch.groupOverdue;
		if ('groupAtRisk' in patch) groupAtRisk = patch.groupAtRisk;
		if ('showArchived' in patch) showArchived = patch.showArchived;
		if ('sort' in patch) sort = patch.sort;

		if ('city' in patch || 'minAmountMajor' in patch || 'maxAmountMajor' in patch) {
			if ('city' in patch) city = patch.city;
			if ('minAmountMajor' in patch) minAmountMajor = patch.minAmountMajor;
			if ('maxAmountMajor' in patch) maxAmountMajor = patch.maxAmountMajor;
			clearTimeout(debounce);
			debounce = setTimeout(() => resetAndLoad(), 380);
			return;
		}
		resetAndLoad();
	}

	function resetAllFilters() {
		type = 'all';
		verticalFilter = '';
		statusFilter = '';
		dispatchState = '';
		paymentMethod = '';
		paymentStatus = '';
		merchantId = '';
		driverId = '';
		countryCode = '';
		zoneId = '';
		city = '';
		minAmountMajor = '';
		maxAmountMajor = '';
		hasPromo = '';
		splitMode = '';
		groupOverdue = false;
		groupAtRisk = false;
		q = '';
		dateFrom = '';
		dateTo = '';
		showArchived = false;
		sort = 'newest';
		resetAndLoad();
	}

	async function exportServerCsv() {
		exporting = true;
		try {
			const blob = await api.download(`/admin/bookings/export?${buildQueryParams(false).toString()}`);
			const url = URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = `kazi-orders-bookings-${localDateStr(new Date())}.csv`;
			document.body.appendChild(a);
			a.click();
			a.remove();
			URL.revokeObjectURL(url);
			toast.success('Exported filtered Orders & Bookings CSV');
		} catch {
			toast.error('Failed to export CSV');
		} finally {
			exporting = false;
		}
	}

	function toggleSelectOrder(id: string) {
		if (selectedOrderIds.includes(id)) {
			selectedOrderIds = selectedOrderIds.filter((x) => x !== id);
		} else {
			selectedOrderIds = [...selectedOrderIds, id];
		}
	}

	function toggleSelectAllOrders() {
		const storeIds = (data?.items ?? []).filter((b) => b.kind === 'food').map((b) => b.id);
		if (storeIds.length > 0 && storeIds.every((id) => selectedOrderIds.includes(id))) {
			selectedOrderIds = [];
		} else {
			selectedOrderIds = storeIds;
		}
	}

	async function bulkConfirmOrders() {
		const pendingIds = (data?.items ?? [])
			.filter((b) => b.kind === 'food' && selectedOrderIds.includes(b.id) && ['pending', 'placed'].includes((b.status || '').toLowerCase()))
			.map((b) => b.id);
		if (pendingIds.length === 0) return;

		bulkProcessing = true;
		try {
			let okCount = 0;
			for (const id of pendingIds) {
				const res = await api.put(`/admin/orders/${id}/status`, { status: 'confirmed' });
				if (res.success) okCount++;
			}
			toast.success(`Confirmed ${okCount} order${okCount === 1 ? '' : 's'}`);
			selectedOrderIds = [];
			await load(true);
		} catch {
			toast.error('Failed during bulk confirm');
		} finally {
			bulkProcessing = false;
		}
	}

	async function unlockGroupOrder(id: string) {
		unlockingGroupId = id;
		try {
			const res = await api.post(`/admin/group-orders/${id}/unlock`, {});
			if (res.success) {
				toast.success('Group order unlocked to Open');
				await load(true);
			} else {
				toast.error(res.message || 'Failed to unlock group order');
			}
		} catch {
			toast.error('Failed to unlock group order');
		} finally {
			unlockingGroupId = null;
		}
	}

	async function restoreGroupOrder(id: string) {
		restoringGroupId = id;
		try {
			const res = await api.post(`/admin/group-orders/${id}/restore`, {});
			if (res.success) {
				toast.success('Group order restored');
				await load(true);
			} else {
				toast.error(res.message || 'Failed to restore group order');
			}
		} catch {
			toast.error('Failed to restore group order');
		} finally {
			restoringGroupId = null;
		}
	}

	$effect(() => {
		presence.setPresenceContext({
			routeKey: '/admin/bookings',
			subTab: (statusFilter || 'ALL').toUpperCase()
		});
	});

	onMount(() => {
		readFiltersFromUrl();
		void load();
		void loadFilterOptions();
		timer = setInterval(() => {
			if (autoRefresh && typeof document !== 'undefined' && !document.hidden && !loading && !bulkProcessing) {
				void load(true);
			}
		}, REFRESH_MS);
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
		if (debounce) clearTimeout(debounce);
	});
</script>

<svelte:head>
	<title>{isBn ? 'অর্ডার ও বুকিং হাব' : 'Orders & Bookings Hub'} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-4 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-2xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
				<ClipboardList class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-lg sm:text-xl font-black text-foreground tracking-tight">
					{isBn ? 'অর্ডার ও বুকিং হাব' : 'Orders & Bookings'}
				</h1>
				<p class="text-xs text-muted-foreground">
					{isBn
						? 'ফুড, গ্রোসারি, ফার্মেসি, রিটেইল, গ্রুপ অর্ডার, সোর্সিং, রাইড, পার্সেল ও অন-ডিমান্ড সার্ভিস কনসোল'
						: 'Unified operations hub for Store Orders, Group Orders, Verified Sourcing, Rides, Parcels & Services'}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<button
				type="button"
				onclick={() => (autoRefresh = !autoRefresh)}
				class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 transition-colors cursor-pointer {autoRefresh
					? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
					: 'border-border bg-card text-muted-foreground'}"
			>
				{#if autoRefresh}
					<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
					<span>Live · 20s</span>
					<Pause class="w-3 h-3 opacity-70" />
				{:else}
					<Play class="w-3 h-3" />
					<span>Paused</span>
				{/if}
			</button>

			<Button
				type="button"
				variant="outline"
				size="sm"
				disabled={exporting}
				onclick={exportServerCsv}
				class="h-9 px-3 rounded-xl border-border bg-card text-xs font-bold cursor-pointer gap-1.5"
			>
				<Download class="w-3.5 h-3.5" />
				<span>{exporting ? 'Exporting...' : 'Export CSV'}</span>
			</Button>

			<a
				href="/admin/dispatch"
				class="h-9 px-3.5 rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-[#051811] text-xs font-black inline-flex items-center gap-1.5 transition-colors shadow-xs"
			>
				<Bike class="w-3.5 h-3.5" />
				<span>Dispatch Center</span>
			</a>
		</div>
	</div>

	{#if data?.counts}
		<OrdersHubKpis
			counts={data.counts}
			{isBn}
			{activeDatePreset}
			{dispatchState}
			{type}
			onToggleToday={() => handleDatePreset(activeDatePreset === 'today' ? 'all' : 'today')}
			onToggleUnassigned={() =>
				handleFilterPatch({ dispatchState: dispatchState === 'unassigned' ? '' : 'unassigned' })}
			onSetType={handleTypeChange}
		/>
	{/if}

	<OrdersHubFilters
		{isBn}
		{loading}
		{type}
		{verticalFilter}
		{statusFilter}
		{dispatchState}
		{paymentMethod}
		{paymentStatus}
		{merchantId}
		{driverId}
		{countryCode}
		{zoneId}
		{city}
		{minAmountMajor}
		{maxAmountMajor}
		{hasPromo}
		{splitMode}
		{groupOverdue}
		{groupAtRisk}
		{q}
		{dateFrom}
		{dateTo}
		{showArchived}
		{sort}
		{activeDatePreset}
		{hasActiveFilters}
		kindCounts={data?.kind_counts}
		statusCounts={data?.status_counts}
		{merchantOptions}
		{driverOptions}
		{zoneOptions}
		onTypeChange={handleTypeChange}
		onStatusChange={handleStatusChange}
		onSearchInput={handleSearchInput}
		onDatePreset={handleDatePreset}
		onDateChange={handleDateChange}
		onFilterPatch={handleFilterPatch}
		onRefresh={() => void load()}
		onResetAll={resetAllFilters}
	/>

	{#if error}
		<div
			role="alert"
			class="p-4 rounded-2xl border border-rose-200 dark:border-rose-900/40 bg-rose-50 dark:bg-rose-950/20 text-rose-700 dark:text-rose-300 text-xs font-medium flex items-center gap-2"
		>
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{error}</span>
		</div>
	{/if}

	<OrdersHubTable
		{isBn}
		{loading}
		{data}
		{offset}
		{pageSize}
		{showArchived}
		{selectedOrderIds}
		{bulkProcessing}
		{unlockingGroupId}
		{restoringGroupId}
		{canEditOrders}
		{canDeleteOrders}
		onToggleSelectOrder={toggleSelectOrder}
		onToggleSelectAllOrders={toggleSelectAllOrders}
		onClearSelection={() => (selectedOrderIds = [])}
		onBulkConfirm={() => void bulkConfirmOrders()}
		onOpenJournal={(id) => (journalOrderId = id)}
		onUnlockGroup={(id) => void unlockGroupOrder(id)}
		onCancelGroup={(id) => (cancelGroupId = id)}
		onDeleteGroup={(id) => (deleteGroupId = id)}
		onRestoreGroup={(id) => void restoreGroupOrder(id)}
		onReloadQuiet={() => void load(true)}
		onPageChange={(nextOffset) => {
			offset = nextOffset;
			syncUrl();
			void load();
		}}
		onPageSizeChange={(nextSize) => {
			pageSize = nextSize;
			resetAndLoad();
		}}
	/>
</div>

{#if journalOrderId}
	<JournalModal kind="order" id={journalOrderId} onclose={() => (journalOrderId = null)} />
{/if}

<CancelGroupOrderDialog
	groupOrderId={cancelGroupId}
	onclose={() => (cancelGroupId = null)}
	ondone={() => {
		cancelGroupId = null;
		void load(true);
	}}
/>

<DeleteGroupOrderDialog
	groupOrderId={deleteGroupId}
	shareCode={deleteTargetGroup?.share_code || deleteTargetGroup?.ref || ''}
	memberCount={deleteTargetGroup?.member_count || 1}
	isActive={Boolean(deleteTargetGroup && ['open', 'locked'].includes((deleteTargetGroup.status || '').toLowerCase()))}
	onclose={() => (deleteGroupId = null)}
	ondone={() => {
		deleteGroupId = null;
		void load(true);
	}}
/>
