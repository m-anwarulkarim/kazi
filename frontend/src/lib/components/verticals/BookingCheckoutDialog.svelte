<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import type { VerticalConfig, VerticalOffer } from '$lib/config/verticals-catalog';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import InteractiveSeatMap from './InteractiveSeatMap.svelte';
	import VerticalIcon from './VerticalIcon.svelte';
	import {
		Wallet,
		Banknote,
		Calendar,
		MapPin,
		CheckCircle2,
		Loader2,
		Video,
		MessageSquare,
		Phone,
		AlertCircle
	} from 'lucide-svelte';

	let {
		open = $bindable(false),
		offer = null as VerticalOffer | null,
		config,
		walletBalanceBdt = 0,
		defaultAddress = '',
		submitting = false,
		onConfirm
	}: {
		open?: boolean;
		offer: VerticalOffer | null;
		config: VerticalConfig;
		walletBalanceBdt?: number;
		defaultAddress?: string;
		submitting?: boolean;
		onConfirm: (payload: Record<string, any>) => Promise<void> | void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	let address = $state('');
	let scheduledAt = $state('');
	let paymentMethod = $state<'wallet' | 'cod'>('cod');
	let quantity = $state(1);
	let selectedSeats = $state<string[]>([]);
	let notes = $state('');
	let consultMode = $state<'video' | 'audio' | 'chat'>('video');
	let symptoms = $state('');
	let customDonationBdt = $state(100);
	let charityType = $state<'voluntary' | 'fixed' | 'roundup'>('voluntary');

	$effect(() => {
		if (open && offer) {
			address = defaultAddress || '';
			scheduledAt = '';
			quantity = 1;
			selectedSeats = [];
			notes = '';
			symptoms = '';
			consultMode = 'video';
			customDonationBdt = offer.price_bdt > 0 ? offer.price_bdt : 200;
			paymentMethod = walletBalanceBdt >= (offer.price_bdt || 0) && walletBalanceBdt > 0 ? 'wallet' : 'cod';
		}
	});

	let hasSeatGrid = $derived.by(() => {
		if (!offer) return false;
		const rows = Number(offer.metadata?.rows || 0);
		const cols = Number(offer.metadata?.cols || 0);
		return (offer.vertical === 'events' || offer.vertical === 'transport') && rows > 0 && cols > 0;
	});

	let vipRows = $derived<string[]>(
		Array.isArray(offer?.metadata?.vip_rows) ? offer.metadata.vip_rows : []
	);
	let vipPriceBdt = $derived(Number(offer?.metadata?.vip_price_bdt || 0));

	let totalBdt = $derived.by(() => {
		if (!offer) return 0;
		if (offer.vertical === 'charity' && (offer.metadata?.allow_custom_amount || offer.price_bdt === 0)) {
			return Math.max(10, Number(customDonationBdt || 0));
		}
		if (hasSeatGrid) {
			return selectedSeats.reduce((sum, label) => {
				const row = label.slice(0, 1).toUpperCase();
				const isVip = vipRows.map((v) => v.toUpperCase()).includes(row);
				return sum + (isVip && vipPriceBdt > 0 ? vipPriceBdt : offer.price_bdt);
			}, 0);
		}
		return offer.price_bdt * Math.max(1, quantity);
	});

	let walletShortfall = $derived(paymentMethod === 'wallet' && walletBalanceBdt < totalBdt);
	let canSubmit = $derived.by(() => {
		if (!offer || submitting || walletShortfall) return false;
		if (hasSeatGrid && selectedSeats.length === 0) return false;
		if ((offer.vertical === 'home' || offer.vertical === 'beauty' || offer.vertical === 'laundry') && !address.trim()) {
			return false;
		}
		return true;
	});

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!offer || !canSubmit) return;
		onConfirm({
			vertical: config.slug,
			offer_id: offer.id,
			service_title: offer.title,
			provider_name: offer.provider_name,
			address: address.trim(),
			scheduled_at: scheduledAt ? new Date(scheduledAt).toISOString() : new Date().toISOString(),
			payment_method: paymentMethod,
			seat_labels: hasSeatGrid ? selectedSeats : [],
			quantity: hasSeatGrid ? selectedSeats.length : quantity,
			amount_bdt: offer.vertical === 'charity' ? totalBdt : offer.price_bdt,
			consult_mode: offer.vertical === 'telehealth' ? consultMode : undefined,
			symptoms: offer.vertical === 'telehealth' ? symptoms.trim() : undefined,
			charity_type: offer.vertical === 'charity' ? charityType : undefined,
			notes: notes.trim()
		});
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-2xl max-h-[90vh] overflow-y-auto rounded-3xl p-0 bg-white dark:bg-slate-950 border border-slate-200 dark:border-white/10">
		{#if offer}
			<div class="bg-gradient-to-r {config.accent} text-white p-6 space-y-1">
				<div class="flex items-center justify-between gap-2">
					<Badge class="bg-white/20 text-white border-white/25 text-[10px] font-bold inline-flex items-center gap-1">
						<VerticalIcon slug={config.slug} class="w-3.5 h-3.5 shrink-0" />
						<span>{isBn ? config.badgeBn : config.badge}</span>
					</Badge>
					<span class="text-xs font-bold text-white/80">
						{isBn && offer.provider_name_bn ? offer.provider_name_bn : offer.provider_name}
					</span>
				</div>
				<h3 class="text-xl font-black pt-1">
					{isBn && offer.title_bn ? offer.title_bn : offer.title}
				</h3>
			</div>

			<form onsubmit={handleSubmit} class="p-5 sm:p-6 space-y-5 text-xs">
				<!-- Interactive Seat Grid for Events / Transport -->
				{#if hasSeatGrid}
					<div class="space-y-2">
						<div class="flex items-center justify-between">
							<p class="font-black text-slate-900 dark:text-white text-sm">
								{isBn ? 'আপনার সিট নির্বাচন করুন' : 'Select Your Seats'}
							</p>
							<span class="text-[11px] text-slate-500">
								{isBn ? 'সর্বোচ্চ ৬টি সিট একসাথে বুক করা যাবে' : 'Select up to 6 seats'}
							</span>
						</div>
						<InteractiveSeatMap
							rows={Number(offer.metadata?.rows || 5)}
							cols={Number(offer.metadata?.cols || 6)}
							{vipRows}
							basePriceBdt={offer.price_bdt}
							{vipPriceBdt}
							occupiedSeats={offer.occupied_seats || []}
							bind:selectedSeats
							vertical={offer.vertical}
						/>
						{#if selectedSeats.length === 0}
							<p class="text-rose-600 text-[11px] font-semibold">
								{isBn ? '* কমপক্ষে একটি খালি সিট নির্বাচন করুন' : '* Please select at least one available seat'}
							</p>
						{/if}
					</div>
				{/if}

				<!-- Context-Specific Inputs per Vertical -->
				{#if offer.vertical === 'telehealth'}
					<div class="space-y-3">
						<div>
							<p class="font-bold text-slate-700 dark:text-slate-200 mb-1.5">
								{isBn ? 'কনসালটেশন মাধ্যম' : 'Consultation Mode'}
							</p>
							<div class="grid grid-cols-3 gap-2">
								{#each [
									{ id: 'video', en: 'Video Call', bn: 'ভিডিও কল', icon: Video },
									{ id: 'audio', en: 'Audio Call', bn: 'অডিও কল', icon: Phone },
									{ id: 'chat', en: 'Live Chat', bn: 'লাইভ চ্যাট', icon: MessageSquare }
								] as m}
									{@const Icon = m.icon}
									<button
										type="button"
										onclick={() => (consultMode = m.id as any)}
										class={`h-10 rounded-xl border font-bold flex items-center justify-center gap-1.5 cursor-pointer transition-all ${
											consultMode === m.id
												? 'bg-[#00EB79]/15 border-[#00EB79] text-emerald-800 dark:text-[#00EB79]'
												: 'border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300'
										}`}
									>
										<Icon class="w-3.5 h-3.5" />
										{isBn ? m.bn : m.en}
									</button>
								{/each}
							</div>
						</div>
						<div>
							<label for="bk-sym" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
								{isBn ? 'রোগের লক্ষণ / বিবরণ' : 'Symptoms / Reason for Visit'}
							</label>
							<textarea
								id="bk-sym"
								rows="2"
								bind:value={symptoms}
								placeholder={isBn ? 'যেমন: ৩ দিন ধরে জ্বর ও গলা ব্যথা...' : 'Describe symptoms briefly for the doctor...'}
								class="w-full p-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
							></textarea>
						</div>
					</div>
				{:else if offer.vertical === 'charity'}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="bk-amt" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
								{isBn ? `অনুদানের পরিমাণ (${i18n.fxRates[country.current.currency]?.symbol ?? country.current.currency})` : `Donation Amount (${i18n.fxRates[country.current.currency]?.symbol ?? country.current.currency})`}
							</label>
							<input
								id="bk-amt"
								type="number"
								min="10"
								step="10"
								readonly={!offer.metadata?.allow_custom_amount && offer.price_bdt > 0}
								bind:value={customDonationBdt}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm font-bold"
							/>
						</div>
						<div>
							<label for="bk-ctype" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
								{isBn ? 'তহবিলের ধরন' : 'Contribution Type'}
							</label>
							<select
								id="bk-ctype"
								bind:value={charityType}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
							>
								<option value="voluntary">{isBn ? 'সাদাকা / সাধারণ অনুদান' : 'Sadaqah / Voluntary'}</option>
								<option value="fixed">{isBn ? 'জাকাত তহবিল' : 'Zakat Fund'}</option>
								<option value="roundup">{isBn ? 'খাদ্য ও দুর্যোগ ত্রাণ' : 'Food Bank / Relief'}</option>
							</select>
						</div>
					</div>
				{/if}

				<!-- Address & Schedule Row -->
				{#if offer.vertical !== 'charity'}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="bk-addr" class="font-bold flex items-center gap-1 mb-1 text-slate-700 dark:text-slate-200">
								<MapPin class="w-3.5 h-3.5 text-[#00EB79]" />
								{offer.vertical === 'telehealth'
									? (isBn ? 'রোগীর নাম ও ফোন / এলাকা' : 'Patient Contact / Area')
									: offer.vertical === 'events' || offer.vertical === 'transport'
										? (isBn ? 'যাত্রী / অংশগ্রহণকারীর নাম ও ফোন' : 'Attendee / Passenger Info')
										: (isBn ? 'সার্ভিসের ঠিকানা *' : 'Service Address *')}
							</label>
							<input
								id="bk-addr"
								bind:value={address}
								required={offer.vertical === 'home' || offer.vertical === 'beauty' || offer.vertical === 'laundry'}
								placeholder={isBn ? 'বাসা নং, রোড, এলাকা লিখুন' : 'House, road, area...'}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
							/>
						</div>
						<div>
							<label for="bk-time" class="font-bold flex items-center gap-1 mb-1 text-slate-700 dark:text-slate-200">
								<Calendar class="w-3.5 h-3.5 text-[#00EB79]" />
								{isBn ? 'পছন্দের তারিখ ও সময়' : 'Preferred Date & Time'}
							</label>
							<input
								id="bk-time"
								type="datetime-local"
								bind:value={scheduledAt}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
							/>
						</div>
					</div>
				{/if}

				{#if !hasSeatGrid && offer.vertical !== 'charity' && offer.vertical !== 'telehealth'}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="bk-qty" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
								{isBn ? 'সংখ্যা / প্যাক' : 'Quantity / Guests'}
							</label>
							<input
								id="bk-qty"
								type="number"
								min="1"
								max="10"
								bind:value={quantity}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm font-bold"
							/>
						</div>
						<div>
							<label for="bk-notes" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
								{isBn ? 'অতিরিক্ত নির্দেশনা (ঐচ্ছিক)' : 'Notes (Optional)'}
							</label>
							<input
								id="bk-notes"
								bind:value={notes}
								placeholder={isBn ? 'বিশেষ কোনো তথ্য থাকলে লিখুন' : 'Any special request...'}
								class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
							/>
						</div>
					</div>
				{:else}
					<div>
						<label for="bk-notes2" class="font-bold block mb-1 text-slate-700 dark:text-slate-200">
							{offer.vertical === 'charity' ? (isBn ? 'দাতার নাম বা দোয়ার নোট (ঐচ্ছিক)' : 'Donor Note (Optional)') : (isBn ? 'অতিরিক্ত নির্দেশনা (ঐচ্ছিক)' : 'Notes (Optional)')}
						</label>
						<input
							id="bk-notes2"
							bind:value={notes}
							placeholder={isBn ? 'ঐচ্ছিক নোট...' : 'Optional note...'}
							class="w-full h-11 px-3 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-slate-900 text-sm"
						/>
					</div>
				{/if}

				<!-- Real Payment Method Selection -->
				<div class="space-y-2">
					<p class="font-bold text-slate-700 dark:text-slate-200">
						{isBn ? 'পেমেন্ট মাধ্যম নির্বাচন করুন' : 'Payment Method'}
					</p>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						<button
							type="button"
							onclick={() => (paymentMethod = 'wallet')}
							class={`p-3 rounded-2xl border text-left transition-all cursor-pointer flex items-center justify-between ${
								paymentMethod === 'wallet'
									? 'border-[#00EB79] bg-[#00EB79]/10'
									: 'border-slate-200 dark:border-white/10'
							}`}
						>
							<div class="flex items-center gap-2.5">
								<Wallet class="w-4 h-4 text-[#00EB79]" />
								<div>
									<p class="font-black text-slate-900 dark:text-white">KAZI Wallet</p>
									<p class="text-[11px] text-slate-500">
										{isBn ? 'ব্যালেন্স:' : 'Balance:'} {formatPrice(walletBalanceBdt)}
									</p>
								</div>
							</div>
							{#if paymentMethod === 'wallet'}
								<CheckCircle2 class="w-4 h-4 text-[#00EB79]" />
							{/if}
						</button>

						<button
							type="button"
							onclick={() => (paymentMethod = 'cod')}
							class={`p-3 rounded-2xl border text-left transition-all cursor-pointer flex items-center justify-between ${
								paymentMethod === 'cod'
									? 'border-[#00EB79] bg-[#00EB79]/10'
									: 'border-slate-200 dark:border-white/10'
							}`}
						>
							<div class="flex items-center gap-2.5">
								<Banknote class="w-4 h-4 text-emerald-600" />
								<div>
									<p class="font-black text-slate-900 dark:text-white">
										{isBn ? 'ক্যাশ / সার্ভিসের সময় পেমেন্ট' : 'Cash / Pay Later'}
									</p>
									<p class="text-[11px] text-slate-500">
										{isBn ? 'সার্ভিস/কালেকশনের সময় পরিশোধ' : 'Pay on service or collection'}
									</p>
								</div>
							</div>
							{#if paymentMethod === 'cod'}
								<CheckCircle2 class="w-4 h-4 text-[#00EB79]" />
							{/if}
						</button>
					</div>

					{#if walletShortfall}
						<div class="rounded-xl bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-500/30 p-3 flex items-center justify-between gap-2 text-rose-700 dark:text-rose-300">
							<span class="flex items-center gap-1.5 font-semibold text-[11px]">
								<AlertCircle class="w-4 h-4 shrink-0" />
								{isBn
									? `ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ${formatPrice(totalBdt)})। টপ-আপ করুন অথবা Cash বেছে নিন।`
									: `Insufficient wallet balance (need ${formatPrice(totalBdt)}). Top up or switch to Cash.`}
							</span>
							<a href="/wallet" class="font-black underline shrink-0 text-[11px]">
								{isBn ? 'টপ-আপ' : 'Top up'}
							</a>
						</div>
					{/if}
				</div>

				<!-- Footer Confirm Bar -->
				<div class="flex flex-wrap items-center justify-between gap-3 pt-4 border-t border-slate-200 dark:border-white/10">
					<div>
						<p class="text-[11px] text-slate-500">{isBn ? 'সর্বমোট মূল্য' : 'Total Payable'}</p>
						<p class="text-2xl font-black text-emerald-600 dark:text-[#00EB79] font-mono">
							{formatPrice(totalBdt)}
						</p>
					</div>
					<div class="flex items-center gap-2">
						<Button type="button" variant="outline" onclick={() => (open = false)} class="rounded-xl h-11 px-4 text-xs font-bold cursor-pointer">
							{isBn ? 'বাতিল' : 'Cancel'}
						</Button>
						<Button
							type="submit"
							disabled={!canSubmit}
							class="rounded-xl h-11 px-6 bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] text-xs font-black cursor-pointer disabled:opacity-50"
						>
							{#if submitting}
								<Loader2 class="w-4 h-4 animate-spin mr-1.5" />
								{isBn ? 'প্রসেস হচ্ছে...' : 'Processing...'}
							{:else}
								<CheckCircle2 class="w-4 h-4 mr-1.5" />
								{isBn ? `${formatPrice(totalBdt)} — কনফার্ম করুন` : `${formatPrice(totalBdt)} — Confirm`}
							{/if}
						</Button>
					</div>
				</div>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
