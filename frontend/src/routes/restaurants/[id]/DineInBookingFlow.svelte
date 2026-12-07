<!--
  Guest table booking: party size → day → a free time → (optional) seating wish or a
  specific table on the floor plan → confirm. Times come from the restaurant's real
  availability, so a shown slot is a slot that can actually be seated.
-->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { toast } from 'svelte-sonner';
	import CustomerFloorExplorer from '$lib/components/floorplan/CustomerFloorExplorer.svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { featureLabel, pickLang, type FloorArea } from '$lib/components/floorplan/types';
	import MenuPicker, { type CartItem } from '$lib/components/dinein/MenuPicker.svelte';
	import { Minus, Plus, Loader2, CalendarCheck, MapPin, QrCode, Armchair, Sparkles, UtensilsCrossed, Users, Copy, Check, Maximize2 } from 'lucide-svelte';

	interface Slot {
		time: string;
		label: string;
		available: boolean;
	}
	interface Availability {
		enabled: boolean;
		reason?: string;
		date: string;
		timezone: string;
		max_party_size: number;
		max_advance_days: number;
		allow_table_choice: boolean;
		has_floor_plan: boolean;
		areas: { id: string; name: string; name_bn: string }[];
		features: string[];
		slots: Slot[];
		duration_min: number;
	}
	interface Booked {
		id: string;
		qr_token: string;
		status: string;
		table_code?: string;
		reservation_time?: string;
	}

	let {
		merchantId,
		isBn = false,
		onbooked
	}: { merchantId: string; isBn?: boolean; onbooked?: (b: Booked) => void } = $props();

	let party = $state(2);
	let date = $state(localISO(new Date()));
	let pref = $state('');
	let areaId = $state('');
	let avail = $state<Availability | null>(null);
	let loading = $state(false);
	let slot = $state<string | null>(null);
	let guestName = $state('');
	let guestPhone = $state('');
	let notes = $state('');
	let specialRequests = $state('');
	let billSplit = $state('single');
	let submitting = $state(false);
	let alternatives = $state<Slot[]>([]);
	let booked = $state<Booked | null>(null);
	let alreadyBooked = $state(false);

	// post-booking: optional advance pre-order + group order
	let postPanel = $state<'none' | 'preorder' | 'group'>('none');
	let preorderSaved = $state<number | null>(null);
	let preorderSubmitting = $state(false);
	let groupLink = $state<string | null>(null);
	let groupCreating = $state(false);
	let linkCopied = $state(false);
	const loginHref = $derived(`/auth/login?redirect=${encodeURIComponent(page.url.pathname + page.url.search)}`);

	let choose = $state(false);
	let multiTable = $state(false);
	let floorAreas = $state<FloorArea[]>([]);
	let freeIds = $state<string[]>([]);
	let floorIdx = $state(0);
	let tableIds = $state<string[]>([]);
	let floorLoading = $state(false);
	let showFullscreenFloor = $state(false);

	onMount(() => {
		const sp = page.url.searchParams;
		const p = Number(sp.get('party'));
		if (Number.isFinite(p) && p >= 1) party = Math.min(20, p);
		const d = sp.get('date');
		if (d) date = d;
		const tm = sp.get('time');
		if (tm) slot = tm;
		const tbls = sp.get('tableIds') || sp.get('tableId');
		if (tbls) {
			tableIds = tbls.split(',').filter(Boolean);
			if (tableIds.length > 1) multiTable = true;
			choose = true;
		}
		if (auth.user) {
			if (!guestName) guestName = auth.user.full_name || '';
			if (!guestPhone) guestPhone = auth.user.phone || '';
		}
	});

	function localISO(d: Date): string {
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
	}
	const days = $derived.by(() => {
		const out: { iso: string; top: string; sub: string }[] = [];
		const base = new Date();
		for (let i = 0; i < 7; i++) {
			const d = new Date(base.getFullYear(), base.getMonth(), base.getDate() + i, 12);
			const loc = isBn ? 'bn-BD' : 'en-GB';
			out.push({
				iso: localISO(d),
				top: i === 0 ? (isBn ? 'আজ' : 'Today') : i === 1 ? (isBn ? 'কাল' : 'Tomorrow') : d.toLocaleDateString(loc, { weekday: 'short' }),
				sub: d.toLocaleDateString(loc, { day: 'numeric', month: 'short' })
			});
		}
		return out;
	});
	const maxDate = $derived(localISO(new Date(Date.now() + (avail?.max_advance_days ?? 30) * 86400000)));
	const groups = $derived.by(() => {
		const g: { key: string; en: string; bn: string; slots: Slot[] }[] = [
			{ key: 'm', en: 'Morning', bn: 'সকাল', slots: [] },
			{ key: 'a', en: 'Afternoon', bn: 'দুপুর', slots: [] },
			{ key: 'e', en: 'Evening', bn: 'সন্ধ্যা ও রাত', slots: [] }
		];
		for (const s of avail?.slots ?? []) {
			const h = Number(s.label.slice(0, 2));
			(h < 12 ? g[0] : h < 17 ? g[1] : g[2]).slots.push(s);
		}
		return g.filter((x) => x.slots.length);
	});
	const anyFree = $derived((avail?.slots ?? []).some((s) => s.available));
	const floorMapHref = $derived.by(() => {
		const p = new URLSearchParams({ date, party: String(party) });
		if (slot) p.set('time', slot);
		if (tableIds.length) p.set('tableIds', tableIds.join(','));
		return `/restaurants/${merchantId}/floor-map?${p.toString()}`;
	});

	function msg(e: unknown): string {
		if (e instanceof ApiError) return pickLang(e.message, isBn);
		return isBn ? 'কিছু একটা সমস্যা হয়েছে' : 'Something went wrong';
	}

	let reqSeq = 0;
	async function loadAvailability() {
		const seq = ++reqSeq;
		loading = true;
		try {
			const q = new URLSearchParams({ date, party: String(party) });
			if (pref) q.set('pref', pref);
			if (areaId) q.set('area', areaId);
			const res = await api.get<Availability>(`/dine-in/merchants/${merchantId}/availability?${q}`);
			if (seq !== reqSeq || !res.success || !res.data) return;
			avail = res.data;
			if (slot && !res.data.slots.some((s) => s.time === slot && s.available)) slot = null;
		} catch (e) {
			if (seq === reqSeq) toast.error(msg(e));
		} finally {
			if (seq === reqSeq) loading = false;
		}
	}

	async function loadFloor() {
		if (!slot) return;
		floorLoading = true;
		try {
			const q = new URLSearchParams({ time: slot, party: String(party) });
			const res = await api.get<{ areas: FloorArea[]; available_table_ids: string[] }>(`/dine-in/merchants/${merchantId}/floor?${q}`);
			if (res.success && res.data) {
				floorAreas = res.data.areas || [];
				freeIds = res.data.available_table_ids || [];
				tableIds = tableIds.filter((id) => freeIds.includes(id));
				const firstFree = floorAreas.findIndex((a) => a.tables.some((t) => freeIds.includes(t.id)));
				floorIdx = Math.max(0, firstFree);
			}
		} catch (e) {
			toast.error(msg(e));
			choose = false;
		} finally {
			floorLoading = false;
		}
	}

	// refetch when the inputs that change availability move
	$effect(() => {
		void date;
		void party;
		void pref;
		void areaId;
		const t = setTimeout(loadAvailability, 180);
		return () => clearTimeout(t);
	});
	$effect(() => {
		if (choose && slot) {
			void party;
			loadFloor();
		}
	});

	function pickSlot(s: Slot) {
		if (!s.available) return;
		slot = s.time;
		alternatives = [];
		tableIds = [];
	}

	function fmtSlot(iso: string): string {
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-GB', {
			weekday: 'short',
			day: 'numeric',
			month: 'short',
			hour: '2-digit',
			minute: '2-digit',
			timeZone: avail?.timezone
		});
	}

	async function submit(e?: SubmitEvent) {
		e?.preventDefault();
		if (!auth.isLoggedIn) {
			toast.error(isBn ? 'টেবিল বুক করতে লগইন করুন' : 'Please sign in to reserve a table');
			return;
		}
		if (!slot) {
			toast.error(isBn ? 'একটা সময় বাছুন' : 'Pick a time');
			return;
		}
		submitting = true;
		alternatives = [];
		alreadyBooked = false;
		try {
			const res = await api.post<Booked>('/dine-in/reservations', {
				merchant_id: merchantId,
				booking_type: 'dine_in',
				party_size: party,
				reservation_time: slot,
				guest_name: guestName.trim(),
				guest_phone: guestPhone.trim(),
				notes: notes.trim(),
				special_requests: specialRequests.trim(),
				bill_split_mode: billSplit,
				seating_preference: pref,
				area_id: areaId,
				table_ids: choose ? tableIds : []
			});
			if (res.success && res.data) {
				booked = res.data;
				onbooked?.(res.data);
				goto(`/dine-in/track/${res.data.id}`);
			}
		} catch (err) {
			if (err instanceof ApiError && (err.code === 'no_table' || err.code === 'slot_full')) {
				alternatives = ((err.extra?.alternatives as Slot[]) || []).filter((s) => s.available);
				toast.error(isBn ? 'এই সময়টা এইমাত্র ভরে গেছে' : 'That time was just taken');
				slot = null;
				loadAvailability();
			} else if (err instanceof ApiError && err.code === 'already_booked') {
				alreadyBooked = true;
			} else toast.error(msg(err));
		} finally {
			submitting = false;
		}
	}

	onMount(() => {
		if (auth.user) {
			guestName = auth.user.full_name || '';
			guestPhone = auth.user.phone || '';
		}
	});

	async function submitPreorder(items: CartItem[], subtotal: number) {
		if (!booked) return;
		preorderSubmitting = true;
		try {
			const res = await api.post(`/dine-in/reservations/${booked.id}/preorder`, {
				items,
				special_requests: specialRequests.trim()
			});
			if (res.success) {
				preorderSaved = subtotal;
				postPanel = 'none';
				toast.success(isBn ? 'প্রি-অর্ডার যোগ হয়েছে!' : 'Pre-order added to your booking!');
			} else {
				toast.error(res.error || msg(null));
			}
		} catch (e) {
			toast.error(msg(e));
		} finally {
			preorderSubmitting = false;
		}
	}

	async function createGroupOrder() {
		if (!booked) return;
		groupCreating = true;
		try {
			const res = await api.post<{ share_link: string }>('/dine-in/group-order', { reservation_id: booked.id });
			if (res.success && res.data) {
				groupLink = `${window.location.origin}${res.data.share_link}`;
				postPanel = 'none';
			} else {
				toast.error(res.error || msg(null));
			}
		} catch (e) {
			toast.error(msg(e));
		} finally {
			groupCreating = false;
		}
	}

	async function copyGroupLink() {
		if (!groupLink) return;
		await navigator.clipboard?.writeText(groupLink);
		linkCopied = true;
		setTimeout(() => (linkCopied = false), 2000);
	}

	const pill =
		'rounded-xl border text-sm font-bold transition-colors cursor-pointer disabled:cursor-not-allowed';
</script>

{#if booked}
	<div class="text-center space-y-4 py-2">
		<div class="mx-auto w-14 h-14 rounded-full bg-emerald-100 dark:bg-emerald-950/50 flex items-center justify-center">
			<CalendarCheck class="w-7 h-7 text-emerald-600" />
		</div>
		<div>
			<div class="text-lg font-extrabold text-slate-900 dark:text-white">
				{booked.status === 'confirmed' ? (isBn ? 'টেবিল কনফার্ম!' : 'Table confirmed!') : isBn ? 'অনুরোধ পাঠানো হয়েছে' : 'Request sent'}
			</div>
			<p class="text-sm text-slate-500 mt-1">
				{booked.status === 'confirmed'
					? isBn
						? 'আপনার জন্য টেবিল রাখা হয়েছে।'
						: 'Your table is held for you.'
					: isBn
						? 'রেস্টুরেন্ট কনফার্ম করলেই জানিয়ে দেব।'
						: "We'll let you know as soon as the restaurant confirms."}
			</p>
		</div>
		<div class="rounded-2xl bg-slate-50 dark:bg-slate-900 p-4 text-sm space-y-1.5 text-left">
			{#if booked.reservation_time}<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'সময়' : 'When'}</span><span class="font-bold">{fmtSlot(booked.reservation_time)}</span></div>{/if}
			<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'অতিথি' : 'Guests'}</span><span class="font-bold">{party}</span></div>
			{#if booked.table_code}<div class="flex justify-between"><span class="text-slate-500">{isBn ? 'টেবিল' : 'Table'}</span><span class="font-bold font-mono">{booked.table_code}</span></div>{/if}
			<div class="flex justify-between items-center"><span class="text-slate-500">{isBn ? 'পাস কোড' : 'Pass code'}</span><span class="font-mono font-black flex items-center gap-1"><QrCode class="w-4 h-4" />{booked.qr_token}</span></div>
		</div>
		<p class="text-[11px] text-slate-500">{isBn ? 'পৌঁছে এই কোডটা দেখান। "আমার রিজার্ভেশন" থেকে বাতিল করা যাবে।' : 'Show this code when you arrive. You can cancel from "My reservations".'}</p>
		<div>
			<a
				href="/dine-in"
				class="inline-flex items-center justify-center gap-1.5 rounded-xl bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] px-4 py-2 text-xs font-extrabold transition-colors"
			>
				{isBn ? 'আমার সব বুকিং দেখুন' : 'View My Reservations'}
			</a>
		</div>

		<!-- optional: advance food pre-order -->
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 text-left space-y-3">
			{#if preorderSaved !== null}
				<div class="flex items-center gap-2 text-sm font-bold text-emerald-600">
					<Check class="w-4 h-4" />
					{isBn ? `প্রি-অর্ডার যোগ হয়েছে — ${formatPrice(preorderSaved)}` : `Pre-order added — ${formatPrice(preorderSaved)}`}
				</div>
			{:else if postPanel === 'preorder'}
				<div class="flex items-center justify-between">
					<span class="text-sm font-bold flex items-center gap-1.5"><UtensilsCrossed class="w-4 h-4 text-[#00B860]" />{isBn ? 'খাবার প্রি-অর্ডার করুন' : 'Pre-order your food'}</span>
					<button type="button" onclick={() => (postPanel = 'none')} class="text-xs text-slate-400 cursor-pointer">{isBn ? 'বন্ধ করুন' : 'Close'}</button>
				</div>
				<MenuPicker
					merchantId={merchantId}
					{isBn}
					ctaLabel={isBn ? 'বুকিংয়ে যোগ করুন' : 'Add to booking'}
					submitting={preorderSubmitting}
					onsubmit={submitPreorder}
					onskip={() => (postPanel = 'none')}
				/>
			{:else}
				<button type="button" onclick={() => (postPanel = 'preorder')}
					class="flex w-full items-center justify-between gap-2 rounded-xl border border-dashed border-slate-300 dark:border-slate-700 p-3 text-left cursor-pointer hover:border-[#00B860]">
					<span class="text-sm font-bold flex items-center gap-1.5 text-slate-700 dark:text-slate-200"><UtensilsCrossed class="w-4 h-4 text-[#00B860]" />{isBn ? 'এখনই খাবার প্রি-অর্ডার করুন (ঐচ্ছিক)' : 'Pre-order your food now (optional)'}</span>
					<Plus class="w-4 h-4 text-slate-400" />
				</button>
			{/if}
		</div>

		<!-- optional: group order for multi-guest bookings -->
		{#if party > 1}
			<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 text-left space-y-3">
				{#if groupLink}
					<div class="space-y-2">
						<span class="text-sm font-bold flex items-center gap-1.5"><Users class="w-4 h-4 text-purple-500" />{isBn ? 'গ্রুপ অর্ডার তৈরি হয়েছে' : 'Group order created'}</span>
						<p class="text-[11px] text-slate-500">{isBn ? 'এই লিংক আপনার সঙ্গীদের পাঠান — যে যার খাবার নিজে বাছবে' : 'Share this link with your group — each person picks their own items'}</p>
						<div class="flex items-center gap-2">
							<input readonly value={groupLink} class="flex-1 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 px-3 text-xs font-mono" />
							<button type="button" onclick={copyGroupLink} class="h-9 px-3 rounded-xl bg-[#04110D] text-white dark:bg-white dark:text-[#04110D] text-xs font-bold flex items-center gap-1 cursor-pointer">
								{#if linkCopied}<Check class="w-3.5 h-3.5" />{:else}<Copy class="w-3.5 h-3.5" />{/if}
								{linkCopied ? (isBn ? 'কপি হয়েছে' : 'Copied') : (isBn ? 'কপি' : 'Copy')}
							</button>
						</div>
					</div>
				{:else}
					<button type="button" onclick={createGroupOrder} disabled={groupCreating}
						class="flex w-full items-center justify-between gap-2 rounded-xl border border-dashed border-slate-300 dark:border-slate-700 p-3 text-left cursor-pointer hover:border-purple-400 disabled:opacity-60">
						<span class="text-sm font-bold flex items-center gap-1.5 text-slate-700 dark:text-slate-200"><Users class="w-4 h-4 text-purple-500" />{isBn ? 'গ্রুপ অর্ডার শুরু করুন (ঐচ্ছিক)' : 'Start a group order (optional)'}</span>
						{#if groupCreating}<Loader2 class="w-4 h-4 animate-spin text-slate-400" />{:else}<Plus class="w-4 h-4 text-slate-400" />{/if}
					</button>
				{/if}
			</div>
		{/if}
	</div>
{:else}
	<form onsubmit={submit} class="space-y-5">
		<!-- party -->
		<div class="flex items-center justify-between gap-3">
			<Label class="text-sm font-bold">{isBn ? 'কতজন?' : 'How many guests?'}</Label>
			<div class="flex items-center gap-2">
				<button type="button" class="{pill} w-9 h-9 flex items-center justify-center border-slate-200 dark:border-slate-700" disabled={party <= 1} onclick={() => (party = Math.max(1, party - 1))} aria-label={isBn ? 'কমান' : 'Fewer'}>
					<Minus class="w-4 h-4" />
				</button>
				<span class="w-8 text-center text-lg font-black tabular-nums">{party}</span>
				<button type="button" class="{pill} w-9 h-9 flex items-center justify-center border-slate-200 dark:border-slate-700" disabled={party >= (avail?.max_party_size ?? 20)} onclick={() => (party = party + 1)} aria-label={isBn ? 'বাড়ান' : 'More'}>
					<Plus class="w-4 h-4" />
				</button>
			</div>
		</div>

		<!-- day -->
		<div class="space-y-2">
			<Label class="text-sm font-bold">{isBn ? 'কোন দিন?' : 'Which day?'}</Label>
			<div class="flex gap-1.5 overflow-x-auto pb-1">
				{#each days as d (d.iso)}
					<button
						type="button"
						onclick={() => (date = d.iso)}
						class="{pill} shrink-0 px-3 py-1.5 leading-tight text-center {date === d.iso
							? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857] dark:text-[#00EB79]'
							: 'border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200'}"
					>
						<span class="block text-xs">{d.top}</span>
						<span class="block text-[11px] font-semibold opacity-70">{d.sub}</span>
					</button>
				{/each}
				<input type="date" bind:value={date} min={days[0].iso} max={maxDate} class="shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 bg-transparent px-2 text-xs font-bold" aria-label={isBn ? 'অন্য তারিখ' : 'Another date'} />
			</div>
		</div>

		<!-- wishes -->
		{#if avail && (avail.features.length || avail.areas.length > 1)}
			<div class="space-y-2">
				<Label class="text-sm font-bold">{isBn ? 'কোথায় বসতে চান? (ঐচ্ছিক)' : 'Seating wish (optional)'}</Label>
				<div class="flex flex-wrap gap-1.5">
					{#if avail.areas.length > 1}
						<select bind:value={areaId} class="rounded-xl border border-slate-200 dark:border-slate-700 bg-transparent px-2 py-1.5 text-xs font-bold" aria-label={isBn ? 'এলাকা' : 'Area'}>
							<option value="">{isBn ? 'যেকোনো এলাকা' : 'Any area'}</option>
							{#each avail.areas as a (a.id)}<option value={a.id}>{isBn && a.name_bn ? a.name_bn : a.name}</option>{/each}
						</select>
					{/if}
					{#each ['', ...avail.features] as f (f)}
						<button
							type="button"
							onclick={() => (pref = f)}
							class="rounded-full border px-3 py-1 text-xs font-bold cursor-pointer {pref === f
								? 'border-indigo-400 bg-indigo-50 dark:bg-indigo-950/40 text-indigo-700 dark:text-indigo-300'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}">{f ? featureLabel(f, isBn) : isBn ? 'যেকোনো' : 'No preference'}</button
						>
					{/each}
				</div>
			</div>
		{/if}

		<!-- times -->
		<div class="space-y-2">
			<div class="flex items-center justify-between">
				<Label class="text-sm font-bold">{isBn ? 'কখন?' : 'What time?'}</Label>
				{#if loading}<Loader2 class="w-4 h-4 animate-spin text-slate-400" />{/if}
			</div>
			{#if avail && !avail.enabled}
				<p class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3 text-sm text-slate-600">{isBn ? 'এই রেস্টুরেন্ট এখন অনলাইনে টেবিল বুকিং নিচ্ছে না।' : 'This restaurant is not taking online table bookings right now.'}</p>
			{:else if avail?.reason === 'party_too_large'}
				<p class="rounded-xl bg-amber-50 dark:bg-amber-950/30 p-3 text-sm text-amber-800 dark:text-amber-300">
					{isBn ? `${avail.max_party_size} জনের বেশি হলে রেস্টুরেন্টে সরাসরি ফোন করুন।` : `For more than ${avail.max_party_size} guests, please call the restaurant.`}
				</p>
			{:else if avail?.reason === 'date_out_of_range'}
				<p class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3 text-sm text-slate-600">{isBn ? 'এই তারিখে বুকিং নেওয়া হচ্ছে না।' : 'Bookings are not open for this date.'}</p>
			{:else if avail && avail.slots.length === 0}
				<p class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3 text-sm text-slate-600">{isBn ? 'এই দিনে আর কোনো সময় খালি নেই — অন্য দিন দেখুন।' : 'No more times this day — try another day.'}</p>
			{:else if avail && !anyFree}
				<p class="rounded-xl bg-rose-50 dark:bg-rose-950/30 p-3 text-sm text-rose-700 dark:text-rose-300">{isBn ? 'এই দিন পুরো বুকড — অন্য দিন বা কম অতিথি দিয়ে দেখুন।' : 'Fully booked this day — try another day or a smaller party.'}</p>
			{/if}
			{#each groups as g (g.key)}
				<div class="space-y-1.5">
					<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">{isBn ? g.bn : g.en}</div>
					<div class="grid grid-cols-4 sm:grid-cols-5 gap-1.5">
						{#each g.slots as s (s.time)}
							<button
								type="button"
								disabled={!s.available}
								onclick={() => pickSlot(s)}
								class="{pill} py-2 tabular-nums {slot === s.time
									? 'border-[#00B860] bg-[#00EB79] text-[#04110D]'
									: s.available
										? 'border-slate-200 dark:border-slate-700 text-slate-800 dark:text-slate-100 hover:border-[#00B860]'
										: 'border-transparent bg-slate-100 dark:bg-slate-900 text-slate-400 line-through'}">{s.label}</button
							>
						{/each}
					</div>
				</div>
			{/each}
			{#if alternatives.length}
				<div class="rounded-xl bg-amber-50 dark:bg-amber-950/30 p-3 space-y-2">
					<div class="text-xs font-bold text-amber-800 dark:text-amber-300">{isBn ? 'কাছাকাছি খালি সময়:' : 'Nearby free times:'}</div>
					<div class="flex gap-1.5">
						{#each alternatives as a (a.time)}
							<button type="button" class="{pill} px-3 py-1.5 border-amber-300 bg-white dark:bg-slate-900" onclick={() => pickSlot(a)}>{a.label}</button>
						{/each}
					</div>
				</div>
			{/if}
		</div>

		<!-- pick a table -->
		{#if slot && avail?.allow_table_choice && avail.has_floor_plan}
			<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3.5 space-y-3 bg-slate-50/50 dark:bg-slate-900/40">
				<div class="flex items-center justify-between gap-2">
					<label class="flex items-center gap-2 cursor-pointer select-none">
						<input type="checkbox" bind:checked={choose} class="w-4 h-4 accent-[#00B860] rounded-sm cursor-pointer" />
						<span class="text-sm font-extrabold flex items-center gap-1.5 text-slate-800 dark:text-slate-100">
							<Armchair class="w-4 h-4 text-[#00B860]" />
							{isBn ? 'ম্যাপ থেকে নিজের পছন্দের টেবিল বাছুন' : 'Choose your table on floor map'}
						</span>
					</label>
					<button
						type="button"
						onclick={() => {
							choose = true;
							showFullscreenFloor = true;
						}}
						class="inline-flex items-center gap-1 rounded-xl px-2.5 py-1 text-xs font-bold border border-emerald-200 dark:border-emerald-800 bg-white dark:bg-slate-900 text-emerald-700 dark:text-[#00EB79] hover:bg-emerald-50 dark:hover:bg-slate-800 transition-colors cursor-pointer"
					>
						<Maximize2 class="w-3.5 h-3.5" />
						{isBn ? 'ফুল ম্যাপ' : 'Full Map'}
					</button>
				</div>

				{#if choose}
					<label class="flex items-center gap-2 cursor-pointer select-none text-xs font-bold text-slate-600 dark:text-slate-300">
						<input type="checkbox" bind:checked={multiTable} onchange={() => (tableIds = multiTable ? tableIds : tableIds.slice(0, 1))} class="w-3.5 h-3.5 accent-indigo-500 rounded-sm cursor-pointer" />
						{isBn ? 'বড় পার্টি? একাধিক টেবিল একসাথে বুক করুন' : 'Big party? Combine multiple tables'}
					</label>
					{#if floorLoading && floorAreas.length === 0}
						<div class="h-44 rounded-2xl bg-slate-100 dark:bg-slate-900 animate-pulse flex items-center justify-center">
							<Loader2 class="w-6 h-6 animate-spin text-[#00B860]" />
						</div>
					{:else if floorAreas.length > 0}
						<div class="rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800 shadow-xs">
							<CustomerFloorExplorer
								areas={floorAreas}
								{freeIds}
								selectedTableIds={tableIds}
								multiSelect={multiTable}
								{isBn}
								standaloneHref={floorMapHref}
								onselect={(ids) => (tableIds = ids)}
							/>
						</div>
					{/if}
				{/if}
			</div>
		{/if}

		<!-- Fullscreen Interactive Floor Modal -->
		<Dialog.Root open={showFullscreenFloor} onOpenChange={(o) => (showFullscreenFloor = o)}>
			<Dialog.Content showCloseButton={false} class="max-w-5xl w-[96vw] h-[90vh] p-2 sm:p-4 rounded-3xl overflow-hidden flex flex-col bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800">
				{#if floorAreas.length > 0}
					<CustomerFloorExplorer
						areas={floorAreas}
						{freeIds}
						selectedTableIds={tableIds}
						multiSelect={multiTable}
						{isBn}
						standaloneHref={floorMapHref}
						showClose={true}
						onselect={(ids) => (tableIds = ids)}
						onconfirm={(ids) => {
							tableIds = ids;
							showFullscreenFloor = false;
						}}
						onclose={() => (showFullscreenFloor = false)}
					/>
				{:else}
					<div class="flex-1 flex flex-col items-center justify-center gap-3">
						<Loader2 class="w-8 h-8 animate-spin text-[#00B860]" />
						<p class="text-xs font-bold text-slate-500">{isBn ? 'ফ্লোর ম্যাপ লোড হচ্ছে...' : 'Loading floor map...'}</p>
					</div>
				{/if}
			</Dialog.Content>
		</Dialog.Root>

		<!-- guest -->
		<div class="grid grid-cols-2 gap-3">
			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'নাম' : 'Name'}</Label>
				<Input bind:value={guestName} required class="h-9 rounded-xl text-sm" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">{isBn ? 'ফোন' : 'Phone'}</Label>
				<Input bind:value={guestPhone} required class="h-9 rounded-xl text-sm" />
			</div>
		</div>
		<div class="space-y-1">
			<Label class="text-xs font-bold">{isBn ? 'নোট (ঐচ্ছিক)' : 'Note (optional)'}</Label>
			<Input bind:value={notes} maxlength={300} placeholder={isBn ? 'রেস্টুরেন্টের জন্য মেসেজ...' : 'Message for the restaurant...'} class="h-9 rounded-xl text-sm" />
		</div>
		<div class="space-y-1">
			<Label class="text-xs font-bold">{isBn ? 'বিশেষ অনুরোধ (ঐচ্ছিক)' : 'Special requests (optional)'}</Label>
			<Input bind:value={specialRequests} maxlength={300} placeholder={isBn ? 'জন্মদিন কেক, শিশুর চেয়ার, অ্যালার্জি...' : 'Birthday cake, high chair, allergies...'} class="h-9 rounded-xl text-sm" />
		</div>
		{#if party > 1}
			<div class="space-y-1.5">
				<Label class="text-xs font-bold">{isBn ? 'বিল কিভাবে ভাগ হবে?' : 'How to split the bill?'}</Label>
				<div class="flex flex-wrap gap-1.5">
					{#each [
						{ val: 'single', en: 'One bill', bn: 'একটাই বিল' },
						{ val: 'equal', en: 'Split equally', bn: 'সমান ভাগ' },
						{ val: 'per_item', en: 'Per item', bn: 'আইটেম অনুযায়ী' }
					] as opt (opt.val)}
						<button
							type="button"
							onclick={() => (billSplit = opt.val)}
							class="rounded-xl border px-3 py-1.5 text-xs font-bold cursor-pointer transition-colors {billSplit === opt.val
								? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857] dark:text-[#00EB79]'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
						>{isBn ? opt.bn : opt.en}</button>
					{/each}
				</div>
			</div>
		{/if}

		{#if alreadyBooked}
			<div class="rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-900 p-3 text-sm text-amber-800 dark:text-amber-300">
				{isBn ? 'ওই সময়ের কাছাকাছি এখানে আপনার একটি বুকিং আগেই আছে।' : 'You already have a table here around that time.'}
				<a href="/dine-in" class="font-bold underline">{isBn ? 'আমার রিজার্ভেশন দেখুন' : 'See my reservations'}</a>
			</div>
		{/if}
		{#if !auth.isLoggedIn}
			<a href={loginHref} class="flex w-full h-11 items-center justify-center rounded-xl bg-[#04110D] text-white dark:bg-white dark:text-[#04110D] font-extrabold text-sm">
				{isBn ? 'টেবিল বুক করতে লগইন করুন' : 'Sign in to book this table'}
			</a>
		{:else}
		<Button type="submit" disabled={submitting || !slot} class="w-full h-11 rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-extrabold gap-2 cursor-pointer">
			{#if submitting}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Sparkles class="w-4 h-4" />{/if}
			{#if slot}
				{isBn ? `${fmtSlot(slot)} — ${party} জনের টেবিল বুক করুন` : `Book for ${party} · ${fmtSlot(slot)}`}
			{:else}
				{isBn ? 'একটা সময় বাছুন' : 'Pick a time'}
			{/if}
		</Button>
		{/if}
		{#if avail?.has_floor_plan}
			<p class="text-[11px] text-center text-slate-400 flex items-center justify-center gap-1">
				<MapPin class="w-3 h-3" />{isBn ? `টেবিল প্রায় ${avail.duration_min} মিনিটের জন্য রাখা হবে` : `Your table is held for about ${avail.duration_min} minutes`}
			</p>
		{/if}
	</form>
{/if}
