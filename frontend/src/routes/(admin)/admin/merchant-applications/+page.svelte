<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		Landmark
	} from 'lucide-svelte';

	interface MerchantApp {
		id: string;
		user_id: string;
		applicant_name?: string;
		applicant_phone?: string;
		applicant_email?: string;
		business_name: string;
		business_type: string;
		trade_license?: string;
		tin_number?: string;
		nid_number?: string;
		bank_name?: string;
		bank_account?: string;
		bank_routing?: string;
		mfs_provider?: string;
		mfs_number?: string;
		documents?: string | Record<string, string>;
		status: string;
		reviewer_name?: string;
		rejection_reason?: string;
		reviewed_at?: string;
		created_at: string;
	}

	let allApps = $state<MerchantApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('');
	let searchQuery = $state('');
	let selectedApp = $state<MerchantApp | null>(null);
	let activeTab = $state<'info' | 'docs'>('info');
	let reviewing = $state(false);
	let rejectReason = $state('');

	let confirmDialog = $state<{
		open: boolean;
		type: 'approve' | 'reject' | 'under_review' | null;
		app: MerchantApp | null;
	}>({ open: false, type: null, app: null });

	let missingDocsModal = $state<{
		open: boolean;
		app: MerchantApp | null;
		missing: string[];
		message: string;
		forceReason: string;
	}>({ open: false, app: null, missing: [], message: '', forceReason: '' });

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
				toast.error(i18n.isBangla ? 'আবেদন লোড ব্যর্থ হয়েছে' : 'Failed to load merchant applications');
			}
		} finally {
			loading = false;
		}
	}

	async function reviewApp(
		app: MerchantApp,
		action: 'approve' | 'reject' | 'under_review',
		force = false,
		forceReason = ''
	) {
		if (action === 'reject' && !rejectReason.trim()) {
			toast.error(i18n.isBangla ? 'প্রত্যাখ্যানের কারণ লিখুন' : 'Please enter a rejection reason');
			return;
		}
		if (action === 'approve' && force && !forceReason.trim()) {
			toast.error(i18n.isBangla ? 'ফোর্স অনুমোদনের জন্য কারণ আবশ্যক' : 'Reason is required for force approval');
			return;
		}

		reviewing = true;
		try {
			const res = await api.post(`/admin/merchant-applications/${app.id}/review`, {
				action,
				reason: action === 'reject' ? rejectReason.trim() : force ? forceReason.trim() : '',
				force
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						force
							? (i18n.isBangla
									? 'মার্চেন্ট ফোর্স অনুমোদিত ও স্টোর তৈরি হয়েছে (অডিট সংরক্ষিত)!'
									: 'Merchant force-approved and store created (audited)!')
							: (i18n.isBangla
									? 'মার্চেন্ট অনুমোদিত ও স্টোর তৈরি হয়েছে!'
									: 'Merchant approved and store created!')
					);
				} else if (action === 'under_review') {
					toast.success(i18n.isBangla ? 'আবেদনটি রিভিউতে নেওয়া হয়েছে' : 'Application marked as under review');
				} else {
					toast.success(i18n.isBangla ? 'আবেদন প্রত্যাখ্যাত হয়েছে' : 'Application rejected');
				}
				rejectReason = '';
				missingDocsModal.open = false;
				confirmDialog.open = false;
				if (action !== 'under_review') selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'রিভিউ সংরক্ষণ ব্যর্থ' : 'Failed to submit review'));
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
				toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
			}
		} finally {
			reviewing = false;
		}
	}

	function openConfirm(type: 'approve' | 'reject' | 'under_review', app: MerchantApp) {
		if (type === 'reject' && !rejectReason.trim()) {
			toast.error(i18n.isBangla ? 'প্রত্যাখ্যানের কারণ আগে লিখুন' : 'Enter rejection reason first');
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
		allApps.filter((a) => ['pending', 'documents_uploaded', 'under_review'].includes(a.status)).length
	);
	let approvedCount = $derived(allApps.filter((a) => a.status === 'approved').length);
	let rejectedCount = $derived(allApps.filter((a) => a.status === 'rejected').length);

	let filteredApps = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return allApps.filter((a) => {
			if (statusFilter && a.status !== statusFilter) return false;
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
		{ id: 'pending', label: i18n.isBangla ? 'পেন্ডিং' : 'Pending', count: allApps.filter((a) => a.status === 'pending').length },
		{ id: 'documents_uploaded', label: i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded', count: allApps.filter((a) => a.status === 'documents_uploaded').length },
		{ id: 'under_review', label: i18n.isBangla ? 'রিভিউতে' : 'Under Review', count: allApps.filter((a) => a.status === 'under_review').length },
		{ id: 'approved', label: i18n.isBangla ? 'অনুমোদিত' : 'Approved', count: approvedCount },
		{ id: 'rejected', label: i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected', count: rejectedCount },
		{ id: '', label: i18n.isBangla ? 'সকল' : 'All', count: allApps.length }
	]);

	onMount(loadApps);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'মার্চেন্ট আবেদন (KYB)' : 'Merchant Applications (KYB)'} | KAZI Admin</title>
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
						{i18n.isBangla ? 'মার্চেন্ট আবেদন' : 'Merchant Applications'}
					</h1>
					{#if pendingCount > 0}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[11px] font-bold">
							{formatNumber(pendingCount)} {i18n.isBangla ? 'অপেক্ষমাণ' : 'Pending Review'}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{i18n.isBangla
						? 'নতুন মার্চেন্টদের KYB যাচাই, ডকুমেন্ট রিভিউ ও স্টোর অনুমোদন'
						: 'Review merchant KYB applications, inspect documents, and activate verified stores'}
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
			{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- ── Summary Cards ── -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs space-y-1">
			<p class="text-xs font-medium text-slate-500">{i18n.isBangla ? 'মোট আবেদন' : 'Total Applications'}</p>
			<p class="text-2xl font-black text-slate-900 font-mono">{formatNumber(allApps.length)}</p>
		</div>
		<div class="bg-amber-50/40 rounded-2xl p-4 border border-amber-200 shadow-xs space-y-1">
			<p class="text-xs font-medium text-amber-700">{i18n.isBangla ? 'রিভিউ অপেক্ষমাণ' : 'Pending Review'}</p>
			<p class="text-2xl font-black text-amber-800 font-mono">{formatNumber(pendingCount)}</p>
		</div>
		<div class="bg-emerald-50/40 rounded-2xl p-4 border border-emerald-200 shadow-xs space-y-1">
			<p class="text-xs font-medium text-emerald-700">{i18n.isBangla ? 'অনুমোদিত' : 'Approved'}</p>
			<p class="text-2xl font-black text-emerald-800 font-mono">{formatNumber(approvedCount)}</p>
		</div>
		<div class="bg-rose-50/40 rounded-2xl p-4 border border-rose-200 shadow-xs space-y-1">
			<p class="text-xs font-medium text-rose-700">{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}</p>
			<p class="text-2xl font-black text-rose-800 font-mono">{formatNumber(rejectedCount)}</p>
		</div>
	</div>

	<!-- ── Search + Filter Toolbar ── -->
	<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="relative flex-1 max-w-sm">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				type="text"
				bind:value={searchQuery}
				placeholder={i18n.isBangla ? 'ব্যবসা, আবেদনকারী বা লাইসেন্স...' : 'Search business, applicant, license...'}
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
				{i18n.isBangla ? 'তথ্য লোড হচ্ছে...' : 'Loading applications...'}
			</div>
		{:else if filteredApps.length === 0}
			<div class="p-16 text-center space-y-2">
				<Building2 class="w-10 h-10 text-slate-300 mx-auto" />
				<p class="text-sm font-semibold text-slate-700">
					{i18n.isBangla ? 'কোনো মার্চেন্ট আবেদন পাওয়া যায়নি' : 'No merchant applications found'}
				</p>
				<p class="text-xs text-slate-400">
					{searchQuery || statusFilter
						? (i18n.isBangla ? 'ফিল্টার বা সার্চ পরিবর্তন করে দেখুন।' : 'Try clearing search or filters.')
						: (i18n.isBangla ? 'নতুন মার্চেন্ট আবেদন করলে এখানে দেখাবে।' : 'New merchant applications will appear here.')}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70">
						<Table.Row class="hover:bg-transparent">
							<Table.Head class="text-xs font-bold text-slate-600 py-3">{i18n.isBangla ? 'ব্যবসা ও আবেদনকারী' : 'Business & Applicant'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ধরন' : 'Type'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'লাইসেন্স / ডকুমেন্ট' : 'License / Docs'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'তারিখ' : 'Submitted'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Action'}</Table.Head>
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
										{formatNumber(docCount)} {i18n.isBangla ? 'ডকুমেন্ট' : 'doc(s)'}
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
											title={i18n.isBangla ? 'পর্যালোচনা করুন' : 'Review'}
											aria-label={(i18n.isBangla ? 'পর্যালোচনা: ' : 'Review: ') + app.business_name}
											class="h-8 w-8 p-0 rounded-lg text-teal-600 hover:bg-teal-50 hover:text-teal-700 cursor-pointer"
										>
											<Eye class="h-4 w-4" aria-hidden="true" />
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
		aria-label={i18n.isBangla ? 'মার্চেন্ট আবেদন পর্যালোচনা' : 'Merchant Application Review'}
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
				<div class="flex items-center gap-1.5 shrink-0">
					<ArchiveAction
						entityType="merchant_application"
						id={app.id}
						label={app.business_name}
						size="sm"
						iconOnly
						onDone={() => { selectedApp = null; void loadApps(); }}
					/>
					<button
						type="button"
						onclick={() => (selectedApp = null)}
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
					{ id: 'info' as const, label: i18n.isBangla ? 'ব্যবসার তথ্য' : 'Business Info', icon: Building2 },
					{ id: 'docs' as const, label: i18n.isBangla ? 'KYB ডকুমেন্টস' : 'KYB Documents', icon: FileText }
				] as tab}
					{@const TabIcon = tab.icon}
					<button
						type="button"
						onclick={() => (activeTab = tab.id)}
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
					<!-- ── Business Info Tab ── -->
					<div class="grid grid-cols-1 md:grid-cols-3 gap-4">

						<div class="p-4 rounded-2xl bg-slate-50/80 border border-slate-200/60 space-y-3">
							<div class="flex items-center gap-2 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<Building2 class="w-3.5 h-3.5 text-teal-500" />
								{i18n.isBangla ? 'ব্যবসা ও কর তথ্য' : 'Business & Tax Info'}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'ধরন' : 'Type'}</span>
									<span class="font-semibold text-slate-900 capitalize text-right">{app.business_type}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'ট্রেড লাইসেন্স' : 'Trade License'}</span>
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
							</div>
						</div>

						<div class="p-4 rounded-2xl bg-slate-50/80 border border-slate-200/60 space-y-3">
							<div class="flex items-center gap-2 text-[11px] font-bold text-slate-500 uppercase tracking-wider">
								<Landmark class="w-3.5 h-3.5 text-teal-500" />
								{i18n.isBangla ? 'ব্যাংক ও MFS পেআউট' : 'Bank & MFS Payout'}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'ব্যাংক' : 'Bank'}</span>
									<span class="font-semibold text-slate-900 text-right">{app.bank_name || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'অ্যাকাউন্ট' : 'Account'}</span>
									<span class="font-mono font-semibold text-slate-900 text-right">{app.bank_account || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'রাউটিং' : 'Routing'}</span>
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
								{i18n.isBangla ? 'আবেদনকারী ও সময়' : 'Applicant & Timeline'}
							</div>
							<div class="space-y-2.5 text-xs">
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'নাম' : 'Name'}</span>
									<span class="font-semibold text-slate-900 text-right">{app.applicant_name || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'মোবাইল' : 'Phone'}</span>
									<span class="font-mono text-slate-900 text-right">{app.applicant_phone || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'ইমেইল' : 'Email'}</span>
									<span class="font-mono text-slate-700 text-[10px] text-right break-all">{app.applicant_email || '—'}</span>
								</div>
								<div class="flex justify-between gap-2">
									<span class="text-slate-500 shrink-0">{i18n.isBangla ? 'আবেদনের তারিখ' : 'Applied'}</span>
									<span class="text-slate-700 text-right">{new Date(app.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US')}</span>
								</div>
							</div>
						</div>
					</div>

					{#if app.rejection_reason}
						<div class="p-3.5 bg-rose-50 border border-rose-200/70 rounded-xl text-xs flex items-start gap-2">
							<XCircle class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
							<div>
								<span class="font-bold text-rose-800">{i18n.isBangla ? 'প্রত্যাখ্যানের কারণ: ' : 'Rejection Reason: '}</span>
								<span class="text-rose-700">{app.rejection_reason}</span>
							</div>
						</div>
					{/if}

					{#if app.status === 'approved'}
						<div class="p-3.5 bg-emerald-50 border border-emerald-200 rounded-xl text-xs flex items-center gap-2">
							<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
							<span class="text-emerald-800 font-semibold">
								{i18n.isBangla
									? 'এই মার্চেন্ট অনুমোদিত ও স্টোর সক্রিয় করা হয়েছে।'
									: 'This merchant is approved and their store is live.'}
							</span>
						</div>
					{/if}

				{:else}
					<!-- ── KYB Documents Tab ── -->
					{#if selectedDocs.length === 0}
						<div class="p-12 text-center rounded-2xl bg-slate-50 border border-dashed border-slate-200">
							<FileText class="w-10 h-10 text-slate-300 mx-auto mb-2" />
							<p class="text-sm font-semibold text-slate-600">{i18n.isBangla ? 'কোনো ডকুমেন্ট আপলোড করা হয়নি' : 'No documents uploaded yet'}</p>
							<p class="text-xs text-slate-400 mt-1">{i18n.isBangla ? 'মার্চেন্ট এখনো কাগজপত্র জমা দেননি।' : 'The merchant has not submitted any documents yet.'}</p>
						</div>
					{:else}
						<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
							{#each selectedDocs as doc, idx}
								<div class="group relative rounded-xl border border-slate-200 bg-white overflow-hidden shadow-xs hover:border-teal-400 hover:shadow-md transition-all flex flex-col">
									<button
										type="button"
										onclick={() => (lightboxIndex = idx)}
										class="relative w-full h-32 bg-slate-100 flex items-center justify-center overflow-hidden cursor-pointer focus:outline-none"
										title={i18n.isBangla ? 'ক্লিক করে বড় করে দেখুন' : 'Click to inspect'}
									>
										<img
											src={mediaUrl(doc.url)}
											alt={formatDocName(doc.key)}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
											loading="lazy"
											onerror={(e) => { (e.currentTarget as HTMLElement).style.display = 'none'; }}
										/>
										<div class="absolute inset-0 bg-slate-900/60 opacity-0 group-hover:opacity-100 transition-opacity flex flex-col items-center justify-center text-white gap-1.5 backdrop-blur-xs">
											<div class="w-8 h-8 rounded-full bg-white/20 flex items-center justify-center">
												<Eye class="w-4 h-4" />
											</div>
											<span class="text-[11px] font-bold">{i18n.isBangla ? 'বড় করে দেখুন' : 'Inspect'}</span>
										</div>
									</button>
									<div class="p-2.5 flex items-center justify-between gap-1 border-t border-slate-100">
										<p class="text-[11px] font-bold text-slate-800 truncate">{formatDocName(doc.key)}</p>
										<a
											href={mediaUrl(doc.url)}
											target="_blank"
											rel="noopener noreferrer"
											class="text-slate-400 hover:text-teal-600 p-1 rounded-md hover:bg-slate-50 shrink-0 transition-colors"
											title={i18n.isBangla ? 'নতুন ট্যাবে খুলুন' : 'Open in new tab'}
										>
											<ExternalLink class="w-3.5 h-3.5" />
										</a>
									</div>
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
						placeholder={i18n.isBangla ? 'প্রত্যাখ্যানের কারণ লিখুন (প্রত্যাখ্যান করতে আবশ্যক)...' : 'Enter rejection reason (required to reject)...'}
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
								{i18n.isBangla ? 'রিভিউতে নিন' : 'Mark Under Review'}
							</Button>
						{/if}
						<Button
							size="sm"
							disabled={reviewing}
							onclick={() => openConfirm('approve', app)}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold h-9 gap-1.5 cursor-pointer shadow-xs"
						>
							<CheckCircle2 class="w-3.5 h-3.5" />
							{i18n.isBangla ? 'অনুমোদন ও স্টোর তৈরি' : 'Approve & Create Store'}
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={reviewing}
							onclick={() => openConfirm('reject', app)}
							class="rounded-xl text-rose-600 border-rose-200 hover:bg-rose-50 text-xs font-bold h-9 gap-1.5 cursor-pointer"
						>
							<XCircle class="w-3.5 h-3.5" />
							{i18n.isBangla ? 'প্রত্যাখ্যান' : 'Reject'}
						</Button>
						<Button
							variant="outline"
							size="sm"
							onclick={() => (selectedApp = null)}
							class="ml-auto rounded-xl border-slate-200 text-xs text-slate-600 font-medium h-9 cursor-pointer"
						>
							{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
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
						{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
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
							{i18n.isBangla ? 'অনুমোদন ও স্টোর তৈরি নিশ্চিত করুন?' : 'Confirm Approval & Store Creation?'}
						{:else if cType === 'reject'}
							{i18n.isBangla ? 'আবেদন প্রত্যাখ্যান নিশ্চিত করুন?' : 'Confirm Rejection?'}
						{:else}
							{i18n.isBangla ? 'রিভিউতে নেবেন?' : 'Mark as Under Review?'}
						{/if}
					</h3>
					<p class="text-xs text-slate-500 mt-1 leading-relaxed">
						{#if cType === 'approve'}
							{i18n.isBangla
								? `"${cApp.business_name}"-এর জন্য একটি নতুন স্টোর তৈরি হবে এবং মার্চেন্ট সক্রিয় হবে।`
								: `A new store will be created for "${cApp.business_name}" and the merchant will be activated.`}
						{:else if cType === 'reject'}
							<span class="text-slate-700 font-medium">{i18n.isBangla ? 'কারণ:' : 'Reason:'}</span>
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
						{i18n.isBangla ? 'হ্যাঁ, অনুমোদন দিন' : 'Yes, Approve'}
					{:else if cType === 'reject'}
						{i18n.isBangla ? 'হ্যাঁ, প্রত্যাখ্যান করুন' : 'Yes, Reject'}
					{:else}
						{i18n.isBangla ? 'হ্যাঁ, রিভিউতে নিন' : 'Yes, Mark Under Review'}
					{/if}
				</Button>
				<Button
					variant="outline"
					size="sm"
					disabled={reviewing}
					onclick={() => (confirmDialog.open = false)}
					class="flex-1 h-9 rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
				>
					{i18n.isBangla ? 'বাতিল' : 'Cancel'}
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
						{i18n.isBangla ? 'প্রয়োজনীয় কাগজপত্র অনুপস্থিত' : 'Mandatory Documents Missing'}
					</h3>
					<p class="text-xs text-slate-500 mt-1 leading-relaxed">{missingDocsModal.message}</p>
				</div>
			</div>

			<div class="p-3 bg-amber-50/70 border border-amber-200/80 rounded-xl space-y-2">
				<div class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">
					{i18n.isBangla ? 'অনুপস্থিত নথিপত্র:' : 'Missing Documents:'}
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
						<span>{i18n.isBangla ? 'ফোর্স অনুমোদন (শুধুমাত্র সুপার অ্যাডমিন)' : 'Force Approve (Super Admin Only)'}</span>
					</div>
					<p class="text-[11px] text-slate-500 leading-normal">
						{i18n.isBangla
							? 'অনুপস্থিত কাগজপত্র সত্ত্বেও অনুমোদন করতে পারেন। এই কার্যক্রমটি অডিট ট্রেইলে সংরক্ষিত হবে।'
							: 'You may override missing documents. This action will be recorded in the security audit trail.'}
					</p>
					<Input
						type="text"
						bind:value={missingDocsModal.forceReason}
						placeholder={i18n.isBangla ? 'ফোর্স অনুমোদনের কারণ লিখুন (আবশ্যক)...' : 'Enter justification / reason (required)...'}
						class="h-9 text-xs rounded-xl bg-white"
					/>
					<Button
						size="sm"
						disabled={reviewing || !missingDocsModal.forceReason.trim()}
						onclick={() => missingDocsModal.app && reviewApp(missingDocsModal.app, 'approve', true, missingDocsModal.forceReason)}
						class="w-full h-9 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-xs shadow-xs cursor-pointer"
					>
						<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'ফোর্স অনুমোদন নিশ্চিত করুন' : 'Confirm Force Approval'}
					</Button>
				</div>
			{:else}
				<div class="p-3 bg-slate-100 rounded-xl text-[11px] text-slate-600 text-center">
					{i18n.isBangla
						? 'শুধুমাত্র সুপার অ্যাডমিন অনুপস্থিত ডকুমেন্টস সহ ফোর্স অনুমোদন করতে পারেন।'
						: 'Only a super admin can force approve applications with missing documents.'}
				</div>
			{/if}

			<div class="flex justify-end pt-1">
				<Button
					variant="outline"
					size="sm"
					onclick={() => (missingDocsModal.open = false)}
					class="rounded-xl border-slate-200 text-xs font-medium cursor-pointer"
				>
					{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
				</Button>
			</div>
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
