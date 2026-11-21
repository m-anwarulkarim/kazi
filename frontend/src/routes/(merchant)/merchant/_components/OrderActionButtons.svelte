<script lang="ts">
	/**
	 * All lifecycle buttons for ONE order, driven by `orderFlags(order)` and the shared `OrderActions`.
	 * Used by `OrderCard` (size "lg": big touch targets) and the orders table/rows (size "sm").
	 * Accept/Reject open dialogs hosted by `OrderDialogs` - render that component once on the page.
	 */
	import { Button } from '$lib/components/ui/button/index.js';
	import { CookingPot, CheckCircle2, XCircle, Bike, PackageCheck } from 'lucide-svelte';
	import { orderFlags, type MerchantOrder, type OrderActions } from '../_lib/orders.svelte';
	import { tr } from '../_lib/format';

	let {
		order,
		actions,
		size = 'lg'
	}: { order: MerchantOrder; actions: OrderActions; size?: 'xl' | 'lg' | 'sm' } = $props();

	const f = $derived(orderFlags(order));
	const busy = $derived(actions.isBusy(order.id));
	const dispatching = $derived(actions.busy[order.id] === 'dispatch');
	const h = $derived(size === 'xl' ? 'h-14 text-sm' : size === 'lg' ? 'h-11 text-xs' : 'h-9 text-xs');
	const iconSize = $derived(size === 'xl' ? 'w-5 h-5' : 'w-4 h-4');
	const grow = $derived(size === 'xl' || size === 'lg' ? 'flex-1' : '');
	const n = $derived(order.order_number);
</script>

<div class="flex flex-col gap-2 {size === 'sm' ? 'items-end' : ''}">
	<div class="flex items-center gap-2 {size === 'lg' ? 'w-full' : ''}">
		{#if f.canAccept}
			<Button
				class="{grow} {h} bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={tr(`Accept order ${n}`, `অর্ডার ${n} গ্রহণ করুন`)}
				onclick={() => actions.askAccept(order)}
			>
				<CookingPot class={iconSize} />
				{tr('Accept', 'গ্রহণ করুন')}
			</Button>
		{:else if f.canStartCooking}
			<Button
				class="{grow} {h} bg-purple-600 hover:bg-purple-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={tr(`Start cooking order ${n}`, `অর্ডার ${n} রান্না শুরু করুন`)}
				onclick={() => actions.startCooking(order)}
			>
				<CookingPot class={iconSize} />
				{busy ? tr('Please wait…', 'অপেক্ষা করুন…') : tr('Start cooking', 'রান্না শুরু')}
			</Button>
		{:else if f.canMarkReady}
			<Button
				class="{grow} {h} bg-emerald-600 hover:bg-emerald-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={tr(`Mark order ${n} ready`, `অর্ডার ${n} প্রস্তুত চিহ্নিত করুন`)}
				onclick={() => actions.markReady(order)}
			>
				<CheckCircle2 class={iconSize} />
				{busy ? tr('Please wait…', 'অপেক্ষা করুন…') : tr('Mark ready', 'প্রস্তুত')}
			</Button>
		{:else if f.canMarkCollected}
			<Button
				class="{grow} {h} bg-emerald-600 hover:bg-emerald-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={tr(`Mark order ${n} collected`, `অর্ডার ${n} বুঝিয়ে দেওয়া হয়েছে`)}
				onclick={() => actions.markCollected(order)}
			>
				<PackageCheck class={iconSize} />
				{busy
					? tr('Please wait…', 'অপেক্ষা করুন…')
					: order.order_type === 'dine_in'
						? tr('Mark as served', 'পরিবেশন হয়েছে')
						: tr('Mark as collected', 'বুঝিয়ে দেওয়া হয়েছে')}
			</Button>
		{/if}

		{#if f.canReject}
			<Button
				variant="outline"
				class="{h} w-11 shrink-0 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 px-0 cursor-pointer"
				disabled={busy}
				aria-label={tr(`Reject order ${n}`, `অর্ডার ${n} বাতিল করুন`)}
				title={tr('Reject order', 'অর্ডার বাতিল করুন')}
				onclick={() => actions.askReject(order)}
			>
				<XCircle class={iconSize} />
			</Button>
		{/if}
	</div>

	{#if f.showDispatch}
		<Button
			variant="outline"
			class="{size === 'lg' || size === 'xl' ? 'w-full' : ''} {h} rounded-xl border-[#5B4DFF]/30 text-[#5B4DFF] hover:bg-[#5B4DFF]/5 font-bold gap-1.5 cursor-pointer"
			disabled={busy || f.dispatchDisabled}
			aria-label={tr(`Call a rider for order ${n}`, `অর্ডার ${n} এর জন্য রাইডার ডাকুন`)}
			onclick={() => actions.dispatchRider(order)}
		>
			<Bike class={iconSize} />
			{dispatching ? tr('Finding rider…', 'রাইডার খোঁজা হচ্ছে…') : tr('Call nearby rider', 'নিকটস্থ রাইডার ডাকুন')}
		</Button>
		{#if f.dispatchDisabled}
			<p class="text-[11px] text-slate-500">{tr('Accept the order first to call a rider.', 'রাইডার ডাকতে আগে অর্ডার গ্রহণ করুন।')}</p>
		{/if}
	{/if}
</div>
