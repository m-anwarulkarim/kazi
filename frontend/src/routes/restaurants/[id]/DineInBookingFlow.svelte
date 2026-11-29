<!--
  Guest table booking: party size → day → a free time → (optional) seating wish or a
  specific table on the floor plan → confirm. Times come from the restaurant's real
  availability, so a shown slot is a slot that can actually be seated.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { toast } from 'svelte-sonner';
	import FloorPlan from '$lib/components/floorplan/FloorPlan.svelte';
	import { featureLabel, pickLang, type FloorArea, type Selection } from '$lib/components/floorplan/types';
	import { Minus, Plus, Loader2, CalendarCheck, MapPin, QrCode, Armchair, Sparkles } from 'lucide-svelte';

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
	const loginHref = $derived(`/auth/login?redirect=${encodeURIComponent(page.url.pathname + page.url.search)}`);

	let choose = $state(false);
	let floorAreas = $state<FloorArea[]>([]);
	let freeIds = $state<string[]>([]);
	let floorIdx = $state(0);
	let tableId = $state<string | null>(null);
	let floorLoading = $state(false);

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
	const chosenCode = $derived(floorAreas.flatMap((a) => a.tables).find((t) => t.id === tableId)?.code);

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
				if (tableId && !freeIds.includes(tableId)) tableId = null;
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
		tableId = null;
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
				table_ids: choose && tableId ? [tableId] : []
			});
			if (res.success && res.data) {
				booked = res.data;
				onbooked?.(res.data);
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
			<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3 space-y-3">
				<label class="flex items-center justify-between gap-2 cursor-pointer">
					<span class="text-sm font-bold flex items-center gap-1.5"><Armchair class="w-4 h-4 text-[#00B860]" />{isBn ? 'নিজে টেবিল বাছতে চাই' : 'I want to choose my table'}</span>
					<input type="checkbox" bind:checked={choose} class="w-4 h-4 accent-[#00B860]" />
				</label>
				{#if choose}
					{#if floorLoading && floorAreas.length === 0}
						<div class="h-40 rounded-xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
					{:else}
						{#if floorAreas.length > 1}
							<div class="flex gap-1 overflow-x-auto">
								{#each floorAreas as a, i (a.id)}
									<button type="button" onclick={() => (floorIdx = i)} class="shrink-0 rounded-lg px-2.5 py-1 text-xs font-bold cursor-pointer {floorIdx === i ? 'bg-[#04110D] text-white dark:bg-[#00EB79] dark:text-[#04110D]' : 'bg-slate-100 dark:bg-slate-900'}">
										{isBn && a.name_bn ? a.name_bn : a.name}
									</button>
								{/each}
							</div>
						{/if}
						{#if floorAreas[floorIdx]}
							<FloorPlan
								area={floorAreas[floorIdx]}
								mode="pick"
								{isBn}
								available={freeIds}
								selected={tableId ? [{ kind: 'table', id: tableId } as Selection] : []}
								ontableclick={(t) => (tableId = tableId === t.id ? null : t.id)}
								maxHeight="300px"
							/>
						{/if}
						<p class="text-[11px] text-slate-500">
							{tableId
								? isBn
									? `টেবিল ${chosenCode} বাছাই করা হয়েছে`
									: `Table ${chosenCode} selected`
								: isBn
									? 'সবুজ টেবিলগুলো আপনার জন্য খালি — একটায় ট্যাপ করুন। না বাছলে আমরাই সেরাটা দেব।'
									: "Green tables are free for you — tap one. Skip it and we'll pick the best one."}
						</p>
					{/if}
				{/if}
			</div>
		{/if}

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
