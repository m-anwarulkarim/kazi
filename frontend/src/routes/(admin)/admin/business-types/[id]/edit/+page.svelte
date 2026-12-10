<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2, ArrowLeft } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import BusinessTypeForm, {
		type AdminBusinessType
	} from '../../_components/BusinessTypeForm.svelte';

	let loading = $state(true);
	let saving = $state(false);
	let allTypes = $state<AdminBusinessType[]>([]);
	let item = $state<AdminBusinessType | null>(null);

	const idParam = $derived(page.params.id ?? '');

	onMount(async () => {
		loading = true;
		try {
			const res = await api.get<AdminBusinessType[]>('/admin/business-types');
			if (res.success && Array.isArray(res.data)) {
				allTypes = res.data;
				item = res.data.find((x) => x.id === idParam || x.slug === idParam) ?? null;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load business type');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!item) return;
		saving = true;
		try {
			const res = await api.put(`/admin/business-types/${item.id}`, payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to update business type');
			}
			toast.success('Business type updated');
			businessTypeRegistry.load(true);
			await goto('/admin/business-types');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update business type');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Edit Business Type | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 text-slate-400">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
			<p class="mt-3 text-xs font-semibold">Loading business type...</p>
		</div>
	{:else if !item}
		<div class="mx-auto max-w-md rounded-2xl border border-dashed border-slate-200 bg-white p-10 text-center space-y-4">
			<p class="text-sm font-bold text-slate-800">Business type not found</p>
			<p class="text-xs text-slate-500">The requested business type may have been deleted or moved.</p>
			<a href="/admin/business-types">
				<Button variant="outline" size="sm" class="rounded-xl gap-1.5">
					<ArrowLeft class="h-4 w-4" />
					Back to Business Types
				</Button>
			</a>
		</div>
	{:else}
		<BusinessTypeForm mode="edit" initial={item} {allTypes} {saving} onsubmit={handleUpdate} />
	{/if}
</div>
