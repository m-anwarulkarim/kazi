<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { RefreshCw, Loader2, Check, X } from 'lucide-svelte';
	import { bdt } from '$lib/utils/finance-ui';

	interface Deposit {
		id: string; driver_id: string; amount: number; received_amount?: number; method: string; reference: string;
		status: string; admin_note?: string; confirmed_at?: string; created_at: string; driver_name?: string; driver_phone?: string;
	}

	const isBn = $derived(i18n.isBangla);
	let status = $state<'pending' | 'confirmed' | 'rejected' | 'all'>('pending');
	let items = $state<Deposit[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let busy = $state<string | null>(null);
	let modal = $state<{ d: Deposit; mode: 'confirm' | 'reject' } | null>(null);
	let receivedTaka = $state('');
	let note = $state('');

	async function load() {
		loading = true; error = null;
		try {
			const q = status === 'all' ? '' : `?status=${status}`;
			const res = await api.get<Deposit[]>(`/admin/cash-deposits${q}`);
			if (res.success && Array.isArray(res.data)) items = res.data;
			else error = res.error || res.message || (t('could_not_load'));
		} catch (e) { error = e instanceof Error ? e.message : String(e); }
		finally { loading = false; }
	}

	function open(d: Deposit, mode: 'confirm' | 'reject') {
		modal = { d, mode };
		receivedTaka = (d.amount / 100).toFixed(2);
		note = '';
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!modal) return;
		const { d, mode } = modal;
		busy = d.id;
		try {
			let res;
			if (mode === 'confirm') {
				const paisa = Math.round(parseFloat(receivedTaka) * 100);
				if (!Number.isFinite(paisa) || paisa <= 0) { toast.error(t('enter_a_valid_amount')); return; }
				res = await api.post(`/admin/cash-deposits/${d.id}/confirm`, { received_amount: paisa, note });
			} else {
				if (note.trim().length < 2) { toast.error(t('enter_a_reason')); return; }
				res = await api.post(`/admin/cash-deposits/${d.id}/reject`, { note });
			}
			if (res.success) {
				toast.success(mode === 'confirm' ? (t('deposit_confirmed')) : (t('deposit_rejected')));
				modal = null;
				await load();
			} else toast.error(res.error || res.message || 'Failed');
		} catch (err) { toast.error(err instanceof Error ? err.message : 'Failed'); }
		finally { busy = null; }
	}

	const badge = (s: string) => s === 'confirmed' ? 'border-emerald-200 text-emerald-700' : s === 'rejected' || s === 'cancelled' ? 'border-rose-200 text-rose-700' : 'border-amber-200 text-amber-700';

	onMount(load);
</script>

<svelte:head><title>{t('rider_cash_deposits_48')} — KAZI Admin</title></svelte:head>

<div class="p-4 sm:p-6 space-y-5 max-w-5xl mx-auto">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('rider_cash_deposit_requests')}</h1>
			<p class="text-xs text-slate-500">{t('confirming_reduces_the_cash_liability_the_rider_ho')}</p>
		</div>
		<div class="flex items-center gap-2">
			<div class="inline-flex rounded-md border border-slate-200 dark:border-slate-700 overflow-hidden text-xs">
				{#each [['pending', t('ref_tab_pending')], ['confirmed', t('status_confirmed')], ['rejected', t('ref_tab_rejected')], ['all', t('ref_tab_all')]] as [k, l]}
					<button class="px-3 py-1.5 font-bold {status === k ? 'bg-emerald-600 text-white' : ''}" onclick={() => { status = k as typeof status; load(); }}>{l}</button>
				{/each}
			</div>
			<Button variant="outline" size="sm" onclick={load} disabled={loading}><RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" /></Button>
		</div>
	</div>

	{#if loading && items.length === 0}
		<div class="flex items-center justify-center py-16 text-slate-500"><Loader2 class="w-5 h-5 animate-spin mr-2" />{t('loading_1')}</div>
	{:else if error}
		<Card><CardContent class="p-6 text-sm text-rose-600">{error}</CardContent></Card>
	{:else if items.length === 0}
		<Card><CardContent class="p-8 text-center text-sm text-slate-500">{t('no_requests')}</CardContent></Card>
	{:else}
		<Card><CardContent class="p-0 divide-y divide-slate-100 dark:divide-slate-800">
			{#each items as d (d.id)}
				<div class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="min-w-0 space-y-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="text-sm font-bold">{d.driver_name || 'Rider'}</span>
							{#if d.driver_phone}<span class="text-xs text-slate-500">{d.driver_phone}</span>{/if}
							<Badge variant="outline" class="text-[10px] {badge(d.status)}">{d.status}</Badge>
						</div>
						<div class="text-xs text-slate-600 dark:text-slate-300">{bdt(d.amount)} · {d.method} · <span class="font-mono">{d.reference}</span></div>
						<div class="text-[11px] text-slate-400">{new Date(d.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-GB')}{#if d.received_amount != null} · {t('received')} {bdt(d.received_amount)}{/if}{#if d.admin_note} · {d.admin_note}{/if}</div>
					</div>
					{#if d.status === 'pending'}
						<div class="flex gap-2 shrink-0">
							<Button size="sm" onclick={() => open(d, 'confirm')} disabled={busy === d.id}><Check class="w-3.5 h-3.5 mr-1" />{t('confirm')}</Button>
							<Button size="sm" variant="outline" onclick={() => open(d, 'reject')} disabled={busy === d.id}><X class="w-3.5 h-3.5 mr-1" />{t('ref_btn_reject')}</Button>
						</div>
					{/if}
				</div>
			{/each}
		</CardContent></Card>
	{/if}
</div>

{#if modal}
	<div class="fixed inset-0 z-50 bg-slate-950/60 flex items-center justify-center p-4" role="dialog" aria-modal="true">
		<form class="bg-white dark:bg-slate-900 rounded-xl p-5 w-full max-w-sm space-y-3" onsubmit={submit}>
			<h3 class="font-bold">{modal.mode === 'confirm' ? (t('confirm_deposit')) : (t('reject_deposit'))} — {modal.d.driver_name || 'Rider'}</h3>
			{#if modal.mode === 'confirm'}
				<label class="block text-xs font-semibold">{isBn ? 'গৃহীত টাকা (৳)' : 'Received amount (৳)'}
					<input class="mt-1 w-full rounded-md border border-slate-300 dark:border-slate-600 bg-transparent px-3 py-2 text-sm" inputmode="decimal" bind:value={receivedTaka} />
				</label>
			{/if}
			<label class="block text-xs font-semibold">{modal.mode === 'confirm' ? (t('note_optional')) : (t('minv_field_reason'))}
				<input class="mt-1 w-full rounded-md border border-slate-300 dark:border-slate-600 bg-transparent px-3 py-2 text-sm" bind:value={note} maxlength="500" />
			</label>
			<div class="flex justify-end gap-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (modal = null)}>{t('cancel')}</Button>
				<Button type="submit" size="sm" disabled={busy !== null}>{#if busy}<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />{/if}{t('submit')}</Button>
			</div>
		</form>
	</div>
{/if}
