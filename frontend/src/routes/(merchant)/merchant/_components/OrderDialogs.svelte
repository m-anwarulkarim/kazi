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
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import { formatMoney, tr } from '../_lib/format';
	import { formatNumber, i18n, t} from '$lib/i18n/index.svelte.js';

	let { actions }: { actions: OrderActions } = $props();

	const a = $derived(actions.acceptTarget);
	const r = $derived(actions.rejectTarget);
	const startImmediateLabel = $derived(
		pickVerticalText(merchantStore.verticalConfig.orderLabels.startActionImmediate, i18n.isBangla)
	);
</script>

<ConfirmDialog
	open={a !== null}
	tone="info"
	busy={a ? actions.isBusy(a.id) : false}
	title={`Accept order #${a?.order_number ?? ''}?`}
	confirmLabel={t('accept_order')}
	onconfirm={() => actions.confirmAccept()}
	oncancel={() => actions.cancelAccept()}
>
	{#if a}
		<div class="flex items-center justify-between gap-2">
			<OrderTypeChip type={a.order_type} />
			<span class="font-mono font-black text-sm text-foreground">{formatMoney(a.grand_total)}</span>
		</div>
		<ul class="space-y-1 max-h-40 overflow-y-auto">
			{#each a.items as it}
				<li class="flex justify-between gap-2"><span>{formatNumber(it.quantity)}× {it.item_name}</span></li>
			{/each}
		</ul>
		<label class="flex items-center gap-2 text-xs font-semibold cursor-pointer min-h-10">
			<input type="checkbox" data-autofocus bind:checked={actions.startCookingOnAccept} class="w-5 h-5 accent-primary" />
			{startImmediateLabel}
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
