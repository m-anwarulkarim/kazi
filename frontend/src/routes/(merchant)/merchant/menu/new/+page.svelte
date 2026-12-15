<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import ProductForm, { type ProductTagSelection } from '../../_components/ProductForm.svelte';
	import { emptyProductForm, fetchMenu, UNCATEGORIZED_ID, type MenuCategory, type ProductFormState } from '../../_lib/menu';
	import { merchantStore } from '../../_lib/merchant.svelte';

	interface SourcingProductDraft {
		title?: string;
		name?: string;
		description?: string;
		brand?: string;
		image_urls?: string[];
		cost_price?: number;
		price?: number;
		meta_title?: string;
		meta_description?: string;
		candidate_key?: string;
	}

	let categories = $state<MenuCategory[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let sourcingDraft = $state<Partial<ProductFormState> | null>(null);

	const presetCategory = page.url.searchParams.get('category') ?? '';
	const defaultCategoryId = $derived(
		presetCategory || categories.find((c) => (c.items?.length ?? 0) > 0)?.id || ''
	);
	let initial = $derived<ProductFormState>({
		...emptyProductForm(defaultCategoryId),
		...(sourcingDraft ?? {})
	});

	onMount(async () => {
		if (page.url.searchParams.get('from') === 'sourcing' && typeof sessionStorage !== 'undefined') {
			try {
				const raw = sessionStorage.getItem('kazi_sourcing_product_draft');
				if (raw) {
					sessionStorage.removeItem('kazi_sourcing_product_draft');
					const parsed = JSON.parse(raw) as SourcingProductDraft;
					const imgs = Array.isArray(parsed.image_urls)
						? parsed.image_urls.map((u) => String(u || '').trim()).filter(Boolean)
						: [];
					const nameVal = (parsed.name || parsed.title || '').trim();
					sourcingDraft = {
						...(nameVal ? { name: nameVal } : {}),
						...(parsed.description ? { description: parsed.description } : {}),
						...(parsed.brand ? { brand: parsed.brand } : {}),
						...(imgs.length > 0 ? { image_url: imgs[0], image_urls: imgs } : {}),
						...(parsed.cost_price != null && Number.isFinite(Number(parsed.cost_price))
							? { cost_price: Number(parsed.cost_price) }
							: {}),
						...(parsed.price != null && Number.isFinite(Number(parsed.price))
							? { price: Number(parsed.price) }
							: {}),
						...(parsed.meta_title ? { meta_title: parsed.meta_title } : {}),
						...(parsed.meta_description ? { meta_description: parsed.meta_description } : {})
					};
				}
			} catch {
				// Ignore malformed draft
			}
		}

		const data = await fetchMenu();
		if (data) {
			categories = data.filter((c) => c.id !== UNCATEGORIZED_ID);
		} else {
			toast.error(t('ui_failed_to_load_categories'));
		}
		loading = false;
	});

	async function save(payload: Record<string, unknown>, tags?: ProductTagSelection) {
		saving = true;
		try {
			const res = await api.post<{ id?: string; data?: { id?: string } }>('/restaurants/my/products', payload);
			if (res.success) {
				const createdId = res.data?.id || (res as any)?.id;
				if (createdId && tags) {
					const calls: Promise<unknown>[] = [];
					if (tags.cuisineIds.length > 0) {
						calls.push(api.put(`/restaurants/my/products/${createdId}/cuisines`, { cuisine_ids: tags.cuisineIds }));
					}
					if (tags.categoryIds.length > 0) {
						calls.push(
							api.put(`/restaurants/my/products/${createdId}/categories`, {
								category_ids: tags.categoryIds,
								primary_id: tags.primaryCategoryId || tags.categoryIds[0]
							})
						);
					}
					if (calls.length > 0) await Promise.allSettled(calls);
				}
				toast.success(t('ui_new_item_added_to_menu'));
				await goto('/merchant/menu');
			} else {
				toast.error(res.error || (t('ui_could_not_save_item')));
			}
		} catch {
			toast.error(t('p4_server_error'));
		} finally {
			saving = false;
		}
	}
</script>

<div class="space-y-5">
	<div>
		<a
			href="/merchant/menu"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-foreground"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> {t('ui_back_to_menu')}
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight mt-2">{merchantStore.terminology.addItemLabel}</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-24 text-center bg-background rounded-2xl border border-border/80">
			<div class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">{t('loading')}</p>
		</div>
	{:else}
		<ProductForm
			{categories}
			{initial}
			submitLabel={t('ui_add_to_menu')}
			{saving}
			serviceSlugs={merchantStore.serviceSlugs}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu')}
		/>
	{/if}
</div>
