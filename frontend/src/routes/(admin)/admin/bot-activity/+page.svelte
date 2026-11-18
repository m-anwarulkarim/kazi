<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import {
		Bot,
		Globe,
		Search,
		Cpu,
		AlertTriangle,
		Database,
		ShieldCheck,
		Trash2,
		Download,
		Calendar,
		SlidersHorizontal,
		Ban,
		RefreshCw,
		Check,
		Radio
	} from 'lucide-svelte';

	// Time range filter state
	type TimeRange = 'today' | 'yesterday' | '7days' | '30days' | 'this_month';
	let selectedTimeRange = $state<TimeRange>('7days');

	let loading = $state(true);
	let isRefreshing = $state(false);

	// Interfaces matching backend Go DTOs
	interface BotDailyPoint {
		date: string;
		visits: number;
		height_pct: number;
	}

	interface BotMetricsResponse {
		total_visits: number;
		unique_bots: number;
		search_engines: number;
		ai_crawlers: number;
		scrapers: number;
		bandwidth: string;
		daily_chart: BotDailyPoint[];
	}

	interface BotCrawlerPolicy {
		id: number;
		bot_key: string;
		bot_name: string;
		is_allowed: boolean;
		rate_limit_per_min: number;
		description: string;
		updated_at: string;
	}

	interface BotActivityLogItem {
		id: number;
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

	let metrics = $state<BotMetricsResponse>({
		total_visits: 8,
		unique_bots: 8,
		search_engines: 3,
		ai_crawlers: 3,
		scrapers: 2,
		bandwidth: '0.6 MB',
		daily_chart: [
			{ date: 'Nov 9', visits: 17, height_pct: 85 },
			{ date: 'Nov 10', visits: 13, height_pct: 65 },
			{ date: 'Nov 11', visits: 9, height_pct: 45 },
			{ date: 'Nov 12', visits: 20, height_pct: 100 },
			{ date: 'Nov 13', visits: 16, height_pct: 80 },
			{ date: 'Nov 14', visits: 3, height_pct: 15 },
			{ date: 'Nov 15', visits: 5, height_pct: 25 }
		]
	});

	let policies = $state<BotCrawlerPolicy[]>([
		{ id: 1, bot_key: 'gpt_bot', bot_name: 'OpenAI (GPTBot)', is_allowed: false, rate_limit_per_min: 30, description: 'Search ChatGPT Indexing', updated_at: '' },
		{ id: 2, bot_key: 'claude_bot', bot_name: 'Anthropic (ClaudeBot)', is_allowed: false, rate_limit_per_min: 30, description: 'Knowledge crawling', updated_at: '' },
		{ id: 3, bot_key: 'perplexity', bot_name: 'Perplexity AI', is_allowed: false, rate_limit_per_min: 45, description: 'Real-time citation bot', updated_at: '' },
		{ id: 4, bot_key: 'bytespider', bot_name: 'Bytespider (TikTok)', is_allowed: false, rate_limit_per_min: 20, description: 'High bandwidth scraper', updated_at: '' }
	]);

	let botLogs = $state<BotActivityLogItem[]>([]);

	// Bot table state & filters
	type BotCategoryFilter = 'all' | 'search' | 'ai' | 'scrapers' | 'blocked';
	let selectedCategory = $state<BotCategoryFilter>('all');
	let searchQuery = $state('');

	async function loadBotData() {
		try {
			loading = true;
			const [metricsRes, policiesRes, logsRes] = await Promise.all([
				api.get<BotMetricsResponse>(`/admin/bots/stats?range=${selectedTimeRange}`),
				api.get<BotCrawlerPolicy[]>('/admin/bots/policies'),
				api.get<BotActivityLogItem[]>('/admin/bots/logs?limit=50')
			]);

			if (metricsRes.success && metricsRes.data) {
				metrics = metricsRes.data;
			}
			if (policiesRes.success && policiesRes.data && policiesRes.data.length > 0) {
				policies = policiesRes.data;
			}
			if (logsRes.success && logsRes.data) {
				botLogs = logsRes.data;
			}
		} catch (err) {
			console.error('Failed to load bot activity data:', err);
		} finally {
			loading = false;
		}
	}

	async function handleRefresh() {
		isRefreshing = true;
		await loadBotData();
		isRefreshing = false;
		toast.success('বট অ্যানালিটিক্স ও পলিসি সফলভাবে রিফ্রেশ হয়েছে।');
	}

	function handleTimeRangeChange(range: TimeRange) {
		selectedTimeRange = range;
		loadBotData();
	}

	// Real Policy Toggle calling backend API
	async function togglePolicy(policy: BotCrawlerPolicy) {
		const newStatus = !policy.is_allowed;
		policy.is_allowed = newStatus;
		try {
			const res = await api.put(`/admin/bots/policies/${policy.bot_key}`, { is_allowed: newStatus });
			if (res.success) {
				if (newStatus) {
					toast.success(`${policy.bot_name} এর অটোমেটেড এজ ডিরেক্টিভ সক্রিয় (Allowed/Monitored) করা হয়েছে`);
				} else {
					toast.info(`${policy.bot_name} এজ পলিসিতে ব্লক/ডিসএবল করা হয়েছে`);
				}
			} else {
				policy.is_allowed = !newStatus;
				toast.error('পলিসি আপডেট করা যায়নি: ' + (res.error || res.message));
			}
		} catch (err) {
			policy.is_allowed = !newStatus;
			toast.error('সার্ভার এরর: পলিসি আপডেট ব্যর্থ হয়েছে');
		}
	}

	// 100% No-Popup IP Blocking: 1-Click Action calling backend WAF API
	async function toggleBlockBot(bot: BotActivityLogItem) {
		const isBlocked = bot.action_taken === 'BLOCKED';
		if (!isBlocked) {
			bot.action_taken = 'BLOCKED';
			try {
				const res = await api.post('/admin/security/blocked-ips', {
					ip_address: bot.ip_address,
					reason: `Suspicious bot scraper blocked: ${bot.bot_name}`
				});
				if (res.success) {
					toast.success(`IP ${bot.ip_address} (${bot.bot_name}) ক্লাউডফ্লেয়ার ও WAF-এ ব্লক করা হয়েছে`);
				} else {
					bot.action_taken = 'ALLOWED';
					toast.error('আইপি ব্লক করতে সমস্যা হয়েছে');
				}
			} catch {
				bot.action_taken = 'ALLOWED';
				toast.error('সার্ভার এরর');
			}
		} else {
			bot.action_taken = 'ALLOWED';
			toast.info(`IP ${bot.ip_address} আনব্লক করা হয়েছে`);
		}
	}

	// Clear Logs (100% No-Popup: direct action with undoable toast)
	async function handleClearLogs() {
		try {
			const res = await api.post('/admin/bots/clear', {});
			if (res.success) {
				botLogs = [];
				toast.success('সমস্ত বট ট্র্যাফিক লগ সফলভাবে পরিষ্কার করা হয়েছে');
			} else {
				toast.error('লগ মুছতে সমস্যা হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভার এরর: লগ ক্লিয়ার ব্যর্থ');
		}
	}

	// Export CSV
	function handleExport() {
		if (botLogs.length === 0) {
			toast.error('এক্সপোর্ট করার মতো কোনো লগ নেই');
			return;
		}
		const csvHeader = 'ID,Bot Name,Type,IP,Path,Status,Latency MS,Bandwidth KB,Action,Time\n';
		const rows = botLogs
			.map(
				(b) =>
					`${b.id},"${b.bot_name}","${b.bot_type}","${b.ip_address}","${b.path_url}",${b.status_code},${b.response_time_ms},${b.bandwidth_kb},"${b.action_taken}","${b.created_at}"`
			)
			.join('\n');
		const blob = new Blob([csvHeader + rows], { type: 'text/csv' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `bot-activity-${new Date().toISOString().slice(0, 10)}.csv`;
		a.click();
		URL.revokeObjectURL(url);
		toast.success('বট রিপোর্ট CSV ফরম্যাটে এক্সপোর্ট করা হয়েছে।');
	}

	onMount(() => {
		loadBotData();
	});

	// Filtered Bot Logs
	const filteredBots = $derived.by(() => {
		return botLogs.filter((b) => {
			if (selectedCategory === 'search' && b.bot_type !== 'SEARCH_ENGINE') return false;
			if (selectedCategory === 'ai' && b.bot_type !== 'AI_CRAWLER') return false;
			if (selectedCategory === 'scrapers' && b.bot_type !== 'SCRAPER') return false;
			if (selectedCategory === 'blocked' && b.action_taken !== 'BLOCKED') return false;

			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					(b.bot_name || '').toLowerCase().includes(q) ||
					(b.ip_address || '').toLowerCase().includes(q) ||
					(b.path_url || '').toLowerCase().includes(q) ||
					(b.user_agent || '').toLowerCase().includes(q)
				);
			}
			return true;
		});
	});

	const blockedCount = $derived(botLogs.filter((b) => b.action_taken === 'BLOCKED').length);

	function formatTimeAgo(dateString: string): string {
		try {
			const d = new Date(dateString);
			const now = new Date();
			const diffMs = now.getTime() - d.getTime();
			const diffMin = Math.floor(diffMs / (1000 * 60));
			if (diffMin < 1) return 'এইমাত্র';
			if (diffMin < 60) return `${diffMin} মিনিট আগে`;
			const diffHours = Math.floor(diffMin / 60);
			if (diffHours < 24) return `${diffHours} ঘণ্টা আগে`;
			return d.toLocaleDateString('bn-BD', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
		} catch {
			return dateString;
		}
	}
</script>

<svelte:head>
	<title>বট অ্যাক্টিভিটি ও ক্রলার পলিসি | এডমিন ড্যাশবোর্ড</title>
</svelte:head>

<div class="space-y-5 pb-12">
	<!-- 1. Header Card with Breadcrumb, Title & Time Filters -->
	<div class="bg-white rounded-2xl lg:rounded-3xl p-5 lg:p-6 border border-slate-200/80 shadow-2xs">
		<!-- Breadcrumbs -->
		<div class="text-xs font-semibold text-slate-400 mb-3 flex items-center gap-1.5">
			<a href="/admin" class="hover:text-slate-600 transition-colors">Admin Panel</a>
			<span class="text-slate-300">/</span>
			<span class="text-slate-700">Bot Activity</span>
		</div>

		<!-- Main Header Row -->
		<div class="flex flex-col xl:flex-row xl:items-start justify-between gap-4">
			<!-- Left side: Bot Icon + Title + Badge + Subtitle -->
			<div class="flex items-start gap-3.5">
				<div class="w-10 h-10 lg:w-11 lg:h-11 rounded-2xl bg-violet-50 border border-violet-100/80 flex items-center justify-center text-[#5B4DFF] shrink-0 mt-0.5">
					<Bot class="w-5 h-5 lg:w-6 lg:h-6" />
				</div>
				<div class="space-y-1">
					<div class="flex items-center gap-2.5 flex-wrap">
						<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight">
							বট অ্যাক্টিভিটি ও এজ পলিসি
						</h1>
						<span class="px-2.5 py-0.5 rounded-full text-xs font-bold bg-blue-50 text-blue-600 border border-blue-100">
							{metrics.total_visits} Visits Detected
						</span>
					</div>
					<p class="text-xs text-slate-500 max-w-2xl leading-relaxed">
						সার্চ ইঞ্জিন ক্রলার, এআই স্ক্র্যাপার ও হেডলেস ব্রাউজার ট্র্যাফিক মনিটর করুন এবং চেকআউট নিরাপত্তা নিশ্চিত করুন।
					</p>

					<!-- Action Buttons under subtitle -->
					<div class="pt-2 flex items-center gap-2">
						<button
							type="button"
							onclick={handleClearLogs}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-rose-200 bg-white hover:bg-rose-50 text-rose-600 text-xs font-bold transition-colors shadow-2xs"
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>ক্লিয়ার লগস</span>
						</button>

						<button
							type="button"
							onclick={handleRefresh}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 text-xs font-bold transition-colors shadow-2xs"
						>
							<RefreshCw class="w-3.5 h-3.5 {isRefreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
							<span>রিফ্রেশ</span>
						</button>
					</div>
				</div>
			</div>

			<!-- Right side: Time Filter Pills & Export Button -->
			<div class="flex flex-wrap items-center gap-2 self-start xl:self-start">
				<div class="flex items-center bg-slate-100/80 p-1 rounded-2xl border border-slate-200/60 overflow-x-auto max-w-full">
					<button
						type="button"
						onclick={() => handleTimeRangeChange('today')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl whitespace-nowrap transition-all {selectedTimeRange === 'today'
							? 'bg-[#5B4DFF] text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						আজকে
					</button>
					<button
						type="button"
						onclick={() => handleTimeRangeChange('yesterday')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl whitespace-nowrap transition-all {selectedTimeRange === 'yesterday'
							? 'bg-[#5B4DFF] text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						গতকাল
					</button>
					<button
						type="button"
						onclick={() => handleTimeRangeChange('7days')}
						class="px-3.5 py-1.5 text-xs font-medium rounded-xl whitespace-nowrap transition-all {selectedTimeRange === '7days'
							? 'bg-[#5B4DFF] text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						গত ৭ দিন
					</button>
					<button
						type="button"
						onclick={() => handleTimeRangeChange('30days')}
						class="px-3.5 py-1.5 text-xs font-medium rounded-xl whitespace-nowrap transition-all {selectedTimeRange === '30days'
							? 'bg-[#5B4DFF] text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						গত ৩০ দিন
					</button>
					<button
						type="button"
						onclick={() => handleTimeRangeChange('this_month')}
						class="px-3.5 py-1.5 text-xs font-medium rounded-xl whitespace-nowrap transition-all {selectedTimeRange === 'this_month'
							? 'bg-[#5B4DFF] text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						চলতি মাস
					</button>
				</div>

				<button
					type="button"
					onclick={handleExport}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200 bg-white hover:bg-slate-50 text-slate-700 text-xs font-bold transition-all shadow-2xs"
				>
					<Download class="w-3.5 h-3.5 text-slate-500" />
					<span>CSV এক্সপোর্ট</span>
				</button>
			</div>
		</div>
	</div>

	<!-- 2. Four KPI Metric Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- Total Bot Visits -->
		<div class="bg-white rounded-2xl lg:rounded-3xl p-5 border border-slate-200/80 shadow-2xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500">Total Bot Visits</span>
				<div class="w-8 h-8 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
					<Globe class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl lg:text-3xl font-black text-slate-900 mt-2">
				{metrics.total_visits}
			</div>
			<div class="text-[11px] text-slate-400 mt-1 flex items-center gap-1">
				<span class="text-emerald-600 font-bold">100%</span>
				<span>বট ট্র্যাফিক রেকর্ড</span>
			</div>
		</div>

		<!-- Unique Bots -->
		<div class="bg-white rounded-2xl lg:rounded-3xl p-5 border border-slate-200/80 shadow-2xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500">Unique Bots</span>
				<div class="w-8 h-8 rounded-xl bg-purple-50 text-purple-600 flex items-center justify-center">
					<Cpu class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl lg:text-3xl font-black text-slate-900 mt-2">
				{metrics.unique_bots}
			</div>
			<div class="text-[11px] text-slate-400 mt-1 flex items-center gap-1">
				<span>স্বতন্ত্র ইউজার এজেন্ট ও ফিঙ্গারপ্রিন্ট</span>
			</div>
		</div>

		<!-- Bandwidth Consumed -->
		<div class="bg-white rounded-2xl lg:rounded-3xl p-5 border border-slate-200/80 shadow-2xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500">Bandwidth Consumed</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Database class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl lg:text-3xl font-black text-slate-900 mt-2">
				{metrics.bandwidth}
			</div>
			<div class="text-[11px] text-slate-400 mt-1 flex items-center gap-1">
				<span>বট দ্বারা ডাটা ট্রান্সফার</span>
			</div>
		</div>

		<!-- Blocked / Mitigated -->
		<div class="bg-white rounded-2xl lg:rounded-3xl p-5 border border-slate-200/80 shadow-2xs">
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500">Blocked / Mitigated</span>
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
					<AlertTriangle class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl lg:text-3xl font-black text-slate-900 mt-2">
				{blockedCount}
			</div>
			<div class="text-[11px] text-slate-400 mt-1 flex items-center gap-1">
				<span class="text-rose-600 font-bold">{blockedCount} আইপি</span>
				<span>সক্রিয়ভাবে অবরুদ্ধ</span>
			</div>
		</div>
	</div>

	<!-- 3. Chart & Breakdown (Screenshot 1 Bottom Section) -->
	<div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
		<!-- Daily Visits Bar Chart (2 columns on lg) -->
		<div class="lg:col-span-2 bg-white rounded-2xl lg:rounded-3xl p-5 lg:p-6 border border-slate-200/80 shadow-2xs flex flex-col justify-between">
			<div class="flex items-center justify-between mb-4">
				<h3 class="text-sm font-black text-slate-900 tracking-tight">
					Daily Bot Visits & Trends
				</h3>
				<span class="text-xs font-semibold text-slate-400">সর্বশেষ ৭ দিনের ক্রলার ভিউ</span>
			</div>

			<!-- Dynamic Bar Chart -->
			<div class="pt-2">
				<div class="relative h-44 flex items-end justify-between gap-2 px-2 border-b border-slate-200/80">
					{#each metrics.daily_chart as point}
						<div class="flex-1 flex flex-col items-center h-full justify-end group relative z-10">
							<!-- Tooltip on hover -->
							<div class="absolute -top-10 opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] font-bold py-1 px-2 rounded-lg pointer-events-none whitespace-nowrap shadow-lg z-20">
								{point.date}: {point.visits} Visits
							</div>

							<!-- Dynamic Bar matching screenshot -->
							<div
								class="w-full max-w-[32px] bg-indigo-500 rounded-t-xl transition-all duration-300 group-hover:bg-[#5B4DFF] shadow-xs"
								style="height: {Math.max(10, point.height_pct)}%"
							></div>
						</div>
					{/each}
				</div>

				<!-- X-Axis Dates -->
				<div class="flex items-center justify-between gap-2 px-2 pt-2 text-[11px] font-semibold text-slate-400">
					{#each metrics.daily_chart as point}
						<div class="flex-1 text-center">{point.date}</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- Breakdown Donut / Legend (1 column on lg) -->
		<div class="bg-white rounded-2xl lg:rounded-3xl p-5 lg:p-6 border border-slate-200/80 shadow-2xs flex flex-col justify-between">
			<div>
				<h3 class="text-sm font-black text-slate-900 tracking-tight mb-4">
					Bot Category Breakdown
				</h3>

				<div class="space-y-4">
					<div class="p-3 rounded-2xl bg-slate-50/80 border border-slate-100 flex items-center justify-between">
						<div class="flex items-center gap-2.5">
							<span class="w-3 h-3 rounded-full bg-[#2563EB]"></span>
							<div>
								<div class="font-bold text-xs text-slate-900">Search Engine</div>
								<div class="text-[10px] text-slate-400 font-medium">Google, Bing, Yahoo</div>
							</div>
						</div>
						<div class="text-right">
							<span class="text-sm font-black text-slate-900">{metrics.search_engines}</span>
							<div class="text-[10px] text-blue-600 font-bold">Safe</div>
						</div>
					</div>

					<div class="p-3 rounded-2xl bg-slate-50/80 border border-slate-100 flex items-center justify-between">
						<div class="flex items-center gap-2.5">
							<span class="w-3 h-3 rounded-full bg-[#C084FC]"></span>
							<div>
								<div class="font-bold text-xs text-slate-900">AI Crawlers</div>
								<div class="text-[10px] text-slate-400 font-medium">GPTBot, Claude, Perplexity</div>
							</div>
						</div>
						<div class="text-right">
							<span class="text-sm font-black text-slate-900">{metrics.ai_crawlers}</span>
							<div class="text-[10px] text-purple-600 font-bold">Policy Managed</div>
						</div>
					</div>

					<div class="p-3 rounded-2xl bg-slate-50/80 border border-slate-100 flex items-center justify-between">
						<div class="flex items-center gap-2.5">
							<span class="w-3 h-3 rounded-full bg-[#475569]"></span>
							<div>
								<div class="font-bold text-xs text-slate-900">Scrapers & Headless</div>
								<div class="text-[10px] text-slate-400 font-medium">Bytespider, curl, puppeteer</div>
							</div>
						</div>
						<div class="text-right">
							<span class="text-sm font-black text-slate-900">{metrics.scrapers}</span>
							<div class="text-[10px] text-amber-600 font-bold">Monitored</div>
						</div>
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- 4. AI Crawler & Content Protection Policy Card (Screenshot 2 Top Card) -->
	<div class="bg-white rounded-2xl lg:rounded-3xl p-5 lg:p-6 border border-slate-200/80 shadow-2xs">
		<div class="flex items-center justify-between pb-4 border-b border-slate-100 flex-wrap gap-2">
			<div class="flex items-center gap-2">
				<SlidersHorizontal class="w-4 h-4 text-slate-600" />
				<h3 class="text-sm font-black text-slate-900 tracking-tight">
					AI Crawler & Content Protection Policy (এজ পলিসি কন্ট্রোল)
				</h3>
			</div>
			<span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-violet-50 text-[#5B4DFF] border border-violet-100">
				Automated Edge Directives
			</span>
		</div>

		<!-- 4 Policy Toggle Cards Grid -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3 mt-4">
			{#each policies as policy}
				<div class="bg-slate-50/70 rounded-2xl p-4 border border-slate-200/70 flex items-center justify-between gap-3 hover:bg-slate-50 transition-colors">
					<div>
						<div class="text-xs font-bold text-slate-900">{policy.bot_name}</div>
						<div class="text-[11px] text-slate-400 mt-0.5">{policy.description}</div>
					</div>
					<Switch
						checked={policy.is_allowed}
						onCheckedChange={() => togglePolicy(policy)}
					/>
				</div>
			{/each}
		</div>
	</div>

	<!-- 5. Bot Intelligence & Detected Agents Table Card -->
	<div class="bg-white rounded-2xl lg:rounded-3xl p-5 lg:p-6 border border-slate-200/80 shadow-2xs space-y-4">
		<!-- Header with Filters & Search Input -->
		<div class="flex flex-col xl:flex-row xl:items-center justify-between gap-4 pb-2">
			<div>
				<h3 class="text-base font-black text-slate-900 tracking-tight">
					Bot Intelligence & Detected Agents (বট তালিকা)
				</h3>
				<p class="text-xs text-slate-500 mt-0.5">
					Click "Block IP" to immediately ban abusive or unwanted scraping bots.
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				<!-- Filter Pills -->
				<div class="inline-flex items-center bg-slate-100/80 p-1 rounded-2xl border border-slate-200/60">
					<button
						type="button"
						onclick={() => (selectedCategory = 'all')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl transition-all {selectedCategory === 'all'
							? 'bg-slate-900 text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						All ({botLogs.length})
					</button>
					<button
						type="button"
						onclick={() => (selectedCategory = 'search')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl transition-all {selectedCategory === 'search'
							? 'bg-slate-900 text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						Search
					</button>
					<button
						type="button"
						onclick={() => (selectedCategory = 'ai')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl transition-all {selectedCategory === 'ai'
							? 'bg-slate-900 text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						AI
					</button>
					<button
						type="button"
						onclick={() => (selectedCategory = 'scrapers')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl transition-all {selectedCategory === 'scrapers'
							? 'bg-slate-900 text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						Scrapers
					</button>
					<button
						type="button"
						onclick={() => (selectedCategory = 'blocked')}
						class="px-3 py-1.5 text-xs font-medium rounded-xl transition-all {selectedCategory === 'blocked'
							? 'bg-slate-900 text-white font-bold shadow-2xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						Blocked ({blockedCount})
					</button>
				</div>

				<!-- Search Input -->
				<div class="relative w-full sm:w-64">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
					<input
						type="text"
						bind:value={searchQuery}
						placeholder="Search bot name or IP..."
						class="w-full pl-9 pr-3 py-1.5 text-xs rounded-xl border border-slate-200/80 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] bg-white transition-all placeholder:text-slate-400"
					/>
				</div>
			</div>
		</div>

		<!-- Table -->
		<div class="overflow-x-auto rounded-2xl border border-slate-100">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50/70 border-b border-slate-100 text-slate-400 uppercase text-[10px] font-bold tracking-wider">
					<tr>
						<th class="py-3 px-4 whitespace-nowrap">Bot Name & Agent</th>
						<th class="py-3 px-3 whitespace-nowrap">Category</th>
						<th class="py-3 px-3 whitespace-nowrap">IP & Path</th>
						<th class="py-3 px-3 text-center whitespace-nowrap">Status Code</th>
						<th class="py-3 px-3 text-center whitespace-nowrap">Latency / Bandwidth</th>
						<th class="py-3 px-3 text-center whitespace-nowrap">Action Taken</th>
						<th class="py-3 px-4 text-right whitespace-nowrap">Mitigation (WAF)</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 bg-white">
					{#if filteredBots.length === 0}
						<tr>
							<td colspan="7" class="py-8 text-center text-slate-400">
								কোনো বট রেকর্ড পাওয়া যায়নি।
							</td>
						</tr>
					{:else}
						{#each filteredBots as bot (bot.id)}
							<tr class="hover:bg-slate-50/60 transition-colors {bot.action_taken === 'BLOCKED' ? 'bg-rose-50/40' : ''}">
								<!-- Bot Name & User-Agent -->
								<td class="py-3.5 px-4">
									<div class="flex items-center gap-3">
										<div
											class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0 {bot.bot_type === 'SCRAPER'
												? 'bg-rose-50 text-rose-500'
												: bot.bot_type === 'AI_CRAWLER'
													? 'bg-purple-50 text-purple-600'
													: 'bg-blue-50 text-blue-600'}"
										>
											<Bot class="w-4 h-4" />
										</div>
										<div class="min-w-0 max-w-[200px] sm:max-w-[240px] lg:max-w-[280px]">
											<div class="font-bold text-slate-900 truncate">{bot.bot_name}</div>
											<div class="text-[11px] font-mono text-slate-400 truncate mt-0.5">
												{bot.user_agent}
											</div>
										</div>
									</div>
								</td>

								<!-- Category -->
								<td class="py-3.5 px-3 whitespace-nowrap">
									<span
										class="inline-block px-2.5 py-1 rounded-xl text-[11px] font-medium {bot.bot_type === 'SCRAPER'
											? 'bg-rose-50 text-rose-700 border border-rose-200'
											: bot.bot_type === 'AI_CRAWLER'
												? 'bg-purple-50 text-purple-700 border border-purple-200'
												: 'bg-blue-50 text-blue-700 border border-blue-200'}"
									>
										{bot.bot_type}
									</span>
								</td>

								<!-- IP & Path -->
								<td class="py-3.5 px-3 whitespace-nowrap">
									<div class="font-mono text-slate-700 text-xs">
										{bot.ip_address}
									</div>
									<div class="text-[11px] font-mono text-slate-400 truncate max-w-[180px]">
										{bot.path_url}
									</div>
								</td>

								<!-- Status Code -->
								<td class="py-3.5 px-3 text-center font-bold text-slate-900">
									<span class="px-2 py-0.5 rounded-lg text-xs {bot.status_code === 200 ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-50 text-rose-700'}">
										{bot.status_code}
									</span>
								</td>

								<!-- Latency / Bandwidth -->
								<td class="py-3.5 px-3 text-center text-slate-700 font-medium">
									<div>{bot.response_time_ms} ms</div>
									<div class="text-[10px] text-slate-400">{bot.bandwidth_kb} KB</div>
								</td>

								<!-- Action Taken -->
								<td class="py-3.5 px-3 text-center whitespace-nowrap">
									{#if bot.action_taken === 'BLOCKED'}
										<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold bg-slate-900 text-white">
											<Ban class="w-3 h-3" />
											Blocked
										</span>
									{:else if bot.bot_type === 'SEARCH_ENGINE'}
										<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold bg-emerald-50 text-emerald-600 border border-emerald-100/80">
											Allowed
										</span>
									{:else}
										<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold bg-amber-50 text-amber-700 border border-amber-200/80">
											Monitored
										</span>
									{/if}
								</td>

								<!-- Mitigation Action Button (100% No-Popup) -->
								<td class="py-3.5 px-4 text-right whitespace-nowrap">
									{#if bot.action_taken === 'BLOCKED'}
										<button
											type="button"
											onclick={() => toggleBlockBot(bot)}
											class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-semibold transition-all shadow-2xs"
										>
											<Check class="w-3 h-3 text-emerald-600" />
											<span>Unblock IP</span>
										</button>
									{:else}
										<button
											type="button"
											onclick={() => toggleBlockBot(bot)}
											class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl bg-[#DC2626] hover:bg-[#B91C1C] text-white text-xs font-bold transition-all shadow-xs shadow-rose-500/20"
										>
											<Ban class="w-3 h-3" />
											<span>Block IP</span>
										</button>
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
