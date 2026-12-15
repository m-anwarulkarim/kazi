<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import KycTemplateForm, { type KycTemplateDraft } from '../_components/KycTemplateForm.svelte';
	import { Loader2 } from 'lucide-svelte';

	let initial = $state<Partial<KycTemplateDraft> | null>(null);
	let ready = $state(false);

	onMount(async () => {
		const cloneId = page.url.searchParams.get('clone');
		if (cloneId) {
			try {
				const res = await api.get<any>(`/admin/kyc-templates/${cloneId}`);
				if (res.success && res.data) {
					const d = res.data;
					initial = {
						code: `${d.code}_copy`,
						name: `${d.name} (Copy)`,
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
						is_active: true
					};
				}
			} catch {
				// proceed with blank form
			}
		}
		ready = true;
	});
</script>

<svelte:head>
	<title>New KYC Template | KAZI SuperApp Admin</title>
</svelte:head>

{#if ready}
	<KycTemplateForm mode="create" {initial} />
{:else}
	<div class="flex items-center justify-center py-20">
		<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
	</div>
{/if}
