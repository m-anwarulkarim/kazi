<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import type { VerticalOffer } from '$lib/config/verticals-catalog';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Loader2, AlertTriangle, ArrowLeft } from 'lucide-svelte';
	import VerticalOfferForm from '../../_components/VerticalOfferForm.svelte';

	const offerId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let offer = $state<VerticalOffer | null>(null);
	let notFound = $state(false);

	async function loadOffer() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<any>('/admin/verticals/offers?include_meta=1&limit=500&offset=0');
			const items: VerticalOffer[] = Array.isArray(res.data)
				? res.data
				: Array.isArray(res.data?.items)
					? res.data.items
					: [];
			let found = items.find((item) => item.id === offerId) ?? null;

			if (!found && offerId) {
				const single = await api.get<VerticalOffer>(`/verticals/offers/${offerId}`).catch(() => null);
				if (single?.success && single.data) {
					found = single.data;
				}
			}

			if (found) {
				offer = found;
			} else {
				notFound = true;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load service offer');
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.put(`/admin/verticals/offers/${offerId}`, payload);
			if (res.success) {
				toast.success('Service offer updated successfully');
				await goto('/admin/verticals');
			} else {
				toast.error(res.error || res.message || 'Failed to update service offer');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update service offer');
		} finally {
			saving = false;
		}
	}

	onMount(loadOffer);
</script>

<svelte:head>
	<title>Edit Service Offer | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="mx-auto max-w-6xl py-24 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">Loading service offer...</p>
		</div>
	{:else if notFound || !offer}
		<div class="mx-auto max-w-lg py-16 text-center space-y-4">
			<div class="w-12 h-12 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center mx-auto">
				<AlertTriangle class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-lg font-black text-slate-900">Service Offer Not Found</h1>
				<p class="text-xs text-slate-500 mt-1">The requested service offer could not be found or has been removed.</p>
			</div>
			<a href="/admin/verticals">
				<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
					<ArrowLeft class="w-3.5 h-3.5" /> Back to Service Verticals
				</Button>
			</a>
		</div>
	{:else}
		<VerticalOfferForm mode="edit" initial={offer} {saving} onSave={handleUpdate} />
	{/if}
</div>
