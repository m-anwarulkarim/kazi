<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { callStore } from '$lib/stores/call.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../_lib/merchant.svelte';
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
					t('failed_to_load_support_tickets')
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
					t('ticket_closed_successfully')
				);
				activeTicketDetails.status = 'closed';
				showRateModal = true;
				await loadTickets(true);
			}
		} catch {
			toast.error(t('failed_to_close_ticket'));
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
			toast.success(t('copied_to_clipboard'));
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
					label: t('order_delivery'),
					icon: ShoppingBag,
					cls: 'bg-rose-50 text-rose-700 border-rose-200'
				};
			case 'payment':
				return {
					label: t('payout_billing'),
					icon: CreditCard,
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200'
				};
			case 'driver':
				return {
					label: t('rider_behavior'),
					icon: Bike,
					cls: 'bg-amber-50 text-amber-700 border-amber-200'
				};
			case 'merchant':
				return {
					label: t('menu_catalog'),
					icon: UtensilsCrossed,
					cls: 'bg-violet-50 text-primary border-violet-200'
				};
			case 'account':
				return {
					label: t('account_kyb'),
					icon: Settings,
					cls: 'bg-blue-50 text-blue-700 border-blue-200'
				};
			default:
				return {
					label: t('general_support'),
					icon: HelpCircle,
					cls: 'bg-muted text-foreground border-border'
				};
		}
	}

	function getStatusMeta(status: string) {
		switch (status) {
			case 'open':
				return {
					label: t('ref_tab_pending'),
					cls: 'bg-blue-50 text-blue-700 border-blue-200',
					dot: 'bg-blue-500'
				};
			case 'waiting':
				return {
					label: t('assigned'),
					cls: 'bg-indigo-50 text-indigo-700 border-indigo-200',
					dot: 'bg-indigo-500'
				};
			case 'in_progress':
				return {
					label: t('in_review_127'),
					cls: 'bg-amber-50 text-amber-700 border-amber-200',
					dot: 'bg-amber-500'
				};
			case 'resolved':
				return {
					label: t('resolved'),
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200',
					dot: 'bg-emerald-500'
				};
			case 'closed':
				return {
					label: t('closed'),
					cls: 'bg-muted text-muted-foreground border-border',
					dot: 'bg-muted-foreground/50'
				};
			default:
				return {
					label: status,
					cls: 'bg-muted text-muted-foreground border-border',
					dot: 'bg-muted-foreground/50'
				};
		}
	}

	function getPriorityMeta(prio: string) {
		switch (prio) {
			case 'urgent':
				return {
					label: t('urgent'),
					cls: 'bg-rose-50 text-rose-700 border-rose-200'
				};
			case 'high':
				return {
					label: t('high'),
					cls: 'bg-orange-50 text-orange-700 border-orange-200'
				};
			default:
				return {
					label: t('normal'),
					cls: 'bg-muted text-muted-foreground border-border'
				};
		}
	}

	function getRelativeTime(timestamp: string) {
		if (!timestamp) return '';
		const diff = Date.now() - new Date(timestamp).getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return t('admin_courier_just_now');
		if (mins < 60) return t('ui_m_ago', { p0: mins });
		const hours = Math.floor(mins / 60);
		if (hours < 24) return t('ui_h_ago_2', { p0: hours });
		const days = Math.floor(hours / 24);
		return t('ui_d_ago', { p0: days });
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
		{t('merchant_support_dispute_resolution_kazi_merchant')}
	</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-10">
	<!-- Top Support Header -->
	<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white p-6 rounded-3xl shadow-lg border border-border">
		<div class="space-y-1.5">
			<div class="flex items-center gap-2">
				<div class="w-10 h-10 rounded-2xl bg-primary/30 border border-primary/40 flex items-center justify-center text-violet-300 shadow-inner">
					<Headphones class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl sm:text-2xl font-black tracking-tight">
						{t('merchant_support_partner_care')}
					</h1>
					<p class="text-xs text-muted-foreground">
						{t('247_live_order_resolution_payout_assistance_and_di')}
					</p>
					<div class="pt-2">
						<button
							type="button"
							onclick={() =>
								callStore.startCall({
									caller_name: merchantStore.profile?.name || 'KAZI Merchant',
									caller_phone: merchantStore.profile?.phone || '',
									caller_role: 'merchant',
									topic: 'Merchant Partner Support Call'
								})}
							disabled={callStore.callState !== 'idle'}
							class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black shadow-sm cursor-pointer transition-colors disabled:opacity-60"
						>
							<Phone class="w-3.5 h-3.5 shrink-0" />
							<span>Call KAZI Admin Support (Live Audio)</span>
						</button>
					</div>
				</div>
			</div>
		</div>

		<!-- Action Pills -->
		<div class="flex items-center gap-2.5 flex-wrap">
			<!-- WhatsApp Direct Escalation (Steadfast Benchmark) -->
			<a
				href="https://wa.me/{getCountryPlaceholders(country.code, country.current).supportHotline.whatsapp}?text=Hello%20Kazi%20Merchant%20Support"
				target="_blank"
				rel="noreferrer"
				class="inline-flex items-center gap-2 px-3.5 py-2 rounded-2xl bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/30 text-emerald-300 text-xs font-bold transition-all shadow-xs cursor-pointer"
			>
				<MessageCircle class="w-4 h-4 text-emerald-400 fill-emerald-400" />
				<span>{t('prefer_whatsapp')}</span>
			</a>

			<!-- Hotline Call -->
			<a
				href="tel:{getCountryPlaceholders(country.code, country.current).supportHotline.tel}"
				class="inline-flex items-center gap-2 px-3.5 py-2 rounded-2xl bg-background/10 hover:bg-background/15 border border-white/15 text-white text-xs font-bold transition-all shadow-xs cursor-pointer"
			>
				<Phone class="w-4 h-4 text-amber-300" />
				<span>Hotline: {getCountryPlaceholders(country.code, country.current).supportHotline.display}</span>
			</a>

			<!-- Open Ticket CTA -->
			<Button
				size="sm"
				onclick={() => goto('/merchant/support/new')}
				class="h-10 px-4 rounded-2xl bg-gradient-to-r from-primary to-indigo-600 hover:from-indigo-600 hover:to-indigo-700 text-white text-xs font-bold shadow-md shadow-primary/30 cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1.5" />
				{t('new_ticket')}
			</Button>
		</div>
	</div>

	<!-- KPI Summary Metrics (Pathao Benchmark - Image 3) -->
	<div class="grid grid-cols-2 sm:grid-cols-5 gap-3.5">
		<!-- All Issues -->
		<button
			type="button"
			onclick={() => { activeFilter = 'all'; loadTickets(); }}
			class="p-4 rounded-2xl bg-background border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'all'
				? 'border-primary ring-2 ring-primary/20 shadow-sm'
				: 'border-border/90 hover:border-border'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
					{t('all_issues')}
				</span>
				<div class="w-7 h-7 rounded-xl bg-violet-50 text-primary flex items-center justify-center">
					<MessageSquare class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-foreground font-mono">
				{formatNumber(stats.all || total)}
			</div>
		</button>

		<!-- Pending (open) -->
		<button
			type="button"
			onclick={() => { activeFilter = 'open'; loadTickets(); }}
			class="p-4 rounded-2xl bg-background border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'open'
				? 'border-blue-500 ring-2 ring-blue-100 shadow-sm'
				: 'border-border/90 hover:border-border'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-blue-600 uppercase tracking-wider">
					{t('ref_tab_pending')}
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
			class="p-4 rounded-2xl bg-background border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'in_progress'
				? 'border-amber-500 ring-2 ring-amber-100 shadow-sm'
				: 'border-border/90 hover:border-border'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-amber-600 uppercase tracking-wider">
					{t('in_review_127')}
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
			class="p-4 rounded-2xl bg-background border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'resolved'
				? 'border-emerald-500 ring-2 ring-emerald-100 shadow-sm'
				: 'border-border/90 hover:border-border'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-emerald-600 uppercase tracking-wider">
					{t('solved')}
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
			class="p-4 rounded-2xl bg-background border text-left transition-all shadow-xs cursor-pointer {activeFilter === 'closed'
				? 'border-border ring-2 ring-border shadow-sm'
				: 'border-border/90 hover:border-border'}"
		>
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
					{t('closed')}
				</span>
				<div class="w-7 h-7 rounded-xl bg-muted text-muted-foreground flex items-center justify-center">
					<Lock class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-muted-foreground font-mono">
				{formatNumber(stats.closed)}
			</div>
		</button>
	</div>

	<!-- Main 2-Column Split Workspace (Steadfast + Pathao Benchmark) -->
	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
		<!-- Left Panel: Ticket Feed & Filtering (40% on Desktop) -->
		<div class="lg:col-span-5 space-y-3 {selectedTicketId ? 'hidden lg:block' : 'block'}">
			<!-- Search & Filter Controls -->
			<div class="p-4 rounded-3xl bg-background border border-border/90 shadow-xs space-y-3">
				<div class="flex items-center gap-2">
					<div class="relative flex-1">
						<Search class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							type="text"
							bind:value={searchQuery}
							placeholder={t('search_tickets_or_orders')}
							class="w-full h-10 pl-10 pr-3 rounded-2xl border border-border text-xs text-foreground placeholder-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary/30 bg-muted/50"
						/>
					</div>
					<Button
						variant="outline"
						size="sm"
						onclick={() => loadTickets()}
						disabled={loading}
						class="h-10 px-3 rounded-2xl border-border text-muted-foreground hover:bg-muted cursor-pointer shrink-0"
						title={t('refresh')}
					>
						<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
					</Button>
				</div>

				<!-- Filter Chips (Steadfast Style) -->
				<div class="flex items-center gap-1.5 overflow-x-auto pb-1 scrollbar-none">
					{#each [
						{ key: 'all', bn: '', en: 'All' },
						{ key: 'open', bn: '', en: 'Open' },
						{ key: 'in_progress', bn: '', en: 'In Review' },
						{ key: 'resolved', bn: '', en: 'Solved' },
						{ key: 'closed', bn: '', en: 'Closed' }
					] as tab}
						{@const isAct = activeFilter === tab.key}
						<button
							type="button"
							onclick={() => { activeFilter = tab.key as FilterTab; loadTickets(); }}
							class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap {isAct
								? 'bg-primary text-white shadow-xs'
								: 'bg-muted text-muted-foreground hover:bg-muted'}"
						>
							{i18n.isBangla ? tab.bn : tab.en}
						</button>
					{/each}
				</div>
			</div>

			<!-- Ticket Cards Feed -->
			<div class="space-y-2.5 max-h-[640px] overflow-y-auto pr-1">
				{#if loading && tickets.length === 0}
					<div class="py-16 text-center rounded-3xl bg-background border border-border/90">
						<div class="w-8 h-8 border-3 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
						<p class="text-xs text-muted-foreground font-medium">
							{t('loading_tickets')}
						</p>
					</div>
				{:else if filteredTickets.length === 0}
					<div class="py-14 px-6 text-center rounded-3xl bg-background border border-border/90 space-y-3">
						<div class="w-12 h-12 rounded-2xl bg-muted text-muted-foreground mx-auto flex items-center justify-center">
							<Headphones class="w-6 h-6" />
						</div>
						<div>
							<p class="text-sm font-bold text-foreground">
								{searchQuery
									? (t('no_tickets_match_search'))
									: (t('no_tickets_in_this_section'))}
							</p>
							<p class="text-xs text-muted-foreground max-w-xs mx-auto mt-1">
								{t('click_new_ticket_above_to_reach_partner_care')}
							</p>
						</div>
						<Button
							size="sm"
							onclick={() => goto('/merchant/support/new')}
							class="rounded-xl bg-primary text-white text-xs font-bold cursor-pointer"
						>
							<Plus class="w-3.5 h-3.5 mr-1.5" />
							{t('open_ticket')}
						</Button>
					</div>
				{:else}
					{#each filteredTickets as ticket (ticket.id)}
						{@const isSelected = selectedTicketId === ticket.id}
						{@const catMeta = getCategoryMeta(ticket.category)}
						{@const stMeta = getStatusMeta(ticket.status)}
						{@const priMeta = getPriorityMeta(ticket.priority)}
						{@const CatIcon = catMeta.icon}

						<button
							type="button"
							onclick={() => selectTicket(ticket)}
							class="w-full text-left p-4 rounded-3xl border transition-all cursor-pointer relative group {isSelected
								? 'bg-violet-50/50 border-primary ring-2 ring-primary/20 shadow-sm'
								: 'bg-background border-border/90 hover:border-border hover:shadow-xs'}"
						>
							<!-- Top line: Category + Date -->
							<div class="flex items-center justify-between gap-2 mb-2">
								<div class="flex items-center gap-1.5 flex-wrap">
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold border {catMeta.cls}">
										<CatIcon class="w-3 h-3" />
										<span>{catMeta.label}</span>
									</span>

									{#if ticket.order_id}
										<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold font-mono bg-muted text-foreground">
											<ShoppingBag class="w-2.5 h-2.5 text-primary" />
											#{ticket.order_id.slice(0, 8)}
										</span>
									{/if}
								</div>

								<span class="text-[10px] text-muted-foreground font-medium whitespace-nowrap">
									{getRelativeTime(ticket.created_at)}
								</span>
							</div>

							<!-- Subject & Snippet -->
							<div class="space-y-1">
								<h3 class="text-xs font-bold text-foreground group-hover:text-primary transition-colors line-clamp-1">
									{ticket.subject}
								</h3>
								<p class="text-[11px] text-muted-foreground line-clamp-2 leading-relaxed">
									{ticket.description}
								</p>
							</div>

							<!-- Bottom Status line -->
							<div class="flex items-center justify-between pt-2.5 mt-2.5 border-t border-border/80">
								<div class="flex items-center gap-1.5">
									<span class="w-2 h-2 rounded-full {stMeta.dot}"></span>
									<span class="text-[11px] font-bold {stMeta.cls.split(' ')[1]}">
										{stMeta.label}
									</span>
								</div>

								<div class="flex items-center gap-2">
									{#if ticket.priority === 'urgent'}
										<span class="text-[10px] font-black uppercase text-rose-600 bg-rose-50 px-2 py-0.5 rounded-md">
											{t('urgent')}
										</span>
									{/if}
									<span class="text-[10px] font-mono font-bold text-muted-foreground">
										#{ticket.ticket_number || ticket.id.slice(0, 8)}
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
						class="inline-flex items-center gap-1.5 text-xs font-bold text-primary bg-violet-50 px-3 py-1.5 rounded-xl cursor-pointer"
					>
						<ChevronLeft class="w-4 h-4" />
						<span>{t('back_to_ticket_list')}</span>
					</button>
				</div>

				<!-- Ticket Context & Header Card -->
				<div class="p-5 rounded-3xl bg-background border border-border/90 shadow-xs space-y-3">
					<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
						<div class="space-y-1">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-xs font-mono font-black text-foreground bg-muted px-2.5 py-0.5 rounded-lg flex items-center gap-1.5">
									#{activeTicketDetails.ticket_number || activeTicketDetails.id.slice(0, 8)}
									<button
										type="button"
										onclick={() => copyToClipboard(activeTicketDetails?.ticket_number || activeTicketDetails?.id || '', 'ticket')}
										class="text-muted-foreground hover:text-foreground cursor-pointer"
										title={t('ord_detail_copy')}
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

							<h2 class="text-base font-black text-foreground tracking-tight">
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
									{t('accept_close')}
								</Button>
							{:else if activeTicketDetails.status === 'closed'}
								<button
									type="button"
									onclick={() => (showRateModal = true)}
									class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-amber-50 hover:bg-amber-100 text-amber-800 border border-amber-200 text-xs font-bold transition-colors cursor-pointer"
								>
									<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
									<span>{t('rate_us')}</span>
								</button>
							{/if}
						</div>
					</div>

					<!-- Associated Order details (if linked) -->
					{#if activeTicketDetails.order_id}
						<div class="p-3 rounded-2xl bg-muted border border-border/80 flex items-center justify-between gap-2 text-xs">
							<div class="flex items-center gap-2">
								<ShoppingBag class="w-4 h-4 text-primary" />
								<span class="font-bold text-foreground">{t('linked_order')}</span>
								<span class="font-mono font-semibold text-foreground">#{activeTicketDetails.order_id.slice(0, 8)}</span>
								<button
									type="button"
									onclick={() => copyToClipboard(activeTicketDetails?.order_id || '', 'order')}
									class="text-muted-foreground hover:text-foreground cursor-pointer"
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
								class="text-primary hover:underline font-bold flex items-center gap-1 text-[11px]"
							>
								<span>{t('view_order')}</span>
								<ExternalLink class="w-3 h-3" />
							</a>
						</div>
					{/if}

					<!-- Original Description Quote -->
					<div class="p-3.5 rounded-2xl bg-muted/60 border border-border text-xs text-muted-foreground leading-relaxed">
						<span class="font-bold text-foreground block mb-1">
							{t('initial_description')}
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
					onOpenNewTicket={() => goto('/merchant/support/new')}
					onViewImage={(url) => (lightboxImageUrl = url)}
				/>
			{:else}
				<!-- Sleek Placeholder when no ticket is selected (Desktop) -->
				<div class="rounded-3xl border border-border/90 bg-background p-8 sm:p-12 text-center space-y-6 shadow-xs">
					<div class="w-16 h-16 rounded-3xl bg-violet-50 text-primary mx-auto flex items-center justify-center shadow-inner">
						<Headphones class="w-8 h-8" />
					</div>
					<div class="space-y-1.5 max-w-md mx-auto">
						<h3 class="text-base font-extrabold text-foreground">
							{t('select_a_ticket_or_open_a_new_one')}
						</h3>
						<p class="text-xs text-muted-foreground leading-relaxed">
							{t('choose_an_active_ticket_from_the_left_panel_to_rev')}
						</p>
					</div>

					<Button
						onclick={() => goto('/merchant/support/new')}
						class="rounded-2xl bg-gradient-to-r from-primary to-indigo-600 text-white text-xs font-bold px-6 shadow-md shadow-primary/25 cursor-pointer"
					>
						<Plus class="w-4 h-4 mr-1.5" />
						{t('create_new_support_ticket')}
					</Button>

					<!-- Quick Knowledge Base FAQs -->
					<div class="pt-6 border-t border-border text-left space-y-3">
						<h4 class="text-xs font-bold text-foreground flex items-center gap-1.5">
							<BookOpen class="w-4 h-4 text-primary" />
							<span>{t('quick_knowledge_base')}</span>
						</h4>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							{#each [
								{
									q: t('how_long_do_payouts_take'),
									a: t('every_tuesday_friday_automatically_or_within_24h_o')
								},
								{
									q: t('what_to_do_if_rider_is_delayed'),
									a: t('use_redispatch_from_the_orders_page_or_open_an_urg')
								},
								{
									q: t('how_does_rush_hour_work'),
									a: t('turning_on_rush_hour_adds_15_mins_to_customer_deli')
								},
								{
									q: t('how_to_dispute_a_refund_deduction'),
									a: t('submit_an_order_dispute_ticket_with_photos_of_pack')
								}
							] as faq}
								<div class="p-3.5 rounded-2xl bg-muted border border-border/80 space-y-1">
									<p class="text-xs font-bold text-foreground">{faq.q}</p>
									<p class="text-[11px] text-muted-foreground leading-relaxed">{faq.a}</p>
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
