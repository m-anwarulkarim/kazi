<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { verticalsTree } from '$lib/stores/verticals-tree.svelte';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Plus,
		Pencil,
		Copy,
		Trash2,
		ArrowLeft,
		Loader2,
		Globe,
		Layers,
		FileText
	} from 'lucide-svelte';

	interface KycTemplateRow {
		id: string;
		code: string;
		name: string;
		description?: string;
		country_id?: string | null;
		country_code?: string;
		country_name?: string;
		vertical: string;
		is_required: boolean;
		requires_file: boolean;
		requires_number: boolean;
		requires_issue_date: boolean;
		requires_expiry_date: boolean;
		sort_order: number;
		is_active: boolean;
	}

	let rows = $state<KycTemplateRow[]>([]);
	let countries = $state<Array<{ id: string; code: string; name: string }>>([]);
	let loading = $state(true);
	let deletingId = $state<string | null>(null);
	let countryFilter = $state('all');
	let verticalFilter = $state('all_filter');

	const verticalOptions = $derived.by(() => {
		const opts = [
			{ value: 'all_filter', label: 'Every Vertical' },
			{ value: 'all', label: 'All Verticals (Global Scope)' }
		];
		const seen = new Set<string>(['all_filter', 'all']);
		for (const v of verticalsTree.items) {
			const slug = (v.slug || '').toLowerCase().trim();
			if (slug && !seen.has(slug)) {
				seen.add(slug);
				opts.push({ value: slug, label: v.name || slug });
			}
		}
		for (const f of [
			{ value: 'food', label: 'Food & Restaurants' },
			{ value: 'grocery', label: 'Grocery & Convenience' },
			{ value: 'pharmacy', label: 'Pharmacy & Healthcare' },
			{ value: 'retail', label: 'Retail & Shopping' }
		]) {
			if (!seen.has(f.value)) {
				seen.add(f.value);
				opts.push(f);
			}
		}
		return opts;
	});

	async function loadTemplates() {
		loading = true;
		try {
			const params = new URLSearchParams({ include_inactive: 'true' });
			if (countryFilter !== 'all') params.set('country_id', countryFilter);
			if (verticalFilter !== 'all_filter') params.set('vertical', verticalFilter);
			const res = await api.get<KycTemplateRow[]>(`/admin/kyc-templates?${params.toString()}`);
			rows = res.success && Array.isArray(res.data) ? res.data : [];
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load KYC templates');
		} finally {
			loading = false;
		}
	}

	async function handleDelete(row: KycTemplateRow) {
		if (!confirm(`Delete KYC template "${row.name}" (${row.code})?`)) return;
		deletingId = row.id;
		try {
			const res = await api.delete(`/admin/kyc-templates/${row.id}`);
			if (!res.success) {
				toast.error(res.error || 'Failed to delete template');
				return;
			}
			rows = rows.filter((r) => r.id !== row.id);
			toast.success(`Deleted "${row.name}"`);
		} catch (err: any) {
			toast.error(err?.message || 'Failed to delete template');
		} finally {
			deletingId = null;
		}
	}

	onMount(async () => {
		void verticalsTree.load();
		try {
			const cRes = await api.get<Array<{ id: string; code: string; name: string }>>('/countries');
			if (cRes.success && Array.isArray(cRes.data)) countries = cRes.data;
		} catch {
			// ignore
		}
		await loadTemplates();
	});
</script>

<svelte:head>
	<title>KYC Document Templates | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/kyc"
				class="inline-flex items-center justify-center w-9 h-9 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:border-[#5B4DFF] hover:text-[#5B4DFF] transition"
				aria-label="Back to KYC Queue"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white flex items-center gap-2">
					<ShieldCheck class="w-5 h-5 text-[#5B4DFF]" />
					KYC &amp; Compliance Document Templates
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Configure dynamic country &amp; vertical document rules for merchant onboarding and store settings.
				</p>
			</div>
		</div>
		<Button href="/admin/kyc/templates/new" class="bg-[#5B4DFF] hover:bg-[#4b3de8] text-white">
			<Plus class="w-4 h-4 mr-1.5" />
			New Document Template
		</Button>
	</div>

	<div class="flex flex-wrap items-center gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4">
		<div class="w-full sm:w-60 space-y-1">
			<span class="flex items-center gap-1 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase">
				<Globe class="w-3 h-3" /> Country Scope
			</span>
			<Select.Root
				type="single"
				value={countryFilter}
				onValueChange={(v) => { countryFilter = v; void loadTemplates(); }}
			>
				<Select.Trigger class="w-full h-9 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs">
					{#if countryFilter === 'all'}
						All Countries + Global
					{:else if countryFilter === 'global'}
						Global Only
					{:else}
						{countries.find((c) => c.id === countryFilter)?.name ?? countryFilter}
					{/if}
				</Select.Trigger>
				<Select.Content class="max-h-72 overflow-y-auto">
					<Select.Item value="all" label="All Countries + Global">All Countries + Global</Select.Item>
					<Select.Item value="global" label="Global Only">Global Only</Select.Item>
					{#each countries as c (c.id)}
						<Select.Item value={c.id} label={`${c.name} (${c.code})`}>{c.name} ({c.code})</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		</div>

		<div class="w-full sm:w-60 space-y-1">
			<span class="flex items-center gap-1 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase">
				<Layers class="w-3 h-3" /> Vertical Scope
			</span>
			<Select.Root
				type="single"
				value={verticalFilter}
				onValueChange={(v) => { verticalFilter = v; void loadTemplates(); }}
			>
				<Select.Trigger class="w-full h-9 rounded-xl bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-xs">
					{verticalOptions.find((v) => v.value === verticalFilter)?.label ?? verticalFilter}
				</Select.Trigger>
				<Select.Content class="max-h-72 overflow-y-auto">
					{#each verticalOptions as v (v.value)}
						<Select.Item value={v.value} label={v.label}>{v.label}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-16 text-slate-400">
			<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
		</div>
	{:else if rows.length === 0}
		<div class="rounded-2xl border border-dashed border-slate-200 dark:border-slate-800 p-12 text-center space-y-2">
			<FileText class="w-8 h-8 mx-auto text-slate-300 dark:text-slate-600" />
			<p class="text-sm font-bold text-slate-700 dark:text-slate-300">No KYC templates match this filter</p>
			<Button href="/admin/kyc/templates/new" variant="outline" size="sm">
				<Plus class="w-3.5 h-3.5 mr-1" /> Create First Template
			</Button>
		</div>
	{:else}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-x-auto">
			<table class="w-full text-left border-collapse">
				<thead>
					<tr class="border-b border-slate-100 dark:border-slate-800 text-[11px] font-bold uppercase text-slate-500 dark:text-slate-400">
						<th class="px-4 py-3">Document</th>
						<th class="px-4 py-3">Country</th>
						<th class="px-4 py-3">Vertical</th>
						<th class="px-4 py-3">Fields</th>
						<th class="px-4 py-3">Rule</th>
						<th class="px-4 py-3 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-xs">
					{#each rows as row (row.id)}
						<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
							<td class="px-4 py-3">
								<div class="font-bold text-slate-900 dark:text-white">{row.name}</div>
								<div class="text-[11px] font-mono text-slate-400">{row.code}</div>
							</td>
							<td class="px-4 py-3">
								{#if row.country_code}
									<Badge variant="outline" class="text-[10px] font-bold">{row.country_code} · {row.country_name}</Badge>
								{:else}
									<Badge class="text-[10px] bg-violet-50 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300 border border-violet-200 dark:border-violet-500/30">Global</Badge>
								{/if}
							</td>
							<td class="px-4 py-3 capitalize font-medium text-slate-700 dark:text-slate-300">
								{row.vertical === 'all' ? 'All Verticals' : row.vertical}
							</td>
							<td class="px-4 py-3">
								<div class="flex flex-wrap gap-1">
									{#if row.requires_file}<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px]">File</span>{/if}
									{#if row.requires_number}<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px]">Number</span>{/if}
									{#if row.requires_issue_date}<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px]">Issue Date</span>{/if}
									{#if row.requires_expiry_date}<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[10px]">Expiry</span>{/if}
								</div>
							</td>
							<td class="px-4 py-3">
								<div class="flex items-center gap-1.5">
									<Badge class="text-[10px] {row.is_required ? 'bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30' : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}">
										{row.is_required ? 'Mandatory' : 'Optional'}
									</Badge>
									{#if !row.is_active}
										<Badge variant="outline" class="text-[10px] text-rose-500 border-rose-300">Inactive</Badge>
									{/if}
								</div>
							</td>
							<td class="px-4 py-3 text-right">
								<div class="inline-flex items-center gap-1">
									<a
										href={`/admin/kyc/templates/${row.id}/edit`}
										class="p-1.5 rounded-lg text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-[#5B4DFF]"
										title="Edit"
									>
										<Pencil class="w-3.5 h-3.5" />
									</a>
									<a
										href={`/admin/kyc/templates/new?clone=${row.id}`}
										class="p-1.5 rounded-lg text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-emerald-600"
										title="Duplicate for another Country / Vertical"
									>
										<Copy class="w-3.5 h-3.5" />
									</a>
									<button
										type="button"
										disabled={deletingId === row.id}
										onclick={() => handleDelete(row)}
										class="p-1.5 rounded-lg text-slate-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 hover:text-rose-600 cursor-pointer disabled:opacity-40"
										title="Delete"
									>
										<Trash2 class="w-3.5 h-3.5" />
									</button>
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>
