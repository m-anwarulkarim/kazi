<script lang="ts">
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Gift, Sparkles, ChevronRight, Ticket, CheckCircle2, ArrowRight, Clock } from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import {
		formatVoucherBadge,
		formatVoucherBenefit,
		formatMinSpend,
		formatExpiryShort,
		formatVerticalScope,
		eligibleStoresRoute
	} from '$lib/utils/voucher-format';

	interface Props {
		/** Narrows the strip to one vertical's coupons/offers (e.g. "food_delivery", "grocery",
		 * "pharmacy"). Omit on Home to show the store-wide strip across every vertical. */
		verticalSlug?: string;
	}
	let { verticalSlug }: Props = $props();

	interface StripCoupon {
		id: string;
		code: string;
		title: string;
		description?: string;
		type: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
		expires_at?: string;
		vertical_slug?: string;
		vertical_name?: string;
	}
	interface ClaimableOffer {
		id: string;
		title: string;
		subtitle?: string;
		badge_text?: string;
		cta_label: string;
		offer_type: string;
		banner_theme: 'emerald' | 'amber' | 'violet' | 'rose';
		max_claims_total?: number;
		max_claims_per_user: number;
		claimed_count: number;
		ends_at: string;
		is_claimed: boolean;
		issued_coupon_code?: string;
		reward_summary?: string;
		vertical_slug?: string;
		vertical_name?: string;
		min_order_amount?: number;
		reward_type?: string;
		reward_value?: number;
		reward_max_discount?: number;
		reward_expires_at?: string;
	}

	let coupons = $state<StripCoupon[]>([]);
	let featuredOffer = $state<ClaimableOffer | null>(null);
	let loading = $state(false);
	let claiming = $state(false);
	let justUnboxed = $state(false);
	let applyingCode = $state<string | null>(null);

	const themeClasses: Record<string, string> = {
		emerald: 'from-emerald-600 via-emerald-500 to-teal-600',
		amber: 'from-amber-500 via-orange-500 to-amber-600',
		violet: 'from-violet-600 via-purple-600 to-indigo-600',
		rose: 'from-rose-600 via-pink-600 to-rose-700'
	};

	const hasCartItems = $derived(cart.items.length > 0);

	async function loadStrip() {
		if (userLocation.isServiceable === false) {
			coupons = [];
			featuredOffer = null;
			return;
		}
		loading = true;
		try {
			const qs = verticalSlug ? `?vertical=${encodeURIComponent(verticalSlug)}` : '';
			const res = await api.get<{
				coupons: StripCoupon[];
				featured_offer: ClaimableOffer | null;
				all_offers: ClaimableOffer[];
			}>(`/offers/strip${qs}`);
			coupons = res.data?.coupons ?? [];
			featuredOffer = res.data?.featured_offer ?? null;
		} catch {
			coupons = [];
			featuredOffer = null;
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		void country.code;
		void userLocation.isServiceable;
		loadStrip();
	});

	async function handleCouponAction(c: StripCoupon) {
		applyingCode = c.code;
		try {
			await cart.applyCouponCode(c.code);
			if (!hasCartItems) {
				const target = eligibleStoresRoute(c.vertical_slug || verticalSlug);
				if (page.url.pathname !== target) {
					goto(target);
				}
			}
		} finally {
			applyingCode = null;
		}
	}

	function promptSignInForMystery() {
		toast.info('Please sign in to unbox your mystery gift and save it to your Voucher Wallet.');
		goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`);
	}

	async function claimOffer() {
		if (!featuredOffer || featuredOffer.is_claimed || claiming) return;
		if (!auth.isLoggedIn) {
			promptSignInForMystery();
			return;
		}
		claiming = true;
		try {
			const res = await api.post<{
				coupon_code?: string;
				reward_summary?: string;
				reward_type?: string;
				reward_value?: number;
				reward_max_discount?: number;
				min_order_amount?: number;
				reward_expires_at?: string;
			}>(`/offers/${featuredOffer.id}/claim`, {});

			featuredOffer = {
				...featuredOffer,
				is_claimed: true,
				issued_coupon_code: res.data?.coupon_code,
				reward_summary: res.data?.reward_summary,
				reward_type: res.data?.reward_type,
				reward_value: res.data?.reward_value,
				reward_max_discount: res.data?.reward_max_discount,
				min_order_amount: res.data?.min_order_amount,
				reward_expires_at: res.data?.reward_expires_at,
				claimed_count: featuredOffer.claimed_count + 1
			};
			justUnboxed = true;
			const benefit = formatVoucherBenefit({
				type: res.data?.reward_type,
				value: res.data?.reward_value,
				max_discount: res.data?.reward_max_discount,
				reward_summary: res.data?.reward_summary
			});
			toast.success(`Unlocked ${benefit}! Saved to your Voucher Wallet.`);
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) {
				promptSignInForMystery();
				return;
			}
			const msg = e instanceof ApiError ? e.message : 'Could not claim this offer';
			toast.error(msg);
		} finally {
			claiming = false;
		}
	}

	async function shopWithClaimedReward() {
		if (!featuredOffer) return;
		if (featuredOffer.issued_coupon_code) {
			await cart.applyCouponCode(featuredOffer.issued_coupon_code);
		}
		if (hasCartItems) {
			goto('/cart');
			return;
		}
		const target = eligibleStoresRoute(featuredOffer.vertical_slug || verticalSlug);
		if (page.url.pathname !== target) {
			goto(target);
		} else {
			goto('/offers?tab=available');
		}
	}
</script>

{#if coupons.length > 0 || featuredOffer}
	<section class="space-y-3">
		{#if coupons.length > 0}
			<div
				class="flex items-stretch gap-2.5 overflow-x-auto no-scrollbar scrollbar-none pb-0.5"
				role="region"
				aria-label="Available offers"
			>
				{#each coupons as c (c.id)}
					{@const badge = formatVoucherBadge(c)}
					{@const minSpend = formatMinSpend(c.min_order_amount)}
					{@const expiry = formatExpiryShort(c.expires_at)}
					{@const scope = formatVerticalScope(c.vertical_slug, c.vertical_name)}
					{@const isApplied = cart.couponCode.toUpperCase() === c.code.toUpperCase()}
					<div
						class="shrink-0 w-[265px] sm:w-[290px] flex items-center justify-between gap-3 p-3 rounded-2xl bg-white dark:bg-[#0B241B] border {isApplied
							? 'border-emerald-500 ring-1 ring-emerald-500/30'
							: 'border-slate-200/80 dark:border-emerald-500/25'} shadow-xs"
					>
						<div class="min-w-0 flex-1 space-y-1">
							<div class="flex items-center gap-1.5 flex-wrap">
								<span
									class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px] font-black tracking-tight"
								>
									<Ticket class="w-3 h-3 shrink-0" />
									{badge}
								</span>
								<span class="text-[10px] font-semibold text-slate-500 dark:text-white/55 truncate">
									{scope}
								</span>
							</div>
							<p class="text-xs font-bold text-slate-900 dark:text-white truncate">
								{formatVoucherBenefit(c)}
							</p>
							<div class="flex items-center gap-2 text-[10px] text-slate-500 dark:text-white/50 truncate">
								{#if minSpend}
									<span>{minSpend}</span>
								{/if}
								{#if minSpend && expiry}
									<span>•</span>
								{/if}
								{#if expiry}
									<span class="inline-flex items-center gap-0.5">
										<Clock class="w-2.5 h-2.5" />
										{expiry}
									</span>
								{/if}
							</div>
						</div>

						<button
							type="button"
							onclick={() => handleCouponAction(c)}
							disabled={applyingCode === c.code}
							class="shrink-0 px-3 py-2 rounded-xl text-xs font-bold cursor-pointer transition-colors disabled:opacity-60 {isApplied
								? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
								: 'bg-emerald-600 hover:bg-emerald-700 text-white'}"
						>
							{#if applyingCode === c.code}
								...
							{:else if isApplied}
								Saved
							{:else if hasCartItems}
								{t('ui_use')}
							{:else}
								Save & Shop
							{/if}
						</button>
					</div>
				{/each}
			</div>
		{/if}

		{#if featuredOffer}
			{@const theme = themeClasses[featuredOffer.banner_theme] ?? themeClasses.emerald}
			{@const isMystery = featuredOffer.offer_type === 'mystery_box'}
			{@const revealedBenefit = formatVoucherBenefit({
				type: featuredOffer.reward_type,
				value: featuredOffer.reward_value,
				max_discount: featuredOffer.reward_max_discount,
				reward_summary: featuredOffer.reward_summary
			})}
			<div
				class="relative overflow-hidden rounded-2xl bg-gradient-to-r {theme} text-white px-4 py-3.5 sm:px-5 sm:py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-sm transition-all {justUnboxed
					? 'ring-2 ring-white/80'
					: ''}"
			>
				<div class="absolute -right-6 -top-6 w-32 h-32 bg-white/10 rounded-full blur-xl pointer-events-none"></div>
				<div class="relative z-10 flex items-center gap-3 min-w-0">
					<div
						class="shrink-0 w-10 h-10 rounded-xl bg-white/15 flex items-center justify-center {claiming
							? 'animate-bounce'
							: ''}"
					>
						{#if featuredOffer.is_claimed}
							<CheckCircle2 class="w-5 h-5" />
						{:else}
							<Gift class="w-5 h-5" />
						{/if}
					</div>
					<div class="min-w-0">
						<span class="inline-flex items-center gap-1 text-[10px] font-black uppercase tracking-wider text-white/85">
							<Sparkles class="w-2.5 h-2.5" />
							{#if featuredOffer.is_claimed}
								{t('ui_ready_in_wallet')}
							{:else}
								{featuredOffer.badge_text || (isMystery ? 'Mystery Gift' : 'Limited Offer')}
							{/if}
						</span>

						{#if featuredOffer.is_claimed}
							<h3 class="text-sm sm:text-base font-black leading-tight truncate">
								Unlocked: {revealedBenefit}
							</h3>
							<p class="text-xs text-white/90 truncate">
								{formatVerticalScope(featuredOffer.vertical_slug, featuredOffer.vertical_name)}
								{#if featuredOffer.min_order_amount}
									• {formatMinSpend(featuredOffer.min_order_amount)}
								{/if}
							</p>
						{:else if isMystery}
							<h3 class="text-sm sm:text-base font-black leading-tight truncate">
								{t('ui_tap_to_unbox')}
							</h3>
							<p class="text-xs text-white/85 truncate">
								{featuredOffer.subtitle || 'Unbox a surprise voucher saved straight to your Voucher Wallet'}
							</p>
						{:else}
							<h3 class="text-sm sm:text-base font-black leading-tight truncate">{featuredOffer.title}</h3>
							{#if featuredOffer.subtitle}
								<p class="text-xs text-white/85 truncate">{featuredOffer.subtitle}</p>
							{/if}
						{/if}
					</div>
				</div>

				<div class="relative z-10 shrink-0 flex items-center gap-2">
					{#if featuredOffer.is_claimed}
						<button
							type="button"
							onclick={shopWithClaimedReward}
							class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 transition-colors"
						>
							<span>{hasCartItems ? t('ui_apply_voucher') : t('ui_shop_eligible_stores')}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</button>
					{:else}
						<button
							type="button"
							onclick={claimOffer}
							disabled={claiming}
							class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 disabled:opacity-60 transition-colors"
						>
							<Gift class="w-3.5 h-3.5" />
							<span>{claiming ? 'Unboxing...' : isMystery ? 'Unbox Now' : featuredOffer.cta_label || 'Claim Now'}</span>
						</button>
					{/if}
				</div>
			</div>
		{/if}

		<div class="flex items-center justify-end">
			<a
				href="/offers"
				class="inline-flex items-center gap-0.5 text-xs font-bold text-emerald-700 dark:text-emerald-400 hover:underline"
			>
				{t('ui_view_all_offers')}
				<ChevronRight class="w-3.5 h-3.5" />
			</a>
		</div>
	</section>
{/if}
