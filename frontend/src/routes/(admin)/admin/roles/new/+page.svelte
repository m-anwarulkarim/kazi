<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import RoleForm from '../_components/RoleForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: {
		name: string;
		display_name: string;
		description: string;
		permissions: string[];
	}) {
		saving = true;
		try {
			const res = await api.post('/admin/roles', payload);
			if (res.success) {
				toast.success('Role created successfully');
				await goto('/admin/roles?tab=roles');
			} else {
				toast.error(res.error || res.message || 'Failed to create role');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to create role');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Role | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	<RoleForm mode="create" {saving} onSave={handleCreate} />
</div>
