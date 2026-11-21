<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n';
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
		messages?: TicketMessage[];
	}

	interface TicketListResponse {
		tickets: Ticket[];
		total: number;
	}

	let tickets = $state<Ticket[]>([]);
	let total = $state(0);
	let loading = $state(true);
	let activeFilter = $state<'all' | 'open' | 'in_progress' | 'resolved' | 'closed'>('all');
	let searchQuery = $state('');
	let selectedTicket = $state<Ticket | null>(null);
	let replyText = $state('');
	let sendingReply = $state(false);

	async function sendTicketReply(resolveAfter = false) {
		if (!selectedTicket || !replyText.trim()) return;
		sendingReply = true;
		try {
			await api.post(`/admin/support-tickets/${selectedTicket.id}/reply`, { message: replyText.trim() });
			if (resolveAfter) {
				await api.put(`/admin/support-tickets/${selectedTicket.id}`, { status: 'resolved' });
				selectedTicket.status = 'resolved';
			}
			toast.success(
				resolveAfter
					? isBn
						? 'রিপ্লাই পাঠানো ও টিকেট সমাধান সম্পন্ন!'
						: 'Reply sent and ticket resolved!'
					: isBn
						? 'রিপ্লাই পাঠানো হয়েছে'
						: 'Reply sent successfully'
			);
			replyText = '';
			if (resolveAfter) selectedTicket = null;
			await loadTickets();
		} catch {
			toast.error(isBn ? 'রিপ্লাই পাঠানো যায়নি' : 'Failed to send reply');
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
			toast.error(isBn ? 'সাপোর্ট টিকেট লোড করতে সমস্যা হয়েছে' : 'Failed to load support tickets');
			tickets = [];
			total = 0;
		} finally {
			loading = false;
		}
	}

	function statusInfo(status: string, bn: boolean): { label: string; cls: string } {
		const map: Record<string, { label: string; cls: string }> = {
			open: { label: bn ? 'খোলা' : 'Open', cls: 'bg-blue-50 text-blue-700 border-blue-200' },
			in_progress: { label: bn ? 'প্রক্রিয়াধীন' : 'In Progress', cls: 'bg-amber-50 text-amber-700 border-amber-200' },
			resolved: { label: bn ? 'সমাধান হয়েছে' : 'Resolved', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
			closed: { label: bn ? 'বন্ধ' : 'Closed', cls: 'bg-slate-50 text-slate-600 border-slate-200' }
		};
		return map[status] ?? { label: status, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	function priorityInfo(priority: string, bn: boolean): { label: string; cls: string } {
		const map: Record<string, { label: string; cls: string }> = {
			urgent: { label: bn ? 'জরুরি' : 'Urgent', cls: 'bg-rose-50 text-rose-700 border-rose-200' },
			high: { label: bn ? 'উচ্চ' : 'High', cls: 'bg-orange-50 text-orange-700 border-orange-200' },
			medium: { label: bn ? 'মাঝারি' : 'Medium', cls: 'bg-amber-50 text-amber-700 border-amber-200' },
			low: { label: bn ? 'কম' : 'Low', cls: 'bg-slate-50 text-slate-600 border-slate-200' }
		};
		return map[priority] ?? { label: priority, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	let filterTabs = $derived([
		['all', isBn ? 'সব' : 'All'],
		['open', isBn ? 'খোলা' : 'Open'],
		['in_progress', isBn ? 'প্রক্রিয়াধীন' : 'In Progress'],
		['resolved', isBn ? 'সমাধান হয়েছে' : 'Resolved'],
		['closed', isBn ? 'বন্ধ' : 'Closed']
	]);

	onMount(loadTickets);
</script>

<svelte:head>
	<title>{isBn ? 'সাপোর্ট টিকেট' : 'Support Tickets'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-7 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-xl font-extrabold text-slate-900 tracking-tight flex items-center gap-2">
				<Headphones class="w-6 h-6 text-[#5B4DFF]" />
				{isBn ? 'সাপোর্ট টিকেট ম্যানেজমেন্ট' : 'Support Ticket Management'}
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{isBn
					? 'গ্রাহকদের সমস্যা, অভিযোগ ও সহযোগিতার অনুরোধ পরিচালনা করুন'
					: 'Manage customer complaints, queries, and assistance requests'}
			</p>
		</div>
		<Button
			variant="outline"
			class="rounded-xl border-slate-200 h-10 px-4 text-xs gap-2 self-start cursor-pointer hover:bg-slate-50"
			onclick={loadTickets}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- Stats -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-3">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'মোট টিকেট' : 'Total Tickets'}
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
					{isBn ? 'খোলা' : 'Open'}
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
					{isBn ? 'প্রক্রিয়াধীন' : 'In Progress'}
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
					{isBn ? 'সমাধান হয়েছে' : 'Resolved'}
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
					placeholder={isBn ? 'টিকেট খুঁজুন...' : 'Search tickets...'}
					class="pl-9 pr-4 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] focus:bg-white w-52 transition-all"
				/>
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
				<p class="text-xs text-slate-500">{isBn ? 'টিকেট লোড হচ্ছে...' : 'Loading tickets...'}</p>
			</div>
		{:else if filteredTickets.length === 0}
			<div class="py-20 text-center space-y-3">
				<Headphones class="w-12 h-12 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-600">
					{searchQuery
						? isBn
							? 'অনুসন্ধানে কোনো টিকেট পাওয়া যায়নি'
							: 'No tickets match your search'
						: isBn
							? 'এই বিভাগে কোনো সাপোর্ট টিকেট নেই'
							: 'No support tickets in this section'}
				</p>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{isBn
						? 'গ্রাহকরা অ্যাপ থেকে সাপোর্ট টিকেট জমা দিলে এখানে দেখাবে'
						: 'When customers submit support tickets from the app, they will appear here'}
				</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'টিকেট' : 'Ticket'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'বিষয়' : 'Subject'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'ক্যাটাগরি' : 'Category'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'অগ্রাধিকার' : 'Priority'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600">{isBn ? 'তারিখ' : 'Date'}</Table.Head>
							<Table.Head class="text-xs font-bold text-slate-600 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</Table.Head>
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
										onclick={() => (selectedTicket = ticket)}
										class="inline-flex items-center gap-1 text-xs text-[#5B4DFF] font-semibold hover:underline cursor-pointer"
									>
										{isBn ? 'রিপ্লাই / সমাধান' : 'Reply / Resolve'}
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
						{isBn ? 'টিকেট' : 'Ticket'} #{selectedTicket.ticket_number ?? selectedTicket.id.slice(0, 8)} — {selectedTicket.subject}
					</h3>
					<p class="text-xs text-slate-600 mt-1">
						{selectedTicket.description || (isBn ? 'কাস্টমার সাপোর্ট অনুরোধ' : 'Customer support request')}
					</p>
				</div>
				<button
					type="button"
					onclick={() => (selectedTicket = null)}
					class="text-xs font-bold text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					{isBn ? 'বন্ধ করুন ✕' : 'Close ✕'}
				</button>
			</div>
			<textarea
				bind:value={replyText}
				rows="3"
				placeholder={isBn ? 'কাস্টমারের জন্য আপনার উত্তর লিখুন...' : 'Write your response to the customer...'}
				class="w-full p-3 rounded-xl border border-slate-200 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
			></textarea>
			<div class="flex justify-end gap-2">
				<Button
					variant="outline"
					size="sm"
					disabled={sendingReply}
					onclick={() => sendTicketReply(false)}
					class="rounded-xl text-xs cursor-pointer border-slate-200"
				>
					{isBn ? 'শুধু রিপ্লাই পাঠান' : 'Send Reply Only'}
				</Button>
				<Button
					size="sm"
					disabled={sendingReply}
					onclick={() => sendTicketReply(true)}
					class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
				>
					{isBn ? 'রিপ্লাই ও সমাধান (Resolve)' : 'Reply & Resolve'}
				</Button>
			</div>
		</div>
	{/if}
</div>