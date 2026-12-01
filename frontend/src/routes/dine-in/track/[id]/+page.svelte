<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import {
		CalendarCheck,
		CheckCircle2,
		Clock,
		MapPin,
		QrCode,
		Users,
		UtensilsCrossed,
		Bell,
		ArrowLeft,
		Loader2,
		XCircle
	} from 'lucide-svelte';

	const isBn = $derived(i18n.isBangla);
	const resId = $derived(page.params.id);

	let reservation = $state<any>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let nowMs = $state(Date.now());
	let notifiedMilestones = new Set<string>();
	let pollTimer: any = null;
	let tickTimer: any = null;

	const steps = [
		{ key: 'pending', en: 'Requested', bn: 'রিকোয়েস্ট পাঠানো হয়েছে' },
		{ key: 'confirmed', en: 'Confirmed', bn: 'টেবিল কনফার্ম' },
		{ key: 'seated', en: 'Arrived / Seated', bn: 'টেবিলে বসেছেন' },
		{ key: 'completed', en: 'Completed', bn: 'সম্পন্ন' }
	];

	function stepIndex(status: string): number {
		const s = (status || '').toLowerCase();
		if (s === 'completed') return 3;
		if (s === 'seated' || s === 'arrived' || s === 'checked_in') return 2;
		if (s === 'confirmed') return 1;
		return 0;
	}

	function notifyUser(key: string, title: string, body: string) {
		if (notifiedMilestones.has(key)) return;
		notifiedMilestones.add(key);
		toast.success(title, { description: body });
		if (typeof Notification !== 'undefined' && Notification.permission === 'granted') {
			try {
				new Notification(title, { body });
			} catch {
				/* ignore */
			}
		}
	}

	async function loadReservation() {
		try {
			const res = await api.get<any[]>('/dine-in/reservations');
			if (res.success && Array.isArray(res.data)) {
				const found = res.data.find((r) => r.id === resId);
				if (found) {
					const prevStatus = reservation?.status;
					reservation = found;
					error = null;
					if (prevStatus && prevStatus !== found.status) {
						notifyUser(
							`status_${found.status}`,
							isBn ? 'বুকিং স্ট্যাটাস আপডেট!' : 'Booking Status Updated!',
							isBn ? `বর্তমান অবস্থা: ${found.status}` : `Current status: ${found.status}`
						);
					}
				} else {
					error = isBn ? 'রিজার্ভেশন খুঁজে পাওয়া যায়নি' : 'Reservation not found';
				}
			}
		} catch {
			error = isBn ? 'লোড করতে সমস্যা হয়েছে' : 'Failed to load reservation';
		} finally {
			loading = false;
		}
	}

	const timeProgress = $derived.by(() => {
		if (!reservation?.reservation_time) return { pct: 0, label: '' };
		const target = new Date(reservation.reservation_time).getTime();
		const created = reservation.created_at ? new Date(reservation.created_at).getTime() : target - 3600000;
		const total = Math.max(1, target - created);
		const elapsed = Math.max(0, nowMs - created);
		const pct = Math.min(100, Math.round((elapsed / total) * 100));
		const diffMin = Math.ceil((target - nowMs) / 60000);

		if (diffMin <= 0) {
			return { pct: 100, label: isBn ? 'বুকিংয়ের সময় হয়ে গেছে!' : 'It is time for your reservation!' };
		}
		if (diffMin <= 15) {
			return { pct, label: isBn ? `মাত্র ${diffMin} মিনিট বাকি` : `Only ${diffMin} min remaining` };
		}
		const hrs = Math.floor(diffMin / 60);
		const mins = diffMin % 60;
		return {
			pct,
			label: hrs > 0
				? isBn ? `${hrs} ঘণ্টা ${mins} মিনিট বাকি` : `${hrs}h ${mins}m remaining`
				: isBn ? `${mins} মিনিট বাকি` : `${mins}m remaining`
		};
	});

	$effect(() => {
		if (!reservation?.reservation_time || reservation.status === 'cancelled' || reservation.status === 'completed') return;
		const diffMin = Math.ceil((new Date(reservation.reservation_time).getTime() - nowMs) / 60000);
		if (diffMin <= 30 && diffMin > 10) {
			notifyUser('t_30', isBn ? '৩০ মিনিট বাকি!' : '30 Minutes Left!', isBn ? 'আপনার টেবিল বুকিংয়ের সময় কাছাকাছি।' : 'Your table reservation is coming up soon.');
		} else if (diffMin <= 10 && diffMin > 0) {
			notifyUser('t_10', isBn ? '১০ মিনিট বাকি!' : '10 Minutes Left!', isBn ? 'রেস্টুরেন্টে পৌঁছানোর প্রস্তুতি নিন।' : 'Get ready to arrive at the restaurant.');
		} else if (diffMin <= 0) {
			notifyUser('t_0', isBn ? 'বুকিংয়ের সময় হয়ে গেছে!' : 'Reservation Time!', isBn ? `আপনার পাস কোড ${reservation.qr_token} দেখান।` : `Show pass code ${reservation.qr_token} at the restaurant.`);
		}
	});

	onMount(() => {
		if (typeof Notification !== 'undefined' && Notification.permission === 'default') {
			Notification.requestPermission().catch(() => {});
		}
		loadReservation();
		pollTimer = setInterval(loadReservation, 15000);
		tickTimer = setInterval(() => { nowMs = Date.now(); }, 5000);
	});

	onDestroy(() => {
		clearInterval(pollTimer);
		clearInterval(tickTimer);
	});
</script>

<svelte:head>
	<title>{isBn ? 'টেবিল বুকিং ট্র্যাকার' : 'Table Reservation Tracker'} | KAZI</title>
</svelte:head>

<div class="max-w-2xl mx-auto px-4 py-6 sm:py-10 space-y-6">
	<div class="flex items-center justify-between">
		<a href="/dine-in" class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-900 dark:hover:text-white">
			<ArrowLeft class="w-4 h-4" />
			{isBn ? 'সব বুকিং' : 'All Reservations'}
		</a>
		<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-600 bg-emerald-500/10 px-2.5 py-1 rounded-full">
			<Bell class="w-3.5 h-3.5" />
			{isBn ? 'লাইভ নোটিফিকেশন চালু' : 'Live Notifications On'}
		</span>
	</div>

	{#if loading}
		<div class="py-20 flex flex-col items-center gap-3">
			<Loader2 class="w-8 h-8 animate-spin text-[#00EB79]" />
			<p class="text-xs font-bold text-slate-500">{isBn ? 'বুকিং লোড হচ্ছে...' : 'Loading reservation...'}</p>
		</div>
	{:else if error || !reservation}
		<div class="rounded-3xl border border-rose-200 bg-rose-50 dark:bg-rose-950/20 p-8 text-center space-y-3">
			<XCircle class="w-10 h-10 text-rose-500 mx-auto" />
			<p class="text-sm font-bold text-rose-700 dark:text-rose-300">{error || 'Reservation not found'}</p>
			<button onclick={() => goto('/dine-in')} class="px-4 py-2 rounded-xl bg-slate-900 text-white text-xs font-bold cursor-pointer">
				{isBn ? 'ফিরে যান' : 'Go Back'}
			</button>
		</div>
	{:else}
		{@const activeIdx = stepIndex(reservation.status)}
		<div class="rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 shadow-sm space-y-6">
			<div class="flex items-start justify-between gap-4">
				<div>
					<h1 class="text-xl font-black text-slate-900 dark:text-white">
						{reservation.merchant_name || (isBn ? 'রেস্টুরেন্ট বুকিং' : 'Restaurant Booking')}
					</h1>
					<p class="text-xs text-slate-500 mt-0.5 flex items-center gap-1">
						<Clock class="w-3.5 h-3.5" />
						{new Date(reservation.reservation_time).toLocaleString()}
					</p>
				</div>
				<div class="px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 font-mono text-xs font-black flex items-center gap-1.5">
					<QrCode class="w-4 h-4 text-[#00EB79]" />
					{reservation.qr_token}
				</div>
			</div>

			<!-- Multi-Step Status Progress Bar -->
			<div class="space-y-2">
				<div class="flex items-center justify-between text-[11px] font-bold text-slate-500">
					<span>{isBn ? 'বুকিং ধাপ' : 'Booking Progress'}</span>
					<span class="uppercase text-emerald-600">{reservation.status}</span>
				</div>
				<div class="grid grid-cols-4 gap-2">
					{#each steps as st, idx}
						<div class="space-y-1.5">
							<div class="h-2 rounded-full transition-all {idx <= activeIdx ? 'bg-[#00EB79]' : 'bg-slate-200 dark:bg-slate-800'}"></div>
							<p class="text-[10px] font-bold leading-tight {idx <= activeIdx ? 'text-slate-900 dark:text-white' : 'text-slate-400'}">
								{isBn ? st.bn : st.en}
							</p>
						</div>
					{/each}
				</div>
			</div>

			<!-- Time-Based Countdown Progress Bar -->
			{#if reservation.status !== 'cancelled' && reservation.status !== 'completed'}
				<div class="rounded-2xl bg-slate-50 dark:bg-slate-800/60 p-4 space-y-2">
					<div class="flex items-center justify-between text-xs font-bold">
						<span class="text-slate-600 dark:text-slate-300">{isBn ? 'সময়ের অগ্রগতি' : 'Time Progress'}</span>
						<span class="text-emerald-600">{timeProgress.label}</span>
					</div>
					<div class="w-full h-2.5 rounded-full bg-slate-200 dark:bg-slate-700 overflow-hidden">
						<div
							class="h-full bg-gradient-to-r from-[#00EB79] to-emerald-500 transition-all duration-500"
							style="width: {timeProgress.pct}%"
						></div>
					</div>
				</div>
			{/if}

			<div class="grid grid-cols-2 gap-3 text-xs pt-2 border-t border-slate-100 dark:border-slate-800">
				<div class="flex items-center gap-2 text-slate-600 dark:text-slate-300">
					<Users class="w-4 h-4 text-slate-400" />
					<span>{isBn ? `অতিথি: ${reservation.party_size} জন` : `Guests: ${reservation.party_size}`}</span>
				</div>
				{#if reservation.table_code}
					<div class="flex items-center gap-2 text-slate-600 dark:text-slate-300">
						<UtensilsCrossed class="w-4 h-4 text-slate-400" />
						<span>{isBn ? `টেবিল: ${reservation.table_code}` : `Table: ${reservation.table_code}`}</span>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
