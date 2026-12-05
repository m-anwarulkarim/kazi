<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { tr } from '../../_lib/format';
	import ConfirmDialog from '../../_components/ConfirmDialog.svelte';
	import { km, type FeeEstimate, type ReviewSummary } from '../shared';

	let {
		open,
		busy,
		summary,
		estimate,
		estimating,
		money,
		onconfirm,
		oncancel
	}: {
		open: boolean;
		busy: boolean;
		summary: ReviewSummary;
		estimate: FeeEstimate | null;
		estimating: boolean;
		money: (v: unknown) => string;
		onconfirm: () => void;
		oncancel: () => void;
	} = $props();

	const rows = $derived<Array<[string, string, string?]>>([
		[t('otype_pickup'), summary.store],
		[t('ref_col_customer'), `${summary.receiver} · ${summary.phone}`],
		[t('dropoff_155'), summary.address, summary.pinMayNotMatch ? tr('Check that the pin matches this address.', 'পিন এই ঠিকানার সঙ্গে মিলছে কি না দেখে নিন।') : undefined],
		[t('co_step_payment'), summary.cashToCollect === null ? tr('Already paid — no cash', 'আগেই পরিশোধ — নগদ নেই') : `${t('rider_collects')} ${money(summary.cashToCollect)}`],
		[t('parcel'), `${summary.parcel} · ${summary.vehicle}`],
		...(summary.scheduledLabel ? ([[tr('Pickup time', 'পিকআপের সময়'), summary.scheduledLabel]] as Array<[string, string]>) : []),
		...(summary.notes ? ([[t('note_33'), summary.notes]] as Array<[string, string]>) : []),
		[t('assigned_rider'), summary.rider]
	]);
</script>

<ConfirmDialog
	{open}
	tone="info"
	{busy}
	title={t('review_and_book')}
	confirmLabel={summary.scheduledLabel ? tr('Schedule delivery', 'ডেলিভারি শিডিউল করুন') : tr('Send delivery', 'ডেলিভারি পাঠান')}
	cancelLabel={t('co_edit')}
	{onconfirm}
	{oncancel}
>
	<dl class="divide-y rounded-xl border text-xs">
		{#each rows as [k, v, warn] (k)}
			<div class="flex justify-between gap-3 p-3">
				<dt class="shrink-0 text-muted-foreground">{k}</dt>
				<dd class="text-right font-bold">
					{v}
					{#if warn}<span class="block text-[11px] font-semibold text-amber-700">{warn}</span>{/if}
				</dd>
			</div>
		{/each}
		<div class="flex justify-between gap-3 bg-primary/5 p-3">
			<dt class="shrink-0 font-bold text-muted-foreground">{t('delivery_fee_7')}</dt>
			<dd class="text-right font-mono font-black">
				{#if estimate}
					{money(estimate.delivery_fee_bdt)}<span class="font-sans font-semibold text-muted-foreground"> · {km(Number(estimate.distance_km))}</span>
				{:else if estimating}
					{t('calculating_11')}
				{:else}
					<span class="font-sans font-semibold text-muted-foreground">{t('shown_after_booking')}</span>
				{/if}
			</dd>
		</div>
	</dl>
	<p class="text-[11px] text-muted-foreground">
		{summary.scheduledLabel
			? tr('A delivery partner is assigned shortly before the pickup time.', 'পিকআপের সময়ের একটু আগে কুরিয়ার / ডেলিভারি বয় নির্ধারিত হবে।')
			: tr('The nearest online delivery partner is assigned right away after you confirm.', 'কনফার্ম করলেই কাছের অনলাইন কুরিয়ার / ডেলিভারি বয়কে সঙ্গে সঙ্গে নির্ধারণ করা হবে।')}
	</p>
</ConfirmDialog>
