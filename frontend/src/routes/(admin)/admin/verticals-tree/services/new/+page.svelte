<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Loader2 } from 'lucide-svelte';
	import ServiceForm from '../../_components/ServiceForm.svelte';
	import type { VerticalTreeNode } from '../../_lib/constants';

	let loading = $state(true);
	let verticals = $state<VerticalTreeNode[]>([]);

	let initialVerticalId = $derived(page.url.searchParams.get('vertical') || '');
	let initialCountryCode = $derived(page.url.searchParams.get('country') || '');

	onMount(async () => {
		try {
			if (!country.loaded) {
				await country.init();
			}
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree');
			if (res.success && Array.isArray(res.data)) {
				verticals = res.data;
			}
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>Add New Service | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-5 h-5 animate-spin mr-2" />
		<span class="text-xs font-semibold">Loading verticals...</span>
	</div>
{:else}
	<ServiceForm
		mode="create"
		{verticals}
		{initialVerticalId}
		{initialCountryCode}
	/>
{/if}
