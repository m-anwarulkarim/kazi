<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import TutorialForm from '../_components/TutorialForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.post('/admin/tutorials', payload);
			if (res.success) {
				toast.success('Tutorial created successfully');
				await goto('/admin/tutorials');
			} else {
				toast.error(res.error || res.message || 'Failed to create tutorial');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to create tutorial');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Tutorial | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	<TutorialForm mode="create" {saving} onSave={handleCreate} />
</div>
