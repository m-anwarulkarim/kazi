<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import type { HomeSection } from '$lib/components/home/home-types';
	import HomeSectionForm, {
		type HomeSectionBusinessType
	} from '../_components/HomeSectionForm.svelte';

	let businessTypes = $state<HomeSectionBusinessType[]>([]);
	let defaultSortOrder = $state(10);
	let saving = $state(false);

	onMount(async () => {
		try {
			const [sRes, bRes] = await Promise.all([
				api.get<HomeSection[]>('/home/admin/sections').catch(() => null),
				api.get<HomeSectionBusinessType[]>('/admin/business-types').catch(() => null)
			]);
			if (sRes && sRes.success && Array.isArray(sRes.data) && sRes.data.length > 0) {
				defaultSortOrder = (sRes.data.at(-1)?.sort_order ?? 0) + 10;
			}
			if (bRes && bRes.success && Array.isArray(bRes.data)) {
				businessTypes = bRes.data;
			}
		} catch {
			// non-blocking
		}
	});

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post<HomeSection>('/home/admin/sections', payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Could not create section');
			}
			toast.success('Homepage section created');
			await goto('/admin/home-sections');
		} catch (e: any) {
			toast.error(e?.message || 'Could not create section');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Add Homepage Section | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	<HomeSectionForm
		mode="create"
		{businessTypes}
		{defaultSortOrder}
		{saving}
		onsubmit={handleCreate}
	/>
</div>
