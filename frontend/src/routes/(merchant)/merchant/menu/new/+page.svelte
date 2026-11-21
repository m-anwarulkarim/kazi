<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import ProductForm from '../../_components/ProductForm.svelte';
	import { emptyProductForm, fetchMenu, UNCATEGORIZED_ID, type MenuCategory } from '../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const presetCategory = page.url.searchParams.get('category') ?? '';
	let initial = $derived(emptyProductForm(presetCategory || categories[0]?.id || ''));

	onMount(async () => {
		const data = await fetchMenu();
		if (data) {
			categories = data.filter((c) => c.id !== UNCATEGORIZED_ID);
		} else {
			toast.error('ক্যাটাগরি লোড করতে সমস্যা হয়েছে');
		}
		loading = false;
	});

	async function save(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post('/restaurants/my/products', payload);
			if (res.success) {
				toast.success('নতুন আইটেম মেনুতে যোগ হয়েছে!');
				await goto('/merchant/menu');
			} else {
				toast.error(res.error || 'আইটেম সংরক্ষণ করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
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
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-2">নতুন ডিশ যোগ করুন</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">লোড হচ্ছে...</p>
		</div>
	{:else}
		<ProductForm
			{categories}
			{initial}
			submitLabel="মেনুতে যোগ করুন"
			{saving}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu')}
		/>
	{/if}
</div>
