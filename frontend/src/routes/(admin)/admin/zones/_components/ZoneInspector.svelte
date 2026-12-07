<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import { ZONE_TYPES, type InspectorTab, type ReturnPoint } from '../_lib/types';
	import {
		X,
		Save,
		Trash2,
		Circle,
		Square,
		Pentagon,
		PenTool,
		Sparkles,
		Plus,
		MapPin,
		Bike,
		Users,
		CheckCircle2,
		Ban,
		Loader2,
		RotateCcw,
		SlidersHorizontal
	} from 'lucide-svelte';

	let {
		store,
		onRequestDelete
	}: {
		store: ZoneStudioStore;
		onRequestDelete: () => void;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');

	// Postcode quick-add form
	let newPostcode = $state('');
	let newLabel = $state('');
	let newRuleType = $state<'exclude' | 'include'>('exclude');
	let newReason = $state('');
	let savingRule = $state(false);

	// BD Road Names auto-grab & manual list
	interface ZoneRoadItem {
		id: string;
		road_name: string;
		road_name_bn?: string;
		highway_type?: string;
		source?: string;
	}
	let zoneRoads = $state<ZoneRoadItem[]>([]);
	let grabbingRoads = $state(false);
	let newRoadName = $state('');
	let lastRoadZoneId = '';

	async function loadZoneRoads(zoneId: string) {
		if (!zoneId) {
			zoneRoads = [];
			return;
		}
		try {
			const res = await api.get<ZoneRoadItem[]>(`/admin/zone-roads/${zoneId}`);
			if (res.success && Array.isArray(res.data)) zoneRoads = res.data;
		} catch {
			// Non-blocking
		}
	}

	$effect(() => {
		const zid = store.selectedZone?.id || '';
		if (zid && zid !== lastRoadZoneId && store.inspectorTab === 'postcodes') {
			lastRoadZoneId = zid;
			loadZoneRoads(zid);
		}
	});

	async function handleGrabRoads() {
		const zid = store.selectedZone?.id;
		if (!zid) return;
		grabbingRoads = true;
		try {
			const res = await api.post<{ inserted?: number; total?: number; roads?: ZoneRoadItem[] }>(
				`/admin/zone-roads/${zid}/grab`,
				{}
			);
			if (res.success && res.data) {
				if (Array.isArray(res.data.roads)) zoneRoads = res.data.roads;
				toast.success(
					isBn
						? `${res.data.inserted || 0}টি নতুন রাস্তার নাম গ্র্যাব হয়েছে (মোট ${res.data.total || zoneRoads.length})`
						: `Grabbed ${res.data.inserted || 0} new roads (${res.data.total || zoneRoads.length} total)`
				);
			} else {
				toast.error(res.error || 'Failed to grab road names');
			}
		} finally {
			grabbingRoads = false;
		}
	}

	async function handleAddRoad() {
		const zid = store.selectedZone?.id;
		if (!zid || !newRoadName.trim()) return;
		const res = await api.post(`/admin/zone-roads/${zid}`, { road_name: newRoadName.trim() });
		if (res.success) {
			newRoadName = '';
			await loadZoneRoads(zid);
			toast.success(isBn ? 'রাস্তার নাম যোগ হয়েছে' : 'Road name added');
		}
	}

	async function handleDeleteRoad(roadId: string) {
		const zid = store.selectedZone?.id;
		if (!zid) return;
		const res = await api.delete(`/admin/zone-roads/${zid}/${roadId}`);
		if (res.success) {
			zoneRoads = zoneRoads.filter((r) => r.id !== roadId);
		}
	}

	// 360 Return Point generator
	let genCount = $state(4);
	let genRatio = $state(0.55);

	// Driver assignment inline drawer inside Hubs tab
	let assigningPoint = $state<ReturnPoint | null>(null);
	let selectedDriverIds = $state<string[]>([]);
	let savingDrivers = $state(false);

	async function handleAddRule() {
		if (!newPostcode.trim()) return;
		savingRule = true;
		try {
			await store.upsertPostcodeRule(
				{
					postcode: newPostcode.trim(),
					address_label: newLabel.trim(),
					rule_type: newRuleType,
					reason: newReason.trim()
				},
				isBn
			);
			newPostcode = '';
			newLabel = '';
			newReason = '';
		} finally {
			savingRule = false;
		}
	}

	function openAssign(rp: ReturnPoint) {
		assigningPoint = rp;
		selectedDriverIds = (rp.assigned_drivers || []).map((d) => d.driver_id);
	}

	function toggleDriver(id: string) {
		if (selectedDriverIds.includes(id)) {
			selectedDriverIds = selectedDriverIds.filter((x) => x !== id);
		} else {
			selectedDriverIds = [...selectedDriverIds, id];
		}
	}

	async function saveDrivers() {
		if (!assigningPoint) return;
		savingDrivers = true;
		try {
			await store.assignDriversToPoint(assigningPoint.id, selectedDriverIds, isBn);
			assigningPoint = null;
		} finally {
			savingDrivers = false;
		}
	}
</script>

<div class="flex h-full flex-col border-l border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
	<!-- Compact Inspector Header -->
	<div class="flex items-center justify-between gap-2 border-b border-slate-100 px-3.5 py-2.5 dark:border-slate-800">
		<div class="min-w-0">
			<h2 class="truncate text-sm font-bold text-slate-900 dark:text-white">
				{#if store.isCreating}
					{isBn ? 'নতুন জোন তৈরি' : 'New Zone'}
				{:else}
					{store.selectedZone?.name || (isBn ? 'জোন সেটিংস' : 'Zone Details')}
				{/if}
			</h2>
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{#if store.draftShape && store.draftShape.points.length >= 3}
					{store.draftAreaKm2.toFixed(2)} km² • {store.draftShape.points.length} {isBn ? 'পয়েন্ট' : 'vertices'}
				{:else}
					{isBn ? 'উপরের টুল দিয়ে ম্যাপে জোন আঁকুন' : 'Use top toolbar to draw on map'}
				{/if}
			</p>
		</div>
		<button
			type="button"
			onclick={() => store.closeInspector()}
			class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200"
			aria-label="Close inspector"
		>
			<X class="h-4 w-4" />
		</button>
	</div>

	<!-- Compact Tabs (only show Ops tabs for existing zones) -->
	{#if !store.isCreating && store.selectedZoneId}
		<div class="grid grid-cols-4 gap-0.5 border-b border-slate-100 bg-slate-50/70 p-1 dark:border-slate-800 dark:bg-slate-950/40">
			{#each [
				{ id: 'details', en: 'Details', bn: 'তথ্য', icon: SlidersHorizontal },
				{ id: 'postcodes', en: 'Codes', bn: 'পোস্টকোড', icon: MapPin },
				{ id: 'return_points', en: 'Hubs', bn: 'হাব', icon: RotateCcw },
				{ id: 'drivers', en: 'Riders', bn: 'রাইডার', icon: Bike }
			] as tab}
				{@const Icon = tab.icon}
				<button
					type="button"
					onclick={() => (store.inspectorTab = tab.id as InspectorTab)}
					class="flex flex-col items-center justify-center gap-0.5 rounded-lg py-1.5 text-[10px] font-semibold transition {store.inspectorTab === tab.id
						? 'bg-white text-emerald-700 shadow-xs dark:bg-slate-800 dark:text-emerald-400'
						: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}"
				>
					<Icon class="h-3.5 w-3.5" />
					<span>{isBn ? tab.bn : tab.en}</span>
				</button>
			{/each}
		</div>
	{/if}

	<!-- Scrollable Inspector Body -->
	<div class="flex-1 space-y-3.5 overflow-y-auto p-3.5">
		{#if store.inspectorTab === 'details' || store.isCreating}
			<!-- Quick Visual Draw Launchers -->
			<div class="rounded-xl border border-slate-200/80 bg-slate-50/70 p-2.5 dark:border-slate-800 dark:bg-slate-800/40">
				<p class="mb-2 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
					{isBn ? 'ম্যাপে জোন আঁকার পদ্ধতি বাছুন:' : 'Draw boundary on map:'}
				</p>
				<div class="grid grid-cols-4 gap-1.5">
					{#each [
						{ id: 'circle', en: 'Circle', bn: 'গোল', icon: Circle },
						{ id: 'rectangle', en: 'Box', bn: 'চারকোনা', icon: Square },
						{ id: 'polygon', en: 'Polygon', bn: 'পলিগন', icon: Pentagon },
						{ id: 'freehand', en: 'Sketch', bn: 'হাতে আঁকা', icon: PenTool }
					] as dt}
						{@const Icon = dt.icon}
						<button
							type="button"
							onclick={() => (store.activeTool = dt.id as any)}
							class="flex flex-col items-center gap-1 rounded-lg border py-2 text-[10px] font-semibold transition {store.activeTool === dt.id
								? 'border-emerald-500 bg-emerald-600 text-white'
								: 'border-slate-200 bg-white text-slate-700 hover:border-emerald-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200'}"
						>
							<Icon class="h-3.5 w-3.5" />
							<span>{isBn ? dt.bn : dt.en}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="space-y-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="z-name">
						{isBn ? 'জোনের নাম *' : 'Zone Name *'}
					</label>
					<input
						id="z-name"
						bind:value={store.formName}
						placeholder={isBn ? 'যেমন: ধানমন্ডি সেন্ট্রাল' : 'e.g. Dhanmondi Central'}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 focus:border-emerald-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800/70 dark:text-white"
					/>
				</div>

				<div class="grid grid-cols-2 gap-2.5">
					<div>
						<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">
							{isBn ? 'শহর' : 'City'}
						</span>
						<Select.Root type="single" bind:value={store.formCityId}>
							<Select.Trigger class="h-9 w-full rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
								{store.cities.find((c) => c.id === store.formCityId)?.name ?? (isBn ? 'শহর বাছুন' : 'Select city')}
							</Select.Trigger>
							<Select.Content>
								{#each store.cities as c}
									<Select.Item value={c.id} label={c.name}>{c.name}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>

					<div>
						<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">
							{isBn ? 'জোনের ধরন' : 'Zone Type'}
						</span>
						<Select.Root type="single" bind:value={store.formType}>
							<Select.Trigger class="h-9 w-full rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
								{isBn
									? ZONE_TYPES.find((t) => t.value === store.formType)?.bn ?? store.formType
									: ZONE_TYPES.find((t) => t.value === store.formType)?.en ?? store.formType}
							</Select.Trigger>
							<Select.Content>
								{#each ZONE_TYPES as zt}
									<Select.Item value={zt.value} label={isBn ? zt.bn : zt.en}>
										{isBn ? zt.bn : zt.en}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				</div>

				<div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/70 px-3 py-2.5 dark:border-slate-800 dark:bg-slate-800/40">
					<div>
						<p class="text-xs font-semibold text-slate-900 dark:text-white">
							{isBn ? 'সক্রিয় জোন' : 'Active Status'}
						</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isBn ? 'কাস্টমার ডেলিভারির জন্য চালু' : 'Accepting customer deliveries'}
						</p>
					</div>
					<Switch bind:checked={store.formActive} />
				</div>
			</div>
		{:else if store.inspectorTab === 'postcodes'}
			<div class="space-y-3">
				<Button
					size="sm"
					variant="outline"
					class="w-full text-xs"
					disabled={store.grabbingPostcodes}
					onclick={() => store.grabPostcodes(isBn)}
				>
					{#if store.grabbingPostcodes}
						<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
					{:else}
						<Sparkles class="mr-1.5 h-3.5 w-3.5 text-emerald-500" />
					{/if}
					{isBn ? 'বাউন্ডারি থেকে অটো পোস্টকোড নিন' : 'Auto-Grab Postcodes Inside Zone'}
				</Button>

				<div class="space-y-2 rounded-xl border border-slate-200/80 bg-slate-50/60 p-2.5 dark:border-slate-800 dark:bg-slate-800/40">
					<div class="grid grid-cols-2 gap-2">
						<input
							bind:value={newPostcode}
							placeholder={isBn ? 'পোস্টকোড (যেমন 1209)' : 'Postcode (e.g. 1209)'}
							class="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
						/>
						<Select.Root type="single" bind:value={newRuleType}>
							<Select.Trigger class="h-8 rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-900">
								{newRuleType === 'exclude' ? (isBn ? 'বাদ দিন (Exclude)' : 'Exclude') : isBn ? 'যুক্ত করুন (Include)' : 'Include'}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="exclude" label={isBn ? 'বাদ দিন (Exclude)' : 'Exclude'}>
									{isBn ? 'বাদ দিন (Exclude)' : 'Exclude'}
								</Select.Item>
								<Select.Item value="include" label={isBn ? 'যুক্ত করুন (Include)' : 'Include'}>
									{isBn ? 'যুক্ত করুন (Include)' : 'Include'}
								</Select.Item>
							</Select.Content>
						</Select.Root>
					</div>
					<input
						bind:value={newLabel}
						placeholder={isBn ? 'এলাকার নাম (ঐচ্ছিক)' : 'Area label (optional)'}
						class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
					<Button size="sm" class="h-8 w-full text-xs" disabled={savingRule || !newPostcode.trim()} onclick={handleAddRule}>
						<Plus class="mr-1 h-3.5 w-3.5" />
						{isBn ? 'রুল যোগ করুন' : 'Add Rule'}
					</Button>
				</div>

				{#if store.opsLoading}
					<div class="py-6 text-center text-slate-400"><Loader2 class="mx-auto h-4 w-4 animate-spin" /></div>
				{:else if store.postcodeRules.length === 0}
					<p class="py-4 text-center text-xs text-slate-400">
						{isBn ? 'কোনো পোস্টকোড রুল নেই' : 'No postcode rules yet'}
					</p>
				{:else}
					<div class="space-y-1.5">
						{#each store.postcodeRules as rule (rule.id)}
							<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/80 px-2.5 py-2 dark:border-slate-800">
								<div class="min-w-0">
									<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{rule.postcode}</p>
									{#if rule.address_label}
										<p class="truncate text-[10px] text-slate-500">{rule.address_label}</p>
									{/if}
								</div>
								<div class="flex shrink-0 items-center gap-1">
									<button
										type="button"
										onclick={() =>
											store.upsertPostcodeRule(
												{
													postcode: rule.postcode,
													address_label: rule.address_label,
													rule_type: rule.rule_type === 'exclude' ? 'include' : 'exclude',
													reason: rule.reason
												},
												isBn
											)}
										class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[10px] font-bold {rule.rule_type === 'exclude'
											? 'bg-rose-100 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'
											: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'}"
									>
										{#if rule.rule_type === 'exclude'}
											<Ban class="h-2.5 w-2.5" />{isBn ? 'বাদ' : 'Excl'}
										{:else}
											<CheckCircle2 class="h-2.5 w-2.5" />{isBn ? 'যুক্ত' : 'Incl'}
										{/if}
									</button>
									<button
										type="button"
										onclick={() => store.deletePostcodeRule(rule.id)}
										class="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50"
									>
										<Trash2 class="h-3 w-3" />
									</button>
								</div>
							</div>
						{/each}
					</div>
				{/if}

				<!-- BD Road Names Auto-Grab Section -->
				<div class="mt-4 pt-4 border-t border-slate-200 dark:border-slate-800 space-y-2.5">
					<div class="flex items-center justify-between">
						<p class="text-[11px] font-black uppercase tracking-wider text-slate-600 dark:text-slate-300">
							{isBn ? `রাস্তার নাম (BD) — ${zoneRoads.length}` : `Road Names (BD) — ${zoneRoads.length}`}
						</p>
					</div>

					<Button
						size="sm"
						variant="outline"
						class="w-full text-xs"
						disabled={grabbingRoads}
						onclick={handleGrabRoads}
					>
						{#if grabbingRoads}
							<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
						{:else}
							<Sparkles class="mr-1.5 h-3.5 w-3.5 text-sky-500" />
						{/if}
						{isBn ? 'জোন থেকে অটো রাস্তার নাম গ্র্যাব করুন' : 'Auto-Grab Road Names Inside Zone'}
					</Button>

					<div class="flex items-center gap-1.5">
						<input
							bind:value={newRoadName}
							placeholder={isBn ? 'রাস্তার নাম লিখুন (যেমন: Road 27, Dhanmondi)' : 'Add road name manually'}
							class="flex-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
						/>
						<Button size="sm" class="h-8 px-2.5 text-xs" disabled={!newRoadName.trim()} onclick={handleAddRoad}>
							<Plus class="h-3.5 w-3.5" />
						</Button>
					</div>

					{#if zoneRoads.length > 0}
						<div class="max-h-44 overflow-y-auto space-y-1 pr-1">
							{#each zoneRoads as rd (rd.id)}
								<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/70 px-2.5 py-1.5 dark:border-slate-800">
									<div class="min-w-0">
										<p class="truncate text-xs font-semibold text-slate-800 dark:text-slate-200">{rd.road_name}</p>
										{#if rd.highway_type}
											<p class="text-[10px] text-slate-400">{rd.highway_type}</p>
										{/if}
									</div>
									<button
										type="button"
										onclick={() => handleDeleteRoad(rd.id)}
										class="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50 cursor-pointer"
									>
										<Trash2 class="h-3 w-3" />
									</button>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		{:else if store.inspectorTab === 'return_points'}
			<div class="space-y-3">
				<div class="rounded-xl border border-slate-200/80 bg-slate-50/60 p-2.5 dark:border-slate-800 dark:bg-slate-800/40">
					<p class="mb-2 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
						{isBn ? '৩৬০° অটো রিটার্ন পয়েন্ট জেনারেট' : '360° Auto-Generate Staging Hubs'}
					</p>
					<div class="flex items-center gap-2">
						<input
							type="number"
							min="1"
							max="12"
							bind:value={genCount}
							class="w-16 rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
						/>
						<Button
							size="sm"
							variant="outline"
							class="h-8 flex-1 text-xs"
							disabled={store.generatingPoints}
							onclick={() => store.generate360Points(genCount, genRatio, isBn)}
						>
							{#if store.generatingPoints}
								<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
							{:else}
								<RotateCcw class="mr-1.5 h-3.5 w-3.5" />
							{/if}
							{isBn ? 'জেনারেট করুন' : 'Generate'}
						</Button>
					</div>
					<p class="mt-1.5 text-[10px] text-slate-400">
						{isBn ? 'টিপস: ম্যাপের হলুদ পিন টেনে যেকোনো জায়গায় সরাতে পারবেন।' : 'Tip: Drag amber hub pins directly on the map to reposition.'}
					</p>
				</div>

				{#if assigningPoint}
					<div class="space-y-2 rounded-xl border border-emerald-300 bg-emerald-50/50 p-2.5 dark:border-emerald-900 dark:bg-emerald-950/30">
						<div class="flex items-center justify-between">
							<p class="text-xs font-bold text-slate-900 dark:text-white">
								{isBn ? 'রাইডার অ্যাসাইন:' : 'Assign Riders:'} {assigningPoint.name}
							</p>
							<button type="button" onclick={() => (assigningPoint = null)} class="text-slate-400 hover:text-slate-700">
								<X class="h-3.5 w-3.5" />
							</button>
						</div>
						<div class="max-h-40 space-y-1 overflow-y-auto">
							{#each store.zoneDrivers as drv (drv.id)}
								<label class="flex cursor-pointer items-center gap-2 rounded-lg bg-white px-2 py-1.5 text-xs dark:bg-slate-900">
									<input
										type="checkbox"
										checked={selectedDriverIds.includes(drv.id)}
										onchange={() => toggleDriver(drv.id)}
										class="h-3.5 w-3.5 rounded text-emerald-600"
									/>
									<span class="truncate font-medium text-slate-800 dark:text-slate-200">{drv.name}</span>
								</label>
							{/each}
						</div>
						<Button size="sm" class="h-8 w-full text-xs" disabled={savingDrivers} onclick={saveDrivers}>
							{savingDrivers ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : isBn ? 'অ্যাসাইন সেভ করুন' : 'Save Assignment'}
						</Button>
					</div>
				{/if}

				{#if store.returnPoints.length === 0}
					<p class="py-4 text-center text-xs text-slate-400">
						{isBn ? 'কোনো রিটার্ন পয়েন্ট নেই' : 'No return points yet'}
					</p>
				{:else}
					<div class="space-y-1.5">
						{#each store.returnPoints as rp (rp.id)}
							<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/80 px-2.5 py-2 dark:border-slate-800">
								<div class="min-w-0">
									<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{rp.name}</p>
									<p class="text-[10px] text-slate-500">
										{formatNumber(rp.assigned_drivers?.length || 0)}/{rp.capacity} {isBn ? 'রাইডার' : 'riders'}
									</p>
								</div>
								<div class="flex items-center gap-1">
									<Button size="sm" variant="outline" class="h-7 px-2 text-[11px]" onclick={() => openAssign(rp)}>
										<Users class="mr-1 h-3 w-3" />
										{isBn ? 'রাইডার' : 'Assign'}
									</Button>
									<button
										type="button"
										onclick={() => store.deleteReturnPoint(rp.id, isBn)}
										class="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50"
									>
										<Trash2 class="h-3.5 w-3.5" />
									</button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{:else}
			<!-- DRIVERS TAB -->
			<div class="space-y-1.5">
				{#if store.opsLoading}
					<div class="py-6 text-center text-slate-400"><Loader2 class="mx-auto h-4 w-4 animate-spin" /></div>
				{:else if store.zoneDrivers.length === 0}
					<p class="py-6 text-center text-xs text-slate-400">
						{isBn ? 'এই জোনে কোনো রাইডার পাওয়া যায়নি' : 'No riders assigned to this zone'}
					</p>
				{:else}
					{#each store.zoneDrivers as drv (drv.id)}
						<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/80 px-2.5 py-2 dark:border-slate-800">
							<div class="min-w-0">
								<p class="truncate text-xs font-semibold text-slate-900 dark:text-white">{drv.name}</p>
								<p class="truncate text-[10px] text-slate-500">
									{drv.phone} • {drv.vehicle_type}
								</p>
							</div>
							<Badge
								variant="secondary"
								class="text-[10px] {drv.is_online
									? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
									: 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400'}"
							>
								{drv.is_online ? (isBn ? 'অনলাইন' : 'Online') : isBn ? 'অফলাইন' : 'Offline'}
							</Badge>
						</div>
					{/each}
				{/if}
			</div>
		{/if}
	</div>

	<!-- Sticky Compact Footer Actions -->
	<div class="flex items-center gap-2 border-t border-slate-100 p-3 dark:border-slate-800">
		<Button
			size="sm"
			class="flex-1 bg-emerald-600 text-xs text-white hover:bg-emerald-700"
			disabled={store.saving}
			onclick={() => store.saveZone(isBn)}
		>
			{#if store.saving}
				<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
			{:else}
				<Save class="mr-1.5 h-3.5 w-3.5" />
			{/if}
			{store.isCreating
				? isBn
					? 'জোন তৈরি করুন'
					: 'Create Zone'
				: isBn
					? 'পরিবর্তন সেভ করুন'
					: 'Save Changes'}
		</Button>
		{#if !store.isCreating && store.selectedZone}
			<Button
				size="icon"
				variant="outline"
				class="h-8 w-8 shrink-0 text-rose-600 hover:bg-rose-50 hover:text-rose-700 dark:text-rose-400 dark:hover:bg-rose-950/50"
				onclick={onRequestDelete}
				aria-label={isBn ? 'জোন মুছুন' : 'Delete zone'}
			>
				<Trash2 class="h-3.5 w-3.5" />
			</Button>
		{/if}
	</div>
</div>
