<script lang="ts">
	import { untrack } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Gift, Sparkles, ChevronLeft, ChevronRight, Ticket, CheckCircle2, ArrowRight, Clock, Percent, Truck, Tag } from 'lucide-svelte';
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
	let railEl = $state<HTMLDivElement | null>(null);
	let canScrollLeft = $state(false);
	let canScrollRight = $state(false);

	function updateRailScroll() {
		if (!railEl) return;
		canScrollLeft = railEl.scrollLeft > 4;
		canScrollRight = railEl.scrollLeft + railEl.clientWidth < railEl.scrollWidth - 4;
	}

	function scrollRail(dir: -1 | 1) {
		if (!railEl) return;
		const step = Math.max(300, Math.floor(railEl.clientWidth * 0.78));
		railEl.scrollBy({ left: dir * step, behavior: 'smooth' });
	}

	const themeClasses: Record<string, string> = {
		emerald: 'from-emerald-600 via-emerald-500 to-teal-600',
		amber: 'from-amber-500 via-orange-500 to-amber-600',
		violet: 'from-violet-600 via-purple-600 to-indigo-600',
		rose: 'from-rose-600 via-pink-600 to-rose-700'
	};

	interface CouponVisualTheme {
		bar: string;
		badge: string;
		btn: string;
		appliedBtn: string;
		ring: string;
	}

	function couponThemeFor(type: string): CouponVisualTheme {
		switch ((type || '').toLowerCase()) {
			case 'cashback':
				return {
					bar: 'from-rose-500 to-pink-500',
					badge: 'bg-rose-500/15 text-rose-700 dark:text-rose-300',
					btn: 'bg-rose-600 hover:bg-rose-700 text-white',
					appliedBtn: 'bg-rose-500/15 text-rose-700 dark:text-rose-300',
					ring: 'border-rose-500 ring-1 ring-rose-500/30'
				};
			case 'bogo':
				return {
					bar: 'from-violet-500 to-indigo-500',
					badge: 'bg-violet-500/15 text-violet-700 dark:text-violet-300',
					btn: 'bg-violet-600 hover:bg-violet-700 text-white',
					appliedBtn: 'bg-violet-500/15 text-violet-700 dark:text-violet-300',
					ring: 'border-violet-500 ring-1 ring-violet-500/30'
				};
			case 'free_delivery':
				return {
					bar: 'from-sky-500 to-cyan-500',
					badge: 'bg-sky-500/15 text-sky-700 dark:text-sky-300',
					btn: 'bg-sky-600 hover:bg-sky-700 text-white',
					appliedBtn: 'bg-sky-500/15 text-sky-700 dark:text-sky-300',
					ring: 'border-sky-500 ring-1 ring-sky-500/30'
				};
			case 'fixed':
				return {
					bar: 'from-amber-500 to-orange-500',
					badge: 'bg-amber-500/15 text-amber-700 dark:text-amber-300',
					btn: 'bg-amber-600 hover:bg-amber-700 text-white',
					appliedBtn: 'bg-amber-500/15 text-amber-700 dark:text-amber-300',
					ring: 'border-amber-500 ring-1 ring-amber-500/30'
				};
			default:
				return {
					bar: 'from-emerald-500 to-teal-500',
					badge: 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300',
					btn: 'bg-emerald-600 hover:bg-emerald-700 text-white',
					appliedBtn: 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300',
					ring: 'border-emerald-500 ring-1 ring-emerald-500/30'
				};
		}
	}

	const hasCartItems = $derived(cart.totalCount > 0);

	// Client-side expiry guard (belt-and-suspenders on top of backend SQL NOW() filtering)
	const activeCoupons = $derived.by(() => {
		const nowMs = Date.now();
		return coupons.filter((c) => {
			if (!c.expires_at) return true;
			const ts = Date.parse(c.expires_at);
			return Number.isNaN(ts) || ts > nowMs;
		});
	});

	const activeFeaturedOffer = $derived.by(() => {
		if (!featuredOffer) return null;
		if (featuredOffer.ends_at) {
			const ts = Date.parse(featuredOffer.ends_at);
			if (!Number.isNaN(ts) && ts <= Date.now()) return null;
		}
		return featuredOffer;
	});

	$effect(() => {
		void activeCoupons.length;
		void activeFeaturedOffer?.id;
		if (railEl) {
			requestAnimationFrame(updateRailScroll);
		}
	});

	let stripSeq = 0;

	async function loadStrip() {
		const mine = ++stripSeq;
		if (userLocation.isServiceable === false) {
			coupons = [];
			featuredOffer = null;
			loading = false;
			return;
		}
		// Stale-while-revalidate: never flash skeleton/empty when offers are already on screen
		const hasExisting = coupons.length > 0 || featuredOffer !== null;
		if (!hasExisting) {
			loading = true;
		}
		try {
			const qs = verticalSlug ? `?vertical=${encodeURIComponent(verticalSlug)}` : '';
			const res = await api.get<{
				coupons: StripCoupon[];
				featured_offer: ClaimableOffer | null;
				all_offers: ClaimableOffer[];
			}>(`/offers/strip${qs}`);
			if (mine !== stripSeq) return;
			coupons = res.data?.coupons ?? [];
			featuredOffer = res.data?.featured_offer ?? null;
		} catch {
			// Keep existing offers on transient network error instead of collapsing the strip
		} finally {
			if (mine === stripSeq) loading = false;
		}
	}

	$effect(() => {
		void country.code;
		void userLocation.isServiceable;
		void verticalSlug;
		untrack(() => {
			void loadStrip();
		});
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
		if (!activeFeaturedOffer || activeFeaturedOffer.is_claimed || claiming) return;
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
			}>(`/offers/${activeFeaturedOffer.id}/claim`, {});

			featuredOffer = {
				...activeFeaturedOffer,
				is_claimed: true,
				issued_coupon_code: res.data?.coupon_code,
				reward_summary: res.data?.reward_summary,
				reward_type: res.data?.reward_type,
				reward_value: res.data?.reward_value,
				reward_max_discount: res.data?.reward_max_discount,
				min_order_amount: res.data?.min_order_amount,
				reward_expires_at: res.data?.reward_expires_at,
				claimed_count: activeFeaturedOffer.claimed_count + 1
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
		if (!activeFeaturedOffer) return;
		if (activeFeaturedOffer.issued_coupon_code) {
			await cart.applyCouponCode(activeFeaturedOffer.issued_coupon_code);
		}
		if (hasCartItems) {
			goto('/cart');
			return;
		}
		const target = eligibleStoresRoute(activeFeaturedOffer.vertical_slug || verticalSlug);
		if (page.url.pathname !== target) {
			goto(target);
		} else {
			goto('/offers?tab=available');
		}
	}
</script>

{#snippet couponCard(c: StripCoupon)}
	{@const badge = formatVoucherBadge(c)}
	{@const minSpend = formatMinSpend(c.min_order_amount)}
	{@const expiry = formatExpiryShort(c.expires_at)}
	{@const scope = formatVerticalScope(c.vertical_slug, c.vertical_name)}
	{@const isApplied = cart.couponCode.toUpperCase() === c.code.toUpperCase()}
	{@const visual = couponThemeFor(c.type)}
	{@const cType = (c.type || '').toLowerCase()}
	<div
		class="relative shrink-0 w-[285px] sm:w-[320px] snap-start flex items-stretch rounded-2xl overflow-hidden bg-white dark:bg-[#0B1E17] border {isApplied
			? visual.ring
			: 'border-slate-200/85 dark:border-white/10'} shadow-xs hover:shadow-md hover:-translate-y-0.5 transition-all"
	>
		<!-- Left vertical theme accent ribbon -->
		<div class="w-1.5 shrink-0 bg-gradient-to-b {visual.bar}" aria-hidden="true"></div>

		<!-- Left Ticket Body -->
		<div class="min-w-0 flex-1 py-3 pl-3 pr-2.5 flex flex-col justify-between gap-1.5">
			<div class="flex items-center gap-1.5 flex-wrap">
				<span
					class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full {visual.badge} text-[10px] font-black tracking-tight uppercase"
				>
					{#if cType === 'free_delivery'}
						<Truck class="w-3 h-3 shrink-0" />
					{:else if cType === 'percentage' || cType === 'cashback'}
						<Percent class="w-3 h-3 shrink-0" />
					{:else if cType === 'bogo'}
						<Tag class="w-3 h-3 shrink-0" />
					{:else}
						<Ticket class="w-3 h-3 shrink-0" />
					{/if}
					{badge}
				</span>
				<span class="text-[10px] font-semibold text-slate-500 dark:text-white/55 truncate">
					{scope}
				</span>
			</div>

			<p class="text-[13px] font-extrabold text-slate-900 dark:text-white leading-snug line-clamp-1">
				{formatVoucherBenefit(c)}
			</p>

			<div class="flex items-center gap-1.5 text-[10px] text-slate-500 dark:text-white/50 truncate">
				{#if minSpend}
					<span class="truncate">{minSpend}</span>
				{/if}
				{#if minSpend && expiry}
					<span>•</span>
				{/if}
				{#if expiry}
					<span class="inline-flex items-center gap-0.5 shrink-0">
						<Clock class="w-2.5 h-2.5" />
						{expiry}
					</span>
				{/if}
			</div>
		</div>

		<!-- Perforated Vertical Ticket Divider with Top/Bottom Notches -->
		<div class="relative flex flex-col items-center justify-center w-3 shrink-0" aria-hidden="true">
			<span class="absolute -top-1.5 w-3 h-3 rounded-full bg-[#F8F9FD] dark:bg-[#04110D] border-b border-slate-200/80 dark:border-white/10"></span>
			<span class="h-[68%] border-l border-dashed border-slate-300 dark:border-white/15"></span>
			<span class="absolute -bottom-1.5 w-3 h-3 rounded-full bg-[#F8F9FD] dark:bg-[#04110D] border-t border-slate-200/80 dark:border-white/10"></span>
		</div>

		<!-- Right Action Stub -->
		<div class="shrink-0 flex flex-col items-center justify-center px-2.5 py-2.5">
			<button
				type="button"
				onclick={() => handleCouponAction(c)}
				disabled={applyingCode === c.code}
				class="px-3 py-2 rounded-xl text-[11px] font-black cursor-pointer transition-all active:scale-95 disabled:opacity-60 whitespace-nowrap {isApplied
					? visual.appliedBtn
					: visual.btn}"
			>
				{#if applyingCode === c.code}
					...
				{:else if isApplied}
					Saved
				{:else if hasCartItems}
					{t('ui_use')}
				{:else}
					Save &amp; Shop
				{/if}
			</button>
		</div>
	</div>
{/snippet}

{#snippet mysteryCard(offer: ClaimableOffer)}
	{@const theme = themeClasses[offer.banner_theme] ?? themeClasses.amber}
	{@const isMystery = offer.offer_type === 'mystery_box'}
	{@const revealedBenefit = formatVoucherBenefit({
		type: offer.reward_type,
		value: offer.reward_value,
		max_discount: offer.reward_max_discount,
		reward_summary: offer.reward_summary
	})}
	<div
		class="relative shrink-0 w-[295px] sm:w-[340px] snap-start overflow-hidden rounded-2xl bg-gradient-to-br {theme} text-white p-3.5 flex items-center justify-between gap-3 shadow-sm hover:shadow-md hover:-translate-y-0.5 transition-all {justUnboxed
			? 'ring-2 ring-white/80'
			: ''}"
	>
		<div class="absolute -right-6 -top-6 w-28 h-28 bg-white/15 rounded-full blur-xl pointer-events-none"></div>
		<div class="relative z-10 flex items-center gap-2.5 min-w-0">
			<div
				class="shrink-0 w-10 h-10 rounded-xl bg-white/20 backdrop-blur-xs border border-white/20 flex items-center justify-center {claiming
					? 'animate-bounce'
					: ''}"
			>
				{#if offer.is_claimed}
					<CheckCircle2 class="w-5 h-5" />
				{:else}
					<Gift class="w-5 h-5" />
				{/if}
			</div>
			<div class="min-w-0">
				<span class="inline-flex items-center gap-1 text-[10px] font-black uppercase tracking-wider text-white/90">
					<Sparkles class="w-2.5 h-2.5" />
					{#if offer.is_claimed}
						{t('ui_ready_in_wallet')}
					{:else}
						{offer.badge_text || (isMystery ? 'Mystery Gift' : 'Limited Offer')}
					{/if}
				</span>

				{#if offer.is_claimed}
					<h3 class="text-[13px] font-black leading-snug truncate">
						Unlocked: {revealedBenefit}
					</h3>
					<p class="text-[11px] text-white/85 truncate">
						{formatVerticalScope(offer.vertical_slug, offer.vertical_name)}
					</p>
				{:else if isMystery}
					<h3 class="text-[13px] font-black leading-snug truncate">
						{t('ui_tap_to_unbox')}
					</h3>
					<p class="text-[11px] text-white/85 truncate">
						{offer.subtitle || 'Surprise voucher for your Wallet'}
					</p>
				{:else}
					<h3 class="text-[13px] font-black leading-snug truncate">{offer.title}</h3>
					{#if offer.subtitle}
						<p class="text-[11px] text-white/85 truncate">{offer.subtitle}</p>
					{/if}
				{/if}
			</div>
		</div>

		<div class="relative z-10 shrink-0">
			{#if offer.is_claimed}
				<button
					type="button"
					onclick={shopWithClaimedReward}
					class="inline-flex items-center justify-center gap-1 px-3 py-2 rounded-xl bg-white text-slate-900 text-[11px] font-black shadow-sm cursor-pointer hover:bg-white/90 active:scale-95 transition-all whitespace-nowrap"
				>
					<span>{hasCartItems ? t('ui_apply_voucher') : 'Shop'}</span>
					<ArrowRight class="w-3 h-3" />
				</button>
			{:else}
				<button
					type="button"
					onclick={claimOffer}
					disabled={claiming}
					class="inline-flex items-center justify-center gap-1 px-3 py-2 rounded-xl bg-white text-slate-900 text-[11px] font-black shadow-sm cursor-pointer hover:bg-white/90 active:scale-95 disabled:opacity-60 transition-all whitespace-nowrap"
				>
					{#if claiming}
						<span>...</span>
					{:else}
						<span>{offer.cta_label || 'Unbox'}</span>
						<ChevronRight class="w-3 h-3" />
					{/if}
				</button>
			{/if}
		</div>
	</div>
{/snippet}

{#if activeCoupons.length > 0 || activeFeaturedOffer}
	<section class="space-y-2.5" aria-label="Deals and rewards">
		<!-- Compact Header: Title + Desktop Carousel Arrows + View All Offers -->
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<span class="w-6 h-6 rounded-lg bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<Sparkles class="w-3.5 h-3.5" />
				</span>
				<h2 class="text-sm sm:text-base font-black tracking-tight text-slate-900 dark:text-white">
					Deals &amp; Rewards
				</h2>
				<span class="hidden sm:inline-flex items-center px-2 py-0.5 rounded-full bg-slate-100 dark:bg-white/10 text-[10px] font-bold text-slate-600 dark:text-white/70">
					{activeCoupons.length + (activeFeaturedOffer ? 1 : 0)}
				</span>
			</div>

			<div class="flex items-center gap-2">
				<div class="hidden sm:flex items-center gap-1">
					<button
						type="button"
						onclick={() => scrollRail(-1)}
						disabled={!canScrollLeft}
						aria-label="Scroll deals left"
						class="w-7 h-7 rounded-full border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0B1E17] flex items-center justify-center text-slate-700 dark:text-white/80 hover:border-emerald-500/60 hover:text-emerald-600 dark:hover:text-[#00EB79] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
					>
						<ChevronLeft class="w-4 h-4" />
					</button>
					<button
						type="button"
						onclick={() => scrollRail(1)}
						disabled={!canScrollRight}
						aria-label="Scroll deals right"
						class="w-7 h-7 rounded-full border border-slate-200 dark:border-white/15 bg-white dark:bg-[#0B1E17] flex items-center justify-center text-slate-700 dark:text-white/80 hover:border-emerald-500/60 hover:text-emerald-600 dark:hover:text-[#00EB79] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
					>
						<ChevronRight class="w-4 h-4" />
					</button>
				</div>

				<a
					href="/offers"
					class="inline-flex items-center gap-1 text-xs font-bold text-emerald-600 dark:text-emerald-400 hover:underline shrink-0"
				>
					<span>View All Offers</span>
					<ChevronRight class="w-3.5 h-3.5" />
				</a>
			</div>
		</div>

		<!-- Single-Row Perforated Coupon-Ticket Carousel (Mystery Gift Spotlight + Color-Coded Coupons) -->
		<div
			bind:this={railEl}
			onscroll={updateRailScroll}
			class="flex items-stretch gap-3 overflow-x-auto snap-x snap-mandatory no-scrollbar scrollbar-none pb-1 scroll-smooth"
		>
			{#if activeFeaturedOffer}
				{@render mysteryCard(activeFeaturedOffer)}
			{/if}
			{#each activeCoupons as c (c.id)}
				{@render couponCard(c)}
			{/each}
		</div>
	</section>
{/if}
