<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		X,
		Search,
		Phone,
		Mail,
		MapPin,
		Wallet,
		Crown,
		ShoppingBag,
		Store,
		Bike,
		History,
		Copy,
		ExternalLink,
		Loader2,
		User,
		Star,
		Clock,
		CheckCircle2,
		AlertTriangle
	} from 'lucide-svelte';

	interface CallerOrderSummary {
		id: string;
		order_number: string;
		status: string;
		total_amount: number;
		currency: string;
		payment_method: string;
		merchant_name: string;
		customer_name: string;
		created_at: string;
	}

	interface CallerLookupData {
		found: boolean;
		query: string;
		matched_kind: string;
		user?: {
			id: string;
			full_name: string;
			phone: string;
			email: string;
			role: string;
			avatar_url: string;
			status: string;
			is_active: boolean;
			default_address: string;
			created_at?: string;
		};
		customer?: {
			wallet_balance_paisa: number;
			wallet_currency: string;
			loyalty_tier: string;
			loyalty_available_points: number;
			loyalty_lifetime_points: number;
			total_orders: number;
			completed_orders: number;
			cancelled_orders: number;
			total_spent_paisa: number;
			active_orders: CallerOrderSummary[];
			recent_orders: CallerOrderSummary[];
		};
		merchants: Array<{
			id: string;
			business_name: string;
			slug: string;
			business_type: string;
			phone: string;
			full_address: string;
			logo_url: string;
			status: string;
			is_busy: boolean;
			rating_avg: number;
			rating_count: number;
			commission_rate: number;
			total_orders: number;
			active_orders_count: number;
			total_sales_paisa: number;
			recent_orders: CallerOrderSummary[];
		}>;
		driver?: {
			id: string;
			status: string;
			vehicle_type: string;
			vehicle_number: string;
			rating_avg: number;
			total_deliveries: number;
			is_verified: boolean;
		};
		recent_calls: Array<{
			id: string;
			caller_name: string;
			caller_phone: string;
			topic: string;
			status: string;
			duration_sec: number;
			order_ref: string;
			qa_tag: string;
			qa_notes: string;
			started_at: string;
		}>;
	}

	let {
		open = $bindable(false),
		initialPhone = '',
		initialUserId = ''
	}: {
		open: boolean;
		initialPhone?: string;
		initialUserId?: string;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let query = $state('');
	let loading = $state(false);
	let data = $state<CallerLookupData | null>(null);
	let tab = $state<'overview' | 'orders' | 'stores' | 'calls'>('overview');
	let lastLookupKey = '';

	function formatMoney(paisa: number, currency = 'BDT'): string {
		return i18n.formatMinorPrice(paisa || 0, currency || 'BDT');
	}

	function formatDate(iso?: string): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(isBn ? 'bn-BD' : 'en-US', {
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function copyText(val: string) {
		if (!val || typeof navigator === 'undefined') return;
		void navigator.clipboard.writeText(val);
		toast.success(isBn ? 'কপি করা হয়েছে' : 'Copied');
	}

	export async function lookup(phoneVal?: string, userIdVal?: string) {
		const p = (phoneVal ?? query).trim();
		const uid = (userIdVal ?? '').trim();
		if (!p && !uid) return;
		if (p) query = p;

		loading = true;
		try {
			const params = new URLSearchParams();
			if (p) params.set('phone', p);
			if (uid) params.set('user_id', uid);
			const res = await api.get<CallerLookupData>(`/calls/caller-lookup?${params.toString()}`);
			if (res.success && res.data) {
				data = res.data;
				tab = 'overview';
			} else {
				data = null;
				toast.error(res.message || (isBn ? 'তথ্য পাওয়া যায়নি' : 'Lookup failed'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সার্চ করা যায়নি' : 'Lookup error'));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (!open) return;
		const key = `${initialPhone.trim()}|${initialUserId.trim()}`;
		if (key !== '|' && key !== lastLookupKey) {
			lastLookupKey = key;
			void lookup(initialPhone, initialUserId);
		}
	});
</script>

{#if open}
	<div class="fixed inset-0 z-50 flex justify-end">
		<button
			type="button"
			aria-label="Close drawer"
			onclick={() => (open = false)}
			class="flex-1 bg-slate-950/45 backdrop-blur-[1px]"
		></button>

		<aside class="flex h-full w-full max-w-md flex-col border-l border-slate-200 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900">
			<!-- Header + Instant Phone Search -->
			<div class="space-y-3 border-b border-slate-200/80 p-4 dark:border-slate-800">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2">
						<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-100 text-emerald-600 dark:bg-emerald-950/70 dark:text-emerald-400">
							<Phone class="h-4 w-4" />
						</span>
						<div>
							<h2 class="text-sm font-bold text-slate-900 dark:text-white">
								{isBn ? 'কলার ৩৬০° প্রোফাইল ও ফোন লুকআপ' : 'Caller 360° & Phone Lookup'}
							</h2>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{isBn ? 'কাস্টমার, মার্চেন্ট বা রাইডারের নাম্বার দিয়ে খুঁজুন' : 'Instant customer, merchant & rider profile'}
							</p>
						</div>
					</div>
					<button
						type="button"
						onclick={() => (open = false)}
						class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200"
					>
						<X class="h-4 w-4" />
					</button>
				</div>

				<form
					class="flex items-center gap-2"
					onsubmit={(e) => {
						e.preventDefault();
						void lookup(query, '');
					}}
				>
					<div class="relative flex-1">
						<Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
						<input
							type="tel"
							bind:value={query}
							placeholder={isBn ? 'ফোন নাম্বার লিখুন (যেমন 017...)' : 'Enter phone number (e.g. 017...)'}
							class="w-full rounded-xl border border-slate-200 bg-slate-50 py-2 pr-3 pl-8.5 text-xs font-medium text-slate-900 focus:border-emerald-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-white"
						/>
					</div>
					<Button type="submit" size="sm" class="h-9 bg-emerald-600 px-3 text-xs text-white hover:bg-emerald-700" disabled={loading || !query.trim()}>
						{#if loading}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
						{:else}
							{isBn ? 'খুঁজুন' : 'Search'}
						{/if}
					</Button>
				</form>
			</div>

			<!-- Body -->
			<div class="flex-1 overflow-y-auto p-4">
				{#if loading}
					<div class="flex flex-col items-center justify-center py-16 text-slate-400">
						<Loader2 class="h-6 w-6 animate-spin text-emerald-500" />
						<p class="mt-2 text-xs">{isBn ? 'প্রোফাইল খোঁজা হচ্ছে...' : 'Looking up caller...'}</p>
					</div>
				{:else if !data}
					<div class="rounded-2xl border border-dashed border-slate-200 p-8 text-center dark:border-slate-800">
						<Phone class="mx-auto mb-2.5 h-8 w-8 text-slate-300 dark:text-slate-600" />
						<p class="text-xs font-medium text-slate-500 dark:text-slate-400">
							{isBn
								? 'উপরে যেকোনো কাস্টমার বা মার্চেন্টের ফোন নাম্বার লিখে এন্টার দিন।'
								: 'Type any customer, merchant, or rider phone number above.'}
						</p>
					</div>
				{:else if !data.found}
					<div class="rounded-2xl border border-amber-200 bg-amber-50/70 p-6 text-center dark:border-amber-900/60 dark:bg-amber-950/30">
						<AlertTriangle class="mx-auto mb-2 h-7 w-7 text-amber-500" />
						<p class="text-sm font-bold text-slate-900 dark:text-white">
							{isBn ? 'কোনো অ্যাকাউন্ট পাওয়া যায়নি' : 'No registered account found'}
						</p>
						<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
							{isBn
								? `"${data.query}" নাম্বারে কোনো কাস্টমার, মার্চেন্ট বা কল হিস্ট্রি নেই।`
								: `No customer, merchant, rider, or call history matched "${data.query}".`}
						</p>
					</div>
				{:else}
					<!-- Profile Identity Card -->
					<div class="rounded-2xl border border-slate-200/80 bg-slate-50/70 p-3.5 dark:border-slate-800 dark:bg-slate-800/50">
						<div class="flex items-start justify-between gap-3">
							<div class="flex items-center gap-3 min-w-0">
								<div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-emerald-100 text-emerald-700 font-bold dark:bg-emerald-950 dark:text-emerald-300">
									<User class="h-5 w-5" />
								</div>
								<div class="min-w-0">
									<p class="truncate text-sm font-extrabold text-slate-900 dark:text-white">
										{data.user?.full_name || data.merchants[0]?.business_name || data.query}
									</p>
									<div class="mt-1 flex flex-wrap items-center gap-1.5">
										<Badge variant="secondary" class="text-[10px] font-bold uppercase">
											{data.user?.role || data.matched_kind}
										</Badge>
										{#if data.merchants.length > 0}
											<Badge class="bg-indigo-100 text-indigo-700 text-[10px] dark:bg-indigo-950 dark:text-indigo-300">
												{isBn ? `মার্চেন্ট (${data.merchants.length})` : `Merchant (${data.merchants.length})`}
											</Badge>
										{/if}
										{#if data.driver}
											<Badge class="bg-amber-100 text-amber-700 text-[10px] dark:bg-amber-950 dark:text-amber-300">
												{isBn ? 'রাইডার' : 'Rider'}
											</Badge>
										{/if}
									</div>
								</div>
							</div>
							{#if data.user?.phone}
								<button
									type="button"
									onclick={() => copyText(data!.user!.phone)}
									class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2 py-1 text-[11px] font-mono font-semibold text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
								>
									{data.user.phone}
									<Copy class="h-3 w-3 text-slate-400" />
								</button>
							{/if}
						</div>

						<div class="mt-3 space-y-1 text-xs text-slate-600 dark:text-slate-300">
							{#if data.user?.email}
								<p class="flex items-center gap-1.5 truncate"><Mail class="h-3.5 w-3.5 text-slate-400" />{data.user.email}</p>
							{/if}
							{#if data.user?.default_address}
								<p class="flex items-start gap-1.5"><MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-slate-400" /><span>{data.user.default_address}</span></p>
							{/if}
						</div>
					</div>

					<!-- Navigation Tabs -->
					<div class="mt-3 grid grid-cols-4 gap-1 rounded-xl bg-slate-100 p-1 dark:bg-slate-800/80">
						{#each [
							{ id: 'overview', en: 'Overview', bn: 'সংক্ষিপ্ত' },
							{ id: 'orders', en: 'Orders', bn: 'অর্ডার' },
							{ id: 'stores', en: 'Store/Rider', bn: 'স্টোর/রাইডার' },
							{ id: 'calls', en: 'Calls', bn: 'কল' }
						] as tItem}
							<button
								type="button"
								onclick={() => (tab = tItem.id as any)}
								class="rounded-lg py-1.5 text-[11px] font-bold transition {tab === tItem.id
									? 'bg-white text-slate-900 shadow-xs dark:bg-slate-700 dark:text-white'
									: 'text-slate-500 hover:text-slate-800 dark:text-slate-400'}"
							>
								{isBn ? tItem.bn : tItem.en}
							</button>
						{/each}
					</div>

					<!-- Tab Content -->
					<div class="mt-3 space-y-3">
						{#if tab === 'overview'}
							{#if data.customer}
								<div class="grid grid-cols-2 gap-2.5">
									<div class="rounded-xl border border-slate-200/80 p-3 dark:border-slate-800">
										<p class="flex items-center gap-1 text-[11px] text-slate-500">
											<Wallet class="h-3.5 w-3.5 text-emerald-500" />{isBn ? 'ওয়ালেট ব্যালেন্স' : 'Wallet'}
										</p>
										<p class="mt-1 text-base font-extrabold text-slate-900 dark:text-white">
											{formatMoney(data.customer.wallet_balance_paisa, data.customer.wallet_currency)}
										</p>
									</div>
									<div class="rounded-xl border border-slate-200/80 p-3 dark:border-slate-800">
										<p class="flex items-center gap-1 text-[11px] text-slate-500">
											<Crown class="h-3.5 w-3.5 text-amber-500" />{data.customer.loyalty_tier}
										</p>
										<p class="mt-1 text-base font-extrabold text-slate-900 dark:text-white">
											{formatNumber(data.customer.loyalty_available_points)} pts
										</p>
									</div>
									<div class="rounded-xl border border-slate-200/80 p-3 dark:border-slate-800">
										<p class="flex items-center gap-1 text-[11px] text-slate-500">
											<ShoppingBag class="h-3.5 w-3.5 text-blue-500" />{isBn ? 'মোট অর্ডার' : 'Total Orders'}
										</p>
										<p class="mt-1 text-base font-extrabold text-slate-900 dark:text-white">
											{formatNumber(data.customer.total_orders)}
											<span class="text-xs font-normal text-rose-500">
												({formatNumber(data.customer.cancelled_orders)} {isBn ? 'বাতিল' : 'canc.'})
											</span>
										</p>
									</div>
									<div class="rounded-xl border border-slate-200/80 p-3 dark:border-slate-800">
										<p class="text-[11px] text-slate-500">{isBn ? 'মোট খরচ (LTV)' : 'Total Spent'}</p>
										<p class="mt-1 text-base font-extrabold text-emerald-600 dark:text-emerald-400">
											{formatMoney(data.customer.total_spent_paisa, data.customer.wallet_currency)}
										</p>
									</div>
								</div>

								{#if data.customer.active_orders.length > 0}
									<div class="space-y-1.5">
										<p class="text-xs font-bold text-amber-600 dark:text-amber-400">
											{isBn ? `চলমান অর্ডার (${data.customer.active_orders.length})` : `Active Orders (${data.customer.active_orders.length})`}
										</p>
										{#each data.customer.active_orders as o (o.id)}
											<a
												href="/admin/orders?q={encodeURIComponent(o.order_number)}"
												class="flex items-center justify-between rounded-xl border border-amber-200 bg-amber-50/50 px-3 py-2 text-xs transition hover:bg-amber-50 dark:border-amber-900/60 dark:bg-amber-950/20"
											>
												<div class="min-w-0">
													<p class="font-bold text-slate-900 dark:text-white">#{o.order_number} · {o.merchant_name}</p>
													<p class="text-[11px] text-slate-500 uppercase">{o.status}</p>
												</div>
												<span class="font-bold text-slate-900 dark:text-white">{formatMoney(o.total_amount, o.currency)}</span>
											</a>
										{/each}
									</div>
								{/if}
							{/if}

							{#if data.merchants.length > 0}
								<div class="space-y-2">
									<p class="text-xs font-bold text-slate-500 uppercase">{isBn ? 'মার্চেন্ট স্টোর' : 'Merchant Stores'}</p>
									{#each data.merchants as m (m.id)}
										<div class="rounded-xl border border-indigo-200/80 bg-indigo-50/40 p-3 dark:border-indigo-900/60 dark:bg-indigo-950/20">
											<div class="flex items-center justify-between gap-2">
												<div class="min-w-0">
													<p class="truncate text-sm font-bold text-slate-900 dark:text-white">{m.business_name}</p>
													<p class="text-[11px] text-slate-500">
														{m.status} {m.is_busy ? '• BUSY' : ''} • {isBn ? 'রেটিং' : 'Rating'} {m.rating_avg.toFixed(1)} ({m.rating_count})
													</p>
												</div>
												<a
													href="/admin/merchants"
													class="inline-flex items-center gap-1 rounded-lg bg-white px-2 py-1 text-[11px] font-semibold text-indigo-600 shadow-xs dark:bg-slate-800 dark:text-indigo-300"
												>
													<ExternalLink class="h-3 w-3" />{isBn ? 'মার্চেন্ট' : 'Open'}
												</a>
											</div>
											<div class="mt-2 grid grid-cols-3 gap-2 text-center text-xs">
												<div class="rounded-lg bg-white/80 p-1.5 dark:bg-slate-900/70">
													<p class="text-[10px] text-slate-400">{isBn ? 'চলমান' : 'Active'}</p>
													<p class="font-bold text-amber-600">{formatNumber(m.active_orders_count)}</p>
												</div>
												<div class="rounded-lg bg-white/80 p-1.5 dark:bg-slate-900/70">
													<p class="text-[10px] text-slate-400">{isBn ? 'মোট অর্ডার' : 'Orders'}</p>
													<p class="font-bold text-slate-900 dark:text-white">{formatNumber(m.total_orders)}</p>
												</div>
												<div class="rounded-lg bg-white/80 p-1.5 dark:bg-slate-900/70">
													<p class="text-[10px] text-slate-400">{isBn ? 'সেলস' : 'Sales'}</p>
													<p class="font-bold text-emerald-600">{formatMoney(m.total_sales_paisa)}</p>
												</div>
											</div>
										</div>
									{/each}
								</div>
							{/if}
						{:else if tab === 'orders'}
							{#if !data.customer?.recent_orders?.length}
								<p class="py-8 text-center text-xs text-slate-400">
									{isBn ? 'কোনো কাস্টমার অর্ডার পাওয়া যায়নি' : 'No customer orders found'}
								</p>
							{:else}
								<div class="space-y-1.5">
									{#each data.customer.recent_orders as o (o.id)}
										<a
											href="/admin/orders?q={encodeURIComponent(o.order_number)}"
											class="flex items-center justify-between rounded-xl border border-slate-200/80 px-3 py-2.5 text-xs transition hover:bg-slate-50 dark:border-slate-800 dark:hover:bg-slate-800/50"
										>
											<div class="min-w-0">
												<p class="font-bold text-slate-900 dark:text-white">#{o.order_number} · {o.merchant_name}</p>
												<p class="text-[11px] text-slate-500">
													{o.status} · {o.payment_method} · {formatDate(o.created_at)}
												</p>
											</div>
											<span class="shrink-0 font-bold text-slate-900 dark:text-white">{formatMoney(o.total_amount, o.currency)}</span>
										</a>
									{/each}
								</div>
							{/if}
						{:else if tab === 'stores'}
							{#if data.merchants.length === 0 && !data.driver}
								<p class="py-8 text-center text-xs text-slate-400">
									{isBn ? 'কোনো স্টোর বা রাইডার অ্যাকাউন্ট যুক্ত নেই' : 'No merchant store or rider profile linked'}
								</p>
							{:else}
								{#each data.merchants as m (m.id)}
									<div class="space-y-2 rounded-xl border border-slate-200/80 p-3 dark:border-slate-800">
										<div class="flex items-center justify-between">
											<p class="flex items-center gap-1.5 text-sm font-bold text-slate-900 dark:text-white">
												<Store class="h-4 w-4 text-indigo-500" />{m.business_name}
											</p>
											<Badge variant="outline" class="text-[10px]">{m.commission_rate}% comm.</Badge>
										</div>
										{#if m.full_address}
											<p class="text-xs text-slate-500">{m.full_address}</p>
										{/if}
										{#if m.recent_orders.length > 0}
											<div class="space-y-1 pt-1">
												<p class="text-[11px] font-semibold text-slate-400">{isBn ? 'সাম্প্রতিক স্টোর অর্ডার' : 'Recent Store Orders'}</p>
												{#each m.recent_orders as o (o.id)}
													<a
														href="/admin/orders?q={encodeURIComponent(o.order_number)}"
														class="flex items-center justify-between rounded-lg bg-slate-50 px-2.5 py-1.5 text-xs hover:bg-slate-100 dark:bg-slate-800/60"
													>
														<span class="truncate font-medium">#{o.order_number} · {o.customer_name}</span>
														<span class="shrink-0 font-bold">{formatMoney(o.total_amount, o.currency)}</span>
													</a>
												{/each}
											</div>
										{/if}
									</div>
								{/each}

								{#if data.driver}
									<div class="rounded-xl border border-amber-200/80 bg-amber-50/40 p-3 dark:border-amber-900/60 dark:bg-amber-950/20">
										<p class="flex items-center gap-1.5 text-sm font-bold text-slate-900 dark:text-white">
											<Bike class="h-4 w-4 text-amber-600" />{isBn ? 'রাইডার প্রোফাইল' : 'Rider Profile'}
										</p>
										<div class="mt-2 grid grid-cols-3 gap-2 text-xs">
											<div>
												<p class="text-[10px] text-slate-400">{isBn ? 'স্ট্যাটাস' : 'Status'}</p>
												<p class="font-bold uppercase">{data.driver.status}</p>
											</div>
											<div>
												<p class="text-[10px] text-slate-400">{isBn ? 'যানবাহন' : 'Vehicle'}</p>
												<p class="font-bold">{data.driver.vehicle_type || '—'}</p>
											</div>
											<div>
												<p class="text-[10px] text-slate-400">{isBn ? 'ডেলিভারি' : 'Trips'}</p>
												<p class="font-bold">{formatNumber(data.driver.total_deliveries)}</p>
											</div>
										</div>
									</div>
								{/if}
							{/if}
						{:else}
							{#if data.recent_calls.length === 0}
								<p class="py-8 text-center text-xs text-slate-400">
									{isBn ? 'আগের কোনো কল লগ নেই' : 'No prior call logs'}
								</p>
							{:else}
								<div class="space-y-1.5">
									{#each data.recent_calls as c (c.id)}
										<div class="rounded-xl border border-slate-200/80 p-2.5 text-xs dark:border-slate-800">
											<div class="flex items-center justify-between gap-2">
												<span class="font-bold text-slate-900 dark:text-white">{c.topic || c.status}</span>
												<span class="text-[10px] text-slate-400">{formatDate(c.started_at)}</span>
											</div>
											<p class="mt-0.5 text-[11px] text-slate-500">
												{c.status} · {c.duration_sec}s {c.order_ref ? `· #${c.order_ref}` : ''}
											</p>
											{#if c.qa_tag || c.qa_notes}
												<p class="mt-1 rounded-md bg-slate-50 px-2 py-1 text-[11px] text-slate-600 dark:bg-slate-800 dark:text-slate-300">
													{#if c.qa_tag}<strong>[{c.qa_tag}]</strong> {/if}{c.qa_notes}
												</p>
											{/if}
										</div>
									{/each}
								</div>
							{/if}
						{/if}
					</div>
				{/if}
			</div>
		</aside>
	</div>
{/if}
