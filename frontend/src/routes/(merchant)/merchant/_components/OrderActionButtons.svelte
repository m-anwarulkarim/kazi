<script lang="ts">
	/**
	 * All lifecycle buttons for ONE order, driven by `orderFlags(order)` and the shared `OrderActions`.
	 * Used by `OrderCard` (size "lg": big touch targets) and the orders table/rows (size "sm").
	 * Accept/Reject open dialogs hosted by `OrderDialogs` - render that component once on the page.
	 */
	import { Button } from '$lib/components/ui/button/index.js';
	import { CookingPot, CheckCircle2, XCircle, Bike, PackageCheck, Sparkles } from 'lucide-svelte';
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

	const counterSub = $derived(
		(order.substitutions || []).find((s: any) => s.status === 'customer_countered')
	);
</script>

<div class="flex flex-col gap-2 {size === 'sm' ? 'items-end' : ''}">
	{#if counterSub}
		<Button
			class="{grow} {h} bg-indigo-600 hover:bg-indigo-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer shadow-sm shadow-indigo-500/20"
			disabled={busy}
			onclick={() => actions.confirmCounter(order, counterSub.id)}
		>
			<CheckCircle2 class={iconSize} />
			{tr(`Accept Customer Choice: ${counterSub.customer_selected_name || 'Item'}`, `কাস্টমারের পছন্দ কনফার্ম করুন: ${counterSub.customer_selected_name || 'আইটেম'}`)}
		</Button>
	{/if}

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

			<Button
				variant="outline"
				class="{h} rounded-xl border-purple-300 dark:border-purple-800 text-purple-700 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-purple-950/40 font-extrabold gap-1.5 px-3 cursor-pointer shrink-0"
				disabled={busy}
				title={tr('Offer substitute deal if item is out of stock', 'আইটেম না থাকলে বিকল্প অফার পাঠান')}
				onclick={() => actions.askSubstitute(order)}
			>
				<Sparkles class="{iconSize} text-purple-600" />
				<span class="hidden sm:inline">{tr('Offer Deal', 'বিকল্প অফার')}</span>
			</Button>
		{:else if f.isNegotiating && !counterSub}
			<div class="flex-1 flex items-center justify-between gap-2 p-2 px-3 rounded-xl bg-purple-50 dark:bg-purple-950/30 border border-purple-200 dark:border-purple-800 text-purple-700 dark:text-purple-300 text-xs font-bold">
				<div class="flex items-center gap-1.5 min-w-0">
					<span class="w-2 h-2 rounded-full bg-purple-600 animate-ping shrink-0"></span>
					<span class="truncate">{tr('Waiting for customer deal response…', 'কাস্টমারের অফার সম্মতির অপেক্ষায়…')}</span>
				</div>
				<Button
					variant="ghost"
					size="sm"
					class="h-7 text-[11px] px-2 text-purple-600 hover:bg-purple-100 dark:hover:bg-purple-900/40 rounded-lg shrink-0 font-bold"
					onclick={() => actions.askSubstitute(order)}
				>
					{tr('New Deal', 'নতুন অফার')}
				</Button>
			</div>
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
