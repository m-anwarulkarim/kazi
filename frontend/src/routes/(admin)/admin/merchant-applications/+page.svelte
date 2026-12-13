<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Store,
		RefreshCw,
		Eye,
		FileText,
		Building2,
		Search,
		Pencil
	} from 'lucide-svelte';
	import { type MerchantApp } from './_lib/constants';

	let allApps = $state<MerchantApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('pending_review');
	let initialFilterApplied = $state(false);
	let searchQuery = $state('');
	let failedLogos = $state<Record<string, boolean>>({});

	const pendingCount = $derived(
		allApps.filter((a) => ['pending', 'documents_uploaded', 'under_review', 'changes_requested'].includes(a.status)).length
	);
	const approvedCount = $derived(allApps.filter((a) => a.status === 'approved').length);
	const rejectedCount = $derived(allApps.filter((a) => a.status === 'rejected').length);

	const statusTabs = $derived([
		{ id: 'pending_review', label: 'Pending Review', count: pendingCount },
		{ id: 'approved', label: 'Approved', count: approvedCount },
		{ id: 'rejected', label: 'Rejected', count: rejectedCount },
		{ id: '', label: 'All', count: allApps.length },
		{ id: 'archived', label: 'Archived', count: 0 }
	]);

	const filteredApps = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return allApps.filter((a) => {
			if (statusFilter === 'pending_review') {
				if (!['pending', 'documents_uploaded', 'under_review', 'changes_requested'].includes(a.status)) return false;
			} else if (statusFilter && statusFilter !== 'archived') {
				if (a.status !== statusFilter) return false;
			}
			if (!q) return true;
			return (
				(a.business_name || '').toLowerCase().includes(q) ||
				(a.applicant_name || '').toLowerCase().includes(q) ||
				(a.applicant_phone || '').toLowerCase().includes(q) ||
				(a.trade_license || '').toLowerCase().includes(q) ||
				(a.tin_number || '').toLowerCase().includes(q)
			);
		});
	});

	function parseDocCount(raw: string | Record<string, string> | undefined): number {
		if (!raw) return 0;
		try {
			const obj = typeof raw === 'string' ? JSON.parse(raw) : raw;
			return Object.values(obj).filter((v) => typeof v === 'string' && v.trim() !== '').length;
		} catch {
			return 0;
		}
	}

	function getStatusBg(status: string): string {
		switch (status) {
			case 'approved':
				return 'bg-emerald-100 text-emerald-700';
			case 'rejected':
				return 'bg-rose-100 text-rose-700';
			case 'changes_requested':
				return 'bg-orange-100 text-orange-700';
			case 'under_review':
				return 'bg-blue-100 text-blue-700';
			default:
				return 'bg-amber-100 text-amber-700';
		}
	}

	function getStatusLabel(status: string): string {
		return status.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
	}

	async function loadApps() {
		loading = true;
		try {
			const qs = statusFilter === 'archived' ? '?status=archived' : '';
			const res = await api.get<MerchantApp[]>(`/admin/merchant-applications${qs}`);
			allApps = res.success && Array.isArray(res.data) ? res.data : [];
			if (!initialFilterApplied && statusFilter === 'pending_review') {
				initialFilterApplied = true;
				const hasPending = allApps.some((a) =>
					['pending', 'documents_uploaded', 'under_review', 'changes_requested'].includes(a.status)
				);
				if (!hasPending && allApps.length > 0) statusFilter = '';
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load merchant applications');
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		void statusFilter;
		if (statusFilter === 'archived' || initialFilterApplied) {
			void loadApps();
		}
	});

	onMount(() => {
		void loadApps();
	});
</script>

<svelte:head>
	<title>Merchant Applications | KAZI Admin</title>
</svelte:head>

<div class="space-y-5">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-2xl bg-teal-50 border border-teal-100 flex items-center justify-center">
				<Store class="w-5 h-5 text-teal-600" />
			</div>
			<div>
				<h1 class="text-lg sm:text-xl font-black text-slate-900 tracking-tight">Merchant Applications</h1>
				<p class="text-xs text-slate-500">Review KYB documents, edit fields inline, and approve new partner stores</p>
			</div>
		</div>
		<Button variant="outline" size="sm" onclick={loadApps} disabled={loading} class="rounded-xl gap-1.5 cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			Refresh
		</Button>
	</div>

	<!-- KPI Cards -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<button
			type="button"
			onclick={() => (statusFilter = '')}
			class="text-left bg-white rounded-2xl p-4 border shadow-xs space-y-1 transition-all cursor-pointer hover:border-slate-300 {statusFilter === '' ? 'border-slate-400 ring-2 ring-slate-200' : 'border-slate-200/80'}"
		>
			<p class="text-xs font-medium text-slate-500">{t('total_applications')}</p>
			<p class="text-2xl font-black text-slate-900 font-mono">{formatNumber(allApps.length)}</p>
		</button>
		<button
			type="button"
			onclick={() => (statusFilter = 'pending_review')}
			class="text-left bg-amber-50/40 rounded-2xl p-4 border shadow-xs space-y-1 transition-all cursor-pointer hover:border-amber-300 {statusFilter === 'pending_review' ? 'border-amber-400 ring-2 ring-amber-300/60' : 'border-amber-200'}"
		>
			<p class="text-xs font-medium text-amber-700">{t('ref_stat_pending')}</p>
			<p class="text-2xl font-black text-amber-800 font-mono">{formatNumber(pendingCount)}</p>
		</button>
		<button
			type="button"
			onclick={() => (statusFilter = 'approved')}
			class="text-left bg-emerald-50/40 rounded-2xl p-4 border shadow-xs space-y-1 transition-all cursor-pointer hover:border-emerald-300 {statusFilter === 'approved' ? 'border-emerald-400 ring-2 ring-emerald-300/60' : 'border-emerald-200'}"
		>
			<p class="text-xs font-medium text-emerald-700">{t('ref_tab_approved')}</p>
			<p class="text-2xl font-black text-emerald-800 font-mono">{formatNumber(approvedCount)}</p>
		</button>
		<button
			type="button"
			onclick={() => (statusFilter = 'rejected')}
			class="text-left bg-rose-50/40 rounded-2xl p-4 border shadow-xs space-y-1 transition-all cursor-pointer hover:border-rose-300 {statusFilter === 'rejected' ? 'border-rose-400 ring-2 ring-rose-300/60' : 'border-rose-200'}"
		>
			<p class="text-xs font-medium text-rose-700">{t('ref_tab_rejected')}</p>
			<p class="text-2xl font-black text-rose-800 font-mono">{formatNumber(rejectedCount)}</p>
		</button>
	</div>

	<!-- Search + Filter Toolbar -->
	<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="relative flex-1 max-w-sm">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				type="text"
				bind:value={searchQuery}
				placeholder={t('search_business_applicant_license')}
				class="pl-9 h-9 text-xs rounded-xl border-slate-200 focus-visible:ring-1 focus-visible:ring-teal-500"
			/>
		</div>
		<div class="flex items-center gap-1.5 overflow-x-auto pb-0.5 sm:pb-0">
			{#each statusTabs as tab (tab.id)}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id)}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold whitespace-nowrap transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-teal-600 text-white shadow-xs font-bold'
						: 'bg-slate-100/80 text-slate-600 hover:bg-slate-200/70'}"
				>
					<span>{tab.label}</span>
					{#if tab.id !== 'archived'}
						<span class="px-1.5 rounded-full text-[10px] font-bold font-mono {statusFilter === tab.id ? 'bg-white/20 text-white' : 'bg-slate-200/80 text-slate-600'}">
							{formatNumber(tab.count)}
						</span>
					{/if}
				</button>
			{/each}
		</div>
	</div>

	<!-- Applications Table -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		{#if loading}
			<div class="p-16 text-center text-slate-400 text-xs">
				<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-teal-500" />
				{t('loading_applications')}
			</div>
		{:else if filteredApps.length === 0}
			<div class="p-16 text-center space-y-2">
				<Building2 class="w-10 h-10 text-slate-300 mx-auto" />
				<p class="text-sm font-semibold text-slate-700">{t('no_merchant_applications_found')}</p>
				<p class="text-xs text-slate-400">
					{searchQuery || statusFilter ? t('try_clearing_search_or_filters') : t('new_merchant_applications_will_appear_here')}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70">
						<Table.Row class="hover:bg-transparent">
							<Table.Head class="text-xs font-bold text-slate-600 py-3">{t('business_applicant')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_type')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('license_docs')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_status')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('submitted')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{t('admin_col_action')}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredApps as app (app.id)}
							{@const docCount = parseDocCount(app.documents)}
							<Table.Row
								class="hover:bg-slate-50/80 transition-colors cursor-pointer"
								onclick={() => goto(`/admin/merchant-applications/${app.id}`)}
							>
								<Table.Cell class="py-3">
									<div class="flex items-center gap-2.5">
										{#if app.logo_url && !failedLogos[app.id]}
											<img
												src={mediaUrl(app.logo_url)}
												alt={app.business_name}
												onerror={() => (failedLogos = { ...failedLogos, [app.id]: true })}
												class="w-8 h-8 rounded-full object-cover border border-slate-200 shrink-0 bg-white"
											/>
										{:else}
											<div class="w-8 h-8 rounded-full bg-teal-50 border border-teal-100 flex items-center justify-center text-teal-700 font-bold text-xs shrink-0">
												{app.business_name ? app.business_name.charAt(0).toUpperCase() : 'M'}
											</div>
										{/if}
										<div>
											<p class="text-xs font-bold text-slate-900 leading-tight">{app.business_name}</p>
											<p class="text-[11px] text-slate-500 mt-0.5">
												{app.applicant_name || app.user_id.slice(0, 8)}
												{#if app.applicant_phone}
													<span class="font-mono"> · {app.applicant_phone}</span>
												{/if}
											</p>
										</div>
									</div>
								</Table.Cell>
								<Table.Cell>
									<Badge variant="outline" class="border-slate-200 text-slate-700 text-[11px] capitalize">{app.business_type}</Badge>
								</Table.Cell>
								<Table.Cell class="text-xs">
									<div class="font-mono text-slate-700 text-[11px]">{app.trade_license || '—'}</div>
									<div class="text-[10px] text-slate-400 mt-0.5 flex items-center gap-1">
										<FileText class="w-3 h-3" />
										{formatNumber(docCount)} {t('docs')}
									</div>
								</Table.Cell>
								<Table.Cell>
									<Badge class="{getStatusBg(app.status)} text-[11px] font-semibold">
										{getStatusLabel(app.status)}
									</Badge>
								</Table.Cell>
								<Table.Cell class="text-xs text-slate-500 font-mono whitespace-nowrap">
									{new Date(app.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short', year: 'numeric' })}
								</Table.Cell>
								<Table.Cell class="text-right" onclick={(e) => e.stopPropagation()}>
									<div class="inline-flex items-center gap-1 justify-end">
										<a
											href="/admin/merchant-applications/{app.id}"
											title="View & Inline Edit"
											class="inline-flex items-center gap-1 h-8 px-2.5 rounded-lg text-xs font-bold text-teal-700 hover:bg-teal-50 transition-colors"
										>
											<Eye class="w-3.5 h-3.5" />
											<span>View</span>
										</a>
										{#if auth.hasPermission('merchants.edit')}
											<a
												href="/admin/merchant-applications/{app.id}?edit=1"
												title="Edit Application"
												class="inline-flex items-center justify-center h-8 w-8 rounded-lg text-slate-500 hover:text-[#5B4DFF] hover:bg-slate-100 transition-colors"
											>
												<Pencil class="w-3.5 h-3.5" />
											</a>
										{/if}
										<ArchiveAction entityType="merchant_application" id={app.id} label={app.business_name} onDone={loadApps} />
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
