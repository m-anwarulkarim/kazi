<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Loader2, AlertTriangle, ArrowLeft } from 'lucide-svelte';
	import TutorialForm, { type TutorialData } from '../../_components/TutorialForm.svelte';

	const tutorialId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let tutorial = $state<TutorialData | null>(null);
	let notFound = $state(false);

	async function loadTutorial() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<{ tutorials: TutorialData[] }>('/admin/tutorials');
			const list = Array.isArray(res.data?.tutorials) ? res.data.tutorials : [];
			const found = list.find((item) => item.id === tutorialId) ?? null;
			if (found) {
				tutorial = found;
			} else {
				notFound = true;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load tutorial');
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.put(`/admin/tutorials/${tutorialId}`, payload);
			if (res.success) {
				toast.success('Tutorial updated successfully');
				await goto('/admin/tutorials');
			} else {
				toast.error(res.error || res.message || 'Failed to update tutorial');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update tutorial');
		} finally {
			saving = false;
		}
	}

	onMount(loadTutorial);
</script>

<svelte:head>
	<title>Edit Tutorial | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="mx-auto max-w-6xl py-24 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">Loading tutorial...</p>
		</div>
	{:else if notFound || !tutorial}
		<div class="mx-auto max-w-lg py-16 text-center space-y-4">
			<div class="w-12 h-12 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center mx-auto">
				<AlertTriangle class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-lg font-black text-slate-900">Tutorial Not Found</h1>
				<p class="text-xs text-slate-500 mt-1">The requested video tutorial could not be found.</p>
			</div>
			<a href="/admin/tutorials">
				<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
					<ArrowLeft class="w-3.5 h-3.5" /> Back to Video Tutorials
				</Button>
			</a>
		</div>
	{:else}
		<TutorialForm mode="edit" initial={tutorial} {saving} onSave={handleUpdate} />
	{/if}
</div>
