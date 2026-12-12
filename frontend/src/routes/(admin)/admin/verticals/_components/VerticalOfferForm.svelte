<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { fieldErrorClass, scrollToFirstError, type FieldErrors } from '$lib/utils/form-errors';
	import { VERTICALS_CATALOG, VERTICAL_SLUGS, type VerticalOffer } from '$lib/config/verticals-catalog';
	import { getCountryOptions } from '../_lib/constants';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		Upload,
		Loader2,
		X,
		Image as ImageIcon,
		MapPin,
		Settings2,
		Tag
	} from 'lucide-svelte';

	let {
		mode = 'create',
		initial = null,
		initialVertical = 'home',
		saving = false,
		onSave
	}: {
		mode?: 'create' | 'edit';
		initial?: VerticalOffer | null;
		initialVertical?: string;
		saving?: boolean;
		onSave: (payload: Record<string, any>) => Promise<void> | void;
	} = $props();

	let vertical = $state('home');
	let fieldErrors = $state<FieldErrors>({});
	let category = $state('ac_repair');
	let title = $state('');
	let description = $state('');
	let providerName = $state('');
	let priceBdt = $state(500);
	let durationLabel = $state('60 min');
	let badge = $state('');
	let imageUrl = $state('');
	let totalCapacity = $state<number | null>(null);
	let isFeatured = $state(false);
	let isActive = $state(true);
	let sortOrder = $state(0);

	// Location & country metadata
	let metaLocation = $state('');
	let metaCountry = $state('ALL');

	// Vertical-specific structured metadata
	let metaVenue = $state('');
	let metaFromStation = $state('');
	let metaToStation = $state('');
	let metaRows = $state(5);
	let metaCols = $state(6);
	let metaVipRows = $state('A');
	let metaVipPriceBdt = $state(0);
	let metaBmdcNo = $state('');
	let metaWarrantyDays = $state(7);
	let metaGoalBdt = $state(50000);
	let metaAllowCustomAmount = $state(true);

	let uploadingImg = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);

	let currentCfg = $derived(VERTICALS_CATALOG[vertical] || VERTICALS_CATALOG['home']);
	let countryOptions = $derived(getCountryOptions());

	$effect(() => {
		if (initial) {
			vertical = initial.vertical || 'home';
			const cfg = VERTICALS_CATALOG[vertical] || VERTICALS_CATALOG['home'];
			category = initial.category || cfg.categories[0]?.key || 'general';
			title = initial.title || '';
			description = initial.description || '';
			providerName = initial.provider_name || '';
			priceBdt = initial.price_bdt ?? 0;
			durationLabel = initial.duration_label || '';
			badge = initial.badge || '';
			imageUrl = initial.image_url || '';
			totalCapacity = initial.total_capacity ?? null;
			isFeatured = !!initial.is_featured;
			isActive = initial.is_active !== false;
			sortOrder = initial.sort_order || 0;

			const m = initial.metadata || {};
			metaLocation = m.location || '';
			metaCountry = m.country || 'ALL';
			metaVenue = m.venue || '';
			metaFromStation = m.from_station || '';
			metaToStation = m.to_station || '';
			metaRows = Number(m.rows || 5);
			metaCols = Number(m.cols || 6);
			metaVipRows = Array.isArray(m.vip_rows) ? m.vip_rows.join(',') : 'A';
			metaVipPriceBdt = Number(m.vip_price_bdt || 0);
			metaBmdcNo = m.bmdc_no || '';
			metaWarrantyDays = Number(m.warranty_days || 7);
			metaGoalBdt = Number(m.goal_bdt || 50000);
			metaAllowCustomAmount = m.allow_custom_amount !== false;
		} else {
			const v = VERTICALS_CATALOG[initialVertical] ? initialVertical : 'home';
			vertical = v;
			category = VERTICALS_CATALOG[v].categories[0]?.key || 'general';
			priceBdt = v === 'charity' ? 0 : 500;
			durationLabel = v === 'events' || v === 'transport' ? '7:30 PM' : '60 min';
			totalCapacity = v === 'events' || v === 'transport' ? 30 : null;
			metaCols = v === 'transport' ? 4 : 6;
		}
	});

	function onVerticalChange() {
		const cats = VERTICALS_CATALOG[vertical]?.categories || [];
		if (cats.length > 0 && !cats.some((c) => c.key === category)) {
			category = cats[0].key;
		}
		if ((vertical === 'events' || vertical === 'transport') && !totalCapacity) {
			totalCapacity = metaRows * metaCols;
		}
	}

	async function handleUploadImage(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingImg = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=verticals', fd);
			if (res.success && res.data?.url) {
				imageUrl = res.data.url;
				toast.success('Cover image uploaded successfully');
			} else {
				toast.error(res.error || 'Image upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Image upload failed');
		} finally {
			uploadingImg = false;
			input.value = '';
		}
	}

	async function handleSubmit() {
		if (!title.trim()) {
			toast.error('Offer title is required');
			return;
		}
		if (!providerName.trim()) {
			toast.error('Provider / Doctor / Venue name is required');
			return;
		}
		const errs: FieldErrors = {};
		if (!title.trim()) errs.title = 'Offer title is required.';
		if (!providerName.trim()) errs.provider_name = 'Provider, doctor, or venue name is required.';
		if (Number(priceBdt) < 0) errs.price_bdt = 'Price cannot be negative.';
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['title', 'provider_name', 'price_bdt']);
			return;
		}

		const metadata: Record<string, any> = { ...(initial?.metadata || {}) };
		if (metaLocation.trim()) {
			metadata.location = metaLocation.trim();
		} else {
			delete metadata.location;
		}
		if (metaCountry && metaCountry !== 'ALL') {
			metadata.country = metaCountry;
		} else {
			delete metadata.country;
		}

		if (vertical === 'events' || vertical === 'transport') {
			metadata.rows = Math.max(1, Math.min(12, Number(metaRows || 5)));
			metadata.cols = Math.max(2, Math.min(10, Number(metaCols || 6)));
			metadata.vip_rows = metaVipRows
				.split(',')
				.map((s) => s.trim().toUpperCase())
				.filter(Boolean);
			metadata.vip_price_bdt = Math.max(0, Number(metaVipPriceBdt || 0));
			if (vertical === 'events' && metaVenue.trim()) metadata.venue = metaVenue.trim();
			if (vertical === 'transport') {
				if (metaFromStation.trim()) metadata.from_station = metaFromStation.trim();
				if (metaToStation.trim()) metadata.to_station = metaToStation.trim();
			}
		} else if (vertical === 'telehealth') {
			if (metaBmdcNo.trim()) metadata.bmdc_no = metaBmdcNo.trim();
		} else if (vertical === 'home' || vertical === 'beauty' || vertical === 'laundry') {
			metadata.warranty_days = Math.max(0, Number(metaWarrantyDays || 0));
		} else if (vertical === 'charity') {
			metadata.goal_bdt = Math.max(0, Number(metaGoalBdt || 0));
			metadata.allow_custom_amount = metaAllowCustomAmount;
		}

		await onSave({
			vertical,
			category,
			title: title.trim(),
			description: description.trim(),
			provider_name: providerName.trim(),
			price_bdt: Math.max(0, Number(priceBdt || 0)),
			duration_label: durationLabel.trim(),
			badge: badge.trim(),
			image_url: imageUrl.trim(),
			total_capacity: totalCapacity ? Number(totalCapacity) : null,
			is_featured: isFeatured,
			is_active: isActive,
			sort_order: Number(sortOrder || 0),
			metadata
		});
	}

	const inputCls =
		'w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none';
	const smallInputCls =
		'w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5';
</script>

<EntityFormLayout
	title={mode === 'edit' ? `Edit Service Offer: ${initial?.title || ''}` : 'Create Service Offer'}
	subtitle="Published offers appear immediately across customer on-demand service vertical catalogs."
	backHref="/admin/verticals"
	backLabel="Back to Service Verticals"
	submitLabel={mode === 'edit' ? 'Update Offer' : 'Create Offer'}
	{saving}
	formId="vertical-offer-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Core Offer Information -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Sparkles class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Core Details</h2>
					<p class="text-xs text-slate-500">Vertical category, title, provider, and customer-facing description.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="of-vert" class={labelCls}>
						Service Vertical <span class="text-rose-500">*</span>
					</label>
					<select id="of-vert" bind:value={vertical} onchange={onVerticalChange} class="{inputCls} font-semibold">
						{#each VERTICAL_SLUGS as slug (slug)}
							<option value={slug}>{VERTICALS_CATALOG[slug].title}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="of-cat" class={labelCls}>
						Category <span class="text-rose-500">*</span>
					</label>
					<select id="of-cat" bind:value={category} class="{inputCls} font-semibold">
						{#each currentCfg.categories as c (c.key)}
							<option value={c.key}>{c.en}</option>
						{/each}
					</select>
				</div>
			</div>

			<div data-field="title">
				<label for="of-title" class={labelCls}>
					Title <span class="text-rose-500">*</span>
				</label>
				<input
					id="of-title"
					type="text"
					required
					bind:value={title}
					oninput={() => (fieldErrors = { ...fieldErrors, title: '' })}
					placeholder="e.g. AC Master Cleaning"
					class="{inputCls} {fieldErrorClass(Boolean(fieldErrors.title))}"
				/>
				{#if fieldErrors.title}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.title}</p>
				{/if}
			</div>

			<div data-field="provider_name">
				<label for="of-prov" class={labelCls}>
					Provider / Doctor / Venue <span class="text-rose-500">*</span>
				</label>
				<input
					id="of-prov"
					type="text"
					required
					bind:value={providerName}
					oninput={() => (fieldErrors = { ...fieldErrors, provider_name: '' })}
					placeholder="e.g. CoolCare Services / Dr. Smith"
					class="{inputCls} {fieldErrorClass(Boolean(fieldErrors.provider_name))}"
				/>
				{#if fieldErrors.provider_name}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.provider_name}</p>
				{/if}
			</div>

			<div>
				<label for="of-desc" class={labelCls}>Description</label>
				<textarea
					id="of-desc"
					rows="3"
					bind:value={description}
					placeholder="Describe what is included, requirements, or special terms for customers..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</div>

		<!-- Pricing, Duration & Location -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0">
					<Tag class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Pricing, Duration & Location</h2>
					<p class="text-xs text-slate-500">Base pricing, slot capacity, duration label, badge, and service geography.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div data-field="price_bdt">
					<label for="of-price" class={labelCls}>
						Price <span class="text-rose-500">*</span>
					</label>
					<input
						id="of-price"
						type="number"
						min="0"
						step="0.01"
						inputmode="decimal"
						required
						bind:value={priceBdt}
						oninput={() => (fieldErrors = { ...fieldErrors, price_bdt: '' })}
						class="{inputCls} font-mono font-bold {fieldErrorClass(Boolean(fieldErrors.price_bdt))}"
					/>
					{#if fieldErrors.price_bdt}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.price_bdt}</p>
					{/if}
				</div>

				<div>
					<label for="of-cap" class={labelCls}>Capacity / Slots</label>
					<input
						id="of-cap"
						type="number"
						min="0"
						bind:value={totalCapacity}
						placeholder="Optional"
						class={inputCls}
					/>
				</div>

				<div>
					<label for="of-dur" class={labelCls}>Duration / Slot</label>
					<input
						id="of-dur"
						type="text"
						bind:value={durationLabel}
						placeholder="e.g. 60 min / 7:30 PM"
						class={inputCls}
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div>
					<label for="of-badge" class={labelCls}>Badge</label>
					<input
						id="of-badge"
						type="text"
						bind:value={badge}
						placeholder="e.g. Popular / Verified"
						class={inputCls}
					/>
				</div>

				<div>
					<label for="of-location" class={labelCls}>Location / City</label>
					<div class="relative">
						<MapPin class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						<input
							id="of-location"
							type="text"
							bind:value={metaLocation}
							placeholder="e.g. City, Neighborhood"
							class="{inputCls} pl-8"
						/>
					</div>
				</div>

				<div>
					<label for="of-country" class={labelCls}>Country</label>
					<select id="of-country" bind:value={metaCountry} class="{inputCls} font-semibold">
						{#each countryOptions as co (co.value)}
							<option value={co.value}>{co.label}</option>
						{/each}
					</select>
				</div>
			</div>
		</div>

		<!-- Dynamic Vertical Configuration -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 flex items-center justify-center shrink-0">
					<Settings2 class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Vertical-Specific Configuration</h2>
					<p class="text-xs text-slate-500">Additional fields tailored for {currentCfg.title}.</p>
				</div>
			</div>

			{#if vertical === 'events' || vertical === 'transport'}
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
					<div>
						<label for="m-rows" class={labelCls}>Seat Rows</label>
						<input id="m-rows" type="number" min="1" max="12" bind:value={metaRows} class={smallInputCls} />
					</div>
					<div>
						<label for="m-cols" class={labelCls}>Seat Columns</label>
						<input id="m-cols" type="number" min="2" max="10" bind:value={metaCols} class={smallInputCls} />
					</div>
					<div>
						<label for="m-vipr" class={labelCls}>VIP Rows (e.g. A,B)</label>
						<input id="m-vipr" bind:value={metaVipRows} class="{smallInputCls} uppercase" />
					</div>
					<div>
						<label for="m-vipp" class={labelCls}>VIP Price</label>
						<input id="m-vipp" type="number" min="0" step="0.01" inputmode="decimal" bind:value={metaVipPriceBdt} class={smallInputCls} />
					</div>
				</div>
				{#if vertical === 'events'}
					<div>
						<label for="m-ven" class={labelCls}>Venue / Hall Location</label>
						<input id="m-ven" bind:value={metaVenue} placeholder="e.g. Grand Hall, City Center" class={smallInputCls} />
					</div>
				{:else}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div>
							<label for="m-from" class={labelCls}>From Station</label>
							<input id="m-from" bind:value={metaFromStation} placeholder="e.g. Central Station" class={smallInputCls} />
						</div>
						<div>
							<label for="m-to" class={labelCls}>To Station</label>
							<input id="m-to" bind:value={metaToStation} placeholder="e.g. Airport Terminal" class={smallInputCls} />
						</div>
					</div>
				{/if}
			{:else if vertical === 'telehealth'}
				<div>
					<label for="m-bmdc" class={labelCls}>Doctor License / BMDC Registration No.</label>
					<input id="m-bmdc" bind:value={metaBmdcNo} placeholder="e.g. BMDC A-48219" class={smallInputCls} />
				</div>
			{:else if vertical === 'charity'}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 items-center">
					<div>
						<label for="m-goal" class={labelCls}>Fundraising Goal</label>
						<input id="m-goal" type="number" min="0" step="0.01" inputmode="decimal" bind:value={metaGoalBdt} class={smallInputCls} />
					</div>
					<label class="flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300 pt-4 cursor-pointer">
						<input type="checkbox" bind:checked={metaAllowCustomAmount} class="rounded accent-[#5B4DFF]" />
						<span>Allow custom donation amount</span>
					</label>
				</div>
			{:else}
				<div class="max-w-xs">
					<label for="m-war" class={labelCls}>Service Warranty (Days)</label>
					<input id="m-war" type="number" min="0" bind:value={metaWarrantyDays} class={smallInputCls} />
				</div>
			{/if}
		</div>

		<!-- Cover Image Media -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-600 flex items-center justify-center shrink-0">
					<ImageIcon class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Cover Media</h2>
					<p class="text-xs text-slate-500">Upload a cover image or paste a direct media URL.</p>
				</div>
			</div>

			<div class="space-y-2">
				<label for="of-img" class={labelCls}>Cover Image URL</label>
				<div class="flex gap-2 items-center">
					<input
						id="of-img"
						type="text"
						bind:value={imageUrl}
						placeholder="https://... or /media/..."
						class="{inputCls} flex-1 font-mono text-xs"
					/>
					<input bind:this={fileInput} type="file" accept="image/*" onchange={handleUploadImage} class="hidden" />
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={uploadingImg}
						onclick={() => fileInput?.click()}
						class="h-10 rounded-xl text-xs font-bold cursor-pointer shrink-0 border-slate-200 dark:border-slate-700"
					>
						{#if uploadingImg}
							<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />
						{:else}
							<Upload class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						Upload
					</Button>
					{#if imageUrl}
						<Button
							type="button"
							variant="ghost"
							size="icon"
							onclick={() => (imageUrl = '')}
							class="h-10 w-10 rounded-xl text-slate-400 hover:text-rose-600 cursor-pointer shrink-0"
							aria-label="Remove image"
						>
							<X class="w-4 h-4" />
						</Button>
					{/if}
				</div>
				{#if imageUrl}
					<img
						src={mediaUrl(imageUrl)}
						alt="Offer cover preview"
						class="h-36 w-60 object-cover rounded-xl border border-slate-200 dark:border-slate-700 mt-2"
					/>
				{/if}
			</div>
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Publishing & Visibility -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<h3 class="text-sm font-black text-slate-900 dark:text-white">Publishing & Visibility</h3>

			<div class="flex items-center justify-between gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Active for Customers</p>
					<p class="text-[11px] text-slate-500">Show this offer in live listings.</p>
				</div>
				<Switch bind:checked={isActive} />
			</div>

			<div class="flex items-center justify-between gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Featured Offer</p>
					<p class="text-[11px] text-slate-500">Highlight in featured placements.</p>
				</div>
				<Switch bind:checked={isFeatured} />
			</div>

			<div>
				<label for="of-sort" class={labelCls}>Sort Priority</label>
				<input id="of-sort" type="number" bind:value={sortOrder} class="{inputCls} font-mono" />
				<p class="text-[11px] text-slate-400 mt-1">Higher or lower priority depending on catalog sort order.</p>
			</div>
		</div>

		<!-- Live Offer Summary -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Summary</h3>
				<Badge class={isActive ? 'bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold' : 'bg-slate-100 text-slate-600 text-[10px] font-bold'}>
					{isActive ? 'Active' : 'Paused'}
				</Badge>
			</div>

			<div class="space-y-2 text-xs">
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Vertical</span>
					<span class="font-bold text-slate-900 dark:text-white">{currentCfg.title}</span>
				</div>
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Category</span>
					<code class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{category}</code>
				</div>
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Price</span>
					<span class="font-mono font-bold text-emerald-600">{Number(priceBdt || 0).toFixed(2)}</span>
				</div>
				<div class="flex items-center justify-between py-1">
					<span class="text-slate-500">Country Scope</span>
					<span class="font-bold text-slate-800 dark:text-slate-200">{metaCountry || 'ALL'}</span>
				</div>
			</div>
		</div>
	{/snippet}
</EntityFormLayout>
