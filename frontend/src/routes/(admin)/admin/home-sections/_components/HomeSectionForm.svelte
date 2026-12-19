<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { toast } from 'svelte-sonner';
	import { Check, Calendar } from 'lucide-svelte';
	import PinnedProductsPicker from './PinnedProductsPicker.svelte';
	import type { HomeScope, HomeSection, HomeSectionConfig } from '$lib/components/home/home-types';

	export interface HomeSectionBusinessType {
		slug: string;
		label?: string;
		label_en: string;
		label_bn?: string;
	}

	const TYPES: Record<
		HomeSection['type'],
		{
			label: string;
			limit?: boolean;
			scope?: boolean;
			cards?: boolean;
			category?: boolean;
			ad?: boolean;
			href?: boolean;
		}
	> = {
		recommended: { label: 'Recommended for you', limit: true, scope: true, cards: true },
		services: { label: 'Services (local)' },
		global_services: { label: 'Global services' },
		ad_slot: { label: 'Ad slot', ad: true },
		collection_teaser: { label: 'Collection banner', href: true },
		category_stores: {
			label: 'Stores of one category',
			limit: true,
			scope: true,
			cards: true,
			category: true,
			href: true
		},
		trending: { label: 'Trending', limit: true, scope: true, cards: true },
		popular: { label: 'All-time popular', limit: true, scope: true, cards: true },
		reorder: { label: 'Order again (customer\'s past products)', limit: true },
		trust: { label: 'Trust & partner portals' },
		deals_rewards: { label: 'Deals & Rewards strip' }
	};

	const SCOPES: Record<HomeScope, { label: string; hint: string }> = {
		local: { label: 'Local', hint: 'Stores near the visitor' },
		global: {
			label: 'Global',
			hint: 'Worldwide products; stores already shown in the Local part are skipped'
		},
		collection: {
			label: 'Collection',
			hint: 'Everything mixed: local and global together'
		}
	};

	const CARD_KINDS = {
		auto: { label: 'Automatic', hint: 'Stores in the Local part; products in Global and Collection' },
		products: { label: 'Products (Default)', hint: 'Product cards: photo, price, store and 1-click Order Now' },
		products_and_stores: { label: 'Products + Stores Tabs', hint: 'Visitor can toggle between Products and Nearby Stores tabs' },
		stores: { label: 'Stores Only', hint: 'Store cards: logo, rating, distance' }
	} as const;

	const CREATABLE: HomeSection['type'][] = [
		'category_stores',
		'trending',
		'popular',
		'ad_slot',
		'collection_teaser',
		'recommended',
		'reorder'
	];

	let {
		mode = 'create',
		initial = null,
		businessTypes = [],
		defaultSortOrder = 10,
		saving = false,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: Partial<HomeSection> | null;
		businessTypes?: HomeSectionBusinessType[];
		defaultSortOrder?: number;
		saving?: boolean;
		onsubmit: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	let key = $state('');
	let type = $state<HomeSection['type']>('category_stores');
	let title = $state('');
	let subtitle = $state('');
	let sort_order = $state(10);
	let is_active = $state(true);
	let limit = $state(12);
	let scope = $state<HomeScope>('local');
	/** 'auto' keeps the default: stores for Local, products for Global and Collection */
	let cards = $state<'auto' | 'stores' | 'products' | 'products_and_stores'>('auto');
	let pinnedProductIds = $state<string[]>([]);
	let business_type = $state('');
	let placement = $state<'banner' | 'featured'>('banner');
	let href = $state('');
	let selectedCountries = $state<string[]>([]);
	let availableCountries = $state<Array<{ code: string; name: string; is_active: boolean }>>([]);
	let cities = $state('');
	let startsAt = $state('');
	let endsAt = $state('');
	let extraConfigJson = $state('{}');
	let initialized = $state(false);

	function toDatetimeLocal(iso?: string | null): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	function toggleCountryCode(code: string) {
		const up = code.toUpperCase();
		if (selectedCountries.includes(up)) {
			selectedCountries = selectedCountries.filter((c) => c !== up);
		} else {
			selectedCountries = [...selectedCountries, up];
		}
	}

	onMount(async () => {
		try {
			const res = await api.get<Array<{ code: string; name: string; is_active: boolean }>>('/admin/countries');
			if (res.success && Array.isArray(res.data)) {
				availableCountries = res.data.filter((c) => c.is_active);
			}
		} catch {
			// non-blocking
		}
	});

	$effect(() => {
		if (initial && !initialized) {
			const c = (initial.config ?? {}) as HomeSectionConfig & Record<string, unknown>;
			key = initial.key || '';
			type = initial.type || 'category_stores';
			title = (initial as any).title || initial.title_en || '';
			subtitle = (initial as any).subtitle || initial.subtitle_en || '';
			sort_order = initial.sort_order ?? defaultSortOrder;
			is_active = initial.is_active ?? true;
			limit = c.limit ?? 12;
			scope = c.scope ?? 'local';
			cards = c.cards ?? 'auto';
			pinnedProductIds = Array.isArray(c.pinned_product_ids) ? [...c.pinned_product_ids] : [];
			business_type = c.business_type ?? '';
			placement = c.placement ?? 'banner';
			href = c.href ?? '';
			selectedCountries = (initial.allowed_countries ?? []).map((x) => x.toUpperCase());
			cities = (initial.allowed_cities ?? []).join(', ');
			startsAt = toDatetimeLocal(initial.starts_at);
			endsAt = toDatetimeLocal(initial.ends_at);

			const rest: Record<string, unknown> = {};
			for (const [k, v] of Object.entries(c)) {
				if (!['limit', 'scope', 'cards', 'pinned_product_ids', 'business_type', 'placement', 'href'].includes(k)) {
					rest[k] = v;
				}
			}
			extraConfigJson = Object.keys(rest).length > 0 ? JSON.stringify(rest, null, 2) : '{}';
			initialized = true;
		} else if (!initial && !initialized) {
			sort_order = defaultSortOrder;
			if (!business_type && businessTypes.length > 0) {
				business_type = businessTypes[0].slug;
			}
		}
	});

	$effect(() => {
		if (mode === 'create' && !business_type && businessTypes.length > 0) {
			business_type = businessTypes[0].slug;
		}
	});

	let spec = $derived(TYPES[type]);

	function parseList(raw: string): string[] {
		return raw
			.split(',')
			.map((x) => x.trim())
			.filter(Boolean);
	}

	async function handleSubmit() {
		if (mode === 'create' && !/^[a-z0-9][a-z0-9_-]{1,59}$/.test(key.trim())) {
			toast.error('Key must be 2–60 characters: lowercase letters, digits, hyphens, or underscores');
			return;
		}
		if (spec.category && !business_type) {
			toast.error('Please choose a business type for this section');
			return;
		}

		let parsedExtra: Record<string, unknown> = {};
		const trimmedJson = extraConfigJson.trim();
		if (trimmedJson && trimmedJson !== '{}') {
			try {
				const parsed = JSON.parse(trimmedJson);
				if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
					parsedExtra = parsed as Record<string, unknown>;
				} else {
					toast.error('Config JSON must be a valid JSON object');
					return;
				}
			} catch {
				toast.error('Config JSON contains invalid JSON syntax');
				return;
			}
		}

		const config: Record<string, unknown> = { ...parsedExtra };
		if (spec.limit || spec.ad) config.limit = Number(limit);
		if (spec.scope) config.scope = scope;
		if (spec.cards && cards !== 'auto') config.cards = cards;
		if (spec.cards && pinnedProductIds.length > 0) config.pinned_product_ids = pinnedProductIds;
		if (spec.category) config.business_type = business_type;
		if (spec.ad) config.placement = placement;
		if (spec.href && href.trim()) config.href = href.trim();

		const trimmedTitle = title.trim();
		const trimmedSubtitle = subtitle.trim();

		const payload: Record<string, unknown> = {
			title: trimmedTitle,
			title_en: trimmedTitle,
			title_bn: initial?.title_bn ?? '',
			subtitle: trimmedSubtitle,
			subtitle_en: trimmedSubtitle,
			subtitle_bn: initial?.subtitle_bn ?? '',
			sort_order: Number(sort_order) || 10,
			is_active,
			config,
			allowed_countries: selectedCountries,
			allowed_cities: parseList(cities),
			starts_at: startsAt ? new Date(startsAt).toISOString() : '',
			ends_at: endsAt ? new Date(endsAt).toISOString() : ''
		};

		if (mode === 'create') {
			payload.key = key.trim();
			payload.type = type;
		}

		await onsubmit(payload);
	}
</script>

<EntityFormLayout
	title={mode === 'edit' ? 'Edit Homepage Section' : 'Add Homepage Section'}
	subtitle={mode === 'edit'
		? `Configure ${TYPES[type].label} settings, display copy, and regional targeting`
		: 'Create a new section for the customer homepage layout'}
	backHref="/admin/home-sections"
	backLabel="Back to Homepage Layout"
	submitLabel={mode === 'edit' ? 'Save Changes' : 'Create Section'}
	{saving}
	formId="home-section-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Section Content</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				{#if mode === 'create'}
					<div class="grid gap-4 sm:grid-cols-2">
						<div class="space-y-1.5">
							<Label for="hs-type" class="text-xs font-semibold text-slate-700">Section Type</Label>
							<Select.Root type="single" bind:value={type}>
								<Select.Trigger id="hs-type" class="w-full rounded-xl">
									{TYPES[type].label}
								</Select.Trigger>
								<Select.Content>
									{#each CREATABLE as k (k)}
										<Select.Item value={k} label={TYPES[k].label}>{TYPES[k].label}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						</div>
						<div class="space-y-1.5">
							<Label for="hs-key" class="text-xs font-semibold text-slate-700">
								Key * (fixed after creation)
							</Label>
							<Input
								id="hs-key"
								bind:value={key}
								placeholder="pharmacy-near-you"
								autocomplete="off"
								class="rounded-xl font-mono text-xs"
							/>
						</div>
					</div>
				{:else}
					<div class="grid gap-4 sm:grid-cols-2">
						<div class="space-y-1">
							<Label class="text-xs font-semibold text-slate-500">Section Type</Label>
							<p class="rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-700">
								{TYPES[type].label}
							</p>
						</div>
						<div class="space-y-1">
							<Label class="text-xs font-semibold text-slate-500">Section Key</Label>
							<p class="rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 font-mono text-xs font-semibold text-slate-700">
								{key}
							</p>
						</div>
					</div>
				{/if}

				<div class="space-y-1.5">
					<Label for="hs-title" class="text-xs font-semibold text-slate-700">Title</Label>
					<Input
						id="hs-title"
						bind:value={title}
						maxlength={120}
						placeholder="e.g. Food near you"
						class="rounded-xl"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="hs-subtitle" class="text-xs font-semibold text-slate-700">Subtitle</Label>
					<Input
						id="hs-subtitle"
						bind:value={subtitle}
						maxlength={200}
						placeholder="Short supporting line displayed under the section heading"
						class="rounded-xl"
					/>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Section Configuration</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				{#if spec.scope}
					<div class="space-y-1.5">
						<Label for="hs-scope" class="text-xs font-semibold text-slate-700">
							Homepage Scope
						</Label>
						<Select.Root type="single" bind:value={scope}>
							<Select.Trigger id="hs-scope" class="w-full rounded-xl">
								{SCOPES[scope].label}
							</Select.Trigger>
							<Select.Content>
								{#each Object.keys(SCOPES) as k (k)}
									<Select.Item value={k} label={SCOPES[k as HomeScope].label}>
										{SCOPES[k as HomeScope].label}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						<p class="text-[11px] text-slate-500">{SCOPES[scope].hint}</p>
					</div>
				{/if}

				{#if spec.cards}
					<div class="space-y-1.5">
						<Label for="hs-cards" class="text-xs font-semibold text-slate-700">
							Show
						</Label>
						<Select.Root type="single" bind:value={cards}>
							<Select.Trigger id="hs-cards" class="w-full rounded-xl">
								{CARD_KINDS[cards].label}
							</Select.Trigger>
							<Select.Content>
								{#each Object.keys(CARD_KINDS) as k (k)}
									<Select.Item value={k} label={CARD_KINDS[k as keyof typeof CARD_KINDS].label}>
										{CARD_KINDS[k as keyof typeof CARD_KINDS].label}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						<p class="text-[11px] text-slate-500">{CARD_KINDS[cards].hint}</p>
					</div>
					{#if cards !== 'stores'}
						<PinnedProductsPicker bind:pinnedIds={pinnedProductIds} />
					{/if}
				{/if}

				{#if spec.category}
					<div class="space-y-1.5">
						<Label for="hs-bt" class="text-xs font-semibold text-slate-700">
							Business Type Filter
						</Label>
						<Select.Root type="single" bind:value={business_type}>
							<Select.Trigger id="hs-bt" class="w-full rounded-xl">
								{businessTypes.find((b) => b.slug === business_type)?.label ||
									businessTypes.find((b) => b.slug === business_type)?.label_en ||
									business_type ||
									'Select a business type...'}
							</Select.Trigger>
							<Select.Content>
								{#each businessTypes as b (b.slug)}
									<Select.Item value={b.slug} label={b.label || b.label_en}>
										{b.label || b.label_en}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				{/if}

				{#if spec.ad}
					<div class="space-y-1.5">
						<Label for="hs-pl" class="text-xs font-semibold text-slate-700">Ad Format</Label>
						<Select.Root type="single" bind:value={placement}>
							<Select.Trigger id="hs-pl" class="w-full rounded-xl">
								{placement === 'featured' ? 'Featured stores row' : 'Banner'}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="banner" label="Banner">Banner</Select.Item>
								<Select.Item value="featured" label="Featured stores row">
									Featured stores row
								</Select.Item>
							</Select.Content>
						</Select.Root>
					</div>
				{/if}

				<div class="grid gap-4 sm:grid-cols-2">
					{#if spec.limit || spec.ad}
						<div class="space-y-1.5">
							<Label for="hs-limit" class="text-xs font-semibold text-slate-700">
								{spec.ad ? 'Max Ads (1–5)' : 'Max Stores (4–24)'}
							</Label>
							<Input
								id="hs-limit"
								type="number"
								min={spec.ad ? 1 : 4}
								max={spec.ad ? 5 : 24}
								bind:value={limit}
								class="rounded-xl"
							/>
						</div>
					{/if}
					{#if spec.href}
						<div class="space-y-1.5">
							<Label for="hs-href" class="text-xs font-semibold text-slate-700">
								"See all" Link Path
							</Label>
							<Input id="hs-href" bind:value={href} placeholder="/food" class="rounded-xl" />
						</div>
					{/if}
				</div>

				<div class="space-y-1.5 border-t border-slate-100 pt-3">
					<Label for="hs-json" class="text-xs font-semibold text-slate-700">
						Additional Config JSON (Optional)
					</Label>
					<textarea
						id="hs-json"
						bind:value={extraConfigJson}
						rows="4"
						placeholder={'{}'}
						class="w-full rounded-xl border border-slate-200 px-3 py-2 font-mono text-xs text-slate-800 focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
					<p class="text-[11px] text-slate-400">
						Extra key-value pairs merged into the section config object.
					</p>
				</div>
			</CardContent>
		</Card>
	{/snippet}

	{#snippet sidebar()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Visibility & Order</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div
					class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/60 px-3.5 py-3"
				>
					<div>
						<p class="text-xs font-bold text-slate-800">Active</p>
						<p class="text-[11px] text-slate-500">Show on the live homepage</p>
					</div>
					<Switch bind:checked={is_active} aria-label="Show on homepage" />
				</div>

				<div class="space-y-1.5">
					<Label for="hs-order" class="text-xs font-semibold text-slate-700">Sort Order</Label>
					<Input id="hs-order" type="number" bind:value={sort_order} class="rounded-xl" />
					<p class="text-[11px] text-slate-400">Lower numbers appear higher on the homepage.</p>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Regional Targeting</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-2">
					<span class="block text-xs font-semibold text-slate-700">
						Target Countries
					</span>
					<div class="flex flex-wrap gap-1.5">
						<button
							type="button"
							onclick={() => (selectedCountries = [])}
							class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {selectedCountries.length === 0
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
								: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-[#5B4DFF]/50'}"
						>
							{#if selectedCountries.length === 0}<Check class="w-3 h-3" />{/if}
							<span>All Countries</span>
						</button>
						{#each availableCountries as c (c.code)}
							{@const active = selectedCountries.includes(c.code.toUpperCase())}
							<button
								type="button"
								onclick={() => toggleCountryCode(c.code)}
								class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {active
									? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
									: 'bg-slate-50 text-slate-700 border-slate-200 hover:border-[#5B4DFF]/50'}"
							>
								<CountryFlag code={c.code} size="xs" />
								<span>{c.code}</span>
							</button>
						{/each}
					</div>
				</div>
				<div class="space-y-1.5">
					<Label for="hs-cities" class="text-xs font-semibold text-slate-700">
						Only in Cities
					</Label>
					<Input
						id="hs-cities"
						bind:value={cities}
						placeholder="Dhaka, London"
						class="rounded-xl"
					/>
				</div>
				<p class="text-[11px] text-slate-400">
					Leave on "All Countries" and cities empty to display everywhere.
				</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-1.5">
					<Calendar class="w-4 h-4 text-[#5B4DFF]" />
					<span>Campaign Schedule (Optional)</span>
				</CardTitle>
			</CardHeader>
			<CardContent class="space-y-3">
				<div class="space-y-1.5">
					<Label for="hs-starts-at" class="text-xs font-semibold text-slate-700">Starts At</Label>
					<Input id="hs-starts-at" type="datetime-local" bind:value={startsAt} class="rounded-xl text-xs" />
				</div>
				<div class="space-y-1.5">
					<Label for="hs-ends-at" class="text-xs font-semibold text-slate-700">Ends At</Label>
					<Input id="hs-ends-at" type="datetime-local" bind:value={endsAt} class="rounded-xl text-xs" />
				</div>
				<p class="text-[11px] text-slate-400">
					Leave blank to keep this section always visible when Active.
				</p>
			</CardContent>
		</Card>
	{/snippet}
</EntityFormLayout>
