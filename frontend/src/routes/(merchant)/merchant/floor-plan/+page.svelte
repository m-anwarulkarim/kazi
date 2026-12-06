<script lang="ts">
	import { onMount } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import FloorPlan, { type DrawTool } from '$lib/components/floorplan/FloorPlan.svelte';
	import BookingSettingsForm from '$lib/components/floorplan/BookingSettingsForm.svelte';
	import {
		FEATURES,
		OBJECT_META,
		TABLE_PRESETS,
		WALL_STYLES,
		clone,
		displayObjectLabel,
		featureLabel,
		findFreeSpot,
		footprint,
		getWallStyle,
		inBounds,
		minFor,
		newId,
		nextCode,
		overlaps,
		pickLang,
		setWallStyleLabel,
		sizeFor,
		tableFits,
		type BookingSettings,
		type FloorArea,
		type FloorLayout,
		type FloorObject,
		type FloorTable,
		type ObjectKind,
		type Selection,
		type TablePreset,
		type TableShape,
		type WallStyle
	} from '$lib/components/floorplan/types';
	import {
		LayoutGrid,
		Plus,
		Save,
		Undo2,
		Redo2,
		ZoomIn,
		ZoomOut,
		RotateCw,
		Copy,
		Trash2,
		Link2,
		Unlink,
		WandSparkles,
		Layers,
		Settings,
		Loader2,
		MonitorPlay,
		QrCode,
		Pencil,
		Users,
		MousePointer2,
		Eraser,
		Maximize2
	} from 'lucide-svelte';

	const isBn = $derived(i18n.isBangla);

	let loading = $state(true);
	let saving = $state(false);
	let savingSettings = $state(false);
	let tab = $state<'layout' | 'settings'>('layout');
	let layout = $state<FloorLayout>({ areas: [], combinations: [] });
	let settings = $state<BookingSettings | null>(null);
	let settingsKey = $state(0);
	let savedSnapshot = $state('');
	let areaIdx = $state(0);
	let selection = $state<Selection[]>([]);
	let zoom = $state(1);
	let multiSelect = $state(false);
	let drawTool = $state<DrawTool>('select');
	let wallDrawStyle = $state<WallStyle>('solid');

	// undo / redo stacks hold JSON snapshots of {areas, combinations}
	let past = $state<string[]>([]);
	let future = $state<string[]>([]);

	let quickOpen = $state(false);
	let templatesOpen = $state(false);
	let templates = $state<any[]>([]);
	let conflict = $state<{ reservations: any[]; retry: () => Promise<void> } | null>(null);

	let quickArea = $state('');
	let quickReplace = $state(false);
	let quickGroups = $state<{ count: number; capacity: number; shape: TableShape }[]>([
		{ count: 4, capacity: 2, shape: 'round' },
		{ count: 6, capacity: 4, shape: 'square' }
	]);
	let quickBusy = $state(false);

	const snapshot = () => JSON.stringify({ areas: layout.areas, combinations: layout.combinations });
	const dirty = $derived(!loading && snapshot() !== savedSnapshot);
	const area = $derived(layout.areas[areaIdx] as FloorArea | undefined);
	const selTables = $derived(
		area ? selection.filter((s) => s.kind === 'table').map((s) => area!.tables.find((t) => t.id === s.id)).filter(Boolean) as FloorTable[] : []
	);
	const selObject = $derived(
		area && selection.length === 1 && selection[0].kind === 'object' ? area.objects.find((o) => o.id === selection[0].id) : undefined
	);
	const totals = $derived.by(() => {
		let tables = 0;
		let seats = 0;
		for (const a of layout.areas)
			for (const t of a.tables)
				if (t.is_active) {
					tables++;
					seats += t.max_capacity;
				}
		return { tables, seats };
	});
	const areaCombos = $derived(
		area ? layout.combinations.filter((c) => c.table_ids.every((id) => area!.tables.some((t) => t.id === id))) : []
	);

	function msg(e: unknown): string {
		if (e instanceof ApiError) return pickLang(e.message, isBn);
		return isBn ? 'কিছু একটা সমস্যা হয়েছে' : 'Something went wrong';
	}

	function applyServer(data: any) {
		layout = { areas: data.areas || [], combinations: data.combinations || [] };
		if (data.settings) {
			settings = data.settings;
			settingsKey++;
		}
		savedSnapshot = snapshot();
		past = [];
		future = [];
		selection = [];
		if (areaIdx >= layout.areas.length) areaIdx = Math.max(0, layout.areas.length - 1);
	}

	async function load() {
		loading = true;
		try {
			const res = await api.get<any>('/restaurants/my/floor');
			if (res.success) applyServer(res.data);
		} catch (e) {
			toast.error(msg(e));
		} finally {
			loading = false;
		}
	}

	// ── history ──
	function mutate(fn: (l: FloorLayout) => void) {
		past.push(snapshot());
		if (past.length > 80) past.shift();
		future = [];
		fn(layout);
	}
	function restore(json: string) {
		const v = JSON.parse(json);
		layout.areas = v.areas;
		layout.combinations = v.combinations;
		selection = selection.filter((s) =>
			layout.areas.some((a) => (s.kind === 'table' ? a.tables : a.objects).some((it) => it.id === s.id))
		);
		if (areaIdx >= layout.areas.length) areaIdx = Math.max(0, layout.areas.length - 1);
	}
	function undo() {
		const prev = past.pop();
		if (!prev) return;
		future.push(snapshot());
		restore(prev);
	}
	function redo() {
		const next = future.pop();
		if (!next) return;
		past.push(snapshot());
		restore(next);
	}

	// ── areas ──
	function addArea(name?: string) {
		mutate((l) => {
			l.areas.push({
				id: newId(),
				name: name || (isBn ? `এলাকা ${l.areas.length + 1}` : `Area ${l.areas.length + 1}`),
				name_bn: '',
				sort_order: l.areas.length,
				grid_cols: 24,
				grid_rows: 16,
				is_reservable: true,
				is_active: true,
				tables: [],
				objects: []
			});
		});
		areaIdx = layout.areas.length - 1;
		selection = [];
	}
	function deleteArea() {
		if (!area) return;
		const msgText = isBn
			? `"${area.name}" এলাকা ও এর ${area.tables.length}টি টেবিল মুছবেন?`
			: `Delete "${area.name}" and its ${area.tables.length} tables?`;
		if (!confirm(msgText)) return;
		const id = area.id;
		const ids = new Set(area.tables.map((t) => t.id));
		mutate((l) => {
			l.areas = l.areas.filter((a) => a.id !== id);
			l.combinations = l.combinations.filter((c) => !c.table_ids.some((t) => ids.has(t)));
		});
		areaIdx = Math.max(0, areaIdx - 1);
		selection = [];
	}
	function resizeGrid(dc: number, dr: number) {
		if (!area) return;
		const cols = Math.min(80, Math.max(6, area.grid_cols + dc));
		const rows = Math.min(80, Math.max(6, area.grid_rows + dr));
		const probe = { ...area, grid_cols: cols, grid_rows: rows };
		const allFit = [...area.tables, ...area.objects].every((it) => inBounds(footprint(it), probe));
		if (!allFit) {
			toast.error(isBn ? 'কিছু জিনিস বাইরে চলে যাবে — আগে সরান' : 'Some items would fall outside — move them first');
			return;
		}
		const i = areaIdx;
		mutate((l) => {
			l.areas[i].grid_cols = cols;
			l.areas[i].grid_rows = rows;
		});
	}

	// ── adding items ──
	function placeOrGrow(w: number, h: number): { x: number; y: number } | null {
		if (!area) return null;
		let spot = findFreeSpot(area, w, h);
		if (!spot && area.grid_rows + h + 1 <= 80) {
			const i = areaIdx;
			const grow = h + 1;
			layout.areas[i].grid_rows += grow;
			spot = { x: 0, y: layout.areas[i].grid_rows - h };
		}
		return spot;
	}
	function addTable(p: TablePreset) {
		if (!area) return;
		const { w, h } = sizeFor(p.shape, p.capacity);
		const id = newId();
		let ok = true;
		mutate((l) => {
			const spot = placeOrGrow(w, h);
			if (!spot) {
				ok = false;
				return;
			}
			l.areas[areaIdx].tables.push({
				id,
				code: nextCode(l.areas),
				shape: p.shape,
				min_capacity: minFor(p.shape, p.capacity),
				max_capacity: p.capacity,
				x: spot.x,
				y: spot.y,
				w,
				h,
				rotation: 0,
				features: [],
				is_reservable: true,
				is_active: true
			});
		});
		if (!ok) {
			past.pop();
			toast.error(isBn ? 'এই এলাকায় আর জায়গা নেই' : 'No room left in this area');
			return;
		}
		selection = [{ kind: 'table', id }];
	}
	function addObject(kind: ObjectKind) {
		if (!area) return;
		drawTool = 'select';
		const meta = OBJECT_META[kind];
		const id = newId();
		mutate((l) => {
			const a = l.areas[areaIdx];
			const spot = findFreeSpot(a, meta.w, meta.h) ?? { x: 0, y: 0 };
			a.objects.push({ id, kind, label: '', x: spot.x, y: spot.y, w: Math.min(meta.w, a.grid_cols), h: Math.min(meta.h, a.grid_rows), rotation: 0 });
		});
		selection = [{ kind: 'object', id }];
	}

	type WallPresetType = 'straight' | 'full_h' | 'full_v' | 'l_corner' | 'round' | 'arch' | 'glass' | 'wood' | 'perimeter';

	function addWallPreset(preset: WallPresetType) {
		if (!area) return;
		drawTool = 'select';
		const addedIds: string[] = [];
		mutate((l) => {
			const a = l.areas[areaIdx];
			const cols = a.grid_cols;
			const rows = a.grid_rows;
			const pushWall = (x: number, y: number, w: number, h: number, style: WallStyle = 'solid') => {
				const id = newId();
				addedIds.push(id);
				a.objects.push({
					id,
					kind: 'wall',
					label: setWallStyleLabel('', style),
					x: Math.max(0, Math.min(cols - 1, x)),
					y: Math.max(0, Math.min(rows - 1, y)),
					w: Math.max(1, Math.min(cols, w)),
					h: Math.max(1, Math.min(rows, h)),
					rotation: 0
				});
			};

			if (preset === 'full_h') {
				pushWall(0, Math.floor(rows / 2), cols, 1, 'solid');
			} else if (preset === 'full_v') {
				pushWall(Math.floor(cols / 2), 0, 1, rows, 'solid');
			} else if (preset === 'l_corner') {
				const cx = Math.max(0, Math.floor(cols / 3));
				const cy = Math.max(0, Math.floor(rows / 3));
				const lenW = Math.min(6, cols - cx);
				const lenH = Math.min(5, rows - cy);
				pushWall(cx, cy, lenW, 1, 'solid');
				if (lenH > 1) pushWall(cx, cy + 1, 1, lenH - 1, 'solid');
			} else if (preset === 'round') {
				const sz = Math.min(4, cols, rows);
				const spot = findFreeSpot(a, sz, sz) ?? { x: Math.max(0, Math.floor((cols - sz) / 2)), y: Math.max(0, Math.floor((rows - sz) / 2)) };
				pushWall(spot.x, spot.y, sz, sz, 'round');
			} else if (preset === 'arch') {
				const w = Math.min(5, cols);
				const h = Math.min(2, rows);
				const spot = findFreeSpot(a, w, h) ?? { x: Math.max(0, Math.floor((cols - w) / 2)), y: Math.max(0, Math.floor((rows - h) / 2)) };
				pushWall(spot.x, spot.y, w, h, 'arch');
			} else if (preset === 'glass') {
				const w = Math.min(5, cols);
				const spot = findFreeSpot(a, w, 1) ?? { x: 0, y: 0 };
				pushWall(spot.x, spot.y, w, 1, 'glass');
			} else if (preset === 'wood') {
				const w = Math.min(5, cols);
				const spot = findFreeSpot(a, w, 1) ?? { x: 0, y: 0 };
				pushWall(spot.x, spot.y, w, 1, 'wood');
			} else if (preset === 'perimeter') {
				pushWall(0, 0, cols, 1, 'solid');
				if (rows > 1) pushWall(0, rows - 1, cols, 1, 'solid');
				if (rows > 2) {
					pushWall(0, 1, 1, rows - 2, 'solid');
					if (cols > 1) pushWall(cols - 1, 1, 1, rows - 2, 'solid');
				}
			} else {
				const w = Math.min(6, cols);
				const spot = findFreeSpot(a, w, 1) ?? { x: 0, y: 0 };
				pushWall(spot.x, spot.y, w, 1, 'solid');
			}
		});
		if (addedIds.length > 0) {
			selection = [{ kind: 'object', id: addedIds[0] }];
		}
	}

	function addDrawnWall(x: number, y: number, w: number, h: number) {
		if (!area) return;
		const id = newId();
		mutate((l) => {
			l.areas[areaIdx].objects.push({
				id,
				kind: 'wall',
				label: setWallStyleLabel('', wallDrawStyle),
				x,
				y,
				w,
				h,
				rotation: 0
			});
		});
		selection = [{ kind: 'object', id }];
	}

	function removeObjectById(id: string) {
		if (!area) return;
		const i = areaIdx;
		mutate((l) => {
			l.areas[i].objects = l.areas[i].objects.filter((o) => o.id !== id);
		});
		selection = selection.filter((s) => s.id !== id);
	}

	function setObjectSize(sel: Selection, w: number, h: number) {
		if (!area || sel.kind !== 'object') return;
		const it = area.objects.find((o) => o.id === sel.id);
		if (!it) return;
		const nw = Math.max(1, Math.min(80, w));
		const nh = Math.max(1, Math.min(80, h));
		const fp = footprint({ ...it, w: nw, h: nh });
		if (!inBounds(fp, area)) return;
		const i = areaIdx;
		mutate((l) => {
			const v = l.areas[i].objects.find((q) => q.id === sel.id);
			if (v) {
				v.w = nw;
				v.h = nh;
			}
		});
	}

	function setWallStyleOnSelected(style: WallStyle) {
		if (!area || !selObject || selObject.kind !== 'wall') return;
		const target = selObject;
		const i = areaIdx;
		mutate((l) => {
			const it = l.areas[i].objects.find((q) => q.id === target.id);
			if (!it) return;
			it.label = setWallStyleLabel(it.label, style);
			if (style === 'round' && (it.w < 2 || it.h < 2)) {
				const sz = Math.min(4, l.areas[i].grid_cols - it.x, l.areas[i].grid_rows - it.y);
				it.w = Math.max(2, sz);
				it.h = Math.max(2, sz);
			} else if (style === 'arch' && it.h < 2) {
				it.h = Math.min(2, l.areas[i].grid_rows - it.y);
			}
		});
	}

	function stretchWallFull(axis: 'w' | 'h') {
		if (!area || !selObject) return;
		const target = selObject;
		const i = areaIdx;
		mutate((l) => {
			const a = l.areas[i];
			const it = a.objects.find((q) => q.id === target.id);
			if (!it) return;
			it.rotation = 0;
			if (axis === 'w') {
				it.x = 0;
				it.w = a.grid_cols;
			} else {
				it.y = 0;
				it.h = a.grid_rows;
			}
		});
	}

	// ── editing selected ──
	function findItem(sel: Selection): FloorTable | FloorObject | undefined {
		if (!area) return undefined;
		return sel.kind === 'table' ? area.tables.find((t) => t.id === sel.id) : area.objects.find((o) => o.id === sel.id);
	}
	function moveTo(sel: Selection, x: number, y: number) {
		const i = areaIdx;
		mutate((l) => {
			const list = sel.kind === 'table' ? l.areas[i].tables : l.areas[i].objects;
			const it = (list as Array<FloorTable | FloorObject>).find((v) => v.id === sel.id);
			if (it) {
				it.x = x;
				it.y = y;
			}
		});
	}
	function nudge(dx: number, dy: number) {
		if (!area || selection.length === 0) return;
		const a = area;
		const ok = selection.every((s) => {
			const it = findItem(s);
			if (!it) return false;
			const fp = footprint({ ...it, x: it.x + dx, y: it.y + dy });
			if (!inBounds(fp, a)) return false;
			if (s.kind !== 'table') return true;
			const movingIds = new Set(selection.filter((q) => q.kind === 'table').map((q) => q.id));
			return !a.tables.some((t) => !movingIds.has(t.id) && overlaps(fp, footprint(t)));
		});
		if (!ok) return;
		const i = areaIdx;
		const sels = [...selection];
		mutate((l) => {
			for (const s of sels) {
				const list = (s.kind === 'table' ? l.areas[i].tables : l.areas[i].objects) as Array<FloorTable | FloorObject>;
				const it = list.find((v) => v.id === s.id);
				if (it) {
					it.x += dx;
					it.y += dy;
				}
			}
		});
	}
	function rotateSelected() {
		if (!area || selection.length !== 1) return;
		const s = selection[0];
		const it = findItem(s);
		if (!it) return;
		const rotation = (it.rotation + 90) % 360;
		const fp = footprint({ ...it, rotation });
		if (s.kind === 'table' ? !tableFits(area, fp, it.id) : !inBounds(fp, area)) {
			toast.error(isBn ? 'ঘোরানোর জায়গা নেই' : 'Not enough room to rotate');
			return;
		}
		const i = areaIdx;
		mutate((l) => {
			const list = (s.kind === 'table' ? l.areas[i].tables : l.areas[i].objects) as Array<FloorTable | FloorObject>;
			const v = list.find((q) => q.id === s.id);
			if (v) v.rotation = rotation;
		});
	}
	function resizeSelected(dw: number, dh: number) {
		if (!area || selection.length !== 1) return;
		const s = selection[0];
		const it = findItem(s);
		if (!it) return;
		const w = Math.max(1, Math.min(s.kind === 'table' ? 20 : 80, it.w + dw));
		const h = Math.max(1, Math.min(s.kind === 'table' ? 20 : 80, it.h + dh));
		const fp = footprint({ ...it, w, h });
		if (s.kind === 'table' ? !tableFits(area, fp, it.id) : !inBounds(fp, area)) return;
		const i = areaIdx;
		mutate((l) => {
			const list = (s.kind === 'table' ? l.areas[i].tables : l.areas[i].objects) as Array<FloorTable | FloorObject>;
			const v = list.find((q) => q.id === s.id);
			if (v) {
				v.w = w;
				v.h = h;
			}
		});
	}
	function updateTable(id: string, patch: Partial<FloorTable>) {
		const i = areaIdx;
		mutate((l) => {
			const t = l.areas[i].tables.find((q) => q.id === id);
			if (t) Object.assign(t, patch);
		});
	}
	function setShape(t: FloorTable, shape: TableShape) {
		if (!area) return;
		const { w, h } = sizeFor(shape, t.max_capacity);
		const fp = footprint({ ...t, w, h });
		const fits = tableFits(area, fp, t.id);
		updateTable(t.id, fits ? { shape, w, h } : { shape });
	}
	function setCapacity(t: FloorTable, min: number, max: number) {
		const mx = Math.max(1, Math.min(40, Math.round(max) || 1));
		const mn = Math.max(1, Math.min(mx, Math.round(min) || 1));
		updateTable(t.id, { min_capacity: mn, max_capacity: mx });
	}
	function toggleFeature(t: FloorTable, key: string) {
		updateTable(t.id, { features: t.features.includes(key) ? t.features.filter((f) => f !== key) : [...t.features, key] });
	}
	function deleteSelected() {
		if (!area || selection.length === 0) return;
		const ids = new Set(selection.map((s) => s.id));
		const i = areaIdx;
		mutate((l) => {
			l.areas[i].tables = l.areas[i].tables.filter((t) => !ids.has(t.id));
			l.areas[i].objects = l.areas[i].objects.filter((o) => !ids.has(o.id));
			l.combinations = l.combinations.filter((c) => !c.table_ids.some((t) => ids.has(t)));
		});
		selection = [];
	}
	function duplicateSelected() {
		if (!area || selection.length !== 1) return;
		const s = selection[0];
		const it = findItem(s);
		if (!it) return;
		const fp = footprint(it);
		const spot = findFreeSpot(area, fp.w, fp.h);
		if (!spot) {
			toast.error(isBn ? 'এই এলাকায় আর জায়গা নেই' : 'No room left in this area');
			return;
		}
		const id = newId();
		const i = areaIdx;
		mutate((l) => {
			if (s.kind === 'table') {
				l.areas[i].tables.push({ ...clone(it as FloorTable), id, code: nextCode(l.areas), x: spot.x, y: spot.y });
			} else {
				l.areas[i].objects.push({ ...clone(it as FloorObject), id, x: spot.x, y: spot.y });
			}
		});
		selection = [{ kind: s.kind, id }];
	}
	function onSelect(sel: Selection | null, additive: boolean) {
		if (!sel) {
			selection = [];
			return;
		}
		if (additive || multiSelect) {
			selection = selection.some((s) => s.id === sel.id) ? selection.filter((s) => s.id !== sel.id) : [...selection, sel];
		} else if (!selection.some((s) => s.id === sel.id)) {
			selection = [sel];
		}
	}

	// ── combinations ──
	function joinSelected() {
		if (selTables.length < 2) return;
		const ids = selTables.map((t) => t.id).sort();
		if (layout.combinations.some((c) => [...c.table_ids].sort().join() === ids.join())) {
			toast.info(isBn ? 'এই টেবিলগুলো আগে থেকেই জোড়া আছে' : 'These tables are already joined');
			return;
		}
		const max = selTables.reduce((s, t) => s + t.max_capacity, 0);
		const min = Math.max(...selTables.map((t) => t.max_capacity)) + 1;
		mutate((l) => {
			l.combinations.push({ id: newId(), table_ids: ids, min_capacity: Math.min(min, max), max_capacity: max, is_active: true });
		});
		toast.success(isBn ? `টেবিল জোড়া হয়েছে — ${max} জন পর্যন্ত` : `Tables joined — seats up to ${max}`);
	}
	function removeCombo(id: string) {
		mutate((l) => {
			l.combinations = l.combinations.filter((c) => c.id !== id);
		});
	}
	function comboCodes(ids: string[]): string {
		return ids
			.map((id) => layout.areas.flatMap((a) => a.tables).find((t) => t.id === id)?.code || '?')
			.sort()
			.join(' + ');
	}

	// ── validation + save ──
	function validate(): string | null {
		const codes = new Set<string>();
		for (const a of layout.areas) {
			if (!a.name.trim()) return isBn ? 'প্রতিটি এলাকার নাম দিন' : 'Every area needs a name';
			for (const t of a.tables) {
				const key = t.code.trim().toLowerCase();
				if (!/^[A-Za-z0-9][A-Za-z0-9 _-]{0,19}$/.test(t.code.trim()))
					return isBn ? `টেবিল কোড "${t.code}" সঠিক নয়` : `Table code "${t.code}" is invalid`;
				if (codes.has(key)) return isBn ? `টেবিল কোড ${t.code} দুইবার আছে` : `Table code ${t.code} is used twice`;
				codes.add(key);
				if (!inBounds(footprint(t), a)) return isBn ? `${t.code} ফ্লোরের বাইরে` : `${t.code} is outside the floor`;
				const clash = a.tables.find((o) => o.id !== t.id && overlaps(footprint(t), footprint(o)));
				if (clash) return isBn ? `${t.code} ও ${clash.code} একটার উপর আরেকটা` : `${t.code} overlaps ${clash.code}`;
			}
		}
		return null;
	}

	async function save(force = false) {
		const err = validate();
		if (err) {
			toast.error(err);
			return;
		}
		saving = true;
		try {
			const res = await api.put<any>(`/restaurants/my/floor${force ? '?force=true' : ''}`, {
				areas: layout.areas.map((a, i) => ({ ...a, sort_order: i })),
				combinations: layout.combinations
			});
			if (res.success) {
				const keepArea = area?.name;
				applyServer(res.data);
				const idx = layout.areas.findIndex((a) => a.name === keepArea);
				if (idx >= 0) areaIdx = idx;
				conflict = null;
				toast.success(isBn ? 'ফ্লোর প্ল্যান সেভ হয়েছে' : 'Floor plan saved');
			}
		} catch (e) {
			if (e instanceof ApiError && e.code === 'tables_in_use') {
				conflict = { reservations: (e.extra?.reservations as any[]) || [], retry: () => save(true) };
			} else toast.error(msg(e));
		} finally {
			saving = false;
		}
	}

	async function saveSettings(s: BookingSettings) {
		savingSettings = true;
		try {
			const res = await api.put<BookingSettings>('/restaurants/my/floor/settings', s);
			if (res.success && res.data) {
				settings = res.data;
				toast.success(isBn ? 'বুকিং সেটিংস সেভ হয়েছে' : 'Booking settings saved');
			}
		} catch (e) {
			toast.error(msg(e));
		} finally {
			savingSettings = false;
		}
	}

	// ── quick setup / templates ──
	function confirmDiscard(): boolean {
		return !dirty || confirm(isBn ? 'সেভ না করা পরিবর্তন মুছে যাবে। চালিয়ে যাবেন?' : 'Unsaved changes will be lost. Continue?');
	}
	function openQuick() {
		if (!confirmDiscard()) return;
		quickArea = area?.name || (isBn ? 'ভিতরে' : 'Indoor');
		quickReplace = false;
		quickOpen = true;
	}
	async function runQuick(force = false) {
		quickBusy = true;
		try {
			const res = await api.post<any>('/restaurants/my/floor/quick-setup', {
				area_name: quickArea.trim() || 'Indoor',
				replace: quickReplace,
				force,
				groups: quickGroups.filter((g) => g.count > 0).map((g) => ({ ...g, count: Number(g.count), capacity: Number(g.capacity) }))
			});
			if (res.success) {
				applyServer(res.data);
				const idx = layout.areas.findIndex((a) => a.name.toLowerCase() === (quickArea.trim() || 'indoor').toLowerCase());
				areaIdx = idx >= 0 ? idx : 0;
				quickOpen = false;
				conflict = null;
				toast.success(isBn ? 'টেবিল যোগ হয়েছে' : 'Tables added');
			}
		} catch (e) {
			if (e instanceof ApiError && e.code === 'tables_in_use') {
				conflict = { reservations: (e.extra?.reservations as any[]) || [], retry: () => runQuick(true) };
			} else toast.error(msg(e));
		} finally {
			quickBusy = false;
		}
	}
	async function openTemplates() {
		if (!confirmDiscard()) return;
		templatesOpen = true;
		if (templates.length) return;
		try {
			const res = await api.get<any[]>('/restaurants/my/floor/templates');
			if (res.success) templates = res.data || [];
		} catch (e) {
			toast.error(msg(e));
		}
	}
	async function applyTemplate(key: string, force = false) {
		if (!force && totals.tables > 0 && !confirm(isBn ? 'বর্তমান লেআউট বদলে যাবে। চালিয়ে যাবেন?' : 'This replaces your current layout. Continue?')) return;
		quickBusy = true;
		try {
			const res = await api.post<any>('/restaurants/my/floor/template', { key, force });
			if (res.success) {
				applyServer(res.data);
				areaIdx = 0;
				templatesOpen = false;
				conflict = null;
				toast.success(isBn ? 'টেমপ্লেট বসানো হয়েছে — এখন ইচ্ছামতো সাজান' : 'Template applied — now make it yours');
			}
		} catch (e) {
			if (e instanceof ApiError && e.code === 'tables_in_use') {
				conflict = { reservations: (e.extra?.reservations as any[]) || [], retry: () => applyTemplate(key, true) };
			} else toast.error(msg(e));
		} finally {
			quickBusy = false;
		}
	}

	// ── keyboard ──
	function onKey(e: KeyboardEvent) {
		if (tab !== 'layout') return;
		const el = e.target as HTMLElement;
		if (el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.tagName === 'SELECT' || el.isContentEditable)) return;
		const mod = e.ctrlKey || e.metaKey;
		if (mod && e.key.toLowerCase() === 'z') {
			e.preventDefault();
			if (e.shiftKey) redo();
			else undo();
		} else if (mod && e.key.toLowerCase() === 'y') {
			e.preventDefault();
			redo();
		} else if (mod && e.key.toLowerCase() === 's') {
			e.preventDefault();
			save();
		} else if (mod && e.key.toLowerCase() === 'd') {
			e.preventDefault();
			duplicateSelected();
		} else if (e.key === 'Delete' || e.key === 'Backspace') {
			if (selection.length) {
				e.preventDefault();
				deleteSelected();
			}
		} else if (e.key.startsWith('Arrow') && selection.length) {
			e.preventDefault();
			const d = { ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0] }[e.key] as [number, number];
			nudge(d[0], d[1]);
		} else if (e.key.toLowerCase() === 'r' && !mod) {
			rotateSelected();
		} else if (e.key === 'Escape') {
			selection = [];
		}
	}

	beforeNavigate((nav) => {
		if (dirty && !confirm(isBn ? 'সেভ না করা পরিবর্তন আছে। পেজ ছাড়বেন?' : 'You have unsaved changes. Leave this page?')) nav.cancel();
	});

	onMount(() => {
		load();
		const unload = (e: BeforeUnloadEvent) => {
			if (dirty) e.preventDefault();
		};
		window.addEventListener('beforeunload', unload);
		return () => window.removeEventListener('beforeunload', unload);
	});

	const OBJECT_KINDS: ObjectKind[] = ['door', 'window', 'wall', 'toilet', 'kitchen', 'counter', 'cashier', 'bar', 'pillar', 'plant', 'stairs', 'label'];
	const SHAPES: { key: TableShape; en: string; bn: string }[] = [
		{ key: 'round', en: 'Round', bn: 'গোল' },
		{ key: 'square', en: 'Square', bn: 'চারকোনা' },
		{ key: 'rect', en: 'Long', bn: 'লম্বা' },
		{ key: 'booth', en: 'Booth', bn: 'বুথ' },
		{ key: 'bar', en: 'Bar', bn: 'বার' }
	];
	const inputCls =
		'h-9 w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-sm text-slate-800 dark:text-slate-100 focus:border-[#00B860] focus:outline-none';
	const chipBtn =
		'inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-[#00B860] hover:text-[#00995a] cursor-pointer transition-colors';
</script>

<svelte:window onkeydown={onKey} />
<svelte:head>
	<title>{isBn ? 'ফ্লোর প্ল্যান ও টেবিল — KAZI Merchant' : 'Floor plan & tables — KAZI Merchant'}</title>
</svelte:head>

<div class="space-y-5">
	<!-- header -->
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<LayoutGrid class="w-6 h-6 text-[#00EB79]" />
				{isBn ? 'ফ্লোর প্ল্যান ও টেবিল' : 'Floor plan & tables'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn
					? `${totals.tables}টি টেবিল · ${totals.seats} আসন — বুকিং এই টেবিলগুলোতেই স্বয়ংক্রিয়ভাবে বসবে`
					: `${totals.tables} tables · ${totals.seats} seats — bookings are seated on these tables automatically`}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<a href="/merchant/floor-live" class={chipBtn}><MonitorPlay class="w-4 h-4" />{isBn ? 'লাইভ ফ্লোর' : 'Live floor'}</a>
			<a href="/merchant/reservations" class={chipBtn}><QrCode class="w-4 h-4" />{isBn ? 'রিজার্ভেশন ও QR' : 'Reservations & QR'}</a>
		</div>
	</div>

	<!-- tabs -->
	<div class="inline-flex rounded-2xl bg-slate-100 dark:bg-slate-900 p-1">
		{#each [{ k: 'layout', en: 'Layout', bn: 'লেআউট', icon: Layers }, { k: 'settings', en: 'Booking rules', bn: 'বুকিংয়ের নিয়ম', icon: Settings }] as tb (tb.k)}
			<button
				type="button"
				onclick={() => (tab = tb.k as 'layout' | 'settings')}
				class="inline-flex items-center gap-1.5 rounded-xl px-4 py-2 text-sm font-bold cursor-pointer transition-colors {tab === tb.k
					? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
					: 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'}"
			>
				<tb.icon class="w-4 h-4" />{isBn ? tb.bn : tb.en}
			</button>
		{/each}
	</div>

	{#if loading}
		<div class="grid gap-4 lg:grid-cols-[1fr_300px]">
			<div class="h-[420px] rounded-3xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
			<div class="h-[420px] rounded-3xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
		</div>
	{:else if tab === 'settings'}
		{#if settings}
			{#key settingsKey}
				<div class="rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-5">
					<BookingSettingsForm value={settings} {isBn} saving={savingSettings} onsave={saveSettings} />
				</div>
			{/key}
		{/if}
	{:else if layout.areas.length === 0}
		<!-- first run: three ways to start -->
		<div class="rounded-3xl border border-dashed border-slate-300 dark:border-slate-700 p-6 sm:p-10 text-center space-y-6">
			<div>
				<h2 class="text-lg font-extrabold text-slate-900 dark:text-white">{isBn ? 'আপনার রেস্টুরেন্টের টেবিল সাজান' : 'Set up your dining room'}</h2>
				<p class="text-sm text-slate-500 mt-1">{isBn ? 'যেকোনো একভাবে শুরু করুন — পরে যখন খুশি বদলাতে পারবেন' : 'Pick any way to start — you can change everything later'}</p>
			</div>
			<div class="grid gap-3 sm:grid-cols-3 max-w-3xl mx-auto text-left">
				<button type="button" onclick={openQuick} class="rounded-2xl border border-slate-200 dark:border-slate-800 p-5 hover:border-[#00B860] cursor-pointer bg-white dark:bg-slate-950">
					<Users class="w-6 h-6 text-[#00B860]" />
					<div class="mt-3 font-extrabold text-slate-900 dark:text-white">{isBn ? 'দ্রুত সেটআপ' : 'Quick setup'}</div>
					<div class="text-xs text-slate-500 mt-1">{isBn ? '"৬টা ৪ জনের টেবিল" — লিখুন, আমরা সাজিয়ে দেব' : '"Six 4-seat tables" — tell us, we lay them out'}</div>
				</button>
				<button type="button" onclick={openTemplates} class="rounded-2xl border border-slate-200 dark:border-slate-800 p-5 hover:border-[#00B860] cursor-pointer bg-white dark:bg-slate-950">
					<WandSparkles class="w-6 h-6 text-indigo-500" />
					<div class="mt-3 font-extrabold text-slate-900 dark:text-white">{isBn ? 'টেমপ্লেট থেকে' : 'From a template'}</div>
					<div class="text-xs text-slate-500 mt-1">{isBn ? 'ক্যাফে, ফ্যামিলি, বার, ছাদ — একটা বাছুন' : 'Café, family, bar, rooftop — pick one'}</div>
				</button>
				<button type="button" onclick={() => addArea(isBn ? 'ভিতরে' : 'Indoor')} class="rounded-2xl border border-slate-200 dark:border-slate-800 p-5 hover:border-[#00B860] cursor-pointer bg-white dark:bg-slate-950">
					<Pencil class="w-6 h-6 text-amber-500" />
					<div class="mt-3 font-extrabold text-slate-900 dark:text-white">{isBn ? 'নিজে আঁকুন' : 'Draw it yourself'}</div>
					<div class="text-xs text-slate-500 mt-1">{isBn ? 'টেবিল, দরজা, টয়লেট টেনে বসান' : 'Drag tables, doors and toilets into place'}</div>
				</button>
			</div>
		</div>
	{:else}
		<!-- toolbar -->
		<div class="flex flex-wrap items-center gap-2 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-2">
			<div class="flex items-center gap-1 overflow-x-auto max-w-full">
				{#each layout.areas as a, i (a.id)}
					<button
						type="button"
						onclick={() => {
							areaIdx = i;
							selection = [];
						}}
						class="shrink-0 rounded-xl px-3 py-1.5 text-sm font-bold cursor-pointer {i === areaIdx
							? 'bg-[#04110D] text-white dark:bg-[#00EB79] dark:text-[#04110D]'
							: 'text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-900'} {a.is_active ? '' : 'line-through opacity-60'}"
					>
						{isBn && a.name_bn ? a.name_bn : a.name}
						<span class="ml-1 text-[10px] opacity-70">{a.tables.length}</span>
					</button>
				{/each}
				<button type="button" onclick={() => addArea()} class="shrink-0 rounded-xl p-1.5 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-900 cursor-pointer" title={isBn ? 'নতুন এলাকা' : 'New area'}>
					<Plus class="w-4 h-4" />
				</button>
			</div>
			<div class="ml-auto flex flex-wrap items-center gap-1.5">
				<button type="button" class={chipBtn} onclick={undo} disabled={past.length === 0} title="Ctrl+Z"><Undo2 class="w-4 h-4" /></button>
				<button type="button" class={chipBtn} onclick={redo} disabled={future.length === 0} title="Ctrl+Shift+Z"><Redo2 class="w-4 h-4" /></button>
				<button type="button" class={chipBtn} onclick={() => (zoom = Math.max(0.6, +(zoom - 0.2).toFixed(1)))} title={isBn ? 'ছোট' : 'Zoom out'}><ZoomOut class="w-4 h-4" /></button>
				<span class="text-xs font-bold text-slate-500 w-10 text-center">{Math.round(zoom * 100)}%</span>
				<button type="button" class={chipBtn} onclick={() => (zoom = Math.min(2.4, +(zoom + 0.2).toFixed(1)))} title={isBn ? 'বড়' : 'Zoom in'}><ZoomIn class="w-4 h-4" /></button>
				<button type="button" class={chipBtn} onclick={openQuick}><Users class="w-4 h-4" />{isBn ? 'দ্রুত যোগ' : 'Quick add'}</button>
				<button type="button" class={chipBtn} onclick={openTemplates}><WandSparkles class="w-4 h-4" />{isBn ? 'টেমপ্লেট' : 'Templates'}</button>
				<Button onclick={() => save()} disabled={saving || !dirty} class="rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold gap-1.5 cursor-pointer h-9">
					{#if saving}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Save class="w-4 h-4" />{/if}
					{dirty ? (isBn ? 'সেভ করুন' : 'Save') : isBn ? 'সেভ হয়েছে' : 'Saved'}
				</Button>
			</div>
		</div>

		<div class="grid gap-4 lg:grid-cols-[1fr_310px] items-start">
			<div class="space-y-3 min-w-0">
				<!-- palette -->
				<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-3 space-y-2.5">
					<!-- Interaction Mode Bar -->
					<div class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
						<div class="flex flex-wrap items-center gap-1.5">
							<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400 mr-1">{isBn ? 'টুল' : 'Tool'}</span>
							<button
								type="button"
								onclick={() => (drawTool = 'select')}
								class="inline-flex items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold border cursor-pointer transition-colors {drawTool === 'select'
									? 'bg-[#04110D] text-white border-[#04110D] dark:bg-[#00EB79] dark:text-[#04110D] dark:border-[#00EB79]'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00B860]'}"
							>
								<MousePointer2 class="w-3.5 h-3.5" />{isBn ? 'বাছাই ও সরান' : 'Select & Move'}
							</button>
							<button
								type="button"
								onclick={() => { drawTool = drawTool === 'wall' ? 'select' : 'wall'; selection = []; }}
								class="inline-flex items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold border cursor-pointer transition-colors {drawTool === 'wall'
									? 'bg-[#04110D] text-white border-[#04110D] dark:bg-[#00EB79] dark:text-[#04110D] dark:border-[#00EB79]'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00B860]'}"
							>
								<Pencil class="w-3.5 h-3.5" />{isBn ? 'দেয়াল আঁকুন (ড্র্যাগ)' : 'Draw Wall'}
							</button>
							<button
								type="button"
								onclick={() => { drawTool = drawTool === 'erase' ? 'select' : 'erase'; selection = []; }}
								class="inline-flex items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold border cursor-pointer transition-colors {drawTool === 'erase'
									? 'bg-rose-600 text-white border-rose-600'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-rose-400 hover:text-rose-600'}"
							>
								<Eraser class="w-3.5 h-3.5" />{isBn ? 'অবজেক্ট মুছুন' : 'Eraser'}
							</button>
						</div>

						{#if drawTool === 'wall'}
							<div class="flex flex-wrap items-center gap-1">
								{#each WALL_STYLES as ws (ws.key)}
									<button
										type="button"
										onclick={() => (wallDrawStyle = ws.key)}
										class="rounded-lg px-2 py-1 text-[11px] font-bold border cursor-pointer {wallDrawStyle === ws.key
											? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/50 text-[#047857] dark:text-[#00EB79]'
											: 'border-slate-200 dark:border-slate-700 text-slate-500'}"
									>
										{isBn ? ws.bn : ws.en}
									</button>
								{/each}
							</div>
						{/if}
					</div>

					<!-- 1-Click Wall Shapes & Architectural Presets -->
					<div class="flex flex-wrap items-center gap-1.5">
						<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400 mr-1">{isBn ? 'দেয়াল শেপ (১-ক্লিক)' : 'Walls & Shapes'}</span>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('straight')}><Plus class="w-3 h-3" />{isBn ? 'সরল দেয়াল' : 'Wall'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('full_h')}><Plus class="w-3 h-3" />{isBn ? 'ফুল আড়াআড়ি' : 'Full Width Wall'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('full_v')}><Plus class="w-3 h-3" />{isBn ? 'ফুল লম্বালম্বি' : 'Full Height Wall'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('l_corner')}><Plus class="w-3 h-3" />{isBn ? 'এল-কর্নার (L)' : 'L-Corner'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('round')}><Plus class="w-3 h-3" />{isBn ? 'গোল দেয়াল' : 'Round Wall'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('arch')}><Plus class="w-3 h-3" />{isBn ? 'বাঁকানো আর্চ' : 'Curved Arch'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('glass')}><Plus class="w-3 h-3" />{isBn ? 'গ্লাস পার্টিশন' : 'Glass'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('wood')}><Plus class="w-3 h-3" />{isBn ? 'উডেন ডিভাইডার' : 'Wood'}</button>
						<button type="button" class={chipBtn} onclick={() => addWallPreset('perimeter')}><Plus class="w-3 h-3" />{isBn ? 'রুম বাউন্ডারি' : 'Room Border'}</button>
					</div>

					<div class="flex flex-wrap items-center gap-1.5">
						<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400 mr-1">{isBn ? 'টেবিল' : 'Tables'}</span>
						{#each TABLE_PRESETS as p (p.key)}
							<button type="button" class={chipBtn} onclick={() => addTable(p)}>
								<Plus class="w-3 h-3" />{isBn ? p.bn : p.en}
							</button>
						{/each}
					</div>
					<div class="flex flex-wrap items-center gap-1.5">
						<span class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400 mr-1">{isBn ? 'অন্যান্য' : 'Room'}</span>
						{#each OBJECT_KINDS.filter((k) => k !== 'wall') as k (k)}
							<button type="button" class={chipBtn} onclick={() => addObject(k)}>
								<Plus class="w-3 h-3" />{isBn ? OBJECT_META[k].bn : OBJECT_META[k].en}
							</button>
						{/each}
					</div>
				</div>

				{#if drawTool === 'wall'}
					<div class="rounded-xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800/60 px-3 py-2 text-xs text-emerald-800 dark:text-emerald-200 flex items-center justify-between gap-2">
						<span class="inline-flex items-center gap-2">
							<Pencil class="w-3.5 h-3.5 shrink-0" />
							<span>
								{isBn
									? 'দেয়াল আঁকার মোড চালু আছে: গ্রিডের এক প্রান্ত থেকে অন্য প্রান্তে ক্লিক করে ড্র্যাগ করুন (সোজা বা গোল দেয়াল তৈরি হবে)। শেষ হলে "বাছাই ও সরান" এ ক্লিক করুন।'
									: 'Wall Draw Mode active: click and drag on the grid to draw straight or round walls. Switch back to "Select & Move" when done.'}
							</span>
						</span>
						<button type="button" onclick={() => (drawTool = 'select')} class="shrink-0 rounded-lg bg-[#04110D] text-white dark:bg-[#00EB79] dark:text-[#04110D] px-2.5 py-1 text-[11px] font-bold cursor-pointer">
							{isBn ? 'সম্পন্ন' : 'Done'}
						</button>
					</div>
				{/if}

				{#if area}
					<FloorPlan
						{area}
						mode="edit"
						{drawTool}
						{wallDrawStyle}
						selected={selection}
						{zoom}
						{isBn}
						onselect={onSelect}
						onmove={moveTo}
						onresize={(sel, w, h) => setObjectSize(sel, w, h)}
						ondrawwall={(x, y, w, h) => addDrawnWall(x, y, w, h)}
						oneraseobject={(id) => removeObjectById(id)}
						maxHeight="68vh"
					/>
				{/if}
				<p class="text-[11px] text-slate-500 leading-relaxed">
					{isBn
						? 'টিপস: যেকোনো দেয়াল বা টেবিল টেনে সরান · দেয়াল সিলেক্ট করে সবুজ বিন্দু টেনে বড়-ছোট করুন · R চাপলে ঘুরবে · Delete চাপলে মুছবে · Ctrl+Z আগের অবস্থা · Ctrl+S সেভ।'
						: 'Tips: drag to move · drag green handles on any selected wall/object to resize · R rotates · Delete removes · Ctrl+Z undo · Ctrl+S save.'}
				</p>
			</div>

			<!-- inspector -->
			<aside class="space-y-3 lg:sticky lg:top-4">
				<label class="flex items-center justify-between gap-2 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 px-4 py-3 lg:hidden">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-200">{isBn ? 'একাধিক বাছাই (টাচ)' : 'Multi-select (touch)'}</span>
					<Switch bind:checked={multiSelect} size="sm" />
				</label>

				{#if selTables.length === 1}
					{@const t = selTables[0]}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-4 space-y-4">
						<div class="flex items-center justify-between">
							<h3 class="font-extrabold text-slate-900 dark:text-white">{isBn ? 'টেবিল' : 'Table'} {t.code}</h3>
							<div class="flex gap-1">
								<button type="button" class={chipBtn} onclick={rotateSelected} title="R"><RotateCw class="w-3.5 h-3.5" /></button>
								<button type="button" class={chipBtn} onclick={duplicateSelected} title="Ctrl+D"><Copy class="w-3.5 h-3.5" /></button>
								<button type="button" class="{chipBtn} hover:border-rose-400! hover:text-rose-600!" onclick={deleteSelected} title="Delete"><Trash2 class="w-3.5 h-3.5" /></button>
							</div>
						</div>
						<div class="space-y-1">
							<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="ti-code">{isBn ? 'টেবিল কোড' : 'Table code'}</label>
							<input id="ti-code" class={inputCls} value={t.code} maxlength="20" onchange={(e) => updateTable(t.id, { code: e.currentTarget.value.trim() })} />
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div class="space-y-1">
								<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="ti-min">{isBn ? 'কমপক্ষে' : 'Min guests'}</label>
								<input id="ti-min" type="number" min="1" max="40" class={inputCls} value={t.min_capacity} onchange={(e) => setCapacity(t, Number(e.currentTarget.value), t.max_capacity)} />
							</div>
							<div class="space-y-1">
								<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="ti-max">{isBn ? 'সর্বোচ্চ' : 'Max guests'}</label>
								<input id="ti-max" type="number" min="1" max="40" class={inputCls} value={t.max_capacity} onchange={(e) => setCapacity(t, t.min_capacity, Number(e.currentTarget.value))} />
							</div>
						</div>
						<div class="space-y-1.5">
							<span class="text-xs font-bold text-slate-600 dark:text-slate-300">{isBn ? 'আকৃতি' : 'Shape'}</span>
							<div class="flex flex-wrap gap-1">
								{#each SHAPES as sh (sh.key)}
									<button
										type="button"
										onclick={() => setShape(t, sh.key)}
										class="rounded-lg px-2.5 py-1 text-xs font-bold border cursor-pointer {t.shape === sh.key
											? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857] dark:text-[#00EB79]'
											: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}">{isBn ? sh.bn : sh.en}</button
									>
								{/each}
							</div>
						</div>
						<div class="flex items-center justify-between text-xs">
							<span class="font-bold text-slate-600 dark:text-slate-300">{isBn ? 'মাপ' : 'Size'} {t.w}×{t.h}</span>
							<div class="flex gap-1">
								<button type="button" class={chipBtn} onclick={() => resizeSelected(-1, 0)}>W−</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(1, 0)}>W+</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(0, -1)}>H−</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(0, 1)}>H+</button>
							</div>
						</div>
						<div class="space-y-1.5">
							<span class="text-xs font-bold text-slate-600 dark:text-slate-300">{isBn ? 'বৈশিষ্ট্য (অতিথি পছন্দ করতে পারবেন)' : 'Features (guests can ask for these)'}</span>
							<div class="flex flex-wrap gap-1">
								{#each FEATURES as f (f.key)}
									<button
										type="button"
										onclick={() => toggleFeature(t, f.key)}
										class="rounded-full px-2.5 py-1 text-[11px] font-bold border cursor-pointer {t.features.includes(f.key)
											? 'border-indigo-400 bg-indigo-50 dark:bg-indigo-950/40 text-indigo-700 dark:text-indigo-300'
											: 'border-slate-200 dark:border-slate-700 text-slate-500'}">{isBn ? f.bn : f.en}</button
									>
								{/each}
							</div>
						</div>
						<label class="flex items-center justify-between gap-2 text-sm">
							<span class="font-semibold text-slate-700 dark:text-slate-200">{isBn ? 'অনলাইনে বুক করা যাবে' : 'Bookable online'}</span>
							<Switch checked={t.is_reservable} onCheckedChange={(v) => updateTable(t.id, { is_reservable: v })} size="sm" />
						</label>
						<label class="flex items-center justify-between gap-2 text-sm">
							<span class="font-semibold text-slate-700 dark:text-slate-200">{isBn ? 'চালু আছে' : 'In use'}</span>
							<Switch checked={t.is_active} onCheckedChange={(v) => updateTable(t.id, { is_active: v })} size="sm" />
						</label>
					</div>
				{:else if selTables.length > 1}
					<div class="rounded-2xl border border-indigo-200 dark:border-indigo-900 bg-indigo-50/60 dark:bg-indigo-950/30 p-4 space-y-3">
						<h3 class="font-extrabold text-slate-900 dark:text-white">
							{isBn ? `${selTables.length}টি টেবিল বাছাই` : `${selTables.length} tables selected`}
						</h3>
						<p class="text-xs text-slate-600 dark:text-slate-300">
							{isBn
								? `জোড়া দিলে বড় দলকে একসাথে বসানো যাবে (${selTables.reduce((s, t) => s + t.max_capacity, 0)} জন পর্যন্ত)।`
								: `Join them so a big party can sit together (up to ${selTables.reduce((s, t) => s + t.max_capacity, 0)} guests).`}
						</p>
						<div class="flex gap-2">
							<Button onclick={joinSelected} size="sm" class="rounded-xl gap-1.5 bg-indigo-600 hover:bg-indigo-700 text-white cursor-pointer">
								<Link2 class="w-4 h-4" />{isBn ? 'জোড়া দিন' : 'Join tables'}
							</Button>
							<Button onclick={deleteSelected} size="sm" variant="outline" class="rounded-xl gap-1.5 cursor-pointer">
								<Trash2 class="w-4 h-4" />{isBn ? 'মুছুন' : 'Delete'}
							</Button>
						</div>
					</div>
				{:else if selObject}
					{@const o = selObject}
					{@const currentWallStyle = getWallStyle(o)}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-4 space-y-4">
						<div class="flex items-center justify-between">
							<h3 class="font-extrabold text-slate-900 dark:text-white">{isBn ? OBJECT_META[o.kind].bn : OBJECT_META[o.kind].en}</h3>
							<div class="flex gap-1">
								<button type="button" class={chipBtn} onclick={rotateSelected}><RotateCw class="w-3.5 h-3.5" /></button>
								<button type="button" class={chipBtn} onclick={duplicateSelected}><Copy class="w-3.5 h-3.5" /></button>
								<button type="button" class="{chipBtn} hover:border-rose-400! hover:text-rose-600!" onclick={deleteSelected}><Trash2 class="w-3.5 h-3.5" /></button>
							</div>
						</div>
						<div class="space-y-1">
							<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="oi-label">{isBn ? 'লেখা (ঐচ্ছিক)' : 'Label (optional)'}</label>
							<input
								id="oi-label"
								class={inputCls}
								maxlength="32"
								value={displayObjectLabel(o.label)}
								placeholder={isBn ? OBJECT_META[o.kind].bn : OBJECT_META[o.kind].en}
								onchange={(e) => {
									const v = e.currentTarget.value.trim();
									const i = areaIdx;
									mutate((l) => {
										const it = l.areas[i].objects.find((q) => q.id === o.id);
										if (it) {
											it.label = it.kind === 'wall' ? setWallStyleLabel(v, getWallStyle(it)) : v;
										}
									});
								}}
							/>
						</div>
						{#if o.kind === 'wall'}
							<div class="space-y-1.5">
								<span class="text-xs font-bold text-slate-600 dark:text-slate-300">{isBn ? 'দেয়ালের ডিজাইন ও শেপ' : 'Wall Shape & Material'}</span>
								<div class="grid grid-cols-2 gap-1.5">
									{#each WALL_STYLES as ws (ws.key)}
										<button
											type="button"
											onclick={() => setWallStyleOnSelected(ws.key)}
											class="rounded-xl px-2.5 py-1.5 text-xs font-bold border text-left cursor-pointer transition-colors {currentWallStyle === ws.key
												? 'border-[#00B860] bg-emerald-50 dark:bg-emerald-950/40 text-[#047857] dark:text-[#00EB79]'
												: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-slate-300'}"
										>
											{isBn ? ws.bn : ws.en}
										</button>
									{/each}
								</div>
							</div>
						{/if}
						<div class="flex items-center justify-between text-xs">
							<span class="font-bold text-slate-600 dark:text-slate-300">{isBn ? 'মাপ' : 'Size'} {o.w}×{o.h}</span>
							<div class="flex gap-1">
								<button type="button" class={chipBtn} onclick={() => resizeSelected(-1, 0)}>W−</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(1, 0)}>W+</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(0, -1)}>H−</button>
								<button type="button" class={chipBtn} onclick={() => resizeSelected(0, 1)}>H+</button>
							</div>
						</div>
						{#if o.kind === 'wall'}
							<div class="grid grid-cols-2 gap-1.5 pt-1">
								<button type="button" class="{chipBtn} justify-center" onclick={() => stretchWallFull('w')}>
									<Maximize2 class="w-3 h-3" />{isBn ? 'পুরো প্রস্থ জুড়ে' : 'Full Width'}
								</button>
								<button type="button" class="{chipBtn} justify-center" onclick={() => stretchWallFull('h')}>
									<Maximize2 class="w-3 h-3" />{isBn ? 'পুরো দৈর্ঘ্য জুড়ে' : 'Full Height'}
								</button>
							</div>
						{/if}
					</div>
				{:else if area}
					<!-- area settings -->
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-4 space-y-4">
						<div class="flex items-center justify-between">
							<h3 class="font-extrabold text-slate-900 dark:text-white">{isBn ? 'এলাকা' : 'Area'}</h3>
							<button type="button" class="{chipBtn} hover:border-rose-400! hover:text-rose-600!" onclick={deleteArea}><Trash2 class="w-3.5 h-3.5" /></button>
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div class="space-y-1">
								<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="ai-name">{isBn ? 'নাম (English)' : 'Name'}</label>
								<input
									id="ai-name"
									class={inputCls}
									maxlength="60"
									value={area.name}
									onchange={(e) => {
										const v = e.currentTarget.value.trim();
										const i = areaIdx;
										if (v) mutate((l) => (l.areas[i].name = v));
									}}
								/>
							</div>
							<div class="space-y-1">
								<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="ai-name-bn">{isBn ? 'নাম (বাংলা)' : 'Name (Bangla)'}</label>
								<input
									id="ai-name-bn"
									class={inputCls}
									maxlength="60"
									value={area.name_bn}
									onchange={(e) => {
										const v = e.currentTarget.value.trim();
										const i = areaIdx;
										mutate((l) => (l.areas[i].name_bn = v));
									}}
								/>
							</div>
						</div>
						<div class="flex items-center justify-between text-xs">
							<span class="font-bold text-slate-600 dark:text-slate-300">{isBn ? 'ফ্লোরের মাপ' : 'Floor size'} {area.grid_cols}×{area.grid_rows}</span>
							<div class="flex gap-1">
								<button type="button" class={chipBtn} onclick={() => resizeGrid(-1, 0)}>W−</button>
								<button type="button" class={chipBtn} onclick={() => resizeGrid(1, 0)}>W+</button>
								<button type="button" class={chipBtn} onclick={() => resizeGrid(0, -1)}>H−</button>
								<button type="button" class={chipBtn} onclick={() => resizeGrid(0, 1)}>H+</button>
							</div>
						</div>
						<label class="flex items-center justify-between gap-2 text-sm">
							<span class="font-semibold text-slate-700 dark:text-slate-200">{isBn ? 'অনলাইনে বুক করা যাবে' : 'Bookable online'}</span>
							<Switch checked={area.is_reservable} onCheckedChange={(v) => mutate((l) => (l.areas[areaIdx].is_reservable = v))} size="sm" />
						</label>
						<label class="flex items-center justify-between gap-2 text-sm">
							<span class="font-semibold text-slate-700 dark:text-slate-200">{isBn ? 'চালু আছে' : 'Open'}</span>
							<Switch checked={area.is_active} onCheckedChange={(v) => mutate((l) => (l.areas[areaIdx].is_active = v))} size="sm" />
						</label>
						<p class="text-[11px] text-slate-500">{isBn ? 'কোনো টেবিল বা জিনিসে ক্লিক করলে এখানে তার সেটিংস দেখাবে।' : 'Click any table or item to edit it here.'}</p>
					</div>
				{/if}

				{#if areaCombos.length}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 p-4 space-y-2">
						<h3 class="text-sm font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
							<Link2 class="w-4 h-4 text-indigo-500" />{isBn ? 'জোড়া টেবিল' : 'Joined tables'}
						</h3>
						{#each areaCombos as c (c.id)}
							<div class="flex items-center justify-between gap-2 text-xs">
								<button type="button" class="font-mono font-bold text-slate-700 dark:text-slate-200 hover:underline cursor-pointer text-left" onclick={() => (selection = c.table_ids.map((id) => ({ kind: 'table' as const, id })))}>
									{comboCodes(c.table_ids)}
								</button>
								<span class="text-slate-500 shrink-0">{c.min_capacity}–{c.max_capacity} {isBn ? 'জন' : 'guests'}</span>
								<button type="button" class="p-1 text-slate-400 hover:text-rose-500 cursor-pointer" onclick={() => removeCombo(c.id)} title={isBn ? 'জোড়া খুলুন' : 'Unjoin'}>
									<Unlink class="w-3.5 h-3.5" />
								</button>
							</div>
						{/each}
					</div>
				{/if}
			</aside>
		</div>
	{/if}
</div>

<!-- quick setup -->
<Dialog.Root open={quickOpen} onOpenChange={(o) => (quickOpen = o)}>
	<Dialog.Content class="max-w-lg rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'দ্রুত টেবিল যোগ করুন' : 'Quick add tables'}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{isBn ? 'কতগুলো, কতজনের — বলুন; আমরা সারি করে সাজিয়ে দেব। পরে টেনে সরাতে পারবেন।' : 'Say how many and for how many guests — we line them up. Drag them around later.'}
			</Dialog.Description>
		</Dialog.Header>
		<div class="space-y-4 pt-1">
			<div class="space-y-1">
				<label class="text-xs font-bold text-slate-600 dark:text-slate-300" for="qs-area">{isBn ? 'এলাকার নাম' : 'Area name'}</label>
				<input id="qs-area" class={inputCls} bind:value={quickArea} list="qs-areas" />
				<datalist id="qs-areas">
					{#each layout.areas as a (a.id)}<option value={a.name}></option>{/each}
					<option value="Indoor"></option><option value="Terrace"></option><option value="Rooftop"></option><option value="Family hall"></option>
				</datalist>
			</div>
			<div class="space-y-2">
				{#each quickGroups as g, i}
					<div class="flex items-center gap-2 text-sm">
						<input type="number" min="1" max="100" bind:value={g.count} class="{inputCls} w-16!" aria-label={isBn ? 'কয়টি' : 'how many'} />
						<span class="text-slate-500">×</span>
						<select bind:value={g.capacity} class="{inputCls} w-24!" aria-label={isBn ? 'আসন' : 'seats'}>
							{#each [1, 2, 3, 4, 5, 6, 8, 10, 12] as n}<option value={n}>{n} {isBn ? 'জন' : 'seats'}</option>{/each}
						</select>
						<select bind:value={g.shape} class="{inputCls} flex-1" aria-label={isBn ? 'আকৃতি' : 'shape'}>
							{#each SHAPES as sh (sh.key)}<option value={sh.key}>{isBn ? sh.bn : sh.en}</option>{/each}
						</select>
						<button type="button" class="p-1.5 text-slate-400 hover:text-rose-500 cursor-pointer" onclick={() => quickGroups.splice(i, 1)} aria-label={isBn ? 'মুছুন' : 'Remove'}>
							<Trash2 class="w-4 h-4" />
						</button>
					</div>
				{/each}
				<button type="button" class={chipBtn} onclick={() => quickGroups.push({ count: 2, capacity: 6, shape: 'rect' })}>
					<Plus class="w-3.5 h-3.5" />{isBn ? 'আরেক ধরনের টেবিল' : 'Another table type'}
				</button>
			</div>
			{#if totals.tables > 0}
				<label class="flex items-center justify-between gap-2 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-900 px-3 py-2 text-xs">
					<span class="font-semibold text-amber-800 dark:text-amber-300">{isBn ? 'আগের সব টেবিল মুছে নতুন করে শুরু' : 'Replace my whole layout'}</span>
					<Switch bind:checked={quickReplace} size="sm" />
				</label>
			{/if}
		</div>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (quickOpen = false)} class="rounded-xl cursor-pointer">{isBn ? 'বাতিল' : 'Cancel'}</Button>
			<Button onclick={() => runQuick()} disabled={quickBusy || quickGroups.every((g) => !g.count)} class="rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold cursor-pointer gap-1.5">
				{#if quickBusy}<Loader2 class="w-4 h-4 animate-spin" />{/if}
				{isBn ? `${quickGroups.reduce((s, g) => s + Number(g.count || 0), 0)}টি টেবিল যোগ করুন` : `Add ${quickGroups.reduce((s, g) => s + Number(g.count || 0), 0)} tables`}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- templates -->
<Dialog.Root open={templatesOpen} onOpenChange={(o) => (templatesOpen = o)}>
	<Dialog.Content class="max-w-4xl rounded-3xl max-h-[90vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'একটা টেমপ্লেট বাছুন' : 'Start from a template'}</Dialog.Title>
			<Dialog.Description class="text-xs">{isBn ? 'বসানোর পর নিজের মতো বদলে নিন' : 'Apply one, then tweak it to match your room'}</Dialog.Description>
		</Dialog.Header>
		{#if templates.length === 0}
			<div class="py-10 flex justify-center"><Loader2 class="w-6 h-6 animate-spin text-slate-400" /></div>
		{:else}
			<div class="grid gap-4 sm:grid-cols-2">
				{#each templates as tp (tp.key)}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3 space-y-3">
						{#if tp.preview?.[0]}
							<div class="pointer-events-none">
								<FloorPlan
									area={{
										...tp.preview[0],
										id: 'tpl-' + tp.key,
										tables: (tp.preview[0].tables || []).map((t: any, i: number) => ({ ...t, id: `tpl-t${i}`, features: t.features || [] })),
										objects: (tp.preview[0].objects || []).map((o: any, i: number) => ({ ...o, id: `tpl-o${i}` }))
									}}
									mode="preview"
									{isBn}
									maxHeight="190px"
								/>
							</div>
						{/if}
						<div class="flex items-start justify-between gap-2">
							<div>
								<div class="font-extrabold text-slate-900 dark:text-white">{isBn ? tp.name_bn : tp.name}</div>
								<div class="text-xs text-slate-500">{isBn ? tp.description_bn : tp.description}</div>
								<div class="text-[11px] text-slate-400 mt-0.5">
									{isBn ? `${tp.tables}টি টেবিল · ${tp.seats} আসন · ${tp.preview.length}টি এলাকা` : `${tp.tables} tables · ${tp.seats} seats · ${tp.preview.length} area(s)`}
								</div>
							</div>
							<Button size="sm" disabled={quickBusy} onclick={() => applyTemplate(tp.key)} class="rounded-xl bg-[#04110D] text-white hover:bg-black dark:bg-[#00EB79] dark:text-[#04110D] font-bold cursor-pointer shrink-0">
								{isBn ? 'এটা নিন' : 'Use this'}
							</Button>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- removed tables still booked -->
<Dialog.Root open={!!conflict} onOpenChange={(o) => !o && (conflict = null)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'এই টেবিলগুলোতে বুকিং আছে' : 'These tables have bookings'}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{isBn ? 'মুছে ফেললে নিচের রিজার্ভেশনগুলোর টেবিল খালি হয়ে যাবে — লাইভ ফ্লোর থেকে নতুন টেবিল দিতে হবে।' : 'If you remove them, these reservations lose their table and need a new one from the live floor.'}
			</Dialog.Description>
		</Dialog.Header>
		<ul class="space-y-1.5 text-sm max-h-60 overflow-y-auto">
			{#each conflict?.reservations || [] as r}
				<li class="flex justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-900 px-3 py-2">
					<span class="font-semibold">{r.guest_name}</span>
					<span class="text-slate-500">{new Date(r.time).toLocaleString(isBn ? 'bn-BD' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short' })} · {r.table_code}</span>
				</li>
			{/each}
		</ul>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (conflict = null)} class="rounded-xl cursor-pointer">{isBn ? 'থাক, বাতিল' : 'Keep tables'}</Button>
			<Button onclick={() => conflict?.retry()} class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer">{isBn ? 'তবুও মুছুন' : 'Remove anyway'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
