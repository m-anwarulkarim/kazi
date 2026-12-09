<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import { Gift, Sparkles, Copy, ShoppingCart, Ticket } from 'lucide-svelte';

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
	interface OfferClaim {
		id: string;
		offer_id: string;
		issued_coupon_code?: string;
		reward_summary?: string;
		status: string;
		claimed_at: string;
	}

	let tab = $state<'coupons' | 'offers' | 'claimed'>('coupons');
	let coupons = $state<StripCoupon[]>([]);
	let offers = $state<ClaimableOffer[]>([]);
	let myClaims = $state<OfferClaim[]>([]);
	let loading = $state(false);
	let claimingId = $state<string | null>(null);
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
				? `${pct}% off, up to ${formatCurrency(c.max_discount, country.current, { isMinorUnits: true })}`
				: `${pct}% off`;
		}
		if (c.type === 'free_delivery') return t('free_delivery') || 'Free delivery';
		return `${formatCurrency(c.value, country.current, { isMinorUnits: true })} off`;
	}

	async function loadStrip() {
		loading = true;
		try {
			const res = await api.get<{
				coupons: StripCoupon[];
				all_offers: ClaimableOffer[];
			}>('/offers/strip');
			coupons = res.data?.coupons ?? [];
			offers = res.data?.all_offers ?? [];
		} catch {
			coupons = [];
			offers = [];
		} finally {
			loading = false;
		}
	}

	async function loadMyClaims() {
		if (!auth.isLoggedIn) {
			myClaims = [];
			return;
		}
		try {
			const res = await api.get<OfferClaim[]>('/offers/my-claims');
			myClaims = res.data ?? [];
		} catch {
			myClaims = [];
		}
	}

	onMount(() => {
		loadStrip();
		loadMyClaims();
	});

	$effect(() => {
		void country.code;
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

	async function claimOffer(offer: ClaimableOffer) {
		if (offer.is_claimed || claimingId) return;
		if (!auth.isLoggedIn) {
			goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		claimingId = offer.id;
		try {
			const res = await api.post<{ coupon_code?: string; reward_summary?: string }>(
				`/offers/${offer.id}/claim`,
				{}
			);
			offers = offers.map((o) =>
				o.id === offer.id
					? {
							...o,
							is_claimed: true,
							issued_coupon_code: res.data?.coupon_code,
							reward_summary: res.data?.reward_summary,
							claimed_count: o.claimed_count + 1
						}
					: o
			);
			toast.success(t('ui_offer_claimed') || 'Offer claimed!');
			loadMyClaims();
		} catch (e) {
			const msg = e instanceof ApiError ? e.message : 'Could not claim this offer';
			toast.error(msg);
		} finally {
			claimingId = null;
		}
	}

	function copyCode(code?: string) {
		if (!code) return;
		navigator.clipboard?.writeText(code).then(() => {
			toast.success(`${code} ${t('ui_copied') || 'copied'}`);
		});
	}

	async function useInCart(code?: string) {
		if (!code) return;
		await cart.applyCouponCode(code);
		goto('/cart');
	}
</script>

<svelte:head>
	<title>{t('ui_offers') || 'Offers'} — Kazi</title>
</svelte:head>

<div class="max-w-3xl mx-auto px-3 sm:px-4 py-5 sm:py-6 space-y-5">
	<div class="flex items-center gap-2.5">
		<div class="w-10 h-10 rounded-2xl bg-emerald-100 dark:bg-emerald-500/15 flex items-center justify-center">
			<Ticket class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
		</div>
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white">{t('ui_offers') || 'Offers'}</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-white/55">
				{t('ui_offers_hub_subtitle') || 'Coupons, mystery boxes, and rewards you have claimed'}
			</p>
		</div>
	</div>

	<Tabs.Root value={tab} onValueChange={(v) => (tab = v as typeof tab)}>
		<Tabs.List class="w-full">
			<Tabs.Trigger value="coupons" class="gap-1.5 flex-1">
				<Ticket class="w-4 h-4" />{t('ui_available_coupons') || 'Available Coupons'}
			</Tabs.Trigger>
			<Tabs.Trigger value="offers" class="gap-1.5 flex-1">
				<Gift class="w-4 h-4" />{t('ui_claimable_offers') || 'Claimable & Mystery Offers'}
			</Tabs.Trigger>
			<Tabs.Trigger value="claimed" class="gap-1.5 flex-1">
				<Sparkles class="w-4 h-4" />{t('ui_my_rewards') || 'My Claimed Rewards'}
			</Tabs.Trigger>
		</Tabs.List>

		<Tabs.Content value="coupons" class="mt-4 space-y-2.5">
			{#if loading}
				<p class="text-sm text-slate-400 text-center py-8">{t('loading') || 'Loading...'}</p>
			{:else if coupons.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">
					{t('ui_no_coupons_available') || 'No coupons available right now'}
				</p>
			{:else}
				{#each coupons as c (c.id)}
					<div
						class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-white dark:bg-[#0B241B] border border-dashed border-emerald-300 dark:border-emerald-500/40 shadow-xs"
					>
						<div class="min-w-0">
							<span class="font-mono text-sm font-black text-emerald-700 dark:text-emerald-300">{c.code}</span>
							<p class="text-sm text-slate-700 dark:text-white/80 truncate">{c.title}</p>
							<p class="text-xs text-slate-500 dark:text-white/55">{couponSubtitle(c)}</p>
						</div>
						<button
							type="button"
							onclick={() => useCoupon(c)}
							disabled={applyingCode === c.code}
							class="shrink-0 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-sm font-bold disabled:opacity-60 cursor-pointer transition-colors"
						>
							{applyingCode === c.code ? '...' : t('ui_use') || 'Use'}
						</button>
					</div>
				{/each}
			{/if}
		</Tabs.Content>

		<Tabs.Content value="offers" class="mt-4 space-y-2.5">
			{#if loading}
				<p class="text-sm text-slate-400 text-center py-8">{t('loading') || 'Loading...'}</p>
			{:else if offers.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">
					{t('ui_no_offers_available') || 'No claimable offers available right now'}
				</p>
			{:else}
				{#each offers as offer (offer.id)}
					{@const theme = themeClasses[offer.banner_theme] ?? themeClasses.emerald}
					<div class="relative overflow-hidden rounded-2xl bg-gradient-to-r {theme} text-white p-4 flex items-center justify-between gap-3 shadow-sm">
						<div class="absolute -right-6 -top-6 w-28 h-28 bg-white/10 rounded-full blur-xl pointer-events-none"></div>
						<div class="relative z-10 min-w-0">
							{#if offer.badge_text}
								<span class="inline-flex items-center gap-1 text-[10px] font-black uppercase tracking-wider text-white/85">
									<Sparkles class="w-2.5 h-2.5" />{offer.badge_text}
								</span>
							{/if}
							<h3 class="text-base font-black leading-tight truncate">{offer.title}</h3>
							{#if offer.is_claimed && offer.reward_summary}
								<p class="text-xs text-white/90 truncate">{offer.reward_summary}</p>
							{:else if offer.subtitle}
								<p class="text-xs text-white/85 truncate">{offer.subtitle}</p>
							{/if}
							{#if offer.max_claims_total}
								<p class="text-[10px] text-white/70 mt-0.5">
									{Math.max(0, offer.max_claims_total - offer.claimed_count)} {t('ui_claims_remaining') || 'claims remaining'}
								</p>
							{/if}
						</div>
						<div class="relative z-10 shrink-0">
							{#if offer.is_claimed}
								<button
									type="button"
									onclick={() => useInCart(offer.issued_coupon_code)}
									class="px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 transition-colors"
								>
									{t('ui_claimed_use_code') || 'CLAIMED ✓ — Use Code'}
								</button>
							{:else}
								<button
									type="button"
									onclick={() => claimOffer(offer)}
									disabled={claimingId === offer.id}
									class="px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 disabled:opacity-60 transition-colors"
								>
									{claimingId === offer.id ? '...' : offer.cta_label}
								</button>
							{/if}
						</div>
					</div>
				{/each}
			{/if}
		</Tabs.Content>

		<Tabs.Content value="claimed" class="mt-4 space-y-2.5">
			{#if !auth.isLoggedIn}
				<p class="text-sm text-slate-400 text-center py-8">
					{t('ui_login_to_see_rewards') || 'Log in to see your claimed rewards'}
				</p>
			{:else if myClaims.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">
					{t('ui_no_claims_yet') || "You haven't claimed any offers yet"}
				</p>
			{:else}
				{#each myClaims as claim (claim.id)}
					<div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-white dark:bg-[#0B241B] border border-slate-200 dark:border-white/10 shadow-xs">
						<div class="min-w-0">
							{#if claim.issued_coupon_code}
								<span class="font-mono text-sm font-black text-emerald-700 dark:text-emerald-300">{claim.issued_coupon_code}</span>
							{/if}
							<p class="text-sm text-slate-700 dark:text-white/80 truncate">{claim.reward_summary || t('ui_reward_claimed') || 'Reward claimed'}</p>
							<p class="text-xs text-slate-400 capitalize">{claim.status}</p>
						</div>
						<div class="shrink-0 flex items-center gap-1.5">
							<button
								type="button"
								onclick={() => copyCode(claim.issued_coupon_code)}
								aria-label="Copy code"
								class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-white/10 flex items-center justify-center text-slate-600 dark:text-white/70 hover:bg-slate-200 dark:hover:bg-white/20 cursor-pointer transition-colors"
							>
								<Copy class="w-4 h-4" />
							</button>
							<button
								type="button"
								onclick={() => useInCart(claim.issued_coupon_code)}
								aria-label="Use in cart"
								class="w-9 h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 flex items-center justify-center text-white cursor-pointer transition-colors"
							>
								<ShoppingCart class="w-4 h-4" />
							</button>
						</div>
					</div>
				{/each}
			{/if}
		</Tabs.Content>
	</Tabs.Root>
</div>
