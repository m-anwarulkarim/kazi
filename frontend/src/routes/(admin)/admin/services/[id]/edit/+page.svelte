<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2, ArrowLeft } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import ServiceItemForm, { type ServiceItem } from '../../_components/ServiceItemForm.svelte';

	let loading = $state(true);
	let saving = $state(false);
	let allServices = $state<ServiceItem[]>([]);
	let item = $state<ServiceItem | null>(null);

	const idParam = $derived(page.params.id ?? '');

	onMount(async () => {
		loading = true;
		try {
			const res = await api.get<ServiceItem[]>('/admin/services');
			if (res.success && Array.isArray(res.data)) {
				allServices = res.data;
				item = res.data.find((x) => x.id === idParam || x.slug === idParam) ?? null;
			}
		} catch {
			toast.error('Failed to load service');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!item) return;
		saving = true;
		try {
			const res = await api.put(`/admin/services/${item.id}`, payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to update service');
			}
			toast.success('Service updated');
			await goto('/admin/services');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update service');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Edit Service | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 text-slate-400">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
			<p class="mt-3 text-xs font-semibold">Loading service...</p>
		</div>
	{:else if !item}
		<div class="mx-auto max-w-md space-y-4 rounded-2xl border border-dashed border-slate-200 bg-white p-10 text-center">
			<p class="text-sm font-bold text-slate-800">Service not found</p>
			<p class="text-xs text-slate-500">The requested service may have been deleted or moved.</p>
			<a href="/admin/services">
				<Button variant="outline" size="sm" class="gap-1.5 rounded-xl">
					<ArrowLeft class="h-4 w-4" />
					Back to Services
				</Button>
			</a>
		</div>
	{:else}
		<ServiceItemForm mode="edit" initial={item} {allServices} {saving} onsubmit={handleUpdate} />
	{/if}
</div>
