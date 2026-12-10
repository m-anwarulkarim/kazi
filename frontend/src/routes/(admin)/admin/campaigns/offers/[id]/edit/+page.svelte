<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AlertCircle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import ClaimableOfferForm, {
		type ClaimableOffer,
		type ClaimableOfferSubmitPayload,
		type VerticalOption
	} from '../../../_components/ClaimableOfferForm.svelte';

	const offerId = $derived(page.params.id ?? '');

	let offer = $state<ClaimableOffer | null>(null);
	let verticals = $state<VerticalOption[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	onMount(async () => {
		loading = true;
		try {
			const [offersRes, vertRes] = await Promise.all([
				api.get<ClaimableOffer[]>('/admin/claimable-offers'),
				api.get<VerticalOption[]>('/admin/verticals-tree').catch(() => null)
			]);
			offer = (offersRes.data ?? []).find((o) => o.id === offerId) ?? null;
			verticals = (vertRes?.data ?? []).map((v) => ({ id: v.id, slug: v.slug, name: v.name }));
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not load claimable offer.');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: ClaimableOfferSubmitPayload) {
		if (!offerId) return;
		saving = true;
		try {
			await api.put(`/admin/claimable-offers/${offerId}`, payload);
			toast.success('Claimable offer updated.');
			await goto('/admin/campaigns?view=offers');
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not update offer.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Edit Claimable Offer | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading claimable offer...</span>
	</div>
{:else if !offer}
	<div class="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center space-y-4">
		<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
			<AlertCircle class="h-6 w-6" />
		</div>
		<div>
			<h1 class="text-lg font-black text-slate-900">Claimable Offer Not Found</h1>
			<p class="mt-1 text-xs text-slate-500">
				The offer you are trying to edit may have been deleted or belongs to a different country.
			</p>
		</div>
		<a href="/admin/campaigns?view=offers">
			<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Claimable Offers</span>
			</Button>
		</a>
	</div>
{:else}
	<ClaimableOfferForm
		mode="edit"
		initial={offer}
		{verticals}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
