<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Bike, Check, KeyRound, MapPin, Navigation, Phone, ShieldCheck, UtensilsCrossed, Clock, Bell, AlertTriangle, X, Send, Sliders } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { formatNumber, formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";

  interface Props {
    activeInProgressOrders: any;
    activeOrder: any;
    currentOtp: string;
    currentPin: string;
    isOnline: boolean;
    loading: boolean;
    selectedActiveOrderId: string | null;
    settingOnTheWay: boolean;
    submitDeliveryVerification: (...args: any[]) => any;
    submitHandoverVerification: (...args: any[]) => any;
    submitOnTheWay: (...args: any[]) => any;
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
    settingOnTheWay,
    submitDeliveryVerification,
    submitHandoverVerification,
    submitOnTheWay,
    verifyingDelivery,
    verifyingHandover,
  }: Props = $props();

  // Time Extension Modal State
  let showExtendModal = $state(false);
  let extraMinutes = $state(10);
  let extensionReason = $state("");
  let extending = $state(false);

  // Proximity Alert State
  let triggeringArrival = $state(false);

  const reasonChips = [
    { label: "তীব্র ট্র্যাফিক জ্যাম", labelEn: "Heavy Traffic" },
    { label: "প্রতিকূল আবহাওয়া / বৃষ্টি", labelEn: "Rain / Bad Weather" },
    { label: "রেস্তোরাঁয় খাবার তৈরিতে বিলম্ব", labelEn: "Restaurant Delay" },
    { label: "যানবাহনে যান্ত্রিক ত্রুটি", labelEn: "Vehicle Issue" },
    { label: "ঠিকানা খুঁজে পেতে বিলম্ব", labelEn: "Finding Address" },
    { label: "অন্যান্য জরুরি কারণ", labelEn: "Other Reason" }
  ];

  async function handleExtendSubmit() {
    if (!activeOrder || extending) return;
    const r = extensionReason.trim();
    if (r.length < 5) {
      toast.error(
        i18n.isBangla
          ? "সময় বৃদ্ধির কারণ কমপক্ষে ৫ অক্ষরের হতে হবে"
          : "Reason must be at least 5 characters long"
      );
      return;
    }
    extending = true;
    try {
      const res = await api.post(`/logistics/orders/${activeOrder.id}/extend-time`, {
        extra_minutes: Number(extraMinutes),
        reason: r,
      });
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? `ডেলিভারি সময় +${extraMinutes} মিনিট বৃদ্ধি করা হয়েছে!`
            : `Delivery time extended by +${extraMinutes} minutes!`
        );
        activeOrder.eta_extended_minutes =
          (activeOrder.eta_extended_minutes || 0) + Number(extraMinutes);
        activeOrder.eta_extension_reason = r;
        showExtendModal = false;
        extensionReason = "";
      } else {
        toast.error(
          res.message ||
            res.error ||
            (i18n.isBangla ? "সময় বৃদ্ধি করা যায়নি" : "Failed to extend delivery time")
        );
      }
    } catch {
      toast.error(i18n.isBangla ? "সার্ভারে সংযোগ ব্যর্থ হয়েছে" : "Server error");
    } finally {
      extending = false;
    }
  }

  async function handleTriggerArrivalAlert() {
    if (!activeOrder || triggeringArrival) return;
    triggeringArrival = true;
    try {
      const res = await api.post(`/logistics/orders/${activeOrder.id}/trigger-arrival-alert`, {});
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? "গ্রাহকের কাছে উপস্থিতির সতর্কবার্তা পাঠানো হয়েছে!"
            : "Arrival alert sent to customer!"
        );
        activeOrder.arrival_alert_sent_at = new Date().toISOString();
      } else {
        toast.error(
          res.message ||
            res.error ||
            (i18n.isBangla ? "সতর্কবার্তা পাঠানো যায়নি" : "Failed to send alert")
        );
      }
    } catch {
      toast.error(i18n.isBangla ? "সার্ভারে সংযোগ ব্যর্থ হয়েছে" : "Server error");
    } finally {
      triggeringArrival = false;
    }
  }

  async function handleSetArrivalMinutes(mins: number) {
    if (!activeOrder) return;
    try {
      const res = await api.put(`/logistics/orders/${activeOrder.id}/arrival-alert-setting`, {
        minutes: mins,
      });
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? `অ্যালার্ট সময় ${mins} মিনিট নির্ধারণ করা হয়েছে`
            : `Alert threshold set to ${mins} minutes before arrival`
        );
        activeOrder.arrival_alert_minutes = mins;
      }
    } catch {
      toast.error(i18n.isBangla ? "আপডেট করা যায়নি" : "Failed to update setting");
    }
  }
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
		{@const isPickedUp = activeOrder.status === 'PICKED_UP' || activeOrder.status === 'ON_THE_WAY'}
		{@const isEnRoute = activeOrder.status === 'ON_THE_WAY'}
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
				<div class="flex items-center gap-2 self-start sm:self-auto shrink-0 flex-wrap">
					<!-- Active Extension Badge -->
					{#if Number(activeOrder.eta_extended_minutes) > 0}
						<Badge class="bg-amber-100 text-amber-900 border-amber-300 font-bold text-[11px] px-2.5 py-1 flex items-center gap-1 shadow-2xs" title={activeOrder.eta_extension_reason || ''}>
							<Clock class="w-3 h-3 text-amber-700" />
							<span>+{activeOrder.eta_extended_minutes} {i18n.isBangla ? 'মি. বর্ধিত' : 'm extended'}</span>
						</Badge>
					{/if}

					<!-- Request Extra Time Button -->
					<Button
						variant="outline"
						size="sm"
						class="h-8.5 px-3 rounded-xl border-amber-300/90 bg-amber-50/80 hover:bg-amber-100 text-amber-900 text-xs font-bold gap-1.5 shadow-2xs cursor-pointer"
						onclick={() => (showExtendModal = true)}
					>
						<Clock class="w-3.5 h-3.5 text-amber-700" />
						<span>{i18n.isBangla ? '+ সময় বৃদ্ধি' : '+ Time'}</span>
					</Button>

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

			<!-- Step 1.5: On the way to customer -->
			{#if isPickedUp && !isEnRoute}
				<div class="p-5 rounded-2xl bg-white border border-[#5B4DFF]/30 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-[#5B4DFF]">
						<Bike class="w-4 h-4 text-[#5B4DFF]" />
						{i18n.isBangla ? 'গ্রাহকের দিকে রওনা দিন' : 'Head to the customer'}
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						{i18n.isBangla
							? 'খাবার সংগ্রহ সম্পন্ন হয়েছে। গ্রাহককে জানাতে নিচে ট্যাপ করুন।'
							: "You've collected the order. Let the customer know you're heading their way."}
					</p>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Button
							class="h-12 px-6 rounded-xl bg-[#5B4DFF] hover:bg-[#4a3dE0] text-white font-black text-xs shadow-sm shadow-[#5B4DFF]/20 shrink-0"
							onclick={() => submitOnTheWay(activeOrder!.id)}
							disabled={settingOnTheWay}
						>
							<Bike class="w-4 h-4 mr-1.5" />
							{settingOnTheWay
								? t('loading')
								: i18n.isBangla
									? 'গ্রাহকের দিকে রওনা দিলাম'
									: "I'm on the way"}
						</Button>
					</div>
				</div>
			{/if}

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

			<!-- Customer Proximity Alert Panel (When Rider is on the way or picked up) -->
			{#if isPickedUp}
				<div class="p-4 rounded-2xl bg-white border border-teal-200/90 shadow-2xs flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl {activeOrder.arrival_alert_sent_at ? 'bg-emerald-100 text-emerald-700' : 'bg-teal-100 text-teal-700'} flex items-center justify-center shrink-0">
							<Bell class="w-4 h-4" />
						</div>
						<div>
							<h3 class="text-xs font-bold text-slate-900 flex items-center gap-2">
								<span>{i18n.isBangla ? 'গ্রাহক উপস্থিতি সতর্কবার্তা' : 'Customer Arrival Alert'}</span>
								{#if activeOrder.arrival_alert_sent_at}
									<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold">
										{i18n.isBangla ? 'পাঠানো হয়েছে' : 'Sent'}
									</span>
								{/if}
							</h3>
							<p class="text-[11px] text-slate-500">
								{#if activeOrder.arrival_alert_sent_at}
									{i18n.isBangla ? 'গ্রাহককে সতর্কবার্তা পাঠানো হয়েছে, প্রস্তুত থাকতে বলা হয়েছে।' : 'Customer notified to be ready for arrival.'}
								{:else}
									{i18n.isBangla ? `স্বয়ংক্রিয়ভাবে ${activeOrder.arrival_alert_minutes || 5} মিনিট আগে যাবে, অথবা এখনই জানান:` : `Auto-triggers ${activeOrder.arrival_alert_minutes || 5}m before arrival, or notify now:`}
								{/if}
							</p>
						</div>
					</div>

					<div class="flex items-center gap-2 shrink-0 flex-wrap">
						<!-- Toggle minutes preference (3m or 5m) -->
						<div class="flex items-center bg-slate-100 p-0.5 rounded-lg border border-slate-200 text-[11px] font-bold">
							<button
								type="button"
								class="px-2 py-1 rounded-md transition-all cursor-pointer {(activeOrder.arrival_alert_minutes || 5) === 3 ? 'bg-white shadow-2xs text-teal-700 font-black' : 'text-slate-500 hover:text-slate-900'}"
								onclick={() => handleSetArrivalMinutes(3)}
							>
								{i18n.isBangla ? '৩ মি.' : '3m'}
							</button>
							<button
								type="button"
								class="px-2 py-1 rounded-md transition-all cursor-pointer {(activeOrder.arrival_alert_minutes || 5) === 5 ? 'bg-white shadow-2xs text-teal-700 font-black' : 'text-slate-500 hover:text-slate-900'}"
								onclick={() => handleSetArrivalMinutes(5)}
							>
								{i18n.isBangla ? '৫ মি.' : '5m'}
							</button>
						</div>

						{#if !activeOrder.arrival_alert_sent_at}
							<Button
								variant="outline"
								size="sm"
								class="h-8.5 rounded-xl border-teal-300 bg-teal-50 hover:bg-teal-100 text-teal-800 text-xs font-bold gap-1 cursor-pointer"
								onclick={handleTriggerArrivalAlert}
								disabled={triggeringArrival}
							>
								<Bell class="w-3.5 h-3.5 text-teal-600" />
								<span>{triggeringArrival ? (i18n.isBangla ? 'পাঠানো হচ্ছে...' : 'Sending...') : (i18n.isBangla ? 'কাছাকাছি আসছি জানান' : 'Notify Arriving')}</span>
							</Button>
						{/if}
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

<!-- Delivery Time Extension Modal -->
{#if showExtendModal && activeOrder}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div
			class="bg-white rounded-3xl shadow-2xl max-w-md w-full border border-slate-100 p-6 space-y-4 animate-in fade-in zoom-in-95 duration-150"
			role="dialog"
			aria-modal="true"
		>
			<div class="flex items-center justify-between border-b border-slate-100 pb-3">
				<div class="flex items-center gap-2.5">
					<div class="w-10 h-10 rounded-2xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0">
						<Clock class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-black text-sm text-slate-900">
							{i18n.isBangla ? 'ডেলিভারি সময় বৃদ্ধি করুন' : 'Request Extra Delivery Time'}
						</h3>
						<p class="text-[11px] text-slate-500">
							{i18n.isBangla ? 'গ্রাহকের ফোনে তাৎক্ষণিক নতুন সময় আপডেট হবে' : 'Instantly updates customer tracking countdown'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (showExtendModal = false)}
					class="w-8 h-8 rounded-full bg-slate-100 hover:bg-slate-200 text-slate-500 flex items-center justify-center cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Extra minutes chips -->
			<div class="space-y-2">
				<span class="block text-xs font-bold text-slate-700">
					{i18n.isBangla ? 'কত মিনিট সময় বেশি লাগবে?' : 'How many extra minutes do you need?'}
				</span>
				<div class="grid grid-cols-5 gap-2">
					{#each [5, 10, 15, 20, 30] as mins}
						<button
							type="button"
							class="py-2.5 rounded-xl border text-xs font-black transition-all cursor-pointer {extraMinutes === mins ? 'bg-amber-500 text-slate-950 border-amber-500 shadow-xs' : 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
							onclick={() => (extraMinutes = mins)}
						>
							+{mins} {i18n.isBangla ? 'মি.' : 'm'}
						</button>
					{/each}
				</div>
			</div>

			<!-- Preset reasons chips -->
			<div class="space-y-2">
				<span class="block text-xs font-bold text-slate-700">
					{i18n.isBangla ? 'সময় বৃদ্ধির কারণ (একটি নির্বাচন করুন):' : 'Reason for extra time (Select one):'}
				</span>
				<div class="flex flex-wrap gap-1.5">
					{#each reasonChips as rc}
						<button
							type="button"
							class="px-2.5 py-1.5 rounded-lg border text-[11px] font-semibold transition-all cursor-pointer {extensionReason === rc.label ? 'bg-amber-100 border-amber-300 text-amber-900 font-bold' : 'bg-slate-50 border-slate-200 text-slate-600 hover:bg-slate-100'}"
							onclick={() => (extensionReason = rc.label)}
						>
							{i18n.isBangla ? rc.label : rc.labelEn}
						</button>
					{/each}
				</div>
			</div>

			<!-- Reason Input / Textarea -->
			<div class="space-y-1.5">
				<label for="extension-reason-input" class="block text-xs font-bold text-slate-700">
					{i18n.isBangla ? 'বিস্তারিত কারণ লিখুন (কমপক্ষে ৫ অক্ষর):' : 'Detailed reason (min 5 chars):'}
				</label>
				<textarea
					id="extension-reason-input"
					rows="2"
					bind:value={extensionReason}
					placeholder={i18n.isBangla ? 'যেমন: রাস্তায় তীব্র যানজট রয়েছে, পৌঁছাতে অতিরিক্ত সময় লাগছে...' : 'e.g. Heavy traffic jam on main road, delayed arrival...'}
					class="w-full text-xs rounded-xl border border-slate-200 bg-slate-50 p-2.5 text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-amber-500 focus:bg-white transition-all"
				></textarea>
			</div>

			<div class="p-2.5 rounded-xl bg-amber-50/70 border border-amber-100 text-[11px] text-amber-900 flex items-start gap-2">
				<Clock class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
				<span>
					{i18n.isBangla
						? 'অনুরোধ করার সাথে সাথে গ্রাহকের অ্যাপে সময়টি যুক্ত হবে। অ্যাডমিন পরবর্তীতে এটি নিরীক্ষা বা সমন্বয় করতে পারেন।'
						: 'Time will be instantly updated for the customer. Admin can review or adjust if necessary.'}
				</span>
			</div>

			<div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100">
				<Button
					variant="ghost"
					size="sm"
					class="rounded-xl text-xs font-bold"
					onclick={() => (showExtendModal = false)}
					disabled={extending}
				>
					{i18n.isBangla ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button
					size="sm"
					class="bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl text-xs shadow-xs gap-1.5 cursor-pointer"
					onclick={handleExtendSubmit}
					disabled={extending}
				>
					{#if extending}
						<Clock class="w-3.5 h-3.5 animate-spin" />
					{:else}
						<Send class="w-3.5 h-3.5" />
					{/if}
					<span>{extending ? (i18n.isBangla ? 'যুক্ত হচ্ছে...' : 'Applying...') : (i18n.isBangla ? 'সময় বৃদ্ধি করুন' : 'Confirm +Time')}</span>
				</Button>
			</div>
		</div>
	</div>
{/if}
