<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import ConfirmDialog from '../dispatch/_components/ConfirmDialog.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import ArchiveAction, { type ArchiveEntity } from '$lib/components/admin/ArchiveAction.svelte';
	import { Archive, Search, Loader2, ShoppingBag, Car, Package, Store, Bike, Utensils, Sparkles } from 'lucide-svelte';

	interface Row {
		id: string;
		ref: string;
		title: string;
		subtitle: string;
		status: string;
		archived_at: string;
		archived_by: string;
		reason: string;
	}
	interface ArchiveResponse {
		type: ArchiveEntity;
		items: Row[];
		total: number;
		counts: Record<string, number>;
	}

	const bn = $derived(i18n.isBangla);
	const PAGE = 25;

	const tabs = $derived([
		{ id: 'order' as ArchiveEntity, label: t('admin_nav_orders'), icon: ShoppingBag },
		{ id: 'ride' as ArchiveEntity, label: t('rides'), icon: Car },
		{ id: 'parcel' as ArchiveEntity, label: t('parcels_38'), icon: Package },
		{ id: 'service' as ArchiveEntity, label: bn ? 'সার্ভিস বুকিং' : 'Services', icon: Sparkles },
		{ id: 'product' as ArchiveEntity, label: bn ? 'প্রোডাক্ট' : 'Products', icon: Utensils },
		{ id: 'merchant_application' as ArchiveEntity, label: t('merchant_applications'), icon: Store },
		{ id: 'rider_application' as ArchiveEntity, label: t('rider_applications'), icon: Bike }
	]);

	let type = $state<ArchiveEntity>('order');
	let q = $state('');
	let offset = $state(0);
	let rows = $state<Row[]>([]);
	let total = $state(0);
	let counts = $state<Record<string, number>>({});
	let loading = $state(true);
	let failed = $state(false);
	let reqId = 0;
	let timer: ReturnType<typeof setTimeout> | null = null;

	async function load() {
		const id = ++reqId;
		loading = true;
		failed = false;
		try {
			const params = new URLSearchParams({ type, limit: String(PAGE), offset: String(offset) });
			if (q.trim()) params.set('q', q.trim());
			const res = await api.get<ArchiveResponse>(`/admin/archive?${params}`);
			if (id !== reqId) return;
			rows = res.data?.items ?? [];
			total = res.data?.total ?? 0;
			counts = res.data?.counts ?? {};
		} catch {
			if (id === reqId) failed = true;
		} finally {
			if (id === reqId) loading = false;
		}
	}

	function pick(t: ArchiveEntity) {
		type = t;
		offset = 0;
		void load();
	}

	function onSearch() {
		if (timer) clearTimeout(timer);
		timer = setTimeout(() => {
			offset = 0;
			void load();
		}, 300);
	}

	function when(iso: string) {
		return new Date(iso).toLocaleString(bn ? 'bn-BD' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short' });
	}

	// Permanent delete: super admin only; the server refuses records with money or review history.
	const canErase = $derived(auth.user?.role === 'super_admin');
	let erasing = $state<Row | null>(null);
	let eraseBusy = $state(false);

	async function erase() {
		const row = erasing;
		if (!row || eraseBusy) return;
		eraseBusy = true;
		try {
			await api.delete('/admin/archive', { entity_type: type, id: row.id });
			toast.success(bn ? `${row.ref} স্থায়ীভাবে মুছে ফেলা হয়েছে` : `${row.ref} deleted for good`);
			erasing = null;
			await load();
		} catch (err) {
			const code = err instanceof ApiError ? err.code : undefined;
			toast.error(
				code === 'delete_blocked'
					? bn ? 'এতে পেমেন্ট, হিসাব বা রিভিউয়ের ইতিহাস আছে, তাই স্থায়ীভাবে মুছা যায় না। এটি আর্কাইভেই থাকবে।' : 'It has payment, accounting or review history, so it cannot be erased. It stays in the archive.'
					: code === 'super_admin_only'
						? bn ? 'শুধু সুপার অ্যাডমিন স্থায়ীভাবে মুছতে পারেন।' : 'Only a super admin can delete for good.'
						: bn ? 'মুছা যায়নি। আবার চেষ্টা করুন।' : 'Could not delete. Please try again.'
			);
			erasing = null;
		} finally {
			eraseBusy = false;
		}
	}

	const grandTotal = $derived(Object.values(counts).reduce((a, b) => a + b, 0));

	onMount(load);
	onDestroy(() => {
		if (timer) clearTimeout(timer);
	});
</script>

<svelte:head>
	<title>{bn ? 'আর্কাইভ' : 'Archive'} | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5">
	<div>
		<h1 class="flex items-center gap-2 text-2xl font-black tracking-tight text-slate-900 dark:text-white">
			<Archive class="h-6 w-6 text-[#5B4DFF]" aria-hidden="true" />{bn ? 'আর্কাইভ' : 'Archive'}
		</h1>
		<p class="mt-1 text-xs text-slate-500">
			{bn
				? 'আর্কাইভ করা সব রেকর্ড এখানে থাকে। কিছুই মুছে যায়নি। ফিরিয়ে আনা যায় শুধু এখান থেকেই।'
				: 'Everything you archived lives here. Nothing was deleted. This is the only place to restore from.'}
			{#if grandTotal > 0}<span class="font-bold text-slate-700 dark:text-slate-300"> · {bn ? `মোট ${grandTotal}টি` : `${grandTotal} in total`}</span>{/if}
		</p>
	</div>

	<div class="flex flex-wrap gap-2" role="tablist" aria-label={bn ? 'রেকর্ডের ধরন' : 'Record type'}>
		{#each tabs as tab (tab.id)}
			{@const Icon = tab.icon}
			<button
				type="button"
				role="tab"
				aria-selected={type === tab.id}
				onclick={() => pick(tab.id)}
				class="inline-flex cursor-pointer items-center gap-2 rounded-xl border px-3.5 py-2 text-xs font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] {type === tab.id
					? 'border-[#5B4DFF] bg-[#5B4DFF] text-white shadow-sm'
					: 'border-slate-200 bg-white text-slate-600 hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'}"
			>
				<Icon class="h-3.5 w-3.5" aria-hidden="true" />
				{tab.label}
				<span class="rounded-full px-1.5 text-[10px] {type === tab.id ? 'bg-white/20' : 'bg-slate-100 text-slate-500 dark:bg-slate-800'}">{counts[tab.id] ?? 0}</span>
			</button>
		{/each}
	</div>

	<Card class="rounded-2xl border-slate-200/80 shadow-xs">
		<CardContent class="p-0">
			<div class="border-b border-slate-100 p-3 dark:border-slate-800">
				<div class="relative max-w-sm">
					<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" aria-hidden="true" />
					<input
						type="search"
						bind:value={q}
						oninput={onSearch}
						placeholder={bn ? 'নাম বা রেফারেন্স দিয়ে খুঁজুন…' : 'Search by name or reference…'}
						aria-label={bn ? 'আর্কাইভে খুঁজুন' : 'Search the archive'}
						class="h-9 w-full rounded-xl border border-slate-200 bg-slate-50 pl-9 pr-3 text-xs focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-800"
					/>
				</div>
			</div>

			{#if loading && rows.length === 0}
				<div class="flex items-center justify-center gap-2 py-16 text-sm text-slate-400" role="status"><Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'লোড হচ্ছে…' : 'Loading…'}</div>
			{:else if failed}
				<div class="py-14 text-center text-sm text-rose-600" role="alert">
					{bn ? 'আর্কাইভ লোড করা যায়নি।' : 'Could not load the archive.'}
					<button type="button" onclick={load} class="ml-1 cursor-pointer font-bold underline">{bn ? 'আবার চেষ্টা করুন' : 'Try again'}</button>
				</div>
			{:else if rows.length === 0}
				<div class="py-16 text-center">
					<Archive class="mx-auto mb-2 h-8 w-8 text-slate-300" aria-hidden="true" />
					<p class="text-sm font-bold text-slate-600 dark:text-slate-300">{q ? (bn ? 'কিছু পাওয়া যায়নি' : 'Nothing found') : bn ? 'এই ধরনে কিছু আর্কাইভ করা নেই' : 'Nothing archived here'}</p>
					<p class="mt-1 text-xs text-slate-400">{bn ? 'অর্ডার, বুকিংস বা আবেদনের তালিকা থেকে "আর্কাইভ" চাপলে এখানে আসবে।' : 'Records you archive from the order, booking or application lists show up here.'}</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full min-w-[720px] text-left text-xs">
						<thead class="bg-slate-50/80 text-[11px] uppercase tracking-wider text-slate-500 dark:bg-slate-800/50">
							<tr>
								<th class="px-4 py-2.5 font-bold">{bn ? 'রেকর্ড' : 'Record'}</th>
								<th class="px-4 py-2.5 font-bold">{bn ? 'অবস্থা' : 'Status'}</th>
								<th class="px-4 py-2.5 font-bold">{bn ? 'আর্কাইভ করেছেন' : 'Archived by'}</th>
								<th class="px-4 py-2.5 font-bold">{bn ? 'কারণ' : 'Reason'}</th>
								<th class="px-4 py-2.5 text-right font-bold"><span class="sr-only">{bn ? 'কাজ' : 'Action'}</span></th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each rows as row (row.id)}
								<tr class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30">
									<td class="px-4 py-3">
										<div class="font-bold text-slate-900 dark:text-white">{row.ref}</div>
										<div class="text-[11px] text-slate-500">{[row.title, row.subtitle].filter(Boolean).join(' · ')}</div>
									</td>
									<td class="px-4 py-3 capitalize text-slate-600 dark:text-slate-300">{row.status.replace(/_/g, ' ')}</td>
									<td class="px-4 py-3">
										<div class="font-semibold text-slate-700 dark:text-slate-200">{row.archived_by || '—'}</div>
										<div class="text-[11px] text-slate-400">{when(row.archived_at)}</div>
									</td>
									<td class="max-w-[220px] px-4 py-3 text-slate-600 dark:text-slate-300"><span class="line-clamp-2">{row.reason || '—'}</span></td>
									<td class="px-4 py-3 text-right">
										<div class="flex items-center justify-end gap-1.5">
											<ArchiveAction entityType={type} id={row.id} label={row.ref} archived={true} size="sm" onDone={load} />
											{#if canErase}
												<button
													type="button"
													onclick={() => (erasing = row)}
													class="inline-flex h-7 cursor-pointer items-center rounded-xl border border-rose-200 px-2 text-[11px] font-bold text-rose-600 hover:bg-rose-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-rose-400"
													aria-label={(bn ? 'স্থায়ীভাবে মুছুন: ' : 'Delete for good: ') + row.ref}
												>
													{bn ? 'স্থায়ীভাবে মুছুন' : 'Delete for good'}
												</button>
											{/if}
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>

				{#if total > PAGE}
					<div class="flex items-center justify-between border-t border-slate-100 p-3 text-xs dark:border-slate-800">
						<span class="text-slate-500">{bn ? `${offset + 1}–${Math.min(offset + PAGE, total)} / মোট ${total}` : `${offset + 1}–${Math.min(offset + PAGE, total)} of ${total}`}</span>
						<div class="flex gap-2">
							<button type="button" disabled={offset === 0} onclick={() => { offset = Math.max(0, offset - PAGE); void load(); }} class="h-8 cursor-pointer rounded-lg border border-slate-200 px-3 font-bold disabled:cursor-not-allowed disabled:opacity-40 dark:border-slate-700">{bn ? 'আগের' : 'Previous'}</button>
							<button type="button" disabled={offset + PAGE >= total} onclick={() => { offset += PAGE; void load(); }} class="h-8 cursor-pointer rounded-lg border border-slate-200 px-3 font-bold disabled:cursor-not-allowed disabled:opacity-40 dark:border-slate-700">{bn ? 'পরের' : 'Next'}</button>
						</div>
					</div>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>

<ConfirmDialog
	open={erasing !== null}
	title={bn ? 'স্থায়ীভাবে মুছবেন?' : 'Delete for good?'}
	tone="danger"
	confirmLabel={bn ? 'হ্যাঁ, চিরতরে মুছুন' : 'Yes, delete forever'}
	busy={eraseBusy}
	onconfirm={erase}
	oncancel={() => (erasing = null)}
>
	<p>
		<b>{erasing?.ref}</b>
		{bn
			? 'চিরতরে মুছে যাবে, এর আইটেম ও স্ট্যাটাস-ইতিহাসসহ। এটি আর ফেরানো যাবে না। যে রেকর্ডে পেমেন্ট, হিসাব বা রিভিউয়ের ইতিহাস আছে তা সিস্টেম নিজেই মুছতে দেবে না।'
			: 'will be erased forever, with its items and status history. This cannot be undone. Records that have payment, accounting or review history are refused by the system.'}
	</p>
</ConfirmDialog>
