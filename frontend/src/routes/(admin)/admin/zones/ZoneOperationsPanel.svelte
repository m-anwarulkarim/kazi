<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import LeafletMap, {
		type MapCircle,
		type MapMarker,
		type MapPolygon
	} from '$lib/components/map/leaflet-map.svelte';
	import { toast } from 'svelte-sonner';
	import {
		X,
		Compass,
		MapPin,
		ShieldAlert,
		CheckCircle2,
		Ban,
		Plus,
		Trash2,
		Loader2,
		Sparkles,
		Bike,
		RotateCcw,
		Save,
		Shapes,
		CircleDot,
		Users
	} from 'lucide-svelte';

	export interface ManagedZone {
		id: string;
		city_id: string;
		city_name: string;
		name: string;
		type: string;
		is_active: boolean;
		lat?: number | null;
		lng?: number | null;
		avg_radius_km?: number;
		boundary_geojson?: string;
		return_point_count?: number;
		excluded_count?: number;
		included_count?: number;
	}

	interface PostcodeRule {
		id: string;
		postcode: string;
		address_label: string;
		rule_type: 'auto' | 'include' | 'exclude';
		reason: string;
		lat?: number;
		lng?: number;
	}

	interface AssignedDriver {
		driver_id: string;
		name: string;
		phone: string;
		vehicle_type: string;
		is_online: boolean;
		status: string;
	}

	interface ReturnPoint {
		id: string;
		zone_id: string;
		name: string;
		name_bn: string;
		lat: number;
		lng: number;
		capacity: number;
		is_active: boolean;
		assigned_drivers: AssignedDriver[];
	}

	interface ZoneDriver {
		id: string;
		name: string;
		phone: string;
		vehicle_type: string;
		is_online: boolean;
		in_this_zone: boolean;
		return_point_id?: string | null;
		return_point_name?: string;
	}

	let {
		zone,
		onClose,
		onUpdated
	}: {
		zone: ManagedZone;
		onClose: () => void;
		onUpdated: () => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let activeTab = $state<'boundary' | 'postcodes' | 'return_points'>('return_points');

	// Boundary Editor State
	let drawMode = $state<'circle' | 'polygon'>('circle');
	let circleRadiusKm = $state(2.5);
	let circleCenter = $state<[number, number]>([23.7808, 90.4]);
	let polygonPoints = $state<[number, number][]>([]);
	let savingBoundary = $state(false);

	// Postcode Rules State
	let rules = $state<PostcodeRule[]>([]);
	let loadingRules = $state(false);
	let grabbingPostcodes = $state(false);
	let newPostcode = $state('');
	let newLabel = $state('');
	let newRuleType = $state<'exclude' | 'include'>('exclude');
	let newReason = $state('');
	let savingRule = $state(false);

	// Return Points & Drivers State
	let returnPoints = $state<ReturnPoint[]>([]);
	let loadingPoints = $state(false);
	let genCount = $state(4);
	let genRatio = $state(0.5);
	let generatingPoints = $state(false);

	let zoneDrivers = $state<ZoneDriver[]>([]);
	let assigningPointId = $state<string | null>(null);
	let selectedDriverIds = $state<string[]>([]);
	let savingDrivers = $state(false);

	function parseGeoJSONPolygon(raw?: string): [number, number][] {
		if (!raw) return [];
		try {
			const g = JSON.parse(raw);
			const ring = g?.type === 'Polygon' ? g.coordinates?.[0] : g?.type === 'MultiPolygon' ? g.coordinates?.[0]?.[0] : null;
			if (!Array.isArray(ring)) return [];
			const pts: [number, number][] = [];
			for (const c of ring) {
				if (Array.isArray(c) && c.length >= 2 && Number.isFinite(c[0]) && Number.isFinite(c[1])) {
					pts.push([Number(c[1]), Number(c[0])]);
				}
			}
			// Drop closing duplicate vertex for editing
			if (pts.length > 3 && pts[0][0] === pts[pts.length - 1][0] && pts[0][1] === pts[pts.length - 1][1]) {
				pts.pop();
			}
			return pts;
		} catch {
			return [];
		}
	}

	async function loadAllData(z: ManagedZone) {
		circleCenter = [z.lat || 23.7808, z.lng || 90.4];
		circleRadiusKm = Math.max(0.5, Number(z.avg_radius_km || 2.0));
		const parsed = parseGeoJSONPolygon(z.boundary_geojson);
		polygonPoints = parsed;
		drawMode = parsed.length >= 3 && parsed.length <= 20 ? 'polygon' : 'circle';

		loadingRules = true;
		loadingPoints = true;
		try {
			const [rRes, rpRes, dRes] = await Promise.all([
				api.get<PostcodeRule[]>(`/admin/platform/zones/${z.id}/postcode-rules`),
				api.get<ReturnPoint[]>(`/admin/platform/zones/${z.id}/return-points`),
				api.get<ZoneDriver[]>(`/admin/platform/zones/${z.id}/drivers`)
			]);
			if (rRes.success && Array.isArray(rRes.data)) rules = rRes.data;
			if (rpRes.success && Array.isArray(rpRes.data)) returnPoints = rpRes.data;
			if (dRes.success && Array.isArray(dRes.data)) zoneDrivers = dRes.data;
		} catch {
			toast.error(isBn ? 'জোন ডাটা লোড করতে সমস্যা হয়েছে' : 'Failed to load zone details');
		} finally {
			loadingRules = false;
			loadingPoints = false;
		}
	}

	$effect(() => {
		if (zone?.id) {
			loadAllData(zone);
		}
	});

	// Map Overlays
	let mapPolygons = $derived.by<MapPolygon[]>(() => {
		if (activeTab === 'boundary' && drawMode === 'polygon' && polygonPoints.length >= 3) {
			return [
				{
					id: 'draft-poly',
					points: polygonPoints,
					color: '#00EB79',
					fillColor: '#00EB79',
					fillOpacity: 0.22
				}
			];
		}
		const saved = parseGeoJSONPolygon(zone.boundary_geojson);
		if (saved.length >= 3 && !(activeTab === 'boundary' && drawMode === 'circle')) {
			return [
				{
					id: `zone-${zone.id}`,
					points: saved,
					color: '#10B981',
					fillColor: '#10B981',
					fillOpacity: 0.16
				}
			];
		}
		return [];
	});

	let mapCircles = $derived.by<MapCircle[]>(() => {
		if (activeTab === 'boundary' && drawMode === 'circle') {
			return [
				{
					id: 'draft-circle',
					lat: circleCenter[0],
					lng: circleCenter[1],
					radius: circleRadiusKm * 1000,
					color: '#00EB79',
					fillColor: '#00EB79',
					fillOpacity: 0.2
				},
				{
					id: 'mid-radius-ring',
					lat: circleCenter[0],
					lng: circleCenter[1],
					radius: circleRadiusKm * genRatio * 1000,
					color: '#F59E0B',
					fillColor: '#F59E0B',
					fillOpacity: 0.04
				}
			];
		}
		return [];
	});

	let mapMarkers = $derived.by<MapMarker[]>(() => {
		const out: MapMarker[] = [];

		// Polygon vertex markers while drawing
		if (activeTab === 'boundary' && drawMode === 'polygon') {
			polygonPoints.forEach(([lat, lng], idx) => {
				out.push({
					id: `v-${idx}`,
					lat,
					lng,
					label: `P${idx + 1}`,
					kind: 'pin',
					color: '#0EA5E9',
					draggable: true
				});
			});
		}

		// Draggable Return Point markers
		for (const rp of returnPoints) {
			const count = rp.assigned_drivers?.length ?? 0;
			out.push({
				id: `rp-${rp.id}`,
				lat: rp.lat,
				lng: rp.lng,
				label: `${rp.name} (${count})`,
				popup: `<strong>${rp.name}</strong><br/>Assigned riders: ${count}<br/><em>Drag pin to move</em>`,
				kind: 'rider',
				color: '#F59E0B',
				draggable: true
			});
		}

		// Excluded postcode pins (red)
		for (const rule of rules) {
			if (rule.rule_type === 'exclude' && rule.lat && rule.lng) {
				out.push({
					id: `ex-${rule.id}`,
					lat: rule.lat,
					lng: rule.lng,
					label: `Excluded: ${rule.postcode}`,
					popup: `<strong>Excluded: ${rule.postcode}</strong><br/>${rule.reason || ''}`,
					kind: 'hot',
					color: '#EF4444'
				});
			}
		}

		return out;
	});

	function handleMapClick(lat: number, lng: number) {
		if (activeTab !== 'boundary') return;
		if (drawMode === 'circle') {
			circleCenter = [lat, lng];
		} else {
			polygonPoints = [...polygonPoints, [lat, lng]];
		}
	}

	async function handleMarkerDragEnd(id: string, lat: number, lng: number) {
		if (id.startsWith('v-')) {
			const idx = Number(id.slice(2));
			if (Number.isInteger(idx) && idx >= 0 && idx < polygonPoints.length) {
				const copy = [...polygonPoints];
				copy[idx] = [lat, lng];
				polygonPoints = copy;
			}
			return;
		}
		if (id.startsWith('rp-')) {
			const pointId = id.slice(3);
			try {
				const res = await api.put(`/admin/platform/return-points/${pointId}`, { lat, lng });
				if (res.success) {
					returnPoints = returnPoints.map((p) => (p.id === pointId ? { ...p, lat, lng } : p));
					toast.success(isBn ? 'রিটার্ন পয়েন্টের অবস্থান আপডেট হয়েছে' : 'Return point moved & saved');
				}
			} catch {
				toast.error(isBn ? 'পিন মুভ করতে সমস্যা হয়েছে' : 'Failed to save new pin location');
			}
		}
	}

	async function saveBoundary() {
		savingBoundary = true;
		try {
			const payload: Record<string, any> =
				drawMode === 'polygon'
					? {
							boundary_type: 'polygon',
							coordinates: polygonPoints.map(([lat, lng]) => [lng, lat])
						}
					: {
							boundary_type: 'circle',
							lat: circleCenter[0],
							lng: circleCenter[1],
							radius_km: circleRadiusKm
						};
			if (drawMode === 'polygon' && polygonPoints.length < 3) {
				toast.error(isBn ? 'পলিগন আঁকতে কমপক্ষে ৩টি পয়েন্ট ক্লিক করুন' : 'Click at least 3 points on the map for a polygon');
				savingBoundary = false;
				return;
			}
			const res = await api.put(`/admin/platform/zones/${zone.id}`, payload);
			if (res.success) {
				toast.success(isBn ? 'জোনের বাউন্ডারি সেভ হয়েছে' : 'Zone boundary updated');
				onUpdated();
			} else {
				toast.error(res.message || 'Failed to update boundary');
			}
		} finally {
			savingBoundary = false;
		}
	}

	async function grabPostcodes() {
		grabbingPostcodes = true;
		try {
			const res = await api.post<any>(`/admin/platform/zones/${zone.id}/grab-postcodes`, {});
			if (res.success && res.data) {
				rules = res.data.rules || [];
				toast.success(
					isBn
						? `${res.data.inserted}টি নতুন পোস্টকোড/এলাকা পাওয়া গেছে`
						: `Grabbed ${res.data.inserted} new postcodes/areas`
				);
				onUpdated();
			}
		} catch {
			toast.error(isBn ? 'পোস্টকোড গ্র্যাব করতে সমস্যা হয়েছে' : 'Failed to grab postcodes');
		} finally {
			grabbingPostcodes = false;
		}
	}

	async function addPostcodeRule() {
		if (!newPostcode.trim()) {
			toast.error(isBn ? 'পোস্টকোড বা এলাকার নাম লিখুন' : 'Enter a postcode or area name');
			return;
		}
		savingRule = true;
		try {
			const res = await api.post<PostcodeRule>(`/admin/platform/zones/${zone.id}/postcode-rules`, {
				postcode: newPostcode.trim(),
				address_label: newLabel.trim(),
				rule_type: newRuleType,
				reason: newReason.trim()
			});
			if (res.success && res.data) {
				const idx = rules.findIndex((r) => r.id === res.data!.id || r.postcode === res.data!.postcode);
				if (idx >= 0) {
					rules = rules.map((r, i) => (i === idx ? res.data! : r));
				} else {
					rules = [res.data, ...rules];
				}
				newPostcode = '';
				newLabel = '';
				newReason = '';
				toast.success(isBn ? 'পোস্টকোড রুল সেভ হয়েছে' : 'Postcode rule saved');
				onUpdated();
			}
		} finally {
			savingRule = false;
		}
	}

	async function toggleRuleType(rule: PostcodeRule, target: 'include' | 'exclude' | 'auto') {
		const res = await api.post<PostcodeRule>(`/admin/platform/zones/${zone.id}/postcode-rules`, {
			postcode: rule.postcode,
			address_label: rule.address_label,
			rule_type: target,
			reason: rule.reason
		});
		if (res.success && res.data) {
			rules = rules.map((r) => (r.id === rule.id ? res.data! : r));
			toast.success(`${rule.postcode} → ${target.toUpperCase()}`);
			onUpdated();
		}
	}

	async function deleteRule(ruleId: string) {
		const res = await api.delete(`/admin/platform/zones/${zone.id}/postcode-rules/${ruleId}`);
		if (res.success) {
			rules = rules.filter((r) => r.id !== ruleId);
			onUpdated();
		}
	}

	async function generate360Points() {
		generatingPoints = true;
		try {
			const res = await api.post<any>(`/admin/platform/zones/${zone.id}/return-points/generate`, {
				count: genCount,
				radius_ratio: genRatio,
				capacity: 6,
				replace_existing: true
			});
			if (res.success && res.data) {
				returnPoints = res.data.return_points || [];
				toast.success(
					isBn
						? `${genCount}টি ৩৬০° রিটার্ন পয়েন্ট তৈরি হয়েছে (${res.data.target_radius_km} কিমি মিড-রেডিয়াস)`
						: `Generated ${genCount} return points at ${res.data.target_radius_km} km mid-radius`
				);
				onUpdated();
			}
		} finally {
			generatingPoints = false;
		}
	}

	async function deleteReturnPoint(pointId: string) {
		const res = await api.delete(`/admin/platform/return-points/${pointId}`);
		if (res.success) {
			returnPoints = returnPoints.filter((p) => p.id !== pointId);
			toast.success(isBn ? 'রিটার্ন পয়েন্ট ডিলিট হয়েছে' : 'Return point deleted');
			onUpdated();
		}
	}

	function openAssignDrivers(rp: ReturnPoint) {
		assigningPointId = rp.id;
		selectedDriverIds = (rp.assigned_drivers || []).map((d) => d.driver_id);
	}

	function toggleDriverSelection(id: string) {
		if (selectedDriverIds.includes(id)) {
			selectedDriverIds = selectedDriverIds.filter((x) => x !== id);
		} else {
			selectedDriverIds = [...selectedDriverIds, id];
		}
	}

	async function saveDriverAssignments() {
		if (!assigningPointId) return;
		savingDrivers = true;
		try {
			const res = await api.post<ReturnPoint[]>(
				`/admin/platform/return-points/${assigningPointId}/drivers`,
				{ driver_ids: selectedDriverIds }
			);
			if (res.success && Array.isArray(res.data)) {
				returnPoints = res.data;
				assigningPointId = null;
				toast.success(isBn ? 'ড্রাইভার অ্যাসাইনমেন্ট সেভ হয়েছে' : 'Drivers assigned to return point');
				onUpdated();
			}
		} finally {
			savingDrivers = false;
		}
	}
</script>

<div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-center justify-center p-2 sm:p-5">
	<div
		class="w-full max-w-6xl h-[94dvh] sm:h-auto sm:max-h-[92vh] rounded-2xl sm:rounded-3xl border border-border bg-background shadow-2xl flex flex-col overflow-hidden"
	>
		<!-- Top Bar -->
		<div class="px-4 sm:px-5 py-3.5 sm:py-4 border-b border-border flex items-center justify-between gap-3 bg-card">
			<div class="min-w-0">
				<div class="flex items-center gap-2 flex-wrap">
					<h2 class="text-base sm:text-lg font-extrabold text-foreground truncate">
						{zone.name}
					</h2>
					<Badge variant="outline" class="text-[11px]">{zone.city_name}</Badge>
					<Badge class="bg-primary/15 text-primary border-primary/30 text-[11px]">
						{zone.avg_radius_km ? `${zone.avg_radius_km} km avg radius` : zone.type}
					</Badge>
				</div>
				<p class="text-xs text-muted-foreground mt-0.5">
					{isBn
						? 'বাউন্ডারি ড্রয়িং, পোস্টকোড Include/Exclude, ৩৬০° ড্র্যাগেবল রিটার্ন পয়েন্ট ও ড্রাইভার অ্যাসাইনমেন্ট'
						: 'Polygon/Circle Boundary, Postcode Include/Exclude, 360° Draggable Return Points & Driver Assignment'}
				</p>
			</div>

			<button
				type="button"
				onclick={onClose}
				class="w-9 h-9 rounded-full border border-border bg-background hover:bg-muted flex items-center justify-center cursor-pointer shrink-0"
				aria-label="Close"
			>
				<X class="w-4 h-4" />
			</button>
		</div>

		<!-- Tabs -->
		<div class="px-5 pt-3 border-b border-border bg-card/50 flex items-center gap-2 overflow-x-auto no-scrollbar">
			<button
				type="button"
				onclick={() => (activeTab = 'return_points')}
				class="px-3.5 py-2 text-xs font-bold border-b-2 transition-colors flex items-center gap-1.5 whitespace-nowrap cursor-pointer {activeTab ===
				'return_points'
					? 'border-primary text-primary'
					: 'border-transparent text-muted-foreground hover:text-foreground'}"
			>
				<Compass class="w-3.5 h-3.5" />
				<span>{isBn ? '৩৬০° রিটার্ন পয়েন্ট ও ড্রাইভার' : '360° Return Points & Drivers'} ({returnPoints.length})</span>
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'postcodes')}
				class="px-3.5 py-2 text-xs font-bold border-b-2 transition-colors flex items-center gap-1.5 whitespace-nowrap cursor-pointer {activeTab ===
				'postcodes'
					? 'border-primary text-primary'
					: 'border-transparent text-muted-foreground hover:text-foreground'}"
			>
				<ShieldAlert class="w-3.5 h-3.5" />
				<span>{isBn ? 'পোস্টকোড Include / Exclude' : 'Postcodes Include / Exclude'} ({rules.length})</span>
			</button>

			<button
				type="button"
				onclick={() => (activeTab = 'boundary')}
				class="px-3.5 py-2 text-xs font-bold border-b-2 transition-colors flex items-center gap-1.5 whitespace-nowrap cursor-pointer {activeTab ===
				'boundary'
					? 'border-primary text-primary'
					: 'border-transparent text-muted-foreground hover:text-foreground'}"
			>
				<Shapes class="w-3.5 h-3.5" />
				<span>{isBn ? 'ম্যাপ বাউন্ডারি (Polygon / Circle)' : 'Map Boundary (Polygon / Circle)'}</span>
			</button>
		</div>

		<!-- Body: Split Map + Controls -->
		<div class="flex-1 overflow-y-auto p-3.5 sm:p-5 grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
			<!-- Left Interactive Map (7 cols) -->
			<div class="lg:col-span-7 space-y-2.5">
				<LeafletMap
					center={[zone.lat || 23.7808, zone.lng || 90.4]}
					zoom={13}
					markers={mapMarkers}
					circles={mapCircles}
					polygons={mapPolygons}
					fitBounds={activeTab !== 'boundary'}
					height="h-[260px] sm:h-[420px] lg:h-[460px]"
					onMapClick={handleMapClick}
					onMarkerDragEnd={handleMarkerDragEnd}
				/>
				<div class="flex items-center justify-between gap-2 text-[11px] text-muted-foreground px-1 flex-wrap">
					<span>
						{#if activeTab === 'boundary'}
							{drawMode === 'polygon'
								? isBn
									? 'ম্যাপে ক্লিক করে পলিগনের পয়েন্ট বসান এবং পিন ড্র্যাগ করে এডিট করুন'
									: 'Click map to add polygon vertices; drag blue pins to adjust'
								: isBn
									? 'ম্যাপে ক্লিক করে সার্কেলের সেন্টার পরিবর্তন করুন'
									: 'Click map to reposition the circle center'}
						{:else}
							{isBn
								? 'টিপ: যেকোনো কমলা রিটার্ন পয়েন্ট পিন মাউস দিয়ে ড্র্যাগ করে মুভ করলে সাথে সাথে সেভ হবে!'
								: 'Tip: Drag any amber Return Point pin directly on the map to reposition & auto-save!'}
						{/if}
					</span>
				</div>
			</div>

			<!-- Right Controls Panel (5 cols) -->
			<div class="lg:col-span-5 space-y-4">
				{#if activeTab === 'return_points'}
					<!-- 360° Mid-Radius Auto Generator -->
					<div class="rounded-2xl border border-border bg-card p-4 space-y-3">
						<div class="flex items-center justify-between">
							<h3 class="text-sm font-bold text-foreground flex items-center gap-1.5">
								<Sparkles class="w-4 h-4 text-primary" />
								{isBn ? '৩৬০° অটো রিটার্ন পয়েন্ট জেনারেটর' : '360° Auto Return Point Generator'}
							</h3>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<label class="space-y-1 text-xs">
								<span class="font-semibold text-muted-foreground">
									{isBn ? 'পয়েন্ট সংখ্যা' : 'Number of Points'}
								</span>
								<select
									bind:value={genCount}
									class="w-full h-9 px-2.5 rounded-xl border border-border bg-background text-xs font-semibold"
								>
									<option value={3}>3 points (120°)</option>
									<option value={4}>4 points (90°)</option>
									<option value={5}>5 points (72°)</option>
									<option value={6}>6 points (60°)</option>
									<option value={8}>8 points (45°)</option>
								</select>
							</label>

							<label class="space-y-1 text-xs">
								<span class="font-semibold text-muted-foreground">
									{isBn ? 'মিড-রেডিয়াস (%)' : 'Mid-Radius Ratio'} ({Math.round(genRatio * 100)}%)
								</span>
								<input
									type="range"
									min="0.25"
									max="0.85"
									step="0.05"
									bind:value={genRatio}
									class="w-full accent-primary mt-2"
								/>
							</label>
						</div>

						<Button
							onclick={generate360Points}
							disabled={generatingPoints}
							class="w-full bg-primary hover:bg-primary/90 text-primary-foreground rounded-xl text-xs font-bold cursor-pointer"
						>
							{#if generatingPoints}
								<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							{:else}
								<Compass class="w-3.5 h-3.5 mr-1.5" />
							{/if}
							{isBn ? '৩৬০° রিটার্ন পয়েন্ট তৈরি করুন' : 'Generate 360° Mid-Radius Points'}
						</Button>
					</div>

					<!-- Return Points List + Driver Assignment -->
					<div class="space-y-2.5">
						<h4 class="text-xs font-bold uppercase tracking-wider text-muted-foreground">
							{isBn ? 'অ্যাক্টিভ রিটার্ন পয়েন্টস' : 'Active Return Points'} ({returnPoints.length})
						</h4>

						{#if loadingPoints}
							<div class="py-8 text-center text-xs text-muted-foreground">Loading...</div>
						{:else if returnPoints.length === 0}
							<div class="rounded-2xl border border-dashed border-border p-6 text-center text-xs text-muted-foreground">
								{isBn
									? 'এখনো কোনো রিটার্ন পয়েন্ট নেই। উপরের বাটন ক্লিক করে ৩৬০° পয়েন্ট তৈরি করুন।'
									: 'No return points yet. Click Generate above to place 360° mid-radius points.'}
							</div>
						{:else}
							{#each returnPoints as rp (rp.id)}
								<div class="rounded-2xl border border-border bg-card p-3 space-y-2">
									<div class="flex items-start justify-between gap-2">
										<div class="min-w-0">
											<p class="text-xs font-bold text-foreground truncate">{rp.name}</p>
											<p class="text-[10px] text-muted-foreground font-mono">
												{rp.lat.toFixed(5)}, {rp.lng.toFixed(5)}
											</p>
										</div>
										<div class="flex items-center gap-1 shrink-0">
											<Button
												size="sm"
												variant="outline"
												onclick={() => openAssignDrivers(rp)}
												class="h-7 px-2.5 text-[11px] rounded-lg cursor-pointer"
											>
												<Users class="w-3 h-3 mr-1" />
												{isBn ? 'ড্রাইভার' : 'Drivers'} ({rp.assigned_drivers?.length || 0})
											</Button>
											<button
												type="button"
												onclick={() => deleteReturnPoint(rp.id)}
												class="w-7 h-7 rounded-lg text-muted-foreground hover:text-destructive hover:bg-destructive/10 flex items-center justify-center cursor-pointer"
												aria-label="Delete return point"
											>
												<Trash2 class="w-3.5 h-3.5" />
											</button>
										</div>
									</div>

									{#if rp.assigned_drivers?.length > 0}
										<div class="flex flex-wrap gap-1">
											{#each rp.assigned_drivers as d (d.driver_id)}
												<span
													class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-primary/10 text-primary border border-primary/25"
												>
													<Bike class="w-2.5 h-2.5" />
													{d.name}
												</span>
											{/each}
										</div>
									{/if}

									{#if assigningPointId === rp.id}
										<div class="pt-2 mt-2 border-t border-border space-y-2">
											<p class="text-[11px] font-bold text-foreground">
												{isBn ? 'এই পয়েন্টের জন্য ড্রাইভার সিলেক্ট করুন:' : 'Select riders for this Return Point:'}
											</p>
											<div class="max-h-40 overflow-y-auto space-y-1 pr-1">
												{#each zoneDrivers as d (d.id)}
													{@const checked = selectedDriverIds.includes(d.id)}
													<label
														class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-xl border text-xs cursor-pointer {checked
															? 'border-primary bg-primary/10'
															: 'border-border bg-background hover:bg-muted/50'}"
													>
														<div class="flex items-center gap-2 min-w-0">
															<input
																type="checkbox"
																{checked}
																onchange={() => toggleDriverSelection(d.id)}
																class="accent-primary"
															/>
															<span class="font-semibold truncate">{d.name}</span>
															{#if d.is_online}
																<span class="w-2 h-2 rounded-full bg-emerald-500 shrink-0"></span>
															{/if}
														</div>
														<span class="text-[10px] text-muted-foreground shrink-0">
															{d.return_point_name || d.vehicle_type}
														</span>
													</label>
												{/each}
											</div>
											<div class="flex items-center justify-end gap-2">
												<Button
													size="sm"
													variant="ghost"
													onclick={() => (assigningPointId = null)}
													class="h-7 text-xs cursor-pointer"
												>
													{isBn ? 'বাতিল' : 'Cancel'}
												</Button>
												<Button
													size="sm"
													onclick={saveDriverAssignments}
													disabled={savingDrivers}
													class="h-7 text-xs bg-primary text-primary-foreground cursor-pointer"
												>
													{savingDrivers ? 'Saving...' : isBn ? 'অ্যাসাইন সেভ' : 'Save Assignment'}
												</Button>
											</div>
										</div>
									{/if}
								</div>
							{/each}
						{/if}
					</div>
				{:else if activeTab === 'postcodes'}
					<!-- Auto-Grab + Manual Include / Exclude -->
					<div class="rounded-2xl border border-border bg-card p-4 space-y-3">
						<div class="flex items-center justify-between gap-2">
							<h3 class="text-sm font-bold text-foreground">
								{isBn ? 'পোস্টকোড ও অ্যাড্রেস কন্ট্রোল' : 'Postcode & Address Rules'}
							</h3>
							<Button
								size="sm"
								variant="outline"
								onclick={grabPostcodes}
								disabled={grabbingPostcodes}
								class="h-8 text-xs rounded-xl cursor-pointer"
							>
								{#if grabbingPostcodes}
									<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
								{:else}
									<MapPin class="w-3.5 h-3.5 mr-1 text-primary" />
								{/if}
								{isBn ? 'অটো গ্র্যাব করুন' : 'Auto-Grab Postcodes'}
							</Button>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
							<input
								type="text"
								bind:value={newPostcode}
								placeholder={isBn ? 'পোস্টকোড (যেমন E1 6AN / 1212)' : 'Postcode (e.g. E1 6AN / 1212)'}
								class="h-9 px-3 rounded-xl border border-border bg-background text-xs"
							/>
							<select
								bind:value={newRuleType}
								class="h-9 px-2.5 rounded-xl border border-border bg-background text-xs font-semibold"
							>
								<option value="exclude">{isBn ? 'Exclude (বাদ দিন)' : 'Exclude (Block)'}</option>
								<option value="include">{isBn ? 'Include (বর্ডার যোগ)' : 'Include (Border Override)'}</option>
							</select>
						</div>
						<input
							type="text"
							bind:value={newReason}
							placeholder={isBn ? 'কারণ (যেমন: হাই ট্রাফিক / ডেঞ্জারাস রোড / বর্ডার এরিয়া)' : 'Reason (e.g. High traffic / Unsafe at night / Border postcode)'}
							class="w-full h-9 px-3 rounded-xl border border-border bg-background text-xs"
						/>
						<Button
							size="sm"
							onclick={addPostcodeRule}
							disabled={savingRule}
							class="w-full h-9 rounded-xl bg-primary text-primary-foreground text-xs font-bold cursor-pointer"
						>
							<Plus class="w-3.5 h-3.5 mr-1" />
							{isBn ? 'রুল যোগ করুন' : 'Add Postcode Rule'}
						</Button>
					</div>

					<!-- Rules List -->
					<div class="space-y-2 max-h-[300px] overflow-y-auto pr-1">
						{#if loadingRules}
							<div class="py-6 text-center text-xs text-muted-foreground">Loading...</div>
						{:else if rules.length === 0}
							<div class="rounded-2xl border border-dashed border-border p-6 text-center text-xs text-muted-foreground">
								{isBn
									? 'কোনো পোস্টকোড নেই। “অটো গ্র্যাব করুন” ক্লিক করে এই জোনের সব পোস্টকোড আনুন।'
									: 'No postcodes listed yet. Click "Auto-Grab Postcodes" to pull areas inside this zone.'}
							</div>
						{:else}
							{#each rules as rule (rule.id)}
								<div class="rounded-xl border border-border bg-card px-3 py-2 flex items-center justify-between gap-2">
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											{#if rule.rule_type === 'exclude'}
												<X class="w-3 h-3 text-rose-500 shrink-0" />
											{/if}
											<span class="text-xs font-bold text-foreground">{rule.postcode}</span>
											<span
												class="px-1.5 py-0.5 rounded text-[9px] font-bold uppercase {rule.rule_type === 'exclude'
													? 'bg-rose-500/15 text-rose-500'
													: rule.rule_type === 'include'
														? 'bg-emerald-500/15 text-emerald-500'
														: 'bg-muted text-muted-foreground'}"
											>
												{rule.rule_type}
											</span>
										</div>
										{#if rule.reason || rule.address_label}
											<p class="text-[10px] text-muted-foreground truncate">
												{rule.reason || rule.address_label}
											</p>
										{/if}
									</div>
									<div class="flex items-center gap-1 shrink-0">
										{#if rule.rule_type !== 'exclude'}
											<button
												type="button"
												onclick={() => toggleRuleType(rule, 'exclude')}
												title="Exclude"
												class="px-2 py-1 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 text-rose-500 text-[10px] font-bold cursor-pointer flex items-center gap-0.5"
											>
												<Ban class="w-2.5 h-2.5" />
												Exclude
											</button>
										{:else}
											<button
												type="button"
												onclick={() => toggleRuleType(rule, 'include')}
												title="Include"
												class="px-2 py-1 rounded-lg bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-500 text-[10px] font-bold cursor-pointer flex items-center gap-0.5"
											>
												<CheckCircle2 class="w-2.5 h-2.5" />
												Include
											</button>
										{/if}
										<button
											type="button"
											onclick={() => deleteRule(rule.id)}
											class="w-6 h-6 rounded-lg text-muted-foreground hover:text-destructive flex items-center justify-center cursor-pointer"
											aria-label="Delete rule"
										>
											<Trash2 class="w-3 h-3" />
										</button>
									</div>
								</div>
							{/each}
						{/if}
					</div>
				{:else}
					<!-- Boundary Editor (Circle vs Custom Polygon) -->
					<div class="rounded-2xl border border-border bg-card p-4 space-y-4">
						<h3 class="text-sm font-bold text-foreground">
							{isBn ? 'বাউন্ডারি ড্রয়িং মোড' : 'Zone Boundary Drawing Mode'}
						</h3>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
							<button
								type="button"
								onclick={() => (drawMode = 'circle')}
								class="py-2.5 px-3 rounded-xl border text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer {drawMode ===
								'circle'
									? 'border-primary bg-primary/15 text-primary'
									: 'border-border bg-background text-muted-foreground'}"
							>
								<CircleDot class="w-4 h-4" />
								Circle (Radius)
							</button>
							<button
								type="button"
								onclick={() => (drawMode = 'polygon')}
								class="py-2.5 px-3 rounded-xl border text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer {drawMode ===
								'polygon'
									? 'border-primary bg-primary/15 text-primary'
									: 'border-border bg-background text-muted-foreground'}"
							>
								<Shapes class="w-4 h-4" />
								Custom Polygon
							</button>
						</div>

						{#if drawMode === 'circle'}
							<div class="space-y-2">
								<div class="flex items-center justify-between text-xs">
									<span class="font-semibold text-muted-foreground">
										{isBn ? 'সার্কেল রেডিয়াস' : 'Circle Radius'}
									</span>
									<span class="font-bold text-primary">
										{circleRadiusKm.toFixed(1)} km ({(circleRadiusKm * 0.621371).toFixed(2)} mi)
									</span>
								</div>
								<input
									type="range"
									min="0.5"
									max="15"
									step="0.5"
									bind:value={circleRadiusKm}
									class="w-full accent-primary"
								/>
								<p class="text-[11px] text-muted-foreground">
									{isBn
										? `মিড-রেডিয়াস রিটার্ন রিং: ${(circleRadiusKm * 0.5).toFixed(2)} কিমি (${(circleRadiusKm * 0.5 * 0.621371).toFixed(2)} মাইল)`
										: `50% Mid-radius return ring: ${(circleRadiusKm * 0.5).toFixed(2)} km (${(circleRadiusKm * 0.5 * 0.621371).toFixed(2)} mi)`}
								</p>
							</div>
						{:else}
							<div class="space-y-2.5">
								<p class="text-xs text-muted-foreground">
									{isBn
										? `ম্যাপে ক্লিক করে পলিগনের পয়েন্ট যোগ করুন। বর্তমান পয়েন্ট: ${polygonPoints.length}টি`
										: `Click on the map to add vertices. Current vertices: ${polygonPoints.length}`}
								</p>
								<div class="flex items-center gap-2">
									<Button
										size="sm"
										variant="outline"
										onclick={() => (polygonPoints = polygonPoints.slice(0, -1))}
										disabled={polygonPoints.length === 0}
										class="text-xs rounded-xl cursor-pointer"
									>
										<RotateCcw class="w-3.5 h-3.5 mr-1" />
										{isBn ? 'শেষ পয়েন্ট মুছুন' : 'Undo Last'}
									</Button>
									<Button
										size="sm"
										variant="outline"
										onclick={() => (polygonPoints = [])}
										disabled={polygonPoints.length === 0}
										class="text-xs rounded-xl text-destructive cursor-pointer"
									>
										<Trash2 class="w-3.5 h-3.5 mr-1" />
										{isBn ? 'সব মুছুন' : 'Clear'}
									</Button>
								</div>
							</div>
						{/if}

						<Button
							onclick={saveBoundary}
							disabled={savingBoundary}
							class="w-full bg-primary hover:bg-primary/90 text-primary-foreground rounded-xl text-xs font-bold cursor-pointer"
						>
							{#if savingBoundary}
								<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							{:else}
								<Save class="w-3.5 h-3.5 mr-1.5" />
							{/if}
							{isBn ? 'বাউন্ডারি PostGIS-এ সেভ করুন' : 'Save Boundary to PostGIS'}
						</Button>
					</div>
				{/if}
			</div>
		</div>
	</div>
</div>
