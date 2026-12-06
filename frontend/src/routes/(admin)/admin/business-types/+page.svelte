<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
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

	const ALL_MERCHANT_MENUS: { key: string; en: string; bn: string }[] = [
		{ key: 'live_kds', en: 'Live Dashboard', bn: 'লাইভ ড্যাশবোর্ড' },
		{ key: 'kanban_kds', en: 'Kitchen / Order Board', bn: 'কিচেন / অর্ডার বোর্ড' },
		{ key: 'orders', en: 'Order History', bn: 'অর্ডার হিস্ট্রি' },
		{ key: 'book_rider', en: 'Deliveries / Rider', bn: 'ডেলিভারি / রাইডার' },
		{ key: 'menu', en: 'Menu / Products', bn: 'মেনু / প্রোডাক্ট' },
		{ key: 'prescription_vault', en: 'Prescription / Report Vault', bn: 'প্রেসক্রিপশন / রিপোর্ট ভল্ট' },
		{ key: 'dine_in', en: 'Dine-In / Bookings', bn: 'ডাইন-ইন / বুকিং' },
		{ key: 'floor_live', en: 'Live Floor', bn: 'লাইভ ফ্লোর' },
		{ key: 'floor_plan', en: 'Floor Plan & Tables', bn: 'ফ্লোর প্ল্যান ও টেবিল' },
		{ key: 'returns', en: 'Returns & Refunds', bn: 'রিটার্ন ও রিফান্ড' },
		{ key: 'subscriptions', en: 'Subscriptions / Boxes', bn: 'সাবস্ক্রিপশন ও বক্স' },
		{ key: 'inventory', en: 'Inventory & Stock', bn: 'ইনভেন্টরি ও স্টক' },
		{ key: 'import_export', en: 'Bulk Import / Export', bn: 'বাল্ক ইমপোর্ট / এক্সপোর্ট' },
		{ key: 'global_shipping', en: 'Global Shipping', bn: 'গ্লোবাল শিপিং' },
		{ key: 'reels', en: 'Reels & Live', bn: 'রিলস ও লাইভ' },
		{ key: 'ads', en: 'Sponsored Ads', bn: 'স্পন্সরড অ্যাডস' },
		{ key: 'pricing_ai', en: 'AI Pricing', bn: 'AI প্রাইসিং' },
		{ key: 'copilot', en: 'AI Copilot', bn: 'AI কোপাইলট' },
		{ key: 'promotions', en: 'Promotions & Offers', bn: 'প্রমোশন ও অফার' },
		{ key: 'analytics', en: 'Analytics', bn: 'অ্যানালিটিক্স' },
		{ key: 'payouts', en: 'Payouts & Balance', bn: 'পেআউট ও ব্যালেন্স' },
		{ key: 'reviews', en: 'Customer Reviews', bn: 'কাস্টমার রিভিউ' },
		{ key: 'staff', en: 'Staff Management', bn: 'স্টাফ ম্যানেজমেন্ট' },
		{ key: 'tutorials', en: 'Video Academy', bn: 'ভিডিও একাডেমি' },
		{ key: 'settings', en: 'Store Settings', bn: 'স্টোর সেটিংস' },
		{ key: 'support', en: 'Partner Support', bn: 'পার্টনার সাপোর্ট' },
		{ key: 'onboarding', en: 'Onboarding Profile', bn: 'অনবোর্ডিং প্রোফাইল' }
	];

	function toggleDefaultMenu(f: TypeForm, key: string) {
		if (f.default_menus.includes(key)) {
			f.default_menus = f.default_menus.filter((k) => k !== key);
		} else {
			f.default_menus = [...f.default_menus, key];
		}
	}

	const BASE_TYPES = [
		{ id: 'restaurant', en: 'Restaurant-style (KDS, dine-in, menu)', bn: 'রেস্তোরাঁ ধরন (KDS, ডাইন-ইন, মেনু)' },
		{ id: 'cloud_kitchen', en: 'Cloud kitchen (delivery only)', bn: 'ক্লাউড কিচেন (শুধু ডেলিভারি)' },
		{ id: 'grocery_mart', en: 'Grocery / retail (products & stock)', bn: 'গ্রোসারি / রিটেইল (পণ্য ও স্টক)' },
		{ id: 'pharmacy', en: 'Pharmacy (prescriptions)', bn: 'ফার্মেসি (প্রেসক্রিপশন)' }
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
			toast.error(e?.message || (isBn ? 'লোড করা যায়নি' : 'Failed to load'));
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
			toast.error(e?.message || (isBn ? 'ব্যর্থ হয়েছে' : 'Action failed'));
			return false;
		} finally {
			saving = false;
		}
	}

	async function saveType() {
		if (form.label_en.trim().length < 2) {
			toast.error(isBn ? 'ইংরেজি নাম দিন' : 'English name is required');
			return;
		}
		const payload = buildTypePayload(form);
		const ok = await run(
			() => (editingId ? api.put(`/admin/business-types/${editingId}`, payload) : api.post('/admin/business-types', payload)),
			editingId ? (isBn ? 'আপডেট হয়েছে' : 'Business type updated') : (isBn ? 'নতুন টাইপ যোগ হয়েছে' : 'Business type created')
		);
		if (ok) formOpen = false;
	}

	const toggleActive = (t: AdminBusinessType) =>
		run(() => api.put(`/admin/business-types/${t.id}`, { is_active: !t.is_active }),
			t.is_active ? (isBn ? 'নিষ্ক্রিয় করা হয়েছে' : 'Deactivated') : (isBn ? 'সক্রিয় করা হয়েছে' : 'Activated'));

	async function removeType(t: AdminBusinessType) {
		if (!confirm(isBn ? `"${t.label_en}" মুছে ফেলবেন?` : `Delete "${t.label_en}"? This cannot be undone.`)) return;
		await run(() => api.delete(`/admin/business-types/${t.id}`), isBn ? 'মুছে ফেলা হয়েছে' : 'Deleted');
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
			isBn ? 'অনুমোদন হয়েছে, মার্চেন্ট আপডেট হয়েছে' : 'Approved — merchant moved to the new type'
		);
		if (ok) reviewing = null;
	}

	async function reject() {
		if (!reviewing) return;
		const ok = await run(
			() => api.post(`/admin/business-type-requests/${reviewing!.id}/reject`, { reason: rejectReason }),
			isBn ? 'প্রত্যাখ্যান করা হয়েছে' : 'Request rejected'
		);
		if (ok) reviewing = null;
	}

	const fmtDate = (iso: string) => new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-GB', { day: 'numeric', month: 'short', year: 'numeric' });

	onMount(loadAll);
</script>

<svelte:head><title>{isBn ? 'বিজনেস টাইপ' : 'Business Types'} | Admin</title></svelte:head>

{#snippet typeFields(f: TypeForm)}
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'নাম (English)' : 'Name (English)'} *</Label>
			<Input bind:value={f.label_en} maxlength={80} placeholder="Bakery" />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'নাম (বাংলা)' : 'Name (Bangla)'}</Label>
			<Input bind:value={f.label_bn} maxlength={80} placeholder="বেকারি" />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'বিবরণ (English)' : 'Description (English)'}</Label>
			<Input bind:value={f.description_en} maxlength={160} />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'বিবরণ (বাংলা)' : 'Description (Bangla)'}</Label>
			<Input bind:value={f.description_bn} maxlength={160} />
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">{isBn ? 'প্যানেল আচরণ (মেনু ও ফিচার এখান থেকে কপি হবে)' : 'Panel behaviour (menu & features are copied from this preset)'}</Label>
			<select class={selectClass} bind:value={f.base_type}>
				{#each BASE_TYPES as b}<option value={b.id}>{isBn ? b.bn : b.en}</option>{/each}
			</select>
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label class="text-xs font-semibold">{isBn ? 'আইকন' : 'Icon'}</Label>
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
			<Label class="text-xs font-semibold">{isBn ? 'ক্রম' : 'Sort order'}</Label>
			<Input type="number" bind:value={f.sort_order} />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'প্যারেন্ট টাইপ (ঐচ্ছিক)' : 'Parent type (optional)'}</Label>
			<select class={selectClass} bind:value={f.parent_id}>
				<option value="">{isBn ? 'কোনোটি নয় (টপ-লেভেল)' : 'None (Top-level)'}</option>
				{#each types.filter((x) => x.id !== editingId) as p (p.id)}
					<option value={p.id}>{isBn && p.label_bn ? p.label_bn : p.label_en} ({p.slug})</option>
				{/each}
			</select>
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'অনুমোদিত দেশ (কমা-সেপারেটেড)' : 'Allowed countries (comma-separated)'}</Label>
			<Input bind:value={f.allowed_countries_csv} placeholder="BD, GB, US (empty = all)" />
		</div>
		<div class="space-y-1.5">
			<Label class="text-xs font-semibold">{isBn ? 'অনুমোদিত শহর (কমা-সেপারেটেড)' : 'Allowed cities (comma-separated)'}</Label>
			<Input bind:value={f.allowed_cities_csv} placeholder="Dhaka, London (empty = all)" />
		</div>
		<div class="space-y-2 sm:col-span-2 pt-2 border-t border-slate-200 dark:border-slate-800">
			<div class="flex items-center justify-between gap-2 flex-wrap">
				<Label class="text-xs font-bold">
					{isBn
						? `বাই-ডিফল্ট মার্চেন্ট মেনু (${f.default_menus.length}টি সিলেক্টেড — অ্যাডমিন চাইলে যেকোনো সময় বদলাতে পারবেন)`
						: `Default Merchant Menus (${f.default_menus.length} selected — auto-applied to all merchants of this type)`}
				</Label>
				<div class="flex gap-1.5">
					<button
						type="button"
						onclick={() => (f.default_menus = ALL_MERCHANT_MENUS.map((m) => m.key))}
						class="text-[11px] font-semibold text-[#5B4DFF] hover:underline cursor-pointer"
					>
						{isBn ? 'সব সিলেক্ট' : 'Select all'}
					</button>
					<span class="text-slate-300">|</span>
					<button
						type="button"
						onclick={() => (f.default_menus = ['live_kds', 'orders', 'menu', 'payouts', 'settings'])}
						class="text-[11px] font-semibold text-slate-500 hover:underline cursor-pointer"
					>
						{isBn ? 'শুধু বেসিক' : 'Minimal'}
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
						<span class="truncate">{isBn ? m.bn : m.en}</span>
					</label>
				{/each}
			</div>
		</div>
	</div>
{/snippet}

<div class="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black tracking-tight">{isBn ? 'বিজনেস টাইপ ম্যানেজমেন্ট' : 'Business Type Management'}</h1>
			<p class="mt-1 text-sm text-slate-500">
				{isBn
					? 'এখানে যোগ করা টাইপ সাথে সাথে মার্চেন্ট রেজিস্ট্রেশন ড্রপডাউনে দেখা যাবে।'
					: 'Types added here appear instantly in the merchant registration dropdown.'}
			</p>
		</div>
		<div class="flex gap-2">
			<a href="/admin/feature-management"
				class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-sm font-medium hover:bg-slate-50">
				<Sliders class="h-4 w-4" />{isBn ? 'মেনু কন্ট্রোল' : 'Menu control'}
			</a>
			<Button onclick={openCreate} class="gap-1.5"><Plus class="h-4 w-4" />{isBn ? 'নতুন টাইপ' : 'New type'}</Button>
		</div>
	</div>

	<div class="flex gap-1 rounded-xl bg-slate-100 p-1 w-fit">
		<button class="rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'types' ? 'bg-white shadow-sm' : 'text-slate-500'}" onclick={() => (tab = 'types')}>
			{isBn ? 'সব টাইপ' : 'All types'} ({types.length})
		</button>
		<button class="inline-flex items-center gap-2 rounded-lg px-4 py-1.5 text-sm font-semibold transition-all {tab === 'requests' ? 'bg-white shadow-sm' : 'text-slate-500'}" onclick={() => (tab = 'requests')}>
			{isBn ? 'মার্চেন্ট আবেদন' : 'Merchant requests'}
			{#if pendingCount > 0}<span class="rounded-full bg-amber-500 px-1.5 text-[10px] font-bold text-white">{pendingCount}</span>{/if}
		</button>
	</div>

	{#if formOpen}
		<Card><CardContent class="space-y-4 p-5">
			<h2 class="font-bold">{editingId ? (isBn ? 'টাইপ এডিট' : 'Edit business type') : (isBn ? 'নতুন বিজনেস টাইপ' : 'New business type')}</h2>
			{@render typeFields(form)}
			<div class="flex justify-end gap-2">
				<Button variant="outline" onclick={() => (formOpen = false)} disabled={saving}>{isBn ? 'বাতিল' : 'Cancel'}</Button>
				<Button onclick={saveType} disabled={saving}>{#if saving}<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />{/if}{isBn ? 'সেভ' : 'Save'}</Button>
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
								{#if t.is_system}<Badge variant="secondary">{isBn ? 'বিল্ট-ইন' : 'Built-in'}</Badge>{/if}
								{#if !t.is_active}<Badge variant="outline">{isBn ? 'নিষ্ক্রিয়' : 'Inactive'}</Badge>{/if}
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
									<Badge variant="outline" class="border-emerald-300 text-emerald-700">{t.default_menus.length} {isBn ? 'মেনু' : 'menus'}</Badge>
								{/if}
							</div>
							<p class="truncate text-xs text-slate-500">{t.slug} · {t.base_type} · {t.merchant_count} {isBn ? 'মার্চেন্ট' : 'merchants'}</p>
						</div>
						<div class="flex shrink-0 gap-1">
							<Button size="sm" variant="ghost" onclick={() => openEdit(t)} title="Edit"><Pencil class="h-4 w-4" /></Button>
							<Button size="sm" variant="ghost" onclick={() => toggleActive(t)} disabled={saving}>{t.is_active ? (isBn ? 'বন্ধ' : 'Hide') : (isBn ? 'চালু' : 'Show')}</Button>
							{#if !t.is_system && t.merchant_count === 0}
								<Button size="sm" variant="ghost" class="text-red-600" onclick={() => removeType(t)} title="Delete"><Trash2 class="h-4 w-4" /></Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{:else if requests.length === 0}
		<div class="flex flex-col items-center gap-2 py-16 text-slate-400"><Inbox class="h-8 w-8" /><p class="text-sm">{isBn ? 'কোনো আবেদন নেই' : 'No requests yet'}</p></div>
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
								<Button size="sm" onclick={() => startReview(r)}>{isBn ? 'রিভিউ' : 'Review'}</Button>
							{/if}
						</div>

						{#if reviewing?.id === r.id}
							<div class="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
								<div class="flex gap-2 text-sm">
									<button class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'new' ? 'bg-[#5B4DFF] text-white' : 'bg-white border border-slate-200'}" onclick={() => (reviewMode = 'new')}>{isBn ? 'নতুন টাইপ বানান' : 'Create new type'}</button>
									<button class="rounded-lg px-3 py-1 font-semibold {reviewMode === 'existing' ? 'bg-[#5B4DFF] text-white' : 'bg-white border border-slate-200'}" onclick={() => (reviewMode = 'existing')}>{isBn ? 'বিদ্যমান টাইপে মেলান' : 'Map to existing'}</button>
								</div>
								{#if reviewMode === 'new'}
									{@render typeFields(reviewForm)}
								{:else}
									<select class={selectClass} bind:value={existingSlug}>
										{#each activeTypes as t}<option value={t.slug}>{t.label_en} ({t.slug})</option>{/each}
									</select>
								{/if}
								<Input bind:value={rejectReason} placeholder={isBn ? 'প্রত্যাখ্যানের কারণ (ঐচ্ছিক)' : 'Rejection reason (optional)'} />
								<div class="flex flex-wrap justify-end gap-2">
									<Button variant="ghost" onclick={() => (reviewing = null)} disabled={saving}>{isBn ? 'বন্ধ' : 'Close'}</Button>
									<Button variant="outline" class="gap-1.5 text-red-600" onclick={reject} disabled={saving}><X class="h-4 w-4" />{isBn ? 'প্রত্যাখ্যান' : 'Reject'}</Button>
									<Button class="gap-1.5" onclick={approve} disabled={saving}><Check class="h-4 w-4" />{isBn ? 'অনুমোদন' : 'Approve'}</Button>
								</div>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
