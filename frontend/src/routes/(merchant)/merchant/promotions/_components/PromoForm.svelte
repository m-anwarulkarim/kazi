<script lang="ts">
	import { goto } from '$app/navigation';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		PROMO_TYPES,
		getPromoTypeConfig,
		getDiscountBadgeText,
		toLocalDatetimeInput,
		type PromoFormState,
		type PromoType
	} from '../_lib/promotions';
	import {
		Sparkles,
		Calendar,
		Coins,
		Layers,
		CheckCircle2,
		ArrowLeft,
		Ticket,
		Clock,
		Loader2
	} from 'lucide-svelte';

	let {
		form = $bindable<PromoFormState>(),
		isEditing = false,
		saving = false,
		onSubmit
	}: {
		form: PromoFormState;
		isEditing?: boolean;
		saving?: boolean;
		onSubmit: (e: SubmitEvent) => void;
	} = $props();

	const isBn = $derived(i18n.isBangla);
	const activeTypeConfig = $derived(getPromoTypeConfig(form.promo_type));
	const ActiveIcon = $derived(activeTypeConfig.icon);

	function setDuration(days: number) {
		const start = form.starts_at ? new Date(form.starts_at) : new Date();
		const end = new Date(start.getTime() + days * 24 * 60 * 60 * 1000);
		form.ends_at = toLocalDatetimeInput(end);
	}

	function formatDatePreview(iso: string): string {
		if (!iso) return t('no_expiry_set');
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
	}
</script>

<form onsubmit={onSubmit} class="space-y-8">
	<div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
		<!-- Left / Main Form Column (7 cols) -->
		<div class="lg:col-span-7 space-y-6">
			<!-- Section 1: Basic Info -->
			<div class="bg-background p-6 rounded-3xl border border-border/80 shadow-xs space-y-5">
				<div class="flex items-center gap-2.5 pb-3 border-b border-border">
					<div class="w-8 h-8 rounded-xl bg-primary/10 text-primary flex items-center justify-center">
						<Ticket class="w-4 h-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-foreground">
							{t('promotion_title_type')}
						</h2>
						<p class="text-[11px] text-muted-foreground">
							{t('choose_an_engaging_title_and_the_discount_model')}
						</p>
					</div>
				</div>

				<!-- Title -->
				<div class="space-y-1.5">
					<label for="promo-title" class="text-xs font-bold text-foreground flex items-center justify-between">
						<span>{t('promotion_title')}</span>
						<span class="text-[10px] text-muted-foreground font-normal">{form.title.length}/100</span>
					</label>
					<input
						id="promo-title"
						type="text"
						bind:value={form.title}
						maxlength="100"
						required
						placeholder={t('eg_weekend_biryani_20_off')}
						class="w-full px-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all font-medium"
					/>
				</div>

				<!-- Promotion Type Cards -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-foreground block">
						{t('select_discount_type')}
					</span>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						{#each PROMO_TYPES as type (type.key)}
							{@const Icon = type.icon}
							{@const selected = form.promo_type === type.key}
							<button
								type="button"
								onclick={() => {
									form.promo_type = type.key;
									if (type.key === 'free_delivery') {
										form.discount_value = 100;
									} else if (type.key === 'bogo') {
										form.discount_value = 1;
									} else if (form.discount_value > 100 && type.key === 'percentage') {
										form.discount_value = 20;
									}
								}}
								class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer relative flex flex-col justify-between gap-2.5 {selected ? 'border-primary bg-primary/5 shadow-xs ring-1 ring-primary' : 'border-border/80 bg-muted/40 hover:bg-muted hover:border-border'}"
							>
								<div class="flex items-center justify-between">
									<div class="w-8 h-8 rounded-xl {type.badgeBg} {type.badgeText} flex items-center justify-center">
										<Icon class="w-4 h-4" />
									</div>
									{#if selected}
										<CheckCircle2 class="w-4 h-4 text-primary" />
									{/if}
								</div>
								<div>
									<p class="text-xs font-bold text-foreground">
										{isBn ? type.titleBn : type.titleEn}
									</p>
									<p class="text-[10px] text-muted-foreground mt-0.5 line-clamp-2">
										{isBn ? type.descBn : type.descEn}
									</p>
								</div>
							</button>
						{/each}
					</div>
				</div>
			</div>

			<!-- Section 2: Discount & Order Rules -->
			<div class="bg-background p-6 rounded-3xl border border-border/80 shadow-xs space-y-5">
				<div class="flex items-center gap-2.5 pb-3 border-b border-border">
					<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<Coins class="w-4 h-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-foreground">
							{t('discount_order_conditions')}
						</h2>
						<p class="text-[11px] text-muted-foreground">
							{t('specify_discount_values_minimum_spend_and_limits')}
						</p>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Discount Value (hidden/fixed for BOGO & Free Delivery) -->
					{#if form.promo_type === 'percentage'}
						<div class="space-y-1.5">
							<label for="discount-val" class="text-xs font-bold text-foreground block">
								{t('discount_percentage')}
							</label>
							<div class="relative">
								<input
									id="discount-val"
									type="number"
									min="1"
									max="100"
									bind:value={form.discount_value}
									required
									class="w-full pl-4 pr-10 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-semibold"
								/>
								<span class="absolute right-4 top-1/2 -translate-y-1/2 text-xs font-bold text-muted-foreground">%</span>
							</div>
						</div>
					{:else if form.promo_type === 'flat'}
						<div class="space-y-1.5">
							<label for="discount-val-flat" class="text-xs font-bold text-foreground block">
								{t('discount_amount_bdt')}
							</label>
							<div class="relative">
								<input
									id="discount-val-flat"
									type="number"
									min="0.01"
									step="0.01"
									inputmode="decimal"
									bind:value={form.discount_value}
									required
									class="w-full pl-8 pr-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-semibold"
								/>
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-muted-foreground">{country.currencySymbol}</span>
							</div>
						</div>
					{/if}

					<!-- Min Order Amount -->
					<div class="space-y-1.5">
						<label for="min-order" class="text-xs font-bold text-foreground block">
							{t('comm_field_min_order')}
						</label>
						<div class="relative">
							<input
								id="min-order"
								type="number"
								min="0"
								step="0.01"
								inputmode="decimal"
								bind:value={form.min_order_bdt}
								class="w-full pl-8 pr-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-semibold"
							/>
							<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-muted-foreground">{country.currencySymbol}</span>
						</div>
						<p class="text-[10px] text-muted-foreground">{t('0_means_no_minimum_order_required')}</p>
					</div>

					<!-- Max Discount (for percentage) -->
					{#if form.promo_type === 'percentage'}
						<div class="space-y-1.5">
							<label for="max-discount" class="text-xs font-bold text-foreground block">
								{t('maximum_discount_cap_bdt_optional')}
							</label>
							<div class="relative">
								<input
									id="max-discount"
									type="number"
									min="0.01"
									step="0.01"
									inputmode="decimal"
									bind:value={form.max_discount_bdt}
									placeholder={t('unlimited_eg_100')}
									class="w-full pl-8 pr-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
								/>
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-muted-foreground">{country.currencySymbol}</span>
							</div>
						</div>
					{/if}

					<!-- Usage Limit -->
					<div class="space-y-1.5">
						<label for="usage-limit" class="text-xs font-bold text-foreground block">
							{t('total_usage_limit_optional')}
						</label>
						<input
							id="usage-limit"
							type="number"
							min="1"
							bind:value={form.usage_limit}
							placeholder={t('unlimited_eg_50')}
							class="w-full px-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
						/>
						<p class="text-[10px] text-muted-foreground">{t('leave_empty_for_unlimited_redemptions')}</p>
					</div>
				</div>
			</div>

			<!-- Section 3: Schedule & Duration -->
			<div class="bg-background p-6 rounded-3xl border border-border/80 shadow-xs space-y-5">
				<div class="flex items-center justify-between pb-3 border-b border-border flex-wrap gap-2">
					<div class="flex items-center gap-2.5">
						<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
							<Clock class="w-4 h-4" />
						</div>
						<div>
							<h2 class="text-sm font-bold text-foreground">
								{t('schedule_validity')}
							</h2>
							<p class="text-[11px] text-muted-foreground">
								{t('when_this_promotion_begins_and_ends')}
							</p>
						</div>
					</div>

					<!-- Quick Presets -->
					<div class="flex items-center gap-1.5">
						<span class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider hidden sm:inline">{t('duration')}</span>
						<button
							type="button"
							onclick={() => setDuration(3)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-muted hover:bg-muted text-muted-foreground cursor-pointer"
						>
							3 days
						</button>
						<button
							type="button"
							onclick={() => setDuration(7)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-muted hover:bg-muted text-muted-foreground cursor-pointer"
						>
							7 days
						</button>
						<button
							type="button"
							onclick={() => setDuration(15)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-muted hover:bg-muted text-muted-foreground cursor-pointer"
						>
							15 days
						</button>
						<button
							type="button"
							onclick={() => setDuration(30)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-muted hover:bg-muted text-muted-foreground cursor-pointer"
						>
							1 month
						</button>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label for="starts-at" class="text-xs font-bold text-foreground block">
							{t('starts_at_118')}
						</label>
						<input
							id="starts-at"
							type="datetime-local"
							bind:value={form.starts_at}
							required
							class="w-full px-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-medium"
						/>
					</div>

					<div class="space-y-1.5">
						<label for="ends-at" class="text-xs font-bold text-foreground block">
							{t('ends_at_119')}
						</label>
						<input
							id="ends-at"
							type="datetime-local"
							bind:value={form.ends_at}
							required
							class="w-full px-4 h-11 text-xs bg-muted/50 border border-border rounded-2xl focus:bg-background focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary font-medium"
						/>
					</div>
				</div>
			</div>

			<!-- Action Buttons -->
			<div class="flex items-center justify-between pt-2">
				<Button
					type="button"
					variant="outline"
					onclick={() => goto('/merchant/promotions')}
					class="rounded-2xl border-border text-foreground hover:bg-muted h-11 px-5 font-bold text-xs cursor-pointer gap-2"
				>
					<ArrowLeft class="w-4 h-4" />
					<span>{t('cancel_back')}</span>
				</Button>

				<Button
					type="submit"
					disabled={saving}
					class="rounded-2xl bg-primary hover:bg-primary/90 text-white h-11 px-6 font-bold text-xs cursor-pointer shadow-md shadow-primary/20 gap-2"
				>
					{#if saving}
						<Loader2 class="w-4 h-4 animate-spin" />
						<span>{t('pm_saving')}</span>
					{:else}
						<CheckCircle2 class="w-4 h-4" />
						<span>
							{isEditing
								? (t('save_changes'))
								: (t('publish_promotion'))}
						</span>
					{/if}
				</Button>
			</div>
		</div>

		<!-- Right / Sticky Column: Live Customer Preview Card (5 cols) -->
		<div class="lg:col-span-5 lg:sticky lg:top-6 space-y-4">
			<div class="bg-gradient-to-br from-slate-900 via-slate-800 to-indigo-950 p-6 rounded-3xl text-white shadow-xl space-y-5 border border-border/50">
				<div class="flex items-center justify-between pb-3 border-b border-border/70">
					<div class="flex items-center gap-2">
						<Sparkles class="w-4 h-4 text-amber-400" />
						<span class="text-xs font-black uppercase tracking-wider text-muted-foreground">
							{t('live_customer_app_preview')}
						</span>
					</div>
					<Badge class="bg-amber-400/20 text-amber-300 border-amber-400/30 text-[10px] font-bold">
						{t('live_preview_120')}
					</Badge>
				</div>

				<p class="text-[11px] text-muted-foreground">
					{t('this_is_exactly_how_customers_will_see_your_coupon')}
				</p>

				<!-- Realistic Customer App Ticket/Coupon Card -->
				<div class="bg-background text-foreground rounded-2xl p-5 shadow-2xl relative overflow-hidden border border-border space-y-3">
					<!-- Top Banner -->
					<div class="flex items-start justify-between gap-3">
						<div class="flex items-center gap-2.5">
							<div class="w-10 h-10 rounded-xl {activeTypeConfig.badgeBg} {activeTypeConfig.badgeText} flex items-center justify-center shrink-0">
								<ActiveIcon class="w-5 h-5" />
							</div>
							<div>
								<span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-md {activeTypeConfig.badgeBg} {activeTypeConfig.badgeText}">
									{getDiscountBadgeText(form.promo_type, form.discount_value, isBn)}
								</span>
								<h3 class="text-sm font-black text-foreground mt-1 line-clamp-1">
									{form.title.trim() || (t('your_promotion_title'))}
								</h3>
							</div>
						</div>
					</div>

					<!-- Dashed separator -->
					<div class="border-t border-dashed border-border my-2"></div>

					<!-- Conditions & Validity -->
					<div class="space-y-1.5 text-xs text-muted-foreground">
						<div class="flex items-center justify-between text-[11px]">
							<span class="text-muted-foreground">{t('min_order_116')}</span>
							<span class="font-bold text-foreground">
								{form.min_order_bdt > 0 ? `${country.currencySymbol}${formatNumber(form.min_order_bdt)}` : (t('no_min_order_121'))}
							</span>
						</div>

						{#if form.promo_type === 'percentage' && form.max_discount_bdt}
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-muted-foreground">{t('max_discount')}</span>
								<span class="font-bold text-emerald-600">{country.currencySymbol}{formatNumber(form.max_discount_bdt)}</span>
							</div>
						{/if}

						<div class="flex items-center justify-between text-[11px]">
							<span class="text-muted-foreground">{t('valid_till')}</span>
							<span class="font-semibold text-foreground flex items-center gap-1">
								<Calendar class="w-3 h-3 text-muted-foreground" />
								{formatDatePreview(form.ends_at)}
							</span>
						</div>
					</div>

					<!-- Simulated Apply Button -->
					<div class="pt-2">
						<div class="w-full py-2 bg-primary text-white rounded-xl text-center text-xs font-bold shadow-sm">
							{t('apply_this_coupon')}
						</div>
					</div>
				</div>

				<div class="rounded-xl bg-muted/80 p-3 text-[11px] text-muted-foreground space-y-1 border border-border">
					<p class="font-bold text-muted-foreground flex items-center gap-1.5">
						<CheckCircle2 class="w-3.5 h-3.5 text-emerald-400" />
						{t('automatic_incart_discounts')}
					</p>
					<p class="text-muted-foreground text-[10px]">
						{t('customers_meeting_the_minimum_order_will_automatic')}
					</p>
				</div>
			</div>
		</div>
	</div>
</form>
