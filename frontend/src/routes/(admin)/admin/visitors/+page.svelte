<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Users,
		Eye,
		Activity,
		Globe,
		TrendingUp,
		RefreshCw,
		Search,
		MapPin,
		Monitor,
		Smartphone,
		Tablet,
		Calendar,
		Ban,
		Check,
		ShoppingBag,
		MousePointerClick,
		ShoppingCart,
		CreditCard,
		CheckCircle2,
		Radio,
		Share2,
		Sparkles
	} from 'lucide-svelte';

	interface TrafficSource {
		name: string;
		count: number;
		percentage: number;
		color: string;
	}

	interface PopularPage {
		name: string;
		path: string;
		views: number;
	}

	interface GeoLocation {
		name: string;
		country: string;
		visitors: number;
		percentage: number;
	}

	interface DeviceBreakdown {
		desktop: number;
		mobile: number;
		tablet: number;
		desktop_pct: number;
		mobile_pct: number;
		tablet_pct: number;
	}

	interface VisitorStats {
		live_online_count: number;
		unique_visitors_count: number;
		pageviews_count: number;
		conversion_rate_pct: number;
		unique_visitors: string;
		pageviews: string;
		conversion_rate: string;
		device_breakdown: DeviceBreakdown;
		funnel: {
			pv_raw: number;
			content_raw: number;
			cart_raw: number;
			checkout_raw: number;
			order_raw: number;
		};
		traffic_sources: TrafficSource[];
		popular_pages: PopularPage[];
		geo_locations: GeoLocation[];
	}

	interface VisitorLog {
		id: string;
		session_id: string;
		ip_address: string;
		path_name: string;
		path_url: string;
		event_type?: string;
		traffic_source: string;
		device_type: string;
		browser: string;
		os: string;
		location: string;
		country: string;
		is_bd: boolean;
		is_bot: boolean;
		is_blocked: boolean;
		duration_sec: number;
		created_at: string;
	}

	const emptyStats: VisitorStats = {
		live_online_count: 0,
		unique_visitors_count: 0,
		pageviews_count: 0,
		conversion_rate_pct: 0,
		unique_visitors: '0',
		pageviews: '0',
		conversion_rate: '0%',
		device_breakdown: {
			desktop: 0,
			mobile: 0,
			tablet: 0,
			desktop_pct: 0,
			mobile_pct: 0,
			tablet_pct: 0
		},
		funnel: {
			pv_raw: 0,
			content_raw: 0,
			cart_raw: 0,
			checkout_raw: 0,
			order_raw: 0
		},
		traffic_sources: [],
		popular_pages: [],
		geo_locations: []
	};

	let loading = $state(true);
	let selectedRange = $state('today');
	let searchQuery = $state('');
	let blockingIp = $state<string | null>(null);
	let pollInterval: ReturnType<typeof setInterval> | null = null;

	let stats = $state<VisitorStats>({ ...emptyStats });
	let visitorLogs = $state<VisitorLog[]>([]);

	const dateRanges = $derived([
		{ key: 'today', label: t('today') },
		{ key: 'yesterday', label: t('yesterday') },
		{ key: '7days', label: t('last_7_days') },
		{ key: '30days', label: t('last_30_days') },
		{ key: 'this_month', label: t('this_month') }
	]);

	let topSourceName = $derived(stats.traffic_sources?.[0]?.name || '—');

	let filteredVisitorLogs = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return visitorLogs;
		return visitorLogs.filter(
			(v) =>
				(v.ip_address || '').toLowerCase().includes(q) ||
				(v.path_name || '').toLowerCase().includes(q) ||
				(v.path_url || '').toLowerCase().includes(q) ||
				(v.location || '').toLowerCase().includes(q) ||
				(v.traffic_source || '').toLowerCase().includes(q)
		);
	});

	let funnelSteps = $derived.by(() => {
		const f = stats.funnel;
		const base = Math.max(f.pv_raw, f.content_raw, f.cart_raw, f.checkout_raw, f.order_raw, 1);
		const pct = (val: number) => (val > 0 ? Math.max(6, Math.round((val / base) * 100)) : 0);
		return [
			{
				label: t('page_views'),
				value: f.pv_raw,
				pct: pct(f.pv_raw),
				icon: Eye,
				color: 'bg-[#5B4DFF]',
				badge: 'bg-violet-50 text-[#5B4DFF]'
			},
			{
				label: t('content_views'),
				value: f.content_raw,
				pct: pct(f.content_raw),
				icon: MousePointerClick,
				color: 'bg-indigo-500',
				badge: 'bg-indigo-50 text-indigo-600'
			},
			{
				label: t('add_to_cart'),
				value: f.cart_raw,
				pct: pct(f.cart_raw),
				icon: ShoppingCart,
				color: 'bg-blue-500',
				badge: 'bg-blue-50 text-blue-600'
			},
			{
				label: t('checkout_started'),
				value: f.checkout_raw,
				pct: pct(f.checkout_raw),
				icon: CreditCard,
				color: 'bg-amber-500',
				badge: 'bg-amber-50 text-amber-600'
			},
			{
				label: t('orders_placed'),
				value: f.order_raw,
				pct: pct(f.order_raw),
				icon: CheckCircle2,
				color: 'bg-emerald-500',
				badge: 'bg-emerald-50 text-emerald-600'
			}
		];
	});

	async function loadAnalytics(silent = false) {
		try {
			if (!silent) loading = true;
			const [statsRes, logsRes] = await Promise.all([
				api.get<VisitorStats>(`/admin/visitors/stats?range=${encodeURIComponent(selectedRange)}`),
				api.get<VisitorLog[]>(`/admin/visitors/logs?range=${encodeURIComponent(selectedRange)}&limit=50`)
			]);

			if (statsRes.success && statsRes.data) {
				stats = {
					...emptyStats,
					...statsRes.data,
					device_breakdown: {
						...emptyStats.device_breakdown,
						...(statsRes.data.device_breakdown || {})
					},
					funnel: {
						...emptyStats.funnel,
						...(statsRes.data.funnel || {})
					},
					traffic_sources: Array.isArray(statsRes.data.traffic_sources) ? statsRes.data.traffic_sources : [],
					popular_pages: Array.isArray(statsRes.data.popular_pages) ? statsRes.data.popular_pages : [],
					geo_locations: Array.isArray(statsRes.data.geo_locations) ? statsRes.data.geo_locations : []
				};
			}

			if (logsRes.success && Array.isArray(logsRes.data)) {
				visitorLogs = logsRes.data;
			} else if (!silent) {
				visitorLogs = [];
			}
		} catch {
			if (!silent) {
				toast.error(t('failed_to_load_visitor_analytics'));
			}
		} finally {
			if (!silent) loading = false;
		}
	}

	function handleRangeChange(rangeKey: string) {
		selectedRange = rangeKey;
		loadAnalytics();
	}

	async function toggleBlockIp(visitor: VisitorLog) {
		if (!visitor.ip_address || blockingIp) return;
		blockingIp = visitor.ip_address;
		try {
			if (visitor.is_blocked) {
				const res = await api.delete(`/admin/security/blocked-ips/by-ip?ip=${encodeURIComponent(visitor.ip_address)}`);
				if (res.success) {
					toast.success(
						i18n.isBangla
							? `আইপি (${visitor.ip_address}) সফলভাবে আনব্লক করা হয়েছে`
							: `IP (${visitor.ip_address}) unblocked successfully`
					);
					await loadAnalytics(true);
				} else {
					toast.error(res.message || (t('failed_to_unblock_ip')));
				}
			} else {
				const res = await api.post('/admin/security/blocked-ips', {
					ip_address: visitor.ip_address,
					block_type: 'Manual',
					reason: `Blocked from Visitor Analytics (${visitor.path_url})`
				});
				if (res.success) {
					toast.success(
						i18n.isBangla
							? `আইপি (${visitor.ip_address}) ব্লক করা হয়েছে`
							: `IP (${visitor.ip_address}) blocked successfully`
					);
					await loadAnalytics(true);
				} else {
					toast.error(res.message || (t('failed_to_block_ip')));
				}
			}
		} catch {
			toast.error(t('could_not_connect_to_server'));
		} finally {
			blockingIp = null;
		}
	}

	function formatTimeAgo(dateStr: string): string {
		if (!dateStr) return '—';
		const d = new Date(dateStr);
		const now = new Date();
		const diffMins = Math.floor((now.getTime() - d.getTime()) / 60000);
		if (diffMins < 1) return t('admin_courier_just_now');
		if (diffMins < 60) return i18n.isBangla ? `${formatNumber(diffMins)} মিনিট আগে` : `${diffMins}m ago`;
		const diffHrs = Math.floor(diffMins / 60);
		if (diffHrs < 24) return i18n.isBangla ? `${formatNumber(diffHrs)} ঘণ্টা আগে` : `${diffHrs}h ago`;
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
	}

	onMount(() => {
		loadAnalytics();
		// Real live polling from database every 15s (no fabricated numbers)
		pollInterval = setInterval(() => {
			loadAnalytics(true);
		}, 15000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<svelte:head>
	<title>{t('visitor_traffic_analytics')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<div class="flex items-center gap-2.5">
				<h1 class="text-2xl font-bold text-slate-900 tracking-tight">
					{t('visitor_traffic_analytics')}
				</h1>
				<span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
					{t('live_telemetry')}
				</span>
			</div>
			<p class="text-xs text-slate-500 mt-1">
				{t('realtime_storefront_visitor_sessions_conversion_fu')}
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-semibold gap-2 self-start sm:self-center"
			onclick={() => loadAnalytics()}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{t('refresh')}</span>
		</Button>
	</div>

	<!-- Date Range Filter -->
	<div class="flex items-center gap-2 overflow-x-auto bg-white px-4 py-3 rounded-2xl border border-slate-200/80 shadow-xs">
		<Calendar class="w-4 h-4 text-slate-400 shrink-0 mr-1" />
		{#each dateRanges as range}
			<button
				type="button"
				onclick={() => handleRangeChange(range.key)}
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all cursor-pointer whitespace-nowrap {selectedRange === range.key
					? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/20'
					: 'bg-slate-50 text-slate-600 hover:bg-slate-100 border border-slate-200/60'}"
			>
				{range.label}
			</button>
		{/each}
	</div>

	<!-- 4 Real KPI Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{t('live_online_5m')}</span>
				<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Radio class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.live_online_count)}</span>
				<span class="text-xs font-semibold text-emerald-600">
					{t('active_sessions')}
				</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{t('distinct_human_sessions_in_the_last_5_min')}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{t('unique_visitors')}</span>
				<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Users class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.unique_visitors_count)}</span>
				<span class="text-xs text-slate-400 font-medium">{t('sessions')}</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{t('unique_browser_sessions_in_selected_range')}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{t('total_pageviews')}</span>
				<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<Eye class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.pageviews_count)}</span>
				<span class="text-xs text-slate-400 font-medium">{t('views')}</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{t('human_pageviews_excluding_bot_traffic')}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{t('conversion_rate')}</span>
				<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<TrendingUp class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.conversion_rate_pct)}%</span>
				<span class="text-xs text-slate-400 font-medium">{t('order_success')}</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{i18n.isBangla
					? `${formatNumber(stats.funnel.order_raw)}টি অর্ডার / ${formatNumber(stats.unique_visitors_count)}টি সেশন`
					: `${formatNumber(stats.funnel.order_raw)} orders / ${formatNumber(stats.unique_visitors_count)} sessions`}
			</p>
		</div>
	</div>

	<!-- ── Traffic Sources & Device Analytics Section (Matching Reference Design) ── -->
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
		<!-- Card 1: Traffic Sources & Referrers -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6 sm:p-7 flex flex-col justify-between">
			<div>
				<!-- Header -->
				<div class="flex items-center justify-between gap-3 pb-5">
					<div class="flex items-center gap-3">
						<div class="w-10 h-10 rounded-2xl bg-purple-50 dark:bg-purple-950/40 text-purple-600 dark:text-purple-400 flex items-center justify-center shrink-0">
							<Share2 class="w-5 h-5" />
						</div>
						<div>
							<h2 class="text-base font-bold text-slate-900 dark:text-white">
								{t('traffic_sources_referrers')}
							</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">
							{t('where_visitors_are_entering_your_store_from')}
						</p>
						</div>
					</div>

					<span class="px-3 py-1 rounded-full text-xs font-semibold bg-purple-50 dark:bg-purple-950/40 text-purple-600 dark:text-purple-400 border border-purple-100 dark:border-purple-800/40 shrink-0">
						{t('top_source')} {topSourceName}
					</span>
				</div>

				<!-- Source Items List -->
				{#if stats.traffic_sources.length === 0}
					<div class="py-12 text-center text-xs text-slate-400">
						{t('no_traffic_sources_recorded_yet')}
					</div>
				{:else}
					<div class="space-y-4 pt-2">
						{#each stats.traffic_sources as src, idx}
							{@const isPurplePill = src.name.toLowerCase().includes('meta') || src.name.toLowerCase().includes('bot') || idx === 1}
							<div>
								<div class="flex items-center justify-between text-xs sm:text-sm">
									<!-- Left pill with dot -->
									<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold transition-colors {isPurplePill
										? 'bg-purple-50 dark:bg-purple-950/40 text-purple-700 dark:text-purple-300 border border-purple-200 dark:border-purple-800'
										: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}">
										<span class="w-1.5 h-1.5 rounded-full {isPurplePill ? 'bg-purple-600 dark:bg-purple-400' : 'bg-slate-400'}"></span>
										{src.name}
									</span>

									<!-- Right visitor count & percentage -->
									<div class="flex items-center gap-4">
										<span class="font-bold text-slate-800 dark:text-slate-200 font-mono">
											{formatNumber(src.count)} {t('visitors')}
										</span>
										<span class="font-bold text-purple-600 dark:text-purple-400 w-12 text-right font-mono">
											{formatNumber(src.percentage)}%
										</span>
									</div>
								</div>

								<!-- Sleek Purple Progress Bar -->
								<div class="w-full h-2 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden mt-2.5">
									<div
										class="h-full rounded-full bg-[#7C3AED] dark:bg-purple-500 transition-all duration-500"
										style="width: {Math.max(src.percentage, 2)}%;"
									></div>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<!-- Card 2: Device & Browser Analytics -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6 sm:p-7 flex flex-col justify-between">
			<div>
				<!-- Header -->
				<div class="flex items-center gap-3 pb-5">
					<div class="w-10 h-10 rounded-2xl bg-purple-50 dark:bg-purple-950/40 text-purple-600 dark:text-purple-400 flex items-center justify-center shrink-0">
						<Smartphone class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-bold text-slate-900 dark:text-white">
							{t('device_browser_analytics')}
						</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">
							{t('ratio_of_mobile_vs_desktop_users')}
						</p>
					</div>
				</div>

				<!-- 3 Device Sub-Cards Grid -->
				<div class="grid grid-cols-3 gap-3 sm:gap-3.5 my-auto pt-2">
					<!-- Desktop -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Monitor class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('desktop')}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.desktop_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.desktop)} {t('visitors')}
						</div>
					</div>

					<!-- Mobile -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Smartphone class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('mobile')}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.mobile_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.mobile)} {t('visitors')}
						</div>
					</div>

					<!-- Tablet -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Tablet class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('tablet')}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.tablet_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.tablet)} {t('visitors')}
						</div>
					</div>
				</div>
			</div>

			<!-- Tips Banner at Bottom -->
			<div class="mt-6 p-3.5 sm:p-4 rounded-2xl bg-purple-50/70 dark:bg-purple-950/20 border border-purple-100 dark:border-purple-900/30 flex items-center gap-3">
				<Sparkles class="w-4 h-4 text-purple-600 dark:text-purple-400 shrink-0" />
				<p class="text-xs font-medium text-purple-900 dark:text-purple-200 leading-relaxed">
					{t('tip_over_90_of_ecommerce_traffic_in_bangladesh_ori')}
				</p>
			</div>
		</div>
	</div>

	<!-- ── E-Commerce Conversion Funnel ── -->
	<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6 sm:p-7">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
			<div>
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">
					{t('ecommerce_conversion_funnel')}
				</h2>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-0.5">
					{t('real_shopper_journey_from_pageview_to_completed_or')}
				</p>
			</div>
			<Badge variant="outline" class="border-purple-200 text-purple-600 bg-purple-50 text-[11px] font-semibold">
				{t('real_data')}
			</Badge>
		</div>

		<div class="mt-5 space-y-4">
			{#each funnelSteps as step}
				{@const StepIcon = step.icon}
				<div>
					<div class="flex items-center justify-between text-xs mb-1.5">
						<div class="flex items-center gap-2 font-semibold text-slate-700 dark:text-slate-300">
							<span class="w-6 h-6 rounded-lg flex items-center justify-center {step.badge}">
								<StepIcon class="w-3.5 h-3.5" />
							</span>
							<span>{step.label}</span>
						</div>
						<span class="font-bold text-slate-900 dark:text-white font-mono">{formatNumber(step.value)}</span>
					</div>
					<div class="w-full h-2.5 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
						<div class="h-full rounded-full transition-all duration-500 {step.color}" style="width: {step.pct}%;"></div>
					</div>
				</div>
			{/each}
		</div>
	</div>

	<!-- ── Popular Pages & Geo Locations (2-Column Grid) ── -->
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
		<!-- Popular Pages -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6">
			<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">{t('popular_pages')}</h2>
				<ShoppingBag class="w-4 h-4 text-slate-400" />
			</div>

			{#if stats.popular_pages.length === 0}
				<div class="py-10 text-center text-xs text-slate-400">
					{t('no_pageviews_recorded_yet')}
				</div>
			{:else}
				<div class="mt-3 divide-y divide-slate-100 dark:divide-slate-800">
					{#each stats.popular_pages as pg}
						<div class="py-2.5 flex items-center justify-between gap-2">
							<div class="min-w-0">
								<div class="text-xs font-bold text-slate-800 dark:text-slate-200 truncate">{pg.name}</div>
								<div class="text-[11px] font-mono text-slate-400 truncate">{pg.path}</div>
							</div>
							<span class="px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-bold font-mono shrink-0">
								{formatNumber(pg.views)}
							</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<!-- Geo Locations -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6">
			<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">{t('visitor_locations')}</h2>
				<Globe class="w-4 h-4 text-slate-400" />
			</div>

			{#if stats.geo_locations.length === 0}
				<div class="py-10 text-center text-xs text-slate-400">
					{t('no_visitor_locations_recorded_yet')}
				</div>
			{:else}
				<div class="mt-3 divide-y divide-slate-100 dark:divide-slate-800">
					{#each stats.geo_locations as geo}
						<div class="py-2.5 flex items-center justify-between gap-2">
							<div class="min-w-0 flex items-center gap-2">
								<MapPin class="w-3.5 h-3.5 text-slate-400 shrink-0" />
								<div class="min-w-0">
									<div class="text-xs font-bold text-slate-800 dark:text-slate-200 truncate">{geo.name}</div>
									<div class="text-[10px] text-slate-400 truncate">{geo.country}</div>
								</div>
							</div>
							<span class="text-xs font-bold text-slate-800 dark:text-slate-200 font-mono shrink-0">
								{formatNumber(geo.visitors)} ({formatNumber(geo.percentage)}%)
							</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>

	<!-- Real Visitor Logs Table + 1-Click WAF Block/Unblock -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		<div class="px-6 py-4 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-xl bg-slate-100 text-slate-700 flex items-center justify-center">
					<Activity class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{t('realtime_visitor_logs')}
					</h2>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? `মোট ${formatNumber(filteredVisitorLogs.length)}টি রেকর্ড`
							: `${formatNumber(filteredVisitorLogs.length)} records shown`}
					</p>
				</div>
			</div>

			<div class="relative w-full sm:w-72">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<Input
					type="text"
					bind:value={searchQuery}
					placeholder={t('search_ip_page_or_location')}
					class="pl-8 h-9 text-xs rounded-xl border-slate-200/80 bg-slate-50/70 focus:bg-white"
				/>
			</div>
		</div>

		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50/75 border-b border-slate-200/80 text-slate-500 font-semibold">
					<tr>
						<th class="py-3 px-5">{t('time')}</th>
						<th class="py-3 px-5">{t('page_event')}</th>
						<th class="py-3 px-5">{t('source')}</th>
						<th class="py-3 px-5">{t('device_browser')}</th>
						<th class="py-3 px-5">{t('location')}</th>
						<th class="py-3 px-5">{t('ip_address')}</th>
						<th class="py-3 px-5 text-right">{t('waf_action')}</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#if loading}
						<tr>
							<td colspan="7" class="py-10 text-center text-slate-400">
								{t('loading_visitor_logs')}
							</td>
						</tr>
					{:else if filteredVisitorLogs.length === 0}
						<tr>
							<td colspan="7" class="py-12 text-center text-slate-400">
								<div class="font-semibold text-slate-600">
									{t('no_visitor_logs_recorded_yet')}
								</div>
								<div class="text-[11px] mt-1">
									{t('real_visitor_sessions_will_appear_here_automatical')}
								</div>
							</td>
						</tr>
					{:else}
						{#each filteredVisitorLogs as visitor}
							<tr class="hover:bg-slate-50/60 transition-colors {visitor.is_blocked ? 'bg-rose-50/40' : ''}">
								<td class="py-3.5 px-5 font-medium text-slate-600 whitespace-nowrap">
									{formatTimeAgo(visitor.created_at)}
								</td>

								<td class="py-3.5 px-5">
									<div class="font-bold text-slate-900 flex items-center gap-1.5">
										<span>{visitor.path_name || visitor.path_url}</span>
										{#if visitor.event_type && visitor.event_type !== 'PAGEVIEW'}
											<span class="px-1.5 py-0.5 rounded bg-violet-50 text-[#5B4DFF] text-[10px] font-bold">
												{visitor.event_type}
											</span>
										{/if}
									</div>
									<div class="text-[11px] font-mono text-slate-400 mt-0.5 truncate max-w-[260px]">
										{visitor.path_url}
									</div>
								</td>

								<td class="py-3.5 px-5">
									<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-slate-100 text-slate-700 text-[11px] font-semibold">
										<span class="w-1.5 h-1.5 rounded-full bg-slate-400"></span>
										{visitor.traffic_source || 'Direct'}
									</span>
								</td>

								<td class="py-3.5 px-5">
									<div class="flex items-center gap-1.5 text-slate-700 font-medium">
										{#if visitor.device_type === 'Mobile'}
											<Smartphone class="w-3.5 h-3.5 text-emerald-600" />
										{:else if visitor.device_type === 'Tablet'}
											<Tablet class="w-3.5 h-3.5 text-blue-600" />
										{:else}
											<Monitor class="w-3.5 h-3.5 text-slate-500" />
										{/if}
										<span>{visitor.device_type || 'Desktop'}</span>
									</div>
									{#if visitor.browser || visitor.os}
										<div class="text-[10px] text-slate-400 mt-0.5">
											{[visitor.browser, visitor.os].filter(Boolean).join(' • ')}
										</div>
									{/if}
								</td>

								<td class="py-3.5 px-5 text-slate-700 font-medium">
									<div class="flex items-center gap-1">
										<MapPin class="w-3 h-3 text-slate-400 shrink-0" />
										<span>{visitor.location || 'Unknown'}</span>
									</div>
								</td>

								<td class="py-3.5 px-5 font-mono text-[11px] text-slate-500">
									{visitor.ip_address || '—'}
								</td>

								<td class="py-3.5 px-5 text-right whitespace-nowrap">
									{#if visitor.is_blocked}
										<Button
											variant="outline"
											size="sm"
											disabled={blockingIp === visitor.ip_address}
											class="border-emerald-200 text-emerald-700 hover:bg-emerald-50 h-7 text-xs rounded-xl gap-1 shadow-2xs"
											onclick={() => toggleBlockIp(visitor)}
										>
											<Check class="w-3 h-3" />
											<span>{t('unblock')}</span>
										</Button>
									{:else}
										<Button
											variant="ghost"
											size="sm"
											disabled={blockingIp === visitor.ip_address}
											class="text-rose-600 hover:text-rose-700 hover:bg-rose-50 h-7 text-xs font-semibold rounded-xl gap-1"
											onclick={() => toggleBlockIp(visitor)}
										>
											<Ban class="w-3.5 h-3.5" />
											<span>{t('block_ip')}</span>
										</Button>
									{/if}
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
	</div>
</div>
