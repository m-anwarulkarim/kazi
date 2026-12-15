<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Clock, RefreshCw, ShieldAlert, Save, Loader2, TrendingUp } from 'lucide-svelte';

	interface FXSchedulePayload {
		schedule_mode: string;
		interval_minutes: number;
		nasdaq_window: string;
		volatility_buffer_pct: number;
		merchant_protection_grace_hours: number;
		last_sync_at: string;
		last_nasdaq_sync_date: string;
		next_nasdaq_sync_at: string;
		next_nasdaq_sync_et_label: string;
		next_interval_sync_at: string;
	}

	interface Props {
		syncing?: boolean;
		onSyncNow?: () => Promise<void> | void;
	}

	let { syncing = false, onSyncNow }: Props = $props();

	let loading = $state(true);
	let saving = $state(false);
	let scheduleMode = $state('nasdaq_and_interval');
	let intervalMinutes = $state('120');
	let nasdaqWindow = $state('09:35');
	let volatilityBufferPct = $state('0.5');
	let graceHours = $state('24');
	let lastSyncAt = $state('');
	let nextNasdaqLabel = $state('');

	const SCHEDULE_MODES = [
		{ value: 'nasdaq_and_interval', label: 'NASDAQ Open (09:35 ET) + Periodic Interval' },
		{ value: 'nasdaq_open', label: 'NASDAQ Open Only (Mon–Fri, America/New_York)' },
		{ value: 'interval', label: 'Periodic Interval Only' },
		{ value: 'manual', label: 'Manual Sync Only' }
	];

	const INTERVAL_OPTIONS = [
		{ value: '60', label: 'Every 1 Hour' },
		{ value: '120', label: 'Every 2 Hours' },
		{ value: '240', label: 'Every 4 Hours' },
		{ value: '720', label: 'Every 12 Hours' }
	];

	async function loadSchedule() {
		loading = true;
		try {
			const res = await api.get<FXSchedulePayload>('/admin/localization/fx-schedule');
			if (res.success && res.data) {
				scheduleMode = res.data.schedule_mode || 'nasdaq_and_interval';
				intervalMinutes = String(res.data.interval_minutes || 120);
				nasdaqWindow = res.data.nasdaq_window || '09:35';
				volatilityBufferPct = String(res.data.volatility_buffer_pct ?? 0.5);
				graceHours = String(res.data.merchant_protection_grace_hours ?? 24);
				lastSyncAt = res.data.last_sync_at || '';
				nextNasdaqLabel = res.data.next_nasdaq_sync_et_label || '';
			}
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	}

	async function saveSchedule() {
		const vol = parseFloat(volatilityBufferPct);
		const grace = parseInt(graceHours, 10);
		if (!Number.isFinite(vol) || vol < 0 || vol > 15) {
			toast.error('Volatility buffer must be between 0% and 15%');
			return;
		}
		if (!Number.isFinite(grace) || grace < 1 || grace > 168) {
			toast.error('Merchant grace window must be between 1 and 168 hours');
			return;
		}
		saving = true;
		try {
			const res = await api.put<FXSchedulePayload>('/admin/localization/fx-schedule', {
				schedule_mode: scheduleMode,
				interval_minutes: parseInt(intervalMinutes, 10) || 120,
				nasdaq_window: nasdaqWindow.trim() || '09:35',
				volatility_buffer_pct: vol,
				merchant_protection_grace_hours: grace
			});
			if (res.success && res.data) {
				nextNasdaqLabel = res.data.next_nasdaq_sync_et_label || nextNasdaqLabel;
				toast.success('FX auto-sync & volatility policy saved');
			} else {
				toast.error(res.error || 'Failed to save FX schedule');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to save FX schedule');
		} finally {
			saving = false;
		}
	}

	function formatSyncTime(iso: string) {
		if (!iso) return 'Not yet synced';
		const d = new Date(iso);
		return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
	}

	onMount(loadSchedule);
</script>

<Card class="rounded-2xl border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
	<CardContent class="p-5 space-y-4">
		<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-3">
			<div class="flex items-center gap-2.5">
				<div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<TrendingUp class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">
						NASDAQ-Aligned FX Auto-Sync &amp; Volatility Policy
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						DST-aware America/New_York market-open sync, cross-currency volatility buffer, and merchant rate-drop protection window.
					</p>
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				{#if nextNasdaqLabel}
					<Badge variant="outline" class="text-[11px] font-semibold gap-1 border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300">
						<Clock class="w-3 h-3" />
						Next NASDAQ: {nextNasdaqLabel}
					</Badge>
				{/if}
				<Badge variant="outline" class="text-[11px] font-medium text-slate-600 dark:text-slate-300">
					Last Sync: {formatSyncTime(lastSyncAt)}
				</Badge>
			</div>
		</div>

		{#if loading}
			<div class="flex items-center gap-2 py-4 text-xs text-slate-400">
				<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
				Loading FX schedule settings...
			</div>
		{:else}
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
				<div class="sm:col-span-2 space-y-1">
					<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Sync Schedule Mode</span>
					<Select.Root type="single" bind:value={scheduleMode}>
						<Select.Trigger class="w-full h-9 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs">
							{SCHEDULE_MODES.find((m) => m.value === scheduleMode)?.label ?? scheduleMode}
						</Select.Trigger>
						<Select.Content>
							{#each SCHEDULE_MODES as m (m.value)}
								<Select.Item value={m.value} label={m.label}>{m.label}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>

				<div class="space-y-1">
					<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Periodic Interval</span>
					<Select.Root type="single" bind:value={intervalMinutes}>
						<Select.Trigger class="w-full h-9 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs">
							{INTERVAL_OPTIONS.find((o) => o.value === intervalMinutes)?.label ?? `${intervalMinutes} min`}
						</Select.Trigger>
						<Select.Content>
							{#each INTERVAL_OPTIONS as o (o.value)}
								<Select.Item value={o.value} label={o.label}>{o.label}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>

				<div class="space-y-1">
					<label for="fx-nasdaq-time" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">NASDAQ Open (ET)</label>
					<input
						id="fx-nasdaq-time"
						type="text"
						bind:value={nasdaqWindow}
						placeholder="09:35"
						class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="grid grid-cols-2 gap-2">
					<div class="space-y-1">
						<label for="fx-vol-buf" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Volatility %</label>
						<input
							id="fx-vol-buf"
							type="text"
							inputmode="decimal"
							bind:value={volatilityBufferPct}
							placeholder="0.5"
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						/>
					</div>
					<div class="space-y-1">
						<label for="fx-grace-hrs" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">Grace (hrs)</label>
						<input
							id="fx-grace-hrs"
							type="text"
							inputmode="numeric"
							bind:value={graceHours}
							placeholder="24"
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						/>
					</div>
				</div>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
				<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<ShieldAlert class="w-3.5 h-3.5 text-amber-500 shrink-0" />
					Volatility buffer applies only to cross-currency quotes (never same-currency GBP→GBP or BDT→BDT).
				</p>
				<div class="flex items-center gap-2">
					{#if onSyncNow}
						<Button type="button" variant="outline" size="sm" disabled={syncing} onclick={onSyncNow} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
							<RefreshCw class="w-3.5 h-3.5 {syncing ? 'animate-spin' : ''}" />
							Sync Live Rates Now
						</Button>
					{/if}
					<Button type="button" size="sm" disabled={saving} onclick={saveSchedule} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4b3de8] text-white text-xs font-bold gap-1.5 cursor-pointer">
						{#if saving}
							<Loader2 class="w-3.5 h-3.5 animate-spin" />
							Saving...
						{:else}
							<Save class="w-3.5 h-3.5" />
							Save Policy
						{/if}
					</Button>
				</div>
			</div>
		{/if}
	</CardContent>
</Card>
