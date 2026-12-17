<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { rankPrefixFirst } from '$lib/utils/search-rank';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedRider } from '$lib/stores/managed-rider.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import DeleteRiderModal from '../fleet/live-map/_components/DeleteRiderModal.svelte';
	import {
		Bike,
		Users,
		RefreshCw,
		Radio,
		Star,
		Activity,
		CheckCircle2,
		Clock,
		AlertCircle,
		AlertTriangle,
		Sparkles,
		Power,
		PackageCheck,
		Trash2,
		Search,
		X,
		Eye,
		PauseCircle,
		Ban,
		Plus
	} from 'lucide-svelte';

	/**
	 * /admin/riders — "All Riders": a searchable management list of every rider, separate from
	 * /admin/fleet/live-map which is the GPS-tracking / map-centric operations view. Both read
	 * the same GET /admin/fleet/drivers feed; this page drops the map, zone drag-and-drop and
	 * route-tracing bits that only make sense next to a live map.
	 */

	interface DriverItem {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		address?: string;
		postcode?: string;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		total_deliveries: number;
		current_location?: { lat: number; lng: number } | null;
		last_location_update?: string;
		user?: { full_name?: string; phone?: string; email?: string };
	}

	interface ActiveOrder {
		id: string;
		status: string;
		driver_id?: string | null;
	}

	const isBn = $derived(i18n.isBangla);
	const TERMINAL_STATUSES = ['delivered', 'cancelled', 'refunded', 'completed'];
	const STALE_GPS_SEC = 5 * 60;
	const REFRESH_MS = 15000;

	let loading = $state(true);
	let drivers = $state<DriverItem[]>([]);
	let activeOrders = $state<ActiveOrder[]>([]);
	let refreshError = $state('');
	let lastUpdatedMs = $state(0);
	let nowMs = $state(Date.now());
	let statusFilter = $state<'all' | 'online' | 'busy' | 'offline' | 'inactive' | 'suspended'>('all');
	let autoRefresh = $state(true);
	let search = $state('');

	function gpsAgeSec(d: DriverItem): number | null {
		if (!d.last_location_update) return null;
		const ts = Date.parse(d.last_location_update);
		if (!Number.isFinite(ts)) return null;
		return Math.max(0, Math.floor((nowMs - ts) / 1000));
	}

	function ageLabel(sec: number | null): string {
		if (sec === null) return t('unknown');
		if (sec < 60) return t('just_now');
		const m = Math.floor(sec / 60);
		if (m < 60) return t('ui_min_ago', { p0: m });
		const h = Math.floor(m / 60);
		if (h < 24) return t('ui_h_ago_2', { p0: h });
		const days = Math.floor(h / 24);
		return t('ui_d_ago', { p0: days });
	}

	const statusLabel = (s: string) =>
		s === 'online'
			? t('online')
			: s === 'busy'
				? t('admin_call_busy')
				: s === 'inactive'
					? 'Inactive'
					: s === 'suspended'
						? 'Suspended'
						: t('offline');

	async function setDriverStatus(d: DriverItem, nextStatus: 'online' | 'offline' | 'inactive' | 'suspended') {
		actionInProgress = d.id;
		try {
			const res = await api.put(`/admin/fleet/drivers/${d.id}/status`, { status: nextStatus });
			if (res.success) {
				toast.success(`Rider status updated to ${statusLabel(nextStatus)}`);
				await loadFleet(true);
			} else {
				toast.error(res.message || 'Failed to update rider status');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update rider status');
		} finally {
			actionInProgress = null;
		}
	}

	let activeOrdersByDriver = $derived.by(() => {
		const map = new Map<string, number>();
		for (const o of activeOrders) {
			if (o.driver_id && !TERMINAL_STATUSES.includes((o.status || '').toLowerCase())) {
				map.set(o.driver_id, (map.get(o.driver_id) || 0) + 1);
			}
		}
		return map;
	});

	let statusFiltered = $derived(
		statusFilter === 'all' ? drivers : drivers.filter((d) => (d.status || '').toLowerCase() === statusFilter)
	);

	let filteredDrivers = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return statusFiltered;
		const matched = statusFiltered.filter((d) => {
			const name = (d.user?.full_name || '').toLowerCase();
			const phone = (d.user?.phone || '').toLowerCase();
			const plate = (d.vehicle_number || '').toLowerCase();
			return name.includes(q) || phone.includes(q) || plate.includes(q);
		});
		return rankPrefixFirst(matched, q, (d) => [d.user?.full_name, d.user?.phone, d.vehicle_number]);
	});

	let onlineCount = $derived(drivers.filter((d) => d.status === 'online').length);
	let busyCount = $derived(drivers.filter((d) => d.status === 'busy').length);
	let offlineCount = $derived(drivers.filter((d) => d.status === 'offline').length);
	let staleCount = $derived(
		drivers.filter((d) => {
			if (d.status === 'offline') return false;
			const a = gpsAgeSec(d);
			return a === null || a > STALE_GPS_SEC;
		}).length
	);

	let actionInProgress = $state<string | null>(null);
	let deleteTarget = $state<DriverItem | null>(null);
	let deletingRider = $state(false);

	function openDeleteModal(d: DriverItem) {
		deleteTarget = d;
	}
	function closeDeleteModal() {
		deleteTarget = null;
	}

	async function confirmDeleteRider() {
		if (!deleteTarget) return;
		const target = deleteTarget;
		const name = target.user?.full_name || `Rider #${target.id.slice(0, 6)}`;
		deletingRider = true;
		try {
			const res = await api.delete(`/admin/fleet/drivers/${target.id}`);
			if (res.success) {
				toast.success(t('ui_deleted_successfully_2', { p0: name }));
				deleteTarget = null;
				await loadFleet(true);
			} else {
				toast.error(res.error || t('ui_failed_to_delete_rider'));
			}
		} catch (err: any) {
			toast.error(err?.message || t('ui_error_deleting_rider'));
		} finally {
			deletingRider = false;
		}
	}

	async function handleReleaseDriver(d: DriverItem) {
		const name = d.user?.full_name || t('ui_rider', { p0: d.id.slice(0, 6) });
		const confirmed = window.confirm(t('ui_are_you_sure_you_want_to_release_nall_acti', { p0: name }));
		if (!confirmed) return;

		actionInProgress = d.id;
		try {
			const res = await api.post<{ unassigned_orders?: number; unassigned_parcels?: number; unassigned_rides?: number }>(
				`/admin/fleet/drivers/${d.id}/release`
			);
			if (res.success) {
				const unassigned = (res.data?.unassigned_orders ?? 0) + (res.data?.unassigned_parcels ?? 0) + (res.data?.unassigned_rides ?? 0);
				toast.success(
					`Rider "${name}" released & set online! ${unassigned > 0 ? `(${unassigned} tasks unassigned)` : ''}`
				);
				await loadFleet(true);
			} else {
				throw new Error(res.message || 'Release failed');
			}
		} catch (err: any) {
			toast.error(err?.message || t('failed_to_release_rider'));
		} finally {
			actionInProgress = null;
		}
	}

	async function handleToggleStatus(d: DriverItem) {
		const newStatus = d.status === 'offline' ? 'online' : 'offline';
		const name = d.user?.full_name || t('ui_rider', { p0: d.id.slice(0, 6) });
		actionInProgress = d.id;
		try {
			const res = await api.put(`/admin/fleet/drivers/${d.id}/status`, { status: newStatus });
			if (res.success) {
				toast.success(
					`Rider "${name}" status updated to ${newStatus}`
				);
				await loadFleet(true);
			} else {
				throw new Error(res.message || 'Status update failed');
			}
		} catch (err: any) {
			toast.error(err?.message || t('failed_to_update_status'));
		} finally {
			actionInProgress = null;
		}
	}

	let timer: ReturnType<typeof setInterval> | null = null;
	let clockTimer: ReturnType<typeof setInterval> | null = null;
	let activeRequestId = 0;

	async function loadFleet(silent = false) {
		const reqId = ++activeRequestId;
		if (!silent) loading = true;
		try {
			const [res, overview] = await Promise.all([
				api.get<DriverItem[]>('/admin/fleet/drivers'),
				api.get<{ orders?: ActiveOrder[] }>('/admin/dispatch/overview').catch(() => null)
			]);
			if (reqId !== activeRequestId) return;
			if (res.success && Array.isArray(res.data)) {
				drivers = res.data;
				refreshError = '';
				lastUpdatedMs = Date.now();
			} else {
				throw new Error(res.message || 'fleet request failed');
			}
			if (overview?.success && Array.isArray(overview.data?.orders)) {
				activeOrders = overview.data.orders;
			}
		} catch {
			if (reqId !== activeRequestId) return;
			refreshError = t('could_not_refresh_fleet_data_what_you_see_may_be_o');
			if (!silent) toast.error(refreshError);
		} finally {
			if (reqId === activeRequestId) loading = false;
		}
	}

	function tick() {
		if (autoRefresh && !document.hidden) loadFleet(true);
	}
	function onVisibility() {
		if (!document.hidden && autoRefresh) loadFleet(true);
	}

	onMount(() => {
		loadFleet();
		timer = setInterval(tick, REFRESH_MS);
		clockTimer = setInterval(() => (nowMs = Date.now()), 10000);
		document.addEventListener('visibilitychange', onVisibility);
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
		if (clockTimer) clearInterval(clockTimer);
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', onVisibility);
	});

	const updatedLabel = $derived.by(() => {
		if (!lastUpdatedMs) return '';
		const s = Math.max(0, Math.floor((nowMs - lastUpdatedMs) / 1000));
		return `Updated ${s < 5 ? 'just now' : `${s}s ago`}`;
	});
</script>

<svelte:head>
	<title>{t('ui_all_riders')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-border">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-foreground tracking-tight flex items-center gap-2.5">
				<Users class="w-7 h-7 text-primary" />
				<span>{t('ui_all_riders')}</span>
			</h1>
			<p class="text-sm text-muted-foreground mt-1">
				{'Search, filter and manage every rider'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			{#if auth.hasPermission('riders.create')}
				<Button href="/admin/riders/new" size="sm" class="gap-1.5 font-semibold">
					<Plus class="w-4 h-4" />
					<span>Add New Rider</span>
				</Button>
			{/if}
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-semibold px-3 py-1">
				<Radio class="w-3.5 h-3.5 mr-1 animate-pulse" />
				{onlineCount} {t('online_53')} · {busyCount} {t('busy_54')}
			</Badge>
			{#if updatedLabel}
				<span class="text-[11px] text-muted-foreground" aria-live="polite">{updatedLabel}</span>
			{/if}
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl text-xs"
				aria-pressed={autoRefresh}
				onclick={() => (autoRefresh = !autoRefresh)}
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" />
				{t('autorefresh')}: {autoRefresh ? t('co_on') : t('admin_status_inactive')}
			</Button>
			<Button
				variant="outline"
				size="icon"
				class="h-9 w-9 rounded-xl"
				onclick={() => loadFleet()}
				disabled={loading}
				aria-label={t('refresh')}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	{#if refreshError}
		<div role="alert" class="p-3 rounded-2xl border border-amber-200 bg-amber-50 text-amber-800 text-xs font-medium flex items-center justify-between gap-2">
			<span class="flex items-center gap-2"><AlertCircle class="w-4 h-4 shrink-0" />{refreshError}</span>
			<button type="button" onclick={() => loadFleet()} class="font-bold underline cursor-pointer">{t('pm_retry')}</button>
		</div>
	{/if}

	<!-- KPI Row -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-border">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-muted-foreground font-medium">{t('total_riders')}</p>
					<p class="text-2xl font-black text-foreground">{drivers.length}</p>
				</div>
				<Users class="w-7 h-7 text-primary" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-emerald-200/80 bg-emerald-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-emerald-700 font-medium">{t('online_free')}</p>
					<p class="text-2xl font-black text-emerald-700">{onlineCount}</p>
				</div>
				<CheckCircle2 class="w-7 h-7 text-emerald-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-amber-700 font-medium">{t('busy_on_a_job')}</p>
					<p class="text-2xl font-black text-amber-700">{busyCount}</p>
				</div>
				<Sparkles class="w-7 h-7 text-amber-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-border">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-muted-foreground font-medium">{t('offline')}</p>
					<p class="text-2xl font-black text-foreground">{offlineCount}</p>
					{#if staleCount > 0}
						<p class="text-[10px] text-amber-600 font-semibold mt-0.5 inline-flex items-center gap-1">
							<AlertTriangle class="w-3 h-3 shrink-0" />
							<span>{t('ui_with_outdated_gps', { p0: staleCount })}</span>
						</p>
					{/if}
				</div>
				<Activity class="w-7 h-7 text-muted-foreground" />
			</CardContent>
		</Card>
	</div>

	<!-- Search + Filter Pills -->
	<div class="flex flex-col sm:flex-row sm:items-center gap-2.5">
		<div class="relative flex-1 sm:max-w-xs">
			<Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				bind:value={search}
				class="pl-9 pr-8 h-9 rounded-xl text-xs"
				placeholder={'Search name, phone or plate...'}
				aria-label={'Search riders'}
			/>
			{#if search.trim()}
				<button
					type="button"
					onclick={() => (search = '')}
					aria-label={'Clear search'}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>
		<div class="flex items-center gap-2 flex-wrap" role="group" aria-label={t('rider_filter')}>
			{#each [
				{ id: 'all', label: t('ui_all_2', { p0: drivers.length }) },
				{ id: 'online', label: t('ui_online', { p0: onlineCount }) },
				{ id: 'busy', label: t('ui_busy_2', { p0: busyCount }) },
				{ id: 'offline', label: t('ui_offline', { p0: offlineCount }) }
			] as tab (tab.id)}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id as typeof statusFilter)}
					aria-pressed={statusFilter === tab.id}
					class="px-3.5 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-primary text-white shadow-sm'
						: 'bg-card text-muted-foreground border border-border hover:bg-accent'}"
				>
					{tab.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Riders Table -->
	<Card class="rounded-3xl border-border overflow-hidden">
		<CardHeader class="border-b border-border pb-4">
			<CardTitle class="text-base font-bold">
				{t('fleet_riders')} ({filteredDrivers.length})
			</CardTitle>
		</CardHeader>
		<CardContent class="p-0 overflow-x-auto">
			<Table.Root>
				<Table.TableHeader>
					<Table.TableRow class="bg-muted/50">
						<Table.TableHead class="text-xs font-bold">{t('ord_rider_assigned_label')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('vehicle_49')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('admin_col_status')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('active_load')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('rating')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('trips')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('gps_location')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold text-right">{t('actions')}</Table.TableHead>
					</Table.TableRow>
				</Table.TableHeader>
				<Table.TableBody>
					{#if loading && drivers.length === 0}
						{#each [1, 2, 3, 4] as n (n)}
							<Table.TableRow>
								<Table.TableCell colspan={8} class="py-4">
									<div class="h-4 w-full rounded bg-muted animate-pulse"></div>
								</Table.TableCell>
							</Table.TableRow>
						{/each}
					{:else if filteredDrivers.length === 0}
						<Table.TableRow>
							<Table.TableCell colspan={8} class="text-center py-8 text-sm text-muted-foreground">
								{search.trim()
									? ('No riders match your search')
									: t('no_riders_found_55')}
							</Table.TableCell>
						</Table.TableRow>
					{:else}
						{#each filteredDrivers as d (d.id)}
							{@const age = gpsAgeSec(d)}
							{@const stale = d.status !== 'offline' && (age === null || age > STALE_GPS_SEC)}
							{@const activeCount = activeOrdersByDriver.get(d.id) || 0}
							{@const vType = (d.vehicle_type || 'bike').toLowerCase()}
							{@const maxCap = vType === 'bicycle' || vType === 'cycle' ? 2 : vType === 'car' ? 1 : 3}
							<Table.TableRow>
								<Table.TableCell>
									<a
										href="/admin/riders/{d.id}"
										class="font-bold text-xs text-foreground hover:text-[#5B4DFF] hover:underline block"
									>
										{d.user?.full_name || t('ui_rider', { p0: d.id.slice(0, 6) })}
									</a>
									<div class="text-[11px] text-muted-foreground">
										{#if d.user?.phone}
											<a href="tel:{d.user.phone}" class="hover:underline">{d.user.phone}</a>
										{:else}-{/if}
									</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs">
									<span class="capitalize font-semibold">{d.vehicle_type || 'bike'}</span>
									{#if d.vehicle_number}
										<span class="text-muted-foreground ml-1">({d.vehicle_number})</span>
									{/if}
								</Table.TableCell>
								<Table.TableCell>
									<Badge class={d.status === 'online'
										? 'bg-emerald-100 text-emerald-700'
										: d.status === 'busy'
											? 'bg-amber-100 text-amber-700'
											: d.status === 'suspended'
												? 'bg-rose-100 text-rose-700'
												: d.status === 'inactive'
													? 'bg-slate-200 text-slate-700'
													: 'bg-muted text-muted-foreground'}>
										{statusLabel(d.status)}
									</Badge>
									{#if d.address || d.postcode}
										<div class="text-[10px] text-muted-foreground mt-0.5 truncate max-w-[160px]" title={[d.address, d.postcode].filter(Boolean).join(', ')}>
											{[d.address, d.postcode].filter(Boolean).join(', ')}
										</div>
									{/if}
								</Table.TableCell>
								<Table.TableCell>
									<div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-mono font-bold {activeCount > 0 ? 'bg-indigo-50 text-indigo-700 border border-indigo-200' : 'bg-muted text-muted-foreground border border-border'}">
										<PackageCheck class="w-3.5 h-3.5" />
										{activeCount}/{maxCap} {t('cap_56')}
									</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-semibold">
									<span class="inline-flex items-center gap-1">
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
										{(d.rating_avg || 5).toFixed(1)}
									</span>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-bold">{d.total_deliveries || 0}</Table.TableCell>
								<Table.TableCell class="text-[11px] font-mono text-muted-foreground">
									{#if d.current_location && (d.current_location.lat !== 0 || d.current_location.lng !== 0)}
										{d.current_location.lat.toFixed(4)}, {d.current_location.lng.toFixed(4)}
										<div class="font-sans text-[10px] {stale ? 'text-amber-600 font-semibold inline-flex items-center gap-1' : 'text-muted-foreground'}">
											{#if stale}<AlertTriangle class="w-3 h-3 shrink-0" />{/if}
											<span>{ageLabel(age)}{stale ? t('outdated') : ''}</span>
										</div>
									{:else}
										<span class="text-muted-foreground italic font-sans">{t('no_gps_signal')}</span>
									{/if}
								</Table.TableCell>
								<Table.TableCell class="text-right">
									{@const isActive = d.status === 'online' || d.status === 'busy'}
									<div class="flex items-center justify-end gap-1 flex-wrap">
										{#if auth.canManageRiderPanel}
											<Button
												variant="outline"
												size="sm"
												class="h-8 px-2.5 rounded-xl text-xs font-bold border-emerald-300 text-emerald-700 bg-emerald-50/70 hover:bg-emerald-100 cursor-pointer shadow-2xs"
												onclick={() =>
													managedRider.openInRiderPanel({
														id: d.id,
														name: d.user?.full_name || 'KAZI Rider',
														phone: d.user?.phone,
														vehicleType: d.vehicle_type,
														status: d.status
													})}
												title="Open this rider's Rider Panel in 1 click"
											>
												<Bike class="w-3.5 h-3.5 mr-1" />
												Open Panel
											</Button>
										{/if}
										<a href="/admin/riders/{d.id}">
											<Button
												variant="outline"
												size="sm"
												class="h-8 px-2.5 rounded-xl text-xs font-bold border-indigo-200 text-indigo-700 bg-indigo-50/50 hover:bg-indigo-100 cursor-pointer shadow-2xs"
												title="View & Inline-Edit Rider Profile"
											>
												<Eye class="w-3.5 h-3.5 mr-1" />
												View
											</Button>
										</a>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold cursor-pointer shadow-2xs {isActive
												? 'border-emerald-300 text-emerald-700 bg-emerald-50/70 hover:bg-emerald-100'
												: 'border-slate-200 text-slate-600 bg-slate-50 hover:bg-slate-100'}"
											onclick={() => setDriverStatus(d, isActive ? 'inactive' : 'online')}
											disabled={actionInProgress === d.id}
											title={isActive ? 'Active — click to set Inactive' : 'Inactive — click to set Active'}
										>
											{#if isActive}
												<Radio class="w-3.5 h-3.5 mr-1 text-emerald-600" />
												Active
											{:else}
												<PauseCircle class="w-3.5 h-3.5 mr-1 text-slate-500" />
												Inactive
											{/if}
										</Button>
										{#if d.status !== 'suspended'}
											<Button
												variant="outline"
												size="sm"
												class="h-8 px-2 rounded-xl text-xs font-bold border-amber-200 text-amber-700 bg-amber-50/50 hover:bg-amber-100 cursor-pointer shadow-2xs"
												onclick={() => setDriverStatus(d, 'suspended')}
												disabled={actionInProgress === d.id}
												title="Suspend Rider"
											>
												<Ban class="w-3.5 h-3.5 mr-1 text-amber-600" />
												Suspend
											</Button>
										{/if}
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2 rounded-xl text-xs font-bold border-rose-200 text-rose-700 bg-rose-50/50 hover:bg-rose-100 hover:border-rose-400 cursor-pointer shadow-2xs"
											onclick={() => openDeleteModal(d)}
											disabled={actionInProgress === d.id || deletingRider}
											title={t('ui_delete_rider')}
										>
											<Trash2 class="w-3.5 h-3.5" />
										</Button>
									</div>
								</Table.TableCell>
							</Table.TableRow>
						{/each}
					{/if}
				</Table.TableBody>
			</Table.Root>
		</CardContent>
	</Card>
</div>

<DeleteRiderModal {deleteTarget} {deletingRider} {closeDeleteModal} {confirmDeleteRider} />
