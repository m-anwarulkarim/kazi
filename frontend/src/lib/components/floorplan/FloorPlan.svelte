<!--
  One floor-plan renderer for three jobs:
    mode="edit"  merchant drags tables/objects on a snapping grid (mouse + touch)
    mode="live"  host sees each table's service state; reservations can be dropped on tables
    mode="pick"  guest taps a free table
  Coordinates are grid cells; the SVG viewBox scales to any screen (phone → kitchen TV).
-->
<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import {
		CELL,
		OBJECT_META,
		STATUS_META,
		computeGroupMerge,
		displayObjectLabel,
		footprint,
		getWallStyle,
		minutesSince,
		tableFits,
		type FloorArea,
		type FloorObject,
		type FloorTable,
		type GroupMergeInfo,
		type ItemKind,
		type Selection,
		type WallStyle
	} from './types';

	type Mode = 'edit' | 'live' | 'pick' | 'preview';
	export type DrawTool = 'select' | 'wall' | 'erase';

	let {
		area,
		mode = 'edit',
		drawTool = 'select',
		wallDrawStyle = 'solid',
		selected = [],
		available = null,
		highlight = null,
		zoom = 1,
		now = Date.now(),
		isBn = false,
		timeZone = undefined,
		maxHeight = '70vh',
		fitWidth = false,
		onselect,
		onmove,
		onresize,
		ondrawwall,
		oneraseobject,
		ontableclick,
		ondropreservation
	}: {
		area: FloorArea;
		mode?: Mode;
		drawTool?: DrawTool;
		wallDrawStyle?: WallStyle;
		selected?: Selection[];
		/** pick mode: tables that can be chosen */
		available?: string[] | null;
		/** ids drawn with an accent ring (e.g. a combination, a reservation's tables) */
		highlight?: string[] | null;
		zoom?: number;
		now?: number;
		isBn?: boolean;
		/** IANA zone used to print reservation times (the restaurant's, not the device's) */
		timeZone?: string;
		maxHeight?: string;
		fitWidth?: boolean;
		onselect?: (sel: Selection | null, additive: boolean) => void;
		onmove?: (sel: Selection, x: number, y: number) => void;
		onresize?: (sel: Selection, w: number, h: number) => void;
		ondrawwall?: (x: number, y: number, w: number, h: number) => void;
		oneraseobject?: (id: string) => void;
		ontableclick?: (table: FloorTable) => void;
		ondropreservation?: (tableId: string, reservationId: string) => void;
	} = $props();

	let svgEl = $state<SVGSVGElement | null>(null);
	let drag = $state<{
		kind: ItemKind;
		id: string;
		offX: number;
		offY: number;
		x: number;
		y: number;
		valid: boolean;
		moved: boolean;
	} | null>(null);

	let resizeDrag = $state<{
		kind: ItemKind;
		id: string;
		axis: 'w' | 'h' | 'wh';
		w: number;
		h: number;
	} | null>(null);

	let wallDraw = $state<{
		startX: number;
		startY: number;
		currX: number;
		currY: number;
	} | null>(null);

	let dropTarget = $state<string | null>(null);

	const W = $derived(area.grid_cols * CELL);
	const H = $derived(area.grid_rows * CELL);
	const selectedIds = $derived(new Set(selected.map((s) => s.id)));
	const availableSet = $derived(available ? new Set(available) : null);
	const highlightSet = $derived(highlight ? new Set(highlight) : null);

	/** Merge animation data — only active in pick mode with 2+ tables selected. */
	const groupMerge: GroupMergeInfo | null = $derived(
		mode === 'pick' && selectedIds.size >= 2
			? computeGroupMerge(area.tables, selectedIds)
			: null
	);

	/** Fraction each selected table shifts toward the centroid (0 = none, 1 = all the way). */
	const MERGE_PULL = 0.07;

	const wallPreview = $derived.by(() => {
		if (!wallDraw) return null;
		const dx = wallDraw.currX - wallDraw.startX;
		const dy = wallDraw.currY - wallDraw.startY;
		if (wallDrawStyle === 'round' || wallDrawStyle === 'arch') {
			const x = Math.min(wallDraw.startX, wallDraw.currX);
			const y = Math.min(wallDraw.startY, wallDraw.currY);
			const w = Math.max(2, Math.abs(dx) + 1);
			const h = Math.max(2, Math.abs(dy) + 1);
			return {
				x: Math.min(x, area.grid_cols - w),
				y: Math.min(y, area.grid_rows - h),
				w: Math.min(w, area.grid_cols),
				h: Math.min(h, area.grid_rows)
			};
		}
		// Snap to horizontal or vertical straight line for super-clean drawing
		if (Math.abs(dx) >= Math.abs(dy)) {
			const x = Math.min(wallDraw.startX, wallDraw.currX);
			const w = Math.abs(dx) + 1;
			return { x, y: wallDraw.startY, w, h: 1 };
		} else {
			const y = Math.min(wallDraw.startY, wallDraw.currY);
			const h = Math.abs(dy) + 1;
			return { x: wallDraw.startX, y, w: 1, h };
		}
	});

	function toCell(e: PointerEvent): { x: number; y: number } {
		if (!svgEl) return { x: 0, y: 0 };
		const m = svgEl.getScreenCTM();
		if (!m) return { x: 0, y: 0 };
		const pt = new DOMPoint(e.clientX, e.clientY).matrixTransform(m.inverse());
		return { x: pt.x / CELL, y: pt.y / CELL };
	}

	function clampCell(e: PointerEvent): { cx: number; cy: number } {
		const c = toCell(e);
		return {
			cx: Math.max(0, Math.min(area.grid_cols - 1, Math.floor(c.x))),
			cy: Math.max(0, Math.min(area.grid_rows - 1, Math.floor(c.y)))
		};
	}

	function itemOf(kind: ItemKind, id: string): FloorTable | FloorObject | undefined {
		return kind === 'table' ? area.tables.find((t) => t.id === id) : area.objects.find((o) => o.id === id);
	}

	function pos(kind: ItemKind, it: { id: string; x: number; y: number }) {
		return drag && drag.kind === kind && drag.id === it.id ? { x: drag.x, y: drag.y } : { x: it.x, y: it.y };
	}

	function dims(kind: ItemKind, it: { id: string; w: number; h: number }) {
		return resizeDrag && resizeDrag.kind === kind && resizeDrag.id === it.id ? { w: resizeDrag.w, h: resizeDrag.h } : { w: it.w, h: it.h };
	}

	function onItemDown(e: PointerEvent, kind: ItemKind, it: FloorTable | FloorObject) {
		if (mode !== 'edit' || e.button > 0) return;
		if (drawTool === 'erase') {
			if (kind === 'object') {
				e.stopPropagation();
				e.preventDefault();
				oneraseobject?.(it.id);
			}
			return;
		}
		if (drawTool === 'wall') {
			// Allow drawing right over/near objects
			onBackgroundDown(e);
			return;
		}
		e.stopPropagation();
		e.preventDefault();
		onselect?.({ kind, id: it.id }, e.shiftKey || e.metaKey || e.ctrlKey);
		const c = toCell(e);
		drag = { kind, id: it.id, offX: c.x - it.x, offY: c.y - it.y, x: it.x, y: it.y, valid: true, moved: false };
		svgEl?.setPointerCapture(e.pointerId);
	}

	function onResizeDown(e: PointerEvent, kind: ItemKind, it: FloorObject, axis: 'w' | 'h' | 'wh') {
		if (mode !== 'edit' || e.button > 0) return;
		e.stopPropagation();
		e.preventDefault();
		resizeDrag = { kind, id: it.id, axis, w: it.w, h: it.h };
		svgEl?.setPointerCapture(e.pointerId);
	}

	function onPointerMove(e: PointerEvent) {
		if (wallDraw) {
			const { cx, cy } = clampCell(e);
			wallDraw.currX = cx;
			wallDraw.currY = cy;
			return;
		}
		if (resizeDrag) {
			const it = itemOf(resizeDrag.kind, resizeDrag.id) as FloorObject | undefined;
			if (!it) return;
			const c = toCell(e);
			const turned = it.rotation === 90 || it.rotation === 270;
			let nw = resizeDrag.w;
			let nh = resizeDrag.h;
			if (resizeDrag.axis === 'w' || resizeDrag.axis === 'wh') {
				const target = Math.max(1, Math.round(c.x - it.x));
				if (turned) nh = Math.min(area.grid_rows - it.y, target);
				else nw = Math.min(area.grid_cols - it.x, target);
			}
			if (resizeDrag.axis === 'h' || resizeDrag.axis === 'wh') {
				const target = Math.max(1, Math.round(c.y - it.y));
				if (turned) nw = Math.min(area.grid_cols - it.x, target);
				else nh = Math.min(area.grid_rows - it.y, target);
			}
			resizeDrag.w = Math.max(1, Math.min(80, nw));
			resizeDrag.h = Math.max(1, Math.min(80, nh));
			return;
		}
		if (!drag) return;
		const it = itemOf(drag.kind, drag.id);
		if (!it) return;
		const fp = footprint({ ...it, x: 0, y: 0 });
		const c = toCell(e);
		const nx = Math.max(0, Math.min(area.grid_cols - fp.w, Math.round(c.x - drag.offX)));
		const ny = Math.max(0, Math.min(area.grid_rows - fp.h, Math.round(c.y - drag.offY)));
		if (nx !== drag.x || ny !== drag.y) {
			drag.x = nx;
			drag.y = ny;
			drag.moved = true;
			drag.valid = drag.kind === 'table' ? tableFits(area, { x: nx, y: ny, w: fp.w, h: fp.h }, drag.id) : true;
		}
	}

	function onPointerUp() {
		if (wallDraw) {
			const pv = wallPreview;
			wallDraw = null;
			if (pv) ondrawwall?.(pv.x, pv.y, pv.w, pv.h);
			return;
		}
		if (resizeDrag) {
			const it = itemOf(resizeDrag.kind, resizeDrag.id);
			if (it && (resizeDrag.w !== it.w || resizeDrag.h !== it.h)) {
				onresize?.({ kind: resizeDrag.kind, id: resizeDrag.id }, resizeDrag.w, resizeDrag.h);
			}
			resizeDrag = null;
			return;
		}
		if (!drag) return;
		if (drag.moved && drag.valid) onmove?.({ kind: drag.kind, id: drag.id }, drag.x, drag.y);
		drag = null;
	}

	function onBackgroundDown(e: PointerEvent) {
		if (mode !== 'edit') return;
		if (drawTool === 'wall') {
			e.preventDefault();
			const { cx, cy } = clampCell(e);
			wallDraw = { startX: cx, startY: cy, currX: cx, currY: cy };
			svgEl?.setPointerCapture(e.pointerId);
			return;
		}
		if (e.target === e.currentTarget) onselect?.(null, false);
	}

	function activate(t: FloorTable) {
		if (mode === 'live') ontableclick?.(t);
		if (mode === 'pick' && (!availableSet || availableSet.has(t.id))) ontableclick?.(t);
	}

	function keyActivate(e: KeyboardEvent, t: FloorTable) {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			activate(t);
		}
	}

	// ── table look ──
	function tableColors(t: FloorTable): { fill: string; stroke: string; text: string; dash: string; opacity: number } {
		const sel = selectedIds.has(t.id);
		const invalid = drag?.id === t.id && !drag.valid;
		if (mode === 'live') {
			const st = STATUS_META[t.display_status || t.live_status || 'free'];
			return {
				fill: st.fill,
				stroke: dropTarget === t.id ? '#00EB79' : sel ? '#04110D' : st.stroke,
				text: st.text,
				dash: '',
				opacity: t.is_active ? 1 : 0.35
			};
		}
		if (mode === 'pick') {
			const can = !availableSet || availableSet.has(t.id);
			if (sel) return { fill: '#00EB79', stroke: '#047857', text: '#04110D', dash: '', opacity: 1 };
			return can
				? { fill: '#ecfdf5', stroke: '#10b981', text: '#065f46', dash: '', opacity: 1 }
				: { fill: '#f1f5f9', stroke: '#cbd5e1', text: '#94a3b8', dash: '', opacity: 0.55 };
		}
		return {
			fill: invalid ? '#fee2e2' : sel ? '#ecfdf5' : '#ffffff',
			stroke: invalid ? '#dc2626' : sel ? '#00B860' : '#475569',
			text: '#0f172a',
			dash: t.is_reservable ? '' : '5 4',
			opacity: t.is_active ? 1 : 0.4
		};
	}

	function chairs(t: FloorTable, w: number, h: number): { cx: number; cy: number }[] {
		const n = Math.max(1, Math.min(t.max_capacity, 20));
		const out: { cx: number; cy: number }[] = [];
		if (t.shape === 'bar' || t.shape === 'booth') return out;
		if (t.shape === 'round') {
			const rx = w / 2 - 6;
			const ry = h / 2 - 6;
			for (let i = 0; i < n; i++) {
				const a = (i / n) * Math.PI * 2 - Math.PI / 2;
				out.push({ cx: Math.cos(a) * rx, cy: Math.sin(a) * ry });
			}
			return out;
		}
		const square = Math.abs(w - h) < 1 && n >= 3;
		const counts = [0, 0, 0, 0]; // top, bottom, left, right
		if (square) for (let i = 0; i < n; i++) counts[i % 4]++;
		else {
			counts[0] = Math.ceil(n / 2);
			counts[1] = Math.floor(n / 2);
		}
		const along = (count: number, len: number) =>
			Array.from({ length: count }, (_, i) => -len / 2 + (len / (count + 1)) * (i + 1));
		for (const x of along(counts[0], w - 16)) out.push({ cx: x, cy: -h / 2 + 6 });
		for (const x of along(counts[1], w - 16)) out.push({ cx: x, cy: h / 2 - 6 });
		for (const y of along(counts[2], h - 16)) out.push({ cx: -w / 2 + 6, cy: y });
		for (const y of along(counts[3], h - 16)) out.push({ cx: w / 2 - 6, cy: y });
		return out;
	}

	function seatsLabel(t: FloorTable): string {
		const n = (v: number) => (isBn ? String(v).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(v));
		return t.min_capacity === t.max_capacity ? n(t.max_capacity) : `${n(t.min_capacity)}–${n(t.max_capacity)}`;
	}

	function liveLine(t: FloorTable): string {
		const st = t.display_status || t.live_status;
		if (st === 'reserved' && t.next_reservation) {
			let hm = '';
			try {
				hm = new Date(t.next_reservation.time).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', timeZone });
			} catch {
				hm = new Date(t.next_reservation.time).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
			}
			return `${hm} · ${t.next_reservation.party_size}p`;
		}
		if (st && st !== 'free') {
			const m = minutesSince(t.live_since, now);
			const p = t.live_party_size ? `${t.live_party_size}p` : '';
			return [p, m !== null ? `${m}m` : ''].filter(Boolean).join(' · ');
		}
		return seatsLabel(t);
	}

	const OBJECT_STYLE: Record<string, { fill: string; stroke: string; text: string }> = {
		wall: { fill: '#334155', stroke: '#1e293b', text: '#f8fafc' },
		window: { fill: '#e0f2fe', stroke: '#0ea5e9', text: '#0369a1' },
		door: { fill: 'transparent', stroke: '#d97706', text: '#92400e' },
		toilet: { fill: '#f0f9ff', stroke: '#38bdf8', text: '#0c4a6e' },
		kitchen: { fill: '#fff1f2', stroke: '#f43f5e', text: '#9f1239' },
		counter: { fill: '#fef3c7', stroke: '#b45309', text: '#78350f' },
		cashier: { fill: '#fef9c3', stroke: '#ca8a04', text: '#713f12' },
		bar: { fill: '#fde68a', stroke: '#92400e', text: '#78350f' },
		pillar: { fill: '#64748b', stroke: '#334155', text: '#ffffff' },
		plant: { fill: '#bbf7d0', stroke: '#16a34a', text: '#14532d' },
		stairs: { fill: '#f1f5f9', stroke: '#475569', text: '#334155' },
		label: { fill: 'transparent', stroke: 'transparent', text: '#475569' }
	};

	function objLabel(o: FloorObject): string {
		const cleaned = displayObjectLabel(o.label);
		if (cleaned) return cleaned;
		if (o.kind === 'wall') return '';
		const m = OBJECT_META[o.kind];
		return m ? (isBn ? m.bn : m.en) : o.kind;
	}
</script>

<div class="relative w-full overflow-auto rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-950/60" style="max-height:{maxHeight}">
	<svg
		bind:this={svgEl}
		viewBox="-8 -8 {W + 16} {H + 16}"
		class="block select-none {mode === 'edit' && drawTool === 'wall' ? 'cursor-crosshair' : mode === 'edit' && drawTool === 'erase' ? 'cursor-not-allowed' : ''}"
		style="width:{zoom * 100}%; {fitWidth ? '' : `min-width:${Math.min(W, 520) * zoom}px;`} {mode === 'edit' ? (drawTool !== 'select' ? 'touch-action: none;' : 'touch-action: pan-x pan-y;') : ''}"
		role="application"
		aria-label={isBn ? `${area.name_bn || area.name} ফ্লোর প্ল্যান` : `${area.name} floor plan`}
		onpointermove={onPointerMove}
		onpointerup={onPointerUp}
		onpointercancel={onPointerUp}
	>
		<defs>
			<pattern id="fp-dots-{area.id}" width={CELL} height={CELL} patternUnits="userSpaceOnUse">
				<circle cx="0" cy="0" r="1.6" class="fill-slate-300 dark:fill-slate-700" />
			</pattern>
			<pattern id="fp-hatch" width="8" height="8" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
				<line x1="0" y1="0" x2="0" y2="8" stroke="#fda4af" stroke-width="3" />
			</pattern>
			<pattern id="fp-wood" width="12" height="12" patternUnits="userSpaceOnUse" patternTransform="rotate(30)">
				<rect width="12" height="12" fill="#d97706" opacity="0.22" />
				<line x1="0" y1="0" x2="0" y2="12" stroke="#92400e" stroke-width="2" opacity="0.45" />
			</pattern>
			<pattern id="fp-glass" width="14" height="14" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
				<rect width="14" height="14" fill="#bae6fd" opacity="0.35" />
				<line x1="0" y1="0" x2="0" y2="14" stroke="#ffffff" stroke-width="2" opacity="0.65" />
			</pattern>
			<!-- group-merge glow filter -->
			<filter id="fp-merge-glow" x="-40%" y="-40%" width="180%" height="180%">
				<feGaussianBlur stdDeviation="8" result="blur" />
				<feMerge>
					<feMergeNode in="blur" />
					<feMergeNode in="SourceGraphic" />
				</feMerge>
			</filter>
		</defs>

		<!-- floor -->
		<rect
			x="0"
			y="0"
			width={W}
			height={H}
			rx="14"
			class="fill-white dark:fill-slate-900 stroke-slate-300 dark:stroke-slate-700"
			stroke-width="2"
			role="presentation"
			onpointerdown={onBackgroundDown}
		/>
		{#if mode === 'edit'}
			<rect x="0" y="0" width={W} height={H} fill="url(#fp-dots-{area.id})" pointer-events="none" />
		{/if}

		<!-- objects (under tables) -->
		{#each area.objects as o (o.id)}
			{@const p = pos('object', o)}
			{@const dm = dims('object', o)}
			{@const fp = footprint({ ...o, ...p, ...dm })}
			{@const cx = (fp.x + fp.w / 2) * CELL}
			{@const cy = (fp.y + fp.h / 2) * CELL}
			{@const w = dm.w * CELL}
			{@const h = dm.h * CELL}
			{@const st = OBJECT_STYLE[o.kind] || OBJECT_STYLE.label}
			{@const sel = selectedIds.has(o.id)}
			{@const wStyle = getWallStyle(o)}
			<g
				class={mode === 'edit' ? (drawTool === 'erase' ? 'cursor-pointer hover:opacity-60' : drawTool === 'wall' ? 'pointer-events-none' : 'cursor-grab active:cursor-grabbing') : 'pointer-events-none'}
				style={mode === 'edit' ? 'touch-action:none' : undefined}
				onpointerdown={(e) => onItemDown(e, 'object', o)}
				role="presentation"
			>
				<title>{objLabel(o) || (isBn ? OBJECT_META[o.kind]?.bn : OBJECT_META[o.kind]?.en)}</title>
				<g transform="translate({cx} {cy}) rotate({o.rotation})">
					{#if o.kind === 'plant'}
						<circle r={Math.min(w, h) / 2 - 4} fill={st.fill} stroke={st.stroke} stroke-width="2" />
						<circle r={Math.min(w, h) / 5} fill={st.stroke} opacity="0.5" />
					{:else if o.kind === 'door'}
						<rect x={-w / 2} y={-h / 2} width={w} height={h} fill="#fffbeb" stroke={st.stroke} stroke-width="1.5" stroke-dasharray="4 3" rx="3" />
						<line x1={-w / 2 + 4} y1="0" x2={w / 2 - 4} y2="0" stroke={st.stroke} stroke-width="3" stroke-linecap="round" />
					{:else if o.kind === 'stairs'}
						<rect x={-w / 2} y={-h / 2} width={w} height={h} fill={st.fill} stroke={st.stroke} stroke-width="1.5" rx="3" />
						{#each Array.from({ length: Math.max(3, dm.h * 3) }) as _, i}
							<line x1={-w / 2 + 3} x2={w / 2 - 3} y1={-h / 2 + ((i + 1) * h) / (Math.max(3, dm.h * 3) + 1)} y2={-h / 2 + ((i + 1) * h) / (Math.max(3, dm.h * 3) + 1)} stroke={st.stroke} stroke-width="1" />
						{/each}
					{:else if o.kind === 'wall'}
						{#if wStyle === 'round'}
							<ellipse
								rx={Math.max(8, w / 2 - 6)}
								ry={Math.max(8, h / 2 - 6)}
								fill="none"
								stroke="#334155"
								stroke-width="10"
							/>
							<ellipse
								rx={Math.max(8, w / 2 - 6)}
								ry={Math.max(8, h / 2 - 6)}
								fill="none"
								stroke="#94a3b8"
								stroke-width="2"
								stroke-dasharray="6 4"
							/>
						{:else if wStyle === 'arch'}
							<path
								d="M {-w / 2 + 4} {h / 2 - 6} Q 0 {-h / 2 - h * 0.35} {w / 2 - 4} {h / 2 - 6}"
								fill="none"
								stroke="#334155"
								stroke-width="10"
								stroke-linecap="round"
							/>
							<path
								d="M {-w / 2 + 4} {h / 2 - 6} Q 0 {-h / 2 - h * 0.35} {w / 2 - 4} {h / 2 - 6}"
								fill="none"
								stroke="#cbd5e1"
								stroke-width="1.5"
								stroke-dasharray="5 4"
								stroke-linecap="round"
							/>
						{:else if wStyle === 'glass'}
							<rect x={-w / 2 + 1} y={-h / 2 + 6} width={w - 2} height={Math.max(12, h - 12)} rx="4" fill="url(#fp-glass)" stroke="#0284c7" stroke-width="2" />
							<line x1={-w / 2 + 5} y1="0" x2={w / 2 - 5} y2="0" stroke="#38bdf8" stroke-width="1" opacity="0.7" />
						{:else if wStyle === 'wood'}
							<rect x={-w / 2 + 1} y={-h / 2 + 4} width={w - 2} height={Math.max(14, h - 8)} rx="3" fill="url(#fp-wood)" stroke="#92400e" stroke-width="2" />
						{:else if wStyle === 'railing'}
							<line x1={-w / 2 + 6} y1="0" x2={w / 2 - 6} y2="0" stroke="#475569" stroke-width="4" stroke-dasharray="10 6" stroke-linecap="round" />
							<circle cx={-w / 2 + 6} cy="0" r="4" fill="#334155" />
							<circle cx={w / 2 - 6} cy="0" r="4" fill="#334155" />
						{:else}
							<!-- Clean architectural solid wall -->
							<rect x={-w / 2 + 1} y={-h / 2 + 4} width={w - 2} height={Math.max(14, h - 8)} rx="4" fill={st.fill} stroke={st.stroke} stroke-width="1.5" />
							<line x1={-w / 2 + 6} y1="0" x2={w / 2 - 6} y2="0" stroke="#64748b" stroke-width="1.5" stroke-dasharray="10 4" opacity="0.5" />
						{/if}
					{:else if o.kind !== 'label'}
						<rect
							x={-w / 2 + 1}
							y={-h / 2 + 1}
							width={w - 2}
							height={h - 2}
							rx={o.kind === 'window' ? 2 : 6}
							fill={o.kind === 'kitchen' ? 'url(#fp-hatch)' : st.fill}
							stroke={st.stroke}
							stroke-width="1.5"
						/>
						{#if o.kind === 'window'}
							<line x1={-w / 2 + 3} x2={w / 2 - 3} y1="0" y2="0" stroke={st.stroke} stroke-width="1" />
						{/if}
					{/if}
				</g>
				{#if sel}
					<rect x={fp.x * CELL - 3} y={fp.y * CELL - 3} width={fp.w * CELL + 6} height={fp.h * CELL + 6} rx="7" fill="none" stroke="#00B860" stroke-width="2.5" stroke-dasharray="6 4" pointer-events="none" />
					{#if mode === 'edit' && selected.length === 1}
						<!-- Interactive resize handles on Right and Bottom edges -->
						<circle
							cx={(fp.x + fp.w) * CELL + 2}
							cy={cy}
							r="7"
							fill="#00EB79"
							stroke="#04110D"
							stroke-width="2"
							class="cursor-ew-resize"
							style="touch-action:none"
							onpointerdown={(e) => onResizeDown(e, 'object', o, 'w')}
							role="presentation"
						/>
						<circle
							cx={cx}
							cy={(fp.y + fp.h) * CELL + 2}
							r="7"
							fill="#00EB79"
							stroke="#04110D"
							stroke-width="2"
							class="cursor-ns-resize"
							style="touch-action:none"
							onpointerdown={(e) => onResizeDown(e, 'object', o, 'h')}
							role="presentation"
						/>
						<circle
							cx={(fp.x + fp.w) * CELL + 2}
							cy={(fp.y + fp.h) * CELL + 2}
							r="6"
							fill="#ffffff"
							stroke="#00B860"
							stroke-width="2"
							class="cursor-nwse-resize"
							style="touch-action:none"
							onpointerdown={(e) => onResizeDown(e, 'object', o, 'wh')}
							role="presentation"
						/>
					{/if}
				{/if}
				{#if objLabel(o) && o.kind !== 'pillar' && o.kind !== 'plant' && (fp.w >= 2 || o.kind === 'label')}
					<text
						x={cx}
						y={cy + 4}
						text-anchor="middle"
						font-size={o.kind === 'label' ? 15 : 11}
						font-weight="700"
						fill={o.kind === 'kitchen' ? '#9f1239' : o.kind === 'wall' && wStyle !== 'solid' ? '#0f172a' : st.text}
						pointer-events="none">{objLabel(o)}</text
					>
				{/if}
			</g>
		{/each}

		<!-- live wall drawing preview -->
		{#if wallPreview}
			<rect
				x={wallPreview.x * CELL + 2}
				y={wallPreview.y * CELL + 2}
				width={wallPreview.w * CELL - 4}
				height={wallPreview.h * CELL - 4}
				rx={wallDrawStyle === 'round' ? Math.min(wallPreview.w, wallPreview.h) * CELL / 2 : 5}
				fill="#00EB79"
				fill-opacity="0.22"
				stroke="#00B860"
				stroke-width="2.5"
				stroke-dasharray="6 4"
				pointer-events="none"
			/>
		{/if}

		<!-- group-merge connecting lines + glow -->
		{#if groupMerge}
			<g class="pointer-events-none" filter="url(#fp-merge-glow)">
				<!-- pulsing glow ellipse around centroid -->
				<ellipse
					cx={groupMerge.centroidX}
					cy={groupMerge.centroidY}
					rx={Math.max(...groupMerge.points.map((p) => Math.abs(p.cx - groupMerge.centroidX))) + 30}
					ry={Math.max(...groupMerge.points.map((p) => Math.abs(p.cy - groupMerge.centroidY))) + 30}
					fill="none"
					stroke="#00EB79"
					stroke-width="2.5"
					opacity="0.35"
					class="fp-merge-pulse"
				/>
			</g>
			<!-- dashed connecting lines between every pair of selected tables -->
			{#each groupMerge.points as pa, i}
				{#each groupMerge.points.slice(i + 1) as pb}
					<line
						x1={pa.cx}
						y1={pa.cy}
						x2={pb.cx}
						y2={pb.cy}
						stroke="#00EB79"
						stroke-width="2"
						stroke-dasharray="8 6"
						stroke-linecap="round"
						opacity="0.6"
						class="fp-merge-dash pointer-events-none"
					/>
				{/each}
			{/each}
		{/if}

		<!-- tables -->
		{#each area.tables as t (t.id)}
			{@const p = pos('table', t)}
			{@const fp = footprint({ ...t, ...p })}
			{@const cx = (fp.x + fp.w / 2) * CELL}
			{@const cy = (fp.y + fp.h / 2) * CELL}
			{@const w = t.w * CELL}
			{@const h = t.h * CELL}
			{@const c = tableColors(t)}
			{@const sel = selectedIds.has(t.id)}
			{@const clickable = mode === 'live' || (mode === 'pick' && (!availableSet || availableSet.has(t.id)))}
			{@const mergeTx = groupMerge && sel ? (groupMerge.centroidX - cx) * MERGE_PULL : 0}
			{@const mergeTy = groupMerge && sel ? (groupMerge.centroidY - cy) * MERGE_PULL : 0}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<g
				class="{mode === 'edit' ? 'cursor-grab active:cursor-grabbing' : clickable ? 'cursor-pointer' : 'cursor-not-allowed'} outline-none fp-merge-table"
				opacity={c.opacity}
				style="{mode === 'edit' ? 'touch-action:none;' : ''} transform: translate({mergeTx}px, {mergeTy}px); transition: transform 500ms cubic-bezier(0.16, 1, 0.3, 1);"
				role={clickable ? 'button' : 'presentation'}
				tabindex={clickable ? 0 : undefined}
				aria-label="{t.code}, {t.max_capacity} {i18n.t('ui_seats')}"
				onpointerdown={(e) => onItemDown(e, 'table', t)}
				onclick={() => activate(t)}
				onkeydown={(e) => keyActivate(e, t)}
				ondragover={(e) => {
					if (mode === 'live' && ondropreservation) {
						e.preventDefault();
						dropTarget = t.id;
					}
				}}
				ondragleave={() => {
					if (dropTarget === t.id) dropTarget = null;
				}}
				ondrop={(e) => {
					e.preventDefault();
					const rid = e.dataTransfer?.getData('text/reservation-id');
					dropTarget = null;
					if (rid) ondropreservation?.(t.id, rid);
				}}
			>
				<title>{t.code} · {seatsLabel(t)} {i18n.t('ui_guests_3')}{t.features.length ? ' · ' + t.features.join(', ') : ''}</title>
				{#if highlightSet?.has(t.id)}
					<rect x={fp.x * CELL - 5} y={fp.y * CELL - 5} width={fp.w * CELL + 10} height={fp.h * CELL + 10} rx="12" fill="none" stroke="#6366f1" stroke-width="3" stroke-dasharray="7 5" />
				{/if}
				{#if dropTarget === t.id}
					<rect x={fp.x * CELL - 6} y={fp.y * CELL - 6} width={fp.w * CELL + 12} height={fp.h * CELL + 12} rx="14" fill="#00EB79" opacity="0.18" />
				{/if}
				<g transform="translate({cx} {cy}) rotate({t.rotation})">
					{#each chairs(t, w, h) as ch}
						<circle cx={ch.cx} cy={ch.cy} r="5.5" fill={c.fill} stroke={c.stroke} stroke-width="1.5" />
					{/each}
					{#if t.shape === 'round'}
						<ellipse rx={w / 2 - 13} ry={h / 2 - 13} fill={c.fill} stroke={c.stroke} stroke-width={sel ? 3 : 2} stroke-dasharray={c.dash} />
					{:else if t.shape === 'bar'}
						<circle r={Math.min(w, h) / 2 - 6} fill={c.fill} stroke={c.stroke} stroke-width={sel ? 3 : 2} stroke-dasharray={c.dash} />
						<circle r={Math.min(w, h) / 2 - 12} fill="none" stroke={c.stroke} stroke-width="1" opacity="0.5" />
					{:else if t.shape === 'booth'}
						<path
							d="M {-w / 2 + 3} {h / 2 - 3} V {-h / 2 + 3} H {w / 2 - 3} V {h / 2 - 3} H {w / 2 - 12} V {-h / 2 + 12} H {-w / 2 + 12} V {h / 2 - 3} Z"
							fill="#cbd5e1"
							stroke={c.stroke}
							stroke-width="1.5"
							opacity="0.9"
						/>
						<rect x={-w / 2 + 16} y={-h / 2 + 16} width={w - 32} height={h - 20} rx="6" fill={c.fill} stroke={c.stroke} stroke-width={sel ? 3 : 2} stroke-dasharray={c.dash} />
					{:else}
						<rect x={-w / 2 + 13} y={-h / 2 + 13} width={w - 26} height={h - 26} rx="7" fill={c.fill} stroke={c.stroke} stroke-width={sel ? 3 : 2} stroke-dasharray={c.dash} />
					{/if}
				</g>
				{#if t.shape === 'bar'}
					<text x={cx} y={cy + 4} text-anchor="middle" font-size="9" font-weight="800" fill={c.text} pointer-events="none">{t.code}</text>
				{:else}
					<text x={cx} y={cy - 1} text-anchor="middle" font-size={fp.w >= 3 ? 14 : 12} font-weight="800" fill={c.text} pointer-events="none">{t.code}</text>
					<text x={cx} y={cy + 13} text-anchor="middle" font-size="10" font-weight="600" fill={c.text} opacity="0.85" pointer-events="none">
						{mode === 'live' ? liveLine(t) : seatsLabel(t)}
					</text>
				{/if}
			</g>
		{/each}
	</svg>
</div>

<style>
	/* Animated marching-ants dashed line between merged tables */
	:global(.fp-merge-dash) {
		animation: fp-dash-march 1.2s linear infinite;
	}
	@keyframes fp-dash-march {
		to {
			stroke-dashoffset: -28;
		}
	}
	/* Pulsing glow ring around the merged group */
	:global(.fp-merge-pulse) {
		animation: fp-pulse-ring 2s ease-in-out infinite;
	}
	@keyframes fp-pulse-ring {
		0%, 100% {
			opacity: 0.2;
			stroke-width: 2;
		}
		50% {
			opacity: 0.5;
			stroke-width: 4;
		}
	}
</style>
