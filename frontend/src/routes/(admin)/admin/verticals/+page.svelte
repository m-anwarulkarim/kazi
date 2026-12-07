<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { VERTICALS_CATALOG, VERTICAL_SLUGS, type VerticalOffer } from '$lib/config/verticals-catalog';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import VerticalIcon from '$lib/components/verticals/VerticalIcon.svelte';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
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
		Star,
		X,
		Phone,
		Eye,
		Copy,
		Check,
		ChevronLeft,
		ChevronRight,
		AlertTriangle,
		Calendar,
		MapPin,
		FileText,
		Globe,
		ShieldCheck,
		Layers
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
	let docCountry = $state('BD');
	let savingDocs = $state(false);

	// Country & Vertical Visibility Control
	interface VisibilityRule {
		id: string;
		vertical: string;
		country: string;
		enabled: boolean;
		note?: string;
	}
	let visRules = $state<VisibilityRule[]>([]);
	let savingVis = $state(false);
	let rxAuditLogs = $state<
		Array<{
			id: string;
			order_id: string;
			edited_by_name: string;
			action_type: string;
			old_text: string;
			new_text: string;
			reason: string;
			created_at: string;
		}>
	>([]);

	const ALL_VISIBILITY_VERTICALS: Array<{ value: string; en: string; bn: string }> = [
		{ value: 'food', en: 'Food Delivery', bn: 'ফুড ডেলিভারি' },
		{ value: 'grocery', en: 'Grocery / Mart', bn: 'গ্রোসারি / মার্ট' },
		{ value: 'turbo_mart', en: 'Turbo Mart', bn: 'টার্বো মার্ট' },
		{ value: 'pharmacy', en: 'Pharmacy', bn: 'ফার্মেসি' },
		{ value: 'ride', en: 'Ride Sharing', bn: 'রাইড শেয়ারিং' },
		{ value: 'parcel', en: 'Parcel Courier', bn: 'পার্সেল কুরিয়ার' },
		...VERTICAL_SLUGS.map((slug) => ({
			value: slug,
			en: VERTICALS_CATALOG[slug].title,
			bn: VERTICALS_CATALOG[slug].titleBn
		}))
	];

	const DOC_VERTICALS: Array<{ value: string; label: string }> = [
		{ value: 'restaurant', label: 'Restaurant / Food' },
		{ value: 'pharmacy', label: 'Pharmacy' },
		{ value: 'grocery', label: 'Grocery / Mart' },
		{ value: 'rider', label: 'Rider / Driver' },
		...VERTICAL_SLUGS.map((slug) => ({
			value: slug,
			label: VERTICALS_CATALOG[slug].title
		}))
	];

	const COUNTRY_OPTIONS: Array<{ value: string; label: string }> = [
		{ value: 'ALL', label: 'ALL (Global Default)' },
		{ value: 'BD', label: 'BD (Bangladesh)' },
		{ value: 'GB', label: 'GB (United Kingdom)' },
		{ value: 'US', label: 'US (United States)' },
		{ value: 'AE', label: 'AE (UAE)' },
		{ value: 'SA', label: 'SA (Saudi Arabia)' },
		{ value: 'MY', label: 'MY (Malaysia)' },
		{ value: 'SG', label: 'SG (Singapore)' },
		{ value: 'IN', label: 'IN (India)' }
	];

	function addVisRule() {
		visRules = [
			...visRules,
			{ id: `vis_${Date.now()}`, vertical: 'pharmacy', country: 'BD', enabled: true, note: '' }
		];
	}

	async function saveVisRules() {
		savingVis = true;
		try {
			const res = await api.put('/admin/vertical-visibility', { rules: visRules });
			if (res.success) {
				toast.success(isBn ? 'ভিজিবিলিটি রুলস সেভ হয়েছে' : 'Visibility rules saved');
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error(isBn ? 'সার্ভার ত্রুটি' : 'Server error');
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
			label:
				type === 'file'
					? 'License / Document Upload'
					: type === 'number'
						? 'Registration Number'
						: type === 'datetime'
							? 'Expiry Date'
							: 'Document Title',
			label_bn:
				type === 'file'
					? 'ডকুমেন্ট আপলোড'
					: type === 'number'
						? 'রেজিস্ট্রেশন নাম্বার'
						: type === 'datetime'
							? 'মেয়াদের তারিখ'
							: 'ডকুমেন্টের নাম',
			type,
			required: true
		};
		docRules = docRules.map((r) =>
			r.vertical === docVertical && r.country === docCountry
				? { ...r, fields: [...rule.fields, next] }
				: r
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
				toast.success(isBn ? 'ডকুমেন্ট রিকোয়ারমেন্ট সেভ হয়েছে' : 'Document requirements saved');
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error(isBn ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			savingDocs = false;
		}
	}

	// Filters & Pagination
	let filterVertical = $state('all');
	let filterStatus = $state('all');
	let searchQuery = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	const OFFERS_LIMIT = 30;
	const BOOKINGS_LIMIT = 25;
	let offersOffset = $state(0);
	let bookingsOffset = $state(0);

	let offers = $state<VerticalOffer[]>([]);
	let offersTotal = $state(0);
	let activeOffersTotal = $state(0);

	let bookings = $state<any[]>([]);
	let bookingsTotal = $state(0);
	let grossBookingsPaisa = $state(0);

	let loading = $state(true);
	let copiedCode = $state('');

	// Modals state
	let offerModalOpen = $state(false);
	let editingOffer = $state<VerticalOffer | null>(null);
	let savingOffer = $state(false);
	let deleteTarget = $state<VerticalOffer | null>(null);
	let deleting = $state(false);

	let rxOpen = $state(false);
	let rxBooking = $state<any>(null);
	let savingRx = $state(false);

	// Safe booking cancellation modal
	let cancelTarget = $state<any>(null);
	let cancelReason = $state('');
	let cancellingBooking = $state(false);

	// Booking detail preview & inline edit modal
	let detailBooking = $state<any>(null);
	let editingBooking = $state(false);
	let savingBooking = $state(false);
	let bookingEditForm = $state({
		scheduled_at: '',
		address: '',
		provider_name: '',
		amount_bdt: '',
		notes: ''
	});

	function startBookingEdit(b: any) {
		if (!b) return;
		let sched = '';
		if (b.scheduled_at) {
			const d = new Date(b.scheduled_at);
			if (!isNaN(d.getTime())) {
				const pad = (n: number) => String(n).padStart(2, '0');
				sched = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
			}
		}
		bookingEditForm = {
			scheduled_at: sched,
			address: b.address || '',
			provider_name: b.provider_name || '',
			amount_bdt: ((b.amount_paisa || 0) / 100).toFixed(2),
			notes: b.notes || ''
		};
		editingBooking = true;
	}

	async function saveBookingEdit() {
		if (!detailBooking || savingBooking) return;
		savingBooking = true;
		try {
			const amt = parseFloat(bookingEditForm.amount_bdt);
			const res = await api.put(`/admin/verticals/bookings/${detailBooking.id}`, {
				scheduled_at: bookingEditForm.scheduled_at,
				address: bookingEditForm.address,
				provider_name: bookingEditForm.provider_name,
				amount_bdt: Number.isFinite(amt) && amt >= 0 ? amt : undefined,
				notes: bookingEditForm.notes
			});
			if (res.success) {
				toast.success(isBn ? 'বুকিং সফলভাবে আপডেট হয়েছে' : 'Booking updated');
				editingBooking = false;
				detailBooking = null;
				await loadAll();
			} else {
				toast.error(res.error || (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update booking'));
			}
		} catch {
			toast.error(isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update booking');
		} finally {
			savingBooking = false;
		}
	}

	function fmtDate(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (isNaN(d.getTime())) return '—';
		return d.toLocaleString(i18n.intlLocale, {
			timeZone: i18n.timezone,
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
	}

	async function copyVal(val: string) {
		if (!val) return;
		try {
			await navigator.clipboard.writeText(val);
			copiedCode = val;
			toast.success(isBn ? `"${val}" কপি করা হয়েছে` : `Copied "${val}"`);
			setTimeout(() => {
				if (copiedCode === val) copiedCode = '';
			}, 2000);
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Copy failed');
		}
	}

	async function loadAll() {
		loading = true;
		try {
			const vParam = filterVertical !== 'all' ? `&vertical=${filterVertical}` : '';
			const stParam = filterStatus !== 'all' ? `&status=${filterStatus}` : '';
			const qEnc = encodeURIComponent(searchQuery.trim());

			const [offRes, bkRes, docRes, visRes, logRes] = await Promise.all([
				api.get<any>(
					`/admin/verticals/offers?include_meta=1&limit=${OFFERS_LIMIT}&offset=${offersOffset}&q=${qEnc}${vParam}`
				),
				api.get<any>(
					`/admin/verticals/bookings?include_meta=1&limit=${BOOKINGS_LIMIT}&offset=${bookingsOffset}&q=${qEnc}${vParam}${stParam}`
				),
				api.get<{ rules?: DocRule[] }>('/admin/document-requirements').catch(() => ({ success: false, data: null })),
				api.get<{ rules?: VisibilityRule[] }>('/admin/vertical-visibility').catch(() => ({ success: false, data: null })),
				api.get<any[]>('/admin/pharmacy/prescription-logs').catch(() => ({ success: false, data: [] }))
			]);

			if (offRes.success && offRes.data) {
				if (Array.isArray(offRes.data)) {
					offers = offRes.data;
					offersTotal = offRes.data.length;
					activeOffersTotal = offRes.data.filter((o: VerticalOffer) => o.is_active).length;
				} else {
					offers = Array.isArray(offRes.data.items) ? offRes.data.items : [];
					offersTotal = Number(offRes.data.total ?? offers.length);
					activeOffersTotal = Number(
						offRes.data.active_count ?? offers.filter((o) => o.is_active).length
					);
				}
			} else {
				offers = [];
				offersTotal = 0;
				activeOffersTotal = 0;
			}

			if (bkRes.success && bkRes.data) {
				if (Array.isArray(bkRes.data)) {
					bookings = bkRes.data;
					bookingsTotal = bkRes.data.length;
					grossBookingsPaisa = bkRes.data
						.filter((b: any) => b.status !== 'cancelled')
						.reduce((s: number, b: any) => s + Number(b.amount_paisa || 0), 0);
				} else {
					bookings = Array.isArray(bkRes.data.items) ? bkRes.data.items : [];
					bookingsTotal = Number(bkRes.data.total ?? bookings.length);
					grossBookingsPaisa = Number(bkRes.data.gross_value_paisa ?? 0);
				}
			} else {
				bookings = [];
				bookingsTotal = 0;
				grossBookingsPaisa = 0;
			}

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

	const selectedVerticalLabel = $derived(
		filterVertical === 'all'
			? isBn ? 'সব ৮টি ভার্টিক্যাল' : 'All 8 Verticals'
			: isBn
				? VERTICALS_CATALOG[filterVertical]?.titleBn || filterVertical
				: VERTICALS_CATALOG[filterVertical]?.title || filterVertical
	);

	const STATUS_FILTER_OPTIONS = [
		{ value: 'all', en: 'All Statuses', bn: 'সব স্ট্যাটাস', dot: 'bg-slate-400' },
		{ value: 'confirmed', en: 'Confirmed', bn: 'কনফার্মড', dot: 'bg-indigo-500' },
		{ value: 'in_progress', en: 'In Progress', bn: 'চলমান', dot: 'bg-blue-500' },
		{ value: 'completed', en: 'Completed', bn: 'সম্পন্ন', dot: 'bg-emerald-500' },
		{ value: 'cancelled', en: 'Cancelled', bn: 'বাতিল', dot: 'bg-rose-500' }
	];

	const selectedStatusLabel = $derived.by(() => {
		const found = STATUS_FILTER_OPTIONS.find((s) => s.value === filterStatus);
		return found ? (isBn ? found.bn : found.en) : filterStatus;
	});

	function onFilterReset() {
		offersOffset = 0;
		bookingsOffset = 0;
		loadAll();
	}

	function onSearchInput() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(onFilterReset, 300);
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
				toast.success(
					editId
						? isBn ? 'অফার আপডেট হয়েছে' : 'Offer updated'
						: isBn ? 'নতুন অফার তৈরি হয়েছে' : 'Offer created'
				);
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
		try {
			const res = await api.patch(`/admin/verticals/offers/${offer.id}/status`, { is_active: next });
			if (res.success) {
				offer.is_active = next;
				activeOffersTotal = Math.max(0, activeOffersTotal + (next ? 1 : -1));
				toast.success(
					next
						? isBn ? 'অফার সক্রিয় করা হয়েছে' : 'Offer activated'
						: isBn ? 'অফার পজ করা হয়েছে' : 'Offer paused'
				);
			} else {
				toast.error(res.error || res.message || (isBn ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে' : 'Status update failed'));
			}
		} catch {
			toast.error(isBn ? 'নেটওয়ার্ক ত্রুটি — আবার চেষ্টা করুন' : 'Network error');
		}
	}

	async function confirmDeleteOffer() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/verticals/offers/${deleteTarget.id}`);
			if (res.success) {
				toast.success(isBn ? 'অফার ডিলিট হয়েছে' : 'Offer deleted');
				deleteTarget = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Delete failed');
			}
		} catch {
			toast.error(isBn ? 'ডিলিট করা যায়নি' : 'Delete failed');
		} finally {
			deleting = false;
		}
	}

	async function onBookingStatusSelect(b: any, nextStatus: string) {
		if (!nextStatus || nextStatus === b.status) return;
		if (nextStatus === 'cancelled') {
			cancelTarget = b;
			cancelReason = '';
			return;
		}
		try {
			const res = await api.put(`/admin/verticals/bookings/${b.id}/status`, { status: nextStatus });
			if (res.success) {
				toast.success(
					isBn ? `স্ট্যাটাস "${nextStatus}" এ আপডেট হয়েছে` : `Status updated to ${nextStatus}`
				);
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Status update failed');
			}
		} catch {
			toast.error(isBn ? 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে' : 'Status update failed');
		}
	}

	async function confirmCancelBooking() {
		if (!cancelTarget || cancellingBooking) return;
		cancellingBooking = true;
		try {
			const res = await api.put(`/admin/verticals/bookings/${cancelTarget.id}/status`, {
				status: 'cancelled',
				cancel_reason: cancelReason.trim() || undefined
			});
			if (res.success) {
				toast.success(
					isBn
						? 'বুকিং বাতিল হয়েছে (ওয়ালেট পেমেন্ট থাকলে অটো-রিফান্ড সম্পন্ন)'
						: 'Booking cancelled & refunded if applicable'
				);
				cancelTarget = null;
				cancelReason = '';
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Cancellation failed');
			}
		} catch {
			toast.error(isBn ? 'বুকিং বাতিল করা যায়নি' : 'Cancellation failed');
		} finally {
			cancellingBooking = false;
		}
	}

	async function handleSavePrescription(bookingId: string, payload: Record<string, any>) {
		savingRx = true;
		try {
			const res = await api.put(`/admin/verticals/bookings/${bookingId}/prescription`, payload);
			if (res.success) {
				toast.success(isBn ? 'ই-প্রেসক্রিপশন সেভ হয়েছে' : 'E-Prescription saved');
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

	function bookingStatusBadge(st: string): string {
		if (st === 'completed') return 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20';
		if (st === 'in_progress') return 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20';
		if (st === 'cancelled') return 'bg-rose-500/10 text-rose-700 dark:text-rose-400 border-rose-500/20';
		return 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border-indigo-500/20';
	}

	onMount(() => {
		const vq = page.url.searchParams.get('vertical');
		if (vq && VERTICALS_CATALOG[vq]) {
			filterVertical = vq;
		}
		loadAll();
	});

	onDestroy(() => {
		if (searchTimer) clearTimeout(searchTimer);
	});
</script>

<svelte:head>
	<title>{isBn ? 'সার্ভিস ভার্টিক্যালস ম্যানেজার | KAZI Admin' : 'Service Verticals Manager | KAZI Admin'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center shrink-0">
					<Sparkles class="w-5 h-5" />
				</span>
				<span>{isBn ? 'সুপারঅ্যাপ সার্ভিস ভার্টিক্যালস ও বুকিং' : 'SuperApp Verticals & Bookings Manager'}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{isBn
					? '৮টি সার্ভিসের (হোম, বিউটি, লন্ড্রি, টেলিহেলথ, ট্রাভেল, ট্রান্সপোর্ট, ইভেন্ট ও চ্যারিটি) অফার, বুকিং, ই-প্রেসক্রিপশন ও দেশভিত্তিক ভিজিবিলিটি নিয়ন্ত্রণ করুন।'
					: 'Manage live service offers, interactive seat capacities, telehealth prescriptions, country visibility, and customer bookings.'}
			</p>
		</div>

		<div class="flex items-center gap-2 shrink-0">
			<Button variant="outline" size="sm" onclick={loadAll} disabled={loading} class="rounded-xl h-10 text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
			<Button size="sm" onclick={openCreateModal} class="rounded-xl h-10 px-4 bg-[#5B4DFF] hover:bg-[#4b3df0] text-white text-xs font-bold cursor-pointer shadow-xs">
				<Plus class="w-4 h-4 mr-1.5" />
				{isBn ? 'নতুন অফার যোগ করুন' : 'Add Service Offer'}
			</Button>
		</div>
	</div>

	<!-- Top KPI Summary Strip (Server-Accurate Totals) -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{isBn ? 'মোট সার্ভিস অফার' : 'Total Offers'}</p>
				<p class="text-2xl font-black text-slate-900 dark:text-white mt-1 font-mono">{formatNumber(offersTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{isBn ? 'সক্রিয় (Live)' : 'Active Live'}</p>
				<p class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-1 font-mono">{formatNumber(activeOffersTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{isBn ? 'মোট বুকিং' : 'Total Bookings'}</p>
				<p class="text-2xl font-black text-[#5B4DFF] dark:text-indigo-400 mt-1 font-mono">{formatNumber(bookingsTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{isBn ? 'মোট বুকিং ভ্যালু' : 'Gross Bookings Value'}</p>
				<p class="text-2xl font-black text-slate-900 dark:text-white mt-1 font-mono">
					{formatPrice(Math.round(grossBookingsPaisa / 100))}
				</p>
			</CardContent>
		</Card>
	</div>

	<!-- Tabs + Filters -->
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 bg-white dark:bg-slate-900 p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800">
		<div class="flex items-center gap-2 flex-wrap">
			<button
				type="button"
				onclick={() => (activeTab = 'offers')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'offers'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{isBn ? `অফার ক্যাটালগ (${formatNumber(offersTotal)})` : `Offers Catalog (${offersTotal})`}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'bookings')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'bookings'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{isBn ? `কাস্টমার বুকিং ও Rx (${formatNumber(bookingsTotal)})` : `Customer Bookings & Rx (${bookingsTotal})`}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'doc_builder')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'doc_builder'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{isBn ? 'ডকুমেন্ট ও ভিজিবিলিটি কন্ট্রোল' : 'Docs & Visibility Control'}
			</button>
		</div>

		{#if activeTab !== 'doc_builder'}
			<div class="flex flex-wrap items-center gap-2.5">
				<!-- Professional Custom Vertical Select -->
				<Select.Root
					type="single"
					value={filterVertical}
					onValueChange={(v) => {
						if (v) {
							filterVertical = v;
							onFilterReset();
						}
					}}
				>
					<Select.Trigger
						class="h-9 min-w-[205px] px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 hover:border-[#5B4DFF]/60 text-slate-800 dark:text-slate-100 text-xs font-bold shadow-2xs cursor-pointer transition-colors"
					>
						<span class="inline-flex items-center gap-2 truncate">
							{#if filterVertical === 'all'}
								<Layers class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
							{:else}
								<VerticalIcon slug={filterVertical} class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
							{/if}
							<span class="truncate">{selectedVerticalLabel}</span>
						</span>
					</Select.Trigger>
					<Select.Content
						class="w-[270px] rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xl p-1.5"
					>
						<Select.Item
							value="all"
							label={isBn ? 'সব ৮টি ভার্টিক্যাল' : 'All 8 Verticals'}
							class="rounded-xl px-2.5 py-2 text-xs font-bold cursor-pointer data-[highlighted]:bg-[#5B4DFF]/10 data-[highlighted]:text-[#5B4DFF] dark:data-[highlighted]:text-indigo-300"
						>
							<span class="inline-flex items-center gap-2">
								<span class="w-6 h-6 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
									<Layers class="w-3.5 h-3.5" />
								</span>
								<span>{isBn ? 'সব ৮টি ভার্টিক্যাল' : 'All 8 Verticals'}</span>
							</span>
						</Select.Item>
						<Select.Separator class="my-1 bg-slate-100 dark:bg-slate-800" />
						{#each VERTICAL_SLUGS as slug (slug)}
							{@const vLabel = isBn ? VERTICALS_CATALOG[slug].titleBn : VERTICALS_CATALOG[slug].title}
							<Select.Item
								value={slug}
								label={vLabel}
								class="rounded-xl px-2.5 py-2 text-xs font-semibold cursor-pointer data-[highlighted]:bg-[#5B4DFF]/10 data-[highlighted]:text-[#5B4DFF] dark:data-[highlighted]:text-indigo-300"
							>
								<span class="inline-flex items-center gap-2.5 min-w-0">
									<span class="w-6 h-6 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0">
										<VerticalIcon {slug} class="w-3.5 h-3.5" />
									</span>
									<span class="truncate">{vLabel}</span>
								</span>
							</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>

				{#if activeTab === 'bookings'}
					<!-- Professional Custom Status Select -->
					<Select.Root
						type="single"
						value={filterStatus}
						onValueChange={(v) => {
							if (v) {
								filterStatus = v;
								onFilterReset();
							}
						}}
					>
						<Select.Trigger
							class="h-9 min-w-[145px] px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 hover:border-[#5B4DFF]/60 text-slate-800 dark:text-slate-100 text-xs font-bold shadow-2xs cursor-pointer transition-colors"
						>
							<span class="truncate">{selectedStatusLabel}</span>
						</Select.Trigger>
						<Select.Content
							class="w-[180px] rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xl p-1.5"
						>
							{#each STATUS_FILTER_OPTIONS as stOpt (stOpt.value)}
								<Select.Item
									value={stOpt.value}
									label={isBn ? stOpt.bn : stOpt.en}
									class="rounded-xl px-2.5 py-2 text-xs font-semibold cursor-pointer data-[highlighted]:bg-[#5B4DFF]/10 data-[highlighted]:text-[#5B4DFF] dark:data-[highlighted]:text-indigo-300"
								>
									<span class="inline-flex items-center gap-2">
										<span class="w-2 h-2 rounded-full {stOpt.dot}"></span>
										<span>{isBn ? stOpt.bn : stOpt.en}</span>
									</span>
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				{/if}

				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
					<input
						bind:value={searchQuery}
						oninput={onSearchInput}
						placeholder={isBn ? 'সার্চ করুন...' : 'Search...'}
						class="h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white text-xs w-44 sm:w-56 focus:border-[#5B4DFF] focus:outline-none"
					/>
					{#if searchQuery.trim()}
						<button
							type="button"
							onclick={() => {
								searchQuery = '';
								onFilterReset();
							}}
							aria-label="Clear search"
							class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
						>
							<X class="w-3.5 h-3.5" />
						</button>
					{/if}
				</div>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-20 flex flex-col items-center justify-center gap-2 text-slate-500 dark:text-slate-400 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
		</div>
	{:else if activeTab === 'offers'}
		{#if offers.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900">
				<CardContent class="p-12 text-center space-y-3">
					<p class="text-base font-black text-slate-800 dark:text-slate-100">{isBn ? 'কোনো সার্ভিস অফার নেই' : 'No service offers yet'}</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 max-w-md mx-auto">
						{isBn
							? 'পাবলিক সার্ভিস পেজে প্রদর্শন করতে উপরের বাটনে ক্লিক করে প্রথম অফার যোগ করুন।'
							: 'Add your first verified provider/offer to go live on public SuperApp service pages.'}
					</p>
					<Button size="sm" onclick={openCreateModal} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
						<Plus class="w-3.5 h-3.5 mr-1.5" />
						{isBn ? 'অফার তৈরি করুন' : 'Create First Offer'}
					</Button>
				</CardContent>
			</Card>
		{:else}
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
				{#each offers as offer (offer.id)}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 overflow-hidden bg-white dark:bg-slate-900 shadow-2xs hover:border-[#5B4DFF]/40 transition-colors">
						<CardContent class="p-4 space-y-3">
							<div class="flex items-start justify-between gap-2">
								<div class="flex items-center gap-2.5 min-w-0">
									{#if offer.image_url}
										<img src={mediaUrl(offer.image_url)} alt={offer.title} class="w-12 h-12 rounded-xl object-cover shrink-0 border border-slate-200 dark:border-slate-700" />
									{:else}
										<div class="w-12 h-12 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-[#5B4DFF] dark:text-indigo-400 shrink-0">
											<Sparkles class="w-5 h-5" />
										</div>
									{/if}
									<div class="min-w-0">
										<div class="flex items-center gap-1.5 flex-wrap">
											<Badge class="bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 border-indigo-200 dark:border-indigo-500/30 text-[10px] font-bold">
												{offer.vertical}
											</Badge>
											<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-[10px]">
												{offer.category}
											</Badge>
											{#if offer.is_featured}
												<Badge class="bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30 text-[10px] font-bold">
													Featured
												</Badge>
											{/if}
										</div>
										<h3 class="font-bold text-sm text-slate-900 dark:text-white truncate mt-1">
											{isBn && offer.title_bn ? offer.title_bn : offer.title}
										</h3>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">
											{isBn && offer.provider_name_bn ? offer.provider_name_bn : offer.provider_name}
										</p>
									</div>
								</div>
								<span class="font-mono font-black text-base text-emerald-600 dark:text-emerald-400 shrink-0">
									{formatPrice(offer.price_bdt)}
								</span>
							</div>

							<div class="flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400 pt-2 border-t border-slate-100 dark:border-slate-800">
								<span>{isBn ? `বুকিং: ${formatNumber(offer.bookings_count)}` : `Bookings: ${offer.bookings_count}`}</span>
								{#if offer.total_capacity}
									<span>
										{isBn
											? `সিট/স্লট: ${formatNumber(offer.remaining_capacity ?? offer.total_capacity)}/${formatNumber(offer.total_capacity)}`
											: `Slots: ${offer.remaining_capacity ?? offer.total_capacity}/${offer.total_capacity}`}
									</span>
								{/if}
								<span class="inline-flex items-center gap-1">
									{#if offer.rating_count > 0}
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500 shrink-0" />
										<span>{Number(offer.rating_avg).toFixed(1)}</span>
									{:else}
										{isBn ? 'রিভিউ নেই' : 'No reviews'}
									{/if}
								</span>
							</div>

							<div class="flex items-center justify-between gap-2 pt-1">
								<button
									type="button"
									onclick={() => toggleOfferActive(offer)}
									class="inline-flex items-center gap-1 text-xs font-bold cursor-pointer {offer.is_active
										? 'text-emerald-600 dark:text-emerald-400'
										: 'text-slate-400 dark:text-slate-500'}"
								>
									{#if offer.is_active}<ToggleRight class="w-5 h-5" /> {isBn ? 'সক্রিয়' : 'Active'}{:else}<ToggleLeft class="w-5 h-5" /> {isBn ? 'পজড' : 'Paused'}{/if}
								</button>

								<div class="flex items-center gap-1.5">
									<Button variant="outline" size="sm" onclick={() => openEditModal(offer)} class="h-8 rounded-lg text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
										<Pencil class="w-3.5 h-3.5 mr-1" /> {isBn ? 'এডিট' : 'Edit'}
									</Button>
									<Button variant="ghost" size="sm" onclick={() => (deleteTarget = offer)} class="h-8 rounded-lg text-xs font-bold text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer" aria-label="Delete offer">
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>

			{#if offersTotal > OFFERS_LIMIT}
				<div class="flex items-center justify-between gap-3 pt-2 text-xs text-slate-500 dark:text-slate-400">
					<span>
						{formatNumber(offersOffset + 1)}–{formatNumber(Math.min(offersOffset + OFFERS_LIMIT, offersTotal))} / {formatNumber(offersTotal)}
					</span>
					<div class="flex items-center gap-2">
						<Button
							variant="outline"
							size="sm"
							disabled={offersOffset === 0}
							onclick={() => {
								offersOffset = Math.max(0, offersOffset - OFFERS_LIMIT);
								loadAll();
							}}
							class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1"
						>
							<ChevronLeft class="w-3.5 h-3.5" /> {isBn ? 'আগে' : 'Prev'}
						</Button>
						<Button
							variant="outline"
							size="sm"
							disabled={offersOffset + OFFERS_LIMIT >= offersTotal}
							onclick={() => {
								offersOffset += OFFERS_LIMIT;
								loadAll();
							}}
							class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1"
						>
							{isBn ? 'পরে' : 'Next'} <ChevronRight class="w-3.5 h-3.5" />
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	{:else if activeTab === 'bookings'}
		{#if bookings.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900">
				<CardContent class="p-12 text-center text-xs text-slate-500 dark:text-slate-400">
					{isBn ? 'কোনো বুকিং এখনো পাওয়া যায়নি।' : 'No vertical service bookings found.'}
				</CardContent>
			</Card>
		{:else}
			<div class="space-y-3">
				{#each bookings as b (b.id)}
					{@const isCancelled = b.status === 'cancelled'}
					<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
						<CardContent class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4 text-xs">
							<div class="space-y-1.5 min-w-0">
								<div class="flex flex-wrap items-center gap-2">
									<Badge class="bg-[#5B4DFF]/10 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 border-indigo-200/70 dark:border-indigo-500/30 text-[10px] font-bold">
										{b.vertical}
									</Badge>
									<Badge class="border text-[10px] font-bold {bookingStatusBadge(b.status)}">
										{b.status}
									</Badge>
									<button
										type="button"
										onclick={() => copyVal(b.booking_number)}
										class="font-mono font-black text-slate-900 dark:text-white hover:text-[#5B4DFF] inline-flex items-center gap-1 cursor-pointer"
									>
										<span>#{b.booking_number}</span>
										{#if copiedCode === b.booking_number}<Check class="w-3 h-3 text-emerald-500" />{:else}<Copy class="w-3 h-3 opacity-40" />{/if}
									</button>
									<span class="font-bold text-slate-800 dark:text-slate-200">{b.service_title}</span>
									{#if b.ticket_code}
										<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-mono text-[10px]">
											<QrCode class="w-3 h-3 mr-1" /> {b.ticket_code}
										</Badge>
									{/if}
									{#if b.seat_labels?.length > 0}
										<Badge class="bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-500/30 text-[10px]">
											Seats: {b.seat_labels.join(', ')}
										</Badge>
									{/if}
								</div>

								<div class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-2 flex-wrap">
									<strong class="text-slate-800 dark:text-slate-200">{b.customer_name}</strong>
									{#if b.customer_phone}
										<a href="tel:{b.customer_phone}" class="font-mono text-blue-600 dark:text-blue-400 hover:underline inline-flex items-center gap-1">
											<Phone class="w-3 h-3" /> {b.customer_phone}
										</a>
									{/if}
									{#if b.provider_name}
										<span>• {b.provider_name}</span>
									{/if}
									<span>•</span>
									<span class="font-mono font-bold text-emerald-600 dark:text-emerald-400">
										{formatPrice((b.amount_paisa || 0) / 100)}
									</span>
									<span>({b.payment_method} / {b.payment_status})</span>
								</div>

								{#if b.address}
									<p class="text-[11px] text-slate-400 truncate flex items-center gap-1">
										<MapPin class="w-3 h-3 shrink-0" />
										<span class="truncate">{b.address}</span>
									</p>
								{/if}

								{#if b.cancel_reason}
									<p class="text-[11px] text-rose-600 dark:text-rose-400 font-semibold">
										{isBn ? 'বাতিলের কারণ:' : 'Cancel reason:'} {b.cancel_reason}
									</p>
								{/if}
							</div>

							<div class="flex flex-wrap items-center gap-2 shrink-0">
								<Button
									size="sm"
									variant="outline"
									onclick={() => (detailBooking = b)}
									class="h-8 rounded-lg text-[11px] font-bold cursor-pointer border-slate-200 dark:border-slate-700 gap-1"
								>
									<Eye class="w-3.5 h-3.5" />
									<span>{isBn ? 'বিস্তারিত' : 'Details'}</span>
								</Button>

								{#if b.vertical === 'telehealth' && !isCancelled}
									<Button
										size="sm"
										variant="outline"
										onclick={() => {
											rxBooking = b;
											rxOpen = true;
										}}
										class="h-8 rounded-lg text-[11px] font-bold text-emerald-700 dark:text-emerald-400 border-emerald-200 dark:border-emerald-500/30 cursor-pointer"
									>
										<Stethoscope class="w-3.5 h-3.5 mr-1" />
										{b.diagnosis ? (isBn ? 'Rx আপডেট' : 'Edit Rx') : isBn ? 'Rx লিখুন' : 'Write Rx'}
									</Button>
								{/if}

								{#if isCancelled}
									<span class="inline-flex items-center px-2.5 h-8 rounded-lg bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300 text-[11px] font-bold">
										{b.payment_status === 'refunded'
											? isBn ? 'বাতিল (রিফান্ডেড)' : 'Cancelled (Refunded)'
											: isBn ? 'বাতিল (লকড)' : 'Cancelled (Locked)'}
									</span>
								{:else}
									<Select.Root
										type="single"
										value={b.status}
										onValueChange={(v) => v && onBookingStatusSelect(b, v)}
									>
										<Select.Trigger
											class="h-8 min-w-[140px] px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-[11px] font-bold cursor-pointer"
										>
											<span>{b.status}</span>
										</Select.Trigger>
										<Select.Content
											class="w-[210px] rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xl p-1"
										>
											<Select.Item value="confirmed" label="Confirmed" class="rounded-lg text-xs font-semibold cursor-pointer">
												Confirmed
											</Select.Item>
											<Select.Item value="in_progress" label="In Progress" class="rounded-lg text-xs font-semibold cursor-pointer">
												In Progress
											</Select.Item>
											<Select.Item value="completed" label="Completed" class="rounded-lg text-xs font-semibold cursor-pointer">
												Completed
											</Select.Item>
											<Select.Separator class="my-1 bg-slate-100 dark:bg-slate-800" />
											<Select.Item value="cancelled" label="Cancelled" class="rounded-lg text-xs font-bold text-rose-600 dark:text-rose-400 cursor-pointer">
												{isBn ? 'বাতিল (ওয়ালেট রিফান্ড)' : 'Cancel (Refund if Wallet)'}
											</Select.Item>
										</Select.Content>
									</Select.Root>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			</div>

			{#if bookingsTotal > BOOKINGS_LIMIT}
				<div class="flex items-center justify-between gap-3 pt-2 text-xs text-slate-500 dark:text-slate-400">
					<span>
						{formatNumber(bookingsOffset + 1)}–{formatNumber(Math.min(bookingsOffset + BOOKINGS_LIMIT, bookingsTotal))} / {formatNumber(bookingsTotal)}
					</span>
					<div class="flex items-center gap-2">
						<Button
							variant="outline"
							size="sm"
							disabled={bookingsOffset === 0}
							onclick={() => {
								bookingsOffset = Math.max(0, bookingsOffset - BOOKINGS_LIMIT);
								loadAll();
							}}
							class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1"
						>
							<ChevronLeft class="w-3.5 h-3.5" /> {isBn ? 'আগে' : 'Prev'}
						</Button>
						<Button
							variant="outline"
							size="sm"
							disabled={bookingsOffset + BOOKINGS_LIMIT >= bookingsTotal}
							onclick={() => {
								bookingsOffset += BOOKINGS_LIMIT;
								loadAll();
							}}
							class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1"
						>
							{isBn ? 'পরে' : 'Next'} <ChevronRight class="w-3.5 h-3.5" />
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	{:else if activeTab === 'doc_builder'}
		<!-- Document Requirement Form Builder -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-5">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4">
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
							<FileText class="w-4 h-4 text-[#5B4DFF]" />
							<span>{isBn ? 'ভার্টিক্যাল ও এলাকাভিত্তিক ডকুমেন্ট ফর্ম বিল্ডার' : 'Vertical & Area Document Requirement Builder'}</span>
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{isBn
								? 'টেক্সট, নিউমেরিক, ডেট/টাইম ও ফাইল ফিল্ড যোগ করে প্রতিটি ভার্টিক্যাল ও দেশের জন্য ডকুমেন্ট রিকোয়ারমেন্ট সেট করুন।'
								: 'Configure text, numeric, date/time, and file upload fields per vertical and country.'}
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<select bind:value={docVertical} class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold">
							{#each DOC_VERTICALS as dv}
								<option value={dv.value}>{dv.label}</option>
							{/each}
						</select>
						<select bind:value={docCountry} class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold">
							{#each COUNTRY_OPTIONS as co}
								<option value={co.value}>{co.label}</option>
							{/each}
						</select>
						<Button size="sm" onclick={saveDocRequirements} disabled={savingDocs} class="rounded-xl h-9 px-4 bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
							{savingDocs ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : isBn ? 'ফর্ম সেভ করুন' : 'Save Form'}
						</Button>
					</div>
				</div>

				<div class="flex flex-wrap gap-2">
					<Button variant="outline" size="sm" onclick={() => addDocField('text')} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">+ Text Box</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('number')} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">+ Numeric Box</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('datetime')} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">+ Date / Time</Button>
					<Button variant="outline" size="sm" onclick={() => addDocField('file')} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">+ File Upload</Button>
				</div>

				{#if activeDocFields.length === 0}
					<div class="p-8 rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 text-center text-xs text-slate-400">
						{isBn
							? 'এই ভার্টিক্যাল ও দেশের জন্য এখনো কোনো ডকুমেন্ট ফিল্ড যোগ করা হয়নি। উপরের বাটন থেকে ফিল্ড যোগ করুন।'
							: 'No fields configured for this vertical & country yet. Use the buttons above to add fields.'}
					</div>
				{:else}
					<div class="space-y-2.5">
						{#each activeDocFields as fld (fld.id)}
							<div class="grid grid-cols-1 sm:grid-cols-5 gap-2 items-center p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
								<input bind:value={fld.label} placeholder="Field Label (EN)" class="h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-semibold" />
								<input bind:value={fld.label_bn} placeholder="Field Label (BN)" class="h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs" />
								<select bind:value={fld.type} class="h-9 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-bold">
									<option value="text">Text</option>
									<option value="number">Numeric</option>
									<option value="datetime">Date / Time</option>
									<option value="file">File Upload</option>
								</select>
								<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-300 cursor-pointer">
									<input type="checkbox" bind:checked={fld.required} class="accent-[#5B4DFF]" />
									<span>{isBn ? 'বাধ্যতামূলক' : 'Required'}</span>
								</label>
								<div class="flex justify-end">
									<Button variant="ghost" size="sm" onclick={() => removeDocField(fld.id)} class="text-rose-600 dark:text-rose-400 text-xs font-bold cursor-pointer" aria-label="Remove field">
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>

		<!-- Country & Vertical Visibility Control (ALL Core + 8 Super-App Verticals) -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-4">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-3">
					<div>
						<h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
							<Globe class="w-4 h-4 text-[#5B4DFF]" />
							<span>{isBn ? 'দেশ ও সার্ভিস ভিজিবিলিটি কন্ট্রোল (চালু/বন্ধ)' : 'Country & Service Visibility Control (ON/OFF)'}</span>
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{isBn
								? 'ডিফল্টভাবে সব সার্ভিস সব দেশে চালু থাকে। এখান থেকে যেকোনো দেশের জন্য যেকোনো সার্ভিস বন্ধ, চালু, এডিট বা ডিলিট করতে পারবেন।'
								: 'All services display everywhere by default. Toggle, edit, or delete country-specific visibility rules here.'}
						</p>
					</div>
					<div class="flex gap-2">
						<Button variant="outline" size="sm" onclick={addVisRule} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
							+ {isBn ? 'রুল যোগ করুন' : 'Add Rule'}
						</Button>
						<Button size="sm" onclick={saveVisRules} disabled={savingVis} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
							{savingVis ? '...' : isBn ? 'ভিজিবিলিটি সেভ' : 'Save Visibility'}
						</Button>
					</div>
				</div>
				{#if visRules.length === 0}
					<p class="text-xs text-slate-400">
						{isBn
							? 'বর্তমানে কোনো কাস্টম অফ-রুল নেই — সব সার্ভিস সব দেশে চালু আছে।'
							: 'No custom overrides — all services are currently visible in all countries.'}
					</p>
				{:else}
					<div class="space-y-2">
						{#each visRules as vr (vr.id)}
							<div class="grid grid-cols-1 sm:grid-cols-5 gap-2 items-center p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
								<select bind:value={vr.vertical} class="h-9 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-bold">
									{#each ALL_VISIBILITY_VERTICALS as vOpt}
										<option value={vOpt.value}>{isBn ? vOpt.bn : vOpt.en}</option>
									{/each}
								</select>
								<select bind:value={vr.country} class="h-9 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-bold">
									{#each COUNTRY_OPTIONS as co}
										<option value={co.value}>{co.label}</option>
									{/each}
								</select>
								<label class="flex items-center gap-2 text-xs font-bold cursor-pointer">
									<input type="checkbox" bind:checked={vr.enabled} class="accent-[#5B4DFF]" />
									<span class={vr.enabled ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}>
										{vr.enabled ? (isBn ? 'চালু (ON)' : 'Enabled (ON)') : isBn ? 'বন্ধ (OFF)' : 'Disabled (OFF)'}
									</span>
								</label>
								<input bind:value={vr.note} placeholder={isBn ? 'নোট (ঐচ্ছিক)' : 'Note (optional)'} class="h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs" />
								<div class="flex justify-end">
									<Button variant="ghost" size="sm" onclick={() => (visRules = visRules.filter((x) => x.id !== vr.id))} class="text-rose-600 dark:text-rose-400 text-xs cursor-pointer" aria-label="Delete rule">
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
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-3">
				<h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<ShieldCheck class="w-4 h-4 text-emerald-500" />
					<span>{isBn ? 'ফার্মেসি প্রেসক্রিপশন এডিট ও ভিউ অডিট লগ' : 'Pharmacy Prescription Edit & View Audit Logs'}</span>
				</h3>
				{#if rxAuditLogs.length === 0}
					<p class="text-xs text-slate-400">
						{isBn ? 'এখনো কোনো প্রেসক্রিপশন এডিট বা অরিজিনাল ভিউ লগ নেই।' : 'No prescription edit or original-view logs yet.'}
					</p>
				{:else}
					<div class="space-y-2 max-h-64 overflow-y-auto">
						{#each rxAuditLogs as lg (lg.id)}
							<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 text-xs space-y-1">
								<div class="flex items-center justify-between font-bold text-slate-900 dark:text-white">
									<span>{lg.edited_by_name} · <span class="text-[#5B4DFF] dark:text-indigo-400">{lg.action_type}</span></span>
									<span class="text-[10px] text-slate-400 font-mono">{fmtDate(lg.created_at)}</span>
								</div>
								{#if lg.reason}<p class="text-[11px] text-slate-600 dark:text-slate-300">Reason: {lg.reason}</p>{/if}
								{#if lg.new_text}
									<p class="text-[11px] text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950/40 p-1.5 rounded">
										Updated: {lg.new_text}
									</p>
								{/if}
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

<!-- Offer Delete Confirmation Modal -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{isBn ? 'অফার ডিলিট করবেন?' : 'Delete Service Offer?'}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1">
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

<!-- Safe Booking Cancel & Refund Confirmation Modal -->
<Dialog.Root open={!!cancelTarget} onOpenChange={(v) => !v && !cancellingBooking && (cancelTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<AlertTriangle class="w-5 h-5 text-rose-600" />
				<span>{isBn ? 'বুকিং বাতিল ও রিফান্ড নিশ্চিত করুন' : 'Confirm Booking Cancellation'}</span>
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1 space-y-2">
				<p>
					{isBn
						? `আপনি কি নিশ্চিতভাবে #${cancelTarget?.booking_number} (${cancelTarget?.service_title}) বাতিল করতে চান?`
						: `Are you sure you want to cancel #${cancelTarget?.booking_number} (${cancelTarget?.service_title})?`}
				</p>
				{#if cancelTarget?.payment_method === 'wallet' && cancelTarget?.payment_status === 'paid'}
					<div class="p-2.5 rounded-xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-500/30 text-amber-800 dark:text-amber-300 font-semibold">
						{isBn
							? `এই বুকিংয়ের ${formatPrice((cancelTarget.amount_paisa || 0) / 100)} কাস্টমারের ওয়ালেটে স্বয়ংক্রিয়ভাবে রিফান্ড হয়ে যাবে এবং পরে আর আন-ক্যান্সেল করা যাবে না।`
							: `${formatPrice((cancelTarget.amount_paisa || 0) / 100)} will be automatically refunded to the customer's wallet. This cannot be undone.`}
					</div>
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<div class="pt-3">
			<label for="vb-cancel-reason" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
				{isBn ? 'বাতিলের কারণ (ঐচ্ছিক)' : 'Cancellation Reason (Optional)'}
			</label>
			<textarea
				id="vb-cancel-reason"
				rows="2"
				bind:value={cancelReason}
				placeholder={isBn ? 'যেমন: কাস্টমার অনুরোধ / স্লট খালি নেই' : 'e.g. Customer request / Slot unavailable'}
				class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs focus:border-[#5B4DFF] focus:outline-none"
			></textarea>
		</div>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button variant="outline" size="sm" disabled={cancellingBooking} onclick={() => (cancelTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{isBn ? 'ফিরে যান' : 'Keep Booking'}
			</Button>
			<Button variant="destructive" size="sm" disabled={cancellingBooking} onclick={confirmCancelBooking} class="rounded-xl text-xs font-bold cursor-pointer">
				{#if cancellingBooking}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{isBn ? 'হ্যাঁ, বাতিল করুন' : 'Confirm Cancel'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Booking Details Preview Modal -->
<Dialog.Root open={!!detailBooking} onOpenChange={(v) => { if (!v) { detailBooking = null; editingBooking = false; } }}>
	<Dialog.Content class="max-w-lg max-h-[90vh] overflow-y-auto rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		{#if detailBooking}
			<Dialog.Header>
				<div class="flex items-center gap-2 flex-wrap">
					<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 text-[10px] font-bold">{detailBooking.vertical}</Badge>
					<Badge class="border text-[10px] font-bold {bookingStatusBadge(detailBooking.status)}">{detailBooking.status}</Badge>
				</div>
				<Dialog.Title class="text-lg font-black text-slate-900 dark:text-white mt-1">
					#{detailBooking.booking_number} — {detailBooking.service_title}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400">
					{detailBooking.provider_name || ''} • {fmtDate(detailBooking.created_at)}
				</Dialog.Description>
			</Dialog.Header>

			{#if editingBooking}
				<div class="space-y-3 pt-3 text-xs">
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{isBn ? 'শিডিউল তারিখ ও সময়' : 'Scheduled Date & Time'}</label>
						<input type="datetime-local" bind:value={bookingEditForm.scheduled_at} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
					</div>
					<div class="grid grid-cols-2 gap-3">
						<div>
							<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{isBn ? 'প্রোভাইডার / স্টাফ' : 'Provider Name'}</label>
							<input type="text" bind:value={bookingEditForm.provider_name} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
						</div>
						<div>
							<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{isBn ? 'মূল্য (৳)' : 'Amount (BDT)'}</label>
							<input type="number" step="0.01" min="0" bind:value={bookingEditForm.amount_bdt} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs font-mono" />
						</div>
					</div>
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{isBn ? 'ঠিকানা' : 'Service Address'}</label>
						<input type="text" bind:value={bookingEditForm.address} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
					</div>
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{isBn ? 'নোট' : 'Notes'}</label>
						<textarea rows="3" bind:value={bookingEditForm.notes} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"></textarea>
					</div>
				</div>

				<Dialog.Footer class="flex justify-end gap-2 pt-4">
					<Button variant="outline" size="sm" onclick={() => (editingBooking = false)} disabled={savingBooking} class="rounded-xl text-xs font-bold cursor-pointer">
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button size="sm" onclick={saveBookingEdit} disabled={savingBooking} class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4B3DE8] text-white cursor-pointer">
						{savingBooking ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'সংরক্ষণ করুন' : 'Save Changes')}
					</Button>
				</Dialog.Footer>
			{:else}
			<div class="space-y-3 pt-3 text-xs">
				<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 space-y-2">
					<div class="flex items-center justify-between">
						<span class="text-slate-500 dark:text-slate-400">{isBn ? 'কাস্টমার' : 'Customer'}</span>
						<span class="font-bold text-slate-900 dark:text-white">{detailBooking.customer_name}</span>
					</div>
					{#if detailBooking.customer_phone}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{isBn ? 'ফোন' : 'Phone'}</span>
							<a href="tel:{detailBooking.customer_phone}" class="font-mono font-bold text-blue-600 dark:text-blue-400 hover:underline inline-flex items-center gap-1">
								<Phone class="w-3 h-3" /> {detailBooking.customer_phone}
							</a>
						</div>
					{/if}
					<div class="flex items-center justify-between">
						<span class="text-slate-500 dark:text-slate-400">{isBn ? 'মূল্য ও পেমেন্ট' : 'Amount & Payment'}</span>
						<span class="font-mono font-bold text-emerald-600 dark:text-emerald-400">
							{formatPrice((detailBooking.amount_paisa || 0) / 100)} ({detailBooking.payment_method} / {detailBooking.payment_status})
						</span>
					</div>
					{#if detailBooking.scheduled_at}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400 flex items-center gap-1"><Calendar class="w-3 h-3" /> {isBn ? 'শিডিউল সময়' : 'Scheduled'}</span>
							<span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{fmtDate(detailBooking.scheduled_at)}</span>
						</div>
					{/if}
					{#if detailBooking.ticket_code}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{isBn ? 'টিকেট কোড' : 'Ticket Code'}</span>
							<span class="font-mono font-bold text-slate-900 dark:text-white">{detailBooking.ticket_code}</span>
						</div>
					{/if}
					{#if detailBooking.seat_labels?.length > 0}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{isBn ? 'নির্বাচিত সিট' : 'Seats'}</span>
							<span class="font-bold text-amber-700 dark:text-amber-300">{detailBooking.seat_labels.join(', ')}</span>
						</div>
					{/if}
				</div>

				{#if detailBooking.address}
					<div class="p-3 rounded-xl border border-slate-200 dark:border-slate-800">
						<div class="text-[10px] font-bold text-slate-400 uppercase mb-0.5">{isBn ? 'ঠিকানা' : 'Address'}</div>
						<p class="font-semibold text-slate-800 dark:text-slate-200">{detailBooking.address}</p>
					</div>
				{/if}

				{#if detailBooking.notes}
					<div class="p-3 rounded-xl border border-slate-200 dark:border-slate-800">
						<div class="text-[10px] font-bold text-slate-400 uppercase mb-0.5">{isBn ? 'কাস্টমারের নোট' : 'Customer Notes'}</div>
						<p class="text-slate-700 dark:text-slate-300">{detailBooking.notes}</p>
					</div>
				{/if}

				{#if detailBooking.cancel_reason}
					<div class="p-3 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300">
						<strong>{isBn ? 'বাতিলের কারণ:' : 'Cancel Reason:'}</strong> {detailBooking.cancel_reason}
					</div>
				{/if}

				{#if detailBooking.diagnosis}
					<div class="p-3.5 rounded-xl bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-500/30 space-y-1.5">
						<div class="font-bold text-emerald-800 dark:text-emerald-300 flex items-center gap-1.5">
							<Stethoscope class="w-3.5 h-3.5" />
							<span>{isBn ? 'ই-প্রেসক্রিপশন সারাংশ' : 'E-Prescription Summary'}</span>
						</div>
						<p class="text-slate-800 dark:text-slate-200"><strong>Diagnosis:</strong> {detailBooking.diagnosis}</p>
						{#if detailBooking.prescription_notes}
							<p class="text-slate-600 dark:text-slate-300">{detailBooking.prescription_notes}</p>
						{/if}
					</div>
				{/if}
			</div>

			<Dialog.Footer class="flex justify-end gap-2 pt-4">
				{#if detailBooking.status !== 'completed' && detailBooking.status !== 'cancelled'}
					<Button variant="outline" size="sm" onclick={() => startBookingEdit(detailBooking)} class="rounded-xl text-xs font-bold border-[#5B4DFF]/30 text-[#5B4DFF] hover:bg-[#5B4DFF]/5 cursor-pointer">
						{isBn ? 'বুকিং এডিট করুন' : 'Edit Booking'}
					</Button>
				{/if}
				<Button variant="outline" size="sm" onclick={() => { detailBooking = null; editingBooking = false; }} class="rounded-xl text-xs font-bold cursor-pointer">
					{isBn ? 'বন্ধ করুন' : 'Close'}
				</Button>
			</Dialog.Footer>
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
