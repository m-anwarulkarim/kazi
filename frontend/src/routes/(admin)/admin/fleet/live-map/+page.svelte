<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		MapPin,
		Bike,
		RefreshCw,
		Radio,
		Star,
		Activity,
		Users,
		CheckCircle2,
		Clock
	} from 'lucide-svelte';

	interface DriverItem {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		total_deliveries: number;
		current_location?: { lat: number; lng: number } | null;
		last_location_update?: string;
		user?: { full_name?: string; phone?: string };
	}

	let loading = $state(true);
	let drivers = $state<DriverItem[]>([]);
	let statusFilter = $state<'all' | 'online' | 'busy' | 'offline'>('all');
	let autoRefresh = $state(true);
	let timer: ReturnType<typeof setInterval> | null = null;

	let filteredDrivers = $derived(
		statusFilter === 'all'
			? drivers
			: drivers.filter((d) => (d.status || '').toLowerCase() === statusFilter)
	);

	let onlineCount = $derived(drivers.filter((d) => d.status === 'online').length);
	let busyCount = $derived(drivers.filter((d) => d.status === 'busy').length);
	let offlineCount = $derived(drivers.filter((d) => d.status === 'offline').length);

	// Fallback Dhaka coordinates distributed smoothly if a seeded driver has no GPS ping yet
	const DHAKA_SLOTS: [number, number][] = [
		[23.7465, 90.3742],
		[23.7925, 90.4078],
		[23.8103, 90.4125],
		[23.7516, 90.3915],
		[23.8759, 90.3795],
		[23.7639, 90.4256]
	];

	let mapMarkers = $derived<MapMarker[]>(
		filteredDrivers.map((d, idx) => {
			const hasRealLoc = d.current_location && (d.current_location.lat !== 0 || d.current_location.lng !== 0);
			const [lat, lng] = hasRealLoc
				? [d.current_location!.lat, d.current_location!.lng]
				: DHAKA_SLOTS[idx % DHAKA_SLOTS.length];
			const name = d.user?.full_name || `রাইডার #${d.id.slice(0, 6)}`;
			const color =
				d.status === 'online' ? '#10B981' : d.status === 'busy' ? '#F59E0B' : '#64748B';
			const statusLabel =
				d.status === 'online' ? 'অনলাইন' : d.status === 'busy' ? 'অর্ডারে ব্যস্ত' : 'অফলাইন';
			return {
				id: d.id,
				lat,
				lng,
				kind: 'rider',
				color,
				label: `${name} (${statusLabel})`,
				popup: `<div style="font-size:12px;min-width:170px;">
					<div style="font-weight:700;margin-bottom:4px;">${name}</div>
					<div>স্ট্যাটাস: <b>${statusLabel}</b></div>
					<div>গাড়ি: ${d.vehicle_type || 'bike'} ${d.vehicle_number ? `(${d.vehicle_number})` : ''}</div>
					<div>ফোন: ${d.user?.phone || 'N/A'}</div>
					<div>রেটিং: ⭐ ${(d.rating_avg || 5).toFixed(1)} | ট্রিপ: ${d.total_deliveries || 0}</div>
					<div style="color:#64748b;font-size:10px;margin-top:4px;">${hasRealLoc ? 'লাইভ GPS' : 'সর্বশেষ জোন'} (${lat.toFixed(4)}, ${lng.toFixed(4)})</div>
				</div>`
			};
		})
	);

	async function loadFleet() {
		try {
			loading = true;
			const res = await api.get<DriverItem[]>('/admin/fleet/drivers');
			if (res.success && Array.isArray(res.data)) {
				drivers = res.data;
			}
		} catch (err) {
			toast.error('রাইডার ফ্লিট ডাটা লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadFleet();
		timer = setInterval(() => {
			if (autoRefresh) loadFleet();
		}, 15000);
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
	});
</script>

<svelte:head>
	<title>লাইভ ফ্লিট ম্যাপ | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<MapPin class="w-7 h-7 text-[#5B4DFF]" />
				<span>লাইভ ফ্লিট জিপিএস ট্র্যাকিং (Fleet Live Map)</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				PostGIS ও Leaflet সমন্বিত রিয়েল-টাইম রাইডার অবস্থান ও ডেলিভারি ফ্লিট মনিটরিং
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-semibold px-3 py-1">
				<Radio class="w-3.5 h-3.5 mr-1 animate-pulse" />
				{onlineCount} অনলাইন · {busyCount} ব্যস্ত
			</Badge>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl text-xs"
				onclick={() => (autoRefresh = !autoRefresh)}
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" />
				অটো-রিফ্রেশ: {autoRefresh ? 'চালু' : 'বন্ধ'}
			</Button>
			<Button
				variant="outline"
				size="icon"
				class="h-9 w-9 rounded-xl border-slate-200"
				onclick={loadFleet}
				disabled={loading}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- KPI Row -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">মোট রাইডার</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white">{drivers.length}</p>
				</div>
				<Users class="w-7 h-7 text-[#5B4DFF]" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-emerald-200/80 bg-emerald-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-emerald-700 font-medium">অনলাইন ফ্রি</p>
					<p class="text-2xl font-black text-emerald-700">{onlineCount}</p>
				</div>
				<CheckCircle2 class="w-7 h-7 text-emerald-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-amber-700 font-medium">ডেলিভারিতে ব্যস্ত</p>
					<p class="text-2xl font-black text-amber-700">{busyCount}</p>
				</div>
				<Bike class="w-7 h-7 text-amber-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">অফলাইন</p>
					<p class="text-2xl font-black text-slate-700 dark:text-slate-300">{offlineCount}</p>
				</div>
				<Activity class="w-7 h-7 text-slate-400" />
			</CardContent>
		</Card>
	</div>

	<!-- Filter Pills -->
	<div class="flex items-center gap-2 flex-wrap">
		{#each [
			{ id: 'all', label: `সব (${drivers.length})` },
			{ id: 'online', label: `অনলাইন (${onlineCount})` },
			{ id: 'busy', label: `ব্যস্ত (${busyCount})` },
			{ id: 'offline', label: `অফলাইন (${offlineCount})` }
		] as tab}
			<button
				type="button"
				onclick={() => (statusFilter = tab.id as any)}
				class="px-3.5 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer {statusFilter === tab.id
					? 'bg-[#5B4DFF] text-white shadow-sm'
					: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 hover:bg-slate-50'}"
			>
				{tab.label}
			</button>
		{/each}
	</div>

	<!-- Real Leaflet Live Fleet Map -->
	<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs">
		<CardContent class="p-3">
			<LeafletMap
				center={[23.7771, 90.3994]}
				zoom={12}
				markers={mapMarkers}
				height="h-[460px]"
				fitBounds={mapMarkers.length > 1}
			/>
		</CardContent>
	</Card>

	<!-- Fleet Table -->
	<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
		<CardHeader class="border-b border-slate-100 pb-4">
			<CardTitle class="text-base font-bold">ফ্লিট রাইডার তালিকা ({filteredDrivers.length})</CardTitle>
		</CardHeader>
		<CardContent class="p-0 overflow-x-auto">
			<Table.Root>
				<Table.TableHeader>
					<Table.TableRow class="bg-slate-50/70">
						<Table.TableHead class="text-xs font-bold">রাইডার</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">বাহন ও নম্বর</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">স্ট্যাটাস</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">রেটিং</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">ট্রিপ</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">GPS অবস্থান</Table.TableHead>
					</Table.TableRow>
				</Table.TableHeader>
				<Table.TableBody>
					{#if filteredDrivers.length === 0}
						<Table.TableRow>
							<Table.TableCell colspan={6} class="text-center py-8 text-sm text-slate-400">
								কোনো রাইডার পাওয়া যায়নি
							</Table.TableCell>
						</Table.TableRow>
					{:else}
						{#each filteredDrivers as d}
							<Table.TableRow>
								<Table.TableCell>
									<div class="font-bold text-xs text-slate-900 dark:text-white">{d.user?.full_name || `রাইডার #${d.id.slice(0, 6)}`}</div>
									<div class="text-[11px] text-slate-500">{d.user?.phone || '-'}</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs">
									<span class="capitalize font-semibold">{d.vehicle_type || 'bike'}</span>
									{#if d.vehicle_number}
										<span class="text-slate-400 ml-1">({d.vehicle_number})</span>
									{/if}
								</Table.TableCell>
								<Table.TableCell>
									<Badge class={d.status === 'online'
										? 'bg-emerald-100 text-emerald-700'
										: d.status === 'busy'
											? 'bg-amber-100 text-amber-700'
											: 'bg-slate-100 text-slate-600'}>
										{d.status === 'online' ? 'অনলাইন' : d.status === 'busy' ? 'ব্যস্ত' : 'অফলাইন'}
									</Badge>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-semibold">
									<span class="inline-flex items-center gap-1">
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
										{(d.rating_avg || 5).toFixed(1)}
									</span>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-bold">{d.total_deliveries || 0}</Table.TableCell>
								<Table.TableCell class="text-[11px] font-mono text-slate-500">
									{#if d.current_location && (d.current_location.lat !== 0 || d.current_location.lng !== 0)}
										{d.current_location.lat.toFixed(4)}, {d.current_location.lng.toFixed(4)}
									{:else}
										অপেক্ষমাণ
									{/if}
								</Table.TableCell>
							</Table.TableRow>
						{/each}
					{/if}
				</Table.TableBody>
			</Table.Root>
		</CardContent>
	</Card>
</div>
