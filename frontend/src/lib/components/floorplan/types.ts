// Shared types + pure helpers for the dine-in floor plan (merchant editor,
// live floor view, and customer "pick your table").

export type TableShape = 'round' | 'square' | 'rect' | 'booth' | 'bar';
export type LiveStatus = 'free' | 'seated' | 'ordered' | 'bill' | 'cleaning';
export type DisplayStatus = LiveStatus | 'reserved';
export type ObjectKind =
	| 'door'
	| 'window'
	| 'toilet'
	| 'kitchen'
	| 'counter'
	| 'bar'
	| 'pillar'
	| 'wall'
	| 'plant'
	| 'stairs'
	| 'cashier'
	| 'label';

export interface NextReservation {
	id: string;
	guest_name: string;
	party_size: number;
	time: string;
	status: string;
}

export interface FloorTable {
	id: string;
	area_id?: string;
	code: string;
	shape: TableShape;
	min_capacity: number;
	max_capacity: number;
	x: number;
	y: number;
	w: number;
	h: number;
	rotation: number;
	features: string[];
	is_reservable: boolean;
	is_active: boolean;
	live_status?: LiveStatus;
	live_since?: string | null;
	live_party_size?: number | null;
	live_reservation_id?: string | null;
	display_status?: DisplayStatus;
	next_reservation?: NextReservation | null;
}

export interface FloorObject {
	id: string;
	area_id?: string;
	kind: ObjectKind;
	label: string;
	x: number;
	y: number;
	w: number;
	h: number;
	rotation: number;
}

export interface FloorArea {
	id: string;
	name: string;
	name_bn: string;
	sort_order: number;
	grid_cols: number;
	grid_rows: number;
	is_reservable: boolean;
	is_active: boolean;
	tables: FloorTable[];
	objects: FloorObject[];
}

export interface TableCombo {
	id: string;
	table_ids: string[];
	min_capacity: number;
	max_capacity: number;
	is_active: boolean;
}

export interface ServiceWindow {
	open: string;
	close: string;
}

export interface BookingSettings {
	enabled: boolean;
	timezone: string;
	slot_interval_min: number;
	turn_times: Record<string, number>;
	buffer_min: number;
	max_covers_per_slot: number | null;
	min_lead_min: number;
	max_advance_days: number;
	hold_no_show_min: number;
	max_party_size: number;
	allow_table_choice: boolean;
	auto_confirm: boolean;
	service_hours: Record<string, ServiceWindow[]>;
}

export interface FloorLayout {
	areas: FloorArea[];
	combinations: TableCombo[];
	settings?: BookingSettings;
}

export type ItemKind = 'table' | 'object';
export interface Selection {
	kind: ItemKind;
	id: string;
}

/** viewBox units per grid cell */
export const CELL = 40;

export const WEEKDAYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'] as const;

export const FEATURES: { key: string; en: string; bn: string }[] = [
	{ key: 'window', en: 'Window', bn: 'জানালার পাশে' },
	{ key: 'outdoor', en: 'Outdoor', bn: 'বাইরে' },
	{ key: 'quiet', en: 'Quiet', bn: 'নিরিবিলি' },
	{ key: 'sofa', en: 'Sofa', bn: 'সোফা' },
	{ key: 'view', en: 'View', bn: 'ভিউ' },
	{ key: 'private', en: 'Private', bn: 'প্রাইভেট' },
	{ key: 'wheelchair', en: 'Wheelchair', bn: 'হুইলচেয়ার' },
	{ key: 'kids', en: 'Kid-friendly', bn: 'শিশু-বান্ধব' }
];

export function featureLabel(key: string, isBn: boolean): string {
	const f = FEATURES.find((x) => x.key === key);
	return f ? (isBn ? f.bn : f.en) : key;
}

export const OBJECT_META: Record<ObjectKind, { en: string; bn: string; w: number; h: number }> = {
	door: { en: 'Door', bn: 'দরজা', w: 2, h: 1 },
	window: { en: 'Window', bn: 'জানালা', w: 3, h: 1 },
	wall: { en: 'Wall', bn: 'দেয়াল', w: 6, h: 1 },
	toilet: { en: 'Toilet', bn: 'টয়লেট', w: 2, h: 2 },
	kitchen: { en: 'Kitchen', bn: 'কিচেন', w: 4, h: 2 },
	counter: { en: 'Counter', bn: 'কাউন্টার', w: 4, h: 1 },
	cashier: { en: 'Cashier', bn: 'ক্যাশ', w: 2, h: 2 },
	bar: { en: 'Bar', bn: 'বার', w: 6, h: 1 },
	pillar: { en: 'Pillar', bn: 'পিলার', w: 1, h: 1 },
	plant: { en: 'Plant', bn: 'গাছ', w: 1, h: 1 },
	stairs: { en: 'Stairs', bn: 'সিঁড়ি', w: 2, h: 2 },
	label: { en: 'Label', bn: 'লেবেল', w: 3, h: 1 }
};

export type WallStyle = 'solid' | 'round' | 'arch' | 'glass' | 'wood' | 'railing';

export interface WallPreset {
	key: string;
	en: string;
	bn: string;
	style: WallStyle;
	w: number;
	h: number;
}

export const WALL_PRESETS: WallPreset[] = [
	{ key: 'w_straight', en: 'Wall (6×1)', bn: 'দেয়াল (৬×১)', style: 'solid', w: 6, h: 1 },
	{ key: 'w_short', en: 'Short (2×1)', bn: 'ছোট দেয়াল (২×১)', style: 'solid', w: 2, h: 1 },
	{ key: 'w_round', en: 'Round Cabana (4×4)', bn: 'বৃত্তাকার দেয়াল (৪×৪)', style: 'round', w: 4, h: 4 },
	{ key: 'w_arch', en: 'Curved Arch (5×2)', bn: 'বাঁকানো আর্চ (৫×২)', style: 'arch', w: 5, h: 2 },
	{ key: 'w_glass', en: 'Glass Partition', bn: 'গ্লাস পার্টিশন', style: 'glass', w: 4, h: 1 },
	{ key: 'w_wood', en: 'Wood Screen', bn: 'উডেন ডিভাইডার', style: 'wood', w: 4, h: 1 },
	{ key: 'w_railing', en: 'Low Railing', bn: 'রেইলিং', style: 'railing', w: 4, h: 1 }
];

export const WALL_STYLES: { key: WallStyle; tag: string; en: string; bn: string }[] = [
	{ key: 'solid', tag: '', en: 'Solid Wall', bn: 'সলিড দেয়াল' },
	{ key: 'round', tag: '#round', en: 'Round / Circle', bn: 'গোল দেয়াল' },
	{ key: 'arch', tag: '#arch', en: 'Curved / Arch', bn: 'বাঁকানো / আর্চ' },
	{ key: 'glass', tag: '#glass', en: 'Glass Partition', bn: 'গ্লাস পার্টিশন' },
	{ key: 'wood', tag: '#wood', en: 'Wood Divider', bn: 'কাঠের পার্টিশন' },
	{ key: 'railing', tag: '#rail', en: 'Half Railing', bn: 'রেলিং / হাফ-ওয়াল' }
];

const WALL_TAG_RE = /\s*#(round|arch|glass|wood|rail)\b/gi;

export function getWallStyle(o: Pick<FloorObject, 'kind' | 'label'>): WallStyle {
	if (o.kind !== 'wall' || !o.label) return 'solid';
	const low = o.label.toLowerCase();
	if (low.includes('#round') || low.includes('style:round') || low.includes('গোল') || low.includes('বৃত্ত')) return 'round';
	if (low.includes('#arch') || low.includes('style:arch') || low.includes('আর্চ') || low.includes('বাঁকা')) return 'arch';
	if (low.includes('#glass') || low.includes('style:glass') || low.includes('কাচ') || low.includes('গ্লাস')) return 'glass';
	if (low.includes('#wood') || low.includes('style:wood') || low.includes('কাঠ') || low.includes('উডেন')) return 'wood';
	if (low.includes('#rail') || low.includes('style:railing') || low.includes('রেইলিং')) return 'railing';
	return 'solid';
}

export function parseWallStyle(label?: string): WallStyle {
	return getWallStyle({ kind: 'wall', label: label || '' });
}

export function displayObjectLabel(label: string): string {
	return (label || '').replace(WALL_TAG_RE, '').trim();
}

export function setWallStyleLabel(label: string, style: WallStyle): string {
	const base = displayObjectLabel(label);
	const tag = WALL_STYLES.find((s) => s.key === style)?.tag ?? '';
	if (!tag) return base;
	const combined = base ? `${base} ${tag}` : tag;
	return combined.slice(0, 40);
}

export function cleanObjectDisplayLabel(o: FloorObject, isBn: boolean): string {
	if (!o.label) {
		const m = OBJECT_META[o.kind];
		return m ? (isBn ? m.bn : m.en) : o.kind;
	}
	const cleaned = o.label
		.replace(/#(round|glass|wood|railing)/gi, '')
		.replace(/style:(round|glass|wood|railing)/gi, '')
		.trim();
	if (!cleaned) {
		const m = OBJECT_META[o.kind];
		return m ? (isBn ? m.bn : m.en) : o.kind;
	}
	return cleaned;
}

export const STATUS_META: Record<DisplayStatus, { en: string; bn: string; fill: string; stroke: string; text: string }> = {
	free: { en: 'Free', bn: 'খালি', fill: '#dcfce7', stroke: '#16a34a', text: '#14532d' },
	reserved: { en: 'Reserved soon', bn: 'রিজার্ভ আছে', fill: '#fef3c7', stroke: '#d97706', text: '#78350f' },
	seated: { en: 'Seated', bn: 'বসেছে', fill: '#dbeafe', stroke: '#2563eb', text: '#1e3a8a' },
	ordered: { en: 'Ordered', bn: 'অর্ডার দিয়েছে', fill: '#ede9fe', stroke: '#7c3aed', text: '#4c1d95' },
	bill: { en: 'Bill requested', bn: 'বিল চেয়েছে', fill: '#ffedd5', stroke: '#ea580c', text: '#7c2d12' },
	cleaning: { en: 'Needs cleaning', bn: 'পরিষ্কার করতে হবে', fill: '#e2e8f0', stroke: '#64748b', text: '#334155' }
};

export interface TablePreset {
	key: string;
	en: string;
	bn: string;
	shape: TableShape;
	capacity: number;
}

export const TABLE_PRESETS: TablePreset[] = [
	{ key: 'r2', en: '2 · Round', bn: '২ · গোল', shape: 'round', capacity: 2 },
	{ key: 's2', en: '2 · Square', bn: '২ · চারকোনা', shape: 'square', capacity: 2 },
	{ key: 's4', en: '4 · Square', bn: '৪ · চারকোনা', shape: 'square', capacity: 4 },
	{ key: 'r4', en: '4 · Round', bn: '৪ · গোল', shape: 'round', capacity: 4 },
	{ key: 'r6', en: '6 · Round', bn: '৬ · গোল', shape: 'round', capacity: 6 },
	{ key: 'x6', en: '6 · Long', bn: '৬ · লম্বা', shape: 'rect', capacity: 6 },
	{ key: 'x8', en: '8 · Long', bn: '৮ · লম্বা', shape: 'rect', capacity: 8 },
	{ key: 'x10', en: '10 · Long', bn: '১০ · লম্বা', shape: 'rect', capacity: 10 },
	{ key: 'b4', en: '4 · Booth', bn: '৪ · বুথ', shape: 'booth', capacity: 4 },
	{ key: 'b6', en: '6 · Booth', bn: '৬ · বুথ', shape: 'booth', capacity: 6 },
	{ key: 'bar', en: 'Bar stool', bn: 'বার স্টুল', shape: 'bar', capacity: 1 }
];

/** Mirrors the server's fpSizeFor so new tables look the same as quick-setup ones. */
export function sizeFor(shape: TableShape, capacity: number): { w: number; h: number } {
	if (shape === 'bar') return { w: 1, h: 1 };
	if (shape === 'booth') return capacity <= 4 ? { w: 3, h: 2 } : { w: 4, h: 2 };
	if (shape === 'round') {
		if (capacity <= 2) return { w: 2, h: 2 };
		if (capacity <= 6) return { w: 3, h: 3 };
		return { w: 4, h: 4 };
	}
	if (capacity <= 4) return { w: 2, h: 2 };
	if (capacity <= 6) return { w: 3, h: 2 };
	if (capacity <= 8) return { w: 4, h: 2 };
	return { w: 5, h: 2 };
}

export function minFor(shape: TableShape, capacity: number): number {
	return shape === 'bar' || capacity <= 2 ? 1 : Math.ceil(capacity / 2);
}

export interface Rect {
	x: number;
	y: number;
	w: number;
	h: number;
}

/** The grid cells an item covers after rotation. */
export function footprint(it: { x: number; y: number; w: number; h: number; rotation: number }): Rect {
	const turned = it.rotation === 90 || it.rotation === 270;
	return { x: it.x, y: it.y, w: turned ? it.h : it.w, h: turned ? it.w : it.h };
}

export function overlaps(a: Rect, b: Rect): boolean {
	return a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;
}

export function inBounds(r: Rect, area: { grid_cols: number; grid_rows: number }): boolean {
	return r.x >= 0 && r.y >= 0 && r.x + r.w <= area.grid_cols && r.y + r.h <= area.grid_rows;
}

/** True when `rect` can sit in `area` without touching another table (objects may overlap). */
export function tableFits(area: FloorArea, rect: Rect, ignoreId?: string): boolean {
	if (!inBounds(rect, area)) return false;
	return !area.tables.some((t) => t.id !== ignoreId && overlaps(rect, footprint(t)));
}

/** First free top-left position (scanning rows) for a w×h item, avoiding tables and solid objects. */
export function findFreeSpot(area: FloorArea, w: number, h: number): { x: number; y: number } | null {
	for (let y = 0; y + h <= area.grid_rows; y++) {
		for (let x = 0; x + w <= area.grid_cols; x++) {
			const r = { x, y, w, h };
			if (area.tables.some((t) => overlaps(r, footprint(t)))) continue;
			if (area.objects.some((o) => o.kind !== 'label' && overlaps(r, footprint(o)))) continue;
			return { x, y };
		}
	}
	return null;
}

export function newId(): string {
	if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) return crypto.randomUUID();
	return 'tmp-' + Math.random().toString(36).slice(2) + Date.now().toString(36);
}

/** Next free "T-NN" code across all areas. */
export function nextCode(areas: FloorArea[]): string {
	let max = 0;
	for (const a of areas)
		for (const t of a.tables) {
			const m = /^[Tt]-?(\d{1,4})$/.exec(t.code);
			if (m) max = Math.max(max, Number(m[1]));
		}
	return `T-${String(max + 1).padStart(2, '0')}`;
}

/** Server messages are "English | বাংলা"; show the half matching the UI language. */
export function pickLang(message: string | undefined, isBn: boolean): string {
	if (!message) return '';
	const parts = message.split(' | ');
	if (parts.length === 2) return isBn ? parts[1] : parts[0];
	return message;
}

export function minutesSince(iso?: string | null, now = Date.now()): number | null {
	if (!iso) return null;
	const t = Date.parse(iso);
	return Number.isFinite(t) ? Math.max(0, Math.round((now - t) / 60000)) : null;
}

export function clone<T>(v: T): T {
	return JSON.parse(JSON.stringify(v));
}

/** Centroid + connection data for group-booking merge animation. */
export interface GroupMergeInfo {
	centroidX: number;
	centroidY: number;
	/** SVG-unit centres of each selected table. */
	points: { id: string; cx: number; cy: number }[];
}

/** Compute merge-animation data when 2+ tables are selected. */
export function computeGroupMerge(tables: FloorTable[], selectedIds: Set<string>): GroupMergeInfo | null {
	if (selectedIds.size < 2) return null;
	const pts: GroupMergeInfo['points'] = [];
	for (const t of tables) {
		if (!selectedIds.has(t.id)) continue;
		const fp = footprint(t);
		pts.push({ id: t.id, cx: (fp.x + fp.w / 2) * CELL, cy: (fp.y + fp.h / 2) * CELL });
	}
	if (pts.length < 2) return null;
	const centroidX = pts.reduce((s, p) => s + p.cx, 0) / pts.length;
	const centroidY = pts.reduce((s, p) => s + p.cy, 0) / pts.length;
	return { centroidX, centroidY, points: pts };
}
