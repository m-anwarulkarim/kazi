<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import CustomerFloorExplorer from '$lib/components/floorplan/CustomerFloorExplorer.svelte';
	import { type FloorArea } from '$lib/components/floorplan/types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowLeft, Loader2, Calendar, Clock, Users, Store } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	const isBn = $derived(i18n.isBangla);
	const merchantId = $derived(page.params.id);

	function localISO(d: Date): string {
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
	}

	let loading = $state(true);
	let merchant = $state<any>(null);
	let floorAreas = $state<FloorArea[]>([]);
	let freeIds = $state<string[]>([]);
	let selectedTableIds = $state<string[]>([]);
	let multiTable = $state(false);

	let party = $state(2);
	let date = $state(localISO(new Date()));
	let slot = $state('');
	let slots = $state<{ time: string; label: string; available: boolean }[]>([]);
	let hasFloorPlan = $state(true);
	let bookingEnabled = $state(true);

	async function loadFloor() {
		loading = true;
		try {
			const mRes = await api.get<any>(`/restaurants/${merchantId}`);
			if (mRes.success && mRes.data) {
				merchant = mRes.data;
			}

			const availRes = await api.get<{
				slots: { time: string; label: string; available: boolean }[];
				has_floor_plan: boolean;
				enabled: boolean;
			}>(`/dine-in/merchants/${merchantId}/availability?date=${date}&party=${party}`);
			slots = availRes.success ? (availRes.data?.slots || []).filter((s) => s.available) : [];
			hasFloorPlan = availRes.success ? (availRes.data?.has_floor_plan ?? true) : true;
			bookingEnabled = availRes.success ? (availRes.data?.enabled ?? true) : true;
			if (!slot || !slots.some((s) => s.time === slot)) {
				slot = slots[0]?.time || '';
			}
			const q = new URLSearchParams({ party: String(party) });
			if (slot) {
				q.set('time', slot);
			}
			const fRes = await api.get<{ areas: FloorArea[]; available_table_ids: string[] }>(`/dine-in/merchants/${merchantId}/floor?${q}`);
			if (fRes.success && fRes.data) {
				floorAreas = fRes.data.areas || [];
				freeIds = fRes.data.available_table_ids || [];
				selectedTableIds = selectedTableIds.filter((id) => freeIds.includes(id));
			}
		} catch {
			toast.error(t('ui_could_not_load_floor_plan'));
		} finally {
			loading = false;
		}
	}

	async function reloadSlotOnly() {
		loading = true;
		try {
			const q = new URLSearchParams({ party: String(party) });
			if (slot) {
				q.set('time', slot);
			}
			const fRes = await api.get<{ areas: FloorArea[]; available_table_ids: string[] }>(`/dine-in/merchants/${merchantId}/floor?${q}`);
			if (fRes.success && fRes.data) {
				floorAreas = fRes.data.areas || [];
				freeIds = fRes.data.available_table_ids || [];
				selectedTableIds = selectedTableIds.filter((id) => freeIds.includes(id));
			}
		} catch {
			toast.error(t('ui_could_not_load_floor_plan'));
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		const sp = page.url.searchParams;
		const p = Number(sp.get('party'));
		if (Number.isFinite(p) && p >= 1) party = Math.min(20, p);
		const d = sp.get('date');
		if (d) date = d;
		const tm = sp.get('time');
		if (tm) slot = tm;
		const tbls = sp.get('tableIds') || sp.get('tableId');
		if (tbls) {
			selectedTableIds = tbls.split(',').filter(Boolean);
			if (selectedTableIds.length > 1) multiTable = true;
		}
		if (merchantId) loadFloor();
	});

	function handleTableConfirmed(tableIds: string[]) {
		const params = new URLSearchParams({
			dinein: '1',
			date,
			party: String(party)
		});
		if (slot) params.set('time', slot);
		if (tableIds.length) {
			params.set('tableIds', tableIds.join(','));
			toast.success(t('ui_table_selected_returning_to_reservation'));
		}
		goto(`/restaurants/${merchantId}?${params.toString()}`);
	}
</script>

<svelte:head>
	<title>{merchant?.business_name ? `${merchant.business_name} ফ্লোর ম্যাপ` : 'Floor Map'} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 p-2 sm:p-6 flex flex-col max-w-7xl mx-auto space-y-4">
	<!-- Top Navigation -->
	<div class="flex flex-wrap items-center justify-between gap-3 bg-white dark:bg-slate-900 px-4 py-3 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-xs">
		<div class="flex items-center gap-3">
			<a
				href="/restaurants/{merchantId}"
				class="rounded-xl p-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300 transition-colors"
				aria-label={t('ui_back')}
			>
				<ArrowLeft class="w-5 h-5" />
			</a>
			<div>
				<h1 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Store class="w-4 h-4 text-[#00B860]" />
					{merchant?.business_name || (t('ui_restaurant_floor_plan'))}
				</h1>
				<p class="text-xs text-slate-500">
					{t('ui_explore_the_full_architectural_layout_pick')}
				</p>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<label class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1.5 text-xs font-bold">
				<Users class="w-3.5 h-3.5 text-[#00B860]" />
				<select
					bind:value={party}
					onchange={() => loadFloor()}
					class="bg-transparent focus:outline-none cursor-pointer"
					aria-label={t('ui_guests_8')}
				>
					{#each [1, 2, 3, 4, 5, 6, 8, 10, 12] as n}
						<option value={n}>{n} {t('ui_guests_3')}</option>
					{/each}
				</select>
			</label>
			<label class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1.5 text-xs font-bold">
				<Calendar class="w-3.5 h-3.5 text-[#00B860]" />
				<input
					type="date"
					bind:value={date}
					min={localISO(new Date())}
					onchange={() => loadFloor()}
					class="bg-transparent focus:outline-none text-xs"
					aria-label={t('ref_col_date')}
				/>
			</label>
			{#if slots.length > 0}
				<label class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1.5 text-xs font-bold">
					<Clock class="w-3.5 h-3.5 text-[#00B860]" />
					<select
						bind:value={slot}
						onchange={() => reloadSlotOnly()}
						class="bg-transparent focus:outline-none cursor-pointer"
						aria-label={t('time')}
					>
						{#each slots as s (s.time)}
							<option value={s.time}>{s.label}</option>
						{/each}
					</select>
				</label>
			{/if}
			<label class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2.5 py-1.5 text-xs font-bold cursor-pointer">
				<input type="checkbox" bind:checked={multiTable} class="w-3.5 h-3.5 accent-indigo-500 rounded-sm cursor-pointer" />
				{t('ui_multiple_tables')}
			</label>
			<Button
				variant="outline"
				size="sm"
				onclick={() => goto(`/restaurants/${merchantId}`)}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				{t('ui_restaurant_menu')}
			</Button>
		</div>
	</div>

	<!-- Main Floor Explorer -->
	<div class="flex-1 min-h-[500px]">
		{#if loading}
			<div class="h-96 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 flex flex-col items-center justify-center gap-3">
				<Loader2 class="w-8 h-8 animate-spin text-[#00B860]" />
				<p class="text-xs font-bold text-slate-500">{t('ui_loading_architectural_floor_plan')}</p>
			</div>
		{:else if floorAreas.length === 0}
			<div class="h-96 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 flex flex-col items-center justify-center p-6 text-center gap-3">
				<p class="text-sm font-bold text-slate-600 dark:text-slate-300">
					{#if !bookingEnabled}
						{t('ui_this_restaurant_is_not_taking_online_table')}
					{:else if !hasFloorPlan}
						{t('ui_no_digital_floor_plan_published_for_this_r')}
					{:else}
						{isBn ? `এই দিনে ${party} জনের জন্য আর কোনো সময় খালি নেই — অন্য দিন বেছে দেখুন।` : `No available time today for ${party} guests — try another date.`}
					{/if}
				</p>
				{#if bookingEnabled && hasFloorPlan}
					<Button
						class="rounded-xl bg-[#00EB79] text-[#04110D] font-black"
						onclick={() => { date = localISO(new Date(Date.now() + 86400000)); loadFloor(); }}
					>
						{t('ui_try_tomorrow')}
					</Button>
				{:else}
				<Button class="rounded-xl bg-[#00EB79] text-[#04110D] font-black" onclick={() => goto(`/restaurants/${merchantId}`)}>
					{t('ui_back_to_restaurant')}
				</Button>
				{/if}
			</div>
		{:else}
			<CustomerFloorExplorer
				areas={floorAreas}
				{freeIds}
				{selectedTableIds}
				multiSelect={multiTable}
				{isBn}
				restaurantName={merchant?.business_name}
				subtitle={t('ui_green_tables_are_available_choose_your_pre')}
				onselect={(ids) => (selectedTableIds = ids)}
				onconfirm={handleTableConfirmed}
			/>
		{/if}
	</div>
</div>
