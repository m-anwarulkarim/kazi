<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { t } from '$lib/i18n';
	import ReelForm, { type ReelFormPayload } from '../_components/ReelForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: ReelFormPayload) {
		if (!payload.title || !payload.video_url) {
			toast.error(t('md_title_url_required'));
			return;
		}
		saving = true;
		try {
			const res = await api.post('/restaurants/my/reels', {
				title: payload.title,
				caption: payload.caption,
				video_url: payload.video_url,
				thumbnail_url: payload.thumbnail_url,
				product_ids: payload.product_ids,
				is_story: payload.is_story,
				visibility: payload.visibility,
				promotion_requested: payload.promotion_requested,
				status: payload.status,
				tags: payload.tags
			});
			if (res.success) {
				toast.success('Shoppable reel published.');
				await goto('/merchant/reels');
			} else {
				toast.error(res.error || res.message || 'Could not publish reel.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not publish reel.'));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Reel - Kazi Merchant</title>
</svelte:head>

<ReelForm mode="create" {saving} onsubmit={handleCreate} />
