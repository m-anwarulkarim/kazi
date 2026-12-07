<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Users, Plus, CheckCircle2, Loader2 } from 'lucide-svelte';

	let { onBalanceChanged }: { onBalanceChanged?: () => Promise<void> | void } = $props();

	let isBn = $derived(i18n.isBangla);
	let splits = $state<any[]>([]);
	let loading = $state(true);

	let createOpen = $state(false);
	let title = $state('');
	let totalBdt = $state(1200);
	let membersRaw = $state('');
	let creating = $state(false);
	let payingId = $state<string | null>(null);

	async function loadSplits() {
		loading = true;
		try {
			const res = await api.get<any[]>('/wallet/bill-splits');
			if (res.success && Array.isArray(res.data)) splits = res.data;
		} finally {
			loading = false;
		}
	}

	async function createSplit(e: SubmitEvent) {
		e.preventDefault();
		const memberPhones = membersRaw
			.split(/[,;\n]/)
			.map((s) => s.trim())
			.filter(Boolean);
		if (!title.trim() || memberPhones.length === 0) {
			toast.error(t('ui_title_and_at_least_1_friend_phone_email_re'));
			return;
		}
		creating = true;
		try {
			const res = await api.post('/wallet/bill-splits', {
				title: title.trim(),
				total_bdt: Number(totalBdt),
				split_type: 'equal',
				member_phones: memberPhones
			});
			if (res.success) {
				toast.success(t('ui_bill_split_request_sent'));
				createOpen = false;
				title = '';
				membersRaw = '';
				await loadSplits();
			} else toast.error(res.error || 'Failed');
		} catch (err: any) {
			toast.error(err?.message || 'Could not create split');
		} finally {
			creating = false;
		}
	}

	async function payMyShare(splitId: string) {
		payingId = splitId;
		try {
			const res = await api.post(`/wallet/bill-splits/${splitId}/pay`, {});
			if (res.success) {
				toast.success(t('ui_share_paid_from_wallet'));
				await Promise.all([loadSplits(), onBalanceChanged?.()]);
			} else toast.error(res.error || 'Payment failed');
		} catch (err: any) {
			toast.error(err?.message || 'Payment failed');
		} finally {
			payingId = null;
		}
	}

	onMount(loadSplits);
</script>

<div class="space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Users class="w-5 h-5 text-[#00EB79]" />
				{t('ui_group_expense_bill_splitting')}
			</h2>
			<p class="text-xs text-slate-500">{t('ui_split_meals_or_group_bills_equally_and_set')}</p>
		</div>
		<Button size="sm" onclick={() => (createOpen = true)} class="rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-xs h-10 px-4 cursor-pointer">
			<Plus class="w-4 h-4 mr-1.5" />
			{t('ui_split_a_bill')}
		</Button>
	</div>

	{#if loading}
		<div class="py-10 flex justify-center"><Loader2 class="w-6 h-6 animate-spin text-[#00EB79]" /></div>
	{:else if splits.length === 0}
		<Card class="rounded-2xl border-dashed border-slate-300 dark:border-slate-700">
			<CardContent class="p-8 text-center text-xs text-slate-500">
				{t('ui_no_bill_splits_yet_click_above_to_split_an')}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-3">
			{#each splits as sp (sp.id)}
				{@const myPending = sp.members?.find((m: any) => m.is_me && m.status !== 'paid')}
				<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 dark:bg-slate-900">
					<CardContent class="p-4 space-y-3 text-xs">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<div>
								<h3 class="font-black text-sm text-slate-900 dark:text-white">{sp.title}</h3>
								<p class="text-[11px] text-slate-500">{t('ui_created_by')} {sp.creator_name}</p>
							</div>
							<div class="flex items-center gap-2">
								<span class="font-mono font-black text-base text-slate-900 dark:text-white">{formatPrice(sp.total_bdt)}</span>
								<Badge class={sp.status === 'settled' ? 'bg-emerald-100 text-emerald-700 text-[10px]' : 'bg-amber-100 text-amber-800 text-[10px]'}>
									{sp.status}
								</Badge>
							</div>
						</div>

						<div class="flex flex-wrap gap-2">
							{#each sp.members || [] as mem}
								<div class="px-3 py-1.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200/70 dark:border-white/10 flex items-center gap-2">
									<span class="font-bold text-slate-800 dark:text-white">{mem.member_name}</span>
									<span class="font-mono text-emerald-600 dark:text-[#00EB79]">৳{mem.share_bdt}</span>
									{#if mem.status === 'paid'}
										<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
									{:else}
										<span class="text-[10px] text-amber-600 font-bold">Pending</span>
									{/if}
								</div>
							{/each}
						</div>

						{#if myPending}
							<div class="pt-2 border-t border-slate-100 dark:border-white/10 flex justify-end">
								<Button size="sm" disabled={payingId === sp.id} onclick={() => payMyShare(sp.id)} class="rounded-xl bg-[#00EB79] text-[#04110D] font-black text-xs cursor-pointer">
									{#if payingId === sp.id}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
									{isBn ? `আমার অংশ ৳${myPending.share_bdt} পরিশোধ করুন` : `Pay My Share (৳${myPending.share_bdt})`}
								</Button>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>

<Dialog.Root bind:open={createOpen}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-950">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black">{t('ui_create_equal_bill_split')}</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={createSplit} class="space-y-4 pt-2 text-xs">
			<div>
				<label for="bs-ttl" class="font-bold block mb-1">{t('ui_expense_title')}</label>
				<input id="bs-ttl" required bind:value={title} placeholder={t('ui_e_g_friday_dinner')} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm" />
			</div>
			<div>
				<label for="bs-amt" class="font-bold block mb-1">{t('ui_total_bill')}</label>
				<input id="bs-amt" type="number" min="10" required bind:value={totalBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-bold" />
			</div>
			<div>
				<label for="bs-mem" class="font-bold block mb-1">{t('ui_friend_phones_or_emails_comma_separated')}</label>
				<textarea id="bs-mem" rows="2" required bind:value={membersRaw} placeholder="017XXXXXXXX, friend@example.com" class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono"></textarea>
			</div>
			<div class="flex justify-end gap-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (createOpen = false)} class="rounded-xl text-xs font-bold cursor-pointer">{t('p4_cancel')}</Button>
				<Button type="submit" disabled={creating} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer">{t('ui_create_split')}</Button>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
