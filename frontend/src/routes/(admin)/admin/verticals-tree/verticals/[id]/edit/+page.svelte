<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { Loader2, AlertCircle } from 'lucide-svelte';
	import VerticalForm from '../../../_components/VerticalForm.svelte';
	import type { VerticalTreeNode } from '../../../_lib/constants';

	let loading = $state(true);
	let error = $state('');
	let vertical = $state<VerticalTreeNode | null>(null);

	onMount(async () => {
		const id = page.params.id;
		try {
			const res = await api.get<VerticalTreeNode>(`/admin/verticals/${id}`);
			if (!res.success || !res.data) {
				throw new Error(res.error || 'Vertical not found');
			}
			vertical = res.data;
		} catch (err: any) {
			error = err?.message || 'Could not load vertical';
		} finally {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{vertical ? `Edit ${vertical.name}` : 'Edit Vertical'} | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-5 h-5 animate-spin mr-2" />
		<span class="text-xs font-semibold">Loading vertical...</span>
	</div>
{:else if error || !vertical}
	<div class="max-w-lg mx-auto my-16 rounded-2xl border border-rose-200 dark:border-rose-800 bg-rose-50/70 dark:bg-rose-950/30 p-6 text-center space-y-3">
		<AlertCircle class="w-8 h-8 text-rose-500 mx-auto" />
		<p class="text-sm font-bold text-rose-700 dark:text-rose-300">{error || 'Vertical not found'}</p>
		<a
			href="/admin/verticals-tree"
			class="inline-flex items-center justify-center h-9 px-4 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200"
		>
			Back to Verticals &amp; Services
		</a>
	</div>
{:else}
	<VerticalForm mode="edit" initial={vertical} />
{/if}
