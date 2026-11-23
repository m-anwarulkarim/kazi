<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		CheckCircle2,
		XCircle,
		Clock,
		RefreshCw,
		ThumbsUp,
		ThumbsDown,
		Shield,
		X,
		Save
	} from 'lucide-svelte';

	interface ApprovalRequest {
		id: string;
		request_type: string;
		title: string;
		description?: string;
		amount: number;
		status: string;
		required_approvals: number;
		current_approvals: number;
		requester?: { name: string; phone: string };
		votes?: Array<{ voter?: { name: string }; vote: string; comment?: string }>;
		created_at: string;
	}

	let requests = $state<ApprovalRequest[]>([]);
	let loading = $state(true);
	let statusFilter = $state('');
	let showForm = $state(false);
	let voteComment = $state('');

	let form = $state({
		request_type: 'payout_release',
		title: '',
		description: '',
		amount: 0,
		required_approvals: 2
	});

	async function loadRequests() {
		loading = true;
		try {
			const params = statusFilter ? `?status=${statusFilter}` : '';
			const res = await api.get(`/admin/approvals${params}`);
			requests = (res.data as ApprovalRequest[]) || [];
		} catch {
			toast.error(i18n.isBangla ? 'অ্যাপ্রুভাল রিকোয়েস্ট লোড ব্যর্থ' : 'Failed to load approval requests');
		} finally {
			loading = false;
		}
	}

	async function createRequest() {
		try {
			await api.post('/admin/approvals', form);
			toast.success(i18n.isBangla ? 'অ্যাপ্রুভাল রিকোয়েস্ট তৈরি হয়েছে' : 'Approval request created successfully');
			showForm = false;
			form = { request_type: 'payout_release', title: '', description: '', amount: 0, required_approvals: 2 };
			await loadRequests();
		} catch {
			toast.error(i18n.isBangla ? 'তৈরি করতে ব্যর্থ' : 'Failed to create request');
		}
	}

	async function vote(id: string, decision: 'approve' | 'reject') {
		try {
			await api.post(`/admin/approvals/${id}/vote`, { vote: decision, comment: voteComment });
			toast.success(decision === 'approve' ? (i18n.isBangla ? 'অনুমোদন দেওয়া হয়েছে' : 'Request approved') : (i18n.isBangla ? 'প্রত্যাখ্যান করা হয়েছে' : 'Request rejected'));
			voteComment = '';
			await loadRequests();
		} catch {
			toast.error(i18n.isBangla ? 'ভোট দিতে ব্যর্থ' : 'Failed to submit vote');
		}
	}

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-700',
		approved: 'bg-emerald-100 text-emerald-700',
		rejected: 'bg-rose-100 text-rose-700',
		expired: 'bg-slate-100 text-slate-500'
	};

	function getTypeLabel(type: string): string {
		switch (type) {
			case 'payout_release':
				return i18n.isBangla ? 'পে-আউট রিলিজ' : 'Payout Release';
			case 'merchant_ban':
				return i18n.isBangla ? 'মার্চেন্ট ব্যান' : 'Merchant Ban';
			case 'large_refund':
				return i18n.isBangla ? 'বড় রিফান্ড' : 'Large Refund';
			case 'pricing_change':
				return i18n.isBangla ? 'প্রাইসিং পরিবর্তন' : 'Pricing Change';
			default:
				return type;
		}
	}

	function getStatusLabel(status: string): string {
		switch (status) {
			case 'pending':
				return i18n.isBangla ? 'পেন্ডিং' : 'Pending';
			case 'approved':
				return i18n.isBangla ? 'অনুমোদিত' : 'Approved';
			case 'rejected':
				return i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected';
			case 'expired':
				return i18n.isBangla ? 'মেয়াদোত্তীর্ণ' : 'Expired';
			default:
				return status;
		}
	}

	onMount(loadRequests);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'অ্যাপ্রুভাল ওয়ার্কফ্লো | KAZI Admin' : 'Approval Workflows | KAZI Admin'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-blue-100 flex items-center justify-center">
				<Shield class="w-5 h-5 text-blue-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">{i18n.isBangla ? 'অ্যাপ্রুভাল ওয়ার্কফ্লো' : 'Approval Workflows'}</h2>
				<p class="text-sm text-slate-500">{i18n.isBangla ? 'মাল্টি-অ্যাডমিন অনুমোদন সিস্টেম' : 'Multi-admin governance & approval system'}</p>
			</div>
		</div>
		<div class="flex gap-2">
			<select bind:value={statusFilter} onchange={loadRequests} class="h-9 rounded-md border border-input bg-background px-3 text-sm">
				<option value="">{i18n.isBangla ? 'সব স্ট্যাটাস' : 'All Status'}</option>
				<option value="pending">{i18n.isBangla ? 'পেন্ডিং' : 'Pending'}</option>
				<option value="approved">{i18n.isBangla ? 'অনুমোদিত' : 'Approved'}</option>
				<option value="rejected">{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}</option>
			</select>
			<Button variant="outline" size="sm" onclick={loadRequests}>
				<RefreshCw class="w-4 h-4" />
			</Button>
			<Button size="sm" onclick={() => { showForm = true; }}>
				<Plus class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'নতুন রিকোয়েস্ট' : 'New Request'}
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card>
			<CardHeader><CardTitle>{i18n.isBangla ? 'নতুন অ্যাপ্রুভাল রিকোয়েস্ট' : 'New Approval Request'}</CardTitle></CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label for="approval-type-select" class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'ধরন' : 'Type'}</label>
						<select id="approval-type-select" bind:value={form.request_type} class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm">
							<option value="payout_release">{i18n.isBangla ? 'পে-আউট রিলিজ' : 'Payout Release'}</option>
							<option value="merchant_ban">{i18n.isBangla ? 'মার্চেন্ট ব্যান' : 'Merchant Ban'}</option>
							<option value="large_refund">{i18n.isBangla ? 'বড় রিফান্ড' : 'Large Refund'}</option>
							<option value="pricing_change">{i18n.isBangla ? 'প্রাইসিং পরিবর্তন' : 'Pricing Change'}</option>
						</select>
					</div>
					<div>
						<label for="approval-required-input" class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'প্রয়োজনীয় অনুমোদন' : 'Required Approvals'}</label>
						<Input id="approval-required-input" type="number" bind:value={form.required_approvals} min={1} max={5} />
					</div>
					<div class="md:col-span-2">
						<label for="approval-title-input" class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'শিরোনাম' : 'Title'}</label>
						<Input id="approval-title-input" bind:value={form.title} placeholder={i18n.isBangla ? 'রিকোয়েস্টের বিষয়' : 'Request subject/title'} />
					</div>
					<div>
						<label for="approval-amount-input" class="text-sm font-medium text-slate-700 mb-1 block">{i18n.isBangla ? 'পরিমাণ (পয়সা)' : 'Amount (Paisa)'}</label>
						<Input id="approval-amount-input" type="number" bind:value={form.amount} min={0} />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={createRequest}><Save class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'সাবমিট' : 'Submit'}</Button>
					<Button variant="outline" onclick={() => { showForm = false; }}><X class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'বাতিল' : 'Cancel'}</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if requests.length === 0}
		<Card>
			<CardContent class="text-center py-12 text-slate-500">
				<Shield class="w-12 h-12 mx-auto mb-3 text-slate-300" />
				{i18n.isBangla ? 'কোনো অ্যাপ্রুভাল রিকোয়েস্ট নেই' : 'No approval requests found'}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-4">
			{#each requests as req}
				<Card>
					<CardContent class="p-5">
						<div class="flex items-start justify-between">
							<div>
								<div class="flex items-center gap-2 mb-1">
									<Badge class={statusColors[req.status] || 'bg-slate-100 text-slate-600'}>
										{getStatusLabel(req.status)}
									</Badge>
									<Badge variant="outline">{getTypeLabel(req.request_type)}</Badge>
								</div>
								<h3 class="font-bold text-slate-900">{req.title}</h3>
								<p class="text-sm text-slate-500 mt-1">
									{i18n.isBangla ? 'রিকোয়েস্টার' : 'Requester'}: {req.requester?.name || req.requester?.phone || '—'} •
									{i18n.isBangla ? 'পরিমাণ' : 'Amount'}: ৳{(req.amount / 100).toFixed(2)} •
									{i18n.isBangla ? 'অনুমোদন' : 'Approvals'}: {req.current_approvals}/{req.required_approvals}
								</p>
							</div>
							{#if req.status === 'pending'}
								<div class="flex gap-2">
									<Button size="sm" class="bg-emerald-600 hover:bg-emerald-700" onclick={() => vote(req.id, 'approve')}>
										<ThumbsUp class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'অনুমোদন' : 'Approve'}
									</Button>
									<Button size="sm" variant="destructive" onclick={() => vote(req.id, 'reject')}>
										<ThumbsDown class="w-4 h-4 mr-1" /> {i18n.isBangla ? 'প্রত্যাখ্যান' : 'Reject'}
									</Button>
								</div>
							{/if}
						</div>

						{#if req.votes && req.votes.length > 0}
							<div class="mt-3 pt-3 border-t border-slate-100">
								<p class="text-xs font-semibold text-slate-500 mb-2">{i18n.isBangla ? 'ভোটসমূহ:' : 'Votes:'}</p>
								<div class="flex flex-wrap gap-2">
									{#each req.votes as v}
										<Badge variant={v.vote === 'approve' ? 'default' : 'destructive'} class="text-xs">
											{v.voter?.name || '—'}: {v.vote === 'approve' ? (i18n.isBangla ? 'অনুমোদন' : 'Approved') : (i18n.isBangla ? 'প্রত্যাখ্যান' : 'Rejected')}
										</Badge>
									{/each}
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
