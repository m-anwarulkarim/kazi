import { page } from '$app/state';
import { replaceState } from '$app/navigation';
import { api } from '$lib/api';
import { toast } from 'svelte-sonner';
import { country } from '$lib/stores/country.svelte';
import type { FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
import {
	KIND_TABS,
	VALID_KINDS,
	VALID_SORTS,
	defaultFilters,
	isStoreOrder,
	localDateStr,
	toRecordArray,
	type FilterChip,
	type KindTab,
	type OrdersHubFilters,
	type OrdersHubResponse,
	type OrdersHubSummary,
	type UnifiedBookingItem
} from './orders-hub.types';

export { KIND_TABS, isStoreOrder, localDateStr };
export type { FilterChip, KindTab, OrdersHubFilters, OrdersHubResponse, OrdersHubSummary, UnifiedBookingItem };

export class OrdersHubController {
	filters = $state<OrdersHubFilters>(defaultFilters());
	data = $state<OrdersHubResponse | null>(null);
	loading = $state(true);
	error = $state('');
	autoRefresh = $state(true);
	advancedOpen = $state(false);
	exporting = $state(false);
	lastSyncedAt = $state<Date | null>(null);

	selectedIds = $state<Set<string>>(new Set());
	bulkProcessing = $state(false);
	actionBusyId = $state<string | null>(null);

	merchants = $state<FilterOption[]>([]);
	drivers = $state<FilterOption[]>([]);
	zones = $state<FilterOption[]>([]);
	countries = $state<FilterOption[]>([]);
	private refsLoaded = false;

	private timer: ReturnType<typeof setInterval> | undefined;
	private searchDebounce: ReturnType<typeof setTimeout> | undefined;
	private activeRequestId = 0;

	readonly items = $derived(this.data?.items ?? []);
	readonly total = $derived(this.data?.total ?? 0);
	readonly totalPages = $derived(Math.max(1, Math.ceil(this.total / this.filters.limit)));
	readonly selectableStoreItems = $derived(this.items.filter((r) => isStoreOrder(r)));

	readonly activeDatePreset = $derived.by<'all' | 'today' | '7d' | '30d' | 'custom'>(() => {
		const { date_from, date_to } = this.filters;
		if (!date_from && !date_to) return 'all';
		const now = new Date();
		const today = localDateStr(now);
		if (date_from === today && date_to === today) return 'today';
		const d7 = new Date(now);
		d7.setDate(now.getDate() - 6);
		if (date_from === localDateStr(d7) && date_to === today) return '7d';
		const d30 = new Date(now);
		d30.setDate(now.getDate() - 29);
		if (date_from === localDateStr(d30) && date_to === today) return '30d';
		return 'custom';
	});

	readonly advancedFilterCount = $derived.by(() => {
		const f = this.filters;
		return [
			f.status, f.payment_status, f.payment_method, f.dispatch_state, f.driver_id,
			f.merchant_id, f.country_code, f.city.trim(), f.zone_id, f.min_amount,
			f.max_amount, f.has_promo, f.sort !== 'newest' ? f.sort : ''
		].filter(Boolean).length;
	});

	readonly activeChips = $derived.by<FilterChip[]>(() => {
		const f = this.filters;
		const chips: FilterChip[] = [];
		const add = (key: keyof OrdersHubFilters, label: string, value: string) => {
			if (value) chips.push({ key, label, value });
		};
		if (f.kind !== 'all') add('kind', 'Kind', KIND_TABS.find((t) => t.id === f.kind)?.label ?? f.kind);
		add('status', 'Status', f.status);
		add('payment_status', 'Payment', f.payment_status);
		add('payment_method', 'Method', f.payment_method.toUpperCase());
		add('dispatch_state', 'Dispatch', f.dispatch_state);
		if (f.merchant_id) add('merchant_id', 'Merchant', this.merchants.find((x) => x.value === f.merchant_id)?.label ?? f.merchant_id.slice(0, 8));
		if (f.driver_id) add('driver_id', 'Rider', this.drivers.find((x) => x.value === f.driver_id)?.label ?? f.driver_id.slice(0, 8));
		add('country_code', 'Country', f.country_code);
		add('city', 'City', f.city.trim());
		if (f.zone_id) add('zone_id', 'Zone', this.zones.find((x) => x.value === f.zone_id)?.label ?? f.zone_id.slice(0, 8));
		if (f.date_from || f.date_to) add('date_from', 'Date', `${f.date_from || '…'} → ${f.date_to || '…'}`);
		if (f.min_amount || f.max_amount) add('min_amount', 'Amount', `${f.min_amount || '0'}–${f.max_amount || '∞'}`);
		if (f.has_promo) add('has_promo', 'Promo', f.has_promo === '1' ? 'With Promo' : 'No Promo');
		if (f.archived) add('archived', 'View', 'Archived');
		if (f.q.trim()) add('q', 'Search', f.q.trim());
		if (f.sort !== 'newest') add('sort', 'Sort', f.sort);
		return chips;
	});

	init() {
		this.readFromUrl();
		if (this.advancedFilterCount > 0) this.advancedOpen = true;
		void this.load();
		void this.ensureRefOptions();
		this.timer = setInterval(() => this.onPollTick(), 20_000);
		if (typeof document !== 'undefined') document.addEventListener('visibilitychange', this.onVisibility);
		if (typeof window !== 'undefined') window.addEventListener('popstate', this.onPopState);
	}

	destroy() {
		if (this.timer) clearInterval(this.timer);
		if (this.searchDebounce) clearTimeout(this.searchDebounce);
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', this.onVisibility);
		if (typeof window !== 'undefined') window.removeEventListener('popstate', this.onPopState);
	}

	private onPollTick = () => {
		if (!this.autoRefresh || this.loading || (typeof document !== 'undefined' && document.hidden)) return;
		void this.load(true);
	};

	private onVisibility = () => {
		if (this.autoRefresh && typeof document !== 'undefined' && !document.hidden) void this.load(true);
	};

	private onPopState = () => {
		this.readFromUrl();
		void this.load();
	};

	readFromUrl() {
		const sp = page.url.searchParams;
		const next = defaultFilters();
		const rawKind = (sp.get('kind') || sp.get('type') || 'all').toLowerCase();
		const rawVertical = (sp.get('vertical') || '').toLowerCase();
		if ((rawKind === 'order' || rawKind === 'food') && VALID_KINDS.has(rawVertical)) next.kind = rawVertical as KindTab;
		else if (rawKind === 'order') next.kind = 'food';
		else if (VALID_KINDS.has(rawKind)) next.kind = rawKind as KindTab;

		next.status = sp.get('status') || '';
		next.payment_status = sp.get('payment_status') || '';
		next.payment_method = sp.get('payment_method') || '';
		next.dispatch_state = sp.get('dispatch_state') || (sp.get('assigned') === 'no' ? 'unassigned' : sp.get('assigned') === 'yes' ? 'assigned' : '');
		next.driver_id = sp.get('driver_id') || '';
		next.merchant_id = sp.get('merchant_id') || '';
		next.country_code = (sp.get('country_code') || '').toUpperCase();
		next.city = sp.get('city') || '';
		next.zone_id = sp.get('zone_id') || '';
		next.date_from = sp.get('date_from') || sp.get('from') || '';
		next.date_to = sp.get('date_to') || sp.get('to') || '';
		next.min_amount = sp.get('min_amount') || '';
		next.max_amount = sp.get('max_amount') || '';
		const hp = sp.get('has_promo');
		next.has_promo = hp === '1' || hp === 'true' ? '1' : hp === '0' || hp === 'false' ? '0' : '';
		next.archived = sp.get('archived') === '1' || sp.get('archived') === 'true';
		next.q = sp.get('q') || sp.get('search') || '';
		const rawSort = (sp.get('sort') || 'newest').toLowerCase();
		next.sort = (VALID_SORTS.has(rawSort) ? rawSort : 'newest') as OrdersHubFilters['sort'];
		const lim = parseInt(sp.get('limit') || '30', 10);
		next.limit = [20, 30, 50, 100].includes(lim) ? lim : 30;
		const pg = parseInt(sp.get('page') || '', 10);
		if (Number.isFinite(pg) && pg > 0) next.page = pg;
		else {
			const off = parseInt(sp.get('offset') || '0', 10);
			next.page = Number.isFinite(off) && off > 0 ? Math.floor(off / next.limit) + 1 : 1;
		}
		this.filters = next;
	}

	private syncUrl() {
		const f = this.filters;
		const p = new URLSearchParams();
		if (f.kind !== 'all') p.set('kind', f.kind);
		for (const k of ['status', 'payment_status', 'payment_method', 'dispatch_state', 'driver_id', 'merchant_id', 'country_code', 'zone_id', 'date_from', 'date_to', 'min_amount', 'max_amount', 'has_promo'] as const) {
			if (f[k]) p.set(k, f[k]);
		}
		if (f.city.trim()) p.set('city', f.city.trim());
		if (f.archived) p.set('archived', '1');
		if (f.q.trim()) p.set('q', f.q.trim());
		if (f.sort !== 'newest') p.set('sort', f.sort);
		if (f.page > 1) p.set('page', String(f.page));
		if (f.limit !== 30) p.set('limit', String(f.limit));
		const qs = p.toString();
		try {
			replaceState(qs ? `/admin/bookings?${qs}` : '/admin/bookings', {});
		} catch {
			// ignore navigation race
		}
	}

	buildApiParams(forExport = false): URLSearchParams {
		const f = this.filters;
		const p = new URLSearchParams();
		if (f.kind === 'food' || f.kind === 'grocery_mart' || f.kind === 'pharmacy' || f.kind === 'retail') {
			p.set('type', 'order');
			p.set('vertical', f.kind);
			p.set('kind', f.kind);
		} else {
			p.set('type', f.kind);
			if (f.kind !== 'all') p.set('kind', f.kind);
		}
		if (!forExport) {
			p.set('limit', String(f.limit));
			p.set('offset', String((f.page - 1) * f.limit));
			p.set('page', String(f.page));
		}
		p.set('sort', f.sort);
		for (const k of ['status', 'payment_status', 'payment_method', 'dispatch_state', 'driver_id', 'merchant_id', 'country_code', 'zone_id', 'date_from', 'date_to', 'has_promo'] as const) {
			if (f[k]) p.set(k, f[k]);
		}
		if (f.city.trim()) p.set('city', f.city.trim());
		if (f.min_amount && Number.isFinite(Number(f.min_amount))) p.set('min_amount', String(Math.round(Number(f.min_amount) * 100)));
		if (f.max_amount && Number.isFinite(Number(f.max_amount))) p.set('max_amount', String(Math.round(Number(f.max_amount) * 100)));
		if (f.archived) p.set('archived', '1');
		if (f.q.trim()) p.set('q', f.q.trim());
		return p;
	}

	async load(silent = false) {
		if (this.filters.date_from && this.filters.date_to && this.filters.date_from > this.filters.date_to) {
			this.error = 'Start date cannot be after end date.';
			return;
		}
		const reqId = ++this.activeRequestId;
		if (!silent) this.loading = true;
		try {
			const res = await api.get<OrdersHubResponse>(`/admin/bookings?${this.buildApiParams().toString()}`);
			if (reqId !== this.activeRequestId) return;
			if (res.success && res.data) {
				const d = res.data;
				const maxPage = Math.max(1, Math.ceil((d.total || 0) / this.filters.limit));
				if (this.filters.page > maxPage && d.total > 0) {
					this.filters.page = maxPage;
					this.syncUrl();
					await this.load(silent);
					return;
				}
				this.data = d;
				this.lastSyncedAt = new Date();
				this.error = '';
				this.selectedIds = silent ? new Set([...this.selectedIds].filter((id) => d.items.some((x) => x.id === id))) : new Set();
			} else if (!silent || !this.data) {
				this.error = res.error || res.message || 'Failed to load orders & bookings';
			}
		} catch (e) {
			if (reqId === this.activeRequestId && (!silent || !this.data)) {
				this.error = e instanceof Error ? e.message : 'Failed to load orders & bookings';
			}
		} finally {
			if (reqId === this.activeRequestId) this.loading = false;
		}
	}

	applyAndReload(resetPage = true) {
		if (resetPage) this.filters.page = 1;
		this.syncUrl();
		void this.load();
	}

	setKind(kind: KindTab) {
		this.filters.kind = kind;
		this.applyAndReload(true);
	}

	setSearch(val: string) {
		this.filters.q = val;
		clearTimeout(this.searchDebounce);
		this.searchDebounce = setTimeout(() => this.applyAndReload(true), 350);
	}

	applyDatePreset(preset: 'all' | 'today' | '7d' | '30d') {
		const now = new Date();
		const today = localDateStr(now);
		if (preset === 'all') {
			this.filters.date_from = '';
			this.filters.date_to = '';
		} else if (preset === 'today') {
			this.filters.date_from = today;
			this.filters.date_to = today;
		} else {
			const from = new Date(now);
			from.setDate(now.getDate() - (preset === '7d' ? 6 : 29));
			this.filters.date_from = localDateStr(from);
			this.filters.date_to = today;
		}
		this.applyAndReload(true);
	}

	removeChip(key: keyof OrdersHubFilters) {
		if (key === 'date_from') { this.filters.date_from = ''; this.filters.date_to = ''; }
		else if (key === 'min_amount') { this.filters.min_amount = ''; this.filters.max_amount = ''; }
		else if (key === 'kind') this.filters.kind = 'all';
		else if (key === 'sort') this.filters.sort = 'newest';
		else if (key === 'archived') this.filters.archived = false;
		else (this.filters as unknown as Record<string, unknown>)[key] = '';
		this.applyAndReload(true);
	}

	clearAllFilters() {
		this.filters = { ...defaultFilters(), limit: this.filters.limit };
		this.applyAndReload(true);
	}

	goToPage(nextPage: number) {
		this.filters.page = Math.max(1, Math.min(this.totalPages, nextPage));
		this.syncUrl();
		void this.load();
	}

	async ensureRefOptions() {
		if (this.refsLoaded) return;
		this.refsLoaded = true;
		const [mRes, dRes, zRes, cRes] = await Promise.all([
			api.get<unknown>('/admin/stores').catch(() => null),
			api.get<unknown>('/admin/fleet/drivers').catch(() => null),
			api.get<unknown>('/admin/zones').catch(() => null),
			api.get<unknown>('/admin/countries').catch(() => null)
		]);
		if (mRes?.success) {
			this.merchants = toRecordArray(mRes.data).map((m) => ({
				value: String(m.id ?? ''), label: String(m.business_name ?? m.name ?? 'Store'),
				sublabel: m.business_type ? String(m.business_type).replace(/_/g, ' ') : undefined,
				imageUrl: typeof m.logo_url === 'string' ? m.logo_url : null
			})).filter((x) => x.value);
		}
		if (dRes?.success) {
			this.drivers = toRecordArray(dRes.data).map((d): FilterOption => ({
				value: String(d.id ?? ''), label: String(d.full_name ?? d.name ?? 'Rider'),
				sublabel: typeof d.phone === 'string' ? d.phone : undefined,
				dotColor: d.is_online ? 'emerald' : 'slate'
			})).filter((x) => x.value);
		}
		if (zRes?.success) {
			this.zones = toRecordArray(zRes.data).map((z): FilterOption => ({
				value: String(z.id ?? ''), label: String(z.name ?? 'Zone'),
				sublabel: typeof z.city === 'string' ? z.city : undefined, dotColor: 'indigo'
			})).filter((x) => x.value);
		}
		if (cRes?.success) {
			this.countries = toRecordArray(cRes.data).map((c) => ({
				value: String(c.code ?? '').toUpperCase(), label: String(c.name ?? c.code ?? ''),
				badge: String(c.code ?? '').toUpperCase()
			})).filter((x) => x.value);
		}
	}

	toggleSelect(id: string) {
		const next = new Set(this.selectedIds);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		this.selectedIds = next;
	}

	toggleSelectAllStoreOrders() {
		const ids = this.selectableStoreItems.map((r) => r.id);
		this.selectedIds = ids.length > 0 && ids.every((id) => this.selectedIds.has(id)) ? new Set() : new Set(ids);
	}

	clearSelection() {
		this.selectedIds = new Set();
	}

	async bulkConfirmSelected() {
		const queue = [...this.selectedIds];
		if (queue.length === 0 || this.bulkProcessing) return;
		this.bulkProcessing = true;
		let ok = 0;
		let fail = 0;
		const worker = async () => {
			while (queue.length > 0) {
				const id = queue.shift();
				if (!id) break;
				try {
					const res = await api.put(`/admin/orders/${id}/status`, { status: 'confirmed' });
					if (res.success) ok++;
					else fail++;
				} catch {
					fail++;
				}
			}
		};
		await Promise.all(Array.from({ length: Math.min(4, queue.length) }, () => worker()));
		this.bulkProcessing = false;
		this.selectedIds = new Set();
		if (ok > 0) toast.success(`Confirmed ${ok} order${ok === 1 ? '' : 's'}${fail ? ` (${fail} failed)` : ''}`);
		else toast.error('Could not confirm selected orders');
		await this.load(true);
	}

	async exportCsv() {
		if (this.exporting) return;
		this.exporting = true;
		const name = `kazi-orders-bookings-${localDateStr(new Date())}.csv`;
		try {
			this.downloadBlob(await api.download(`/admin/bookings/export?${this.buildApiParams(true).toString()}`), name);
			toast.success('Exported CSV');
		} catch {
			if (this.items.length === 0) toast.info('No records to export');
			else {
				const esc = (v: unknown) => `"${String(v ?? '').replace(/"/g, '""')}"`;
				const rows = [
					['Kind', 'Ref', 'Status', 'Customer', 'Phone', 'Pickup', 'Dropoff', 'Rider', 'Amount', 'Currency', 'Payment', 'Created At'].map(esc).join(','),
					...this.items.map((r) => [r.kind, r.ref, r.unified_status, r.customer_name, r.customer_phone, r.pickup, r.dropoff, r.driver_name, ((r.amount || 0) / 100).toFixed(2), r.currency || country.current.currency_code || 'BDT', r.payment_method || '', r.created_at].map(esc).join(','))
				];
				this.downloadBlob(new Blob(['\uFEFF' + rows.join('\r\n')], { type: 'text/csv;charset=utf-8;' }), name);
				toast.success(`Exported ${this.items.length} rows to CSV`);
			}
		} finally {
			this.exporting = false;
		}
	}

	private downloadBlob(blob: Blob, filename: string) {
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = filename;
		document.body.appendChild(a);
		a.click();
		a.remove();
		URL.revokeObjectURL(url);
	}

	async unlockGroupOrder(id: string) {
		await this.runGroupAction(id, `/admin/group-orders/${id}/unlock`, 'Group order unlocked to Open');
	}

	async restoreGroupOrder(id: string) {
		await this.runGroupAction(id, `/admin/group-orders/${id}/restore`, 'Group order restored');
	}

	private async runGroupAction(id: string, endpoint: string, okMsg: string) {
		this.actionBusyId = id;
		try {
			const res = await api.post(endpoint, {});
			if (res.success) {
				toast.success(okMsg);
				await this.load(true);
			} else toast.error(res.error || res.message || 'Action failed');
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Action failed');
		} finally {
			this.actionBusyId = null;
		}
	}
}
