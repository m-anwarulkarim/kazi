<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Check, X, Trash2, Pencil, Sliders, Inbox, Loader2 } from 'lucide-svelte';
	import {
		BUSINESS_TYPE_ICONS,
		resolveBusinessTypeIcon
	} from '$lib/config/business-types';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';

	interface AdminBusinessType {
		id: string;
		slug: string;
		label_en: string;
		label_bn: string;
		description_en: string;
		description_bn: string;
		icon: string;
		base_type: string;
		sort_order: number;
		is_active: boolean;
		is_system: boolean;
		parent_id?: string | null;
		allowed_countries?: string[];
		allowed_cities?: string[];
		default_menus?: string[];
		merchant_count: number;
	}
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
	interface TypeForm {
		label_en: string;
		label_bn: string;
		description_en: string;
		description_bn: string;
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

	function toggleDefaultMenu(f: TypeForm, key: string) {
		if (f.default_menus.includes(key)) {
			f.default_menus = f.default_menus.filter((k) => k !== key);
		} else {
			f.default_menus = [...f.default_menus, key];
		}
	}

	const BASE_TYPES = [
		{ id: 'restaurant', label: 'Restaurant-style (KDS, dine-in, menu)' },
		{ id: 'cloud_kitchen', label: 'Cloud kitchen (delivery only)' },
		{ id: 'grocery_mart', label: 'Grocery / retail (products & stock)' },
		{ id: 'pharmacy', label: 'Pharmacy (prescriptions)' }
	];
	const emptyForm = (): TypeForm => ({
		label_en: '', label_bn: '', description_en: '', description_bn: '',
		icon: 'store', base_type: 'restaurant', sort_order: 100,
		parent_id: '', allowed_countries_csv: '', allowed_cities_csv: '',
		default_menus: ['live_kds', 'orders', 'book_rider', 'menu', 'promotions', 'analytics', 'payouts', 'reviews', 'staff', 'settings', 'support', 'onboarding']
	});

	function parseCsv(raw: string, upper = false): string[] {
		return raw
			.split(',')
			.map((s) => (upper ? s.trim().toUpperCase() : s.trim()))
			.filter(Boolean);
	}

	function buildTypePayload(f: TypeForm) {
		return {
			label_en: f.label_en,
			label_bn: f.label_bn,
			description_en: f.description_en,
			description_bn: f.description_bn,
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
		return found ? (isBn && found.label_bn ? found.label_bn : found.label_en) : '';
	}

	let isBn = $derived(i18n.isBangla);
	let tab = $state<'types' | 'requests'>('types');
	let loading = $state(true);
	let saving = $state(false);
	let types = $state<AdminBusinessType[]>([]);
	let requests = $state<TypeRequest[]>([]);

	let formOpen = $state(false);
	let editingId = $state<string | null>(null);
	let form = $state<TypeForm>(emptyForm());

	let reviewing = $state<TypeRequest | null>(null);
	let reviewForm = $state<TypeForm>(emptyForm());
	let reviewMode = $state<'new' | 'existing'>('new');
	let existingSlug = $state('');
	let rejectReason = $state('');

	let pendingCount = $derived(requests.filter((r) => r.status === 'pending').length);
	let activeTypes = $derived(types.filter((t) => t.is_active));

	const selectClass =
		'h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-sm text-slate-800 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/15';

	async function loadAll() {
		loading = true;
		try {
			const [t, r] = await Promise.all([
				api.get<AdminBusinessType[]>('/admin/business-types'),
				api.get<TypeRequest[]>('/admin/business-type-requests')
			]);
			types = t.success && Array.isArray(t.data) ? t.data : [];
			requests = r.success && Array.isArray(r.data) ? r.data : [];
		} catch (e: any) {
			toast.error(e?.message || (t('ui_failed_to_load')));
		} finally {
			loading = false;
		}
	}

	function openCreate() {
		editingId = null;
		form = emptyForm();
		formOpen = true;
	}

	function openEdit(t: AdminBusinessType) {
		editingId = t.id;
		form = {
			label_en: t.label_en, label_bn: t.label_bn, description_en: t.description_en,
			description_bn: t.description_bn, icon: t.icon, base_type: t.base_type, sort_order: t.sort_order,
			parent_id: t.parent_id || '',
			allowed_countries_csv: Array.isArray(t.allowed_countries) ? t.allowed_countries.join(', ') : '',
			allowed_cities_csv: Array.isArray(t.allowed_cities) ? t.allowed_cities.join(', ') : '',
			default_menus: Array.isArray(t.default_menus) ? [...t.default_menus] : []
		};
		formOpen = true;
	}

	/** Run an API call with shared saving/toast/refresh handling. */
	async function run(action: () => Promise<{ success: boolean; message?: string; error?: string }>, okMsg: string) {
		saving = true;
		try {
			const res = await action();
			if (!res.success) throw new Error(res.error || res.message || 'Request failed');
			toast.success(okMsg);
			await loadAll();
			businessTypeRegistry.load(true);
			return true;
		} catch (e: any) {
			toast.error(e?.message || (t('action_failed')));
			return false;
		} finally {
			saving = false;
		}
	}

	async function saveType() {
		if (form.label_en.trim().length < 2) {
			toast.error(t('ui_english_name_is_required'));
			return;
		}
		const payload = buildTypePayload(form);
		const ok = await run(
			() => (editingId ? api.put(`/admin/business-types/${editingId}`, payload) : api.post('/admin/business-types', payload)),
			editingId ? (t('ui_business_type_updated')) : (t('ui_business_type_created'))
		);
		if (ok) formOpen = false;
	}

	const toggleActive = (bt: AdminBusinessType) =>
		run(() => api.put(`/admin/business-types/${bt.id}`, { is_active: !bt.is_active }),
			bt.is_active ? (t('ui_deactivated')) : (t('ui_activated')));

	async function removeType(bt: AdminBusinessType) {
		if (!confirm(t('ui_delete_this_cannot_be_undone', { p0: bt.label_en }))) return;
		await run(() => api.delete(`/admin/business-types/${bt.id}`), t('ui_deleted'));
	}

	function startReview(r: TypeRequest) {
		reviewing = r;
		reviewMode = 'new';
		existingSlug = activeTypes[0]?.slug ?? '';
		rejectReason = '';
		reviewForm = { ...emptyForm(), label_en: r.requested_name, description_en: r.details.slice(0, 160) };
	}

	async function approve() {
		if (!reviewing) return;
		const body = reviewMode === 'existing' ? { existing_slug: existingSlug } : buildTypePayload(reviewForm);
		const ok = await run(
			() => api.post(`/admin/business-type-requests/${reviewing!.id}/approve`, body),
			t('ui_approved_merchant_moved_to_the_new_type')
		);
		if (ok) reviewing = null;
	}

	async function reject() {
		if (!reviewing) return;
		const ok = await run(
			() => api.post(`/admin/business-type-requests/${reviewing!.id}/reject`, { reason: rejectReason }),
			t('ui_request_rejected')
		);
		if (ok) reviewing = null;
	}

	const fmtDate = (iso: string) => new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { day: 'numeric', month: 'short', year: 'numeric' });

	onMount(loadAll);
</script>

<svelte:head><title>{t('ui_business_types')} | Admin</title></svelte:head>

{#snippet typeFields(f: TypeForm)}
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">Name *</Label>
			<Input bind:value={f.label_en} maxlength={80} placeholder="Bakery" />
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">Description</Label>
			<Input bind:value={f.description_en} maxlength={160} />
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">{t('ui_panel_behaviour_menu_features_are_copied_f')}</Label>
			<select class={selectClass} bind:value={f.base_type}>
				{#each BASE_TYPES as b}<option value={b.id}>{b.label}</option>{/each}
			</select>
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">{t('ui_icon')}</Label>
			<div class="flex flex-wrap gap-2">
				{#each Object.keys(BUSINESS_TYPE_ICONS) as key}
					{@const Ico = BUSINESS_TYPE_ICONS[key]}
					<button type="button" title={key} onclick={() => (f.icon = key)}
						class="flex h-10 w-10 items-center justify-center rounded-xl border transition-all {f.icon === key ? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'border-slate-200 text-slate-500 hover:border-slate-300'}">
						<Ico class="h-4 w-4" />
					</button>
				{/each}
			</div>
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{t('ui_sort_order')}</Label>
			<Input type="number" bind:value={f.sort_order} />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{t('ui_parent_type_optional')}</Label>
			<select class={selectClass} bind:value={f.parent_id}>
				<option value="">{t('ui_none_top_level')}</option>
				{#each types.filter((x) => x.id !== editingId) as p (p.id)}
					<option value={p.id}>{isBn && p.label_bn ? p.label_bn : p.label_en} ({p.slug})</option>
				{/each}
			</select>
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{t('ui_allowed_countries_comma_separated')}</Label>
			<!-- Live country list — never a hardcoded BD/GB/US set; empty selection = all countries -->
			<div class="flex flex-wrap gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 p-2">
				{#each country.countries as c (c.code)}
					{@const selected = parseCsv(f.allowed_countries_csv, true).includes(c.code)}
					<button
						type="button"
						onclick={() => {
							const cur = parseCsv(f.allowed_countries_csv, true);
							f.allowed_countries_csv = selected
								? cur.filter((x) => x !== c.code).join(', ')
								: [...cur, c.code].join(', ');
						}}
						class="px-2 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-colors {selected
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
					>
						{c.code}
					</button>
				{/each}
			</div>
			<p class="text-[10px] text-slate-400">{t('ui_empty_selection_means_all') || 'No selection = allowed in every country'}</p>
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{t('ui_allowed_cities_comma_separated')}</Label>
			<Input bind:value={f.allowed_cities_csv} placeholder="Dhaka, London (empty = all)" />
		</div>
		<div class="space-y-2 sm:col-span-2 pt-2 border-t border-slate-200 dark:border-slate-800">
			<div class="flex items-center justify-between gap-2 flex-wrap">
				<Label class="text-xs font-bold">
					{t('ui_default_merchant_menus_selected_auto_appli', { p0: f.default_menus.length })}
				</Label>
				<div class="flex gap-1.5">
					<button
						type="button"
						onclick={() => (f.default_menus = ALL_MERCHANT_MENUS.map((m) => m.key))}
						class="text-[11px] font-semibold text-[#5B4DFF] hover:underline cursor-pointer"
					>
						{t('ui_select_all')}
					</button>
					<span class="text-slate-300">|</span>
					<button
						type="button"
						onclick={() => (f.default_menus = ['live_kds', 'orders', 'menu', 'payouts', 'settings'])}
						class="text-[11px] font-semibold text-slate-500 hover:underline cursor-pointer"
					>
						{t('ui_minimal')}
					</button>
				</div>
			</div>
			<div class="grid grid-cols-2 sm:grid-cols-3 gap-1.5 max-h-52 overflow-y-auto p-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50">
				{#each ALL_MERCHANT_MENUS as m (m.key)}
					{@const checked = f.default_menus.includes(m.key)}
					<label
						class="flex items-center gap-1.5 px-2 py-1.5 rounded-lg border text-[11px] font-medium cursor-pointer transition-colors {checked
							? 'border-[#5B4DFF]/50 bg-[#5B4DFF]/10 text-[#5B4DFF] font-semibold'
							: 'border-slate-200/80 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
					>
						<input
							type="checkbox"
							{checked}
							onchange={() => toggleDefaultMenu(f, m.key)}
							class="accent-[#5B4DFF] shrink-0"
						/>
						<span class="truncate">{m.label}</span>
					</label>
				{/each}
			</div>
		</div>
	</div>
{/snippet}

<div class="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black tracking-tight">{t('ui_business_type_management')}</h1>
			<p class="mt-1 text-sm text-slate-500">
				{t('ui_types_added_here_appear_instantly_in_the_m')}
			</p>
		</div>
		<div class="flex gap-2">
			<a href="/admin/feature-management"
				class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-sm font-medium hover:bg-slate-50">
				<Sliders class="h-4 w-4" />{t('ui_menu_control')}
			</a>
			<Button onclick={openCreate} class="gap-1.5"><Plus class="h-4 w-4" />{t('ui_new_type')}</Button>
		</div>
	</div>

	<div class="flex gap-1 rounded-xl bg-slate-100 p-1 w-fit">
		<button class="rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'types' ? 'bg-white shadow-sm' : 'text-slate-500'}" onclick={() => (tab = 'types')}>
			{t('ui_all_types')} ({types.length})
		</button>
		<button class="inline-flex items-center gap-2 rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'requests' ? 'bg-white shadow-sm' : 'text-slate-500'}" onclick={() => (tab = 'requests')}>
			{t('ui_merchant_requests')}
			{#if pendingCount > 0}<span class="rounded-full bg-amber-500 px-1.5 text-[10px] font-bold text-white">{pendingCount}</span>{/if}
		</button>
	</div>

	{#if formOpen}
		<Card><CardContent class="space-y-4 p-5">
			<h2 class="font-bold">{editingId ? (t('ui_edit_business_type')) : (t('ui_new_business_type'))}</h2>
			{@render typeFields(form)}
			<div class="flex justify-end gap-2">
				<Button variant="outline" onclick={() => (formOpen = false)} disabled={saving}>{t('p4_cancel')}</Button>
				<Button onclick={saveType} disabled={saving}>{#if saving}<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />{/if}{t('minv_threshold_save')}</Button>
			</div>
		</CardContent></Card>
	{/if}

	{#if loading}
		<div class="flex justify-center py-16"><Loader2 class="h-6 w-6 animate-spin text-slate-400" /></div>
	{:else if tab === 'types'}
		<div class="grid gap-3 sm:grid-cols-2">
			{#each types as t (t.id)}
				{@const Ico = resolveBusinessTypeIcon(t.icon)}
				<Card class={t.is_active ? '' : 'opacity-60'}>
					<CardContent class="flex items-start gap-3 p-4">
						<div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]"><Ico class="h-5 w-5" /></div>
						<div class="min-w-0 flex-1">
							<div class="flex flex-wrap items-center gap-1.5">
								<span class="font-bold">{isBn && t.label_bn ? t.label_bn : t.label_en}</span>
								{#if t.is_system}<Badge variant="secondary">{i18n.t('ui_built_in')}</Badge>{/if}
								{#if !t.is_active}<Badge variant="outline">{i18n.t('inactive')}</Badge>{/if}
								{#if t.parent_id && parentLabelOf(t.parent_id)}
									<Badge variant="outline" class="border-violet-300 text-violet-700">↳ {parentLabelOf(t.parent_id)}</Badge>
								{/if}
								{#if t.allowed_countries && t.allowed_countries.length > 0}
									<Badge variant="outline" class="border-sky-300 text-sky-700">{t.allowed_countries.join(', ')}</Badge>
								{/if}
								{#if t.allowed_cities && t.allowed_cities.length > 0}
									<Badge variant="outline" class="border-amber-300 text-amber-700">{t.allowed_cities.join(', ')}</Badge>
								{/if}
								{#if t.default_menus && t.default_menus.length > 0}
									<Badge variant="outline" class="border-emerald-300 text-emerald-700">{t.default_menus.length} {i18n.t('ui_menus')}</Badge>
								{/if}
							</div>
							<p class="truncate text-xs text-slate-500">{t.slug} · {t.base_type} · {t.merchant_count} {i18n.t('ui_merchants_2')}</p>
						</div>
						<div class="flex shrink-0 gap-1">
							<Button size="sm" variant="ghost" onclick={() => openEdit(t)} title="Edit"><Pencil class="h-4 w-4" /></Button>
							<Button size="sm" variant="ghost" onclick={() => toggleActive(t)} disabled={saving}>{t.is_active ? (i18n.t('ui_hide')) : (i18n.t('ui_show'))}</Button>
							{#if !t.is_system && t.merchant_count === 0}
								<Button size="sm" variant="ghost" class="text-red-600" onclick={() => removeType(t)} title="Delete"><Trash2 class="h-4 w-4" /></Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{:else if requests.length === 0}
		<div class="flex flex-col items-center gap-2 py-16 text-slate-400"><Inbox class="h-8 w-8" /><p class="text-sm">{t('ui_no_requests_yet')}</p></div>
	{:else}
		<div class="space-y-3">
			{#each requests as r (r.id)}
				<Card>
					<CardContent class="space-y-3 p-4">
						<div class="flex flex-wrap items-start justify-between gap-2">
							<div>
								<div class="flex items-center gap-2">
									<span class="font-bold">{r.requested_name}</span>
									<Badge variant={r.status === 'pending' ? 'default' : r.status === 'approved' ? 'secondary' : 'outline'}>{r.status}</Badge>
								</div>
								<p class="text-xs text-slate-500">
									{r.business_name ?? '—'}{r.contact_phone ? ` · ${r.contact_phone}` : ''} · {fmtDate(r.created_at)}
								</p>
								{#if r.details}<p class="mt-1 text-sm text-slate-600">{r.details}</p>{/if}
								{#if r.approved_slug}<p class="mt-1 text-xs text-emerald-600">→ {r.approved_slug}</p>{/if}
								{#if r.rejection_reason}<p class="mt-1 text-xs text-red-600">{r.rejection_reason}</p>{/if}
							</div>
							{#if r.status === 'pending' && reviewing?.id !== r.id}
								<Button size="sm" onclick={() => startReview(r)}>{t('review')}</Button>
							{/if}
						</div>

						{#if reviewing?.id === r.id}
							<div class="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
								<div class="flex gap-2 text-sm">
									<button class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'new' ? 'bg-[#5B4DFF] text-white' : 'bg-white border border-slate-200'}" onclick={() => (reviewMode = 'new')}>{t('ui_create_new_type')}</button>
									<button class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'existing' ? 'bg-[#5B4DFF] text-white' : 'bg-white border border-slate-200'}" onclick={() => (reviewMode = 'existing')}>{t('ui_map_to_existing')}</button>
								</div>
								{#if reviewMode === 'new'}
									{@render typeFields(reviewForm)}
								{:else}
									<select class={selectClass} bind:value={existingSlug}>
										{#each activeTypes as t}<option value={t.slug}>{t.label_en} ({t.slug})</option>{/each}
									</select>
								{/if}
								<Input bind:value={rejectReason} placeholder={t('ui_rejection_reason_optional')} />
								<div class="flex flex-wrap justify-end gap-2">
									<Button variant="ghost" onclick={() => (reviewing = null)} disabled={saving}>{t('ui_close')}</Button>
									<Button variant="outline" class="gap-1.5 text-red-600" onclick={reject} disabled={saving}><X class="h-4 w-4" />{t('ui_reject')}</Button>
									<Button class="gap-1.5" onclick={approve} disabled={saving}><Check class="h-4 w-4" />{t('p4_approve_2')}</Button>
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
