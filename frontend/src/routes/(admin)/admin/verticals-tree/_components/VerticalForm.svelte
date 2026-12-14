<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import { ArrowLeft, Layers, Save, Loader2 } from 'lucide-svelte';
	import {
		ICON_CHOICES,
		STATUS_OPTIONS,
		slugify,
		type LifecycleStatus,
		type VerticalTreeNode
	} from '../_lib/constants';

	let {
		mode,
		initial = null,
		defaultSortOrder = 10
	}: {
		mode: 'create' | 'edit';
		initial?: VerticalTreeNode | null;
		defaultSortOrder?: number;
	} = $props();

	let name = $state(initial?.name ?? '');
	let nameBn = $state(initial?.name_bn ?? '');
	let slug = $state(initial?.slug ?? '');
	let icon = $state(initial?.icon || 'layers');
	let sortOrder = $state(initial?.sort_order ?? defaultSortOrder);
	let status = $state<LifecycleStatus>(
		initial?.status ?? (initial?.is_active === false ? 'inactive' : 'active')
	);
	let metaTitle = $state(initial?.meta_title ?? '');
	let metaDescription = $state(initial?.meta_description ?? '');
	let metaKeywords = $state<string[]>(Array.isArray(initial?.meta_keywords) ? [...initial.meta_keywords] : []);
	let saving = $state(false);

	$effect(() => {
		if (initial) {
			name = initial.name ?? '';
			nameBn = initial.name_bn ?? '';
			slug = initial.slug ?? '';
			icon = initial.icon || 'layers';
			sortOrder = initial.sort_order ?? defaultSortOrder;
			status = initial.status ?? (initial.is_active === false ? 'inactive' : 'active');
			metaTitle = initial.meta_title ?? '';
			metaDescription = initial.meta_description ?? '';
			metaKeywords = Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : [];
		}
	});

	let statusLabel = $derived(STATUS_OPTIONS.find((s) => s.value === status)?.label ?? 'Active');

	async function handleSubmit(e: Event) {
		e.preventDefault();
		const cleanName = name.trim();
		const cleanSlug = (slug.trim() || slugify(cleanName)).toLowerCase();
		if (!cleanName || !cleanSlug) {
			toast.error('Vertical name and slug are required');
			return;
		}
		saving = true;
		try {
			const payload = {
				name: cleanName,
				name_bn: nameBn.trim(),
				slug: cleanSlug,
				icon: icon.trim() || 'layers',
				sort_order: Number(sortOrder) || 0,
				status,
				is_active: status === 'active',
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords
			};
			if (mode === 'edit' && initial?.id) {
				const res = await api.put(`/admin/verticals/${initial.id}`, payload);
				if (!res.success) throw new Error(res.error || 'Failed to update vertical');
				toast.success('Vertical updated');
			} else {
				const res = await api.post('/admin/verticals', payload);
				if (!res.success) throw new Error(res.error || 'Failed to create vertical');
				toast.success('Vertical created');
			}
			await goto('/admin/verticals-tree');
		} catch (err: any) {
			toast.error(err?.message || 'Could not save vertical');
		} finally {
			saving = false;
		}
	}
</script>

<div class="max-w-3xl mx-auto space-y-6 pb-24">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/verticals-tree"
				class="inline-flex items-center justify-center w-9 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
				aria-label="Back to Verticals & Services"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<Layers class="w-5 h-5 text-[#5B4DFF]" />
					<span>{mode === 'edit' ? `Edit Vertical — ${initial?.name || ''}` : 'Add Root Vertical'}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					Configure root vertical identity, display order, lifecycle status, and search engine metadata.
				</p>
			</div>
		</div>
	</div>

	<form onsubmit={handleSubmit} class="space-y-5">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-5">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label for="v-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
							Vertical Name (EN) <span class="text-rose-500">*</span>
						</label>
						<Input
							id="v-name"
							bind:value={name}
							oninput={() => {
								if (mode === 'create') slug = slugify(name);
							}}
							placeholder="e.g. Pet Care"
							class="h-10 rounded-xl text-sm"
							required
						/>
					</div>

					<div class="space-y-1.5">
						<label for="v-name-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
							Vertical Name (Bengali)
						</label>
						<Input
							id="v-name-bn"
							bind:value={nameBn}
							placeholder="e.g. পেট কেয়ার"
							class="h-10 rounded-xl text-sm"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
					<div class="space-y-1.5">
						<label for="v-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
							Slug <span class="text-rose-500">*</span>
						</label>
						<Input
							id="v-slug"
							bind:value={slug}
							placeholder="e.g. pet_care"
							class="h-10 rounded-xl font-mono text-xs"
							required
						/>
					</div>

					<div class="space-y-1.5">
						<label for="v-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
							Sort Order
						</label>
						<Input
							id="v-sort"
							type="number"
							bind:value={sortOrder}
							class="h-10 rounded-xl text-sm"
						/>
					</div>

					<div class="space-y-1.5">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Status</span>
						<Select.Root
							type="single"
							value={status}
							onValueChange={(v) => {
								if (v) status = v as LifecycleStatus;
							}}
						>
							<Select.Trigger class="w-full h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold">
								{statusLabel}
							</Select.Trigger>
							<Select.Content class="rounded-xl">
								{#each STATUS_OPTIONS as opt (opt.value)}
									<Select.Item value={opt.value} label={opt.label}>{opt.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				</div>

				<!-- Icon Picker -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Icon</span>
					<div class="grid grid-cols-6 sm:grid-cols-9 gap-1.5 p-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40">
						{#each ICON_CHOICES as ic (ic.key)}
							{@const Ic = ic.icon}
							<button
								type="button"
								title={ic.label}
								onclick={() => (icon = ic.key)}
								class="flex flex-col items-center justify-center gap-1 rounded-lg p-2 text-[10px] font-semibold transition-colors cursor-pointer {icon === ic.key
									? 'bg-[#5B4DFF] text-white shadow-xs'
									: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700'}"
							>
								<Ic class="w-4 h-4" />
								<span class="truncate max-w-full">{ic.label}</span>
							</button>
						{/each}
					</div>
				</div>
			</CardContent>
		</Card>

		<!-- Universal SEO Metadata -->
		<SeoMetadataSection
			bind:slug
			bind:metaTitle
			bind:metaDescription
			bind:metaKeywords
			sourceName={name}
			showSlug={false}
			urlPrefix="https://kaziai.tech/vertical/"
		/>

		<!-- Action Footer -->
		<div class="flex items-center justify-end gap-2.5 pt-2">
			<a
				href="/admin/verticals-tree"
				class="inline-flex items-center justify-center h-10 px-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
			>
				Cancel
			</a>
			<Button
				type="submit"
				disabled={saving}
				class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			>
				{#if saving}
					<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
					<span>Saving...</span>
				{:else}
					<Save class="w-4 h-4 mr-1.5" />
					<span>{mode === 'edit' ? 'Update Vertical' : 'Create Vertical'}</span>
				{/if}
			</Button>
		</div>
	</form>
</div>
