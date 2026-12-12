<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import {
		Search,
		X,
		ShoppingBag,
		Users,
		Store,
		Package,
		Bike,
		Compass,
		Clock,
		ArrowRight,
		CornerDownLeft,
		ArrowUpDown,
		Sparkles,
		Loader2
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { copilotStore } from '$lib/stores/copilot.svelte';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { SESSION_RESET_EVENT } from '$lib/utils/session-events';
	import PortalMediaSearchControls from './PortalMediaSearchControls.svelte';

	export interface CommandShortcut {
		label: string;
		subtitle?: string;
		href: string;
		group?: string;
		keywords?: string[];
	}

	type PortalKind = 'admin' | 'merchant' | 'rider';

	interface SearchResultItem {
		id: string;
		category: string;
		title: string;
		subtitle: string;
		href: string;
		badge?: string;
		meta?: string;
	}

	interface AdminSearchResponse {
		query: string;
		orders: Array<{
			id: string;
			order_number: string;
			status: string;
			total_amount: number;
			currency: string;
			customer_name: string;
			merchant_name: string;
			href: string;
		}>;
		customers: Array<{
			id: string;
			full_name: string;
			phone: string;
			email: string;
			status: string;
			href: string;
		}>;
		stores: Array<{
			id: string;
			business_name: string;
			business_type: string;
			city: string;
			status: string;
			logo_url: string;
			href: string;
		}>;
		products: Array<{
			id: string;
			name: string;
			price: number;
			currency: string;
			merchant_name: string;
			image_url: string;
			href: string;
		}>;
		riders: Array<{
			id: string;
			full_name: string;
			phone: string;
			vehicle_type: string;
			status: string;
			href: string;
		}>;
	}

	let {
		portal,
		open = $bindable(false),
		shortcuts = [],
		merchantId = ''
	}: {
		portal: PortalKind;
		open?: boolean;
		shortcuts?: CommandShortcut[];
		merchantId?: string;
	} = $props();

	const filterPills = $derived.by(() => {
		if (portal === 'admin') {
			return [
				{ id: 'all', label: 'All' },
				{ id: 'pages', label: 'Page Shortcuts' },
				{ id: 'orders', label: 'Orders' },
				{ id: 'customers', label: 'Customers' },
				{ id: 'stores', label: 'Merchants' },
				{ id: 'products', label: 'Products' },
				{ id: 'riders', label: 'Riders' }
			];
		}
		if (portal === 'merchant') {
			return [
				{ id: 'all', label: 'All' },
				{ id: 'pages', label: 'Page Shortcuts' },
				{ id: 'orders', label: 'Orders' },
				{ id: 'menu', label: 'Menu' }
			];
		}
		return [
			{ id: 'all', label: 'All' },
			{ id: 'pages', label: 'Page Shortcuts' },
			{ id: 'runs', label: 'Active Runs' },
			{ id: 'history', label: 'History' }
		];
	});

	const placeholderText = $derived(
		portal === 'admin'
			? 'Search orders, customers, merchants, products, riders, or pages...'
			: portal === 'merchant'
				? 'Search your orders, menu items, or pages...'
				: 'Search active runs, delivery history, or pages...'
	);

	let query = $state('');
	let activeFilter = $state('all');
	let activeIndex = $state(0);
	let loading = $state(false);
	let inputEl = $state<HTMLInputElement | null>(null);
	let entityResults = $state<SearchResultItem[]>([]);
	let mediaControls = $state<{ stopVoice: (cancel?: boolean) => void } | null>(null);
	let visionBadge = $state<string | null>(null);

	// Scoped session caches for merchant & rider client-side filtering (cleared on logout/switch)
	let merchantCacheKey = '';
	let merchantOrdersCache: any[] = [];
	let merchantMenuCache: any[] = [];
	let riderCacheKey = '';
	let riderActiveCache: any[] = [];
	let riderHistoryCache: any[] = [];

	let debounceTimer: ReturnType<typeof setTimeout> | null = null;
	let activeAbort: AbortController | null = null;
	let searchSeq = 0;

	function resetAllState() {
		if (debounceTimer) {
			clearTimeout(debounceTimer);
			debounceTimer = null;
		}
		if (activeAbort) {
			activeAbort.abort();
			activeAbort = null;
		}
		searchSeq++;
		query = '';
		activeFilter = 'all';
		activeIndex = 0;
		loading = false;
		entityResults = [];
		visionBadge = null;
		mediaControls?.stopVoice(true);
		merchantCacheKey = '';
		merchantOrdersCache = [];
		merchantMenuCache = [];
		riderCacheKey = '';
		riderActiveCache = [];
		riderHistoryCache = [];
	}

	function closeModal() {
		open = false;
		visionBadge = null;
		mediaControls?.stopVoice(true);
		if (debounceTimer) {
			clearTimeout(debounceTimer);
			debounceTimer = null;
		}
		if (activeAbort) {
			activeAbort.abort();
			activeAbort = null;
		}
		loading = false;
	}

	function askKaziAi(q: string) {
		const trimmed = (q || '').trim();
		closeModal();
		copilotStore.open();
		if (trimmed) {
			void copilotStore.sendMessage(trimmed, portal, page.url.pathname);
		}
	}

	function rankScore(text: string, q: string): number {
		const lower = (text || '').toLowerCase();
		if (lower === q) return 0;
		if (lower.startsWith(q)) return 1;
		if (lower.includes(q)) return 2;
		return 99;
	}

	const uniqueShortcuts = $derived.by((): CommandShortcut[] => {
		const byHref = new Map<string, CommandShortcut>();
		for (const s of shortcuts) {
			if (!s?.href || !s?.label) continue;
			const key = s.href.trim();
			// Prefer the more specific submenu entry over a generic parent group entry sharing the same href
			if (!byHref.has(key) || (s.group && s.group !== 'Admin' && s.group !== 'Merchant' && s.group !== 'Rider')) {
				byHref.set(key, s);
			}
		}
		return Array.from(byHref.values());
	});

	const filteredShortcuts = $derived.by((): SearchResultItem[] => {
		const q = query.trim().toLowerCase();
		const list = uniqueShortcuts
			.map((s) => {
				if (!q) {
					return { item: s, score: 0 };
				}
				const haystacks = [s.label, s.subtitle || '', s.group || '', s.href, ...(s.keywords || [])];
				const best = Math.min(...haystacks.map((h) => rankScore(h, q)));
				return { item: s, score: best };
			})
			.filter((x) => x.score < 99)
			.sort((a, b) => a.score - b.score)
			.slice(0, q ? 6 : 12);

		const seenIds = new Set<string>();
		const out: SearchResultItem[] = [];
		for (const { item } of list) {
			const id = `page:${item.href}`;
			if (seenIds.has(id)) continue;
			seenIds.add(id);
			out.push({
				id,
				category: 'pages',
				title: item.label,
				subtitle: item.subtitle || item.group || item.href,
				href: item.href,
				meta: item.group
			});
		}
		return out;
	});

	function dedupeById(items: SearchResultItem[]): SearchResultItem[] {
		const seen = new Set<string>();
		const out: SearchResultItem[] = [];
		for (const it of items) {
			if (!it.id || seen.has(it.id)) continue;
			seen.add(it.id);
			out.push(it);
		}
		return out;
	}

	const visibleItems = $derived.by((): SearchResultItem[] => {
		const q = query.trim();
		const out: SearchResultItem[] = [];
		if (activeFilter === 'all' || activeFilter === 'pages') {
			out.push(...filteredShortcuts);
		}
		if (q.length > 0 && activeFilter !== 'pages') {
			const ents =
				activeFilter === 'all'
					? entityResults
					: entityResults.filter((r) => r.category === activeFilter);
			out.push(...ents);
		}
		return dedupeById(out);
	});

	const groupedVisible = $derived.by(() => {
		const groups: Array<{ key: string; label: string; items: SearchResultItem[] }> = [];
		const labelMap: Record<string, string> = {
			pages: 'Page Shortcuts',
			orders: 'Orders',
			customers: 'Customers',
			stores: 'Merchants & Stores',
			products: 'Products',
			riders: 'Riders',
			menu: 'Menu Items',
			runs: 'Active Runs',
			history: 'Delivery History'
		};
		const buckets = new Map<string, SearchResultItem[]>();
		for (const item of visibleItems) {
			const arr = buckets.get(item.category) ?? [];
			arr.push(item);
			buckets.set(item.category, arr);
		}
		for (const [key, items] of buckets.entries()) {
			groups.push({ key, label: labelMap[key] || key, items });
		}
		return groups;
	});

	function formatMinor(amount: number | undefined, currency?: string): string {
		if (!amount || Number.isNaN(amount)) return '';
		return formatPrice(amount / 100, currency || 'BDT');
	}

	async function runEntitySearch(rawQuery: string) {
		const q = rawQuery.trim();
		if (!q || activeFilter === 'pages') {
			entityResults = [];
			loading = false;
			return;
		}
		if (activeAbort) {
			activeAbort.abort();
		}
		const controller = new AbortController();
		activeAbort = controller;
		const seq = ++searchSeq;
		loading = true;

		try {
			if (portal === 'admin') {
				const res = await api.get<AdminSearchResponse>(
					`/admin/search?q=${encodeURIComponent(q)}&limit=5`
				);
				if (controller.signal.aborted || seq !== searchSeq) return;
				const data = res.success ? res.data : null;
				const next: SearchResultItem[] = [];
				if (data) {
					for (const o of data.orders || []) {
						next.push({
							id: `order:${o.id}`,
							category: 'orders',
							title: o.order_number || o.id.slice(0, 8),
							subtitle: [o.merchant_name, o.customer_name].filter(Boolean).join(' · ') || 'Order',
							href: o.href,
							badge: o.status,
							meta: formatMinor(o.total_amount, o.currency)
						});
					}
					for (const c of data.customers || []) {
						next.push({
							id: `customer:${c.id}`,
							category: 'customers',
							title: c.full_name || c.phone || 'Customer',
							subtitle: [c.phone, c.email].filter(Boolean).join(' · '),
							href: c.href,
							badge: c.status
						});
					}
					for (const s of data.stores || []) {
						next.push({
							id: `store:${s.id}`,
							category: 'stores',
							title: s.business_name,
							subtitle: [s.business_type, s.city].filter(Boolean).join(' · '),
							href: s.href,
							badge: s.status
						});
					}
					for (const p of data.products || []) {
						next.push({
							id: `product:${p.id}`,
							category: 'products',
							title: p.name,
							subtitle: p.merchant_name || 'Catalog product',
							href: p.href,
							meta: formatMinor(p.price, p.currency)
						});
					}
					for (const r of data.riders || []) {
						next.push({
							id: `rider:${r.id}`,
							category: 'riders',
							title: r.full_name || r.phone || 'Rider',
							subtitle: [r.phone, r.vehicle_type].filter(Boolean).join(' · '),
							href: r.href,
							badge: r.status
						});
					}
				}
				entityResults = next;
			} else if (portal === 'merchant') {
				const mid = merchantId;
				const cacheKey = `${auth.user?.id || ''}:${mid}`;
				if (mid && merchantCacheKey !== cacheKey) {
					const [ordersRes, menuRes] = await Promise.all([
						api.get<any>(`/orders/merchant/${mid}/all?limit=40`),
						api.get<any>(`/restaurants/${mid}/menu`)
					]);
					if (controller.signal.aborted || seq !== searchSeq) return;
					merchantOrdersCache = Array.isArray(ordersRes.data)
						? ordersRes.data
						: Array.isArray(ordersRes.data?.orders)
							? ordersRes.data.orders
							: [];
					const menuData = menuRes.data;
					const flatProducts: any[] = [];
					if (Array.isArray(menuData?.categories)) {
						for (const cat of menuData.categories) {
							for (const p of cat.products || []) flatProducts.push({ ...p, _cat: cat.name });
						}
					} else if (Array.isArray(menuData?.products)) {
						flatProducts.push(...menuData.products);
					} else if (Array.isArray(menuData)) {
						flatProducts.push(...menuData);
					}
					merchantMenuCache = flatProducts;
					merchantCacheKey = cacheKey;
				}
				const ql = q.toLowerCase();
				const next: SearchResultItem[] = [];
				const matchedOrders = merchantOrdersCache
					.map((o) => {
						const ordNum = String(o.order_number || o.id || '');
						const cust = String(o.customer_name || o.user?.full_name || o.customer_phone || '');
						const score = Math.min(rankScore(ordNum, ql), rankScore(cust, ql));
						return { o, score };
					})
					.filter((x) => x.score < 99)
					.sort((a, b) => a.score - b.score)
					.slice(0, 6);
				for (const { o } of matchedOrders) {
					next.push({
						id: `m-order:${o.id}`,
						category: 'orders',
						title: o.order_number || String(o.id).slice(0, 8),
						subtitle: o.customer_name || o.user?.full_name || o.delivery_address || 'Store order',
						href: `/merchant/orders`,
						badge: o.status,
						meta: formatMinor(o.total_amount, o.currency)
					});
				}
				const matchedMenu = merchantMenuCache
					.map((p) => {
						const score = Math.min(
							rankScore(String(p.name || ''), ql),
							rankScore(String(p._cat || p.category_name || ''), ql)
						);
						return { p, score };
					})
					.filter((x) => x.score < 99)
					.sort((a, b) => a.score - b.score)
					.slice(0, 6);
				for (const { p } of matchedMenu) {
					next.push({
						id: `m-menu:${p.id}`,
						category: 'menu',
						title: p.name || 'Menu Item',
						subtitle: p._cat || p.category_name || 'Menu',
						href: `/merchant/menu/${p.id}/edit`,
						badge: p.is_available === false ? 'paused' : 'active',
						meta: formatMinor(p.price, p.currency)
					});
				}
				entityResults = next;
			} else if (portal === 'rider') {
				const cacheKey = `${auth.user?.id || ''}`;
				if (riderCacheKey !== cacheKey) {
					const [activeRes, histRes] = await Promise.all([
						api.get<any>('/logistics/drivers/orders'),
						api.get<any>('/logistics/drivers/deliveries?limit=30')
					]);
					if (controller.signal.aborted || seq !== searchSeq) return;
					riderActiveCache = Array.isArray(activeRes.data) ? activeRes.data : [];
					riderHistoryCache = Array.isArray(histRes.data)
						? histRes.data
						: Array.isArray(histRes.data?.deliveries)
							? histRes.data.deliveries
							: [];
					riderCacheKey = cacheKey;
				}
				const ql = q.toLowerCase();
				const next: SearchResultItem[] = [];
				const matchedRuns = riderActiveCache
					.map((o) => {
						const score = Math.min(
							rankScore(String(o.order_number || ''), ql),
							rankScore(String(o.merchant?.business_name || ''), ql),
							rankScore(String(o.delivery_address || ''), ql)
						);
						return { o, score };
					})
					.filter((x) => x.score < 99)
					.sort((a, b) => a.score - b.score)
					.slice(0, 6);
				for (const { o } of matchedRuns) {
					next.push({
						id: `r-run:${o.id}`,
						category: 'runs',
						title: o.order_number || String(o.id).slice(0, 8),
						subtitle: [o.merchant?.business_name, o.delivery_address].filter(Boolean).join(' · '),
						href: '/rider',
						badge: o.status,
						meta: formatMinor(o.total_amount, o.currency)
					});
				}
				const matchedHist = riderHistoryCache
					.map((d) => {
						const score = Math.min(
							rankScore(String(d.order_number || ''), ql),
							rankScore(String(d.merchant_name || d.merchant?.business_name || ''), ql),
							rankScore(String(d.delivery_address || ''), ql)
						);
						return { d, score };
					})
					.filter((x) => x.score < 99)
					.sort((a, b) => a.score - b.score)
					.slice(0, 6);
				for (const { d } of matchedHist) {
					next.push({
						id: `r-hist:${d.id || d.order_id}`,
						category: 'history',
						title: d.order_number || String(d.id || d.order_id || '').slice(0, 8),
						subtitle: [d.merchant_name || d.merchant?.business_name, d.delivery_address]
							.filter(Boolean)
							.join(' · '),
						href: '/rider/history',
						badge: d.status || 'delivered'
					});
				}
				entityResults = next;
			}
		} catch {
			if (!controller.signal.aborted && seq === searchSeq) {
				entityResults = [];
			}
		} finally {
			if (!controller.signal.aborted && seq === searchSeq) {
				loading = false;
			}
		}
	}

	function scheduleSearch(val: string) {
		if (debounceTimer) clearTimeout(debounceTimer);
		const trimmed = val.trim();
		if (!trimmed) {
			if (activeAbort) activeAbort.abort();
			searchSeq++;
			entityResults = [];
			loading = false;
			return;
		}
		loading = true;
		debounceTimer = setTimeout(() => {
			void runEntitySearch(trimmed);
		}, 250);
	}

	function selectItem(item: SearchResultItem) {
		closeModal();
		goto(item.href);
	}

	function badgeColor(status?: string): string {
		const s = (status || '').toLowerCase();
		if (['delivered', 'completed', 'active', 'online', 'approved'].includes(s)) {
			return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30';
		}
		if (['cancelled', 'suspended', 'banned', 'rejected', 'offline'].includes(s)) {
			return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30';
		}
		return 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30';
	}

	// Focus input when opened
	$effect(() => {
		if (open) {
			activeIndex = 0;
			tick().then(() => {
				inputEl?.focus();
				inputEl?.select();
			});
		}
	});

	// Clamp activeIndex when visibleItems changes
	$effect(() => {
		const len = visibleItems.length;
		if (len === 0) {
			activeIndex = 0;
		} else if (activeIndex >= len) {
			activeIndex = len - 1;
		}
	});

	// Clear caches if logged-in user changes
	let lastUserId = '';
	$effect(() => {
		const uid = auth.user?.id || '';
		if (lastUserId && uid !== lastUserId) {
			resetAllState();
		}
		lastUserId = uid;
	});

	onMount(() => {
		const onKeyDown = (e: KeyboardEvent) => {
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
				e.preventDefault();
				open = !open;
				return;
			}
			if (!open) return;
			if (e.key === 'Escape') {
				e.preventDefault();
				closeModal();
			} else if (e.key === 'ArrowDown') {
				e.preventDefault();
				if (visibleItems.length > 0) {
					activeIndex = (activeIndex + 1) % visibleItems.length;
				}
			} else if (e.key === 'ArrowUp') {
				e.preventDefault();
				if (visibleItems.length > 0) {
					activeIndex = (activeIndex - 1 + visibleItems.length) % visibleItems.length;
				}
			} else if (e.key === 'Enter') {
				const target = visibleItems[activeIndex];
				if (target) {
					e.preventDefault();
					selectItem(target);
				}
			}
		};

		const onReset = () => resetAllState();
		window.addEventListener('keydown', onKeyDown);
		window.addEventListener(SESSION_RESET_EVENT, onReset);
		window.addEventListener('kazi:account-switched', onReset);
		window.addEventListener('kazi:role-switched', onReset);

		return () => {
			window.removeEventListener('keydown', onKeyDown);
			window.removeEventListener(SESSION_RESET_EVENT, onReset);
			window.removeEventListener('kazi:account-switched', onReset);
			window.removeEventListener('kazi:role-switched', onReset);
			if (debounceTimer) clearTimeout(debounceTimer);
			if (activeAbort) activeAbort.abort();
			mediaControls?.stopVoice(true);
		};
	});
</script>

{#if open}
	<div
		class="fixed inset-0 z-[70] flex items-start justify-center bg-slate-950/45 backdrop-blur-xs px-3 pt-4 sm:pt-[10vh] pb-4"
		role="dialog"
		aria-modal="true"
		aria-label="Global Search"
	>
		<!-- Backdrop click target -->
		<button
			type="button"
			aria-label="Close search"
			onclick={closeModal}
			class="fixed inset-0 z-0 cursor-default"
		></button>

		<!-- Command Palette Card -->
		<div
			class="relative z-10 w-full max-w-2xl rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/90 dark:border-slate-800 shadow-2xl overflow-hidden flex flex-col max-h-[84vh]"
		>
			<!-- Top Search Input -->
			<div class="flex items-center gap-2.5 px-4 py-3.5 border-b border-slate-100 dark:border-slate-800">
				{#if loading}
					<Loader2 class="w-5 h-5 text-[#5B4DFF] animate-spin shrink-0" />
				{:else}
					<Search class="w-5 h-5 text-slate-400 shrink-0" />
				{/if}
				<input
					bind:this={inputEl}
					type="text"
					value={query}
					oninput={(e) => {
						const v = e.currentTarget.value;
						query = v;
						visionBadge = null;
						activeIndex = 0;
						scheduleSearch(v);
					}}
					placeholder={placeholderText}
					class="flex-1 min-w-0 bg-transparent text-sm sm:text-[15px] font-medium text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none"
				/>
				{#if query}
					<button
						type="button"
						onclick={() => {
							query = '';
							visionBadge = null;
							activeIndex = 0;
							scheduleSearch('');
							inputEl?.focus();
						}}
						class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer shrink-0"
						aria-label="Clear search"
					>
						<X class="w-4 h-4" />
					</button>
				{/if}
				<PortalMediaSearchControls
					bind:this={mediaControls}
					{portal}
					{query}
					enableVoice={true}
					enableImage={true}
					enableAi={true}
					onQuery={(next, src) => {
						query = next;
						if (src === 'voice') visionBadge = null;
						activeIndex = 0;
						scheduleSearch(next);
					}}
					onVisionDetected={(info) => {
						visionBadge = info?.summary || null;
					}}
					onAskAi={askKaziAi}
				/>
				<button
					type="button"
					onclick={closeModal}
					class="px-2 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700 text-[10px] font-mono font-bold text-slate-500 dark:text-slate-400 hover:text-slate-800 cursor-pointer shrink-0"
				>
					ESC
				</button>
			</div>

			{#if visionBadge}
				<div class="flex items-center justify-between gap-2 px-4 py-1.5 bg-violet-50/80 dark:bg-[#5B4DFF]/10 border-b border-violet-100 dark:border-violet-900/40 text-[11px] font-semibold text-[#5B4DFF] dark:text-violet-300">
					<span class="inline-flex items-center gap-1.5 truncate">
						<Sparkles class="w-3.5 h-3.5 shrink-0" />
						<span class="truncate">AI detected: "{visionBadge}"</span>
					</span>
					<button
						type="button"
						onclick={() => (visionBadge = null)}
						class="text-violet-400 hover:text-violet-700 cursor-pointer shrink-0"
						aria-label="Dismiss AI detection"
					>
						<X class="w-3 h-3" />
					</button>
				</div>
			{/if}

			<!-- Filter Pills -->
			<div class="flex items-center gap-1.5 px-4 py-2.5 border-b border-slate-100 dark:border-slate-800 overflow-x-auto scrollbar-none">
				{#each filterPills as pill (pill.id)}
					<button
						type="button"
						onclick={() => {
							activeFilter = pill.id;
							activeIndex = 0;
							if (query.trim() && pill.id !== 'pages') {
								void runEntitySearch(query);
							}
						}}
						class="px-3 py-1 rounded-full text-xs font-bold whitespace-nowrap transition-all cursor-pointer {activeFilter === pill.id
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200/80 dark:hover:bg-slate-700'}"
					>
						{pill.label}
					</button>
				{/each}
			</div>

			<!-- Results Body -->
			<div class="flex-1 overflow-y-auto p-3 sm:p-4 space-y-4">
				{#if loading && visibleItems.length === 0}
					<div class="space-y-2.5">
						{#each [1, 2, 3, 4] as sk (sk)}
							<div class="h-12 rounded-xl bg-slate-100 dark:bg-slate-800/80 animate-pulse"></div>
						{/each}
					</div>
				{:else if !query.trim() && (activeFilter === 'all' || activeFilter === 'pages')}
					<div>
						<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400 px-1 mb-2.5">
							Page Shortcuts
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
							{#each filteredShortcuts as item, idx (item.id)}
								{@const isSelected = activeIndex === idx}
								<button
									type="button"
									onmouseenter={() => (activeIndex = idx)}
									onclick={() => selectItem(item)}
									class="flex items-center gap-3 p-3 rounded-xl border text-left transition-all cursor-pointer {isSelected
										? 'bg-violet-50/90 dark:bg-[#5B4DFF]/15 border-[#5B4DFF]/40 shadow-2xs'
										: 'bg-slate-50/70 dark:bg-slate-800/50 border-slate-200/70 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
								>
									<div
										class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 {isSelected
											? 'bg-[#5B4DFF] text-white'
											: 'bg-white dark:bg-slate-800 text-slate-500 border border-slate-200/80 dark:border-slate-700'}"
									>
										<Compass class="w-4 h-4" />
									</div>
									<div class="min-w-0 flex-1">
										<p class="text-xs font-extrabold text-slate-900 dark:text-white truncate">
											{item.title}
										</p>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">
											{item.subtitle}
										</p>
									</div>
									<ArrowRight
										class="w-3.5 h-3.5 shrink-0 {isSelected ? 'text-[#5B4DFF]' : 'text-slate-300'}"
									/>
								</button>
							{/each}
						</div>
					</div>
				{:else if visibleItems.length === 0}
					<div class="py-10 text-center space-y-2">
						<div
							class="w-11 h-11 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 mx-auto flex items-center justify-center"
						>
							<Search class="w-5 h-5" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							{#if query.trim()}
								No results found for "{query.trim()}"
							{:else}
								Type to search {filterPills.find((p) => p.id === activeFilter)?.label.toLowerCase()}
							{/if}
						</p>
						<p class="text-xs text-slate-400">
							Try an order number, customer phone, store name, product, or page name.
						</p>
						{#if query.trim()}
							<button
								type="button"
								onclick={() => askKaziAi(query)}
								class="mt-3 inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white text-xs font-bold shadow-xs cursor-pointer transition-all"
							>
								<Sparkles class="w-3.5 h-3.5" />
								<span>Ask Kazi AI about "{query.trim()}"</span>
							</button>
						{/if}
					</div>
				{:else}
					{#each groupedVisible as group (group.key)}
						<div>
							<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400 px-1 mb-2">
								{group.label}
							</p>
							<div class="space-y-1">
								{#each group.items as item (item.id)}
									{@const flatIdx = visibleItems.findIndex((v) => v.id === item.id)}
									{@const isSelected = activeIndex === flatIdx}
									<button
										type="button"
										onmouseenter={() => (activeIndex = flatIdx)}
										onclick={() => selectItem(item)}
										class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl border text-left transition-all cursor-pointer {isSelected
											? 'bg-violet-50/90 dark:bg-[#5B4DFF]/15 border-[#5B4DFF]/40'
											: 'bg-transparent border-transparent hover:bg-slate-50 dark:hover:bg-slate-800/60'}"
									>
										<div
											class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0 {isSelected
												? 'bg-[#5B4DFF] text-white'
												: 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
										>
											{#if item.category === 'orders' || item.category === 'runs'}
												<ShoppingBag class="w-4 h-4" />
											{:else if item.category === 'customers'}
												<Users class="w-4 h-4" />
											{:else if item.category === 'stores'}
												<Store class="w-4 h-4" />
											{:else if item.category === 'products' || item.category === 'menu'}
												<Package class="w-4 h-4" />
											{:else if item.category === 'riders'}
												<Bike class="w-4 h-4" />
											{:else if item.category === 'history'}
												<Clock class="w-4 h-4" />
											{:else}
												<Compass class="w-4 h-4" />
											{/if}
										</div>
										<div class="min-w-0 flex-1">
											<div class="flex items-center gap-2 min-w-0">
												<span class="text-xs font-extrabold text-slate-900 dark:text-white truncate">
													{item.title}
												</span>
												{#if item.badge}
													<span
														class="px-1.5 py-0.5 rounded-md text-[10px] font-bold uppercase border shrink-0 {badgeColor(item.badge)}"
													>
														{item.badge.replaceAll('_', ' ')}
													</span>
												{/if}
											</div>
											{#if item.subtitle}
												<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">
													{item.subtitle}
												</p>
											{/if}
										</div>
										{#if item.meta}
											<span class="text-xs font-bold font-mono text-slate-600 dark:text-slate-300 shrink-0">
												{item.meta}
											</span>
										{/if}
										<ArrowRight
											class="w-3.5 h-3.5 shrink-0 {isSelected ? 'text-[#5B4DFF]' : 'text-slate-300'}"
										/>
									</button>
								{/each}
							</div>
						</div>
					{/each}
				{/if}
			</div>

			<!-- Footer Bar -->
			<div
				class="flex items-center justify-between gap-2 px-4 py-2.5 bg-slate-50/90 dark:bg-slate-950/60 border-t border-slate-100 dark:border-slate-800 text-[11px] text-slate-500"
			>
				<div class="flex items-center gap-3 flex-wrap">
					<span class="inline-flex items-center gap-1">
						<ArrowUpDown class="w-3 h-3" />
						<span>Navigate</span>
					</span>
					<span class="inline-flex items-center gap-1">
						<CornerDownLeft class="w-3 h-3" />
						<span>Open</span>
					</span>
					<span class="hidden sm:inline-flex items-center gap-1 font-mono text-[10px] px-1.5 py-0.5 rounded bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700">
						Ctrl+K
					</span>
				</div>
				<div class="inline-flex items-center gap-1.5 font-bold text-[#5B4DFF] shrink-0">
					<Sparkles class="w-3.5 h-3.5" />
					<span>Kazi Search Engine</span>
				</div>
			</div>
		</div>
	</div>
{/if}
