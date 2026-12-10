<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import CountryForm from '../_components/CountryForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			await api.post('/admin/countries', payload);
			toast.success('Country created successfully');
			await country.init();
			await goto('/admin/countries');
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Could not create country');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Add Country | KAZI Admin</title>
</svelte:head>

<CountryForm mode="create" {saving} onSave={handleCreate} />
