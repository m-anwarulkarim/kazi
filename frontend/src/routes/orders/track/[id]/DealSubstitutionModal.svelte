<script lang="ts">
	/**
	 * DealSubstitutionModal.svelte
	 * Interactive modal presented to customer when merchant proposes a deal substitution for an unavailable item.
	 */
	import { onMount, onDestroy } from 'svelte';
	import {
		Sparkles,
		Clock,
		CheckCircle2,
		XCircle,
		ArrowRight,
		SlidersHorizontal,
		Trash2,
		ShoppingBag,
		AlertTriangle,
		Tag,
		MessageSquareQuote
	} from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';

	interface SubstitutionData {
		id: string;
		order_id: string;
		original_item_id: string;
		proposed_product_id: string;
		proposed_product_name: string;
		original_price: number;
		regular_substitute_price: number;
		offer_price: number;
		discount_amount: number;
		merchant_note?: string;
		status: string;
		customer_selected_product_id?: string;
		customer_selected_name?: string;
		customer_note?: string;
		expires_at: string;
		created_at: string;
	}

	let {
		open = $bindable(false),
		orderId,
		restaurantId,
		substitution,
		originalItemName,
		onActionCompleted,
		onCancelWholeOrder
	}: {
		open: boolean;
		orderId: string;
		restaurantId?: string;
		substitution: SubstitutionData;
		originalItemName?: string;
		onActionCompleted: () => void;
		onCancelWholeOrder?: () => void;
	} = $props();

	let busy = $state(false);
	let actionKind = $state<'accept' | 'customize' | 'remove' | null>(null);

	// Timer state
	let secondsLeft = $state(300); // 5 minutes default
	let timerInterval: ReturnType<typeof setInterval> | null = null;

	// Customization (Pick alternative from menu) mode
	let showCustomizeView = $state(false);
	let loadingMenu = $state(false);
	let menuCategories = $state<any[]>([]);
	let selectedCustomProductId = $state('');
	let customerNote = $state('');
	let menuSearch = $state('');

	$effect(() => {
		if (open && substitution) {
			const exp = new Date(substitution.expires_at).getTime();
			const now = Date.now();
			const diff = Math.max(0, Math.floor((exp - now) / 1000));
			secondsLeft = diff > 0 ? diff : 300;

			if (timerInterval) clearInterval(timerInterval);
			timerInterval = setInterval(() => {
				if (secondsLeft > 0) {
					secondsLeft--;
				} else {
					if (timerInterval) clearInterval(timerInterval);
				}
			}, 1000);
		} else {
			if (timerInterval) clearInterval(timerInterval);
		}
	});

	onDestroy(() => {
		if (timerInterval) clearInterval(timerInterval);
	});

	const formattedTimer = $derived.by(() => {
		const m = Math.floor(secondsLeft / 60);
		const s = secondsLeft % 60;
		return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
	});

	const savings = $derived(
		Math.max(0, substitution.regular_substitute_price - substitution.offer_price)
	);

	const savingsPercent = $derived(
		substitution.regular_substitute_price > 0
			? Math.round((savings / substitution.regular_substitute_price) * 100)
			: 0
	);

	// Load restaurant menu for custom alternative picking
	async function loadMenu() {
		if (!restaurantId || menuCategories.length > 0) return;
		loadingMenu = true;
		try {
			const res = await api.get<any[]>(`/restaurants/${restaurantId}/menu`);
			if (res.success && Array.isArray(res.data)) {
				menuCategories = res.data;
			}
		} finally {
			loadingMenu = false;
		}
	}

	function handleToggleCustomize() {
		showCustomizeView = !showCustomizeView;
		if (showCustomizeView) {
			loadMenu();
		}
	}

	// 1. Accept Merchant Offer
	async function handleAccept() {
		busy = true;
		actionKind = 'accept';
		try {
			const res = await api.post(`/orders/${orderId}/substitutions/accept`, {
				substitution_id: substitution.id
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? 'অফারটি সফলভাবে গ্রহণ করা হয়েছে! বিল সমন্বয় করা হয়েছে।'
						: 'Offer accepted! Your bill has been updated.'
				);
				open = false;
				onActionCompleted();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'অফার গ্রহণ করা যায়নি' : 'Could not accept offer'));
			}
		} catch (e: any) {
			toast.error(e?.message || (i18n.isBangla ? 'অপারেশন ব্যর্থ হয়েছে' : 'Operation failed'));
		} finally {
			busy = false;
			actionKind = null;
		}
	}

	// 2. Submit Custom Alternative
	async function handleSendCustomProposal() {
		if (!selectedCustomProductId) {
			toast.error(i18n.isBangla ? 'অনুগ্রহ করে একটি বিকল্প পণ্য নির্বাচন করুন' : 'Please select an item');
			return;
		}
		busy = true;
		actionKind = 'customize';
		try {
			const res = await api.post(`/orders/${orderId}/substitutions/customize`, {
				substitution_id: substitution.id,
				customer_selected_product_id: selectedCustomProductId,
				customer_note: customerNote
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? 'আপনার পছন্দের বিকল্প পণ্যটি মার্চেন্টকে পাঠানো হয়েছে!'
						: 'Your preferred alternative sent to merchant!'
				);
				open = false;
				onActionCompleted();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'কাউন্টার অফার ব্যর্থ হয়েছে' : 'Could not send counter offer'));
			}
		} catch (e: any) {
			toast.error(e?.message || (i18n.isBangla ? 'অপারেশন ব্যর্থ হয়েছে' : 'Operation failed'));
		} finally {
			busy = false;
			actionKind = null;
		}
	}

	// 3. Remove Item Only (Skip replacement)
	async function handleRemoveItem() {
		const confirmMsg = i18n.isBangla
			? 'আপনি কি নিশ্চিত যে বিকল্প না নিয়ে শুধু এই আইটেমটি বাদ দিয়ে বাকি অর্ডার পেতে চান? টাকা স্বয়ংক্রিয়ভাবে ওয়ালেটে রিফান্ড হবে।'
			: 'Are you sure you want to skip this item? The amount will be refunded to your wallet.';
		if (!confirm(confirmMsg)) return;

		busy = true;
		actionKind = 'remove';
		try {
			const res = await api.post(`/orders/${orderId}/substitutions/remove-item`, {
				substitution_id: substitution.id
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? 'আইটেমটি বাদ দেওয়া হয়েছে এবং বাকি অর্ডার কনফার্ম করা হয়েছে।'
						: 'Item skipped and remaining order confirmed.'
				);
				open = false;
				onActionCompleted();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'আইটেম বাদ দেওয়া যায়নি' : 'Could not remove item'));
			}
		} catch (e: any) {
			toast.error(e?.message || (i18n.isBangla ? 'অপারেশন ব্যর্থ হয়েছে' : 'Operation failed'));
		} finally {
			busy = false;
			actionKind = null;
		}
	}

	const allAvailableProducts = $derived.by(() => {
		const list: any[] = [];
		for (const cat of menuCategories) {
			for (const p of cat.items || cat.products || []) {
				if (p.is_available) {
					list.push({ ...p, categoryName: cat.name });
				}
			}
		}
		if (!menuSearch.trim()) return list;
		const q = menuSearch.toLowerCase().trim();
		return list.filter((p) => (p.name + ' ' + (p.name_bn || '')).toLowerCase().includes(q));
	});
</script>

{#if open}
	<div
		role="dialog"
		aria-modal="true"
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-sm animate-in fade-in duration-200"
	>
		<div
			class="bg-white dark:bg-slate-900 rounded-3xl shadow-2xl border border-purple-200 dark:border-purple-900/60 w-full max-w-xl max-h-[92vh] flex flex-col overflow-hidden text-slate-900 dark:text-slate-100 animate-in zoom-in-95 duration-200"
		>
			<!-- Header Banner -->
			<div class="px-6 py-5 border-b border-purple-100 dark:border-purple-900/30 bg-gradient-to-r from-purple-600 via-indigo-600 to-[#5B4DFF] text-white flex items-center justify-between shrink-0">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-2xl bg-white/20 backdrop-blur-md flex items-center justify-center text-amber-300 shadow-inner">
						<Sparkles class="w-6 h-6 animate-spin duration-3000" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<h3 class="text-base sm:text-lg font-black tracking-tight">
								{i18n.isBangla ? 'মার্চেন্টের বিশেষ বিকল্প অফার!' : "Merchant's Tempting Deal Offer!"}
							</h3>
						</div>
						<p class="text-xs text-purple-100 mt-0.5">
							{i18n.isBangla ? 'অনুপস্থিত পণ্যের বদলে আকর্ষণীয় ছাড়ে অফার' : 'Special discount for out of stock item'}
						</p>
					</div>
				</div>

				<!-- Live 5-Minute Countdown -->
				<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-black/25 border border-white/20 text-xs font-mono font-black tracking-wider text-amber-300 shadow-inner">
					<Clock class="w-3.5 h-3.5 text-amber-300 animate-pulse" />
					<span>{formattedTimer}</span>
				</div>
			</div>

			<!-- Modal Body -->
			<div class="p-6 space-y-5 overflow-y-auto custom-scrollbar flex-1">
				<!-- Missing vs Offer Comparison Cards -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<!-- ❌ Missing Item -->
					<div class="p-4 rounded-2xl border border-rose-200 dark:border-rose-900/40 bg-rose-50/60 dark:bg-rose-950/20 flex flex-col justify-between">
						<div>
							<div class="flex items-center justify-between mb-2">
								<span class="text-[11px] font-black uppercase tracking-wider text-rose-600 dark:text-rose-400">
									❌ {i18n.isBangla ? 'অনুপলব্ধ আইটেম' : 'Unavailable Item'}
								</span>
							</div>
							<h4 class="text-sm font-black text-slate-800 dark:text-slate-200 line-through opacity-80">
								{originalItemName || (i18n.isBangla ? 'অর্ডারকৃত আইটেম' : 'Ordered Item')}
							</h4>
						</div>
						<div class="mt-4 pt-3 border-t border-rose-200/60 dark:border-rose-900/40 text-xs text-rose-700 dark:text-rose-300 font-mono font-bold">
							{i18n.isBangla ? 'মূল দাম' : 'Price'}: ৳{formatNumber(substitution.original_price)}
						</div>
					</div>

					<!-- ✨ Tempting Replacement Offer -->
					<div class="p-4 rounded-2xl border-2 border-emerald-400 dark:border-emerald-600 bg-gradient-to-br from-emerald-50/80 to-teal-50/80 dark:from-emerald-950/30 dark:to-teal-950/20 flex flex-col justify-between shadow-xs ring-2 ring-emerald-400/20">
						<div>
							<div class="flex items-center justify-between mb-2">
								<span class="text-[11px] font-black uppercase tracking-wider text-emerald-700 dark:text-emerald-300 flex items-center gap-1">
									<Sparkles class="w-3.5 h-3.5 text-amber-500" />
									{i18n.isBangla ? 'প্রস্তাবিত বিকল্প' : 'Proposed Deal'}
								</span>
								{#if savings > 0}
									<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-emerald-500 text-white animate-pulse">
										৳{formatNumber(savings)} {i18n.isBangla ? 'ছাড়!' : 'OFF!'}
									</span>
								{/if}
							</div>
							<h4 class="text-sm font-black text-slate-900 dark:text-white">
								{substitution.proposed_product_name}
							</h4>
						</div>

						<div class="mt-3 pt-2.5 border-t border-emerald-200/80 dark:border-emerald-800/40 flex items-baseline justify-between font-mono">
							<span class="text-xs text-slate-400 line-through">
								৳{formatNumber(substitution.regular_substitute_price)}
							</span>
							<span class="text-lg font-black text-emerald-600 dark:text-emerald-400">
								৳{formatNumber(substitution.offer_price)}
							</span>
						</div>
					</div>
				</div>

				<!-- Merchant Note Message -->
				{#if substitution.merchant_note}
					<div class="p-4 rounded-2xl bg-purple-50/80 dark:bg-purple-950/30 border border-purple-200/70 dark:border-purple-900/40 flex gap-3">
						<MessageSquareQuote class="w-5 h-5 text-purple-600 dark:text-purple-400 shrink-0 mt-0.5" />
						<div>
							<div class="text-[11px] font-bold text-purple-700 dark:text-purple-300 uppercase tracking-wider mb-1">
								{i18n.isBangla ? 'মার্চেন্টের বার্তা' : "Merchant's Note"}
							</div>
							<p class="text-xs font-semibold text-slate-700 dark:text-slate-300 italic leading-relaxed">
								"{substitution.merchant_note}"
							</p>
						</div>
					</div>
				{/if}

				<!-- Customization View (Toggleable Menu Picker) -->
				{#if showCustomizeView}
					<div class="p-4 rounded-2xl border-2 border-indigo-200 dark:border-indigo-800 bg-indigo-50/40 dark:bg-indigo-950/20 space-y-3.5 animate-in slide-in-from-top-2 duration-200">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-indigo-900 dark:text-indigo-200 uppercase tracking-wider flex items-center gap-1.5">
								<SlidersHorizontal class="w-4 h-4 text-indigo-600" />
								{i18n.isBangla ? 'মেনু থেকে আপনার পছন্দের আইটেম বেছে নিন' : 'Pick an item from the menu'}
							</span>
							<button
								type="button"
								onclick={() => (showCustomizeView = false)}
								class="text-xs text-slate-500 hover:text-slate-800 font-bold"
							>
								{i18n.isBangla ? 'লুকান' : 'Hide'}
							</button>
						</div>

						<Input
							type="text"
							bind:value={menuSearch}
							placeholder={i18n.isBangla ? 'মেনু আইটেম দিয়ে খুঁজুন…' : 'Search menu items…'}
							class="h-8 text-xs bg-white rounded-xl"
						/>

						{#if loadingMenu}
							<div class="p-6 text-center text-xs text-slate-400">
								{i18n.isBangla ? 'মেনু লোড হচ্ছে…' : 'Loading menu…'}
							</div>
						{:else}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-40 overflow-y-auto p-1 border rounded-xl bg-white/70 dark:bg-slate-900/70">
								{#each allAvailableProducts as p}
									<button
										type="button"
										onclick={() => (selectedCustomProductId = p.id)}
										class="p-2.5 rounded-xl border text-left flex items-center justify-between gap-2 transition-all cursor-pointer {selectedCustomProductId === p.id
											? 'border-indigo-600 bg-indigo-50 dark:bg-indigo-950 text-indigo-600 font-bold ring-1 ring-indigo-500'
											: 'border-slate-200 dark:border-slate-800 hover:border-slate-300'}"
									>
										<div class="min-w-0">
											<div class="text-xs font-bold truncate">
												{i18n.isBangla && p.name_bn ? p.name_bn : p.name}
											</div>
											<div class="text-[11px] text-slate-400 font-mono">
												৳{formatNumber(p.base_price || p.price)}
											</div>
										</div>
										{#if selectedCustomProductId === p.id}
											<CheckCircle2 class="w-4 h-4 text-indigo-600 shrink-0" />
										{/if}
									</button>
								{/each}
							</div>
						{/if}

						<Textarea
							rows={1}
							bind:value={customerNote}
							placeholder={i18n.isBangla ? 'মার্চেন্টের জন্য কোনো বিশেষ নির্দেশনা থাকলে লিখুন…' : 'Special notes for merchant…'}
							class="text-xs bg-white rounded-xl"
						/>

						<Button
							size="sm"
							class="w-full h-9 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white font-extrabold text-xs cursor-pointer"
							disabled={busy || !selectedCustomProductId}
							onclick={handleSendCustomProposal}
						>
							{busy && actionKind === 'customize'
								? (i18n.isBangla ? 'পাঠানো হচ্ছে…' : 'Sending…')
								: (i18n.isBangla ? 'এই পণ্যটি দিতে অনুরোধ পাঠান' : 'Propose this alternative')}
						</Button>
					</div>
				{/if}
			</div>

			<!-- Footer Action Buttons -->
			<div class="p-5 border-t border-slate-100 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-900/80 flex flex-col gap-2.5 shrink-0">
				<!-- Primary Button: 🟢 Accept Offer -->
				<Button
					size="lg"
					class="w-full h-12 rounded-2xl bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-700 hover:to-teal-700 text-white text-sm font-black gap-2 shadow-md shadow-emerald-600/25 cursor-pointer"
					disabled={busy}
					onclick={handleAccept}
				>
					<CheckCircle2 class="w-5 h-5" />
					{busy && actionKind === 'accept'
						? (i18n.isBangla ? 'অফার গ্রহণ করা হচ্ছে…' : 'Accepting deal…')
						: (i18n.isBangla ? `অফারটি গ্রহণ করুন (৳${formatNumber(substitution.offer_price)})` : `Accept Deal (৳${formatNumber(substitution.offer_price)})`)}
				</Button>

				<!-- Secondary Action Row -->
				<div class="grid grid-cols-2 gap-2.5">
					<!-- 🟡 Customize Alternative -->
					<Button
						variant="outline"
						size="sm"
						class="h-10 rounded-xl border-indigo-200 dark:border-indigo-800 text-indigo-700 dark:text-indigo-300 hover:bg-indigo-50 dark:hover:bg-indigo-950/30 text-xs font-bold gap-1.5 cursor-pointer"
						disabled={busy}
						onclick={handleToggleCustomize}
					>
						<SlidersHorizontal class="w-4 h-4" />
						{showCustomizeView
							? (i18n.isBangla ? 'পছন্দ বন্ধ করুন' : 'Close Picker')
							: (i18n.isBangla ? 'পছন্দের আইটেম বাছুন' : 'Pick Other Item')}
					</Button>

					<!-- ⚪ Skip Item Only -->
					<Button
						variant="outline"
						size="sm"
						class="h-10 rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 text-xs font-bold gap-1.5 cursor-pointer"
						disabled={busy}
						onclick={handleRemoveItem}
					>
						<Trash2 class="w-4 h-4 text-slate-400" />
						{busy && actionKind === 'remove'
							? (i18n.isBangla ? 'বাদ দেওয়া হচ্ছে…' : 'Skipping…')
							: (i18n.isBangla ? 'আইটেমটি বাদ দিন' : 'Skip Item')}
					</Button>
				</div>

				<!-- Cancel Whole Order Link -->
				{#if onCancelWholeOrder}
					<button
						type="button"
						onclick={onCancelWholeOrder}
						class="text-[11px] text-center text-slate-400 hover:text-rose-500 font-bold underline transition-colors cursor-pointer mt-1"
					>
						{i18n.isBangla ? 'সম্পূর্ণ অর্ডার বাতিল করতে চান? (১০০% রিফান্ড)' : 'Cancel entire order instead? (100% Refund)'}
					</button>
				{/if}
			</div>
		</div>
	</div>
{/if}
