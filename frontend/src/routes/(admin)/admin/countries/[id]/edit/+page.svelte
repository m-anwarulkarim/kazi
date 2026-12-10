<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Globe2, Loader2 } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import CountryForm from '../../_components/CountryForm.svelte';
	import type { AdminCountryRow } from '../../_lib/types';

	const paramId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let row = $state<AdminCountryRow | null>(null);

	async function loadCountry() {
		loading = true;
		try {
			const res = await api.get<AdminCountryRow[]>('/admin/countries');
			if (res.success && Array.isArray(res.data)) {
				const target = paramId.trim().toLowerCase();
				row =
					res.data.find(
						(c) => c.id === paramId || c.code.toLowerCase() === target
					) ?? null;
			} else {
				toast.error('Failed to load country details');
			}
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Failed to load country');
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!row) return;
		saving = true;
		try {
			await api.put(`/admin/countries/${row.id}`, payload);
			toast.success('Country updated successfully');
			await country.init();
			await goto('/admin/countries');
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Could not update country');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		void loadCountry();
	});
</script>

<svelte:head>
	<title>Edit Country | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
	</div>
{:else if !row}
	<div
		class="mx-auto max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center space-y-4 mt-8"
	>
		<div
			class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
		>
			<Globe2 class="w-6 h-6" />
		</div>
		<div class="space-y-1">
			<h1 class="text-base font-black text-slate-900 dark:text-white">Country Not Found</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				The country you are trying to edit could not be found.
			</p>
		</div>
		<a href="/admin/countries">
			<Button variant="outline" class="rounded-xl text-xs font-bold">
				<ArrowLeft class="w-3.5 h-3.5 mr-1.5" />
				Back to Countries
			</Button>
		</a>
	</div>
{:else}
	<CountryForm mode="edit" initialCountry={row} {saving} onSave={handleUpdate} />
{/if}
