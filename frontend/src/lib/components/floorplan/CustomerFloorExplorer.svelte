<!--
  Responsive, interactive restaurant floor map viewer for customers.
  Works smoothly on 360px phones (fit-to-screen + touch zoom/pan) and large desktops,
  showing architectural walls, partitions, landmarks, live free tables, and a rich
  selection detail card.
-->
<script lang="ts">
	import FloorPlan from './FloorPlan.svelte';
	import { featureLabel, type FloorArea, type FloorTable, type Selection } from './types';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		ZoomIn,
		ZoomOut,
		Maximize2,
		X,
		CheckCircle2,
		Users,
		Armchair,
		Compass,
		Sparkles,
		ExternalLink
	} from 'lucide-svelte';

	let {
		areas = [],
		freeIds = [],
		selectedTableId = null,
		isBn = false,
		restaurantName = '',
		subtitle = '',
		standaloneHref = '',
		showClose = false,
		onselect,
		onconfirm,
		onclose
	}: {
		areas: FloorArea[];
		freeIds: string[];
		selectedTableId?: string | null;
		isBn?: boolean;
		restaurantName?: string;
		subtitle?: string;
		standaloneHref?: string;
		showClose?: boolean;
		onselect?: (tableId: string | null) => void;
		onconfirm?: (tableId: string | null) => void;
		onclose?: () => void;
	} = $props();

	let areaIdx = $state(0);
	let zoom = $state(1);

	const freeSet = $derived(new Set(freeIds));

	// Automatically focus the area containing the selected table or first available table
	$effect(() => {
		if (areas.length === 0) return;
		if (selectedTableId) {
			const idx = areas.findIndex((a) => a.tables.some((t) => t.id === selectedTableId));
			if (idx >= 0) {
				areaIdx = idx;
				return;
			}
		}
		if (areaIdx >= areas.length) areaIdx = 0;
	});

	const currentArea = $derived(areas[areaIdx]);
	const selectedTable = $derived<FloorTable | null>(
		selectedTableId ? areas.flatMap((a) => a.tables).find((t) => t.id === selectedTableId) ?? null : null
	);

	function areaFreeCount(a: FloorArea): number {
		return a.tables.filter((t) => freeSet.has(t.id)).length;
	}

	function shapeLabel(shape: FloorTable['shape']): string {
		const map: Record<FloorTable['shape'], { en: string; bn: string }> = {
			round: { en: 'Round Table', bn: 'গোল টেবিল' },
			square: { en: 'Square Table', bn: 'চারকোনা টেবিল' },
			rect: { en: 'Long Table', bn: 'লম্বা টেবিল' },
			booth: { en: 'Cozy Booth', bn: 'সোফা বুথ' },
			bar: { en: 'Bar Counter', bn: 'বার কাউন্টার' }
		};
		const item = map[shape] || map.square;
		return isBn ? item.bn : item.en;
	}

	function bnNum(v: number | string): string {
		return isBn ? String(v).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(v);
	}
</script>

<div class="flex flex-col h-full bg-white dark:bg-slate-950 text-slate-900 dark:text-slate-100 rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60">
		<div class="min-w-0">
			<div class="flex items-center gap-2">
				<Compass class="w-4 h-4 text-[#00B860] shrink-0" />
				<h2 class="font-extrabold text-sm sm:text-base truncate">
					{restaurantName || (isBn ? 'রেস্টুরেন্ট ফ্লোর ম্যাপ' : 'Restaurant Floor Map')}
				</h2>
			</div>
			{#if subtitle}
				<p class="text-[11px] sm:text-xs text-slate-500 truncate mt-0.5">{subtitle}</p>
			{/if}
		</div>
		<div class="flex items-center gap-1.5">
			{#if standaloneHref}
				<a
					href={standaloneHref}
					class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:border-[#00B860] transition-colors"
				>
					<ExternalLink class="w-3.5 h-3.5" />
					<span class="hidden sm:inline">{isBn ? 'আলাদা পেজে দেখুন' : 'Full Page'}</span>
				</a>
			{/if}
			{#if showClose && onclose}
				<button
					type="button"
					onclick={onclose}
					class="rounded-xl p-1.5 text-slate-500 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
					aria-label={isBn ? 'বন্ধ করুন' : 'Close'}
				>
					<X class="w-5 h-5" />
				</button>
			{/if}
		</div>
	</div>

	<!-- Area Tabs + Legend -->
	<div class="px-3 sm:px-4 py-2.5 border-b border-slate-100 dark:border-slate-800 space-y-2 bg-white dark:bg-slate-950">
		{#if areas.length > 0}
			<div class="flex items-center gap-1.5 overflow-x-auto pb-0.5">
				{#each areas as a, i (a.id)}
					{@const freeCount = areaFreeCount(a)}
					<button
						type="button"
						onclick={() => {
							areaIdx = i;
							zoom = 1;
						}}
						class="shrink-0 inline-flex items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold border transition-all cursor-pointer {areaIdx === i
							? 'bg-[#04110D] text-white border-[#04110D] dark:bg-[#00EB79] dark:text-[#04110D] dark:border-[#00EB79]'
							: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-[#00B860]'}"
					>
						<span>{isBn && a.name_bn ? a.name_bn : a.name}</span>
						<span class="rounded-full px-1.5 py-0.5 text-[10px] font-extrabold {areaIdx === i
							? 'bg-white/20 dark:bg-black/20'
							: freeCount > 0 ? 'bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300' : 'bg-slate-100 dark:bg-slate-800 text-slate-400'}">
							{bnNum(freeCount)} {isBn ? 'খালি' : 'free'}
						</span>
					</button>
				{/each}
			</div>
		{/if}

		<!-- Legend -->
		<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] font-semibold text-slate-600 dark:text-slate-400">
			<span class="inline-flex items-center gap-1.5">
				<span class="w-3 h-3 rounded-sm bg-[#ecfdf5] border-2 border-[#10b981]"></span>
				{isBn ? 'খালি (বাছাইযোগ্য)' : 'Available'}
			</span>
			<span class="inline-flex items-center gap-1.5">
				<span class="w-3 h-3 rounded-sm bg-[#00EB79] border-2 border-[#047857]"></span>
				{isBn ? 'নির্বাচিত' : 'Selected'}
			</span>
			<span class="inline-flex items-center gap-1.5">
				<span class="w-3 h-3 rounded-sm bg-slate-100 border border-slate-300 opacity-60"></span>
				{isBn ? 'বুকড / অনুপলব্ধ' : 'Booked / Unavailable'}
			</span>
			<span class="inline-flex items-center gap-1.5">
				<span class="w-3 h-1.5 rounded-xs bg-slate-700"></span>
				{isBn ? 'দেয়াল ও পার্টিশন' : 'Walls & Partitions'}
			</span>
		</div>
	</div>

	<!-- Interactive Floor Canvas -->
	<div class="relative flex-1 min-h-[280px] sm:min-h-[380px] bg-slate-50 dark:bg-slate-900/40 p-2 sm:p-4 overflow-hidden flex flex-col justify-center">
		{#if currentArea}
			<FloorPlan
				area={currentArea}
				mode="pick"
				{isBn}
				{zoom}
				fitWidth={true}
				available={freeIds}
				selected={selectedTableId ? [{ kind: 'table', id: selectedTableId } as Selection] : []}
				ontableclick={(t) => onselect?.(selectedTableId === t.id ? null : t.id)}
				maxHeight="100%"
			/>

			<!-- Floating Zoom Controls -->
			<div class="absolute bottom-4 right-4 z-10 flex items-center gap-1 rounded-2xl bg-white/95 dark:bg-slate-900/95 backdrop-blur border border-slate-200 dark:border-slate-700 shadow-lg p-1">
				<button
					type="button"
					onclick={() => (zoom = Math.max(1, +(zoom - 0.25).toFixed(2)))}
					disabled={zoom <= 1}
					class="p-1.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 disabled:opacity-35 cursor-pointer"
					aria-label={isBn ? 'ছোট করুন' : 'Zoom out'}
				>
					<ZoomOut class="w-4 h-4" />
				</button>
				<span class="text-[11px] font-extrabold tabular-nums w-10 text-center">{Math.round(zoom * 100)}%</span>
				<button
					type="button"
					onclick={() => (zoom = Math.min(2.5, +(zoom + 0.25).toFixed(2)))}
					disabled={zoom >= 2.5}
					class="p-1.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 disabled:opacity-35 cursor-pointer"
					aria-label={isBn ? 'বড় করুন' : 'Zoom in'}
				>
					<ZoomIn class="w-4 h-4" />
				</button>
				{#if zoom > 1}
					<button
						type="button"
						onclick={() => (zoom = 1)}
						class="px-2 py-1 rounded-xl text-[10px] font-bold bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 cursor-pointer"
					>
						{isBn ? 'ফিট' : 'Fit'}
					</button>
				{/if}
			</div>
		{:else}
			<div class="text-center py-12 text-sm text-slate-500">
				{isBn ? 'ফ্লোর প্ল্যান পাওয়া যায়নি' : 'No floor plan available'}
			</div>
		{/if}
	</div>

	<!-- Bottom Interactive Selection Sheet -->
	<div class="border-t border-slate-100 dark:border-slate-800 bg-white dark:bg-slate-950 p-3 sm:p-4">
		{#if selectedTable}
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div class="flex items-start gap-3">
					<div class="w-11 h-11 rounded-2xl bg-[#00EB79]/20 border border-[#00EB79] flex items-center justify-center shrink-0">
						<Armchair class="w-5 h-5 text-[#047857] dark:text-[#00EB79]" />
					</div>
					<div>
						<div class="flex flex-wrap items-center gap-2">
							<span class="font-black text-base text-slate-900 dark:text-white">
								{isBn ? `টেবিল ${selectedTable.code}` : `Table ${selectedTable.code}`}
							</span>
							<span class="inline-flex items-center gap-1 rounded-full bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[11px] font-bold text-slate-700 dark:text-slate-300">
								<Users class="w-3 h-3" />
								{selectedTable.min_capacity === selectedTable.max_capacity
									? `${bnNum(selectedTable.max_capacity)} ${isBn ? 'জন' : 'guests'}`
									: `${bnNum(selectedTable.min_capacity)}–${bnNum(selectedTable.max_capacity)} ${isBn ? 'জন' : 'guests'}`}
							</span>
							<span class="text-xs font-semibold text-slate-500">{shapeLabel(selectedTable.shape)}</span>
						</div>
						{#if selectedTable.features?.length}
							<div class="flex flex-wrap gap-1 mt-1.5">
								{#each selectedTable.features as f (f)}
									<span class="inline-flex items-center gap-1 rounded-full bg-indigo-50 dark:bg-indigo-950/50 text-indigo-700 dark:text-indigo-300 px-2 py-0.5 text-[10px] font-bold">
										<Sparkles class="w-2.5 h-2.5" />{featureLabel(f, isBn)}
									</span>
								{/each}
							</div>
						{/if}
					</div>
				</div>
				<div class="flex items-center gap-2">
					<Button
						type="button"
						variant="outline"
						onclick={() => onselect?.(null)}
						class="rounded-xl text-xs font-bold cursor-pointer"
					>
						{isBn ? 'বাতিল' : 'Clear'}
					</Button>
					<Button
						type="button"
						onclick={() => onconfirm?.(selectedTable.id)}
						class="flex-1 sm:flex-none rounded-xl bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-extrabold text-xs sm:text-sm gap-1.5 cursor-pointer px-5"
					>
						<CheckCircle2 class="w-4 h-4" />
						{isBn ? `টেবিল ${selectedTable.code} নিশ্চিত করুন` : `Confirm Table ${selectedTable.code}`}
					</Button>
				</div>
			</div>
		{:else}
			<div class="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
				<span class="flex items-center gap-1.5 font-medium">
					<Maximize2 class="w-4 h-4 text-[#00B860] shrink-0" />
					{isBn
						? 'ম্যাপের যেকোনো সবুজ টেবিলে ট্যাপ করে বিস্তারিত দেখুন ও নির্বাচন করুন। দরকার হলে জুম করুন।'
						: 'Tap any green table on the map to inspect its spot and select it. Pinch or use + to zoom.'}
				</span>
				{#if onconfirm}
					<Button type="button" variant="outline" size="sm" onclick={() => onconfirm?.(null)} class="rounded-xl text-xs font-bold cursor-pointer">
						{isBn ? 'রেস্টুরেন্ট ঠিক করুক' : 'Let restaurant pick best table'}
					</Button>
				{/if}
			</div>
		{/if}
	</div>
</div>
