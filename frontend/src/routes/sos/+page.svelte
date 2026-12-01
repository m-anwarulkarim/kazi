<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldAlert,
		Phone,
		MapPin,
		AlertTriangle,
		UserX,
		ShieldQuestion,
		HelpCircle,
		CheckCircle2,
		Loader2,
		Compass,
		History,
		XCircle,
		UserCheck
	} from 'lucide-svelte';

	interface SOSEvent {
		id: string;
		sos_type: string;
		status: string;
		latitude: number;
		longitude: number;
		description?: string;
		order_id?: string;
		acknowledged_at?: string;
		resolved_at?: string;
		created_at: string;
	}

	interface UserProfile {
		emergency_contact_name?: string;
		emergency_contact_phone?: string;
	}

	const CONTROL_CENTER_NUMBER = '16789';

	const SOS_TYPES = $derived([
		{
			value: 'emergency',
			label: i18n.isBangla ? 'জরুরি' : 'Emergency',
			icon: AlertTriangle,
			color: 'bg-rose-500'
		},
		{
			value: 'harassment',
			label: i18n.isBangla ? 'হয়রানি' : 'Harassment',
			icon: UserX,
			color: 'bg-orange-500'
		},
		{
			value: 'safety_concern',
			label: i18n.isBangla ? 'নিরাপত্তা উদ্বেগ' : 'Safety Concern',
			icon: ShieldQuestion,
			color: 'bg-amber-500'
		},
		{
			value: 'other',
			label: i18n.isBangla ? 'অন্যান্য' : 'Other',
			icon: HelpCircle,
			color: 'bg-slate-500'
		}
	]);

	let activeSOS = $state<SOSEvent | null>(null);
	let sosHistory = $state<SOSEvent[]>([]);
	let userProfile = $state<UserProfile | null>(null);
	let loading = $state(true);
	let triggering = $state(false);
	let confirmingTrigger = $state(false);
	let resolving = $state(false);
	let selectedType = $state('');
	let description = $state('');
	let gpsPos = $state<[number, number] | null>(null);
	let geoWatchId: number | null = null;
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	// Order context from query param (?order=xxx)
	let linkedOrderId = $derived(
		typeof window !== 'undefined'
			? new URLSearchParams(window.location.search).get('order') || ''
			: ''
	);

	let activeMapMarkers = $derived<MapMarker[]>(
		activeSOS
			? [
					{
						id: 'sos-pin',
						lat: activeSOS.latitude,
						lng: activeSOS.longitude,
						kind: 'hot',
						label: i18n.isBangla ? 'SOS অবস্থান' : 'SOS Location'
					}
				]
			: gpsPos
				? [
						{
							id: 'user-pos',
							lat: gpsPos[0],
							lng: gpsPos[1],
							kind: 'rider',
							label: i18n.isBangla ? 'আপনার অবস্থান' : 'Your Location'
						}
					]
				: []
	);

	function sosTypeLabel(typeVal: string): string {
		const found = SOS_TYPES.find((s) => s.value === typeVal);
		return found ? found.label : typeVal;
	}

	function sosStatusBadge(status: string): { text: string; cls: string } {
		switch (status) {
			case 'active':
				return {
					text: i18n.isBangla ? 'সক্রিয়' : 'Active',
					cls: 'bg-rose-100 text-rose-700 border-rose-200'
				};
			case 'acknowledged':
				return {
					text: i18n.isBangla ? 'গৃহীত' : 'Acknowledged',
					cls: 'bg-amber-100 text-amber-800 border-amber-200'
				};
			case 'resolved':
				return {
					text: i18n.isBangla ? 'সমাধান হয়েছে' : 'Resolved',
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200'
				};
			case 'false_alarm':
				return {
					text: i18n.isBangla ? 'ভুল অ্যালার্ম' : 'False Alarm',
					cls: 'bg-slate-100 text-slate-600 border-slate-200'
				};
			default:
				return { text: status, cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	async function loadAll(silent = false) {
		if (!silent) loading = true;
		try {
			const [activeRes, histRes, profRes] = await Promise.all([
				api.get<SOSEvent>('/sos/active'),
				api.get<SOSEvent[]>('/sos/history').catch(() => ({ success: false, data: [] })),
				api.get<UserProfile>('/users/me').catch(() => ({ success: false, data: null }))
			]);

			if (activeRes.success && activeRes.data) {
				// API may return single object or array
				activeSOS = Array.isArray(activeRes.data)
					? activeRes.data.length > 0
						? activeRes.data[0]
						: null
					: activeRes.data;
			} else {
				activeSOS = null;
			}
			if (histRes.success && Array.isArray(histRes.data)) {
				sosHistory = histRes.data;
			}
			if (profRes.success && profRes.data) {
				userProfile = profRes.data as UserProfile;
			}
		} catch {
			// graceful fallback
		} finally {
			loading = false;
		}
	}

	async function resolveSOS() {
		if (!activeSOS) return;
		resolving = true;
		try {
			const res = await api.post(`/sos/${activeSOS.id}/resolve`, {});
			if (res.success) {
				toast.success(
					i18n.isBangla ? 'SOS সমাধান হয়েছে' : 'SOS resolved successfully'
				);
				activeSOS = null;
				selectedType = '';
				description = '';
				confirmingTrigger = false;
				await loadAll(true);
			} else {
				toast.error(
					res.message || res.error || (i18n.isBangla ? 'SOS বাতিল করা যায়নি' : 'Failed to resolve SOS')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার সংযোগ ত্রুটি' : 'Server connection error');
		} finally {
			resolving = false;
		}
	}

	function refreshGPSOnce(): Promise<void> {
		return new Promise((resolve) => {
			if (typeof navigator === 'undefined' || !navigator.geolocation) {
				resolve();
				return;
			}
			navigator.geolocation.getCurrentPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
					resolve();
				},
				() => resolve(),
				{ enableHighAccuracy: true, timeout: 4000 }
			);
		});
	}

	async function triggerSOS() {
		if (!selectedType) {
			toast.error(i18n.isBangla ? 'একটি জরুরি ধরন নির্বাচন করুন' : 'Please select an emergency type');
			return;
		}
		triggering = true;
		await refreshGPSOnce();
		if (!gpsPos) {
			triggering = false;
			toast.error(
				i18n.isBangla
					? 'GPS লোকেশন পাওয়া যায়নি। ব্রাউজারে লোকেশন চালু করুন।'
					: 'Unable to determine GPS location. Please enable location in your browser.'
			);
			return;
		}

		const body: Record<string, unknown> = {
			sos_type: selectedType,
			latitude: gpsPos[0],
			longitude: gpsPos[1],
			description: description.trim() || undefined
		};

		// Use order-scoped endpoint if we have an order context
		const endpoint = linkedOrderId
			? `/orders/${linkedOrderId}/sos`
			: '/sos';

		try {
			const res = await api.post<SOSEvent>(endpoint, body);
			if (res.success && res.data) {
				activeSOS = res.data;
				confirmingTrigger = false;
				toast.success(
					i18n.isBangla ? 'SOS পাঠানো হয়েছে! সাহায্য আসছে।' : 'SOS sent! Help is on the way.'
				);
				await loadAll(true);
			} else {
				toast.error(
					res.message || res.error || (i18n.isBangla ? 'SOS পাঠানো যায়নি' : 'Failed to send SOS')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			triggering = false;
		}
	}

	onMount(() => {
		loadAll();
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			geoWatchId = navigator.geolocation.watchPosition(
				(pos) => {
					gpsPos = [pos.coords.latitude, pos.coords.longitude];
				},
				() => {},
				{ enableHighAccuracy: true, maximumAge: 5000 }
			);
		}
		pollTimer = setInterval(() => {
			if (activeSOS) loadAll(true);
		}, 10000);
	});

	onDestroy(() => {
		if (geoWatchId !== null && typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.clearWatch(geoWatchId);
		}
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>SOS — Kazi</title>
</svelte:head>

<div class="max-w-2xl mx-auto px-4 py-6 space-y-6">
	<!-- Header -->
	<div class="flex items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2">
				<ShieldAlert class="w-6 h-6 text-rose-600" />
				<span>{i18n.isBangla ? 'SOS জরুরি সহায়তা' : 'SOS Emergency'}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla
					? 'আপনার লাইভ GPS সহ তাৎক্ষণিক SOS পাঠান'
					: 'Send an instant SOS alert with your live GPS'}
			</p>
		</div>
		{#if gpsPos}
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold shrink-0">
				<Compass class="w-3.5 h-3.5 mr-1" />
				{i18n.isBangla ? 'GPS লক' : 'GPS Locked'}
			</Badge>
		{/if}
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-rose-500 border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if activeSOS && (activeSOS.status === 'active' || activeSOS.status === 'acknowledged')}
		<!-- Active SOS State -->
		{@const st = sosStatusBadge(activeSOS.status)}
		<div class="bg-rose-50 dark:bg-rose-950/30 rounded-2xl border border-rose-200 dark:border-rose-800 p-6 space-y-5">
			<div class="text-center space-y-2">
				<ShieldAlert class="w-14 h-14 text-rose-500 mx-auto animate-pulse" />
				<div class="flex items-center justify-center gap-2">
					<h2 class="text-lg font-black text-rose-900 dark:text-rose-200">
						{i18n.isBangla ? 'SOS সক্রিয়' : 'SOS Active'}
					</h2>
					<Badge class="text-xs font-bold {st.cls}">{st.text}</Badge>
				</div>
				<p class="text-xs text-rose-700 dark:text-rose-300 max-w-lg mx-auto">
					{activeSOS.status === 'acknowledged'
						? (i18n.isBangla
							? 'আমাদের সেফটি টিম আপনার অ্যালার্ট গ্রহণ করেছে এবং সাহায্য পাঠাচ্ছে।'
							: 'Our safety team has acknowledged your alert and help is being dispatched.')
						: (i18n.isBangla
							? 'আমাদের কন্ট্রোল রুম এবং ইমার্জেন্সি রেসপন্স টিমকে জানানো হয়েছে।'
							: 'Our control room and emergency response team have been notified.')}
				</p>

				<div class="flex flex-wrap items-center justify-center gap-3 text-xs text-rose-700 dark:text-rose-300 font-semibold pt-1">
					<span class="px-2.5 py-1 rounded-full bg-white dark:bg-rose-900/50 border border-rose-200 dark:border-rose-700">
						{sosTypeLabel(activeSOS.sos_type)}
					</span>
					<span class="inline-flex items-center gap-1 font-mono font-bold">
						<MapPin class="w-3.5 h-3.5" />
						{(activeSOS.latitude ?? 0).toFixed(4)}, {(activeSOS.longitude ?? 0).toFixed(4)}
					</span>
				</div>
				{#if activeSOS.description}
					<p class="text-xs text-rose-800 dark:text-rose-200 bg-white/80 dark:bg-rose-900/40 rounded-xl px-3 py-2 border border-rose-200/80 dark:border-rose-700 max-w-md mx-auto">
						"{activeSOS.description}"
					</p>
				{/if}
			</div>

			<!-- Map -->
			<div class="rounded-2xl overflow-hidden border border-rose-200 dark:border-rose-700">
				<LeafletMap
					center={[activeSOS.latitude, activeSOS.longitude]}
					zoom={15}
					markers={activeMapMarkers}
					height="h-48"
					fitBounds={false}
				/>
			</div>

			<!-- Emergency Contacts Card -->
			<div class="bg-white dark:bg-slate-900 rounded-xl border border-rose-200 dark:border-rose-800 p-4 space-y-3">
				<h3 class="text-xs font-black text-slate-900 dark:text-white uppercase tracking-wider flex items-center gap-1.5">
					<Phone class="w-4 h-4 text-rose-500" />
					{i18n.isBangla ? 'জরুরি কল' : 'Emergency Calls'}
				</h3>
				<div class="space-y-2">
					<a href="tel:999" class="flex items-center justify-between p-2.5 rounded-lg bg-rose-50 dark:bg-rose-950/30 border border-rose-100 dark:border-rose-800 hover:bg-rose-100 dark:hover:bg-rose-900/40 transition-colors">
						<span class="text-xs font-bold text-rose-900 dark:text-rose-200">
							{i18n.isBangla ? 'জাতীয় জরুরি সেবা' : 'National Emergency'}
						</span>
						<span class="font-mono font-black text-sm text-rose-700 dark:text-rose-300">999</span>
					</a>
					<a href="tel:{CONTROL_CENTER_NUMBER}" class="flex items-center justify-between p-2.5 rounded-lg bg-amber-50 dark:bg-amber-950/30 border border-amber-100 dark:border-amber-800 hover:bg-amber-100 dark:hover:bg-amber-900/40 transition-colors">
						<span class="text-xs font-bold text-amber-900 dark:text-amber-200">
							{i18n.isBangla ? 'কাজি কন্ট্রোল সেন্টার' : 'Kazi Control Center'}
						</span>
						<span class="font-mono font-black text-sm text-amber-700 dark:text-amber-300">{CONTROL_CENTER_NUMBER}</span>
					</a>
					{#if userProfile?.emergency_contact_phone}
						<a href="tel:{userProfile.emergency_contact_phone}" class="flex items-center justify-between p-2.5 rounded-lg bg-blue-50 dark:bg-blue-950/30 border border-blue-100 dark:border-blue-800 hover:bg-blue-100 dark:hover:bg-blue-900/40 transition-colors">
							<span class="text-xs font-bold text-blue-900 dark:text-blue-200">
								{userProfile.emergency_contact_name || (i18n.isBangla ? 'জরুরি যোগাযোগ' : 'Emergency Contact')}
							</span>
							<span class="font-mono font-black text-sm text-blue-700 dark:text-blue-300">{userProfile.emergency_contact_phone}</span>
						</a>
					{/if}
				</div>
			</div>

			<!-- Description input (can add after triggering) -->
			{#if !activeSOS.description}
				<div class="space-y-1.5">
					<label for="sos_desc_active" class="text-xs font-bold text-rose-700 dark:text-rose-300">
						{i18n.isBangla ? 'বিবরণ যোগ করুন (ঐচ্ছিক)' : 'Add description (optional)'}
					</label>
					<textarea
						id="sos_desc_active"
						bind:value={description}
						class="w-full px-3 py-2 rounded-xl border border-rose-200 dark:border-rose-700 bg-white dark:bg-slate-900 text-xs resize-none focus:outline-none focus:ring-2 focus:ring-rose-300"
						rows="2"
						placeholder={i18n.isBangla ? 'কী ঘটেছে সংক্ষেপে লিখুন...' : 'Briefly describe what happened...'}
					></textarea>
				</div>
			{/if}

			<!-- Resolve Button -->
			<div class="flex flex-col items-center gap-3">
				<Button
					variant="outline"
					class="border-emerald-300 bg-white dark:bg-slate-900 hover:bg-emerald-50 dark:hover:bg-emerald-950/30 text-emerald-800 dark:text-emerald-300 w-full px-5 h-11 rounded-xl text-xs font-bold cursor-pointer"
					onclick={resolveSOS}
					disabled={resolving}
				>
					<CheckCircle2 class="w-4 h-4 mr-2 text-emerald-600" />
					{resolving
						? (i18n.isBangla ? 'বন্ধ করা হচ্ছে...' : 'Closing...')
						: (i18n.isBangla ? 'SOS বাতিল করুন — আমি নিরাপদ' : 'Resolve SOS — I am safe')}
				</Button>
			</div>
		</div>
	{:else}
		<!-- SOS Trigger Form -->
		<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 p-6 space-y-5 shadow-xs">
			<h2 class="text-base font-bold text-slate-900 dark:text-white">
				{i18n.isBangla ? 'জরুরি ধরন নির্বাচন করুন' : 'Select Emergency Type'}
			</h2>

			<div class="grid grid-cols-2 gap-3">
				{#each SOS_TYPES as sos}
					{@const SosIcon = sos.icon}
					<button
						type="button"
						class="p-4 rounded-xl border text-center transition-all cursor-pointer {selectedType === sos.value
							? 'border-rose-400 bg-rose-50 dark:bg-rose-950/30 ring-2 ring-rose-200/60'
							: 'border-slate-200/80 dark:border-slate-700 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-600'}"
						onclick={() => {
							selectedType = sos.value;
							confirmingTrigger = false;
						}}
					>
						<div class="w-10 h-10 rounded-full {sos.color} mx-auto flex items-center justify-center mb-2">
							<SosIcon class="w-5 h-5 text-white" />
						</div>
						<span class="text-xs font-bold text-slate-800 dark:text-slate-200">{sos.label}</span>
					</button>
				{/each}
			</div>

			<div class="space-y-1.5">
				<label for="sos_desc" class="text-xs font-bold text-slate-700 dark:text-slate-300">
					{i18n.isBangla ? 'বিবরণ (ঐচ্ছিক)' : 'Details (optional)'}
				</label>
				<textarea
					id="sos_desc"
					bind:value={description}
					class="w-full px-3 py-2 rounded-xl border border-slate-200/80 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs resize-none focus:outline-none focus:ring-2 focus:ring-rose-300"
					rows="3"
					placeholder={i18n.isBangla ? 'কী ঘটেছে সংক্ষেপে লিখুন...' : 'Briefly describe what happened...'}
				></textarea>
			</div>

			{#if confirmingTrigger}
				<div class="p-4 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 space-y-3">
					<p class="text-xs font-bold text-rose-900 dark:text-rose-200">
						{i18n.isBangla
							? 'আপনি কি নিশ্চিত? আপনার GPS অবস্থান সহ একটি লাইভ SOS পাঠানো হবে।'
							: 'Are you sure? A live SOS alert will be sent with your GPS location.'}
					</p>
					<div class="flex items-center gap-2">
						<Button
							onclick={triggerSOS}
							disabled={triggering}
							class="flex-1 h-11 bg-rose-600 hover:bg-rose-700 text-white text-xs font-black rounded-xl cursor-pointer"
						>
							{#if triggering}
								<Loader2 class="w-4 h-4 mr-2 animate-spin" />
							{:else}
								<ShieldAlert class="w-4 h-4 mr-2" />
							{/if}
							{i18n.isBangla ? 'হ্যাঁ, SOS পাঠান' : 'Yes, Send SOS'}
						</Button>
						<Button
							variant="outline"
							onclick={() => (confirmingTrigger = false)}
							disabled={triggering}
							class="h-11 rounded-xl border-slate-200/80 dark:border-slate-700 text-xs font-bold cursor-pointer"
						>
							{i18n.isBangla ? 'বাতিল' : 'Cancel'}
						</Button>
					</div>
				</div>
			{:else}
				<Button
					onclick={() => {
						if (!selectedType) {
							toast.error(
								i18n.isBangla ? 'একটি জরুরি ধরন নির্বাচন করুন' : 'Please select an emergency type'
							);
							return;
						}
						confirmingTrigger = true;
					}}
					class="w-full h-12 bg-rose-600 hover:bg-rose-700 text-white text-sm font-bold rounded-xl cursor-pointer"
					disabled={!selectedType}
				>
					<ShieldAlert class="w-5 h-5 mr-2" />
					{i18n.isBangla ? 'SOS পাঠান' : 'Send SOS Alert'}
				</Button>
			{/if}
		</div>

		<!-- Emergency Contact + Hotlines (below form on mobile) -->
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 p-5 space-y-3 shadow-xs">
				<div class="flex items-center justify-between">
					<h3 class="text-xs font-black text-slate-900 dark:text-white uppercase tracking-wider flex items-center gap-1.5">
						<UserCheck class="w-4 h-4 text-[#5B4DFF]" />
						<span>{i18n.isBangla ? 'জরুরি যোগাযোগ' : 'Emergency Contact'}</span>
					</h3>
					<a href="/account?tab=emergency" class="text-[11px] font-bold text-[#5B4DFF] hover:underline">
						{i18n.isBangla ? 'সম্পাদনা' : 'Edit'}
					</a>
				</div>
				{#if userProfile?.emergency_contact_phone}
					<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700 space-y-1">
						<p class="text-sm font-bold text-slate-900 dark:text-white">
							{userProfile.emergency_contact_name || (i18n.isBangla ? 'জরুরি যোগাযোগ' : 'Emergency Contact')}
						</p>
						<p class="text-xs font-mono text-slate-600 dark:text-slate-400">{userProfile.emergency_contact_phone}</p>
					</div>
					<a href="tel:{userProfile.emergency_contact_phone}" class="block">
						<Button variant="outline" size="sm" class="w-full rounded-xl border-slate-200/80 dark:border-slate-700 text-xs font-bold cursor-pointer">
							<Phone class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
							{i18n.isBangla ? 'কল করুন' : 'Call Contact'}
						</Button>
					</a>
				{:else}
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla
							? 'এখনো কোনো জরুরি যোগাযোগ সংরক্ষণ করা হয়নি।'
							: 'No emergency contact saved yet.'}
					</p>
					<a href="/account?tab=emergency" class="block">
						<Button variant="outline" size="sm" class="w-full rounded-xl border-slate-200/80 dark:border-slate-700 text-xs font-bold cursor-pointer">
							{i18n.isBangla ? 'জরুরি যোগাযোগ যোগ করুন' : 'Add Emergency Contact'}
						</Button>
					</a>
				{/if}
			</div>

			<div class="bg-amber-50 dark:bg-amber-950/20 rounded-2xl border border-amber-200 dark:border-amber-800 p-5 space-y-2.5">
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-4 h-4 text-amber-600 shrink-0" />
					<p class="text-xs font-black text-amber-900 dark:text-amber-200 uppercase tracking-wider">
						{i18n.isBangla ? 'জরুরি হটলাইন' : 'Emergency Hotlines'}
					</p>
				</div>
				<div class="space-y-1.5 text-xs text-amber-800 dark:text-amber-300">
					<p class="flex items-center justify-between">
						<span>{i18n.isBangla ? 'জাতীয় জরুরি সেবা' : 'National Emergency'}</span>
						<a href="tel:999" class="font-mono font-black underline">999</a>
					</p>
					<p class="flex items-center justify-between">
						<span>{i18n.isBangla ? 'ফায়ার সার্ভিস' : 'Fire Service'}</span>
						<a href="tel:16163" class="font-mono font-black underline">16163</a>
					</p>
					<p class="flex items-center justify-between">
						<span>{i18n.isBangla ? 'কাজি কন্ট্রোল সেন্টার' : 'Kazi Control Center'}</span>
						<a href="tel:{CONTROL_CENTER_NUMBER}" class="font-mono font-black underline">{CONTROL_CENTER_NUMBER}</a>
					</p>
				</div>
			</div>
		</div>
	{/if}

	<!-- SOS History -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 p-5 space-y-3 shadow-xs">
		<div class="flex items-center justify-between">
			<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
				<History class="w-4 h-4 text-rose-500" />
				<span>{i18n.isBangla ? 'SOS ইতিহাস' : 'SOS History'}</span>
			</h2>
			<span class="text-[11px] font-semibold text-slate-400">
				{sosHistory.length} {i18n.isBangla ? 'টি রেকর্ড' : 'records'}
			</span>
		</div>

		{#if sosHistory.length === 0}
			<p class="text-xs text-slate-500 dark:text-slate-400 py-4 text-center">
				{i18n.isBangla ? 'কোনো পূর্ববর্তী SOS নেই।' : 'No past SOS incidents.'}
			</p>
		{:else}
			<div class="divide-y divide-slate-100 dark:divide-slate-800">
				{#each sosHistory as ev (ev.id)}
					{@const st = sosStatusBadge(ev.status)}
					<div class="py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs">
						<div class="space-y-0.5 min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="font-bold text-slate-900 dark:text-white">{sosTypeLabel(ev.sos_type)}</span>
								<Badge class="text-[10px] font-bold {st.cls}">{st.text}</Badge>
								<span class="text-[11px] text-slate-400 font-mono">
									{new Date(ev.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
								</span>
							</div>
							{#if ev.description}
								<p class="text-slate-600 dark:text-slate-400 truncate">{ev.description}</p>
							{/if}
						</div>
						<span class="text-[11px] font-mono text-slate-500 dark:text-slate-400 shrink-0 inline-flex items-center gap-1">
							<MapPin class="w-3 h-3 text-rose-500" />
							{ev.latitude.toFixed(4)}, {ev.longitude.toFixed(4)}
						</span>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</div>
