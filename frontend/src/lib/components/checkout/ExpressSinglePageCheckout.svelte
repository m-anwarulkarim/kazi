<script lang="ts">
	import CartItems from './CartItems.svelte';
	import DeliveryStep from './DeliveryStep.svelte';
	import PaymentStep from './PaymentStep.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { api } from '$lib/api';
	import { formatMinorPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, MapPin, CreditCard, Sparkles } from 'lucide-svelte';
	import type { CheckoutState, MerchantInfo, Quote, UserAddress } from './checkout-state.svelte';
	import type { PaymentConfig } from './payment-config';

	let {
		co,
		quote,
		merchant,
		savedAddresses,
		walletBalance,
		flags,
		paymentConfig,
		corpAllowance,
		useCorporateAllowance,
		onSetUseCorporateAllowance
	}: {
		co: CheckoutState;
		quote: Quote | null;
		merchant: MerchantInfo | null;
		savedAddresses: UserAddress[];
		walletBalance: number | null;
		flags: Record<string, boolean>;
		paymentConfig: PaymentConfig;
		corpAllowance?: any;
		useCorporateAllowance?: boolean;
		onSetUseCorporateAllowance?: (val: boolean) => void;
	} = $props();
</script>

<div class="space-y-6">
	<!-- Mode Banner -->
	<div class="p-3.5 rounded-2xl bg-emerald-500/10 border border-[#00EB79]/30 flex items-center justify-between gap-3 flex-wrap">
		<div class="flex items-center gap-2.5">
			<span class="w-7 h-7 rounded-lg bg-[#00EB79]/20 text-[#00EB79] flex items-center justify-center font-black text-xs">
				<Sparkles class="w-4 h-4" />
			</span>
			<div>
				<p class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
					১-পেজ এক্সপ্রেস অর্ডার (1-Page Fast Checkout)
				</p>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					একই পেজে সব তথ্য পূরণ করে সরাসরি অর্ডার নিশ্চিত করুন।
				</p>
			</div>
		</div>
		<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-[#00EB79]/20 text-[#00EB79] border border-[#00EB79]/40">
			Express Mode
		</span>
	</div>

	<!-- Section 1: Order Items -->
	<div class="space-y-2">
		<div class="flex items-center gap-2 px-1">
			<span class="w-6 h-6 rounded-full bg-[#00EB79] text-[#04110D] font-black text-xs flex items-center justify-center">1</span>
			<h2 class="text-sm font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
				<ShoppingBag class="w-4 h-4 text-[#00EB79]" />
				আপনার খাবার / আইটেমসমূহ (Items)
			</h2>
		</div>
		<CartItems {co} {quote} />
	</div>

	<!-- Section 2: Delivery Details -->
	<div class="space-y-2 pt-2">
		<div class="flex items-center gap-2 px-1">
			<span class="w-6 h-6 rounded-full bg-[#00EB79] text-[#04110D] font-black text-xs flex items-center justify-center">2</span>
			<h2 class="text-sm font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
				<MapPin class="w-4 h-4 text-[#00EB79]" />
				ডেলিভারি ঠিকানা ও প্রাপকের তথ্য (Delivery & Contact)
			</h2>
		</div>
		<DeliveryStep
			{co}
			{merchant}
			{quote}
			{savedAddresses}
			orderMode={cart.orderMode}
		/>
	</div>

	<!-- Section 3: Payment Method -->
	<div class="space-y-2 pt-2">
		<div class="flex items-center gap-2 px-1">
			<span class="w-6 h-6 rounded-full bg-[#00EB79] text-[#04110D] font-black text-xs flex items-center justify-center">3</span>
			<h2 class="text-sm font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
				<CreditCard class="w-4 h-4 text-[#00EB79]" />
				পেমেন্ট পদ্ধতি নির্বাচন (Select Payment Method)
			</h2>
		</div>

		{#if corpAllowance?.eligible}
			<div class="rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4 dark:border-indigo-900 dark:bg-indigo-950/30">
				<label class="flex cursor-pointer items-center justify-between gap-3">
					<div>
						<p class="text-sm font-extrabold text-indigo-950 dark:text-indigo-200">
							Pay with Corporate Allowance ({corpAllowance.allowance?.company_name})
						</p>
						<p class="text-xs text-indigo-700 dark:text-indigo-300">
							Remaining Today: {formatMinorPrice(corpAllowance.remaining_daily || 0, corpAllowance.currency)} • Month: {formatMinorPrice(corpAllowance.remaining_monthly || 0, corpAllowance.currency)}
						</p>
					</div>
					<input
						type="checkbox"
						checked={useCorporateAllowance}
						onchange={(e) => {
							const checked = (e.currentTarget as HTMLInputElement).checked;
							onSetUseCorporateAllowance?.(checked);
							if (checked) {
								co.paymentMethod = 'WALLET';
								void api
									.post('/verticals/corporate/spend', {
										amount: Math.round(quote?.total || 0),
										note: 'Checkout corporate allowance authorization'
									})
									.then((r: any) => {
										if (r.success) toast.success('Corporate allowance authorized!');
										else {
											onSetUseCorporateAllowance?.(false);
											toast.error(r.message || 'Allowance limit exceeded');
										}
									});
							}
						}}
						class="h-5 w-5 accent-indigo-600"
					/>
				</label>
			</div>
		{/if}

		<PaymentStep
			{co}
			{quote}
			{walletBalance}
			{flags}
			config={paymentConfig}
		/>
	</div>
</div>
