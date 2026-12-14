<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import VerticalForm from '../../_components/VerticalForm.svelte';
	import type { VerticalTreeNode } from '../../_lib/constants';

	let defaultSortOrder = $state(10);

	onMount(async () => {
		try {
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree');
			if (res.success && Array.isArray(res.data)) {
				defaultSortOrder = (res.data.length + 1) * 10;
			}
		} catch {
			// keep default
		}
	});
</script>

<svelte:head>
	<title>Add Root Vertical | KAZI SuperApp Admin</title>
</svelte:head>

<VerticalForm mode="create" {defaultSortOrder} />
