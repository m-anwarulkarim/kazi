<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { rankPrefixFirst } from '$lib/utils/search-rank';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { Bike, Car, Truck, RefreshCw, Eye, Search, MapPin } from 'lucide-svelte';

	interface RiderApp {
		id: string;
		user_id: string;
		full_name: string;
		phone: string;
		city?: { id: string; name: string };
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		status: string;
		created_at: string;
	}

	let allApps = $state<RiderApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('pending_review');
	let initialFilterApplied = $state(false);
	let searchQuery = $state('');

	function isUnreviewed(status: string): boolean {
		return ['pending', 'documents_uploaded', 'under_review'].includes((status || '').toLowerCase());
	}

	const pendingReviewCount = $derived(allApps.filter((a) => isUnreviewed(a.status)).length);
	const approvedCount = $derived(allApps.filter((a) => a.status === 'approved').length);
	const rejectedCount = $derived(allApps.filter((a) => a.status === 'rejected').length);

	const statusCounts = $derived({
		all: allApps.length,
		under_review: allApps.filter((a) => a.status === 'under_review').length,
		documents_uploaded: allApps.filter((a) => a.status === 'documents_uploaded').length,
		pending: allApps.filter((a) => a.status === 'pending').length,
		approved: approvedCount,
		rejected: rejectedCount
	});

	const filteredApps = $derived.by(() => {
		let list = allApps;
		if (statusFilter === 'pending_review') {
			list = list.filter((a) => isUnreviewed(a.status));
		} else if (statusFilter) {
			list = list.filter((a) => a.status === statusFilter);
		}
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(a) =>
					(a.full_name || '').toLowerCase().includes(q) ||
					(a.phone || '').toLowerCase().includes(q) ||
					(a.license_number || '').toLowerCase().includes(q) ||
					(a.vehicle_number || '').toLowerCase().includes(q)
			);
			list = rankPrefixFirst(list, q, (a) => [a.full_name, a.phone, a.license_number, a.vehicle_number]);
		}
		return list;
	});

	function getVehicleIcon(vt?: string) {
		const v = (vt || '').toLowerCase();
		if (v === 'car' || v === 'ev_car') return Car;
		if (v === 'van' || v === 'truck') return Truck;
		return Bike;
	}

	function getStatusBadge(status: string): { label: string; cls: string } {
		switch ((status || '').toLowerCase()) {
			case 'approved':
				return { label: 'Approved', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'rejected':
				return { label: 'Rejected', cls: 'bg-rose-50 text-rose-700 border-rose-200' };
			case 'under_review':
				return { label: 'Under Review', cls: 'bg-sky-50 text-sky-700 border-sky-200' };
			case 'documents_uploaded':
				return { label: 'Docs Uploaded', cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			default:
				return { label: 'Pending', cls: 'bg-amber-50 text-amber-700 border-amber-200' };
		}
	}

	async function loadApps() {
		loading = true;
		try {
			const res = await api.get<{ applications: RiderApp[]; total: number }>('/logistics/onboarding/applications');
			if (res.success && res.data && Array.isArray(res.data.applications)) {
				allApps = res.data.applications;
				if (!initialFilterApplied) {
					initialFilterApplied = true;
					if (!allApps.some((a) => isUnreviewed(a.status)) && allApps.length > 0) {
						statusFilter = '';
					}
				}
			} else {
				toast.error(res.message || 'Failed to load rider applications');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Could not load rider applications');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadApps();
	});
</script>

<svelte:head>
	<title>{t('rider_onboarding_applications')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-start gap-3">
			<div class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
				<Bike class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-xl font-bold text-slate-900 tracking-tight">
						{t('rider_onboarding_applications')}
					</h1>
					{#if pendingReviewCount > 0}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[11px] font-bold">
							{formatNumber(pendingReviewCount)} {t('ref_stat_pending')}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					Click any application to open its dedicated review & inline-edit page.
				</p>
			</div>
		</div>

		<Button
			variant="outline"
			size="sm"
			onclick={loadApps}
			disabled={loading}
			class="h-9 rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 text-xs font-semibold gap-1.5 self-start sm:self-auto cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
			{t('refresh')}
		</Button>
	</div>

	<!-- Summary Metrics Grid -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<button type="button" onclick={() => (statusFilter = '')} class="text-left cursor-pointer rounded-2xl transition-all">
			<Card class="rounded-2xl bg-white shadow-xs transition-all {statusFilter === '' ? 'border-slate-400 ring-2 ring-slate-300/60' : 'border-slate-200/80 hover:border-slate-300'}">
				<CardContent class="p-4 space-y-1">
					<p class="text-xs font-medium text-slate-500">{t('total_applications')}</p>
					<p class="text-2xl font-black text-slate-900 font-mono">{formatNumber(allApps.length)}</p>
				</CardContent>
			</Card>
		</button>

		<button type="button" onclick={() => (statusFilter = 'pending_review')} class="text-left cursor-pointer rounded-2xl transition-all">
			<Card class="rounded-2xl bg-amber-50/40 shadow-xs transition-all {statusFilter === 'pending_review' ? 'border-amber-400 ring-2 ring-amber-300/60' : 'border-amber-200 hover:border-amber-300'}">
				<CardContent class="p-4 space-y-1">
					<p class="text-xs font-medium text-amber-700">{t('ref_stat_pending')}</p>
					<p class="text-2xl font-black text-amber-800 font-mono">{formatNumber(pendingReviewCount)}</p>
				</CardContent>
			</Card>
		</button>

		<button type="button" onclick={() => (statusFilter = 'approved')} class="text-left cursor-pointer rounded-2xl transition-all">
			<Card class="rounded-2xl bg-emerald-50/40 shadow-xs transition-all {statusFilter === 'approved' ? 'border-emerald-400 ring-2 ring-emerald-300/60' : 'border-emerald-200 hover:border-emerald-300'}">
				<CardContent class="p-4 space-y-1">
					<p class="text-xs font-medium text-emerald-700">{t('ref_tab_approved')}</p>
					<p class="text-2xl font-black text-emerald-800 font-mono">{formatNumber(approvedCount)}</p>
				</CardContent>
			</Card>
		</button>

		<button type="button" onclick={() => (statusFilter = 'rejected')} class="text-left cursor-pointer rounded-2xl transition-all">
			<Card class="rounded-2xl bg-rose-50/40 shadow-xs transition-all {statusFilter === 'rejected' ? 'border-rose-400 ring-2 ring-rose-300/60' : 'border-rose-200 hover:border-rose-300'}">
				<CardContent class="p-4 space-y-1">
					<p class="text-xs font-medium text-rose-700">{t('ref_tab_rejected')}</p>
					<p class="text-2xl font-black text-rose-800 font-mono">{formatNumber(rejectedCount)}</p>
				</CardContent>
			</Card>
		</button>
	</div>

	<!-- Filter & Search Toolbar -->
	<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="relative flex-1 max-w-sm">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				type="text"
				bind:value={searchQuery}
				placeholder={t('search_by_name_phone_license')}
				class="pl-9 h-9 text-xs rounded-xl border-slate-200 focus-visible:ring-1 focus-visible:ring-[#5B4DFF]"
			/>
		</div>

		<div class="flex items-center gap-1.5 overflow-x-auto pb-1 sm:pb-0">
			{#each [
				{ id: 'pending_review', label: t('ref_stat_pending'), count: pendingReviewCount },
				{ id: 'under_review', label: t('under_review'), count: statusCounts.under_review },
				{ id: 'documents_uploaded', label: t('docs_uploaded'), count: statusCounts.documents_uploaded },
				{ id: 'pending', label: t('ref_tab_pending'), count: statusCounts.pending },
				{ id: 'approved', label: t('ref_tab_approved'), count: statusCounts.approved },
				{ id: 'rejected', label: t('ref_tab_rejected'), count: statusCounts.rejected },
				{ id: '', label: t('ref_tab_all'), count: statusCounts.all }
			] as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id)}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold whitespace-nowrap transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-[#5B4DFF] text-white shadow-xs font-bold'
						: 'bg-slate-100/80 text-slate-600 hover:bg-slate-200/70'}"
				>
					<span>{tab.label}</span>
					<span
						class="px-1.5 py-0.2 rounded-full text-[10px] font-bold font-mono {statusFilter === tab.id
							? 'bg-white/20 text-white'
							: 'bg-slate-200/80 text-slate-600'}"
					>
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Applications Table -->
	<div class="w-full bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		{#if loading}
			<div class="p-16 text-center text-slate-400 text-xs">
				<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
				{t('loading_applications')}
			</div>
		{:else if filteredApps.length === 0}
			<div class="p-16 text-center space-y-2">
				<Bike class="w-10 h-10 text-slate-300 mx-auto" />
				<p class="text-sm font-semibold text-slate-700">{t('no_rider_applications_found')}</p>
				<p class="text-xs text-slate-400">
					{searchQuery || statusFilter
						? t('try_clearing_search_or_filters')
						: t('when_new_riders_apply_they_will_appear_here')}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70">
						<Table.Row class="hover:bg-transparent">
							<Table.Head class="text-xs font-bold text-slate-600 py-3">{t('applicant')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('vehicle_city')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_status')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('ref_col_date')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{t('admin_col_action')}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredApps as app (app.id)}
							{@const badge = getStatusBadge(app.status)}
							{@const Icon = getVehicleIcon(app.vehicle_type)}
							<Table.Row class="hover:bg-slate-50/80 transition-colors">
								<Table.Cell class="py-3">
									<a href="/admin/rider-applications/{app.id}" class="flex items-center gap-2.5 group">
										<div class="w-8 h-8 rounded-full bg-slate-100 flex items-center justify-center text-slate-600 font-bold text-xs shrink-0">
											{app.full_name ? app.full_name.charAt(0).toUpperCase() : 'R'}
										</div>
										<div>
											<p class="text-xs font-bold text-slate-900 group-hover:text-[#5B4DFF] group-hover:underline leading-tight">
												{app.full_name || 'N/A'}
											</p>
											<p class="text-[11px] font-mono text-slate-500 mt-0.5">{app.phone}</p>
										</div>
									</a>
								</Table.Cell>

								<Table.Cell>
									<div class="space-y-0.5">
										<div class="flex items-center gap-1.5 text-xs text-slate-800 font-semibold">
											<Icon class="w-3.5 h-3.5 text-slate-500" />
											<span class="capitalize">{app.vehicle_type || 'Vehicle'}</span>
											{#if app.vehicle_number}
												<span class="text-[11px] font-mono text-slate-400">({app.vehicle_number})</span>
											{/if}
										</div>
										<p class="text-[11px] text-slate-500 flex items-center gap-1">
											<MapPin class="w-3 h-3 text-slate-400" />
											{app.city?.name || '—'}
										</p>
									</div>
								</Table.Cell>

								<Table.Cell>
									<Badge class="{badge.cls} border text-[10px] font-bold">{badge.label}</Badge>
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-500 font-mono">
									{new Date(app.created_at).toLocaleDateString()}
								</Table.Cell>

								<Table.Cell class="text-right">
									<div class="inline-flex items-center justify-end gap-1.5">
										<a href="/admin/rider-applications/{app.id}">
											<Button
												variant="outline"
												size="sm"
												class="h-8 px-2.5 rounded-xl text-xs font-bold border-indigo-200 text-indigo-700 bg-indigo-50/50 hover:bg-indigo-100 cursor-pointer gap-1"
											>
												<Eye class="w-3.5 h-3.5" />
												Review
											</Button>
										</a>
										<ArchiveAction
											entityType="rider_application"
											id={app.id}
											label={app.full_name || app.id.slice(0, 8)}
											size="sm"
											iconOnly
											onDone={loadApps}
										/>
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>
</div>
