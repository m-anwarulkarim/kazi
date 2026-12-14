<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Save, Tag, Upload, Loader2, X, Globe } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';

	let {
		mode,
		brandId = ''
	}: {
		mode: 'create' | 'edit';
		brandId?: string;
	} = $props();

	const VERTICAL_OPTIONS = [
		{ value: '', label: 'Global (All Verticals)' },
		{ value: 'food', label: 'Food & Dining' },
		{ value: 'grocery_mart', label: 'Grocery & Mart' },
		{ value: 'pharmacy', label: 'Pharmacy' },
		{ value: 'retail', label: 'Retail & Convenience' },
		{ value: 'fashion', label: 'Fashion' },
		{ value: 'electronics', label: 'Electronics' }
	];

	let loading = $state(false);
	let saving = $state(false);
	let uploadingLogo = $state(false);
	let logoInputEl = $state<HTMLInputElement | null>(null);

	let name = $state('');
	let verticalSlug = $state('');
	let logoUrl = $state('');
	let isActive = $state(true);

	onMount(async () => {
		if (mode === 'edit' && brandId) {
			loading = true;
			try {
				const res = await api.get<{
					id: string;
					name: string;
					vertical_slug: string;
					logo_url?: string | null;
					is_active: boolean;
				}>(`/admin/catalog/brands/${brandId}`);
				if (res.success && res.data) {
					name = res.data.name || '';
					verticalSlug = res.data.vertical_slug || '';
					logoUrl = res.data.logo_url || '';
					isActive = res.data.is_active ?? true;
				} else {
					toast.error(res.message || 'Brand not found');
					goto('/admin/catalog/brands');
				}
			} catch {
				toast.error('Failed to load brand');
				goto('/admin/catalog/brands');
			} finally {
				loading = false;
			}
		}
	});

	async function handleLogoUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingLogo = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=brands', fd);
			if (res.success && res.data?.url) {
				logoUrl = res.data.url;
				toast.success('Brand logo uploaded');
			} else {
				toast.error(res.message || 'Upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Upload failed');
		} finally {
			uploadingLogo = false;
			input.value = '';
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		const trimmed = name.trim();
		if (trimmed.length < 2) {
			toast.error('Brand name must be at least 2 characters');
			return;
		}
		saving = true;
		try {
			const payload = {
				name: trimmed,
				vertical_slug: verticalSlug,
				logo_url: logoUrl.trim(),
				is_active: isActive
			};
			const res =
				mode === 'edit' && brandId
					? await api.put(`/admin/catalog/brands/${brandId}`, payload)
					: await api.post('/admin/catalog/brands', payload);
			if (res.success) {
				toast.success(mode === 'edit' ? 'Brand updated' : 'Brand created');
				goto('/admin/catalog/brands');
			} else {
				toast.error(res.message || 'Failed to save brand');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to save brand');
		} finally {
			saving = false;
		}
	}
</script>

<div class="mx-auto max-w-3xl space-y-6 pb-16">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/catalog/brands"
				class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
			>
				<ArrowLeft class="h-3.5 w-3.5" />
				Back
			</a>
			<div>
				<h1 class="flex items-center gap-2 text-lg font-extrabold text-slate-900 dark:text-white">
					<Tag class="h-5 w-5 text-[#5B4DFF]" />
					{mode === 'edit' ? 'Edit Brand' : 'New Brand'}
				</h1>
				<p class="text-xs text-slate-500">
					Manage brand identity, target vertical, and catalog visibility.
				</p>
			</div>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20 text-slate-400">
			<Loader2 class="h-6 w-6 animate-spin text-[#5B4DFF]" />
		</div>
	{:else}
		<form onsubmit={handleSubmit} class="space-y-6">
			<Card class="rounded-2xl border-slate-200/90 dark:border-slate-800">
				<CardHeader class="pb-3">
					<CardTitle class="text-sm font-bold">Brand Details</CardTitle>
				</CardHeader>
				<CardContent class="space-y-4">
					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div>
							<label for="brand-name" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
								Brand Name *
							</label>
							<Input
								id="brand-name"
								bind:value={name}
								placeholder="e.g. Aarong, PRAN, Samsung"
								required
								maxlength={120}
							/>
						</div>

						<div>
							<label for="brand-vertical" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
								Target Vertical
							</label>
							<Select.Root
								type="single"
								value={verticalSlug || '__global__'}
								onValueChange={(v) => {
									verticalSlug = v === '__global__' ? '' : v;
								}}
							>
								<Select.Trigger
									id="brand-vertical"
									class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs font-semibold text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
								>
									{VERTICAL_OPTIONS.find((opt) => opt.value === verticalSlug)?.label || 'Global (All Verticals)'}
								</Select.Trigger>
								<Select.Content>
									{#each VERTICAL_OPTIONS as opt (opt.value || '__global__')}
										<Select.Item value={opt.value || '__global__'} label={opt.label}>
											{opt.label}
										</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
							<p class="mt-1 flex items-center gap-1 text-[11px] text-slate-400">
								<Globe class="h-3 w-3 shrink-0" />
								<span>Global brands appear across every store vertical.</span>
							</p>
						</div>
					</div>

					<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Brand Logo (optional)
						</span>
						<div class="flex flex-wrap items-center gap-4">
							<div class="relative flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800 shrink-0">
								{#if logoUrl.trim()}
									<img
										src={mediaUrl(logoUrl)}
										alt={name || 'Brand logo'}
										class="h-full w-full object-contain p-1"
									/>
									<button
										type="button"
										onclick={() => (logoUrl = '')}
										class="absolute right-1 top-1 flex h-5 w-5 items-center justify-center rounded-full bg-slate-900/75 text-white hover:bg-rose-600 cursor-pointer"
										aria-label="Remove logo"
									>
										<X class="h-3 w-3" />
									</button>
								{:else}
									<Tag class="h-6 w-6 text-slate-400" />
								{/if}
							</div>

							<div class="flex-1 min-w-[220px] space-y-2">
								<input
									bind:this={logoInputEl}
									type="file"
									accept="image/png,image/jpeg,image/webp,image/svg+xml"
									class="hidden"
									onchange={handleLogoUpload}
								/>
								<div class="flex flex-wrap items-center gap-2">
									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={uploadingLogo}
										onclick={() => logoInputEl?.click()}
										class="cursor-pointer"
									>
										{#if uploadingLogo}
											<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
											Uploading...
										{:else}
											<Upload class="mr-1.5 h-3.5 w-3.5" />
											Upload Logo
										{/if}
									</Button>
								</div>
								<Input
									bind:value={logoUrl}
									placeholder="Or paste logo image URL..."
									class="text-xs"
								/>
							</div>
						</div>
					</div>

					<div class="flex items-center justify-between rounded-xl border border-slate-100 bg-slate-50/70 px-3.5 py-3 dark:border-slate-800 dark:bg-slate-800/40">
						<div>
							<p class="text-xs font-bold text-slate-900 dark:text-white">Active in Catalog</p>
							<p class="text-[11px] text-slate-500">
								Active brands appear in Admin & Merchant product brand pickers.
							</p>
						</div>
						<Switch bind:checked={isActive} />
					</div>
				</CardContent>
			</Card>

			<div class="flex items-center justify-end gap-2">
				<a
					href="/admin/catalog/brands"
					class="inline-flex h-10 items-center rounded-xl border border-slate-200 bg-white px-4 text-xs font-bold text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
				>
					Cancel
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="h-10 rounded-xl bg-[#5B4DFF] px-5 text-xs font-bold text-white hover:bg-[#4838F5] cursor-pointer"
				>
					{#if saving}
						<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
						Saving...
					{:else}
						<Save class="mr-1.5 h-4 w-4" />
						{mode === 'edit' ? 'Save Changes' : 'Create Brand'}
					{/if}
				</Button>
			</div>
		</form>
	{/if}
</div>
