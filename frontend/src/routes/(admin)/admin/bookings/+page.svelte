<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { RefreshCw, Search } from 'lucide-svelte';

	interface Booking {
		kind: 'food' | 'ride' | 'parcel';
		id: string;
		ref: string;
		status: string;
		amount: number; // paisa
		pickup: string;
		dropoff: string;
		created_at: string;
		customer_name: string;
		customer_phone: string;
		driver_id: string | null;
		driver_name: string;
		driver_phone: string;
	}
	interface BookingsResponse {
		items: Booking[];
		total: number;
		limit: number;
		offset: number;
		counts: { food: number; ride: number; parcel: number; unassigned: number };
	}

	const isBn = $derived(i18n.locale === 'bn');
	const PAGE = 30;

	let data = $state<BookingsResponse | null>(null);
	let loading = $state(true);
	let error = $state('');
	let type = $state<'all' | 'food' | 'ride' | 'parcel'>('all');
	let assigned = $state<'' | 'no' | 'yes'>('');
	let q = $state('');
	let offset = $state(0);
	let timer: ReturnType<typeof setInterval> | undefined;
	let debounce: ReturnType<typeof setTimeout> | undefined;

	const kindLabel = (k: string) =>
		k === 'food'
			? isBn ? 'খাবার/মার্ট' : 'Food/Mart'
			: k === 'ride'
				? isBn ? 'রাইড' : 'Ride'
				: isBn ? 'পার্সেল' : 'Parcel';
	const kindClass: Record<string, string> = {
		food: 'bg-orange-100 text-orange-700',
		ride: 'bg-blue-100 text-blue-700',
		parcel: 'bg-purple-100 text-purple-700'
	};
	const taka = (paisa: number) => '৳' + Math.round((paisa || 0) / 100).toLocaleString();
	const isOpen = (b: Booking) => !['delivered', 'completed', 'cancelled', 'refunded'].includes(b.status);
	const detailHref = (b: Booking) => (b.kind === 'food' ? `/admin/orders/${b.id}` : '/admin/dispatch');

	async function load(silent = false) {
		if (!silent) loading = true;
		error = '';
		try {
			const p = new URLSearchParams({ type, limit: String(PAGE), offset: String(offset) });
			if (assigned) p.set('assigned', assigned);
			if (q.trim()) p.set('q', q.trim());
			const res = await api.get<BookingsResponse>(`/admin/bookings?${p.toString()}`);
			if (res.success && res.data) data = res.data;
			else error = res.message || 'Failed to load';
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load';
		} finally {
			loading = false;
		}
	}

	function reset() {
		offset = 0;
		load();
	}
	function onSearch() {
		clearTimeout(debounce);
		debounce = setTimeout(reset, 350);
	}

	onMount(() => {
		load();
		timer = setInterval(() => load(true), 20000);
	});
	onDestroy(() => {
		clearInterval(timer);
		clearTimeout(debounce);
	});
</script>

<svelte:head><title>{isBn ? 'সব বুকিং' : 'All Bookings'} · Admin</title></svelte:head>

<div class="space-y-4 p-4 md:p-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-bold">{isBn ? 'সব বুকিং' : 'All Bookings'}</h1>
			<p class="text-sm text-muted-foreground">
				{isBn
					? 'খাবার/মার্ট অর্ডার, রাইড ও পার্সেল — এক জায়গায় (প্রতি ২০ সেকেন্ডে আপডেট)'
					: 'Food/Mart orders, rides and parcels in one place (auto-refreshes every 20s)'}
			</p>
		</div>
		<button class="inline-flex items-center gap-2 rounded-md border px-3 py-2 text-sm hover:bg-muted" onclick={() => load()}>
			<RefreshCw class="h-4 w-4 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</button>
	</div>

	{#if data}
		<div class="grid grid-cols-2 gap-3 md:grid-cols-4">
			<div class="rounded-lg border p-3"><div class="text-xs text-muted-foreground">{isBn ? 'খাবার/মার্ট (৩০ দিন)' : 'Food/Mart (30d)'}</div><div class="text-2xl font-bold">{data.counts.food}</div></div>
			<div class="rounded-lg border p-3"><div class="text-xs text-muted-foreground">{isBn ? 'রাইড (৩০ দিন)' : 'Rides (30d)'}</div><div class="text-2xl font-bold">{data.counts.ride}</div></div>
			<div class="rounded-lg border p-3"><div class="text-xs text-muted-foreground">{isBn ? 'পার্সেল (৩০ দিন)' : 'Parcels (30d)'}</div><div class="text-2xl font-bold">{data.counts.parcel}</div></div>
			<button
				class="rounded-lg border p-3 text-left {data.counts.unassigned > 0 ? 'border-red-300 bg-red-50' : ''}"
				onclick={() => { assigned = assigned === 'no' ? '' : 'no'; reset(); }}
			>
				<div class="text-xs text-muted-foreground">{isBn ? 'রাইডার ছাড়া (সক্রিয়)' : 'Awaiting a rider'}</div>
				<div class="text-2xl font-bold {data.counts.unassigned > 0 ? 'text-red-600' : ''}">{data.counts.unassigned}</div>
			</button>
		</div>
	{/if}

	<div class="flex flex-wrap items-center gap-2">
		{#each ['all', 'food', 'ride', 'parcel'] as k}
			<button
				class="rounded-full border px-3 py-1 text-sm {type === k ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'}"
				onclick={() => { type = k as typeof type; reset(); }}
			>
				{k === 'all' ? (isBn ? 'সব' : 'All') : kindLabel(k)}
			</button>
		{/each}
		<select class="rounded-md border bg-background px-2 py-1 text-sm" bind:value={assigned} onchange={reset}>
			<option value="">{isBn ? 'রাইডার: সব' : 'Rider: any'}</option>
			<option value="no">{isBn ? 'রাইডার অ্যাসাইন হয়নি' : 'Unassigned'}</option>
			<option value="yes">{isBn ? 'রাইডার অ্যাসাইন হয়েছে' : 'Assigned'}</option>
		</select>
		<div class="relative ml-auto">
			<Search class="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
			<input
				class="w-60 rounded-md border bg-background py-2 pl-8 pr-3 text-sm"
				placeholder={isBn ? 'রেফারেন্স / নাম / ফোন' : 'Reference / name / phone'}
				bind:value={q}
				oninput={onSearch}
			/>
		</div>
	</div>

	{#if error}
		<div class="rounded-md border border-red-300 bg-red-50 p-3 text-sm text-red-700">{error}</div>
	{/if}

	<div class="overflow-x-auto rounded-lg border">
		<table class="w-full text-sm">
			<thead class="bg-muted/50 text-left text-xs uppercase text-muted-foreground">
				<tr>
					<th class="p-3">{isBn ? 'ধরন' : 'Type'}</th>
					<th class="p-3">{isBn ? 'রেফারেন্স' : 'Ref'}</th>
					<th class="p-3">{isBn ? 'কাস্টমার' : 'Customer'}</th>
					<th class="p-3">{isBn ? 'পিকআপ → গন্তব্য' : 'Pickup → Drop'}</th>
					<th class="p-3">{isBn ? 'রাইডার' : 'Rider'}</th>
					<th class="p-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
					<th class="p-3 text-right">{isBn ? 'পরিমাণ' : 'Amount'}</th>
					<th class="p-3">{isBn ? 'সময়' : 'Time'}</th>
				</tr>
			</thead>
			<tbody>
				{#if loading && !data}
					<tr><td colspan="8" class="p-6 text-center text-muted-foreground">…</td></tr>
				{:else if !data || data.items.length === 0}
					<tr><td colspan="8" class="p-6 text-center text-muted-foreground">{isBn ? 'কোনো বুকিং নেই' : 'No bookings'}</td></tr>
				{:else}
					{#each data.items as b (b.kind + b.id)}
						<tr class="border-t hover:bg-muted/30">
							<td class="p-3"><span class="rounded px-2 py-0.5 text-xs font-medium {kindClass[b.kind]}">{kindLabel(b.kind)}</span></td>
							<td class="p-3 font-mono text-xs"><a class="text-primary hover:underline" href={detailHref(b)}>{b.ref}</a></td>
							<td class="p-3">{b.customer_name || '—'}<div class="text-xs text-muted-foreground">{b.customer_phone}</div></td>
							<td class="max-w-64 truncate p-3 text-xs" title="{b.pickup} → {b.dropoff}">{b.pickup || '—'} → {b.dropoff || '—'}</td>
							<td class="p-3">
								{#if b.driver_id}
									{b.driver_name || '—'}<div class="text-xs text-muted-foreground">{b.driver_phone}</div>
								{:else if isOpen(b)}
									<span class="font-medium text-red-600">{isBn ? 'অপেক্ষমাণ' : 'Waiting'}</span>
								{:else}—{/if}
							</td>
							<td class="p-3"><span class="rounded bg-muted px-2 py-0.5 text-xs">{b.status}</span></td>
							<td class="p-3 text-right font-medium">{taka(b.amount)}</td>
							<td class="p-3 text-xs text-muted-foreground">{new Date(b.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-GB')}</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>

	{#if data && data.total > PAGE}
		<div class="flex items-center justify-between text-sm">
			<span class="text-muted-foreground">{offset + 1}–{Math.min(offset + PAGE, data.total)} / {data.total}</span>
			<div class="flex gap-2">
				<button class="rounded-md border px-3 py-1 disabled:opacity-40" disabled={offset === 0} onclick={() => { offset = Math.max(0, offset - PAGE); load(); }}>{isBn ? 'আগের' : 'Prev'}</button>
				<button class="rounded-md border px-3 py-1 disabled:opacity-40" disabled={offset + PAGE >= data.total} onclick={() => { offset += PAGE; load(); }}>{isBn ? 'পরের' : 'Next'}</button>
			</div>
		</div>
	{/if}
</div>
