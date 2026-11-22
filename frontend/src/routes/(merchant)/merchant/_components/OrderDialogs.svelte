<script lang="ts">
	/**
	 * Hosts the accept-confirm and reject-reason dialogs of an `OrderActions` instance.
	 * Render ONCE per page: <OrderDialogs {actions} />
	 */
	import ConfirmDialog from './ConfirmDialog.svelte';
	import RejectOrderDialog from './RejectOrderDialog.svelte';
	import ProposeSubstituteModal from './ProposeSubstituteModal.svelte';
	import OrderTypeChip from './OrderTypeChip.svelte';
	import type { OrderActions } from '../_lib/orders.svelte';
	import { formatMoney, tr } from '../_lib/format';
	import { formatNumber } from '$lib/i18n/index.svelte.js';

	let { actions }: { actions: OrderActions } = $props();

	const a = $derived(actions.acceptTarget);
	const r = $derived(actions.rejectTarget);
</script>

<ConfirmDialog
	open={a !== null}
	tone="info"
	busy={a ? actions.isBusy(a.id) : false}
	title={tr(`Accept order #${a?.order_number ?? ''}?`, `অর্ডার #${a?.order_number ?? ''} গ্রহণ করবেন?`)}
	confirmLabel={tr('Accept order', 'অর্ডার গ্রহণ করুন')}
	onconfirm={() => actions.confirmAccept()}
	oncancel={() => actions.cancelAccept()}
>
	{#if a}
		<div class="flex items-center justify-between gap-2">
			<OrderTypeChip type={a.order_type} />
			<span class="font-mono font-black text-sm text-slate-900">{formatMoney(a.grand_total)}</span>
		</div>
		<ul class="space-y-1 max-h-40 overflow-y-auto">
			{#each a.items as it}
				<li class="flex justify-between gap-2"><span>{formatNumber(it.quantity)}× {it.item_name}</span></li>
			{/each}
		</ul>
		<label class="flex items-center gap-2 text-xs font-semibold cursor-pointer min-h-10">
			<input type="checkbox" data-autofocus bind:checked={actions.startCookingOnAccept} class="w-5 h-5 accent-[#5B4DFF]" />
			{tr('Start cooking right away', 'সঙ্গে সঙ্গে রান্না শুরু করুন')}
		</label>
	{/if}
</ConfirmDialog>

<RejectOrderDialog
	open={r !== null}
	orderNumber={r?.order_number ?? ''}
	busy={r ? actions.isBusy(r.id) : false}
	onconfirm={(reason) => actions.confirmReject(reason)}
	oncancel={() => actions.cancelReject()}
/>

<ProposeSubstituteModal {actions} />
