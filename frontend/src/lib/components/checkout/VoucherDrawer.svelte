<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import {
		X,
		Ticket,
		Sparkles,
		Lock,
		CheckCircle2,
		Clock,
		Tag
	} from 'lucide-svelte';
	import {
		formatVoucherBadge,
		formatVoucherBenefit,
		formatMinSpend,
		formatExpiryShort,
		formatVerticalScope,
		estimateVoucherSavingsMinor
	} from '$lib/utils/voucher-format';

	export interface DrawerVoucher {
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
		source: 'claimed' | 'public';
		is_vertical_eligible: boolean;
	}

	let {
		open = $bindable(false),
		vouchers = [],
		loading = false,
		subtotalMinor = 0,
		deliveryFeeMinor = 0,
		appliedCode = '',
		validating = false,
		onApply,
		onRemove
	}: {
		open: boolean;
		vouchers: DrawerVoucher[];
		loading?: boolean;
		subtotalMinor: number;
		deliveryFeeMinor?: number;
		appliedCode: string;
		validating?: boolean;
		onApply: (code: string) => void | Promise<void>;
		onRemove: () => void;
	} = $props();

	let manualCode = $state('');

	const eligibleNow = $derived.by(() => {
		return vouchers
			.filter(
				(v) =>
					v.is_vertical_eligible &&
					(!v.min_order_amount || subtotalMinor >= v.min_order_amount)
			)
			.map((v) => ({
				...v,
				estimatedSavings: estimateVoucherSavingsMinor(v, subtotalMinor, deliveryFeeMinor)
			}))
			.sort((a, b) => b.estimatedSavings - a.estimatedSavings);
	});

	const almostUnlocked = $derived.by(() => {
		return vouchers
			.filter(
				(v) =>
					v.is_vertical_eligible &&
					!!v.min_order_amount &&
					subtotalMinor < v.min_order_amount
			)
			.map((v) => {
				const minOrder = v.min_order_amount || 0;
				const remaining = Math.max(0, minOrder - subtotalMinor);
				const progress = minOrder > 0 ? Math.min(100, Math.round((subtotalMinor / minOrder) * 100)) : 0;
				return { ...v, remaining, progress };
			})
			.sort((a, b) => a.remaining - b.remaining);
	});

	const verticalLocked = $derived(vouchers.filter((v) => !v.is_vertical_eligible));

	async function handleManualSubmit(e: SubmitEvent) {
		e.preventDefault();
		const code = manualCode.trim().toUpperCase();
		if (!code) return;
		await onApply(code);
		manualCode = '';
	}

	async function handleApplyClick(code: string) {
		await onApply(code);
		open = false;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && open) open = false;
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
	<div
		class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/50 backdrop-blur-xs p-0 sm:p-4"
		role="dialog"
		aria-modal="true"
		aria-label="Select Voucher"
	>
		<button
			type="button"
			aria-label="Close voucher drawer"
			onclick={() => (open = false)}
			class="fixed inset-0 cursor-default"
		></button>

		<div
			class="relative z-10 w-full sm:max-w-lg max-h-[85vh] flex flex-col rounded-t-3xl sm:rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden"
		>
			<!-- Header -->
			<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<div class="w-8 h-8 rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center">
						<Ticket class="w-4 h-4" />
					</div>
					<div>
						<h3 class="text-sm font-black text-slate-900 dark:text-white">Apply a Voucher</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{eligibleNow.length} ready to apply • Tap any voucher for instant savings
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (open = false)}
					aria-label="Close"
					class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Manual Code Entry (tucked cleanly at top) -->
			<form onsubmit={handleManualSubmit} class="px-5 py-3 bg-slate-50/70 dark:bg-slate-950/60 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2">
				<Input
					bind:value={manualCode}
					placeholder="Have a promo code? Enter it here"
					class="h-9 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 font-mono text-xs uppercase"
				/>
				<Button
					type="submit"
					size="sm"
					disabled={validating || !manualCode.trim()}
					class="h-9 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
				>
					{t('apply')}
				</Button>
			</form>

			<!-- Body -->
			<div class="flex-1 overflow-y-auto p-5 space-y-5">
				{#if loading}
					<div class="py-10 text-center text-xs text-slate-400">Loading your vouchers...</div>
				{:else if vouchers.length === 0}
					<div class="py-10 text-center space-y-2">
						<Tag class="w-7 h-7 mx-auto text-slate-300 dark:text-slate-600" />
						<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">
							No vouchers available right now. Enter a promo code above or check the Offers Hub.
						</p>
					</div>
				{:else}
					<!-- 1. Eligible Now -->
					{#if eligibleNow.length > 0}
						<div class="space-y-2.5">
							<h4 class="text-[11px] font-black uppercase tracking-wider text-emerald-700 dark:text-emerald-400">
								Eligible Now ({eligibleNow.length})
							</h4>
							{#each eligibleNow as v, idx (v.code)}
								{@const isApplied = appliedCode.toUpperCase() === v.code.toUpperCase()}
								{@const badge = formatVoucherBadge(v)}
								{@const expiry = formatExpiryShort(v.expires_at)}
								<div
									class="p-3.5 rounded-2xl border transition-colors {isApplied
										? 'border-emerald-500 bg-emerald-50/70 dark:bg-emerald-950/30'
										: 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-emerald-300'}"
								>
									<div class="flex items-start justify-between gap-3">
										<div class="min-w-0 space-y-1">
											<div class="flex items-center gap-1.5 flex-wrap">
												<span class="px-2 py-0.5 rounded-lg bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-xs font-black">
													{badge}
												</span>
												{#if idx === 0 && v.estimatedSavings > 0}
													<span class="inline-flex items-center gap-0.5 px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[10px] font-black">
														<Sparkles class="w-2.5 h-2.5" />
														Best Value
													</span>
												{/if}
												{#if v.source === 'claimed'}
													<span class="px-1.5 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-[10px] font-bold">
														In Wallet
													</span>
												{/if}
											</div>
											<p class="text-xs font-bold text-slate-900 dark:text-white">
												{formatVoucherBenefit(v)}
												{#if v.estimatedSavings > 0}
													<span class="text-emerald-600 dark:text-[#00EB79]">
														• Saves {formatCurrency(v.estimatedSavings, country.current, { isMinorUnits: true })}
													</span>
												{/if}
											</p>
											<div class="flex items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400">
												<span>{formatVerticalScope(v.vertical_slug, v.vertical_name)}</span>
												{#if expiry}
													<span>•</span>
													<span class="inline-flex items-center gap-0.5"><Clock class="w-3 h-3" />{expiry}</span>
												{/if}
											</div>
										</div>

										<div class="shrink-0">
											{#if isApplied}
												<button
													type="button"
													onclick={onRemove}
													class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-rose-50 dark:bg-rose-950/40 text-rose-600 dark:text-rose-400 text-xs font-bold cursor-pointer hover:bg-rose-100"
												>
													<CheckCircle2 class="w-3.5 h-3.5" />
													Remove
												</button>
											{:else}
												<button
													type="button"
													onclick={() => handleApplyClick(v.code)}
													disabled={validating}
													class="px-3.5 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer disabled:opacity-60 transition-colors"
												>
													{t('apply')}
												</button>
											{/if}
										</div>
									</div>
								</div>
							{/each}
						</div>
					{/if}

					<!-- 2. Almost There (Below Min Spend) -->
					{#if almostUnlocked.length > 0}
						<div class="space-y-2.5">
							<h4 class="text-[11px] font-black uppercase tracking-wider text-slate-500 dark:text-slate-400">
								Almost There ({almostUnlocked.length})
							</h4>
							{#each almostUnlocked as v (v.code)}
								{@const badge = formatVoucherBadge(v)}
								<div class="p-3.5 rounded-2xl border border-dashed border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/40 space-y-2">
									<div class="flex items-center justify-between gap-2">
										<div class="flex items-center gap-2">
											<span class="px-2 py-0.5 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-black">
												{badge}
											</span>
											<span class="text-xs font-bold text-slate-700 dark:text-slate-300">
												{formatMinSpend(v.min_order_amount)}
											</span>
										</div>
										<Lock class="w-3.5 h-3.5 text-slate-400 shrink-0" />
									</div>
									<p class="text-[11px] font-semibold text-amber-700 dark:text-amber-400">
										{t('ui_add_more_to_unlock', {
											p0: formatCurrency(v.remaining, country.current, { isMinorUnits: true })
										})} ({badge})
									</p>
									<div class="h-1.5 w-full rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
										<div
											class="h-full rounded-full bg-amber-500 transition-all"
											style="width: {v.progress}%"
										></div>
									</div>
								</div>
							{/each}
						</div>
					{/if}

					<!-- 3. Vertical-Restricted / Not Eligible for Current Store -->
					{#if verticalLocked.length > 0}
						<div class="space-y-2.5">
							<h4 class="text-[11px] font-black uppercase tracking-wider text-slate-400">
								Not Eligible for This Store ({verticalLocked.length})
							</h4>
							{#each verticalLocked as v (v.code)}
								<div class="p-3.5 rounded-2xl border border-slate-200/70 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/30 opacity-65 flex items-center justify-between gap-3">
									<div class="min-w-0 space-y-0.5">
										<div class="flex items-center gap-2">
											<span class="px-2 py-0.5 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-600 dark:text-slate-400 text-xs font-bold">
												{formatVoucherBadge(v)}
											</span>
											<span class="text-[11px] font-bold text-slate-500">
												{v.vertical_name || v.vertical_slug || 'Other'} only
											</span>
										</div>
										<p class="text-[11px] text-slate-500 dark:text-slate-400">
											Valid on {v.vertical_name || v.vertical_slug} orders only
										</p>
									</div>
									<Lock class="w-4 h-4 text-slate-400 shrink-0" />
								</div>
							{/each}
						</div>
					{/if}
				{/if}
			</div>
		</div>
	</div>
{/if}
