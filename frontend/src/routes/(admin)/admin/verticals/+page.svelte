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
		ToggleRight
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let activeTab = $state<'offers' | 'bookings'>('offers');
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
			const [offRes, bkRes] = await Promise.all([
				api.get<VerticalOffer[]>(`/admin/verticals/offers?q=${encodeURIComponent(searchQuery)}${vParam}`),
				api.get<any[]>(`/admin/verticals/bookings?q=${encodeURIComponent(searchQuery)}${vParam}${filterStatus !== 'all' ? `&status=${filterStatus}` : ''}`)
			]);
			offers = offRes.success && Array.isArray(offRes.data) ? offRes.data : [];
			bookings = bkRes.success && Array.isArray(bkRes.data) ? bkRes.data : [];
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
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<select
				bind:value={filterVertical}
				onchange={loadAll}
				class="h-9 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-bold"
			>
				<option value="all">{isBn ? 'সব ৮টি ভার্টিক্যাল' : 'All 8 Verticals'}</option>
				{#each VERTICAL_SLUGS as slug}
					<option value={slug}>{VERTICALS_CATALOG[slug].emoji} {isBn ? VERTICALS_CATALOG[slug].titleBn : VERTICALS_CATALOG[slug].title}</option>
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
										<div class="w-12 h-12 rounded-xl bg-slate-100 flex items-center justify-center text-2xl shrink-0">
											{cfg?.emoji || '✨'}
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
								<span>{offer.rating_count > 0 ? `★ ${Number(offer.rating_avg).toFixed(1)}` : 'No reviews'}</span>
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
	{:else}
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
