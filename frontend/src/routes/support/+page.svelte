<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Headphones,
		Plus,
		Clock,
		CheckCircle2,
		AlertCircle,
		Loader2,
		ArrowRight,
		TicketCheck,
		RefreshCw,
		Sparkles,
		Send,
		MessageSquare,
		Bot,
		ShieldCheck,
		Phone
	} from 'lucide-svelte';

	interface SupportTicket {
		id: string;
		ticket_number: string;
		customer_id: string;
		order_id?: string;
		category: string;
		subject: string;
		description: string;
		photo_url_1?: string;
		photo_url_2?: string;
		status: string;
		admin_notes?: string;
		resolved_at?: string;
		created_at: string;
	}

	interface SupportMessage {
		id: string;
		role: 'user' | 'assistant';
		content: string;
		suggestions?: string[];
		action?: { type: string; payload?: any };
		time: string;
	}

	interface SupportApiResponse {
		reply: string;
		action?: { type: string; payload?: any };
		suggestions?: string[];
		order_context?: string;
	}

	const categories = [
		{ value: 'FOOD_QUALITY', label: 'Food quality issue' },
		{ value: 'DELIVERY_ISSUE', label: 'Delivery issue' },
		{ value: 'PAYMENT', label: 'Payment issue' },
		{ value: 'APP_BUG', label: 'App bug / error' },
		{ value: 'OTHER', label: 'Other' }
	];

	let activeView = $state<'ai' | 'tickets'>('ai');
	let tickets = $state<SupportTicket[]>([]);
	let loading = $state(true);
	let submitting = $state(false);

	let formCategory = $state('FOOD_QUALITY');
	let formSubject = $state('');
	let formDescription = $state('');
	let formOrderId = $state('');

	let supportInput = $state('');
	let supportLoading = $state(false);
	let supportMessages = $state<SupportMessage[]>([
		{
			id: 'welcome',
			role: 'assistant',
			content: 'Welcome to KAZI Care 24/7 AI support. Ask me any question about your order, delivery or refund — I will resolve it right away.',
			suggestions: ['Where is my order?', 'Why is it delayed?', 'What is the refund policy?', 'Open support ticket'],
			time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
		}
	]);

	async function sendSupportMessage(customText?: string) {
		const text = customText || supportInput;
		if (!text.trim() || supportLoading) return;

		const userMsg: SupportMessage = {
			id: 'usr_' + Date.now(),
			role: 'user',
			content: text.trim(),
			time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
		};

		supportMessages = [...supportMessages, userMsg];
		if (!customText) supportInput = '';
		supportLoading = true;

		try {
			const res = await api.post<SupportApiResponse>('/ai/support/chat', {
				message: text.trim(),
				language: i18n.locale
			});

			if (res.success && res.data) {
				const botMsg: SupportMessage = {
					id: 'bot_' + Date.now(),
					role: 'assistant',
					content: res.data.reply,
					suggestions: res.data.suggestions,
					action: res.data.action,
					time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
				};
				supportMessages = [...supportMessages, botMsg];
			} else {
				throw new Error('Support API error');
			}
		} catch {
			supportMessages = [
				...supportMessages,
				{
					id: 'err_' + Date.now(),
					role: 'assistant',
					content: 'Sorry, there was a brief connection issue. You can create a support ticket directly using the button below.',
					action: { type: 'create_ticket', payload: { subject: text } },
					time: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
				}
			];
		} finally {
			supportLoading = false;
		}
	}

	function handleActionClick(action: { type: string; payload?: any }) {
		if (action.type === 'create_ticket') {
			activeView = 'tickets';
			if (action.payload?.subject) {
				formSubject = action.payload.subject;
			}
			toast.info(t('p4_toast_a9cf4292'));
		}
	}

	async function loadTickets() {
		try {
			loading = true;
			const res = await api.get<{ tickets: SupportTicket[]; total: number }>('/support/tickets');
			if (res.success && res.data) {
				tickets = res.data.tickets ?? [];
			}
		} catch (err: unknown) {
			const status = (err as { status?: number })?.status;
			if (status !== 401) {
				toast.error(t('p4_toast_ef0a2538'));
			}
			tickets = [];
		} finally {
			loading = false;
		}
	}

	async function createTicket() {
		if (!formSubject.trim() || !formDescription.trim()) {
			toast.error(t('p4_toast_2926a9a1'));
			return;
		}
		if (formSubject.trim().length < 5) {
			toast.error(t('p4_toast_12c1b678'));
			return;
		}
		if (formDescription.trim().length < 10) {
			toast.error(t('p4_toast_a35cb81a'));
			return;
		}

		try {
			submitting = true;
			const body: Record<string, unknown> = {
				category: formCategory,
				subject: formSubject.trim(),
				description: formDescription.trim()
			};
			if (formOrderId.trim()) {
				body.order_id = formOrderId.trim();
			}

			const res = await api.post<SupportTicket>('/support/tickets', body);
			if (res.success) {
				toast.success(t('p4_toast_7ed7e461'));
				formSubject = '';
				formDescription = '';
				formOrderId = '';
				formCategory = 'FOOD_QUALITY';
				await loadTickets();
			} else {
				toast.error(res.message || 'Failed to create ticket');
			}
		} catch {
			toast.error(t('p4_toast_d910c26b'));
		} finally {
			submitting = false;
		}
	}

	function getStatusBadge(status: string): { text: string; class: string } {
		switch (status.toLowerCase()) {
			case 'open':
				return { text: 'Open', class: 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-800' };
			case 'in_progress':
				return { text: 'In progress', class: 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'resolved':
				return { text: 'Resolved', class: 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'closed':
				return { text: 'Closed', class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
			default:
				return { text: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
		}
	}

	function getCategoryLabel(cat: string): string {
		return categories.find((c) => c.value === cat)?.label || cat;
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString(i18n.intlLocale, {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	onMount(() => {
		loadTickets();
	});
</script>

<svelte:head>
	<title>Support Center | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen pb-20">
	<div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
		<!-- Header -->
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-center gap-3">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/20 flex items-center justify-center text-white shadow-sm shadow-[#00EB79]/25">
					<Headphones class="w-6 h-6" />
				</div>
				<div>
					<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">Support Center</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Tell us your issue and we will resolve it</p>
				</div>
			</div>
			<div class="flex items-center gap-2 flex-wrap">
				<button
					type="button"
					onclick={() =>
						callStore.startCall({
							caller_name: auth.user?.full_name || 'KAZI Customer',
							caller_phone: auth.user?.phone || '',
							caller_role: 'customer',
							topic: 'Customer Support Call'
						})}
					disabled={callStore.callState !== 'idle'}
					class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black shadow-sm transition-colors cursor-pointer disabled:opacity-60"
				>
					<Phone class="w-4 h-4 shrink-0" />
					<span>Call Support</span>
				</button>
				<a
					href="/support/refund"
					class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 text-xs font-bold transition-colors"
				>
					<span>Refund Request</span>
					<ArrowRight class="w-3.5 h-3.5" />
				</a>
			</div>
		</div>

		<!-- Tabs: 24/7 AI Support vs Tickets -->
		<div class="flex items-center gap-2 p-1.5 rounded-2xl bg-slate-100 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
			<button
				type="button"
				onclick={() => (activeView = 'ai')}
				class="flex-1 flex items-center justify-center gap-2 py-2.5 px-4 rounded-xl text-xs font-bold transition-all cursor-pointer {activeView === 'ai' ? 'bg-white dark:bg-slate-800 text-violet-700 dark:text-violet-300 shadow-sm border border-slate-200/50 dark:border-slate-700' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
			>
				<Sparkles class="w-4 h-4 text-violet-600" />
				<span>KAZI Care 24/7 AI Support (Instant)</span>
			</button>
			<button
				type="button"
				onclick={() => (activeView = 'tickets')}
				class="flex-1 flex items-center justify-center gap-2 py-2.5 px-4 rounded-xl text-xs font-bold transition-all cursor-pointer {activeView === 'tickets' ? 'bg-white dark:bg-slate-800 text-[#00EB79] shadow-sm border border-slate-200/50 dark:border-slate-700' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
			>
				<TicketCheck class="w-4 h-4" />
				<span>Support Tickets & Refunds ({tickets.length})</span>
			</button>
		</div>

		{#if activeView === 'ai'}
			<!-- 24/7 AI Support Assistant Container -->
			<div class="space-y-6">
				<!-- Quick Highlights -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div class="p-3.5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 flex items-center gap-3 shadow-2xs">
						<div class="w-9 h-9 rounded-xl bg-violet-500/10 text-violet-600 flex items-center justify-center shrink-0">
							<Clock class="w-4.5 h-4.5" />
						</div>
						<div>
							<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Instant Assistance</p>
							<p class="text-[11px] text-slate-500">24/7 replies with no waiting</p>
						</div>
					</div>

					<div class="p-3.5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 flex items-center gap-3 shadow-2xs">
						<div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0">
							<ShieldCheck class="w-4.5 h-4.5" />
						</div>
						<div>
							<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Easy Refund Policy</p>
							<p class="text-[11px] text-slate-500">Claim within 2 hours of delivery</p>
						</div>
					</div>

					<div class="p-3.5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 flex items-center gap-3 shadow-2xs">
						<div class="w-9 h-9 rounded-xl bg-indigo-500/10 text-indigo-600 flex items-center justify-center shrink-0">
							<Headphones class="w-4.5 h-4.5" />
						</div>
						<div>
							<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Human Escalation</p>
							<p class="text-[11px] text-slate-500">1-click ticket when needed</p>
						</div>
					</div>
				</div>

				<!-- Chat Box -->
				<div class="rounded-3xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-sm overflow-hidden flex flex-col h-[520px]">
					<!-- Chat Header -->
					<div class="px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/50 flex items-center justify-between">
						<div class="flex items-center gap-3">
							<div class="w-8 h-8 rounded-xl bg-gradient-to-tr from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white flex items-center justify-center shadow-xs">
								<Bot class="w-4 h-4" />
							</div>
							<div>
								<h3 class="text-xs font-black text-slate-900 dark:text-white">KAZI Care AI Assistant</h3>
								<p class="text-[10px] text-emerald-600 font-bold flex items-center gap-1">
									<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
									Online &amp; Active (KAZI AI Assistant)
								</p>
							</div>
						</div>
						<Button
							variant="outline"
							size="sm"
							class="text-xs rounded-xl h-8 text-slate-600 cursor-pointer"
							onclick={() => (activeView = 'tickets')}
						>
							Support Ticket Form
						</Button>
					</div>

					<!-- Message Stream -->
					<div class="flex-1 overflow-y-auto p-4 space-y-4">
						{#each supportMessages as msg (msg.id)}
							{#if msg.role === 'user'}
								<div class="flex justify-end">
									<div class="max-w-[80%] px-4 py-2.5 rounded-2xl rounded-br-xs bg-[#00EB79] text-[#04110D] text-xs leading-relaxed shadow-xs">
										{msg.content}
										<div class="text-[9px] text-indigo-200 text-right mt-1">{msg.time}</div>
									</div>
								</div>
							{:else}
								<div class="flex justify-start">
									<div class="max-w-[85%] space-y-2">
										<div class="px-4 py-3 rounded-2xl rounded-bl-xs bg-slate-100 dark:bg-slate-800/80 text-slate-800 dark:text-slate-200 text-xs leading-relaxed whitespace-pre-line border border-slate-200/50 dark:border-slate-700/50">
											{msg.content}
											<div class="text-[9px] text-slate-400 mt-1">{msg.time}</div>
										</div>

										{#if msg.action}
											<div class="ml-1">
												<button
													type="button"
													onclick={() => msg.action && handleActionClick(msg.action)}
													class="px-3.5 py-1.5 rounded-xl bg-violet-600 hover:bg-violet-700 text-white text-xs font-bold transition-all cursor-pointer shadow-xs inline-flex items-center gap-1.5"
												>
													<Plus class="w-3.5 h-3.5" />
													<span>Go to Support Ticket Form</span>
												</button>
											</div>
										{/if}

										{#if msg.suggestions && msg.suggestions.length > 0}
											<div class="flex flex-wrap gap-1.5 ml-1 pt-1">
												{#each msg.suggestions as sug}
													<button
														type="button"
														onclick={() => sendSupportMessage(sug)}
														class="px-3 py-1 rounded-full bg-white dark:bg-slate-800 text-[11px] font-medium text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 hover:border-violet-400 hover:text-violet-600 transition-all cursor-pointer shadow-2xs"
													>
														{sug}
													</button>
												{/each}
											</div>
										{/if}
									</div>
								</div>
							{/if}
						{/each}

						{#if supportLoading}
							<div class="flex justify-start">
								<div class="px-4 py-2.5 rounded-2xl rounded-bl-xs bg-slate-100 dark:bg-slate-800 flex items-center gap-2">
									<Loader2 class="w-3.5 h-3.5 animate-spin text-violet-600" />
									<span class="text-xs text-slate-500">KAZI Care is finding a solution...</span>
								</div>
							</div>
						{/if}
					</div>

					<!-- Chat Input Bar -->
					<div class="p-3 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/50">
						<form
							onsubmit={(e) => {
								e.preventDefault();
								sendSupportMessage();
							}}
							class="flex items-center gap-2"
						>
							<input
								type="text"
								bind:value={supportInput}
								placeholder="Type your question or issue (e.g. 'Where is my order?')..."
								class="flex-1 px-4 py-2.5 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30"
								disabled={supportLoading}
							/>
							<Button
								type="submit"
								disabled={!supportInput.trim() || supportLoading}
								class="rounded-xl bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] h-10 px-4 text-xs font-bold cursor-pointer"
							>
								<Send class="w-3.5 h-3.5" />
							</Button>
						</form>
					</div>
				</div>
			</div>
		{:else}
		<!-- Create Ticket Form -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Plus class="w-4 h-4 text-[#00EB79]" />
					Create New Support Ticket
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Category -->
					<div class="space-y-1.5">
						<label for="category" class="text-xs font-bold text-slate-700 dark:text-slate-300">Issue Type *</label>
						<select
							id="category"
							bind:value={formCategory}
							class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:bg-white transition-all"
						>
							{#each categories as cat}
								<option value={cat.value}>{cat.label}</option>
							{/each}
						</select>
					</div>

					<!-- Order ID (optional) -->
					<div class="space-y-1.5">
						<label for="orderId" class="text-xs font-bold text-slate-700 dark:text-slate-300">Order ID (optional)</label>
						<Input
							id="orderId"
							type="text"
							bind:value={formOrderId}
							placeholder="Order ID"
							class="rounded-xl"
						/>
					</div>
				</div>

				<!-- Subject -->
				<div class="space-y-1.5">
					<label for="subject" class="text-xs font-bold text-slate-700 dark:text-slate-300">Subject *</label>
					<Input
						id="subject"
						bind:value={formSubject}
						placeholder="Briefly describe the issue"
						class="rounded-xl"
					/>
				</div>

				<!-- Description -->
				<div class="space-y-1.5">
					<label for="description" class="text-xs font-bold text-slate-700 dark:text-slate-300">Detailed Description *</label>
					<textarea
						id="description"
						bind:value={formDescription}
						placeholder="Provide details of your issue (at least 10 characters)..."
						rows="4"
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:bg-white transition-all resize-none"
					></textarea>
				</div>

				<Button
					onclick={createTicket}
					disabled={submitting}
					class="rounded-xl bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] text-xs font-bold px-6 py-2.5 shadow-sm"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						Submitting...
					{:else}
						<TicketCheck class="w-4 h-4 mr-1.5" />
						Submit Ticket
					{/if}
				</Button>
			</CardContent>
		</Card>

		<!-- Tickets List -->
		<div class="space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Clock class="w-4.5 h-4.5 text-[#00EB79]" />
					My Tickets
				</h2>
				<button
					onclick={loadTickets}
					class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-[#00EB79] flex items-center gap-1.5 transition-colors"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					Refresh
				</button>
			</div>

			{#if loading}
				<div class="space-y-3">
					{#each [1, 2, 3] as _}
						<div class="h-24 rounded-2xl bg-slate-200 animate-pulse"></div>
					{/each}
				</div>
			{:else if tickets.length === 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-xs">
					<CardContent class="py-12 text-center space-y-3">
						<Headphones class="w-12 h-12 text-slate-300 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">No tickets yet</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">You have not created any support tickets yet.</p>
					</CardContent>
				</Card>
			{:else}
				<div class="space-y-3">
					{#each tickets as ticket}
						{@const badge = getStatusBadge(ticket.status)}
						<Card class="rounded-2xl border-slate-200/80 shadow-xs hover:shadow-md transition-all">
							<CardContent class="p-5">
								<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
									<div class="flex-1 min-w-0 space-y-1.5">
										<div class="flex items-center gap-2 flex-wrap">
											<span class="text-xs font-mono font-bold text-[#00EB79]">
												{ticket.ticket_number}
											</span>
											<Badge variant="outline" class="text-[10px] font-bold {badge.class}">
												{badge.text}
											</Badge>
											<Badge variant="outline" class="text-[10px] font-bold bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700">
												{getCategoryLabel(ticket.category)}
											</Badge>
										</div>
										<h4 class="font-bold text-sm text-slate-900 dark:text-white truncate">{ticket.subject}</h4>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-1">{ticket.description}</p>
									</div>

									<div class="text-right shrink-0 space-y-1">
										<p class="text-[11px] text-slate-400 dark:text-slate-500">{formatDate(ticket.created_at)}</p>
										{#if ticket.order_id}
											<p class="text-[10px] text-slate-400 dark:text-slate-500">Order #{ticket.order_id}</p>
										{/if}
										{#if ticket.resolved_at}
											<div class="flex items-center gap-1 text-[10px] text-emerald-600 justify-end">
												<CheckCircle2 class="w-3 h-3" />
												<span>Resolved</span>
											</div>
										{/if}
									</div>
								</div>

								{#if ticket.admin_notes}
									<div class="mt-3 pt-3 border-t border-slate-100 dark:border-slate-800">
										<div class="flex items-start gap-2">
											<AlertCircle class="w-3.5 h-3.5 text-amber-500 mt-0.5 shrink-0" />
											<div>
												<p class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">Admin Note</p>
												<p class="text-xs text-slate-700 dark:text-slate-300">{ticket.admin_notes}</p>
											</div>
										</div>
									</div>
								{/if}
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		</div>
		{/if}
	</div>
</div>
