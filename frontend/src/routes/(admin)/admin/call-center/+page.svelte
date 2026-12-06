<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore, type CallSession } from '$lib/stores/call.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import CallGovernancePanel from './CallGovernancePanel.svelte';
	import {
		Headphones,
		Phone,
		PhoneIncoming,
		PhoneOff,
		PhoneMissed,
		Mic,
		MicOff,
		Pause,
		Play,
		Clock,
		RefreshCw,
		Sparkles,
		User,
		Users,
		UserPlus,
		ArrowRightLeft,
		Store,
		Bike,
		ExternalLink,
		Volume2,
		AlertTriangle,
		Check,
		Star,
		FileText,
		Settings,
		Ban,
		ShieldAlert
	} from 'lucide-svelte';

	interface SLAAlert {
		order_id: string;
		order_number: string;
		status: string;
		alert_kind: 'store_unaccepted' | 'rider_unassigned' | string;
		wait_minutes: number;
		total_amount: number;
		merchant_id?: string | null;
		merchant_name: string;
		merchant_phone: string;
		customer_id?: string | null;
		customer_name: string;
		created_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let mainTab = $state<'console' | 'governance'>('console');
	let loading = $state(true);
	let kpi = $state({
		active_calls: 0,
		ringing_calls: 0,
		total_today: 0,
		avg_duration_sec: 0,
		recorded_calls: 0
	});
	let logs = $state<CallSession[]>([]);
	let missedQueue = $state<CallSession[]>([]);
	let slaAlerts = $state<SLAAlert[]>([]);
	let openRecordingId = $state<string | null>(null);

	// Inline QA Notes Editor state
	let editingNoteId = $state<string | null>(null);
	let noteTag = $state('');
	let noteText = $state('');
	let savingNote = $state(false);

	const QA_TAGS = ['Late Delivery', 'Refund', 'Missing Item', 'Rider Issue', 'Store Delay', 'Resolved'];

	// Outbound & 3-Way Conference Directory
	let dirTab = $state<'merchants' | 'riders' | 'customers'>('merchants');
	let dirQuery = $state('');
	let dirMerchants = $state<
		Array<{
			id: string;
			business_name: string;
			phone: string;
			accepts_web_calls: boolean;
			call_receive_mode?: string;
			can_receive_preorder_calls?: boolean;
			can_call_customers?: boolean;
			can_call_riders?: boolean;
		}>
	>([]);
	let dirRiders = $state<
		Array<{
			driver_id: string;
			user_id: string;
			name: string;
			phone: string;
			vehicle_type: string;
			is_online: boolean;
			is_call_blocked?: boolean;
		}>
	>([]);
	let dirCustomers = $state<
		Array<{ id: string; name: string; phone: string; email: string; is_call_blocked?: boolean }>
	>([]);

	let activeAgentOrCallerCall = $derived(
		(callStore.roleMode === 'agent' || callStore.roleMode === 'caller') &&
			callStore.activeCall &&
			callStore.callState === 'connected'
			? callStore.activeCall
			: null
	);

	async function loadDirectory(q = '') {
		try {
			const res = await api.get<{
				merchants: typeof dirMerchants;
				riders: typeof dirRiders;
				customers: typeof dirCustomers;
			}>(`/calls/directory${q ? `?q=${encodeURIComponent(q)}` : ''}`);
			if (res.success && res.data) {
				dirMerchants = Array.isArray(res.data.merchants) ? res.data.merchants : [];
				dirRiders = Array.isArray(res.data.riders) ? res.data.riders : [];
				dirCustomers = Array.isArray(res.data.customers) ? res.data.customers : [];
			}
		} catch {
			// ignore
		}
	}

	function callMerchant(m: { id: string; business_name: string }, orderId?: string, orderRef?: string) {
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Admin',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'merchant',
			target_merchant_id: m.id,
			target_name: m.business_name,
			order_id: orderId,
			order_ref: orderRef,
			topic: orderRef ? `SLA Order #${orderRef} → ${m.business_name}` : `Admin Outbound Call → ${m.business_name}`
		});
	}

	function callRider(r: { driver_id: string; name: string }) {
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Admin',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'rider',
			target_driver_id: r.driver_id,
			target_name: r.name,
			topic: `Admin Dispatch Call → ${r.name}`
		});
	}

	function callCustomer(c: { id: string; name: string }, orderId?: string, orderRef?: string) {
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Admin',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'customer',
			target_user_id: c.id,
			target_name: c.name,
			order_id: orderId,
			order_ref: orderRef,
			topic: orderRef ? `Order #${orderRef} Callback → ${c.name}` : `Admin Support Call → ${c.name}`
		});
	}

	async function resolveMissed(id: string) {
		try {
			const res = await api.post(`/calls/${id}/resolve-missed`, {});
			if (res.success) {
				missedQueue = missedQueue.filter((m) => m.id !== id);
				toast.success(isBn ? 'মিসড কল রিজলভ মার্ক করা হয়েছে' : 'Marked callback resolved');
			}
		} catch {
			// ignore
		}
	}

	function openNoteEditor(log: CallSession) {
		editingNoteId = log.id;
		noteTag = log.qa_tag || '';
		noteText = log.qa_notes || '';
	}

	async function saveNote(callId: string) {
		if (savingNote) return;
		savingNote = true;
		try {
			const res = await api.put(`/calls/${callId}/notes`, {
				qa_tag: noteTag,
				qa_notes: noteText
			});
			if (res.success) {
				logs = logs.map((l) => (l.id === callId ? { ...l, qa_tag: noteTag, qa_notes: noteText } : l));
				editingNoteId = null;
				toast.success(isBn ? 'কল নোট সেভ হয়েছে' : 'Call note saved');
			}
		} finally {
			savingNote = false;
		}
	}

	function resolveAudioUrl(url?: string): string {
		if (!url) return '';
		return url;
	}

	async function updateMerchantPerm(
		merchantId: string,
		patch: Record<string, string | boolean>
	) {
		try {
			const res = await api.put(`/calls/merchants/${merchantId}/permissions`, patch);
			if (res.success) {
				dirMerchants = dirMerchants.map((m) => (m.id === merchantId ? { ...m, ...patch } : m));
				toast.success(isBn ? 'স্টোর কল পারমিশন আপডেট হয়েছে' : 'Store call permission updated');
			}
		} catch {
			toast.error('Failed to update permission');
		}
	}

	async function toggleUserBlock(userId: string, nextBlocked: boolean) {
		try {
			const res = await api.post(`/calls/users/${userId}/block`, { blocked: nextBlocked });
			if (res.success) {
				dirRiders = dirRiders.map((r) => (r.user_id === userId ? { ...r, is_call_blocked: nextBlocked } : r));
				dirCustomers = dirCustomers.map((c) => (c.id === userId ? { ...c, is_call_blocked: nextBlocked } : c));
				toast.success(
					nextBlocked
						? isBn
							? 'ইউজারের কল করার সুবিধা ব্লক করা হয়েছে'
							: 'User blocked from calling'
						: isBn
							? 'ইউজার আনব্লক করা হয়েছে'
							: 'User unblocked'
				);
			}
		} catch {
			toast.error('Failed to update block status');
		}
	}

	async function forceEndPlatformCall(callId: string) {
		try {
			await api.post(`/calls/${callId}/force-end`, {});
			toast.info(isBn ? 'কলটি অ্যাডমিন থেকে শেষ করা হয়েছে' : 'Call force-ended');
			void loadAllTelemetry();
		} catch {
			// ignore
		}
	}

	async function loadAllTelemetry() {
		loading = true;
		try {
			const [logsRes, missedRes, slaRes] = await Promise.all([
				api.get<{ kpi: typeof kpi; logs: CallSession[] }>('/calls/logs'),
				api.get<CallSession[]>('/calls/missed-queue'),
				api.get<SLAAlert[]>('/calls/sla-alerts')
			]);
			if (logsRes.success && logsRes.data) {
				kpi = { ...kpi, ...(logsRes.data.kpi || {}) };
				logs = Array.isArray(logsRes.data.logs) ? logsRes.data.logs : [];
			}
			if (missedRes.success && Array.isArray(missedRes.data)) {
				missedQueue = missedRes.data;
			}
			if (slaRes.success && Array.isArray(slaRes.data)) {
				slaAlerts = slaRes.data;
			}
		} catch {
			// ignore
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadAllTelemetry();
		loadDirectory();
		const iv = setInterval(loadAllTelemetry, 8000);
		return () => clearInterval(iv);
	});
</script>

<svelte:head>
	<title>{isBn ? 'লাইভ কল সেন্টার' : 'Live Call Center'} | KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto p-4 sm:p-6 space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<Headphones class="w-6 h-6 text-[#00EB79]" />
				{isBn ? 'লাইভ কল সেন্টার (LiveKit Enterprise)' : 'Live Call Center (LiveKit Enterprise)'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-0.5">
				{isBn
					? 'লাইভ কল, ৩-ওয়ে কনফারেন্স, কল হোল্ড মিউজিক, মিসড-কল কলব্যাক কিউ, SLA ডিলে রাডার ও অটো রেকর্ডিং।'
					: 'Live calls, 3-way conference, hold music, missed-call callback queue, SLA delay radar & recordings.'}
			</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<div class="flex items-center rounded-xl bg-muted p-1">
				<button
					type="button"
					onclick={() => (mainTab = 'console')}
					class="px-3 py-1.5 rounded-lg text-xs font-black cursor-pointer transition-colors flex items-center gap-1.5 {mainTab === 'console'
						? 'bg-background text-foreground shadow-xs'
						: 'text-muted-foreground'}"
				>
					<Phone class="w-3.5 h-3.5" />
					{isBn ? 'লাইভ কনসোল' : 'Live Console'}
				</button>
				<button
					type="button"
					onclick={() => (mainTab = 'governance')}
					class="px-3 py-1.5 rounded-lg text-xs font-black cursor-pointer transition-colors flex items-center gap-1 {mainTab === 'governance'
						? 'bg-[#00EB79] text-[#04110D] shadow-xs'
						: 'text-muted-foreground'}"
				>
					<Settings class="w-3.5 h-3.5" />
					{isBn ? 'কল পারমিশন ও পলিসি' : 'Call Governance'}
				</button>
			</div>
			<Button variant="outline" size="sm" onclick={loadAllTelemetry} class="rounded-xl text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	{#if mainTab === 'governance'}
		<CallGovernancePanel />
	{:else}

	<!-- KPI Strip -->
	<div class="grid grid-cols-2 lg:grid-cols-6 gap-3 sm:gap-4">
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'চলমান কল' : 'Active Calls'}</p>
				<p class="text-2xl font-black text-emerald-500 mt-1">{kpi.active_calls}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'রিং হচ্ছে (কিউ)' : 'Waiting Queue'}</p>
				<p class="text-2xl font-black text-amber-500 mt-1">{callStore.incomingCalls.length}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'কলব্যাক বাকি' : 'Missed Queue'}</p>
				<p class="text-2xl font-black {missedQueue.length > 0 ? 'text-rose-500' : 'text-foreground'} mt-1">
					{missedQueue.length}
				</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'SLA অর্ডার অ্যালার্ট' : 'SLA Alerts'}</p>
				<p class="text-2xl font-black {slaAlerts.length > 0 ? 'text-orange-500' : 'text-foreground'} mt-1">
					{slaAlerts.length}
				</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'আজকের মোট কল' : 'Calls Today'}</p>
				<p class="text-2xl font-black text-foreground mt-1">{kpi.total_today}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'অটো রেকর্ডিং' : 'Recorded'}</p>
				<p class="text-2xl font-black text-violet-500 mt-1">{kpi.recorded_calls}</p>
			</CardContent>
		</Card>
	</div>

	<!-- Live Order SLA Delay Radar (Step 3) -->
	{#if slaAlerts.length > 0}
		<Card class="rounded-3xl border-2 border-orange-400/60 bg-orange-50/70 dark:bg-orange-950/20">
			<CardContent class="p-5 space-y-3">
				<div class="flex items-center justify-between gap-2 flex-wrap">
					<h3 class="text-sm font-black text-orange-900 dark:text-orange-200 flex items-center gap-2">
						<AlertTriangle class="w-4 h-4 text-orange-600 animate-pulse" />
						{isBn
							? `লাইভ অর্ডার SLA অ্যালার্ট (${slaAlerts.length}টি অর্ডারে দেরি হচ্ছে — ১ ক্লিকে কল দিন)`
							: `Live Order SLA Delay Radar (${slaAlerts.length} delayed orders — 1-click call)`}
					</h3>
				</div>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
					{#each slaAlerts as al (al.order_id)}
						<div class="flex items-center justify-between gap-3 p-3 rounded-2xl bg-white dark:bg-slate-900 border border-orange-200 dark:border-orange-800/60 shadow-2xs">
							<div class="min-w-0">
								<div class="flex items-center gap-1.5 flex-wrap">
									<span class="font-mono text-xs font-black text-slate-900 dark:text-white">#{al.order_number}</span>
									<Badge class="bg-orange-500/15 text-orange-700 dark:text-orange-300 border-0 text-[10px] font-bold inline-flex items-center gap-1">
										<Clock class="w-3 h-3" />
										{al.wait_minutes}m
									</Badge>
									<span class="text-[10px] font-bold uppercase text-rose-600">
										{al.alert_kind === 'store_unaccepted'
											? isBn
												? 'স্টোর এখনো অ্যাক্সেপ্ট করেনি'
												: 'Store Unaccepted'
											: isBn
												? 'রাইডার অ্যাসাইন হয়নি'
												: 'No Rider Yet'}
									</span>
								</div>
								<p class="text-xs font-semibold text-slate-700 dark:text-slate-300 truncate mt-0.5 flex items-center gap-1.5 flex-wrap">
									<span class="inline-flex items-center gap-1"><Store class="w-3.5 h-3.5 text-slate-500 shrink-0" /> {al.merchant_name}</span>
									<span>·</span>
									<span class="inline-flex items-center gap-1"><User class="w-3.5 h-3.5 text-slate-500 shrink-0" /> {al.customer_name}</span>
									<span>·</span>
									<span>{formatPrice(Math.round(al.total_amount / 100))}</span>
								</p>
							</div>
							<div class="flex items-center gap-1.5 shrink-0">
								{#if al.merchant_id}
									<Button
										size="sm"
										onclick={() =>
											callMerchant(
												{ id: al.merchant_id!, business_name: al.merchant_name },
												al.order_id,
												al.order_number
											)}
										disabled={callStore.callState !== 'idle'}
										class="h-8 px-2.5 rounded-xl bg-violet-600 hover:bg-violet-700 text-white text-[11px] font-bold cursor-pointer"
									>
										<Store class="w-3 h-3 mr-1" />
										{isBn ? 'স্টোর' : 'Store'}
									</Button>
								{/if}
								{#if al.customer_id}
									<Button
										size="sm"
										variant="outline"
										onclick={() =>
											callCustomer(
												{ id: al.customer_id!, name: al.customer_name },
												al.order_id,
												al.order_number
											)}
										disabled={callStore.callState !== 'idle'}
										class="h-8 px-2.5 rounded-xl text-[11px] font-bold cursor-pointer"
									>
										<Phone class="w-3 h-3 mr-1" />
										{isBn ? 'কাস্টমার' : 'Customer'}
									</Button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</CardContent>
		</Card>
	{/if}

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
		<!-- Left: Active Call Console (Hold + Order Context + 3-Way) + Incoming Queue + Missed Callback Queue -->
		<div class="lg:col-span-5 space-y-4">
			{#if activeAgentOrCallerCall}
				{@const oc = activeAgentOrCallerCall.order_context}
				<Card class="rounded-3xl border-2 border-[#00EB79] bg-[#04110D] text-white shadow-xl">
					<CardContent class="p-5 sm:p-6 space-y-4">
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-2 flex-wrap">
								<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/40 font-bold">
									● {callStore.onHold
										? 'ON HOLD'
										: `LIVE ${callStore.remoteParticipants.length > 1 ? `${callStore.remoteParticipants.length + 1}-WAY` : 'HD AUDIO'}`}
								</Badge>
								{#if callStore.isRecording}
									<Badge class="bg-rose-500/20 text-rose-400 border-rose-500/40 text-[10px] font-black">
										● REC
									</Badge>
								{/if}
							</div>
							<span class="font-mono text-lg font-black text-[#00EB79]">
								{callStore.formatTimer(callStore.elapsedSec)}
							</span>
						</div>

						<div>
							<h2 class="text-xl font-black">
								{callStore.roleMode === 'caller'
									? activeAgentOrCallerCall.target_name
									: activeAgentOrCallerCall.caller_name}
							</h2>
							<p class="text-xs text-emerald-200/80 mt-0.5 font-mono">
								{activeAgentOrCallerCall.caller_role.toUpperCase()}
								{activeAgentOrCallerCall.caller_phone ? ` · ${activeAgentOrCallerCall.caller_phone}` : ''}
							</p>
							<p class="text-xs text-slate-400 mt-1">{activeAgentOrCallerCall.topic}</p>
						</div>

						{#if oc || activeAgentOrCallerCall.order_ref}
							<div class="rounded-2xl border border-emerald-500/30 bg-white/5 p-3.5 space-y-2">
								<div class="flex items-center justify-between gap-2">
									<span class="text-xs font-black text-amber-300 font-mono">
										Order #{oc?.order_number || activeAgentOrCallerCall.order_ref}
									</span>
									{#if oc?.order_status}
										<span class="px-2 py-0.5 rounded-full bg-emerald-500/20 text-[#00EB79] text-[10px] font-bold uppercase">
											{oc.order_status}
										</span>
									{/if}
								</div>
								{#if oc}
									<div class="text-[11px] text-slate-300 space-y-0.5">
										{#if oc.merchant_name}<p class="flex items-center gap-1.5"><Store class="w-3.5 h-3.5 text-emerald-400 shrink-0" /> <span>{oc.merchant_name}</span></p>{/if}
										{#if oc.driver_name}<p class="flex items-center gap-1.5"><Bike class="w-3.5 h-3.5 text-emerald-400 shrink-0" /> <span>{oc.driver_name}</span></p>{/if}
										{#if oc.total_amount}
											<p class="font-mono text-emerald-200">
												Total: {formatPrice(Math.round(oc.total_amount / 100))}
											</p>
										{/if}
									</div>
									{#if oc.order_id}
										<a
											href="/orders/track/{oc.order_id}"
											target="_blank"
											class="inline-flex items-center gap-1 text-[11px] font-bold text-[#00EB79] hover:underline pt-1"
										>
											<ExternalLink class="w-3 h-3" />
											{isBn ? 'লাইভ অর্ডার পেজ খুলুন' : 'Open Live Order Tracking'}
										</a>
									{/if}
								{/if}
							</div>
						{/if}

						<!-- 3-Way Conference & Live Transfer -->
						<div class="rounded-2xl border border-white/10 bg-white/5 p-3.5 space-y-2.5">
							<p class="text-[11px] font-bold text-slate-300 flex items-center gap-1.5">
								<UserPlus class="w-3.5 h-3.5 text-[#00EB79]" />
								{isBn ? '৩-ওয়ে কনফারেন্স বা লাইভ কল ট্রান্সফার:' : '3-Way Conference or Warm Transfer:'}
							</p>

							{#if oc?.merchant_id || oc?.driver_id}
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
									{#if oc?.merchant_id}
										<button
											type="button"
											onclick={() =>
												callStore.inviteParticipant({
													target_type: 'merchant',
													target_merchant_id: oc.merchant_id,
													target_name: oc.merchant_name || 'Store'
												})}
											class="h-8 px-2.5 rounded-xl bg-violet-600 hover:bg-violet-500 text-white text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer"
										>
											<Store class="w-3 h-3" />
											<span>+ {isBn ? 'স্টোর যুক্ত (3-Way)' : 'Add Store'}</span>
										</button>
										<button
											type="button"
											onclick={() =>
												callStore.transferCall({
													target_type: 'merchant',
													target_merchant_id: oc.merchant_id,
													target_name: oc.merchant_name || 'Store'
												})}
											class="h-8 px-2.5 rounded-xl bg-white/10 hover:bg-white/20 text-violet-200 text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer"
										>
											<ArrowRightLeft class="w-3 h-3" />
											<span>{isBn ? 'স্টোরে ট্রান্সফার' : 'Transfer Store'}</span>
										</button>
									{/if}
									{#if oc?.driver_id}
										<button
											type="button"
											onclick={() =>
												callStore.inviteParticipant({
													target_type: 'rider',
													target_driver_id: oc.driver_id,
													target_name: oc.driver_name || 'Rider'
												})}
											class="h-8 px-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer"
										>
											<Bike class="w-3 h-3" />
											<span>+ {isBn ? 'রাইডার যুক্ত (3-Way)' : 'Add Rider'}</span>
										</button>
										<button
											type="button"
											onclick={() =>
												callStore.transferCall({
													target_type: 'rider',
													target_driver_id: oc.driver_id,
													target_name: oc.driver_name || 'Rider'
												})}
											class="h-8 px-2.5 rounded-xl bg-white/10 hover:bg-white/20 text-emerald-200 text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer"
										>
											<ArrowRightLeft class="w-3 h-3" />
											<span>{isBn ? 'রাইডারে ট্রান্সফার' : 'Transfer Rider'}</span>
										</button>
									{/if}
								</div>
							{:else}
								<p class="text-[10px] text-slate-400">
									{isBn
										? 'ডান পাশের ডিরেক্টরি থেকে যেকোনো মার্চেন্ট বা রাইডারের "+ 3-Way" বাটনে চাপলে এই কলেই যুক্ত হবে।'
										: 'Click "+ 3-Way" next to any Merchant or Rider in the directory on the right to add them live.'}
								</p>
							{/if}

							{#if activeAgentOrCallerCall.participants && activeAgentOrCallerCall.participants.length > 0}
								<div class="pt-1.5 border-t border-white/10 flex flex-wrap gap-1.5">
									{#each activeAgentOrCallerCall.participants as p (p.id)}
										<span
											class="px-2 py-0.5 rounded-full text-[10px] font-bold {p.status === 'joined'
												? 'bg-[#00EB79]/20 text-[#00EB79]'
												: p.status === 'ringing'
													? 'bg-amber-500/20 text-amber-300 animate-pulse'
													: 'bg-white/10 text-slate-400'}"
										>
											{p.display_name || p.target_type}: {p.status}
										</span>
									{/each}
								</div>
							{/if}
						</div>

						<!-- Call Controls: Mute | Hold (with Music) | End Call -->
						<div class="flex items-center justify-center gap-2.5 pt-1 flex-wrap">
							<Button
								onclick={() => callStore.toggleMute()}
								class="rounded-full h-11 px-4 font-bold cursor-pointer {callStore.muted
									? 'bg-amber-500 text-white'
									: 'bg-white/10 hover:bg-white/20 text-white'}"
							>
								{#if callStore.muted}<MicOff class="w-4 h-4 mr-1.5" />Muted{:else}<Mic class="w-4 h-4 mr-1.5" />Mute{/if}
							</Button>
							<Button
								onclick={() => callStore.toggleHold()}
								class="rounded-full h-11 px-4 font-bold cursor-pointer {callStore.onHold
									? 'bg-sky-500 text-white'
									: 'bg-white/10 hover:bg-white/20 text-white'}"
							>
								{#if callStore.onHold}
									<Play class="w-4 h-4 mr-1.5" />
									{isBn ? 'রিজিউম' : 'Resume'}
								{:else}
									<Pause class="w-4 h-4 mr-1.5" />
									{isBn ? 'হোল্ড' : 'Hold'}
								{/if}
							</Button>
							<Button
								onclick={() => callStore.endCall()}
								class="rounded-full h-11 px-5 bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer"
							>
								<PhoneOff class="w-4 h-4 mr-1.5" />
								{isBn ? 'কল শেষ' : 'End'}
							</Button>
						</div>
					</CardContent>
				</Card>
			{:else if callStore.incomingCalls.length > 0}
				{#each callStore.incomingCalls as inc (inc.id)}
					<Card class="rounded-3xl border-2 border-emerald-500 bg-emerald-950/90 text-white shadow-xl">
						<CardContent class="p-5 space-y-4">
							<div class="flex items-center justify-between">
								<span class="inline-flex items-center gap-1.5 text-xs font-black text-[#00EB79]">
									<PhoneIncoming class="w-4 h-4 animate-bounce" />
									{isBn ? 'ইনকামিং কল রিং হচ্ছে...' : 'Incoming Call Ringing...'}
								</span>
								<div class="flex items-center gap-1.5">
									{#if inc.order_ref}
										<Badge class="bg-amber-400 text-slate-950 border-0 font-mono text-[10px] font-black">
											#{inc.order_ref}
										</Badge>
									{/if}
									<Badge class="bg-white/15 text-white border-0 uppercase text-[10px]">
										{inc.caller_role}
									</Badge>
								</div>
							</div>
							<div>
								<h3 class="text-lg font-black">{inc.caller_name}</h3>
								<p class="text-xs text-emerald-200 font-mono">{inc.caller_phone || 'In-App WebRTC Caller'}</p>
								<p class="text-xs text-emerald-100/75 mt-1">{inc.topic}</p>
							</div>
							<div class="grid grid-cols-2 gap-2.5">
								<Button
									onclick={() => callStore.acceptCall(inc.id)}
									class="h-11 rounded-2xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] font-black cursor-pointer"
								>
									<Phone class="w-4 h-4 mr-1.5" />
									{isBn ? 'কল রিসিভ করুন' : 'Accept Call'}
								</Button>
								<Button
									onclick={() => callStore.rejectCall(inc.id)}
									class="h-11 rounded-2xl bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer"
								>
									<PhoneOff class="w-4 h-4 mr-1.5" />
									{isBn ? 'ক্যানসেল' : 'Decline'}
								</Button>
							</div>
						</CardContent>
					</Card>
				{/each}
			{:else}
				<Card class="rounded-3xl border-dashed">
					<CardContent class="p-8 text-center space-y-3">
						<div class="w-12 h-12 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mx-auto">
							<Headphones class="w-6 h-6" />
						</div>
						<h3 class="text-sm font-bold text-foreground">
							{isBn ? 'কোনো ইনকামিং কল নেই — লাইন রেডি আছে' : 'No Incoming Calls — Line is Ready'}
						</h3>
						<p class="text-xs text-muted-foreground max-w-xs mx-auto">
							{isBn
								? 'কাস্টমার, মার্চেন্ট বা রাইডার কল দিলেই টপ ন্যাপবারে ও এখানে অর্ডার তথ্যসহ রিংটোন বাজবে।'
								: 'When a customer, merchant, or rider calls, it rings immediately in the top navbar and here with order context.'}
						</p>
						<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-violet-500/10 text-violet-500 text-[11px] font-bold">
							<Sparkles class="w-3.5 h-3.5" />
							{isBn ? 'Auto WebRTC Call Recording + Hold Music Active' : 'Auto Recording + Hold Music Active'}
						</div>
					</CardContent>
				</Card>
			{/if}

			<!-- Supervisor Live Active Platform Calls Monitor -->
			{#if callStore.platformActiveCalls.filter((c) => c.id !== activeAgentOrCallerCall?.id).length > 0}
				<Card class="rounded-3xl border-emerald-500/30">
					<CardContent class="p-4 space-y-2.5">
						<h3 class="text-xs font-black text-emerald-600 dark:text-[#00EB79] flex items-center gap-1.5">
							<ShieldAlert class="w-4 h-4" />
							{isBn ? 'প্ল্যাটফর্মে চলমান অন্যান্য লাইভ কল (Supervisor Monitor)' : 'Other Live Platform Calls (Supervisor)'}
						</h3>
						{#each callStore.platformActiveCalls.filter((c) => c.id !== activeAgentOrCallerCall?.id) as ac (ac.id)}
							<div class="flex items-center justify-between gap-2 p-2.5 rounded-2xl border border-border bg-card">
								<div class="min-w-0">
									<p class="text-xs font-bold text-foreground truncate">
										{ac.caller_name} → {ac.target_name}
									</p>
									<p class="text-[10px] text-muted-foreground font-mono truncate">
										{ac.caller_role.toUpperCase()} → {ac.target_type.toUpperCase()}
										{ac.order_ref ? ` · #${ac.order_ref}` : ''}
									</p>
								</div>
								<div class="flex items-center gap-1 shrink-0">
									{#if callStore.callState === 'idle'}
										<Button
											size="sm"
											onclick={() => callStore.joinAsSupervisor(ac.id)}
											class="h-7 px-2.5 rounded-xl bg-[#00EB79] text-[#04110D] text-[10px] font-black cursor-pointer"
										>
											{isBn ? 'জয়েন' : 'Join'}
										</Button>
									{/if}
									<button
										type="button"
										onclick={() => forceEndPlatformCall(ac.id)}
										class="h-7 px-2 rounded-xl bg-rose-500/15 hover:bg-rose-500/25 text-rose-600 text-[10px] font-bold cursor-pointer"
									>
										{isBn ? 'কাটুন' : 'End'}
									</button>
								</div>
							</div>
						{/each}
					</CardContent>
				</Card>
			{/if}

			<!-- Missed Call Callback Queue (Step 2) -->
			{#if missedQueue.length > 0}
				<Card class="rounded-3xl border-rose-300 dark:border-rose-800/70">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-center justify-between">
							<h3 class="text-sm font-black text-rose-600 dark:text-rose-400 flex items-center gap-2">
								<PhoneMissed class="w-4 h-4" />
								{isBn ? `মিসড কল — কলব্যাক বাকি (${missedQueue.length})` : `Missed Call Queue (${missedQueue.length})`}
							</h3>
						</div>
						<div class="space-y-2 max-h-60 overflow-y-auto pr-1">
							{#each missedQueue as mc (mc.id)}
								<div class="flex items-center justify-between gap-2 p-2.5 rounded-2xl border border-border bg-card">
									<div class="min-w-0">
										<p class="text-xs font-bold text-foreground truncate">
											{mc.caller_name}
											{#if mc.order_ref}
												<span class="font-mono text-[10px] text-amber-600 ml-1">#{mc.order_ref}</span>
											{/if}
										</p>
										<p class="text-[10px] text-muted-foreground font-mono truncate">
											{mc.caller_phone || mc.topic}
										</p>
									</div>
									<div class="flex items-center gap-1.5 shrink-0">
										{#if mc.caller_id}
											<Button
												size="sm"
												onclick={() =>
													callCustomer(
														{ id: mc.caller_id!, name: mc.caller_name },
														mc.order_id || undefined,
														mc.order_ref || undefined
													)}
												disabled={callStore.callState !== 'idle'}
												class="h-7 px-2.5 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-[10px] font-black cursor-pointer"
											>
												<Phone class="w-3 h-3 mr-1" />
												{isBn ? 'কলব্যাক' : 'Callback'}
											</Button>
										{/if}
										<button
											type="button"
											onclick={() => resolveMissed(mc.id)}
											title={isBn ? 'রিজলভ মার্ক করুন' : 'Mark Resolved'}
											class="h-7 px-2 rounded-xl border border-border hover:bg-muted text-[10px] font-bold text-muted-foreground flex items-center gap-1 cursor-pointer"
										>
											<Check class="w-3 h-3 text-emerald-500" />
										</button>
									</div>
								</div>
							{/each}
						</div>
					</CardContent>
				</Card>
			{/if}
		</div>

		<!-- Right: Outbound / 3-Way Directory + Recent Call Logs with Recording, Rating & QA Notes -->
		<div class="lg:col-span-7 space-y-5">
			<Card class="rounded-3xl border-primary/25">
				<CardContent class="p-5 space-y-3.5">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<h3 class="text-sm font-extrabold text-foreground flex items-center gap-2">
							<Phone class="w-4 h-4 text-primary" />
							{isBn
								? 'মার্চেন্ট, রাইডার বা কাস্টমারকে কল / ৩-ওয়ে যুক্ত করুন'
								: 'Call or Add 3-Way Participant'}
						</h3>
						<div class="flex items-center gap-1 rounded-xl bg-muted p-1">
							<button
								type="button"
								onclick={() => (dirTab = 'merchants')}
								class="px-2.5 py-1 rounded-lg text-xs font-bold cursor-pointer transition-colors {dirTab ===
								'merchants'
									? 'bg-background text-foreground shadow-xs'
									: 'text-muted-foreground'}"
							>
								{isBn ? 'মার্চেন্ট' : 'Merchants'} ({dirMerchants.length})
							</button>
							<button
								type="button"
								onclick={() => (dirTab = 'riders')}
								class="px-2.5 py-1 rounded-lg text-xs font-bold cursor-pointer transition-colors {dirTab === 'riders'
									? 'bg-background text-foreground shadow-xs'
									: 'text-muted-foreground'}"
							>
								{isBn ? 'রাইডার' : 'Riders'} ({dirRiders.length})
							</button>
							<button
								type="button"
								onclick={() => (dirTab = 'customers')}
								class="px-2.5 py-1 rounded-lg text-xs font-bold cursor-pointer transition-colors {dirTab ===
								'customers'
									? 'bg-background text-foreground shadow-xs'
									: 'text-muted-foreground'}"
							>
								{isBn ? 'কাস্টমার' : 'Customers'} ({dirCustomers.length})
							</button>
						</div>
					</div>

					<input
						type="text"
						bind:value={dirQuery}
						oninput={() => loadDirectory(dirQuery)}
						placeholder={isBn ? 'নাম বা মোবাইল নাম্বার দিয়ে খুঁজুন...' : 'Search by name or phone number...'}
						class="w-full h-9 px-3 rounded-xl border border-border bg-background text-xs"
					/>

					<div class="max-h-52 overflow-y-auto space-y-1.5 pr-1">
						{#if dirTab === 'merchants'}
							{#each dirMerchants as m (m.id)}
								<div class="px-3 py-2.5 rounded-xl border border-border bg-card space-y-2">
									<div class="flex items-center justify-between gap-2">
										<div class="min-w-0">
											<p class="text-xs font-bold text-foreground truncate">{m.business_name}</p>
											<p class="text-[10px] text-muted-foreground font-mono">{m.phone || 'Merchant Store'}</p>
										</div>
										<div class="flex items-center gap-1.5 shrink-0">
											{#if activeAgentOrCallerCall}
												<Button
													size="sm"
													variant="outline"
													onclick={() =>
														callStore.inviteParticipant({
															target_type: 'merchant',
															target_merchant_id: m.id,
															target_name: m.business_name
														})}
													class="h-8 px-2.5 rounded-xl text-[11px] font-bold cursor-pointer"
												>
													<UserPlus class="w-3 h-3 mr-1" />
													+ 3-Way
												</Button>
											{:else}
												<Button
													size="sm"
													onclick={() => callMerchant(m)}
													disabled={callStore.callState !== 'idle'}
													class="h-8 px-3 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-[11px] font-black cursor-pointer"
												>
													<Phone class="w-3 h-3 mr-1" />
													{isBn ? 'কল দিন' : 'Call'}
												</Button>
											{/if}
										</div>
									</div>
									<!-- Per-Merchant Admin Call Governance Controls -->
									<div class="flex flex-wrap items-center gap-1.5 pt-1 border-t border-border/60 text-[10px]">
										<select
											value={m.call_receive_mode || 'inherit'}
											onchange={(e) =>
												updateMerchantPerm(m.id, {
													call_receive_mode: (e.currentTarget as HTMLSelectElement).value
												})}
											class="h-6 px-1.5 rounded-md border border-border bg-background font-bold text-[10px]"
										>
											<option value="inherit">{isBn ? 'স্টোর সুইচ অনুযায়ী' : 'Store Controlled'}</option>
											<option value="force_on">{isBn ? 'অ্যাডমিন Force ON' : 'Force ON'}</option>
											<option value="force_off">{isBn ? 'অ্যাডমিন Force OFF' : 'Force OFF'}</option>
										</select>

										<button
											type="button"
											onclick={() =>
												updateMerchantPerm(m.id, {
													can_receive_preorder_calls: !m.can_receive_preorder_calls
												})}
											class="px-2 py-0.5 rounded-md font-bold cursor-pointer {m.can_receive_preorder_calls
												? 'bg-emerald-500/15 text-emerald-600'
												: 'bg-muted text-muted-foreground'}"
										>
											Pre-Order: {m.can_receive_preorder_calls ? 'ON' : 'OFF'}
										</button>

										<button
											type="button"
											onclick={() =>
												updateMerchantPerm(m.id, {
													can_call_customers: !(m.can_call_customers ?? true)
												})}
											class="px-2 py-0.5 rounded-md font-bold cursor-pointer {(m.can_call_customers ?? true)
												? 'bg-sky-500/15 text-sky-600'
												: 'bg-rose-500/15 text-rose-600'}"
										>
											→Customer: {(m.can_call_customers ?? true) ? 'ON' : 'OFF'}
										</button>

										<button
											type="button"
											onclick={() =>
												updateMerchantPerm(m.id, {
													can_call_riders: !(m.can_call_riders ?? true)
												})}
											class="px-2 py-0.5 rounded-md font-bold cursor-pointer {(m.can_call_riders ?? true)
												? 'bg-violet-500/15 text-violet-600'
												: 'bg-rose-500/15 text-rose-600'}"
										>
											→Rider: {(m.can_call_riders ?? true) ? 'ON' : 'OFF'}
										</button>
									</div>
								</div>
							{/each}
						{:else if dirTab === 'riders'}
							{#each dirRiders as r (r.driver_id)}
								<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl border border-border bg-card">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<span class="w-2 h-2 rounded-full {r.is_online ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
											<p class="text-xs font-bold text-foreground truncate">{r.name}</p>
											{#if r.is_call_blocked}
												<Badge class="bg-rose-500/15 text-rose-500 text-[9px]">BLOCKED</Badge>
											{/if}
										</div>
										<p class="text-[10px] text-muted-foreground font-mono">
											{r.phone || 'Rider'} · {r.vehicle_type}
										</p>
									</div>
									<div class="flex items-center gap-1.5 shrink-0">
										<button
											type="button"
											onclick={() => toggleUserBlock(r.user_id, !r.is_call_blocked)}
											title={r.is_call_blocked ? 'Unblock calling' : 'Block calling'}
											class="h-8 px-2 rounded-xl border border-border text-[10px] font-bold cursor-pointer {r.is_call_blocked
												? 'bg-emerald-500/15 text-emerald-600'
												: 'hover:bg-rose-500/15 text-rose-500'}"
										>
											<Ban class="w-3 h-3" />
										</button>
										{#if activeAgentOrCallerCall}
											<Button
												size="sm"
												variant="outline"
												onclick={() =>
													callStore.inviteParticipant({
														target_type: 'rider',
														target_driver_id: r.driver_id,
														target_name: r.name
													})}
												class="h-8 px-2.5 rounded-xl text-[11px] font-bold cursor-pointer"
											>
												<UserPlus class="w-3 h-3 mr-1" />
												+ 3-Way
											</Button>
										{:else}
											<Button
												size="sm"
												onclick={() => callRider(r)}
												disabled={callStore.callState !== 'idle'}
												class="h-8 px-3 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-[11px] font-black cursor-pointer"
											>
												<Phone class="w-3 h-3 mr-1" />
												{isBn ? 'কল দিন' : 'Call'}
											</Button>
										{/if}
									</div>
								</div>
							{/each}
						{:else}
							{#each dirCustomers as c (c.id)}
								<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl border border-border bg-card">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<p class="text-xs font-bold text-foreground truncate">{c.name}</p>
											{#if c.is_call_blocked}
												<Badge class="bg-rose-500/15 text-rose-500 text-[9px]">BLOCKED</Badge>
											{/if}
										</div>
										<p class="text-[10px] text-muted-foreground font-mono">{c.phone || c.email}</p>
									</div>
									<div class="flex items-center gap-1.5 shrink-0">
										<button
											type="button"
											onclick={() => toggleUserBlock(c.id, !c.is_call_blocked)}
											title={c.is_call_blocked ? 'Unblock calling' : 'Block calling'}
											class="h-8 px-2 rounded-xl border border-border text-[10px] font-bold cursor-pointer {c.is_call_blocked
												? 'bg-emerald-500/15 text-emerald-600'
												: 'hover:bg-rose-500/15 text-rose-500'}"
										>
											<Ban class="w-3 h-3" />
										</button>
										{#if activeAgentOrCallerCall}
											<Button
												size="sm"
												variant="outline"
												onclick={() =>
													callStore.inviteParticipant({
														target_type: 'customer',
														target_user_id: c.id,
														target_name: c.name
													})}
												class="h-8 px-2.5 rounded-xl text-[11px] font-bold cursor-pointer"
											>
												<UserPlus class="w-3 h-3 mr-1" />
												+ 3-Way
											</Button>
										{:else}
											<Button
												size="sm"
												onclick={() => callCustomer(c)}
												disabled={callStore.callState !== 'idle'}
												class="h-8 px-3 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-[11px] font-black cursor-pointer"
											>
												<Phone class="w-3 h-3 mr-1" />
												{isBn ? 'কল দিন' : 'Call'}
											</Button>
										{/if}
									</div>
								</div>
							{/each}
						{/if}
					</div>
				</CardContent>
			</Card>

			<!-- Recent Call Logs with Recording Playback, Rating & QA Notes -->
			<Card class="rounded-3xl">
				<CardContent class="p-5 space-y-3">
					<h3 class="text-sm font-extrabold text-foreground flex items-center gap-2">
						<Users class="w-4 h-4 text-primary" />
						{isBn ? 'সাম্প্রতিক কল লগ, রেকর্ডিং ও নোট' : 'Recent Call Logs, Recordings & QA Notes'} ({logs.length})
					</h3>
					{#if loading && logs.length === 0}
						<div class="py-10 text-center text-xs text-muted-foreground">Loading...</div>
					{:else if logs.length === 0}
						<div class="py-10 text-center text-xs text-muted-foreground">
							{isBn ? 'এখনো কোনো কল রেকর্ড নেই।' : 'No calls recorded yet.'}
						</div>
					{:else}
						<div class="overflow-x-auto">
							<table class="w-full text-xs">
								<thead>
									<tr class="border-b border-border text-left text-muted-foreground">
										<th class="py-2 pr-3">{isBn ? 'কলার → রিসিভার' : 'Caller → Target'}</th>
										<th class="py-2 pr-3">{isBn ? 'অর্ডার / স্ট্যাটাস' : 'Order / Status'}</th>
										<th class="py-2 pr-3">{isBn ? 'রেকর্ডিং ও নোট' : 'Recording & QA'}</th>
										<th class="py-2 text-right">{isBn ? 'সময়' : 'Duration'}</th>
									</tr>
								</thead>
								<tbody>
									{#each logs as log (log.id)}
										<tr class="border-b border-border/50 last:border-0 align-top">
											<td class="py-2.5 pr-3">
												<div class="flex items-center gap-1.5 flex-wrap">
													<p class="font-bold text-foreground">
														{log.caller_name}
														<span class="text-muted-foreground font-normal">→ {log.target_name}</span>
													</p>
													{#if log.customer_rating && log.customer_rating > 0}
														<span class="inline-flex items-center gap-0.5 px-1.5 py-0.2 rounded bg-amber-500/15 text-amber-600 text-[10px] font-black">
															<Star class="w-2.5 h-2.5 fill-current" />
															{log.customer_rating}
														</span>
													{/if}
												</div>
												<p class="text-[10px] text-muted-foreground font-mono">
													{log.caller_role.toUpperCase()}
													{log.caller_phone ? ` · ${log.caller_phone}` : ''}
												</p>
												{#if log.qa_tag || log.qa_notes}
													<p class="text-[10px] text-emerald-600 dark:text-emerald-400 font-semibold mt-0.5">
														{log.qa_tag ? `[${log.qa_tag}] ` : ''}{log.qa_notes || ''}
													</p>
												{/if}
											</td>
											<td class="py-2.5 pr-3 space-y-1">
												{#if log.order_ref}
													<span class="inline-block px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-600 dark:text-amber-300 font-mono text-[10px] font-bold mr-1">
														#{log.order_ref}
													</span>
												{/if}
												<Badge
													class="text-[10px] uppercase {log.status === 'active'
														? 'bg-emerald-500/15 text-emerald-500'
														: log.status === 'ringing'
															? 'bg-amber-500/15 text-amber-500'
															: log.status === 'ended'
																? 'bg-slate-500/15 text-slate-500'
																: 'bg-rose-500/15 text-rose-500'}"
												>
													{log.status}
												</Badge>
											</td>
											<td class="py-2.5 pr-3 space-y-1.5">
												<div class="flex items-center gap-1.5 flex-wrap">
													{#if log.recording_url}
														{#if openRecordingId === log.id}
															<audio
																controls
																autoplay
																preload="metadata"
																src={resolveAudioUrl(log.recording_url)}
																class="h-8 w-40 max-w-full"
															></audio>
														{:else}
															<button
																type="button"
																onclick={() => (openRecordingId = log.id)}
																class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-violet-500/15 hover:bg-violet-500/25 text-violet-600 dark:text-violet-300 text-[10px] font-bold cursor-pointer"
															>
																<Volume2 class="w-3 h-3" />
																<span>{isBn ? 'শুনুন' : 'Play'}</span>
															</button>
														{/if}
													{/if}
													<button
														type="button"
														onclick={() => openNoteEditor(log)}
														class="inline-flex items-center gap-1 px-2 py-1 rounded-lg border border-border hover:bg-muted text-[10px] font-bold text-muted-foreground cursor-pointer"
													>
														<FileText class="w-3 h-3" />
														<span>{log.qa_tag || log.qa_notes ? (isBn ? 'এডিট নোট' : 'Edit Note') : isBn ? '+ নোট' : '+ Note'}</span>
													</button>
												</div>

												{#if editingNoteId === log.id}
													<div class="p-2.5 rounded-xl border border-border bg-muted/50 space-y-2 max-w-xs">
														<div class="flex flex-wrap gap-1">
															{#each QA_TAGS as tg}
																<button
																	type="button"
																	onclick={() => (noteTag = noteTag === tg ? '' : tg)}
																	class="px-2 py-0.5 rounded-full text-[10px] font-bold cursor-pointer {noteTag === tg
																		? 'bg-primary text-primary-foreground'
																		: 'bg-background border border-border text-muted-foreground'}"
																>
																	{tg}
																</button>
															{/each}
														</div>
														<input
															type="text"
															bind:value={noteText}
															placeholder={isBn ? 'ছোট নোট লিখুন...' : 'Short QA note...'}
															class="w-full h-8 px-2.5 rounded-lg border border-border bg-background text-[11px]"
														/>
														<div class="flex items-center gap-1.5">
															<Button
																size="sm"
																onclick={() => saveNote(log.id)}
																disabled={savingNote}
																class="h-7 px-2.5 rounded-lg text-[10px] font-bold cursor-pointer"
															>
																{isBn ? 'সেভ' : 'Save'}
															</Button>
															<button
																type="button"
																onclick={() => (editingNoteId = null)}
																class="h-7 px-2 rounded-lg text-[10px] font-semibold text-muted-foreground cursor-pointer"
															>
																{isBn ? 'বাতিল' : 'Cancel'}
															</button>
														</div>
													</div>
												{/if}
											</td>
											<td class="py-2.5 text-right font-mono text-muted-foreground">
												<span class="inline-flex items-center gap-1">
													<Clock class="w-3 h-3" />
													{callStore.formatTimer(log.duration_sec)}
												</span>
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				</CardContent>
			</Card>
		</div>
	</div>
	{/if}
</div>
