<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import ImageLightbox from '$lib/components/onboarding/ImageLightbox.svelte';
	import {
		Store,
		RefreshCw,
		Clock,
		CheckCircle2,
		XCircle,
		Eye,
		FileText,
		Building2,
		Search,
		User,
		Phone,
		Mail,
		ExternalLink,
		AlertTriangle,
		ShieldAlert,
		X,
		Landmark,
		Pencil,
		History,
		Save,
		KeyRound,
		MapPin,
		EyeOff
	} from 'lucide-svelte';

	interface MerchantApp {
		id: string;
		merchant_id?: string;
		user_id: string;
		applicant_name?: string;
		applicant_phone?: string;
		applicant_email?: string;
		business_name: string;
		business_type: string;
		store_phone?: string;
		full_address?: string;
		latitude?: number;
		longitude?: number;
		country?: string;
		trade_license?: string;
		tin_number?: string;
		nid_number?: string;
		bank_name?: string;
		bank_account?: string;
		bank_routing?: string;
		mfs_provider?: string;
		mfs_number?: string;
		documents?: string | Record<string, string>;
		metadata?: string | Record<string, unknown>;
		status: string;
		reviewer_name?: string;
		rejection_reason?: string;
		correction_note?: string;
		last_edited_at?: string;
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

	let allApps = $state<MerchantApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('pending_review');
	let initialFilterApplied = false;
	let searchQuery = $state('');
	let selectedApp = $state<MerchantApp | null>(null);
	let activeTab = $state<'info' | 'docs' | 'history'>('info');
	let failedDocImages = $state<Record<string, boolean>>({});
	let reviewing = $state(false);
	let rejectReason = $state('');
	let editingApp = $state(false);
	let savingEdit = $state(false);
	let editReason = $state('');
	let editForm = $state({
		business_name: '',
		business_type: 'restaurant',
		store_phone: '',
		full_address: '',
		trade_license: '',
		tin_number: '',
		nid_number: '',
		bank_name: '',
		bank_account: '',
		bank_routing: '',
		mfs_provider: '',
		mfs_number: ''
	});
	let auditLogs = $state<AuditLogItem[]>([]);
	let loadingHistory = $state(false);

	function startAdminEdit(app: MerchantApp) {
		editForm = {
			business_name: app.business_name || '',
			business_type: app.business_type || 'restaurant',
			store_phone: app.store_phone || '',
			full_address: app.full_address || '',
			trade_license: app.trade_license || '',
			tin_number: app.tin_number || '',
			nid_number: app.nid_number || '',
			bank_name: app.bank_name || '',
			bank_account: app.bank_account || '',
			bank_routing: app.bank_routing || '',
			mfs_provider: app.mfs_provider || '',
			mfs_number: app.mfs_number || ''
		};
		editReason = '';
		editingApp = true;
		activeTab = 'info';
	}

	async function saveAdminEdit(app: MerchantApp) {
		if (savingEdit) return;
		savingEdit = true;
		try {
			const res = await api.patch<MerchantApp>(`/admin/merchant-applications/${app.id}`, {
				...editForm,
				edit_reason: editReason.trim()
			});
			if (res.success && res.data) {
				toast.success(i18n.isBangla ? 'আবেদনের তথ্য আপডেট হয়েছে' : 'Application updated');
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
			const res = await api.get<AuditLogItem[]>(`/admin/merchant-applications/${appId}/history`);
			auditLogs = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			auditLogs = [];
		} finally {
			loadingHistory = false;
		}
	}

	let confirmDialog = $state<{
		open: boolean;
		type: 'approve' | 'reject' | 'under_review' | 'request_changes' | null;
		app: MerchantApp | null;
	}>({ open: false, type: null, app: null });

	let missingDocsModal = $state<{
		open: boolean;
		app: MerchantApp | null;
		missing: string[];
		message: string;
		forceReason: string;
	}>({ open: false, app: null, missing: [], message: '', forceReason: '' });

	// ── Reset Password Modal ──
	let resetPasswordModal = $state<{
		open: boolean;
		app: MerchantApp | null;
		newPassword: string;
		showPassword: boolean;
		submitting: boolean;
	}>({ open: false, app: null, newPassword: '', showPassword: false, submitting: false });

	function openResetPasswordModal(app: MerchantApp) {
		resetPasswordModal = {
			open: true,
			app,
			newPassword: '',
			showPassword: false,
			submitting: false
		};
	}

	async function submitResetPassword() {
		const app = resetPasswordModal.app;
		if (!app || resetPasswordModal.submitting) return;
		const pwd = resetPasswordModal.newPassword.trim();
		if (pwd.length < 6) {
			toast.error(
				i18n.isBangla
					? 'পাসওয়ার্ড কমপক্ষে ৬ অক্ষরের হতে হবে'
					: 'Password must be at least 6 characters'
			);
			return;
		}
		resetPasswordModal.submitting = true;
		try {
			const targetId = app.merchant_id || app.id;
			const res = await api.post(`/admin/merchants/${targetId}/reset-password`, {
				new_password: pwd
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `"${app.business_name}"-এর পাসওয়ার্ড রিসেট হয়েছে`
						: `Password reset for "${app.business_name}"`
				);
				resetPasswordModal.open = false;
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'পাসওয়ার্ড রিসেট করা যায়নি' : 'Failed to reset password')
				);
			}
		} catch (err: unknown) {
			toast.error(err instanceof ApiError ? err.message : t('could_not_connect_to_server'));
		} finally {
			resetPasswordModal.submitting = false;
		}
	}

	// ── Set Store Location Modal ──
	const LOCATION_PRESETS = [
		{
			key: 'london',
			labelEn: 'London, UK',
			labelBn: 'লন্ডন, যুক্তরাজ্য',
			lat: 51.5074,
			lng: -0.1278,
			country: 'GB',
			address: 'London, United Kingdom'
		},
		{
			key: 'dhaka',
			labelEn: 'Dhaka, BD',
			labelBn: 'ঢাকা, বাংলাদেশ',
			lat: 23.8103,
			lng: 90.4125,
			country: 'BD',
			address: 'Dhaka, Bangladesh'
		},
		{
			key: 'domar',
			labelEn: 'Domar, BD',
			labelBn: 'ডোমার, বাংলাদেশ',
			lat: 26.1227,
			lng: 88.7575,
			country: 'BD',
			address: 'Domar, Nilphamari, Bangladesh'
		},
		{
			key: 'newyork',
			labelEn: 'New York, US',
			labelBn: 'নিউ ইয়র্ক, যুক্তরাষ্ট্র',
			lat: 40.7128,
			lng: -74.006,
			country: 'US',
			address: 'New York, NY, USA'
		}
	] as const;

	let locationModal = $state<{
		open: boolean;
		app: MerchantApp | null;
		latitude: string;
		longitude: string;
		country: string;
		address: string;
		submitting: boolean;
	}>({
		open: false,
		app: null,
		latitude: '',
		longitude: '',
		country: 'BD',
		address: '',
		submitting: false
	});

	function openLocationModal(app: MerchantApp) {
		locationModal = {
			open: true,
			app,
			latitude: app.latitude !== undefined ? String(app.latitude) : '23.8103',
			longitude: app.longitude !== undefined ? String(app.longitude) : '90.4125',
			country: app.country || 'BD',
			address: app.full_address || '',
			submitting: false
		};
	}

	function applyLocationPreset(preset: (typeof LOCATION_PRESETS)[number]) {
		locationModal.latitude = String(preset.lat);
		locationModal.longitude = String(preset.lng);
		locationModal.country = preset.country;
		locationModal.address = preset.address;
	}

	async function submitLocationUpdate() {
		const app = locationModal.app;
		if (!app || locationModal.submitting) return;
		const lat = Number(locationModal.latitude);
		const lng = Number(locationModal.longitude);
		if (!Number.isFinite(lat) || lat < -90 || lat > 90 || !Number.isFinite(lng) || lng < -180 || lng > 180) {
			toast.error(
				i18n.isBangla
					? 'সঠিক অক্ষাংশ (Latitude) ও দ্রাঘিমাংশ (Longitude) দিন'
					: 'Please enter valid latitude (-90 to 90) and longitude (-180 to 180)'
			);
			return;
		}
		locationModal.submitting = true;
		try {
			const merchantId = app.merchant_id || app.id;
			const res = await api.put(`/admin/merchants/${merchantId}/location`, {
				latitude: lat,
				longitude: lng,
				country: locationModal.country,
				address: locationModal.address.trim()
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `"${app.business_name}"-এর লোকেশন আপডেট হয়েছে`
						: `Store location updated for "${app.business_name}"`
				);
				locationModal.open = false;
				await loadApps();
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'লোকেশন আপডেট করা যায়নি' : 'Failed to update location')
				);
			}
		} catch (err: unknown) {
			toast.error(err instanceof ApiError ? err.message : t('could_not_connect_to_server'));
		} finally {
			locationModal.submitting = false;
		}
	}

	function formatDocName(name: string): string {
		const map: Record<string, { en: string; bn: string }> = {
			trade_license: { en: 'Trade License', bn: 'ট্রেড লাইসেন্স' },
			nid_front: { en: 'NID Front', bn: 'NID সামনের দিক' },
			nid_back: { en: 'NID Back', bn: 'NID পেছনের দিক' },
			store_photo: { en: 'Store Photo', bn: 'দোকানের ছবি' },
			tin_cert: { en: 'TIN Certificate', bn: 'টিআইএন সার্টিফিকেট' },
			bank_cheque: { en: 'Bank Cheque Leaf', bn: 'ব্যাংক চেক পাতা' }
		};
		const entry = map[name];
		if (!entry) return name;
		return i18n.isBangla ? entry.bn : entry.en;
	}

	async function loadApps() {
		loading = true;
		try {
			const res = await api.get<MerchantApp[]>('/admin/merchant-applications');
			if (res.success && Array.isArray(res.data)) {
				allApps = res.data;
				if (!initialFilterApplied) {
					initialFilterApplied = true;
					const needsReview = allApps.some((a) =>
						['pending', 'documents_uploaded', 'under_review'].includes(a.status)
					);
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
				toast.error(t('failed_to_load_merchant_applications'));
			}
		} finally {
			loading = false;
		}
	}

	async function reviewApp(
		app: MerchantApp,
		action: 'approve' | 'reject' | 'under_review' | 'request_changes',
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
			const res = await api.post(`/admin/merchant-applications/${app.id}/review`, {
				action,
				reason: action === 'reject' || action === 'request_changes' ? rejectReason.trim() : force ? forceReason.trim() : '',
				force
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						force
							? (t('merchant_forceapproved_and_store_created_audited'))
							: (t('merchant_approved_and_store_created'))
					);
				} else if (action === 'under_review') {
					toast.success(t('application_marked_as_under_review'));
				} else if (action === 'request_changes') {
					toast.success(i18n.isBangla ? 'সংশোধনের অনুরোধ পাঠানো হয়েছে' : 'Correction request sent to applicant');
				} else {
					toast.success(t('application_rejected'));
				}
				rejectReason = '';
				missingDocsModal.open = false;
				confirmDialog.open = false;
				if (action !== 'under_review') selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (t('failed_to_submit_review')));
			}
		} catch (err: unknown) {
			if (err instanceof ApiError) {
				if (err.code === 'documents_missing') {
					const missing = (err.extra?.missing as string[]) || [];
					missingDocsModal = { open: true, app, missing, message: err.message, forceReason: '' };
					confirmDialog.open = false;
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

	function openConfirm(type: 'approve' | 'reject' | 'under_review' | 'request_changes', app: MerchantApp) {
		if ((type === 'reject' || type === 'request_changes') && !rejectReason.trim()) {
			toast.error(t('enter_rejection_reason_first'));
			return;
		}
		if (type === 'request_changes') {
			void reviewApp(app, 'request_changes');
			return;
		}
		confirmDialog = { open: true, type, app };
	}

	function handleConfirm() {
		if (!confirmDialog.app || !confirmDialog.type) return;
		reviewApp(confirmDialog.app, confirmDialog.type);
	}

	function parseDocuments(raw?: string | Record<string, string>): Array<{ key: string; url: string }> {
		if (!raw) return [];
		try {
			const obj = typeof raw === 'string' ? JSON.parse(raw) : raw;
			if (!obj || typeof obj !== 'object') return [];
			return Object.entries(obj)
				.filter(([, v]) => typeof v === 'string' && v.trim() !== '')
				.map(([k, v]) => ({ key: k, url: String(v) }));
		} catch {
			return [];
		}
	}

	const statusConfig: Record<string, { bg: string; en: string; bn: string }> = {
		pending: { bg: 'bg-amber-50 text-amber-700 border-amber-200', en: 'Pending', bn: 'পেন্ডিং' },
		documents_uploaded: { bg: 'bg-blue-50 text-blue-700 border-blue-200', en: 'Docs Uploaded', bn: 'ডকুমেন্ট আপলোড' },
		under_review: { bg: 'bg-violet-50 text-[#5B4DFF] border-violet-200', en: 'Under Review', bn: 'রিভিউতে' },
		changes_requested: { bg: 'bg-amber-100 text-amber-800 border-amber-300', en: 'Changes Requested', bn: 'সংশোধন প্রয়োজন' },
		approved: { bg: 'bg-emerald-50 text-emerald-700 border-emerald-200', en: 'Approved', bn: 'অনুমোদিত' },
		rejected: { bg: 'bg-rose-50 text-rose-700 border-rose-200', en: 'Rejected', bn: 'প্রত্যাখ্যাত' }
	};

	function getStatusLabel(status: string): string {
		const cfg = statusConfig[status];
		if (!cfg) return status;
		return i18n.isBangla ? cfg.bn : cfg.en;
	}

	function getStatusBg(status: string): string {
		return statusConfig[status]?.bg ?? 'bg-slate-100 text-slate-600 border-slate-200';
	}

	let pendingCount = $derived(
		allApps.filter((a) => ['pending', 'documents_uploaded', 'under_review', 'changes_requested'].includes(a.status)).length
	);
	let approvedCount = $derived(allApps.filter((a) => a.status === 'approved').length);
	let rejectedCount = $derived(allApps.filter((a) => a.status === 'rejected').length);

	let filteredApps = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return allApps.filter((a) => {
			if (statusFilter === 'pending_review') {
				if (!['pending', 'documents_uploaded', 'under_review', 'changes_requested'].includes(a.status)) return false;
			} else if (statusFilter && a.status !== statusFilter) {
				return false;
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

	let selectedDocs = $derived(selectedApp ? parseDocuments(selectedApp.documents) : []);
	let lightboxIndex = $state<number | null>(null);
	let lightboxItems = $derived(
		selectedDocs.map((d) => ({ key: d.key, label: formatDocName(d.key), url: d.url }))
	);

	const statusTabs = $derived([
		{ id: 'pending_review', label: t('ref_stat_pending'), count: pendingCount },
		{ id: 'under_review', label: t('under_review'), count: allApps.filter((a) => a.status === 'under_review').length },
		{ id: 'documents_uploaded', label: t('docs_uploaded'), count: allApps.filter((a) => a.status === 'documents_uploaded').length },
		{ id: 'pending', label: t('ref_tab_pending'), count: allApps.filter((a) => a.status === 'pending').length },
		{ id: 'approved', label: t('ref_tab_approved'), count: approvedCount },
		{ id: 'rejected', label: t('ref_tab_rejected'), count: rejectedCount },
		{ id: '', label: t('ref_tab_all'), count: allApps.length }
	]);

	onMount(loadApps);
</script>

<svelte:head>
	<title>{t('merchant_applications_kyb')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">

	<!-- ── Page Header ── -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-teal-50 border border-teal-200/70 flex items-center justify-center text-teal-600 shrink-0">
				<Building2 class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-xl font-bold text-slate-900 tracking-tight">
						{t('admin_nav_merchant_apps')}
					</h1>
					{#if pendingCount > 0}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[11px] font-bold">
							{formatNumber(pendingCount)} {t('ref_stat_pending')}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{t('review_merchant_kyb_applications_inspect_documents')}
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
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-teal-500' : ''}" />
			{t('refresh')}
		</Button>
	</div>

	<!-- ── Summary Cards (clickable filters) ── -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => (statusFilter = '')}
			class="text-left bg-white rounded-2xl p-4 border shadow-xs space-y-1 transition-all cursor-pointer hover:border-slate-300 {statusFilter === '' ? 'border-slate-400 ring-2 ring-slate-300/60' : 'border-slate-200/80'}"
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

	<!-- ── Search + Filter Toolbar ── -->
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
			{#each statusTabs as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id)}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold whitespace-nowrap transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-teal-600 text-white shadow-xs font-bold'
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

	<!-- ── Applications Table ── -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		{#if loading}
			<div class="p-16 text-center text-slate-400 text-xs">
				<RefreshCw class="w-6 h-6 animate-spin mx-auto mb-2 text-teal-500" />
				{t('loading_applications')}
			</div>
		{:else if filteredApps.length === 0}
			<div class="p-16 text-center space-y-2">
				<Building2 class="w-10 h-10 text-slate-300 mx-auto" />
				<p class="text-sm font-semibold text-slate-700">
					{t('no_merchant_applications_found')}
				</p>
				<p class="text-xs text-slate-400">
					{searchQuery || statusFilter
						? (t('try_clearing_search_or_filters'))
						: (t('new_merchant_applications_will_appear_here'))}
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
						{#each filteredApps as app}
							{@const docCount = parseDocuments(app.documents).length}
							<Table.Row class="hover:bg-slate-50/80 transition-colors {selectedApp?.id === app.id ? 'bg-teal-50/40' : ''}">
								<Table.Cell class="py-3">
									<div class="flex items-center gap-2.5">
										<div class="w-8 h-8 rounded-full bg-teal-50 border border-teal-100 flex items-center justify-center text-teal-700 font-bold text-xs shrink-0">
											{app.business_name ? app.business_name.charAt(0).toUpperCase() : 'M'}
										</div>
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
								<Table.Cell class="text-right">
									<div class="inline-flex items-center gap-1 justify-end">
										<Button
											variant="ghost"
											size="sm"
											onclick={() => { selectedApp = app; rejectReason = ''; activeTab = 'info'; lightboxIndex = null; }}
											title={t('review')}
											aria-label={(t('review_59')) + app.business_name}
											class="h-8 w-8 p-0 rounded-lg text-teal-600 hover:bg-teal-50 hover:text-teal-700 cursor-pointer"
										>
											<Eye class="h-4 w-4" aria-hidden="true" />
										</Button>
										<Button
											variant="ghost"
											size="sm"
											onclick={() => openLocationModal(app)}
											title={i18n.isBangla ? 'লোকেশন সেট করুন' : 'Set Location'}
											aria-label={(i18n.isBangla ? 'লোকেশন সেট করুন: ' : 'Set Location: ') + app.business_name}
											class="h-8 w-8 p-0 rounded-lg text-sky-600 hover:bg-sky-50 hover:text-sky-700 cursor-pointer"
										>
											<MapPin class="h-4 w-4" aria-hidden="true" />
										</Button>
										<Button
											variant="ghost"
											size="sm"
											onclick={() => openResetPasswordModal(app)}
											title={i18n.isBangla ? 'পাসওয়ার্ড রিসেট' : 'Reset Password'}
											aria-label={(i18n.isBangla ? 'পাসওয়ার্ড রিসেট: ' : 'Reset Password: ') + app.business_name}
											class="h-8 w-8 p-0 rounded-lg text-amber-600 hover:bg-amber-50 hover:text-amber-700 cursor-pointer"
										>
											<KeyRound class="h-4 w-4" aria-hidden="true" />
										</Button>
										<ArchiveAction
											entityType="merchant_application"
											id={app.id}
											label={app.business_name}
											size="sm"
											iconOnly
											onDone={() => void loadApps()}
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

<!-- ══════════════════════════════════════════
     DETAILS MODAL
══════════════════════════════════════════ -->
{#if selectedApp}
	{@const app = selectedApp}
	<div
		class="fixed inset-0 z-40 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-label={t('merchant_application_review')}
	>
		<div class="bg-white rounded-2xl w-full max-w-4xl max-h-[90vh] flex flex-col shadow-2xl border border-slate-200 overflow-hidden">

			<!-- Modal Header -->
			<div class="flex items-start justify-between gap-3 p-5 border-b border-slate-100 shrink-0">
				<div class="flex items-center gap-3 min-w-0">
					<div class="w-10 h-10 rounded-xl bg-teal-50 border border-teal-100 flex items-center justify-center text-teal-700 font-black text-base shrink-0">
						{app.business_name.charAt(0).toUpperCase()}
					</div>
					<div class="min-w-0">
						<div class="flex items-center gap-2 flex-wrap">
							<h2 class="text-base font-bold text-slate-900 truncate">{app.business_name}</h2>
							<Badge class="{getStatusBg(app.status)} text-[10px] font-bold">{getStatusLabel(app.status)}</Badge>
						</div>
						<div class="flex items-center gap-3 mt-0.5 text-[11px] text-slate-500 flex-wrap">
							{#if app.applicant_name}
								<span class="flex items-center gap-1"><User class="w-3 h-3" />{app.applicant_name}</span>
							{/if}
							{#if app.applicant_phone}
								<span class="flex items-center gap-1 font-mono"><Phone class="w-3 h-3" />{app.applicant_phone}</span>
							{/if}
							{#if app.applicant_email}
								<span class="flex items-center gap-1 font-mono"><Mail class="w-3 h-3" />{app.applicant_email}</span>
							{/if}
						</div>
					</div>
				</div>
				<div class="flex items-center gap-1.5 shrink-0 flex-wrap justify-end">
					<Button
						variant="outline"
						size="sm"
						onclick={() => openLocationModal(app)}
						class="h-8 px-2.5 rounded-lg text-xs font-semibold gap-1 border-sky-200 text-sky-700 hover:bg-sky-50 cursor-pointer"
					>
						<MapPin class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'লোকেশন' : 'Set Location'}</span>
					</Button>
					<Button
						variant="outline"
						size="sm"
						onclick={() => openResetPasswordModal(app)}
						class="h-8 px-2.5 rounded-lg text-xs font-semibold gap-1 border-amber-200 text-amber-700 hover:bg-amber-50 cursor-pointer"
					>
						<KeyRound class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'পাসওয়ার্ড রিসেট' : 'Reset Password'}</span>
					</Button>
					<Button
						variant="outline"
						size="sm"
						onclick={() => (editingApp ? (editingApp = false) : startAdminEdit(app))}
						class="h-8 px-2.5 rounded-lg text-xs font-semibold gap-1 border-slate-200 cursor-pointer"
					>
						<Pencil class="w-3.5 h-3.5" />
						<span>{editingApp ? (i18n.isBangla ? 'বাতিল' : 'Cancel') : (i18n.isBangla ? 'এডিট' : 'Edit Info')}</span>
					</Button>
					<ArchiveAction
						entityType="merchant_application"
						id={app.id}
						label={app.business_name}
						size="sm"
						iconOnly
						onDone={() => { selectedApp = null; editingApp = false; void loadApps(); }}
					/>
					<button
						type="button"
						onclick={() => { selectedApp = null; editingApp = false; }}
						class="w-8 h-8 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer transition-colors"
						aria-label="Close"
					>
						<X class="w-4 h-4" />
					</button>
				</div>
			</div>

			<!-- Tab Bar -->
			<div class="flex items-center gap-0 px-5 pt-3 shrink-0 border-b border-slate-100">
				{#each [
					{ id: 'info' as const, label: t('business_info'), icon: Building2 },
					{ id: 'docs' as const, label: t('kyb_documents'), icon: FileText },
					{ id: 'history' as const, label: i18n.isBangla ? 'ইতিহাস' : 'History', icon: History }
				] as tab}
					{@const TabIcon = tab.icon}
					<button
						type="button"
						onclick={() => {
							activeTab = tab.id;
							if (tab.id === 'history') void loadHistory(app.id);
						}}
						class="flex items-center gap-1.5 px-4 py-2.5 text-xs font-semibold border-b-2 transition-all cursor-pointer -mb-px {activeTab === tab.id
							? 'border-teal-600 text-teal-700'
							: 'border-transparent text-slate-500 hover:text-slate-700'}"
					>
						<TabIcon class="w-3.5 h-3.5" />
						{tab.label}
						{#if tab.id === 'docs' && selectedDocs.length > 0}
							<span class="ml-1 px-1.5 py-0.5 rounded-full bg-teal-100 text-teal-700 text-[10px] font-bold leading-none">
								{selectedDocs.length}
							</span>
						{/if}
					</button>
				{/each}
			</div>

			<!-- Tab Content (scrollable) -->
			<div class="flex-1 overflow-y-auto p-5 space-y-4">

				{#if activeTab === 'info'}
					{#if editingApp}
						<!-- ── Admin Edit Form ── -->
						<div class="p-4 rounded-2xl border border-teal-200 bg-teal-50/30 space-y-4">
							<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 text-xs">
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{i18n.isBangla ? 'ব্যবসার নাম' : 'Business Name'}</label>
									<Input bind:value={editForm.business_name} class="h-8.5 text-xs bg-white" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('admin_col_type')}</label>
									<select bind:value={editForm.business_type} class="w-full h-8.5 px-2.5 rounded-md border border-slate-200 bg-white text-xs">
										<option value="restaurant">Restaurant</option>
										<option value="grocery">Grocery</option>
										<option value="grocery_mart">Grocery / Turbo Mart</option>
										<option value="pharmacy">Pharmacy</option>
										<option value="fashion">Fashion</option>
										<option value="electronics">Electronics</option>
										<option value="retail">Retail</option>
										<option value="cloud_kitchen">Cloud Kitchen</option>
									</select>
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{i18n.isBangla ? 'স্টোর ফোন' : 'Store Phone'}</label>
									<Input bind:value={editForm.store_phone} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div class="sm:col-span-2 lg:col-span-3">
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{i18n.isBangla ? 'ঠিকানা' : 'Full Address'}</label>
									<Input bind:value={editForm.full_address} class="h-8.5 text-xs bg-white" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('trade_license')}</label>
									<Input bind:value={editForm.trade_license} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">TIN</label>
									<Input bind:value={editForm.tin_number} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">NID</label>
									<Input bind:value={editForm.nid_number} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('bank')}</label>
									<Input bind:value={editForm.bank_name} class="h-8.5 text-xs bg-white" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('account')}</label>
									<Input bind:value={editForm.bank_account} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{t('routing')}</label>
									<Input bind:value={editForm.bank_routing} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">MFS Provider</label>
									<Input bind:value={editForm.mfs_provider} class="h-8.5 text-xs bg-white" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">MFS Number</label>
									<Input bind:value={editForm.mfs_number} class="h-8.5 text-xs bg-white font-mono" />
								</div>
								<div>
									<label class="block text-[11px] font-bold text-slate-600 mb-1">{i18n.isBangla ? 'এডিটের কারণ (ঐচ্ছিক)' : 'Edit Reason (optional)'}</label>
									<Input bind:value={editReason} placeholder={i18n.isBangla ? 'কেন পরিবর্তন করা হলো...' : 'Why was this edited...'} class="h-8.5 text-xs bg-white" />
								</div>
							</div>
							<div class="flex items-center justify-end gap-2 pt-2 border-t border-teal-200/70">
								<Button variant="outline" size="sm" onclick={() => (editingApp = false)} class="h-8 text-xs rounded-lg cursor-pointer">
									{i18n.isBangla ? 'বাতিল' : 'Cancel'}
								</Button>
								<Button size="sm" disabled={savingEdit} onclick={() => saveAdminEdit(app)} class="h-8 text-xs rounded-lg bg-teal-600 hover:bg-teal-700 text-white gap-1.5 cursor-pointer">
									<Save class="w-3.5 h-3.5" />
									<span>{savingEdit ? (i18n.isBangla ? 'সেভ হচ্ছে...' : 'Saving...') : (i18n.isBangla ? 'সেভ করুন' : 'Save Changes')}</span>
								</Button>
							</div>
						</div>
					{:else}
						<!-- ── Business Info Tab ── -->
					<div class="grid grid-cols-1 md:grid-cols-3 gap-4">

						<div class="p-4 rounded-2xl bg-slate-50/80 border border-slate-200/60 space-y-3">
							<div class="flex items-center gap-2 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<Building2 class="w-3.5 h-3.5 text-teal-500" />
								{t('business_tax_info')}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('admin_col_type')}</span>
									<span class="font-semibold text-slate-900 capitalize text-right">{app.business_type}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('trade_license')}</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.trade_license || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">TIN</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.tin_number || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">NID</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.nid_number || '—'}</span>
								</div>
								{#if app.metadata}
									{@const metaObj = typeof app.metadata === 'string' ? (() => { try { return JSON.parse(app.metadata); } catch { return {}; } })() : app.metadata}
									{#each Object.entries(metaObj || {}) as [mKey, mVal]}
										{#if mVal !== null && mVal !== undefined && mVal !== '' && !(Array.isArray(mVal) && mVal.length === 0)}
											<div class="flex justify-between gap-2">
												<span class="text-slate-500 shrink-0 capitalize">{mKey.replace(/_/g, ' ')}</span>
												<span class="font-semibold text-slate-900 text-right">{Array.isArray(mVal) ? mVal.join(', ') : String(mVal)}</span>
											</div>
										{/if}
									{/each}
								{/if}
							</div>
						</div>

						<div class="p-4 rounded-2xl bg-slate-50/80 border border-slate-200/60 space-y-3">
							<div class="flex items-center gap-2 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<Landmark class="w-3.5 h-3.5 text-teal-500" />
								{t('bank_mfs_payout')}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('bank')}</span>
									<span class="font-semibold text-slate-900 text-right">{app.bank_name || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('account')}</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.bank_account || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('routing')}</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.bank_routing || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">MFS</span>
									<span class="font-mono font-semibold text-slate-900 text-right">
										{app.mfs_provider || '—'}{app.mfs_number ? ` · ${app.mfs_number}` : ''}
									</span>
								</div>
							</div>
						</div>

						<div class="p-4 rounded-2xl bg-slate-50/80 border border-slate-200/60 space-y-3">
							<div class="flex items-center gap-2 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<User class="w-3.5 h-3.5 text-teal-500" />
								{t('applicant_timeline')}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('name_47')}</span>
									<span class="font-semibold text-slate-900 text-right">{app.applicant_name || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('phone_51')}</span>
									<span class="font-mono text-slate-900 text-right">{app.applicant_phone || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('admin_col_email')}</span>
									<span class="font-mono text-slate-700 text-[10px] text-right break-all">{app.applicant_email || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{t('applied')}</span>
									<span class="text-slate-700 text-right">{new Date(app.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}</span>
								</div>
							</div>
						</div>
					</div>
					{/if}

					{#if app.rejection_reason}
						<div class="p-3.5 bg-rose-50 border border-rose-200/70 rounded-xl text-xs flex items-start gap-2">
							<XCircle class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
							<div>
								<span class="font-bold text-rose-800">{t('rejection_reason')}</span>
								<span class="text-rose-700">{app.rejection_reason}</span>
							</div>
						</div>
					{/if}

					{#if app.status === 'approved'}
						<div class="p-3.5 bg-emerald-50 border border-emerald-200 rounded-xl text-xs flex items-center gap-2">
							<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
							<span class="text-emerald-800 font-semibold">
								{t('this_merchant_is_approved_and_their_store_is_live')}
							</span>
						</div>
					{/if}

				{:else if activeTab === 'docs'}
					<!-- ── KYB Documents Tab ── -->
					{#if selectedDocs.length === 0}
						<div class="p-12 text-center rounded-2xl bg-slate-50 border border-dashed border-slate-200">
							<FileText class="w-10 h-10 text-slate-300 mx-auto mb-2" />
							<p class="text-sm font-semibold text-slate-600">{t('no_documents_uploaded_yet')}</p>
							<p class="text-xs text-slate-400 mt-1">{t('the_merchant_has_not_submitted_any_documents_yet')}</p>
						</div>
					{:else}
						<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
							{#each selectedDocs as doc, idx}
								<div class="group relative rounded-xl border border-slate-200 bg-white overflow-hidden shadow-xs hover:border-teal-400 hover:shadow-md transition-all flex flex-col">
									<button
										type="button"
										onclick={() => (lightboxIndex = idx)}
										class="relative w-full h-32 bg-slate-100 flex items-center justify-center overflow-hidden cursor-pointer focus:outline-none"
										title={t('click_to_inspect')}
									>
										{#if failedDocImages[doc.url]}
											<div class="flex flex-col items-center justify-center gap-1 text-slate-400 px-2 text-center">
												<FileText class="w-6 h-6 text-slate-300" />
												<span class="text-[10px] font-medium">{i18n.isBangla ? 'প্রিভিউ পাওয়া যায়নি' : 'Preview unavailable'}</span>
											</div>
										{:else}
											<img
												src={mediaUrl(doc.url)}
												alt={formatDocName(doc.key)}
												class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
												loading="lazy"
												onerror={() => { failedDocImages[doc.url] = true; }}
											/>
										{/if}
										<div class="absolute inset-0 bg-slate-900/60 opacity-0 group-hover:opacity-100 transition-opacity flex flex-col items-center justify-center text-white gap-1.5 backdrop-blur-xs">
											<div class="w-8 h-8 rounded-full bg-white/20 flex items-center justify-center">
												<Eye class="w-4 h-4" />
											</div>
											<span class="text-[11px] font-bold">{t('aigov_btn_inspect')}</span>
										</div>
									</button>
									<div class="p-2.5 flex items-center justify-between gap-1 border-t border-slate-100">
										<p class="text-[11px] font-bold text-slate-800 truncate">{formatDocName(doc.key)}</p>
										<a
											href={mediaUrl(doc.url)}
											target="_blank"
											rel="noopener noreferrer"
											class="text-slate-400 hover:text-teal-600 p-1 rounded-md hover:bg-slate-50 shrink-0 transition-colors"
											title={t('open_in_new_tab_60')}
										>
											<ExternalLink class="w-3.5 h-3.5" />
										</a>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				{:else if activeTab === 'history'}
					{#if loadingHistory}
						<div class="py-12 text-center text-xs text-slate-400">{i18n.isBangla ? 'ইতিহাস লোড হচ্ছে...' : 'Loading change history...'}</div>
					{:else if auditLogs.length === 0}
						<div class="py-12 text-center text-xs text-slate-400">{i18n.isBangla ? 'এখনো কোনো পরিবর্তনের রেকর্ড নেই' : 'No edit history recorded yet.'}</div>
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
			{#if app.status !== 'approved' && app.status !== 'rejected'}
				<div class="shrink-0 border-t border-slate-100 bg-slate-50/50 p-4 space-y-3">
					<Input
						bind:value={rejectReason}
						placeholder={i18n.isBangla ? 'বাতিল বা সংশোধনের কারণ লিখুন...' : 'Enter reason / correction note...'}
						class="w-full h-9 text-xs rounded-xl border-slate-200/80"
					/>
					<div class="flex flex-wrap items-center gap-2">
						{#if app.status !== 'under_review'}
							<Button
								size="sm"
								variant="outline"
								disabled={reviewing}
								onclick={() => openConfirm('under_review', app)}
								class="rounded-xl border-violet-200 text-[#5B4DFF] hover:bg-violet-50 text-xs font-semibold h-9 gap-1.5 cursor-pointer"
							>
								<Clock class="w-3.5 h-3.5" />
								{t('mark_under_review')}
							</Button>
						{/if}
						<Button
							size="sm"
							variant="outline"
							disabled={reviewing}
							onclick={() => openConfirm('request_changes', app)}
							class="rounded-xl border-amber-300 text-amber-700 hover:bg-amber-50 text-xs font-semibold h-9 gap-1.5 cursor-pointer"
						>
							<AlertTriangle class="w-3.5 h-3.5" />
							{i18n.isBangla ? 'সংশোধন চান' : 'Request Changes'}
						</Button>
						<Button
							size="sm"
							disabled={reviewing}
							onclick={() => openConfirm('approve', app)}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold h-9 gap-1.5 cursor-pointer shadow-xs"
						>
							<CheckCircle2 class="w-3.5 h-3.5" />
							{t('approve_create_store')}
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={reviewing}
							onclick={() => openConfirm('reject', app)}
							class="rounded-xl text-rose-600 border-rose-200 hover:bg-rose-50 text-xs font-bold h-9 gap-1.5 cursor-pointer"
						>
							<XCircle class="w-3.5 h-3.5" />
							{t('ref_btn_reject')}
						</Button>
						<Button
							variant="outline"
							size="sm"
							onclick={() => (selectedApp = null)}
							class="ml-auto rounded-xl border-slate-200 text-xs text-slate-600 font-medium h-9 cursor-pointer"
						>
							{t('close')}
						</Button>
					</div>
				</div>
			{:else}
				<div class="shrink-0 border-t border-slate-100 p-4 flex justify-end">
					<Button
						variant="outline"
						size="sm"
						onclick={() => (selectedApp = null)}
						class="rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
					>
						{t('close')}
					</Button>
				</div>
			{/if}

		</div>
	</div>
{/if}

<!-- ══════════════════════════════════════════
     CONFIRMATION DIALOG
══════════════════════════════════════════ -->
{#if confirmDialog.open && confirmDialog.app && confirmDialog.type}
	{@const cApp = confirmDialog.app}
	{@const cType = confirmDialog.type}
	<div class="fixed inset-0 z-50 bg-slate-900/70 backdrop-blur-sm flex items-center justify-center p-4">
		<div class="bg-white rounded-2xl max-w-sm w-full p-6 shadow-2xl border border-slate-200 space-y-4">
			<div class="flex items-start gap-3">
				<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0
					{cType === 'approve' ? 'bg-emerald-100 text-emerald-600' : ''}
					{cType === 'reject' ? 'bg-rose-100 text-rose-600' : ''}
					{cType === 'under_review' ? 'bg-violet-100 text-[#5B4DFF]' : ''}
				">
					{#if cType === 'approve'}
						<CheckCircle2 class="w-5 h-5" />
					{:else if cType === 'reject'}
						<XCircle class="w-5 h-5" />
					{:else}
						<Clock class="w-5 h-5" />
					{/if}
				</div>
				<div>
					<h3 class="text-sm font-bold text-slate-900">
						{#if cType === 'approve'}
							{t('confirm_approval_store_creation')}
						{:else if cType === 'reject'}
							{t('confirm_rejection')}
						{:else}
							{t('mark_as_under_review')}
						{/if}
					</h3>
					<p class="text-xs text-slate-500 mt-1 leading-relaxed">
						{#if cType === 'approve'}
							{i18n.isBangla
								? `"${cApp.business_name}"-এর জন্য একটি নতুন স্টোর তৈরি হবে এবং মার্চেন্ট সক্রিয় হবে।`
								: `A new store will be created for "${cApp.business_name}" and the merchant will be activated.`}
						{:else if cType === 'reject'}
							<span class="text-slate-700 font-medium">{t('reason')}</span>
							{' '}{rejectReason}
						{:else}
							{i18n.isBangla
								? `"${cApp.business_name}"-এর আবেদনটি "রিভিউতে" হিসেবে চিহ্নিত হবে।`
								: `"${cApp.business_name}"'s application will be marked as "Under Review".`}
						{/if}
					</p>
				</div>
			</div>
			<div class="flex items-center gap-2 pt-1">
				<Button
					disabled={reviewing}
					onclick={handleConfirm}
					class="flex-1 h-9 rounded-xl text-xs font-bold cursor-pointer gap-1.5
						{cType === 'approve' ? 'bg-emerald-600 hover:bg-emerald-700 text-white' : ''}
						{cType === 'reject' ? 'bg-rose-600 hover:bg-rose-700 text-white' : ''}
						{cType === 'under_review' ? 'bg-[#5B4DFF] hover:bg-indigo-700 text-white' : ''}
					"
				>
					{#if reviewing}
						<RefreshCw class="w-3.5 h-3.5 animate-spin" />
					{/if}
					{#if cType === 'approve'}
						{t('yes_approve')}
					{:else if cType === 'reject'}
						{t('yes_reject')}
					{:else}
						{t('yes_mark_under_review')}
					{/if}
				</Button>
				<Button
					variant="outline"
					size="sm"
					disabled={reviewing}
					onclick={() => (confirmDialog.open = false)}
					class="flex-1 h-9 rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
				>
					{t('cancel')}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- ══════════════════════════════════════════
     MISSING DOCUMENTS / FORCE APPROVE MODAL
══════════════════════════════════════════ -->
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
					<p class="text-xs text-slate-500 mt-1 leading-relaxed">{missingDocsModal.message}</p>
				</div>
			</div>

			<div class="p-3 bg-amber-50/70 border border-amber-200/80 rounded-xl space-y-2">
				<div class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">
					{t('missing_documents')}
				</div>
				<div class="flex flex-wrap gap-1.5">
					{#each missingDocsModal.missing as docKey}
						<Badge class="bg-amber-100 border-amber-300 text-amber-900 text-xs">{formatDocName(docKey)}</Badge>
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
						{t('you_may_override_missing_documents_this_action_wil')}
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
						class="w-full h-9 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-xs shadow-xs cursor-pointer"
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

			<div class="flex justify-end pt-1">
				<Button
					variant="outline"
					size="sm"
					onclick={() => (missingDocsModal.open = false)}
					class="rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
				>
					{t('close')}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- ══════════════════════════════════════════
     RESET PASSWORD MODAL
══════════════════════════════════════════ -->
{#if resetPasswordModal.open && resetPasswordModal.app}
	{@const rApp = resetPasswordModal.app}
	<div
		class="fixed inset-0 z-50 bg-slate-900/70 backdrop-blur-sm flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-label={i18n.isBangla ? 'মার্চেন্ট পাসওয়ার্ড রিসেট' : 'Reset Merchant Password'}
	>
		<div class="bg-white rounded-2xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4">
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-start gap-3">
					<div class="w-10 h-10 rounded-xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0">
						<KeyRound class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-sm font-bold text-slate-900">
							{i18n.isBangla ? 'মার্চেন্ট পাসওয়ার্ড রিসেট করুন' : 'Reset Merchant Password'}
						</h3>
						<p class="text-xs text-slate-500 mt-0.5">
							{rApp.business_name}
							{#if rApp.applicant_phone}
								<span class="font-mono"> · {rApp.applicant_phone}</span>
							{/if}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (resetPasswordModal.open = false)}
					class="w-7 h-7 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form
				onsubmit={(e) => {
					e.preventDefault();
					void submitResetPassword();
				}}
				class="space-y-4"
			>
				<div class="space-y-1.5">
					<label for="reset-merchant-password" class="block text-xs font-bold text-slate-700">
						{i18n.isBangla ? 'নতুন পাসওয়ার্ড' : 'New Password'}
					</label>
					<div class="relative">
						<Input
							id="reset-merchant-password"
							type={resetPasswordModal.showPassword ? 'text' : 'password'}
							bind:value={resetPasswordModal.newPassword}
							placeholder={i18n.isBangla ? 'কমপক্ষে ৬ অক্ষরের পাসওয়ার্ড লিখুন' : 'Enter new password (min 6 chars)'}
							class="h-9 pr-9 text-xs rounded-xl border-slate-200"
							autocomplete="new-password"
						/>
						<button
							type="button"
							onclick={() => (resetPasswordModal.showPassword = !resetPasswordModal.showPassword)}
							class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
							aria-label={resetPasswordModal.showPassword ? 'Hide password' : 'Show password'}
						>
							{#if resetPasswordModal.showPassword}
								<EyeOff class="w-4 h-4" />
							{:else}
								<Eye class="w-4 h-4" />
							{/if}
						</button>
					</div>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? 'মার্চেন্ট এই নতুন পাসওয়ার্ড দিয়ে সাথে সাথে লগইন করতে পারবেন।'
							: 'The merchant will be able to sign in immediately with this new password.'}
					</p>
				</div>

				<div class="flex items-center gap-2 pt-1">
					<Button
						type="submit"
						size="sm"
						disabled={resetPasswordModal.submitting || resetPasswordModal.newPassword.trim().length < 6}
						class="flex-1 h-9 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
					>
						{#if resetPasswordModal.submitting}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
						{:else}
							<KeyRound class="w-3.5 h-3.5" />
						{/if}
						<span>
							{resetPasswordModal.submitting
								? (i18n.isBangla ? 'রিসেট হচ্ছে...' : 'Resetting...')
								: (i18n.isBangla ? 'পাসওয়ার্ড রিসেট করুন' : 'Reset Password')}
						</span>
					</Button>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={resetPasswordModal.submitting}
						onclick={() => (resetPasswordModal.open = false)}
						class="flex-1 h-9 rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
					>
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}

<!-- ══════════════════════════════════════════
     SET STORE LOCATION MODAL
══════════════════════════════════════════ -->
{#if locationModal.open && locationModal.app}
	{@const lApp = locationModal.app}
	<div
		class="fixed inset-0 z-50 bg-slate-900/70 backdrop-blur-sm flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-label={i18n.isBangla ? 'স্টোর লোকেশন সেট করুন' : 'Set Store Location'}
	>
		<div class="bg-white rounded-2xl max-w-lg w-full p-6 shadow-2xl border border-slate-200 space-y-4">
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-start gap-3">
					<div class="w-10 h-10 rounded-xl bg-sky-100 text-sky-700 flex items-center justify-center shrink-0">
						<MapPin class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-sm font-bold text-slate-900">
							{i18n.isBangla ? 'স্টোর লোকেশন আপডেট করুন' : 'Set Store Location'}
						</h3>
						<p class="text-xs text-slate-500 mt-0.5">{lApp.business_name}</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (locationModal.open = false)}
					class="w-7 h-7 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Quick City Presets -->
			<div class="space-y-1.5">
				<p class="text-[11px] font-bold text-slate-600 uppercase tracking-wider">
					{i18n.isBangla ? 'দ্রুত শহর প্রিসেট' : 'Quick City Presets'}
				</p>
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
					{#each LOCATION_PRESETS as preset}
						{@const isSelected =
							Number(locationModal.latitude) === preset.lat &&
							Number(locationModal.longitude) === preset.lng &&
							locationModal.country === preset.country}
						<button
							type="button"
							onclick={() => applyLocationPreset(preset)}
							class="px-2.5 py-2 rounded-xl border text-left transition-all cursor-pointer {isSelected
								? 'border-sky-500 bg-sky-50 text-sky-800 ring-1 ring-sky-400/50'
								: 'border-slate-200 bg-slate-50/70 text-slate-700 hover:border-sky-300 hover:bg-sky-50/40'}"
						>
							<div class="text-xs font-bold leading-tight">
								{i18n.isBangla ? preset.labelBn : preset.labelEn}
							</div>
							<div class="text-[10px] font-mono text-slate-500 mt-0.5">
								{preset.lat}, {preset.lng}
							</div>
						</button>
					{/each}
				</div>
			</div>

			<form
				onsubmit={(e) => {
					e.preventDefault();
					void submitLocationUpdate();
				}}
				class="space-y-3"
			>
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div>
						<label for="loc-latitude" class="block text-[11px] font-bold text-slate-600 mb-1">
							{i18n.isBangla ? 'অক্ষাংশ (Latitude)' : 'Latitude'}
						</label>
						<Input
							id="loc-latitude"
							type="number"
							step="any"
							bind:value={locationModal.latitude}
							placeholder="23.8103"
							class="h-9 text-xs font-mono rounded-xl border-slate-200"
						/>
					</div>
					<div>
						<label for="loc-longitude" class="block text-[11px] font-bold text-slate-600 mb-1">
							{i18n.isBangla ? 'দ্রাঘিমাংশ (Longitude)' : 'Longitude'}
						</label>
						<Input
							id="loc-longitude"
							type="number"
							step="any"
							bind:value={locationModal.longitude}
							placeholder="90.4125"
							class="h-9 text-xs font-mono rounded-xl border-slate-200"
						/>
					</div>
					<div>
						<label for="loc-country" class="block text-[11px] font-bold text-slate-600 mb-1">
							{i18n.isBangla ? 'দেশ (Country)' : 'Country'}
						</label>
						<select
							id="loc-country"
							bind:value={locationModal.country}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs font-semibold text-slate-800"
						>
							<option value="BD">BD — Bangladesh</option>
							<option value="GB">GB — United Kingdom</option>
							<option value="US">US — United States</option>
						</select>
					</div>
				</div>

				<div>
					<label for="loc-address" class="block text-[11px] font-bold text-slate-600 mb-1">
						{i18n.isBangla ? 'ঠিকানা (Address)' : 'Address'}
					</label>
					<Input
						id="loc-address"
						type="text"
						bind:value={locationModal.address}
						placeholder={i18n.isBangla ? 'স্টোরের পূর্ণ ঠিকানা লিখুন...' : 'Enter store address...'}
						class="h-9 text-xs rounded-xl border-slate-200"
					/>
				</div>

				<div class="flex items-center gap-2 pt-2">
					<Button
						type="submit"
						size="sm"
						disabled={locationModal.submitting}
						class="flex-1 h-9 rounded-xl bg-sky-600 hover:bg-sky-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
					>
						{#if locationModal.submitting}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
						{:else}
							<MapPin class="w-3.5 h-3.5" />
						{/if}
						<span>
							{locationModal.submitting
								? (i18n.isBangla ? 'সেভ হচ্ছে...' : 'Saving...')
								: (i18n.isBangla ? 'লোকেশন সেভ করুন' : 'Save Location')}
						</span>
					</Button>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={locationModal.submitting}
						onclick={() => (locationModal.open = false)}
						class="flex-1 h-9 rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
					>
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}

<!-- Lightbox -->
<ImageLightbox
	items={lightboxItems}
	index={lightboxIndex}
	onClose={() => (lightboxIndex = null)}
	onIndexChange={(i) => (lightboxIndex = i)}
/>
