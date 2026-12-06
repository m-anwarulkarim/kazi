<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { VERTICALS_CATALOG, VERTICAL_SLUGS, type VerticalOffer } from '$lib/config/verticals-catalog';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import OfferFormModal from './_components/OfferFormModal.svelte';
	import PrescriptionModal from './_components/PrescriptionModal.svelte';
	import {
		Sparkles,
		Plus,
		Search,
		Pencil,
		Trash2,
		RefreshCw,
		Loader2,
		Stethoscope,
		QrCode,
		ToggleLeft,
		ToggleRight,
		Star
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let activeTab = $state<'offers' | 'bookings' | 'doc_builder'>('offers');

	// Document Requirement Form Builder state
	interface DocField {
		id: string;
		label: string;
		label_bn: string;
		type: 'text' | 'number' | 'datetime' | 'file';
		required: boolean;
	}
	interface DocRule {
		vertical: string;
		country: string;
		fields: DocField[];
	}
	let docRules = $state<DocRule[]>([]);
	let docVertical = $state('pharmacy');
	let docCountry = $state('GB');
	let savingDocs = $state(false);

	// Country & Vertical Visibility Control (Admin can enable/disable/edit/delete per country)
	interface VisibilityRule {
		id: string;
		vertical: string;
		country: string;
		enabled: boolean;
		note?: string;
	}
	let visRules = $state<VisibilityRule[]>([]);
	let savingVis = $state(false);
	let rxAuditLogs = $state<Array<{ id: string; order_id: string; edited_by_name: string; action_type: string; old_text: string; new_text: string; reason: string; created_at: string }>>([]);

	function addVisRule() {
		visRules = [
			...visRules,
			{ id: `vis_${Date.now()}`, vertical: 'pharmacy', country: 'GB', enabled: true, note: '' }
		];
	}

	async function saveVisRules() {
		savingVis = true;
		try {
			const res = await api.put('/admin/vertical-visibility', { rules: visRules });
			if (res.success) {
				toast.success(isBn ? 'ভিজিবিলিটি রুলস সেভ হয়েছে' : 'Visibility rules saved');
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error('Server error');
		} finally {
			savingVis = false;
		}
	}

	const activeDocFields = $derived.by(() => {
		const found = docRules.find((r) => r.vertical === docVertical && r.country === docCountry);
		return found ? found.fields : [];
	});

	function ensureActiveDocRule(): DocRule {
		let found = docRules.find((r) => r.vertical === docVertical && r.country === docCountry);
		if (!found) {
			found = { vertical: docVertical, country: docCountry, fields: [] };
			docRules = [...docRules, found];
		}
		return found;
	}

	function addDocField(type: DocField['type'] = 'text') {
		const rule = ensureActiveDocRule();
		const next: DocField = {
			id: `fld_${Date.now()}`,
			label: type === 'file' ? 'License / Document Upload' : type === 'number' ? 'Registration Number' : type === 'datetime' ? 'Expiry Date' : 'Document Title',
			label_bn: type === 'file' ? 'ডকুমেন্ট আপলোড' : type === 'number' ? 'রেজিস্ট্রেশন নাম্বার' : type === 'datetime' ? 'মেয়াদের তারিখ' : 'ডকুমেন্টের নাম',
			type,
			required: true
		};
		docRules = docRules.map((r) =>
			r.vertical === docVertical && r.country === docCountry ? { ...r, fields: [...rule.fields, next] } : r
		);
	}

	function removeDocField(fieldId: string) {
		docRules = docRules.map((r) =>
			r.vertical === docVertical && r.country === docCountry
				? { ...r, fields: r.fields.filter((f) => f.id !== fieldId) }
				: r
		);
	}

	async function saveDocRequirements() {
		savingDocs = true;
		try {
			const res = await api.put('/admin/document-requirements', { rules: docRules });
			if (res.success) {
				toast.success(isBn ? 'ডকুমেন্ট রিকোয়ারমেন্ট সেভ হয়েছে' : 'Document requirements saved');
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error('Server error');
		} finally {
			savingDocs = false;
		}
	}
	let filterVertical = $state('all');
	let filterStatus = $state('all');
	let searchQuery = $state('');

	let offers = $state<VerticalOffer[]>([]);
	let bookings = $state<any[]>([]);
	let loading = $state(true);

	// Modals state
	let offerModalOpen = $state(false);
	let editingOffer = $state<VerticalOffer | null>(null);
	let savingOffer = $state(false);
	let deleteTarget = $state<VerticalOffer | null>(null);
	let deleting = $state(false);

	let rxOpen = $state(false);
	let rxBooking = $state<any>(null);
	let savingRx = $state(false);

	async function loadAll() {
		loading = true;
		try {
			const vParam = filterVertical !== 'all' ? `&vertical=${filterVertical}` : '';
			const [offRes, bkRes, docRes, visRes, logRes] = await Promise.all([
				api.get<VerticalOffer[]>(`/admin/verticals/offers?q=${encodeURIComponent(searchQuery)}${vParam}`),
				api.get<any[]>(`/admin/verticals/bookings?q=${encodeURIComponent(searchQuery)}${vParam}${filterStatus !== 'all' ? `&status=${filterStatus}` : ''}`),
				api.get<{ rules?: DocRule[] }>('/admin/document-requirements').catch(() => ({ success: false, data: null })),
				api.get<{ rules?: VisibilityRule[] }>('/admin/vertical-visibility').catch(() => ({ success: false, data: null })),
				api.get<any[]>('/admin/pharmacy/prescription-logs').catch(() => ({ success: false, data: [] }))
			]);
			offers = offRes.success && Array.isArray(offRes.data) ? offRes.data : [];
			bookings = bkRes.success && Array.isArray(bkRes.data) ? bkRes.data : [];
			if (docRes.success && docRes.data && Array.isArray(docRes.data.rules)) {
				docRules = docRes.data.rules;
			}
			if (visRes.success && visRes.data && Array.isArray(visRes.data.rules)) {
				visRules = visRes.data.rules;
			}
			if (logRes.success && Array.isArray(logRes.data)) {
				rxAuditLogs = logRes.data;
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load data');
		} finally {
			loading = false;
		}
	}

	function openCreateModal() {
		editingOffer = null;
		offerModalOpen = true;
	}

	function openEditModal(offer: VerticalOffer) {
		editingOffer = offer;
		offerModalOpen = true;
	}

	async function handleSaveOffer(payload: Record<string, any>, editId?: string) {
		savingOffer = true;
		try {
			const res = editId
				? await api.put(`/admin/verticals/offers/${editId}`, payload)
				: await api.post('/admin/verticals/offers', payload);
			if (res.success) {
				toast.success(editId ? (isBn ? 'অফার আপডেট হয়েছে' : 'Offer updated') : (isBn ? 'নতুন অফার তৈরি হয়েছে' : 'Offer created'));
				offerModalOpen = false;
				editingOffer = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Save failed');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Save failed');
		} finally {
			savingOffer = false;
		}
	}

	async function toggleOfferActive(offer: VerticalOffer) {
		const next = !offer.is_active;
		const res = await api.patch(`/admin/verticals/offers/${offer.id}/status`, { is_active: next });
		if (res.success) {
			offer.is_active = next;
			toast.success(next ? (isBn ? 'অফার সক্রিয় করা হয়েছে' : 'Offer activated') : (isBn ? 'অফার পজ করা হয়েছে' : 'Offer paused'));
		}
	}

	async function confirmDeleteOffer() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/verticals/offers/${deleteTarget.id}`);
			if (res.success) {
				toast.success(isBn ? 'অফার ডিলিট হয়েছে' : 'Offer deleted');
				deleteTarget = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Delete failed');
			}
		} finally {
			deleting = false;
		}
	}

	async function updateBookingStatus(bookingId: string, status: string) {
		const res = await api.put(`/admin/verticals/bookings/${bookingId}/status`, { status });
		if (res.success) {
			toast.success(isBn ? `স্ট্যাটাস "${status}" এ আপডেট হয়েছে` : `Status updated to ${status}`);
			await loadAll();
		} else {
			toast.error(res.error || 'Status update failed');
		}
	}

	async function handleSavePrescription(bookingId: string, payload: Record<string, any>) {
		savingRx = true;
		try {
			const res = await api.put(`/admin/verticals/bookings/${bookingId}/prescription`, payload);
			if (res.success) {
				toast.success(isBn ? 'ই-প্রেসক্রিপশন সেভ হয়েছে' : 'E-Prescription saved');
				rxOpen = false;
				rxBooking = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to save prescription');
			}
		} finally {
			savingRx = false;
		}
	}

	onMount(() => {
		const vq = page.url.searchParams.get('vertical');
		if (vq && VERTICALS_CATALOG[vq]) {
			filterVertical = vq;
		}
		loadAll();
	});
</script>

<svelte:head>
	<title>{isBn ? 'সার্ভিস ভার্টিক্যালস ম্যানেজার | KAZI Admin' : 'Service Verticals Manager | KAZI Admin'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Sparkles class="w-5 h-5" />
				</span>
				<span>{isBn ? 'সুপারঅ্যাপ সার্ভিস ভার্টিক্যালস ও বুকিং' : 'SuperApp Verticals & Bookings Manager'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{isBn
					? '৮টি সার্ভিসের (হোম, বিউটি, লন্ড্রি, টেলিহেলথ, ট্রাভেল, ট্রান্সপোর্ট, ইভেন্ট ও চ্যারিটি) অফার ও রিয়েল বুকিং নিয়ন্ত্রণ করুন।'
					: 'Manage live service offers, interactive seat capacities, telehealth prescriptions, and customer bookings.'}
			</p>
		</div>

		<div class="flex items-center gap-2 shrink-0">
			<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl h-10 text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
			<Button size="sm" onclick={openCreateModal} class="rounded-xl h-10 px-4 bg-[#5B4DFF] hover:bg-[#4b3df0] text-white text-xs font-bold cursor-pointer shadow-xs">
				<Plus class="w-4 h-4 mr-1.5" />
				{isBn ? 'নতুন অফার যোগ করুন' : 'Add Service Offer'}
			</Button>
		</div>
	</div>

	<!-- Top KPI Summary Strip -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 font-medium">{isBn ? 'মোট সার্ভিস অফার' : 'Total Offers'}</p>
				<p class="text-2xl font-black text-slate-900 mt-1">{offers.length}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 font-medium">{isBn ? 'সক্রিয় (Live)' : 'Active Live'}</p>
				<p class="text-2xl font-black text-emerald-600 mt-1">{offers.filter((o) => o.is_active).length}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 font-medium">{isBn ? 'মোট বুকিং' : 'Total Bookings'}</p>
				<p class="text-2xl font-black text-[#5B4DFF] mt-1">{bookings.length}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 font-medium">{isBn ? 'মোট বুকিং ভ্যালু' : 'Gross Bookings Value'}</p>
				<p class="text-2xl font-black text-slate-900 mt-1 font-mono">
					৳{Math.round(bookings.filter((b) => b.status !== 'cancelled').reduce((s, b) => s + Number(b.amount_paisa || 0), 0) / 100).toLocaleString()}
				</p>
			</CardContent>
		</Card>
	</div>

	<!-- Tabs + Vertical Filters -->
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 bg-white p-4 rounded-2xl border border-slate-200/80">
		<div class="flex items-center gap-2">
			<button
				type="button"
				onclick={() => (activeTab = 'offers')}
				class={`px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all ${
					activeTab === 'offers' ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600'
				}`}
			>
				{isBn ? `অফার ক্যাটালগ (${offers.length})` : `Offers Catalog (${offers.length})`}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'bookings')}
				class={`px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all ${
					activeTab === 'bookings' ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600'
				}`}
			>
				{isBn ? `কাস্টমার বুকিং ও Rx (${bookings.length})` : `Customer Bookings & Rx (${bookings.length})`}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'doc_builder')}
				class={`px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all ${
					activeTab === 'doc_builder' ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600'
				}`}
			>
				{isBn ? 'ডকুমেন্ট ফর্ম বিল্ডার' : 'Document Form Builder'}
			</button>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<select
				bind:value={filterVertical}
				onchange={loadAll}
				class="h-9 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-bold"
			>
				<option value="all">{isBn ? 'সব ৮টি ভার্টিক্যাল' : 'All 8 Verticals'}</option>
				{#each VERTICAL_SLUGS as slug}
					<option value={slug}>{isBn ? VERTICALS_CATALOG[slug].titleBn : VERTICALS_CATALOG[slug].title}</option>
				{/each}
			</select>

			{#if activeTab === 'bookings'}
				<select
					bind:value={filterStatus}
					onchange={loadAll}
					class="h-9 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-bold"
				>
					<option value="all">{isBn ? 'সব স্ট্যাটাস' : 'All Statuses'}</option>
					<option value="confirmed">Confirmed</option>
					<option value="in_progress">In Progress</option>
					<option value="completed">Completed</option>
					<option value="cancelled">Cancelled</option>
				</select>
			{/if}

			<div class="relative">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<input
					bind:value={searchQuery}
					onkeydown={(e) => e.key === 'Enter' && loadAll()}
					placeholder={isBn ? 'সার্চ করুন...' : 'Search...'}
					class="h-9 pl-8 pr-3 rounded-xl border border-slate-200 text-xs w-44 sm:w-56"
				/>
			</div>
		</div>
	</div>

	{#if loading}
		<div class="py-20 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
		</div>
	{:else if activeTab === 'offers'}
		{#if offers.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300">
				<CardContent class="p-12 text-center space-y-3">
					<p class="text-base font-black text-slate-800">{isBn ? 'কোনো সার্ভিস অফার নেই' : 'No service offers yet'}</p>
					<p class="text-xs text-slate-500 max-w-md mx-auto">
						{isBn ? 'পাবলিক সার্ভিস পেজে প্রদর্শন করতে উপরের বাটনে ক্লিক করে প্রথম অফার যোগ করুন।' : 'Add your first verified provider/offer to go live on public SuperApp service pages.'}
					</p>
					<Button size="sm" onclick={openCreateModal} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
						<Plus class="w-3.5 h-3.5 mr-1.5" />
						{isBn ? 'অফার তৈরি করুন' : 'Create First Offer'}
					</Button>
				</CardContent>
			</Card>
		{:else}
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
				{#each offers as offer (offer.id)}
					{@const cfg = VERTICALS_CATALOG[offer.vertical]}
					<Card class="rounded-2xl border-slate-200/80 overflow-hidden bg-white">
						<CardContent class="p-4 space-y-3">
							<div class="flex items-start justify-between gap-2">
								<div class="flex items-center gap-2.5 min-w-0">
									{#if offer.image_url}
										<img src={mediaUrl(offer.image_url)} alt={offer.title} class="w-12 h-12 rounded-xl object-cover shrink-0 border border-slate-200" />
									{:else}
										<div class="w-12 h-12 rounded-xl bg-slate-100 flex items-center justify-center text-[#5B4DFF] shrink-0">
											<Sparkles class="w-5 h-5" />
										</div>
									{/if}
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<Badge class="bg-indigo-50 text-[#5B4DFF] border-indigo-200 text-[10px] font-bold">{offer.vertical}</Badge>
											<Badge class="bg-slate-100 text-slate-600 text-[10px]">{offer.category}</Badge>
										</div>
										<h3 class="font-bold text-sm text-slate-900 truncate mt-1">{offer.title}</h3>
										<p class="text-[11px] text-slate-500 truncate">{offer.provider_name}</p>
									</div>
								</div>
								<span class="font-mono font-black text-base text-emerald-600 shrink-0">৳{offer.price_bdt.toLocaleString()}</span>
							</div>

							<div class="flex items-center justify-between text-[11px] text-slate-500 pt-2 border-t border-slate-100">
								<span>{isBn ? `বুকিং: ${offer.bookings_count}` : `Bookings: ${offer.bookings_count}`}</span>
								{#if offer.total_capacity}
									<span>{isBn ? `সিট/স্লট: ${offer.remaining_capacity ?? offer.total_capacity}/${offer.total_capacity}` : `Slots: ${offer.remaining_capacity ?? offer.total_capacity}/${offer.total_capacity}`}</span>
								{/if}
								<span class="inline-flex items-center gap-1">
									{#if offer.rating_count > 0}
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500 shrink-0" />
										<span>{Number(offer.rating_avg).toFixed(1)}</span>
									{:else}
										No reviews
									{/if}
								</span>
							</div>

							<div class="flex items-center justify-between gap-2 pt-1">
								<button
									type="button"
									onclick={() => toggleOfferActive(offer)}
									class={`inline-flex items-center gap-1 text-xs font-bold cursor-pointer ${offer.is_active ? 'text-emerald-600' : 'text-slate-400'}`}
								>
									{#if offer.is_active}<ToggleRight class="w-5 h-5" /> Active{:else}<ToggleLeft class="w-5 h-5" /> Paused{/if}
								</button>

								<div class="flex items-center gap-1.5">
									<Button variant="outline" size="sm" onclick={() => openEditModal(offer)} class="h-8 rounded-lg text-xs font-bold cursor-pointer">
										<Pencil class="w-3.5 h-3.5 mr-1" /> Edit
									</Button>
									<Button variant="ghost" size="sm" onclick={() => (deleteTarget = offer)} class="h-8 rounded-lg text-xs font-bold text-rose-600 hover:bg-rose-50 cursor-pointer">
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else if activeTab === 'bookings'}
		<!-- Bookings List (Responsive Cards & Table) -->
		{#if bookings.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300">
				<CardContent class="p-12 text-center text-xs text-slate-500">
					{isBn ? 'কোনো বুকিং এখনো পাওয়া যায়নি।' : 'No vertical service bookings found.'}
				</CardContent>
			</Card>
		{:else}
			<div class="space-y-3">
				{#each bookings as b (b.id)}
					<Card class="rounded-2xl border-slate-200/80 bg-white">
						<CardContent class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4 text-xs">
							<div class="space-y-1 min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] text-[10px] font-bold">{b.vertical}</Badge>
									<span class="font-mono font-black text-slate-900">#{b.booking_number}</span>
									<span class="font-bold text-slate-800">{b.service_title}</span>
									{#if b.ticket_code}
										<Badge class="bg-slate-100 text-slate-700 font-mono text-[10px]">
											<QrCode class="w-3 h-3 mr-1" /> {b.ticket_code}
										</Badge>
									{/if}
									{#if b.seat_labels?.length > 0}
										<Badge class="bg-amber-50 text-amber-800 border-amber-200 text-[10px]">
											Seats: {b.seat_labels.join(', ')}
										</Badge>
									{/if}
								</div>
								<p class="text-[11px] text-slate-500">
									<strong>{b.customer_name}</strong> ({b.customer_phone || 'N/A'}) • {b.provider_name || ''} • ৳{((b.amount_paisa || 0) / 100).toLocaleString()} ({b.payment_method} / {b.payment_status})
								</p>
								{#if b.address}
									<p class="text-[11px] text-slate-400 truncate">{b.address}</p>
								{/if}
							</div>

							<div class="flex flex-wrap items-center gap-2 shrink-0">
								{#if b.vertical === 'telehealth' && b.status !== 'cancelled'}
									<Button
										size="sm"
										variant="outline"
										onclick={() => {
											rxBooking = b;
											rxOpen = true;
										}}
										class="h-8 rounded-lg text-[11px] font-bold text-emerald-700 border-emerald-200 cursor-pointer"
									>
										<Stethoscope class="w-3.5 h-3.5 mr-1" />
										{b.diagnosis ? (isBn ? 'Rx আপডেট' : 'Edit Rx') : (isBn ? 'Rx লিখুন' : 'Write Rx')}
									</Button>
								{/if}

								<select
									value={b.status}
									onchange={(e) => updateBookingStatus(b.id, (e.target as HTMLSelectElement).value)}
									class="h-8 px-2.5 rounded-lg border border-slate-200 bg-slate-50 text-[11px] font-bold"
								>
									<option value="confirmed">Confirmed</option>
									<option value="in_progress">In Progress</option>
									<option value="completed">Completed</option>
									<option value="cancelled">Cancelled (Refund if Wallet)</option>
								</select>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>
		{/if}
	{:else if activeTab === 'doc_builder'}
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-6 space-y-5">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4">
					<div>
						<h2 class="text-base font-black text-slate-900">
							{isBn ? 'ভার্টিকেল ও এলাকাভিত্তিক ডকুমেন্ট ফর্ম বিল্ডার' : 'Vertical & Area Document Requirement Builder'}
						</h2>
						<p class="text-xs text-slate-500 mt-0.5">
							{isBn ? 'টেক্সট, নিউমেরিক, ডেট/টাইম ও ফাইল ফিল্ড যোগ করে প্রতিটি ভার্টিকেল ও দেশের জন্য ডকুমেন্ট রিকোয়ারমেন্ট সেট করুন।' : 'Configure text, numeric, date/time, and file upload fields per vertical and country.'}
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<select bind:value={docVertical} class="h-9 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-bold">
							<option value="restaurant">Restaurant / Food</option>
							<option value="pharmacy">Pharmacy</option>
							<option value="grocery">Grocery / Mart</option>
							<option value="rider">Rider / Driver</option>
							<option value="telehealth">Telehealth</option>
						</select>
						<select bind:value={docCountry} class="h-9 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-bold">
							<option value="BD">BD (Bangladesh)</option>
							<option value="GB">GB (United Kingdom)</option>
							<option value="US">US (United States)</option>
							<option value="ALL">ALL (Global Default)</option>
						</select>
						<Button size="sm" onclick={saveDocRequirements} disabled={savingDocs} class="rounded-xl h-9 px-4 bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
							{savingDocs ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : (isBn ? 'ফর্ম সেভ করুন' : 'Save Form')}
						</Button>
					</div>
				</div>

				<div class="flex flex-wrap gap-2">
					<Button variant="outline" size="sm" onclick={() => addDocField('text')} class="rounded-xl text-xs font-bold cursor-pointer">+ Text Box</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('number')} class="rounded-xl text-xs font-bold cursor-pointer">+ Numeric Box</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('datetime')} class="rounded-xl text-xs font-bold cursor-pointer">+ Date / Time</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('file')} class="rounded-xl text-xs font-bold cursor-pointer">+ File Upload</Button>
				</div>

				{#if activeDocFields.length === 0}
					<div class="p-8 rounded-2xl border border-dashed border-slate-200 text-center text-xs text-slate-400">
						{isBn ? 'এই ভার্টিকেল ও দেশের জন্য এখনো কোনো ডকুমেন্ট ফিল্ড যোগ করা হয়নি। উপরের বাটন থেকে ফিল্ড যোগ করুন।' : 'No fields configured for this vertical & country yet. Use the buttons above to add fields.'}
					</div>
				{:else}
					<div class="space-y-2.5">
						{#each activeDocFields as fld (fld.id)}
							<div class="grid grid-cols-1 sm:grid-cols-5 gap-2 items-center p-3 rounded-xl bg-slate-50 border border-slate-200">
								<input bind:value={fld.label} placeholder="Field Label (EN)" class="h-9 px-2.5 rounded-lg border border-slate-200 bg-white text-xs font-semibold" />
								<input bind:value={fld.label_bn} placeholder="Field Label (BN)" class="h-9 px-2.5 rounded-lg border border-slate-200 bg-white text-xs" />
								<select bind:value={fld.type} class="h-9 px-2 rounded-lg border border-slate-200 bg-white text-xs font-bold">
									<option value="text">Text</option>
									<option value="number">Numeric</option>
									<option value="datetime">Date / Time</option>
									<option value="file">File Upload</option>
								</select>
								<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer">
									<input type="checkbox" bind:checked={fld.required} />
									<span>{isBn ? 'বাধ্যতামূলক' : 'Required'}</span>
								</label>
								<div class="flex justify-end">
									<Button variant="ghost" size="sm" onclick={() => removeDocField(fld.id)} class="text-rose-600 text-xs font-bold cursor-pointer">
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>

		<!-- Country & Vertical Visibility Control -->
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-6 space-y-4">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-3">
					<div>
						<h3 class="text-base font-black text-slate-900">
							{isBn ? 'দেশ ও সার্ভিস ভিজিবিলিটি কন্ট্রোল (চালু/বন্ধ)' : 'Country & Service Visibility Control (ON/OFF)'}
						</h3>
						<p class="text-xs text-slate-500 mt-0.5">
							{isBn ? 'ডিফল্টভাবে সব সার্ভিস সব দেশে চালু থাকে। এখান থেকে যেকোনো দেশের জন্য যেকোনো সার্ভিস (যেমন ফার্মেসি) বন্ধ, চালু, এডিট বা ডিলিট করতে পারবেন।' : 'All services display everywhere by default. Toggle, edit, or delete country-specific visibility rules here.'}
						</p>
					</div>
					<div class="flex gap-2">
						<Button variant="outline" size="sm" onclick={addVisRule} class="rounded-xl text-xs font-bold cursor-pointer">
							+ {isBn ? 'রুল যোগ করুন' : 'Add Rule'}
						</Button>
						<Button size="sm" onclick={saveVisRules} disabled={savingVis} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
							{savingVis ? '...' : (isBn ? 'ভিজিবিলিটি সেভ' : 'Save Visibility')}
						</Button>
					</div>
				</div>
				{#if visRules.length === 0}
					<p class="text-xs text-slate-400">{isBn ? 'বর্তমানে কোনো কাস্টম অফ-রুল নেই — সব সার্ভিস সব দেশে চালু আছে।' : 'No custom overrides — all services are currently visible in all countries.'}</p>
				{:else}
					<div class="space-y-2">
						{#each visRules as vr (vr.id)}
							<div class="grid grid-cols-1 sm:grid-cols-5 gap-2 items-center p-3 rounded-xl bg-slate-50 border border-slate-200">
								<select bind:value={vr.vertical} class="h-9 px-2 rounded-lg border border-slate-200 bg-white text-xs font-bold">
									<option value="pharmacy">Pharmacy</option>
									<option value="grocery">Grocery</option>
									<option value="turbo_mart">Turbo Mart</option>
								</select>
								<select bind:value={vr.country} class="h-9 px-2 rounded-lg border border-slate-200 bg-white text-xs font-bold">
									<option value="GB">GB (UK / London)</option>
									<option value="BD">BD (Bangladesh)</option>
									<option value="US">US (United States)</option>
									<option value="ALL">ALL (Global)</option>
								</select>
								<label class="flex items-center gap-2 text-xs font-bold cursor-pointer">
									<input type="checkbox" bind:checked={vr.enabled} />
									<span class={vr.enabled ? 'text-emerald-600' : 'text-rose-600'}>{vr.enabled ? (isBn ? 'চালু (ON)' : 'Enabled (ON)') : (isBn ? 'বন্ধ (OFF)' : 'Disabled (OFF)')}</span>
								</label>
								<input bind:value={vr.note} placeholder={isBn ? 'নোট (ঐচ্ছিক)' : 'Note (optional)'} class="h-9 px-2.5 rounded-lg border border-slate-200 bg-white text-xs" />
								<div class="flex justify-end">
									<Button variant="ghost" size="sm" onclick={() => (visRules = visRules.filter((x) => x.id !== vr.id))} class="text-rose-600 text-xs cursor-pointer">
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>

		<!-- Pharmacy Prescription Edit & View Audit Logs -->
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-6 space-y-3">
				<h3 class="text-base font-black text-slate-900">
					{isBn ? 'ফার্মেসি প্রেসক্রিপশন এডিট ও ভিউ অডিট লগ' : 'Pharmacy Prescription Edit & View Audit Logs'}
				</h3>
				{#if rxAuditLogs.length === 0}
					<p class="text-xs text-slate-400">{isBn ? 'এখনো কোনো প্রেসক্রিপশন এডিট বা অরিজিনাল ভিউ লগ নেই।' : 'No prescription edit or original-view logs yet.'}</p>
				{:else}
					<div class="space-y-2 max-h-64 overflow-y-auto">
						{#each rxAuditLogs as lg (lg.id)}
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs space-y-1">
								<div class="flex items-center justify-between font-bold">
									<span>{lg.edited_by_name} · <span class="text-[#5B4DFF]">{lg.action_type}</span></span>
									<span class="text-[10px] text-slate-400 font-mono">{new Date(lg.created_at).toLocaleString()}</span>
								</div>
								{#if lg.reason}<p class="text-[11px] text-slate-600">Reason: {lg.reason}</p>{/if}
								{#if lg.new_text}<p class="text-[11px] text-emerald-700 bg-emerald-50 p-1.5 rounded">Updated: {lg.new_text}</p>{/if}
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>

<OfferFormModal
	bind:open={offerModalOpen}
	editing={editingOffer}
	initialVertical={filterVertical !== 'all' ? filterVertical : 'home'}
	saving={savingOffer}
	onSave={handleSaveOffer}
/>

<PrescriptionModal bind:open={rxOpen} booking={rxBooking} saving={savingRx} onSave={handleSavePrescription} />

<!-- Modern Delete Confirmation Modal -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900">
				{isBn ? 'অফার ডিলিট করবেন?' : 'Delete Service Offer?'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 pt-1">
				{isBn
					? `"${deleteTarget?.title}" ডিলিট করলে এটি আর পাবলিক সার্ভিস পেজে দেখাবে না। তবে পুরোনো বুকিং ইতিহাস সুরক্ষিত থাকবে।`
					: `Deleting "${deleteTarget?.title}" will remove it from public listings while preserving past booking records.`}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button variant="outline" size="sm" onclick={() => (deleteTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button variant="destructive" size="sm" disabled={deleting} onclick={confirmDeleteOffer} class="rounded-xl text-xs font-bold cursor-pointer">
				{#if deleting}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{isBn ? 'হ্যাঁ, ডিলিট করুন' : 'Delete Offer'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
