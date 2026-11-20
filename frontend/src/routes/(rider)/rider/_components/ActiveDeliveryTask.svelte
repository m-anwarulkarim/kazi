<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Bike, Check, KeyRound, MapPin, Navigation, Phone, ShieldCheck, UtensilsCrossed } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { formatNumber, formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";

  interface Props {
    activeInProgressOrders: any;
    activeOrder: any;
    currentOtp: string;
    currentPin: string;
    isOnline: boolean;
    loading: boolean;
    selectedActiveOrderId: string | null;
    submitDeliveryVerification: (...args: any[]) => any;
    submitHandoverVerification: (...args: any[]) => any;
    verifyingDelivery: boolean;
    verifyingHandover: boolean;
  }

  let {
    activeInProgressOrders,
    activeOrder,
    currentOtp = $bindable(),
    currentPin = $bindable(),
    isOnline,
    loading,
    selectedActiveOrderId = $bindable(),
    submitDeliveryVerification,
    submitHandoverVerification,
    verifyingDelivery,
    verifyingHandover,
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 3. ACTIVE DELIVERY TASK HERO CARD                               -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	{#if loading}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{t('loading')}</p>
		</div>
	{:else if activeOrder}
		{@const isPickedUp = activeOrder.status === 'PICKED_UP'}
		{@const orderTotal = activeOrder.grand_total ?? activeOrder.total_amount ?? 0}
		{#if activeInProgressOrders.length > 1}
			<div class="flex items-center gap-2 flex-wrap">
				<span class="text-[11px] font-bold text-slate-500">
					{i18n.isBangla ? 'চলমান অর্ডারসমূহ:' : 'Active Orders:'}
				</span>
				{#each activeInProgressOrders as ao}
					<button
						type="button"
						onclick={() => (selectedActiveOrderId = ao.id)}
						class="px-3 py-1 rounded-full text-xs font-mono font-bold transition-all cursor-pointer {activeOrder.id === ao.id
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-white border border-slate-200/80 text-slate-600 hover:bg-slate-50'}"
					>
						#{ao.order_number}
					</button>
				{/each}
			</div>
		{/if}
		<div class="rounded-3xl border {isPickedUp ? 'border-emerald-200/90 bg-emerald-50/30' : 'border-amber-200/90 bg-amber-50/20'} p-6 space-y-5 shadow-xs transition-all">
			<!-- Header -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b {isPickedUp ? 'border-emerald-200' : 'border-amber-200'}">
				<div class="flex items-center gap-2.5">
					<span class="w-3 h-3 rounded-full {isPickedUp ? 'bg-emerald-500' : 'bg-amber-500'} animate-ping shrink-0"></span>
					<div>
						<h2 class="font-extrabold text-sm text-slate-900">
							{isPickedUp ? t('delivery_phase_customer') : t('pickup_phase_restaurant')}
						</h2>
						<p class="text-xs text-slate-500 mt-0.5">
							{isPickedUp ? t('confirm_with_customer_otp') : t('confirm_with_kitchen_pin')}
						</p>
					</div>
				</div>
				<div class="flex items-center gap-2 self-start sm:self-auto shrink-0">
					<a
						href="/rider/navigation"
						class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shadow-xs transition-colors"
					>
						<Navigation class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'লাইভ নেভিগেশন' : 'Navigate'}
					</a>
					<Badge class="font-mono text-xs font-bold bg-white text-slate-800 border-slate-200 px-3 py-1.5 shadow-2xs">
						# {activeOrder.order_number}
					</Badge>
				</div>
			</div>

			<!-- Details grid -->
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<!-- Pickup info -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-900">
							<div class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
								<UtensilsCrossed class="w-3.5 h-3.5" />
							</div>
							{t('restaurant_pickup')}
						</div>
						{#if isPickedUp}
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold inline-flex items-center gap-1">
								<Check class="w-3 h-3" /> {t('collected')}
							</Badge>
						{:else}
							<Badge class="bg-amber-100 text-amber-800 border-amber-200 text-[10px] font-bold">{t('ready')}</Badge>
						{/if}
					</div>
					{#if activeOrder.merchant?.business_name}
						<div class="flex items-start justify-between gap-2">
							<div class="text-xs font-bold text-slate-800">
								{activeOrder.merchant.business_name}
								{#if activeOrder.merchant.full_address || activeOrder.merchant.address}
									<p class="text-[11px] font-normal text-slate-500 mt-0.5">{activeOrder.merchant.full_address || activeOrder.merchant.address}</p>
								{/if}
							</div>
							{#if activeOrder.merchant.phone}
								<a
									href="tel:{activeOrder.merchant.phone}"
									class="px-2.5 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] font-bold inline-flex items-center gap-1 shrink-0"
								>
									<Phone class="w-3 h-3" /> {i18n.isBangla ? 'কল' : 'Call'}
								</a>
							{/if}
						</div>
					{/if}
					{#if activeOrder.items?.length}
						<div class="pt-3 border-t border-slate-100 space-y-1.5">
							<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">{t('items_list')}</span>
							{#each activeOrder.items as itm}
								<div class="flex items-center justify-between text-xs font-medium text-slate-700">
									<span>• {itm.product_name || itm.item_name || (i18n.isBangla ? 'আইটেম' : 'Item')}</span>
									<span class="font-mono font-bold text-slate-500">× {formatNumber(itm.quantity)}</span>
								</div>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Delivery address -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-900">
							<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
								<MapPin class="w-3.5 h-3.5" />
							</div>
							{t('customer_address')}
						</div>
						<span class="text-xs font-mono font-bold text-slate-900 bg-slate-50 px-2 py-0.5 rounded-lg border border-slate-200/60">
							{formatPrice(Math.round(orderTotal / 100))} ({activeOrder.payment_method === 'cod' ? t('cod_tag') : t('paid')})
						</span>
					</div>
					<p class="text-xs font-bold text-slate-800 leading-snug">{activeOrder.delivery_address}</p>
					{#if activeOrder.delivery_note || activeOrder.delivery_notes}
						<div class="p-2.5 rounded-xl bg-amber-50/80 border border-amber-100 text-[11px] text-amber-900 font-medium">
							<span class="font-bold">{t('customer_notes')}:</span> "{activeOrder.delivery_note ?? activeOrder.delivery_notes}"
						</div>
					{/if}
				</div>
			</div>

			<!-- Step 1: Handover PIN -->
			{#if !isPickedUp}
				<div class="p-5 rounded-2xl bg-white border border-amber-200/90 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-amber-900">
						<KeyRound class="w-4 h-4 text-amber-600" />
						{t('step_1_handover_pin')}
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						{t('enter_handover_pin_desc')}
					</p>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentPin}
							placeholder="••••"
							inputmode="numeric"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-amber-200 font-mono text-center text-xl tracking-widest font-black text-amber-900 placeholder:text-slate-400 focus-visible:ring-amber-500"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-amber-500 hover:bg-amber-600 text-slate-950 font-black text-xs shadow-sm shadow-amber-500/20 shrink-0"
							onclick={() => submitHandoverVerification(activeOrder!.id)}
							disabled={verifyingHandover}
						>
							{verifyingHandover ? t('loading') : t('confirm_handover_btn')}
						</Button>
					</div>
				</div>
			{/if}

			<!-- Step 2: Delivery OTP -->
			{#if isPickedUp}
				<div class="p-5 rounded-2xl bg-white border border-emerald-200/90 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
						<ShieldCheck class="w-4 h-4 text-emerald-600" />
						{t('step_2_delivery_otp')}
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						{t('enter_delivery_otp_desc')}
					</p>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentOtp}
							placeholder="••••"
							inputmode="numeric"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-emerald-300 font-mono text-center text-xl tracking-widest font-black text-emerald-900 placeholder:text-slate-400 focus-visible:ring-emerald-500"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-black text-xs shadow-sm shadow-emerald-600/20 shrink-0"
							onclick={() => submitDeliveryVerification(activeOrder!.id)}
							disabled={verifyingDelivery}
						>
							{verifyingDelivery ? t('loading') : t('complete_delivery_btn')}
						</Button>
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<!-- No active order placeholder -->
		<div class="p-10 rounded-3xl bg-white border border-slate-200/80 text-center space-y-3 shadow-xs">
			<div class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
				<Bike class="w-7 h-7" />
			</div>
			<h3 class="text-sm font-bold text-slate-900">{t('no_active_delivery')}</h3>
			<p class="text-xs text-slate-500 max-w-md mx-auto">
				{isOnline ? t('no_active_delivery_desc') : t('go_online_prompt')}
			</p>
		</div>
	{/if}
