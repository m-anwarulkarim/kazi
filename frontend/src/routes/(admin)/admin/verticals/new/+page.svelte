<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import VerticalOfferForm from '../_components/VerticalOfferForm.svelte';

	const initialVertical = $derived(page.url.searchParams.get('vertical') || 'home');
	let saving = $state(false);

	async function handleCreate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.post('/admin/verticals/offers', payload);
			if (res.success) {
				toast.success('Service offer created successfully');
				await goto('/admin/verticals');
			} else {
				toast.error(res.error || res.message || 'Failed to create service offer');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to create service offer');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Service Offer | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	<VerticalOfferForm mode="create" {initialVertical} {saving} onSave={handleCreate} />
</div>
