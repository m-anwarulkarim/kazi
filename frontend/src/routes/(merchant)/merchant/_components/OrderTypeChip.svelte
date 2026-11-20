<script lang="ts">
	/** Small coloured chip: Delivery / Pickup / Dine-in / Scheduled. */
	import { Bike, ShoppingBag, UtensilsCrossed, CalendarClock } from 'lucide-svelte';
	import { orderTypeLabel, type OrderType } from '../_lib/orders.svelte';

	let { type }: { type: OrderType } = $props();

	const cls: Record<OrderType, string> = {
		delivery: 'bg-sky-50 text-sky-700 border-sky-200',
		pickup: 'bg-orange-50 text-orange-700 border-orange-200',
		dine_in: 'bg-teal-50 text-teal-700 border-teal-200',
		scheduled: 'bg-violet-50 text-violet-700 border-violet-200'
	};
</script>

<span class="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded-full border {cls[type]}">
	{#if type === 'pickup'}<ShoppingBag class="w-3 h-3" aria-hidden="true" />
	{:else if type === 'dine_in'}<UtensilsCrossed class="w-3 h-3" aria-hidden="true" />
	{:else if type === 'scheduled'}<CalendarClock class="w-3 h-3" aria-hidden="true" />
	{:else}<Bike class="w-3 h-3" aria-hidden="true" />{/if}
	{orderTypeLabel(type)}
</span>
