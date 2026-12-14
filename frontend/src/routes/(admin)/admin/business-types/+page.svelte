<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Check,
		X,
		Trash2,
		Pencil,
		Sliders,
		Inbox,
		Loader2,
		CornerDownRight,
		ArrowRight,
		Layers
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { BUSINESS_TYPE_ICONS, resolveBusinessTypeIcon } from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import type { AdminBusinessType } from './_components/BusinessTypeForm.svelte';

	interface TypeRequest {
		id: string;
		requested_name: string;
		details: string;
		status: 'pending' | 'approved' | 'rejected';
		approved_slug: string | null;
		rejection_reason: string | null;
		business_name: string | null;
		contact_phone: string | null;
		created_at: string;
	}

	interface ReviewForm {
		label: string;
		description: string;
		icon: string;
		base_type: string;
		sort_order: number;
		parent_id: string;
		allowed_countries_csv: string;
		allowed_cities_csv: string;
		default_menus: string[];
	}

	const ALL_MERCHANT_MENUS: { key: string; label: string }[] = [
		{ key: 'live_kds', label: 'Live Dashboard' },
		{ key: 'kanban_kds', label: 'Kitchen / Order Board' },
		{ key: 'orders', label: 'Order History' },
		{ key: 'book_rider', label: 'Deliveries / Rider' },
		{ key: 'menu', label: 'Menu / Products' },
		{ key: 'prescription_vault', label: 'Prescription / Report Vault' },
		{ key: 'dine_in', label: 'Dine-In / Bookings' },
		{ key: 'floor_live', label: 'Live Floor' },
		{ key: 'floor_plan', label: 'Floor Plan & Tables' },
		{ key: 'returns', label: 'Returns & Refunds' },
		{ key: 'subscriptions', label: 'Subscriptions / Boxes' },
		{ key: 'inventory', label: 'Inventory & Stock' },
		{ key: 'import_export', label: 'Bulk Import / Export' },
		{ key: 'global_shipping', label: 'Global Shipping' },
		{ key: 'reels', label: 'Reels & Live' },
		{ key: 'ads', label: 'Sponsored Ads' },
		{ key: 'pricing_ai', label: 'AI Pricing' },
		{ key: 'copilot', label: 'AI Copilot' },
		{ key: 'promotions', label: 'Promotions & Offers' },
		{ key: 'analytics', label: 'Analytics' },
		{ key: 'payouts', label: 'Payouts & Balance' },
		{ key: 'reviews', label: 'Customer Reviews' },
		{ key: 'staff', label: 'Staff Management' },
		{ key: 'tutorials', label: 'Video Academy' },
		{ key: 'settings', label: 'Store Settings' },
		{ key: 'support', label: 'Partner Support' },
		{ key: 'onboarding', label: 'Onboarding Profile' }
	];

	const BASE_TYPES = [
		{ id: 'restaurant', label: 'Restaurant-style (KDS, dine-in, menu)' },
		{ id: 'cloud_kitchen', label: 'Cloud kitchen (delivery only)' },
		{ id: 'grocery_mart', label: 'Grocery / retail (products & stock)' },
		{ id: 'pharmacy', label: 'Pharmacy (prescriptions)' }
	];

	const emptyReviewForm = (): ReviewForm => ({
		label: '',
		description: '',
		icon: 'store',
		base_type: 'restaurant',
		sort_order: 100,
		parent_id: '',
		allowed_countries_csv: '',
		allowed_cities_csv: '',
		default_menus: [
			'live_kds',
			'orders',
			'book_rider',
			'menu',
			'promotions',
			'analytics',
			'payouts',
			'reviews',
			'staff',
			'settings',
			'support',
			'onboarding'
		]
	});

	function parseCsv(raw: string, upper = false): string[] {
		return raw
			.split(',')
			.map((s) => (upper ? s.trim().toUpperCase() : s.trim()))
			.filter(Boolean);
	}

	function toggleDefaultMenu(f: ReviewForm, key: string) {
		if (f.default_menus.includes(key)) {
			f.default_menus = f.default_menus.filter((k) => k !== key);
		} else {
			f.default_menus = [...f.default_menus, key];
		}
	}

	function buildReviewPayload(f: ReviewForm) {
		const trimmedLabel = f.label.trim();
		const trimmedDesc = f.description.trim();
		return {
			label: trimmedLabel,
			label_en: trimmedLabel,
			label_bn: '',
			description: trimmedDesc,
			description_en: trimmedDesc,
			description_bn: '',
			icon: f.icon,
			base_type: f.base_type,
			sort_order: Number(f.sort_order) || 100,
			parent_id: f.parent_id || '',
			allowed_countries: parseCsv(f.allowed_countries_csv, true),
			allowed_cities: parseCsv(f.allowed_cities_csv, false),
			default_menus: f.default_menus
		};
	}

	function parentLabelOf(parentId?: string | null): string {
		if (!parentId) return '';
		const found = types.find((x) => x.id === parentId);
		return found ? found.label || found.label_en : '';
	}

	let tab = $state<'types' | 'requests'>('types');
	let loading = $state(true);
	let saving = $state(false);
	let types = $state<AdminBusinessType[]>([]);
	let requests = $state<TypeRequest[]>([]);

	let reviewing = $state<TypeRequest | null>(null);
	let reviewForm = $state<ReviewForm>(emptyReviewForm());
	let reviewMode = $state<'new' | 'existing'>('new');
	let existingSlug = $state('');
	let rejectReason = $state('');

	let searchQuery = $state('');
	let pendingCount = $derived(requests.filter((r) => r.status === 'pending').length);
	let activeTypes = $derived(types.filter((t) => t.is_active));
	let filteredTypes = $derived.by(() => {
		if (!searchQuery.trim()) return types;
		const q = searchQuery.toLowerCase();
		return types.filter(
			(t) =>
				(t.label ?? '').toLowerCase().includes(q) ||
				(t.label_en ?? '').toLowerCase().includes(q) ||
				(t.slug ?? '').toLowerCase().includes(q) ||
				(t.base_type ?? '').toLowerCase().includes(q) ||
				(t.icon ?? '').toLowerCase().includes(q)
		);
	});
	let filteredRequests = $derived.by(() => {
		if (!searchQuery.trim()) return requests;
		const q = searchQuery.toLowerCase();
		return requests.filter(
			(r) =>
				(r.requested_name ?? '').toLowerCase().includes(q) ||
				(r.business_name ?? '').toLowerCase().includes(q) ||
				(r.contact_phone ?? '').toLowerCase().includes(q) ||
				(r.details ?? '').toLowerCase().includes(q) ||
				(r.status ?? '').toLowerCase().includes(q)
		);
	});

	async function loadAll() {
		loading = true;
		try {
			const [tRes, rRes] = await Promise.all([
				api.get<AdminBusinessType[]>('/admin/business-types'),
				api.get<TypeRequest[]>('/admin/business-type-requests')
			]);
			types = tRes.success && Array.isArray(tRes.data) ? tRes.data : [];
			requests = rRes.success && Array.isArray(rRes.data) ? rRes.data : [];
		} catch (e: any) {
			toast.error(e?.message || 'Failed to load business types');
		} finally {
			loading = false;
		}
	}

	async function run(
		action: () => Promise<{ success: boolean; message?: string; error?: string }>,
		okMsg: string
	) {
		saving = true;
		try {
			const res = await action();
			if (!res.success) throw new Error(res.error || res.message || 'Request failed');
			toast.success(okMsg);
			await loadAll();
			businessTypeRegistry.load(true);
			return true;
		} catch (e: any) {
			toast.error(e?.message || 'Action failed');
			return false;
		} finally {
			saving = false;
		}
	}

	const toggleActive = (bt: AdminBusinessType) =>
		run(
			() => api.put(`/admin/business-types/${bt.id}`, { is_active: !bt.is_active }),
			bt.is_active ? 'Business type deactivated' : 'Business type activated'
		);

	async function removeType(bt: AdminBusinessType) {
		const name = bt.label || bt.label_en;
		if (!confirm(`Delete "${name}"? This cannot be undone.`)) return;
		await run(() => api.delete(`/admin/business-types/${bt.id}`), 'Business type deleted');
	}

	function startReview(r: TypeRequest) {
		reviewing = r;
		reviewMode = 'new';
		existingSlug = activeTypes[0]?.slug ?? '';
		rejectReason = '';
		reviewForm = {
			...emptyReviewForm(),
			label: r.requested_name,
			description: r.details.slice(0, 160)
		};
	}

	async function approve() {
		if (!reviewing) return;
		const body =
			reviewMode === 'existing' ? { existing_slug: existingSlug } : buildReviewPayload(reviewForm);
		const ok = await run(
			() => api.post(`/admin/business-type-requests/${reviewing!.id}/approve`, body),
			'Request approved and merchant moved to the new type'
		);
		if (ok) reviewing = null;
	}

	async function reject() {
		if (!reviewing) return;
		const ok = await run(
			() => api.post(`/admin/business-type-requests/${reviewing!.id}/reject`, { reason: rejectReason }),
			'Request rejected'
		);
		if (ok) reviewing = null;
	}

	const fmtDate = (iso: string) =>
		new Date(iso).toLocaleDateString('en-GB', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});

	onMount(loadAll);
</script>

<svelte:head><title>Business Types | Admin</title></svelte:head>

<div class="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black tracking-tight text-slate-900">Business Type Management</h1>
			<p class="mt-1 text-sm text-slate-500">
				Types added here appear instantly in merchant onboarding and store filters.
			</p>
		</div>
		<div class="flex gap-2">
			<a
				href="/admin/feature-management"
				class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-sm font-medium text-slate-700 hover:bg-slate-50"
			>
				<Sliders class="h-4 w-4" />
				Menu Control
			</a>
			<a href="/admin/business-types/new">
				<Button class="gap-1.5 rounded-xl bg-[#5B4DFF] text-white hover:bg-[#4838F5]">
					<Plus class="h-4 w-4" />
					New Business Type
				</Button>
			</a>
		</div>
	</div>

	<div class="flex w-fit gap-1 rounded-xl bg-slate-100 p-1">
		<button
			class="rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'types'
				? 'bg-white shadow-sm'
				: 'text-slate-500'}"
			onclick={() => (tab = 'types')}
		>
			All Types ({types.length})
		</button>
		<button
			class="inline-flex items-center gap-2 rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'requests'
				? 'bg-white shadow-sm'
				: 'text-slate-500'}"
			onclick={() => (tab = 'requests')}
		>
			Merchant Requests
			{#if pendingCount > 0}
				<span class="rounded-full bg-amber-500 px-1.5 text-[10px] font-bold text-white">
					{pendingCount}
				</span>
			{/if}
		</button>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search types by name, slug, base type..."
		resultCount={tab === 'types' ? filteredTypes.length : filteredRequests.length}
		totalCount={tab === 'types' ? types.length : requests.length}
	/>

	{#if loading}
		<div class="flex justify-center py-16">
			<Loader2 class="h-6 w-6 animate-spin text-slate-400" />
		</div>
	{:else if tab === 'types'}
		{#if filteredTypes.length === 0 && searchQuery.trim()}
			<div class="flex flex-col items-center gap-2 py-16 text-slate-400">
				<Inbox class="h-8 w-8" />
				<p class="text-sm">No types match your search</p>
				<Button variant="outline" size="sm" onclick={() => (searchQuery = '')}>Clear search</Button>
			</div>
		{:else}
			<div class="grid gap-3 sm:grid-cols-2">
				{#each filteredTypes as bt (bt.id)}
					{@const Ico = resolveBusinessTypeIcon(bt.icon)}
					<Card class={bt.is_active ? '' : 'opacity-60'}>
						<CardContent class="flex items-start gap-3 p-4">
							<div
								class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]"
							>
								<Ico class="h-5 w-5" />
							</div>
							<div class="min-w-0 flex-1">
								<div class="flex flex-wrap items-center gap-1.5">
									<span class="font-bold text-slate-900">{bt.label || bt.label_en}</span>
									{#if bt.is_system}<Badge variant="secondary">Built-in</Badge>{/if}
									{#if !bt.is_active}<Badge variant="outline">Inactive</Badge>{/if}
									{#if bt.parent_id && parentLabelOf(bt.parent_id)}
										<Badge
											variant="outline"
											class="inline-flex items-center gap-1 border-violet-300 text-violet-700"
										>
											<CornerDownRight class="h-3 w-3" />
											{parentLabelOf(bt.parent_id)}
										</Badge>
									{/if}
									{#if bt.allowed_countries && bt.allowed_countries.length > 0}
										<Badge variant="outline" class="border-sky-300 text-sky-700">
											{bt.allowed_countries.join(', ')}
										</Badge>
									{/if}
									{#if bt.allowed_cities && bt.allowed_cities.length > 0}
										<Badge variant="outline" class="border-amber-300 text-amber-700">
											{bt.allowed_cities.join(', ')}
										</Badge>
									{/if}
									{#if bt.default_menus && bt.default_menus.length > 0}
										<Badge variant="outline" class="border-emerald-300 text-emerald-700">
											{bt.default_menus.length} menus
										</Badge>
									{/if}
								</div>
								<p class="truncate text-xs text-slate-500">
									{bt.slug} · {bt.base_type} · {bt.merchant_count} merchants
								</p>
							</div>
							<div class="flex shrink-0 gap-1">
								<a href={`/admin/business-types/${bt.id}/edit`}>
									<Button size="sm" variant="ghost" title="Edit">
										<Pencil class="h-4 w-4" />
									</Button>
								</a>
								<Button
									size="sm"
									variant="ghost"
									onclick={() => toggleActive(bt)}
									disabled={saving}
								>
									{bt.is_active ? 'Hide' : 'Show'}
								</Button>
								{#if !bt.is_system && bt.merchant_count === 0}
									<Button
										size="sm"
										variant="ghost"
										class="text-red-600"
										onclick={() => removeType(bt)}
										title="Delete"
									>
										<Trash2 class="h-4 w-4" />
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else if filteredRequests.length === 0}
		<div class="flex flex-col items-center gap-2 py-16 text-slate-400">
			<Inbox class="h-8 w-8" />
			<p class="text-sm">
				{searchQuery.trim() ? 'No requests match your search' : 'No merchant requests yet'}
			</p>
			{#if searchQuery.trim()}
				<Button variant="outline" size="sm" onclick={() => (searchQuery = '')}>Clear search</Button>
			{/if}
		</div>
	{:else}
		<div class="space-y-3">
			{#each filteredRequests as r (r.id)}
				<Card>
					<CardContent class="space-y-3 p-4">
						<div class="flex flex-wrap items-start justify-between gap-2">
							<div>
								<div class="flex items-center gap-2">
									<span class="font-bold text-slate-900">{r.requested_name}</span>
									<Badge
										variant={r.status === 'pending'
											? 'default'
											: r.status === 'approved'
												? 'secondary'
												: 'outline'}
									>
										{r.status}
									</Badge>
								</div>
								<p class="text-xs text-slate-500">
									{r.business_name ?? '—'}{r.contact_phone ? ` · ${r.contact_phone}` : ''} · {fmtDate(
										r.created_at
									)}
								</p>
								{#if r.details}<p class="mt-1 text-sm text-slate-600">{r.details}</p>{/if}
								{#if r.approved_slug}
									<p class="mt-1 inline-flex items-center gap-1 text-xs text-emerald-600">
										<ArrowRight class="h-3 w-3" />
										{r.approved_slug}
									</p>
								{/if}
								{#if r.rejection_reason}
									<p class="mt-1 text-xs text-red-600">{r.rejection_reason}</p>
								{/if}
							</div>
							{#if r.status === 'pending' && reviewing?.id !== r.id}
								<Button size="sm" onclick={() => startReview(r)}>Review</Button>
							{/if}
						</div>

						{#if reviewing?.id === r.id}
							<div class="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
								<div class="flex gap-2 text-sm">
									<button
										class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'new'
											? 'bg-[#5B4DFF] text-white'
											: 'border border-slate-200 bg-white'}"
										onclick={() => (reviewMode = 'new')}
									>
										Create New Type
									</button>
									<button
										class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'existing'
											? 'bg-[#5B4DFF] text-white'
											: 'border border-slate-200 bg-white'}"
										onclick={() => (reviewMode = 'existing')}
									>
										Map to Existing
									</button>
								</div>
								{#if reviewMode === 'new'}
									<div class="grid gap-3 sm:grid-cols-2">
										<div class="space-y-1.5 sm:col-span-2">
											<Label class="text-xs font-semibold">Label *</Label>
											<Input bind:value={reviewForm.label} maxlength={80} placeholder="Bakery" />
										</div>
										<div class="space-y-1.5 sm:col-span-2">
											<Label class="text-xs font-semibold">Description</Label>
											<Input bind:value={reviewForm.description} maxlength={160} />
										</div>
										<div class="space-y-1.5 sm:col-span-2">
											<Label class="text-xs font-semibold">Panel Behaviour</Label>
											<Select.Root
												type="single"
												value={reviewForm.base_type}
												onValueChange={(v) => {
													if (v) reviewForm.base_type = v;
												}}
											>
												<Select.Trigger
													class="w-full data-[size=default]:h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-xs font-semibold text-slate-800 dark:text-slate-100 shadow-2xs"
												>
													<span>
														{BASE_TYPES.find((b) => b.id === reviewForm.base_type)?.label ??
															reviewForm.base_type}
													</span>
												</Select.Trigger>
												<Select.Content class="rounded-xl border-slate-200 dark:border-slate-700 p-1">
													{#each BASE_TYPES as b (b.id)}
														<Select.Item value={b.id} label={b.label} class="rounded-lg text-xs font-medium">
															{b.label}
														</Select.Item>
													{/each}
												</Select.Content>
											</Select.Root>
										</div>
										<div class="space-y-1.5 sm:col-span-2">
											<Label class="text-xs font-semibold">Icon</Label>
											<div class="flex flex-wrap gap-2">
												{#each Object.keys(BUSINESS_TYPE_ICONS) as key (key)}
													{@const Ico = BUSINESS_TYPE_ICONS[key]}
													<button
														type="button"
														title={key}
														onclick={() => (reviewForm.icon = key)}
														class="flex h-9 w-9 items-center justify-center rounded-xl border transition-all {reviewForm.icon === key
															? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
															: 'border-slate-200 bg-white text-slate-500 hover:border-slate-300'}"
													>
														<Ico class="h-4 w-4" />
													</button>
												{/each}
											</div>
										</div>
										<div class="space-y-1.5">
											<Label class="text-xs font-semibold">Sort Order</Label>
											<Input type="number" bind:value={reviewForm.sort_order} />
										</div>
										<div class="space-y-1.5">
											<Label class="text-xs font-semibold">Parent Type (Optional)</Label>
											<FilterDropdown
												value={reviewForm.parent_id || 'ALL'}
												allLabel="None (Top-level)"
												placeholder="Search parent type..."
												widthClass="w-full"
												icon={Layers}
												options={types.map((p) => ({
													value: p.id,
													label: p.label || p.label_en,
													badge: p.slug
												}))}
												onchange={(v) => (reviewForm.parent_id = v === 'ALL' ? '' : v)}
											/>
										</div>
										<div class="space-y-1.5">
											<Label class="text-xs font-semibold">Allowed Countries</Label>
											<div class="flex flex-wrap gap-1.5 rounded-xl border border-slate-200 bg-white p-2">
												{#each country.countries as c (c.code)}
													{@const selected = parseCsv(reviewForm.allowed_countries_csv, true).includes(c.code)}
													<button
														type="button"
														onclick={() => {
															const cur = parseCsv(reviewForm.allowed_countries_csv, true);
															reviewForm.allowed_countries_csv = selected
																? cur.filter((x) => x !== c.code).join(', ')
																: [...cur, c.code].join(', ');
														}}
														class="cursor-pointer rounded-lg px-2 py-1 text-[11px] font-bold transition-colors {selected
															? 'bg-[#5B4DFF] text-white'
															: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
													>
														{c.code}
													</button>
												{/each}
											</div>
										</div>
										<div class="space-y-1.5">
											<Label class="text-xs font-semibold">Allowed Cities</Label>
											<Input
												bind:value={reviewForm.allowed_cities_csv}
												placeholder="Dhaka, London (empty = all)"
											/>
										</div>
										<div class="space-y-2 border-t border-slate-200 pt-2 sm:col-span-2">
											<Label class="text-xs font-bold">
												Default Merchant Menus ({reviewForm.default_menus.length} selected)
											</Label>
											<div class="grid max-h-44 grid-cols-2 gap-1.5 overflow-y-auto rounded-xl border border-slate-200 bg-white p-2 sm:grid-cols-3">
												{#each ALL_MERCHANT_MENUS as m (m.key)}
													{@const checked = reviewForm.default_menus.includes(m.key)}
													<label
														class="flex cursor-pointer items-center gap-1.5 rounded-lg border px-2 py-1.5 text-[11px] font-medium {checked
															? 'border-[#5B4DFF]/50 bg-[#5B4DFF]/10 font-semibold text-[#5B4DFF]'
															: 'border-slate-200/80 bg-white text-slate-600'}"
													>
														<input
															type="checkbox"
															{checked}
															onchange={() => toggleDefaultMenu(reviewForm, m.key)}
															class="shrink-0 accent-[#5B4DFF]"
														/>
														<span class="truncate">{m.label}</span>
													</label>
												{/each}
											</div>
										</div>
									</div>
								{:else}
									<FilterDropdown
										value={existingSlug || 'ALL'}
										allLabel="Select business type..."
										placeholder="Search active business type..."
										widthClass="w-full"
										icon={Layers}
										options={activeTypes.map((bt) => ({
											value: bt.slug,
											label: bt.label || bt.label_en,
											badge: bt.slug
										}))}
										onchange={(v) => {
											if (v !== 'ALL') existingSlug = v;
										}}
									/>
								{/if}
								<Input bind:value={rejectReason} placeholder="Rejection reason (optional)" />
								<div class="flex flex-wrap justify-end gap-2">
									<Button variant="ghost" onclick={() => (reviewing = null)} disabled={saving}>
										Close
									</Button>
									<Button
										variant="outline"
										class="gap-1.5 text-red-600"
										onclick={reject}
										disabled={saving}
									>
										<X class="h-4 w-4" />
										Reject
									</Button>
									<Button class="gap-1.5" onclick={approve} disabled={saving}>
										<Check class="h-4 w-4" />
										Approve
									</Button>
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
