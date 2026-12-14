<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, ApiError, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { t } from '$lib/i18n';
	import { ArrowLeft, Loader2, Trash2 } from 'lucide-svelte';
	import ReelForm, {
		type ReelFormPayload,
		type ReelInitialData
	} from '../../_components/ReelForm.svelte';

	const reelId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let notFound = $state(false);
	let initial = $state<ReelInitialData | null>(null);

	async function loadReel() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<{ reels: any[] }>('/merchants/my/reels');
			const list = res.success && Array.isArray(res.data?.reels) ? res.data.reels : [];
			const reel = list.find((r) => String(r.id) === String(reelId));
			if (reel) {
				initial = {
					title: reel.title ?? '',
					caption: reel.caption ?? '',
					video_url: reel.video_url ?? '',
					thumbnail_url: reel.thumbnail_url ?? '',
					product_ids: Array.isArray(reel.product_ids) ? reel.product_ids : [],
					is_story: Boolean(reel.is_story),
					status: reel.status ?? 'published',
					tags: Array.isArray(reel.tags) ? reel.tags : []
				};
			} else {
				notFound = true;
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load reel.'));
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: ReelFormPayload) {
		if (!reelId) return;
		if (!payload.title || !payload.video_url) {
			toast.error(t('md_title_url_required'));
			return;
		}
		saving = true;
		try {
			const body = {
				title: payload.title,
				caption: payload.caption,
				video_url: payload.video_url,
				thumbnail_url: payload.thumbnail_url,
				product_ids: payload.product_ids,
				is_story: payload.is_story,
				status: payload.status,
				tags: payload.tags
			};

			let updatedDirectly = false;
			try {
				const putRes = await api.put(`/merchants/my/reels/${reelId}`, body);
				if (putRes.success) {
					updatedDirectly = true;
				}
			} catch (err) {
				if (!(err instanceof ApiError && (err.status === 404 || err.status === 405))) {
					throw err;
				}
			}

			if (!updatedDirectly) {
				// Backend currently supports POST /merchants/my/reels + DELETE /merchants/my/reels/{id}.
				// Create the updated reel first so data is never lost, then remove the replaced reel.
				const createRes = await api.post('/merchants/my/reels', body);
				if (!createRes.success) {
					toast.error(createRes.error || createRes.message || 'Could not update reel.');
					return;
				}
				await api.delete(`/merchants/my/reels/${reelId}`);
			}

			toast.success('Reel updated successfully.');
			await goto('/merchant/reels');
		} catch (err) {
			toast.error(formatApiError(err, 'Could not update reel.'));
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!reelId) return;
		if (!confirm('Are you sure you want to delete this reel?')) return;
		deleting = true;
		try {
			const res = await api.delete(`/merchants/my/reels/${reelId}`);
			if (res.success) {
				toast.success('Reel deleted.');
				await goto('/merchant/reels');
			} else {
				toast.error(res.error || res.message || 'Could not delete reel.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not delete reel.'));
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		loadReel();
	});
</script>

<svelte:head>
	<title>Edit Reel - Kazi Merchant</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24">
		<Loader2 class="h-8 w-8 animate-spin text-primary" />
	</div>
{:else if notFound || !initial}
	<div class="mx-auto max-w-lg rounded-2xl border border-border bg-background p-10 text-center space-y-4">
		<h1 class="text-lg font-black text-foreground">Reel Not Found</h1>
		<p class="text-sm text-muted-foreground">
			This reel may have been deleted or expired.
		</p>
		<a href="/merchant/reels">
			<Button variant="outline" class="rounded-xl text-xs font-bold">
				<ArrowLeft class="mr-1.5 h-3.5 w-3.5" />
				Back to Reels
			</Button>
		</a>
	</div>
{:else}
	<ReelForm mode="edit" {initial} {saving} onsubmit={handleUpdate}>
		{#snippet headerActions()}
			<Button
				type="button"
				variant="outline"
				disabled={deleting || saving}
				onclick={handleDelete}
				class="h-10 cursor-pointer rounded-xl border-rose-200 bg-background px-4 text-xs font-bold text-rose-600 hover:bg-rose-50 hover:text-rose-700"
			>
				{#if deleting}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{:else}
					<Trash2 class="mr-1.5 h-4 w-4" />
				{/if}
				Delete
			</Button>
		{/snippet}
	</ReelForm>
{/if}
