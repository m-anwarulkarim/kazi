<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import ServiceItemForm, { type ServiceItem } from '../_components/ServiceItemForm.svelte';

	let allServices = $state<ServiceItem[]>([]);
	let saving = $state(false);

	onMount(async () => {
		try {
			const res = await api.get<ServiceItem[]>('/admin/services');
			if (res.success && Array.isArray(res.data)) {
				allServices = res.data;
			}
		} catch {
			// non-blocking
		}
	});

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post('/admin/services', payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to add service');
			}
			toast.success('Service created');
			await goto('/admin/services');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to add service');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Add Service | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	<ServiceItemForm mode="create" {allServices} {saving} onsubmit={handleCreate} />
</div>
