<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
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
		{ key: 'today', label: i18n.isBangla ? 'আজকে' : 'Today' },
		{ key: 'yesterday', label: i18n.isBangla ? 'গতকাল' : 'Yesterday' },
		{ key: '7days', label: i18n.isBangla ? 'গত ৭ দিন' : 'Last 7 Days' },
		{ key: '30days', label: i18n.isBangla ? 'গত ৩০ দিন' : 'Last 30 Days' },
		{ key: 'this_month', label: i18n.isBangla ? 'এই মাস' : 'This Month' }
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
				label: i18n.isBangla ? 'পেজ ভিউ' : 'Page Views',
				value: f.pv_raw,
				pct: pct(f.pv_raw),
				icon: Eye,
				color: 'bg-[#5B4DFF]',
				badge: 'bg-violet-50 text-[#5B4DFF]'
			},
			{
				label: i18n.isBangla ? 'কন্টেন্ট ভিউ' : 'Content Views',
				value: f.content_raw,
				pct: pct(f.content_raw),
				icon: MousePointerClick,
				color: 'bg-indigo-500',
				badge: 'bg-indigo-50 text-indigo-600'
			},
			{
				label: i18n.isBangla ? 'কার্টে যুক্ত' : 'Add to Cart',
				value: f.cart_raw,
				pct: pct(f.cart_raw),
				icon: ShoppingCart,
				color: 'bg-blue-500',
				badge: 'bg-blue-50 text-blue-600'
			},
			{
				label: i18n.isBangla ? 'চেকআউট শুরু' : 'Checkout Started',
				value: f.checkout_raw,
				pct: pct(f.checkout_raw),
				icon: CreditCard,
				color: 'bg-amber-500',
				badge: 'bg-amber-50 text-amber-600'
			},
			{
				label: i18n.isBangla ? 'সফল অর্ডার' : 'Orders Placed',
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
				toast.error(i18n.isBangla ? 'ভিজিটর অ্যানালিটিক্স লোড করা যায়নি' : 'Failed to load visitor analytics');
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
					toast.error(res.message || (i18n.isBangla ? 'আনব্লক ব্যর্থ হয়েছে' : 'Failed to unblock IP'));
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
					toast.error(res.message || (i18n.isBangla ? 'আইপি ব্লক ব্যর্থ হয়েছে' : 'Failed to block IP'));
				}
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			blockingIp = null;
		}
	}

	function formatTimeAgo(dateStr: string): string {
		if (!dateStr) return '—';
		const d = new Date(dateStr);
		const now = new Date();
		const diffMins = Math.floor((now.getTime() - d.getTime()) / 60000);
		if (diffMins < 1) return i18n.isBangla ? 'এইমাত্র' : 'Just now';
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
	<title>{i18n.isBangla ? 'ভিজিটর ও ট্রাফিক অ্যানালিটিক্স' : 'Visitor & Traffic Analytics'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<div class="flex items-center gap-2.5">
				<h1 class="text-2xl font-bold text-slate-900 tracking-tight">
					{i18n.isBangla ? 'ভিজিটর ও ট্রাফিক অ্যানালিটিক্স' : 'Visitor & Traffic Analytics'}
				</h1>
				<span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
					{i18n.isBangla ? 'লাইভ টেলিমেট্রি' : 'LIVE TELEMETRY'}
				</span>
			</div>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'স্টোরফ্রন্টের রিয়েল-টাইম ভিজিটর সেশন, কনভার্সন ফানেল, ডিভাইস এবং আইপি মনিটরিং'
					: 'Real-time storefront visitor sessions, conversion funnel, devices, and IP firewall controls'}
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-semibold gap-2 self-start sm:self-center"
			onclick={() => loadAnalytics()}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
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
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'এখন অনলাইনে' : 'Live Online (5m)'}</span>
				<div class="w-9 h-9 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Radio class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.live_online_count)}</span>
				<span class="text-xs font-semibold text-emerald-600">
					{i18n.isBangla ? 'সক্রিয় সেশন' : 'active sessions'}
				</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{i18n.isBangla ? 'গত ৫ মিনিটে সক্রিয় ভিজিটর' : 'Distinct human sessions in the last 5 min'}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'ইউনিক ভিজিটর' : 'Unique Visitors'}</span>
				<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Users class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.unique_visitors_count)}</span>
				<span class="text-xs text-slate-400 font-medium">{i18n.isBangla ? 'সেশন' : 'sessions'}</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{i18n.isBangla ? 'নির্বাচিত সময়ে মোট ইউনিক ভিজিটর' : 'Unique browser sessions in selected range'}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'মোট পেজ ভিউ' : 'Total Pageviews'}</span>
				<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<Eye class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.pageviews_count)}</span>
				<span class="text-xs text-slate-400 font-medium">{i18n.isBangla ? 'ভিউ' : 'views'}</span>
			</div>
			<p class="text-[11px] text-slate-400 mt-1.5">
				{i18n.isBangla ? 'বট বাদে প্রকৃত পেজ ভিজিট' : 'Human pageviews excluding bot traffic'}
			</p>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'কনভার্সন রেট' : 'Conversion Rate'}</span>
				<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<TrendingUp class="w-4 h-4" />
				</div>
			</div>
			<div class="mt-3 flex items-baseline gap-2">
				<span class="text-3xl font-black text-slate-900 font-mono">{formatNumber(stats.conversion_rate_pct)}%</span>
				<span class="text-xs text-slate-400 font-medium">{i18n.isBangla ? 'অর্ডার সাকসেস' : 'order success'}</span>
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
								{i18n.isBangla ? 'ট্রাফিক সোর্স ও রেফারার' : 'Traffic Sources & Referrers'}
							</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">
							{i18n.isBangla ? 'ভিজিটররা কোথা থেকে আপনার স্টোরে প্রবেশ করছে' : 'Where visitors are entering your store from'}
						</p>
						</div>
					</div>

					<span class="px-3 py-1 rounded-full text-xs font-semibold bg-purple-50 dark:bg-purple-950/40 text-purple-600 dark:text-purple-400 border border-purple-100 dark:border-purple-800/40 shrink-0">
						{i18n.isBangla ? 'শীর্ষ সোর্স:' : 'Top Source:'} {topSourceName}
					</span>
				</div>

				<!-- Source Items List -->
				{#if stats.traffic_sources.length === 0}
					<div class="py-12 text-center text-xs text-slate-400">
						{i18n.isBangla ? 'এখনও কোনো ট্রাফিক সোর্স রেকর্ড হয়নি' : 'No traffic sources recorded yet'}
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
											{formatNumber(src.count)} {i18n.isBangla ? 'ভিজিটর' : 'visitors'}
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
							{i18n.isBangla ? 'ডিভাইস ও ব্রাউজার অ্যানালিটিক্স' : 'Device & Browser Analytics'}
						</h2>
						<p class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">
							{i18n.isBangla ? 'মোবাইল বনাম ডেস্কটপ ব্যবহারকারীর অনুপাত' : 'Ratio of mobile vs desktop users'}
						</p>
					</div>
				</div>

				<!-- 3 Device Sub-Cards Grid -->
				<div class="grid grid-cols-3 gap-3 sm:gap-3.5 my-auto pt-2">
					<!-- Desktop -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Monitor class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'ডেস্কটপ' : 'Desktop'}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.desktop_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.desktop)} {i18n.isBangla ? 'ভিজিটর' : 'visitors'}
						</div>
					</div>

					<!-- Mobile -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Smartphone class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'মোবাইল' : 'Mobile'}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.mobile_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.mobile)} {i18n.isBangla ? 'ভিজিটর' : 'visitors'}
						</div>
					</div>

					<!-- Tablet -->
					<div class="rounded-2xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 p-4 sm:p-5 text-center flex flex-col items-center justify-center gap-1.5 transition-all hover:border-slate-200">
						<Tablet class="w-5 h-5 text-purple-600 dark:text-purple-400 mb-1" />
						<div class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'ট্যাবলেট' : 'Tablet'}
						</div>
						<div class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white font-mono">
							{formatNumber(stats.device_breakdown.tablet_pct)}%
						</div>
						<div class="text-[11px] text-slate-400 dark:text-slate-500 font-medium font-mono">
							{formatNumber(stats.device_breakdown.tablet)} {i18n.isBangla ? 'ভিজিটর' : 'visitors'}
						</div>
					</div>
				</div>
			</div>

			<!-- Tips Banner at Bottom -->
			<div class="mt-6 p-3.5 sm:p-4 rounded-2xl bg-purple-50/70 dark:bg-purple-950/20 border border-purple-100 dark:border-purple-900/30 flex items-center gap-3">
				<Sparkles class="w-4 h-4 text-purple-600 dark:text-purple-400 shrink-0" />
				<p class="text-xs font-medium text-purple-900 dark:text-purple-200 leading-relaxed">
					{i18n.isBangla
						? 'টিপস: বাংলাদেশে শতকরা ৯০%-এর বেশি ই-কমার্স ট্রাফিক মোবাইল ডিভাইসের মাধ্যমে আসে।'
						: 'Tip: Over 90% of e-commerce traffic in Bangladesh originates from mobile devices.'}
				</p>
			</div>
		</div>
	</div>

	<!-- ── E-Commerce Conversion Funnel ── -->
	<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-100 dark:border-slate-800 shadow-xs p-6 sm:p-7">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
			<div>
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">
					{i18n.isBangla ? 'ই-কমার্স কনভার্সন ফানেল' : 'E-Commerce Conversion Funnel'}
				</h2>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-0.5">
					{i18n.isBangla ? 'ভিজিট থেকে শুরু করে অর্ডার সম্পন্ন হওয়া পর্যন্ত বাস্তব ধাপসমূহ' : 'Real shopper journey from pageview to completed order'}
				</p>
			</div>
			<Badge variant="outline" class="border-purple-200 text-purple-600 bg-purple-50 text-[11px] font-semibold">
				{i18n.isBangla ? 'রিয়েল ডাটা' : 'Real Data'}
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
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">{i18n.isBangla ? 'জনপ্রিয় পেজসমূহ' : 'Popular Pages'}</h2>
				<ShoppingBag class="w-4 h-4 text-slate-400" />
			</div>

			{#if stats.popular_pages.length === 0}
				<div class="py-10 text-center text-xs text-slate-400">
					{i18n.isBangla ? 'এখনও কোনো পেজ ভিউ রেকর্ড হয়নি' : 'No pageviews recorded yet'}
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
				<h2 class="text-sm font-bold text-slate-900 dark:text-white">{i18n.isBangla ? 'ভিজিটর লোকেশন' : 'Visitor Locations'}</h2>
				<Globe class="w-4 h-4 text-slate-400" />
			</div>

			{#if stats.geo_locations.length === 0}
				<div class="py-10 text-center text-xs text-slate-400">
					{i18n.isBangla ? 'এখনও কোনো লোকেশন রেকর্ড হয়নি' : 'No visitor locations recorded yet'}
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
						{i18n.isBangla ? 'রিয়েল-টাইম ভিজিটর লগ' : 'Real-Time Visitor Logs'}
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
					placeholder={i18n.isBangla ? 'আইপি, পেজ বা লোকেশন খুঁজুন...' : 'Search IP, page, or location...'}
					class="pl-8 h-9 text-xs rounded-xl border-slate-200/80 bg-slate-50/70 focus:bg-white"
				/>
			</div>
		</div>

		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50/75 border-b border-slate-200/80 text-slate-500 font-semibold">
					<tr>
						<th class="py-3 px-5">{i18n.isBangla ? 'সময়' : 'Time'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'পেজ ও ইভেন্ট' : 'Page & Event'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'ট্রাফিক সোর্স' : 'Source'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'ডিভাইস ও ব্রাউজার' : 'Device & Browser'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'লোকেশন' : 'Location'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'আইপি অ্যাড্রেস' : 'IP Address'}</th>
						<th class="py-3 px-5 text-right">{i18n.isBangla ? 'অ্যাকশন (WAF)' : 'WAF Action'}</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#if loading}
						<tr>
							<td colspan="7" class="py-10 text-center text-slate-400">
								{i18n.isBangla ? 'ভিজিটর লগ লোড হচ্ছে...' : 'Loading visitor logs...'}
							</td>
						</tr>
					{:else if filteredVisitorLogs.length === 0}
						<tr>
							<td colspan="7" class="py-12 text-center text-slate-400">
								<div class="font-semibold text-slate-600">
									{i18n.isBangla ? 'কোনো ভিজিটর রেকর্ড পাওয়া যায়নি' : 'No visitor logs recorded yet'}
								</div>
								<div class="text-[11px] mt-1">
									{i18n.isBangla
										? 'কাস্টমাররা স্টোরফ্রন্ট ভিজিট করলে রিয়েল-টাইম ডেটা এখানে স্বয়ংক্রিয়ভাবে যুক্ত হবে।'
										: 'Real visitor sessions will appear here automatically as users browse the storefront.'}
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
											<span>{i18n.isBangla ? 'আনব্লক' : 'Unblock'}</span>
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
											<span>{i18n.isBangla ? 'আইপি ব্লক' : 'Block IP'}</span>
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
