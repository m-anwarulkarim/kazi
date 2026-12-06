<!--
  Continuous in-restaurant ordering: a customer lands here after scanning the
  table's QR card (see restaurants/[id]/+page.svelte → tryStartQrSession).
  Each "round" is a fresh batch of items (drinks, then starters, then more
  drinks...) sent to the kitchen; staff progress a round through
  preparing → served → locked from the merchant panel, and "Done — Get Bill"
  freezes the whole session so no more rounds can be added.
-->
<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import MenuPicker, { type CartItem } from '$lib/components/dinein/MenuPicker.svelte';
	import { toast } from 'svelte-sonner';
	import {
		QrCode, UtensilsCrossed, Plus, Loader2, Lock, ChefHat,
		CheckCircle2, Receipt, MapPin, Clock, Flame, CookingPot,
		CircleDot, Sparkles, ArrowDown, Users, SplitSquareVertical,
		Timer, Bell, Coffee, Utensils, CreditCard
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let token = $derived(page.params.token ?? '');

	interface Round {
		id: string;
		round_number: number;
		items: string | any[];
		subtotal: number;
		status: 'pending' | 'sent' | 'preparing' | 'served' | 'locked';
		locked_by?: string | null;
	}
	interface Session {
		id: string;
		merchant_id: string;
		merchant_name: string;
		table_id: string;
		table_code: string;
		area_name: string;
		status: 'active' | 'bill_requested' | 'paid' | 'closed';
		started_at: string;
	}

	let loading = $state(true);
	let session = $state<Session | null>(null);
	let rounds = $state<Round[]>([]);
	let runningTotal = $state(0);
	let showMenu = $state(false);
	let placingOrder = $state(false);
	let doneLoading = $state(false);
	let notFound = $state(false);
	let splitMode = $state<'single' | 'equal' | 'per_item'>('single');
	let splitGuests = $state(2);
	let showBillDetail = $state(false);

	const roundStatusConfig: Record<string, { en: string; bn: string; color: string; icon: string; animate: boolean }> = {
		pending: { en: 'Waiting', bn: 'অপেক্ষামাণ', color: 'bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-800', icon: 'clock', animate: false },
		sent: { en: 'Sent to Kitchen', bn: 'কিচেনে পাঠানো হয়েছে', color: 'bg-blue-50 dark:bg-blue-950/30 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-800', icon: 'bell', animate: true },
		preparing: { en: 'Being Prepared', bn: 'রান্না হচ্ছে', color: 'bg-orange-50 dark:bg-orange-950/30 text-orange-700 dark:text-orange-300 border-orange-200 dark:border-orange-800', icon: 'flame', animate: true },
		served: { en: 'Served', bn: 'সার্ভ হয়েছে', color: 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800', icon: 'check', animate: false },
		locked: { en: 'Completed', bn: 'সম্পন্ন', color: 'bg-slate-50 dark:bg-slate-800/50 text-slate-500 dark:text-slate-400 border-slate-200 dark:border-slate-700', icon: 'lock', animate: false }
	};

	function parseItems(items: string | any[]): any[] {
		if (Array.isArray(items)) return items;
		try {
			return JSON.parse(items || '[]');
		} catch {
			return [];
		}
	}

	function elapsed(startIso: string): string {
		const mins = Math.floor((Date.now() - new Date(startIso).getTime()) / 60000);
		if (mins < 1) return isBn ? 'এইমাত্র' : 'just now';
		if (mins < 60) return isBn ? `${mins} মিনিট` : `${mins}m`;
		const h = Math.floor(mins / 60);
		const m = mins % 60;
		return isBn ? `${h}ঘ ${m}মি` : `${h}h ${m}m`;
	}

	let elapsedStr = $state('');
	let elapsedTimer: ReturnType<typeof setInterval> | undefined;

	async function loadSession(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<{ session: Session; rounds: Round[]; running_total: number }>(`/dine-in/qr/${token}`);
			if (res.success && res.data) {
				session = res.data.session;
				rounds = res.data.rounds || [];
				runningTotal = res.data.running_total || 0;
			} else if (!silent) {
				notFound = true;
			}
		} catch (e) {
			if (!silent) notFound = true;
		} finally {
			if (!silent) loading = false;
		}
	}

	async function placeRound(items: CartItem[], _subtotal: number) {
		placingOrder = true;
		try {
			const res = await api.post(`/dine-in/qr/${token}/order`, { items });
			if (res.success) {
				toast.success(isBn ? 'অর্ডার কিচেনে পাঠানো হয়েছে!' : 'Order sent to the kitchen!');
				showMenu = false;
				await loadSession(true);
			} else {
				toast.error(res.error || (isBn ? 'অর্ডার দেওয়া যায়নি' : 'Could not place order'));
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : isBn ? 'কিছু একটা সমস্যা হয়েছে' : 'Something went wrong');
		} finally {
			placingOrder = false;
		}
	}

	async function requestBill() {
		doneLoading = true;
		try {
			const res = await api.post<{ total: number }>(`/dine-in/qr/${token}/done`);
			if (res.success) {
				toast.success(isBn ? 'বিল চাওয়া হয়েছে — সার্ভার নিয়ে আসছেন' : 'Bill requested — your server will bring it shortly');
				await loadSession(true);
			} else {
				toast.error(res.error || (isBn ? 'ব্যর্থ হয়েছে' : 'Failed'));
			}
		} finally {
			doneLoading = false;
		}
	}

	const splitPerGuest = $derived(splitGuests > 0 ? runningTotal / splitGuests : runningTotal);
	const totalItems = $derived(rounds.reduce((s, r) => s + parseItems(r.items).reduce((a: number, it: any) => a + (it.qty || 1), 0), 0));
	const preparingCount = $derived(rounds.filter(r => r.status === 'preparing' || r.status === 'sent').length);

	let pollTimer: ReturnType<typeof setInterval> | undefined;
	onMount(() => {
		loadSession();
		pollTimer = setInterval(() => loadSession(true), 7000);
		elapsedTimer = setInterval(() => {
			if (session?.started_at) elapsedStr = elapsed(session.started_at);
		}, 10000);
	});
	onDestroy(() => {
		clearInterval(pollTimer);
		clearInterval(elapsedTimer);
	});

	// Update elapsed on session change
	$effect(() => {
		if (session?.started_at) elapsedStr = elapsed(session.started_at);
	});
</script>

<svelte:head>
	<title>{isBn ? 'টেবিল অর্ডার' : 'Table Ordering'} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-b from-slate-50 via-white to-slate-50 dark:from-slate-950 dark:via-slate-950 dark:to-slate-900">
	<div class="max-w-lg mx-auto pb-32">
		{#if loading}
			<!-- Skeleton -->
			<div class="animate-pulse">
				<div class="h-44 bg-gradient-to-br from-slate-200 to-slate-300 dark:from-slate-800 dark:to-slate-700"></div>
				<div class="px-4 py-6 space-y-4">
					{#each Array(3) as _}
						<div class="h-24 rounded-3xl bg-slate-100 dark:bg-slate-900"></div>
					{/each}
				</div>
			</div>
		{:else if notFound || !session}
			<!-- Not Found -->
			<div class="px-4 py-20 text-center">
				<div class="w-20 h-20 mx-auto rounded-3xl bg-slate-100 dark:bg-slate-900 flex items-center justify-center mb-4">
					<QrCode class="w-10 h-10 text-slate-300 dark:text-slate-600" />
				</div>
				<h2 class="text-lg font-black text-slate-900 dark:text-white mb-1">
					{isBn ? 'সেশন পাওয়া যায়নি' : 'Session Not Found'}
				</h2>
				<p class="text-sm text-slate-500 max-w-xs mx-auto">
					{isBn ? 'এই QR কোডটি মেয়াদ শেষ বা বাতিল হয়ে গেছে। নতুন করে স্ক্যান করুন।' : 'This QR code has expired or been closed. Please scan again.'}
				</p>
			</div>
		{:else}
			<!-- ═══ Hero Header ═══ -->
			<div class="relative overflow-hidden bg-gradient-to-br from-[#04110D] via-[#062b1a] to-[#0a3d26]">
				<!-- Decorative elements -->
				<div class="absolute inset-0 opacity-10">
					<div class="absolute -top-10 -right-10 w-60 h-60 rounded-full bg-[#00EB79] blur-[80px]"></div>
					<div class="absolute bottom-0 -left-10 w-40 h-40 rounded-full bg-emerald-400 blur-[60px]"></div>
				</div>
				<!-- Dot pattern -->
				<div class="absolute inset-0 opacity-[0.03]"
					style="background-image: radial-gradient(circle, white 1px, transparent 1px); background-size: 20px 20px;">
				</div>

				<div class="relative px-4 pt-5 pb-6">
					<!-- Restaurant & Table Info -->
					<div class="flex items-start justify-between mb-5">
						<div class="flex items-center gap-3">
							<div class="w-12 h-12 rounded-2xl bg-white/10 backdrop-blur-sm flex items-center justify-center border border-white/10">
								<UtensilsCrossed class="w-6 h-6 text-[#00EB79]" />
							</div>
							<div>
								<h1 class="text-base font-black text-white leading-tight">{session.merchant_name}</h1>
								<div class="flex items-center gap-2 mt-1">
									<span class="flex items-center gap-1 text-xs text-white/60">
										<MapPin class="w-3 h-3" />
										{session.table_code}{session.area_name ? ` · ${session.area_name}` : ''}
									</span>
								</div>
							</div>
						</div>
						<!-- Live indicator -->
						{#if session.status === 'active'}
							<div class="flex items-center gap-1.5 bg-emerald-500/20 backdrop-blur-sm px-2.5 py-1 rounded-full border border-emerald-500/30">
								<div class="w-2 h-2 rounded-full bg-[#00EB79] animate-pulse"></div>
								<span class="text-[10px] font-bold text-[#00EB79]">LIVE</span>
							</div>
						{/if}
					</div>

					<!-- Stats Row -->
					<div class="grid grid-cols-3 gap-2">
						<div class="rounded-2xl bg-white/5 backdrop-blur-sm border border-white/10 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-white/40 mb-1">{isBn ? 'সময়' : 'Time'}</div>
							<div class="text-sm font-black text-white">{elapsedStr || '—'}</div>
						</div>
						<div class="rounded-2xl bg-white/5 backdrop-blur-sm border border-white/10 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-white/40 mb-1">{isBn ? 'আইটেম' : 'Items'}</div>
							<div class="text-sm font-black text-white">{totalItems}</div>
						</div>
						<div class="rounded-2xl bg-gradient-to-br from-[#00EB79]/20 to-emerald-500/10 backdrop-blur-sm border border-[#00EB79]/30 p-3 text-center">
							<div class="text-[10px] uppercase tracking-wider text-[#00EB79]/60 mb-1">{isBn ? 'মোট' : 'Total'}</div>
							<div class="text-sm font-black text-[#00EB79]">{formatPrice(runningTotal)}</div>
						</div>
					</div>

					<!-- Kitchen Status Bar -->
					{#if preparingCount > 0}
						<div class="mt-3 flex items-center gap-2 bg-orange-500/15 backdrop-blur-sm border border-orange-500/20 rounded-2xl px-3 py-2">
							<div class="relative">
								<Flame class="w-4 h-4 text-orange-400" />
								<div class="absolute inset-0 animate-ping">
									<Flame class="w-4 h-4 text-orange-400 opacity-30" />
								</div>
							</div>
							<span class="text-xs font-bold text-orange-300">
								{isBn ? `${preparingCount}টি রাউন্ড তৈরি হচ্ছে...` : `${preparingCount} round${preparingCount > 1 ? 's' : ''} being prepared...`}
							</span>
						</div>
					{/if}
				</div>
			</div>

			<div class="px-4 py-5 space-y-4">
				<!-- ═══ Bill Requested / Paid / Closed ═══ -->
				{#if session.status === 'bill_requested' || session.status === 'paid' || session.status === 'closed'}
					<div class="rounded-3xl overflow-hidden border-2 border-emerald-200 dark:border-emerald-800 bg-gradient-to-br from-emerald-50 to-teal-50 dark:from-emerald-950/30 dark:to-teal-950/30">
						<div class="p-5 text-center">
							<div class="w-14 h-14 mx-auto rounded-2xl bg-emerald-100 dark:bg-emerald-900/50 flex items-center justify-center mb-3">
								<Receipt class="w-7 h-7 text-emerald-600 dark:text-emerald-400" />
							</div>
							<h2 class="text-lg font-black text-emerald-800 dark:text-emerald-200 mb-1">
								{isBn ? 'বিল চাওয়া হয়েছে' : 'Bill Requested'}
							</h2>
							<p class="text-xs text-emerald-600/70 dark:text-emerald-400/70 mb-4">
								{isBn ? 'সার্ভার শীঘ্রই বিল নিয়ে আসবেন' : 'Your server will bring your bill shortly'}
							</p>

							<!-- Total amount -->
							<div class="inline-flex items-baseline gap-1 bg-white dark:bg-slate-900 rounded-2xl px-6 py-3 shadow-sm border border-emerald-100 dark:border-emerald-900">
								<span class="text-sm text-slate-500">{isBn ? 'মোট' : 'Total'}</span>
								<span class="text-3xl font-black text-slate-900 dark:text-white">{formatPrice(runningTotal)}</span>
							</div>
						</div>

						<!-- Bill Split Section -->
						<div class="border-t border-emerald-200/50 dark:border-emerald-800/50 p-4">
							<div class="text-xs font-extrabold text-emerald-700 dark:text-emerald-300 uppercase tracking-wider mb-3 flex items-center gap-1.5">
								<SplitSquareVertical class="w-3.5 h-3.5" />
								{isBn ? 'বিল ভাগ করুন' : 'Split the Bill'}
							</div>
							<div class="flex gap-2 mb-3">
								{#each [
									{ v: 'single', en: 'One pays', bn: 'একজন দিবে', icon: CreditCard },
									{ v: 'equal', en: 'Split equally', bn: 'সমান ভাগ', icon: Users }
								] as opt (opt.v)}
									{@const OptIcon = opt.icon}
									<button type="button" onclick={() => (splitMode = opt.v as any)}
										class="flex-1 flex items-center justify-center gap-2 rounded-2xl border-2 px-3 py-3 text-xs font-bold cursor-pointer transition-all duration-200
										{splitMode === opt.v
											? 'border-[#00EB79] bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 shadow-sm shadow-emerald-500/10'
											: 'border-slate-200 dark:border-slate-700 text-slate-500 hover:border-slate-300 dark:hover:border-slate-600 bg-white dark:bg-slate-900'}">
										<OptIcon class="w-4 h-4 shrink-0" />
										{isBn ? opt.bn : opt.en}
									</button>
								{/each}
							</div>
							{#if splitMode === 'equal'}
								<div class="flex items-center gap-3 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-700 p-3">
									<Users class="w-4 h-4 text-slate-400 shrink-0" />
									<span class="text-xs text-slate-500 shrink-0">{isBn ? 'কতজন?' : 'Guests'}</span>
									<div class="flex items-center gap-2 ml-auto">
										<button onclick={() => splitGuests = Math.max(1, splitGuests - 1)} class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center cursor-pointer hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors">
											<span class="text-sm font-bold">−</span>
										</button>
										<span class="w-8 text-center text-sm font-black">{splitGuests}</span>
										<button onclick={() => splitGuests = Math.min(20, splitGuests + 1)} class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center cursor-pointer hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors">
											<span class="text-sm font-bold">+</span>
										</button>
									</div>
								</div>
								<div class="mt-3 text-center">
									<span class="text-xs text-slate-500">{isBn ? 'জনপ্রতি' : 'Per person'}</span>
									<div class="text-2xl font-black text-[#00B860] mt-0.5">{formatPrice(splitPerGuest)}</div>
								</div>
							{/if}
						</div>
					</div>
				{:else if !auth.isLoggedIn}
					<a href={`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`}
						class="flex w-full h-12 items-center justify-center gap-2 rounded-2xl bg-gradient-to-r from-[#04110D] to-[#0a3d26] text-white dark:from-white dark:to-slate-100 dark:text-[#04110D] font-extrabold text-sm shadow-lg shadow-slate-900/10 dark:shadow-white/10 hover:opacity-90 transition-opacity">
						<QrCode class="w-5 h-5" />
						{isBn ? 'অর্ডার করতে লগইন করুন' : 'Sign in to start ordering'}
					</a>
				{/if}

				<!-- ═══ Rounds Timeline ═══ -->
				{#if rounds.length === 0 && session.status === 'active'}
					<div class="text-center py-10">
						<div class="w-16 h-16 mx-auto rounded-3xl bg-gradient-to-br from-emerald-50 to-teal-50 dark:from-emerald-950/30 dark:to-teal-950/30 flex items-center justify-center mb-4 border border-emerald-100 dark:border-emerald-800">
							<Coffee class="w-8 h-8 text-emerald-300 dark:text-emerald-600" />
						</div>
						<h3 class="text-sm font-extrabold text-slate-900 dark:text-white mb-1">
							{isBn ? 'অর্ডার শুরু করুন!' : 'Start your order!'}
						</h3>
						<p class="text-xs text-slate-500 max-w-[200px] mx-auto">
							{isBn ? 'নিচের বাটনে ট্যাপ করে মেনু থেকে আইটেম যোগ করুন' : 'Tap the button below to browse the menu and add items'}
						</p>
					</div>
				{:else}
					<div class="space-y-3">
						{#each rounds as r, idx (r.id)}
							{@const items = parseItems(r.items)}
							{@const cfg = roundStatusConfig[r.status] || roundStatusConfig.pending}
							<div class="rounded-3xl border {cfg.color} overflow-hidden transition-all duration-300 {cfg.animate ? 'shadow-md' : 'shadow-sm'}">
								<!-- Round Header -->
								<div class="flex items-center justify-between p-4 pb-2">
									<div class="flex items-center gap-2">
										<div class="w-8 h-8 rounded-xl bg-white/80 dark:bg-slate-900/60 flex items-center justify-center text-xs font-black shadow-sm">
											{r.round_number}
										</div>
										<div>
											<span class="text-xs font-extrabold">
												{isBn ? 'রাউন্ড' : 'Round'} #{r.round_number}
											</span>
											<div class="text-[10px] opacity-60">{items.length} {isBn ? 'টি আইটেম' : 'items'}</div>
										</div>
									</div>
									<div class="flex items-center gap-1.5 text-[11px] font-bold {cfg.animate ? 'animate-pulse' : ''}">
										{#if r.status === 'preparing'}
											<Flame class="w-3.5 h-3.5" />
										{:else if r.status === 'sent'}
											<Bell class="w-3.5 h-3.5" />
										{:else if r.status === 'served'}
											<CheckCircle2 class="w-3.5 h-3.5" />
										{:else if r.status === 'locked'}
											<Lock class="w-3.5 h-3.5" />
										{:else}
											<Clock class="w-3.5 h-3.5" />
										{/if}
										{isBn ? cfg.bn : cfg.en}
									</div>
								</div>

								<!-- Progress bar for active statuses -->
								{#if r.status === 'sent' || r.status === 'preparing'}
									<div class="mx-4 h-1 rounded-full bg-white/30 dark:bg-slate-800/30 overflow-hidden">
										<div class="h-full rounded-full transition-all duration-1000 {r.status === 'preparing' ? 'w-2/3 bg-orange-400' : 'w-1/3 bg-blue-400'}"
											style="animation: shimmer 2s infinite;">
										</div>
									</div>
								{/if}

								<!-- Items -->
								<div class="px-4 py-2.5 space-y-1.5">
									{#each items as it}
										<div class="flex items-center justify-between text-xs">
											<div class="flex items-center gap-2">
												<span class="w-5 h-5 rounded-md bg-white/50 dark:bg-slate-900/40 flex items-center justify-center text-[10px] font-bold shrink-0">{it.qty}</span>
												<span class="font-medium">{isBn && it.name_bn ? it.name_bn : it.name}</span>
											</div>
											<span class="font-bold tabular-nums">{formatPrice((it.qty || 1) * (it.unit_price || 0))}</span>
										</div>
									{/each}
								</div>

								<!-- Subtotal -->
								<div class="flex justify-between items-center mx-4 py-2.5 border-t border-current/10 text-xs">
									<span class="font-bold opacity-60">{isBn ? 'সাবটোটাল' : 'Subtotal'}</span>
									<span class="font-black text-sm">{formatPrice(r.subtotal)}</span>
								</div>
							</div>
						{/each}
					</div>
				{/if}

				<!-- ═══ Menu Picker ═══ -->
				{#if session.status === 'active' && auth.isLoggedIn && showMenu}
					<div class="rounded-3xl border border-[#00EB79]/30 bg-white dark:bg-slate-900 overflow-hidden shadow-xl shadow-emerald-500/5">
						<div class="flex items-center justify-between p-4 pb-0">
							<div class="flex items-center gap-2">
								<div class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#00EB79] to-emerald-500 flex items-center justify-center">
									<Utensils class="w-4 h-4 text-white" />
								</div>
								<span class="text-sm font-extrabold text-slate-900 dark:text-white">
									{isBn ? 'নতুন রাউন্ড' : 'New Round'}
								</span>
							</div>
							<button type="button" onclick={() => (showMenu = false)} class="text-xs font-bold text-slate-400 hover:text-slate-600 cursor-pointer px-2 py-1 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors">
								{isBn ? 'বন্ধ' : 'Close'}
							</button>
						</div>
						<div class="p-4">
							<MenuPicker
								merchantId={session.merchant_id}
								{isBn}
								ctaLabel={isBn ? 'কিচেনে পাঠান' : 'Send to kitchen'}
								submitting={placingOrder}
								onsubmit={placeRound}
							/>
						</div>
					</div>
				{/if}
			</div>

			<!-- ═══ Bottom Action Bar ═══ -->
			{#if session.status === 'active' && auth.isLoggedIn && !showMenu}
				<div class="fixed bottom-0 left-0 right-0 z-30">
					<div class="max-w-lg mx-auto">
						<!-- Gradient fade -->
						<div class="h-6 bg-gradient-to-t from-white dark:from-slate-950 to-transparent pointer-events-none"></div>
						<div class="bg-white dark:bg-slate-950 border-t border-slate-200 dark:border-slate-800 px-4 py-3 flex gap-3">
							<Button
								onclick={() => (showMenu = true)}
								class="flex-1 h-12 rounded-2xl bg-gradient-to-r from-[#00EB79] to-emerald-400 text-[#04110D] hover:from-[#00c766] hover:to-emerald-500 font-extrabold gap-2 cursor-pointer shadow-lg shadow-emerald-500/20 text-sm transition-all duration-200 hover:shadow-xl hover:shadow-emerald-500/30"
							>
								<Plus class="w-5 h-5" />
								{isBn ? 'আরও অর্ডার' : 'Order More'}
							</Button>
							<Button
								variant="outline"
								disabled={doneLoading}
								onclick={requestBill}
								class="flex-1 h-12 rounded-2xl font-extrabold gap-2 cursor-pointer text-sm border-2 border-slate-200 dark:border-slate-700 hover:border-slate-300 dark:hover:border-slate-600 transition-all duration-200"
							>
								{#if doneLoading}
									<Loader2 class="w-5 h-5 animate-spin" />
								{:else}
									<Receipt class="w-5 h-5" />
								{/if}
								{isBn ? 'বিল চাই' : 'Get Bill'}
							</Button>
						</div>
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>

<style>
	@keyframes shimmer {
		0% { opacity: 0.6; }
		50% { opacity: 1; }
		100% { opacity: 0.6; }
	}
</style>
