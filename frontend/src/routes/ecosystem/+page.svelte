<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Lock, Unlock, Zap, Leaf, Thermometer, Truck, Boxes, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let lockers = $state<any[]>([]);
	let myBookings = $state<any[]>([]);
	let ecosystem = $state<any>(null);
	let wholesale = $state<any[]>([]);

	let unlockPin = $state('');
	let iotDeviceId = $state('COLD-CHAIN-BOX-09');
	let iotTemp = $state('4.2');
	let evDistKm = $state(6.5);

	onMount(loadAll);

	async function loadAll() {
		const [lRes, eRes, wRes, bRes] = await Promise.all([
			api.get<{ lockers: any[] }>('/lockers').catch(() => null),
			api.get<any>('/iot/ecosystem').catch(() => null),
			api.get<{ offers: any[] }>('/b2b/wholesale').catch(() => null),
			auth.isLoggedIn ? api.get<{ bookings: any[] }>('/lockers/my-bookings').catch(() => null) : null
		]);
		if (lRes?.success && lRes.data?.lockers) lockers = lRes.data.lockers;
		if (eRes?.success && eRes.data) ecosystem = eRes.data;
		if (wRes?.success && wRes.data?.offers) wholesale = wRes.data.offers;
		if (bRes?.success && bRes.data?.bookings) myBookings = bRes.data.bookings;
	}

	async function bookLocker(lockerId: string) {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'লকার বুক করতে লগইন করুন' : 'Sign in to book a locker');
			return;
		}
		const res = await api.post<any>('/lockers/book', { locker_id: lockerId });
		if (res.success && res.data?.pickup_pin) {
			unlockPin = res.data.pickup_pin;
			toast.success(`Locker PIN: ${res.data.pickup_pin}`);
			await loadAll();
		}
	}

	async function unlockLocker() {
		if (!unlockPin.trim()) return;
		const res = await api.post('/lockers/unlock', { pickup_pin: unlockPin.trim() });
		if (res.success) {
			toast.success(isBn ? 'স্মার্ট লকার আনলক হয়েছে!' : 'Smart Locker compartment unlocked!');
			unlockPin = '';
			await loadAll();
		} else {
			toast.error(res.message || 'Invalid PIN');
		}
	}

	async function logIoTTelemetry() {
		if (!auth.isLoggedIn) {
			toast.info('Sign in to send telemetry');
			return;
		}
		const res = await api.post('/iot/events', {
			device_type: 'cold_chain',
			device_id: iotDeviceId,
			event_type: 'temperature_reading',
			payload: { temp_c: Number(iotTemp), unit: 'C' },
			action_taken: Number(iotTemp) > 8 ? 'thermal_alert_triggered' : 'cold_chain_ok'
		});
		if (res.success) {
			toast.success('IoT cold-chain telemetry recorded!');
			await loadAll();
		}
	}

	async function logCarbonTrip() {
		if (!auth.isLoggedIn) {
			toast.info('Sign in to log EV trip');
			return;
		}
		const res = await api.post<any>('/iot/carbon', { distance_km: Number(evDistKm), vehicle_type: 'ev_bike' });
		if (res.success) {
			toast.success(`Logged EV delivery (${res.data?.carbon_grams}g CO2)!`);
			await loadAll();
		}
	}

	async function buyWholesale(offer: any) {
		if (!auth.isLoggedIn) {
			toast.info('Sign in to place B2B wholesale order');
			return;
		}
		const res = await api.post('/b2b/wholesale/orders', { offer_id: offer.id, quantity_kg: offer.min_order_kg });
		if (res.success) {
			toast.success(`Ordered ${offer.min_order_kg}kg of ${offer.product_name}!`);
			await loadAll();
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'স্মার্ট লকার, EV ফ্লিট, IoT ও B2B হোলসেল | KAZI' : 'Smart Lockers, EV Fleet, IoT & Wholesale | KAZI'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-8 px-4 py-8 sm:px-6">
	<div class="rounded-3xl bg-gradient-to-br from-emerald-950 via-slate-900 to-indigo-950 p-6 text-white shadow-xl sm:p-8">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div>
				<Badge class="border-emerald-400/30 bg-emerald-500/20 text-emerald-300">Smart City & Green Logistics • Phase 8</Badge>
				<h1 class="mt-2 text-2xl font-black sm:text-3xl">
					{isBn ? 'স্মার্ট পার্সেল লকার, EV ব্যাটারি সোয়াপ, IoT ও B2B হোলসেল' : 'Smart Parcel Lockers, EV Swap Hubs, IoT Cold-Chain & B2B Wholesale'}
				</h1>
			</div>
			<div class="flex gap-2">
				<a href="/verify" class="rounded-xl bg-amber-500 px-4 py-2 text-xs font-extrabold text-slate-950 hover:bg-amber-400">SHA-256 Verify QR</a>
				<a href="/showcase-3d" class="rounded-xl bg-white/10 px-4 py-2 text-xs font-bold hover:bg-white/20">3D / AR Showroom</a>
			</div>
		</div>
	</div>

	<!-- Smart Parcel Lockers -->
	<section class="rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
		<div class="flex flex-wrap items-center justify-between gap-3 mb-4">
			<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
				<Lock class="h-5 w-5 text-indigo-600" /> {isBn ? 'কন্টাক্টলেস স্মার্ট পার্সেল লকার' : 'Contactless Smart Parcel Lockers'}
			</h2>
			<div class="flex gap-2">
				<Input bind:value={unlockPin} placeholder="Enter 6-digit PIN" class="w-40 text-xs font-mono" />
				<Button size="sm" class="bg-emerald-600 text-white" onclick={unlockLocker}><Unlock class="mr-1 h-3.5 w-3.5" /> Unlock</Button>
			</div>
		</div>
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
			{#each lockers as l (l.id)}
				<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4">
					<div class="flex items-center justify-between">
						<Badge class="bg-emerald-100 text-emerald-800">{l.status}</Badge>
						<span class="font-mono text-[11px] text-slate-500">{l.locker_code}</span>
					</div>
					<h3 class="mt-2 font-extrabold text-slate-900">{l.location_name}</h3>
					<p class="text-xs text-slate-500">{l.zone_name} • {l.available_compartments}/{l.total_compartments} slots free</p>
					<Button size="sm" class="mt-3 w-full bg-indigo-600 text-xs text-white" onclick={() => bookLocker(l.id)}>Reserve Locker & Get PIN</Button>
				</div>
			{/each}
		</div>
		{#if myBookings.length > 0}
			<div class="mt-4 flex flex-wrap gap-2">
				{#each myBookings as bk (bk.id)}
					<Badge variant="outline" class="font-mono text-xs">{bk.locker_code} • PIN: <b>{bk.pickup_pin}</b> ({bk.status})</Badge>
				{/each}
			</div>
		{/if}
	</section>

	<!-- EV Swap Stations & Cold-Chain IoT -->
	<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
			<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
				<Zap class="h-5 w-5 text-emerald-600" /> {isBn ? 'EV ব্যাটারি সোয়াপ ও কার্বন লেজার' : 'EV Swap Hubs & Carbon Credit Ledger'}
			</h2>
			{#if ecosystem?.carbon}
				<div class="grid grid-cols-3 gap-2 rounded-2xl bg-emerald-50 p-3 text-center text-xs">
					<div><p class="text-slate-500">EV Trips</p><p class="text-lg font-black text-emerald-800">{formatNumber(ecosystem.carbon.ev_trips)}</p></div>
					<div><p class="text-slate-500">Total Dist</p><p class="text-lg font-black text-emerald-800">{ecosystem.carbon.total_dist_km} km</p></div>
					<div><p class="text-slate-500">CO2 Logged</p><p class="text-lg font-black text-emerald-800">{formatNumber(ecosystem.carbon.total_grams_co2)} g</p></div>
				</div>
			{/if}
			<div class="space-y-2">
				{#each ecosystem?.ev_stations || [] as st (st.id)}
					<div class="flex items-center justify-between rounded-xl bg-slate-50 px-3.5 py-2.5 text-xs">
						<div>
							<p class="font-bold text-slate-900">{st.station_name}</p>
							<p class="text-slate-500">{st.available_batteries}/{st.total_slots} charged batteries ready</p>
						</div>
						<span class="font-extrabold text-emerald-700">{formatPrice(Math.round(st.price_per_swap_paisa / 100))}/swap</span>
					</div>
				{/each}
			</div>
			<div class="flex items-center gap-2 border-t border-slate-100 pt-3">
				<Input type="number" bind:value={evDistKm} class="w-28 text-xs" />
				<Button size="sm" class="bg-emerald-600 text-white" onclick={logCarbonTrip}><Leaf class="mr-1 h-3.5 w-3.5" /> Log EV Trip</Button>
			</div>
		</section>

		<section class="space-y-4 rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
			<h2 class="flex items-center gap-2 text-lg font-extrabold text-slate-900">
				<Thermometer class="h-5 w-5 text-cyan-600" /> {isBn ? 'কোল্ড-চেইন ও অটোনোমাস IoT টেলিমেট্রি' : 'Cold-Chain & Autonomous IoT Telemetry'}
			</h2>
			<div class="flex gap-2">
				<Input bind:value={iotDeviceId} placeholder="Device ID" class="text-xs" />
				<Input bind:value={iotTemp} placeholder="Temp C" class="w-24 text-xs" />
				<Button size="sm" class="bg-cyan-600 text-white" onclick={logIoTTelemetry}>Log Reading</Button>
			</div>
			<div class="max-h-56 space-y-2 overflow-y-auto">
				{#each ecosystem?.iot_events || [] as ev (ev.id)}
					<div class="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2 text-xs">
						<div>
							<p class="font-bold text-slate-900">{ev.device_type} • {ev.device_id}</p>
							<p class="text-[11px] text-slate-500">{ev.event_type} → {ev.action_taken}</p>
						</div>
						<Badge class="bg-cyan-50 text-cyan-800"><CheckCircle2 class="mr-1 h-3 w-3" /> Live</Badge>
					</div>
				{/each}
			</div>
		</section>
	</div>

	<!-- B2B Wholesale -->
	<section class="rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
		<h2 class="mb-4 flex items-center gap-2 text-lg font-extrabold text-slate-900">
			<Truck class="h-5 w-5 text-amber-600" /> {isBn ? 'B2B প্রডিউসার-টু-রিটেইলার হোলসেল মার্কেটপ্লেস' : 'B2B Producer-to-Retailer Direct Wholesale'}
		</h2>
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
			{#each wholesale as w (w.id)}
				<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4">
					<Badge variant="outline" class="text-[10px]">{w.origin_region} • {w.category}</Badge>
					<h3 class="mt-2 font-extrabold text-slate-900">{isBn && w.product_name_bn ? w.product_name_bn : w.product_name}</h3>
					<p class="text-xs text-slate-500">{w.producer_name} • {w.available_kg} kg stock</p>
					<div class="mt-3 flex items-center justify-between">
						<span class="text-sm font-black text-emerald-700">{formatPrice(Math.round(w.unit_price_paisa / 100))}/kg</span>
						<Button size="sm" class="bg-amber-500 text-slate-950 hover:bg-amber-400" onclick={() => buyWholesale(w)}>
							<Boxes class="mr-1 h-3.5 w-3.5" /> Order {w.min_order_kg}kg
						</Button>
					</div>
				</div>
			{/each}
		</div>
	</section>
</div>
