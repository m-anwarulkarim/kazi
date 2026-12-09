<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { VERTICALS_CATALOG, VERTICAL_SLUGS, type VerticalOffer } from '$lib/config/verticals-catalog';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import VerticalIcon from '$lib/components/verticals/VerticalIcon.svelte';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber, formatPrice, t } from '$lib/i18n/index.svelte.js';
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
		Layers,
		ChevronDown,
		Sliders,
		Inbox
	} from 'lucide-svelte';
	import {
		type DocField,
		type DocRule,
		type VisibilityRule,
		type RxAuditLog,
		ALL_VISIBILITY_VERTICALS,
		DOC_VERTICALS,
		getCountryOptions
	} from './_lib/constants';

	let isBn = $derived(i18n.isBangla);
	let activeTab = $state<'offers' | 'bookings' | 'doc_builder' | 'service_tree'>('offers');

	// Vertical -> Service tree (per-country enable/sort/onboarding config)
	interface ServiceTreeNode {
		id: string;
		vertical_id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		country_service_id?: string | null;
		country_enabled: boolean;
		country_sort_order: number;
		country_config?: Record<string, any> | null;
	}
	interface VerticalTreeNode {
		id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		services: ServiceTreeNode[];
	}
	let serviceTree = $state<VerticalTreeNode[]>([]);
	let serviceTreeLoading = $state(false);
	let expandedVerticals = $state<Set<string>>(new Set());
	let configDrawerService = $state<ServiceTreeNode | null>(null);
	let configDrawerOnboarding = $state<Record<string, boolean>>({});
	let configDrawerMenus = $state<string[]>([]);
	let savingServiceTree = $state(false);

	const ONBOARDING_FIELD_KEYS: { key: string; label: string }[] = [
		{ key: 'cuisines', label: 'Cuisines' },
		{ key: 'spice_level', label: 'Spice Level' },
		{ key: 'prep_time', label: 'Avg Prep Time' },
		{ key: 'drug_license', label: 'Drug License' },
		{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
		{ key: 'postcode', label: 'Postcode Required' }
	];

	async function loadServiceTree() {
		serviceTreeLoading = true;
		try {
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree');
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data;
				if (expandedVerticals.size === 0) {
					expandedVerticals = new Set(res.data.map((v) => v.id));
				}
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load the vertical/service tree');
		} finally {
			serviceTreeLoading = false;
		}
	}

	function toggleVerticalExpanded(id: string) {
		const next = new Set(expandedVerticals);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedVerticals = next;
	}

	async function toggleServiceEnabled(svc: ServiceTreeNode) {
		const nextEnabled = !svc.country_enabled;
		svc.country_enabled = nextEnabled; // optimistic
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: nextEnabled,
				sort_order: svc.country_sort_order,
				config: svc.country_config || {}
			});
		} catch (err: any) {
			svc.country_enabled = !nextEnabled;
			toast.error(err?.message || 'Could not update service');
		}
	}

	async function updateServiceSortOrder(svc: ServiceTreeNode, value: number) {
		svc.country_sort_order = value;
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: svc.country_enabled,
				sort_order: value,
				config: svc.country_config || {}
			});
		} catch (err: any) {
			toast.error(err?.message || 'Could not update sort order');
		}
	}

	function openConfigDrawer(svc: ServiceTreeNode) {
		configDrawerService = svc;
		const cfg = svc.country_config || {};
		const onboarding: Record<string, boolean> = {};
		for (const f of ONBOARDING_FIELD_KEYS) {
			onboarding[f.key] = !!(cfg.onboarding_fields && cfg.onboarding_fields[f.key]);
		}
		configDrawerOnboarding = onboarding;
		configDrawerMenus = Array.isArray(cfg.default_menus) ? [...cfg.default_menus] : [];
	}

	$effect(() => {
		if (activeTab === 'service_tree' && serviceTree.length === 0 && !serviceTreeLoading) {
			void loadServiceTree();
		}
	});

	async function saveConfigDrawer() {
		if (!configDrawerService) return;
		savingServiceTree = true;
		const svc = configDrawerService;
		const newConfig = {
			...(svc.country_config || {}),
			onboarding_fields: configDrawerOnboarding,
			default_menus: configDrawerMenus
		};
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: svc.country_enabled,
				sort_order: svc.country_sort_order,
				config: newConfig
			});
			svc.country_config = newConfig;
			toast.success(t('ui_save_form') || 'Saved');
			configDrawerService = null;
		} catch (err: any) {
			toast.error(err?.message || 'Could not save onboarding config');
		} finally {
			savingServiceTree = false;
		}
	}

	// Document Requirement Form Builder state
	let docRules = $state<DocRule[]>([]);
	let docVertical = $state('pharmacy');
	let docCountry = $state(country.code || 'BD');
	let savingDocs = $state(false);

	// Country & Vertical Visibility Control
	let visRules = $state<VisibilityRule[]>([]);
	let savingVis = $state(false);
	let rxAuditLogs = $state<RxAuditLog[]>([]);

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
				toast.success(t('ui_visibility_rules_saved'));
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error(t('p4_server_error'));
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
			label_bn: '',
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
				toast.success(t('ui_document_requirements_saved'));
			} else {
				toast.error(res.error || 'Failed to save');
			}
		} catch {
			toast.error(t('p4_server_error'));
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
				toast.success(t('ui_booking_updated'));
				editingBooking = false;
				detailBooking = null;
				await loadAll();
			} else {
				toast.error(res.error || (t('ui_failed_to_update_booking')));
			}
		} catch {
			toast.error(t('ui_failed_to_update_booking'));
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
			toast.success(t('ui_copied_3', { p0: val }));
			setTimeout(() => {
				if (copiedCode === val) copiedCode = '';
			}, 2000);
		} catch {
			toast.error(t('copy_failed'));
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
			? t('ui_all_8_verticals')
			: isBn
				? VERTICALS_CATALOG[filterVertical]?.titleBn || filterVertical
				: VERTICALS_CATALOG[filterVertical]?.title || filterVertical
	);

	const STATUS_FILTER_OPTIONS = [
		{ value: 'all', label: 'All Statuses', dot: 'bg-slate-400' },
		{ value: 'confirmed', label: 'Confirmed', dot: 'bg-indigo-500' },
		{ value: 'in_progress', label: 'In Progress', dot: 'bg-blue-500' },
		{ value: 'completed', label: 'Completed', dot: 'bg-emerald-500' },
		{ value: 'cancelled', label: 'Cancelled', dot: 'bg-rose-500' }
	];

	const selectedStatusLabel = $derived.by(() => {
		const found = STATUS_FILTER_OPTIONS.find((s) => s.value === filterStatus);
		return found ? found.label : filterStatus;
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
						? t('ui_offer_updated')
						: t('ui_offer_created')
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
						? t('ui_offer_activated')
						: t('ui_offer_paused')
				);
			} else {
				toast.error(res.error || res.message || (t('ui_status_update_failed_3')));
			}
		} catch {
			toast.error(t('ui_network_error'));
		}
	}

	async function confirmDeleteOffer() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/verticals/offers/${deleteTarget.id}`);
			if (res.success) {
				toast.success(t('ui_offer_deleted'));
				deleteTarget = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Delete failed');
			}
		} catch {
			toast.error(t('ui_delete_failed_3'));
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
					t('ui_status_updated_to_2', { p0: nextStatus })
				);
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Status update failed');
			}
		} catch {
			toast.error(t('ui_status_update_failed'));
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
					t('ui_booking_cancelled_refunded_if_applicable')
				);
				cancelTarget = null;
				cancelReason = '';
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Cancellation failed');
			}
		} catch {
			toast.error(t('ui_cancellation_failed'));
		} finally {
			cancellingBooking = false;
		}
	}

	async function handleSavePrescription(bookingId: string, payload: Record<string, any>) {
		savingRx = true;
		try {
			const res = await api.put(`/admin/verticals/bookings/${bookingId}/prescription`, payload);
			if (res.success) {
				toast.success(t('ui_e_prescription_saved'));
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
	<title>{t('ui_service_verticals_manager_kazi_admin')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center shrink-0">
					<Sparkles class="w-5 h-5" />
				</span>
				<span>{t('ui_superapp_verticals_bookings_manager')}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('ui_manage_live_service_offers_interactive_sea')}
			</p>
		</div>

		<div class="flex items-center gap-2 shrink-0">
			<Button variant="outline" size="sm" onclick={loadAll} disabled={loading} class="rounded-xl h-10 text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				{t('refresh')}
			</Button>
			<Button size="sm" onclick={openCreateModal} class="rounded-xl h-10 px-4 bg-[#5B4DFF] hover:bg-[#4b3df0] text-white text-xs font-bold cursor-pointer shadow-xs">
				<Plus class="w-4 h-4 mr-1.5" />
				{t('ui_add_service_offer')}
			</Button>
		</div>
	</div>

	<!-- Quick Cross-Links for Core Store Verticals (prevents confusion with Food/Mart/Pharmacy) -->
	<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-900/60 px-3.5 py-2 text-xs">
		<span class="text-slate-600 dark:text-slate-400 font-medium">
			Looking for Food, Turbo Mart or Pharmacy store types & core services?
		</span>
		<div class="flex items-center gap-2">
			<a
				href="/admin/business-types"
				class="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 py-1 font-bold text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] transition-colors"
			>
				Business Types
			</a>
			<a
				href="/admin/services"
				class="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 py-1 font-bold text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] transition-colors"
			>
				Platform Services
			</a>
		</div>
	</div>

	<!-- Top KPI Summary Strip (Server-Accurate Totals) -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{t('ui_total_offers')}</p>
				<p class="text-2xl font-black text-slate-900 dark:text-white mt-1 font-mono">{formatNumber(offersTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{t('ui_active_live_3')}</p>
				<p class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-1 font-mono">{formatNumber(activeOffersTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{t('ui_total_bookings')}</p>
				<p class="text-2xl font-black text-[#5B4DFF] dark:text-indigo-400 mt-1 font-mono">{formatNumber(bookingsTotal)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4">
				<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{t('ui_gross_bookings_value')}</p>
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
				{t('ui_offers_catalog', { p0: offersTotal })}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'bookings')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'bookings'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{t('ui_customer_bookings_rx', { p0: bookingsTotal })}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'doc_builder')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'doc_builder'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{t('ui_docs_visibility_control')}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'service_tree')}
				class="px-4 py-2 rounded-xl text-xs font-bold cursor-pointer transition-all {activeTab === 'service_tree'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{t('ui_service_tree') || 'Service Tree'}
			</button>
		</div>

		{#if activeTab !== 'doc_builder' && activeTab !== 'service_tree'}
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
							label={t('ui_all_8_verticals')}
							class="rounded-xl px-2.5 py-2 text-xs font-bold cursor-pointer data-[highlighted]:bg-[#5B4DFF]/10 data-[highlighted]:text-[#5B4DFF] dark:data-[highlighted]:text-indigo-300"
						>
							<span class="inline-flex items-center gap-2">
								<span class="w-6 h-6 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
									<Layers class="w-3.5 h-3.5" />
								</span>
								<span>{t('ui_all_8_verticals')}</span>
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
									label={stOpt.label}
									class="rounded-xl px-2.5 py-2 text-xs font-semibold cursor-pointer data-[highlighted]:bg-[#5B4DFF]/10 data-[highlighted]:text-[#5B4DFF] dark:data-[highlighted]:text-indigo-300"
								>
									<span class="inline-flex items-center gap-2">
										<span class="w-2 h-2 rounded-full {stOpt.dot}"></span>
										<span>{stOpt.label}</span>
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
						placeholder={t('ui_search_2')}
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
			<p class="text-xs font-medium">{t('loading')}</p>
		</div>
	{:else if activeTab === 'offers'}
		{#if offers.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900">
				<CardContent class="p-12 text-center space-y-3">
					<p class="text-base font-black text-slate-800 dark:text-slate-100">{t('ui_no_service_offers_yet')}</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 max-w-md mx-auto">
						{t('ui_add_your_first_verified_provider_offer_to_')}
					</p>
					<Button size="sm" onclick={openCreateModal} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
						<Plus class="w-3.5 h-3.5 mr-1.5" />
						{t('ui_create_first_offer')}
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
								<span>{t('ui_bookings', { p0: offer.bookings_count })}</span>
								{#if offer.total_capacity}
									<span>
										Slots: {offer.remaining_capacity ?? offer.total_capacity}/{offer.total_capacity}
									</span>
								{/if}
								<span class="inline-flex items-center gap-1">
									{#if offer.rating_count > 0}
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500 shrink-0" />
										<span>{Number(offer.rating_avg).toFixed(1)}</span>
									{:else}
										{t('ui_no_reviews')}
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
									{#if offer.is_active}<ToggleRight class="w-5 h-5" /> {t('active')}{:else}<ToggleLeft class="w-5 h-5" /> {t('mads_status_paused')}{/if}
								</button>

								<div class="flex items-center gap-1.5">
									<Button variant="outline" size="sm" onclick={() => openEditModal(offer)} class="h-8 rounded-lg text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
										<Pencil class="w-3.5 h-3.5 mr-1" /> {t('co_edit')}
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
							<ChevronLeft class="w-3.5 h-3.5" /> {t('ui_prev')}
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
							{t('ui_next')} <ChevronRight class="w-3.5 h-3.5" />
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	{:else if activeTab === 'bookings'}
		{#if bookings.length === 0}
			<Card class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900">
				<CardContent class="p-12 text-center text-xs text-slate-500 dark:text-slate-400">
					{t('ui_no_vertical_service_bookings_found')}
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
										{t('cancel_reason')} {b.cancel_reason}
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
									<span>{t('ref_btn_view')}</span>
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
										{b.diagnosis ? (t('ui_edit_rx')) : t('ui_write_rx')}
									</Button>
								{/if}

								{#if isCancelled}
									<span class="inline-flex items-center px-2.5 h-8 rounded-lg bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300 text-[11px] font-bold">
										{b.payment_status === 'refunded'
											? t('ui_cancelled_refunded')
											: t('ui_cancelled_locked')}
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
												{t('ui_cancel_refund_if_wallet')}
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
							<ChevronLeft class="w-3.5 h-3.5" /> {t('ui_prev')}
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
							{t('ui_next')} <ChevronRight class="w-3.5 h-3.5" />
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
							<span>{t('ui_vertical_area_document_requirement_builder')}</span>
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('ui_configure_text_numeric_date_time_and_file_')}
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<select bind:value={docVertical} class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold">
							{#each DOC_VERTICALS as dv}
								<option value={dv.value}>{dv.label}</option>
							{/each}
						</select>
						<select bind:value={docCountry} class="h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold">
							{#each getCountryOptions() as co}
								<option value={co.value}>{co.label}</option>
							{/each}
						</select>
						<Button size="sm" onclick={saveDocRequirements} disabled={savingDocs} class="rounded-xl h-9 px-4 bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
							{savingDocs ? (t('ui_saving')) : t('ui_save_form')}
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
						{t('ui_no_fields_configured_for_this_vertical_cou')}
					</div>
				{:else}
					<div class="space-y-2.5">
						{#each activeDocFields as fld (fld.id)}
							<div class="grid grid-cols-1 sm:grid-cols-4 gap-2 items-center p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
								<input bind:value={fld.label} placeholder="Field Label" class="h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-semibold" />
								<select bind:value={fld.type} class="h-9 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-bold">
									<option value="text">Text</option>
									<option value="number">Numeric</option>
									<option value="datetime">Date / Time</option>
									<option value="file">File Upload</option>
								</select>
								<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-300 cursor-pointer">
									<input type="checkbox" bind:checked={fld.required} class="accent-[#5B4DFF]" />
									<span>{t('ui_required')}</span>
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
							<span>{t('ui_country_service_visibility_control_on_off')}</span>
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('ui_all_services_display_everywhere_by_default')}
						</p>
					</div>
					<div class="flex gap-2">
						<Button variant="outline" size="sm" onclick={addVisRule} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
							+ {t('ui_add_rule')}
						</Button>
						<Button size="sm" onclick={saveVisRules} disabled={savingVis} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
							{savingVis ? '...' : t('ui_save_visibility')}
						</Button>
					</div>
				</div>
				{#if visRules.length === 0}
					<p class="text-xs text-slate-400">
						{t('ui_no_custom_overrides_all_services_are_curre')}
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
									{#each getCountryOptions() as co}
										<option value={co.value}>{co.label}</option>
									{/each}
								</select>
								<label class="flex items-center gap-2 text-xs font-bold cursor-pointer">
									<input type="checkbox" bind:checked={vr.enabled} class="accent-[#5B4DFF]" />
									<span class={vr.enabled ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}>
										{vr.enabled ? (t('ui_enabled_on')) : t('ui_disabled_off')}
									</span>
								</label>
								<input bind:value={vr.note} placeholder={t('note_optional')} class="h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs" />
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
					<span>{t('ui_pharmacy_prescription_edit_view_audit_logs')}</span>
				</h3>
				{#if rxAuditLogs.length === 0}
					<p class="text-xs text-slate-400">
						{t('ui_no_prescription_edit_or_original_view_logs')}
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
	{:else if activeTab === 'service_tree'}
		<!-- Vertical -> Service Tree: per-country enable/sort/onboarding config -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-4">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-4">
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
							<Layers class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ui_service_tree') || 'Vertical -> Service Tree'}</span>
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('ui_service_tree_subtitle') ||
								'Enable or disable each service for the active country, set its display order, and configure which onboarding fields merchants see.'}
						</p>
					</div>
					<span class="rounded-lg bg-emerald-50 dark:bg-emerald-950/50 px-2.5 py-1 text-[11px] font-bold text-emerald-700 dark:text-emerald-400">
						{country.code || '—'}
					</span>
				</div>

				{#if serviceTreeLoading}
					<div class="flex items-center justify-center py-12 text-slate-400">
						<Loader2 class="w-5 h-5 animate-spin" />
					</div>
				{:else if serviceTree.length === 0}
					<div class="flex flex-col items-center justify-center py-12 text-slate-400 gap-2">
						<Inbox class="w-7 h-7" />
						<p class="text-xs font-semibold">{t('ui_no_verticals_yet') || 'No verticals yet'}</p>
					</div>
				{:else}
					<div class="space-y-2">
						{#each serviceTree as v (v.id)}
							<div class="rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden">
								<button
									type="button"
									onclick={() => toggleVerticalExpanded(v.id)}
									aria-label={v.name}
									class="w-full flex items-center justify-between gap-2 px-3.5 py-2.5 bg-slate-50 dark:bg-slate-800/60 cursor-pointer"
								>
									<span class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white">
										<ChevronDown class="w-3.5 h-3.5 transition-transform {expandedVerticals.has(v.id) ? '' : '-rotate-90'}" />
										{v.name}
									</span>
									<span class="text-[11px] font-semibold text-slate-400">
										{v.services.length} {t('ui_services') || 'services'}
									</span>
								</button>
								{#if expandedVerticals.has(v.id)}
									<div class="divide-y divide-slate-100 dark:divide-slate-800">
										{#each v.services as svc (svc.id)}
											<div class="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5">
												<span class="text-xs font-semibold text-slate-700 dark:text-slate-200">{svc.name}</span>
												<div class="flex items-center gap-2">
													<Input
														type="number"
														value={svc.country_sort_order}
														oninput={(e: Event) => updateServiceSortOrder(svc, Number((e.target as HTMLInputElement).value) || 0)}
														class="h-7 w-16 text-center text-xs px-1"
													/>
													<button
														type="button"
														onclick={() => openConfigDrawer(svc)}
														title={t('ui_configure_onboarding_fields') || 'Configure onboarding fields'}
														class="flex h-7 w-7 items-center justify-center rounded-lg border border-slate-200 dark:border-slate-700 text-slate-500 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
													>
														<Sliders class="w-3.5 h-3.5" />
													</button>
													<button
														type="button"
														onclick={() => toggleServiceEnabled(svc)}
														class="relative inline-flex h-5 w-9 items-center rounded-full transition-colors cursor-pointer {svc.country_enabled
															? 'bg-emerald-500'
															: 'bg-slate-300 dark:bg-slate-600'}"
													>
														<span
															class="inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform {svc.country_enabled
																? 'translate-x-4.5'
																: 'translate-x-0.5'}"
														></span>
													</button>
												</div>
											</div>
										{/each}
									</div>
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
<Dialog.Root open={!!configDrawerService} onOpenChange={(v) => !v && (configDrawerService = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{t('ui_configure_onboarding_fields') || 'Configure onboarding fields'} — {configDrawerService?.name}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400">
				{t('ui_onboarding_fields') || 'Onboarding fields shown to merchants signing up for this service'}
			</p>
			<div class="grid grid-cols-2 gap-2">
				{#each ONBOARDING_FIELD_KEYS as f (f.key)}
					<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
						<input
							type="checkbox"
							checked={configDrawerOnboarding[f.key] ?? false}
							onchange={(e: Event) => (configDrawerOnboarding = { ...configDrawerOnboarding, [f.key]: (e.target as HTMLInputElement).checked })}
							class="accent-[#5B4DFF]"
						/>
						{f.label}
					</label>
				{/each}
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (configDrawerService = null)}>
				{t('ui_cancel') || 'Cancel'}
			</Button>
			<Button size="sm" onclick={saveConfigDrawer} disabled={savingServiceTree} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingServiceTree ? (t('ui_saving') || 'Saving...') : (t('ui_save') || 'Save')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{t('ui_delete_service_offer')}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1">
				Deleting "{deleteTarget?.title}" will remove it from public listings while preserving past booking records.
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button variant="outline" size="sm" onclick={() => (deleteTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{t('p4_cancel')}
			</Button>
			<Button variant="destructive" size="sm" disabled={deleting} onclick={confirmDeleteOffer} class="rounded-xl text-xs font-bold cursor-pointer">
				{#if deleting}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{t('ui_delete_offer')}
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
				<span>{t('ui_confirm_booking_cancellation')}</span>
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1 space-y-2">
				<p>
					Are you sure you want to cancel #{cancelTarget?.booking_number} ({cancelTarget?.service_title})?
				</p>
				{#if cancelTarget?.payment_method === 'wallet' && cancelTarget?.payment_status === 'paid'}
					<div class="p-2.5 rounded-xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-500/30 text-amber-800 dark:text-amber-300 font-semibold">
						{t('ui_will_be_automatically_refunded_to_the_cust', { p0: formatPrice((cancelTarget.amount_paisa || 0) / 100) })}
					</div>
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<div class="pt-3">
			<label for="vb-cancel-reason" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
				{t('ui_cancellation_reason_optional')}
			</label>
			<textarea
				id="vb-cancel-reason"
				rows="2"
				bind:value={cancelReason}
				placeholder={t('ui_e_g_customer_request_slot_unavailable')}
				class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white text-xs focus:border-[#5B4DFF] focus:outline-none"
			></textarea>
		</div>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button variant="outline" size="sm" disabled={cancellingBooking} onclick={() => (cancelTarget = null)} class="rounded-xl text-xs font-bold cursor-pointer">
				{t('ui_keep_booking_2')}
			</Button>
			<Button variant="destructive" size="sm" disabled={cancellingBooking} onclick={confirmCancelBooking} class="rounded-xl text-xs font-bold cursor-pointer">
				{#if cancellingBooking}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
				{t('ui_confirm_cancel')}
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
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{t('ui_scheduled_date_time')}</label>
						<input type="datetime-local" bind:value={bookingEditForm.scheduled_at} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
					</div>
					<div class="grid grid-cols-2 gap-3">
						<div>
							<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{t('ui_provider_name')}</label>
							<input type="text" bind:value={bookingEditForm.provider_name} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
						</div>
						<div>
							<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{t('ui_amount_bdt')}</label>
							<input type="number" step="0.01" min="0" bind:value={bookingEditForm.amount_bdt} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs font-mono" />
						</div>
					</div>
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{t('ui_service_address_2')}</label>
						<input type="text" bind:value={bookingEditForm.address} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs" />
					</div>
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">{t('notes_70')}</label>
						<textarea rows="3" bind:value={bookingEditForm.notes} class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"></textarea>
					</div>
				</div>

				<Dialog.Footer class="flex justify-end gap-2 pt-4">
					<Button variant="outline" size="sm" onclick={() => (editingBooking = false)} disabled={savingBooking} class="rounded-xl text-xs font-bold cursor-pointer">
						{t('p4_cancel')}
					</Button>
					<Button size="sm" onclick={saveBookingEdit} disabled={savingBooking} class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4B3DE8] text-white cursor-pointer">
						{savingBooking ? (t('saving')) : (t('ui_save_changes_3'))}
					</Button>
				</Dialog.Footer>
			{:else}
			<div class="space-y-3 pt-3 text-xs">
				<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 space-y-2">
					<div class="flex items-center justify-between">
						<span class="text-slate-500 dark:text-slate-400">{t('p4_customer')}</span>
						<span class="font-bold text-slate-900 dark:text-white">{detailBooking.customer_name}</span>
					</div>
					{#if detailBooking.customer_phone}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('phone_51')}</span>
							<a href="tel:{detailBooking.customer_phone}" class="font-mono font-bold text-blue-600 dark:text-blue-400 hover:underline inline-flex items-center gap-1">
								<Phone class="w-3 h-3" /> {detailBooking.customer_phone}
							</a>
						</div>
					{/if}
					<div class="flex items-center justify-between">
						<span class="text-slate-500 dark:text-slate-400">{t('ui_amount_payment')}</span>
						<span class="font-mono font-bold text-emerald-600 dark:text-emerald-400">
							{formatPrice((detailBooking.amount_paisa || 0) / 100)} ({detailBooking.payment_method} / {detailBooking.payment_status})
						</span>
					</div>
					{#if detailBooking.scheduled_at}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400 flex items-center gap-1"><Calendar class="w-3 h-3" /> {t('ui_scheduled')}</span>
							<span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{fmtDate(detailBooking.scheduled_at)}</span>
						</div>
					{/if}
					{#if detailBooking.ticket_code}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('ui_ticket_code')}</span>
							<span class="font-mono font-bold text-slate-900 dark:text-white">{detailBooking.ticket_code}</span>
						</div>
					{/if}
					{#if detailBooking.seat_labels?.length > 0}
						<div class="flex items-center justify-between">
							<span class="text-slate-500 dark:text-slate-400">{t('ui_seats_3')}</span>
							<span class="font-bold text-amber-700 dark:text-amber-300">{detailBooking.seat_labels.join(', ')}</span>
						</div>
					{/if}
				</div>

				{#if detailBooking.address}
					<div class="p-3 rounded-xl border border-slate-200 dark:border-slate-800">
						<div class="text-[10px] font-bold text-slate-400 uppercase mb-0.5">{t('address_104')}</div>
						<p class="font-semibold text-slate-800 dark:text-slate-200">{detailBooking.address}</p>
					</div>
				{/if}

				{#if detailBooking.notes}
					<div class="p-3 rounded-xl border border-slate-200 dark:border-slate-800">
						<div class="text-[10px] font-bold text-slate-400 uppercase mb-0.5">{t('ui_customer_notes')}</div>
						<p class="text-slate-700 dark:text-slate-300">{detailBooking.notes}</p>
					</div>
				{/if}

				{#if detailBooking.cancel_reason}
					<div class="p-3 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300">
						<strong>{t('cancel_reason_113')}</strong> {detailBooking.cancel_reason}
					</div>
				{/if}

				{#if detailBooking.diagnosis}
					<div class="p-3.5 rounded-xl bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-500/30 space-y-1.5">
						<div class="font-bold text-emerald-800 dark:text-emerald-300 flex items-center gap-1.5">
							<Stethoscope class="w-3.5 h-3.5" />
							<span>{t('ui_e_prescription_summary')}</span>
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
						{t('ui_edit_booking')}
					</Button>
				{/if}
				<Button variant="outline" size="sm" onclick={() => { detailBooking = null; editingBooking = false; }} class="rounded-xl text-xs font-bold cursor-pointer">
					{t('close_79')}
				</Button>
			</Dialog.Footer>
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
