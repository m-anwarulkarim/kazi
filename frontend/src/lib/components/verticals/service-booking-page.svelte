<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import type { VerticalConfig, VerticalOffer } from '$lib/config/verticals-catalog';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import VerticalOfferCard from './VerticalOfferCard.svelte';
	import VerticalIcon from './VerticalIcon.svelte';
	import BookingCheckoutDialog from './BookingCheckoutDialog.svelte';
	import BookingTicketAndRxModal from './BookingTicketAndRxModal.svelte';
	import SearchField from '$lib/components/shared/search-field.svelte';
	import {
		ArrowLeft,
		Search,
		Loader2,
		QrCode,
		Stethoscope,
		Video,
		Star,
		XCircle,
		Plus,
		Sparkles
	} from 'lucide-svelte';

	let { config }: { config: VerticalConfig } = $props();

	let isBn = $derived(i18n.isBangla);
	let offers = $state<VerticalOffer[]>([]);
	let loadingOffers = $state(true);
	let searchQuery = $state('');
	let activeCategory = $state('all');

	let selectedOffer = $state<VerticalOffer | null>(null);
	let checkoutOpen = $state(false);
	let submitting = $state(false);

	let myBookings = $state<any[]>([]);
	let walletBalanceBdt = $state(0);

	// Ticket / Telehealth Rx modal state
	let detailOpen = $state(false);
	let detailBooking = $state<any>(null);
	let detailMode = $state<'ticket' | 'rx'>('ticket');

	// Cancel confirmation modal state
	let cancelTarget = $state<any>(null);
	let cancelling = $state(false);

	// Rating modal state
	let rateTarget = $state<any>(null);
	let rateStars = $state(5);
	let rateComment = $state('');
	let ratingBusy = $state(false);

	let pageTitle = $derived(isBn ? config.titleBn : config.title);
	let pageSubtitle = $derived(isBn ? config.subtitleBn : config.subtitle);
	let pageBadge = $derived(isBn ? config.badgeBn : config.badge);

	let filteredOffers = $derived(
		offers.filter((o) => {
			if (activeCategory !== 'all' && (o.category || '').toLowerCase() !== activeCategory) return false;
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					(o.title || '').toLowerCase().includes(q) ||
					(o.title_bn || '').toLowerCase().includes(q) ||
					(o.provider_name || '').toLowerCase().includes(q) ||
					(o.provider_name_bn || '').toLowerCase().includes(q)
				);
			}
			return true;
		})
	);

	async function loadOffers() {
		loadingOffers = true;
		try {
			const res = await api.get<VerticalOffer[]>(`/verticals/offers?vertical=${config.slug}`);
			offers = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			offers = [];
		} finally {
			loadingOffers = false;
		}
	}

	async function loadUserData() {
		if (!auth.isLoggedIn) return;
		try {
			const [bkRes, walRes] = await Promise.all([
				api.get<any[]>(`/verticals/bookings?vertical=${config.slug}`),
				api.get<{ balance_bdt?: number }>('/wallet/balance').catch(() => null)
			]);
			if (bkRes?.success && Array.isArray(bkRes.data)) myBookings = bkRes.data;
			if (walRes?.success && walRes.data) walletBalanceBdt = Number(walRes.data.balance_bdt || 0);
		} catch {
			// ignore guest failures
		}
	}

	function handleSelectOffer(offer: VerticalOffer) {
		if (!auth.isLoggedIn) {
			toast.error(isBn ? 'বুকিং সম্পন্ন করতে অনুগ্রহ করে লগইন করুন' : t('please_sign_in_to_complete_your_booking'));
			goto(`/auth/login?redirect=/services/${config.slug}`);
			return;
		}
		selectedOffer = offer;
		checkoutOpen = true;
	}

	async function handleConfirmBooking(payload: Record<string, any>) {
		submitting = true;
		try {
			const res = await api.post<any>('/verticals/bookings', payload);
			if (res.success && res.data) {
				toast.success(
					isBn
						? `বুকিং কনফার্মড! নম্বর: #${res.data.booking_number}`
						: `Booking confirmed! Ref: #${res.data.booking_number}`
				);
				checkoutOpen = false;
				selectedOffer = null;
				await Promise.all([loadOffers(), loadUserData()]);
				// Auto-open E-Ticket / Telehealth modal immediately if ticket or call generated
				const created = myBookings.find((b) => b.id === res.data.id);
				if (created && (config.slug === 'events' || config.slug === 'transport' || config.slug === 'travel' || config.slug === 'telehealth')) {
					openDetailModal(created, config.slug === 'telehealth' ? 'rx' : 'ticket');
				}
			} else {
				toast.error(res.error || (isBn ? 'বুকিং ব্যর্থ হয়েছে' : t('booking_failed')));
			}
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'বুকিং ব্যর্থ হয়েছে' : 'Booking failed'));
		} finally {
			submitting = false;
		}
	}

	function openDetailModal(booking: any, mode: 'ticket' | 'rx') {
		detailBooking = booking;
		detailMode = mode;
		detailOpen = true;
	}

	async function confirmCancelBooking() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/verticals/bookings/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				toast.success(
					cancelTarget.payment_method === 'wallet' && cancelTarget.payment_status === 'paid'
						? (isBn ? 'বুকিং বাতিল হয়েছে এবং ওয়ালেটে টাকা ফেরত দেওয়া হয়েছে' : 'Booking cancelled & wallet refunded')
						: (isBn ? 'বুকিং বাতিল করা হয়েছে' : 'Booking cancelled')
				);
				cancelTarget = null;
				await Promise.all([loadOffers(), loadUserData()]);
			} else {
				toast.error(res.error || (isBn ? 'বাতিল করা যায়নি' : 'Could not cancel'));
			}
		} finally {
			cancelling = false;
		}
	}

	async function submitRating() {
		if (!rateTarget) return;
		ratingBusy = true;
		try {
			const res = await api.post(`/verticals/bookings/${rateTarget.id}/rate`, {
				rating: rateStars,
				comment: rateComment.trim()
			});
			if (res.success) {
				toast.success(isBn ? 'আপনার রিভিউয়ের জন্য ধন্যবাদ!' : 'Thank you for your review!');
				rateTarget = null;
				rateComment = '';
				await Promise.all([loadOffers(), loadUserData()]);
			} else {
				toast.error(res.error || (isBn ? 'রিভিউ সেভ হয়নি' : 'Failed to submit review'));
			}
		} finally {
			ratingBusy = false;
		}
	}

	onMount(() => {
		loadOffers();
		loadUserData();
	});
</script>

<svelte:head><title>{pageTitle} | KAZI SuperApp</title></svelte:head>

<div class="max-w-7xl mx-auto px-4 py-6 sm:py-8 space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<a href="/services" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline">
			<ArrowLeft class="w-3.5 h-3.5" />
			{isBn ? 'সব সার্ভিসে ফিরে যান' : t('back_to_all_services')}
		</a>
		{#if auth.isAdmin}
			<a
				href={`/admin/verticals?vertical=${config.slug}`}
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-900 dark:bg-white text-white dark:text-slate-900 text-xs font-bold hover:opacity-90"
			>
				<Plus class="w-3.5 h-3.5" />
				{isBn ? 'অ্যাডমিন: অফার ম্যানেজ করুন' : 'Admin: Manage Offers'}
			</a>
		{/if}
	</div>

	<!-- Responsive Hero -->
	<div class="rounded-3xl bg-gradient-to-r {config.accent} border border-[#00EB79]/20 text-white p-6 sm:p-10 shadow-lg flex flex-col md:flex-row md:items-center justify-between gap-6">
		<div class="space-y-2 max-w-2xl">
			<Badge class="bg-white/20 text-white border-white/30 text-[11px] font-bold">
				<Sparkles class="w-3 h-3 mr-1" />
				{pageBadge}
			</Badge>
			<h1 class="text-2xl sm:text-4xl font-black tracking-tight flex items-center gap-2.5">
				<VerticalIcon slug={config.slug} class="w-7 h-7 sm:w-9 sm:h-9 text-[#00EB79] shrink-0" />
				<span>{pageTitle}</span>
			</h1>
			<p class="text-xs sm:text-sm text-white/90 leading-relaxed">{pageSubtitle}</p>
		</div>
		<div class="flex sm:flex-col items-start sm:items-end gap-2 shrink-0">
			<div class="rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 px-4 py-2.5 text-left sm:text-right">
				<p class="text-[10px] uppercase tracking-wider text-white/75 font-bold">
					{isBn ? 'লাইভ সার্ভিস' : 'Live Offers'}
				</p>
				<p class="text-2xl font-black font-mono text-[#00EB79]">{offers.length}</p>
			</div>
		</div>
	</div>

	<!-- Search & Category Filter Bar -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
		<div class="flex items-center gap-2 overflow-x-auto pb-1 no-scrollbar">
			<button
				type="button"
				onclick={() => (activeCategory = 'all')}
				class={`px-3.5 py-2 rounded-xl text-xs font-bold whitespace-nowrap cursor-pointer border transition-all ${
					activeCategory === 'all'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
						: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300'
				}`}
			>
				{isBn ? 'সবগুলো' : 'All'}
			</button>
			{#each config.categories as cat}
				<button
					type="button"
					onclick={() => (activeCategory = cat.key)}
					class={`px-3.5 py-2 rounded-xl text-xs font-bold whitespace-nowrap cursor-pointer border transition-all ${
						activeCategory === cat.key
							? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
							: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300'
					}`}
				>
					{isBn ? cat.bn : cat.en}
				</button>
			{/each}
		</div>

		<div class="w-full md:w-80 shrink-0">
			<SearchField
				bind:value={searchQuery}
				placeholder={isBn ? 'সার্ভিস বা প্রোভাইডার খুঁজুন (ভয়েস/ছবি/টেক্সট)...' : 'Search offers or providers (text, voice, photo)...'}
				inputClass="h-10 rounded-xl border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-xs"
			/>
		</div>
	</div>

	<!-- Real Offers Grid -->
	{#if loadingOffers}
		<div class="py-16 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#00EB79]" />
			<p class="text-xs font-medium">{isBn ? 'সার্ভিস অফার লোড হচ্ছে...' : 'Loading live offers...'}</p>
		</div>
	{:else if filteredOffers.length === 0}
		<div class="rounded-3xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-10 text-center space-y-3">
			<div class="w-16 h-16 mx-auto rounded-2xl bg-emerald-50 dark:bg-emerald-950/50 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center">
				<VerticalIcon slug={config.slug} class="w-8 h-8" />
			</div>
			<h2 class="text-base font-black text-slate-900 dark:text-white">
				{searchQuery || activeCategory !== 'all'
					? (isBn ? 'এই ফিল্টারে কোনো অফার পাওয়া যায়নি' : 'No matching offers found')
					: (isBn ? 'এই সার্ভিসে এখনো কোনো ভেরিফায়েড অফার যুক্ত হয়নি' : t('no_providers_have_joined_this_service_yet'))}
			</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-md mx-auto">
				{isBn
					? 'ভেরিফায়েড প্রোভাইডার ও প্যাকেজ যুক্ত হলেই সরাসরি এখান থেকে লাইভ বুকিং ও পেমেন্ট করা যাবে।'
					: t('verified_providers_and_their_prices_will_appear_he')}
			</p>
			{#if auth.isAdmin}
				<div class="pt-2">
					<a href={`/admin/verticals?vertical=${config.slug}`}>
						<Button size="sm" class="rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold text-xs cursor-pointer">
							<Plus class="w-3.5 h-3.5 mr-1.5" />
							{isBn ? 'প্রথম সার্ভিস অফার তৈরি করুন' : 'Create First Service Offer'}
						</Button>
					</a>
				</div>
			{/if}
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
			{#each filteredOffers as offer (offer.id)}
				<VerticalOfferCard {offer} {config} onSelect={handleSelectOffer} />
			{/each}
		</div>
	{/if}

	<!-- User's Real Booking History for this Vertical -->
	{#if myBookings.length > 0}
		<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-slate-900/90">
			<CardContent class="p-5 sm:p-6 space-y-4">
				<div class="flex items-center justify-between">
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{isBn ? `আপনার বুকিং ইতিহাস (${myBookings.length})` : `Your Booking History (${myBookings.length})`}
					</h3>
				</div>

				<div class="divide-y divide-slate-100 dark:divide-white/10">
					{#each myBookings as b (b.id)}
						<div class="py-3.5 first:pt-0 last:pb-0 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-xs">
							<div class="space-y-1 min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<span class="font-mono font-black text-emerald-600 dark:text-[#00EB79]">#{b.booking_number}</span>
									<span class="font-bold text-slate-900 dark:text-white">{b.service_title}</span>
									{#if b.seat_labels?.length > 0}
										<Badge class="bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200 text-[10px]">
											{isBn ? 'সিট:' : 'Seats:'} {b.seat_labels.join(', ')}
										</Badge>
									{/if}
								</div>
								<p class="text-[11px] text-slate-500 dark:text-slate-400">
									{b.provider_name || ''} • ৳{((b.amount_paisa || 0) / 100).toLocaleString()} ({b.payment_method} / {b.payment_status})
								</p>
							</div>

							<div class="flex flex-wrap items-center gap-2 shrink-0">
								<Badge
									class={`text-[10px] font-bold border ${
										b.status === 'cancelled'
											? 'bg-rose-50 text-rose-700 border-rose-200'
											: b.status === 'completed'
												? 'bg-emerald-100 text-emerald-800 border-emerald-200'
												: 'bg-sky-50 text-sky-700 border-sky-200'
									}`}
								>
									{b.status}
								</Badge>

								{#if b.ticket_code}
									<Button
										size="sm"
										variant="outline"
										onclick={() => openDetailModal(b, 'ticket')}
										class="h-8 rounded-lg text-[11px] font-bold cursor-pointer"
									>
										<QrCode class="w-3.5 h-3.5 mr-1 text-[#00EB79]" />
										{isBn ? 'QR পাস' : 'QR Pass'}
									</Button>
								{/if}

								{#if config.slug === 'telehealth'}
									{#if b.meeting_url && b.status !== 'cancelled'}
										<a
											href={b.meeting_url}
											target="_blank"
											rel="noopener noreferrer"
											class="inline-flex items-center gap-1 h-8 px-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold"
										>
											<Video class="w-3.5 h-3.5" />
											{isBn ? 'ভিডিও কল' : 'Video Call'}
										</a>
									{/if}
									<Button
										size="sm"
										variant="outline"
										onclick={() => openDetailModal(b, 'rx')}
										class="h-8 rounded-lg text-[11px] font-bold cursor-pointer"
									>
										<Stethoscope class="w-3.5 h-3.5 mr-1 text-emerald-600" />
										{isBn ? 'ই-প্রেসক্রিপশন' : 'E-Rx'}
									</Button>
								{/if}

								{#if b.status !== 'cancelled' && !b.rating}
									<Button
										size="sm"
										variant="outline"
										onclick={() => {
											rateTarget = b;
											rateStars = 5;
											rateComment = '';
										}}
										class="h-8 rounded-lg text-[11px] font-bold cursor-pointer"
									>
										<Star class="w-3.5 h-3.5 mr-1 text-amber-500" />
										{isBn ? 'রেটিং' : 'Rate'}
									</Button>
								{:else if b.rating}
									<span class="text-[11px] font-bold text-amber-500 inline-flex items-center gap-0.5 px-2">
										<Star class="h-3 w-3 shrink-0 fill-current" strokeWidth={0} aria-hidden="true" /> {b.rating}
									</span>
								{/if}

								{#if b.status === 'confirmed' || b.status === 'pending'}
									<Button
										size="sm"
										variant="ghost"
										onclick={() => (cancelTarget = b)}
										class="h-8 rounded-lg text-[11px] font-bold text-rose-600 hover:bg-rose-50 cursor-pointer"
									>
										<XCircle class="w-3.5 h-3.5 mr-1" />
										{isBn ? 'বাতিল' : 'Cancel'}
									</Button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</CardContent>
		</Card>
	{/if}
</div>

<!-- Checkout Modal -->
<BookingCheckoutDialog
	bind:open={checkoutOpen}
	offer={selectedOffer}
	{config}
	{walletBalanceBdt}
	defaultAddress={userLocation.address || ''}
	{submitting}
	onConfirm={handleConfirmBooking}
/>

<!-- Ticket / Telehealth E-Rx Modal -->
<BookingTicketAndRxModal bind:open={detailOpen} booking={detailBooking} mode={detailMode} />

<!-- Cancel Confirmation Modal -->
<Dialog.Root open={!!cancelTarget} onOpenChange={(v) => !v && (cancelTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{isBn ? 'বুকিং বাতিল করবেন?' : 'Cancel Booking?'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 pt-1">
				{cancelTarget?.payment_method === 'wallet' && cancelTarget?.payment_status === 'paid'
					? (isBn
							? `#${cancelTarget?.booking_number} বাতিল করলে পরিশোধিত ৳${((cancelTarget?.amount_paisa || 0) / 100).toLocaleString()} স্বয়ংক্রিয়ভাবে আপনার KAZI ওয়ালেটে ফেরত দেওয়া হবে।`
							: `Cancelling #${cancelTarget?.booking_number} will automatically refund ৳${((cancelTarget?.amount_paisa || 0) / 100).toLocaleString()} to your KAZI Wallet.`)
					: (isBn
							? `আপনি কি নিশ্চিতভাবে বুকিং #${cancelTarget?.booking_number} বাতিল করতে চান?`
							: `Are you sure you want to cancel booking #${cancelTarget?.booking_number}?`)}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button variant="outline" size="sm" onclick={() => (cancelTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{isBn ? 'না, থাক' : 'Keep Booking'}
			</Button>
			<Button variant="destructive" size="sm" disabled={cancelling} onclick={confirmCancelBooking} class="rounded-xl text-xs font-bold cursor-pointer">
				{#if cancelling}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{isBn ? 'হ্যাঁ, বাতিল করুন' : 'Yes, Cancel'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Review Modal -->
<Dialog.Root open={!!rateTarget} onOpenChange={(v) => !v && (rateTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{isBn ? 'সার্ভিস রেটিং দিন' : 'Rate Your Experience'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500">
				{rateTarget?.service_title}
			</Dialog.Description>
		</Dialog.Header>
		<div class="space-y-4 py-3">
			<div class="flex items-center justify-center gap-2">
				{#each [1, 2, 3, 4, 5] as star}
					<button
						type="button"
						onclick={() => (rateStars = star)}
						class="p-1.5 cursor-pointer transition-transform hover:scale-110"
					>
						<Star class={`w-8 h-8 ${star <= rateStars ? 'fill-amber-400 text-amber-400' : 'text-slate-300 dark:text-slate-600'}`} />
					</button>
				{/each}
			</div>
			<textarea
				rows="3"
				bind:value={rateComment}
				placeholder={isBn ? 'আপনার অভিজ্ঞতা শেয়ার করুন (ঐচ্ছিক)...' : 'Share a brief review (optional)...'}
				class="w-full p-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-xs"
			></textarea>
		</div>
		<Dialog.Footer class="flex justify-end gap-2">
			<Button variant="outline" size="sm" onclick={() => (rateTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{isBn ? 'বন্ধ করুন' : 'Cancel'}
			</Button>
			<Button size="sm" disabled={ratingBusy} onclick={submitRating} class="rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] text-xs font-black cursor-pointer">
				{#if ratingBusy}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{isBn ? 'রেটিং জমা দিন' : 'Submit Review'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
