<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import {
		type Area,
		type ExportDataset,
		countRows,
		dhakaDay,
		downloadFile,
		errorText,
		exportQuery
	} from '$lib/import-export/api';
	import MerchantPicker from './MerchantPicker.svelte';
	import { Download, Loader2, FileSpreadsheet, FileText, AlertTriangle, ShoppingBag, Users, Package, Layers, Wallet, Store, Bike, Ticket, Car, Truck } from 'lucide-svelte';

	interface Props {
		area: Area;
		datasets: ExportDataset[];
	}

	let { area, datasets }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const icons: Record<string, typeof ShoppingBag> = {
		orders: ShoppingBag, customers: Users, products: Package, categories: Layers, payouts: Wallet,
		merchants: Store, riders: Bike, coupons: Ticket, wallet: Wallet, rides: Car, parcels: Truck
	};
	// Known status values; datasets not listed here get a plain text filter.
	const statusOptions: Record<string, string[]> = {
		orders: ['pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way', 'delivered', 'cancelled', 'refunded'],
		products: ['active', 'draft', 'archived'],
		merchants: ['pending', 'active', 'suspended', 'closed']
	};

	let key = $state('');
	let from = $state(dhakaDay(-30));
	let to = $state(dhakaDay(0));
	let status = $state('');
	let merchantId = $state('');
	let includeArchived = $state(false);
	let format = $state<'csv' | 'xlsx'>('csv');

	let busy = $state(false);
	let estimate = $state<{ count: number; limit: number; over: boolean } | null>(null);
	let estimating = $state(false);
	let estimateFailed = $state(false);

	const current = $derived(datasets.find((d) => d.key === key) ?? null);
	const title = (d: ExportDataset) => (bn ? d.title_bn : d.title_en);
	const dateInvalid = $derived(!!current?.has_dates && !!from && !!to && from > to);

	$effect(() => {
		if (!key && datasets.length > 0) key = datasets[0].key;
	});

	// Changing the dataset resets the filters that may not apply to it.
	function choose(k: string) {
		key = k;
		status = '';
		merchantId = '';
		includeArchived = false;
	}

	function query(): string {
		return current ? exportQuery({ from, to, status, merchantId, includeArchived, format }, current) : '';
	}

	let seq = 0;
	let timer: ReturnType<typeof setTimeout> | null = null;
	$effect(() => {
		const ds = current;
		const q = ds ? query() : '';
		const bad = dateInvalid;
		if (timer) clearTimeout(timer);
		estimate = null;
		estimateFailed = false;
		if (!ds || bad) return;
		timer = setTimeout(async () => {
			const id = ++seq;
			estimating = true;
			try {
				const r = await countRows(area, ds.key, q);
				if (id === seq) estimate = { count: r.count, limit: r.limit, over: r.over_limit };
			} catch {
				if (id === seq) estimateFailed = true;
			} finally {
				if (id === seq) estimating = false;
			}
		}, 350);
		return () => {
			if (timer) clearTimeout(timer);
		};
	});

	async function download() {
		if (!current || busy || dateInvalid || estimate?.over) return;
		busy = true;
		try {
			await downloadFile(area, `/${area}/export/${current.key}?${query()}`, `kazi-${current.key}.${format}`);
			toast.success(t('download_started'));
		} catch (err) {
			toast.error(errorText(err));
		} finally {
			busy = false;
		}
	}

	function statusLabel(s: string): string {
		return s.replace(/_/g, ' ');
	}
</script>

<section aria-labelledby="export-title" class="space-y-5">
	<div>
		<h2 id="export-title" class="text-sm font-black text-slate-900 dark:text-white">{t('what_do_you_want_to_export')}</h2>
		<div class="mt-3 grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-4" role="radiogroup" aria-labelledby="export-title">
			{#each datasets as d (d.key)}
				{@const Icon = icons[d.key] ?? FileText}
				<button
					type="button"
					role="radio"
					aria-checked={key === d.key}
					onclick={() => choose(d.key)}
					class="flex cursor-pointer items-center gap-2.5 rounded-2xl border px-3 py-3 text-left text-sm font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF]
						{key === d.key
						? 'border-[#5B4DFF] bg-[#5B4DFF]/5 text-[#5B4DFF] shadow-sm'
						: 'border-slate-200 bg-white text-slate-700 hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200'}"
				>
					<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl {key === d.key ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-500 dark:bg-slate-800'}">
						<Icon class="h-4 w-4" aria-hidden="true" />
					</span>
					<span class="leading-tight">{title(d)}</span>
				</button>
			{/each}
		</div>
	</div>

	{#if current}
		<div class="rounded-3xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
			<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{t('filters')}</h3>
			<div class="mt-3 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
				{#if current.has_dates}
					<div>
						<label for="ex-from" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-200">{t('from_date')}</label>
						<input id="ex-from" type="date" bind:value={from} max={to || undefined} class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-900" />
					</div>
					<div>
						<label for="ex-to" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-200">{t('to_date')}</label>
						<input id="ex-to" type="date" bind:value={to} min={from || undefined} class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-900" />
					</div>
				{/if}
				{#if current.has_status}
					<div>
						<label for="ex-status" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-200">{t('comm_col_status')}</label>
						{#if statusOptions[current.key]}
							<select id="ex-status" bind:value={status} class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm capitalize focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-900">
								<option value="">{t('minv_filter_all')}</option>
								{#each statusOptions[current.key] as s (s)}<option value={s}>{statusLabel(s)}</option>{/each}
							</select>
						{:else}
							<input id="ex-status" bind:value={status} maxlength="30" pattern="[a-z_]*" placeholder={t('all_leave_empty')} class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-900" />
						{/if}
					</div>
				{/if}
				{#if current.has_merchant}
					<MerchantPicker bind:value={merchantId} label={t('store_optional')} />
				{/if}
			</div>
			{#if current.has_archive}
				<label class="mt-4 inline-flex cursor-pointer items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200">
					<input type="checkbox" bind:checked={includeArchived} class="h-4 w-4 rounded border-slate-300 accent-[#5B4DFF]" />
					{t('include_archived_records')}
				</label>
			{/if}
			{#if dateInvalid}
				<p class="mt-3 flex items-center gap-1.5 text-xs font-semibold text-rose-600" role="alert"><AlertTriangle class="h-3.5 w-3.5" aria-hidden="true" />{t('the_end_date_cannot_be_before_the_start_date')}</p>
			{/if}
		</div>

		<div class="flex flex-wrap items-end justify-between gap-4 rounded-3xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
			<div>
				<p id="fmt-label" class="mb-1.5 text-xs font-bold text-slate-700 dark:text-slate-200">{t('format')}</p>
				<div class="inline-flex rounded-xl bg-slate-100 p-1 dark:bg-slate-800" role="radiogroup" aria-labelledby="fmt-label">
					{#each [{ v: 'csv', l: 'CSV', I: FileText }, { v: 'xlsx', l: 'Excel (.xlsx)', I: FileSpreadsheet }] as o (o.v)}
						<button type="button" role="radio" aria-checked={format === o.v} onclick={() => (format = o.v as 'csv' | 'xlsx')} class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] {format === o.v ? 'bg-white text-[#5B4DFF] shadow-sm dark:bg-slate-900' : 'text-slate-500'}">
							<o.I class="h-3.5 w-3.5" aria-hidden="true" />{o.l}
						</button>
					{/each}
				</div>
			</div>

			<div class="flex flex-1 flex-wrap items-center justify-end gap-4">
				<p class="text-xs font-semibold text-slate-500" aria-live="polite">
					{#if estimating}
						<span class="inline-flex items-center gap-1.5"><Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />{t('counting')}</span>
					{:else if estimate?.over}
						<span class="inline-flex items-center gap-1.5 text-rose-600"><AlertTriangle class="h-3.5 w-3.5" aria-hidden="true" />{bn ? `সারি ${estimate.limit.toLocaleString('bn-BD')} এর বেশি। ফিল্টার ছোট করুন` : `More than ${estimate.limit.toLocaleString()} rows. Narrow the filters`}</span>
					{:else if estimate}
						{bn ? `আনুমানিক ${estimate.count.toLocaleString('bn-BD')} টি সারি` : `About ${estimate.count.toLocaleString()} rows`}
					{:else if estimateFailed}
						{t('could_not_count_the_rows')}
					{/if}
				</p>
				<button
					type="button"
					onclick={download}
					disabled={busy || dateInvalid || estimate?.over || estimate?.count === 0}
					class="inline-flex h-10 cursor-pointer items-center gap-2 rounded-xl bg-[#5B4DFF] px-5 text-sm font-black text-white shadow-sm transition hover:bg-[#4838F5] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
				>
					{#if busy}<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{:else}<Download class="h-4 w-4" aria-hidden="true" />{/if}
					{t('download')}
				</button>
			</div>
		</div>
		{#if estimate?.count === 0}
			<p class="text-center text-xs font-semibold text-slate-500">{t('no_records_match_these_filters_try_another_date_ra')}</p>
		{/if}
	{/if}
</section>
