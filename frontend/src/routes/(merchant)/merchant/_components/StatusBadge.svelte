<script lang="ts">
	/** Order status pill with a human label (never the raw code). */
	import { statusLabel, type OrderStatus } from '../_lib/orders.svelte';

	let { status }: { status: OrderStatus } = $props();

	const cls: Record<string, string> = {
		PLACED: 'bg-amber-100 text-amber-800 border-amber-200',
		ACCEPTED_BY_RESTAURANT: 'bg-blue-100 text-blue-800 border-blue-200',
		PREPARING: 'bg-purple-100 text-purple-800 border-purple-200',
		READY_FOR_PICKUP: 'bg-emerald-100 text-emerald-800 border-emerald-200',
		PICKED_UP: 'bg-cyan-100 text-cyan-800 border-cyan-200',
		ON_THE_WAY: 'bg-cyan-100 text-cyan-800 border-cyan-200',
		DELIVERED: 'bg-green-100 text-green-800 border-green-200',
		CANCELLED: 'bg-rose-100 text-rose-800 border-rose-200',
		REFUNDED: 'bg-rose-100 text-rose-800 border-rose-200'
	};
</script>

<span class="inline-flex items-center text-[10px] font-bold px-2 py-0.5 rounded-full border whitespace-nowrap {cls[status] ?? 'bg-slate-100 text-slate-800 border-slate-200'}">
	{statusLabel(status)}
</span>
