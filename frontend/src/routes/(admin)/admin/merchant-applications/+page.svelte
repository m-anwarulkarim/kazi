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
		ExternalLink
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
	let reviewing = $state(false);
	let rejectReason = $state('');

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
		} catch {
			toast.error(i18n.isBangla ? 'আবেদন লোড ব্যর্থ হয়েছে' : 'Failed to load merchant applications');
		} finally {
			loading = false;
		}
	}

	async function reviewApp(app: MerchantApp, action: 'approve' | 'reject' | 'under_review') {
		if (action === 'reject' && !rejectReason.trim()) {
			toast.error(i18n.isBangla ? 'প্রত্যাখ্যানের কারণ লিখুন' : 'Please enter a rejection reason');
			return;
		}
		reviewing = true;
		try {
			const res = await api.post(`/admin/merchant-applications/${app.id}/review`, {
				action,
				reason: action === 'reject' ? rejectReason.trim() : ''
			});
			if (res.success) {
				if (action === 'approve') {
					toast.success(
						i18n.isBangla
							? 'মার্চেন্ট আবেদন অনুমোদিত ও স্টোর তৈরি হয়েছে!'
							: 'Merchant application approved and store created!'
					);
				} else if (action === 'under_review') {
					toast.success(i18n.isBangla ? 'আবেদনটি রিভিউতে নেওয়া হয়েছে' : 'Application marked as under review');
				} else {
					toast.success(i18n.isBangla ? 'আবেদন প্রত্যাখ্যাত হয়েছে' : 'Application rejected');
				}
				rejectReason = '';
				if (action !== 'under_review') selectedApp = null;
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

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-50 text-amber-700 border-amber-200',
		documents_uploaded: 'bg-blue-50 text-blue-700 border-blue-200',
		under_review: 'bg-violet-50 text-[#5B4DFF] border-violet-200',
		approved: 'bg-emerald-50 text-emerald-700 border-emerald-200',
		rejected: 'bg-rose-50 text-rose-700 border-rose-200'
	};

	function getStatusLabel(status: string): string {
		switch (status) {
			case 'pending':
				return i18n.isBangla ? 'পেন্ডিং' : 'Pending';
			case 'documents_uploaded':
				return i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded';
			case 'under_review':
				return i18n.isBangla ? 'রিভিউতে' : 'Under Review';
			case 'approved':
				return i18n.isBangla ? 'অনুমোদিত' : 'Approved';
			case 'rejected':
				return i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected';
			default:
				return status;
		}
	}

	// Counts computed across ALL applications so filtering never zeroes out summary cards
	let pendingCount = $derived(
		allApps.filter((a) => a.status === 'pending' || a.status === 'documents_uploaded' || a.status === 'under_review').length
	);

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

	onMount(loadApps);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'মার্চেন্ট আবেদন (KYB)' : 'Merchant Applications (KYB)'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-teal-50 border border-teal-200/70 flex items-center justify-center text-teal-600">
				<Building2 class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2">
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

		<div class="flex items-center gap-2">
			<select
				bind:value={statusFilter}
				class="h-9 rounded-xl border border-slate-200/80 bg-white px-3 text-xs font-semibold text-slate-700"
			>
				<option value="">{i18n.isBangla ? 'সব স্ট্যাটাস' : 'All Statuses'}</option>
				<option value="pending">{i18n.isBangla ? 'পেন্ডিং' : 'Pending'}</option>
				<option value="documents_uploaded">{i18n.isBangla ? 'ডকুমেন্ট আপলোড' : 'Docs Uploaded'}</option>
				<option value="under_review">{i18n.isBangla ? 'রিভিউতে' : 'Under Review'}</option>
				<option value="approved">{i18n.isBangla ? 'অনুমোদিত' : 'Approved'}</option>
				<option value="rejected">{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}</option>
			</select>
			<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 h-9 px-3 text-xs" onclick={loadApps} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- Summary Cards (computed across unfiltered allApps) -->
	<div class="grid grid-cols-2 sm:grid-cols-5 gap-4">
		{#each ['pending', 'documents_uploaded', 'under_review', 'approved', 'rejected'] as s}
			{@const count = allApps.filter((a) => a.status === s).length}
			<button
				type="button"
				onclick={() => (statusFilter = statusFilter === s ? '' : s)}
				class="text-left bg-white rounded-2xl p-4 border transition-colors cursor-pointer {statusFilter === s
					? 'border-[#5B4DFF] bg-violet-50/30'
					: 'border-slate-200/80 hover:border-slate-300'}"
			>
				<div class="text-[11px] font-semibold text-slate-500">{getStatusLabel(s)}</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(count)}</div>
			</button>
		{/each}
	</div>

	<!-- Selected Application KYB Inspection Drawer -->
	{#if selectedApp}
		<Card class="rounded-2xl border-[#5B4DFF]/40 shadow-xs bg-white">
			<CardContent class="p-6 space-y-5">
				<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pb-4 border-b border-slate-100">
					<div>
						<div class="flex items-center gap-2 flex-wrap">
							<h3 class="text-base font-bold text-slate-900">{selectedApp.business_name}</h3>
							<Badge class="text-[11px] font-bold border {statusColors[selectedApp.status] || 'bg-slate-100 text-slate-600'}">
								{getStatusLabel(selectedApp.status)}
							</Badge>
						</div>
						<div class="flex items-center gap-4 mt-1.5 text-xs text-slate-500 flex-wrap">
							{#if selectedApp.applicant_name}
								<span class="inline-flex items-center gap-1"><User class="w-3.5 h-3.5 text-slate-400" />{selectedApp.applicant_name}</span>
							{/if}
							{#if selectedApp.applicant_phone}
								<span class="inline-flex items-center gap-1"><Phone class="w-3.5 h-3.5 text-slate-400" />{selectedApp.applicant_phone}</span>
							{/if}
							{#if selectedApp.applicant_email}
								<span class="inline-flex items-center gap-1"><Mail class="w-3.5 h-3.5 text-slate-400" />{selectedApp.applicant_email}</span>
							{/if}
						</div>
					</div>
					<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 text-xs self-start" onclick={() => { selectedApp = null; }}>
						{i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					</Button>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-3 gap-4 text-xs">
					<div class="p-3.5 rounded-xl bg-slate-50/80 border border-slate-200/60 space-y-1.5">
						<div class="text-[11px] font-bold text-slate-400 uppercase">{i18n.isBangla ? 'ব্যবসা ও কর তথ্য' : 'Business & Tax'}</div>
						<div><span class="text-slate-500">{i18n.isBangla ? 'ধরন:' : 'Type:'}</span> <span class="font-semibold text-slate-900">{selectedApp.business_type}</span></div>
						<div><span class="text-slate-500">{i18n.isBangla ? 'ট্রেড লাইসেন্স:' : 'Trade License:'}</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.trade_license || '—'}</span></div>
						<div><span class="text-slate-500">TIN:</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.tin_number || '—'}</span></div>
						<div><span class="text-slate-500">NID:</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.nid_number || '—'}</span></div>
					</div>

					<div class="p-3.5 rounded-xl bg-slate-50/80 border border-slate-200/60 space-y-1.5">
						<div class="text-[11px] font-bold text-slate-400 uppercase">{i18n.isBangla ? 'ব্যাংক ও MFS সেটেলমেন্ট' : 'Bank & MFS Payout'}</div>
						<div><span class="text-slate-500">{i18n.isBangla ? 'ব্যাংক:' : 'Bank:'}</span> <span class="font-semibold text-slate-900">{selectedApp.bank_name || '—'}</span></div>
						<div><span class="text-slate-500">{i18n.isBangla ? 'অ্যাকাউন্ট:' : 'Account:'}</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.bank_account || '—'}</span></div>
						<div><span class="text-slate-500">{i18n.isBangla ? 'রাউটিং:' : 'Routing:'}</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.bank_routing || '—'}</span></div>
						<div><span class="text-slate-500">MFS:</span> <span class="font-mono font-semibold text-slate-900">{selectedApp.mfs_provider || '—'} / {selectedApp.mfs_number || '—'}</span></div>
					</div>

					<div class="p-3.5 rounded-xl bg-slate-50/80 border border-slate-200/60 space-y-2">
						<div class="text-[11px] font-bold text-slate-400 uppercase">{i18n.isBangla ? 'আপলোডকৃত KYB ডকুমেন্ট' : 'Uploaded KYB Documents'}</div>
						{#if selectedDocs.length === 0}
							<div class="text-slate-400 italic">{i18n.isBangla ? 'কোনো ডকুমেন্ট আপলোড হয়নি' : 'No documents uploaded'}</div>
						{:else}
							<div class="space-y-1.5">
								{#each selectedDocs as doc}
									<a
										href={doc.url}
										target="_blank"
										rel="noopener noreferrer"
										class="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white border border-slate-200/80 hover:border-[#5B4DFF] text-[#5B4DFF] font-semibold transition-colors"
									>
										<span class="inline-flex items-center gap-1.5 truncate">
											<FileText class="w-3.5 h-3.5 shrink-0" />
											<span class="truncate">{doc.key.replace(/_/g, ' ')}</span>
										</span>
										<ExternalLink class="w-3 h-3 shrink-0" />
									</a>
								{/each}
							</div>
						{/if}
					</div>
				</div>

				{#if selectedApp.rejection_reason}
					<div class="p-3.5 bg-rose-50 border border-rose-200/70 rounded-xl text-xs">
						<span class="text-rose-700 font-bold">{i18n.isBangla ? 'প্রত্যাখ্যানের কারণ:' : 'Rejection Reason:'}</span>
						<span class="text-rose-800 ml-1">{selectedApp.rejection_reason}</span>
					</div>
				{/if}

				{#if selectedApp.status !== 'approved' && selectedApp.status !== 'rejected'}
					<div class="pt-4 border-t border-slate-100 flex flex-wrap items-center gap-2.5">
						<Input
							bind:value={rejectReason}
							placeholder={i18n.isBangla ? 'প্রত্যাখ্যান করলে কারণ লিখুন...' : 'Enter rejection reason (required to reject)...'}
							class="flex-1 min-w-[220px] h-9 text-xs rounded-xl border-slate-200/80"
						/>
						{#if selectedApp.status !== 'under_review'}
							<Button
								size="sm"
								variant="outline"
								disabled={reviewing}
								onclick={() => selectedApp && reviewApp(selectedApp, 'under_review')}
								class="rounded-xl border-violet-200 text-[#5B4DFF] hover:bg-violet-50 text-xs font-semibold h-9"
							>
								<Clock class="w-3.5 h-3.5 mr-1.5" />
								{i18n.isBangla ? 'রিভিউতে নিন' : 'Mark Under Review'}
							</Button>
						{/if}
						<Button
							size="sm"
							disabled={reviewing}
							onclick={() => selectedApp && reviewApp(selectedApp, 'approve')}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold h-9"
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
							{i18n.isBangla ? 'অনুমোদন ও স্টোর তৈরি' : 'Approve & Create Store'}
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={reviewing}
							onclick={() => selectedApp && reviewApp(selectedApp, 'reject')}
							class="rounded-xl text-rose-600 border-rose-200 hover:bg-rose-50 text-xs font-bold h-9"
						>
							<XCircle class="w-3.5 h-3.5 mr-1.5" />
							{i18n.isBangla ? 'প্রত্যাখ্যান' : 'Reject'}
						</Button>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}

	<!-- Applications Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="px-5 py-3.5 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
			<div class="text-xs font-semibold text-slate-500">
				{i18n.isBangla
					? `মোট ${formatNumber(filteredApps.length)}টি আবেদন দেখানো হচ্ছে`
					: `Showing ${formatNumber(filteredApps.length)} application(s)`}
			</div>
			<div class="relative w-full sm:w-72">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<Input
					type="text"
					bind:value={searchQuery}
					placeholder={i18n.isBangla ? 'ব্যবসা, আবেদনকারী বা লাইসেন্স খুঁজুন...' : 'Search business, applicant, or license...'}
					class="pl-8 h-9 text-xs rounded-xl border-slate-200/80 bg-slate-50/70 focus:bg-white"
				/>
			</div>
		</div>
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-14">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if filteredApps.length === 0}
				<div class="text-center py-14 px-6">
					<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Store class="w-6 h-6" />
					</div>
					<h3 class="text-sm font-bold text-slate-700">
						{i18n.isBangla ? 'কোনো মার্চেন্ট আবেদন পাওয়া যায়নি' : 'No Merchant Applications Found'}
					</h3>
					<p class="text-xs text-slate-400 mt-1">
						{i18n.isBangla
							? 'নতুন মার্চেন্টরা অনবোর্ডিং ফর্ম জমা দিলে এখানে রিভিউর জন্য প্রদর্শিত হবে।'
							: 'When new merchants submit KYB onboarding applications, they will appear here for review.'}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header class="bg-slate-50/80 border-b border-slate-100">
							<Table.Row>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ব্যবসা ও আবেদনকারী' : 'Business & Applicant'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ধরন' : 'Type'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ট্রেড লাইসেন্স / ডক্স' : 'License / Docs'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'তারিখ' : 'Submitted'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600 text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Review'}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each filteredApps as app}
								{@const docCount = parseDocuments(app.documents).length}
								<Table.Row class="hover:bg-slate-50/50">
									<Table.Cell>
										<div class="font-bold text-xs text-slate-900">{app.business_name}</div>
										<div class="text-[11px] text-slate-400 mt-0.5">
											{[app.applicant_name, app.applicant_phone].filter(Boolean).join(' • ') || app.user_id.slice(0, 8)}
										</div>
									</Table.Cell>
									<Table.Cell>
										<Badge variant="outline" class="border-slate-200 text-slate-700 text-[11px]">{app.business_type}</Badge>
									</Table.Cell>
									<Table.Cell class="text-xs">
										<div class="font-mono text-slate-700">{app.trade_license || '—'}</div>
										<div class="text-[10px] text-slate-400 mt-0.5">
											{formatNumber(docCount)} {i18n.isBangla ? 'টি ডকুমেন্ট' : 'doc(s)'}
										</div>
									</Table.Cell>
									<Table.Cell>
										<Badge class="text-[11px] font-bold border {statusColors[app.status] || 'bg-slate-100 text-slate-600'}">
											{getStatusLabel(app.status)}
										</Badge>
									</Table.Cell>
									<Table.Cell class="text-xs text-slate-500 whitespace-nowrap">
										{new Date(app.created_at).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short', year: 'numeric' })}
									</Table.Cell>
									<Table.Cell class="text-right">
										<Button
											variant="outline"
											size="sm"
											class="rounded-xl border-slate-200/80 h-8 px-2.5 text-xs hover:text-[#5B4DFF] hover:border-[#5B4DFF]"
											onclick={() => { selectedApp = app; rejectReason = ''; }}
										>
											<Eye class="w-3.5 h-3.5 mr-1" />
											<span>{i18n.isBangla ? 'দেখুন' : 'Inspect'}</span>
										</Button>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
