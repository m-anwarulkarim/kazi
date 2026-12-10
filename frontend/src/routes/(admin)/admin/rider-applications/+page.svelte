<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import {
		Bike,
		Car,
		Truck,
		RefreshCw,
		Clock,
		CheckCircle2,
		XCircle,
		Eye,
		Search,
		User,
		Phone,
		MapPin,
		Calendar,
		CreditCard,
		Camera,
		FileCheck,
		ExternalLink,
		ShieldCheck,
		AlertCircle,
		AlertTriangle,
		ShieldAlert,
		Trash2,
		Pencil,
		History,
		Save,
		X
	} from 'lucide-svelte';

	interface RiderApp {
		id: string;
		user_id: string;
		full_name: string;
		phone: string;
		city_id?: string;
		city?: { id: string; name: string };
		address?: string;
		postcode?: string;
		base_lat?: number;
		base_lng?: number;
		base_radius_m?: number;
		vehicle_type?: string;
		vehicle_number?: string;
		license_number?: string;
		license_expiry?: string;
		nid_number?: string;
		nid_front_url?: string;
		nid_back_url?: string;
		license_url?: string;
		vehicle_photo_url?: string;
		selfie_url?: string;
		status: string;
		rejection_reason?: string;
		correction_note?: string;
		reviewed_by?: string;
		reviewed_at?: string;
		created_at: string;
	}

	interface AuditLogItem {
		id: string;
		actor_name?: string;
		actor_role: string;
		action: string;
		changed_fields?: Record<string, { old?: unknown; new?: unknown }>;
		reason?: string;
		created_at: string;
	}

	let allApps = $state<RiderApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('pending_review');
	let initialFilterApplied = false;
	let searchQuery = $state('');
	let selectedApp = $state<RiderApp | null>(null);
	let reviewing = $state(false);
	let rejectReason = $state('');
	let nidVerified = $state(false);
	let detailTab = $state<'info' | 'docs' | 'history'>('info');
	let editingApp = $state(false);
	let savingEdit = $state(false);
	let editReason = $state('');
	let editForm = $state({
		full_name: '',
		phone: '',
		vehicle_type: 'motorcycle',
		vehicle_number: '',
		license_number: '',
		license_expiry: '',
		nid_number: '',
		address: '',
		postcode: '',
		base_lat: '',
		base_lng: '',
		base_radius_m: '4828'
	});
	let auditLogs = $state<AuditLogItem[]>([]);
	let loadingHistory = $state(false);

	function startAdminEdit(app: RiderApp) {
		editForm = {
			full_name: app.full_name || '',
			phone: app.phone || '',
			vehicle_type: app.vehicle_type || 'motorcycle',
			vehicle_number: app.vehicle_number || '',
			license_number: app.license_number || '',
			license_expiry: app.license_expiry ? app.license_expiry.slice(0, 10) : '',
			nid_number: app.nid_number || '',
			address: app.address || '',
			postcode: app.postcode || '',
			base_lat: app.base_lat != null ? String(app.base_lat) : '',
			base_lng: app.base_lng != null ? String(app.base_lng) : '',
			base_radius_m: app.base_radius_m ? String(app.base_radius_m) : '4828'
		};
		editReason = '';
		editingApp = true;
		detailTab = 'info';
	}

	async function saveAdminEdit(app: RiderApp) {
		if (savingEdit) return;
		savingEdit = true;
		try {
			const payload: Record<string, unknown> = {
				full_name: editForm.full_name,
				phone: editForm.phone,
				vehicle_type: editForm.vehicle_type,
				vehicle_number: editForm.vehicle_number,
				license_number: editForm.license_number,
				license_expiry: editForm.license_expiry,
				nid_number: editForm.nid_number,
				address: editForm.address.trim(),
				postcode: editForm.postcode.trim().toUpperCase(),
				edit_reason: editReason.trim()
			};
			const lat = parseFloat(editForm.base_lat);
			const lng = parseFloat(editForm.base_lng);
			if (Number.isFinite(lat) && Number.isFinite(lng)) {
				payload.base_lat = lat;
				payload.base_lng = lng;
			}
			const rad = parseInt(editForm.base_radius_m, 10);
			if (Number.isFinite(rad) && rad > 0) {
				payload.base_radius_m = rad;
			}
			const res = await api.patch<RiderApp>(`/logistics/onboarding/applications/${app.id}`, payload);
			if (res.success && res.data) {
				toast.success(t('ui_rider_application_updated'));
				selectedApp = res.data;
				editingApp = false;
				await loadApps();
				void loadHistory(app.id);
			} else {
				toast.error(res.message || t('failed_to_submit_review'));
			}
		} catch (err: unknown) {
			toast.error(err instanceof ApiError ? err.message : t('could_not_connect_to_server'));
		} finally {
			savingEdit = false;
		}
	}

	async function loadHistory(appId: string) {
		loadingHistory = true;
		try {
			const res = await api.get<AuditLogItem[]>(`/logistics/onboarding/applications/${appId}/history`);
			auditLogs = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			auditLogs = [];
		} finally {
			loadingHistory = false;
		}
	}

	let confirmDialog = $state<{
		open: boolean;
		type: 'approve' | 'reject' | 'archive' | null;
		app: RiderApp | null;
		title: string;
		message: string;
		confirmLabel: string;
		confirmClass: string;
	}>({
		open: false,
		type: null,
		app: null,
		title: '',
		message: '',
		confirmLabel: '',
		confirmClass: ''
	});

	let missingDocsModal = $state<{
		open: boolean;
		app: RiderApp | null;
		missing: string[];
		message: string;
		forceReason: string;
	}>({
		open: false,
		app: null,
		missing: [],
		message: '',
		forceReason: ''
	});

	function formatDocName(name: string): string {
		const map: Record<string, { en: string; bn: string }> = {
			nid_front: { en: 'NID Front', bn: '' },
			nid_back: { en: 'NID Back', bn: '' },
			license: { en: 'Driving License', bn: '' },
			vehicle_photo: { en: 'Vehicle Photo', bn: '' },
			selfie: { en: 'Selfie Photo', bn: '' }
		};
		const entry = map[name];
		if (!entry) return name;
		return i18n.isBangla ? entry.bn : entry.en;
	}


	async function loadApps() {
		loading = true;
		try {
			const res = await api.get<{ applications: RiderApp[]; total: number }>('/logistics/onboarding/applications');
			if (res.success && res.data && Array.isArray(res.data.applications)) {
				allApps = res.data.applications;
				if (!initialFilterApplied) {
					initialFilterApplied = true;
					const needsReview = allApps.some((a) => isUnreviewed(a.status));
					if (!needsReview && allApps.length > 0) {
						statusFilter = '';
					}
				}
				if (selectedApp) {
					selectedApp = allApps.find((a) => a.id === selectedApp?.id) || null;
				}
			} else {
				allApps = [];
				if (res.message) toast.error(res.message);
			}
		} catch (err: unknown) {
			if (err instanceof ApiError) {
				toast.error(err.message);
			} else {
				toast.error(t('failed_to_load_rider_applications'));
			}
		} finally {
			loading = false;
		}
	}

	async function reviewApp(
		app: RiderApp,
		action: 'approve' | 'reject' | 'request_changes',
		force = false,
		forceReason = ''
	) {
		if ((action === 'reject' || action === 'request_changes') && !rejectReason.trim()) {
			toast.error(t('please_enter_a_rejection_reason'));
			return;
		}
		if (action === 'approve' && force && !forceReason.trim()) {
			toast.error(t('reason_is_required_for_force_approval'));
			return;
		}

		reviewing = true;
		try {
			const res = await api.post('/logistics/onboarding/review', {
				application_id: app.id,
				action,
				reason: action === 'reject' || action === 'request_changes' ? rejectReason.trim() : (force ? forceReason.trim() : ''),
				force,
				nid_verified: nidVerified
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						force
							? (t('rider_forceapproved_and_activated_audited'))
							: (t('rider_application_approved_and_activated'))
					);
				} else if (action === 'request_changes') {
					toast.success(t('ui_correction_request_sent_to_applicant'));
				} else {
					toast.success(t('application_rejected'));
				}
				rejectReason = '';
				missingDocsModal.open = false;
				selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (t('failed_to_submit_review')));
			}
		} catch (err: unknown) {
			if (err instanceof ApiError) {
				if (err.code === 'documents_missing') {
					const missing = (err.extra?.missing as string[]) || [];
					missingDocsModal = {
						open: true,
						app,
						missing,
						message: err.message,
						forceReason: ''
					};
					toast.error(err.message);
				} else {
					toast.error(err.message);
				}
			} else {
				toast.error(t('could_not_connect_to_server'));
			}
		} finally {
			reviewing = false;
		}
	}

	function isUnreviewed(status: string) {
		return ['pending', 'under_review', 'documents_uploaded', 'changes_requested'].includes(status);
	}

	function promptApprove(app: RiderApp) {
		confirmDialog = {
			open: true,
			type: 'approve',
			app,
			title: t('confirm_rider_approval'),
			message: t('ui_will_be_activated_in_the_fleet', { p0: app.full_name }),
			confirmLabel: t('yes_approve'),
			confirmClass: 'bg-emerald-600 hover:bg-emerald-700 text-white'
		};
	}

	function promptReject(app: RiderApp) {
		if (!rejectReason.trim()) {
			toast.error(t('please_enter_a_rejection_reason'));
			return;
		}
		confirmDialog = {
			open: true,
			type: 'reject',
			app,
			title: t('confirm_application_rejection'),
			message: t('ui_reason', { p0: rejectReason.trim() }),
			confirmLabel: t('yes_reject'),
			confirmClass: 'bg-rose-600 hover:bg-rose-700 text-white'
		};
	}

	function promptArchive(app: RiderApp) {
		confirmDialog = {
			open: true,
			type: 'archive',
			app,
			title: t('warning_application_not_yet_reviewed'),
			message: t('ui_s_application_will_be_archived_without_rev', { p0: app.full_name }),
			confirmLabel: t('archive_anyway'),
			confirmClass: 'bg-amber-600 hover:bg-amber-700 text-white'
		};
	}

	async function handleConfirmAction() {
		if (!confirmDialog.open || !confirmDialog.app || !confirmDialog.type) return;
		const app = confirmDialog.app;
		const type = confirmDialog.type;

		if (type === 'approve') {
			confirmDialog.open = false;
			await reviewApp(app, 'approve');
		} else if (type === 'reject') {
			confirmDialog.open = false;
			await reviewApp(app, 'reject');
		} else if (type === 'archive') {
			confirmDialog.open = false;
			await executeArchive(app);
		}
	}

	async function executeArchive(app: RiderApp) {
		try {
			const res = await api.post('/admin/archive', {
				entity_type: 'rider_application',
				id: app.id,
				reason: t('archived_by_admin_without_review')
			});
			if (res.success) {
				toast.success(t('ui_archived_3', { p0: app.full_name }));
				if (selectedApp?.id === app.id) selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (t('failed_to_archive')));
			}
		} catch (err: unknown) {
			if (err instanceof ApiError) {
				toast.error(err.message);
			} else {
				toast.error(t('could_not_archive_application'));
			}
		}
	}

	function getVehicleIcon(type?: string) {
		const t = (type || '').toLowerCase();
		if (t.includes('car')) return Car;
		if (t.includes('van') || t.includes('truck')) return Truck;
		return Bike;
	}

	function getStatusBadge(status: string) {
		switch (status) {
			case 'approved':
				return { bg: 'bg-emerald-50 text-emerald-700 border-emerald-200', label: t('ref_tab_approved') };
			case 'under_review':
				return { bg: 'bg-violet-50 text-[#5B4DFF] border-violet-200', label: t('under_review') };
			case 'changes_requested':
				return { bg: 'bg-amber-100 text-amber-800 border-amber-300', label: t('ui_changes_requested') };
			case 'documents_uploaded':
				return { bg: 'bg-blue-50 text-blue-700 border-blue-200', label: t('docs_uploaded') };
			case 'rejected':
				return { bg: 'bg-rose-50 text-rose-700 border-rose-200', label: t('ref_tab_rejected') };
			default:
				return { bg: 'bg-amber-50 text-amber-700 border-amber-200', label: t('ref_tab_pending') };
		}
	}

	let pendingReviewCount = $derived(
		allApps.filter((a) => a.status === 'under_review' || a.status === 'documents_uploaded' || a.status === 'pending').length
	);
	let approvedCount = $derived(allApps.filter((a) => a.status === 'approved').length);
	let rejectedCount = $derived(allApps.filter((a) => a.status === 'rejected').length);

	let statusCounts = $derived.by(() => ({
		all: allApps.length,
		pending: allApps.filter((a) => a.status === 'pending').length,
		documents_uploaded: allApps.filter((a) => a.status === 'documents_uploaded').length,
		under_review: allApps.filter((a) => a.status === 'under_review').length,
		approved: allApps.filter((a) => a.status === 'approved').length,
		rejected: allApps.filter((a) => a.status === 'rejected').length
	}));

	let filteredApps = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return allApps.filter((a) => {
			if (statusFilter === 'pending_review') {
				if (!isUnreviewed(a.status)) return false;
			} else if (statusFilter && a.status !== statusFilter) {
				return false;
			}
			if (!q) return true;
			return (
				(a.full_name || '').toLowerCase().includes(q) ||
				(a.phone || '').toLowerCase().includes(q) ||
				(a.vehicle_number || '').toLowerCase().includes(q) ||
				(a.license_number || '').toLowerCase().includes(q) ||
				(a.nid_number || '').toLowerCase().includes(q)
			);
		});
	});

	let lightboxIndex = $state<number | null>(null);

	let riderDocs = $derived.by(() => {
		if (!selectedApp) return [];
		return [
			{ key: 'nid_front', label: t('nid_front'), url: selectedApp.nid_front_url, icon: CreditCard },
			{ key: 'nid_back', label: t('nid_back'), url: selectedApp.nid_back_url, icon: CreditCard },
			{ key: 'license', label: t('driving_license'), url: selectedApp.license_url, icon: FileCheck },
			{ key: 'vehicle_photo', label: t('vehicle_photo'), url: selectedApp.vehicle_photo_url, icon: Camera },
			{ key: 'selfie', label: t('verification_selfie'), url: selectedApp.selfie_url, icon: Camera }
		];
	});

	let riderUploadedDocs = $derived(
		riderDocs.filter((d) => Boolean(d.url && typeof d.url === 'string' && d.url.trim() !== ''))
	);

	let lightboxItems = $derived(
		riderUploadedDocs.map((d) => ({
			key: d.key,
			label: d.label,
			url: d.url as string
		}))
	);

	onMount(loadApps);
</script>

<svelte:head>
	<title>{t('rider_applications_approvals')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-violet-50 border border-violet-200/70 flex items-center justify-center text-[#5B4DFF]">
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
					{t('verify_kyc_documents_driving_licenses_vehicle_info')}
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

	<!-- Summary Metrics Grid (clickable filters) -->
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

		<!-- Status Pills -->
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
						class="px-1.5 py-0.2 rounded-full text-[10px] font-bold font-mono transition-colors {statusFilter === tab.id
							? 'bg-white/20 text-white'
							: 'bg-slate-200/80 text-slate-600'}"
					>
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Main Applications Table -->
	<div class="w-full bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
			{#if loading}
				<div class="p-16 text-center text-slate-400 text-xs">
					<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
					{t('loading_applications')}
				</div>
			{:else if filteredApps.length === 0}
				<div class="p-16 text-center space-y-2">
					<Bike class="w-10 h-10 text-slate-300 mx-auto" />
					<p class="text-sm font-semibold text-slate-700">
						{t('no_rider_applications_found')}
					</p>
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
							{#each filteredApps as app}
								{@const badge = getStatusBadge(app.status)}
								{@const Icon = getVehicleIcon(app.vehicle_type)}
								<Table.Row class="hover:bg-slate-50/80 transition-colors {selectedApp?.id === app.id ? 'bg-violet-50/60' : ''}">
									<Table.Cell class="py-3">
										<div class="flex items-center gap-2.5">
											<div class="w-8 h-8 rounded-full bg-slate-100 flex items-center justify-center text-slate-600 font-bold text-xs shrink-0">
												{app.full_name ? app.full_name.charAt(0).toUpperCase() : 'R'}
											</div>
											<div>
												<p class="text-xs font-bold text-slate-900 leading-tight">{app.full_name || 'N/A'}</p>
												<p class="text-[11px] font-mono text-slate-500 mt-0.5">{app.phone}</p>
											</div>
										</div>
									</Table.Cell>

									<Table.Cell>
										<div class="space-y-0.5">
											<div class="flex items-center gap-1.5 text-xs text-slate-800 font-semibold">
												<Icon class="w-3.5 h-3.5 text-slate-500" />
												<span class="capitalize">{app.vehicle_type || 'Vehicle'}</span>
											</div>
											<p class="text-[11px] text-slate-500 flex items-center gap-1">
												<MapPin class="w-3 h-3 text-slate-400" />
												{app.city?.name || 'Dhaka'}
											</p>
										</div>
									</Table.Cell>

									<Table.Cell>
										<Badge class="{badge.bg} text-[11px] font-semibold">
											{badge.label}
										</Badge>
									</Table.Cell>

									<Table.Cell class="text-xs text-slate-500 font-mono">
										{app.created_at ? new Date(app.created_at).toLocaleDateString() : '-'}
									</Table.Cell>

									<Table.Cell class="text-right">
										<Button
											variant="ghost"
											size="sm"
											onclick={() => { selectedApp = app; detailTab = 'info'; nidVerified = false; rejectReason = ''; }}
											title={t('review')}
											aria-label={(t('review_63')) + app.full_name}
											class="h-8 w-8 p-0 rounded-lg text-xs font-semibold text-[#5B4DFF] hover:bg-violet-50 hover:text-[#5B4DFF] cursor-pointer"
										>
											<Eye class="h-4 w-4" aria-hidden="true" />
										</Button>
										{#if isUnreviewed(app.status)}
											<button
												type="button"
												onclick={() => promptArchive(app)}
												title={t('archivedelete_with_warning')}
												aria-label={(t('delete_64')) + app.full_name}
												class="inline-flex items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-500 hover:border-amber-300 hover:bg-amber-50 hover:text-amber-600 h-8 w-8 cursor-pointer transition focus:outline-none ml-1 align-middle"
											>
												<Trash2 class="h-4 w-4" aria-hidden="true" />
											</button>
										{:else}
											<span class="ml-1 inline-block align-middle">
												<ArchiveAction
													entityType="rider_application"
													id={app.id}
													label={app.full_name}
													size="sm"
													iconOnly
													onDone={() => void loadApps()}
												/>
											</span>
										{/if}
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
	</div>

	<!-- Detail & Verification Full-Screen Centered Modal -->
	{#if selectedApp}
		{@const app = selectedApp}
		{@const badge = getStatusBadge(app.status)}
		{@const Icon = getVehicleIcon(app.vehicle_type)}
		<div
			class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-4 overflow-y-auto"
			onclick={(e) => {
				if (e.target === e.currentTarget) selectedApp = null;
			}}
			role="dialog"
			aria-modal="true"
			tabindex="-1"
		>
			<div
				class="bg-white rounded-2xl max-w-3xl w-full shadow-2xl border border-slate-200 flex flex-col max-h-[90vh] overflow-hidden my-auto animate-in fade-in zoom-in-95 duration-150"
				onclick={(e) => e.stopPropagation()}
			>
				<!-- Modal Header -->
				<div class="flex items-center justify-between gap-3 p-5 border-b border-slate-100 bg-white shrink-0">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-10 h-10 rounded-xl bg-violet-50 border border-violet-200/70 flex items-center justify-center text-[#5B4DFF] shrink-0 font-bold text-sm">
							{app.full_name ? app.full_name.charAt(0).toUpperCase() : 'R'}
						</div>
						<div class="min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<h3 class="text-base font-bold text-slate-900 truncate">{app.full_name}</h3>
								<Badge class="{badge.bg} text-[10px] font-bold shrink-0">{badge.label}</Badge>
							</div>
							<p class="text-xs font-mono text-slate-500 mt-0.5">{app.phone}</p>
						</div>
					</div>

					<div class="flex items-center gap-2 shrink-0">
						<Button
							variant="outline"
							size="sm"
							onclick={() => (editingApp ? (editingApp = false) : startAdminEdit(app))}
							class="h-8 px-2.5 rounded-xl text-xs font-semibold gap-1 border-slate-200 cursor-pointer"
						>
							<Pencil class="w-3.5 h-3.5" />
							<span>{editingApp ? (t('p4_cancel')) : (t('ui_edit_info'))}</span>
						</Button>
						{#if isUnreviewed(app.status)}
							<button
								type="button"
								onclick={() => promptArchive(app)}
								title={t('archivedelete_with_warning')}
								aria-label={(t('delete_65')) + app.full_name}
								class="inline-flex items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-500 hover:border-amber-300 hover:bg-amber-50 hover:text-amber-600 h-8 w-8 cursor-pointer transition focus:outline-none"
							>
								<Trash2 class="h-4 w-4" aria-hidden="true" />
							</button>
						{:else}
							<ArchiveAction
								entityType="rider_application"
								id={app.id}
								label={app.full_name}
								allowed={true}
								size="sm"
								iconOnly
								onDone={() => { selectedApp = null; void loadApps(); }}
							/>
						{/if}
						<button
							type="button"
							onclick={() => (selectedApp = null)}
							class="w-8 h-8 rounded-xl text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer transition"
							title={t('close')}
						>
							<X class="w-4 h-4" />
						</button>
					</div>
				</div>

				<!-- Modal Tabs Header -->
				<div class="flex items-center gap-2 px-6 pt-3 border-b border-slate-100 bg-slate-50/60 shrink-0">
					<button
						type="button"
						onclick={() => (detailTab = 'info')}
						class="px-4 py-2.5 text-xs font-bold rounded-t-xl transition-all cursor-pointer border-b-2 flex items-center gap-1.5 {detailTab === 'info'
							? 'border-[#5B4DFF] text-[#5B4DFF] bg-white shadow-xs'
							: 'border-transparent text-slate-500 hover:text-slate-800 hover:bg-slate-100/60'}"
					>
						<User class="w-3.5 h-3.5" />
						{t('applicant_info')}
					</button>

					<button
						type="button"
						onclick={() => (detailTab = 'docs')}
						class="px-4 py-2.5 text-xs font-bold rounded-t-xl transition-all cursor-pointer border-b-2 flex items-center gap-1.5 {detailTab === 'docs'
							? 'border-[#5B4DFF] text-[#5B4DFF] bg-white shadow-xs'
							: 'border-transparent text-slate-500 hover:text-slate-800 hover:bg-slate-100/60'}"
					>
						<FileCheck class="w-3.5 h-3.5" />
						{t('kyc_documents')}
						{#if riderUploadedDocs.length > 0}
							<span class="ml-1 px-1.5 py-0.5 rounded-full text-[10px] bg-violet-100 text-[#5B4DFF] font-bold">
								{riderUploadedDocs.length}/{riderDocs.length}
							</span>
						{/if}
					</button>

					<button
						type="button"
						onclick={() => { detailTab = 'history'; void loadHistory(app.id); }}
						class="px-4 py-2.5 text-xs font-bold rounded-t-xl transition-all cursor-pointer border-b-2 flex items-center gap-1.5 {detailTab === 'history'
							? 'border-[#5B4DFF] text-[#5B4DFF] bg-white shadow-xs'
							: 'border-transparent text-slate-500 hover:text-slate-800 hover:bg-slate-100/60'}"
					>
						<History class="w-3.5 h-3.5" />
						{t('ui_history')}
					</button>
				</div>

				<!-- Modal Body (Scrollable) -->
				<div class="flex-1 overflow-y-auto p-5 sm:p-6 space-y-4">
					{#if detailTab === 'info'}
						{#if editingApp}
							<!-- Admin Edit Form -->
							<div class="p-4 rounded-2xl border border-violet-200 bg-violet-50/30 space-y-4">
								<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 text-xs">
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('full_name')}</label>
										<Input bind:value={editForm.full_name} class="h-8.5 text-xs bg-white" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('phone_51')}</label>
										<Input bind:value={editForm.phone} class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('vehicle_type')}</label>
										<select bind:value={editForm.vehicle_type} class="w-full h-8.5 px-2.5 rounded-md border border-slate-200 bg-white text-xs">
											<option value="motorcycle">Motorcycle</option>
											<option value="bicycle">Bicycle</option>
											<option value="ev_bike">EV Bike</option>
											<option value="car">Car</option>
											<option value="ev_car">EV Car</option>
											<option value="van">Van</option>
											<option value="truck">Truck</option>
										</select>
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('vehicle_number')}</label>
										<Input bind:value={editForm.vehicle_number} class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('nid_number')}</label>
										<Input bind:value={editForm.nid_number} class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('license_no')}</label>
										<Input bind:value={editForm.license_number} class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('license_expiry')}</label>
										<Input type="date" bind:value={editForm.license_expiry} class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div class="sm:col-span-2">
										<label class="block text-[11px] font-bold text-slate-600 mb-1">Address</label>
										<Input bind:value={editForm.address} placeholder="e.g. 14 Richmond Road, Romford" class="h-8.5 text-xs bg-white" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">Postcode</label>
										<Input bind:value={editForm.postcode} placeholder="e.g. RM1 2DX" class="h-8.5 text-xs bg-white font-mono uppercase" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">Base Latitude</label>
										<Input bind:value={editForm.base_lat} placeholder="51.5725" class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">Base Longitude</label>
										<Input bind:value={editForm.base_lng} placeholder="0.1880" class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div>
										<label class="block text-[11px] font-bold text-slate-600 mb-1">Working Radius (m)</label>
										<Input type="number" bind:value={editForm.base_radius_m} placeholder="4828" class="h-8.5 text-xs bg-white font-mono" />
									</div>
									<div class="sm:col-span-3">
										<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('ui_edit_reason_optional')}</label>
										<Input bind:value={editReason} placeholder={t('ui_why_was_this_edited')} class="h-8.5 text-xs bg-white" />
									</div>
								</div>
								<div class="flex items-center justify-end gap-2 pt-2 border-t border-violet-200/70">
									<Button variant="outline" size="sm" onclick={() => (editingApp = false)} class="h-8 text-xs rounded-lg cursor-pointer">
										{t('p4_cancel')}
									</Button>
									<Button size="sm" disabled={savingEdit} onclick={() => saveAdminEdit(app)} class="h-8 text-xs rounded-lg bg-[#5B4DFF] hover:bg-[#4838F5] text-white gap-1.5 cursor-pointer">
										<Save class="w-3.5 h-3.5" />
										<span>{savingEdit ? (t('ui_saving')) : (t('ui_save_changes_2'))}</span>
									</Button>
								</div>
							</div>
						{:else}
							<!-- Tab 1: Applicant Info -->
						<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3.5 text-xs">
							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('full_name')}</span>
								<span class="font-bold text-slate-900 text-sm mt-0.5 block">{app.full_name || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('phone_51')}</span>
								<span class="font-bold text-slate-900 font-mono text-sm mt-0.5 block">{app.phone || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('vehicle_type')}</span>
								<span class="font-bold text-slate-800 capitalize flex items-center gap-1.5 mt-0.5">
									<Icon class="w-3.5 h-3.5 text-[#5B4DFF]" />
									{app.vehicle_type || '—'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('vehicle_number')}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.vehicle_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('nid_number')}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.nid_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('license_no')}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.license_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('license_expiry')}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">
									{app.license_expiry ? new Date(app.license_expiry).toLocaleDateString() : '—'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('service_city')}</span>
								<span class="font-bold text-slate-800 mt-0.5 flex items-center gap-1">
									<MapPin class="w-3.5 h-3.5 text-slate-400" />
									{app.city?.name || 'Dhaka'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{t('application_date')}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">
									{app.created_at ? new Date(app.created_at).toLocaleDateString() : '—'}
								</span>
							</div>
						</div>
						{/if}

						<!-- Rejection Reason if already rejected -->
						{#if app.rejection_reason}
							<div class="p-3.5 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-800">
								<span class="font-bold block mb-0.5">{t('rejection_reason_66')}</span>
								{app.rejection_reason}
							</div>
						{/if}
					{:else if detailTab === 'docs'}
						<!-- Tab 2: KYC Documents -->
						<div class="space-y-3">
							<div class="flex items-center justify-between">
								<h4 class="text-xs font-bold text-slate-800 uppercase tracking-wider flex items-center gap-1.5">
									<FileCheck class="w-3.5 h-3.5 text-[#5B4DFF]" />
									{t('kyc_verification_documents')}
								</h4>
								<span class="text-xs text-slate-500">
									{t('ui_uploaded', { p0: riderUploadedDocs.length })}
								</span>
							</div>

							<div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
								{#each riderDocs as doc}
									{#if doc.url}
										<div class="group relative rounded-xl border border-slate-200 bg-white overflow-hidden shadow-xs hover:border-[#5B4DFF] hover:shadow-md transition-all flex flex-col">
											<!-- Clickable Thumbnail Container -->
											<button
												type="button"
												onclick={() => {
													const idx = riderUploadedDocs.findIndex((u) => u.key === doc.key);
													if (idx !== -1) lightboxIndex = idx;
												}}
												class="relative w-full h-36 bg-slate-100 flex items-center justify-center overflow-hidden cursor-pointer focus:outline-none"
												title={t('click_to_inspect_in_lightbox')}
											>
												<img
													src={mediaUrl(doc.url)}
													alt={doc.label}
													class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
													loading="lazy"
													onerror={(e) => {
														(e.currentTarget as HTMLElement).style.display = 'none';
													}}
												/>
												<!-- Hover Overlay -->
												<div class="absolute inset-0 bg-slate-900/60 opacity-0 group-hover:opacity-100 transition-opacity flex flex-col items-center justify-center text-white gap-1 p-2 text-center backdrop-blur-xs">
													<div class="w-7 h-7 rounded-full bg-white/20 flex items-center justify-center">
														<Eye class="w-3.5 h-3.5 text-white" />
													</div>
													<span class="text-[10px] font-bold">{t('aigov_btn_inspect')}</span>
												</div>
											</button>

											<!-- Document Title & External Link -->
											<div class="p-2.5 flex items-center justify-between gap-1 border-t border-slate-100 bg-white">
												<span class="text-xs font-bold text-slate-800 truncate" title={doc.label}>{doc.label}</span>
												<a
													href={mediaUrl(doc.url)}
													target="_blank"
													rel="noopener noreferrer"
													class="text-slate-400 hover:text-[#5B4DFF] p-1 rounded-md hover:bg-slate-50 shrink-0"
													title={t('open_in_new_tab_60')}
												>
													<ExternalLink class="w-3.5 h-3.5" />
												</a>
											</div>
										</div>
									{:else}
										<div class="p-3.5 rounded-xl border border-dashed border-amber-200 bg-amber-50/50 flex flex-col justify-between gap-2 h-36">
											<div class="flex items-center gap-1.5 text-xs font-semibold text-slate-700">
												<doc.icon class="w-4 h-4 text-slate-400" />
												<span class="truncate">{doc.label}</span>
											</div>
											<span class="text-xs text-amber-600 font-semibold flex items-center gap-1">
												<AlertCircle class="w-3.5 h-3.5" />
												{t('missing')}
											</span>
										</div>
									{/if}
								{/each}
							</div>
						</div>
					{:else if detailTab === 'history'}
						{#if loadingHistory}
							<div class="py-12 text-center text-xs text-slate-400">{t('ui_loading_change_history')}</div>
						{:else if auditLogs.length === 0}
							<div class="py-12 text-center text-xs text-slate-400">{t('ui_no_edit_history_recorded_yet')}</div>
						{:else}
							<div class="space-y-3">
								{#each auditLogs as item}
									<div class="p-3.5 rounded-xl border border-slate-200/80 bg-slate-50/70 text-xs space-y-2">
										<div class="flex items-center justify-between gap-2">
											<div class="flex items-center gap-2">
												<Badge variant="outline" class="text-[10px] uppercase">{item.actor_role}</Badge>
												<span class="font-bold text-slate-800">{item.actor_name || item.actor_role}</span>
												<span class="text-slate-500">· {item.action}</span>
											</div>
											<span class="text-[10px] font-mono text-slate-400">{new Date(item.created_at).toLocaleString()}</span>
										</div>
										{#if item.reason}
											<p class="text-[11px] text-amber-800 bg-amber-50 px-2.5 py-1.5 rounded-lg border border-amber-200">{item.reason}</p>
										{/if}
										{#if item.changed_fields && Object.keys(item.changed_fields).length > 0}
											<div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 pt-1">
												{#each Object.entries(item.changed_fields) as [field, diff]}
													<div class="text-[11px] bg-white px-2.5 py-1.5 rounded-lg border border-slate-200/70">
														<span class="font-semibold text-slate-700">{field}:</span>
														<span class="text-rose-600 line-through mx-1">{diff.old || '—'}</span>
														<span>→</span>
														<span class="text-emerald-700 font-semibold ml-1">{diff.new || '—'}</span>
													</div>
												{/each}
											</div>
										{/if}
									</div>
								{/each}
							</div>
						{/if}
					{/if}
				</div>

				<!-- Modal Footer -->
				<div class="p-5 border-t border-slate-100 bg-slate-50/70 shrink-0 space-y-3">
					{#if app.status !== 'approved'}
						<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
							<!-- Explicit NID verification toggle -->
							<div class="flex items-center gap-2">
								<input
									id="modal-nid-verified-toggle"
									type="checkbox"
									bind:checked={nidVerified}
									class="w-4 h-4 text-emerald-600 rounded border-slate-300 focus:ring-emerald-500 cursor-pointer"
								/>
								<label for="modal-nid-verified-toggle" class="text-xs font-semibold text-slate-700 cursor-pointer select-none">
									{t('mark_nid_as_verified')}
								</label>
							</div>

							<!-- Reject reason input -->
							<div class="flex-1 max-w-sm">
								<Input
									id="modal-reject-reason"
									type="text"
									bind:value={rejectReason}
									placeholder={t('rejection_reason_if_rejecting')}
									class="h-8.5 text-xs rounded-xl bg-white"
								/>
							</div>
						</div>

						<div class="flex items-center justify-end gap-2.5 pt-1">
							<Button
								variant="outline"
								size="sm"
								onclick={() => (selectedApp = null)}
								class="h-9 px-4 rounded-xl border-slate-200 text-slate-700 hover:bg-slate-100 font-semibold text-xs cursor-pointer"
							>
								{t('close')}
							</Button>

							<Button
								variant="outline"
								size="sm"
								onclick={() => reviewApp(app, 'request_changes')}
								disabled={reviewing}
								class="h-9 px-4 rounded-xl border-amber-300 text-amber-700 hover:bg-amber-50 font-bold text-xs gap-1.5 cursor-pointer"
							>
								<AlertTriangle class="w-3.5 h-3.5" />
								{t('ui_request_changes')}
							</Button>

							<Button
								variant="outline"
								size="sm"
								onclick={() => promptReject(app)}
								disabled={reviewing}
								class="h-9 px-4 rounded-xl border-rose-200 text-rose-700 hover:bg-rose-50 font-bold text-xs gap-1.5 cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5" />
								{t('ref_btn_reject')}
							</Button>

							<Button
								size="sm"
								onclick={() => promptApprove(app)}
								disabled={reviewing}
								class="h-9 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs gap-1.5 cursor-pointer shadow-xs"
							>
								<CheckCircle2 class="w-3.5 h-3.5" />
								{t('approve_rider')}
							</Button>
						</div>
					{:else}
						<div class="flex items-center justify-between gap-3">
							<div class="flex items-center gap-2 text-xs text-emerald-800 bg-emerald-50 border border-emerald-200 px-3 py-1.5 rounded-xl">
								<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
								<span>
									{t('this_rider_has_been_approved_and_is_active_in_the')}
								</span>
							</div>

							<Button
								variant="outline"
								size="sm"
								onclick={() => (selectedApp = null)}
								class="h-9 px-4 rounded-xl border-slate-200 text-slate-700 hover:bg-slate-100 font-semibold text-xs cursor-pointer"
							>
								{t('close')}
							</Button>
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}

	<!-- Confirmation Dialog -->
	{#if confirmDialog.open && confirmDialog.app}
		<div
			class="fixed inset-0 z-[60] bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-100"
			role="dialog"
			aria-modal="true"
			tabindex="-1"
		>
			<div class="bg-white rounded-2xl max-w-sm w-full p-6 shadow-2xl border border-slate-200 space-y-4 animate-in zoom-in-95 duration-150">
				<div class="flex items-start gap-3">
					<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 {confirmDialog.type === 'approve'
						? 'bg-emerald-100 text-emerald-600'
						: confirmDialog.type === 'reject'
						? 'bg-rose-100 text-rose-600'
						: 'bg-amber-100 text-amber-600'}">
						{#if confirmDialog.type === 'approve'}
							<CheckCircle2 class="w-5 h-5" />
						{:else if confirmDialog.type === 'reject'}
							<XCircle class="w-5 h-5" />
						{:else}
							<AlertTriangle class="w-5 h-5" />
						{/if}
					</div>
					<div>
						<h3 class="text-sm font-bold text-slate-900 leading-snug">
							{confirmDialog.title}
						</h3>
						<p class="text-xs text-slate-500 mt-1 leading-relaxed">
							{confirmDialog.message}
						</p>
					</div>
				</div>

				<div class="flex items-center justify-end gap-2.5 pt-2">
					<Button
						variant="outline"
						size="sm"
						onclick={() => (confirmDialog.open = false)}
						class="rounded-xl border-slate-200 text-xs font-semibold cursor-pointer"
					>
						{t('cancel')}
					</Button>
					<Button
						size="sm"
						onclick={handleConfirmAction}
						class="rounded-xl text-xs font-bold cursor-pointer shadow-xs {confirmDialog.confirmClass}"
					>
						{confirmDialog.confirmLabel}
					</Button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Missing Documents & Force Approve Modal -->
	{#if missingDocsModal.open && missingDocsModal.app}
		<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
			<div class="bg-white rounded-2xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4">
				<div class="flex items-start gap-3">
					<div class="w-10 h-10 rounded-xl bg-amber-100 text-amber-600 flex items-center justify-center shrink-0">
						<AlertTriangle class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-sm font-bold text-slate-900">
							{t('mandatory_documents_missing')}
						</h3>
						<p class="text-xs text-slate-500 mt-1 leading-relaxed">
							{missingDocsModal.message}
						</p>
					</div>
				</div>

				<div class="p-3 bg-amber-50/70 border border-amber-200/80 rounded-xl space-y-2">
					<div class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">
						{t('missing_documents')}
					</div>
					<div class="flex flex-wrap gap-1.5">
						{#each missingDocsModal.missing as docKey}
							<Badge class="bg-amber-100 border-amber-300 text-amber-900 text-xs">
								{formatDocName(docKey)}
							</Badge>
						{/each}
					</div>
				</div>

				{#if auth.isSuperUser}
					<div class="p-4 bg-slate-50 border border-slate-200 rounded-xl space-y-3">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-900">
							<ShieldAlert class="w-4 h-4 text-violet-600" />
							<span>{t('force_approve_super_admin_only')}</span>
						</div>
						<p class="text-[11px] text-slate-500 leading-normal">
							{t('as_a_super_admin_you_may_override_missing_document')}
						</p>
						<Input
							type="text"
							bind:value={missingDocsModal.forceReason}
							placeholder={t('enter_justification_reason_required')}
							class="h-9 text-xs rounded-xl bg-white"
						/>
						<Button
							size="sm"
							disabled={reviewing || !missingDocsModal.forceReason.trim()}
							onclick={() => missingDocsModal.app && reviewApp(missingDocsModal.app, 'approve', true, missingDocsModal.forceReason)}
							class="w-full h-9 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-xs shadow-xs"
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
							{t('confirm_force_approval')}
						</Button>
					</div>
				{:else}
					<div class="p-3 bg-slate-100 rounded-xl text-[11px] text-slate-600 text-center">
						{t('only_a_super_admin_can_force_approve_applications')}
					</div>
				{/if}

				<div class="flex justify-end pt-2">
					<Button
						variant="outline"
						size="sm"
						onclick={() => (missingDocsModal.open = false)}
						class="rounded-xl border-slate-200 text-xs font-medium"
					>
						{t('close')}
					</Button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Interactive High-Res Lightbox Modal with Zoom & Rotate -->
	<ImageLightbox
		items={lightboxItems}
		index={lightboxIndex}
		onClose={() => (lightboxIndex = null)}
		onIndexChange={(i) => (lightboxIndex = i)}
	/>
</div>
