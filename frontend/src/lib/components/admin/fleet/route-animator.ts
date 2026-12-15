import { fetchVpsRoute } from '$lib/utils/vps-map';
import type { InspectorActiveJob, RiderPlannedWaypoint } from './rider-inspector-types';

export interface RouteStopPoint {
	lat: number;
	lng: number;
	badge: string;
	label: string;
	sublabel?: string;
	kind: 'pickup' | 'dropoff' | 'waypoint';
	color: string;
}

export interface RouteLegSummary {
	totalDistanceKm: number;
	totalDurationMin: number;
	legs: Array<{ badge: string; label: string; distanceKm: number; durationMin: number }>;
}

export interface RouteAnimator {
	renderAndAnimate: (
		riderLat: number,
		riderLng: number,
		stops: RouteStopPoint[],
		opts?: { autoPlay?: boolean; onLegSummary?: (summary: RouteLegSummary) => void }
	) => Promise<void>;
	replay: () => void;
	clear: () => void;
	isPlaying: () => boolean;
}

const validCoord = (lat?: number | null, lng?: number | null) =>
	typeof lat === 'number' && typeof lng === 'number' && Number.isFinite(lat) && Number.isFinite(lng) && (lat !== 0 || lng !== 0);

const esc = (raw: string) =>
	String(raw || '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export function buildRiderRouteStops(
	activeJobs: InspectorActiveJob[] = [],
	plannedWaypoints: RiderPlannedWaypoint[] = []
): RouteStopPoint[] {
	const stops: RouteStopPoint[] = [];
	const sortedJobs = [...activeJobs].sort((a, b) => (a.route_sequence ?? 0) - (b.route_sequence ?? 0));

	sortedJobs.forEach((job, idx) => {
		const n = idx + 1;
		const st = (job.status || '').toLowerCase();
		const pickedUp = ['picked_up', 'on_the_way', 'in_transit', 'arrived_dropoff'].includes(st);
		const ref = job.order_number || job.ref || `Stop ${n}`;

		if (!pickedUp && validCoord(job.pickup_lat, job.pickup_lng)) {
			stops.push({
				lat: job.pickup_lat as number,
				lng: job.pickup_lng as number,
				badge: `${n}A`,
				label: job.pickup_label || job.merchant_name || 'Pickup',
				sublabel: `Pickup · ${ref}`,
				kind: 'pickup',
				color: '#4F46E5'
			});
		}
		if (validCoord(job.dropoff_lat, job.dropoff_lng)) {
			stops.push({
				lat: job.dropoff_lat as number,
				lng: job.dropoff_lng as number,
				badge: `${n}B`,
				label: job.dropoff_label || job.customer_name || 'Dropoff',
				sublabel: `Dropoff · ${ref}`,
				kind: 'dropoff',
				color: '#059669'
			});
		}
	});

	[...plannedWaypoints]
		.filter((w) => validCoord(w.lat, w.lng) && (w.status || 'pending') !== 'completed')
		.sort((a, b) => (a.sequence_order ?? 0) - (b.sequence_order ?? 0))
		.forEach((wp, idx) => {
			stops.push({
				lat: wp.lat,
				lng: wp.lng,
				badge: `W${idx + 1}`,
				label: wp.label || `Go-To Stop #${idx + 1}`,
				sublabel: wp.note ? `Go-To Pin · ${wp.note}` : 'Planned Go-To Pin',
				kind: 'waypoint',
				color: '#D97706'
			});
		});

	return stops;
}

function interpolatePath(path: [number, number][], progress: number): { pt: [number, number]; west: boolean } {
	if (path.length <= 1) return { pt: path[0] ?? [0, 0], west: false };
	const segLens: number[] = [];
	let totalLen = 0;
	for (let i = 1; i < path.length; i++) {
		const d = Math.hypot(path[i][0] - path[i - 1][0], path[i][1] - path[i - 1][1]);
		segLens.push(d);
		totalLen += d;
	}
	if (totalLen <= 1e-12) return { pt: path[path.length - 1], west: false };
	const target = Math.max(0, Math.min(1, progress)) * totalLen;
	let acc = 0;
	for (let i = 0; i < segLens.length; i++) {
		const seg = segLens[i];
		if (acc + seg >= target || i === segLens.length - 1) {
			const frac = seg > 1e-12 ? (target - acc) / seg : 0;
			const [a, b] = [path[i], path[i + 1]];
			return { pt: [a[0] + (b[0] - a[0]) * frac, a[1] + (b[1] - a[1]) * frac], west: b[1] < a[1] };
		}
		acc += seg;
	}
	return { pt: path[path.length - 1], west: false };
}

export function createRouteAnimator(L: any, map: any, layer: any): RouteAnimator {
	let rafId: number | null = null;
	let gen = 0;
	let fullPath: [number, number][] = [];
	let bikeMarker: any = null;
	let playing = false;

	function stopAnimation() {
		if (rafId !== null) {
			cancelAnimationFrame(rafId);
			rafId = null;
		}
		playing = false;
		if (bikeMarker && layer) {
			try { layer.removeLayer(bikeMarker); } catch { /* ignore */ }
			bikeMarker = null;
		}
	}

	function buildBikeIcon(west: boolean) {
		const flip = west ? 'scaleX(-1)' : 'scaleX(1)';
		return L.divIcon({
			className: 'kazi-route-anim-bike',
			html: `<div style="position:relative;width:36px;height:36px;display:flex;align-items:center;justify-content:center;pointer-events:none;">
				<span style="position:absolute;inset:-4px;border-radius:9999px;background:rgba(16,185,129,0.35);animation:kazi-target-ping 1.2s cubic-bezier(0,0,0.2,1) infinite;"></span>
				<div style="position:relative;width:34px;height:34px;border-radius:9999px;background:linear-gradient(135deg,#10b981,#4f46e5);border:2.5px solid #fff;box-shadow:0 4px 14px rgba(79,70,229,0.55);display:flex;align-items:center;justify-content:center;color:#fff;">
					<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" style="transform:${flip};"><circle cx="18.5" cy="17.5" r="3.5"/><circle cx="5.5" cy="17.5" r="3.5"/><circle cx="15" cy="5" r="1"/><path d="M12 17.5V14l-3-3 4-3 2 3h2"/></svg>
				</div></div>`,
			iconSize: [36, 36],
			iconAnchor: [18, 18]
		});
	}

	function replay() {
		stopAnimation();
		if (!L || !map || !layer || fullPath.length < 2) return;
		playing = true;
		let lastWest = false;
		bikeMarker = L.marker(fullPath[0], { icon: buildBikeIcon(false), interactive: false, zIndexOffset: 980 }).addTo(layer);
		const durationMs = Math.min(9000, Math.max(2600, fullPath.length * 45));
		const startTs = performance.now();
		const tick = (now: number) => {
			if (!playing || !bikeMarker) return;
			const raw = Math.min(1, (now - startTs) / durationMs);
			const eased = raw < 0.5 ? 2 * raw * raw : 1 - Math.pow(-2 * raw + 2, 2) / 2;
			const { pt, west } = interpolatePath(fullPath, eased);
			bikeMarker.setLatLng(pt);
			if (west !== lastWest) {
				lastWest = west;
				bikeMarker.setIcon(buildBikeIcon(west));
			}
			if (raw < 1) rafId = requestAnimationFrame(tick);
			else { playing = false; rafId = null; }
		};
		rafId = requestAnimationFrame(tick);
	}

	function clear() {
		gen++;
		stopAnimation();
		fullPath = [];
		if (layer) layer.clearLayers();
	}

	async function renderAndAnimate(
		riderLat: number,
		riderLng: number,
		stops: RouteStopPoint[],
		opts?: { autoPlay?: boolean; onLegSummary?: (summary: RouteLegSummary) => void }
	) {
		const myGen = ++gen;
		stopAnimation();
		if (layer) layer.clearLayers();
		fullPath = [];
		if (!L || !map || !layer || !validCoord(riderLat, riderLng) || stops.length === 0) return;

		const legPairs: Array<{ from: [number, number]; to: [number, number]; stop: RouteStopPoint }> = [];
		let prev: [number, number] = [riderLat, riderLng];
		for (const s of stops) {
			const next: [number, number] = [s.lat, s.lng];
			legPairs.push({ from: prev, to: next, stop: s });
			prev = next;
		}

		const routes = await Promise.all(legPairs.map((lp) => fetchVpsRoute(lp.from, lp.to)));
		if (myGen !== gen || !layer) return;

		const combined: [number, number][] = [];
		const legs: RouteLegSummary['legs'] = [];
		let totalDistanceKm = 0;
		let totalDurationMin = 0;

		legPairs.forEach((lp, idx) => {
			const res = routes[idx];
			const coords = res.coordinates.length >= 2 ? res.coordinates : [lp.from, lp.to];
			combined.push(...(combined.length === 0 ? coords : coords.slice(1)));
			totalDistanceKm += res.distanceKm;
			totalDurationMin += res.durationMin;
			legs.push({ badge: lp.stop.badge, label: lp.stop.label, distanceKm: res.distanceKm, durationMin: res.durationMin });

			const legColor = idx === 0 ? '#00EB79' : lp.stop.kind === 'waypoint' ? '#F59E0B' : '#6366F1';
			L.polyline(coords, { color: '#0f172a', weight: 7, opacity: 0.45, lineCap: 'round', interactive: false }).addTo(layer);
			L.polyline(coords, { color: legColor, weight: 4, opacity: 0.96, lineCap: 'round' })
				.bindTooltip(`<strong>${esc(lp.stop.badge)}</strong> · ${esc(lp.stop.label)} · ${res.distanceKm} km · ~${res.durationMin} min`, { sticky: true })
				.addTo(layer);
			L.polyline(coords, { color: '#ffffff', weight: 2.2, opacity: 0.9, dashArray: '8, 12', className: 'kazi-route-flow', interactive: false }).addTo(layer);

			const stopIcon = L.divIcon({
				className: 'kazi-route-stop-pin',
				html: `<div style="width:26px;height:26px;border-radius:9999px;background:${lp.stop.color};border:2.5px solid #fff;color:#fff;font-size:9.5px;font-weight:900;display:flex;align-items:center;justify-content:center;box-shadow:0 3px 10px rgba(0,0,0,0.35);">${esc(lp.stop.badge)}</div>`,
				iconSize: [26, 26],
				iconAnchor: [13, 13]
			});
			const sub = lp.stop.sublabel ? `<div style="font-size:10px;opacity:0.8;">${esc(lp.stop.sublabel)}</div>` : '';
			L.marker([lp.stop.lat, lp.stop.lng], { icon: stopIcon, zIndexOffset: 760 })
				.bindTooltip(`<div style="font-weight:800;font-size:11px;">${esc(lp.stop.badge)} · ${esc(lp.stop.label)}</div>${sub}<div style="font-size:10px;color:#059669;font-weight:700;">Leg: ${res.distanceKm} km · ~${res.durationMin} min</div>`, { direction: 'top', offset: [0, -10] })
				.addTo(layer);
		});

		fullPath = combined;
		opts?.onLegSummary?.({ totalDistanceKm: Math.round(totalDistanceKm * 100) / 100, totalDurationMin, legs });
		if (opts?.autoPlay !== false) replay();
	}

	return { renderAndAnimate, replay, clear, isPlaying: () => playing };
}
