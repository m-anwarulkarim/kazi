<script lang="ts">
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Upload, RefreshCw, Globe } from 'lucide-svelte';
	import { buildProductPayload, type MenuCategory, type ProductFormState } from '../_lib/menu';

	interface Props {
		categories: MenuCategory[];
		initial: ProductFormState;
		submitLabel: string;
		saving?: boolean;
		onsubmit: (payload: Record<string, unknown>) => void;
		oncancel: () => void;
	}

	let { categories, initial, submitLabel, saving = false, onsubmit, oncancel }: Props = $props();

	let form = $state<ProductFormState>(untrack(() => ({ ...initial })));
	let uploading = $state(false);

	const inputCls = 'w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'text-xs font-bold text-slate-700 block mb-1';
	const currCode = $derived(country.current.currency || 'BDT');
	const currSymbol = $derived(currCode === 'GBP' ? '£' : currCode === 'USD' ? '$' : '৳');
	const discountPercent = $derived.by(() => {
		const p = Number(form.price);
		const c = Number(form.compare_at_price);
		if (!Number.isFinite(p) || !Number.isFinite(c) || p <= 0 || c <= p) return 0;
		return Math.round(((c - p) / c) * 100);
	});

	async function handleImageUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(i18n.isBangla ? 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না' : 'Image size cannot exceed 5MB');
			input.value = '';
			return;
		}

		try {
			uploading = true;
			const formData = new FormData();
			formData.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (res.success && res.data?.url) {
				form.image_url = res.data.url;
				toast.success(i18n.isBangla ? 'ছবি আপলোড হয়েছে!' : 'Image uploaded successfully!');
			} else {
				toast.error(res.error || (i18n.isBangla ? 'ছবি আপলোড ব্যর্থ' : 'Image upload failed'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'ছবি আপলোড করতে সার্ভার ত্রুটি' : 'Server error while uploading image');
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	function clearForm() {
		form = {
			...form,
			name: '',
			name_bn: '',
			description: '',
			price: '',
			compare_at_price: '',
			discount_reason: '',
			image_url: '',
			prep_time_min: '',
			stock_quantity: '',
			low_stock_threshold: ''
		};
		toast.info(i18n.isBangla ? 'ফর্ম ক্লিয়ার করা হয়েছে' : 'Form cleared');
	}

	function submit(e: Event) {
		e.preventDefault();
		const result = buildProductPayload(form);
		if (!result.ok) {
			toast.error(result.error);
			return;
		}
		onsubmit(result.payload);
	}
</script>

<form onsubmit={submit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
	<!-- Main details -->
	<div class="lg:col-span-2 space-y-6">
		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-sm font-black text-slate-900">{i18n.isBangla ? 'মূল তথ্য' : 'Basic Details'}</h2>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label for="pf-name" class={labelCls}>{i18n.isBangla ? 'ডিশের নাম (English) *' : 'Dish Name (English) *'}</label>
					<input id="pf-name" bind:value={form.name} placeholder="e.g. Special Kacchi Biryani" class={inputCls} />
				</div>
				<div>
					<label for="pf-name-bn" class={labelCls}>{i18n.isBangla ? 'ডিশের নাম (বাংলা)' : 'Dish Name (Bengali)'}</label>
					<input id="pf-name-bn" bind:value={form.name_bn} placeholder={i18n.isBangla ? 'যেমন: স্পেশাল কাচ্চি বিরিয়ানি' : 'e.g. স্পেশাল কাচ্চি বিরিয়ানি'} class={inputCls} />
				</div>
				<div>
					<label for="pf-cat" class={labelCls}>{i18n.isBangla ? 'ক্যাটাগরি' : 'Category'}</label>
					<select id="pf-cat" bind:value={form.category_id} class={inputCls}>
						<option value="">{i18n.isBangla ? 'ক্যাটাগরি ছাড়া (Uncategorized)' : 'Uncategorized'}</option>
						{#each categories as c (c.id)}
							<option value={c.id}>{i18n.isBangla ? (c.name_bn || c.name) : c.name}</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="pf-dietary" class={labelCls}>{i18n.isBangla ? 'ডায়েটারি ধরন' : 'Dietary Type'}</label>
					<select id="pf-dietary" bind:value={form.dietary_type} class={inputCls}>
						<option value="NON_VEG">{i18n.isBangla ? 'নন-ভেজ / হালাল (NON_VEG)' : 'Non-Veg / Halal'}</option>
						<option value="VEG">{i18n.isBangla ? 'ভেজিটেরিয়ান (VEG)' : 'Vegetarian (VEG)'}</option>
						<option value="SPICY">{i18n.isBangla ? 'স্পাইসি / ঝাল (SPICY)' : 'Spicy'}</option>
					</select>
				</div>
			</div>
			<div>
				<label for="pf-desc" class={labelCls}>{i18n.isBangla ? 'বিবরণ' : 'Description'}</label>
				<textarea
					id="pf-desc"
					bind:value={form.description}
					rows="3"
					placeholder={i18n.isBangla ? 'খাবারের উপাদান ও স্বাদের বিবরণ' : 'Description of ingredients and flavor profile'}
					class="w-full p-3 rounded-xl border border-slate-200 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</section>

		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-sm font-black text-slate-900">{i18n.isBangla ? 'মূল্য, স্টক ও প্রস্তুতি' : 'Pricing, Stock & Preparation'}</h2>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label for="pf-price" class={labelCls}>{i18n.isBangla ? `বিক্রয় মূল্য (${currSymbol} ${currCode}) *` : `Selling Price (${currSymbol} ${currCode}) *`}</label>
					<input id="pf-price" type="number" min="0.01" step="0.01" bind:value={form.price} class="{inputCls} font-mono" />
				</div>
				<div>
					<div class="flex items-center justify-between gap-2 mb-1">
						<label for="pf-compare" class="text-xs font-bold text-slate-700">{i18n.isBangla ? `পূর্বের / কম্পেয়ার মূল্য (${currSymbol}, ঐচ্ছিক)` : `Original / Compare-at Price (${currSymbol}, optional)`}</label>
						{#if discountPercent > 0}
							<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 text-[10px] font-black tracking-wide">
								{discountPercent}% OFF
							</span>
						{/if}
					</div>
					<input id="pf-compare" type="number" min="0" step="0.01" bind:value={form.compare_at_price} placeholder="320" class="{inputCls} font-mono" />
				</div>
				<div class="md:col-span-2">
					<label for="pf-discount-reason" class={labelCls}>{i18n.isBangla ? 'ডিসকাউন্টের কারণ (ঐচ্ছিক, যেমন: নতুন ওপেনিং, ব্ল্যাক ফ্রাইডে)' : 'Discount Reason (optional, e.g. New Opening, Black Friday)'}</label>
					<input id="pf-discount-reason" type="text" maxlength="120" bind:value={form.discount_reason} placeholder="e.g. New Opening, Black Friday" class={inputCls} />
				</div>
				<div>
					<label for="pf-stock" class={labelCls}>{i18n.isBangla ? 'স্টক পরিমাণ (টি)' : 'Stock Quantity (units)'}</label>
					<input id="pf-stock" type="number" min="0" bind:value={form.stock_quantity} placeholder="50" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-low-stock" class={labelCls}>{i18n.isBangla ? 'মিনিমাম স্টক সতর্কতা (টি)' : 'Low Stock Warning Level'}</label>
					<input id="pf-low-stock" type="number" min="0" bind:value={form.low_stock_threshold} placeholder="5" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-prep" class={labelCls}>{i18n.isBangla ? 'প্রস্তুতির সময় (মিনিট)' : 'Prep Time (minutes)'}</label>
					<input id="pf-prep" type="number" min="0" max="240" bind:value={form.prep_time_min} placeholder="20" class="{inputCls} font-mono" />
				</div>
			</div>
		</section>

		<!-- Global Shipping -->
		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-4 shadow-xs {form.is_global_shippable ? 'ring-2 ring-blue-500/30' : ''}">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Globe class="w-4 h-4 text-blue-600" />
					<h2 class="text-sm font-black text-slate-900">{i18n.isBangla ? 'গ্লোবাল শিপিং' : 'Global Shipping'}</h2>
				</div>
				<label class="relative inline-flex items-center cursor-pointer">
					<input type="checkbox" bind:checked={form.is_global_shippable} class="sr-only peer" />
					<div class="w-9 h-5 bg-slate-200 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600"></div>
				</label>
			</div>
			<p class="text-[11px] text-slate-500">
				{i18n.isBangla
					? 'এটি চালু করলে এই প্রোডাক্ট গ্লোবাল মার্কেটপ্লেসে আন্তর্জাতিক কাস্টমারদের কাছে শো হবে'
					: 'Enable this to list this product on the global marketplace for international customers'}
			</p>

			{#if form.is_global_shippable}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
					<div>
						<label for="pf-shipping-cat" class={labelCls}>{i18n.isBangla ? 'শিপিং ক্যাটেগরি' : 'Shipping Category'}</label>
						<select id="pf-shipping-cat" bind:value={form.shipping_category} class={inputCls}>
							<option value="dry">{i18n.isBangla ? 'ড্রাই / শুকনো' : 'Dry / Shelf-Stable'}</option>
							<option value="frozen">{i18n.isBangla ? 'ফ্রোজেন / হিমায়িত' : 'Frozen'}</option>
							<option value="ambient">{i18n.isBangla ? 'অ্যাম্বিয়েন্ট / সাধারণ' : 'Ambient'}</option>
							<option value="fragile">{i18n.isBangla ? 'ভঙ্গুর / ফ্রাজাইল' : 'Fragile'}</option>
						</select>
					</div>
					<div>
						<label for="pf-weight" class={labelCls}>{i18n.isBangla ? 'ওজন (গ্রাম)' : 'Weight (grams)'}</label>
						<input id="pf-weight" type="number" min="1" bind:value={form.shipping_weight_gram} placeholder="500" class="{inputCls} font-mono" />
					</div>
					<div>
						<label for="pf-shelf" class={labelCls}>{i18n.isBangla ? 'শেলফ লাইফ (দিন)' : 'Shelf Life (days)'}</label>
						<input id="pf-shelf" type="number" min="1" bind:value={form.shelf_life_days} placeholder="90" class="{inputCls} font-mono" />
					</div>
					<div>
						<label for="pf-global-price" class={labelCls}>{i18n.isBangla ? 'গ্লোবাল মূল্য (ঐচ্ছিক)' : 'Global Price (optional)'}</label>
						<div class="flex gap-2">
							<input id="pf-global-price" type="number" min="0" step="0.01" bind:value={form.global_price} placeholder="12.99" class="{inputCls} font-mono flex-1" />
							<select bind:value={form.global_currency} class="w-20 h-10 px-2 rounded-xl border border-slate-200 text-sm bg-white focus:border-[#5B4DFF] focus:outline-none font-mono">
								<option value="USD">USD</option>
								<option value="EUR">EUR</option>
								<option value="GBP">GBP</option>
								<option value="AED">AED</option>
								<option value="SAR">SAR</option>
								<option value="MYR">MYR</option>
								<option value="SGD">SGD</option>
								<option value="BDT">BDT</option>
							</select>
						</div>
					</div>
				</div>
			{/if}
		</section>
	</div>

	<!-- Image -->
	<div class="space-y-6">
		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3 shadow-xs">
			<h2 class="text-sm font-black text-slate-900">{i18n.isBangla ? 'ডিশের ছবি' : 'Dish Photo'}</h2>

			<div class="aspect-square w-full rounded-xl border border-dashed border-slate-200 bg-slate-50 overflow-hidden flex items-center justify-center">
				{#if form.image_url}
					<img src={form.image_url} alt={i18n.isBangla ? 'প্রিভিউ' : 'Preview'} class="w-full h-full object-cover" />
				{:else}
					<span class="text-xs text-slate-400">{i18n.isBangla ? 'কোনো ছবি নেই' : 'No photo uploaded'}</span>
				{/if}
			</div>

			<label
				class="flex items-center justify-center gap-1.5 h-10 rounded-xl border border-violet-200 bg-violet-50 text-[#5B4DFF] hover:bg-violet-100 text-xs font-bold cursor-pointer transition-colors"
			>
				<input
					type="file"
					accept="image/jpeg,image/png,image/webp,image/gif"
					class="hidden"
					disabled={uploading}
					onchange={handleImageUpload}
				/>
				{#if uploading}
					<RefreshCw class="w-3.5 h-3.5 animate-spin" />
					<span>{i18n.isBangla ? 'আপলোড হচ্ছে...' : 'Uploading...'}</span>
				{:else}
					<Upload class="w-3.5 h-3.5" />
					<span>{i18n.isBangla ? 'ফাইল আপলোড' : 'Upload File'}</span>
				{/if}
			</label>

			<div>
				<label for="pf-img" class={labelCls}>{i18n.isBangla ? 'অথবা ছবির URL' : 'Or Photo Image URL'}</label>
				<input id="pf-img" bind:value={form.image_url} placeholder="https://..." class={inputCls} />
			</div>

			{#if form.image_url}
				<button
					type="button"
					onclick={() => (form.image_url = '')}
					class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
				>
					{i18n.isBangla ? 'ছবি সরান' : 'Remove Photo'}
				</button>
			{/if}
		</section>
	</div>

	<!-- Actions -->
	<div class="lg:col-span-3 flex justify-between items-center gap-2 pt-4 border-t border-slate-200/80">
		<Button type="button" variant="ghost" size="sm" onclick={clearForm} class="rounded-xl text-xs text-slate-500 hover:text-rose-600 cursor-pointer">
			{i18n.isBangla ? 'ফর্ম ক্লিয়ার করুন' : 'Clear Form'}
		</Button>
		<div class="flex gap-2">
			<Button type="button" variant="outline" size="sm" onclick={oncancel} class="rounded-xl text-xs cursor-pointer">
				{i18n.isBangla ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button
				type="submit"
				size="sm"
				disabled={saving || uploading}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			>
				{saving ? (i18n.isBangla ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : submitLabel}
			</Button>
		</div>
	</div>
</form>
