<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
import { showDesktopNotification } from '$lib/utils/desktop-notification';
	import {
		Package,
		MapPin,
		ArrowLeft,
		Phone,
		KeyRound,
		ShieldCheck,
		Copy,
		RefreshCw,
		Star,
		XCircle,
		CheckCircle2,
		Loader2
	} from 'lucide-svelte';

	const STEPS = $derived(
		i18n.isBangla
			? [
					{ key: 'placed', label: 'বুকিং হয়েছে' },
					{ key: 'rider_assigned', label: 'রাইডার নিশ্চিত' },
					{ key: 'picked_up', label: 'পিকআপ সম্পন্ন' },
					{ key: 'in_transit', label: 'পথে আছে' },
					{ key: 'delivered', label: 'ডেলিভারি সম্পন্ন' }
				]
			: [
					{ key: 'placed', label: 'Booked' },
					{ key: 'rider_assigned', label: 'Rider Assigned' },
					{ key: 'picked_up', label: 'Picked Up' },
					{ key: 'in_transit', label: 'In Transit' },
					{ key: 'delivered', label: 'Delivered' }
				]
	);

	let id = $derived(page.params.id);
	let parcel = $state<any>(null);
	let loading = $state(true);
	let cancelling = $state(false);
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	function stepIndex(status?: string): number {
		const idx = STEPS.findIndex((s) => s.key === status);
		return idx >= 0 ? idx : 0;
	}

	function formatBDT(paisa?: number): string {
		return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US');
	}

	let markers = $derived.by<MapMarker[]>(() => {
		if (!parcel) return [];
		const list: MapMarker[] = [
			...(Number(parcel.pickup_lat) && Number(parcel.pickup_lng)
				? [{ id: 'p', lat: Number(parcel.pickup_lat), lng: Number(parcel.pickup_lng), kind: 'restaurant' as const, label: t('otype_pickup') }]
				: []),
			...(Number(parcel.dropoff_lat) && Number(parcel.dropoff_lng)
				? [{ id: 'd', lat: Number(parcel.dropoff_lat), lng: Number(parcel.dropoff_lng), kind: 'customer' as const, label: t('dropoff') }]
				: [])
		];
		if (parcel.driver_lat && parcel.driver_lng) {
			list.push({
				id: 'rider',
				lat: Number(parcel.driver_lat),
				lng: Number(parcel.driver_lng),
				kind: 'rider',
				label: parcel.driver_name || (t('your_rider_159'))
			});
		}
		return list;
	});

	async function loadParcel(silent = false) {
		try {
			const res = await api.get(`/verticals/parcels/${id}`);
			if (res.success && res.data) {
				const prevStatus = parcel?.status ?? null;
				parcel = res.data;
				if (parcel.status && parcel.status !== prevStatus) {
					const statusTitles: Record<string, string> = {
						picked_up: t('parcel_picked_up'),
						in_transit: t('parcel_in_transit'),
						out_for_delivery: t('out_for_delivery'),
						delivered: t('parcel_delivered'),
						cancelled: t('parcel_cancelled'),
					};
					showDesktopNotification(
						statusTitles[parcel.status] ?? (t('parcel_update')),
						{ body: i18n.isBangla ? `স্ট্যাটাস: ${parcel.status}` : `Status: ${parcel.status}`, tag: `parcel-${parcel.id}` }
					);
				}
			}
		} catch {
			if (!silent) toast.error(t('failed_to_load_parcel_info'));
		} finally {
			loading = false;
		}
	}

	async function cancelParcel() {
		if (!parcel?.id) return;
		cancelling = true;
		try {
			const res = await api.post(`/verticals/parcels/${parcel.id}/cancel`, {
				reason: t('cancelled_by_sender')
			});
			if (res.success) {
				toast.success(t('parcel_cancelled'));
				await loadParcel(true);
			} else {
				toast.error(res.error || (t('could_not_cancel_parcel')));
			}
		} finally {
			cancelling = false;
		}
	}

	function copyCode(val: string, label: string) {
		navigator.clipboard?.writeText(val);
		toast.success(i18n.isBangla ? `${label} কপি হয়েছে: ${val}` : `${label} copied: ${val}`);
	}

	onMount(async () => {
		await loadParcel(true);
		pollTimer = setInterval(() => {
			if (parcel && parcel.status !== 'delivered' && parcel.status !== 'cancelled') {
				loadParcel(true);
			}
		}, 5000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head><title>{t('parcel_tracking')} {id} | KAZI</title></svelte:head>

<div class="max-w-4xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center justify-between">
		<a href="/parcel" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline">
			<ArrowLeft class="w-3.5 h-3.5" /> {t('back_to_parcel')}
		</a>
		<button
			type="button"
			onclick={() => loadParcel(false)}
			class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline cursor-pointer"
		>
			<RefreshCw class="w-3.5 h-3.5" /> {t('live_refresh')}
		</button>
	</div>

	{#if loading}
		<div class="py-16 text-center text-xs text-slate-400">
			<Loader2 class="w-7 h-7 animate-spin text-[#00EB79] mx-auto mb-2" />
			{t('loading_parcel_tracking')}
		</div>
	{:else if !parcel}
		<Card class="rounded-3xl p-10 text-center text-sm text-slate-500">
			{i18n.isBangla ? `পার্সেল #${id} পাওয়া যায়নি` : `Parcel #${id} not found`}
		</Card>
	{:else}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-5">
				<div class="flex items-center justify-between flex-wrap gap-3">
					<div>
						<h1 class="text-xl sm:text-2xl font-black flex items-center gap-2">
							<Package class="w-6 h-6 text-[#00EB79]" />
							<span>{t('parcel')} #{parcel.tracking_code}</span>
						</h1>
						<p class="text-xs text-slate-500 mt-0.5">
							{t('delivery_fee_label')} <b class="font-mono text-[#00EB79]">{formatBDT(parcel.delivery_fee)}</b>
							{#if Number(parcel.cod_amount) > 0}
								· {t('cod_collection')} <b class="font-mono text-amber-500">{formatBDT(parcel.cod_amount)}</b>
							{/if}
						</p>
					</div>
					<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 font-bold uppercase px-3 py-1">
						{parcel.status}
					</Badge>
				</div>

				{#if parcel.status !== 'cancelled'}
					<div class="grid grid-cols-5 gap-1.5 pt-1">
						{#each STEPS as step, idx}
							{@const active = stepIndex(parcel.status) >= idx}
							<div class="space-y-1">
								<div class="h-1.5 rounded-full {active ? 'bg-[#00EB79]' : 'bg-slate-200 dark:bg-white/10'}"></div>
								<p class="text-[10px] font-bold truncate {active ? 'text-[#00EB79]' : 'text-slate-400'}">
									{step.label}
								</p>
							</div>
						{/each}
					</div>
				{:else}
					<div class="p-3.5 rounded-2xl bg-rose-50 border border-rose-200 text-xs font-bold text-rose-600">
						{i18n.isBangla
							? `এই পার্সেলটি বাতিল করা হয়েছে ${parcel.cancel_reason ? `(${parcel.cancel_reason})` : ''}।`
							: `This parcel was cancelled ${parcel.cancel_reason ? `(${parcel.cancel_reason})` : ''}.`}
					</div>
				{/if}

				{#if (parcel.pickup_pin || parcel.delivery_otp) && parcel.status !== 'cancelled' && parcel.status !== 'delivered'}
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						{#if parcel.pickup_pin && (parcel.status === 'placed' || parcel.status === 'rider_assigned')}
							<div class="p-4 rounded-2xl bg-amber-50 border border-amber-200 flex items-center justify-between gap-2">
								<div>
									<p class="text-[11px] font-bold text-slate-700 flex items-center gap-1">
										<KeyRound class="w-3.5 h-3.5 text-amber-500" />
										{t('pickup_pin_for_sender')}
									</p>
									<p class="text-[10px] text-slate-500">
										{t('share_with_rider_during_pickup')}
									</p>
								</div>
								<button
									type="button"
									onclick={() => copyCode(parcel.pickup_pin, t('pickup_pin_160'))}
									class="px-3 py-1.5 rounded-xl bg-[#00EB79] text-[#04110D] font-mono font-black text-base tracking-[0.2em] flex items-center gap-1.5 cursor-pointer"
								>
									<span>{parcel.pickup_pin}</span>
									<Copy class="w-3.5 h-3.5" />
								</button>
							</div>
						{/if}

						{#if parcel.delivery_otp}
							<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 flex items-center justify-between gap-2">
								<div>
									<p class="text-[11px] font-bold text-slate-700 flex items-center gap-1">
										<ShieldCheck class="w-3.5 h-3.5 text-[#00EB79]" />
										{t('delivery_otp_for_receiver')}
									</p>
									<p class="text-[10px] text-slate-500">
										{t('share_with_rider_upon_delivery')}
									</p>
								</div>
								<button
									type="button"
									onclick={() => copyCode(parcel.delivery_otp, t('delivery_otp'))}
									class="px-3 py-1.5 rounded-xl bg-[#00EB79] text-[#04110D] font-mono font-black text-base tracking-[0.2em] flex items-center gap-1.5 cursor-pointer"
								>
									<span>{parcel.delivery_otp}</span>
									<Copy class="w-3.5 h-3.5" />
								</button>
							</div>
						{/if}
					</div>
				{/if}

				{#if parcel.driver_id}
					<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700 flex items-center justify-between gap-3">
						<div class="flex items-center gap-3">
							<div class="w-11 h-11 rounded-2xl bg-[#00EB79]/15 text-[#00EB79] font-black flex items-center justify-center">
								{(parcel.driver_name || 'R').charAt(0)}
							</div>
							<div>
								<p class="text-sm font-black text-slate-900 dark:text-white">
									{parcel.driver_name || (t('kazi_delivery_rider'))}
								</p>
								<p class="text-[11px] text-slate-500 flex items-center gap-1.5">
									<span class="uppercase font-bold">{parcel.driver_vehicle_type || 'bike'}</span>
									{#if parcel.driver_vehicle_number}
										<span>• {parcel.driver_vehicle_number}</span>
									{/if}
									{#if Number(parcel.driver_rating) > 0}
										<span class="inline-flex items-center gap-0.5 text-amber-500 font-bold">
											<Star class="w-3 h-3 fill-amber-400" /> {Number(parcel.driver_rating).toFixed(1)}
										</span>
									{/if}
								</p>
							</div>
						</div>
						{#if parcel.driver_phone}
							<a
								href="tel:{parcel.driver_phone}"
								class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black"
							>
								<Phone class="w-3.5 h-3.5" /> {t('call_rider')}
							</a>
						{/if}
					</div>
				{:else if parcel.status === 'placed'}
					<div class="p-4 rounded-2xl bg-amber-50 border border-amber-200 text-xs text-amber-700 dark:text-amber-300 flex items-center gap-2.5">
						<Loader2 class="w-4 h-4 animate-spin shrink-0" />
						<span>
							{t('pickup_request_sent_to_nearby_online_riders_rider')}
						</span>
					</div>
				{/if}

				{#if markers.length > 0}
				<LeafletMap
					center={[markers[0].lat, markers[0].lng]}
					zoom={13}
					{markers}
					polyline={markers.slice(0, 2).map((m) => [m.lat, m.lng])}
					height="h-72"
				/>
				{/if}

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs pt-1">
					<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700">
						<p class="font-bold text-slate-900 dark:text-white flex items-center gap-1">
							<MapPin class="w-3.5 h-3.5 text-[#00EB79]" /> {t('sender')} {parcel.sender_name}
						</p>
						<p class="text-slate-500 mt-1">{parcel.pickup_address} · {parcel.sender_phone}</p>
					</div>
					<div class="p-3.5 rounded-2xl bg-emerald-50/50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800/40">
						<p class="font-bold text-slate-900 dark:text-white flex items-center gap-1">
							<MapPin class="w-3.5 h-3.5 text-emerald-600" /> {t('receiver')} {parcel.receiver_name}
						</p>
						<p class="text-slate-500 mt-1">{parcel.dropoff_address} · {parcel.receiver_phone}</p>
					</div>
				</div>

				{#if parcel.status === 'placed' || parcel.status === 'rider_assigned'}
					<Button
						variant="outline"
						onclick={cancelParcel}
						disabled={cancelling}
						class="w-full h-10 rounded-xl border-rose-500/30 text-rose-500 hover:bg-rose-500/10 text-xs font-bold cursor-pointer"
					>
						<XCircle class="w-4 h-4 mr-1.5" />
						{cancelling
							? (t('cancelling'))
							: (t('cancel_parcel_booking'))}
					</Button>
				{:else if parcel.status === 'delivered'}
					<div class="p-3.5 rounded-2xl bg-emerald-50 border border-emerald-200 text-xs font-bold text-emerald-700 flex items-center gap-2">
						<CheckCircle2 class="w-4 h-4" />
						{t('parcel_delivered_safely_to_the_recipient')}
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
