<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Loader2, AlertCircle } from 'lucide-svelte';
	import ServiceForm from '../../../_components/ServiceForm.svelte';
	import type { ServiceTreeNode, VerticalTreeNode } from '../../../_lib/constants';

	let loading = $state(true);
	let error = $state('');
	let verticals = $state<VerticalTreeNode[]>([]);
	let service = $state<ServiceTreeNode | null>(null);

	let initialCountryCode = $derived(page.url.searchParams.get('country') || '');
	let initialTab = $derived<'details' | 'config'>(
		page.url.searchParams.get('tab') === 'config' ? 'config' : 'details'
	);

	onMount(async () => {
		const id = page.params.id;
		try {
			if (!country.loaded) {
				await country.init();
			}
			const code =
				initialCountryCode ||
				(!country.isGlobalView ? country.code : '') ||
				country.countries[0]?.code ||
				'BD';
			const activeCountry = country.countries.find((c) => c.code === code) ?? country.countries[0];
			const headers: Record<string, string> = {};
			if (activeCountry?.id) headers['X-Country-ID'] = activeCountry.id;
			if (activeCountry?.code) headers['X-Country-Code'] = activeCountry.code;

			const [treeRes, svcRes] = await Promise.all([
				api.get<VerticalTreeNode[]>('/admin/verticals-tree', headers),
				api.get<ServiceTreeNode>(`/admin/vertical-services/${id}`, headers)
			]);
			if (treeRes.success && Array.isArray(treeRes.data)) {
				verticals = treeRes.data;
			}
			if (!svcRes.success || !svcRes.data) {
				throw new Error(svcRes.error || 'Service not found');
			}
			service = svcRes.data;
		} catch (err: any) {
			error = err?.message || 'Could not load service';
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{service ? `Edit ${service.name}` : 'Edit Service'} | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-5 h-5 animate-spin mr-2" />
		<span class="text-xs font-semibold">Loading service...</span>
	</div>
{:else if error || !service}
	<div class="max-w-lg mx-auto my-16 rounded-2xl border border-rose-200 dark:border-rose-800 bg-rose-50/70 dark:bg-rose-950/30 p-6 text-center space-y-3">
		<AlertCircle class="w-8 h-8 text-rose-500 mx-auto" />
		<p class="text-sm font-bold text-rose-700 dark:text-rose-300">{error || 'Service not found'}</p>
		<a
			href="/admin/verticals-tree"
			class="inline-flex items-center justify-center h-9 px-4 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200"
		>
			Back to Verticals &amp; Services
		</a>
	</div>
{:else}
	<ServiceForm
		mode="edit"
		{verticals}
		initial={service}
		initialCountryCode={initialCountryCode || (!country.isGlobalView ? country.code : country.countries[0]?.code || 'BD')}
		{initialTab}
	/>
{/if}
