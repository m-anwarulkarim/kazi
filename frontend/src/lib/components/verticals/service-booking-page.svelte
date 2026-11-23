<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import type { VerticalConfig, ServiceOffer } from '$lib/config/verticals-catalog';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Star, Clock, CheckCircle2, Calendar, MapPin } from 'lucide-svelte';

	let { config }: { config: VerticalConfig } = $props();

	let selected = $state<ServiceOffer | null>(null);
	let address = $state(userLocation.address || '');
	let scheduledAt = $state('');
	let booking = $state(false);
	let myBookings = $state<any[]>([]);

	let pageTitle = $derived(i18n.isBangla && config.titleBn ? config.titleBn : config.title);
	let pageSubtitle = $derived(i18n.isBangla && config.subtitleBn ? config.subtitleBn : config.subtitle);
	let pageBadge = $derived(i18n.isBangla && config.badgeBn ? config.badgeBn : config.badge);
	let pageCta = $derived(i18n.isBangla && config.ctaLabelBn ? config.ctaLabelBn : config.ctaLabel);

	function offerTitle(offer: ServiceOffer) {
		return i18n.isBangla && offer.titleBn ? offer.titleBn : offer.title;
	}
	function offerProvider(offer: ServiceOffer) {
		return i18n.isBangla && offer.providerBn ? offer.providerBn : offer.provider;
	}
	function offerDuration(offer: ServiceOffer) {
		return i18n.isBangla && offer.durationBn ? offer.durationBn : offer.duration;
	}
	function offerBadge(offer: ServiceOffer) {
		return i18n.isBangla && offer.badgeBn ? offer.badgeBn : offer.badge;
	}

	async function loadBookings() {
		if (!auth.isLoggedIn) return;
		try {
			const res = await api.get<any[]>(`/verticals/bookings?vertical=${config.slug}`);
			if (res.success && Array.isArray(res.data)) myBookings = res.data;
		} catch {
			// ignore
		}
	}

	async function confirmBooking() {
		if (!selected) return;
		if (!auth.isLoggedIn) {
			toast.error(t('please_sign_in_to_complete_your_booking'));
			goto(`/auth/login?redirect=/services/${config.slug}`);
			return;
		}
		booking = true;
		try {
			const res = await api.post<{ booking_number: string }>('/verticals/bookings', {
				vertical: config.slug,
				service_title: selected.title,
				provider_name: selected.provider,
				amount_bdt: selected.priceBdt,
				address: address.trim(),
				scheduled_at: scheduledAt ? new Date(scheduledAt).toISOString() : new Date().toISOString()
			});
			if (res.success && res.data) {
				toast.success(
					i18n.isBangla
						? `বুকিং কনফার্মড! নম্বর: #${res.data.booking_number}`
						: `Booking confirmed! Ref: #${res.data.booking_number}`
				);
				selected = null;
				await loadBookings();
			} else {
				toast.error(res.error || (t('booking_failed')));
			}
		} finally {
			booking = false;
		}
	}

	onMount(loadBookings);
</script>

<svelte:head><title>{pageTitle} | KAZI SuperApp</title></svelte:head>

<div class="max-w-6xl mx-auto px-4 py-8 space-y-6">
	<a href="/services" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline">
		<ArrowLeft class="w-3.5 h-3.5" />
		{t('back_to_all_services')}
	</a>

	<div class="rounded-3xl bg-gradient-to-r {config.accent} text-white p-6 sm:p-10 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2">{pageBadge}</Badge>
		<h1 class="text-2xl sm:text-4xl font-black">{pageTitle}</h1>
		<p class="text-sm text-white/90 mt-1 max-w-2xl">{pageSubtitle}</p>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		{#if config.offers.length === 0}
			<div class="md:col-span-2 rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-8 text-center space-y-2">
				<p class="text-sm font-bold text-slate-800 dark:text-white">
					{t('no_providers_have_joined_this_service_yet')}
				</p>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					{t('verified_providers_and_their_prices_will_appear_he')}
				</p>
			</div>
		{/if}
		{#each config.offers as offer}
			<Card class="rounded-2xl border-slate-200/80 hover:border-violet-300 transition-all">
				<CardContent class="p-5 flex flex-col justify-between h-full space-y-4">
					<div class="flex items-start justify-between gap-3">
						<div>
							{#if offerBadge(offer)}<Badge class="bg-violet-100 text-[#00EB79] text-[10px] mb-1.5">{offerBadge(offer)}</Badge>{/if}
							<h3 class="font-bold text-base text-slate-900 dark:text-white">{offerTitle(offer)}</h3>
							<p class="text-xs text-slate-500 mt-0.5">{offerProvider(offer)}</p>
						</div>
						<div class="text-right shrink-0">
							<div class="text-xl font-black text-[#00EB79] font-mono">৳{offer.priceBdt}</div>
							<div class="text-[11px] text-amber-600 font-bold inline-flex items-center gap-0.5"><Star class="w-3 h-3 fill-amber-500 text-amber-500" /> {offer.rating}</div>
						</div>
					</div>
					<div class="flex items-center justify-between pt-3 border-t border-slate-100 dark:border-white/10">
						<span class="text-xs text-slate-500 flex items-center gap-1"><Clock class="w-3.5 h-3.5" /> {offerDuration(offer)}</span>
						<Button size="sm" onclick={() => (selected = offer)} class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-bold cursor-pointer">
							{pageCta}
						</Button>
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>

	{#if selected}
		<Card class="rounded-3xl border-violet-300 bg-violet-50/40 dark:bg-emerald-950/30 shadow-md">
			<CardContent class="p-6 space-y-4">
				<div class="flex items-center justify-between">
					<h2 class="text-base font-black text-slate-900 dark:text-white">
						{i18n.isBangla ? `বুকিং নিশ্চিত করুন — ${offerTitle(selected)} (৳${selected.priceBdt})` : `Confirm Booking — ${offerTitle(selected)} (৳${selected.priceBdt})`}
					</h2>
					<button type="button" onclick={() => (selected = null)} class="text-xs font-bold text-slate-500 cursor-pointer">
						{t('cancel_16')}
					</button>
				</div>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
					<div>
						<label for="sb-addr" class="font-bold flex items-center gap-1 mb-1">
							<MapPin class="w-3.5 h-3.5" />
							{t('address_location')}
						</label>
						<input id="sb-addr" bind:value={address} class="w-full h-10 px-3 rounded-xl border bg-white dark:bg-slate-900 text-sm" />
					</div>
					<div>
						<label for="sb-time" class="font-bold flex items-center gap-1 mb-1">
							<Calendar class="w-3.5 h-3.5" />
							{t('preferred_time')}
						</label>
						<input id="sb-time" type="datetime-local" bind:value={scheduledAt} class="w-full h-10 px-3 rounded-xl border bg-white dark:bg-slate-900 text-sm" />
					</div>
				</div>
				<Button onclick={confirmBooking} disabled={booking} class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					<CheckCircle2 class="w-4 h-4 mr-1.5" />
					{booking
						? (t('confirming'))
						: (i18n.isBangla ? `৳${selected.priceBdt} — বুকিং কনফার্ম করুন` : `৳${selected.priceBdt} — Confirm Booking`)}
				</Button>
			</CardContent>
		</Card>
	{/if}

	{#if myBookings.length > 0}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-5 space-y-2">
				<h3 class="text-sm font-bold text-slate-900 dark:text-white">
					{i18n.isBangla ? `আপনার বুকিং ইতিহাস (${myBookings.length})` : `Your Booking History (${myBookings.length})`}
				</h3>
				{#each myBookings as b}
					<div class="flex items-center justify-between py-2 border-b border-slate-100 dark:border-white/10 last:border-0 text-xs">
						<div>
							<span class="font-mono font-bold text-[#00EB79]">#{b.booking_number}</span>
							<span class="ml-2 font-semibold">{b.service_title}</span>
						</div>
						<Badge class="bg-emerald-100 text-emerald-700 text-[10px]">{b.status} · ৳{((b.amount_paisa || 0) / 100).toFixed(0)}</Badge>
					</div>
				{/each}
			</CardContent>
		</Card>
	{/if}
</div>
