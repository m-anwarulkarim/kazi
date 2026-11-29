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
	import MenuPicker, { type CartItem } from '$lib/components/dinein/MenuPicker.svelte';
	import { toast } from 'svelte-sonner';
	import {
		QrCode, UtensilsCrossed, Plus, Loader2, Lock, ChefHat,
		CheckCircle2, Receipt, MapPin, Clock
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

	const roundStatusLabel: Record<string, { en: string; bn: string }> = {
		pending: { en: 'Pending', bn: 'অপেক্ষমাণ' },
		sent: { en: 'Sent to kitchen', bn: 'কিচেনে পাঠানো হয়েছে' },
		preparing: { en: 'Preparing', bn: 'রান্না হচ্ছে' },
		served: { en: 'Served', bn: 'সার্ভ হয়েছে' },
		locked: { en: 'Locked', bn: 'লক করা হয়েছে' }
	};

	function parseItems(items: string | any[]): any[] {
		if (Array.isArray(items)) return items;
		try {
			return JSON.parse(items || '[]');
		} catch {
			return [];
		}
	}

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

	let pollTimer: ReturnType<typeof setInterval> | undefined;
	onMount(() => {
		loadSession();
		pollTimer = setInterval(() => loadSession(true), 7000);
	});
	onDestroy(() => clearInterval(pollTimer));
</script>

<svelte:head>
	<title>{isBn ? 'টেবিল অর্ডার' : 'Table Ordering'} — KAZI</title>
</svelte:head>

<div class="max-w-lg mx-auto px-4 py-6 space-y-4 pb-28">
	{#if loading}
		<div class="space-y-3">
			{#each Array(3) as _}
				<div class="h-20 rounded-2xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
			{/each}
		</div>
	{:else if notFound || !session}
		<Card class="rounded-2xl">
			<CardContent class="py-16 text-center space-y-2">
				<QrCode class="w-10 h-10 mx-auto text-slate-300" />
				<p class="text-sm font-medium text-slate-500">{isBn ? 'সেশন পাওয়া যায়নি বা শেষ হয়ে গেছে' : 'Session not found or has ended'}</p>
			</CardContent>
		</Card>
	{:else}
		<!-- table header -->
		<div class="rounded-2xl bg-gradient-to-br from-[#04110D] to-[#0a3d26] p-4 text-white">
			<div class="flex items-center justify-between">
				<div>
					<div class="text-sm font-bold opacity-80">{session.merchant_name}</div>
					<div class="flex items-center gap-1.5 mt-1 text-xs opacity-70">
						<MapPin class="w-3 h-3" />
						{session.table_code}{session.area_name ? ` · ${session.area_name}` : ''}
					</div>
				</div>
				<div class="text-right">
					<div class="text-[10px] uppercase tracking-wider opacity-60">{isBn ? 'চলতি মোট' : 'Running total'}</div>
					<div class="text-xl font-black text-[#00EB79]">{formatPrice(runningTotal)}</div>
				</div>
			</div>
		</div>

		{#if session.status === 'bill_requested' || session.status === 'paid' || session.status === 'closed'}
			<!-- final bill -->
			<Card class="rounded-2xl border-emerald-200 dark:border-emerald-800">
				<CardContent class="p-4 space-y-3">
					<div class="flex items-center gap-2 text-emerald-600 font-bold text-sm">
						<Receipt class="w-4 h-4" /> {isBn ? 'বিল চাওয়া হয়েছে' : 'Bill requested'}
					</div>
					<div class="flex justify-between text-sm">
						<span class="text-slate-500">{isBn ? 'সর্বমোট' : 'Total'}</span>
						<span class="font-black text-lg">{formatPrice(runningTotal)}</span>
					</div>
					<div class="space-y-1.5 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="text-xs font-bold text-slate-600 dark:text-slate-300">{isBn ? 'বিল ভাগ করে দেখুন' : 'Split the bill (preview)'}</div>
						<div class="flex gap-1.5">
							{#each [{ v: 'single', en: 'One bill', bn: 'একজন দিবে' }, { v: 'equal', en: 'Split equally', bn: 'সমান ভাগ' }] as opt (opt.v)}
								<button type="button" onclick={() => (splitMode = opt.v as any)}
									class="rounded-lg border px-2.5 py-1 text-[11px] font-bold cursor-pointer {splitMode === opt.v ? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857]' : 'border-slate-200 dark:border-slate-700 text-slate-600'}">
									{isBn ? opt.bn : opt.en}
								</button>
							{/each}
						</div>
						{#if splitMode === 'equal'}
							<div class="flex items-center gap-2 pt-1">
								<span class="text-xs text-slate-500">{isBn ? 'কতজন?' : 'How many guests?'}</span>
								<input type="number" min="1" bind:value={splitGuests} class="w-14 h-7 rounded-lg border border-slate-200 dark:border-slate-700 bg-transparent px-2 text-xs text-center" />
								<span class="text-xs font-bold text-emerald-600 ml-auto">{formatPrice(splitPerGuest)} / {isBn ? 'জন' : 'guest'}</span>
							</div>
						{/if}
					</div>
				</CardContent>
			</Card>
		{:else if !auth.isLoggedIn}
			<a href={`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`}
				class="flex w-full h-11 items-center justify-center rounded-xl bg-[#04110D] text-white dark:bg-white dark:text-[#04110D] font-extrabold text-sm">
				{isBn ? 'অর্ডার করতে লগইন করুন' : 'Sign in to order'}
			</a>
		{/if}

		<!-- rounds -->
		<div class="space-y-2.5">
			{#each rounds as r (r.id)}
				{@const items = parseItems(r.items)}
				<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
					<CardContent class="p-3.5">
						<div class="flex items-center justify-between mb-2">
							<span class="text-xs font-bold text-slate-500">{isBn ? 'রাউন্ড' : 'Round'} #{r.round_number}</span>
							<span class="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded-full
								{r.status === 'served' ? 'bg-emerald-100 text-emerald-700' : r.status === 'preparing' ? 'bg-purple-100 text-purple-700' : r.status === 'locked' ? 'bg-slate-200 text-slate-600' : 'bg-amber-100 text-amber-700'}">
								{#if r.status === 'locked'}<Lock class="w-2.5 h-2.5" />{:else if r.status === 'preparing'}<ChefHat class="w-2.5 h-2.5" />{:else if r.status === 'served'}<CheckCircle2 class="w-2.5 h-2.5" />{/if}
								{isBn ? roundStatusLabel[r.status]?.bn : roundStatusLabel[r.status]?.en}
							</span>
						</div>
						<div class="space-y-0.5">
							{#each items as it}
								<div class="flex justify-between text-xs text-slate-600 dark:text-slate-300">
									<span>{it.qty}× {isBn && it.name_bn ? it.name_bn : it.name}</span>
									<span class="font-semibold">{formatPrice((it.qty || 1) * (it.unit_price || 0))}</span>
								</div>
							{/each}
						</div>
						<div class="flex justify-between mt-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-xs font-bold">
							<span class="text-slate-500">{isBn ? 'সাবটোটাল' : 'Subtotal'}</span>
							<span>{formatPrice(r.subtotal)}</span>
						</div>
					</CardContent>
				</Card>
			{/each}
			{#if rounds.length === 0}
				<p class="text-sm text-center text-slate-400 py-6">{isBn ? 'এখনও কোনো অর্ডার নেই — নিচ থেকে শুরু করুন' : 'No orders yet — start below'}</p>
			{/if}
		</div>

		{#if session.status === 'active' && auth.isLoggedIn}
			{#if showMenu}
				<Card class="rounded-2xl border-slate-200 dark:border-slate-800">
					<CardContent class="p-4">
						<div class="flex items-center justify-between mb-3">
							<span class="text-sm font-bold flex items-center gap-1.5"><UtensilsCrossed class="w-4 h-4 text-[#00B860]" />{isBn ? 'নতুন রাউন্ড যোগ করুন' : 'Add a new round'}</span>
							<button type="button" onclick={() => (showMenu = false)} class="text-xs text-slate-400 cursor-pointer">{isBn ? 'বন্ধ করুন' : 'Close'}</button>
						</div>
						<MenuPicker
							merchantId={session.merchant_id}
							{isBn}
							ctaLabel={isBn ? 'কিচেনে পাঠান' : 'Send to kitchen'}
							submitting={placingOrder}
							onsubmit={placeRound}
						/>
					</CardContent>
				</Card>
			{:else}
				<div class="fixed bottom-0 left-0 right-0 bg-white dark:bg-slate-950 border-t border-slate-200 dark:border-slate-800 p-3 flex gap-2 max-w-lg mx-auto">
					<Button onclick={() => (showMenu = true)} class="flex-1 h-11 rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-extrabold gap-1.5 cursor-pointer">
						<Plus class="w-4 h-4" /> {isBn ? 'আরও অর্ডার করুন' : 'Order more'}
					</Button>
					<Button variant="outline" disabled={doneLoading} onclick={requestBill} class="flex-1 h-11 rounded-xl font-extrabold gap-1.5 cursor-pointer">
						{#if doneLoading}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Receipt class="w-4 h-4" />{/if}
						{isBn ? 'শেষ — বিল দিন' : 'Done — Get Bill'}
					</Button>
				</div>
			{/if}
		{/if}
	{/if}
</div>
