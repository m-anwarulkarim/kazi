<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../../_components/MenuTabs.svelte';
	import ProductForm from '../../../_components/ProductForm.svelte';
	import {
		fetchMenu,
		productToForm,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type MenuItem
	} from '../../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let item = $state<MenuItem | null>(null);
	let loading = $state(true);
	let saving = $state(false);

	const productId = page.params.id;

	onMount(async () => {
		const data = await fetchMenu();
		if (data) {
			categories = data.filter((c) => c.id !== UNCATEGORIZED_ID);
			item = data.flatMap((c) => c.items).find((i) => i.id === productId) ?? null;
		} else {
			toast.error(t('p4_toast_78aca134'));
		}
		loading = false;
	});

	async function save(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.put(`/restaurants/my/products/${productId}`, payload);
			if (res.success) {
				toast.success(t('p4_toast_1c5310a6'));
				await goto('/merchant/menu');
			} else {
				toast.error(res.error || 'আইটেম সংরক্ষণ করা যায়নি');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		} finally {
			saving = false;
		}
	}
</script>

<div class="space-y-5">
	<div>
		<a
			href="/merchant/menu"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-800"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> মেনুতে ফিরে যান
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-2">
			ডিশ এডিট করুন{item ? `: ${item.name}` : ''}
		</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">লোড হচ্ছে...</p>
		</div>
	{:else if !item}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<p class="text-sm font-bold text-slate-800">ডিশটি পাওয়া যায়নি (মুছে ফেলা হয়ে থাকতে পারে)</p>
			<a href="/merchant/menu" class="text-xs font-bold text-[#5B4DFF] hover:underline">মেনুতে ফিরে যান</a>
		</div>
	{:else}
		<ProductForm
			{categories}
			initial={productToForm(item)}
			submitLabel="আপডেট করুন"
			{saving}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu')}
		/>
	{/if}
</div>
