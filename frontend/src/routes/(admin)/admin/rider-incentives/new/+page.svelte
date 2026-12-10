<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import RiderIncentiveForm from '../_components/RiderIncentiveForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.post('/admin/rider-incentives', payload);
			if (res.success) {
				toast.success('Rider incentive created successfully');
				await goto('/admin/rider-incentives');
			} else {
				toast.error(res.error || res.message || 'Failed to create rider incentive');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to create rider incentive');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Rider Incentive | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	<RiderIncentiveForm mode="create" {saving} onSave={handleCreate} />
</div>
