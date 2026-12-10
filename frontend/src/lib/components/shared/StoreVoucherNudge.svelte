<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Ticket, CheckCircle2, X, Sparkles } from 'lucide-svelte';
	import { formatVoucherBadge, formatVoucherBenefit } from '$lib/utils/voucher-format';

	interface EligibleVoucher {
		id: string;
		code: string;
		title: string;
		type: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
		expires_at?: string;
		vertical_slug?: string;
		vertical_name?: string;
		source: 'claimed' | 'public';
		is_vertical_eligible: boolean;
	}

	let {
		verticalSlug = '',
		merchantId = ''
	}: {
		verticalSlug?: string;
		merchantId?: string;
	} = $props();

	let vouchers = $state<EligibleVoucher[]>([]);
	let dismissed = $state(false);
	let applying = $state(false);

	async function loadEligible() {
		try {
			const params = new URLSearchParams();
			if (verticalSlug) params.set('vertical', verticalSlug);
			if (merchantId) params.set('merchant_id', merchantId);
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<{ vouchers: EligibleVoucher[] }>(`/offers/wallet/eligible${qs}`);
			vouchers = (res.data?.vouchers ?? []).filter((v) => v.is_vertical_eligible);
		} catch {
			vouchers = [];
		}
	}

	$effect(() => {
		void country.code;
		void verticalSlug;
		void merchantId;
		loadEligible();
	});

	const bestVoucher = $derived.by(() => {
		if (vouchers.length === 0) return null;
		// Prefer claimed wallet vouchers first, then highest numeric value.
		const sorted = [...vouchers].sort((a, b) => {
			if (a.source !== b.source) return a.source === 'claimed' ? -1 : 1;
			return (b.value || 0) - (a.value || 0);
		});
		return sorted[0];
	});

	const subtotalMinor = $derived(Math.round((cart.itemsTotal || 0) * 100));
	const minOrderMinor = $derived(bestVoucher?.min_order_amount || 0);
	const remainingMinor = $derived(minOrderMinor > 0 ? Math.max(0, minOrderMinor - subtotalMinor) : 0);
	const progressPct = $derived(
		minOrderMinor > 0 ? Math.min(100, Math.round((subtotalMinor / minOrderMinor) * 100)) : 100
	);
	const isApplied = $derived(
		!!bestVoucher && cart.couponCode.toUpperCase() === bestVoucher.code.toUpperCase()
	);

	async function applyBest() {
		if (!bestVoucher || applying) return;
		applying = true;
		try {
			await cart.applyCouponCode(bestVoucher.code, merchantId ? { merchantId } : undefined);
		} finally {
			applying = false;
		}
	}
</script>

{#if !dismissed && bestVoucher}
	{@const badge = formatVoucherBadge(bestVoucher)}
	<div
		class="rounded-2xl border border-emerald-200/80 dark:border-emerald-500/30 bg-emerald-50/75 dark:bg-[#0B241B] px-3.5 py-2.5 flex items-center justify-between gap-3 shadow-xs"
	>
		<div class="flex items-center gap-2.5 min-w-0 flex-1">
			<div class="w-8 h-8 rounded-xl bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 flex items-center justify-center shrink-0">
				{#if isApplied}
					<CheckCircle2 class="w-4 h-4" />
				{:else if bestVoucher.source === 'claimed'}
					<Sparkles class="w-4 h-4" />
				{:else}
					<Ticket class="w-4 h-4" />
				{/if}
			</div>
			<div class="min-w-0 flex-1 space-y-1">
				<p class="text-xs font-bold text-slate-900 dark:text-white truncate">
					{#if isApplied}
						Voucher <span class="text-emerald-700 dark:text-emerald-300">{badge}</span> applied for checkout
					{:else if remainingMinor > 0}
						You have <span class="text-emerald-700 dark:text-emerald-300">{badge}</span>
						{bestVoucher.source === 'claimed' ? 'in your wallet' : 'available'} •
						{t('ui_add_more_to_unlock', {
							p0: formatCurrency(remainingMinor, country.current, { isMinorUnits: true })
						})}
					{:else}
						You have <span class="text-emerald-700 dark:text-emerald-300">{badge}</span> ({formatVoucherBenefit(bestVoucher)}) ready to apply
					{/if}
				</p>
				{#if !isApplied && remainingMinor > 0}
					<div class="h-1.5 w-full max-w-xs rounded-full bg-emerald-200/70 dark:bg-white/10 overflow-hidden">
						<div
							class="h-full rounded-full bg-emerald-600 dark:bg-[#00EB79] transition-all duration-300"
							style="width: {progressPct}%"
						></div>
					</div>
				{/if}
			</div>
		</div>

		<div class="shrink-0 flex items-center gap-1.5">
			{#if !isApplied && remainingMinor === 0}
				<button
					type="button"
					onclick={applyBest}
					disabled={applying}
					class="px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer disabled:opacity-60 transition-colors"
				>
					{applying ? '...' : t('ui_use')}
				</button>
			{/if}
			<button
				type="button"
				onclick={() => (dismissed = true)}
				aria-label="Dismiss voucher banner"
				class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-white/70 cursor-pointer"
			>
				<X class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{/if}
