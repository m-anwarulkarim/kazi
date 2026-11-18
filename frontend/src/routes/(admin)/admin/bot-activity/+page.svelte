<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Bot,
		ShieldAlert,
		ShieldCheck,
		Activity,
		Search,
		RefreshCw,
		Trash2,
		Calendar,
		Ban,
		Check,
		Cpu,
		Globe,
		HardDrive,
		Zap,
		Sliders
	} from 'lucide-svelte';

	interface BotDailyPoint {
		date: string;
		visits: number;
		height_pct: number;
	}

	interface BotMetrics {
		total_visits: number;
		unique_bots: number;
		search_engines: number;
		ai_crawlers: number;
		scrapers: number;
		blocked_visits: number;
		allowed_visits: number;
		bandwidth_kb: number;
		bandwidth: string;
		daily_chart: BotDailyPoint[];
	}

	interface BotActivityLog {
		id: string;
		bot_name: string;
		bot_type: string;
		ip_address: string;
		user_agent: string;
		path_url: string;
		status_code: number;
		response_time_ms: number;
		bandwidth_kb: number;
		action_taken: string;
		created_at: string;
	}

	interface BotPolicy {
		id: string;
		bot_key: string;
		bot_name: string;
		is_allowed: boolean;
		rate_limit_per_min: number;
		description: string;
		updated_at: string;
	}

	const emptyMetrics: BotMetrics = {
		total_visits: 0,
		unique_bots: 0,
		search_engines: 0,
		ai_crawlers: 0,
		scrapers: 0,
		blocked_visits: 0,
		allowed_visits: 0,
		bandwidth_kb: 0,
		bandwidth: '0 KB',
		daily_chart: []
	};

	let loading = $state(true);
	let clearing = $state(false);
	let selectedRange = $state('7days');
	let selectedBotType = $state('ALL');
	let searchQuery = $state('');
	let togglingPolicyKey = $state<string | null>(null);
	let blockingIp = $state<string | null>(null);

	let metrics = $state<BotMetrics>({ ...emptyMetrics });
	let logs = $state<BotActivityLog[]>([]);
	let policies = $state<BotPolicy[]>([]);

	const dateRanges = $derived([
		{ key: 'today', label: i18n.isBangla ? 'আজকে' : 'Today' },
		{ key: 'yesterday', label: i18n.isBangla ? 'গতকাল' : 'Yesterday' },
		{ key: '7days', label: i18n.isBangla ? 'গত ৭ দিন' : 'Last 7 Days' },
		{ key: '30days', label: i18n.isBangla ? 'গত ৩০ দিন' : 'Last 30 Days' },
		{ key: 'this_month', label: i18n.isBangla ? 'এই মাস' : 'This Month' }
	]);

	const botTypeFilters = $derived([
		{ key: 'ALL', label: i18n.isBangla ? 'সব বট' : 'All Bots' },
		{ key: 'SEARCH_ENGINE', label: i18n.isBangla ? 'সার্চ ইঞ্জিন' : 'Search Engines' },
		{ key: 'AI_CRAWLER', label: i18n.isBangla ? 'এআই ক্রলার' : 'AI Crawlers' },
		{ key: 'SCRAPER', label: i18n.isBangla ? 'স্ক্র্যাপার' : 'Scrapers' }
	]);

	let botDistribution = $derived.by(() => {
		const total = metrics.total_visits || 0;
		const pct = (n: number) => (total > 0 ? Math.round((n / total) * 100) : 0);
		return [
			{
				label: i18n.isBangla ? 'সার্চ ইঞ্জিন ক্রলার' : 'Search Engine Crawlers',
				count: metrics.search_engines,
				pct: pct(metrics.search_engines),
				color: 'bg-emerald-500',
				dot: 'bg-emerald-500'
			},
			{
				label: i18n.isBangla ? 'এআই ট্রেনিং ক্রলার' : 'AI Training Crawlers',
				count: metrics.ai_crawlers,
				pct: pct(metrics.ai_crawlers),
				color: 'bg-[#5B4DFF]',
				dot: 'bg-[#5B4DFF]'
			},
			{
				label: i18n.isBangla ? 'এসইও ও অটোমেটেড স্ক্র্যাপার' : 'SEO & Automated Scrapers',
				count: metrics.scrapers,
				pct: pct(metrics.scrapers),
				color: 'bg-rose-500',
				dot: 'bg-rose-500'
			}
		];
	});

	let filteredLogs = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return logs;
		return logs.filter(
			(b) =>
				(b.bot_name || '').toLowerCase().includes(q) ||
				(b.ip_address || '').toLowerCase().includes(q) ||
				(b.path_url || '').toLowerCase().includes(q) ||
				(b.user_agent || '').toLowerCase().includes(q)
		);
	});

	async function loadData() {
		try {
			loading = true;
			const logParams = new URLSearchParams({
				range: selectedRange,
				limit: '50'
			});
			if (selectedBotType !== 'ALL') {
				logParams.set('bot_type', selectedBotType);
			}

			const [metricsRes, logsRes, policiesRes] = await Promise.all([
				api.get<BotMetrics>(`/admin/bots/stats?range=${encodeURIComponent(selectedRange)}`),
				api.get<BotActivityLog[]>(`/admin/bots/logs?${logParams.toString()}`),
				api.get<BotPolicy[]>('/admin/bots/policies')
			]);

			if (metricsRes.success && metricsRes.data) {
				metrics = {
					...emptyMetrics,
					...metricsRes.data,
					daily_chart: Array.isArray(metricsRes.data.daily_chart) ? metricsRes.data.daily_chart : []
				};
			} else {
				metrics = { ...emptyMetrics };
			}

			if (logsRes.success && Array.isArray(logsRes.data)) {
				logs = logsRes.data;
			} else {
				logs = [];
			}

			if (policiesRes.success && Array.isArray(policiesRes.data)) {
				policies = policiesRes.data;
			}
		} catch {
			toast.error(i18n.isBangla ? 'বট অ্যাক্টিভিটি ডেটা লোড করা যায়নি' : 'Failed to load bot activity data');
		} finally {
			loading = false;
		}
	}

	function handleRangeChange(rangeKey: string) {
		selectedRange = rangeKey;
		loadData();
	}

	function handleTypeChange(typeKey: string) {
		selectedBotType = typeKey;
		loadData();
	}

	async function togglePolicy(policy: BotPolicy) {
		if (togglingPolicyKey) return;
		togglingPolicyKey = policy.bot_key;
		const nextAllowed = !policy.is_allowed;
		try {
			const res = await api.put(`/admin/bots/policies/${encodeURIComponent(policy.bot_key)}`, {
				is_allowed: nextAllowed
			});
			if (res.success) {
				policy.is_allowed = nextAllowed;
				toast.success(
					nextAllowed
						? (i18n.isBangla ? `${policy.bot_name} এখন অনুমোদিত` : `${policy.bot_name} is now allowed`)
						: (i18n.isBangla ? `${policy.bot_name} এজ ফায়ারওয়ালে ব্লক করা হয়েছে` : `${policy.bot_name} is now blocked at edge`)
				);
			} else {
				toast.error(res.message || (i18n.isBangla ? 'পলিসি আপডেট ব্যর্থ হয়েছে' : 'Failed to update policy'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			togglingPolicyKey = null;
		}
	}

	async function toggleBlockBotIp(bot: BotActivityLog) {
		if (!bot.ip_address || blockingIp) return;
		blockingIp = bot.ip_address;
		try {
			if (bot.action_taken === 'BLOCKED') {
				const res = await api.delete(`/admin/security/blocked-ips/by-ip?ip=${encodeURIComponent(bot.ip_address)}`);
				if (res.success) {
					toast.success(
						i18n.isBangla
							? `বট আইপি (${bot.ip_address}) আনব্লক করা হয়েছে`
							: `Bot IP (${bot.ip_address}) unblocked successfully`
					);
					await loadData();
				} else {
					toast.error(res.message || (i18n.isBangla ? 'আনব্লক ব্যর্থ হয়েছে' : 'Failed to unblock IP'));
				}
			} else {
				const res = await api.post('/admin/security/blocked-ips', {
					ip_address: bot.ip_address,
					block_type: 'Auto-Bot',
					reason: `Blocked bot crawler: ${bot.bot_name} (${bot.bot_type})`
				});
				if (res.success) {
					toast.success(
						i18n.isBangla
							? `বট আইপি (${bot.ip_address}) ব্লক করা হয়েছে`
							: `Bot IP (${bot.ip_address}) blocked successfully`
					);
					await loadData();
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

	async function clearLogs() {
		if (clearing) return;
		const confirmed = confirm(
			i18n.isBangla
				? 'আপনি কি সব বট অ্যাক্টিভিটি লগ মুছে ফেলতে চান?'
				: 'Are you sure you want to clear all bot activity logs?'
		);
		if (!confirmed) return;

		try {
			clearing = true;
			const res = await api.post('/admin/bots/clear', {});
			if (res.success) {
				toast.success(i18n.isBangla ? 'সব বট লগ পরিষ্কার করা হয়েছে' : 'All bot logs cleared');
				await loadData();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'লগ মুছে ফেলা ব্যর্থ হয়েছে' : 'Failed to clear logs'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			clearing = false;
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

	function getBotTypeBadge(type: string): string {
		switch (type) {
			case 'SEARCH_ENGINE':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'AI_CRAWLER':
				return 'bg-violet-50 text-[#5B4DFF] border-violet-200';
			case 'SCRAPER':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-100 text-slate-700 border-slate-200';
		}
	}

	onMount(() => {
		loadData();
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'বট অ্যাক্টিভিটি ও এজ পলিসি' : 'Bot Activity & Edge Policies'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<div class="flex items-center gap-2.5">
				<h1 class="text-2xl font-bold text-slate-900 tracking-tight">
					{i18n.isBangla ? 'বট অ্যাক্টিভিটি ও এজ ফায়ারওয়াল' : 'Bot Activity & Edge Firewall'}
				</h1>
				<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-[11px] font-bold">
					{i18n.isBangla ? 'রিয়েল এনফোর্সমেন্ট' : 'LIVE ENFORCEMENT'}
				</Badge>
			</div>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'সার্চ ইঞ্জিন, এআই ক্রলার এবং স্ক্র্যাপার ট্রাফিকের রিয়েল-টাইম ডিটেকশন ও এজ পলিসি কন্ট্রোল'
					: 'Real-time detection and edge policy enforcement for search engines, AI crawlers, and scrapers'}
			</p>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-semibold gap-2"
				onclick={loadData}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
			<Button
				variant="outline"
				class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 hover:text-rose-700 h-10 px-4 text-xs font-semibold gap-2"
				onclick={clearLogs}
				disabled={clearing || logs.length === 0}
			>
				<Trash2 class="w-3.5 h-3.5" />
				<span>{i18n.isBangla ? 'লগ পরিষ্কার' : 'Clear Logs'}</span>
			</Button>
		</div>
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
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'মোট বট ভিজিট' : 'Total Bot Hits'}</span>
				<div class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Bot class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 mt-3 font-mono">{formatNumber(metrics.total_visits)}</div>
			<div class="text-[11px] text-slate-400 mt-1">
				{i18n.isBangla
					? `${formatNumber(metrics.allowed_visits)} অনুমোদিত • ${formatNumber(metrics.blocked_visits)} ব্লকড`
					: `${formatNumber(metrics.allowed_visits)} allowed • ${formatNumber(metrics.blocked_visits)} blocked`}
			</div>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'ইউনিক বট এজেন্ট' : 'Unique Bot Agents'}</span>
				<div class="w-9 h-9 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<Cpu class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 mt-3 font-mono">{formatNumber(metrics.unique_bots)}</div>
			<div class="text-[11px] text-slate-400 mt-1">
				{i18n.isBangla ? 'শনাক্তকৃত ভিন্ন ক্রলার' : 'Distinct crawlers detected'}
			</div>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'এআই ও স্ক্র্যাপার ব্লক' : 'Blocked Requests'}</span>
				<div class="w-9 h-9 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
					<ShieldAlert class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-rose-600 mt-3 font-mono">{formatNumber(metrics.blocked_visits)}</div>
			<div class="text-[11px] text-slate-400 mt-1">
				{i18n.isBangla ? 'এজ পলিসিতে প্রতিহত' : 'Rejected by edge policies'}
			</div>
		</div>

		<div class="bg-white rounded-2xl p-5 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'বট ব্যান্ডউইথ' : 'Bot Bandwidth'}</span>
				<div class="w-9 h-9 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<HardDrive class="w-4 h-4" />
				</div>
			</div>
			<div class="text-3xl font-black text-slate-900 mt-3 font-mono">{metrics.bandwidth || '0 KB'}</div>
			<div class="text-[11px] text-slate-400 mt-1">
				{i18n.isBangla ? 'প্রকৃত ডেটা ট্রান্সফার' : 'Measured response payload size'}
			</div>
		</div>
	</div>

	<!-- 7-Day Bot Chart + Distribution -->
	<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- 7-Day Daily Bot Activity -->
		<div class="lg:col-span-2 bg-white rounded-2xl border border-slate-200/80 shadow-xs p-6">
			<div class="flex items-center justify-between pb-4 border-b border-slate-100">
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{i18n.isBangla ? 'গত ৭ দিনের বট ট্রাফিক ট্রেন্ড' : '7-Day Bot Traffic Trend'}
					</h2>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{i18n.isBangla ? 'প্রতিদিন শনাক্তকৃত ক্রলার রিকোয়েস্টের সংখ্যা' : 'Daily crawler hits recorded by edge middleware'}
					</p>
				</div>
				<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-[11px] font-semibold">
					{i18n.isBangla ? 'লাইভ ডাটা' : 'Live Data'}
				</Badge>
			</div>

			<div class="h-52 w-full flex items-end gap-3 pt-6 pb-2">
				{#if metrics.daily_chart.length > 0}
					{#each metrics.daily_chart as point}
						<div class="flex-1 flex flex-col items-center gap-2 h-full justify-end group">
							<div class="opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] rounded-lg py-1 px-2 pointer-events-none whitespace-nowrap shadow-md">
								{formatNumber(point.visits)} {i18n.isBangla ? 'হিট' : 'hits'}
							</div>
							{#if point.visits > 0 && point.height_pct > 0}
								<div
									style="height: {point.height_pct}%;"
									class="w-full max-w-[40px] bg-gradient-to-t from-[#5B4DFF] to-indigo-400 rounded-t-xl transition-all duration-500"
								></div>
							{:else}
								<div class="w-full max-w-[40px] h-1 bg-slate-200 rounded-full"></div>
							{/if}
							<span class="text-[11px] font-semibold text-slate-500">{point.date}</span>
						</div>
					{/each}
				{:else if !loading}
					<div class="w-full h-full flex items-center justify-center text-xs text-slate-400">
						{i18n.isBangla ? 'কোনো বট ট্রাফিক ডেটা নেই' : 'No bot traffic data recorded'}
					</div>
				{/if}
			</div>
		</div>

		<!-- Bot Category Distribution -->
		<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-6 flex flex-col justify-between">
			<div>
				<div class="flex items-center justify-between pb-4 border-b border-slate-100">
					<div>
						<h2 class="text-sm font-bold text-slate-900">
							{i18n.isBangla ? 'বট ক্যাটাগরি বিভাজন' : 'Bot Type Distribution'}
						</h2>
						<p class="text-[11px] text-slate-400 mt-0.5">
							{i18n.isBangla ? 'মোট ভিজিটের অনুপাত' : 'Share of total bot hits'}
						</p>
					</div>
					<Badge variant="outline" class="border-slate-200 text-slate-600 text-[11px] font-mono">
						{formatNumber(metrics.total_visits)}
					</Badge>
				</div>

				<div class="mt-5 space-y-4">
					{#each botDistribution as item}
						<div>
							<div class="flex items-center justify-between text-xs mb-1.5">
								<div class="flex items-center gap-2 font-semibold text-slate-700">
									<span class="w-2.5 h-2.5 rounded-full {item.dot}"></span>
									<span>{item.label}</span>
								</div>
								<span class="font-bold text-slate-900 font-mono">
									{formatNumber(item.count)} ({formatNumber(item.pct)}%)
								</span>
							</div>
							<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
								<div class="h-full rounded-full transition-all duration-500 {item.color}" style="width: {item.pct}%;"></div>
							</div>
						</div>
					{/each}
				</div>
			</div>

			<div class="mt-5 pt-4 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-500">
				<span class="flex items-center gap-1.5">
					<Zap class="w-3.5 h-3.5 text-[#5B4DFF]" />
					{i18n.isBangla ? 'সক্রিয় এজ পলিসি:' : 'Active Edge Policies:'}
				</span>
				<span class="font-bold text-slate-800 font-mono">{formatNumber(policies.length)}</span>
			</div>
		</div>
	</div>

	<!-- Edge Crawler Policies Control Grid -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-6">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100">
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Sliders class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{i18n.isBangla ? 'ক্রলার ও কন্টেন্ট প্রোটেকশন পলিসি' : 'Crawler & Content Protection Policies'}
					</h2>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? 'কোন কোন বট অনুমোদিত বা ব্লক থাকবে তা রিয়েল-টাইমে নিয়ন্ত্রণ করুন'
							: 'Control in real time which search engines, AI crawlers, and scrapers are allowed or blocked'}
					</p>
				</div>
			</div>
		</div>

		{#if policies.length === 0 && !loading}
			<div class="py-8 text-center text-xs text-slate-400">
				{i18n.isBangla ? 'কোনো বট পলিসি কনফিগার করা নেই' : 'No bot policies configured'}
			</div>
		{:else}
			<div class="mt-5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
				{#each policies as policy}
					<div class="p-4 rounded-2xl border border-slate-200/80 bg-slate-50/50 flex flex-col justify-between gap-3 hover:border-slate-300/80 transition-colors">
						<div>
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-bold text-slate-900 truncate">{policy.bot_name}</span>
								<span class="px-2 py-0.5 rounded-full text-[10px] font-bold border shrink-0 {policy.is_allowed
									? 'bg-emerald-50 text-emerald-700 border-emerald-200'
									: 'bg-rose-50 text-rose-700 border-rose-200'}">
									{policy.is_allowed
										? (i18n.isBangla ? 'অনুমোদিত' : 'ALLOWED')
										: (i18n.isBangla ? 'ব্লকড' : 'BLOCKED')}
								</span>
							</div>
							<p class="text-[11px] text-slate-500 mt-1.5 leading-relaxed">
								{policy.description}
							</p>
						</div>

						<div class="flex items-center justify-between pt-2.5 border-t border-slate-200/60">
							<span class="text-[10px] font-mono text-slate-400">
								{formatNumber(policy.rate_limit_per_min)} req/min
							</span>
							<button
								type="button"
								disabled={togglingPolicyKey === policy.bot_key}
								onclick={() => togglePolicy(policy)}
								class="px-3 py-1 rounded-xl text-[11px] font-bold transition-colors cursor-pointer {policy.is_allowed
									? 'bg-rose-50 text-rose-600 hover:bg-rose-100 border border-rose-200/70'
									: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100 border border-emerald-200/70'}"
							>
								{policy.is_allowed
									? (i18n.isBangla ? 'ব্লক করুন' : 'Block')
									: (i18n.isBangla ? 'অনুমতি দিন' : 'Allow')}
							</button>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>

	<!-- Real Bot Activity Logs Table -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		<div class="px-6 py-4 border-b border-slate-100 flex flex-col md:flex-row md:items-center md:justify-between gap-3">
			<div class="flex items-center gap-2 flex-wrap">
				{#each botTypeFilters as f}
					<button
						type="button"
						onclick={() => handleTypeChange(f.key)}
						class="px-3 py-1.5 rounded-xl text-xs font-semibold transition-all cursor-pointer {selectedBotType === f.key
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-50 text-slate-600 hover:bg-slate-100 border border-slate-200/60'}"
					>
						{f.label}
					</button>
				{/each}
			</div>

			<div class="relative w-full md:w-72">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<Input
					type="text"
					bind:value={searchQuery}
					placeholder={i18n.isBangla ? 'বট, আইপি বা পাথ খুঁজুন...' : 'Search bot, IP, or path...'}
					class="pl-8 h-9 text-xs rounded-xl border-slate-200/80 bg-slate-50/70 focus:bg-white"
				/>
			</div>
		</div>

		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50/75 border-b border-slate-200/80 text-slate-500 font-semibold">
					<tr>
						<th class="py-3 px-5">{i18n.isBangla ? 'সময়' : 'Time'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'বট ও ধরন' : 'Bot & Category'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'রিকোয়েস্ট পাথ' : 'Target Path'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'স্ট্যাটাস ও ল্যাটেন্সি' : 'Status & Latency'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'আইপি অ্যাড্রেস' : 'IP Address'}</th>
						<th class="py-3 px-5">{i18n.isBangla ? 'অ্যাকশন' : 'Policy Result'}</th>
						<th class="py-3 px-5 text-right">{i18n.isBangla ? 'ফায়ারওয়াল' : 'WAF Control'}</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100">
					{#if loading}
						<tr>
							<td colspan="7" class="py-10 text-center text-slate-400">
								{i18n.isBangla ? 'বট লগ লোড হচ্ছে...' : 'Loading bot logs...'}
							</td>
						</tr>
					{:else if filteredLogs.length === 0}
						<tr>
							<td colspan="7" class="py-12 text-center text-slate-400">
								<div class="font-semibold text-slate-600">
									{i18n.isBangla ? 'কোনো বট অ্যাক্টিভিটি লগ পাওয়া যায়নি' : 'No bot activity recorded yet'}
								</div>
								<div class="text-[11px] mt-1">
									{i18n.isBangla
										? 'সার্চ ইঞ্জিন, এআই ক্রলার বা স্ক্র্যাপার সাইট ভিজিট করলে রিয়েল-টাইমে এখানে লগ হবে।'
										: 'When search engines, AI crawlers, or scrapers hit the API, they will be enforced and logged here automatically.'}
								</div>
							</td>
						</tr>
					{:else}
						{#each filteredLogs as bot}
							<tr class="hover:bg-slate-50/60 transition-colors {bot.action_taken === 'BLOCKED' ? 'bg-rose-50/35' : ''}">
								<td class="py-3.5 px-5 text-slate-600 whitespace-nowrap font-medium">
									{formatTimeAgo(bot.created_at)}
								</td>

								<td class="py-3.5 px-5">
									<div class="font-bold text-slate-900">{bot.bot_name}</div>
									<span class="inline-block mt-1 px-2 py-0.5 rounded-full text-[10px] font-bold border {getBotTypeBadge(bot.bot_type)}">
										{bot.bot_type}
									</span>
								</td>

								<td class="py-3.5 px-5 font-mono text-[11px] text-slate-600 max-w-[220px] truncate" title={bot.path_url}>
									{bot.path_url}
								</td>

								<td class="py-3.5 px-5 whitespace-nowrap">
									<span class="font-mono font-bold {bot.status_code >= 400 ? 'text-rose-600' : 'text-emerald-600'}">
										HTTP {bot.status_code}
									</span>
									<div class="text-[10px] text-slate-400 mt-0.5">
										{formatNumber(bot.response_time_ms)}ms • {Number(bot.bandwidth_kb || 0).toFixed(2)} KB
									</div>
								</td>

								<td class="py-3.5 px-5 font-mono text-[11px] text-slate-500">
									{bot.ip_address || '—'}
								</td>

								<td class="py-3.5 px-5">
									<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold border {bot.action_taken === 'BLOCKED'
										? 'bg-rose-50 text-rose-700 border-rose-200'
										: 'bg-emerald-50 text-emerald-700 border-emerald-200'}">
										{#if bot.action_taken === 'BLOCKED'}
											<ShieldAlert class="w-3 h-3" />
										{:else}
											<ShieldCheck class="w-3 h-3" />
										{/if}
										{bot.action_taken}
									</span>
								</td>

								<td class="py-3.5 px-5 text-right whitespace-nowrap">
									{#if bot.action_taken === 'BLOCKED'}
										<Button
											variant="outline"
											size="sm"
											disabled={blockingIp === bot.ip_address}
											class="border-emerald-200 text-emerald-700 hover:bg-emerald-50 h-7 text-xs rounded-xl gap-1"
											onclick={() => toggleBlockBotIp(bot)}
										>
											<Check class="w-3 h-3" />
											<span>{i18n.isBangla ? 'আনব্লক' : 'Unblock'}</span>
										</Button>
									{:else}
										<Button
											variant="ghost"
											size="sm"
											disabled={blockingIp === bot.ip_address}
											class="text-rose-600 hover:text-rose-700 hover:bg-rose-50 h-7 text-xs font-semibold rounded-xl gap-1"
											onclick={() => toggleBlockBotIp(bot)}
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
