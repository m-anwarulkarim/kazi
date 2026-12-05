<script lang="ts">
	import { CalendarClock, CheckCircle2, Clock, Copy, KeyRound, Loader2, MessageCircle, MessageSquare, ShieldCheck, XCircle } from 'lucide-svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { toNum, tr } from '../../_lib/format';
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

	let { req, shopName, money, oncancel }: { req: RiderRequest; shopName: string; money: (v: unknown) => string; oncancel: (r: RiderRequest) => void } = $props();

	const st = $derived(statusBadge(req.status));
	const active = $derived(isActive(req.status));
	const current = $derived(stepIndex(req.status));
	const message = $derived(req.delivery_otp ? otpMessage(shopName, req.delivery_otp, req.tracking_code) : '');
</script>

<li
	class="p-4 rounded-2xl border space-y-3 {active
		? 'border-[#5B4DFF]/30 bg-card shadow-sm ring-1 ring-[#5B4DFF]/10'
		: 'border-border bg-muted/50/50'}"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex items-center gap-2 flex-wrap">
			<span class="font-mono text-xs font-black text-primary">#{req.tracking_code}</span>
			<span class="text-[10px] font-bold px-2 py-0.5 rounded-full border {st.cls}">{st.label}</span>
			{#if toNum(req.cod_amount) > 0}
				<span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded-full bg-amber-50 text-amber-800 border border-amber-200">COD {money(toNum(req.cod_amount) / 100)}</span>
			{:else}
				<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 border border-emerald-200">{t('prepaid')}</span>
			{/if}
		</div>
		<span class="font-mono text-sm font-black text-foreground">{t('fee_32')}: {money(toNum(req.delivery_fee) / 100)}</span>
	</div>

	<p class="text-xs text-foreground"><b>{req.receiver_name}</b> ({req.receiver_phone}) · {req.dropoff_address}</p>

	{#if active && current >= 0}
		<ol class="flex items-start" aria-label={t('delivery_progress')}>
			{#each STEPS as s, i (s.key)}
				<li class="flex-1 flex flex-col items-center relative" aria-current={i === current ? 'step' : undefined}>
					{#if i > 0}
						<span class="absolute top-[7px] right-1/2 w-full h-0.5 {i <= current ? 'bg-primary' : 'bg-slate-200'}" aria-hidden="true"></span>
					{/if}
					<span
						class="relative z-[1] w-4 h-4 rounded-full border-2 {i < current
							? 'bg-primary border-[#5B4DFF]'
							: i === current
								? 'bg-card border-[#5B4DFF] ring-4 ring-[#5B4DFF]/15'
								: 'bg-card border-slate-300'}"
					></span>
					<span class="mt-1 text-[10px] font-bold {i <= current ? 'text-slate-800' : 'text-muted-foreground'}">{tr(s.en, s.bn)}</span>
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
							<div class="text-[10px] font-bold text-amber-800 uppercase flex items-center gap-1"><KeyRound class="w-3 h-3" aria-hidden="true" />{t('pickup_pin_tell_the_rider')}</div>
							<div class="font-mono font-black text-2xl tracking-widest text-amber-950">{req.pickup_pin}</div>
						</div>
						<button
							type="button"
							onclick={() => copy(req.pickup_pin as string, t('pickup_pin_160'))}
							class="w-11 h-11 shrink-0 rounded-xl border border-amber-200 bg-card hover:bg-amber-100 flex items-center justify-center cursor-pointer"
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
							<div class="text-[10px] font-bold text-emerald-800 uppercase flex items-center gap-1"><ShieldCheck class="w-3 h-3" aria-hidden="true" />{t('customer_otp')}</div>
							<div class="font-mono font-black text-2xl tracking-widest text-emerald-950">{req.delivery_otp}</div>
						</div>
						<button
							type="button"
							onclick={() => copy(req.delivery_otp as string, t('delivery_otp'))}
							class="w-11 h-11 shrink-0 rounded-xl border border-emerald-200 bg-card hover:bg-emerald-100 flex items-center justify-center cursor-pointer"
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
							class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-10 rounded-lg bg-card border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
						>
							<MessageCircle class="w-3.5 h-3.5" aria-hidden="true" />WhatsApp
						</a>
						<a
							href={smsLink(req.receiver_phone, message)}
							class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-10 rounded-lg bg-card border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
						>
							<MessageSquare class="w-3.5 h-3.5" aria-hidden="true" />SMS
						</a>
					</div>
				</div>
			{/if}
		</div>
	{/if}

	<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-border/70">
		{#if req.driver_id}
			<div class="flex items-center gap-2 text-xs">
				<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" aria-hidden="true" />
				<span class="font-bold text-foreground">{req.driver_name || t('kazi_rider_16')}</span>
				{#if req.driver_vehicle_number}<span class="text-muted-foreground">({req.driver_vehicle_number})</span>{/if}
			</div>
		{:else if req.status === 'placed'}
			<span class="text-[11px] text-amber-700 font-semibold flex items-center gap-1.5"><Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />{t('looking_for_an_online_rider')}</span>
		{:else}
			<span class="text-[11px] text-muted-foreground inline-flex items-center gap-1"><Clock class="w-3 h-3" aria-hidden="true" />{new Date(req.created_at).toLocaleString(i18n.intlLocale, { timeZone: i18n.timezone })}</span>
			{#if req.scheduled_at && new Date(req.scheduled_at).getTime() > Date.now()}
				<span class="inline-flex items-center gap-1 rounded-full bg-primary/10 px-2 py-0.5 text-[11px] font-bold text-primary"><CalendarClock class="w-3 h-3" aria-hidden="true" />{tr('Scheduled', 'শিডিউল্ড')} · {new Date(req.scheduled_at).toLocaleString(i18n.intlLocale, { timeZone: i18n.timezone, dateStyle: 'medium', timeStyle: 'short' })}</span>
			{/if}
		{/if}

		{#if req.status === 'placed' || req.status === 'rider_assigned'}
			<button
				type="button"
				onclick={() => oncancel(req)}
				class="inline-flex items-center gap-1 px-3 min-h-10 text-[11px] font-bold text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer"
				aria-label={tr(`Cancel delivery request ${req.tracking_code}`, `ডেলিভারি রিকোয়েস্ট ${req.tracking_code} বাতিল করুন`)}
			>
				<XCircle class="w-4 h-4" aria-hidden="true" />{t('pm_cancel')}
			</button>
		{/if}
	</div>
</li>
