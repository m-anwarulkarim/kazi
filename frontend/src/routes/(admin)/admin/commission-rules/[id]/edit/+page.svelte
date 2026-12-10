<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, BadgeDollarSign, Loader2 } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import CommissionRuleForm from '../../_components/CommissionRuleForm.svelte';
	import type { CommissionRule, RuleTargets } from '../../types';

	const ruleId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let rule = $state<CommissionRule | null>(null);
	let targets = $state<RuleTargets>({ zones: [], merchants: [], categories: [], products: [], product_categories: [] });

	async function loadRuleData() {
		loading = true;
		try {
			const [rulesRes, targetsRes] = await Promise.all([
				api.get<CommissionRule[]>('/admin/commission-rules'),
				api.get<RuleTargets>('/admin/commission-rules/targets').catch(() => ({
					success: false,
					message: '',
					data: undefined
				}))
			]);

			if (rulesRes.success && Array.isArray(rulesRes.data)) {
				rule = rulesRes.data.find((r) => r.id === ruleId) ?? null;
			} else {
				toast.error(rulesRes.error || rulesRes.message || 'Failed to load commission rule');
			}

			if (targetsRes.success && targetsRes.data) {
				targets = {
					zones: targetsRes.data.zones ?? [],
					merchants: targetsRes.data.merchants ?? [],
					categories: targetsRes.data.categories ?? [],
					products: targetsRes.data.products ?? [],
					product_categories: targetsRes.data.product_categories ?? []
				};
			}
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Failed to load commission rule');
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: Record<string, unknown>) {
		if (!ruleId) return;
		saving = true;
		try {
			const res = await api.put(`/admin/commission-rules/${ruleId}`, payload);
			if (res.success) {
				toast.success('Commission rule updated successfully');
				await goto('/admin/commission-rules');
			} else {
				toast.error(res.error || res.message || 'Failed to update commission rule');
			}
		} catch (err: unknown) {
			toast.error(err instanceof Error ? err.message : 'Failed to update commission rule');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		void loadRuleData();
	});
</script>

<svelte:head>
	<title>Edit Commission Rule | KAZI Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400">
		<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
	</div>
{:else if !rule}
	<div
		class="mx-auto max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center space-y-4 mt-8"
	>
		<div
			class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
		>
			<BadgeDollarSign class="w-6 h-6" />
		</div>
		<div class="space-y-1">
			<h1 class="text-base font-black text-slate-900 dark:text-white">
				Commission Rule Not Found
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				The commission rule you are trying to edit could not be found or may have been deleted.
			</p>
		</div>
		<a href="/admin/commission-rules">
			<Button variant="outline" class="rounded-xl text-xs font-bold">
				<ArrowLeft class="w-3.5 h-3.5 mr-1.5" />
				Back to Commission Rules
			</Button>
		</a>
	</div>
{:else}
	<CommissionRuleForm mode="edit" initialRule={rule} {targets} {saving} onSave={handleUpdate} />
{/if}
