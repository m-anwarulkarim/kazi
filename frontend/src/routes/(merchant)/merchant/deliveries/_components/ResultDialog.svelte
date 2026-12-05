<script lang="ts">
	import { Copy, MessageCircle, MessageSquare } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toNum, tr } from '../../_lib/format';
	import ConfirmDialog from '../../_components/ConfirmDialog.svelte';
	import { copy, km, otpMessage, smsLink, whatsappLink, type BookingResult } from '../shared';

	let {
		result,
		storeName,
		money,
		onclose
	}: { result: BookingResult | null; storeName: string; money: (v: unknown) => string; onclose: () => void } = $props();

	const scheduled = $derived(!!result?.scheduled_at);
	const otpText = (r: BookingResult) => (r.delivery_otp ? otpMessage(storeName, r.delivery_otp, r.tracking_code) : '');
	const fmtWhen = (iso: string) => new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

{#snippet codeRow(label: string, value: string, copyLabel: string, tone: 'plain' | 'amber' | 'green', big: boolean)}
	<div class="flex items-center justify-between gap-2 p-3 {tone === 'amber' ? 'bg-amber-500/10' : tone === 'green' ? 'bg-emerald-500/10' : ''}">
		<div class="min-w-0">
			<div class="text-[10px] font-bold uppercase text-muted-foreground">{label}</div>
			<div class="break-all font-mono font-black {big ? 'text-xl tracking-widest' : 'text-sm text-primary'}">{value}</div>
		</div>
		<Button type="button" variant="outline" size="icon" class="h-11 w-11 shrink-0" onclick={() => copy(value, copyLabel)} aria-label={tr('Copy', 'কপি') + ' ' + copyLabel}>
			<Copy class="h-4 w-4" />
		</Button>
	</div>
{/snippet}

<ConfirmDialog
	open={result !== null}
	tone="info"
	title={scheduled ? tr('Delivery scheduled', 'ডেলিভারি শিডিউল হয়েছে') : result?.assigned ? t('rider_confirmed') : t('rider_request_created')}
	confirmLabel={t('ref_done')}
	cancelLabel={t('pm_close')}
	onconfirm={onclose}
	oncancel={onclose}
>
	{#if result}
		{@const r = result}
		<p class="text-xs text-muted-foreground">
			{#if scheduled && r.scheduled_at}
				{tr(`Pickup is set for ${fmtWhen(r.scheduled_at)}. A delivery partner is assigned shortly before then.`, `${fmtWhen(r.scheduled_at)}-এ পিকআপ নির্ধারিত। তার একটু আগে কুরিয়ার / ডেলিভারি বয় নির্ধারিত হবে।`)}
			{:else if r.assigned && r.driver}
				{tr(
					`${r.driver.full_name ?? 'A delivery partner'}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ''} ${r.driver.vehicle_number})` : ''} is heading to your store.`,
					`${r.driver.full_name ?? 'একজন কুরিয়ার / ডেলিভারি বয়'}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ''} ${r.driver.vehicle_number})` : ''} আপনার স্টোরে আসছেন।`
				)}
			{:else}
				{tr('No delivery partner accepted yet — nearby delivery partners are being notified. You will see them here once assigned.', 'এখনো কোনো ডেলিভারি বয় নেননি — কাছের কুরিয়ার / ডেলিভারি বয়দের জানানো হচ্ছে। নির্ধারিত হলে এখানে দেখতে পাবেন।')}
			{/if}
		</p>

		<div class="divide-y rounded-xl border text-xs">
			{@render codeRow(t('tracking_code'), r.tracking_code, t('tracking_code'), 'plain', false)}
			{#if r.pickup_pin}{@render codeRow(t('pickup_pin_tell_the_rider'), r.pickup_pin, t('pickup_pin_160'), 'amber', true)}{/if}
			{#if r.delivery_otp}
				{@render codeRow(tr('Customer OTP — give to the customer', 'কাস্টমার ওটিপি — কাস্টমারকে দিন'), r.delivery_otp, t('delivery_otp'), 'green', true)}
				<div class="flex gap-2 bg-emerald-500/10 px-3 pb-3">
					<a href={whatsappLink(r.receiver_phone, otpText(r))} target="_blank" rel="noopener noreferrer" class="inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-xl border bg-card text-[11px] font-bold hover:bg-accent">
						<MessageCircle class="h-4 w-4" aria-hidden="true" />{tr('Send on WhatsApp', 'WhatsApp-এ পাঠান')}
					</a>
					<a href={smsLink(r.receiver_phone, otpText(r))} class="inline-flex min-h-11 flex-1 items-center justify-center gap-1.5 rounded-xl border bg-card text-[11px] font-bold hover:bg-accent">
						<MessageSquare class="h-4 w-4" aria-hidden="true" />{tr('Send SMS', 'SMS পাঠান')}
					</a>
				</div>
			{/if}
			<div class="flex items-center justify-between gap-2 p-3">
				<span class="text-muted-foreground">{t('delivery_fee_7')}</span>
				<span class="font-mono font-black">
					{r.delivery_fee_bdt !== undefined ? money(r.delivery_fee_bdt) : r.delivery_fee !== undefined ? money(r.delivery_fee / 100) : '—'}
					{#if r.distance_km}<span class="font-semibold text-muted-foreground"> · {km(toNum(r.distance_km))}</span>{/if}
				</span>
			</div>
			<div class="p-3 text-muted-foreground"><b class="text-foreground">{r.receiver}</b> · {r.dropoff}</div>
		</div>
		<p class="text-[11px] text-muted-foreground">{tr('Share the OTP only with the customer. The delivery partner asks for it at delivery.', 'ওটিপি শুধু কাস্টমারকে দিন। ডেলিভারির সময় ডেলিভারি বয় এটি চাইবেন।')}</p>
	{/if}
</ConfirmDialog>
