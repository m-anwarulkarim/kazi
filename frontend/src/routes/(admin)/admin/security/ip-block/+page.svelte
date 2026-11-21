<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldAlert,
		ShieldCheck,
		Lock,
		Unlock,
		RefreshCw,
		AlertTriangle,
		CheckCircle2,
		Zap,
		Search,
		Download,
		Copy,
		Check,
		Activity,
		Terminal,
		Globe,
		SlidersHorizontal,
		Radio,
		Clock,
		UserCheck,
		Sparkles,
		Plus,
		X,
		Phone,
		ChevronLeft,
		ChevronRight,
		Cpu,
		Trash2
	} from 'lucide-svelte';

	interface BlockedIP {
		id: string;
		ip_address: string;
		phone_number?: string;
		block_type?: string;
		reason: string;
		blocked_by_id?: string;
		blocked_by_name?: string;
		created_at: string;
		updated_at: string;
	}

	interface SecurityStats {
		total_blocked_ips: number;
		permanent_blocks: number;
		auto_fraud_blocks: number;
		manual_admin_blocks: number;
		threats_blocked_today: number;
		redis_waf_status: string;
		latest_blocked_ip: string;
		latest_blocked_at?: string;
		total_inspected_hits: number;
	}

	interface IPCheckResult {
		ip_address: string;
		is_blocked: boolean;
		in_redis_cache: boolean;
		visitor_hits_count: number;
		bot_hits_count: number;
		location: string;
		risk_score: number;
		risk_level: 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL';
	}

	// State
	let loading = $state(true);
	let statsLoading = $state(true);
	let submitting = $state(false);
	let blockedList = $state<BlockedIP[]>([]);
	let stats = $state<SecurityStats | null>(null);

	// Tabs & Filter State
	let activeTab = $state<'ALL' | 'PERMANENT' | 'AUTO' | 'MANUAL'>('ALL');
	let searchQuery = $state('');
	let pageSize = $state(10);
	let currentPage = $state(1);
	let copiedIP = $state<string | null>(null);

	// In-Page Expandable Block Form (100% No-Popup)
	let showAddDrawer = $state(false);
	let ipAddress = $state('');
	let phoneNumber = $state('');
	let blockType = $state('Permanent');
	let reason = $state('');

	// Diagnostic Tool State (Expandable inline)
	let showDiagnostics = $state(false);
	let checkInputIP = $state('');
	let checkingIP = $state(false);
	let checkResult = $state<IPCheckResult | null>(null);

	const quickReasons = [
		'ভুয়া অর্ডার বা অতিরিক্ত ট্রাফিক স্প্যাম',
		'বট স্ক্র্যাপিং ও ডেটা চুরি',
		'DDoS / High Request Rate',
		'ব্রুট ফোর্স ও ক্রেডেনশিয়াল অ্যাবিউজ',
		'পেমেন্ট ফ্রড ও ফেক কাস্টমার ফোন'
	];

	function isValidIP(ip: string): boolean {
		const ipv4 = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/;
		const ipv6 = /^(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))$/;
		return ipv4.test(ip) || ipv6.test(ip);
	}

	async function loadBlockedIPs() {
		try {
			loading = true;
			const res = await api.get<BlockedIP[]>('/admin/security/blocked-ips');
			if (res.success && res.data) {
				blockedList = res.data;
			}
		} catch {
			toast.error('ব্লকলিস্ট লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function loadSecurityStats() {
		try {
			statsLoading = true;
			const res = await api.get<SecurityStats>('/admin/security/stats');
			if (res.success && res.data) {
				stats = res.data;
			}
		} catch {
			// fallback silently
		} finally {
			statsLoading = false;
		}
	}

	async function refreshAll() {
		await Promise.all([loadBlockedIPs(), loadSecurityStats()]);
		toast.success('ব্লকলিস্ট ও সিকিউরিটি ডাটা রিফ্রেশ সম্পন্ন');
	}

	async function handleBlockIP(e: Event) {
		e.preventDefault();
		const cleanIP = ipAddress.trim();
		const cleanReason = reason.trim();
		const cleanPhone = phoneNumber.trim();

		if (!cleanIP || !cleanReason) {
			toast.error('আইপি এড্রেস এবং কারণ উভয়ই আবশ্যক');
			return;
		}

		if (!isValidIP(cleanIP)) {
			toast.error('অনুগ্রহ করে সঠিক IPv4 বা IPv6 অ্যাড্রেস প্রদান করুন');
			return;
		}

		try {
			submitting = true;
			const res = await api.post('/admin/security/blocked-ips', {
				ip_address: cleanIP,
				phone_number: cleanPhone,
				block_type: blockType,
				reason: cleanReason
			});
			if (res.success) {
				toast.success(`আইপি ${cleanIP} সফলভাবে ব্লকলিস্টে যুক্ত হয়েছে!`);
				ipAddress = '';
				phoneNumber = '';
				reason = '';
				showAddDrawer = false;
				await Promise.all([loadBlockedIPs(), loadSecurityStats()]);
			} else {
				toast.error(res.error || 'আইপি ব্লক করতে সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			submitting = false;
		}
	}

	async function handleUnblock(id: string, ip: string) {
		try {
			const res = await api.delete(`/admin/security/blocked-ips/${id}`);
			if (res.success) {
				toast.success(`আইপি ${ip} আনব্লক করা হয়েছে!`);
				blockedList = blockedList.filter((item) => item.id !== id);
				await loadSecurityStats();
			} else {
				toast.error(res.error || 'আনব্লক করতে সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		}
	}

	async function runCheckIP() {
		const cleanIP = checkInputIP.trim();
		if (!cleanIP) {
			toast.error('যাচাই করার জন্য আইপি দিন');
			return;
		}
		if (!isValidIP(cleanIP)) {
			toast.error('সঠিক IPv4 বা IPv6 ফরম্যাট প্রদান করুন');
			return;
		}
		try {
			checkingIP = true;
			checkResult = null;
			const res = await api.get<IPCheckResult>(
				`/admin/security/check-ip?ip=${encodeURIComponent(cleanIP)}`
			);
			if (res.success && res.data) {
				checkResult = res.data;
			} else {
				toast.error(res.error || 'আইপি স্ট্যাটাস যাচাই ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			checkingIP = false;
		}
	}

	function copyIP(ip: string) {
		navigator.clipboard.writeText(ip);
		copiedIP = ip;
		toast.success(`আইপি ${ip} ক্লিপবোর্ডে কপি হয়েছে`);
		setTimeout(() => {
			if (copiedIP === ip) copiedIP = null;
		}, 2000);
	}

	function exportToCSV() {
		if (blockedList.length === 0) {
			toast.error('ডাউনলোড করার জন্য কোনো আইপি ডাটা নেই');
			return;
		}
		const headers = ['SL,IP Address,Phone Number,Block Type,Reason,Blocked By,Date Added'];
		const rows = blockedList.map(
			(item, idx) =>
				`"${idx + 1}","${item.ip_address}","${item.phone_number || ''}","${item.block_type || 'Permanent'}","${item.reason.replace(/"/g, '""')}","${item.blocked_by_name || 'Admin'}","${item.created_at}"`
		);
		const csvContent = 'data:text/csv;charset=utf-8,' + [headers, ...rows].join('\n');
		const encodedUri = encodeURI(csvContent);
		const link = document.createElement('a');
		link.setAttribute('href', encodedUri);
		link.setAttribute(
			'download',
			`kazi_ip_phone_blacklist_${new Date().toISOString().slice(0, 10)}.csv`
		);
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		toast.success('ব্লকলিস্ট CSV সফলভাবে ডাউনলোড হয়েছে');
	}

	// Filter and Tab matching
	let filteredList = $derived(
		blockedList.filter((item) => {
			// Tab filtering
			if (activeTab === 'PERMANENT') {
				const bt = (item.block_type || '').toLowerCase();
				if (bt.includes('auto') || bt.includes('manual')) return false;
			} else if (activeTab === 'AUTO') {
				const bt = (item.block_type || '').toLowerCase();
				if (!bt.includes('auto')) return false;
			} else if (activeTab === 'MANUAL') {
				const bt = (item.block_type || '').toLowerCase();
				if (!bt.includes('manual')) return false;
			}

			// Search query
			const q = searchQuery.toLowerCase().trim();
			if (!q) return true;
			return (
				item.ip_address.toLowerCase().includes(q) ||
				(item.phone_number && item.phone_number.toLowerCase().includes(q)) ||
				item.reason.toLowerCase().includes(q) ||
				(item.block_type && item.block_type.toLowerCase().includes(q))
			);
		})
	);

	let totalPages = $derived(Math.max(1, Math.ceil(filteredList.length / pageSize)));
	let paginatedList = $derived(
		filteredList.slice((currentPage - 1) * pageSize, currentPage * pageSize)
	);

	function getBlockBadge(type?: string) {
		const t = (type || 'Permanent').toLowerCase();
		if (t.includes('auto')) {
			return { label: 'Auto Fraud', color: 'bg-amber-50 text-amber-700 border-amber-200' };
		}
		if (t.includes('manual')) {
			return { label: 'Manual Admin', color: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
		}
		return { label: 'Permanent', color: 'bg-rose-50 text-rose-700 border-rose-200' };
	}

	onMount(() => {
		loadBlockedIPs();
		loadSecurityStats();
	});
</script>

<svelte:head>
	<title>IP & Phone Blacklist | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-4 max-w-7xl mx-auto">
	<!-- Action Banner Card (Exact match to seedbd design) -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-5 space-y-3">
		<!-- Top Breadcrumbs inside Card -->
		<div class="text-[11px] font-medium text-slate-400 flex items-center gap-1.5">
			<span>Admin Panel</span>
			<span>/</span>
			<span>Security Sentinel</span>
			<span>/</span>
			<span class="text-slate-600 font-semibold">IP & Phone Blacklist</span>
		</div>

		<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pt-1">
			<div class="flex items-center gap-3.5">
				<div class="w-11 h-11 rounded-2xl bg-rose-50 border border-rose-100 flex items-center justify-center text-rose-500 shadow-xs shrink-0">
					<ShieldAlert class="w-5 h-5" />
				</div>
				<div>
					<div class="flex items-center gap-2.5 flex-wrap">
						<h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">IP & Phone Blacklist</h1>
						<span class="px-2.5 py-0.5 rounded-full text-xs font-semibold bg-rose-50 text-rose-600 border border-rose-200/70">
							{stats?.total_blocked_ips ?? blockedList.length} Active Blocks
						</span>
					</div>
					<p class="text-xs text-slate-500 mt-1">
						সন্দেহজনক বট, ফ্রড অর্ডার ও অবাঞ্ছিত ফোন নম্বর ব্লক এবং সেন্টিনেল ট্র্যাকিং
					</p>
				</div>
			</div>

			<div class="flex items-center gap-2.5 flex-wrap">
				<!-- Export CSV -->
				<Button
					variant="outline"
					class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 text-xs font-medium px-3.5 h-10 flex items-center gap-2 shadow-xs"
					onclick={exportToCSV}
					disabled={blockedList.length === 0}
				>
					<Download class="w-4 h-4 text-slate-500" />
					<span>Export CSV</span>
				</Button>

				<!-- Refresh -->
				<Button
					variant="outline"
					class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 text-xs font-medium px-3.5 h-10 flex items-center gap-2 shadow-xs"
					onclick={refreshAll}
					disabled={loading || statsLoading}
				>
					<RefreshCw class="w-4 h-4 text-slate-500 {loading || statsLoading ? 'animate-spin text-[#5B4DFF]' : ''}" />
					<span>Refresh</span>
				</Button>

				<!-- Block New IP/Phone (Primary CTA) -->
				<Button
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-semibold px-4 h-10 rounded-xl flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25"
					onclick={() => (showAddDrawer = !showAddDrawer)}
				>
					{#if showAddDrawer}
						<X class="w-4 h-4" />
						<span>Close Form</span>
					{:else}
						<Plus class="w-4 h-4" />
						<span>+ Block New IP / Phone</span>
					{/if}
				</Button>
			</div>
		</div>
	</div>

	<!-- 4 Stat Cards in 4-Column Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- 1. Total Blacklisted -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">Total Blacklisted</span>
					<ShieldCheck class="w-4 h-4 text-slate-400" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-slate-900">{stats?.total_blocked_ips ?? blockedList.length}</span>
					<span class="text-[11px] font-medium text-slate-400">Live DT</span>
				</div>
			</CardContent>
		</Card>

		<!-- 2. Permanent Blocks -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">Permanent Blocks</span>
					<Lock class="w-4 h-4 text-rose-500" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-rose-600">{stats?.permanent_blocks ?? 0}</span>
					<span class="text-[11px] font-semibold text-rose-500">Strict</span>
				</div>
			</CardContent>
		</Card>

		<!-- 3. Auto Fraud Blocks -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">Auto Fraud Blocks</span>
					<Cpu class="w-4 h-4 text-amber-500" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-amber-500">{stats?.auto_fraud_blocks ?? 0}</span>
					<span class="text-[11px] font-semibold text-amber-500">Automated</span>
				</div>
			</CardContent>
		</Card>

		<!-- 4. Manual Admin Blocks -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">Manual Admin Blocks</span>
					<UserCheck class="w-4 h-4 text-[#5B4DFF]" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-[#5B4DFF]">{stats?.manual_admin_blocks ?? 0}</span>
					<span class="text-[11px] font-semibold text-[#5B4DFF]">Staff Added</span>
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- In-Page Expandable New Block Form (100% No-Popup) -->
	{#if showAddDrawer}
		<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white overflow-hidden transition-all">
			<CardHeader class="p-5 border-b border-slate-100 bg-slate-50/50 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Lock class="w-4 h-4 text-[#5B4DFF]" />
						<span>নতুন আইপি বা ফোন নম্বর ব্লকলিস্টে যুক্ত করুন</span>
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">
						যুক্ত করা মাত্রই Redis ইন-মেমোরি WAF ও PostgreSQL ডাটাবেজে সক্রিয় হবে
					</p>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="h-8 w-8 rounded-xl text-slate-400 hover:text-slate-600 hover:bg-slate-100"
					onclick={() => (showAddDrawer = false)}
				>
					<X class="w-4 h-4" />
				</Button>
			</CardHeader>
			<CardContent class="p-5">
				<form onsubmit={handleBlockIP} class="space-y-4">
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<!-- IP Address -->
						<div>
							<label for="block-ip" class="text-xs font-bold text-slate-700 block mb-1.5">
								আইপি এড্রেস (IP Address) *
							</label>
							<Input
								id="block-ip"
								bind:value={ipAddress}
								placeholder="e.g. 198.51.100.99"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<!-- Phone Number -->
						<div>
							<label for="block-phone" class="text-xs font-bold text-slate-700 block mb-1.5">
								ফোন নম্বর (ঐচ্ছিক / Phone Number)
							</label>
							<Input
								id="block-phone"
								bind:value={phoneNumber}
								placeholder="e.g. +8801712345678"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<!-- Block Type -->
						<div>
							<label for="block-type-select" class="text-xs font-bold text-slate-700 block mb-1.5">
								ব্লক ধরন (Block Type) *
							</label>
							<select
								id="block-type-select"
								bind:value={blockType}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="Permanent">Permanent (স্থায়ী প্রতিরোধ)</option>
								<option value="Auto Fraud">Auto Fraud (স্বয়ংক্রিয় ফ্রড)</option>
								<option value="Manual Admin">Manual Admin (স্টাফ ব্লকলিস্ট)</option>
							</select>
						</div>
					</div>

					<!-- Reason -->
					<div>
						<label for="block-reason" class="text-xs font-bold text-slate-700 block mb-1.5">
							ব্লক করার কারণ ও নোট (Reason & Notes) *
						</label>
						<Input
							id="block-reason"
							bind:value={reason}
							placeholder="e.g. ভুয়া অর্ডার বা অতিরিক্ত ট্রাফিক স্প্যাম"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							required
						/>
					</div>

					<!-- Quick Reason Chips -->
					<div>
						<div class="text-[11px] font-medium text-slate-500 mb-1.5">দ্রুত নির্বাচন করুন:</div>
						<div class="flex flex-wrap gap-1.5">
							{#each quickReasons as qr}
								<button
									type="button"
									class="text-[11px] px-2.5 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 transition-colors text-left"
									onclick={() => (reason = qr)}
								>
									{qr}
								</button>
							{/each}
						</div>
					</div>

					<div class="flex items-center justify-end gap-2.5 pt-2 border-t border-slate-100">
						<Button
							type="button"
							variant="outline"
							class="rounded-xl border-slate-200 text-slate-600 text-xs h-10 px-4"
							onclick={() => (showAddDrawer = false)}
						>
							বাতিল
						</Button>
						<Button
							type="submit"
							class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-5 text-xs font-semibold shadow-xs flex items-center gap-2"
							disabled={submitting}
						>
							<Lock class="w-4 h-4" />
							<span>{submitting ? 'সংরক্ষণ করা হচ্ছে...' : 'আইপি ব্লকলিস্টে যুক্ত করুন'}</span>
						</Button>
					</div>
				</form>
			</CardContent>
		</Card>
	{/if}

	<!-- Expandable IP Diagnostic Checker (100% No-Popup) -->
	{#if showDiagnostics}
		<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white overflow-hidden transition-all">
			<CardHeader class="p-5 border-b border-slate-100 bg-slate-50/50 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Terminal class="w-4 h-4 text-indigo-600" />
						<span>লাইভ আইপি সিকিউরিটি ও রিস্ক ডায়াগনস্টিকস (WAF Realtime Checker)</span>
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">যেকোনো আইপির ব্লকিং স্ট্যাটাস, Redis ক্যাশ ও রিস্ক স্কোর তাৎক্ষণিক যাচাই</p>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="h-8 w-8 rounded-xl text-slate-400 hover:text-slate-600"
					onclick={() => (showDiagnostics = false)}
				>
					<X class="w-4 h-4" />
				</Button>
			</CardHeader>
			<CardContent class="p-5">
				<div class="flex flex-col sm:flex-row items-center gap-3">
					<div class="relative flex-1 w-full">
						<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<Input
							bind:value={checkInputIP}
							placeholder="যাচাই করতে আইপি লিখুন (যেমন: 103.145.11.23, 198.51.100.99, 1.1.1.1)..."
							class="pl-10 h-10 bg-slate-50 border-slate-200/80 rounded-xl font-mono text-xs focus-visible:ring-[#5B4DFF]"
							onkeydown={(e) => e.key === 'Enter' && runCheckIP()}
						/>
					</div>
					<Button
						class="w-full sm:w-auto bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-5 text-xs font-semibold flex items-center gap-2"
						onclick={runCheckIP}
						disabled={checkingIP}
					>
						<ShieldCheck class="w-4 h-4 {checkingIP ? 'animate-spin' : ''}" />
						<span>{checkingIP ? 'যাচাই হচ্ছে...' : 'আইপি যাচাই করুন'}</span>
					</Button>
				</div>

				{#if checkResult}
					<div class="mt-4 p-4 rounded-xl border border-slate-200/90 bg-slate-50/70">
						<div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
							<div class="space-y-1.5">
								<div class="flex items-center gap-2.5">
									<span class="font-mono text-sm font-bold text-slate-900">{checkResult.ip_address}</span>
									{#if checkResult.is_blocked}
										<Badge class="bg-rose-100 text-rose-700 border-rose-200 text-xs font-bold px-2 py-0.5">
											নিষিদ্ধ (BLOCKED 403)
										</Badge>
									{:else}
										<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 text-xs font-bold px-2 py-0.5">
											অনুমোদিত (ALLOWED 200)
										</Badge>
									{/if}

									{#if checkResult.in_redis_cache}
										<Badge variant="outline" class="border-emerald-200 text-emerald-700 bg-emerald-50 text-[11px]">
											Redis Fast-Path এ ক্যাশড
										</Badge>
									{/if}
								</div>

								<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-600">
									<span>লোকেশন: <strong class="text-slate-800">{checkResult.location}</strong></span>
									<span>ভিজিটর লগ: <strong class="text-slate-800">{checkResult.visitor_hits_count} টি</strong></span>
									<span>বট লগ: <strong class="text-slate-800">{checkResult.bot_hits_count} টি</strong></span>
								</div>
							</div>

							<div class="flex items-center gap-3">
								<div class="text-right">
									<div class="text-[11px] text-slate-400 font-medium">রিস্ক স্কোর</div>
									<div class="text-sm font-bold flex items-center justify-end gap-1.5 {checkResult.risk_level === 'CRITICAL' || checkResult.risk_level === 'HIGH' ? 'text-rose-600' : 'text-emerald-600'}">
										<span>{checkResult.risk_score}/100</span>
										<span class="text-[10px] px-1.5 py-0.5 rounded-md font-bold {checkResult.risk_level === 'CRITICAL' ? 'bg-rose-100 text-rose-700' : 'bg-emerald-100 text-emerald-700'}">
											{checkResult.risk_level}
										</span>
									</div>
								</div>

								{#if !checkResult.is_blocked}
									<Button
										size="sm"
										class="bg-rose-600 hover:bg-rose-700 text-white rounded-xl text-xs h-9 px-3 font-semibold"
										onclick={() => {
											ipAddress = checkResult!.ip_address;
											reason = 'ডায়াগনস্টিক রিস্ক স্কোর অনুযায়ী ব্লক';
											showAddDrawer = true;
										}}
									>
										<Lock class="w-3.5 h-3.5 mr-1" />
										<span>ব্লক করুন</span>
									</Button>
								{/if}
							</div>
						</div>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}

	<!-- Filter Tabs & Search Bar (Exact layout from user screenshot) -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-2.5 sm:p-3 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
		<!-- Tab Pills -->
		<div class="flex items-center gap-1 overflow-x-auto pb-1 sm:pb-0">
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'ALL' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => {
					activeTab = 'ALL';
					currentPage = 1;
				}}
			>
				All Blocks ({stats?.total_blocked_ips ?? blockedList.length})
			</button>
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'PERMANENT' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => {
					activeTab = 'PERMANENT';
					currentPage = 1;
				}}
			>
				Permanent ({stats?.permanent_blocks ?? 0})
			</button>
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'AUTO' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => {
					activeTab = 'AUTO';
					currentPage = 1;
				}}
			>
				Auto-Blocked ({stats?.auto_fraud_blocks ?? 0})
			</button>
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'MANUAL' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => {
					activeTab = 'MANUAL';
					currentPage = 1;
				}}
			>
				Manual ({stats?.manual_admin_blocks ?? 0})
			</button>
		</div>

		<!-- Search & Page Size Select -->
		<div class="flex items-center gap-2.5">
			<div class="relative flex-1 sm:w-64">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<Input
					bind:value={searchQuery}
					placeholder="Search IP, phone or reason..."
					class="pl-9 h-9 bg-slate-50/70 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
				/>
			</div>

			<select
				bind:value={pageSize}
				class="h-9 px-2.5 rounded-xl bg-slate-50/70 border border-slate-200/80 text-xs font-medium text-slate-700 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
			>
				<option value={10}>10 / page</option>
				<option value={25}>25 / page</option>
				<option value={50}>50 / page</option>
			</select>
		</div>
	</div>

	<!-- Active Blacklist Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden flex flex-col">
		<!-- Header with Counter and Pagination -->
		<div class="p-4 sm:p-5 border-b border-slate-100 flex items-center justify-between gap-4">
			<div class="flex items-center gap-2">
				<span class="text-sm font-bold text-slate-900">Active Blacklist</span>
				<span class="text-xs text-slate-400">
					{#if filteredList.length > 0}
						Showing {(currentPage - 1) * pageSize + 1} - {Math.min(currentPage * pageSize, filteredList.length)} of {filteredList.length}
					{:else}
						Showing 0 of 0
					{/if}
				</span>
			</div>

			<!-- Pagination Controls -->
			<div class="flex items-center gap-1.5 text-xs text-slate-500">
				<button
					class="h-7 w-7 rounded-lg border border-slate-200 flex items-center justify-center hover:bg-slate-50 disabled:opacity-40 disabled:pointer-events-none"
					onclick={() => (currentPage = Math.max(1, currentPage - 1))}
					disabled={currentPage <= 1}
					title="Previous Page"
				>
					<ChevronLeft class="w-3.5 h-3.5" />
				</button>
				<span class="px-2 font-medium">{currentPage} of {totalPages}</span>
				<button
					class="h-7 w-7 rounded-lg border border-slate-200 flex items-center justify-center hover:bg-slate-50 disabled:opacity-40 disabled:pointer-events-none"
					onclick={() => (currentPage = Math.min(totalPages, currentPage + 1))}
					disabled={currentPage >= totalPages}
					title="Next Page"
				>
					<ChevronRight class="w-3.5 h-3.5" />
				</button>
			</div>
		</div>

		<!-- Table -->
		<div class="overflow-x-auto flex-1">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="w-10 text-center">
							<input type="checkbox" class="rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
						</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs w-12">SL</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">IP Address</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">Phone Number</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">Block Type</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">Reason & Notes</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">Duration</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">Date Added</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">Actions</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={9} class="text-center py-16 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>ব্লকলিস্ট লোড হচ্ছে...</span>
							</Table.Cell>
						</Table.Row>
					{:else if paginatedList.length > 0}
						{#each paginatedList as item, index}
							{@const badge = getBlockBadge(item.block_type)}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<!-- Checkbox -->
								<Table.Cell class="text-center">
									<input type="checkbox" class="rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]" />
								</Table.Cell>

								<!-- SL -->
								<Table.Cell class="font-mono text-xs text-slate-400">
									{String((currentPage - 1) * pageSize + index + 1).padStart(2, '0')}
								</Table.Cell>

								<!-- IP Address with copy -->
								<Table.Cell class="font-mono text-xs font-bold text-slate-900">
									<div class="flex items-center gap-1.5">
										<span>{item.ip_address}</span>
										<button
											class="text-slate-400 hover:text-slate-700 p-1 rounded-md transition-colors"
											onclick={() => copyIP(item.ip_address)}
											title="ক্লিপবোর্ডে কপি করুন"
										>
											{#if copiedIP === item.ip_address}
												<Check class="w-3.5 h-3.5 text-emerald-600" />
											{:else}
												<Copy class="w-3.5 h-3.5" />
											{/if}
										</button>
									</div>
								</Table.Cell>

								<!-- Phone Number -->
								<Table.Cell class="font-mono text-xs text-slate-600">
									{#if item.phone_number}
										<div class="flex items-center gap-1 text-slate-800 font-semibold">
											<Phone class="w-3 h-3 text-slate-400" />
											<span>{item.phone_number}</span>
										</div>
									{:else}
										<span class="text-slate-300">—</span>
									{/if}
								</Table.Cell>

								<!-- Block Type -->
								<Table.Cell class="text-xs">
									<span class="px-2 py-0.5 rounded-md border text-[11px] font-semibold {badge.color}">
										{badge.label}
									</span>
								</Table.Cell>

								<!-- Reason & Notes -->
								<Table.Cell class="text-xs text-slate-700 max-w-xs truncate" title={item.reason}>
									{item.reason}
								</Table.Cell>

								<!-- Duration -->
								<Table.Cell class="text-xs text-slate-500 font-medium">
									Permanent
								</Table.Cell>

								<!-- Date Added -->
								<Table.Cell class="text-xs text-slate-400 whitespace-nowrap">
									{new Date(item.created_at).toLocaleString('en-US', {
										month: 'short',
										day: 'numeric',
										year: 'numeric'
									})}
								</Table.Cell>

								<!-- Actions (100% No-Popup) -->
								<Table.Cell class="text-right whitespace-nowrap">
									<Button
										variant="outline"
										size="sm"
										class="rounded-xl border-slate-200 hover:border-emerald-500 text-slate-700 hover:text-emerald-600 text-xs h-8 px-2.5 transition-colors"
										onclick={() => handleUnblock(item.id, item.ip_address)}
										title="আইপি আনব্লক করুন"
									>
										<Unlock class="w-3.5 h-3.5 mr-1" />
										<span>আনব্লক</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<!-- Empty State matching user screenshot -->
						<Table.Row>
							<Table.Cell colspan={9} class="py-16 text-center">
								<div class="max-w-sm mx-auto space-y-3">
									<div class="w-12 h-12 rounded-full bg-emerald-50 border border-emerald-100 flex items-center justify-center text-emerald-500 mx-auto shadow-2xs">
										<ShieldCheck class="w-6 h-6" />
									</div>
									<div>
										<h4 class="text-sm font-bold text-slate-800">কোনো ব্লক করা আইপি বা ফোন নম্বর নেই</h4>
										<p class="text-xs text-slate-400 mt-1">
											আপনার স্টোরগুলো সুরক্ষিত। কোনো ফ্রড বা ক্ষতিকর ট্রাফিক শনাক্ত হলে তা এখানে যুক্ত হবে।
										</p>
									</div>
									<Button
										class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-9 px-4 text-xs font-semibold mt-2"
										onclick={() => (showAddDrawer = true)}
									>
										<Plus class="w-3.5 h-3.5 mr-1" />
										<span>+ নতুন আইপি/ফোন ব্লক করুন</span>
									</Button>
								</div>
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
