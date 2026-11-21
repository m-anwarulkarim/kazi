<script lang="ts">
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Upload, RefreshCw } from 'lucide-svelte';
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

	async function handleImageUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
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
				toast.success('ছবি আপলোড হয়েছে!');
			} else {
				toast.error(res.error || 'ছবি আপলোড ব্যর্থ');
			}
		} catch {
			toast.error('ছবি আপলোড করতে সার্ভার ত্রুটি');
		} finally {
			uploading = false;
			input.value = '';
		}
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
			<h2 class="text-sm font-black text-slate-900">মূল তথ্য</h2>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label for="pf-name" class={labelCls}>ডিশের নাম (English) *</label>
					<input id="pf-name" bind:value={form.name} placeholder="e.g. Special Kacchi Biryani" class={inputCls} />
				</div>
				<div>
					<label for="pf-name-bn" class={labelCls}>ডিশের নাম (বাংলা)</label>
					<input id="pf-name-bn" bind:value={form.name_bn} placeholder="যেমন: স্পেশাল কাচ্চি বিরিয়ানি" class={inputCls} />
				</div>
				<div>
					<label for="pf-cat" class={labelCls}>ক্যাটাগরি</label>
					<select id="pf-cat" bind:value={form.category_id} class={inputCls}>
						<option value="">ক্যাটাগরি ছাড়া (Uncategorized)</option>
						{#each categories as c (c.id)}
							<option value={c.id}>{c.name}</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="pf-dietary" class={labelCls}>ডায়েটারি ধরন</label>
					<select id="pf-dietary" bind:value={form.dietary_type} class={inputCls}>
						<option value="NON_VEG">নন-ভেজ / হালাল (NON_VEG)</option>
						<option value="VEG">ভেজিটেরিয়ান (VEG)</option>
						<option value="SPICY">স্পাইসি / ঝাল (SPICY)</option>
					</select>
				</div>
			</div>
			<div>
				<label for="pf-desc" class={labelCls}>বিবরণ</label>
				<textarea
					id="pf-desc"
					bind:value={form.description}
					rows="3"
					placeholder="খাবারের উপাদান ও স্বাদের বিবরণ"
					class="w-full p-3 rounded-xl border border-slate-200 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</section>

		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-sm font-black text-slate-900">মূল্য, স্টক ও প্রস্তুতি</h2>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label for="pf-price" class={labelCls}>বিক্রয় মূল্য (৳ BDT) *</label>
					<input id="pf-price" type="number" min="1" bind:value={form.price} class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-compare" class={labelCls}>পূর্বের / কম্পেয়ার মূল্য (৳, ঐচ্ছিক)</label>
					<input id="pf-compare" type="number" min="0" bind:value={form.compare_at_price} placeholder="যেমন: ৩২০" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-stock" class={labelCls}>স্টক পরিমাণ (টি)</label>
					<input id="pf-stock" type="number" min="0" bind:value={form.stock_quantity} placeholder="৫০" class="{inputCls} font-mono" />
				</div>
				<div>
					<label for="pf-prep" class={labelCls}>প্রস্তুতির সময় (মিনিট)</label>
					<input id="pf-prep" type="number" min="0" max="240" bind:value={form.prep_time_min} placeholder="২০" class="{inputCls} font-mono" />
				</div>
			</div>
		</section>
	</div>

	<!-- Image -->
	<div class="space-y-6">
		<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3 shadow-xs">
			<h2 class="text-sm font-black text-slate-900">ডিশের ছবি</h2>

			<div class="aspect-square w-full rounded-xl border border-dashed border-slate-200 bg-slate-50 overflow-hidden flex items-center justify-center">
				{#if form.image_url}
					<img src={form.image_url} alt="প্রিভিউ" class="w-full h-full object-cover" />
				{:else}
					<span class="text-xs text-slate-400">কোনো ছবি নেই</span>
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
					<span>আপলোড হচ্ছে...</span>
				{:else}
					<Upload class="w-3.5 h-3.5" />
					<span>ফাইল আপলোড</span>
				{/if}
			</label>

			<div>
				<label for="pf-img" class={labelCls}>অথবা ছবির URL</label>
				<input id="pf-img" bind:value={form.image_url} placeholder="https://..." class={inputCls} />
			</div>

			{#if form.image_url}
				<button
					type="button"
					onclick={() => (form.image_url = '')}
					class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
				>
					ছবি সরান
				</button>
			{/if}
		</section>
	</div>

	<!-- Actions -->
	<div class="lg:col-span-3 flex justify-end gap-2 pt-4 border-t border-slate-200/80">
		<Button type="button" variant="outline" size="sm" onclick={oncancel} class="rounded-xl text-xs cursor-pointer">
			বাতিল
		</Button>
		<Button
			type="submit"
			size="sm"
			disabled={saving || uploading}
			class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
		>
			{saving ? 'সংরক্ষণ হচ্ছে...' : submitLabel}
		</Button>
	</div>
</form>
