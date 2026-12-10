<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Loader2, AlertTriangle, ArrowLeft } from 'lucide-svelte';
	import RiderIncentiveForm, { type IncentiveRuleData } from '../../_components/RiderIncentiveForm.svelte';

	const ruleId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let rule = $state<IncentiveRuleData | null>(null);
	let notFound = $state(false);

	async function loadRule() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<{ rules: IncentiveRuleData[] }>('/admin/rider-incentives');
			const list = Array.isArray(res.data?.rules) ? res.data.rules : [];
			const found = list.find((r) => r.id === ruleId) ?? null;
			if (found) {
				rule = found;
			} else {
				notFound = true;
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load rider incentive');
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: Record<string, any>) {
		saving = true;
		try {
			const res = await api.put(`/admin/rider-incentives/${ruleId}`, payload);
			if (res.success) {
				toast.success('Rider incentive updated successfully');
				await goto('/admin/rider-incentives');
			} else {
				toast.error(res.error || res.message || 'Failed to update rider incentive');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to update rider incentive');
		} finally {
			saving = false;
		}
	}

	onMount(loadRule);
</script>

<svelte:head>
	<title>Edit Rider Incentive | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="mx-auto max-w-6xl py-24 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">Loading rider incentive...</p>
		</div>
	{:else if notFound || !rule}
		<div class="mx-auto max-w-lg py-16 text-center space-y-4">
			<div class="w-12 h-12 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center mx-auto">
				<AlertTriangle class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-lg font-black text-slate-900">Incentive Not Found</h1>
				<p class="text-xs text-slate-500 mt-1">The requested rider incentive rule could not be found.</p>
			</div>
			<a href="/admin/rider-incentives">
				<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
					<ArrowLeft class="w-3.5 h-3.5" /> Back to Rider Incentives
				</Button>
			</a>
		</div>
	{:else}
		<RiderIncentiveForm mode="edit" initial={rule} {saving} onSave={handleUpdate} />
	{/if}
</div>
