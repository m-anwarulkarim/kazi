<script lang="ts">
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import * as Select from '$lib/components/ui/select/index.js';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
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
		SlidersHorizontal,
		GripVertical,
		ArrowRightLeft,
		Navigation,
		Home,
		Crosshair,
		PackagePlus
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

	// Deep Roads, Areas, Houses & Postcodes manual entry + filter (synced with store.zoneAddresses)
	let newRoadName = $state('');
	let newEntryType = $state<'road' | 'area' | 'building' | 'postcode'>('road');
	let newEntryPostcode = $state('');
	let addressFilter = $state<'all' | 'road' | 'area' | 'building' | 'postcode'>('all');

	let filteredAddresses = $derived(
		addressFilter === 'all'
			? store.zoneAddresses
			: store.zoneAddresses.filter((a) => (a.entry_type || 'road') === addressFilter)
	);

	async function handleAddAddress() {
		if (!newRoadName.trim()) return;
		await store.addZoneAddress({
			road_name: newRoadName.trim(),
			entry_type: newEntryType,
			postcode: newEntryPostcode.trim() || undefined
		});
		newRoadName = '';
		newEntryPostcode = '';
	}

	function flyToAddress(lat?: number | null, lng?: number | null) {
		if (typeof lat !== 'number' || typeof lng !== 'number' || !Number.isFinite(lat) || !Number.isFinite(lng)) {
			return;
		}
		store.showAddresses = true;
		store.focusTarget = { lat, lng, zoom: 18, ts: Date.now() };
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
					{t('ui_new_zone')}
				{:else}
					{store.selectedZone?.name || (t('ui_zone_details'))}
				{/if}
			</h2>
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{#if store.draftShape && store.draftShape.points.length >= 3}
					{store.draftAreaKm2.toFixed(2)} km² • {store.draftShape.points.length} {t('ui_vertices')}
				{:else}
					{t('ui_use_top_toolbar_to_draw_on_map')}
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
				{ id: 'details', label: 'Details', icon: SlidersHorizontal },
				{ id: 'postcodes', label: 'Codes', icon: MapPin },
				{ id: 'return_points', label: 'Hubs', icon: RotateCcw },
				{ id: 'drivers', label: 'Riders', icon: Bike }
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
					<span>{tab.label}</span>
				</button>
			{/each}
		</div>
	{/if}

	<!-- Scrollable Inspector Body -->
	<div class="flex-1 space-y-3.5 overflow-y-auto p-3.5">
		{#if store.inspectorTab === 'details' || store.isCreating}
			{@const assignedInZoneCount = store.zoneDrivers.filter((d) => d.in_this_zone === true).length}
			{#if !store.isCreating && assignedInZoneCount > 0}
				<button
					type="button"
					onclick={() => (store.inspectorTab = 'drivers')}
					class="w-full flex items-center justify-between gap-2 rounded-xl border border-emerald-200 bg-emerald-50/80 px-3 py-2 text-left text-xs font-bold text-emerald-800 hover:bg-emerald-100/80 dark:border-emerald-500/30 dark:bg-emerald-950/40 dark:text-emerald-200 cursor-pointer transition-colors"
				>
					<span class="flex items-center gap-2 min-w-0">
						<Bike class="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
						<span class="truncate">
							{`${formatNumber(assignedInZoneCount)} rider(s) here — open Riders to drag & reassign`}
						</span>
					</span>
					<ArrowRightLeft class="h-3.5 w-3.5 shrink-0" />
				</button>
			{/if}

			<!-- Quick Visual Draw Launchers -->
			<div class="rounded-xl border border-slate-200/80 bg-slate-50/70 p-2.5 dark:border-slate-800 dark:bg-slate-800/40">
				<p class="mb-2 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
					{t('ui_draw_boundary_on_map')}
				</p>
				<div class="grid grid-cols-4 gap-1.5">
					{#each [
						{ id: 'circle', label: 'Circle', icon: Circle },
						{ id: 'rectangle', label: 'Box', icon: Square },
						{ id: 'polygon', label: 'Polygon', icon: Pentagon },
						{ id: 'freehand', label: 'Sketch', icon: PenTool }
					] as dt}
						{@const Icon = dt.icon}
						<button
							type="button"
							onclick={() => {
								store.inspectAddressMode = false;
								store.activeTool = dt.id as any;
							}}
							class="flex flex-col items-center gap-1 rounded-lg border py-2 text-[10px] font-semibold transition {store.activeTool === dt.id
								? 'border-emerald-500 bg-emerald-600 text-white'
								: 'border-slate-200 bg-white text-slate-700 hover:border-emerald-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200'}"
						>
							<Icon class="h-3.5 w-3.5" />
							<span>{dt.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="space-y-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="z-name">
						{t('ui_zone_name_2')}
					</label>
					<input
						id="z-name"
						bind:value={store.formName}
						placeholder={`e.g. ${getCountryPlaceholders(country.code, country.current).area} Central`}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 focus:border-emerald-500 focus:outline-none dark:border-slate-700 dark:bg-slate-800/70 dark:text-white"
					/>
				</div>

				<div class="grid grid-cols-2 gap-2.5">
					<div>
						<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">
							{t('city_32')}
						</span>
						<Select.Root type="single" bind:value={store.formCityId}>
							<Select.Trigger class="h-9 w-full rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
								{store.cities.find((c) => c.id === store.formCityId)?.name ?? (t('ui_select_city'))}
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
							{t('zone_type')}
						</span>
						<Select.Root type="single" bind:value={store.formType}>
							<Select.Trigger class="h-9 w-full rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
								{ZONE_TYPES.find((t) => t.value === store.formType)?.en ?? store.formType}
							</Select.Trigger>
							<Select.Content>
								{#each ZONE_TYPES as zt}
									<Select.Item value={zt.value} label={zt.en}>
										{zt.en}
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				</div>

				<div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/70 px-3 py-2.5 dark:border-slate-800 dark:bg-slate-800/40">
					<div>
						<p class="text-xs font-semibold text-slate-900 dark:text-white">
							{t('ui_active_status')}
						</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{t('ui_accepting_customer_deliveries')}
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
					{t('ui_auto_grab_postcodes_inside_zone')}
				</Button>

				<div class="space-y-2 rounded-xl border border-slate-200/80 bg-slate-50/60 p-2.5 dark:border-slate-800 dark:bg-slate-800/40">
					<div class="grid grid-cols-2 gap-2">
						<input
							bind:value={newPostcode}
							placeholder={t('ui_postcode_e_g_1209')}
							class="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
						/>
						<Select.Root type="single" bind:value={newRuleType}>
							<Select.Trigger class="h-8 rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-900">
								{newRuleType === 'exclude' ? (t('ui_exclude')) : t('ui_include')}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="exclude" label={t('ui_exclude')}>
									{t('ui_exclude')}
								</Select.Item>
								<Select.Item value="include" label={t('ui_include')}>
									{t('ui_include')}
								</Select.Item>
							</Select.Content>
						</Select.Root>
					</div>
					<input
						bind:value={newLabel}
						placeholder={t('ui_area_label_optional')}
						class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
					<Button size="sm" class="h-8 w-full text-xs" disabled={savingRule || !newPostcode.trim()} onclick={handleAddRule}>
						<Plus class="mr-1 h-3.5 w-3.5" />
						{t('ui_add_rule')}
					</Button>
				</div>

				{#if store.opsLoading}
					<div class="py-6 text-center text-slate-400"><Loader2 class="mx-auto h-4 w-4 animate-spin" /></div>
				{:else if store.postcodeRules.length === 0}
					<p class="py-4 text-center text-xs text-slate-400">
						{t('ui_no_postcode_rules_yet')}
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
											<Ban class="h-2.5 w-2.5" />{t('ui_excl')}
										{:else}
											<CheckCircle2 class="h-2.5 w-2.5" />{t('ui_incl')}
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

				<!-- Deep Roads, Areas, Houses & Postcodes Auto-Grab Section -->
				<div class="mt-4 pt-4 border-t border-slate-200 dark:border-slate-800 space-y-2.5">
					<div class="flex items-center justify-between gap-2">
						<p class="flex items-center gap-1.5 text-[11px] font-black uppercase tracking-wider text-slate-600 dark:text-slate-300">
							<Home class="h-3.5 w-3.5 text-indigo-500" />
							<span>Roads, Houses & Addresses ({formatNumber(store.zoneAddresses.length)})</span>
						</p>
					</div>

					<Button
						size="sm"
						variant="outline"
						class="w-full text-xs"
						disabled={store.grabbingAddresses}
						onclick={() => store.grabZoneAddresses()}
					>
						{#if store.grabbingAddresses}
							<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
						{:else}
							<Sparkles class="mr-1.5 h-3.5 w-3.5 text-indigo-500" />
						{/if}
						Auto-Grab Roads, Houses & Postcodes
					</Button>

					<div class="space-y-1.5 rounded-xl border border-slate-200/80 bg-slate-50/60 p-2 dark:border-slate-800 dark:bg-slate-800/40">
						<div class="flex items-center gap-1.5">
							<input
								bind:value={newRoadName}
								placeholder="House, road, lane or area name..."
								class="flex-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs dark:border-slate-700 dark:bg-slate-900 dark:text-white"
							/>
							<Button size="sm" class="h-8 px-2.5 text-xs" disabled={!newRoadName.trim()} onclick={handleAddAddress}>
								<Plus class="h-3.5 w-3.5" />
							</Button>
						</div>
						<div class="grid grid-cols-2 gap-1.5">
							<Select.Root type="single" bind:value={newEntryType}>
								<Select.Trigger class="h-7 w-full rounded-lg border border-slate-200 bg-white px-2 text-[11px] font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200">
									{newEntryType === 'building'
										? 'House / Building'
										: newEntryType === 'area'
											? 'Area / Bazaar'
											: newEntryType === 'postcode'
												? 'Postcode'
												: 'Road / Lane'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="road" label="Road / Lane">Road / Lane</Select.Item>
									<Select.Item value="building" label="House / Building">House / Building</Select.Item>
									<Select.Item value="area" label="Area / Bazaar">Area / Bazaar</Select.Item>
									<Select.Item value="postcode" label="Postcode">Postcode</Select.Item>
								</Select.Content>
							</Select.Root>
							<input
								bind:value={newEntryPostcode}
								placeholder="Postcode (optional)"
								class="h-7 rounded-lg border border-slate-200 bg-white px-2 text-[11px] dark:border-slate-700 dark:bg-slate-900 dark:text-white"
							/>
						</div>
					</div>

					{#if store.zoneAddresses.length > 0}
						<div class="flex flex-wrap items-center gap-1">
							{#each [
								{ id: 'all', label: 'All' },
								{ id: 'road', label: 'Roads' },
								{ id: 'building', label: 'Houses' },
								{ id: 'area', label: 'Areas' },
								{ id: 'postcode', label: 'Codes' }
							] as f}
								<button
									type="button"
									onclick={() => (addressFilter = f.id as any)}
									class="rounded-md px-2 py-0.5 text-[10px] font-bold transition cursor-pointer {addressFilter === f.id
										? 'bg-indigo-600 text-white'
										: 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300'}"
								>
									{f.label}
								</button>
							{/each}
						</div>

						<div class="max-h-52 overflow-y-auto space-y-1 pr-1">
							{#each filteredAddresses as rd (rd.id)}
								{@const hasCoords = typeof rd.lat === 'number' && typeof rd.lng === 'number' && Number.isFinite(rd.lat) && Number.isFinite(rd.lng)}
								<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/70 px-2.5 py-1.5 dark:border-slate-800">
									<div class="min-w-0 flex-1">
										<p class="truncate text-xs font-semibold text-slate-800 dark:text-slate-200">{rd.road_name}</p>
										<div class="mt-0.5 flex flex-wrap items-center gap-1 text-[10px] text-slate-400">
											<span class="rounded bg-slate-100 px-1.5 py-0.2 font-semibold uppercase text-slate-600 dark:bg-slate-800 dark:text-slate-300">
												{rd.entry_type || 'road'}
											</span>
											{#if rd.postcode}
												<span class="rounded bg-emerald-50 px-1.5 py-0.2 font-bold text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300">
													{rd.postcode}
												</span>
											{/if}
											{#if rd.highway_type}
												<span>{rd.highway_type}</span>
											{/if}
										</div>
									</div>
									<div class="flex shrink-0 items-center gap-0.5">
										{#if hasCoords}
											<button
												type="button"
												onclick={() => flyToAddress(rd.lat, rd.lng)}
												title="Zoom to exact location (Z18)"
												class="rounded p-1 text-indigo-500 hover:bg-indigo-50 dark:hover:bg-indigo-950/50 cursor-pointer"
											>
												<Navigation class="h-3 w-3" />
											</button>
										{/if}
										<button
											type="button"
											onclick={() => store.deleteZoneAddress(rd.id)}
											class="rounded p-1 text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50 cursor-pointer"
										>
											<Trash2 class="h-3 w-3" />
										</button>
									</div>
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
						{t('ui_lbl_360_auto_generate_staging_hubs')}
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
							{t('ui_generate')}
						</Button>
					</div>
					<p class="mt-1.5 text-[10px] text-slate-400">
						{t('ui_tip_drag_amber_hub_pins_directly_on_the_ma')}
					</p>
				</div>

				{#if assigningPoint}
					<div class="space-y-2 rounded-xl border border-emerald-300 bg-emerald-50/50 p-2.5 dark:border-emerald-900 dark:bg-emerald-950/30">
						<div class="flex items-center justify-between">
							<p class="text-xs font-bold text-slate-900 dark:text-white">
								{t('ui_assign_riders')} {assigningPoint.name}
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
							{savingDrivers ? (t('ui_saving')) : t('ui_save_assignment')}
						</Button>
					</div>
				{/if}

				{#if store.returnPoints.length === 0}
					<p class="py-4 text-center text-xs text-slate-400">
						{t('ui_no_return_points_yet')}
					</p>
				{:else}
					<div class="space-y-1.5">
						{#each store.returnPoints as rp (rp.id)}
							<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200/80 px-2.5 py-2 dark:border-slate-800">
								<div class="min-w-0">
									<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{rp.name}</p>
									<p class="text-[10px] text-slate-500">
										{formatNumber(rp.assigned_drivers?.length || 0)}/{rp.capacity} {t('ui_riders_2')}
									</p>
								</div>
								<div class="flex items-center gap-1">
									<Button size="sm" variant="outline" class="h-7 px-2 text-[11px]" onclick={() => openAssign(rp)}>
										<Users class="mr-1 h-3 w-3" />
										{t('ui_assign')}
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
			{@const inZoneDrivers = store.zoneDrivers.filter((d) => d.in_this_zone !== false)}
			{@const otherZoneDrivers = store.zoneDrivers.filter((d) => d.in_this_zone === false)}
			<div class="space-y-3">
				{#if store.opsLoading}
					<div class="py-6 text-center text-slate-400"><Loader2 class="mx-auto h-4 w-4 animate-spin" /></div>
				{:else if store.zoneDrivers.length === 0}
					<p class="py-6 text-center text-xs text-slate-400">
						{t('ui_no_riders_assigned_to_this_zone')}
					</p>
				{:else}
					<div class="flex items-center gap-2 rounded-lg border border-emerald-200/70 bg-emerald-50/70 px-2.5 py-2 text-[11px] font-medium text-emerald-800 dark:border-emerald-500/20 dark:bg-emerald-950/30 dark:text-emerald-200">
						<GripVertical class="h-3.5 w-3.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
						<span>
							{'Drag any rider onto a zone in the left sidebar to reassign, or use the quick move menu.'}
						</span>
					</div>

					<!-- Riders currently in this zone -->
					<div class="space-y-1.5">
						<p class="text-[10px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
							{`In this zone (${formatNumber(inZoneDrivers.length)})`}
						</p>
						{#if inZoneDrivers.length === 0}
							<p class="rounded-lg border border-dashed border-slate-200 py-3 text-center text-[11px] text-slate-400 dark:border-slate-800">
								{'No riders in this zone yet — assign from below'}
							</p>
						{:else}
							{#each inZoneDrivers as drv (drv.id)}
								{@const isDraggingThis = store.draggingDriver?.driver.id === drv.id}
								{@const isMovingThis = store.movingDriverId === drv.id}
								<div
									draggable="true"
									role="listitem"
									ondragstart={(e) => {
										if (!store.selectedZone) return;
										store.startDragDriver(drv, store.selectedZone.id, store.selectedZone.name);
										e.dataTransfer?.setData('application/x-kazi-driver', JSON.stringify(drv));
										e.dataTransfer?.setData('text/plain', drv.id);
										if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
									}}
									ondragend={() => store.endDragDriver()}
									class="group rounded-xl border p-2.5 transition-all cursor-grab active:cursor-grabbing {isDraggingThis
										? 'border-emerald-500 bg-emerald-50/60 opacity-50 ring-2 ring-emerald-500/40 dark:bg-emerald-950/40'
										: 'border-slate-200/80 bg-white hover:border-emerald-400/70 hover:shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:hover:border-emerald-500/40'}"
								>
									<div class="flex items-center justify-between gap-2">
										<div class="flex items-center gap-2 min-w-0">
											<div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-400 group-hover:bg-emerald-50 group-hover:text-emerald-600 dark:bg-slate-800 dark:group-hover:bg-emerald-950/60 dark:group-hover:text-emerald-400">
												{#if isMovingThis}
													<Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-500" />
												{:else}
													<GripVertical class="h-3.5 w-3.5" />
												{/if}
											</div>
											<div class="min-w-0">
												<p class="truncate text-xs font-semibold text-slate-900 dark:text-white">{drv.name}</p>
												<p class="truncate text-[10px] text-slate-500">
													{drv.phone} • {drv.vehicle_type}
												</p>
											</div>
										</div>
										<Badge
											variant="secondary"
											class="text-[10px] shrink-0 {drv.is_online
												? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
												: 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400'}"
										>
											{drv.is_online ? (t('online')) : t('offline')}
										</Badge>
									</div>

									<div class="mt-2 grid grid-cols-2 gap-1.5 border-t border-slate-100 pt-2 dark:border-slate-800/80">
										<button
											type="button"
											onclick={() =>
												store.startPlaceDriverOnMap({
													id: drv.id,
													name: drv.name,
													zone_name: store.selectedZone?.name || ''
												})}
											class="inline-flex h-7 items-center justify-center gap-1 rounded-lg border px-2 text-[10.5px] font-bold transition cursor-pointer {store.placingDriver?.id === drv.id
												? 'border-emerald-600 bg-emerald-600 text-white'
												: 'border-slate-200 bg-slate-50 text-slate-700 hover:border-emerald-400 hover:bg-emerald-50 hover:text-emerald-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200'}"
										>
											<Crosshair class="h-3 w-3 shrink-0" />
											<span class="truncate">{store.placingDriver?.id === drv.id ? 'Click Map...' : 'Place on Map'}</span>
										</button>
										<button
											type="button"
											onclick={() => store.openChainOrderForRider(drv.id)}
											class="inline-flex h-7 items-center justify-center gap-1 rounded-lg bg-indigo-600 px-2 text-[10.5px] font-bold text-white hover:bg-indigo-700 transition cursor-pointer"
										>
											<PackagePlus class="h-3 w-3 shrink-0" />
											<span class="truncate">+ Chain Order</span>
										</button>
									</div>

									{#if store.zones.length > 1}
										<div class="mt-1.5 flex items-center gap-1.5">
											<ArrowRightLeft class="h-3 w-3 shrink-0 text-slate-400" />
											<div class="min-w-0 flex-1">
												<FilterDropdown
													value="ALL"
													allLabel="Move to another zone..."
													placeholder="Search target zone..."
													widthClass="w-full"
													menuWidthClass="w-64"
													options={store.zones
														.filter((z) => z.id !== store.selectedZoneId)
														.map((z) => ({
															value: z.id,
															label: z.name,
															sublabel: z.city_name || undefined
														}))}
													onchange={(targetId) => {
														if (targetId && targetId !== 'ALL' && targetId !== store.selectedZoneId && !isMovingThis) {
															void store.reassignDriverToZone(drv, targetId, isBn);
														}
													}}
												/>
											</div>
										</div>
									{/if}
								</div>
							{/each}
						{/if}
					</div>

					<!-- Other / Unassigned riders that can be pulled into this zone or dragged to any zone -->
					{#if otherZoneDrivers.length > 0}
						<div class="space-y-1.5 border-t border-slate-100 pt-2.5 dark:border-slate-800">
							<p class="text-[10px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
								{`Other Riders (${formatNumber(otherZoneDrivers.length)})`}
							</p>
							{#each otherZoneDrivers as drv (drv.id)}
								{@const isMovingThis = store.movingDriverId === drv.id}
								<div
									draggable="true"
									role="listitem"
									ondragstart={(e) => {
										store.startDragDriver(drv, '', '');
										e.dataTransfer?.setData('application/x-kazi-driver', JSON.stringify(drv));
										e.dataTransfer?.setData('text/plain', drv.id);
										if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
									}}
									ondragend={() => store.endDragDriver()}
									class="flex items-center justify-between gap-2 rounded-xl border border-slate-200/70 bg-slate-50/70 p-2 cursor-grab active:cursor-grabbing hover:border-emerald-400/70 dark:border-slate-800 dark:bg-slate-900/40"
								>
									<div class="flex items-center gap-2 min-w-0">
										<GripVertical class="h-3.5 w-3.5 shrink-0 text-slate-400" />
										<div class="min-w-0">
											<p class="truncate text-xs font-semibold text-slate-900 dark:text-white">{drv.name}</p>
											<p class="truncate text-[10px] text-slate-500">{drv.phone} • {drv.vehicle_type}</p>
										</div>
									</div>
									{#if store.selectedZoneId}
										<button
											type="button"
											disabled={isMovingThis}
											onclick={() => store.selectedZoneId && void store.reassignDriverToZone(drv, store.selectedZoneId, isBn)}
											class="h-7 shrink-0 rounded-lg bg-emerald-600 px-2.5 text-[10px] font-bold text-white hover:bg-emerald-700 disabled:opacity-50 cursor-pointer"
										>
											{isMovingThis ? '...' : 'Assign Here'}
										</button>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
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
				? t('create_zone')
				: t('ui_save_changes_4')}
		</Button>
		{#if !store.isCreating && store.selectedZone}
			<Button
				size="icon"
				variant="outline"
				class="h-8 w-8 shrink-0 text-rose-600 hover:bg-rose-50 hover:text-rose-700 dark:text-rose-400 dark:hover:bg-rose-950/50"
				onclick={onRequestDelete}
				aria-label={t('ui_delete_zone_2')}
			>
				<Trash2 class="h-3.5 w-3.5" />
			</Button>
		{/if}
	</div>
</div>
