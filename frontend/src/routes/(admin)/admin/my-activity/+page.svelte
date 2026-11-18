<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Activity,
		Search,
		RefreshCw,
		Calendar,
		TrendingUp,
		ShoppingBag,
		Phone,
		CheckCircle2,
		XCircle,
		RotateCcw,
		Clock,
		Globe,
		User,
		Eye,
		ShieldCheck,
		Truck,
		FileText,
		ArrowRight,
		BarChart3,
		SlidersHorizontal
	} from 'lucide-svelte';

	interface ActivityLog {
		id: string;
		user_id?: string;
		user_name: string;
		user_role: string;
		action: string;
		details: string;
		entity_type: string;
		entity_id: string;
		badge: string;
		badge_color: string;
		ip_address: string;
		created_at: string;
	}

	interface TimelinePoint {
		date: string;
		count: number;
		orders?: number;
		activities?: number;
		revenue?: number;
		is_highlight: boolean;
		amount?: string;
	}

	interface ActivitySummary {
		orders_created: number;
		orders_confirmed: number;
		orders_delivered: number;
		orders_cancelled: number;
		orders_returned: number;
		calls_verified: number;
		total_revenue: number;
		total_activities: number;
	}

	interface ActivityResponse {
		activities: ActivityLog[];
		timeline: TimelinePoint[];
		summary: ActivitySummary;
		total: number;
	}

	const emptySummary: ActivitySummary = {
		orders_created: 0,
		orders_confirmed: 0,
		orders_delivered: 0,
		orders_cancelled: 0,
		orders_returned: 0,
		calls_verified: 0,
		total_revenue: 0,
		total_activities: 0
	};

	let loading = $state(true);
	let activeTab = $state<'my' | 'storewide'>('storewide');
	let selectedRange = $state('7days');
	let searchQuery = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	let activities = $state<ActivityLog[]>([]);
	let timelineData = $state<TimelinePoint[]>([]);
	let summary = $state<ActivitySummary>({ ...emptySummary });
	let totalActivities = $state(0);

	const dateRanges = $derived([
		{ key: 'today', label: i18n.isBangla ? 'আজকে' : 'Today' },
		{ key: 'yesterday', label: i18n.isBangla ? 'গতকাল' : 'Yesterday' },
		{ key: '7days', label: i18n.isBangla ? 'গত ৭ দিন' : 'Last 7 Days' },
		{ key: '30days', label: i18n.isBangla ? 'গত ৩০ দিন' : 'Last 30 Days' },
		{ key: 'this_month', label: i18n.isBangla ? 'এই মাস' : 'This Month' }
	]);

	let profileName = $derived(auth.user?.full_name?.trim() || (i18n.isBangla ? 'অ্যাডমিন' : 'Admin'));
	let profileContact = $derived(auth.user?.email || auth.user?.phone || '');
	let profileRole = $derived((auth.user?.role || 'admin').replace(/_/g, ' ').toUpperCase());
	let profileInitials = $derived.by(() => {
		const parts = profileName.split(/\s+/).filter(Boolean);
		if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
		return profileName.slice(0, 2).toUpperCase();
	});

	let maxTimelineOrders = $derived.by(() => {
		if (!timelineData.length) return 0;
		return Math.max(...timelineData.map((p) => p.orders ?? p.count ?? 0), 0);
	});

	async function loadData() {
		try {
			loading = true;
			const qs = new URLSearchParams({
				range: selectedRange,
				scope: activeTab,
				limit: '50'
			});
			if (searchQuery.trim()) {
				qs.set('search', searchQuery.trim());
			}
			const res = await api.get<ActivityResponse>(`/admin/activities?${qs.toString()}`);
			if (res.success && res.data) {
				activities = Array.isArray(res.data.activities) ? res.data.activities : [];
				timelineData = Array.isArray(res.data.timeline) ? res.data.timeline : [];
				summary = res.data.summary ? { ...emptySummary, ...res.data.summary } : { ...emptySummary };
				totalActivities = res.data.total ?? activities.length;
			} else {
				activities = [];
				timelineData = [];
				summary = { ...emptySummary };
				totalActivities = 0;
			}
		} catch {
			toast.error(i18n.isBangla ? 'অ্যাক্টিভিটি ডেটা লোড করা যায়নি' : 'Failed to load activity data');
		} finally {
			loading = false;
		}
	}

	function handleRangeChange(rangeKey: string) {
		selectedRange = rangeKey;
		loadData();
	}

	function handleTabChange(tab: 'my' | 'storewide') {
		activeTab = tab;
		loadData();
	}

	function handleSearchInput(val: string) {
		searchQuery = val;
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			loadData();
		}, 300);
	}

	onMount(() => {
		loadData();
	});

	function formatTimeAgo(dateStr: string): string {
		if (!dateStr) return '—';
		const d = new Date(dateStr);
		const now = new Date();
		const diffMins = Math.floor((now.getTime() - d.getTime()) / 60000);
		if (diffMins < 1) return i18n.isBangla ? 'এইমাত্র' : 'Just now';
		if (diffMins < 60) return i18n.isBangla ? `${formatNumber(diffMins)} মিনিট আগে` : `${diffMins}m ago`;
		const diffHrs = Math.floor(diffMins / 60);
		if (diffHrs < 24) return i18n.isBangla ? `${formatNumber(diffHrs)} ঘণ্টা আগে` : `${diffHrs}h ago`;
		const diffDays = Math.floor(diffHrs / 24);
		if (diffDays < 7) return i18n.isBangla ? `${formatNumber(diffDays)} দিন আগে` : `${diffDays}d ago`;
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
	}

	function getEntityHref(item: ActivityLog): string {
		const et = (item.entity_type || '').toUpperCase();
		const isUUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(item.entity_id || '');
		if (et === 'ORDER' || et === 'CALL') {
			return isUUID ? `/admin/orders/${item.entity_id}` : '/admin/orders';
		}
		if (et === 'COURIER') {
			return isUUID ? `/admin/orders/${item.entity_id}` : '/admin/courier-hub';
		}
		if (et === 'SECURITY') return '/admin/security/ip-block';
		if (et === 'BOT_POLICY') return '/admin/bot-activity';
		if (et === 'PRODUCT' || et === 'CATALOG') return '/admin/catalog/products';
		return '/admin/audit-logs';
	}

	function getEntityIcon(entityType: string) {
		switch ((entityType || '').toUpperCase()) {
			case 'ORDER':
				return ShoppingBag;
			case 'COURIER':
				return Truck;
			case 'SECURITY':
			case 'BOT_POLICY':
				return ShieldCheck;
			case 'CALL':
				return Phone;
			default:
				return FileText;
		}
	}
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'অ্যাক্টিভিটি ও পারফরম্যান্স' : 'Activity & Performance'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Top Profile & Switcher Header -->
	<div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4 bg-white p-5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="flex items-center gap-4">
			<div class="w-14 h-14 rounded-full bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white text-lg font-black shadow-md shadow-[#5B4DFF]/25 shrink-0">
				{profileInitials}
			</div>
			<div>
				<div class="flex items-center gap-2 flex-wrap">
					<h1 class="text-lg font-extrabold text-slate-900 tracking-tight">
						{profileName}
					</h1>
					<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 font-bold text-[10px] px-2 py-0">
						{profileRole}
					</Badge>
				</div>
				{#if profileContact}
					<p class="text-xs text-slate-500 mt-0.5 flex items-center gap-1.5">
						<Globe class="w-3.5 h-3.5 text-slate-400" />
						<span>{profileContact}</span>
					</p>
				{/if}
			</div>
		</div>

		<!-- My Activity vs Storewide Activity Tabs -->
		<div class="flex items-center gap-2 bg-slate-100/80 p-1 rounded-xl border border-slate-200/70 self-start md:self-center">
			<button
				type="button"
				onclick={() => handleTabChange('my')}
				class="px-3.5 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'my'
					? 'bg-white text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 hover:text-slate-900'}"
			>
				<User class="w-3.5 h-3.5" />
				<span>{i18n.isBangla ? 'আমার অ্যাক্টিভিটি' : 'My Activity'}</span>
			</button>
			<button
				type="button"
				onclick={() => handleTabChange('storewide')}
				class="px-3.5 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {activeTab === 'storewide'
					? 'bg-white text-[#5B4DFF] shadow-xs'
					: 'text-slate-600 hover:text-slate-900'}"
			>
				<Globe class="w-3.5 h-3.5" />
				<span>{i18n.isBangla ? 'সকল অ্যাডমিন অ্যাক্টিভিটি' : 'Storewide Activity'}</span>
			</button>
		</div>
	</div>

	<!-- Date Range Filter Bar & Total Sales Ribbon -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 bg-white px-5 py-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="flex items-center gap-2 overflow-x-auto pb-1 sm:pb-0">
			<Calendar class="w-4 h-4 text-slate-400 shrink-0 mr-1" />
			{#each dateRanges as range}
				<button
					type="button"
					onclick={() => handleRangeChange(range.key)}
					class="px-3 py-1.5 rounded-xl text-xs font-semibold transition-all cursor-pointer whitespace-nowrap {selectedRange === range.key
						? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/20'
						: 'bg-slate-50 text-slate-600 hover:bg-slate-100 border border-slate-200/60'}"
				>
					{range.label}
				</button>
			{/each}
		</div>

		<div class="flex items-center gap-3 self-end sm:self-center">
			<div class="flex items-center gap-2 bg-emerald-50 text-emerald-700 px-3.5 py-1.5 rounded-xl border border-emerald-200/80">
				<TrendingUp class="w-4 h-4" />
				<span class="text-xs font-semibold">{i18n.isBangla ? 'মোট বিক্রয়:' : 'Total Sales:'}</span>
				<span class="text-sm font-black font-mono">{formatPrice(summary.total_revenue)}</span>
			</div>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 h-9 px-3 text-xs gap-1.5"
				onclick={loadData}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	<!-- 6 Real Order & Activity KPI Cards -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-4">
		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'নতুন অর্ডার' : 'Created'}</span>
				<div class="w-7 h-7 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center">
					<ShoppingBag class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 mt-2 font-mono">{formatNumber(summary.orders_created)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'নির্বাচিত সময়ে' : 'In selected range'}</div>
		</div>

		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'কনফার্মড' : 'Confirmed'}</span>
				<div class="w-7 h-7 rounded-lg bg-indigo-50 text-indigo-600 flex items-center justify-center">
					<CheckCircle2 class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-indigo-600 mt-2 font-mono">{formatNumber(summary.orders_confirmed)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'সক্রিয় ও সম্পন্ন' : 'Active & completed'}</div>
		</div>

		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'ডেলিভারড' : 'Delivered'}</span>
				<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Truck class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-emerald-600 mt-2 font-mono">{formatNumber(summary.orders_delivered)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'সফল ডেলিভারি' : 'Completed deliveries'}</div>
		</div>

		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'বাতিল' : 'Cancelled'}</span>
				<div class="w-7 h-7 rounded-lg bg-rose-50 text-rose-600 flex items-center justify-center">
					<XCircle class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-rose-600 mt-2 font-mono">{formatNumber(summary.orders_cancelled)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'বাতিল অর্ডার' : 'Cancelled orders'}</div>
		</div>

		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'রিফান্ড / রিটার্ন' : 'Refunded'}</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
					<RotateCcw class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-600 mt-2 font-mono">{formatNumber(summary.orders_returned)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'রিটার্ন ও রিফান্ড' : 'Returned & refunded'}</div>
		</div>

		<div class="bg-white rounded-2xl p-4 border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'কল ভেরিফিকেশন' : 'Calls Verified'}</span>
				<div class="w-7 h-7 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<Phone class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-[#5B4DFF] mt-2 font-mono">{formatNumber(summary.calls_verified)}</div>
			<div class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? 'যাচাইকৃত কল' : 'Logged call checks'}</div>
		</div>
	</div>

	<!-- Real 14-Day Order & Revenue Timeline -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		<div class="px-6 py-4 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<BarChart3 class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{i18n.isBangla ? '১৪ দিনের অর্ডার ও রেভিনিউ টাইমলাইন' : '14-Day Order & Revenue Timeline'}
					</h2>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla ? 'সরাসরি ডাটাবেস থেকে দৈনিক অর্ডার ও বিক্রয়ের হিসাব' : 'Live daily order counts and revenue directly from PostgreSQL'}
					</p>
				</div>
			</div>
			<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-[11px] font-semibold self-start sm:self-center">
				{i18n.isBangla ? 'লাইভ ডাটাবেস' : 'Live Database'}
			</Badge>
		</div>

		<div class="p-6">
			{#if timelineData.length === 0 && !loading}
				<div class="h-44 flex items-center justify-center text-xs text-slate-400">
					{i18n.isBangla ? 'কোনো টাইমলাইন তথ্য পাওয়া যায়নি' : 'No timeline data available'}
				</div>
			{:else}
				<div class="h-48 w-full flex items-end gap-2 sm:gap-3 pt-6 pb-2 overflow-x-auto">
					{#each timelineData as point}
						{@const countVal = point.orders ?? point.count ?? 0}
						{@const pct = maxTimelineOrders > 0 && countVal > 0 ? Math.max(10, Math.round((countVal / maxTimelineOrders) * 100)) : 0}
						<div class="flex-1 min-w-[36px] flex flex-col items-center gap-1.5 h-full justify-end group">
							<div class="opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] rounded-lg py-1 px-2 pointer-events-none whitespace-nowrap shadow-md">
								{formatNumber(countVal)} {i18n.isBangla ? 'অর্ডার' : 'orders'}
								{#if point.revenue && point.revenue > 0}
									• {formatPrice(point.revenue)}
								{/if}
							</div>
							{#if pct > 0}
								<div
									style="height: {pct}%;"
									class="w-full max-w-[32px] bg-gradient-to-t from-[#5B4DFF] to-indigo-400 rounded-t-lg transition-all duration-500 group-hover:from-indigo-600 group-hover:to-[#5B4DFF]"
								></div>
							{:else}
								<div class="w-full max-w-[32px] h-1 bg-slate-200 rounded-full"></div>
							{/if}
							<span class="text-[10px] font-semibold text-slate-500 whitespace-nowrap">{point.date}</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>

	<!-- Real Activity Audit Feed -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
		<div class="px-6 py-4 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-xl bg-slate-100 text-slate-700 flex items-center justify-center">
					<Activity class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{activeTab === 'my'
							? (i18n.isBangla ? 'আমার অ্যাক্টিভিটি লগ' : 'My Activity Feed')
							: (i18n.isBangla ? 'অ্যাডমিন ও অপারেশন অ্যাক্টিভিটি লগ' : 'Admin & Operations Activity Feed')}
					</h2>
					<p class="text-[11px] text-slate-400">
						{i18n.isBangla
							? `মোট ${formatNumber(totalActivities)}টি রিয়েল রেকর্ড পাওয়া গেছে`
							: `${formatNumber(totalActivities)} real records found`}
					</p>
				</div>
			</div>

			<div class="relative w-full sm:w-72">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<Input
					type="text"
					value={searchQuery}
					oninput={(e) => handleSearchInput((e.currentTarget as HTMLInputElement).value)}
					placeholder={i18n.isBangla ? 'অ্যাকশন, বিবরণ বা ইউজার খুঁজুন...' : 'Search action, details, or user...'}
					class="pl-8 h-9 text-xs rounded-xl border-slate-200/80 bg-slate-50/70 focus:bg-white"
				/>
			</div>
		</div>

		<div class="divide-y divide-slate-100">
			{#if loading}
				<div class="py-12 text-center text-xs text-slate-400">
					{i18n.isBangla ? 'অ্যাক্টিভিটি লোড হচ্ছে...' : 'Loading real activity logs...'}
				</div>
			{:else if activities.length === 0}
				<div class="py-14 px-6 text-center">
					<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Activity class="w-6 h-6" />
					</div>
					<h3 class="text-sm font-bold text-slate-700">
						{i18n.isBangla ? 'কোনো অ্যাক্টিভিটি রেকর্ড পাওয়া যায়নি' : 'No Activity Logs Recorded'}
					</h3>
					<p class="text-xs text-slate-400 mt-1 max-w-md mx-auto">
						{i18n.isBangla
							? 'নির্বাচিত সময়ে কোনো অ্যাডমিন অ্যাকশন রেকর্ড হয়নি। অর্ডার আপডেট, কুরিয়ার সিঙ্ক বা সিকিউরিটি পরিবর্তন করলে এখানে রিয়েল-টাইম দেখা যাবে।'
							: 'No admin actions were recorded in the selected date range. Updates to orders, courier syncs, IP blocks, or bot policies will appear here in real time.'}
					</p>
				</div>
			{:else}
				{#each activities as item}
					{@const IconComp = getEntityIcon(item.entity_type)}
					<div class="px-6 py-4 hover:bg-slate-50/60 transition-colors flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
						<div class="flex items-start gap-3.5 min-w-0">
							<div class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 flex items-center justify-center shrink-0 mt-0.5">
								<IconComp class="w-4 h-4" />
							</div>
							<div class="min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="text-xs font-bold text-slate-900">{item.action}</span>
									{#if item.badge}
										<span class="px-2 py-0.5 rounded-full text-[10px] font-bold border {item.badge_color || 'bg-slate-100 text-slate-600 border-slate-200'}">
											{item.badge}
										</span>
									{/if}
								</div>
								<p class="text-xs text-slate-600 mt-1 break-words">{item.details}</p>
								<div class="flex items-center gap-3 mt-1.5 text-[11px] text-slate-400 flex-wrap">
									<span class="font-semibold text-slate-600">{item.user_name}</span>
									<span>•</span>
									<span class="uppercase text-[10px] font-semibold">{item.user_role}</span>
									{#if item.ip_address}
										<span>•</span>
										<span class="font-mono text-[10px]">{item.ip_address}</span>
									{/if}
									<span>•</span>
									<span class="inline-flex items-center gap-1">
										<Clock class="w-3 h-3" />
										{formatTimeAgo(item.created_at)}
									</span>
								</div>
							</div>
						</div>

						<div class="shrink-0 self-end sm:self-center">
							<a href={getEntityHref(item)}>
								<Button variant="outline" size="sm" class="h-8 rounded-xl border-slate-200/80 text-xs text-slate-700 hover:text-[#5B4DFF] hover:border-[#5B4DFF] gap-1.5">
									<Eye class="w-3.5 h-3.5" />
									<span>{i18n.isBangla ? 'বিস্তারিত' : 'View'}</span>
								</Button>
							</a>
						</div>
					</div>
				{/each}
			{/if}
		</div>

		<!-- Quick Navigation Footer -->
		<div class="px-6 py-3.5 bg-slate-50/70 border-t border-slate-100 flex flex-wrap items-center justify-between gap-2 text-xs">
			<span class="text-slate-500 font-medium flex items-center gap-1.5">
				<SlidersHorizontal class="w-3.5 h-3.5 text-slate-400" />
				{i18n.isBangla ? 'দ্রুত নেভিগেশন:' : 'Quick Shortcuts:'}
			</span>
			<div class="flex items-center gap-3 flex-wrap">
				<a href="/admin/orders" class="text-[#5B4DFF] hover:underline font-semibold inline-flex items-center gap-1">
					<span>{i18n.isBangla ? 'অর্ডার পাইপলাইন' : 'Orders Pipeline'}</span>
					<ArrowRight class="w-3 h-3" />
				</a>
				<a href="/admin/catalog/products" class="text-[#5B4DFF] hover:underline font-semibold inline-flex items-center gap-1">
					<span>{i18n.isBangla ? 'পণ্য ক্যাটালগ' : 'Product Catalog'}</span>
					<ArrowRight class="w-3 h-3" />
				</a>
				<a href="/admin/audit-logs" class="text-[#5B4DFF] hover:underline font-semibold inline-flex items-center gap-1">
					<span>{i18n.isBangla ? 'সিস্টেম অডিট লগস' : 'System Audit Logs'}</span>
					<ArrowRight class="w-3 h-3" />
				</a>
			</div>
		</div>
	</div>
</div>
