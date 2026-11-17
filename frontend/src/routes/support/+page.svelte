<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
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
		RefreshCw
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

	const categories = [
		{ value: 'FOOD_QUALITY', label: 'খাবারের মান সমস্যা' },
		{ value: 'DELIVERY_ISSUE', label: 'ডেলিভারি সমস্যা' },
		{ value: 'PAYMENT', label: 'পেমেন্ট সমস্যা' },
		{ value: 'APP_BUG', label: 'অ্যাপ বাগ/ত্রুটি' },
		{ value: 'OTHER', label: 'অন্যান্য' }
	];

	let tickets = $state<SupportTicket[]>([]);
	let loading = $state(true);
	let submitting = $state(false);

	let formCategory = $state('FOOD_QUALITY');
	let formSubject = $state('');
	let formDescription = $state('');
	let formOrderId = $state('');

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
				toast.error('টিকেট লোড করতে সমস্যা হয়েছে');
			}
			tickets = [];
		} finally {
			loading = false;
		}
	}

	async function createTicket() {
		if (!formSubject.trim() || !formDescription.trim()) {
			toast.error('বিষয় ও বিবরণ আবশ্যক');
			return;
		}
		if (formSubject.trim().length < 5) {
			toast.error('বিষয় কমপক্ষে ৫ অক্ষর হতে হবে');
			return;
		}
		if (formDescription.trim().length < 10) {
			toast.error('বিবরণ কমপক্ষে ১০ অক্ষর হতে হবে');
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
				toast.success('সাপোর্ট টিকেট সফলভাবে তৈরি হয়েছে!');
				formSubject = '';
				formDescription = '';
				formOrderId = '';
				formCategory = 'FOOD_QUALITY';
				await loadTickets();
			} else {
				toast.error(res.message || 'টিকেট তৈরি করতে ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			submitting = false;
		}
	}

	function getStatusBadge(status: string): { text: string; class: string } {
		switch (status.toLowerCase()) {
			case 'open':
				return { text: 'খোলা', class: 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-800' };
			case 'in_progress':
				return { text: 'প্রক্রিয়াধীন', class: 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'resolved':
				return { text: 'সমাধান হয়েছে', class: 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'closed':
				return { text: 'বন্ধ', class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
			default:
				return { text: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700' };
		}
	}

	function getCategoryLabel(cat: string): string {
		return categories.find((c) => c.value === cat)?.label || cat;
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString('bn-BD', {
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
	<title>সাপোর্ট সেন্টার | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen pb-20">
	<div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
		<!-- Header -->
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-center gap-3">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25">
					<Headphones class="w-6 h-6" />
				</div>
				<div>
					<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">সাপোর্ট সেন্টার</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার সমস্যা জানান, আমরা সমাধান করব</p>
				</div>
			</div>
			<a
				href="/support/refund"
				class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 text-xs font-bold transition-colors"
			>
				<span>রিফান্ড দাবি</span>
				<ArrowRight class="w-3.5 h-3.5" />
			</a>
		</div>

		<!-- Create Ticket Form -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Plus class="w-4 h-4 text-[#5B4DFF]" />
					নতুন সাপোর্ট টিকেট তৈরি করুন
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Category -->
					<div class="space-y-1.5">
						<label for="category" class="text-xs font-bold text-slate-700 dark:text-slate-300">সমস্যার ধরন *</label>
						<select
							id="category"
							bind:value={formCategory}
							class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:bg-white transition-all"
						>
							{#each categories as cat}
								<option value={cat.value}>{cat.label}</option>
							{/each}
						</select>
					</div>

					<!-- Order ID (optional) -->
					<div class="space-y-1.5">
						<label for="orderId" class="text-xs font-bold text-slate-700 dark:text-slate-300">অর্ডার আইডি (ঐচ্ছিক)</label>
						<Input
							id="orderId"
							type="text"
							bind:value={formOrderId}
							placeholder="অর্ডার আইডি"
							class="rounded-xl"
						/>
					</div>
				</div>

				<!-- Subject -->
				<div class="space-y-1.5">
					<label for="subject" class="text-xs font-bold text-slate-700 dark:text-slate-300">বিষয় *</label>
					<Input
						id="subject"
						bind:value={formSubject}
						placeholder="সমস্যার সংক্ষিপ্ত বিবরণ লিখুন"
						class="rounded-xl"
					/>
				</div>

				<!-- Description -->
				<div class="space-y-1.5">
					<label for="description" class="text-xs font-bold text-slate-700 dark:text-slate-300">বিস্তারিত বিবরণ *</label>
					<textarea
						id="description"
						bind:value={formDescription}
						placeholder="আপনার সমস্যার বিস্তারিত বিবরণ দিন (কমপক্ষে ১০ অক্ষর)..."
						rows="4"
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-sm text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:bg-white transition-all resize-none"
					></textarea>
				</div>

				<Button
					onclick={createTicket}
					disabled={submitting}
					class="rounded-xl bg-[#5B4DFF] hover:bg-indigo-700 text-white text-xs font-bold px-6 py-2.5 shadow-sm"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						জমা দেওয়া হচ্ছে...
					{:else}
						<TicketCheck class="w-4 h-4 mr-1.5" />
						টিকেট জমা দিন
					{/if}
				</Button>
			</CardContent>
		</Card>

		<!-- Tickets List -->
		<div class="space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Clock class="w-4.5 h-4.5 text-[#5B4DFF]" />
					আমার টিকেটসমূহ
				</h2>
				<button
					onclick={loadTickets}
					class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-[#5B4DFF] flex items-center gap-1.5 transition-colors"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					রিফ্রেশ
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
						<h3 class="font-bold text-slate-700 dark:text-slate-300">কোনো টিকেট নেই</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">আপনার কোনো সাপোর্ট টিকেট এখনও তৈরি হয়নি।</p>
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
											<span class="text-xs font-mono font-bold text-[#5B4DFF]">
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
											<p class="text-[10px] text-slate-400 dark:text-slate-500">অর্ডার #{ticket.order_id}</p>
										{/if}
										{#if ticket.resolved_at}
											<div class="flex items-center gap-1 text-[10px] text-emerald-600 justify-end">
												<CheckCircle2 class="w-3 h-3" />
												<span>সমাধান হয়েছে</span>
											</div>
										{/if}
									</div>
								</div>

								{#if ticket.admin_notes}
									<div class="mt-3 pt-3 border-t border-slate-100 dark:border-slate-800">
										<div class="flex items-start gap-2">
											<AlertCircle class="w-3.5 h-3.5 text-amber-500 mt-0.5 shrink-0" />
											<div>
												<p class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">এডমিন নোট</p>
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
	</div>
</div>
