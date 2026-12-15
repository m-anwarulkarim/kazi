<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import KycTemplateForm, { type KycTemplateDraft } from '../../_components/KycTemplateForm.svelte';
	import { Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	let initial = $state<Partial<KycTemplateDraft> | null>(null);
	let ready = $state(false);
	const templateId = $derived(page.params.id ?? '');

	onMount(async () => {
		try {
			const res = await api.get<any>(`/admin/kyc-templates/${templateId}`);
			if (res.success && res.data) {
				const d = res.data;
				initial = {
					id: d.id,
					code: d.code || '',
					name: d.name || '',
					description: d.description || '',
					country_id: d.country_id || 'global',
					vertical: d.vertical || 'all',
					is_required: Boolean(d.is_required),
					requires_file: Boolean(d.requires_file),
					requires_number: Boolean(d.requires_number),
					number_label: d.number_label || '',
					requires_issue_date: Boolean(d.requires_issue_date),
					requires_expiry_date: Boolean(d.requires_expiry_date),
					sort_order: Number(d.sort_order ?? 100),
					is_active: d.is_active !== false
				};
			} else {
				toast.error('KYC template not found');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load KYC template');
		} finally {
			ready = true;
		}
	});
</script>

<svelte:head>
	<title>Edit KYC Template | KAZI SuperApp Admin</title>
</svelte:head>

{#if ready && initial}
	<KycTemplateForm mode="edit" {templateId} {initial} />
{:else if ready}
	<div class="p-8 text-center text-sm text-slate-500">
		KYC template not found. <a href="/admin/kyc/templates" class="text-[#5B4DFF] underline">Back to templates</a>
	</div>
{:else}
	<div class="flex items-center justify-center py-20">
		<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
	</div>
{/if}
