<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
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
			toast.error('অ্যাপ্রুভাল রিকোয়েস্ট লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function createRequest() {
		try {
			await api.post('/admin/approvals', form);
			toast.success('অ্যাপ্রুভাল রিকোয়েস্ট তৈরি হয়েছে');
			showForm = false;
			form = { request_type: 'payout_release', title: '', description: '', amount: 0, required_approvals: 2 };
			await loadRequests();
		} catch {
			toast.error('তৈরি করতে ব্যর্থ');
		}
	}

	async function vote(id: string, decision: 'approve' | 'reject') {
		try {
			await api.post(`/admin/approvals/${id}/vote`, { vote: decision, comment: voteComment });
			toast.success(decision === 'approve' ? 'অনুমোদন দেওয়া হয়েছে' : 'প্রত্যাখ্যান করা হয়েছে');
			voteComment = '';
			await loadRequests();
		} catch {
			toast.error('ভোট দিতে ব্যর্থ');
		}
	}

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-700',
		approved: 'bg-emerald-100 text-emerald-700',
		rejected: 'bg-rose-100 text-rose-700',
		expired: 'bg-slate-100 text-slate-500'
	};

	const typeLabels: Record<string, string> = {
		payout_release: 'পে-আউট রিলিজ',
		merchant_ban: 'মার্চেন্ট ব্যান',
		large_refund: 'বড় রিফান্ড',
		pricing_change: 'প্রাইসিং পরিবর্তন'
	};

	onMount(loadRequests);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-blue-100 flex items-center justify-center">
				<Shield class="w-5 h-5 text-blue-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">অ্যাপ্রুভাল ওয়ার্কফ্লো</h2>
				<p class="text-sm text-slate-500">মাল্টি-অ্যাডমিন অনুমোদন সিস্টেম</p>
			</div>
		</div>
		<div class="flex gap-2">
			<select bind:value={statusFilter} onchange={loadRequests} class="h-9 rounded-md border border-input bg-background px-3 text-sm">
				<option value="">সব স্ট্যাটাস</option>
				<option value="pending">পেন্ডিং</option>
				<option value="approved">অনুমোদিত</option>
				<option value="rejected">প্রত্যাখ্যাত</option>
			</select>
			<Button variant="outline" size="sm" onclick={loadRequests}>
				<RefreshCw class="w-4 h-4" />
			</Button>
			<Button size="sm" onclick={() => { showForm = true; }}>
				<Plus class="w-4 h-4 mr-1" /> নতুন রিকোয়েস্ট
			</Button>
		</div>
	</div>

	{#if showForm}
		<Card>
			<CardHeader><CardTitle>নতুন অ্যাপ্রুভাল রিকোয়েস্ট</CardTitle></CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">ধরন</label>
						<select bind:value={form.request_type} class="w-full h-10 rounded-md border border-input bg-background px-3 text-sm">
							<option value="payout_release">পে-আউট রিলিজ</option>
							<option value="merchant_ban">মার্চেন্ট ব্যান</option>
							<option value="large_refund">বড় রিফান্ড</option>
							<option value="pricing_change">প্রাইসিং পরিবর্তন</option>
						</select>
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">প্রয়োজনীয় অনুমোদন</label>
						<Input type="number" bind:value={form.required_approvals} min={1} max={5} />
					</div>
					<div class="md:col-span-2">
						<label class="text-sm font-medium text-slate-700 mb-1 block">শিরোনাম</label>
						<Input bind:value={form.title} placeholder="রিকোয়েস্টের বিষয়" />
					</div>
					<div>
						<label class="text-sm font-medium text-slate-700 mb-1 block">পরিমাণ (পয়সা)</label>
						<Input type="number" bind:value={form.amount} min={0} />
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={createRequest}><Save class="w-4 h-4 mr-1" /> সাবমিট</Button>
					<Button variant="outline" onclick={() => { showForm = false; }}><X class="w-4 h-4 mr-1" /> বাতিল</Button>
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
				কোনো অ্যাপ্রুভাল রিকোয়েস্ট নেই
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
										{req.status === 'pending' ? 'পেন্ডিং' : req.status === 'approved' ? 'অনুমোদিত' : 'প্রত্যাখ্যাত'}
									</Badge>
									<Badge variant="outline">{typeLabels[req.request_type] || req.request_type}</Badge>
								</div>
								<h3 class="font-bold text-slate-900">{req.title}</h3>
								<p class="text-sm text-slate-500 mt-1">
									রিকোয়েস্টার: {req.requester?.name || req.requester?.phone || '—'} •
									পরিমাণ: ৳{(req.amount / 100).toFixed(2)} •
									অনুমোদন: {req.current_approvals}/{req.required_approvals}
								</p>
							</div>
							{#if req.status === 'pending'}
								<div class="flex gap-2">
									<Button size="sm" class="bg-emerald-600 hover:bg-emerald-700" onclick={() => vote(req.id, 'approve')}>
										<ThumbsUp class="w-4 h-4 mr-1" /> অনুমোদন
									</Button>
									<Button size="sm" variant="destructive" onclick={() => vote(req.id, 'reject')}>
										<ThumbsDown class="w-4 h-4 mr-1" /> প্রত্যাখ্যান
									</Button>
								</div>
							{/if}
						</div>

						{#if req.votes && req.votes.length > 0}
							<div class="mt-3 pt-3 border-t border-slate-100">
								<p class="text-xs font-semibold text-slate-500 mb-2">ভোটসমূহ:</p>
								<div class="flex flex-wrap gap-2">
									{#each req.votes as v}
										<Badge variant={v.vote === 'approve' ? 'default' : 'destructive'} class="text-xs">
											{v.voter?.name || '—'}: {v.vote === 'approve' ? 'অনুমোদন' : 'প্রত্যাখ্যান'}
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
