<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import type { DrawTool } from '../_lib/types';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import {
		Hand,
		Circle,
		Square,
		Pentagon,
		PenTool,
		Move,
		Move3d,
		Undo2,
		Redo2,
		Trash2,
		Save,
		Loader2
	} from 'lucide-svelte';

	let { store }: { store: ZoneStudioStore } = $props();
	let isBn = $derived(i18n.locale === 'bn');

	const tools: {
		id: DrawTool;
		labelEn: string;
		labelBn: string;
		hintEn: string;
		hintBn: string;
		icon: typeof Hand;
	}[] = [
		{ id: 'select', labelEn: 'Pan', labelBn: '', hintEn: 'Pan map or click a zone', hintBn: '', icon: Hand },
		{ id: 'circle', labelEn: 'Circle', labelBn: '', hintEn: 'Drag to draw a circle zone', hintBn: '', icon: Circle },
		{ id: 'rectangle', labelEn: 'Box', labelBn: '', hintEn: 'Drag to draw a rectangle', hintBn: '', icon: Square },
		{ id: 'polygon', labelEn: 'Polygon', labelBn: '', hintEn: 'Click points around an area', hintBn: '', icon: Pentagon },
		{ id: 'freehand', labelEn: 'Freehand', labelBn: '', hintEn: 'Hold & draw freely with mouse or finger', hintBn: '', icon: PenTool },
		{ id: 'edit', labelEn: 'Reshape', labelBn: '', hintEn: 'Drag vertices to reshape boundary', hintBn: '', icon: Move },
		{ id: 'move', labelEn: 'Move', labelBn: '', hintEn: 'Drag entire zone to a new location', hintBn: '', icon: Move3d }
	];

	function selectTool(tool: DrawTool) {
		if (tool !== 'select') {
			store.inspectAddressMode = false;
		}
		if (tool !== 'select' && !store.selectedZoneId && !store.isCreating) {
			store.startNewZone(tool);
			return;
		}
		if ((tool === 'edit' || tool === 'move') && (!store.draftShape || store.draftShape.points.length < 3)) {
			return;
		}
		store.activeTool = tool;
	}
</script>

<div
	class="pointer-events-auto flex max-w-full flex-nowrap items-center gap-0.5 overflow-x-auto no-scrollbar rounded-xl border border-slate-200/90 bg-white/95 p-1 shadow-md backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/95"
>
	{#each tools as tool}
		{@const Icon = tool.icon}
		{@const disabled = (tool.id === 'edit' || tool.id === 'move') && (!store.draftShape || store.draftShape.points.length < 3)}
		{@const active = store.activeTool === tool.id}
		<button
			type="button"
			{disabled}
			title={isBn ? tool.hintBn : tool.hintEn}
			onclick={() => selectTool(tool.id)}
			class="flex shrink-0 items-center gap-1 rounded-lg px-2 py-1 text-[11px] font-semibold transition-all {active
				? 'bg-emerald-600 text-white shadow-xs'
				: disabled
					? 'cursor-not-allowed text-slate-300 dark:text-slate-600'
					: 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'}"
		>
			<Icon class="h-3.5 w-3.5 shrink-0" />
			<span class="hidden md:inline">{isBn ? tool.labelBn : tool.labelEn}</span>
		</button>
	{/each}

	<div class="mx-1 h-5 w-px bg-slate-200 dark:bg-slate-700"></div>

	<button
		type="button"
		disabled={!store.canUndo}
		onclick={() => store.undo()}
		title={t('ui_undo')}
		class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-600 transition hover:bg-slate-100 disabled:cursor-not-allowed disabled:opacity-35 dark:text-slate-300 dark:hover:bg-slate-800"
	>
		<Undo2 class="h-3.5 w-3.5" />
	</button>
	<button
		type="button"
		disabled={!store.canRedo}
		onclick={() => store.redo()}
		title={t('ui_redo')}
		class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-600 transition hover:bg-slate-100 disabled:cursor-not-allowed disabled:opacity-35 dark:text-slate-300 dark:hover:bg-slate-800"
	>
		<Redo2 class="h-3.5 w-3.5" />
	</button>
	<button
		type="button"
		disabled={!store.draftShape}
		onclick={() => store.clearDraft()}
		title={t('ui_clear_drawn_shape')}
		class="flex h-7 w-7 items-center justify-center rounded-lg text-rose-600 transition hover:bg-rose-50 disabled:cursor-not-allowed disabled:opacity-35 dark:text-rose-400 dark:hover:bg-rose-950/50"
	>
		<Trash2 class="h-3.5 w-3.5" />
	</button>

	{#if store.draftDirty && (store.selectedZoneId || store.isCreating)}
		<div class="mx-1 h-5 w-px bg-slate-200 dark:bg-slate-700"></div>
		<button
			type="button"
			disabled={store.saving}
			onclick={() => store.saveZone(isBn)}
			class="flex items-center gap-1.5 rounded-xl bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white shadow-xs transition hover:bg-slate-800 disabled:opacity-60 dark:bg-emerald-500 dark:text-slate-950 dark:hover:bg-emerald-400"
		>
			{#if store.saving}
				<Loader2 class="h-3.5 w-3.5 animate-spin" />
			{:else}
				<Save class="h-3.5 w-3.5" />
			{/if}
			<span>{t('minv_threshold_save')}</span>
		</button>
	{/if}
</div>
