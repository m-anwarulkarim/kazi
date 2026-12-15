<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, AlertTriangle, RefreshCw, Lock, CheckCircle2, Loader2 } from 'lucide-svelte';

	interface MerchantFxProtection {
		merchant_id: string;
		policy: 'protect_drop' | 'auto_sync' | 'manual_lock';
		base_currency: string;
		settlement_currency: string;
		recorded_rate: number;
		latest_live_rate: number;
		drop_pct: number;
		drop_alert_active: boolean;
		protected_until?: string | null;
		last_decision?: string;
		updated_at?: string;
	}

	let loading = $state(true);
	let savingPolicy = $state(false);
	let submittingDecision = $state(false);
	let protection = $state<MerchantFxProtection | null>(null);
	let nextNasdaqLabel = $state('');

	const POLICY_OPTIONS = [
		{ value: 'protect_drop', label: 'Protect Against Intra-Day Rate Drops (Recommended)' },
		{ value: 'auto_sync', label: 'Auto-Sync Live Market Rate Always' }
	];

	async function loadStatus() {
		loading = true;
		try {
			const res = await api.get<{
				protection?: MerchantFxProtection;
				fx_schedule?: { next_nasdaq_sync_et_label?: string };
			}>('/restaurants/my/fx-protection');
			if (res.success && res.data?.protection) {
				protection = res.data.protection;
				nextNasdaqLabel = res.data.fx_schedule?.next_nasdaq_sync_et_label || '';
			}
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	}

	async function handlePolicyChange(nextPolicy: string) {
		if (!protection || nextPolicy === protection.policy) return;
		savingPolicy = true;
		try {
			const res = await api.put<MerchantFxProtection>('/restaurants/my/fx-protection', {
				policy: nextPolicy
			});
			if (res.success && res.data) {
				protection = res.data;
				toast.success('FX rate protection policy updated');
			} else {
				toast.error(res.error || 'Failed to update FX policy');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to update FX policy');
		} finally {
			savingPolicy = false;
		}
	}

	async function handleDecision(action: 'keep_recorded' | 'adopt_live') {
		submittingDecision = true;
		try {
			const res = await api.post<MerchantFxProtection>('/restaurants/my/fx-protection/decision', {
				action
			});
			if (res.success && res.data) {
				protection = res.data;
				toast.success(
					action === 'keep_recorded'
						? 'Locked your recorded rate for the protection grace window'
						: 'Adopted the latest live market FX rate'
				);
			} else {
				toast.error(res.error || 'Failed to apply FX decision');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to apply FX decision');
		} finally {
			submittingDecision = false;
		}
	}

	function formatUntil(iso?: string | null) {
		if (!iso) return '';
		const d = new Date(iso);
		return Number.isNaN(d.getTime()) ? '' : d.toLocaleString();
	}

	onMount(loadStatus);
</script>

<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
		<div class="flex items-center gap-2.5">
			<div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
				<ShieldCheck class="w-4 h-4" />
			</div>
			<div>
				<h3 class="text-sm font-black text-slate-900 dark:text-white">
					Settlement Currency &amp; FX Rate-Drop Protection
				</h3>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					Shield your store margin from sudden intra-day FX drops during NASDAQ-aligned rate syncs.
				</p>
			</div>
		</div>
		{#if protection}
			<Badge class="bg-emerald-600 text-white font-mono text-xs px-2.5 py-1">
				Native Currency: {protection.settlement_currency}
			</Badge>
		{/if}
	</div>

	{#if loading}
		<div class="flex items-center gap-2 py-4 text-xs text-slate-400">
			<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
			Loading FX protection status...
		</div>
	{:else if protection}
		{#if protection.drop_alert_active}
			<div class="rounded-xl border border-amber-300 dark:border-amber-500/40 bg-amber-50 dark:bg-amber-950/35 p-4 space-y-3">
				<div class="flex items-start gap-2.5">
					<AlertTriangle class="w-5 h-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
					<div class="space-y-1">
						<div class="text-xs font-black text-amber-900 dark:text-amber-200">
							FX Rate-Drop Protection Active (-{protection.drop_pct.toFixed(2)}%)
						</div>
						<p class="text-[11px] text-amber-800 dark:text-amber-300 leading-relaxed">
							The live {protection.base_currency} → {protection.settlement_currency} rate dropped from your recorded rate
							<strong class="font-mono">{protection.recorded_rate.toFixed(4)}</strong> to
							<strong class="font-mono">{protection.latest_live_rate.toFixed(4)}</strong>.
							Your recorded rate is protected{#if protection.protected_until} until <strong>{formatUntil(protection.protected_until)}</strong>{/if}.
						</p>
					</div>
				</div>
				<div class="flex flex-wrap items-center gap-2">
					<Button
						type="button"
						size="sm"
						disabled={submittingDecision}
						onclick={() => handleDecision('keep_recorded')}
						class="rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
					>
						<Lock class="w-3.5 h-3.5" />
						Keep Recorded Rate ({protection.recorded_rate.toFixed(4)})
					</Button>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={submittingDecision}
						onclick={() => handleDecision('adopt_live')}
						class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
					>
						<RefreshCw class="w-3.5 h-3.5" />
						Adopt New Live Rate ({protection.latest_live_rate.toFixed(4)})
					</Button>
				</div>
			</div>
		{/if}

		<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 p-3">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Recorded Operational Rate</div>
				<div class="text-base font-black font-mono text-slate-900 dark:text-white mt-0.5">
					1 {protection.base_currency} = {protection.recorded_rate.toFixed(4)} {protection.settlement_currency}
				</div>
			</div>
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 p-3">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Latest Live Market Rate</div>
				<div class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
					1 {protection.base_currency} = {protection.latest_live_rate.toFixed(4)} {protection.settlement_currency}
				</div>
			</div>
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 p-3">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">Status</div>
				<div class="mt-1 flex items-center gap-1.5 text-xs font-bold {protection.drop_alert_active ? 'text-amber-600 dark:text-amber-400' : 'text-emerald-600 dark:text-emerald-400'}">
					<CheckCircle2 class="w-4 h-4 shrink-0" />
					<span>{protection.drop_alert_active ? 'Protected (Action Available)' : 'In Sync'}</span>
				</div>
				{#if nextNasdaqLabel}
					<div class="text-[10px] text-slate-400 mt-0.5">Next NASDAQ sync: {nextNasdaqLabel}</div>
				{/if}
			</div>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
			<div class="w-full sm:w-80 space-y-1">
				<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300">FX Sync Preference</span>
				<Select.Root
					type="single"
					value={protection.policy}
					onValueChange={(v) => handlePolicyChange(v)}
					disabled={savingPolicy}
				>
					<Select.Trigger class="w-full h-9 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs">
						{POLICY_OPTIONS.find((o) => o.value === protection?.policy)?.label ?? protection.policy}
					</Select.Trigger>
					<Select.Content>
						{#each POLICY_OPTIONS as opt (opt.value)}
							<Select.Item value={opt.value} label={opt.label}>{opt.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>
		</div>
	{/if}
</div>
