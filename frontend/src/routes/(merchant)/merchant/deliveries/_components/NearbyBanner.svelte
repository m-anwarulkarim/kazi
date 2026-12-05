<script lang="ts">
	import { Bike, ChevronDown, Radio, Check, UserCheck, Sparkles } from 'lucide-svelte';
	import { formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { toNum, tr } from '../../_lib/format';
	import { km, vehicleLabel, type NearbyRiders } from '../shared';

	let {
		nearby,
		failed,
		loading,
		selectedRiderId = $bindable(null)
	}: {
		nearby: NearbyRiders | null;
		failed: boolean;
		loading: boolean;
		selectedRiderId?: string | null;
	} = $props();

	let expanded = $state(false);

	/** per-vehicle chips: "Bike ×3 · nearest 1.5 km" */
	const vehicleChips = $derived.by(() => {
		const map = new Map<string, { count: number; nearest: number }>();
		for (const r of nearby?.riders ?? []) {
			const key = (r.vehicle_type || 'bike').toLowerCase();
			const cur = map.get(key);
			const d = toNum(r.distance_km);
			if (!cur) map.set(key, { count: 1, nearest: d });
			else {
				cur.count++;
				cur.nearest = Math.min(cur.nearest, d);
			}
		}
		return [...map.entries()].map(([type, v]) => ({ type, ...v }));
	});

	const hasOnline = $derived((nearby?.online_count ?? 0) > 0);
	const onlineRiders = $derived((nearby?.riders ?? []).filter((r) => r.status === 'online' && r.id));
</script>

<section aria-label={t('riders_near_your_store')}>
	{#if loading}
		<div class="h-12 rounded-2xl bg-slate-100 animate-pulse" role="status" aria-label={t('loading_8')}></div>
	{:else if failed && !nearby}
		<p class="px-4 py-3 rounded-2xl border border-slate-200 bg-white text-xs text-slate-500">
			{t('nearby_rider_info_is_unavailable_right_now_you_can')}
		</p>
	{:else if nearby}
		<div class="rounded-2xl border {hasOnline ? 'border-emerald-200 bg-emerald-50/60' : 'border-amber-200 bg-amber-50/60'}">
			<button
				type="button"
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				class="w-full min-h-12 px-4 py-2.5 flex items-center gap-3 text-left cursor-pointer"
			>
				<Radio class="w-4 h-4 shrink-0 {hasOnline ? 'text-emerald-600' : 'text-amber-600'}" aria-hidden="true" />
				<span class="flex-1 text-xs sm:text-sm font-bold {hasOnline ? 'text-emerald-900' : 'text-amber-900'}">
					{#if hasOnline}
						{tr(`${nearby.online_count} delivery partners online`, `${formatNumber(nearby.online_count)} জন কুরিয়ার / ডেলিভারি বয় অনলাইন`)}
						{#if nearby.nearest_distance_km !== null}
							<span class="font-semibold"> · {t('nearest')} {km(nearby.nearest_distance_km)}</span>
						{/if}
						{#if nearby.eta_minutes !== null}
							<span class="font-semibold"> · {tr(`pickup in ~${nearby.eta_minutes} min`, `পিকআপে ~${formatNumber(nearby.eta_minutes)} মি.`)}</span>
						{/if}
						{#if selectedRiderId}
							{@const sel = onlineRiders.find((r) => r.id === selectedRiderId)}
							<span class="ml-2 inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#5B4DFF] text-white text-[11px] font-bold">
								<Check class="w-3 h-3" />
								{tr(`Assigned to ${sel?.name || 'Delivery Partner'}`, `${sel?.name || 'ডেলিভারি বয়'} নির্বাচিত`)}
							</span>
						{/if}
					{:else}
						{t('no_rider_online_nearby_right_now_you_can_still_boo')}
					{/if}
				</span>
				<span class="hidden sm:inline text-[11px] font-semibold text-slate-500">{t('details_selection')}</span>
				<ChevronDown class="w-4 h-4 text-slate-500 transition-transform {expanded ? 'rotate-180' : ''}" aria-hidden="true" />
			</button>

			{#if expanded}
				<div class="px-4 pb-4 space-y-3 border-t border-black/5 pt-3">
					<div class="grid grid-cols-2 md:grid-cols-4 gap-2.5">
						<div class="p-3 rounded-xl bg-white border border-emerald-200">
							<div class="text-[11px] font-bold text-emerald-800">{t('online')}</div>
							<div class="text-xl font-black text-emerald-950">{formatNumber(nearby.online_count)}</div>
						</div>
						<div class="p-3 rounded-xl bg-white border border-amber-200">
							<div class="text-[11px] font-bold text-amber-800">{t('admin_call_busy')}</div>
							<div class="text-xl font-black text-amber-950">{formatNumber(nearby.busy_count)}</div>
						</div>
						<div class="p-3 rounded-xl bg-white border border-slate-200">
							<div class="text-[11px] font-bold text-slate-600">{t('nearest_15')}</div>
							<div class="text-xl font-black text-slate-900">{nearby.nearest_distance_km !== null ? km(nearby.nearest_distance_km) : '—'}</div>
						</div>
						<div class="p-3 rounded-xl bg-white border border-violet-200">
							<div class="text-[11px] font-bold text-violet-800">{t('pickup_in_about')}</div>
							<div class="text-xl font-black text-violet-950">
								{nearby.eta_minutes !== null ? tr(`${nearby.eta_minutes} min`, `${formatNumber(nearby.eta_minutes)} মি.`) : '—'}
							</div>
						</div>
					</div>

					{#if vehicleChips.length > 0}
						<ul class="flex flex-wrap gap-2" aria-label={t('riders_by_vehicle')}>
							{#each vehicleChips as v (v.type)}
								<li class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white border border-slate-200 text-xs font-bold text-slate-700">
									<Bike class="w-3.5 h-3.5 text-[#5B4DFF]" aria-hidden="true" />
									{vehicleLabel(v.type)} ×{formatNumber(v.count)}
									<span class="font-semibold text-slate-500">· {t('nearest')} {km(v.nearest)}</span>
								</li>
							{/each}
						</ul>
					{/if}

					<!-- Preferred Rider Selection -->
					{#if onlineRiders.length > 0}
						<div class="pt-2 border-t border-slate-200/60 space-y-2">
							<div class="flex items-center justify-between text-xs">
								<span class="font-bold text-slate-800 flex items-center gap-1.5">
									<UserCheck class="w-4 h-4 text-[#5B4DFF]" />
									{t('choose_a_preferred_rider_or_keep_autoassign')}
								</span>
								{#if selectedRiderId}
									<button
										type="button"
										onclick={() => (selectedRiderId = null)}
										class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
									>
										{t('reset_to_auto')}
									</button>
								{/if}
							</div>
							<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2">
								<button
									type="button"
									onclick={() => (selectedRiderId = null)}
									class="p-2.5 rounded-xl border text-left cursor-pointer transition-all flex items-center justify-between {!selectedRiderId
										? 'bg-[#5B4DFF]/10 border-[#5B4DFF] text-[#5B4DFF]'
										: 'bg-white border-slate-200 hover:bg-slate-50 text-slate-700'}"
								>
									<div>
										<div class="text-xs font-bold flex items-center gap-1">
											<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
											{t('nearest_rider_auto')}
										</div>
										<div class="text-[10px] text-slate-500">{t('fastest_available')}</div>
									</div>
									{#if !selectedRiderId}
										<Check class="w-4 h-4 text-[#5B4DFF]" />
									{/if}
								</button>
								{#each onlineRiders as r (r.id)}
									<button
										type="button"
										onclick={() => (selectedRiderId = selectedRiderId === r.id ? null : (r.id ?? null))}
										class="p-2.5 rounded-xl border text-left cursor-pointer transition-all flex items-center justify-between {selectedRiderId === r.id
											? 'bg-emerald-50 border-emerald-500 text-emerald-900 shadow-2xs'
											: 'bg-white border-slate-200 hover:bg-slate-50 text-slate-700'}"
									>
										<div>
											<div class="text-xs font-bold">{r.name || t('kazi_rider_16')}</div>
											<div class="text-[10px] text-slate-500 font-semibold">
												{vehicleLabel(r.vehicle_type)} · {km(r.distance_km)}
											</div>
										</div>
										{#if selectedRiderId === r.id}
											<Check class="w-4 h-4 text-emerald-600" />
										{/if}
									</button>
								{/each}
							</div>
						</div>
					{/if}

					<p class="text-[11px] text-slate-500">{t('names_and_phone_numbers_are_private')}</p>
				</div>
			{/if}
		</div>
	{/if}
</section>
