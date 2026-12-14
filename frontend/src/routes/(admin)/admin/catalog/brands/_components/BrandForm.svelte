<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Save,
		Tag,
		Upload,
		Loader2,
		X,
		Globe,
		Check,
		Clock,
		CheckCircle2,
		PauseCircle,
		Ban
	} from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';

	let {
		mode,
		brandId = ''
	}: {
		mode: 'create' | 'edit';
		brandId?: string;
	} = $props();

	const VERTICAL_OPTIONS = [
		{ value: 'food', label: 'Food & Dining' },
		{ value: 'grocery_mart', label: 'Grocery & Mart' },
		{ value: 'pharmacy', label: 'Pharmacy' },
		{ value: 'retail', label: 'Retail & Convenience' },
		{ value: 'fashion', label: 'Fashion' },
		{ value: 'electronics', label: 'Electronics' },
		{ value: 'beauty_cosmetics', label: 'Beauty & Cosmetics' },
		{ value: 'hardware_tools', label: 'Hardware & Tools' },
		{ value: 'flowers_gifts', label: 'Flowers & Gifts' },
		{ value: 'pet_supplies', label: 'Pet Supplies' },
		{ value: 'books_stationery', label: 'Books & Stationery' }
	];

	const STATUS_OPTIONS = [
		{
			value: 'pending',
			label: 'Pending Review',
			desc: 'Hidden until an Admin approves & activates',
			badgeClass: 'border-amber-300 bg-amber-50 text-amber-800',
			icon: Clock
		},
		{
			value: 'active',
			label: 'Active (Live)',
			desc: 'Visible in Admin & Merchant brand pickers',
			badgeClass: 'border-emerald-300 bg-emerald-50 text-emerald-800',
			icon: CheckCircle2
		},
		{
			value: 'inactive',
			label: 'Inactive',
			desc: 'Paused and hidden from new selections',
			badgeClass: 'border-slate-300 bg-slate-100 text-slate-700',
			icon: PauseCircle
		},
		{
			value: 'suspended',
			label: 'Suspended',
			desc: 'Blocked across catalog and storefront',
			badgeClass: 'border-rose-300 bg-rose-50 text-rose-800',
			icon: Ban
		}
	] as const;

	type BrandStatus = 'pending' | 'active' | 'inactive' | 'suspended';

	let loading = $state(false);
	let saving = $state(false);
	let uploadingLogo = $state(false);
	let logoInputEl = $state<HTMLInputElement | null>(null);

	let name = $state('');
	let slug = $state('');
	let verticalSlugs = $state<string[]>(['all']);
	let logoUrl = $state('');
	let status = $state<BrandStatus>(mode === 'create' ? 'pending' : 'active');
	let metaTitle = $state('');
	let metaDescription = $state('');
	let metaKeywords = $state<string[]>([]);

	let isAllVerticals = $derived(verticalSlugs.length === 0 || verticalSlugs.includes('all'));

	function toggleAllVerticals() {
		verticalSlugs = ['all'];
	}

	function toggleVertical(v: string) {
		if (verticalSlugs.includes('all')) {
			verticalSlugs = [v];
			return;
		}
		if (verticalSlugs.includes(v)) {
			const next = verticalSlugs.filter((item) => item !== v);
			verticalSlugs = next.length === 0 ? ['all'] : next;
		} else {
			verticalSlugs = [...verticalSlugs, v];
		}
	}

	onMount(async () => {
		if (mode === 'edit' && brandId) {
			loading = true;
			try {
				const res = await api.get<{
					id: string;
					name: string;
					slug?: string;
					vertical_slug?: string;
					vertical_slugs?: string[];
					logo_url?: string | null;
					status?: BrandStatus;
					is_active?: boolean;
					meta_title?: string | null;
					meta_description?: string | null;
					meta_keywords?: string[];
				}>(`/admin/catalog/brands/${brandId}`);
				if (res.success && res.data) {
					name = res.data.name || '';
					slug = res.data.slug || '';
					if (Array.isArray(res.data.vertical_slugs) && res.data.vertical_slugs.length > 0) {
						verticalSlugs = res.data.vertical_slugs;
					} else if (res.data.vertical_slug) {
						verticalSlugs = [res.data.vertical_slug];
					} else {
						verticalSlugs = ['all'];
					}
					logoUrl = res.data.logo_url || '';
					status =
						res.data.status ||
						(res.data.is_active === false ? 'inactive' : 'active');
					metaTitle = res.data.meta_title || '';
					metaDescription = res.data.meta_description || '';
					metaKeywords = Array.isArray(res.data.meta_keywords)
						? res.data.meta_keywords
						: [];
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
			const finalVerticals = verticalSlugs.length > 0 ? verticalSlugs : ['all'];
			const payload = {
				name: trimmed,
				slug: slug.trim() || undefined,
				vertical_slugs: finalVerticals,
				vertical_slug: finalVerticals.includes('all') ? '' : finalVerticals[0],
				logo_url: logoUrl.trim(),
				status,
				is_active: status === 'active',
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords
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
					Manage brand identity, multi-vertical targeting, approval status, and SEO.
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
				<CardContent class="space-y-5">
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

					<!-- Multi-Vertical Toggle Chips -->
					<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="flex items-center justify-between gap-2">
							<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
								Target Verticals
							</span>
							<span class="text-[11px] text-slate-400">
								{isAllVerticals
									? 'All Verticals (Global)'
									: `${verticalSlugs.length} vertical${verticalSlugs.length === 1 ? '' : 's'} selected`}
							</span>
						</div>
						<div class="flex flex-wrap gap-2">
							<button
								type="button"
								onclick={toggleAllVerticals}
								class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-semibold transition-all cursor-pointer {isAllVerticals
									? 'border-[#5B4DFF] bg-[#5B4DFF] text-white shadow-2xs'
									: 'border-slate-200 bg-white text-slate-600 hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'}"
							>
								<Globe class="h-3.5 w-3.5" />
								All Verticals
								{#if isAllVerticals}
									<Check class="h-3 w-3" />
								{/if}
							</button>

							{#each VERTICAL_OPTIONS as opt (opt.value)}
								{@const selected = !isAllVerticals && verticalSlugs.includes(opt.value)}
								<button
									type="button"
									onclick={() => toggleVertical(opt.value)}
									class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-semibold transition-all cursor-pointer {selected
										? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#5B4DFF]/20 dark:text-indigo-300'
										: 'border-slate-200 bg-slate-50/70 text-slate-600 hover:border-slate-300 hover:bg-white dark:border-slate-700 dark:bg-slate-800/60 dark:text-slate-300'}"
								>
									{#if selected}
										<Check class="h-3 w-3" />
									{/if}
									{opt.label}
								</button>
							{/each}
						</div>
						<p class="flex items-center gap-1 text-[11px] text-slate-400">
							<Globe class="h-3 w-3 shrink-0" />
							<span>Select one or more verticals, or choose "All Verticals" to make this brand global.</span>
						</p>
					</div>

					<!-- Brand Logo -->
					<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
								Brand Logo (optional)
							</span>
							<span class="text-[11px] font-medium text-indigo-600 dark:text-indigo-400">
								Recommended: 400 × 400 px (1:1), PNG / WebP / SVG
							</span>
						</div>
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

					<!-- Brand Lifecycle Status -->
					<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							Brand Status
						</span>
						<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
							{#each STATUS_OPTIONS as opt (opt.value)}
								{@const Icon = opt.icon}
								{@const isSelected = status === opt.value}
								<button
									type="button"
									onclick={() => (status = opt.value)}
									class="flex items-start gap-2.5 rounded-xl border p-3 text-left transition-all cursor-pointer {isSelected
										? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-1 ring-[#5B4DFF]'
										: 'border-slate-200 bg-white hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900'}"
								>
									<span class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border {opt.badgeClass}">
										<Icon class="h-3.5 w-3.5" />
									</span>
									<div class="min-w-0">
										<p class="text-xs font-bold text-slate-900 dark:text-white">{opt.label}</p>
										<p class="text-[11px] text-slate-500">{opt.desc}</p>
									</div>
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
				urlPrefix="https://kazi.com.bd/brands/"
			/>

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
