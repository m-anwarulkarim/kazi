<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n';
	import {
		Headphones,
		RefreshCw,
		MessageSquare,
		Clock,
		CheckCircle2,
		AlertCircle,
		ChevronRight,
		Search
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface TicketMessage {
		id: string;
		sender_role: string;
		message: string;
		created_at: string;
		is_admin?: boolean;
		sender?: { full_name?: string; email?: string; phone?: string };
	}

	interface TicketUser {
		id?: string;
		full_name?: string;
		email?: string;
		phone?: string;
	}

	interface Ticket {
		id: string;
		ticket_number?: string;
		subject: string;
		description?: string;
		category: string;
		priority: string;
		status: string;
		created_at: string;
		updated_at: string;
		order_id?: string | null;
		assigned_to?: string | null;
		resolved_at?: string | null;
		user?: TicketUser | null;
		messages?: TicketMessage[];
	}

	interface TicketListResponse {
		tickets: Ticket[];
		total: number;
	}

	let tickets = $state<Ticket[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let activeFilter = $state<'all' | 'open' | 'in_progress' | 'waiting' | 'resolved' | 'closed'>('all');
	let searchQuery = $state('');
	let selectedTicket = $state<Ticket | null>(null);
	let selectedLoading = $state(false);
	let selectedError = $state('');
	let statusDraft = $state('');
	let priorityDraft = $state('');
	let savingTicket = $state(false);
	let replyText = $state('');
	let sendingReply = $state(false);

	async function openTicket(ticket: Ticket) {
		selectedTicket = ticket;
		statusDraft = ticket.status;
		priorityDraft = ticket.priority;
		replyText = '';
		selectedError = '';
		selectedLoading = true;
		try {
			const res = await api.get<Ticket>(`/admin/support-tickets/${ticket.id}`);
			if (res.success && res.data) {
				selectedTicket = res.data;
				statusDraft = res.data.status;
				priorityDraft = res.data.priority;
			} else {
				selectedError = res.error || 'Failed to load ticket details';
			}
		} catch (error) {
			selectedError = error instanceof Error ? error.message : 'Failed to load ticket details';
		} finally {
			selectedLoading = false;
		}
	}

	async function saveTicketDetails() {
		if (!selectedTicket) return;
		savingTicket = true;
		try {
			await api.put(`/admin/support-tickets/${selectedTicket.id}`, {
				status: statusDraft,
				priority: priorityDraft
			});
			selectedTicket.status = statusDraft;
			selectedTicket.priority = priorityDraft;
			tickets = tickets.map((ticket) =>
				ticket.id === selectedTicket?.id
					? { ...ticket, status: statusDraft, priority: priorityDraft }
					: ticket
			);
			toast.success('Ticket details updated');
		} catch {
			toast.error('Failed to update ticket details');
		} finally {
			savingTicket = false;
		}
	}

	async function sendTicketReply(resolveAfter = false) {
		const ticket = selectedTicket;
		if (!ticket || !replyText.trim()) return;
		sendingReply = true;
		try {
			await api.post(`/admin/support-tickets/${ticket.id}/reply`, { message: replyText.trim() });
			if (resolveAfter) {
				await api.put(`/admin/support-tickets/${ticket.id}`, { status: 'resolved' });
				ticket.status = 'resolved';
			}
			toast.success(
				resolveAfter
					? t('reply_sent_and_ticket_resolved')
					: t('reply_sent_successfully')
			);
			replyText = '';
			if (resolveAfter) selectedTicket = null;
			else await openTicket(ticket);
			await loadTickets();
		} catch {
			toast.error(t('failed_to_send_reply'));
		} finally {
			sendingReply = false;
		}
	}

	let openCount = $derived(tickets.filter((t) => t.status === 'open').length);
	let inProgressCount = $derived(tickets.filter((t) => t.status === 'in_progress').length);
	let resolvedCount = $derived(tickets.filter((t) => t.status === 'resolved').length);

	let filteredTickets = $derived.by(() => {
		let result = [...tickets];
		if (activeFilter !== 'all') result = result.filter((t) => t.status === activeFilter);
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			result = result.filter(
				(t) =>
					t.subject.toLowerCase().includes(q) ||
					t.category.toLowerCase().includes(q) ||
					(t.ticket_number ?? '').toLowerCase().includes(q)
			);
		}
		return result;
	});

	async function loadTickets() {
		try {
			loading = true;
			const res = await api.get<Ticket[] | TicketListResponse>('/admin/support-tickets');
			if (res.success && res.data) {
				if (Array.isArray(res.data)) {
					tickets = res.data;
					total = res.data.length;
				} else {
					tickets = res.data.tickets ?? [];
					total = res.data.total ?? tickets.length;
				}
			}
		} catch {
			toast.error(t('failed_to_load_support_tickets'));
			tickets = [];
			total = 0;
		} finally {
			loading = false;
		}
	}

	function statusInfo(status: string, bn: boolean): { label: string; cls: string } {
		const map: Record<string, { label: string; cls: string }> = {
			open: { label: t('open'), cls: 'bg-blue-50 text-blue-700 border-blue-200' },
			in_progress: { label: t('in_progress'), cls: 'bg-amber-50 text-amber-700 border-amber-200' },
			resolved: { label: t('resolved'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
			closed: { label: t('closed'), cls: 'bg-slate-50 text-slate-600 border-slate-200' }
		};
		return map[status] ?? { label: status, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	function priorityInfo(priority: string, bn: boolean): { label: string; cls: string } {
		const map: Record<string, { label: string; cls: string }> = {
			urgent: { label: t('urgent'), cls: 'bg-rose-50 text-rose-700 border-rose-200' },
			high: { label: t('high'), cls: 'bg-orange-50 text-orange-700 border-orange-200' },
			medium: { label: t('medium'), cls: 'bg-amber-50 text-amber-700 border-amber-200' },
			normal: { label: 'Normal', cls: 'bg-sky-50 text-sky-700 border-sky-200' },
			low: { label: t('low'), cls: 'bg-slate-50 text-slate-600 border-slate-200' }
		};
		return map[priority] ?? { label: priority, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	let filterTabs = $derived([
		['all', t('ref_tab_all')],
		['open', t('open')],
		['in_progress', t('in_progress')],
		['waiting', 'Waiting'],
		['resolved', t('resolved')],
		['closed', t('closed')]
	]);

	onMount(loadTickets);
</script>

<svelte:head>
	<title>{t('admin_nav_support_tickets')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-7 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-xl font-extrabold text-slate-900 tracking-tight flex items-center gap-2">
				<Headphones class="w-6 h-6 text-[#5B4DFF]" />
				{t('support_ticket_management')}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('manage_customer_complaints_queries_and_assistance')}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2 self-start">
			<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1">
				<a
					href="/admin/live-chat"
					class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
				>
					<MessageSquare class="h-3.5 w-3.5 text-[#5845eb]" /> Live &amp; AI Chat
				</a>
				<span class="inline-flex items-center gap-1.5 rounded-lg bg-[#5845eb] px-3 py-1.5 text-xs font-bold text-white">
					<Headphones class="h-3.5 w-3.5" /> Support Tickets
				</span>
			</div>
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-10 px-4 text-xs gap-2 cursor-pointer hover:bg-slate-50"
				onclick={loadTickets}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- Stats -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('total_tickets')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<MessageSquare class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 font-mono">{total}</div>
		</div>
		<button
			type="button"
			onclick={() => (activeFilter = 'open')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeFilter === 'open' ? 'border-blue-400 ring-2 ring-blue-100' : 'border-slate-200/80'} shadow-xs cursor-pointer"
		>
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('open')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<AlertCircle class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-blue-600 font-mono">{openCount}</div>
		</button>
		<button
			type="button"
			onclick={() => (activeFilter = 'in_progress')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeFilter === 'in_progress' ? 'border-amber-400 ring-2 ring-amber-100' : 'border-slate-200/80'} shadow-xs cursor-pointer"
		>
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('in_progress')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-amber-600 font-mono">{inProgressCount}</div>
		</button>
		<button
			type="button"
			onclick={() => (activeFilter = 'resolved')}
			class="p-5 rounded-2xl bg-white border text-left transition-all {activeFilter === 'resolved' ? 'border-emerald-400 ring-2 ring-emerald-100' : 'border-slate-200/80'} shadow-xs cursor-pointer"
		>
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('resolved')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-emerald-600 font-mono">{resolvedCount}</div>
		</button>
	</div>

	<!-- Filters + Table -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<div class="p-5 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
			<!-- Filter tabs -->
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each filterTabs as [val, label]}
					<button
						type="button"
						onclick={() => (activeFilter = val as typeof activeFilter)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {activeFilter === val ? 'bg-[#5B4DFF] text-white shadow-sm' : 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
					>
						{label}
					</button>
				{/each}
			</div>

			<!-- Search -->
			<div class="relative">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<input
					bind:value={searchQuery}
					type="text"
					placeholder={t('search_tickets')}
					class="pl-9 pr-4 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] focus:bg-white w-52 transition-all"
				/>
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
				<p class="text-xs text-slate-500">{t('loading_tickets')}</p>
			</div>
		{:else if filteredTickets.length === 0}
			<div class="py-20 text-center space-y-3">
				<Headphones class="w-12 h-12 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-600">
					{searchQuery
						? t('no_tickets_match_your_search')
						: t('no_support_tickets_in_this_section')}
				</p>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{t('when_customers_submit_support_tickets_from_the_app')}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-xs font-bold text-slate-600">{t('ticket')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('subject')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_category')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('comm_col_priority')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_status')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{t('ref_col_date')}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{t('admin_col_action')}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredTickets as ticket (ticket.id)}
							{@const st = statusInfo(ticket.status, isBn)}
							{@const pr = priorityInfo(ticket.priority, isBn)}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<Table.Cell>
									<span class="font-mono text-xs font-bold text-slate-800">
										{ticket.ticket_number ?? ticket.id.slice(0, 8).toUpperCase()}
									</span>
								</Table.Cell>
								<Table.Cell>
									<p class="text-xs font-semibold text-slate-800 max-w-[200px] truncate">{ticket.subject}</p>
								</Table.Cell>
								<Table.Cell>
									<Badge variant="outline" class="border-slate-200 text-slate-600 text-[10px]">{ticket.category}</Badge>
								</Table.Cell>
								<Table.Cell>
									<Badge class="{pr.cls} text-[10px] font-bold">{pr.label}</Badge>
								</Table.Cell>
								<Table.Cell>
									<Badge class="{st.cls} text-[10px] font-bold">{st.label}</Badge>
								</Table.Cell>
								<Table.Cell>
									<span class="text-xs text-slate-500 font-mono">
										{new Date(ticket.created_at).toLocaleDateString(isBn ? 'bn-BD' : 'en-US')}
									</span>
								</Table.Cell>
								<Table.Cell class="text-right">
									<button
										type="button"
										onclick={() => openTicket(ticket)}
										class="inline-flex items-center gap-1 text-xs text-[#5B4DFF] font-semibold hover:underline cursor-pointer"
									>
										{t('reply_resolve')}
										<ChevronRight class="w-3.5 h-3.5" />
									</button>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>

	{#if selectedTicket}
		<div class="p-6 rounded-2xl bg-white border border-violet-200 shadow-lg space-y-4">
			<div class="flex items-start justify-between gap-3">
				<div>
					<h3 class="text-sm font-black text-slate-900">
						{t('ticket')} #{selectedTicket.ticket_number ?? selectedTicket.id.slice(0, 8)} — {selectedTicket.subject}
					</h3>
					<p class="text-xs text-slate-600 mt-1">
						{selectedTicket.description || (t('customer_support_request'))}
					</p>
				</div>
				<button
					type="button"
					onclick={() => (selectedTicket = null)}
					class="text-xs font-bold text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					{t('close_79')}
				</button>
			</div>
			{#if selectedLoading}
				<div class="rounded-xl bg-slate-50 p-4 text-xs text-slate-500">Loading full ticket details...</div>
			{:else if selectedError}
				<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs text-rose-700">{selectedError}</div>
			{:else}
				<div class="grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_260px] gap-4">
					<div class="space-y-4 min-w-0">
						<div class="rounded-xl border border-slate-200 bg-slate-50/70 p-4">
							<h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500 mb-2">Customer request</h4>
							<p class="text-sm leading-6 text-slate-700 whitespace-pre-wrap">{selectedTicket.description || t('customer_support_request')}</p>
						</div>
						<div>
							<div class="flex items-center justify-between mb-2"><h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500">Conversation</h4><span class="text-[11px] text-slate-400">{selectedTicket.messages?.length ?? 0} messages</span></div>
							{#if selectedTicket.messages && selectedTicket.messages.length > 0}
								<div class="space-y-2 max-h-64 overflow-y-auto pr-1">
									{#each selectedTicket.messages as message (message.id)}
										<div class="rounded-xl border p-3 {message.is_admin || message.sender_role === 'admin' ? 'border-violet-200 bg-violet-50/60 ml-6' : 'border-slate-200 bg-white mr-6'}">
											<div class="flex justify-between gap-2 mb-1"><span class="text-[11px] font-bold text-slate-700">{message.sender?.full_name || (message.is_admin || message.sender_role === 'admin' ? 'KAZI Support' : 'Customer')}</span><span class="text-[10px] text-slate-400">{new Date(message.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-US')}</span></div>
											<p class="text-xs leading-5 text-slate-700 whitespace-pre-wrap">{message.message}</p>
										</div>
									{/each}
								</div>
							{:else}
								<div class="rounded-xl border border-dashed border-slate-300 p-4 text-center text-xs text-slate-400">No messages yet.</div>
							{/if}
						</div>
					</div>
					<aside class="rounded-xl bg-slate-50 p-4 space-y-4">
						<div><h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500 mb-2">Ticket controls</h4>
							<label class="block text-[11px] font-bold text-slate-600">Status<select bind:value={statusDraft} class="mt-1 w-full rounded-lg border border-slate-200 bg-white px-2 py-2 text-xs"><option value="open">Open</option><option value="in_progress">In progress</option><option value="waiting">Waiting</option><option value="resolved">Resolved</option><option value="closed">Closed</option></select></label>
							<label class="block text-[11px] font-bold text-slate-600 mt-2">Priority<select bind:value={priorityDraft} class="mt-1 w-full rounded-lg border border-slate-200 bg-white px-2 py-2 text-xs"><option value="low">Low</option><option value="normal">Normal</option><option value="medium">Medium</option><option value="high">High</option><option value="urgent">Urgent</option></select></label>
							<Button size="sm" disabled={savingTicket} onclick={saveTicketDetails} class="w-full mt-3 rounded-lg bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">{savingTicket ? 'Saving...' : 'Save ticket details'}</Button>
						</div>
						<div class="border-t border-slate-200 pt-3"><h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500 mb-2">Customer</h4><p class="text-xs font-bold text-slate-800">{selectedTicket.user?.full_name || 'Unknown customer'}</p><p class="text-xs text-slate-600">{selectedTicket.user?.email || 'No email provided'}</p><p class="text-xs text-slate-600">{selectedTicket.user?.phone || 'No phone provided'}</p></div>
						<div class="border-t border-slate-200 pt-3 space-y-1 text-xs text-slate-600"><div class="flex justify-between gap-2"><span>Category</span><b class="text-slate-800">{selectedTicket.category}</b></div><div class="flex justify-between gap-2"><span>Order ID</span><span class="font-mono text-[10px] text-right">{selectedTicket.order_id || 'Not linked'}</span></div><div class="flex justify-between gap-2"><span>Assigned</span><span class="font-mono text-[10px] text-right">{selectedTicket.assigned_to || 'Unassigned'}</span></div></div>
					</aside>
				</div>
			{/if}
			<div class="border-t border-slate-200 pt-4">
				<h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500 mb-2">Reply to customer</h4>
			<textarea
				bind:value={replyText}
				rows="3"
				placeholder={t('write_your_response_to_the_customer')}
				class="w-full p-3 rounded-xl border border-slate-200 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
			></textarea>
			<div class="flex justify-end gap-2 mt-2">
				<Button
					variant="outline"
					size="sm"
					disabled={sendingReply}
					onclick={() => sendTicketReply(false)}
					class="rounded-xl text-xs cursor-pointer border-slate-200"
				>
					{t('send_reply_only')}
				</Button>
				<Button
					size="sm"
					disabled={sendingReply}
					onclick={() => sendTicketReply(true)}
					class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
				>
					{t('reply_resolve_80')}
				</Button>
			</div>
			</div>
		</div>
	{/if}
</div>
