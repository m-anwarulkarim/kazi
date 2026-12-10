import type { ZoneRow } from './types';

const EARTH_RADIUS_M = 6371000;

/** Parse PostGIS ST_AsGeoJSON string into an array of [lat, lng] points (outer ring). */
export function parseGeoJSONToLatLngs(raw?: string | null): [number, number][] {
	if (!raw) return [];
	try {
		const geo = typeof raw === 'string' ? JSON.parse(raw) : raw;
		let ring: number[][] | null = null;
		if (geo?.type === 'Polygon' && Array.isArray(geo.coordinates?.[0])) {
			ring = geo.coordinates[0];
		} else if (geo?.type === 'MultiPolygon' && Array.isArray(geo.coordinates?.[0]?.[0])) {
			ring = geo.coordinates[0][0];
		}
		if (!ring || ring.length < 3) return [];
		const pts: [number, number][] = [];
		for (const coord of ring) {
			if (!Array.isArray(coord) || coord.length < 2) continue;
			const lng = Number(coord[0]);
			const lat = Number(coord[1]);
			if (Number.isFinite(lat) && Number.isFinite(lng)) {
				pts.push([lat, lng]);
			}
		}
		// Strip closing duplicate vertex if present
		if (pts.length >= 4) {
			const first = pts[0];
			const last = pts[pts.length - 1];
			if (Math.abs(first[0] - last[0]) < 1e-7 && Math.abs(first[1] - last[1]) < 1e-7) {
				pts.pop();
			}
		}
		return pts;
	} catch {
		return [];
	}
}

/** Convert [lat, lng] ring into backend GeoJSON coordinate pairs [[lng, lat], ...] (closed ring). */
export function latLngsToBackendCoords(points: [number, number][]): [number, number][] {
	if (points.length < 3) return [];
	const coords: [number, number][] = points.map(([lat, lng]) => [
		Number(lng.toFixed(6)),
		Number(lat.toFixed(6))
	]);
	const first = coords[0];
	const last = coords[coords.length - 1];
	if (Math.abs(first[0] - last[0]) > 1e-7 || Math.abs(first[1] - last[1]) > 1e-7) {
		coords.push([first[0], first[1]]);
	}
	return coords;
}

/** Generate a smooth N-point [lat, lng] polygon approximating a circle. */
export function circleToLatLngs(
	center: [number, number],
	radiusMeters: number,
	steps = 48
): [number, number][] {
	const [lat, lng] = center;
	const latRad = (lat * Math.PI) / 180;
	const dLat = (radiusMeters / EARTH_RADIUS_M) * (180 / Math.PI);
	const dLng = dLat / Math.max(0.1, Math.cos(latRad));
	const pts: [number, number][] = [];
	for (let i = 0; i < steps; i++) {
		const angle = (2 * Math.PI * i) / steps;
		pts.push([lat + dLat * Math.sin(angle), lng + dLng * Math.cos(angle)]);
	}
	return pts;
}

/** Compute centroid [lat, lng] of a ring. */
export function computeCentroid(points: [number, number][]): [number, number] | null {
	if (!points.length) return null;
	let sumLat = 0;
	let sumLng = 0;
	for (const [lat, lng] of points) {
		sumLat += lat;
		sumLng += lng;
	}
	return [sumLat / points.length, sumLng / points.length];
}

/** Compute spherical geodesic area of a [lat, lng] ring in km². */
export function computeAreaKm2(points: [number, number][]): number {
	if (points.length < 3) return 0;
	let area = 0;
	const n = points.length;
	for (let i = 0; i < n; i++) {
		const [lat1, lng1] = points[i];
		const [lat2, lng2] = points[(i + 1) % n];
		const p1Lat = (lat1 * Math.PI) / 180;
		const p2Lat = (lat2 * Math.PI) / 180;
		const dLng = ((lng2 - lng1) * Math.PI) / 180;
		area += dLng * (2 + Math.sin(p1Lat) + Math.sin(p2Lat));
	}
	const sqMeters = Math.abs((area * EARTH_RADIUS_M * EARTH_RADIUS_M) / 2);
	return sqMeters / 1_000_000;
}

/** Compute approximate average radius in km from centroid. */
export function computeAvgRadiusKm(points: [number, number][]): number {
	const c = computeCentroid(points);
	if (!c) return 1.5;
	let sum = 0;
	for (const pt of points) {
		sum += haversineKm(c[0], c[1], pt[0], pt[1]);
	}
	return sum / points.length;
}

export function haversineKm(lat1: number, lng1: number, lat2: number, lng2: number): number {
	const toRad = (v: number) => (v * Math.PI) / 180;
	const dLat = toRad(lat2 - lat1);
	const dLng = toRad(lng2 - lng1);
	const a =
		Math.sin(dLat / 2) ** 2 +
		Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLng / 2) ** 2;
	return (2 * EARTH_RADIUS_M * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))) / 1000;
}

/** Douglas-Peucker simplification for smooth freehand sketches (tolerance in degrees, ~0.00025 ≈ 25m). */
export function simplifyPoints(
	points: [number, number][],
	tolerance = 0.00025
): [number, number][] {
	if (points.length <= 4) return points;

	function perpDist(p: [number, number], a: [number, number], b: [number, number]): number {
		const dx = b[0] - a[0];
		const dy = b[1] - a[1];
		if (dx === 0 && dy === 0) return Math.hypot(p[0] - a[0], p[1] - a[1]);
		const t = ((p[0] - a[0]) * dx + (p[1] - a[1]) * dy) / (dx * dx + dy * dy);
		const projX = a[0] + t * dx;
		const projY = a[1] + t * dy;
		return Math.hypot(p[0] - projX, p[1] - projY);
	}

	function rdp(pts: [number, number][], eps: number): [number, number][] {
		if (pts.length <= 2) return pts;
		let maxDist = 0;
		let index = 0;
		const end = pts.length - 1;
		for (let i = 1; i < end; i++) {
			const d = perpDist(pts[i], pts[0], pts[end]);
			if (d > maxDist) {
				maxDist = d;
				index = i;
			}
		}
		if (maxDist > eps) {
			const left = rdp(pts.slice(0, index + 1), eps);
			const right = rdp(pts.slice(index), eps);
			return [...left.slice(0, -1), ...right];
		}
		return [pts[0], pts[end]];
	}

	const result = rdp(points, tolerance);
	// Cap to <= 80 vertices so PostGIS & UI stay ultra snappy
	if (result.length > 80) {
		return simplifyPoints(result, tolerance * 1.6);
	}
	return result;
}

export function pointInPolygon(pt: [number, number], ring: [number, number][]): boolean {
	let inside = false;
	for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
		const xi = ring[i][0];
		const yi = ring[i][1];
		const xj = ring[j][0];
		const yj = ring[j][1];
		const intersect =
			yi > pt[1] !== yj > pt[1] && pt[0] < ((xj - xi) * (pt[1] - yi)) / (yj - yi + 1e-12) + xi;
		if (intersect) inside = !inside;
	}
	return inside;
}

function bboxOf(ring: [number, number][]): [number, number, number, number] {
	let minLat = Infinity;
	let maxLat = -Infinity;
	let minLng = Infinity;
	let maxLng = -Infinity;
	for (const [lat, lng] of ring) {
		if (lat < minLat) minLat = lat;
		if (lat > maxLat) maxLat = lat;
		if (lng < minLng) minLng = lng;
		if (lng > maxLng) maxLng = lng;
	}
	return [minLat, maxLat, minLng, maxLng];
}

/** Detect active zones overlapping with the given draft polygon. */
export function findOverlappingZones(
	draftPoints: [number, number][],
	zones: ZoneRow[],
	excludeZoneId?: string | null
): ZoneRow[] {
	if (draftPoints.length < 3) return [];
	const [dMinLat, dMaxLat, dMinLng, dMaxLng] = bboxOf(draftPoints);
	const draftCenter = computeCentroid(draftPoints);
	const hits: ZoneRow[] = [];

	for (const z of zones) {
		if (!z.is_active || z.id === excludeZoneId) continue;
		const zPts = parseGeoJSONToLatLngs(z.boundary_geojson);
		if (zPts.length < 3) continue;
		const [zMinLat, zMaxLat, zMinLng, zMaxLng] = bboxOf(zPts);
		if (dMaxLat < zMinLat || dMinLat > zMaxLat || dMaxLng < zMinLng || dMinLng > zMaxLng) {
			continue;
		}
		const zCenter = computeCentroid(zPts);
		const overlap =
			(draftCenter && pointInPolygon(draftCenter, zPts)) ||
			(zCenter && pointInPolygon(zCenter, draftPoints)) ||
			draftPoints.some((p) => pointInPolygon(p, zPts)) ||
			zPts.some((p) => pointInPolygon(p, draftPoints));
		if (overlap) hits.push(z);
	}
	return hits;
}
