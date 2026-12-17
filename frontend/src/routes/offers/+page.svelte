<script lang="ts">
	import PageSearchBar from '$lib/components/shared/PageSearchBar.svelte';
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import {
		Gift,
		Sparkles,
		Copy,
		Ticket,
		CheckCircle2,
		Clock,
		ArrowRight,
		Wallet,
		LogIn
	} from 'lucide-svelte';
	import {
		formatVoucherBadge,
		formatVoucherBenefit,
		formatMinSpend,
		formatExpiryShort,
		formatVerticalScope,
		eligibleStoresRoute
	} from '$lib/utils/voucher-format';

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
	interface WalletClaim {
		id: string;
		offer_id: string;
		issued_coupon_code?: string;
		code?: string;
		title?: string;
		description?: string;
		type?: string;
		value?: number;
		max_discount?: number;
		min_order_amount?: number;
		expires_at?: string;
		vertical_slug?: string;
		vertical_name?: string;
		offer_title?: string;
		offer_type?: string;
		reward_summary?: string;
		status: string;
		wallet_status: 'available' | 'used' | 'expired';
		claimed_at: string;
		redeemed_at?: string;
	}

	type WalletTab = 'available' | 'used' | 'expired' | 'deals';

	let tab = $state<WalletTab>('available');
	let coupons = $state<StripCoupon[]>([]);
	let offers = $state<ClaimableOffer[]>([]);
	let myClaims = $state<WalletClaim[]>([]);
	let loading = $state(false);
	let claimingId = $state<string | null>(null);
	let applyingCode = $state<string | null>(null);

	const themeClasses: Record<string, string> = {
		emerald: 'from-emerald-600 via-emerald-500 to-teal-600',
		amber: 'from-amber-500 via-orange-500 to-amber-600',
		violet: 'from-violet-600 via-purple-600 to-indigo-600',
		rose: 'from-rose-600 via-pink-600 to-rose-700'
	};

	const availableClaims = $derived(myClaims.filter((c) => c.wallet_status === 'available'));
	const usedClaims = $derived(myClaims.filter((c) => c.wallet_status === 'used'));
	const expiredClaims = $derived(myClaims.filter((c) => c.wallet_status === 'expired'));
	const hasCartItems = $derived(cart.totalCount > 0);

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
			const res = await api.get<WalletClaim[]>('/offers/my-claims');
			myClaims = res.data ?? [];
		} catch {
			myClaims = [];
		}
	}

	onMount(() => {
		const qTab = page.url.searchParams.get('tab');
		if (qTab === 'available' || qTab === 'used' || qTab === 'expired' || qTab === 'deals') {
			tab = qTab;
		} else if (!auth.isLoggedIn) {
			tab = 'deals';
		}
		loadStrip();
		loadMyClaims();
	});

	$effect(() => {
		void country.code;
		loadStrip();
		loadMyClaims();
	});

	function promptSignIn() {
		toast.info('Please sign in to unbox mystery gifts and save vouchers to your wallet.');
		goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`);
	}

	async function claimOffer(offer: ClaimableOffer) {
		if (offer.is_claimed || claimingId) return;
		if (!auth.isLoggedIn) {
			promptSignIn();
			return;
		}
		claimingId = offer.id;
		try {
			const res = await api.post<{
				coupon_code?: string;
				reward_summary?: string;
				reward_type?: string;
				reward_value?: number;
				reward_max_discount?: number;
				min_order_amount?: number;
				reward_expires_at?: string;
			}>(`/offers/${offer.id}/claim`, {});

			offers = offers.map((o) =>
				o.id === offer.id
					? {
							...o,
							is_claimed: true,
							issued_coupon_code: res.data?.coupon_code,
							reward_summary: res.data?.reward_summary,
							reward_type: res.data?.reward_type,
							reward_value: res.data?.reward_value,
							reward_max_discount: res.data?.reward_max_discount,
							min_order_amount: res.data?.min_order_amount,
							reward_expires_at: res.data?.reward_expires_at,
							claimed_count: o.claimed_count + 1
						}
					: o
			);
			const benefit = formatVoucherBenefit({
				type: res.data?.reward_type,
				value: res.data?.reward_value,
				max_discount: res.data?.reward_max_discount,
				reward_summary: res.data?.reward_summary
			});
			toast.success(`Unlocked ${benefit}! Saved to your Voucher Wallet.`);
			tab = 'available';
			await loadMyClaims();
		} catch (e) {
			if (e instanceof ApiError && e.status === 401) {
				promptSignIn();
				return;
			}
			const msg = e instanceof ApiError ? e.message : 'Could not claim this offer';
			toast.error(msg);
		} finally {
			claimingId = null;
		}
	}

	function copyCode(code?: string) {
		if (!code) return;
		navigator.clipboard?.writeText(code).then(() => {
			toast.success(`${code} ${t('ui_copied')}`);
		});
	}

	async function useVoucherOnStores(code?: string, verticalSlug?: string) {
		if (!code) return;
		applyingCode = code;
		try {
			await cart.applyCouponCode(code);
			if (hasCartItems) {
				goto('/cart');
			} else {
				goto(eligibleStoresRoute(verticalSlug));
			}
		} finally {
			applyingCode = null;
		}
	}
</script>

<svelte:head>
	<title>{t('ui_offers')} — Kazi</title>
</svelte:head>

<PageSearchBar />

<div class="max-w-6xl mx-auto px-3 sm:px-5 py-6 space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<div class="w-11 h-11 rounded-2xl bg-emerald-100 dark:bg-emerald-500/15 flex items-center justify-center shrink-0">
				<Wallet class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
			</div>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white">{t('ui_offers')}</h1>
				<p class="text-xs sm:text-sm text-slate-500 dark:text-white/55">
					{t('ui_offers_hub_subtitle')}
				</p>
			</div>
		</div>
		{#if !auth.isLoggedIn}
			<button
				type="button"
				onclick={promptSignIn}
				class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer transition-colors"
			>
				<LogIn class="w-3.5 h-3.5" />
				Sign In
			</button>
		{/if}
	</div>

	<!-- Top Section: Claimable & Mystery Offers -->
	{#if offers.length > 0}
		<section class="space-y-3">
			<div class="flex items-center gap-2">
				<Gift class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
				<h2 class="text-sm font-black uppercase tracking-wider text-slate-700 dark:text-white/80">
					{t('ui_claimable_offers')}
				</h2>
			</div>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
				{#each offers as offer (offer.id)}
					{@const theme = themeClasses[offer.banner_theme] ?? themeClasses.emerald}
					{@const isMystery = offer.offer_type === 'mystery_box'}
					{@const revealedBenefit = formatVoucherBenefit({
						type: offer.reward_type,
						value: offer.reward_value,
						max_discount: offer.reward_max_discount,
						reward_summary: offer.reward_summary
					})}
					<div
						class="relative overflow-hidden rounded-2xl bg-gradient-to-r {theme} text-white p-4 flex items-center justify-between gap-3 shadow-sm"
					>
						<div class="absolute -right-6 -top-6 w-28 h-28 bg-white/10 rounded-full blur-xl pointer-events-none"></div>
						<div class="relative z-10 min-w-0 space-y-1">
							<span class="inline-flex items-center gap-1 text-[10px] font-black uppercase tracking-wider text-white/85">
								<Sparkles class="w-2.5 h-2.5" />
								{offer.is_claimed
									? t('ui_ready_in_wallet')
									: offer.badge_text || (isMystery ? 'Mystery Gift' : 'Limited Offer')}
							</span>
							{#if offer.is_claimed}
								<h3 class="text-base font-black leading-tight truncate">Unlocked: {revealedBenefit}</h3>
								<p class="text-xs text-white/90 truncate">
									{formatVerticalScope(offer.vertical_slug, offer.vertical_name)}
									{#if offer.min_order_amount}
										• {formatMinSpend(offer.min_order_amount)}
									{/if}
								</p>
							{:else if isMystery}
								<h3 class="text-base font-black leading-tight truncate">{t('ui_tap_to_unbox')}</h3>
								<p class="text-xs text-white/85 truncate">
									{offer.subtitle || 'Unbox a surprise voucher saved to your wallet'}
								</p>
							{:else}
								<h3 class="text-base font-black leading-tight truncate">{offer.title}</h3>
								{#if offer.subtitle}
									<p class="text-xs text-white/85 truncate">{offer.subtitle}</p>
								{/if}
							{/if}
							{#if offer.max_claims_total && !offer.is_claimed}
								<p class="text-[10px] text-white/75">
									{Math.max(0, offer.max_claims_total - offer.claimed_count)} {t('ui_claims_remaining')}
								</p>
							{/if}
						</div>

						<div class="relative z-10 shrink-0">
							{#if offer.is_claimed}
								<button
									type="button"
									onclick={() => useVoucherOnStores(offer.issued_coupon_code, offer.vertical_slug)}
									class="inline-flex items-center gap-1 px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 transition-colors"
								>
									<span>{hasCartItems ? t('ui_apply_voucher') : t('ui_shop_eligible_stores')}</span>
									<ArrowRight class="w-3.5 h-3.5" />
								</button>
							{:else}
								<button
									type="button"
									onclick={() => claimOffer(offer)}
									disabled={claimingId === offer.id}
									class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white text-slate-900 text-xs font-black shadow-sm cursor-pointer hover:bg-white/90 disabled:opacity-60 transition-colors"
								>
									<Gift class="w-3.5 h-3.5" />
									<span>{claimingId === offer.id ? 'Unboxing...' : isMystery ? 'Unbox Now' : offer.cta_label}</span>
								</button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		</section>
	{/if}

	<!-- Main Voucher Wallet Tabs -->
	<Tabs.Root value={tab} onValueChange={(v) => (tab = v as WalletTab)}>
		<Tabs.List class="w-full grid grid-cols-4">
			<Tabs.Trigger value="available" class="gap-1.5 text-xs sm:text-sm">
				<CheckCircle2 class="w-3.5 h-3.5 hidden sm:inline" />
				Available ({availableClaims.length})
			</Tabs.Trigger>
			<Tabs.Trigger value="deals" class="gap-1.5 text-xs sm:text-sm">
				<Ticket class="w-3.5 h-3.5 hidden sm:inline" />
				{t('ui_available_coupons')} ({coupons.length})
			</Tabs.Trigger>
			<Tabs.Trigger value="used" class="gap-1.5 text-xs sm:text-sm">
				Used ({usedClaims.length})
			</Tabs.Trigger>
			<Tabs.Trigger value="expired" class="gap-1.5 text-xs sm:text-sm">
				Expired ({expiredClaims.length})
			</Tabs.Trigger>
		</Tabs.List>

		<!-- Available Wallet Vouchers -->
		<Tabs.Content value="available" class="mt-4 space-y-3">
			{#if !auth.isLoggedIn}
				<div class="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-[#0B241B] p-8 text-center space-y-3">
					<p class="text-sm text-slate-600 dark:text-white/70">{t('ui_login_to_see_rewards')}</p>
					<button
						type="button"
						onclick={promptSignIn}
						class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
					>
						<LogIn class="w-3.5 h-3.5" />
						Sign In
					</button>
				</div>
			{:else if availableClaims.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-white/10 p-8 text-center space-y-2">
					<p class="text-sm text-slate-500 dark:text-white/55">{t('ui_no_claims_yet')}</p>
					<button
						type="button"
						onclick={() => (tab = 'deals')}
						class="text-xs font-bold text-emerald-600 dark:text-emerald-400 hover:underline cursor-pointer"
					>
						Browse Public Deals →
					</button>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each availableClaims as claim (claim.id)}
						{@const badge = formatVoucherBadge(claim)}
						{@const benefit = formatVoucherBenefit(claim)}
						{@const minSpend = formatMinSpend(claim.min_order_amount)}
						{@const expiry = formatExpiryShort(claim.expires_at)}
						{@const scope = formatVerticalScope(claim.vertical_slug, claim.vertical_name)}
						{@const code = claim.code || claim.issued_coupon_code}
						<div class="flex flex-col justify-between rounded-2xl bg-white dark:bg-[#0B241B] border border-emerald-200/80 dark:border-emerald-500/30 shadow-xs overflow-hidden">
							<div class="p-4 space-y-2">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="px-2.5 py-0.5 rounded-lg bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-xs font-black">
										{badge}
									</span>
									<span class="text-[11px] font-semibold text-slate-500 dark:text-white/60">{scope}</span>
									{#if claim.offer_type === 'mystery_box'}
										<span class="px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[10px] font-bold">Mystery Reward</span>
									{/if}
								</div>
								<p class="text-sm font-extrabold text-slate-900 dark:text-white leading-snug">{benefit}</p>
								<div class="flex items-center gap-2.5 flex-wrap text-xs text-slate-500 dark:text-white/55">
									{#if minSpend}<span>{minSpend}</span>{/if}
									{#if expiry}
										<span class="inline-flex items-center gap-1"><Clock class="w-3 h-3" />{expiry}</span>
									{/if}
								</div>
							</div>
							<div class="border-t border-dashed border-slate-200 dark:border-white/10 px-4 py-3 flex items-center justify-between gap-2">
								{#if code}
									<div class="flex items-center gap-1.5 min-w-0">
										<span class="font-mono text-[11px] font-bold text-slate-500 dark:text-white/50 bg-slate-100 dark:bg-white/8 px-2 py-1 rounded-lg truncate">{code}</span>
										<button type="button" onclick={() => copyCode(code)} aria-label="Copy voucher code" class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-white/10 flex items-center justify-center text-slate-500 dark:text-white/60 hover:bg-slate-200 dark:hover:bg-white/20 cursor-pointer transition-colors shrink-0">
											<Copy class="w-3.5 h-3.5" />
										</button>
									</div>
								{:else}
									<div></div>
								{/if}
								<button type="button" onclick={() => useVoucherOnStores(code, claim.vertical_slug)} disabled={applyingCode === code} class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer disabled:opacity-60 transition-colors shrink-0">
									<span>{hasCartItems ? t('ui_apply_voucher') : t('ui_shop_eligible_stores')}</span>
									<ArrowRight class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</Tabs.Content>

		<!-- Public Deals -->
		<Tabs.Content value="deals" class="mt-4 space-y-3">
			{#if loading}
				<p class="text-sm text-slate-400 text-center py-8">{t('loading') || 'Loading...'}</p>
			{:else if coupons.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">{t('ui_no_coupons_available')}</p>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each coupons as c (c.id)}
						{@const badge = formatVoucherBadge(c)}
						{@const benefit = formatVoucherBenefit(c)}
						{@const minSpend = formatMinSpend(c.min_order_amount)}
						{@const expiry = formatExpiryShort(c.expires_at)}
						{@const scope = formatVerticalScope(c.vertical_slug, c.vertical_name)}
						<div class="flex flex-col justify-between rounded-2xl bg-white dark:bg-[#0B241B] border border-slate-200/80 dark:border-white/10 shadow-xs overflow-hidden">
							<div class="p-4 space-y-2">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="px-2.5 py-0.5 rounded-lg bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-xs font-black">
										{badge}
									</span>
									<span class="text-[11px] font-semibold text-slate-500 dark:text-white/60">{scope}</span>
								</div>
								<p class="text-sm font-extrabold text-slate-900 dark:text-white leading-snug">{benefit}</p>
								<div class="flex items-center gap-2.5 flex-wrap text-xs text-slate-500 dark:text-white/55">
									{#if minSpend}<span>{minSpend}</span>{/if}
									{#if expiry}
										<span class="inline-flex items-center gap-1"><Clock class="w-3 h-3" />{expiry}</span>
									{/if}
								</div>
							</div>
							<div class="border-t border-dashed border-slate-200 dark:border-white/10 px-4 py-3 flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5 min-w-0">
									<span class="font-mono text-[11px] font-bold text-slate-500 dark:text-white/50 bg-slate-100 dark:bg-white/8 px-2 py-1 rounded-lg truncate">{c.code}</span>
									<button type="button" onclick={() => copyCode(c.code)} aria-label="Copy code" class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-white/10 flex items-center justify-center text-slate-500 dark:text-white/60 hover:bg-slate-200 dark:hover:bg-white/20 cursor-pointer transition-colors shrink-0">
										<Copy class="w-3.5 h-3.5" />
									</button>
								</div>
								<button type="button" onclick={() => useVoucherOnStores(c.code, c.vertical_slug)} disabled={applyingCode === c.code} class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer disabled:opacity-60 transition-colors shrink-0">
									<span>{hasCartItems ? t('ui_apply_voucher') : t('ui_shop_eligible_stores')}</span>
									<ArrowRight class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</Tabs.Content>

		<!-- Used Vouchers -->
		<Tabs.Content value="used" class="mt-4 space-y-3">
			{#if !auth.isLoggedIn}
				<p class="text-sm text-slate-400 text-center py-8">{t('ui_login_to_see_rewards')}</p>
			{:else if usedClaims.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">{t('ui_no_claims_yet')}</p>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each usedClaims as claim (claim.id)}
						<div class="flex flex-col justify-between rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/70 dark:border-white/10 opacity-75 overflow-hidden">
							<div class="p-4 space-y-2">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="px-2.5 py-0.5 rounded-lg bg-slate-200 dark:bg-white/10 text-slate-600 dark:text-white/70 text-xs font-bold">
										{formatVoucherBadge(claim)}
									</span>
									<span class="text-[11px] font-bold text-slate-500 dark:text-white/40 uppercase">Used</span>
								</div>
								<p class="text-sm font-bold text-slate-700 dark:text-white/75 leading-snug">{formatVoucherBenefit(claim)}</p>
							</div>
							{#if claim.code || claim.issued_coupon_code}
								<div class="border-t border-dashed border-slate-200 dark:border-white/10 px-4 py-3">
									<span class="font-mono text-[11px] font-bold text-slate-400 dark:text-white/40 bg-slate-100 dark:bg-white/8 px-2 py-1 rounded-lg">{claim.code || claim.issued_coupon_code}</span>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</Tabs.Content>

		<!-- Expired Vouchers -->
		<Tabs.Content value="expired" class="mt-4 space-y-3">
			{#if !auth.isLoggedIn}
				<p class="text-sm text-slate-400 text-center py-8">{t('ui_login_to_see_rewards')}</p>
			{:else if expiredClaims.length === 0}
				<p class="text-sm text-slate-400 text-center py-8">{t('ui_no_claims_yet')}</p>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each expiredClaims as claim (claim.id)}
						<div class="flex flex-col justify-between rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/70 dark:border-white/10 opacity-65 overflow-hidden">
							<div class="p-4 space-y-2">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="px-2.5 py-0.5 rounded-lg bg-rose-500/10 text-rose-600 dark:text-rose-400 text-xs font-bold">
										{formatVoucherBadge(claim)}
									</span>
									<span class="text-[11px] font-bold text-rose-500 uppercase">Expired</span>
								</div>
								<p class="text-sm font-bold text-slate-700 dark:text-white/75 leading-snug">{formatVoucherBenefit(claim)}</p>
							</div>
							{#if claim.expires_at}
								<div class="border-t border-dashed border-slate-200 dark:border-white/10 px-4 py-3">
									<span class="text-xs text-slate-400 dark:text-white/40">{formatExpiryShort(claim.expires_at)}</span>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</Tabs.Content>
	</Tabs.Root>
</div>
