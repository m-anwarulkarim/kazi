<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Bike, Clock, MapPin, Navigation, Store, X, AlertCircle } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { formatNumber, formatPrice, i18n, t } from '$lib/i18n/index.svelte.js';
	import { formatDistanceLabel } from '$lib/utils/delivery-eta';
	import type { DispatchOffer } from '../_lib/types';

	let {
		offer,
		responding,
		onRespond
	}: {
		offer: DispatchOffer | null;
		responding: boolean;
		onRespond: (offerId: string, accept: boolean, reason?: string) => Promise<void> | void;
	} = $props();

	let nowMs = $state(Date.now());
	let declineReason = $state('too_far');
	let showDeclineOptions = $state(false);

	const tick = setInterval(() => {
		nowMs = Date.now();
	}, 500);

	onDestroy(() => clearInterval(tick));

	const remainingSec = $derived.by(() => {
		if (!offer?.expires_at) return 0;
		const diff = Math.ceil((new Date(offer.expires_at).getTime() - nowMs) / 1000);
		return Math.max(0, diff);
	});

	const progressPct = $derived(Math.min(100, Math.round((remainingSec / 30) * 100)));

	const DECLINE_REASONS = [
		{ id: 'too_far', en: 'Too Far', bn: '' },
		{ id: 'busy', en: 'Busy / On Break', bn: '' },
		{ id: 'vehicle_issue', en: 'Vehicle Issue', bn: '' },
		{ id: 'other', en: 'Other', bn: '' }
	];
</script>

{#if offer && remainingSec > 0}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/70 backdrop-blur-sm p-4"
		role="dialog"
		aria-modal="true"
		aria-label={t('ui_new_delivery_offer')}
	>
		<div class="w-full max-w-md rounded-3xl bg-white dark:bg-slate-900 border-2 border-[#00EB79] shadow-2xl overflow-hidden animate-in fade-in zoom-in-95 duration-200">
			<!-- Countdown Header -->
			<div class="bg-[#04110D] text-white px-5 py-4 space-y-2.5">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2.5">
						<span class="w-9 h-9 rounded-xl bg-[#00EB79] text-[#04110D] flex items-center justify-center shrink-0">
							<Bike class="w-5 h-5" />
						</span>
						<div>
							<p class="text-[11px] font-bold uppercase tracking-wider text-[#00EB79]">
								{t('ui_incoming_dispatch_offer')}
							</p>
							<h3 class="text-base font-black leading-tight">
								#{offer.order_number || offer.order_id.slice(0, 8)}
							</h3>
						</div>
					</div>
					<div class="text-right">
						<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-white/10 font-mono text-sm font-black {remainingSec <= 8 ? 'text-rose-400 animate-pulse' : 'text-[#00EB79]'}">
							<Clock class="w-3.5 h-3.5" />
							{formatNumber(remainingSec)}s
						</span>
					</div>
				</div>
				<div class="h-1.5 w-full rounded-full bg-white/15 overflow-hidden">
					<div
						class="h-full transition-all duration-500 {remainingSec <= 8 ? 'bg-rose-500' : 'bg-[#00EB79]'}"
						style="width: {progressPct}%"
					></div>
				</div>
			</div>

			<div class="p-5 space-y-4">
				<!-- Metrics Row -->
				<div class="grid grid-cols-3 gap-2 text-center">
					<div class="p-2.5 rounded-2xl bg-slate-50 dark:bg-slate-800 border border-slate-200/70 dark:border-slate-700">
						<p class="text-[10px] font-bold text-slate-500 uppercase">{t('ui_pickup')}</p>
						<p class="text-sm font-black text-slate-900 dark:text-white font-mono mt-0.5">
							{formatDistanceLabel(offer.distance_km)}
						</p>
					</div>
					<div class="p-2.5 rounded-2xl bg-slate-50 dark:bg-slate-800 border border-slate-200/70 dark:border-slate-700">
						<p class="text-[10px] font-bold text-slate-500 uppercase">{t('ui_prep')}</p>
						<p class="text-sm font-black text-slate-900 dark:text-white font-mono mt-0.5">
							~{offer.estimated_prep_time || 25}m
						</p>
					</div>
					<div class="p-2.5 rounded-2xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800">
						<p class="text-[10px] font-bold text-emerald-700 dark:text-emerald-300 uppercase">
							{offer.payment_method === 'cod' ? 'COD' : (t('ui_order_3'))}
						</p>
						<p class="text-sm font-black text-emerald-800 dark:text-emerald-200 font-mono mt-0.5">
							{formatPrice(Math.round((offer.total_amount || 0) / 100))}
						</p>
					</div>
				</div>

				<!-- Pickup & Dropoff -->
				<div class="space-y-2.5 text-xs">
					<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70">
						<Store class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
						<div class="min-w-0">
							<p class="font-bold text-slate-900 dark:text-white truncate">
								{offer.merchant_name || (t('restaurant_pickup_135'))}
							</p>
							{#if offer.merchant_address}
								<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-2">{offer.merchant_address}</p>
							{/if}
						</div>
					</div>
					<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70">
						<MapPin class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
						<div class="min-w-0">
							<p class="font-bold text-slate-900 dark:text-white">
								{t('ui_customer_dropoff')}
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-2">
								{offer.delivery_address || '—'}
							</p>
						</div>
					</div>
				</div>

				{#if showDeclineOptions}
					<div class="p-3 rounded-2xl bg-rose-50/70 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 space-y-2.5">
						<p class="text-xs font-bold text-rose-900 dark:text-rose-200 flex items-center gap-1.5">
							<AlertCircle class="w-3.5 h-3.5" />
							{t('ui_select_decline_reason')}
						</p>
						<div class="flex flex-wrap gap-1.5">
							{#each DECLINE_REASONS as r}
								<button
									type="button"
									onclick={() => (declineReason = r.id)}
									class="px-2.5 py-1 rounded-lg text-[11px] font-bold border transition-all cursor-pointer {declineReason === r.id
										? 'bg-rose-600 border-rose-600 text-white'
										: 'bg-white dark:bg-slate-900 border-rose-200 dark:border-rose-800 text-rose-800 dark:text-rose-200'}"
								>
									{i18n.isBangla ? r.bn : r.en}
								</button>
							{/each}
						</div>
						<div class="flex gap-2 pt-1">
							<Button
								variant="outline"
								size="sm"
								onclick={() => (showDeclineOptions = false)}
								class="flex-1 rounded-xl text-xs cursor-pointer"
							>
								{t('ui_back')}
							</Button>
							<Button
								size="sm"
								disabled={responding}
								onclick={() => onRespond(offer!.id, false, declineReason)}
								class="flex-1 rounded-xl bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs cursor-pointer"
							>
								{t('ui_confirm_decline')}
							</Button>
						</div>
					</div>
				{:else}
					<div class="flex gap-2.5 pt-1">
						<Button
							type="button"
							variant="outline"
							disabled={responding}
							onclick={() => (showDeclineOptions = true)}
							class="h-12 px-4 rounded-2xl border-rose-200 text-rose-600 hover:bg-rose-50 font-bold text-xs cursor-pointer"
						>
							<X class="w-4 h-4 mr-1" />
							{t('ui_decline_2')}
						</Button>
						<Button
							type="button"
							disabled={responding}
							onclick={() => onRespond(offer!.id, true)}
							class="flex-1 h-12 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-black text-sm shadow-lg shadow-[#00EB79]/25 cursor-pointer"
						>
							<Navigation class="w-4 h-4 mr-1.5" />
							{responding
								? (t('ui_accepting'))
								: (t('ui_accept_delivery'))}
						</Button>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
