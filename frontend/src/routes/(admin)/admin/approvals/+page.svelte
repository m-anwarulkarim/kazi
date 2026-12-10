<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country, type CountryConfig } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { formatDateTimeInCountryTz } from '$lib/utils/country-time';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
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
		Save,
		Undo2,
		Lock,
		Zap
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface ApprovalVoteItem {
		id: string;
		voter_id: string;
		vote: 'approve' | 'reject' | string;
		comment?: string;
		created_at?: string;
		voter?: { id?: string; full_name?: string; name?: string; phone?: string };
	}

	interface ApprovalRequest {
		id: string;
		request_type: string;
		reference_id?: string;
		reference_type?: string;
		title: string;
		description?: string;
		amount: number;
		country_id?: string;
		currency_code?: string;
		requested_by: string;
		status: string;
		required_approvals: number;
		current_approvals: number;
		requester?: { id?: string; full_name?: string; name?: string; phone?: string };
		votes?: ApprovalVoteItem[];
		expires_at?: string;
		resolved_at?: string;
		executed_at?: string;
		execution_note?: string;
		created_at: string;
	}

	let requests = $state<ApprovalRequest[]>([]);
	let loading = $state(true);
	let submitting = $state(false);
	let busyId = $state<string | null>(null);
	let statusFilter = $state('');
	let searchQuery = $state('');
	let showForm = $state(false);
	let voteComments = $state<Record<string, string>>({});
	let lastCountryKey = $state('');

	let form = $state({
		request_type: 'payout_release',
		title: '',
		description: '',
		amount_major: '',
		required_approvals: 2,
		reference_type: '',
		reference_id: ''
	});

	const canCreate = $derived(auth.hasPermission('approvals.create'));
	const canApprove = $derived(auth.hasPermission('approvals.approve'));
	const isSuperAdmin = $derived(auth.user?.role === 'super_admin');
	const activeCurrencyCode = $derived(country.current?.currency_code || 'BDT');
	const activeTz = $derived(country.isGlobalView ? undefined : country.current?.timezone);

	const filteredRequests = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return requests;
		return requests.filter((r) => {
			const requesterName = r.requester?.full_name || r.requester?.name || '';
			return (
				(r.title ?? '').toLowerCase().includes(q) ||
				(r.description ?? '').toLowerCase().includes(q) ||
				(r.request_type ?? '').toLowerCase().includes(q) ||
				requesterName.toLowerCase().includes(q) ||
				(r.requester?.phone ?? '').toLowerCase().includes(q) ||
				(r.status ?? '').toLowerCase().includes(q) ||
				(r.id ?? '').toLowerCase().includes(q)
			);
		});
	});

	const CURRENCY_SYMBOLS: Record<string, string> = {
		BDT: '৳',
		GBP: '£',
		USD: '$',
		EUR: '€',
		INR: '₹',
		AED: 'د.إ',
		SAR: '﷼',
		CAD: 'CA$',
		AUD: 'A$'
	};

	function formatRowAmount(req: ApprovalRequest): string {
		const rowCurr = (req.currency_code || '').toUpperCase();
		if (rowCurr && rowCurr !== (country.current?.currency_code || '').toUpperCase()) {
			const matched = country.countries.find((c: CountryConfig) => (c.currency_code || '').toUpperCase() === rowCurr);
			if (matched) {
				return formatCurrency(req.amount || 0, matched, { isMinorUnits: true });
			}
			const synthetic: CountryConfig = {
				...country.current,
				currency: rowCurr,
				currency_code: rowCurr,
				currency_symbol: CURRENCY_SYMBOLS[rowCurr] || `${rowCurr} `
			};
			return formatCurrency(req.amount || 0, synthetic, { isMinorUnits: true });
		}
		return formatCurrency(req.amount || 0, country.current, { isMinorUnits: true });
	}

	function myVoteOn(req: ApprovalRequest): ApprovalVoteItem | undefined {
		const uid = auth.user?.id;
		if (!uid || !Array.isArray(req.votes)) return undefined;
		return req.votes.find((v) => v.voter_id === uid || v.voter?.id === uid);
	}

	function isMaker(req: ApprovalRequest): boolean {
		const uid = auth.user?.id;
		if (!uid) return false;
		return req.requested_by === uid || req.requester?.id === uid;
	}

	async function loadRequests() {
		loading = true;
		try {
			const params = statusFilter ? `?status=${encodeURIComponent(statusFilter)}` : '';
			const res = await api.get<ApprovalRequest[]>(`/admin/approvals${params}`);
			requests = Array.isArray(res.data) ? res.data : [];
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load approval requests');
		} finally {
			loading = false;
		}
	}

	async function createRequest() {
		if (!form.title.trim() || form.title.trim().length < 5) {
			toast.error('Title must be at least 5 characters');
			return;
		}
		const majorVal = parseFloat(String(form.amount_major || '0'));
		const minorAmount = Number.isFinite(majorVal) && majorVal > 0 ? Math.round(majorVal * 100) : 0;

		const payload: Record<string, unknown> = {
			request_type: form.request_type,
			title: form.title.trim(),
			description: form.description.trim(),
			amount: minorAmount,
			required_approvals: Math.max(1, Math.min(5, Number(form.required_approvals) || 2))
		};
		if (form.reference_type.trim()) {
			payload.reference_type = form.reference_type.trim();
		}
		if (form.reference_id.trim()) {
			payload.reference_id = form.reference_id.trim();
		}

		submitting = true;
		try {
			await api.post('/admin/approvals', payload);
			toast.success('Approval request created successfully');
			showForm = false;
			form = {
				request_type: 'payout_release',
				title: '',
				description: '',
				amount_major: '',
				required_approvals: 2,
				reference_type: '',
				reference_id: ''
			};
			await loadRequests();
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to create approval request');
		} finally {
			submitting = false;
		}
	}

	async function vote(id: string, decision: 'approve' | 'reject') {
		if (busyId) return;
		busyId = id;
		try {
			const comment = (voteComments[id] || '').trim();
			const res = await api.post<ApprovalRequest>(`/admin/approvals/${id}/vote`, {
				vote: decision,
				comment
			});
			const updated = res.data;
			toast.success(
				updated?.status === 'approved'
					? 'Final approval reached — request approved'
					: decision === 'approve'
						? 'Approval vote recorded'
						: 'Request rejected'
			);
			voteComments = { ...voteComments, [id]: '' };
			await loadRequests();
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to submit vote');
		} finally {
			busyId = null;
		}
	}

	async function cancelRequest(id: string) {
		if (busyId) return;
		busyId = id;
		try {
			await api.post(`/admin/approvals/${id}/cancel`, {});
			toast.success('Approval request withdrawn');
			await loadRequests();
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to withdraw request');
		} finally {
			busyId = null;
		}
	}

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-800 border-amber-200',
		approved: 'bg-emerald-100 text-emerald-800 border-emerald-200',
		rejected: 'bg-rose-100 text-rose-800 border-rose-200',
		cancelled: 'bg-slate-100 text-slate-600 border-slate-200',
		expired: 'bg-slate-100 text-slate-500 border-slate-200'
	};

	function getTypeLabel(type: string): string {
		switch (type) {
			case 'payout_release':
				return 'Payout Release';
			case 'merchant_ban':
				return 'Merchant Ban';
			case 'large_refund':
				return 'Large Refund';
			case 'pricing_change':
				return 'Pricing Change';
			default:
				return type;
		}
	}

	function getStatusLabel(status: string): string {
		switch (status) {
			case 'pending':
				return 'Pending';
			case 'approved':
				return 'Approved';
			case 'rejected':
				return 'Rejected';
			case 'cancelled':
				return 'Withdrawn';
			case 'expired':
				return 'Expired';
			default:
				return status;
		}
	}

	function formatTs(iso?: string): string {
		if (!iso) return '—';
		return formatDateTimeInCountryTz(iso, i18n.locale === 'bn' ? 'bn-BD' : 'en-US', activeTz);
	}

	onMount(() => {
		lastCountryKey = `${country.code || ''}:${country.isGlobalView ? 'ALL' : ''}`;
		void loadRequests();
	});

	$effect(() => {
		const activeKey = `${country.code || ''}:${country.isGlobalView ? 'ALL' : ''}`;
		if (!lastCountryKey) {
			lastCountryKey = activeKey;
			return;
		}
		if (activeKey !== lastCountryKey) {
			lastCountryKey = activeKey;
			void loadRequests();
		}
	});
</script>

<svelte:head>
	<title>Approval Workflows | KAZI Admin</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-blue-100 dark:bg-blue-950/60 flex items-center justify-center">
				<Shield class="w-5 h-5 text-blue-600 dark:text-blue-400" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900 dark:text-white">Approval Workflows</h2>
				<p class="text-sm text-slate-500 dark:text-slate-400">
					Maker–Checker multi-admin governance for payouts, refunds, bans, and pricing changes
				</p>
			</div>
		</div>
		<div class="flex gap-2">
			<Button variant="outline" size="sm" onclick={loadRequests} disabled={loading} class="cursor-pointer">
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
			{#if canCreate}
				<Button size="sm" onclick={() => (showForm = !showForm)} class="cursor-pointer">
					<Plus class="w-4 h-4 mr-1" /> New Request
				</Button>
			{/if}
		</div>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search approvals by title, type, requester, status..."
		resultCount={filteredRequests.length}
		totalCount={requests.length}
	>
		{#snippet filters()}
			<select
				bind:value={statusFilter}
				onchange={loadRequests}
				class="h-10 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs font-medium focus-visible:ring-[#5B4DFF] dark:bg-slate-800 dark:border-slate-700"
			>
				<option value="">All Status</option>
				<option value="pending">Pending</option>
				<option value="approved">Approved</option>
				<option value="rejected">Rejected</option>
				<option value="cancelled">Withdrawn</option>
				<option value="expired">Expired</option>
			</select>
		{/snippet}
	</SearchToolbar>

	{#if showForm && canCreate}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800">
			<CardHeader>
				<CardTitle class="text-base font-bold">New Approval Request</CardTitle>
			</CardHeader>
			<CardContent>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					<div>
						<label for="approval-type-select" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
							Request Type
						</label>
						<select
							id="approval-type-select"
							bind:value={form.request_type}
							class="w-full h-10 rounded-xl border border-input bg-background px-3 text-xs font-semibold"
						>
							<option value="payout_release">Payout Release</option>
							<option value="merchant_ban">Merchant Ban / Suspend</option>
							<option value="large_refund">Large Refund</option>
							<option value="pricing_change">Pricing Change</option>
						</select>
					</div>
					<div>
						<label for="approval-required-input" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
							Required Approvals (1–5)
						</label>
						<Input
							id="approval-required-input"
							type="number"
							bind:value={form.required_approvals}
							min={1}
							max={5}
							class="h-10 rounded-xl text-xs"
						/>
					</div>
					<div class="md:col-span-2">
						<label for="approval-title-input" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
							Title
						</label>
						<Input
							id="approval-title-input"
							bind:value={form.title}
							placeholder="Concise summary of the high-risk action (min 5 chars)"
							class="h-10 rounded-xl text-xs"
						/>
					</div>
					<div class="md:col-span-2">
						<label for="approval-desc-input" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
							Description / Justification
						</label>
						<textarea
							id="approval-desc-input"
							bind:value={form.description}
							rows={3}
							placeholder="Explain why this action is required and attach any supporting references..."
							class="w-full rounded-xl border border-input bg-background px-3 py-2 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						></textarea>
					</div>
					<div>
						<label for="approval-amount-input" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
							Amount ({activeCurrencyCode})
						</label>
						<Input
							id="approval-amount-input"
							type="number"
							step="0.01"
							min={0}
							bind:value={form.amount_major}
							placeholder="0.00"
							class="h-10 rounded-xl text-xs font-mono"
						/>
					</div>
					<div class="grid grid-cols-2 gap-2">
						<div>
							<label for="approval-ref-type" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
								Reference Type (Optional)
							</label>
							<select
								id="approval-ref-type"
								bind:value={form.reference_type}
								class="w-full h-10 rounded-xl border border-input bg-background px-2.5 text-xs"
							>
								<option value="">None</option>
								<option value="merchant">Merchant</option>
								<option value="payout">Payout</option>
								<option value="refund_claim">Refund Claim</option>
							</select>
						</div>
						<div>
							<label for="approval-ref-id" class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block">
								Reference UUID (Optional)
							</label>
							<Input
								id="approval-ref-id"
								bind:value={form.reference_id}
								placeholder="Target record UUID"
								class="h-10 rounded-xl text-xs font-mono"
							/>
						</div>
					</div>
				</div>
				<div class="flex gap-2 mt-4">
					<Button onclick={createRequest} disabled={submitting} class="cursor-pointer">
						<Save class="w-4 h-4 mr-1" /> {submitting ? 'Submitting...' : 'Submit Request'}
					</Button>
					<Button variant="outline" onclick={() => (showForm = false)} class="cursor-pointer">
						<X class="w-4 h-4 mr-1" /> Cancel
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if filteredRequests.length === 0}
		<Card class="rounded-2xl">
			<CardContent class="text-center py-12 text-slate-500 flex flex-col items-center gap-2">
				<Shield class="w-12 h-12 text-slate-300" />
				<p>{searchQuery.trim() ? 'No approval requests match your search' : 'No approval requests found'}</p>
				{#if searchQuery.trim()}
					<Button variant="outline" size="sm" class="mt-1 cursor-pointer" onclick={() => (searchQuery = '')}>
						Clear search
					</Button>
				{/if}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-4">
			{#each filteredRequests as req (req.id)}
				{@const maker = isMaker(req)}
				{@const existingVote = myVoteOn(req)}
				{@const requesterName = req.requester?.full_name || req.requester?.name || req.requester?.phone || 'Admin'}
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800">
					<CardContent class="p-5 space-y-3">
						<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
							<div class="space-y-1.5 min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<Badge class="border {statusColors[req.status] || 'bg-slate-100 text-slate-600'}">
										{getStatusLabel(req.status)}
									</Badge>
									<Badge variant="outline">{getTypeLabel(req.request_type)}</Badge>
									{#if req.executed_at}
										<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 gap-1">
											<Zap class="w-3 h-3" /> Auto-Executed
										</Badge>
									{/if}
								</div>
								<h3 class="font-bold text-slate-900 dark:text-white text-sm">{req.title}</h3>
								{#if req.description}
									<p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">{req.description}</p>
								{/if}
								<div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400 pt-0.5">
									<span>Requester: <strong class="text-slate-700 dark:text-slate-200">{requesterName}</strong></span>
									<span>•</span>
									<span>Amount: <strong class="font-mono text-slate-900 dark:text-white">{formatRowAmount(req)}</strong></span>
									<span>•</span>
									<span>Approvals: <strong class="font-mono">{req.current_approvals}/{req.required_approvals}</strong></span>
									<span>•</span>
									<span>Created: {formatTs(req.created_at)}</span>
									{#if req.resolved_at}
										<span>•</span>
										<span>Resolved: {formatTs(req.resolved_at)}</span>
									{/if}
								</div>
								{#if req.execution_note}
									<p class="text-[11px] font-semibold text-indigo-600 dark:text-indigo-400">
										Execution: {req.execution_note}
									</p>
								{/if}
							</div>

							<!-- Action Area -->
							<div class="flex flex-col items-start lg:items-end gap-2 shrink-0">
								{#if req.status === 'pending'}
									{#if maker}
										<div class="flex flex-wrap items-center gap-2">
											<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-amber-50 text-amber-800 border border-amber-200 text-[11px] font-bold">
												<Lock class="w-3.5 h-3.5" />
												Awaiting other admins (Maker cannot self-approve)
											</span>
											{#if canCreate}
												<Button
													size="sm"
													variant="outline"
													disabled={busyId === req.id}
													onclick={() => cancelRequest(req.id)}
													class="h-8 text-xs gap-1 cursor-pointer"
												>
													<Undo2 class="w-3.5 h-3.5" /> Withdraw
												</Button>
											{/if}
										</div>
									{:else if existingVote}
										<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl text-[11px] font-bold border {existingVote.vote === 'approve'
											? 'bg-emerald-50 text-emerald-700 border-emerald-200'
											: 'bg-rose-50 text-rose-700 border-rose-200'}">
											{#if existingVote.vote === 'approve'}
												<CheckCircle2 class="w-3.5 h-3.5" /> You voted Approved
											{:else}
												<XCircle class="w-3.5 h-3.5" /> You voted Rejected
											{/if}
										</span>
									{:else if canApprove}
										<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
											<Input
												value={voteComments[req.id] || ''}
												oninput={(e) => {
													voteComments = { ...voteComments, [req.id]: (e.currentTarget as HTMLInputElement).value };
												}}
												placeholder="Optional vote note..."
												class="h-8 w-48 text-xs rounded-xl"
											/>
											<div class="flex items-center gap-1.5">
												<Button
													size="sm"
													disabled={busyId === req.id}
													class="h-8 bg-emerald-600 hover:bg-emerald-700 text-white text-xs cursor-pointer"
													onclick={() => vote(req.id, 'approve')}
												>
													<ThumbsUp class="w-3.5 h-3.5 mr-1" /> Approve
												</Button>
												<Button
													size="sm"
													variant="destructive"
													disabled={busyId === req.id}
													class="h-8 text-xs cursor-pointer"
													onclick={() => vote(req.id, 'reject')}
												>
													<ThumbsDown class="w-3.5 h-3.5 mr-1" /> Reject
												</Button>
											</div>
										</div>
									{/if}
									{#if !maker && isSuperAdmin && canCreate}
										<button
											type="button"
											disabled={busyId === req.id}
											onclick={() => cancelRequest(req.id)}
											class="text-[11px] font-semibold text-slate-400 hover:text-rose-600 cursor-pointer"
										>
											Withdraw as Super Admin
										</button>
									{/if}
								{/if}
							</div>
						</div>

						<!-- Recorded Votes Trail -->
						{#if Array.isArray(req.votes) && req.votes.length > 0}
							<div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex flex-wrap gap-2">
								{#each req.votes as v (v.id)}
									<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-semibold border {v.vote === 'approve'
										? 'bg-emerald-50/70 text-emerald-700 border-emerald-200/80'
										: 'bg-rose-50/70 text-rose-700 border-rose-200/80'}">
										{#if v.vote === 'approve'}
											<CheckCircle2 class="w-3 h-3" />
										{:else}
											<XCircle class="w-3 h-3" />
										{/if}
										<span>{v.voter?.full_name || v.voter?.name || 'Admin'}</span>
										{#if v.comment}
											<span class="text-slate-500 font-normal">“{v.comment}”</span>
										{/if}
									</span>
								{/each}
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
