<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { verticalsTree } from '$lib/stores/verticals-tree.svelte';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Save, Loader2, ShieldCheck, Globe, Layers } from 'lucide-svelte';

	export interface KycTemplateDraft {
		id?: string;
		code: string;
		name: string;
		description: string;
		country_id: string;
		vertical: string;
		is_required: boolean;
		requires_file: boolean;
		requires_number: boolean;
		number_label: string;
		requires_issue_date: boolean;
		requires_expiry_date: boolean;
		sort_order: number;
		is_active: boolean;
	}

	interface Props {
		mode: 'create' | 'edit';
		templateId?: string;
		initial?: Partial<KycTemplateDraft> | null;
	}

	let { mode, templateId = '', initial = null }: Props = $props();

	let countries = $state<Array<{ id: string; code: string; name: string }>>([]);
	let saving = $state(false);

	let code = $state(initial?.code ?? '');
	let name = $state(initial?.name ?? '');
	let description = $state(initial?.description ?? '');
	let countryId = $state(initial?.country_id || 'global');
	let vertical = $state(initial?.vertical || 'all');
	let isRequired = $state(initial?.is_required ?? true);
	let requiresFile = $state(initial?.requires_file ?? true);
	let requiresNumber = $state(initial?.requires_number ?? false);
	let numberLabel = $state(initial?.number_label || 'License / Registration Number');
	let requiresIssueDate = $state(initial?.requires_issue_date ?? false);
	let requiresExpiryDate = $state(initial?.requires_expiry_date ?? false);
	let sortOrder = $state(String(initial?.sort_order ?? 100));
	let isActive = $state(initial?.is_active ?? true);

	const verticalOptions = $derived.by(() => {
		const base = [{ value: 'all', label: 'All Verticals (Global)' }];
		const seen = new Set<string>(['all']);
		for (const v of verticalsTree.items) {
			const slug = (v.slug || '').toLowerCase().trim();
			if (slug && !seen.has(slug)) {
				seen.add(slug);
				base.push({ value: slug, label: v.name || slug });
			}
		}
		for (const fallback of [
			{ value: 'food', label: 'Food & Restaurants' },
			{ value: 'grocery', label: 'Grocery & Convenience' },
			{ value: 'pharmacy', label: 'Pharmacy & Healthcare' },
			{ value: 'retail', label: 'Retail & Shopping' }
		]) {
			if (!seen.has(fallback.value)) {
				seen.add(fallback.value);
				base.push(fallback);
			}
		}
		return base;
	});

	onMount(async () => {
		void verticalsTree.load();
		try {
			const res = await api.get<Array<{ id: string; code: string; name: string }>>('/countries');
			if (res.success && Array.isArray(res.data)) {
				countries = res.data;
			}
		} catch {
			// non-blocking
		}
	});

	function slugifyCode(raw: string): string {
		return raw
			.toLowerCase()
			.trim()
			.replace(/[^a-z0-9]+/g, '_')
			.replace(/^_+|_+$/g, '')
			.slice(0, 64);
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		const cleanName = name.trim();
		const cleanCode = slugifyCode(code || cleanName);
		if (cleanName.length < 2) {
			toast.error('Template name is required');
			return;
		}
		if (cleanCode.length < 2) {
			toast.error('Document code must be at least 2 characters');
			return;
		}
		code = cleanCode;
		saving = true;
		try {
			const payload = {
				code: cleanCode,
				name: cleanName,
				description: description.trim(),
				country_id: countryId === 'global' ? null : countryId,
				vertical: vertical || 'all',
				is_required: isRequired,
				requires_file: requiresFile,
				requires_number: requiresNumber,
				number_label: numberLabel.trim() || 'License / Registration Number',
				requires_issue_date: requiresIssueDate,
				requires_expiry_date: requiresExpiryDate,
				sort_order: Math.max(1, parseInt(sortOrder, 10) || 100),
				is_active: isActive
			};
			const res =
				mode === 'edit' && templateId
					? await api.put(`/admin/kyc-templates/${templateId}`, payload)
					: await api.post('/admin/kyc-templates', payload);
			if (!res.success) {
				toast.error(res.error || res.message || 'Failed to save KYC template');
				return;
			}
			toast.success(mode === 'edit' ? 'KYC template updated' : 'KYC template created');
			await goto('/admin/kyc/templates');
		} catch (err: any) {
			toast.error(err?.message || 'Failed to save KYC template');
		} finally {
			saving = false;
		}
	}
</script>

<form onsubmit={handleSubmit} class="max-w-4xl mx-auto space-y-6 pb-12">
	<div class="flex items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/kyc/templates"
				class="inline-flex items-center justify-center w-9 h-9 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:border-[#5B4DFF] hover:text-[#5B4DFF] transition"
				aria-label="Back to KYC Templates"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white flex items-center gap-2">
					<ShieldCheck class="w-5 h-5 text-[#5B4DFF]" />
					{mode === 'edit' ? 'Edit KYC Document Template' : 'New KYC Document Template'}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Define reusable country &amp; vertical compliance documents for merchant onboarding and store settings.
				</p>
			</div>
		</div>
		<Button type="submit" disabled={saving} class="bg-[#5B4DFF] hover:bg-[#4b3de8] text-white">
			{#if saving}
				<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
				Saving...
			{:else}
				<Save class="w-4 h-4 mr-1.5" />
				{mode === 'edit' ? 'Save Changes' : 'Create Template'}
			{/if}
		</Button>
	</div>

	<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
		<h2 class="text-sm font-black text-slate-900 dark:text-white">Template Identity &amp; Scope</h2>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div class="space-y-1.5">
				<label for="kyc-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Document Name *</label>
				<input
					id="kyc-name"
					type="text"
					required
					bind:value={name}
					onblur={() => { if (!code.trim() && name.trim()) code = slugifyCode(name); }}
					placeholder="e.g. FSA Food Hygiene Certificate"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				/>
			</div>
			<div class="space-y-1.5">
				<label for="kyc-code" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Document Code (snake_case) *</label>
				<input
					id="kyc-code"
					type="text"
					required
					bind:value={code}
					placeholder="e.g. uk_food_hygiene"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				/>
			</div>

			<div class="space-y-1.5">
				<span class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
					<Globe class="w-3.5 h-3.5 text-[#5B4DFF]" />
					Target Country
				</span>
				<Select.Root type="single" bind:value={countryId}>
					<Select.Trigger class="w-full h-10 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-sm">
						{#if countryId === 'global'}
							Global (All Countries)
						{:else}
							{countries.find((c) => c.id === countryId)?.name ?? 'Select Country'}
						{/if}
					</Select.Trigger>
					<Select.Content class="max-h-72 overflow-y-auto">
						<Select.Item value="global" label="Global (All Countries)">Global (All Countries)</Select.Item>
						{#each countries as c (c.id)}
							<Select.Item value={c.id} label={`${c.name} (${c.code})`}>{c.name} ({c.code})</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>

			<div class="space-y-1.5">
				<span class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
					<Layers class="w-3.5 h-3.5 text-[#5B4DFF]" />
					Target Vertical
				</span>
				<Select.Root type="single" bind:value={vertical}>
					<Select.Trigger class="w-full h-10 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-sm">
						{verticalOptions.find((v) => v.value === vertical)?.label ?? vertical}
					</Select.Trigger>
					<Select.Content class="max-h-72 overflow-y-auto">
						{#each verticalOptions as v (v.value)}
							<Select.Item value={v.value} label={v.label}>{v.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>

			<div class="sm:col-span-2 space-y-1.5">
				<label for="kyc-desc" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Merchant Guidance / Description</label>
				<textarea
					id="kyc-desc"
					rows={2}
					bind:value={description}
					placeholder="Explain what the merchant should upload or enter..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				></textarea>
			</div>
		</div>
	</section>

	<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4">
		<h2 class="text-sm font-black text-slate-900 dark:text-white">Validation &amp; Field Requirements</h2>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Mandatory Document</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">Blocks onboarding submission until completed</div>
				</div>
				<Switch bind:checked={isRequired} />
			</div>
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Requires File Upload</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">JPG, PNG or PDF scan/photo</div>
				</div>
				<Switch bind:checked={requiresFile} />
			</div>
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Requires License / ID Number</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">Shows registration number text field</div>
				</div>
				<Switch bind:checked={requiresNumber} />
			</div>
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Requires Issue Date</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">Shows certificate issue date picker</div>
				</div>
				<Switch bind:checked={requiresIssueDate} />
			</div>
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Requires Expiry Date</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">Tracks renewal &amp; expiry dates</div>
				</div>
				<Switch bind:checked={requiresExpiryDate} />
			</div>
			<div class="flex items-center justify-between p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">Template Active</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400">Inactive templates are hidden from forms</div>
				</div>
				<Switch bind:checked={isActive} />
			</div>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2">
			{#if requiresNumber}
				<div class="space-y-1.5">
					<label for="kyc-num-label" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Number Input Label</label>
					<input
						id="kyc-num-label"
						type="text"
						bind:value={numberLabel}
						placeholder="e.g. GPhC Premises Registration Number"
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>
			{/if}
			<div class="space-y-1.5">
				<label for="kyc-sort" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Display Sort Order</label>
				<input
					id="kyc-sort"
					type="text"
					inputmode="numeric"
					bind:value={sortOrder}
					placeholder="100"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				/>
			</div>
		</div>
	</section>
</form>
