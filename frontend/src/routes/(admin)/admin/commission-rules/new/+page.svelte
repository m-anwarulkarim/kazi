<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2 } from 'lucide-svelte';
	import CommissionRuleForm from '../_components/CommissionRuleForm.svelte';
	import type { RuleTargets } from '../types';

	let loading = $state(true);
	let saving = $state(false);
	let targets = $state<RuleTargets>({ zones: [], merchants: [], categories: [], products: [], product_categories: [] });

	async function loadTargets() {
		loading = true;
		try {
			const res = await api.get<RuleTargets>('/admin/commission-rules/targets');
			if (res.success && res.data) {
				targets = {
					zones: res.data.zones ?? [],
					merchants: res.data.merchants ?? [],
					categories: res.data.categories ?? [],
					products: res.data.products ?? [],
					product_categories: res.data.product_categories ?? []
				};
			}
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Failed to load rule targets');
		} finally {
			loading = false;
		}
	}

	async function handleCreate(payload: Record<string, unknown>) {
		saving = true;
		try {
			const res = await api.post('/admin/commission-rules', payload);
			if (res.success) {
				toast.success('Commission rule created successfully');
				await goto('/admin/commission-rules');
			} else {
				toast.error(res.error || res.message || 'Failed to create commission rule');
			}
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Failed to create commission rule');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		void loadTargets();
	});
</script>

<svelte:head>
	<title>Create Commission Rule | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
	</div>
{:else}
	<CommissionRuleForm mode="create" {targets} {saving} onSave={handleCreate} />
{/if}
