<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import SearchField from '$lib/components/shared/search-field.svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed, Search, MapPin, Star, Users, Clock,
		CalendarCheck, QrCode, XCircle, Loader2, ArrowRight,
		Bell, BellOff, ChefHat, UsersRound, SplitSquareVertical,
		MessageSquare, Sparkles, ArrowLeft, Store, Filter
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	// ── Tab ──
	type Tab = 'discover' | 'reservations';
	let tab = $state<Tab>('discover');

	// ── Discovery State ──
	let searchQ = $state('');
	let restaurants = $state<any[]>([]);
	let discoverLoading = $state(false);
	let page_ = $state(1);
	let total = $state(0);
	let partyFilter = $state(2);
	let dateFilter = $state(localISO(new Date()));

	function localISO(d: Date) {
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
	}

	let searchTimer: any;
	function onSearchInput() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => { page_ = 1; loadRestaurants(); }, 400);
	}

	async function loadRestaurants() {
		discoverLoading = true;
		try {
			const q = new URLSearchParams({ page: String(page_), limit: '20', party: String(partyFilter) });
			if (searchQ.trim()) q.set('q', searchQ.trim());
			if (dateFilter) q.set('date', dateFilter);
			const res = await api.get<any>(`/dine-in/restaurants?${q}`);
			if (res.success && res.data) {
				restaurants = res.data.restaurants || [];
				total = res.data.total || 0;
			}
		} catch {
			toast.error(isBn ? 'রেস্টুরেন্ট লোড হচ্ছে না' : 'Could not load restaurants');
		} finally {
			discoverLoading = false;
		}
	}

	// ── My Reservations ──
	let resLoading = $state(true);
	let reservations = $state<any[]>([]);
	let cancelTarget = $state<any>(null);
	let cancelling = $state(false);

	async function loadReservations() {
		if (!auth.isLoggedIn) { resLoading = false; return; }
		resLoading = true;
		try {
			const res = await api.get<any[]>('/dine-in/reservations');
			if (res.success) reservations = res.data || [];
		} finally {
			resLoading = false;
		}
	}

	async function confirmCancel() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/dine-in/reservations/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				toast.success(isBn ? 'রিজার্ভেশন বাতিল হয়েছে' : 'Reservation cancelled');
				cancelTarget = null;
				await loadReservations();
			} else toast.error(res.error || 'Could not cancel');
		} finally {
			cancelling = false;
		}
	}

	// ── Notify Me ──
	let notifyDialog = $state(false);
	let notifyMerchant = $state<any>(null);
	let notifyParty = $state(2);
	let notifyDate = $state(localISO(new Date()));
	let notifySubmitting = $state(false);

	function openNotify(r: any) {
		notifyMerchant = r;
		notifyParty = partyFilter;
		notifyDate = dateFilter;
		notifyDialog = true;
	}

	async function submitNotify() {
		notifySubmitting = true;
		try {
			const res = await api.post('/dine-in/notify-me', {
				merchant_id: notifyMerchant.id,
				party_size: notifyParty,
				date: notifyDate
			});
			if (res.success) {
				toast.success(isBn ? 'টেবিল খালি হলেই জানাবো!' : "We'll notify you when a table opens!");
				notifyDialog = false;
			} else toast.error(res.error || 'Could not set notification');
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Error');
		} finally {
			notifySubmitting = false;
		}
	}

	function fmtDate(iso: string) {
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' });
	}
	function fmtDateShort(iso: string) {
		return new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-US', { weekday: 'short', month: 'short', day: 'numeric' });
	}
	function fmtTime(iso: string) {
		return new Date(iso).toLocaleTimeString(isBn ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' });
	}

	const statusColors: Record<string, string> = {
		pending: 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300',
		confirmed: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300',
		seated: 'bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-300',
		completed: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400',
		cancelled: 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-400',
		no_show: 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-400'
	};
	const statusLabel: Record<string, { en: string; bn: string }> = {
		pending: { en: 'Pending', bn: 'অপেক্ষমান' },
		confirmed: { en: 'Confirmed', bn: 'কনফার্মড' },
		seated: { en: 'Seated', bn: 'বসানো হয়েছে' },
		completed: { en: 'Completed', bn: 'সম্পন্ন' },
		cancelled: { en: 'Cancelled', bn: 'বাতিল' },
		no_show: { en: 'No Show', bn: 'আসেননি' }
	};

	// Upcoming / Past split
	let upcomingRes = $derived(reservations.filter(r => ['pending', 'confirmed', 'seated'].includes(r.status)));
	let pastRes = $derived(reservations.filter(r => !['pending', 'confirmed', 'seated'].includes(r.status)));

	onMount(() => {
		loadRestaurants();
		if (auth.isLoggedIn) loadReservations();
		else resLoading = false;
	});
</script>

<svelte:head>
	<title>{isBn ? 'ডাইন-ইন — রেস্টুরেন্ট বুকিং — KAZI' : 'Dine-In — Restaurant Booking — KAZI'}</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-b from-slate-50 via-white to-slate-50 dark:from-slate-950 dark:via-slate-950 dark:to-slate-900">

	<!-- ═══ Hero Banner ═══ -->
	<div class="relative overflow-hidden bg-gradient-to-br from-[#04110D] via-[#062b1a] to-[#0a3d26]">
		<div class="absolute inset-0 opacity-10">
			<div class="absolute -top-20 -right-20 w-96 h-96 rounded-full bg-[#00EB79] blur-[120px]"></div>
			<div class="absolute -bottom-20 -left-20 w-72 h-72 rounded-full bg-emerald-400 blur-[100px]"></div>
		</div>
		<div class="relative max-w-6xl mx-auto px-4 pt-6 pb-8 sm:pt-8 sm:pb-12">
			<div class="flex items-center gap-3 mb-4">
				<a href="/">
					<Button variant="ghost" size="icon" class="rounded-xl h-10 w-10 text-white/70 hover:text-white hover:bg-white/10">
						<ArrowLeft class="w-5 h-5" />
					</Button>
				</a>
				<div>
					<h1 class="text-2xl sm:text-3xl font-black text-white flex items-center gap-2">
						<UtensilsCrossed class="w-7 h-7 text-[#00EB79]" />
						{isBn ? 'ডাইন-ইন বুকিং' : 'Dine-In Booking'}
					</h1>
					<p class="text-sm text-white/50 mt-0.5">{isBn ? 'সেরা রেস্টুরেন্টে টেবিল রিজার্ভ করুন' : 'Reserve tables at the best restaurants'}</p>
				</div>
			</div>

			<!-- Tab Selector -->
			<div class="flex gap-1 bg-white/10 backdrop-blur-sm rounded-2xl p-1 max-w-sm">
				<button
					class="flex-1 flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl text-sm font-bold transition-all cursor-pointer
					{tab === 'discover' ? 'bg-[#00EB79] text-[#04110D] shadow-lg shadow-emerald-500/20' : 'text-white/70 hover:text-white'}"
					onclick={() => (tab = 'discover')}
				>
					<Search class="w-4 h-4" />
					{isBn ? 'রেস্টুরেন্ট খুঁজুন' : 'Find Restaurants'}
				</button>
				<button
					class="flex-1 flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-xl text-sm font-bold transition-all cursor-pointer
					{tab === 'reservations' ? 'bg-[#00EB79] text-[#04110D] shadow-lg shadow-emerald-500/20' : 'text-white/70 hover:text-white'}"
					onclick={() => { tab = 'reservations'; if (!reservations.length && auth.isLoggedIn) loadReservations(); }}
				>
					<CalendarCheck class="w-4 h-4" />
					{isBn ? 'আমার বুকিং' : 'My Bookings'}
					{#if upcomingRes.length}
						<span class="ml-1 w-5 h-5 rounded-full bg-white text-[#04110D] text-[10px] font-black flex items-center justify-center">{upcomingRes.length}</span>
					{/if}
				</button>
			</div>
		</div>
	</div>

	<div class="max-w-6xl mx-auto px-4 py-6 sm:py-8">

		<!-- ═══ TAB: Discover Restaurants ═══ -->
		{#if tab === 'discover'}
			<!-- Search & Filters -->
			<div class="sticky top-0 z-20 -mx-4 px-4 pb-4 pt-1 bg-gradient-to-b from-slate-50 via-slate-50 to-transparent dark:from-slate-950 dark:via-slate-950">
				<div class="flex flex-col sm:flex-row gap-3">
					<div class="flex-1" oninput={onSearchInput}>
						<SearchField
							bind:value={searchQ}
							onsubmit={() => { page_ = 1; loadRestaurants(); }}
							onclear={() => { page_ = 1; loadRestaurants(); }}
							placeholder={isBn ? 'রেস্টুরেন্ট বা এলাকা খুঁজুন (ভয়েস/ছবি/টেক্সট)...' : 'Search restaurants or areas (text, voice, photo)...'}
							inputClass="h-11 rounded-2xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-sm font-medium shadow-sm"
						/>
					</div>
					<div class="flex gap-2">
						<div class="flex items-center gap-1.5 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-3 h-11 shadow-sm">
							<Users class="w-4 h-4 text-slate-400" />
							<select bind:value={partyFilter} onchange={() => { page_ = 1; loadRestaurants(); }} class="bg-transparent text-sm font-bold outline-none cursor-pointer pr-1">
								{#each [1,2,3,4,5,6,7,8,10,12,15,20] as n}<option value={n}>{n}</option>{/each}
							</select>
						</div>
						<input type="date" bind:value={dateFilter} onchange={() => { page_ = 1; loadRestaurants(); }} class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-3 h-11 text-sm font-bold shadow-sm" />
					</div>
				</div>
			</div>

			<!-- Restaurant Grid -->
			{#if discoverLoading && restaurants.length === 0}
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mt-2">
					{#each Array(6) as _}
						<div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 overflow-hidden animate-pulse">
							<div class="h-40 bg-slate-200 dark:bg-slate-800"></div>
							<div class="p-4 space-y-2">
								<div class="h-5 w-2/3 bg-slate-200 dark:bg-slate-800 rounded-lg"></div>
								<div class="h-3 w-full bg-slate-100 dark:bg-slate-800 rounded"></div>
								<div class="h-3 w-1/2 bg-slate-100 dark:bg-slate-800 rounded"></div>
							</div>
						</div>
					{/each}
				</div>
			{:else if restaurants.length === 0}
				<div class="text-center py-20">
					<Store class="w-12 h-12 text-slate-300 mx-auto mb-3" />
					<p class="text-sm font-semibold text-slate-500">{isBn ? 'কোনো রেস্টুরেন্ট পাওয়া যায়নি' : 'No restaurants found'}</p>
					<p class="text-xs text-slate-400 mt-1">{isBn ? 'অন্য কিছু দিয়ে খুঁজুন' : 'Try a different search'}</p>
				</div>
			{:else}
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mt-2">
					{#each restaurants as r (r.id)}
						<button
							onclick={() => goto(`/restaurants/${r.id}?book=1`)}
							class="group text-left rounded-3xl bg-white dark:bg-slate-900 border border-slate-100 dark:border-slate-800 overflow-hidden shadow-sm hover:shadow-xl hover:border-[#00EB79]/30 transition-all duration-300 cursor-pointer"
						>
							<!-- Cover Image -->
							<div class="relative h-40 bg-gradient-to-br from-emerald-50 to-teal-50 dark:from-slate-800 dark:to-slate-800 overflow-hidden">
								{#if r.cover_image}
									<img src={r.cover_image} alt={r.business_name} class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500" />
								{:else if r.logo}
									<div class="w-full h-full flex items-center justify-center">
										<img src={r.logo} alt={r.business_name} class="w-20 h-20 object-contain rounded-2xl" />
									</div>
								{:else}
									<div class="w-full h-full flex items-center justify-center">
										<UtensilsCrossed class="w-12 h-12 text-emerald-200 dark:text-slate-700" />
									</div>
								{/if}
								<!-- Availability Badge -->
								{#if r.available_slots > 0}
									<div class="absolute top-3 right-3 bg-[#00EB79] text-[#04110D] text-[10px] font-black px-2.5 py-1 rounded-full shadow-lg shadow-emerald-500/30">
										{r.available_slots} {isBn ? 'টা খালি' : 'slots'}
									</div>
								{:else if r.has_floor_plan}
									<div class="absolute top-3 right-3 bg-rose-500 text-white text-[10px] font-black px-2.5 py-1 rounded-full">
										{isBn ? 'পূর্ণ' : 'Full'}
									</div>
								{/if}
							</div>

							<!-- Info -->
							<div class="p-4 space-y-2">
								<div class="flex items-start justify-between gap-2">
									<h3 class="text-sm font-extrabold text-slate-900 dark:text-white leading-tight group-hover:text-[#00B860] transition-colors">
										{r.business_name}
									</h3>
									{#if r.rating}
										<div class="shrink-0 flex items-center gap-0.5 bg-amber-50 dark:bg-amber-900/30 px-2 py-0.5 rounded-lg">
											<Star class="w-3 h-3 text-amber-500 fill-amber-500" />
											<span class="text-xs font-black text-amber-700 dark:text-amber-300">{r.rating}</span>
											<span class="text-[10px] text-amber-500/70">({r.review_count})</span>
										</div>
									{/if}
								</div>
								{#if r.full_address}
									<p class="text-xs text-slate-500 flex items-center gap-1 line-clamp-1">
										<MapPin class="w-3 h-3 shrink-0" />{r.full_address}
									</p>
								{/if}
								{#if r.category_name}
									<span class="inline-block text-[10px] font-bold bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 px-2 py-0.5 rounded-full">
										{r.category_name}
									</span>
								{/if}
								<div class="flex items-center justify-between pt-1">
									<div class="flex items-center gap-3 text-[11px] text-slate-400">
										{#if r.table_count}<span class="flex items-center gap-0.5"><UtensilsCrossed class="w-3 h-3" />{r.table_count} tables</span>{/if}
										{#if r.max_party_size}<span class="flex items-center gap-0.5"><Users class="w-3 h-3" />{isBn ? `${r.max_party_size} জন` : `Up to ${r.max_party_size}`}</span>{/if}
									</div>
									{#if r.available_slots === 0 && r.has_floor_plan}
										<button
											onclick={(e) => { e.stopPropagation(); openNotify(r); }}
											class="flex items-center gap-1 text-[11px] font-bold text-indigo-600 dark:text-indigo-400 hover:text-indigo-700 cursor-pointer"
										>
											<Bell class="w-3 h-3" />{isBn ? 'জানাও' : 'Notify Me'}
										</button>
									{:else}
										<span class="flex items-center gap-1 text-[11px] font-bold text-[#00B860]">
											{isBn ? 'বুক করুন' : 'Book'} <ArrowRight class="w-3 h-3" />
										</span>
									{/if}
								</div>
							</div>
						</button>
					{/each}
				</div>

				{#if discoverLoading}
					<div class="py-8 text-center"><Loader2 class="w-6 h-6 animate-spin text-[#00EB79] mx-auto" /></div>
				{/if}

				<!-- Pagination -->
				{#if total > 20}
					<div class="flex justify-center gap-2 pt-6">
						<Button variant="outline" size="sm" disabled={page_ <= 1} onclick={() => { page_--; loadRestaurants(); }} class="rounded-xl text-xs font-bold cursor-pointer">
							{isBn ? 'আগে' : 'Previous'}
						</Button>
						<span class="flex items-center text-xs text-slate-500 font-mono px-2">{page_} / {Math.ceil(total / 20)}</span>
						<Button variant="outline" size="sm" disabled={page_ >= Math.ceil(total / 20)} onclick={() => { page_++; loadRestaurants(); }} class="rounded-xl text-xs font-bold cursor-pointer">
							{isBn ? 'পরে' : 'Next'}
						</Button>
					</div>
				{/if}
			{/if}

		<!-- ═══ TAB: My Reservations ═══ -->
		{:else if tab === 'reservations'}
			{#if !auth.isLoggedIn}
				<div class="text-center py-20">
					<CalendarCheck class="w-12 h-12 text-slate-300 mx-auto mb-3" />
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">{isBn ? 'আপনার বুকিং দেখতে লগইন করুন' : 'Sign in to view your bookings'}</p>
					<a href="/auth/login?redirect=/dine-in"><Button class="bg-[#00EB79] text-[#04110D] font-bold rounded-xl cursor-pointer">{isBn ? 'লগইন করুন' : 'Sign In'}</Button></a>
				</div>
			{:else if resLoading}
				<div class="py-16 text-center"><Loader2 class="w-8 h-8 animate-spin text-[#00EB79] mx-auto" /></div>
			{:else if reservations.length === 0}
				<div class="text-center py-20">
					<CalendarCheck class="w-12 h-12 text-slate-300 mx-auto mb-3" />
					<p class="text-sm font-semibold text-slate-500">{isBn ? 'এখনো কোনো বুকিং নেই' : 'No bookings yet'}</p>
					<p class="text-xs text-slate-400 mt-1 mb-4">{isBn ? 'রেস্টুরেন্ট খুঁজে টেবিল বুক করুন' : 'Find a restaurant and book a table'}</p>
					<Button onclick={() => (tab = 'discover')} class="bg-[#00EB79] text-[#04110D] font-bold rounded-xl cursor-pointer gap-1">
						<Search class="w-4 h-4" />{isBn ? 'রেস্টুরেন্ট খুঁজুন' : 'Find Restaurants'}
					</Button>
				</div>
			{:else}
				<!-- Upcoming -->
				{#if upcomingRes.length > 0}
					<div class="mb-6">
						<h2 class="text-sm font-extrabold uppercase tracking-wider text-slate-400 mb-3 flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-[#00EB79]" />
							{isBn ? 'আসন্ন বুকিং' : 'Upcoming'}
						</h2>
						<div class="space-y-3">
							{#each upcomingRes as res (res.id)}
								<div class="rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-3 shadow-sm hover:shadow-md transition-shadow">
									<div class="flex items-start justify-between gap-3">
										<div class="flex items-center gap-3">
											{#if res.merchant_logo}
												<img src={res.merchant_logo} alt="" class="w-12 h-12 rounded-2xl object-cover border border-slate-100 dark:border-slate-800" />
											{:else}
												<div class="w-12 h-12 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 flex items-center justify-center">
													<UtensilsCrossed class="w-6 h-6 text-[#00EB79]" />
												</div>
											{/if}
											<div>
												<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">{res.merchant_name}</h3>
												{#if res.merchant_address}
													<p class="text-[11px] text-slate-500 flex items-center gap-0.5"><MapPin class="w-3 h-3" />{res.merchant_address}</p>
												{/if}
											</div>
										</div>
										<Badge class="text-[10px] font-black px-2.5 py-1 rounded-full {statusColors[res.status] || ''}">
											{isBn ? (statusLabel[res.status]?.bn || res.status) : (statusLabel[res.status]?.en || res.status)}
										</Badge>
									</div>

									<!-- Details Row -->
									<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
										<div class="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-2.5 text-center">
											<Clock class="w-4 h-4 mx-auto text-slate-400 mb-1" />
											<div class="text-xs font-black text-slate-900 dark:text-white">{fmtDateShort(res.reservation_time)}</div>
											<div class="text-[11px] font-bold text-[#00B860]">{fmtTime(res.reservation_time)}</div>
										</div>
										<div class="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-2.5 text-center">
											<Users class="w-4 h-4 mx-auto text-slate-400 mb-1" />
											<div class="text-xs font-black text-slate-900 dark:text-white">{res.party_size}</div>
											<div class="text-[11px] text-slate-500">{isBn ? 'জন' : 'guests'}</div>
										</div>
										<div class="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-2.5 text-center">
											<UtensilsCrossed class="w-4 h-4 mx-auto text-slate-400 mb-1" />
											<div class="text-xs font-black text-slate-900 dark:text-white">{res.table_code || (res.area_name || (isBn ? 'অটো' : 'Auto'))}</div>
											<div class="text-[11px] text-slate-500">{isBn ? 'টেবিল' : 'table'}</div>
										</div>
										<div class="rounded-xl bg-slate-50 dark:bg-slate-800/50 p-2.5 text-center">
											<QrCode class="w-4 h-4 mx-auto text-indigo-500 mb-1" />
											<div class="text-xs font-black font-mono text-indigo-600 dark:text-indigo-400">{res.qr_token}</div>
											<div class="text-[11px] text-slate-500">{isBn ? 'পাস কোড' : 'pass'}</div>
										</div>
									</div>

									<!-- Features -->
									{#if res.has_preorder || res.has_group_order || res.special_requests || res.bill_split_mode !== 'single'}
										<div class="flex flex-wrap gap-1.5">
											{#if res.has_preorder}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold bg-orange-50 dark:bg-orange-900/20 text-orange-700 dark:text-orange-300 px-2 py-0.5 rounded-full">
													<ChefHat class="w-3 h-3" />{isBn ? 'প্রি-অর্ডার' : 'Pre-order'}
												</span>
											{/if}
											{#if res.has_group_order}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold bg-purple-50 dark:bg-purple-900/20 text-purple-700 dark:text-purple-300 px-2 py-0.5 rounded-full">
													<UsersRound class="w-3 h-3" />{isBn ? 'গ্রুপ অর্ডার' : 'Group Order'}
												</span>
											{/if}
											{#if res.bill_split_mode && res.bill_split_mode !== 'single'}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold bg-teal-50 dark:bg-teal-900/20 text-teal-700 dark:text-teal-300 px-2 py-0.5 rounded-full">
													<SplitSquareVertical class="w-3 h-3" />{isBn ? 'বিল স্প্লিট' : 'Bill Split'}
												</span>
											{/if}
											{#if res.special_requests}
												<span class="inline-flex items-center gap-1 text-[10px] font-bold bg-blue-50 dark:bg-blue-900/20 text-blue-700 dark:text-blue-300 px-2 py-0.5 rounded-full">
													<MessageSquare class="w-3 h-3" />{res.special_requests.substring(0, 30)}{res.special_requests.length > 30 ? '...' : ''}
												</span>
											{/if}
										</div>
									{/if}

									<!-- Actions -->
									{#if res.status === 'pending' || res.status === 'confirmed'}
										<div class="flex gap-2 pt-1">
											<Button
												variant="outline"
												size="sm"
												onclick={() => (cancelTarget = res)}
												class="h-8 px-3 rounded-xl text-[11px] font-bold text-rose-600 border-rose-200 dark:border-rose-900 cursor-pointer gap-1 hover:bg-rose-50 dark:hover:bg-rose-950/30"
											>
												<XCircle class="w-3.5 h-3.5" />{isBn ? 'বাতিল' : 'Cancel'}
											</Button>
										</div>
									{/if}

									<!-- Review prompt for completed -->
									{#if res.status === 'completed' && !res.review_requested}
										<button
											onclick={() => goto(`/dine-in/review/${res.id}`)}
											class="w-full flex items-center justify-center gap-1.5 h-9 rounded-xl bg-gradient-to-r from-amber-50 to-orange-50 dark:from-amber-950/30 dark:to-orange-950/30 border border-amber-200 dark:border-amber-900 text-sm font-bold text-amber-700 dark:text-amber-300 cursor-pointer hover:shadow-sm transition-shadow"
										>
											<Star class="w-4 h-4" />{isBn ? 'এই ভিজিটের রিভিউ দিন' : 'Rate your visit'}
										</button>
									{/if}
								</div>
							{/each}
						</div>
					</div>
				{/if}

				<!-- Past -->
				{#if pastRes.length > 0}
					<div>
						<h2 class="text-sm font-extrabold uppercase tracking-wider text-slate-400 mb-3">
							{isBn ? 'আগের বুকিং' : 'Past Bookings'}
						</h2>
						<div class="space-y-2">
							{#each pastRes as res (res.id)}
								<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-white/50 dark:bg-slate-900/50 p-4 flex items-center justify-between gap-3">
									<div class="flex items-center gap-3 min-w-0">
										<div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0">
											<UtensilsCrossed class="w-5 h-5 text-slate-400" />
										</div>
										<div class="min-w-0">
											<p class="text-sm font-bold text-slate-700 dark:text-slate-300 truncate">{res.merchant_name}</p>
											<p class="text-[11px] text-slate-400">{fmtDate(res.reservation_time)} · {res.party_size} {isBn ? 'জন' : 'guests'}</p>
										</div>
									</div>
									<Badge class="text-[10px] font-bold shrink-0 {statusColors[res.status] || ''}">
										{isBn ? (statusLabel[res.status]?.bn || res.status) : (statusLabel[res.status]?.en || res.status)}
									</Badge>
								</div>
							{/each}
						</div>
					</div>
				{/if}
			{/if}
		{/if}
	</div>
</div>

<!-- ═══ Notify Me Dialog ═══ -->
<Dialog.Root bind:open={notifyDialog}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<Bell class="w-5 h-5 text-indigo-500" />
				{isBn ? 'টেবিল খালি হলে জানাও' : 'Notify When Available'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500">
				{notifyMerchant?.business_name} — {isBn ? 'ক্যান্সেলেশন হলে সাথে সাথে জানাবো' : "We'll alert you instantly on a cancellation"}
			</Dialog.Description>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label class="text-xs font-bold text-slate-600">{isBn ? 'কতজন' : 'Party Size'}</label>
					<Input type="number" bind:value={notifyParty} min={1} max={20} class="h-9 rounded-xl mt-1" />
				</div>
				<div>
					<label class="text-xs font-bold text-slate-600">{isBn ? 'তারিখ' : 'Date'}</label>
					<Input type="date" bind:value={notifyDate} class="h-9 rounded-xl mt-1" />
				</div>
			</div>
		</div>
		<Dialog.Footer class="gap-2">
			<Button variant="outline" onclick={() => (notifyDialog = false)} class="rounded-xl text-xs cursor-pointer">{isBn ? 'বাদ দিন' : 'Cancel'}</Button>
			<Button onclick={submitNotify} disabled={notifySubmitting} class="rounded-xl text-xs font-bold bg-indigo-600 hover:bg-indigo-700 text-white cursor-pointer gap-1">
				{#if notifySubmitting}<Loader2 class="w-3 h-3 animate-spin" />{/if}
				<Bell class="w-3.5 h-3.5" />{isBn ? 'নোটিফাই সেট করুন' : 'Set Notification'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- ═══ Cancel Dialog ═══ -->
<Dialog.Root open={!!cancelTarget} onOpenChange={(o) => !o && (cancelTarget = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="text-rose-600">{isBn ? 'রিজার্ভেশন বাতিল?' : 'Cancel Reservation?'}</Dialog.Title>
			<Dialog.Description class="text-xs">{cancelTarget?.merchant_name} · {cancelTarget?.qr_token}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2">
			<Button variant="outline" onclick={() => (cancelTarget = null)} class="rounded-xl text-xs cursor-pointer">{isBn ? 'না' : 'No'}</Button>
			<Button variant="destructive" onclick={confirmCancel} disabled={cancelling} class="rounded-xl text-xs font-bold cursor-pointer gap-1">
				{#if cancelling}<Loader2 class="w-3 h-3 animate-spin" />{/if}
				{isBn ? 'হ্যাঁ, বাতিল করুন' : 'Yes, Cancel'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
