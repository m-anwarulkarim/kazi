<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore, type CallSession } from '$lib/stores/call.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		Headphones,
		Phone,
		PhoneIncoming,
		PhoneOff,
		Mic,
		MicOff,
		Clock,
		RefreshCw,
		Sparkles,
		Users,
		UserPlus,
		ArrowRightLeft,
		Store,
		Bike,
		ExternalLink,
		Volume2
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let kpi = $state({
		active_calls: 0,
		ringing_calls: 0,
		total_today: 0,
		avg_duration_sec: 0,
		recorded_calls: 0
	});
	let logs = $state<CallSession[]>([]);
	let openRecordingId = $state<string | null>(null);

	// Outbound & 3-Way Conference Directory (Admin -> Specific Merchant, Rider, or Customer)
	let dirTab = $state<'merchants' | 'riders' | 'customers'>('merchants');
	let dirQuery = $state('');
	let dirMerchants = $state<
		Array<{ id: string; business_name: string; phone: string; accepts_web_calls: boolean }>
	>([]);
	let dirRiders = $state<
		Array<{ driver_id: string; user_id: string; name: string; phone: string; vehicle_type: string; is_online: boolean }>
	>([]);
	let dirCustomers = $state<Array<{ id: string; name: string; phone: string; email: string }>>([]);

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

	function callMerchant(m: { id: string; business_name: string }) {
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Admin',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'merchant',
			target_merchant_id: m.id,
			target_name: m.business_name,
			topic: `Admin Outbound Call → ${m.business_name}`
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

	function callCustomer(c: { id: string; name: string }) {
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Admin',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'customer',
			target_user_id: c.id,
			target_name: c.name,
			topic: `Admin Support Call → ${c.name}`
		});
	}

	function resolveAudioUrl(url?: string): string {
		if (!url) return '';
		if (url.startsWith('http://') || url.startsWith('https://')) return url;
		return url;
	}

	async function loadLogs() {
		loading = true;
		try {
			const res = await api.get<{ kpi: typeof kpi; logs: CallSession[] }>('/calls/logs');
			if (res.success && res.data) {
				kpi = { ...kpi, ...(res.data.kpi || {}) };
				logs = Array.isArray(res.data.logs) ? res.data.logs : [];
			}
		} catch {
			// ignore
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadLogs();
		loadDirectory();
		const iv = setInterval(loadLogs, 8000);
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
					? 'কাস্টমার, মার্চেন্ট ও রাইডার কল রিসিভ করুন, চলমান কলে ৩-ওয়ে কনফারেন্স বা ট্রান্সফার করুন এবং অটো কল রেকর্ডিং শুনুন।'
					: 'Answer customer, merchant & rider calls, add 3-way conference participants or warm-transfer, and replay call recordings.'}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadLogs} class="rounded-xl text-xs font-bold cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 mr-1.5" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- KPI Strip -->
	<div class="grid grid-cols-2 lg:grid-cols-5 gap-3 sm:gap-4">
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
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'আজকের মোট কল' : 'Calls Today'}</p>
				<p class="text-2xl font-black text-foreground mt-1">{kpi.total_today}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'গড় কথা বলার সময়' : 'Avg Duration'}</p>
				<p class="text-2xl font-black text-foreground mt-1">{callStore.formatTimer(kpi.avg_duration_sec)}</p>
			</CardContent>
		</Card>
		<Card class="rounded-2xl col-span-2 lg:col-span-1">
			<CardContent class="p-4">
				<p class="text-xs text-muted-foreground font-semibold">{isBn ? 'অটো রেকর্ডিং' : 'Recorded Calls'}</p>
				<p class="text-2xl font-black text-violet-500 mt-1">{kpi.recorded_calls}</p>
			</CardContent>
		</Card>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
		<!-- Left: Active Call Console (with Order Context + 3-Way Conference & Transfer) & Incoming Queue -->
		<div class="lg:col-span-5 space-y-4">
			{#if activeAgentOrCallerCall}
				{@const oc = activeAgentOrCallerCall.order_context}
				<Card class="rounded-3xl border-2 border-[#00EB79] bg-[#04110D] text-white shadow-xl">
					<CardContent class="p-5 sm:p-6 space-y-4">
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-2">
								<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/40 font-bold">
									● LIVE {callStore.remoteParticipants.length > 1 ? `${callStore.remoteParticipants.length + 1}-WAY` : 'HD AUDIO'}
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
								{callStore.roleMode === 'caller' ? activeAgentOrCallerCall.target_name : activeAgentOrCallerCall.caller_name}
							</h2>
							<p class="text-xs text-emerald-200/80 mt-0.5 font-mono">
								{activeAgentOrCallerCall.caller_role.toUpperCase()}
								{activeAgentOrCallerCall.caller_phone ? ` · ${activeAgentOrCallerCall.caller_phone}` : ''}
							</p>
							<p class="text-xs text-slate-400 mt-1">{activeAgentOrCallerCall.topic}</p>
						</div>

						<!-- Order Context Card (Module 1) -->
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
										{#if oc.merchant_name}
											<p>🏪 {oc.merchant_name}</p>
										{/if}
										{#if oc.driver_name}
											<p>🛵 {oc.driver_name}</p>
										{/if}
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

						<!-- 3-Way Conference & Live Transfer Quick Actions (Module 3) -->
						<div class="rounded-2xl border border-white/10 bg-white/5 p-3.5 space-y-2.5">
							<p class="text-[11px] font-bold text-slate-300 flex items-center gap-1.5">
								<UserPlus class="w-3.5 h-3.5 text-[#00EB79]" />
								{isBn
									? '৩-ওয়ে কনফারেন্স বা লাইভ কল ট্রান্সফার:'
									: '3-Way Conference or Warm Transfer:'}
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

						<div class="flex items-center justify-center gap-3 pt-1">
							<Button
								onclick={() => callStore.toggleMute()}
								class="rounded-full h-11 px-5 font-bold cursor-pointer {callStore.muted
									? 'bg-amber-500 text-white'
									: 'bg-white/10 hover:bg-white/20 text-white'}"
							>
								{#if callStore.muted}<MicOff class="w-4 h-4 mr-1.5" />Muted{:else}<Mic class="w-4 h-4 mr-1.5" />Mute{/if}
							</Button>
							<Button
								onclick={() => callStore.endCall()}
								class="rounded-full h-11 px-6 bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer"
							>
								<PhoneOff class="w-4 h-4 mr-1.5" />
								{isBn ? 'কল শেষ করুন' : 'End Call'}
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
								{#if inc.order_context}
									<p class="text-[11px] text-amber-200 mt-1 font-semibold">
										{inc.order_context.merchant_name ? `🏪 ${inc.order_context.merchant_name} · ` : ''}
										{inc.order_context.order_status || ''}
									</p>
								{/if}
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
							{isBn ? 'Auto WebRTC Call Recording Active' : 'Auto WebRTC Call Recording Active'}
						</div>
					</CardContent>
				</Card>
			{/if}
		</div>

		<!-- Right: Outbound / 3-Way Directory + Recent Call Logs with Recording Playback -->
		<div class="lg:col-span-7 space-y-5">
			<!-- Outbound & 3-Way Directory -->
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

					<div class="max-h-56 overflow-y-auto space-y-1.5 pr-1">
						{#if dirTab === 'merchants'}
							{#each dirMerchants as m (m.id)}
								<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl border border-border bg-card">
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
							{/each}
						{:else if dirTab === 'riders'}
							{#each dirRiders as r (r.driver_id)}
								<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl border border-border bg-card">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<span class="w-2 h-2 rounded-full {r.is_online ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
											<p class="text-xs font-bold text-foreground truncate">{r.name}</p>
										</div>
										<p class="text-[10px] text-muted-foreground font-mono">
											{r.phone || 'Rider'} · {r.vehicle_type}
										</p>
									</div>
									<div class="flex items-center gap-1.5 shrink-0">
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
										<p class="text-xs font-bold text-foreground truncate">{c.name}</p>
										<p class="text-[10px] text-muted-foreground font-mono">{c.phone || c.email}</p>
									</div>
									<div class="flex items-center gap-1.5 shrink-0">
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

			<!-- Recent Call Logs with Inline Audio Playback (Module 4) -->
			<Card class="rounded-3xl">
				<CardContent class="p-5 space-y-3">
					<h3 class="text-sm font-extrabold text-foreground flex items-center gap-2">
						<Users class="w-4 h-4 text-primary" />
						{isBn ? 'সাম্প্রতিক কল লগ ও রেকর্ডিং' : 'Recent Call Logs & Recordings'} ({logs.length})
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
										<th class="py-2 pr-3">{isBn ? 'রেকর্ডিং' : 'Recording'}</th>
										<th class="py-2 text-right">{isBn ? 'সময়' : 'Duration'}</th>
									</tr>
								</thead>
								<tbody>
									{#each logs as log (log.id)}
										<tr class="border-b border-border/50 last:border-0 align-top">
											<td class="py-2.5 pr-3">
												<p class="font-bold text-foreground">
													{log.caller_name}
													<span class="text-muted-foreground font-normal">→ {log.target_name}</span>
												</p>
												<p class="text-[10px] text-muted-foreground font-mono">
													{log.caller_role.toUpperCase()}
													{log.caller_phone ? ` · ${log.caller_phone}` : ''}
												</p>
												{#if log.participants && log.participants.length > 0}
													<p class="text-[10px] text-violet-500 font-semibold mt-0.5">
														3-Way: {log.participants.map((p) => p.display_name || p.target_type).join(', ')}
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
											<td class="py-2.5 pr-3">
												{#if log.recording_url}
													{#if openRecordingId === log.id}
														<audio
															controls
															autoplay
															preload="metadata"
															src={resolveAudioUrl(log.recording_url)}
															class="h-8 w-44 max-w-full"
														></audio>
													{:else}
														<button
															type="button"
															onclick={() => (openRecordingId = log.id)}
															class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-violet-500/15 hover:bg-violet-500/25 text-violet-600 dark:text-violet-300 text-[11px] font-bold cursor-pointer"
														>
															<Volume2 class="w-3 h-3" />
															<span>{isBn ? 'রেকর্ডিং শুনুন' : 'Play Audio'}</span>
														</button>
													{/if}
												{:else}
													<span class="text-[10px] text-muted-foreground">—</span>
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
</div>
