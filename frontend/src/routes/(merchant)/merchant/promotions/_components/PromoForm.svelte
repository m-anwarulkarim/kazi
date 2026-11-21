<script lang="ts">
	import { goto } from '$app/navigation';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		if (!iso) return isBn ? 'মেয়াদ নির্ধারণ করা হয়নি' : 'No expiry set';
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
			<div class="bg-white p-6 rounded-3xl border border-slate-200/80 shadow-xs space-y-5">
				<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100">
					<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
						<Ticket class="w-4 h-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-slate-900">
							{isBn ? 'প্রমোশন শিরোনাম ও ধরণ' : 'Promotion Title & Type'}
						</h2>
						<p class="text-[11px] text-slate-500">
							{isBn ? 'গ্রাহকদের চোখে আকর্ষণীয় নাম ও ছাড়ের ধরণ নির্বাচন করুন' : 'Choose an engaging title and the discount model'}
						</p>
					</div>
				</div>

				<!-- Title -->
				<div class="space-y-1.5">
					<label for="promo-title" class="text-xs font-bold text-slate-700 flex items-center justify-between">
						<span>{isBn ? 'প্রমোশনের নাম / শিরোনাম *' : 'Promotion Title *'}</span>
						<span class="text-[10px] text-slate-400 font-normal">{form.title.length}/100</span>
					</label>
					<input
						id="promo-title"
						type="text"
						bind:value={form.title}
						maxlength="100"
						required
						placeholder={isBn ? 'যেমন: উইকেন্ড কাচ্চি ধামাকা ২০% ছাড়' : 'e.g. Weekend Biryani 20% Off'}
						class="w-full px-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] transition-all font-medium"
					/>
				</div>

				<!-- Promotion Type Cards -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-slate-700 block">
						{isBn ? 'অফারের ধরণ নির্বাচন করুন *' : 'Select Discount Type *'}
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
								class="p-3.5 rounded-2xl border text-left transition-all cursor-pointer relative flex flex-col justify-between gap-2.5 {selected ? 'border-[#5B4DFF] bg-[#5B4DFF]/5 shadow-xs ring-1 ring-[#5B4DFF]' : 'border-slate-200/80 bg-slate-50/40 hover:bg-slate-50 hover:border-slate-300'}"
							>
								<div class="flex items-center justify-between">
									<div class="w-8 h-8 rounded-xl {type.badgeBg} {type.badgeText} flex items-center justify-center">
										<Icon class="w-4 h-4" />
									</div>
									{#if selected}
										<CheckCircle2 class="w-4 h-4 text-[#5B4DFF]" />
									{/if}
								</div>
								<div>
									<p class="text-xs font-bold text-slate-900">
										{isBn ? type.titleBn : type.titleEn}
									</p>
									<p class="text-[10px] text-slate-500 mt-0.5 line-clamp-2">
										{isBn ? type.descBn : type.descEn}
									</p>
								</div>
							</button>
						{/each}
					</div>
				</div>
			</div>

			<!-- Section 2: Discount & Order Rules -->
			<div class="bg-white p-6 rounded-3xl border border-slate-200/80 shadow-xs space-y-5">
				<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100">
					<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<Coins class="w-4 h-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-slate-900">
							{isBn ? 'ছাড় ও অর্ডারের শর্তাবলী' : 'Discount & Order Conditions'}
						</h2>
						<p class="text-[11px] text-slate-500">
							{isBn ? 'ছাড়ের পরিমাণ, ন্যূনতম অর্ডার ও ব্যবহারের সীমা নির্ধারণ করুন' : 'Specify discount values, minimum spend, and limits'}
						</p>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Discount Value (hidden/fixed for BOGO & Free Delivery) -->
					{#if form.promo_type === 'percentage'}
						<div class="space-y-1.5">
							<label for="discount-val" class="text-xs font-bold text-slate-700 block">
								{isBn ? 'ছাড়ের হার (%) *' : 'Discount Percentage (%) *'}
							</label>
							<div class="relative">
								<input
									id="discount-val"
									type="number"
									min="1"
									max="100"
									bind:value={form.discount_value}
									required
									class="w-full pl-4 pr-10 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-semibold"
								/>
								<span class="absolute right-4 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">%</span>
							</div>
						</div>
					{:else if form.promo_type === 'flat'}
						<div class="space-y-1.5">
							<label for="discount-val-flat" class="text-xs font-bold text-slate-700 block">
								{isBn ? 'ছাড়ের পরিমাণ (৳) *' : 'Discount Amount (BDT) *'}
							</label>
							<div class="relative">
								<input
									id="discount-val-flat"
									type="number"
									min="1"
									bind:value={form.discount_value}
									required
									class="w-full pl-8 pr-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-semibold"
								/>
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">৳</span>
							</div>
						</div>
					{/if}

					<!-- Min Order Amount -->
					<div class="space-y-1.5">
						<label for="min-order" class="text-xs font-bold text-slate-700 block">
							{isBn ? 'ন্যূনতম অর্ডার মূল্য (৳)' : 'Minimum Order (BDT)'}
						</label>
						<div class="relative">
							<input
								id="min-order"
								type="number"
								min="0"
								step="10"
								bind:value={form.min_order_bdt}
								class="w-full pl-8 pr-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-semibold"
							/>
							<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">৳</span>
						</div>
						<p class="text-[10px] text-slate-400">{isBn ? '০ দিলে কোনো ন্যূনতম লিমিট থাকবে না' : '0 means no minimum order required'}</p>
					</div>

					<!-- Max Discount (for percentage) -->
					{#if form.promo_type === 'percentage'}
						<div class="space-y-1.5">
							<label for="max-discount" class="text-xs font-bold text-slate-700 block">
								{isBn ? 'সর্বোচ্চ ছাড়ের সীমা (৳) (ঐচ্ছিক)' : 'Maximum Discount Cap (BDT) (Optional)'}
							</label>
							<div class="relative">
								<input
									id="max-discount"
									type="number"
									min="1"
									bind:value={form.max_discount_bdt}
									placeholder={isBn ? 'লিমিটহীন (যেমন: ৳১০০)' : 'Unlimited (e.g. 100)'}
									class="w-full pl-8 pr-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF]"
								/>
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-400">৳</span>
							</div>
						</div>
					{/if}

					<!-- Usage Limit -->
					<div class="space-y-1.5">
						<label for="usage-limit" class="text-xs font-bold text-slate-700 block">
							{isBn ? 'সর্বমোট ব্যবহারের সীমা (ঐচ্ছিক)' : 'Total Usage Limit (Optional)'}
						</label>
						<input
							id="usage-limit"
							type="number"
							min="1"
							bind:value={form.usage_limit}
							placeholder={isBn ? 'সীমাহীন (যেমন: ৫০ জন)' : 'Unlimited (e.g. 50)'}
							class="w-full px-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF]"
						/>
						<p class="text-[10px] text-slate-400">{isBn ? 'খালি রাখলে সীমাহীন গ্রাহক ব্যবহার করতে পারবে' : 'Leave empty for unlimited redemptions'}</p>
					</div>
				</div>
			</div>

			<!-- Section 3: Schedule & Duration -->
			<div class="bg-white p-6 rounded-3xl border border-slate-200/80 shadow-xs space-y-5">
				<div class="flex items-center justify-between pb-3 border-b border-slate-100 flex-wrap gap-2">
					<div class="flex items-center gap-2.5">
						<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
							<Clock class="w-4 h-4" />
						</div>
						<div>
							<h2 class="text-sm font-bold text-slate-900">
								{isBn ? 'মেয়াদ ও সময়সূচি' : 'Schedule & Validity'}
							</h2>
							<p class="text-[11px] text-slate-500">
								{isBn ? 'কখন অফার শুরু হবে এবং শেষ হবে' : 'When this promotion begins and ends'}
							</p>
						</div>
					</div>

					<!-- Quick Presets -->
					<div class="flex items-center gap-1.5">
						<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider hidden sm:inline">{isBn ? 'মেয়াদ:' : 'Duration:'}</span>
						<button
							type="button"
							onclick={() => setDuration(3)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-600 cursor-pointer"
						>
							৩ দিন
						</button>
						<button
							type="button"
							onclick={() => setDuration(7)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-600 cursor-pointer"
						>
							৭ দিন
						</button>
						<button
							type="button"
							onclick={() => setDuration(15)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-600 cursor-pointer"
						>
							১৫ দিন
						</button>
						<button
							type="button"
							onclick={() => setDuration(30)}
							class="text-[10px] font-bold px-2 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-600 cursor-pointer"
						>
							১ মাস
						</button>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label for="starts-at" class="text-xs font-bold text-slate-700 block">
							{isBn ? 'শুরুর সময় *' : 'Starts At *'}
						</label>
						<input
							id="starts-at"
							type="datetime-local"
							bind:value={form.starts_at}
							required
							class="w-full px-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-medium"
						/>
					</div>

					<div class="space-y-1.5">
						<label for="ends-at" class="text-xs font-bold text-slate-700 block">
							{isBn ? 'শেষের সময় *' : 'Ends At *'}
						</label>
						<input
							id="ends-at"
							type="datetime-local"
							bind:value={form.ends_at}
							required
							class="w-full px-4 h-11 text-xs bg-slate-50/50 border border-slate-200 rounded-2xl focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 focus:border-[#5B4DFF] font-medium"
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
					class="rounded-2xl border-slate-200 text-slate-700 hover:bg-slate-50 h-11 px-5 font-bold text-xs cursor-pointer gap-2"
				>
					<ArrowLeft class="w-4 h-4" />
					<span>{isBn ? 'বাতিল ও ফিরে যান' : 'Cancel & Back'}</span>
				</Button>

				<Button
					type="submit"
					disabled={saving}
					class="rounded-2xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white h-11 px-6 font-bold text-xs cursor-pointer shadow-md shadow-[#5B4DFF]/20 gap-2"
				>
					{#if saving}
						<Loader2 class="w-4 h-4 animate-spin" />
						<span>{isBn ? 'সংরক্ষণ হচ্ছে…' : 'Saving…'}</span>
					{:else}
						<CheckCircle2 class="w-4 h-4" />
						<span>
							{isEditing
								? (isBn ? 'পরিবর্তন সংরক্ষণ করুন' : 'Save Changes')
								: (isBn ? 'প্রমোশন প্রকাশ করুন' : 'Publish Promotion')}
						</span>
					{/if}
				</Button>
			</div>
		</div>

		<!-- Right / Sticky Column: Live Customer Preview Card (5 cols) -->
		<div class="lg:col-span-5 lg:sticky lg:top-6 space-y-4">
			<div class="bg-gradient-to-br from-slate-900 via-slate-800 to-indigo-950 p-6 rounded-3xl text-white shadow-xl space-y-5 border border-slate-700/50">
				<div class="flex items-center justify-between pb-3 border-b border-slate-700/70">
					<div class="flex items-center gap-2">
						<Sparkles class="w-4 h-4 text-amber-400" />
						<span class="text-xs font-black uppercase tracking-wider text-slate-300">
							{isBn ? 'কাস্টমার অ্যাপ লাইভ প্রিভিউ' : 'Live Customer App Preview'}
						</span>
					</div>
					<Badge class="bg-amber-400/20 text-amber-300 border-amber-400/30 text-[10px] font-bold">
						{isBn ? 'সরাসরি প্রিভিউ' : 'LIVE PREVIEW'}
					</Badge>
				</div>

				<p class="text-[11px] text-slate-400">
					{isBn
						? 'গ্রাহকরা KAZI কাস্টমার অ্যাপে আপনার প্রমোশন কুপন যেভাবে দেখতে পাবে:'
						: 'This is exactly how customers will see your coupon card:'}
				</p>

				<!-- Realistic Customer App Ticket/Coupon Card -->
				<div class="bg-white text-slate-900 rounded-2xl p-5 shadow-2xl relative overflow-hidden border border-slate-100 space-y-3">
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
								<h3 class="text-sm font-black text-slate-900 mt-1 line-clamp-1">
									{form.title.trim() || (isBn ? 'আপনার প্রমোশনের নাম' : 'Your Promotion Title')}
								</h3>
							</div>
						</div>
					</div>

					<!-- Dashed separator -->
					<div class="border-t border-dashed border-slate-200 my-2"></div>

					<!-- Conditions & Validity -->
					<div class="space-y-1.5 text-xs text-slate-600">
						<div class="flex items-center justify-between text-[11px]">
							<span class="text-slate-400">{isBn ? 'ন্যূনতম অর্ডার:' : 'Min. Order:'}</span>
							<span class="font-bold text-slate-800">
								{form.min_order_bdt > 0 ? `৳${formatNumber(form.min_order_bdt)}` : (isBn ? 'কোনো শর্ত নেই' : 'No min. order')}
							</span>
						</div>

						{#if form.promo_type === 'percentage' && form.max_discount_bdt}
							<div class="flex items-center justify-between text-[11px]">
								<span class="text-slate-400">{isBn ? 'সর্বোচ্চ ছাড়:' : 'Max Discount:'}</span>
								<span class="font-bold text-emerald-600">৳{formatNumber(form.max_discount_bdt)}</span>
							</div>
						{/if}

						<div class="flex items-center justify-between text-[11px]">
							<span class="text-slate-400">{isBn ? 'মেয়াদ শেষ:' : 'Valid Till:'}</span>
							<span class="font-semibold text-slate-700 flex items-center gap-1">
								<Calendar class="w-3 h-3 text-slate-400" />
								{formatDatePreview(form.ends_at)}
							</span>
						</div>
					</div>

					<!-- Simulated Apply Button -->
					<div class="pt-2">
						<div class="w-full py-2 bg-[#5B4DFF] text-white rounded-xl text-center text-xs font-bold shadow-sm">
							{isBn ? 'অর্ডারে কুপন ব্যবহার করুন' : 'APPLY THIS COUPON'}
						</div>
					</div>
				</div>

				<div class="rounded-xl bg-slate-800/80 p-3 text-[11px] text-slate-300 space-y-1 border border-slate-700">
					<p class="font-bold text-slate-200 flex items-center gap-1.5">
						<CheckCircle2 class="w-3.5 h-3.5 text-emerald-400" />
						{isBn ? 'অটোমেটিক কুপন অ্যাপ্লাই' : 'Automatic In-Cart Discounts'}
					</p>
					<p class="text-slate-400 text-[10px]">
						{isBn
							? 'কাস্টমারের কার্টে ন্যূনতম শর্ত পূরণ হলে এই অফারটি স্বয়ংক্রিয়ভাবে ডিসকাউন্ট হিসেবে প্রযোজ্য হবে।'
							: 'Customers meeting the minimum order will automatically get this discount applied.'}
					</p>
				</div>
			</div>
		</div>
	</div>
</form>
