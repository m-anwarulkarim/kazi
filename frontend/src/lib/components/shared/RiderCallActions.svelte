<script lang="ts">
	import { Bike, Phone, ShieldAlert } from '@lucide/svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { DEFAULT_RIDER_BLOCKED_NOTICE } from '$lib/stores/call-center-policy';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';

	let {
		variant = 'card',
		orderId,
		orderNumber,
		orderStatus,
		riderId,
		riderName,
		riderPhone = '',
		labelVoip = 'Free Call (Masked)',
		labelTopbar = 'Free Call Rider'
	}: {
		variant?: 'topbar' | 'card';
		orderId: string;
		orderNumber: string;
		orderStatus: string;
		riderId?: string | null;
		riderName?: string;
		riderPhone?: string;
		labelVoip?: string;
		labelTopbar?: string;
	} = $props();

	const isOrderActive = $derived(
		Boolean(riderId) && !['DELIVERED', 'CANCELLED', 'REJECTED', 'FAILED'].includes(orderStatus)
	);

	const canCustomerCallRider = $derived(
		isOrderActive &&
			callStore.policy.master_enabled &&
			callStore.policy.allow_customer_rider_calls
	);

	const blockedNotice = $derived(
		callStore.riderBlockedNotice || DEFAULT_RIDER_BLOCKED_NOTICE
	);

	function startRiderCall() {
		if (!riderId || callStore.callState !== 'idle') return;
		void callStore.startCall({
			caller_name: auth.user?.full_name || 'Customer',
			caller_phone: auth.user?.phone || '',
			caller_role: 'customer',
			target_type: 'rider',
			target_driver_id: riderId,
			target_name: riderName || 'KAZI Rider',
			order_id: orderId,
			order_ref: orderNumber,
			topic: `Order #${orderNumber} · Customer Call`
		});
	}
</script>

{#if variant === 'topbar'}
	{#if canCustomerCallRider}
		<Button
			type="button"
			size="sm"
			onclick={startRiderCall}
			disabled={callStore.callState !== 'idle'}
			class="h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white px-3.5 text-xs font-bold shadow-xs cursor-pointer gap-1.5"
		>
			<Bike class="w-3.5 h-3.5" />
			<span>{labelTopbar}</span>
		</Button>
	{/if}
{:else}
	{#if canCustomerCallRider}
		<div class="flex items-center gap-2 shrink-0">
			<Button
				type="button"
				onclick={startRiderCall}
				disabled={callStore.callState !== 'idle'}
				class="h-10 shrink-0 gap-2 rounded-xl bg-emerald-600 px-4 text-xs font-black text-white shadow-sm hover:bg-emerald-700 cursor-pointer"
			>
				<Phone class="h-4 w-4" aria-hidden="true" />
				<span>{labelVoip}</span>
			</Button>
			{#if riderPhone}
				<Button
					variant="outline"
					href="tel:{riderPhone}"
					class="h-10 shrink-0 gap-1.5 rounded-xl border-emerald-300 dark:border-emerald-700 px-3 text-xs font-bold text-emerald-800 dark:text-emerald-300 hover:bg-emerald-50 dark:hover:bg-emerald-950/50"
					aria-label={`Call rider ${riderName || ''}`}
				>
					<Phone class="h-3.5 w-3.5" aria-hidden="true" />
					<span>SIM</span>
				</Button>
			{/if}
		</div>
	{:else if isOrderActive}
		<Badge
			variant="outline"
			class="h-auto whitespace-normal rounded-xl border-amber-200 dark:border-amber-800/70 bg-amber-50/90 dark:bg-amber-950/40 px-3 py-1.5 text-[11px] font-semibold text-amber-800 dark:text-amber-200 max-w-xs gap-1.5"
			title={blockedNotice}
		>
			<ShieldAlert class="h-3.5 w-3.5 shrink-0 text-amber-600 dark:text-amber-400" />
			<span class="line-clamp-2">{blockedNotice}</span>
		</Badge>
	{/if}
{/if}
