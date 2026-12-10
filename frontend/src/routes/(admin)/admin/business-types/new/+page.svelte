<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import BusinessTypeForm, {
		type AdminBusinessType
	} from '../_components/BusinessTypeForm.svelte';

	let allTypes = $state<AdminBusinessType[]>([]);
	let saving = $state(false);

	onMount(async () => {
		try {
			const res = await api.get<AdminBusinessType[]>('/admin/business-types');
			if (res.success && Array.isArray(res.data)) {
				allTypes = res.data;
			}
		} catch {
			// non-blocking: parent dropdown will just be empty
		}
	});

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post('/admin/business-types', payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Failed to create business type');
			}
			toast.success('Business type created');
			businessTypeRegistry.load(true);
			await goto('/admin/business-types');
		} catch (e: any) {
			toast.error(e?.message || 'Failed to create business type');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>New Business Type | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	<BusinessTypeForm mode="create" {allTypes} {saving} onsubmit={handleCreate} />
</div>
