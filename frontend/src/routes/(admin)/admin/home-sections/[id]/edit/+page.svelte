<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2, ArrowLeft } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import type { HomeSection } from '$lib/components/home/home-types';
	import HomeSectionForm, {
		type HomeSectionBusinessType
	} from '../../_components/HomeSectionForm.svelte';

	let loading = $state(true);
	let saving = $state(false);
	let section = $state<HomeSection | null>(null);
	let businessTypes = $state<HomeSectionBusinessType[]>([]);

	const idParam = $derived(page.params.id ?? '');

	onMount(async () => {
		loading = true;
		try {
			const [sRes, bRes] = await Promise.all([
				api.get<HomeSection[]>('/home/admin/sections'),
				api.get<HomeSectionBusinessType[]>('/admin/business-types').catch(() => null)
			]);
			if (sRes.success && Array.isArray(sRes.data)) {
				section = sRes.data.find((x) => x.id === idParam || x.key === idParam) ?? null;
			}
			if (bRes && bRes.success && Array.isArray(bRes.data)) {
				businessTypes = bRes.data;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load homepage section');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!section) return;
		saving = true;
		try {
			const res = await api.put<HomeSection>(`/home/admin/sections/${section.id}`, payload);
			if (!res.success) {
				throw new Error(res.error || res.message || 'Could not update section');
			}
			toast.success('Homepage section updated');
			await goto('/admin/home-sections');
		} catch (e: any) {
			toast.error(e?.message || 'Could not update section');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Edit Homepage Section | Admin</title></svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="flex flex-col items-center justify-center py-24 text-slate-400">
			<Loader2 class="h-7 w-7 animate-spin text-[#5B4DFF]" />
			<p class="mt-3 text-xs font-semibold">Loading section...</p>
		</div>
	{:else if !section}
		<div class="mx-auto max-w-md space-y-4 rounded-2xl border border-dashed border-slate-200 bg-white p-10 text-center">
			<p class="text-sm font-bold text-slate-800">Homepage section not found</p>
			<p class="text-xs text-slate-500">The requested section may have been removed.</p>
			<a href="/admin/home-sections">
				<Button variant="outline" size="sm" class="gap-1.5 rounded-xl">
					<ArrowLeft class="h-4 w-4" />
					Back to Homepage Layout
				</Button>
			</a>
		</div>
	{:else}
		<HomeSectionForm
			mode="edit"
			initial={section}
			{businessTypes}
			{saving}
			onsubmit={handleUpdate}
		/>
	{/if}
</div>
