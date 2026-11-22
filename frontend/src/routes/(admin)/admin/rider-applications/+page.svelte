<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		Trash2
	} from 'lucide-svelte';

	interface RiderApp {
		id: string;
		user_id: string;
		full_name: string;
		phone: string;
		city_id?: string;
		city?: { id: string; name: string };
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
		reviewed_by?: string;
		reviewed_at?: string;
		created_at: string;
	}

	let allApps = $state<RiderApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('pending');
	let searchQuery = $state('');
	let selectedApp = $state<RiderApp | null>(null);
	let reviewing = $state(false);
	let rejectReason = $state('');
	let nidVerified = $state(false);
	let detailTab = $state<'info' | 'docs'>('info');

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
			nid_front: { en: 'NID Front', bn: 'জাতীয় পরিচয়পত্র (সামনের অংশ)' },
			nid_back: { en: 'NID Back', bn: 'জাতীয় পরিচয়পত্র (পেছনের অংশ)' },
			license: { en: 'Driving License', bn: 'ড্রাইভিং লাইসেন্স' },
			vehicle_photo: { en: 'Vehicle Photo', bn: 'গাড়ির ছবি' },
			selfie: { en: 'Selfie Photo', bn: 'ছবি / সেলফি' }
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
				toast.error(i18n.isBangla ? 'রাইডার আবেদন লোড ব্যর্থ হয়েছে' : 'Failed to load rider applications');
			}
		} finally {
			loading = false;
		}
	}

	async function reviewApp(
		app: RiderApp,
		action: 'approve' | 'reject',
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
			const res = await api.post('/logistics/onboarding/review', {
				application_id: app.id,
				action,
				reason: action === 'reject' ? rejectReason.trim() : (force ? forceReason.trim() : ''),
				force,
				nid_verified: nidVerified
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						force
							? (i18n.isBangla
									? 'রাইডার ফোর্স অনুমোদিত এবং সক্রিয় করা হয়েছে (অডিট সংরক্ষিত)!'
									: 'Rider force-approved and activated (audited)!')
							: (i18n.isBangla
									? 'রাইডার সফলভাবে অনুমোদিত এবং সক্রিয় করা হয়েছে!'
									: 'Rider application approved and activated!')
					);
				} else {
					toast.success(i18n.isBangla ? 'আবেদন প্রত্যাখ্যান করা হয়েছে' : 'Application rejected');
				}
				rejectReason = '';
				missingDocsModal.open = false;
				selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'রিভিউ সংরক্ষণ ব্যর্থ' : 'Failed to submit review'));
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
				toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
			}
		} finally {
			reviewing = false;
		}
	}

	function isUnreviewed(status: string) {
		return ['pending', 'under_review', 'documents_uploaded'].includes(status);
	}

	function promptApprove(app: RiderApp) {
		confirmDialog = {
			open: true,
			type: 'approve',
			app,
			title: i18n.isBangla ? 'রাইডার অনুমোদন নিশ্চিত করুন?' : 'Confirm Rider Approval?',
			message: i18n.isBangla
				? `"${app.full_name}" কে ফ্লিটে সক্রিয় করা হবে।`
				: `"${app.full_name}" will be activated in the fleet.`,
			confirmLabel: i18n.isBangla ? 'হ্যাঁ, অনুমোদন দিন' : 'Yes, Approve',
			confirmClass: 'bg-emerald-600 hover:bg-emerald-700 text-white'
		};
	}

	function promptReject(app: RiderApp) {
		if (!rejectReason.trim()) {
			toast.error(i18n.isBangla ? 'প্রত্যাখ্যানের কারণ লিখুন' : 'Please enter a rejection reason');
			return;
		}
		confirmDialog = {
			open: true,
			type: 'reject',
			app,
			title: i18n.isBangla ? 'আবেদন প্রত্যাখ্যান নিশ্চিত করুন?' : 'Confirm Application Rejection?',
			message: i18n.isBangla ? `কারণ: ${rejectReason.trim()}` : `Reason: ${rejectReason.trim()}`,
			confirmLabel: i18n.isBangla ? 'হ্যাঁ, প্রত্যাখ্যান করুন' : 'Yes, Reject',
			confirmClass: 'bg-rose-600 hover:bg-rose-700 text-white'
		};
	}

	function promptArchive(app: RiderApp) {
		confirmDialog = {
			open: true,
			type: 'archive',
			app,
			title: i18n.isBangla ? '⚠️ সতর্কতা: এই আবেদন এখনো রিভিউ হয়নি' : '⚠️ Warning: Application Not Yet Reviewed',
			message: i18n.isBangla
				? `"${app.full_name}"-এর আবেদন রিভিউ ছাড়াই আর্কাইভ করা হবে।`
				: `"${app.full_name}"'s application will be archived without review.`,
			confirmLabel: i18n.isBangla ? 'তবুও আর্কাইভ করুন' : 'Archive Anyway',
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
				reason: i18n.isBangla ? 'রিভিউ ছাড়া অ্যাডমিন দ্বারা আর্কাইভ করা হয়েছে' : 'Archived by admin without review'
			});
			if (res.success) {
				toast.success(i18n.isBangla ? `${app.full_name} আর্কাইভ করা হয়েছে` : `${app.full_name} archived`);
				if (selectedApp?.id === app.id) selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'আর্কাইভ ব্যর্থ হয়েছে' : 'Failed to archive'));
			}
		} catch (err: unknown) {
			if (err instanceof ApiError) {
				toast.error(err.message);
			} else {
				toast.error(i18n.isBangla ? 'আর্কাইভ করা যায়নি' : 'Could not archive application');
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
				return { bg: 'bg-emerald-50 text-emerald-700 border-emerald-200', label: i18n.isBangla ? 'অনুমোদিত' : 'Approved' };
			case 'under_review':
				return { bg: 'bg-violet-50 text-[#5B4DFF] border-violet-200', label: i18n.isBangla ? 'রিভিউতে' : 'Under Review' };
			case 'documents_uploaded':
				return { bg: 'bg-blue-50 text-blue-700 border-blue-200', label: i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded' };
			case 'rejected':
				return { bg: 'bg-rose-50 text-rose-700 border-rose-200', label: i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected' };
			default:
				return { bg: 'bg-amber-50 text-amber-700 border-amber-200', label: i18n.isBangla ? 'পেন্ডিং' : 'Pending' };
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
			if (statusFilter && a.status !== statusFilter) return false;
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
			{ key: 'nid_front', label: i18n.isBangla ? 'NID সামনে' : 'NID Front', url: selectedApp.nid_front_url, icon: CreditCard },
			{ key: 'nid_back', label: i18n.isBangla ? 'NID পেছনে' : 'NID Back', url: selectedApp.nid_back_url, icon: CreditCard },
			{ key: 'license', label: i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'Driving License', url: selectedApp.license_url, icon: FileCheck },
			{ key: 'vehicle_photo', label: i18n.isBangla ? 'গাড়ির ছবি' : 'Vehicle Photo', url: selectedApp.vehicle_photo_url, icon: Camera },
			{ key: 'selfie', label: i18n.isBangla ? 'ভেরিফিকেশন সেলফি' : 'Verification Selfie', url: selectedApp.selfie_url, icon: Camera }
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
	<title>{i18n.isBangla ? 'রাইডার আবেদন ও অনুমোদন' : 'Rider Applications & Approvals'} | KAZI Admin</title>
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
						{i18n.isBangla ? 'রাইডার আবেদন ও অনুমোদন' : 'Rider Onboarding Applications'}
					</h1>
					{#if pendingReviewCount > 0}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[11px] font-bold">
							{formatNumber(pendingReviewCount)} {i18n.isBangla ? 'অপেক্ষমাণ' : 'Pending Review'}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{i18n.isBangla
						? 'নতুন রাইডারদের তথ্য, এনআইডি, ড্রাইভিং লাইসেন্স যাচাই ও সক্রিয়করণ করুন।'
						: 'Verify KYC documents, driving licenses, vehicle info, and activate new riders.'}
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
			{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- Summary Metrics Grid -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
			<CardContent class="p-4 space-y-1">
				<p class="text-xs font-medium text-slate-500">{i18n.isBangla ? 'মোট আবেদন' : 'Total Applications'}</p>
				<p class="text-2xl font-black text-slate-900 font-mono">{formatNumber(allApps.length)}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-amber-200 bg-amber-50/40 shadow-xs">
			<CardContent class="p-4 space-y-1">
				<p class="text-xs font-medium text-amber-700">{i18n.isBangla ? 'রিভিউ অপেক্ষমাণ' : 'Pending Review'}</p>
				<p class="text-2xl font-black text-amber-800 font-mono">{formatNumber(pendingReviewCount)}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-emerald-200 bg-emerald-50/40 shadow-xs">
			<CardContent class="p-4 space-y-1">
				<p class="text-xs font-medium text-emerald-700">{i18n.isBangla ? 'অনুমোদিত' : 'Approved'}</p>
				<p class="text-2xl font-black text-emerald-800 font-mono">{formatNumber(approvedCount)}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-rose-200 bg-rose-50/40 shadow-xs">
			<CardContent class="p-4 space-y-1">
				<p class="text-xs font-medium text-rose-700">{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}</p>
				<p class="text-2xl font-black text-rose-800 font-mono">{formatNumber(rejectedCount)}</p>
			</CardContent>
		</Card>
	</div>

	<!-- Filter & Search Toolbar -->
	<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="relative flex-1 max-w-sm">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				type="text"
				bind:value={searchQuery}
				placeholder={i18n.isBangla ? 'নাম, ফোন বা লাইসেন্স দিয়ে খুঁজুন...' : 'Search by name, phone, license...'}
				class="pl-9 h-9 text-xs rounded-xl border-slate-200 focus-visible:ring-1 focus-visible:ring-[#5B4DFF]"
			/>
		</div>

		<!-- Status Pills -->
		<div class="flex items-center gap-1.5 overflow-x-auto pb-1 sm:pb-0">
			{#each [
				{ id: 'pending', label: i18n.isBangla ? 'পেন্ডিং' : 'Pending', count: statusCounts.pending },
				{ id: 'documents_uploaded', label: i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded', count: statusCounts.documents_uploaded },
				{ id: 'under_review', label: i18n.isBangla ? 'রিভিউতে' : 'Under Review', count: statusCounts.under_review },
				{ id: 'approved', label: i18n.isBangla ? 'অনুমোদিত' : 'Approved', count: statusCounts.approved },
				{ id: 'rejected', label: i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected', count: statusCounts.rejected },
				{ id: '', label: i18n.isBangla ? 'সকল' : 'All', count: statusCounts.all }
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
					{i18n.isBangla ? 'তথ্য লোড হচ্ছে...' : 'Loading applications...'}
				</div>
			{:else if filteredApps.length === 0}
				<div class="p-16 text-center space-y-2">
					<Bike class="w-10 h-10 text-slate-300 mx-auto" />
					<p class="text-sm font-semibold text-slate-700">
						{i18n.isBangla ? 'কোনো আবেদন পাওয়া যায়নি' : 'No rider applications found'}
					</p>
					<p class="text-xs text-slate-400">
						{searchQuery || statusFilter
							? i18n.isBangla ? 'ফিল্টার বা সার্চ পরিবর্তন করে দেখুন।' : 'Try clearing search or filters.'
							: i18n.isBangla ? 'নতুন রাইডার রেজিস্ট্রেশন করলে এখানে জমা হবে।' : 'When new riders apply, they will appear here.'}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header class="bg-slate-50/70">
							<Table.Row class="hover:bg-transparent">
								<Table.Head class="text-xs font-bold text-slate-600 py-3">{i18n.isBangla ? 'আবেদনকারী' : 'Applicant'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'যানবাহন ও শহর' : 'Vehicle & City'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'তারিখ' : 'Date'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600 text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Action'}</Table.Head>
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
											title={i18n.isBangla ? "যাচাই" : "Review"}
											aria-label={(i18n.isBangla ? "যাচাই: " : "Review: ") + app.full_name}
											class="h-8 w-8 p-0 rounded-lg text-xs font-semibold text-[#5B4DFF] hover:bg-violet-50 hover:text-[#5B4DFF] cursor-pointer"
										>
											<Eye class="h-4 w-4" aria-hidden="true" />
										</Button>
										{#if isUnreviewed(app.status)}
											<button
												type="button"
												onclick={() => promptArchive(app)}
												title={i18n.isBangla ? 'আর্কাইভ/মুছুন (সতর্কতা সহ)' : 'Archive/Delete (with warning)'}
												aria-label={(i18n.isBangla ? 'মুছুন: ' : 'Delete: ') + app.full_name}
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
						{#if isUnreviewed(app.status)}
							<button
								type="button"
								onclick={() => promptArchive(app)}
								title={i18n.isBangla ? 'আর্কাইভ/মুছুন (সতর্কতা সহ)' : 'Archive/Delete (with warning)'}
								aria-label={(i18n.isBangla ? 'মুছুন: ' : 'Delete: ') + app.full_name}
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
							class="w-8 h-8 rounded-xl text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer text-base font-bold transition"
							title={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
						>
							✕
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
						{i18n.isBangla ? 'আবেদনকারীর তথ্য' : 'Applicant Info'}
					</button>

					<button
						type="button"
						onclick={() => (detailTab = 'docs')}
						class="px-4 py-2.5 text-xs font-bold rounded-t-xl transition-all cursor-pointer border-b-2 flex items-center gap-1.5 {detailTab === 'docs'
							? 'border-[#5B4DFF] text-[#5B4DFF] bg-white shadow-xs'
							: 'border-transparent text-slate-500 hover:text-slate-800 hover:bg-slate-100/60'}"
					>
						<FileCheck class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'যাচাইয়ের কাগজপত্র' : 'KYC Documents'}
						{#if riderUploadedDocs.length > 0}
							<span class="ml-1 px-1.5 py-0.5 rounded-full text-[10px] bg-violet-100 text-[#5B4DFF] font-bold">
								{riderUploadedDocs.length}/{riderDocs.length}
							</span>
						{/if}
					</button>
				</div>

				<!-- Modal Body (Scrollable) -->
				<div class="flex-1 overflow-y-auto p-5 sm:p-6 space-y-4">
					{#if detailTab === 'info'}
						<!-- Tab 1: Applicant Info -->
						<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-3.5 text-xs">
							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'আবেদনকারীর নাম' : 'Full Name'}</span>
								<span class="font-bold text-slate-900 text-sm mt-0.5 block">{app.full_name || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'মোবাইল নম্বর' : 'Phone'}</span>
								<span class="font-bold text-slate-900 font-mono text-sm mt-0.5 block">{app.phone || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'যানবাহনের ধরন' : 'Vehicle Type'}</span>
								<span class="font-bold text-slate-800 capitalize flex items-center gap-1.5 mt-0.5">
									<Icon class="w-3.5 h-3.5 text-[#5B4DFF]" />
									{app.vehicle_type || '—'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'যানবাহন নম্বর' : 'Vehicle Number'}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.vehicle_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'এনআইডি নম্বর' : 'NID Number'}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.nid_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'License No'}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">{app.license_number || '—'}</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'লাইসেন্স মেয়াদ' : 'License Expiry'}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">
									{app.license_expiry ? new Date(app.license_expiry).toLocaleDateString() : '—'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'সার্ভিস জোন / শহর' : 'Service City'}</span>
								<span class="font-bold text-slate-800 mt-0.5 flex items-center gap-1">
									<MapPin class="w-3.5 h-3.5 text-slate-400" />
									{app.city?.name || 'Dhaka'}
								</span>
							</div>

							<div class="p-3 bg-slate-50/80 rounded-xl border border-slate-100">
								<span class="text-slate-400 block text-[11px] font-medium">{i18n.isBangla ? 'আবেদনের তারিখ' : 'Application Date'}</span>
								<span class="font-bold text-slate-800 font-mono mt-0.5 block">
									{app.created_at ? new Date(app.created_at).toLocaleDateString() : '—'}
								</span>
							</div>
						</div>

						<!-- Rejection Reason if already rejected -->
						{#if app.rejection_reason}
							<div class="p-3.5 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-800">
								<span class="font-bold block mb-0.5">{i18n.isBangla ? 'পূর্ববর্তী প্রত্যাখ্যানের কারণ:' : 'Rejection Reason:'}</span>
								{app.rejection_reason}
							</div>
						{/if}
					{:else}
						<!-- Tab 2: KYC Documents -->
						<div class="space-y-3">
							<div class="flex items-center justify-between">
								<h4 class="text-xs font-bold text-slate-800 uppercase tracking-wider flex items-center gap-1.5">
									<FileCheck class="w-3.5 h-3.5 text-[#5B4DFF]" />
									{i18n.isBangla ? 'সংযুক্ত ডকুমেন্টসমূহ (KYC)' : 'KYC Verification Documents'}
								</h4>
								<span class="text-xs text-slate-500">
									{i18n.isBangla ? `মোট ${formatNumber(riderUploadedDocs.length)} টি ডকুমেন্ট আপলোড হয়েছে` : `${riderUploadedDocs.length} uploaded`}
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
												title={i18n.isBangla ? 'ক্লিক করে বড় করে দেখুন' : 'Click to inspect in lightbox'}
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
													<span class="text-[10px] font-bold">{i18n.isBangla ? 'বড় করে দেখুন' : 'Inspect'}</span>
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
													title={i18n.isBangla ? 'নতুন ট্যাবে আসল ফাইল খুলুন' : 'Open in new tab'}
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
												{i18n.isBangla ? 'আপলোড হয়নি' : 'Missing'}
											</span>
										</div>
									{/if}
								{/each}
							</div>
						</div>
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
									{i18n.isBangla ? 'জাতীয় পরিচয়পত্র (NID) যাচাইকৃত চিহ্নিত করুন' : 'Mark NID as Verified'}
								</label>
							</div>

							<!-- Reject reason input -->
							<div class="flex-1 max-w-sm">
								<Input
									id="modal-reject-reason"
									type="text"
									bind:value={rejectReason}
									placeholder={i18n.isBangla ? 'প্রত্যাখ্যানের কারণ (যদি বাদ দিতে চান)...' : 'Rejection reason (if rejecting)...'}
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
								{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
							</Button>

							<Button
								variant="outline"
								size="sm"
								onclick={() => promptReject(app)}
								disabled={reviewing}
								class="h-9 px-4 rounded-xl border-rose-200 text-rose-700 hover:bg-rose-50 font-bold text-xs gap-1.5 cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'প্রত্যাখ্যান' : 'Reject'}
							</Button>

							<Button
								size="sm"
								onclick={() => promptApprove(app)}
								disabled={reviewing}
								class="h-9 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs gap-1.5 cursor-pointer shadow-xs"
							>
								<CheckCircle2 class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'অনুমোদন দিন' : 'Approve Rider'}
							</Button>
						</div>
					{:else}
						<div class="flex items-center justify-between gap-3">
							<div class="flex items-center gap-2 text-xs text-emerald-800 bg-emerald-50 border border-emerald-200 px-3 py-1.5 rounded-xl">
								<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
								<span>
									{i18n.isBangla
										? 'এই রাইডার অনুমোদিত ও ফ্লিটে সক্রিয় করা হয়েছে।'
										: 'This rider has been approved and is active in the fleet.'}
								</span>
							</div>

							<Button
								variant="outline"
								size="sm"
								onclick={() => (selectedApp = null)}
								class="h-9 px-4 rounded-xl border-slate-200 text-slate-700 hover:bg-slate-100 font-semibold text-xs cursor-pointer"
							>
								{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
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
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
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
							{i18n.isBangla ? 'প্রয়োজনীয় কাগজপত্র অনুপস্থিত' : 'Mandatory Documents Missing'}
						</h3>
						<p class="text-xs text-slate-500 mt-1 leading-relaxed">
							{missingDocsModal.message}
						</p>
					</div>
				</div>

				<div class="p-3 bg-amber-50/70 border border-amber-200/80 rounded-xl space-y-2">
					<div class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">
						{i18n.isBangla ? 'অনুপস্থিত নথিপত্র:' : 'Missing Documents:'}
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
							<span>{i18n.isBangla ? 'ফোর্স অনুমোদন (শুধুমাত্র সুপার অ্যাডমিন)' : 'Force Approve (Super Admin Only)'}</span>
						</div>
						<p class="text-[11px] text-slate-500 leading-normal">
							{i18n.isBangla
								? 'সুপার অ্যাডমিন হিসেবে আপনি অনুপস্থিত কাগজপত্র থাকা সত্ত্বেও রাইডার অনুমোদন করতে পারেন। এই কার্যক্রমটি অডিট ট্রেইলে সংরক্ষিত হবে।'
								: 'As a super admin, you may override missing documents. This action will be recorded in the security audit trail.'}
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
							class="w-full h-9 rounded-xl bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-xs shadow-xs"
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

				<div class="flex justify-end pt-2">
					<Button
						variant="outline"
						size="sm"
						onclick={() => (missingDocsModal.open = false)}
						class="rounded-xl border-slate-200 text-xs font-medium"
					>
						{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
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
