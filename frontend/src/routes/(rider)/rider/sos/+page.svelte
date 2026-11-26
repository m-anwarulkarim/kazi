<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldAlert,
		Phone,
		MapPin,
		AlertTriangle,
		Car,
		UserX,
		Wrench,
		HelpCircle,
		CheckCircle2,
		Loader2,
		Compass,
		History,
		XCircle,
		UserCheck,
		Package,
		Handshake
	} from 'lucide-svelte';
	import EmergencyHandoverModal from '../_components/EmergencyHandoverModal.svelte';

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

	interface RiderSafetyProfile {
		id: string;
		sos_contact_name?: string;
		sos_contact_phone?: string;
		current_location?: { lat: number; lng: number } | null;
	}

	const SOS_TYPES = $derived([
		{
			value: 'emergency',
			label: t('emergency'),
			icon: AlertTriangle,
			color: 'bg-rose-500'
		},
		{
			value: 'accident',
			label: t('accident'),
			icon: Car,
			color: 'bg-orange-500'
		},
		{
			value: 'harassment',
			label: t('harassment'),
			icon: UserX,
			color: 'bg-purple-500'
		},
		{
			value: 'vehicle_breakdown',
			label: t('vehicle_breakdown'),
			icon: Wrench,
			color: 'bg-amber-500'
		},
		{
			value: 'other',
			label: t('other'),
			icon: HelpCircle,
			color: 'bg-slate-500'
		}
	]);

	let activeSOS = $state<SOSEvent | null>(null);
	let sosHistory = $state<SOSEvent[]>([]);
	let safetyProfile = $state<RiderSafetyProfile | null>(null);
	let activeOrderId = $state<string>('');
	let showSosHandoverModal = $state(false);
	let loading = $state(true);
	let triggering = $state(false);
	let confirmingTrigger = $state(false);
	let resolving = $state(false);
	let selectedType = $state('');
	let description = $state('');
	let gpsPos = $state<[number, number] | null>(null);
	let geoWatchId: number | null = null;
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	let effectivePos = $derived<[number, number] | null>(
		gpsPos ||
			(safetyProfile?.current_location &&
			(safetyProfile.current_location.lat !== 0 || safetyProfile.current_location.lng !== 0)
				? [safetyProfile.current_location.lat, safetyProfile.current_location.lng]
				: null)
	);

	let activeMapMarkers = $derived<MapMarker[]>(
		activeSOS
			? [
					{
						id: 'sos-pin',
						lat: activeSOS.latitude,
						lng: activeSOS.longitude,
						kind: 'hot',
						label: t('sos_broadcast_pin')
					}
				]
			: effectivePos
				? [
						{
							id: 'rider-pos',
							lat: effectivePos[0],
							lng: effectivePos[1],
							kind: 'rider',
							label: t('your_location')
						}
					]
				: []
	);

	function sosTypeLabel(t: string): string {
		const found = SOS_TYPES.find((s) => s.value === t);
		return found ? found.label : t;
	}

	function sosStatusBadge(status: string): { text: string; cls: string } {
		const bn = i18n.isBangla;
		switch (status) {
			case 'active':
				return { text: t('pm_active'), cls: 'bg-rose-100 text-rose-700 border-rose-200' };
			case 'acknowledged':
				return { text: t('acknowledged'), cls: 'bg-amber-100 text-amber-800 border-amber-200' };
			case 'resolved':
				return { text: t('resolved'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'false_alarm':
				return { text: t('false_alarm'), cls: 'bg-slate-100 text-slate-600 border-slate-200' };
			default:
				return { text: status, cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	async function loadAll(silent = false) {
		if (!silent) loading = true;
		try {
			const [activeRes, histRes, profRes, ordersRes] = await Promise.all([
				api.get<SOSEvent[]>('/logistics/drivers/sos/active'),
				api.get<SOSEvent[]>('/logistics/drivers/sos/history').catch(() => ({ success: false, data: [] })),
				api.get<RiderSafetyProfile>('/logistics/drivers/profile').catch(() => ({ success: false, data: null })),
				api.get<{ id: string }[]>('/logistics/drivers/orders').catch(() => ({ success: false, data: [] }))
			]);

			if (activeRes.success && Array.isArray(activeRes.data) && activeRes.data.length > 0) {
				activeSOS = activeRes.data[0];
			} else {
				activeSOS = null;
			}
			if (histRes.success && Array.isArray(histRes.data)) {
				sosHistory = histRes.data;
			}
			if (profRes.success && profRes.data) {
				safetyProfile = profRes.data;
			}
			if (ordersRes.success && Array.isArray(ordersRes.data) && ordersRes.data.length > 0) {
				activeOrderId = ordersRes.data[0].id;
			}
		} catch {
			// graceful fallback
		} finally {
			loading = false;
		}
	}

	async function resolveSOS(targetStatus: 'resolved' | 'false_alarm' = 'resolved') {
		if (!activeSOS) return;
		resolving = true;
		try {
			const res = await api.post(`/logistics/drivers/sos/${activeSOS.id}/resolve`, {
				status: targetStatus
			});
			if (res.success) {
				toast.success(
					targetStatus === 'false_alarm'
						? t('sos_marked_as_false_alarm_and_closed')
						: t('sos_alert_resolved_and_closed')
				);
				activeSOS = null;
				selectedType = '';
				description = '';
				confirmingTrigger = false;
				await loadAll(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(t('failed_to_close_sos_alert'))
				);
			}
		} catch {
			toast.error(
				t('server_connection_error')
			);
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
			toast.error(
				t('please_select_an_emergency_type')
			);
			return;
		}
		triggering = true;
		await refreshGPSOnce();
		const coords = effectivePos;
		if (!coords) {
			triggering = false;
			toast.error(
				t('unable_to_determine_gps_location_please_enable_bro')
			);
			return;
		}
		try {
			const res = await api.post<SOSEvent>('/logistics/drivers/sos', {
				sos_type: selectedType,
				latitude: coords[0],
				longitude: coords[1],
				order_id: activeOrderId || undefined,
				description: description.trim() || undefined
			});
			if (res.success && res.data) {
				activeSOS = res.data;
				confirmingTrigger = false;
				toast.success(
					t('sos_alert_sent_help_is_on_the_way')
				);
				await loadAll(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(t('failed_to_send_sos_alert'))
				);
			}
		} catch {
			toast.error(t('server_error'));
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
	<title>{t('sos_emergency')} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<ShieldAlert class="w-6 h-6 text-rose-600" />
				<span>{t('sos_emergency_assistance')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{t('broadcast_an_instant_sos_alert_with_your_live_gps')}
			</p>
		</div>
		{#if gpsPos}
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold self-start sm:self-auto">
				<Compass class="w-3.5 h-3.5 mr-1" />
				{t('live_gps_locked')}
			</Badge>
		{:else if effectivePos}
			<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-xs font-bold self-start sm:self-auto">
				<Compass class="w-3.5 h-3.5 mr-1" />
				{t('last_known_gps')}
			</Badge>
		{/if}
	</div>

	<!-- Active Order Alert in SOS -->
	{#if activeOrderId}
		<div class="p-4 rounded-2xl bg-gradient-to-r from-amber-500/10 via-rose-500/10 to-amber-500/10 border-2 border-amber-400 dark:border-amber-600 flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-xs animate-in fade-in duration-150">
			<div class="flex items-center gap-3">
				<div class="w-10 h-10 rounded-2xl bg-amber-500 text-white flex items-center justify-center shrink-0 shadow-md shadow-amber-500/20">
					<Package class="w-5 h-5" />
				</div>
				<div>
					<h3 class="text-xs sm:text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<span>{i18n.isBangla ? 'আপনার কাছে একটি ডেলিভারি অর্ডার রয়েছে' : 'You have an active delivery order'}</span>
						<span class="px-2 py-0.5 rounded-full text-[10px] font-black bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-300">
							Action Needed
						</span>
					</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla
							? 'অসুস্থতা বা দুর্ঘটনার কারণে আপনি ডেলিভারি সম্পন্ন করতে না পারলে সরাসরি নিকটবর্তী সহকর্মীকে হ্যান্ডওভার করুন।'
							: 'If unable to complete delivery due to incident, instantly hand it over to a nearby colleague.'}
					</p>
				</div>
			</div>
			<Button
				class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs gap-1.5 shrink-0 shadow-xs cursor-pointer"
				onclick={() => (showSosHandoverModal = true)}
			>
				<Handshake class="w-4 h-4" />
				<span>{i18n.isBangla ? 'সহকর্মীকে হ্যান্ডওভার দিন' : 'Handover to Colleague'}</span>
			</Button>
		</div>
	{/if}

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-rose-500 border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if activeSOS && (activeSOS.status === 'active' || activeSOS.status === 'acknowledged')}
		{@const st = sosStatusBadge(activeSOS.status)}
		<div class="bg-rose-50 rounded-2xl border border-rose-200 p-6 space-y-5">
			<div class="text-center space-y-2">
				<ShieldAlert class="w-14 h-14 text-rose-500 mx-auto animate-pulse" />
				<div class="flex items-center justify-center gap-2">
					<h2 class="text-lg font-black text-rose-900">
						{t('sos_alert_active')}
					</h2>
					<Badge class="text-xs font-bold {st.cls}">{st.text}</Badge>
				</div>
				<p class="text-xs text-rose-700 max-w-lg mx-auto">
					{activeSOS.status === 'acknowledged'
						? t('our_safety_dispatch_team_has_acknowledged_your_ale')
						: t('our_safety_control_room_and_emergency_response_tea')}
				</p>

				<div class="flex flex-wrap items-center justify-center gap-3 text-xs text-rose-700 font-semibold pt-1">
					<span class="px-2.5 py-1 rounded-full bg-white border border-rose-200">
						{sosTypeLabel(activeSOS.sos_type)}
					</span>
					<span class="inline-flex items-center gap-1 font-mono font-bold">
						<MapPin class="w-3.5 h-3.5" />
						{(activeSOS.latitude ?? 0).toFixed(4)}, {(activeSOS.longitude ?? 0).toFixed(4)}
					</span>
				</div>
				{#if activeSOS.description}
					<p class="text-xs text-rose-800 bg-white/80 rounded-xl px-3 py-2 border border-rose-200/80 max-w-md mx-auto">
						"{activeSOS.description}"
					</p>
				{/if}
			</div>

			<div class="rounded-2xl overflow-hidden border border-rose-200">
				<LeafletMap
					center={[activeSOS.latitude, activeSOS.longitude]}
					zoom={15}
					markers={activeMapMarkers}
					height="h-60"
					fitBounds={false}
				/>
			</div>

			<div class="flex flex-col sm:flex-row items-center justify-center gap-3">
				<a href="tel:999" class="w-full sm:w-auto">
					<Button class="bg-rose-600 hover:bg-rose-700 text-white w-full sm:w-auto px-6 h-11 rounded-xl text-xs font-bold cursor-pointer">
						<Phone class="w-4 h-4 mr-2" />
						{t('call_999')}
					</Button>
				</a>
				{#if safetyProfile?.sos_contact_phone}
					<a href="tel:{safetyProfile.sos_contact_phone}" class="w-full sm:w-auto">
						<Button variant="outline" class="border-rose-200 bg-white hover:bg-rose-100 text-rose-800 w-full sm:w-auto px-5 h-11 rounded-xl text-xs font-bold cursor-pointer">
							<Phone class="w-4 h-4 mr-2" />
							{safetyProfile.sos_contact_name || (t('emergency_contact'))}
						</Button>
					</a>
				{/if}
				<Button
					variant="outline"
					class="border-emerald-300 bg-white hover:bg-emerald-50 text-emerald-800 w-full sm:w-auto px-5 h-11 rounded-xl text-xs font-bold cursor-pointer"
					onclick={() => resolveSOS('resolved')}
					disabled={resolving}
				>
					<CheckCircle2 class="w-4 h-4 mr-2 text-emerald-600" />
					{resolving
						? t('closing')
						: t('i_am_safe_now')}
				</Button>
				<Button
					variant="ghost"
					class="text-rose-700 hover:bg-rose-100 w-full sm:w-auto px-4 h-11 rounded-xl text-xs font-bold cursor-pointer"
					onclick={() => resolveSOS('false_alarm')}
					disabled={resolving}
				>
					<XCircle class="w-4 h-4 mr-1.5" />
					{t('false_alarm')}
				</Button>
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
			<!-- SOS Trigger Form -->
			<div class="lg:col-span-2 bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5 shadow-xs">
				<h2 class="text-base font-bold text-slate-900">
					{t('select_emergency_type')}
				</h2>

				<div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
					{#each SOS_TYPES as sos}
						{@const SosIcon = sos.icon}
						<button
							type="button"
							class="p-4 rounded-xl border text-center transition-all cursor-pointer {selectedType === sos.value
								? 'border-rose-400 bg-rose-50 ring-2 ring-rose-200/60'
								: 'border-slate-200/80 bg-white hover:border-slate-300'}"
							onclick={() => {
								selectedType = sos.value;
								confirmingTrigger = false;
							}}
						>
							<div class="w-10 h-10 rounded-full {sos.color} mx-auto flex items-center justify-center mb-2">
								<SosIcon class="w-5 h-5 text-white" />
							</div>
							<span class="text-xs font-bold text-slate-800">{sos.label}</span>
						</button>
					{/each}
				</div>

				<div class="space-y-1.5">
					<label for="sos_desc" class="text-xs font-bold text-slate-700">
						{t('details_optional')}
					</label>
					<textarea
						id="sos_desc"
						bind:value={description}
						class="w-full px-3 py-2 rounded-xl border border-slate-200/80 text-xs resize-none focus:outline-none focus:ring-2 focus:ring-rose-300"
						rows="3"
						placeholder={t('briefly_describe_what_happened')}
					></textarea>
				</div>

				{#if confirmingTrigger}
					<div class="p-4 rounded-xl bg-rose-50 border border-rose-200 space-y-3">
						<p class="text-xs font-bold text-rose-900">
							{t('confirm_sending_a_live_sos_emergency_alert_with_yo')}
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
								{t('yes_send_sos_now')}
							</Button>
							<Button
								variant="outline"
								onclick={() => (confirmingTrigger = false)}
								disabled={triggering}
								class="h-11 rounded-xl border-slate-200/80 text-xs font-bold cursor-pointer"
							>
								{t('cancel')}
							</Button>
						</div>
					</div>
				{:else}
					<Button
						onclick={() => {
							if (!selectedType) {
								toast.error(
									t('please_select_an_emergency_type')
								);
								return;
							}
							confirmingTrigger = true;
						}}
						class="w-full h-12 bg-rose-600 hover:bg-rose-700 text-white text-sm font-bold rounded-xl cursor-pointer"
						disabled={!selectedType}
					>
						<ShieldAlert class="w-5 h-5 mr-2" />
						{t('send_sos_alert')}
					</Button>
				{/if}
			</div>

			<!-- Right Column: Saved Emergency Contact + Hotlines -->
			<div class="space-y-4">
				<div class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3 shadow-xs">
					<div class="flex items-center justify-between">
						<h3 class="text-xs font-black text-slate-900 uppercase tracking-wider flex items-center gap-1.5">
							<UserCheck class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('personal_emergency_contact_142')}</span>
						</h3>
						<a href="/rider/profile" class="text-[11px] font-bold text-[#5B4DFF] hover:underline">
							{t('edit')}
						</a>
					</div>
					{#if safetyProfile?.sos_contact_phone}
						<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 space-y-1">
							<p class="text-sm font-bold text-slate-900">
								{safetyProfile.sos_contact_name || (t('emergency_contact'))}
							</p>
							<p class="text-xs font-mono text-slate-600">{safetyProfile.sos_contact_phone}</p>
						</div>
						<a href="tel:{safetyProfile.sos_contact_phone}" class="block">
							<Button variant="outline" size="sm" class="w-full rounded-xl border-slate-200/80 text-xs font-bold cursor-pointer">
								<Phone class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
								{t('call_emergency_contact')}
							</Button>
						</a>
					{:else}
						<p class="text-xs text-slate-500">
							{t('no_emergency_contact_saved_yet_add_a_trusted_conta')}
						</p>
						<a href="/rider/profile" class="block">
							<Button variant="outline" size="sm" class="w-full rounded-xl border-slate-200/80 text-xs font-bold cursor-pointer">
								{t('add_emergency_contact')}
							</Button>
						</a>
					{/if}
				</div>

				<div class="bg-amber-50 rounded-2xl border border-amber-200 p-5 space-y-2.5">
					<div class="flex items-center gap-2">
						<AlertTriangle class="w-4 h-4 text-amber-600 shrink-0" />
						<p class="text-xs font-black text-amber-900 uppercase tracking-wider">
							{t('emergency_hotlines')}
						</p>
					</div>
					<div class="space-y-1.5 text-xs text-amber-800">
						<p class="flex items-center justify-between">
							<span>{t('national_emergency')}</span>
							<a href="tel:999" class="font-mono font-black underline">
								{t('999')}
							</a>
						</p>
						<p class="flex items-center justify-between">
							<span>{t('fire_service')}</span>
							<a href="tel:16163" class="font-mono font-black underline">
								{t('16163')}
							</a>
						</p>
						<p class="flex items-center justify-between">
							<span>{t('kazi_rider_support')}</span>
							<a href="tel:16216" class="font-mono font-black underline">
								{t('16216')}
							</a>
						</p>
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- SOS Safety History (Real `driver_sos_events` DB table) -->
	<div class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3 shadow-xs">
		<div class="flex items-center justify-between">
			<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
				<History class="w-4 h-4 text-rose-500" />
				<span>{t('safety_incident_history')}</span>
			</h2>
			<span class="text-[11px] font-semibold text-slate-400">
				{formatNumber(sosHistory.length)} {t('records')}
			</span>
		</div>

		{#if sosHistory.length === 0}
			<p class="text-xs text-slate-500 py-4 text-center">
				{t('no_past_sos_incidents_recorded_ride_safe')}
			</p>
		{:else}
			<div class="divide-y divide-slate-100">
				{#each sosHistory as ev (ev.id)}
					{@const st = sosStatusBadge(ev.status)}
					<div class="py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs">
						<div class="space-y-0.5 min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="font-bold text-slate-900">{sosTypeLabel(ev.sos_type)}</span>
								<Badge class="text-[10px] font-bold {st.cls}">{st.text}</Badge>
								<span class="text-[11px] text-slate-400 font-mono">
									{new Date(ev.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
								</span>
							</div>
							{#if ev.description}
								<p class="text-slate-600 truncate">{ev.description}</p>
							{/if}
						</div>
						<span class="text-[11px] font-mono text-slate-500 shrink-0 inline-flex items-center gap-1">
							<MapPin class="w-3 h-3 text-rose-500" />
							{ev.latitude.toFixed(4)}, {ev.longitude.toFixed(4)}
						</span>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</div>

<!-- Emergency Handover Modal -->
<EmergencyHandoverModal
	activeOrder={{ id: activeOrderId }}
	isOpen={showSosHandoverModal}
	onClose={() => (showSosHandoverModal = false)}
	onHandoverComplete={() => {
		activeOrderId = '';
		showSosHandoverModal = false;
		loadAll(true);
	}}
/>
