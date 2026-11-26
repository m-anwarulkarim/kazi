export interface Pt {
	x: number;
	y: number;
}

const r2 = (n: number) => Math.round(n * 100) / 100;

/**
 * Monotone cubic (Fritsch-Carlson) path through the points: a smooth curve that never
 * overshoots the data, so a flat day can't dip below zero the way a plain Catmull-Rom would.
 */
export function smoothPath(p: Pt[]): string {
	const n = p.length;
	if (n === 0) return '';
	if (n === 1) return `M${r2(p[0].x)},${r2(p[0].y)}`;
	if (n === 2) return `M${r2(p[0].x)},${r2(p[0].y)}L${r2(p[1].x)},${r2(p[1].y)}`;

	const dx: number[] = [];
	const m: number[] = [];
	for (let i = 0; i < n - 1; i++) {
		dx[i] = p[i + 1].x - p[i].x;
		m[i] = dx[i] === 0 ? 0 : (p[i + 1].y - p[i].y) / dx[i];
	}
	const t: number[] = new Array(n);
	t[0] = m[0];
	t[n - 1] = m[n - 2];
	for (let i = 1; i < n - 1; i++) t[i] = m[i - 1] * m[i] <= 0 ? 0 : (m[i - 1] + m[i]) / 2;
	for (let i = 0; i < n - 1; i++) {
		if (m[i] === 0) {
			t[i] = 0;
			t[i + 1] = 0;
			continue;
		}
		const a = t[i] / m[i];
		const b = t[i + 1] / m[i];
		const s = a * a + b * b;
		if (s > 9) {
			const k = 3 / Math.sqrt(s);
			t[i] = k * a * m[i];
			t[i + 1] = k * b * m[i];
		}
	}
	let d = `M${r2(p[0].x)},${r2(p[0].y)}`;
	for (let i = 0; i < n - 1; i++) {
		const h = dx[i] / 3;
		d += `C${r2(p[i].x + h)},${r2(p[i].y + t[i] * h)} ${r2(p[i + 1].x - h)},${r2(p[i + 1].y - t[i + 1] * h)} ${r2(p[i + 1].x)},${r2(p[i + 1].y)}`;
	}
	return d;
}

/** Rounds a maximum up to a "nice" axis ceiling (1, 2, 2.5, 5 x 10^n) so grid lines read well. */
export function niceMax(v: number): number {
	if (!Number.isFinite(v) || v <= 0) return 1;
	const pow = Math.pow(10, Math.floor(Math.log10(v)));
	const f = v / pow;
	const nice = f <= 1 ? 1 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 5 ? 5 : 10;
	return nice * pow;
}
