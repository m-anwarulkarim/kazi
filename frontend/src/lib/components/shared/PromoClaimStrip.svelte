<script lang="ts">
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Gift, Sparkles, ChevronRight } from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';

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
		type: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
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
	}

	let coupons = $state<StripCoupon[]>([]);
	let featuredOffer = $state<ClaimableOffer | null>(null);
	let loading = $state(false);
	let claiming = $state(false);
	let applyingCode = $state<string | null>(null);

	const themeClasses: Record<string, string> = {
		emerald: 'from-emerald-600 via-emerald-500 to-teal-600',
		amber: 'from-amber-500 via-orange-500 to-amber-600',
		violet: 'from-violet-600 via-purple-600 to-indigo-600',
		rose: 'from-rose-600 via-pink-600 to-rose-700'
	};

	function couponSubtitle(c: StripCoupon): string {
		if (c.type === 'percentage') {
			const pct = (c.value / 100).toFixed(c.value % 100 === 0 ? 0 : 1);
			return c.max_discount
				? `${pct}% ${t('ui_off_up_to') || 'off, up to'} ${formatCurrency(c.max_discount, country.current, { isMinorUnits: true })}`
				: `${pct}% off`;
		}
		if (c.type === 'free_delivery') return t('free_delivery') || 'Free delivery';
		return `${formatCurrency(c.value, country.current, { isMinorUnits: true })} off`;
	}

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
		// Re-fetch whenever the resolved country or serviceability changes.
		void country.code;
		void userLocation.isServiceable;
		loadStrip();
	});

	async function useCoupon(c: StripCoupon) {
		applyingCode = c.code;
		try {
			await cart.applyCouponCode(c.code);
		} finally {
			applyingCode = null;
		}
	}

	async function claimOffer() {
		if (!featuredOffer || featuredOffer.is_claimed || claiming) return;
		if (!auth.isLoggedIn) {
			goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		claiming = true;
		try {
			const res = await api.post<{ coupon_code?: string; reward_summary?: string }>(
				`/offers/${featuredOffer.id}/claim`,
				{}
			);
			featuredOffer = {
				...featuredOffer,
				is_claimed: true,
				issued_coupon_code: res.data?.coupon_code,
				reward_summary: res.data?.reward_summary,
				claimed_count: featuredOffer.claimed_count + 1
			};
			toast.success(t('ui_offer_claimed') || 'Offer claimed!');
		} catch (e) {
			const msg = e instanceof ApiError ? e.message : 'Could not claim this offer';
			toast.error(msg);
		} finally {
			claiming = false;
		}
	}

	async function useClaimedReward() {
		if (!featuredOffer?.issued_coupon_code) return;
		await cart.applyCouponCode(featuredOffer.issued_coupon_code);
	}
</script>

{#if coupons.length > 0 || featuredOffer}
	<section class="space-y-2.5">
		{#if coupons.length > 0}
			<div
				class="flex items-center gap-2 overflow-x-auto no-scrollbar scrollbar-none pb-0.5"
				role="region"
				aria-label="Available coupons"
			>
				{#each coupons as c (c.id)}
					<div
						class="shrink-0 flex items-center gap-2.5 pl-3 pr-2 py-2 rounded-2xl bg-white dark:bg-[#0B241B] border border-dashed border-emerald-300 dark:border-emerald-500/40 shadow-xs"
					>
						<div class="min-w-0">
							<div class="flex items-center gap-1.5">
								<span class="font-mono text-xs font-black text-emerald-700 dark:text-emerald-300">{c.code}</span>
							</div>
							<p class="text-[11px] text-slate-500 dark:text-white/55 truncate max-w-[160px]">{couponSubtitle(c)}</p>
						</div>
						<button
							type="button"
							onclick={() => useCoupon(c)}
							disabled={applyingCode === c.code}
							class="shrink-0 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold disabled:opacity-60 cursor-pointer transition-colors"
						>
							{applyingCode === c.code ? '...' : t('ui_use') || 'Use'}
						</button>
					</div>
				{/each}
			</div>
		{/if}

		{#if featuredOffer}
			{@const theme = themeClasses[featuredOffer.banner_theme] ?? themeClasses.emerald}
			<div
				class="relative overflow-hidden rounded-2xl bg-gradient-to-r {theme} text-white px-4 py-3 sm:px-5 sm:py-3.5 flex items-center justify-between gap-3 shadow-sm"
			>
				<div class="absolute -right-6 -top-6 w-28 h-28 bg-white/10 rounded-full blur-xl pointer-events-none"></div>
				<div class="relative z-10 flex items-center gap-2.5 min-w-0">
					<div class="shrink-0 w-9 h-9 rounded-xl bg-white/15 flex items-center justify-center">
						<Gift class="w-5 h-5" />
					</div>
					<div class="min-w-0">
						{#if featuredOffer.badge_text}
							<span class="inline-flex items-center gap-1 text-[10px] font-black uppercase tracking-wider text-white/85">
								<Sparkles class="w-2.5 h-2.5" />
								{featuredOffer.badge_text}
							</span>
						{/if}
						<h3 class="text-sm sm:text-base font-black leading-tight truncate">{featuredOffer.title}</h3>
						{#if featuredOffer.is_claimed && featuredOffer.reward_summary}
							<p class="text-xs text-white/90 truncate">{featuredOffer.reward_summary}</p>
						{:else if featuredOffer.subtitle}
							<p class="text-xs text-white/85 truncate">{featuredOffer.subtitle}</p>
						{/if}
					</div>
				</div>

				<div class="relative z-10 shrink-0">
					{#if featuredOffer.is_claimed}
						<button
							type="button"
							onclick={useClaimedReward}
							class="px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 transition-colors"
						>
							{t('ui_claimed_use_code') || 'CLAIMED ✓ — Use Code'}
						</button>
					{:else}
						<button
							type="button"
							onclick={claimOffer}
							disabled={claiming}
							class="px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 disabled:opacity-60 transition-colors"
						>
							{claiming ? '...' : featuredOffer.cta_label}
						</button>
					{/if}
				</div>
			</div>
		{/if}

		<a
			href="/offers"
			class="flex items-center justify-end gap-0.5 text-xs font-bold text-emerald-700 dark:text-emerald-400 hover:underline"
		>
			{t('ui_view_all_offers') || 'View all offers'}
			<ChevronRight class="w-3.5 h-3.5" />
		</a>
	</section>
{/if}
