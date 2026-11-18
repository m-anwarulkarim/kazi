<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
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
		Building2
	} from 'lucide-svelte';

	interface MerchantApp {
		id: string;
		user_id: string;
		business_name: string;
		business_type: string;
		trade_license?: string;
		tin_number?: string;
		nid_number?: string;
		bank_name?: string;
		bank_account?: string;
		mfs_provider?: string;
		mfs_number?: string;
		status: string;
		rejection_reason?: string;
		created_at: string;
	}

	let apps = $state<MerchantApp[]>([]);
	let loading = $state(true);
	let statusFilter = $state('');
	let selectedApp = $state<MerchantApp | null>(null);
	let reviewing = $state(false);
	let rejectReason = $state('');

	async function loadApps() {
		loading = true;
		try {
			const params = statusFilter ? `?status=${statusFilter}` : '';
			const res = await api.get(`/admin/merchant-applications${params}`);
			apps = (res.data as MerchantApp[]) || [];
		} catch {
			toast.error('আবেদন লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function reviewApp(app: MerchantApp, action: 'approve' | 'reject') {
		if (action === 'reject' && !rejectReason.trim()) {
			toast.error('প্রত্যাখ্যানের কারণ লিখুন');
			return;
		}
		reviewing = true;
		try {
			const res = await api.post('/restaurants/onboarding/review', {
				application_id: app.id,
				action,
				reason: action === 'reject' ? rejectReason.trim() : ''
			});
			if (res.success) {
				toast.success(action === 'approve' ? 'মার্চেন্ট আবেদন অনুমোদিত হয়েছে!' : 'আবেদন প্রত্যাখ্যাত হয়েছে');
				rejectReason = '';
				selectedApp = null;
				await loadApps();
			} else {
				toast.error(res.error || 'রিভিউ সংরক্ষণ ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			reviewing = false;
		}
	}

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-700',
		documents_uploaded: 'bg-blue-100 text-blue-700',
		under_review: 'bg-violet-100 text-violet-700',
		approved: 'bg-emerald-100 text-emerald-700',
		rejected: 'bg-rose-100 text-rose-700'
	};

	const statusLabels: Record<string, string> = {
		pending: 'পেন্ডিং',
		documents_uploaded: 'ডকুমেন্ট আপলোড',
		under_review: 'রিভিউতে',
		approved: 'অনুমোদিত',
		rejected: 'প্রত্যাখ্যাত'
	};

	let pendingCount = $derived(apps.filter(a => a.status === 'pending' || a.status === 'documents_uploaded').length);

	onMount(loadApps);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-teal-100 flex items-center justify-center">
				<Building2 class="w-5 h-5 text-teal-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">মার্চেন্ট আবেদন</h2>
				<p class="text-sm text-slate-500">KYB অনবোর্ডিং রিভিউ</p>
			</div>
			{#if pendingCount > 0}
				<Badge class="bg-amber-100 text-amber-700">{pendingCount} অপেক্ষমাণ</Badge>
			{/if}
		</div>
		<div class="flex gap-2">
			<select bind:value={statusFilter} onchange={loadApps} class="h-9 rounded-md border border-input bg-background px-3 text-sm">
				<option value="">সব</option>
				<option value="pending">পেন্ডিং</option>
				<option value="documents_uploaded">ডকুমেন্ট আপলোড</option>
				<option value="under_review">রিভিউতে</option>
				<option value="approved">অনুমোদিত</option>
				<option value="rejected">প্রত্যাখ্যাত</option>
			</select>
			<Button variant="outline" size="sm" onclick={loadApps}>
				<RefreshCw class="w-4 h-4" />
			</Button>
		</div>
	</div>

	<!-- Summary -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		{#each ['pending', 'documents_uploaded', 'approved', 'rejected'] as s}
			{@const count = apps.filter(a => a.status === s).length}
			<Card>
				<CardContent class="p-4 text-center">
					<p class="text-xs text-slate-500">{statusLabels[s]}</p>
					<p class="text-2xl font-bold text-slate-900 mt-1">{count}</p>
				</CardContent>
			</Card>
		{/each}
	</div>

	{#if selectedApp}
		<Card class="border-[#5B4DFF]">
			<CardContent class="p-5">
				<div class="flex items-center justify-between mb-4">
					<h3 class="font-bold text-slate-900">আবেদন বিবরণ — {selectedApp.business_name}</h3>
					<Button variant="outline" size="sm" onclick={() => { selectedApp = null; }}>বন্ধ</Button>
				</div>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
					<div><span class="text-slate-500">ব্যবসার ধরন:</span> <span class="font-medium">{selectedApp.business_type}</span></div>
					<div><span class="text-slate-500">ট্রেড লাইসেন্স:</span> <span class="font-medium">{selectedApp.trade_license || '—'}</span></div>
					<div><span class="text-slate-500">TIN:</span> <span class="font-medium">{selectedApp.tin_number || '—'}</span></div>
					<div><span class="text-slate-500">NID:</span> <span class="font-medium">{selectedApp.nid_number || '—'}</span></div>
					<div><span class="text-slate-500">ব্যাংক:</span> <span class="font-medium">{selectedApp.bank_name || '—'} / {selectedApp.bank_account || '—'}</span></div>
					<div><span class="text-slate-500">MFS:</span> <span class="font-medium">{selectedApp.mfs_provider || '—'} / {selectedApp.mfs_number || '—'}</span></div>
					{#if selectedApp.rejection_reason}
						<div class="md:col-span-2 p-3 bg-rose-50 rounded-lg">
							<span class="text-rose-600 font-medium">প্রত্যাখ্যানের কারণ:</span> {selectedApp.rejection_reason}
						</div>
					{/if}
				</div>

				{#if selectedApp.status !== 'approved' && selectedApp.status !== 'rejected'}
					<div class="mt-5 pt-4 border-t border-slate-100 flex flex-wrap items-center gap-3">
						<input
							bind:value={rejectReason}
							placeholder="প্রত্যাখ্যান করলে কারণ লিখুন..."
							class="flex-1 min-w-[200px] h-9 px-3 rounded-lg border border-slate-200 text-xs"
						/>
						<Button size="sm" disabled={reviewing} onclick={() => selectedApp && reviewApp(selectedApp, 'approve')} class="bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
							<CheckCircle2 class="w-4 h-4 mr-1" /> অনুমোদন করুন
						</Button>
						<Button size="sm" variant="outline" disabled={reviewing} onclick={() => selectedApp && reviewApp(selectedApp, 'reject')} class="text-rose-600 border-rose-200 hover:bg-rose-50 text-xs font-bold cursor-pointer">
							<XCircle class="w-4 h-4 mr-1" /> প্রত্যাখ্যান করুন
						</Button>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}

	<Card>
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-12">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if apps.length === 0}
				<div class="text-center py-12 text-slate-500">
					<Store class="w-12 h-12 mx-auto mb-3 text-slate-300" />
					কোনো মার্চেন্ট আবেদন নেই
				</div>
			{:else}
				<Table.Root>
					<Table.Header>
						<Table.Row>
							<Table.Head>ব্যবসার নাম</Table.Head>
							<Table.Head>ধরন</Table.Head>
							<Table.Head>ট্রেড লাইসেন্স</Table.Head>
							<Table.Head>স্ট্যাটাস</Table.Head>
							<Table.Head>তারিখ</Table.Head>
							<Table.Head class="text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each apps as app}
							<Table.Row>
								<Table.Cell class="font-medium">{app.business_name}</Table.Cell>
								<Table.Cell><Badge variant="outline">{app.business_type}</Badge></Table.Cell>
								<Table.Cell class="text-sm">{app.trade_license || '—'}</Table.Cell>
								<Table.Cell>
									<Badge class={statusColors[app.status] || 'bg-slate-100 text-slate-600'}>
										{statusLabels[app.status] || app.status}
									</Badge>
								</Table.Cell>
								<Table.Cell class="text-sm text-slate-500">{new Date(app.created_at).toLocaleDateString('bn-BD')}</Table.Cell>
								<Table.Cell class="text-right">
									<Button variant="ghost" size="icon" onclick={() => { selectedApp = app; }}>
										<Eye class="w-4 h-4" />
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			{/if}
		</CardContent>
	</Card>
</div>
