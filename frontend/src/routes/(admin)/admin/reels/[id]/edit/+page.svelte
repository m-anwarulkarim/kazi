<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import AdminReelForm, { type AdminReelPayload } from '../../_components/AdminReelForm.svelte';

	const reelId = $derived(page.params.id ?? '');
	let loading = $state(true);
	let saving = $state(false);
	let initial = $state<Partial<AdminReelPayload> | null>(null);

	onMount(async () => {
		try {
			const res = await api.get<any>(`/admin/reels/${reelId}`);
			if (res.success && res.data) {
				const r = res.data;
				initial = {
					merchant_id: r.merchant_id ?? '',
					title: r.title ?? '',
					caption: r.caption ?? '',
					video_url: r.video_url ?? '',
					thumbnail_url: r.thumbnail_url ?? '',
					product_ids: Array.isArray(r.product_ids) ? r.product_ids : [],
					tags: Array.isArray(r.tags) ? r.tags : [],
					is_story: Boolean(r.is_story),
					visibility: r.visibility ?? 'public_and_store',
					main_feed_approved: Boolean(r.main_feed_approved),
					is_promoted: Boolean(r.is_promoted),
					pin_order: Number(r.pin_order ?? 0),
					status: r.status ?? 'published'
				};
			} else {
				toast.error('Reel not found');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load reel'));
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: AdminReelPayload) {
		saving = true;
		try {
			const res = await api.put(`/admin/reels/${reelId}`, payload);
			if (res.success) {
				toast.success('Reel updated.');
				await goto('/admin/reels');
			} else {
				toast.error(res.error || res.message || 'Failed to update reel');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to update reel'));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Edit Reel | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="mx-auto max-w-4xl py-16 text-center text-xs text-slate-400">Loading reel...</div>
{:else if initial}
	<AdminReelForm mode="edit" {initial} {saving} onsubmit={handleUpdate} />
{:else}
	<div class="mx-auto max-w-md rounded-2xl border border-slate-200 bg-white p-8 text-center">
		<p class="text-sm font-bold text-slate-800">Reel not found</p>
		<a href="/admin/reels" class="mt-3 inline-block text-xs font-bold text-[#5B4DFF] hover:underline">← Back to Reels Hub</a>
	</div>
{/if}
