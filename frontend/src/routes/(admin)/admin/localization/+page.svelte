<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeftRight,
		Calculator,
		Lock,
		RefreshCw,
		Save,
		Unlock
	} from 'lucide-svelte';

	interface CurrencyRow {
		currency: string;
		name: string;
		symbol: string;
		rate_from_bdt: number;
		vat_pct: number;
		commission_pct: number;
		country_code: string;
		is_active: boolean;
		is_manual_override: boolean;
		source: string;
		updated_at: string;
	}

	interface DraftRow extends CurrencyRow {
		dirty: boolean;
		saving: boolean;
	}

	let rows = $state<DraftRow[]>([]);
	let loading = $state(true);
	let syncing = $state(false);
	let sampleBdt = $state<number>(1000);

	function normalizeRows(list: CurrencyRow[]): DraftRow[] {
		const seen = new Set<string>();
		const out: DraftRow[] = [];
		for (const c of list) {
			const code = (c?.currency || '').trim().toUpperCase();
			if (!code || seen.has(code)) continue;
			seen.add(code);
			out.push({ ...c, currency: code, dirty: false, saving: false });
		}
		return out;
	}

	async function loadCurrencies() {
		loading = true;
		try {
			const res = await api.get<{ currencies: CurrencyRow[] }>('/admin/localization/currencies');
			if (res.success && Array.isArray(res.data?.currencies)) {
				const normalized = normalizeRows(res.data.currencies);
				rows = normalized;
				const activeRates = normalized.filter((c) => c.is_active && c.currency);
				if (activeRates.length > 0) {
					i18n.setFXRates(activeRates);
				}
			} else {
				const pubRes = await api.get<{ currencies: CurrencyRow[] }>('/localization/currencies');
				if (pubRes.success && Array.isArray(pubRes.data?.currencies)) {
					rows = normalizeRows(pubRes.data.currencies);
				}
			}
		} catch {
			toast.error('Failed to load currency rates');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadCurrencies();
	});

	function markDirty(idx: number) {
		rows[idx].dirty = true;
	}

	async function saveRow(idx: number) {
		const r = rows[idx];
		if (!r || r.saving) return;
		if (!Number.isFinite(Number(r.rate_from_bdt)) || Number(r.rate_from_bdt) <= 0) {
			toast.error(`${r.currency}: Rate from BDT must be greater than 0`);
			return;
		}
		if (Number(r.commission_pct) < 0 || Number(r.commission_pct) > 50) {
			toast.error(`${r.currency}: FX Buffer (%) must be between 0 and 50`);
			return;
		}
		if (Number(r.vat_pct) < 0 || Number(r.vat_pct) > 100) {
			toast.error(`${r.currency}: VAT (%) must be between 0 and 100`);
			return;
		}

		rows[idx].saving = true;
		try {
			const res = await api.put(`/admin/localization/currencies/${r.currency}`, {
				rate_from_bdt: Number(r.rate_from_bdt),
				commission_pct: Number(r.commission_pct),
				vat_pct: Number(r.vat_pct),
				is_active: Boolean(r.is_active),
				is_manual_override: Boolean(r.is_manual_override)
			});
			if (res.success) {
				toast.success(`${r.currency} updated`);
				await loadCurrencies();
			} else {
				toast.error(res.message || res.error || `Failed to update ${r.currency}`);
			}
		} catch {
			toast.error(`Failed to update ${r.currency}`);
		} finally {
			if (rows[idx]) rows[idx].saving = false;
		}
	}

	async function togglePin(idx: number) {
		const r = rows[idx];
		if (!r || r.currency === 'BDT') return;
		const nextPin = !r.is_manual_override;
		rows[idx].is_manual_override = nextPin;
		rows[idx].dirty = true;
		await saveRow(idx);
	}

	async function syncLiveRates() {
		if (syncing) return;
		syncing = true;
		try {
			const res = await api.post<{ updated: number }>('/admin/localization/currencies/sync', {});
			if (res.success) {
				toast.success(res.message || `Synced ${res.data?.updated ?? 0} live market FX rates`);
				await loadCurrencies();
			} else {
				toast.error(res.message || res.error || 'Live FX sync failed');
			}
		} catch {
			toast.error('Live FX sync failed — existing rates preserved');
		} finally {
			syncing = false;
		}
	}

	function formatUpdated(iso?: string): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(undefined, {
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	const previewRows = $derived(
		rows.filter((r) => r.is_active && r.currency !== 'BDT').map((r) => {
			const base = (Number(sampleBdt) || 0) * (Number(r.rate_from_bdt) || 0);
			const buf = Number(r.commission_pct) || 0;
			const withBuf = buf > 0 ? base * (1 + buf / 100) : base;
			return {
				currency: r.currency,
				symbol: r.symbol,
				base: base.toFixed(2),
				withBuf: withBuf.toFixed(2),
				buf
			};
		})
	);
</script>

<svelte:head>
	<title>FX &amp; Currency Rates | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<div class="flex items-center gap-2">
				<div class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center">
					<ArrowLeftRight class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl font-black text-slate-900 dark:text-white">FX &amp; Currency Rates</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						Auto-syncs live market rates every 12h (open.er-api.com). Pin any rate to keep a manual override, or set an FX Buffer (%) for cross-currency conversions.
					</p>
				</div>
			</div>
		</div>

		<Button
			onclick={syncLiveRates}
			disabled={syncing || loading}
			class="bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white rounded-xl h-10 px-4 text-xs font-bold gap-2 cursor-pointer shadow-xs"
		>
			<RefreshCw class="w-4 h-4 {syncing ? 'animate-spin' : ''}" />
			<span>{syncing ? 'Syncing Market FX...' : 'Sync Live Market Rates'}</span>
		</Button>
	</div>

	<!-- Cross-Currency Live Preview -->
	{#if previewRows.length > 0}
		<div class="rounded-2xl border border-indigo-200/70 dark:border-indigo-900/60 bg-indigo-50/50 dark:bg-indigo-950/25 p-4 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-xs font-black text-indigo-950 dark:text-indigo-200">
					<Calculator class="w-4 h-4 text-[#5B4DFF] dark:text-indigo-400" />
					<span>Live Cross-Currency Conversion Preview</span>
				</div>
				<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300">
					<span>Sample BDT:</span>
					<input
						type="number"
						min={0}
						step="100"
						bind:value={sampleBdt}
						class="w-24 h-8 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-white"
					/>
				</label>
			</div>
			<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
				{#each previewRows as p (p.currency)}
					<div class="rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 px-3 py-2 text-xs">
						<div class="flex items-center justify-between">
							<span class="font-black text-slate-900 dark:text-white">{p.currency}</span>
							{#if p.buf > 0}
								<span class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400">+{p.buf}% buf</span>
							{/if}
						</div>
						<div class="font-mono font-black text-sm text-[#5B4DFF] dark:text-indigo-300 mt-0.5">
							{p.symbol}{p.withBuf}
						</div>
						{#if p.buf > 0}
							<div class="text-[10px] text-slate-400 font-mono">Base: {p.symbol}{p.base}</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{/if}

	<!-- Currency Rows -->
	{#if loading}
		<div class="space-y-3">
			{#each [0, 1, 2, 3] as i (i)}
				<div class="h-20 rounded-2xl bg-slate-100 dark:bg-slate-800/60 animate-pulse"></div>
			{/each}
		</div>
	{:else}
		<div class="space-y-3">
			{#each rows as row, idx (row.currency)}
				<div class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-2xs space-y-3">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div class="flex items-center gap-2.5">
							<div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center font-black text-base text-slate-900 dark:text-white">
								{row.symbol}
							</div>
							<div>
								<div class="flex items-center gap-2 flex-wrap">
									<span class="text-sm font-black text-slate-900 dark:text-white">{row.currency}</span>
									<span class="text-xs text-slate-500 dark:text-slate-400">{row.name}</span>
									<Badge variant="outline" class="text-[10px] font-bold">
										{row.source === 'open.er-api' ? 'Live Market' : row.source === 'manual' ? 'Manual Pin' : 'Seed'}
									</Badge>
								</div>
								<div class="text-[11px] text-slate-400 mt-0.5">
									Updated: {formatUpdated(row.updated_at)}
									{#if row.currency !== 'BDT' && Number(row.rate_from_bdt) > 0}
										· <span class="font-mono text-slate-500 dark:text-slate-300">1 {row.currency} ≈ ৳{(1 / Number(row.rate_from_bdt)).toFixed(2)}</span>
									{/if}
								</div>
							</div>
						</div>

						<div class="flex items-center gap-2">
							{#if row.currency !== 'BDT'}
								<button
									type="button"
									onclick={() => togglePin(idx)}
									title={row.is_manual_override ? 'Pinned (auto-sync skipped) — click to allow auto-sync' : 'Auto-synced — click to pin manual rate'}
									class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-[11px] font-bold border transition-colors cursor-pointer {row.is_manual_override
										? 'bg-amber-50 dark:bg-amber-950/40 border-amber-300 dark:border-amber-800 text-amber-800 dark:text-amber-300'
										: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
								>
									{#if row.is_manual_override}
										<Lock class="w-3 h-3" /> Pinned
									{:else}
										<Unlock class="w-3 h-3" /> Auto-Sync
									{/if}
								</button>
							{/if}

							<div class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-600 dark:text-slate-300">
								<span id="active-label-{row.currency}">Active</span>
								<Switch
									aria-labelledby="active-label-{row.currency}"
									checked={row.is_active}
									onCheckedChange={(v) => {
										row.is_active = Boolean(v);
										row.dirty = true;
									}}
								/>
							</div>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-4 gap-3 pt-2 border-t border-slate-100 dark:border-slate-800 items-end">
						<div>
							<label for="rate-{row.currency}" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Rate from 1 BDT
							</label>
							<input
								id="rate-{row.currency}"
								type="number"
								step="0.000001"
								min="0.000001"
								disabled={row.currency === 'BDT'}
								bind:value={row.rate_from_bdt}
								oninput={() => {
									if (row.currency !== 'BDT') row.is_manual_override = true;
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 disabled:opacity-60"
							/>
						</div>

						<div>
							<label for="buf-{row.currency}" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								FX Buffer (%)
							</label>
							<input
								id="buf-{row.currency}"
								type="number"
								step="0.1"
								min="0"
								max="50"
								disabled={row.currency === 'BDT'}
								bind:value={row.commission_pct}
								oninput={() => {
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 disabled:opacity-60"
							/>
						</div>

						<div>
							<label for="vat-{row.currency}" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Default VAT (%)
							</label>
							<input
								id="vat-{row.currency}"
								type="number"
								step="0.1"
								min="0"
								max="100"
								bind:value={row.vat_pct}
								oninput={() => {
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100"
							/>
						</div>

						<div class="flex justify-end">
							<Button
								type="button"
								size="sm"
								disabled={!row.dirty || row.saving}
								onclick={() => saveRow(idx)}
								class="w-full sm:w-auto h-9 px-4 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {row.dirty
									? 'bg-emerald-600 hover:bg-emerald-700 text-white'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-400'}"
							>
								<Save class="w-3.5 h-3.5" />
								<span>{row.saving ? 'Saving...' : 'Save'}</span>
							</Button>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
