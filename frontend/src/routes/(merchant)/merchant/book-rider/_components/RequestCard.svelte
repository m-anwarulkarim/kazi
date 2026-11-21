<script lang="ts">
	import { CheckCircle2, Clock, Copy, KeyRound, Loader2, MessageCircle, MessageSquare, ShieldCheck, XCircle } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatPaisa, toNum, tr } from '../../_lib/format';
	import {
		STEPS,
		copy,
		isActive,
		otpMessage,
		smsLink,
		statusBadge,
		stepIndex,
		whatsappLink,
		type RiderRequest
	} from '../shared';

	let { req, shopName, oncancel }: { req: RiderRequest; shopName: string; oncancel: (r: RiderRequest) => void } = $props();

	const st = $derived(statusBadge(req.status));
	const active = $derived(isActive(req.status));
	const current = $derived(stepIndex(req.status));
	const message = $derived(req.delivery_otp ? otpMessage(shopName, req.delivery_otp, req.tracking_code) : '');
</script>

<li
	class="p-4 rounded-2xl border space-y-3 {active
		? 'border-[#5B4DFF]/30 bg-white shadow-sm ring-1 ring-[#5B4DFF]/10'
		: 'border-slate-200 bg-slate-50/50'}"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex items-center gap-2 flex-wrap">
			<span class="font-mono text-xs font-black text-[#5B4DFF]">#{req.tracking_code}</span>
			<span class="text-[10px] font-bold px-2 py-0.5 rounded-full border {st.cls}">{st.label}</span>
			{#if toNum(req.cod_amount) > 0}
				<span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded-full bg-amber-50 text-amber-800 border border-amber-200">COD {formatPaisa(req.cod_amount)}</span>
			{:else}
				<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 border border-emerald-200">{tr('Prepaid', 'প্রিপেইড')}</span>
			{/if}
		</div>
		<span class="font-mono text-sm font-black text-slate-900">{tr('Fee', 'ফি')}: {formatPaisa(req.delivery_fee)}</span>
	</div>

	<p class="text-xs text-slate-700"><b>{req.receiver_name}</b> ({req.receiver_phone}) · {req.dropoff_address}</p>

	{#if active && current >= 0}
		<ol class="flex items-start" aria-label={tr('Delivery progress', 'ডেলিভারির অগ্রগতি')}>
			{#each STEPS as s, i (s.key)}
				<li class="flex-1 flex flex-col items-center relative" aria-current={i === current ? 'step' : undefined}>
					{#if i > 0}
						<span class="absolute top-[7px] right-1/2 w-full h-0.5 {i <= current ? 'bg-[#5B4DFF]' : 'bg-slate-200'}" aria-hidden="true"></span>
					{/if}
					<span
						class="relative z-[1] w-4 h-4 rounded-full border-2 {i < current
							? 'bg-[#5B4DFF] border-[#5B4DFF]'
							: i === current
								? 'bg-white border-[#5B4DFF] ring-4 ring-[#5B4DFF]/15'
								: 'bg-white border-slate-300'}"
					></span>
					<span class="mt-1 text-[10px] font-bold {i <= current ? 'text-slate-800' : 'text-slate-400'}">{tr(s.en, s.bn)}</span>
				</li>
			{/each}
		</ol>
	{/if}

	{#if active && (req.pickup_pin || req.delivery_otp)}
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
			{#if req.pickup_pin}
				<div class="p-3 rounded-xl bg-amber-50 border border-amber-200">
					<div class="flex items-center justify-between gap-2">
						<div class="min-w-0">
							<div class="text-[10px] font-bold text-amber-800 uppercase flex items-center gap-1"><KeyRound class="w-3 h-3" aria-hidden="true" />{tr('Pickup PIN — tell the rider', 'পিকআপ পিন — রাইডারকে বলুন')}</div>
							<div class="font-mono font-black text-2xl tracking-widest text-amber-950">{req.pickup_pin}</div>
						</div>
						<button
							type="button"
							onclick={() => copy(req.pickup_pin as string, tr('Pickup PIN', 'পিকআপ পিন'))}
							class="w-11 h-11 shrink-0 rounded-xl border border-amber-200 bg-white hover:bg-amber-100 flex items-center justify-center cursor-pointer"
							aria-label={tr(`Copy pickup PIN ${req.pickup_pin}`, `পিকআপ পিন ${req.pickup_pin} কপি করুন`)}
						>
							<Copy class="w-4 h-4" aria-hidden="true" />
						</button>
					</div>
				</div>
			{/if}
			{#if req.delivery_otp}
				<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 space-y-2">
					<div class="flex items-center justify-between gap-2">
						<div class="min-w-0">
							<div class="text-[10px] font-bold text-emerald-800 uppercase flex items-center gap-1"><ShieldCheck class="w-3 h-3" aria-hidden="true" />{tr('Customer OTP', 'কাস্টমার ওটিপি')}</div>
							<div class="font-mono font-black text-2xl tracking-widest text-emerald-950">{req.delivery_otp}</div>
						</div>
						<button
							type="button"
							onclick={() => copy(req.delivery_otp as string, tr('Delivery OTP', 'ডেলিভারি ওটিপি'))}
							class="w-11 h-11 shrink-0 rounded-xl border border-emerald-200 bg-white hover:bg-emerald-100 flex items-center justify-center cursor-pointer"
							aria-label={tr(`Copy delivery OTP ${req.delivery_otp}`, `ডেলিভারি ওটিপি ${req.delivery_otp} কপি করুন`)}
						>
							<Copy class="w-4 h-4" aria-hidden="true" />
						</button>
					</div>
					<div class="flex gap-2">
						<a
							href={whatsappLink(req.receiver_phone, message)}
							target="_blank"
							rel="noopener noreferrer"
							class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-10 rounded-lg bg-white border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
						>
							<MessageCircle class="w-3.5 h-3.5" aria-hidden="true" />WhatsApp
						</a>
						<a
							href={smsLink(req.receiver_phone, message)}
							class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-10 rounded-lg bg-white border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
						>
							<MessageSquare class="w-3.5 h-3.5" aria-hidden="true" />SMS
						</a>
					</div>
				</div>
			{/if}
		</div>
	{/if}

	<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-200/70">
		{#if req.driver_id}
			<div class="flex items-center gap-2 text-xs">
				<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" aria-hidden="true" />
				<span class="font-bold text-slate-900">{req.driver_name || tr('KAZI rider', 'KAZI রাইডার')}</span>
				{#if req.driver_vehicle_number}<span class="text-slate-500">({req.driver_vehicle_number})</span>{/if}
			</div>
		{:else if req.status === 'placed'}
			<span class="text-[11px] text-amber-700 font-semibold flex items-center gap-1.5"><Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />{tr('Looking for an online rider…', 'অনলাইন রাইডার খোঁজা হচ্ছে…')}</span>
		{:else}
			<span class="text-[11px] text-slate-400 inline-flex items-center gap-1"><Clock class="w-3 h-3" aria-hidden="true" />{new Date(req.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', { timeZone: 'Asia/Dhaka' })}</span>
		{/if}

		{#if req.status === 'placed' || req.status === 'rider_assigned'}
			<button
				type="button"
				onclick={() => oncancel(req)}
				class="inline-flex items-center gap-1 px-3 min-h-10 text-[11px] font-bold text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer"
				aria-label={tr(`Cancel rider request ${req.tracking_code}`, `রাইডার রিকোয়েস্ট ${req.tracking_code} বাতিল করুন`)}
			>
				<XCircle class="w-4 h-4" aria-hidden="true" />{tr('Cancel', 'বাতিল করুন')}
			</button>
		{/if}
	</div>
</li>
