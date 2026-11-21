<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../_lib/merchant.svelte';
	import NewTicketModal from './_components/NewTicketModal.svelte';
	import TicketTimeline from './_components/TicketTimeline.svelte';
	import TicketChatFeed from './_components/TicketChatFeed.svelte';
	import RateTicketModal from './_components/RateTicketModal.svelte';
	import ImageLightboxModal from './_components/ImageLightboxModal.svelte';
	import {
		Headphones,
		MessageSquare,
		Clock,
		CheckCircle2,
		AlertCircle,
		Search,
		RefreshCw,
		Plus,
		Phone,
		ExternalLink,
		Copy,
		Check,
		ShoppingBag,
		CreditCard,
		Bike,
		UtensilsCrossed,
		Settings,
		HelpCircle,
		ChevronLeft,
		BookOpen,
		MessageCircle,
		Lock,
		Star
	} from 'lucide-svelte';

	interface SupportTicket {
		id: string;
		ticket_number: string;
		user_id: string;
		order_id?: string;
		category: string;
		subject: string;
		description: string;
		priority: string;
		status: 'open' | 'waiting' | 'in_progress' | 'resolved' | 'closed';
		resolution?: string;
		resolved_at?: string;
		created_at: string;
		updated_at: string;
		messages?: any[];
	}

	interface TicketStats {
		all: number;
		open: number;
		waiting: number;
		in_progress: number;
		resolved: number;
		closed: number;
	}

	type FilterTab = 'all' | 'open' | 'in_progress' | 'resolved' | 'closed';

	let tickets = $state<SupportTicket[]>([]);
	let total = $state(0);
	let stats = $state<TicketStats>({
		all: 0,
		open: 0,
		waiting: 0,
		in_progress: 0,
		resolved: 0,
		closed: 0
	});

	let loading = $state(true);
	let activeFilter = $state<FilterTab>('all');
	let searchQuery = $state('');
	let selectedTicketId = $state<string | null>(null);
	let activeTicketDetails = $state<SupportTicket | null>(null);
	let loadingDetails = $state(false);

	let showNewModal = $state(false);
	let showRateModal = $state(false);
	let lightboxImageUrl = $state<string | null>(null);

	let copiedTicketId = $state(false);
	let copiedOrderId = $state(false);

	let pollInterval: ReturnType<typeof setInterval> | null = null;

	// Load all tickets with optional status filtering
	async function loadTickets(silent = false) {
		if (!silent) loading = true;
		try {
			const queryParam = activeFilter !== 'all' ? `?status=${activeFilter}` : '';
			const res = await api.get<{ tickets: SupportTicket[]; total: number; stats?: Record<string, number> }>(
				`/support/tickets${queryParam}`
			);

			if (res.success && res.data) {
				tickets = res.data.tickets || [];
				total = res.data.total || tickets.length;
				if (res.data.stats) {
					stats = {
						all: res.data.stats.all || 0,
						open: res.data.stats.open || 0,
						waiting: res.data.stats.waiting || 0,
						in_progress: res.data.stats.in_progress || 0,
						resolved: res.data.stats.resolved || 0,
						closed: res.data.stats.closed || 0
					};
				}
			}

			// If a ticket is currently open, refresh its messages
			if (selectedTicketId) {
				await loadTicketDetails(selectedTicketId, true);
			} else if (tickets.length > 0 && typeof window !== 'undefined' && window.innerWidth >= 1024) {
				// On desktop, auto-select first ticket if none selected
				selectedTicketId = tickets[0].id;
				await loadTicketDetails(tickets[0].id);
			}
		} catch {
			if (!silent) {
				toast.error(
					i18n.isBangla
						? 'সাপোর্ট টিকেট লোড করতে সমস্যা হয়েছে'
						: 'Failed to load support tickets'
				);
			}
		} finally {
			if (!silent) loading = false;
		}
	}

	async function loadTicketDetails(id: string, silent = false) {
		if (!silent) loadingDetails = true;
		try {
			const res = await api.get<any>(`/support/tickets/${id}`);
			if (res.success && res.data) {
				activeTicketDetails = {
					...res.data,
					messages: res.data.messages || []
				};
			}
		} catch {
			// ignore
		} finally {
			if (!silent) loadingDetails = false;
		}
	}

	function selectTicket(ticket: SupportTicket) {
		selectedTicketId = ticket.id;
		activeTicketDetails = ticket;
		loadTicketDetails(ticket.id);
	}

	function handleTicketCreated(ticket: SupportTicket) {
		loadTickets();
		selectTicket(ticket);
	}

	async function closeTicket() {
		if (!activeTicketDetails) return;
		try {
			const res = await api.put(`/support/tickets/${activeTicketDetails.id}/close`, {});
			if (res.success) {
				toast.success(
					i18n.isBangla ? 'টিকেটটি সফলভাবে বন্ধ করা হয়েছে' : 'Ticket closed successfully'
				);
				activeTicketDetails.status = 'closed';
				showRateModal = true;
				await loadTickets(true);
			}
		} catch {
			toast.error(i18n.isBangla ? 'টিকেট বন্ধ করা যায়নি' : 'Failed to close ticket');
		}
	}

	function copyToClipboard(text: string, type: 'ticket' | 'order') {
		if (typeof navigator !== 'undefined') {
			navigator.clipboard.writeText(text);
			if (type === 'ticket') {
				copiedTicketId = true;
				setTimeout(() => (copiedTicketId = false), 2000);
			} else {
				copiedOrderId = true;
				setTimeout(() => (copiedOrderId = false), 2000);
			}
			toast.success(i18n.isBangla ? 'কপিবোর্ডে কপি হয়েছে' : 'Copied to clipboard');
		}
	}

	// Filtered ticket list based on search and active tab
	let filteredTickets = $derived.by(() => {
		let list = [...tickets];
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(t) =>
					(t.ticket_number ?? '').toLowerCase().includes(q) ||
					(t.subject ?? '').toLowerCase().includes(q) ||
					(t.category ?? '').toLowerCase().includes(q) ||
					(t.order_id ?? '').toLowerCase().includes(q)
			);
		}
		return list;
	});

	function getCategoryMeta(cat: string) {
		switch (cat) {
			case 'order_issue':
				return {
					label: i18n.isBangla ? 'অর্ডার ও ডেলিভারি' : 'Order & Delivery',
					icon: ShoppingBag,
					cls: 'bg-rose-50 text-rose-700 border-rose-200'
				};
			case 'payment':
				return {
					label: i18n.isBangla ? 'পে-আউট ও বিলিং' : 'Payout & Billing',
					icon: CreditCard,
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200'
				};
			case 'driver':
				return {
					label: i18n.isBangla ? 'রাইডার সংক্রান্ত' : 'Rider Behavior',
					icon: Bike,
					cls: 'bg-amber-50 text-amber-700 border-amber-200'
				};
			case 'merchant':
				return {
					label: i18n.isBangla ? 'মেনু ও ক্যাটালগ' : 'Menu & Catalog',
					icon: UtensilsCrossed,
					cls: 'bg-violet-50 text-[#5B4DFF] border-violet-200'
				};
			case 'account':
				return {
					label: i18n.isBangla ? 'অ্যাকাউন্ট ও KYB' : 'Account & KYB',
					icon: Settings,
					cls: 'bg-blue-50 text-blue-700 border-blue-200'
				};
			default:
				return {
					label: i18n.isBangla ? 'অন্যান্য সহায়তা' : 'General Support',
					icon: HelpCircle,
					cls: 'bg-slate-50 text-slate-700 border-slate-200'
				};
		}
	}

	function getStatusMeta(status: string) {
		switch (status) {
			case 'open':
				return {
					label: i18n.isBangla ? 'অপেক্ষমাণ (Pending)' : 'Pending',
					cls: 'bg-blue-50 text-blue-700 border-blue-200',
					dot: 'bg-blue-500'
				};
			case 'waiting':
				return {
					label: i18n.isBangla ? 'এজেন্ট নিযুক্ত' : 'Assigned',
					cls: 'bg-indigo-50 text-indigo-700 border-indigo-200',
					dot: 'bg-indigo-500'
				};
			case 'in_progress':
				return {
					label: i18n.isBangla ? 'প্রক্রিয়াধীন' : 'In Review',
					cls: 'bg-amber-50 text-amber-700 border-amber-200',
					dot: 'bg-amber-500'
				};
			case 'resolved':
				return {
					label: i18n.isBangla ? 'সমাধান হয়েছে' : 'Resolved',
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200',
					dot: 'bg-emerald-500'
				};
			case 'closed':
				return {
					label: i18n.isBangla ? 'বন্ধ' : 'Closed',
					cls: 'bg-slate-100 text-slate-600 border-slate-200',
					dot: 'bg-slate-400'
				};
			default:
				return {
					label: status,
					cls: 'bg-slate-100 text-slate-600 border-slate-200',
					dot: 'bg-slate-400'
				};
		}
	}

	function getPriorityMeta(prio: string) {
		switch (prio) {
			case 'urgent':
				return {
					label: i18n.isBangla ? 'জরুরি' : 'Urgent',
					cls: 'bg-rose-50 text-rose-700 border-rose-200'
				};
			case 'high':
				return {
					label: i18n.isBangla ? 'উচ্চ' : 'High',
					cls: 'bg-orange-50 text-orange-700 border-orange-200'
				};
			default:
				return {
					label: i18n.isBangla ? 'স্বাভাবিক' : 'Normal',
					cls: 'bg-slate-100 text-slate-600 border-slate-200'
				};
		}
	}

	function getRelativeTime(timestamp: string) {
		if (!timestamp) return '';
		const diff = Date.now() - new Date(timestamp).getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return i18n.isBangla ? 'এইমাত্র' : 'Just now';
		if (mins < 60) return i18n.isBangla ? `${formatNumber(mins)} মিনিট আগে` : `${mins}m ago`;
		const hours = Math.floor(mins / 60);
		if (hours < 24) return i18n.isBangla ? `${formatNumber(hours)} ঘণ্টা আগে` : `${hours}h ago`;
		const days = Math.floor(hours / 24);
		return i18n.isBangla ? `${formatNumber(days)} দিন আগে` : `${days}d ago`;
	}

	onMount(() => {
		loadTickets();
		// Poll every 20 seconds for new agent replies
		pollInterval = setInterval(() => {
			loadTickets(true);
		}, 20000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<svelte:head>
	<title>
		{i18n.isBangla
			? 'মার্চেন্ট সাপোর্ট ও ডিসপিউট রেজোলিউশন | KAZI Merchant'
			: 'Merchant Support & Dispute Resolution | KAZI Merchant'}
	</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-10">
	<!-- Top Support Header -->
	<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white p-6 rounded-3xl shadow-lg border border-slate-800">
		<div class="space-y-1.5">
			<div class="flex items-center gap-2">
				<div class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/30 border border-[#5B4DFF]/40 flex items-center justify-center text-violet-300 shadow-inner">
					<Headphones class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl sm:text-2xl font-black tracking-tight">
						{i18n.isBangla
							? 'মার্চেন্ট সাপোর্ট ও পার্টনার কেয়ার'
							: 'Merchant Support & Partner Care'}
					</h1>
					<p class="text-xs text-slate-300">
						{i18n.isBangla
							? '২৪/৭ লাইভ অর্ডার সমাধান, পে-আউট অনুসন্ধান ও বিরোধ নিষ্পত্তির নির্ভরযোগ্য ডায়াগনস্টিক হাব'
							: '24/7 live order resolution, payout assistance, and dispute settlement hub'}
					</p>
				</div>
			</div>
		</div>

		<!-- Action Pills -->
		<div class="flex items-center gap-2.5 flex-wrap">
			<!-- WhatsApp Direct Escalation (Steadfast Benchmark) -->
			<a
				href="https://wa.me/8801700000000?text=Hello%20Kazi%20Merchant%20Support"
				target="_blank"
				rel="noreferrer"
				class="inline-flex items-center gap-2 px-3.5 py-2 rounded-2xl bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/30 text-emerald-300 text-xs font-bold transition-all shadow-xs cursor-pointer"
			>
				<MessageCircle class="w-4 h-4 text-emerald-400 fill-emerald-400" />
				<span>{i18n.isBangla ? 'WhatsApp সাপোর্ট' : 'Prefer WhatsApp?'}</span>
			</a>

			<!-- Hotline Call -->
			<a
				href="tel:09612345678"
				class="inline-flex items-center gap-2 px-3.5 py-2 rounded-2xl bg-white/10 hover:bg-white/15 border border-white/15 text-white text-xs font-bold transition-all shadow-xs cursor-pointer"
			>
				<Phone class="w-4 h-4 text-amber-300" />
				<span>{i18n.isBangla ? 'হটলাইন: ০৯৬১২৩৪৫৬৭৮' : 'Hotline: 09612345678'}</span>
			</a>

			<!-- Open Ticket CTA -->
			<Button
				size="sm"
				onclick={() => (showNewModal = true)}
				class="h-10 px-4 rounded-2xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-indigo-600 hover:to-indigo-700 text-white text-xs font-bold shadow-md shadow-[#5B4DFF]/30 cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1.5" />
				{i18n.isBangla ? 'নতুন সাপোর্ট টিকেট' : '+ New Ticket'}
			</Button>
		</div>
	</div>

	<!-- KPI Summary Metrics (Pathao Benchmark - Image 3) -->
	<div class="grid grid-cols-2 sm:grid-cols-5 gap-3.5">
		<!-- All Issues -->
		<button
			type="button"
			onclick={() => { activeFilter = 'all'; loadTickets(); }}
			class="p-4 rounded-2xl bg-white border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'all'
				? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 shadow-sm'
				: 'border-slate-200/90 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{i18n.isBangla ? 'মোট টিকেট' : 'All Issues'}
				</span>
				<div class="w-7 h-7 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<MessageSquare class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 font-mono">
				{formatNumber(stats.all || total)}
			</div>
		</button>

		<!-- Pending (open) -->
		<button
			type="button"
			onclick={() => { activeFilter = 'open'; loadTickets(); }}
			class="p-4 rounded-2xl bg-white border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'open'
				? 'border-blue-500 ring-2 ring-blue-100 shadow-sm'
				: 'border-slate-200/90 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-blue-600 uppercase tracking-wider">
					{i18n.isBangla ? 'অপেক্ষমাণ' : 'Pending'}
				</span>
				<div class="w-7 h-7 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<Clock class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-blue-600 font-mono">
				{formatNumber(stats.open)}
			</div>
		</button>

		<!-- Assigned & In Review -->
		<button
			type="button"
			onclick={() => { activeFilter = 'in_progress'; loadTickets(); }}
			class="p-4 rounded-2xl bg-white border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'in_progress'
				? 'border-amber-500 ring-2 ring-amber-100 shadow-sm'
				: 'border-slate-200/90 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-amber-600 uppercase tracking-wider">
					{i18n.isBangla ? 'তদন্তাধীন' : 'In Review'}
				</span>
				<div class="w-7 h-7 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<AlertCircle class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-600 font-mono">
				{formatNumber(stats.in_progress + stats.waiting)}
			</div>
		</button>

		<!-- Solved (resolved) -->
		<button
			type="button"
			onclick={() => { activeFilter = 'resolved'; loadTickets(); }}
			class="p-4 rounded-2xl bg-white border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'resolved'
				? 'border-emerald-500 ring-2 ring-emerald-100 shadow-sm'
				: 'border-slate-200/90 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-emerald-600 uppercase tracking-wider">
					{i18n.isBangla ? 'সমাধান হয়েছে' : 'Solved'}
				</span>
				<div class="w-7 h-7 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-emerald-600 font-mono">
				{formatNumber(stats.resolved)}
			</div>
		</button>

		<!-- Closed -->
		<button
			type="button"
			onclick={() => { activeFilter = 'closed'; loadTickets(); }}
			class="p-4 rounded-2xl bg-white border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'closed'
				? 'border-slate-400 ring-2 ring-slate-200 shadow-sm'
				: 'border-slate-200/90 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">
					{i18n.isBangla ? 'বন্ধ (Closed)' : 'Closed'}
				</span>
				<div class="w-7 h-7 rounded-xl bg-slate-100 text-slate-500 flex items-center justify-center">
					<Lock class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-600 font-mono">
				{formatNumber(stats.closed)}
			</div>
		</button>
	</div>

	<!-- Main 2-Column Split Workspace (Steadfast + Pathao Benchmark) -->
	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
		<!-- Left Panel: Ticket Feed & Filtering (40% on Desktop) -->
		<div class="lg:col-span-5 space-y-3 {selectedTicketId ? 'hidden lg:block' : 'block'}">
			<!-- Search & Filter Controls -->
			<div class="p-4 rounded-3xl bg-white border border-slate-200/90 shadow-xs space-y-3">
				<div class="flex items-center gap-2">
					<div class="relative flex-1">
						<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							type="text"
							bind:value={searchQuery}
							placeholder={i18n.isBangla ? 'টিকেট আইডি, বিষয় বা অর্ডার নম্বর...' : 'Search tickets or orders...'}
							class="w-full h-10 pl-10 pr-3 rounded-2xl border border-slate-200 text-xs text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 bg-slate-50/50"
						/>
					</div>
					<Button
						variant="outline"
						size="sm"
						onclick={() => loadTickets()}
						disabled={loading}
						class="h-10 px-3 rounded-2xl border-slate-200 text-slate-600 hover:bg-slate-50 cursor-pointer shrink-0"
						title={i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
					>
						<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
					</Button>
				</div>

				<!-- Filter Chips (Steadfast Style) -->
				<div class="flex items-center gap-1.5 overflow-x-auto pb-1 scrollbar-none">
					{#each [
						{ key: 'all', bn: 'সব', en: 'All' },
						{ key: 'open', bn: 'খোলা', en: 'Open' },
						{ key: 'in_progress', bn: 'প্রক্রিয়াধীন', en: 'In Review' },
						{ key: 'resolved', bn: 'সমাধান', en: 'Solved' },
						{ key: 'closed', bn: 'বন্ধ', en: 'Closed' }
					] as tab}
						{@const isAct = activeFilter === tab.key}
						<button
							type="button"
							onclick={() => { activeFilter = tab.key as FilterTab; loadTickets(); }}
							class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {isAct
								? 'bg-[#5B4DFF] text-white shadow-xs'
								: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
						>
							{i18n.isBangla ? tab.bn : tab.en}
						</button>
					{/each}
				</div>
			</div>

			<!-- Ticket Cards Feed -->
			<div class="space-y-2.5 max-h-[640px] overflow-y-auto pr-1">
				{#if loading && tickets.length === 0}
					<div class="py-16 text-center rounded-3xl bg-white border border-slate-200/90">
						<div class="w-8 h-8 border-3 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
						<p class="text-xs text-slate-500 font-medium">
							{i18n.isBangla ? 'টিকেট লোড হচ্ছে...' : 'Loading tickets...'}
						</p>
					</div>
				{:else if filteredTickets.length === 0}
					<div class="py-14 px-6 text-center rounded-3xl bg-white border border-slate-200/90 space-y-3">
						<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 mx-auto flex items-center justify-center">
							<Headphones class="w-6 h-6" />
						</div>
						<div>
							<p class="text-sm font-bold text-slate-700">
								{searchQuery
									? (i18n.isBangla ? 'অনুসন্ধানে কোনো টিকেট মেলেনি' : 'No tickets match search')
									: (i18n.isBangla ? 'এই বিভাগে কোনো টিকেট নেই' : 'No tickets in this section')}
							</p>
							<p class="text-xs text-slate-400 max-w-xs mx-auto mt-1">
								{i18n.isBangla
									? 'যেকোনো সমস্যার জন্য উপরের বোতাম থেকে নতুন সাপোর্ট টিকেট খুলুন।'
									: 'Click "+ New Ticket" above to reach partner care.'}
							</p>
						</div>
						<Button
							size="sm"
							onclick={() => (showNewModal = true)}
							class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer"
						>
							<Plus class="w-3.5 h-3.5 mr-1.5" />
							{i18n.isBangla ? 'নতুন টিকেট খুলুন' : 'Open Ticket'}
						</Button>
					</div>
				{:else}
					{#each filteredTickets as t (t.id)}
						{@const isSelected = selectedTicketId === t.id}
						{@const catMeta = getCategoryMeta(t.category)}
						{@const stMeta = getStatusMeta(t.status)}
						{@const priMeta = getPriorityMeta(t.priority)}
						{@const CatIcon = catMeta.icon}

						<button
							type="button"
							onclick={() => selectTicket(t)}
							class="w-full text-left p-4 rounded-3xl border transition-all cursor-pointer relative group {isSelected
								? 'bg-violet-50/50 border-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 shadow-sm'
								: 'bg-white border-slate-200/90 hover:border-slate-300 hover:shadow-xs'}"
						>
							<!-- Top line: Category + Date -->
							<div class="flex items-center justify-between gap-2 mb-2">
								<div class="flex items-center gap-1.5 flex-wrap">
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold border {catMeta.cls}">
										<CatIcon class="w-3 h-3" />
										<span>{catMeta.label}</span>
									</span>

									{#if t.order_id}
										<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold font-mono bg-slate-100 text-slate-700">
											<ShoppingBag class="w-2.5 h-2.5 text-[#5B4DFF]" />
											#{t.order_id.slice(0, 8)}
										</span>
									{/if}
								</div>

								<span class="text-[10px] text-slate-400 font-medium whitespace-nowrap">
									{getRelativeTime(t.created_at)}
								</span>
							</div>

							<!-- Subject & Snippet -->
							<div class="space-y-1">
								<h3 class="text-xs font-bold text-slate-900 group-hover:text-[#5B4DFF] transition-colors line-clamp-1">
									{t.subject}
								</h3>
								<p class="text-[11px] text-slate-500 line-clamp-2 leading-relaxed">
									{t.description}
								</p>
							</div>

							<!-- Bottom Status line -->
							<div class="flex items-center justify-between pt-2.5 mt-2.5 border-t border-slate-100/80">
								<div class="flex items-center gap-1.5">
									<span class="w-2 h-2 rounded-full {stMeta.dot}"></span>
									<span class="text-[11px] font-bold {stMeta.cls.split(' ')[1]}">
										{stMeta.label}
									</span>
								</div>

								<div class="flex items-center gap-2">
									{#if t.priority === 'urgent'}
										<span class="text-[10px] font-black uppercase text-rose-600 bg-rose-50 px-2 py-0.5 rounded-md">
											{i18n.isBangla ? 'জরুরি' : 'Urgent'}
										</span>
									{/if}
									<span class="text-[10px] font-mono font-bold text-slate-400">
										#{t.ticket_number || t.id.slice(0, 8)}
									</span>
								</div>
							</div>
						</button>
					{/each}
				{/if}
			</div>
		</div>

		<!-- Right Panel: Selected Ticket Details & Chat Feed (60% on Desktop) -->
		<div class="lg:col-span-7 {selectedTicketId ? 'block' : 'hidden lg:block'} space-y-4">
			{#if activeTicketDetails}
				{@const catMeta = getCategoryMeta(activeTicketDetails.category)}
				{@const stMeta = getStatusMeta(activeTicketDetails.status)}
				{@const priMeta = getPriorityMeta(activeTicketDetails.priority)}
				{@const CatIcon = catMeta.icon}

				<!-- Mobile Back Button -->
				<div class="lg:hidden mb-2">
					<button
						type="button"
						onclick={() => (selectedTicketId = null)}
						class="inline-flex items-center gap-1.5 text-xs font-bold text-[#5B4DFF] bg-violet-50 px-3 py-1.5 rounded-xl cursor-pointer"
					>
						<ChevronLeft class="w-4 h-4" />
						<span>{i18n.isBangla ? 'টিকেট তালিকায় ফিরুন' : 'Back to Ticket List'}</span>
					</button>
				</div>

				<!-- Ticket Context & Header Card -->
				<div class="p-5 rounded-3xl bg-white border border-slate-200/90 shadow-xs space-y-3">
					<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
						<div class="space-y-1">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-xs font-mono font-black text-slate-800 bg-slate-100 px-2.5 py-0.5 rounded-lg flex items-center gap-1.5">
									#{activeTicketDetails.ticket_number || activeTicketDetails.id.slice(0, 8)}
									<button
										type="button"
										onclick={() => copyToClipboard(activeTicketDetails?.ticket_number || activeTicketDetails?.id || '', 'ticket')}
										class="text-slate-400 hover:text-slate-700 cursor-pointer"
										title={i18n.isBangla ? 'কপি করুন' : 'Copy'}
									>
										{#if copiedTicketId}
											<Check class="w-3 h-3 text-emerald-600" />
										{:else}
											<Copy class="w-3 h-3" />
										{/if}
									</button>
								</span>

								<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-lg text-xs font-bold border {catMeta.cls}">
									<CatIcon class="w-3 h-3" />
									<span>{catMeta.label}</span>
								</span>

								<span class="px-2 py-0.5 rounded-lg text-xs font-bold border {priMeta.cls}">
									{priMeta.label}
								</span>
							</div>

							<h2 class="text-base font-black text-slate-900 tracking-tight">
								{activeTicketDetails.subject}
							</h2>
						</div>

						<!-- Action Controls -->
						<div class="flex items-center gap-2 self-start sm:self-center">
							{#if activeTicketDetails.status === 'resolved'}
								<Button
									size="sm"
									onclick={closeTicket}
									class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shadow-xs cursor-pointer"
								>
									<CheckCircle2 class="w-3.5 h-3.5 mr-1" />
									{i18n.isBangla ? 'সমাধান গ্রহণ ও টিকেট বন্ধ' : 'Accept & Close'}
								</Button>
							{:else if activeTicketDetails.status === 'closed'}
								<button
									type="button"
									onclick={() => (showRateModal = true)}
									class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-amber-50 hover:bg-amber-100 text-amber-800 border border-amber-200 text-xs font-bold transition-colors cursor-pointer"
								>
									<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
									<span>{i18n.isBangla ? 'রেটিং দিন' : 'Rate Us'}</span>
								</button>
							{/if}
						</div>
					</div>

					<!-- Associated Order details (if linked) -->
					{#if activeTicketDetails.order_id}
						<div class="p-3 rounded-2xl bg-slate-50 border border-slate-200/80 flex items-center justify-between gap-2 text-xs">
							<div class="flex items-center gap-2">
								<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
								<span class="font-bold text-slate-700">{i18n.isBangla ? 'সম্পর্কিত অর্ডার:' : 'Linked Order:'}</span>
								<span class="font-mono font-semibold text-slate-900">#{activeTicketDetails.order_id.slice(0, 8)}</span>
								<button
									type="button"
									onclick={() => copyToClipboard(activeTicketDetails?.order_id || '', 'order')}
									class="text-slate-400 hover:text-slate-700 cursor-pointer"
								>
									{#if copiedOrderId}
										<Check class="w-3 h-3 text-emerald-600" />
									{:else}
										<Copy class="w-3 h-3" />
									{/if}
								</button>
							</div>

							<a
								href="/merchant/orders"
								class="text-[#5B4DFF] hover:underline font-bold flex items-center gap-1 text-[11px]"
							>
								<span>{i18n.isBangla ? 'অর্ডার দেখুন' : 'View Order'}</span>
								<ExternalLink class="w-3 h-3" />
							</a>
						</div>
					{/if}

					<!-- Original Description Quote -->
					<div class="p-3.5 rounded-2xl bg-slate-50/60 border border-slate-100 text-xs text-slate-600 leading-relaxed">
						<span class="font-bold text-slate-800 block mb-1">
							{i18n.isBangla ? 'মার্চেন্টের বিবরণ:' : 'Initial Description:'}
						</span>
						<p class="whitespace-pre-wrap select-text">{activeTicketDetails.description}</p>
					</div>
				</div>

				<!-- Pathao-style Visual Timeline Stepper -->
				<TicketTimeline
					status={activeTicketDetails.status}
					createdAt={activeTicketDetails.created_at}
					updatedAt={activeTicketDetails.updated_at}
					resolvedAt={activeTicketDetails.resolved_at}
				/>

				<!-- Steadfast-style 2-way Support Chat Feed -->
				<TicketChatFeed
					ticketId={activeTicketDetails.id}
					ticketNumber={activeTicketDetails.ticket_number || activeTicketDetails.id.slice(0, 8)}
					status={activeTicketDetails.status}
					messages={activeTicketDetails.messages || []}
					onMessageSent={() => loadTicketDetails(activeTicketDetails?.id || '', true)}
					onOpenRating={() => (showRateModal = true)}
					onOpenNewTicket={() => (showNewModal = true)}
					onViewImage={(url) => (lightboxImageUrl = url)}
				/>
			{:else}
				<!-- Sleek Placeholder when no ticket is selected (Desktop) -->
				<div class="rounded-3xl border border-slate-200/90 bg-white p-8 sm:p-12 text-center space-y-6 shadow-xs">
					<div class="w-16 h-16 rounded-3xl bg-violet-50 text-[#5B4DFF] mx-auto flex items-center justify-center shadow-inner">
						<Headphones class="w-8 h-8" />
					</div>
					<div class="space-y-1.5 max-w-md mx-auto">
						<h3 class="text-base font-extrabold text-slate-900">
							{i18n.isBangla ? 'একটি টিকেট নির্বাচন করুন বা নতুন শুরু করুন' : 'Select a Ticket or Open a New One'}
						</h3>
						<p class="text-xs text-slate-500 leading-relaxed">
							{i18n.isBangla
								? 'বাম পাশের তালিকা থেকে যেকোনো টিকেটে ক্লিক করে এর অগ্রগতি ও সাপোর্ট টিমের সাথে চ্যাট দেখুন।'
								: 'Choose an active ticket from the left panel to review live progress and chat with our team.'}
						</p>
					</div>

					<Button
						onclick={() => (showNewModal = true)}
						class="rounded-2xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 text-white text-xs font-bold px-6 shadow-md shadow-[#5B4DFF]/25 cursor-pointer"
					>
						<Plus class="w-4 h-4 mr-1.5" />
						{i18n.isBangla ? 'নতুন সাপোর্ট টিকেট তৈরি করুন' : 'Create New Support Ticket'}
					</Button>

					<!-- Quick Knowledge Base FAQs -->
					<div class="pt-6 border-t border-slate-100 text-left space-y-3">
						<h4 class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
							<BookOpen class="w-4 h-4 text-[#5B4DFF]" />
							<span>{i18n.isBangla ? 'সাধারণ প্রশ্নোত্তর (FAQs)' : 'Quick Knowledge Base'}</span>
						</h4>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							{#each [
								{
									q: i18n.isBangla ? 'পে-আউট কত দ্রুত সম্পন্ন হয়?' : 'How long do payouts take?',
									a: i18n.isBangla ? 'স্বয়ংক্রিয়ভাবে প্রতি মঙ্গল ও শুক্রবার, অথবা রিকোয়েস্টের ২৪ ঘণ্টার মধ্যে।' : 'Every Tuesday & Friday automatically, or within 24h of request.'
								},
								{
									q: i18n.isBangla ? 'রাইডার দেরিতে পৌঁছালে কী করব?' : 'What to do if rider is delayed?',
									a: i18n.isBangla ? 'অর্ডার পেজ থেকে "Re-dispatch" করুন অথবা সাপোর্ট টিকেটে অর্ডার আইডি যুক্ত করুন।' : 'Use "Re-dispatch" from the Orders page or open an Urgent ticket.'
								},
								{
									q: i18n.isBangla ? 'রাশ আওয়ার মোড কীভাবে কাজ করে?' : 'How does Rush Hour work?',
									a: i18n.isBangla ? 'টপ বারে রাশ আওয়ার চালু করলে কাস্টমারের ডেলিভারি সময়ে +১৫ মিনিট যুক্ত হয়।' : 'Turning on Rush Hour adds +15 mins to customer delivery estimates.'
								},
								{
									q: i18n.isBangla ? 'অন্যায় কাস্টমার রিফান্ড কীভাবে চ্যালেঞ্জ করবেন?' : 'How to dispute a refund deduction?',
									a: i18n.isBangla ? 'অর্ডার ডিসপিউট ক্যাটাগরিতে টিকেটে প্যাকেজিংয়ের ছবি সংযুক্ত করে জমা দিন।' : 'Submit an Order Dispute ticket with photos of packaged items.'
								}
							] as faq}
								<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-1">
									<p class="text-xs font-bold text-slate-900">{faq.q}</p>
									<p class="text-[11px] text-slate-500 leading-relaxed">{faq.a}</p>
								</div>
							{/each}
						</div>
					</div>
				</div>
			{/if}
		</div>
	</div>
</div>

<!-- Modals -->
<NewTicketModal
	isOpen={showNewModal}
	onClose={() => (showNewModal = false)}
	onCreated={handleTicketCreated}
/>

<RateTicketModal
	isOpen={showRateModal}
	ticketNumber={activeTicketDetails?.ticket_number || activeTicketDetails?.id?.slice(0, 8) || ''}
	onClose={() => (showRateModal = false)}
	onSubmit={(rating, comment) => {
		// Log or send review
	}}
/>

<ImageLightboxModal
	isOpen={Boolean(lightboxImageUrl)}
	imageUrl={lightboxImageUrl || ''}
	onClose={() => (lightboxImageUrl = null)}
/>
