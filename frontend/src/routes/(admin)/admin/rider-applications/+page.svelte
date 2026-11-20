<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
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
		AlertCircle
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
	let statusFilter = $state('');
	let searchQuery = $state('');
	let selectedApp = $state<RiderApp | null>(null);
	let reviewing = $state(false);
	let rejectReason = $state('');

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
		} catch {
			toast.error(i18n.isBangla ? 'রাইডার আবেদন লোড ব্যর্থ হয়েছে' : 'Failed to load rider applications');
		} finally {
			loading = false;
		}
	}

	async function reviewApp(app: RiderApp, action: 'approve' | 'reject') {
		if (action === 'reject' && !rejectReason.trim()) {
			toast.error(i18n.isBangla ? 'প্রত্যাখ্যানের কারণ লিখুন' : 'Please enter a rejection reason');
			return;
		}
		reviewing = true;
		try {
			const res = await api.post('/logistics/onboarding/review', {
				application_id: app.id,
				action,
				reason: action === 'reject' ? rejectReason.trim() : ''
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						i18n.isBangla
							? 'রাইডার সফলভাবে অনুমোদিত এবং সক্রিয় করা হয়েছে!'
							: 'Rider application approved and activated!'
					);
				} else {
					toast.success(i18n.isBangla ? 'আবেদন প্রত্যাখ্যান করা হয়েছে' : 'Application rejected');
				}
				rejectReason = '';
				selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'রিভিউ সংরক্ষণ ব্যর্থ' : 'Failed to submit review'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			reviewing = false;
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
				{ id: '', label: i18n.isBangla ? 'সকল' : 'All' },
				{ id: 'under_review', label: i18n.isBangla ? 'রিভিউতে' : 'Under Review' },
				{ id: 'documents_uploaded', label: i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded' },
				{ id: 'pending', label: i18n.isBangla ? 'পেন্ডিং' : 'Pending' },
				{ id: 'approved', label: i18n.isBangla ? 'অনুমোদিত' : 'Approved' },
				{ id: 'rejected', label: i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected' }
			] as tab}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id)}
					class="px-3 py-1.5 rounded-xl text-xs font-semibold whitespace-nowrap transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-[#5B4DFF] text-white shadow-xs'
						: 'bg-slate-100/80 text-slate-600 hover:bg-slate-200/70'}"
				>
					{tab.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Main Applications Table & Side Drawer Layout -->
	<div class="grid grid-cols-1 {selectedApp ? 'lg:grid-cols-12' : ''} gap-6 items-start">
		<!-- Table -->
		<div class="{selectedApp ? 'lg:col-span-7' : 'w-full'} bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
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
											onclick={() => (selectedApp = app)}
											class="h-8 px-2.5 rounded-lg text-xs font-semibold text-[#5B4DFF] hover:bg-violet-50 hover:text-[#5B4DFF] cursor-pointer"
										>
											<Eye class="w-3.5 h-3.5 mr-1" />
											{i18n.isBangla ? 'যাচাই' : 'Review'}
										</Button>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</div>

		<!-- Detail & Verification Drawer -->
		{#if selectedApp}
			{@const app = selectedApp}
			{@const badge = getStatusBadge(app.status)}
			<div class="lg:col-span-5 bg-white rounded-2xl border border-slate-200/80 shadow-sm p-5 space-y-5 sticky top-4">
				<!-- Drawer Header -->
				<div class="flex items-start justify-between gap-3 border-b border-slate-100 pb-4">
					<div>
						<div class="flex items-center gap-2">
							<h3 class="text-base font-bold text-slate-900">{app.full_name}</h3>
							<Badge class="{badge.bg} text-[10px] font-bold">{badge.label}</Badge>
						</div>
						<p class="text-xs font-mono text-slate-500 mt-0.5">{app.phone}</p>
					</div>
					<button
						type="button"
						onclick={() => (selectedApp = null)}
						class="w-7 h-7 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 flex items-center justify-center cursor-pointer text-sm font-bold"
					>
						✕
					</button>
				</div>

				<!-- Applicant Details Card -->
				<div class="grid grid-cols-2 gap-3 text-xs bg-slate-50/80 p-3.5 rounded-xl border border-slate-100">
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'যানবাহনের ধরন' : 'Vehicle Type'}</span>
						<span class="font-bold text-slate-800 capitalize">{app.vehicle_type || '—'}</span>
					</div>
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'যানবাহন নম্বর' : 'Vehicle Number'}</span>
						<span class="font-bold text-slate-800 font-mono">{app.vehicle_number || '—'}</span>
					</div>
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'License No'}</span>
						<span class="font-bold text-slate-800 font-mono">{app.license_number || '—'}</span>
					</div>
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'মেয়াদ উত্তীর্ণ' : 'License Expiry'}</span>
						<span class="font-bold text-slate-800 font-mono">
							{app.license_expiry ? new Date(app.license_expiry).toLocaleDateString() : '—'}
						</span>
					</div>
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'এনআইডি নম্বর' : 'NID Number'}</span>
						<span class="font-bold text-slate-800 font-mono">{app.nid_number || '—'}</span>
					</div>
					<div>
						<span class="text-slate-400 block text-[11px]">{i18n.isBangla ? 'সার্ভিস জোন / শহর' : 'Service City'}</span>
						<span class="font-bold text-slate-800">{app.city?.name || 'Dhaka'}</span>
					</div>
				</div>

				<!-- Verification Documents -->
				<div class="space-y-3">
					<h4 class="text-xs font-bold text-slate-800 uppercase tracking-wider flex items-center gap-1.5">
						<FileCheck class="w-3.5 h-3.5 text-[#5B4DFF]" />
						{i18n.isBangla ? 'সংযুক্ত ডকুমেন্টসমূহ (KYC)' : 'KYC Verification Documents'}
					</h4>

					<div class="grid grid-cols-2 gap-2.5">
						{#each [
							{ label: i18n.isBangla ? 'NID সামনে' : 'NID Front', url: app.nid_front_url, icon: CreditCard },
							{ label: i18n.isBangla ? 'NID পেছনে' : 'NID Back', url: app.nid_back_url, icon: CreditCard },
							{ label: i18n.isBangla ? 'ড্রাইভিং লাইসেন্স' : 'Driving License', url: app.license_url, icon: FileCheck },
							{ label: i18n.isBangla ? 'গাড়ির ছবি' : 'Vehicle Photo', url: app.vehicle_photo_url, icon: Camera },
							{ label: i18n.isBangla ? 'ভেরিফিকেশন সেলফি' : 'Verification Selfie', url: app.selfie_url, icon: Camera }
						] as doc}
							<div class="p-2.5 rounded-xl border border-slate-200/80 bg-white hover:border-slate-300 transition-colors flex flex-col justify-between gap-2">
								<div class="flex items-center gap-1.5 text-[11px] font-semibold text-slate-700">
									<doc.icon class="w-3 h-3 text-slate-500" />
									<span class="truncate">{doc.label}</span>
								</div>
								{#if doc.url}
									<a
										href={doc.url}
										target="_blank"
										rel="noreferrer"
										class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline"
									>
										<ExternalLink class="w-3 h-3" />
										{i18n.isBangla ? 'ডকুমেন্ট দেখুন' : 'View File'}
									</a>
								{:else}
									<span class="text-[11px] text-amber-600 font-semibold flex items-center gap-1">
										<AlertCircle class="w-3 h-3" />
										{i18n.isBangla ? 'আপলোড হয়নি' : 'Missing'}
									</span>
								{/if}
							</div>
						{/each}
					</div>
				</div>

				<!-- Rejection Reason if already rejected -->
				{#if app.rejection_reason}
					<div class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-800">
						<span class="font-bold block mb-0.5">{i18n.isBangla ? 'পূর্ববর্তী প্রত্যাখ্যানের কারণ:' : 'Rejection Reason:'}</span>
						{app.rejection_reason}
					</div>
				{/if}

				<!-- Action Controls -->
				{#if app.status !== 'approved'}
					<div class="space-y-3 pt-2 border-t border-slate-100">
						<div>
							<label for="reject-reason" class="text-xs font-semibold text-slate-700 block mb-1">
								{i18n.isBangla ? 'প্রত্যাখ্যানের কারণ (যদি বাদ দিতে চান):' : 'Rejection Reason (if rejecting):'}
							</label>
							<Input
								id="reject-reason"
								type="text"
								bind:value={rejectReason}
								placeholder={i18n.isBangla ? 'উদাঃ লাইসেন্সের মেয়াদ শেষ অথবা এনআইডি অস্পষ্ট' : 'e.g., Expired license or blurred NID'}
								class="h-9 text-xs rounded-xl"
							/>
						</div>

						<div class="flex items-center gap-2.5">
							<Button
								onclick={() => reviewApp(app, 'approve')}
								disabled={reviewing}
								class="flex-1 h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs gap-1.5 cursor-pointer shadow-xs"
							>
								<CheckCircle2 class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'অনুমোদন দিন' : 'Approve Rider'}
							</Button>

							<Button
								variant="outline"
								onclick={() => reviewApp(app, 'reject')}
								disabled={reviewing}
								class="h-9 rounded-xl border-rose-200 text-rose-700 hover:bg-rose-50 font-bold text-xs gap-1.5 cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5" />
								{i18n.isBangla ? 'প্রত্যাখ্যান' : 'Reject'}
							</Button>
						</div>
					</div>
				{:else}
					<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs text-emerald-800 flex items-center gap-2">
						<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
						<span>
							{i18n.isBangla
								? 'এই রাইডার অনুমোদিত ও ফ্লিটে সক্রিয় করা হয়েছে।'
								: 'This rider has been approved and is active in the fleet.'}
						</span>
					</div>
				{/if}
			</div>
		{/if}
	</div>
</div>
