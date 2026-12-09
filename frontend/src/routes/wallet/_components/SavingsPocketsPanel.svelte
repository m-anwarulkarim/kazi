<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { PiggyBank, Plus, Lock, Unlock, ArrowDownToLine, ArrowUpFromLine, Sparkles, Trash2, Loader2, Gem, GraduationCap, HeartPulse, House, Plane, ShoppingCart, Smartphone, Target } from 'lucide-svelte';

	let { onBalanceChanged }: { onBalanceChanged?: () => Promise<void> | void } = $props();

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let pockets = $state<any[]>([]);
	let totalSavedBdt = $state(0);

	// Round-up config
	let roundUpEnabled = $state(false);
	let roundUpPocketId = $state('');
	let roundUpNearest = $state(10);
	let savingRoundUp = $state(false);
	let sweeping = $state(false);

	// Create pocket modal
	let createOpen = $state(false);
	let creating = $state(false);
	let newName = $state('');
	let newEmoji = $state('target');
	let newGoalBdt = $state(5000);
	let newTargetDate = $state('');

	// Transfer modal
	let transferTarget = $state<any>(null);
	let transferDir = $state<'deposit' | 'withdraw'>('deposit');
	let transferAmt = $state(200);
	let transferring = $state(false);

	// Delete pocket confirm
	let deleteTarget = $state<any>(null);
	let deleting = $state(false);

	const POCKET_ICONS: Record<string, any> = {
		target: Target,
		health: HeartPulse,
		travel: Plane,
		gadget: Smartphone,
		education: GraduationCap,
		wedding: Gem,
		shopping: ShoppingCart,
		home: House
	};
	const EMOJIS = Object.keys(POCKET_ICONS);
	// Pockets created before the icon switch still carry an emoji string.
	const pocketIcon = (key: string) => POCKET_ICONS[key] ?? Target;

	async function loadSavings() {
		loading = true;
		try {
			const res = await api.get<any>('/wallet/savings');
			if (res.success && res.data) {
				pockets = res.data.pockets || [];
				totalSavedBdt = Number(res.data.total_saved_bdt || 0);
				roundUpEnabled = !!res.data.round_up_enabled;
				roundUpPocketId = res.data.round_up_pocket_id || '';
				roundUpNearest = Number(res.data.round_up_nearest_bdt || 10);
			}
		} finally {
			loading = false;
		}
	}

	async function createPocket(e: SubmitEvent) {
		e.preventDefault();
		if (!newName.trim()) return;
		creating = true;
		try {
			const res = await api.post('/wallet/savings', {
				name: newName.trim(),
				emoji: newEmoji,
				goal_bdt: Number(newGoalBdt || 0),
				target_date: newTargetDate
			});
			if (res.success) {
				toast.success('Savings pocket created!');
				createOpen = false;
				newName = '';
				await loadSavings();
			} else toast.error(res.error || 'Failed');
		} finally {
			creating = false;
		}
	}

	async function submitTransfer(e: SubmitEvent) {
		e.preventDefault();
		if (!transferTarget) return;
		transferring = true;
		try {
			const res = await api.post(`/wallet/savings/${transferTarget.id}/transfer`, {
				direction: transferDir,
				amount_bdt: Number(transferAmt)
			});
			if (res.success) {
				toast.success(transferDir === 'deposit' ? ('Deposited to savings!') : ('Withdrawn to wallet!'));
				transferTarget = null;
				await Promise.all([loadSavings(), onBalanceChanged?.()]);
			} else toast.error(res.error || 'Transfer failed');
		} catch (err: any) {
			toast.error(err?.message || 'Transfer failed');
		} finally {
			transferring = false;
		}
	}

	async function toggleLock(p: any) {
		const res = await api.patch(`/wallet/savings/${p.id}/lock`, {});
		if (res.success) {
			p.is_locked = !p.is_locked;
			toast.success(p.is_locked ? ('Pocket locked') : ('Pocket unlocked'));
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/wallet/savings/${deleteTarget.id}`);
			if (res.success) {
				toast.success('Pocket closed and refunded to wallet');
				deleteTarget = null;
				await Promise.all([loadSavings(), onBalanceChanged?.()]);
			}
		} finally {
			deleting = false;
		}
	}

	async function saveRoundUp() {
		savingRoundUp = true;
		try {
			const res = await api.put('/wallet/roundup', {
				round_up_enabled: roundUpEnabled,
				round_up_pocket_id: roundUpPocketId,
				round_up_nearest_bdt: Number(roundUpNearest)
			});
			if (res.success) toast.success('Round-Up settings saved');
			else toast.error(res.error || 'Failed');
		} finally {
			savingRoundUp = false;
		}
	}

	async function sweepRoundUp() {
		sweeping = true;
		try {
			const res = await api.post<{ swept_bdt: number }>('/wallet/roundup/sweep', {});
			if (res.success) {
				toast.success(res.message || ('Round-up complete!'));
				await Promise.all([loadSavings(), onBalanceChanged?.()]);
			} else toast.error(res.error || 'Nothing to round up');
		} catch (e: any) {
			toast.error(e?.message || 'Round-up failed');
		} finally {
			sweeping = false;
		}
	}

	onMount(loadSavings);
</script>

<div class="space-y-5">
	<!-- Summary & Action Banner -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white p-5">
		<div>
			<p class="text-[11px] uppercase tracking-wider text-white/75 font-bold flex items-center gap-1.5">
				<PiggyBank class="w-4 h-4 text-[#00EB79]" />
				{'Total Goal Savings'}
			</p>
			<p class="text-2xl sm:text-3xl font-black font-mono text-[#00EB79] mt-0.5">{formatPrice(totalSavedBdt)}</p>
		</div>
		<Button size="sm" onclick={() => (createOpen = true)} class="rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-xs h-10 px-4 cursor-pointer shrink-0">
			<Plus class="w-4 h-4 mr-1.5" />
			{'New Savings Pocket'}
		</Button>
	</div>

	{#if loading}
		<div class="py-10 flex justify-center"><Loader2 class="w-6 h-6 animate-spin text-[#00EB79]" /></div>
	{:else if pockets.length === 0}
		<Card class="rounded-2xl border-dashed border-slate-300 dark:border-slate-700">
			<CardContent class="p-8 text-center space-y-2">
				<p class="text-sm font-bold text-slate-800 dark:text-white">{'No savings pockets created yet'}</p>
				<p class="text-xs text-slate-500">{'Create dedicated goal pockets to save money safely from your wallet.'}</p>
			</CardContent>
		</Card>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			{#each pockets as p (p.id)}
				{@const pct = p.goal_bdt > 0 ? Math.min(100, Math.round((p.balance_bdt / p.goal_bdt) * 100)) : 0}
				{@const PocketIcon = pocketIcon(p.emoji)}
				<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 dark:bg-slate-900">
					<CardContent class="p-4 space-y-3 text-xs">
						<div class="flex items-start justify-between gap-2">
							<div class="flex items-center gap-2.5">
								<span class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center">
									<PocketIcon class="h-5 w-5" strokeWidth={1.9} aria-hidden="true" />
								</span>
								<div>
									<h3 class="font-black text-sm text-slate-900 dark:text-white">{p.name}</h3>
									<p class="text-[11px] text-slate-500">
										{p.goal_bdt > 0 ? `${'Goal'}: ${formatCurrency(p.goal_bdt, country.current)}` : ('Flexible Goal')}
									</p>
								</div>
							</div>
							<div class="text-right">
								<span class="font-mono font-black text-base text-emerald-600 dark:text-[#00EB79]">{formatCurrency(p.balance_bdt, country.current)}</span>
								{#if p.is_locked}
									<Badge class="ml-1 bg-amber-100 text-amber-800 border-amber-200 text-[9px]"><Lock class="w-2.5 h-2.5 mr-0.5" /> Locked</Badge>
								{/if}
							</div>
						</div>

						{#if p.goal_bdt > 0}
							<div class="space-y-1">
								<div class="w-full h-2 rounded-full bg-slate-100 dark:bg-white/10 overflow-hidden">
									<div class="h-full rounded-full bg-gradient-to-r from-emerald-500 to-[#00EB79]" style={`width:${pct}%`}></div>
								</div>
								<p class="text-[10px] text-right font-bold text-slate-500">{pct}%</p>
							</div>
						{/if}

						<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-100 dark:border-white/10">
							<div class="flex items-center gap-1.5">
								<Button
									size="sm"
									onclick={() => { transferTarget = p; transferDir = 'deposit'; transferAmt = 200; }}
									class="h-8 rounded-lg bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold text-[11px] cursor-pointer"
								>
									<ArrowDownToLine class="w-3 h-3 mr-1" /> {'Deposit'}
								</Button>
								<Button
									size="sm"
									variant="outline"
									disabled={p.is_locked || p.balance_bdt < 10}
									onclick={() => { transferTarget = p; transferDir = 'withdraw'; transferAmt = Math.min(200, p.balance_bdt); }}
									class="h-8 rounded-lg text-[11px] font-bold cursor-pointer"
								>
									<ArrowUpFromLine class="w-3 h-3 mr-1" /> {'Withdraw'}
								</Button>
							</div>

							<div class="flex items-center gap-1">
								<button type="button" onclick={() => toggleLock(p)} class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-white/10 text-slate-500 cursor-pointer" title={p.is_locked ? 'Unlock' : 'Lock'}>
									{#if p.is_locked}<Unlock class="w-4 h-4 text-amber-600" />{:else}<Lock class="w-4 h-4" />{/if}
								</button>
								<button type="button" onclick={() => (deleteTarget = p)} class="p-1.5 rounded-lg hover:bg-rose-50 text-rose-500 cursor-pointer" title="Close & Refund">
									<Trash2 class="w-4 h-4" />
								</button>
							</div>
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}

	<!-- Round-Up Micro-Savings Card -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 dark:bg-slate-900">
		<CardHeader class="pb-2">
			<CardTitle class="text-sm font-black flex items-center gap-2 text-slate-900 dark:text-white">
				<Sparkles class="w-4 h-4 text-[#00EB79]" />
				{'Auto Round-Up Micro-Savings'}
			</CardTitle>
		</CardHeader>
		<CardContent class="space-y-3 text-xs">
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3 items-end">
				<div>
					<label for="ru-pocket" class="font-bold block mb-1 text-slate-600 dark:text-slate-300">{'Target Pocket'}</label>
					<select id="ru-pocket" bind:value={roundUpPocketId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs">
						<option value="">{'Choose pocket'}</option>
						{#each pockets as p}
							<option value={p.id}>{p.name}</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="ru-unit" class="font-bold block mb-1 text-slate-600 dark:text-slate-300">{'Round Up Nearest'}</label>
					<select id="ru-unit" bind:value={roundUpNearest} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold">
						<option value={10}>{formatCurrency(10, country.current)}</option>
						<option value={50}>{formatCurrency(50, country.current)}</option>
						<option value={100}>{formatCurrency(100, country.current)}</option>
					</select>
				</div>
				<label class="flex items-center gap-2 h-10 font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
					<input type="checkbox" bind:checked={roundUpEnabled} class="rounded" />
					{'Enable Auto Round-Up'}
				</label>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-2 pt-2">
				<Button variant="outline" size="sm" disabled={savingRoundUp} onclick={saveRoundUp} class="rounded-xl text-xs font-bold cursor-pointer">
					{savingRoundUp ? '...' : ('Save Round-Up Rule')}
				</Button>
				<Button size="sm" disabled={sweeping || !roundUpPocketId} onclick={sweepRoundUp} class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					{#if sweeping}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
					{'Sweep Spare Change Now'}
				</Button>
			</div>
		</CardContent>
	</Card>
</div>

<!-- Create Pocket Modal -->
<Dialog.Root bind:open={createOpen}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black">{'New Savings Pocket'}</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={createPocket} class="space-y-4 pt-2 text-xs">
			<div class="flex flex-wrap gap-2">
				{#each EMOJIS as em}
					{@const EmIcon = pocketIcon(em)}
					<button type="button" onclick={() => (newEmoji = em)} aria-label={em} aria-pressed={newEmoji === em} class={`w-9 h-9 rounded-xl border cursor-pointer flex items-center justify-center transition ${newEmoji === em ? 'border-[#00EB79] bg-[#00EB79]/15 text-[#00EB79]' : 'border-slate-200 dark:border-white/10 text-slate-500 hover:text-slate-700 dark:hover:text-white'}`}>
						<EmIcon class="h-4 w-4" strokeWidth={1.9} aria-hidden="true" />
					</button>
				{/each}
			</div>
			<div>
				<label for="sp-nm" class="font-bold block mb-1">{'Pocket Name *'}</label>
				<input id="sp-nm" required bind:value={newName} placeholder={'e.g. Emergency Fund'} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm" />
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label for="sp-gl" class="font-bold block mb-1">{t('ui_goal_amount')}</label>
					<input id="sp-gl" type="number" min="0" bind:value={newGoalBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm" />
				</div>
				<div>
					<label for="sp-dt" class="font-bold block mb-1">{'Target Date'}</label>
					<input id="sp-dt" type="date" bind:value={newTargetDate} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm" />
				</div>
			</div>
			<div class="flex justify-end gap-2 pt-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (createOpen = false)} class="rounded-xl text-xs font-bold cursor-pointer">{'Cancel'}</Button>
				<Button type="submit" disabled={creating} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer">{'Create'}</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Deposit / Withdraw Modal -->
<Dialog.Root open={!!transferTarget} onOpenChange={(v) => !v && (transferTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black">
				{transferTarget?.name} — {transferDir === 'deposit' ? ('Deposit to Pocket') : ('Withdraw to Wallet')}
			</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={submitTransfer} class="space-y-4 pt-2 text-xs">
			<div>
				<label for="tr-amt" class="font-bold block mb-1">{t('ui_amount_6')}</label>
				<input id="tr-amt" type="number" min="10" step="1" required bind:value={transferAmt} class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-base font-bold" />
			</div>
			<div class="flex justify-end gap-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (transferTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">{'Cancel'}</Button>
				<Button type="submit" disabled={transferring} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer">
					{#if transferring}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
					{'Confirm'}
				</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Close Pocket Confirmation Modal -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black">{'Close Savings Pocket?'}</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 pt-1">
				{`Closing "${deleteTarget?.name}" will refund its balance of ${formatCurrency(deleteTarget?.balance_bdt || 0, country.current)} back to your main Wallet.`}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-3">
			<Button variant="outline" size="sm" onclick={() => (deleteTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">{'Cancel'}</Button>
			<Button variant="destructive" size="sm" disabled={deleting} onclick={confirmDelete} class="rounded-xl text-xs font-bold cursor-pointer">{'Close & Refund'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
