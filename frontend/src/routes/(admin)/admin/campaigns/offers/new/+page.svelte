<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import ClaimableOfferForm, {
		type ClaimableOfferSubmitPayload,
		type VerticalOption
	} from '../../_components/ClaimableOfferForm.svelte';

	let verticals = $state<VerticalOption[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	onMount(async () => {
		loading = true;
		try {
			const res = await api.get<VerticalOption[]>('/admin/verticals-tree');
			verticals = (res.data ?? []).map((v) => ({ id: v.id, slug: v.slug, name: v.name }));
		} catch {
			verticals = [];
		} finally {
			loading = false;
		}
	});

	async function handleCreate(payload: ClaimableOfferSubmitPayload) {
		saving = true;
		try {
			await api.post('/admin/claimable-offers', payload);
			toast.success('Claimable offer created.');
			await goto('/admin/campaigns?view=offers');
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not create offer.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Claimable Offer | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading offer form...</span>
	</div>
{:else}
	<ClaimableOfferForm mode="create" {verticals} {saving} onsubmit={handleCreate} />
{/if}
