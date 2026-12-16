<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import AdminReelForm, { type AdminReelPayload } from '../_components/AdminReelForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: AdminReelPayload) {
		saving = true;
		try {
			const res = await api.post('/admin/reels', payload);
			if (res.success) {
				toast.success('Reel published successfully.');
				await goto('/admin/reels');
			} else {
				toast.error(res.error || res.message || 'Failed to create reel');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to create reel'));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Reel | KAZI Admin</title>
</svelte:head>

<AdminReelForm mode="create" {saving} onsubmit={handleCreate} />
