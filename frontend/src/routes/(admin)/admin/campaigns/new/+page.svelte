<script lang="ts">
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import CampaignForm, {
		type CampaignSubmitPayload
	} from '../_components/CampaignForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: CampaignSubmitPayload) {
		saving = true;
		try {
			const res = await api.post('/admin/campaigns', payload);
			if (res.success) {
				toast.success('Campaign created and synced to checkout.');
				await goto('/admin/campaigns');
			} else {
				toast.error(res.error || 'Failed to create campaign.');
			}
		} catch {
			toast.error('Server error while creating campaign.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Campaign | KAZI SuperApp Admin</title>
</svelte:head>

<CampaignForm mode="create" {saving} onsubmit={handleCreate} />
