<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, type FXConversionMode, type FXMarkupMode, type FXPairRate } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import FxScheduleCard from './_components/FxScheduleCard.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeftRight,
		Calculator,
		ChevronDown,
		ChevronUp,
		GitBranch,
		Layers,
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
		rate_from_usd?: number;
		rate_from_base?: number;
		vat_pct: number;
		commission_pct: number;
		markup_mode?: FXMarkupMode;
		fixed_markup?: number;
		auto_sync?: boolean;
		country_code: string;
		is_active: boolean;
		is_manual_override: boolean;
		source: string;
		updated_at: string;
	}

	interface DraftRow extends CurrencyRow {
		rate_from_base: number;
		markup_mode: FXMarkupMode;
		fixed_markup: number;
		auto_sync: boolean;
		dirty: boolean;
		saving: boolean;
	}

	interface DraftPairRow extends FXPairRate {
		is_manual_override: boolean;
		dirty: boolean;
		saving: boolean;
	}

	let baseCurrency = $state<string>('USD');
	let fxConversionMode = $state<FXConversionMode>('base_pivot');
	let changingBase = $state(false);
	let changingMode = $state(false);
	let rows = $state<DraftRow[]>([]);
	let pairRows = $state<DraftPairRow[]>([]);
	let showPairPanel = $state(false);
	let loading = $state(true);
	let syncing = $state(false);
	let sampleAmount = $state<number>(100);

	// New / quick override pair form
	let newPairSrc = $state<string>('GBP');
	let newPairDst = $state<string>('BDT');
	let newPairRate = $state<number>(161.3);
	let newPairPinned = $state<boolean>(true);
	let savingNewPair = $state<boolean>(false);

	const baseSymbol = $derived.by(() => {
		const found = rows.find((r) => r.currency === baseCurrency);
		if (found?.symbol) return found.symbol;
		return baseCurrency === 'USD' ? '$' : baseCurrency === 'GBP' ? '£' : baseCurrency === 'BDT' ? '৳' : baseCurrency;
	});

	function formatRateNum(v: number): string {
		if (!Number.isFinite(v)) return '—';
		if (v >= 10) return v.toFixed(2);
		if (v >= 1) return v.toFixed(4);
		return v.toFixed(6);
	}

	function computeEffectiveRate(rawRate: number, mode: FXMarkupMode, pct: number, fixed: number): number {
		return i18n.applyFXMarkup(rawRate, mode, pct, fixed);
	}

	function normalizeRows(list: CurrencyRow[], activeBase: string): DraftRow[] {
		const seen = new Set<string>();
		const out: DraftRow[] = [];
		for (const c of list) {
			const code = (c?.currency || '').trim().toUpperCase();
			if (!code || seen.has(code)) continue;
			seen.add(code);
			const rBase =
				code === activeBase
					? 1
					: Number(c.rate_from_base) > 0
						? Number(c.rate_from_base)
						: Number(c.rate_from_usd) > 0 && activeBase === 'USD'
							? Number(c.rate_from_usd)
							: Number(c.rate_from_bdt) || 1;
			const mm = (c.markup_mode || 'percentage') as FXMarkupMode;
			const validMode: FXMarkupMode = mm === 'fixed' || mm === 'both' ? mm : 'percentage';
			out.push({
				...c,
				currency: code,
				rate_from_base: rBase,
				markup_mode: validMode,
				fixed_markup: Number(c.fixed_markup) || 0,
				auto_sync: c.auto_sync !== false,
				dirty: false,
				saving: false
			});
		}
		return out;
	}

	function normalizePairs(list?: FXPairRate[]): DraftPairRow[] {
		if (!Array.isArray(list)) return [];
		return list.map((p) => ({
			...p,
			source_currency: (p.source_currency || '').trim().toUpperCase(),
			target_currency: (p.target_currency || '').trim().toUpperCase(),
			rate: Number(p.rate) || 0,
			is_manual_override: Boolean(p.is_manual_override),
			dirty: false,
			saving: false
		}));
	}

	async function loadCurrencies() {
		loading = true;
		try {
			const res = await api.get<{
				base_currency?: string;
				fx_conversion_mode?: FXConversionMode;
				currencies: CurrencyRow[];
				pair_rates?: FXPairRate[];
			}>('/admin/localization/currencies');
			if (res.success && Array.isArray(res.data?.currencies)) {
				const nextBase = (res.data.base_currency || 'USD').trim().toUpperCase();
				const nextMode: FXConversionMode = res.data.fx_conversion_mode === 'direct_pair' ? 'direct_pair' : 'base_pivot';
				baseCurrency = nextBase;
				fxConversionMode = nextMode;
				if (sampleAmount === 100 && nextBase === 'BDT') sampleAmount = 1000;
				const normalized = normalizeRows(res.data.currencies, nextBase);
				rows = normalized;
				pairRows = normalizePairs(res.data.pair_rates);
				const activeRates = normalized.filter((c) => c.is_active && c.currency);
				if (activeRates.length > 0) {
					i18n.setFXRates(activeRates);
				}
				i18n.setFXConfig(nextMode, res.data.pair_rates);
			} else {
				const pubRes = await api.get<{
					base_currency?: string;
					fx_conversion_mode?: FXConversionMode;
					currencies: CurrencyRow[];
					pair_rates?: FXPairRate[];
				}>('/localization/currencies');
				if (pubRes.success && Array.isArray(pubRes.data?.currencies)) {
					const nextBase = (pubRes.data.base_currency || 'USD').trim().toUpperCase();
					const nextMode: FXConversionMode = pubRes.data.fx_conversion_mode === 'direct_pair' ? 'direct_pair' : 'base_pivot';
					baseCurrency = nextBase;
					fxConversionMode = nextMode;
					rows = normalizeRows(pubRes.data.currencies, nextBase);
					pairRows = normalizePairs(pubRes.data.pair_rates);
					i18n.setFXConfig(nextMode, pubRes.data.pair_rates);
				}
			}
		} catch {
			toast.error('Failed to load currency rates');
		} finally {
			loading = false;
		}
	}

	async function handleBaseCurrencyChange(nextCode: string) {
		const code = nextCode.trim().toUpperCase();
		if (!code || code === baseCurrency || changingBase) return;
		changingBase = true;
		try {
			const res = await api.put<{ base_currency: string }>('/admin/localization/base-currency', {
				base_currency: code
			});
			if (res.success) {
				baseCurrency = code;
				sampleAmount = code === 'BDT' ? 1000 : 100;
				toast.success(`Base currency changed to ${code}`);
				await loadCurrencies();
			} else {
				toast.error(res.message || res.error || 'Failed to update base currency');
			}
		} catch {
			toast.error('Failed to update base currency');
		} finally {
			changingBase = false;
		}
	}

	async function handleFXModeChange(nextMode: FXConversionMode) {
		if (nextMode === fxConversionMode || changingMode) return;
		changingMode = true;
		try {
			const res = await api.put<{ fx_conversion_mode: FXConversionMode }>('/admin/localization/fx-mode', {
				fx_conversion_mode: nextMode
			});
			if (res.success) {
				fxConversionMode = nextMode;
				i18n.setFXConfig(nextMode, pairRows);
				if (nextMode === 'direct_pair') {
					showPairPanel = true;
				}
				toast.success(
					nextMode === 'direct_pair'
						? 'Switched to Direct Pair FX mode'
						: 'Switched to Base Pivot FX mode'
				);
			} else {
				toast.error(res.message || res.error || 'Failed to update FX conversion mode');
			}
		} catch {
			toast.error('Failed to update FX conversion mode');
		} finally {
			changingMode = false;
		}
	}

	onMount(() => {
		void loadCurrencies();
	});

	async function saveRow(idx: number) {
		const r = rows[idx];
		if (!r || r.saving) return;
		if (!Number.isFinite(Number(r.rate_from_base)) || Number(r.rate_from_base) <= 0) {
			toast.error(`${r.currency}: Rate from ${baseCurrency} must be greater than 0`);
			return;
		}
		if (Number(r.commission_pct) < 0 || Number(r.commission_pct) > 50) {
			toast.error(`${r.currency}: FX Buffer (%) must be between 0 and 50`);
			return;
		}
		if (!Number.isFinite(Number(r.fixed_markup))) {
			toast.error(`${r.currency}: Fixed markup must be a valid number`);
			return;
		}
		if (Number(r.vat_pct) < 0 || Number(r.vat_pct) > 100) {
			toast.error(`${r.currency}: VAT (%) must be between 0 and 100`);
			return;
		}

		rows[idx].saving = true;
		try {
			const payload: Record<string, unknown> = {
				commission_pct: Number(r.commission_pct),
				markup_mode: r.markup_mode,
				fixed_markup: Number(r.fixed_markup),
				auto_sync: Boolean(r.auto_sync),
				vat_pct: Number(r.vat_pct),
				is_active: Boolean(r.is_active),
				is_manual_override: Boolean(r.is_manual_override)
			};
			if (r.currency !== baseCurrency) {
				payload.rate_from_base = Number(r.rate_from_base);
			}
			const res = await api.put(`/admin/localization/currencies/${r.currency}`, payload);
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
		if (!r || r.currency === baseCurrency) return;
		const nextPin = !r.is_manual_override;
		rows[idx].is_manual_override = nextPin;
		rows[idx].dirty = true;
		await saveRow(idx);
	}

	async function savePairRow(idx: number) {
		const p = pairRows[idx];
		if (!p || p.saving) return;
		if (!Number.isFinite(Number(p.rate)) || Number(p.rate) <= 0) {
			toast.error(`${p.source_currency} → ${p.target_currency}: rate must be greater than 0`);
			return;
		}
		pairRows[idx].saving = true;
		try {
			const res = await api.put('/admin/localization/pair-rates', {
				source_currency: p.source_currency,
				target_currency: p.target_currency,
				rate: Number(p.rate),
				is_manual_override: Boolean(p.is_manual_override)
			});
			if (res.success) {
				toast.success(`Pair ${p.source_currency} → ${p.target_currency} saved`);
				await loadCurrencies();
			} else {
				toast.error(res.message || res.error || 'Failed to save pair rate');
			}
		} catch {
			toast.error('Failed to save pair rate');
		} finally {
			if (pairRows[idx]) pairRows[idx].saving = false;
		}
	}

	async function createOrOverridePair() {
		if (savingNewPair) return;
		const src = newPairSrc.trim().toUpperCase();
		const dst = newPairDst.trim().toUpperCase();
		if (!src || !dst || src === dst) {
			toast.error('Source and target currencies must differ');
			return;
		}
		if (!Number.isFinite(Number(newPairRate)) || Number(newPairRate) <= 0) {
			toast.error('Direct pair rate must be greater than 0');
			return;
		}
		savingNewPair = true;
		try {
			const res = await api.put('/admin/localization/pair-rates', {
				source_currency: src,
				target_currency: dst,
				rate: Number(newPairRate),
				is_manual_override: newPairPinned
			});
			if (res.success) {
				toast.success(`Saved direct pair ${src} → ${dst} = ${newPairRate}`);
				await loadCurrencies();
			} else {
				toast.error(res.message || res.error || 'Failed to save direct pair');
			}
		} catch {
			toast.error('Failed to save direct pair');
		} finally {
			savingNewPair = false;
		}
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

	const pairLookup = $derived.by(() => {
		const map: Record<string, number> = {};
		for (const p of pairRows) {
			if (p.rate > 0) map[`${p.source_currency}->${p.target_currency}`] = p.rate;
		}
		return map;
	});

	const previewRows = $derived(
		rows.filter((r) => r.is_active && r.currency !== baseCurrency).map((r) => {
			const directKey = `${baseCurrency}->${r.currency}`;
			const rawRate =
				fxConversionMode === 'direct_pair' && pairLookup[directKey] > 0
					? pairLookup[directKey]
					: Number(r.rate_from_base) || 0;
			const effRate = computeEffectiveRate(
				rawRate,
				r.markup_mode,
				Number(r.commission_pct) || 0,
				Number(r.fixed_markup) || 0
			);
			const base = (Number(sampleAmount) || 0) * rawRate;
			const withSpread = (Number(sampleAmount) || 0) * effRate;
			const hasSpread = Math.abs(effRate - rawRate) > 1e-9;
			return {
				currency: r.currency,
				symbol: r.symbol,
				rawRate,
				effRate,
				base: base.toFixed(2),
				withSpread: withSpread.toFixed(2),
				hasSpread,
				markup_mode: r.markup_mode,
				buf: Number(r.commission_pct) || 0,
				fixed: Number(r.fixed_markup) || 0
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
						Dual-mode FX engine (Base Pivot or Direct Pair) with percentage, fixed, or combined rate spreads and per-currency auto-sync control.
					</p>
				</div>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-2.5">
			<!-- 1-click Conversion Mode switcher -->
			<div
				role="group"
				aria-label="FX Conversion Mode"
				class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-100/80 dark:bg-slate-900 p-1 h-10 shadow-2xs"
			>
				<button
					type="button"
					disabled={changingMode || loading}
					onclick={() => handleFXModeChange('base_pivot')}
					class="inline-flex items-center gap-1.5 px-3 h-8 rounded-lg text-xs font-bold transition-colors cursor-pointer {fxConversionMode === 'base_pivot'
						? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-2xs'
						: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
				>
					<Layers class="w-3.5 h-3.5" />
					<span>Base Pivot</span>
				</button>
				<button
					type="button"
					disabled={changingMode || loading}
					onclick={() => handleFXModeChange('direct_pair')}
					class="inline-flex items-center gap-1.5 px-3 h-8 rounded-lg text-xs font-bold transition-colors cursor-pointer {fxConversionMode === 'direct_pair'
						? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-2xs'
						: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
				>
					<GitBranch class="w-3.5 h-3.5" />
					<span>Direct Pair</span>
				</button>
			</div>

			<div class="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 pl-3 pr-1 h-10 text-xs font-bold text-slate-700 dark:text-slate-200 shadow-2xs">
				<span class="text-slate-400">Base Currency:</span>
				<Select.Root
					type="single"
					value={baseCurrency}
					disabled={changingBase || loading || rows.length === 0}
					onValueChange={(v) => handleBaseCurrencyChange(v)}
				>
					<Select.Trigger class="h-8 border-0 bg-transparent px-2 font-black text-[#5B4DFF] dark:text-indigo-300 shadow-none">
						{(() => {
							const r = rows.find((x) => x.currency === baseCurrency);
							return r ? `${r.currency} (${r.symbol})` : baseCurrency;
						})()}
					</Select.Trigger>
					<Select.Content>
						{#each rows as r (r.currency)}
							<Select.Item value={r.currency} label={`${r.currency} (${r.symbol})`}>
								{r.currency} ({r.symbol})
							</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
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
	</div>

	<FxScheduleCard {syncing} onSyncNow={syncLiveRates} />

	<!-- Cross-Currency Live Preview -->
	{#if previewRows.length > 0}
		<div class="rounded-2xl border border-indigo-200/70 dark:border-indigo-900/60 bg-indigo-50/50 dark:bg-indigo-950/25 p-4 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-xs font-black text-indigo-950 dark:text-indigo-200">
					<Calculator class="w-4 h-4 text-[#5B4DFF] dark:text-indigo-400" />
					<span>
						Live Cross-Currency Conversion Preview (Base: {baseCurrency} · Mode: {fxConversionMode === 'direct_pair' ? 'Direct Pair' : 'Base Pivot'})
					</span>
				</div>
				<label class="inline-flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300">
					<span>Sample {baseCurrency}:</span>
					<input
						type="number"
						min={0}
						step={baseCurrency === 'BDT' ? '100' : '10'}
						bind:value={sampleAmount}
						class="w-24 h-8 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-white"
					/>
				</label>
			</div>
			<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
				{#each previewRows as p (p.currency)}
					<div class="rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 px-3 py-2 text-xs">
						<div class="flex items-center justify-between gap-1">
							<span class="font-black text-slate-900 dark:text-white">{p.currency}</span>
							{#if p.hasSpread}
								<span class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400">
									{#if p.markup_mode === 'fixed'}
										+{p.fixed}
									{:else if p.markup_mode === 'both'}
										+{p.buf}% +{p.fixed}
									{:else}
										+{p.buf}%
									{/if}
								</span>
							{/if}
						</div>
						<div class="font-mono font-black text-sm text-[#5B4DFF] dark:text-indigo-300 mt-0.5">
							{p.symbol}{p.withSpread}
						</div>
						{#if p.hasSpread}
							<div class="text-[10px] text-slate-400 font-mono">
								Rate: {formatRateNum(p.rawRate)} → {formatRateNum(p.effRate)}
							</div>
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
				{@const rawRateForPreview = Number(row.rate_from_base) || 0}
				{@const effectivePreview = computeEffectiveRate(
					rawRateForPreview,
					row.markup_mode,
					Number(row.commission_pct) || 0,
					Number(row.fixed_markup) || 0
				)}
				{@const hasSpreadDiff = Math.abs(effectivePreview - rawRateForPreview) > 1e-9}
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
									{#if row.currency === baseCurrency}
										<Badge class="bg-[#5B4DFF]/15 text-[#5B4DFF] dark:text-indigo-300 border-[#5B4DFF]/30 text-[10px] font-black">
											Base Currency
										</Badge>
									{:else}
										<Badge variant="outline" class="text-[10px] font-bold">
											{row.source === 'open.er-api' ? 'Live Market' : row.source === 'manual' ? 'Manual Pin' : 'Seed'}
										</Badge>
									{/if}
								</div>
								<div class="text-[11px] text-slate-400 mt-0.5">
									Updated: {formatUpdated(row.updated_at)}
									{#if row.currency !== baseCurrency && Number(row.rate_from_base) > 0}
										· <span class="font-mono text-slate-500 dark:text-slate-300">1 {row.currency} ≈ {baseSymbol}{(1 / Number(row.rate_from_base)).toFixed(4)}</span>
									{/if}
								</div>
							</div>
						</div>

						<div class="flex flex-wrap items-center gap-3">
							{#if row.currency !== baseCurrency}
								<button
									type="button"
									onclick={() => togglePin(idx)}
									title={row.is_manual_override ? 'Pinned (auto-sync skipped) — click to unpin' : 'Unpinned — click to pin manual rate'}
									class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-[11px] font-bold border transition-colors cursor-pointer {row.is_manual_override
										? 'bg-amber-50 dark:bg-amber-950/40 border-amber-300 dark:border-amber-800 text-amber-800 dark:text-amber-300'
										: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
								>
									{#if row.is_manual_override}
										<Lock class="w-3 h-3" /> Pinned
									{:else}
										<Unlock class="w-3 h-3" /> Unpinned
									{/if}
								</button>

								<div class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-600 dark:text-slate-300">
									<span id="autosync-label-{row.currency}">Auto-Sync</span>
									<Switch
										aria-labelledby="autosync-label-{row.currency}"
										checked={row.auto_sync}
										onCheckedChange={(v) => {
											row.auto_sync = Boolean(v);
											row.dirty = true;
										}}
									/>
								</div>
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

					<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-7 gap-3 pt-2 border-t border-slate-100 dark:border-slate-800 items-end">
						<div>
							<label for="rate-{row.currency}" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Rate from 1 {baseCurrency}
							</label>
							<input
								id="rate-{row.currency}"
								type="number"
								step="0.000001"
								min="0.000001"
								disabled={row.currency === baseCurrency}
								bind:value={row.rate_from_base}
								oninput={() => {
									if (row.currency !== baseCurrency) row.is_manual_override = true;
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 disabled:opacity-60"
							/>
						</div>

						<div>
							<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Markup Mode
							</span>
							<Select.Root
								type="single"
								value={row.markup_mode}
								disabled={row.currency === baseCurrency}
								onValueChange={(v) => {
									row.markup_mode = v as FXMarkupMode;
									row.dirty = true;
								}}
							>
								<Select.Trigger class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-bold text-slate-900 dark:text-slate-100 disabled:opacity-60">
									{row.markup_mode === 'percentage' ? 'Percentage %' : row.markup_mode === 'fixed' ? 'Fixed' : 'Both'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="percentage" label="Percentage %">Percentage %</Select.Item>
									<Select.Item value="fixed" label="Fixed">Fixed</Select.Item>
									<Select.Item value="both" label="Both">Both</Select.Item>
								</Select.Content>
							</Select.Root>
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
								disabled={row.currency === baseCurrency || row.markup_mode === 'fixed'}
								bind:value={row.commission_pct}
								oninput={() => {
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 disabled:opacity-50"
							/>
						</div>

						<div>
							<label for="fixed-{row.currency}" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Fixed Markup
							</label>
							<input
								id="fixed-{row.currency}"
								type="number"
								step="0.01"
								disabled={row.currency === baseCurrency || row.markup_mode === 'percentage'}
								bind:value={row.fixed_markup}
								oninput={() => {
									row.dirty = true;
								}}
								class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 disabled:opacity-50"
							/>
						</div>

						<div>
							<div class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Effective Rate Preview
							</div>
							<div class="h-9 px-2.5 rounded-xl border border-indigo-200/70 dark:border-indigo-900/60 bg-indigo-50/50 dark:bg-indigo-950/30 flex items-center text-[11px] font-mono font-black text-indigo-900 dark:text-indigo-200 truncate">
								{#if row.currency === baseCurrency}
									1.0000 (Base)
								{:else if hasSpreadDiff}
									<span>{formatRateNum(rawRateForPreview)} → {formatRateNum(effectivePreview)}</span>
								{:else}
									<span>{formatRateNum(effectivePreview)}</span>
								{/if}
							</div>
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
								class="w-full h-9 px-4 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {row.dirty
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

	<!-- Collapsible Direct Pair Rates Editor -->
	<div class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs overflow-hidden">
		<button
			type="button"
			onclick={() => (showPairPanel = !showPairPanel)}
			class="w-full flex items-center justify-between gap-3 px-4 py-3.5 text-left hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center">
					<GitBranch class="w-4 h-4" />
				</div>
				<div>
					<div class="flex items-center gap-2">
						<span class="text-sm font-black text-slate-900 dark:text-white">Direct Pair Rates</span>
						<Badge variant="outline" class="text-[10px] font-bold">{pairRows.length} pairs</Badge>
						{#if fxConversionMode === 'direct_pair'}
							<Badge class="bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30 text-[10px] font-black">
								Active Mode
							</Badge>
						{/if}
					</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						View or manually override any SRC → DST exchange rate used when Direct Pair mode is enabled (missing pairs fall back to Base Pivot).
					</p>
				</div>
			</div>
			{#if showPairPanel}
				<ChevronUp class="w-4 h-4 text-slate-400" />
			{:else}
				<ChevronDown class="w-4 h-4 text-slate-400" />
			{/if}
		</button>

		{#if showPairPanel}
			<div class="border-t border-slate-100 dark:border-slate-800 p-4 space-y-4">
				<!-- Quick Override Form -->
				<div class="grid grid-cols-1 sm:grid-cols-5 gap-3 items-end p-3 rounded-xl bg-slate-50 dark:bg-slate-950/60 border border-slate-200/70 dark:border-slate-800">
					<div>
						<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">Source</span>
						<Select.Root type="single" bind:value={newPairSrc}>
							<Select.Trigger class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-900 dark:text-slate-100">
								{(() => {
									const r = rows.find((x) => x.currency === newPairSrc);
									return r ? `${r.currency} (${r.symbol})` : newPairSrc;
								})()}
							</Select.Trigger>
							<Select.Content>
								{#each rows as r (r.currency)}
									<Select.Item value={r.currency} label={`${r.currency} (${r.symbol})`}>{r.currency} ({r.symbol})</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
					<div>
						<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">Target</span>
						<Select.Root type="single" bind:value={newPairDst}>
							<Select.Trigger class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-900 dark:text-slate-100">
								{(() => {
									const r = rows.find((x) => x.currency === newPairDst);
									return r ? `${r.currency} (${r.symbol})` : newPairDst;
								})()}
							</Select.Trigger>
							<Select.Content>
								{#each rows as r (r.currency)}
									<Select.Item value={r.currency} label={`${r.currency} (${r.symbol})`}>{r.currency} ({r.symbol})</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
					<div>
						<label for="new-pair-rate" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
							Direct Rate (1 {newPairSrc} → {newPairDst})
						</label>
						<input
							id="new-pair-rate"
							type="number"
							step="0.000001"
							min="0.000001"
							bind:value={newPairRate}
							class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-slate-100"
						/>
					</div>
					<div class="flex items-center gap-2 h-9">
						<Switch
							aria-label="Pin manual override"
							checked={newPairPinned}
							onCheckedChange={(v) => (newPairPinned = Boolean(v))}
						/>
						<span class="text-xs font-bold text-slate-600 dark:text-slate-300">Manual Pin</span>
					</div>
					<div>
						<Button
							type="button"
							size="sm"
							disabled={savingNewPair}
							onclick={createOrOverridePair}
							class="w-full h-9 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white gap-1.5 cursor-pointer"
						>
							<Save class="w-3.5 h-3.5" />
							<span>{savingNewPair ? 'Saving...' : 'Save Pair'}</span>
						</Button>
					</div>
				</div>

				<!-- Existing Pair Rates Table -->
				{#if pairRows.length === 0}
					<div class="text-center py-6 text-xs text-slate-400">
						No direct pair rates stored yet. Click "Sync Live Market Rates" or add a pair above.
					</div>
				{:else}
					<div class="grid grid-cols-1 md:grid-cols-2 gap-2.5 max-h-96 overflow-y-auto pr-1">
						{#each pairRows as pair, pIdx (`${pair.source_currency}-${pair.target_currency}`)}
							<div class="flex items-center justify-between gap-2 rounded-xl border border-slate-200/80 dark:border-slate-800 px-3 py-2 bg-slate-50/50 dark:bg-slate-950/40">
								<div class="min-w-0">
									<div class="flex items-center gap-1.5">
										<span class="text-xs font-black font-mono text-slate-900 dark:text-white">
											{pair.source_currency} → {pair.target_currency}
										</span>
										<Badge variant="outline" class="text-[9px] font-bold">
											{pair.is_manual_override ? 'Pinned' : pair.source || 'Live'}
										</Badge>
									</div>
									<div class="text-[10px] text-slate-400">
										{formatUpdated(pair.updated_at)}
									</div>
								</div>

								<div class="flex items-center gap-1.5">
									<input
										type="number"
										step="0.000001"
										min="0.000001"
										aria-label="Rate for {pair.source_currency} to {pair.target_currency}"
										bind:value={pair.rate}
										oninput={() => {
											pair.is_manual_override = true;
											pair.dirty = true;
										}}
										class="w-28 h-8 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-slate-100"
									/>
									<Button
										type="button"
										size="sm"
										disabled={!pair.dirty || pair.saving}
										onclick={() => savePairRow(pIdx)}
										class="h-8 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer {pair.dirty
											? 'bg-emerald-600 hover:bg-emerald-700 text-white'
											: 'bg-slate-100 dark:bg-slate-800 text-slate-400'}"
									>
										{pair.saving ? '...' : 'Save'}
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</div>
</div>
