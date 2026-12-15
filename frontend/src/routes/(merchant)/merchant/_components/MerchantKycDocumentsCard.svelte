<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import DynamicKycForm, { type KycDocRecord } from '$lib/components/shared/DynamicKycForm.svelte';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, Loader2 } from 'lucide-svelte';

	let loading = $state(true);
	let saving = $state(false);
	let countryId = $state<string | null>(null);
	let verticals = $state<string[]>([]);
	let docs = $state<Record<string, KycDocRecord>>({});

	onMount(async () => {
		loading = true;
		try {
			const res = await api.get<{
				country_id?: string | null;
				templates?: Array<{ vertical?: string }>;
				documents?: Array<any>;
			}>('/restaurants/my/kyc-documents');
			if (res.success && res.data) {
				countryId = res.data.country_id ?? null;
				const vSet = new Set<string>();
				for (const t of res.data.templates || []) {
					if (t.vertical && t.vertical !== 'all') vSet.add(t.vertical);
				}
				verticals = Array.from(vSet);
				const map: Record<string, KycDocRecord> = {};
				for (const d of res.data.documents || []) {
					map[d.doc_code] = {
						template_id: d.template_id ?? null,
						doc_code: d.doc_code,
						file_url: d.file_url || '',
						document_number: d.document_number || '',
						issued_at: d.issued_at ? String(d.issued_at).slice(0, 10) : '',
						expires_at: d.expires_at ? String(d.expires_at).slice(0, 10) : '',
						status: d.status || 'pending',
						rejection_reason: d.rejection_reason || ''
					};
				}
				docs = map;
			}
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	});

	async function handleSaveAll(list: KycDocRecord[]) {
		saving = true;
		try {
			const res = await api.put('/restaurants/my/kyc-documents', { documents: list });
			if (res.success) {
				toast.success('Compliance & KYC documents saved for verification');
			} else {
				toast.error(res.error || 'Failed to save KYC documents');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to save KYC documents');
		} finally {
			saving = false;
		}
	}
</script>

<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
	<div class="flex items-center gap-2.5 border-b border-slate-100 dark:border-slate-800 pb-3">
		<div class="w-9 h-9 rounded-xl bg-violet-500/10 text-[#5B4DFF] flex items-center justify-center">
			<ShieldCheck class="w-4 h-4" />
		</div>
		<div>
			<h3 class="text-sm font-black text-slate-900 dark:text-white">
				Compliance &amp; KYC Licenses
			</h3>
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				Keep your country &amp; vertical business licenses up to date.
			</p>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center gap-2 py-4 text-xs text-slate-400">
			<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
			Loading store compliance documents...
		</div>
	{:else}
		<DynamicKycForm
			{countryId}
			{verticals}
			bind:documents={docs}
			showSaveButton
			{saving}
			onSaveAll={handleSaveAll}
		/>
	{/if}
</section>
