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
		<div class="h-12 rounded-2xl bg-muted animate-pulse" role="status" aria-label={t('loading_8')}></div>
	{:else if failed && !nearby}
		<p class="px-4 py-3 rounded-2xl border border-border bg-card text-xs text-muted-foreground">
			{t('nearby_rider_info_is_unavailable_right_now_you_can')}
		</p>
	{:else if nearby}
		<div class="rounded-2xl border {hasOnline ? 'border-emerald-200 bg-emerald-50/60 dark:border-emerald-800 dark:bg-emerald-950/30' : 'border-amber-200 bg-amber-50/60 dark:border-amber-800 dark:bg-amber-950/30'}">
			<button
				type="button"
				onclick={() => (expanded = !expanded)}
				aria-expanded={expanded}
				class="w-full min-h-12 px-4 py-2.5 flex items-center gap-3 text-left cursor-pointer"
			>
				<Radio class="w-4 h-4 shrink-0 {hasOnline ? 'text-emerald-600 dark:text-emerald-400' : 'text-amber-600 dark:text-amber-400'}" aria-hidden="true" />
				<span class="flex-1 text-xs sm:text-sm font-bold {hasOnline ? 'text-emerald-900 dark:text-emerald-200' : 'text-amber-900 dark:text-amber-200'}">
					{#if hasOnline}
						{tr(`${nearby.online_count} delivery partners online`, `${formatNumber(nearby.online_count)} জন কুরিয়ার / ডেলিভারি বয় অনলাইন`)}
						{#if nearby.nearest_distance_km !== null}
							<span class="font-semibold"> · {t('nearest')} {km(nearby.nearest_distance_km)}</span>
						{/if}
						{#if nearby.eta_minutes !== null}
							<span class="font-semibold"> · {tr(`pickup in ~${nearby.eta_minutes} min`, `পিকআপে ~${formatNumber(nearby.eta_minutes)} মি.`)}</span>
						{/if}
						{#if selectedRiderId}
							{@const sel = onlineRiders.find((r) => r.id === selectedRiderId)}
							<span class="ml-2 inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-primary text-primary-foreground text-[11px] font-bold">
								<Check class="w-3 h-3" />
								{tr(`Assigned to ${sel?.name || 'Delivery Partner'}`, `${sel?.name || 'ডেলিভারি বয়'} নির্বাচিত`)}
							</span>
						{/if}
					{:else}
						{t('no_rider_online_nearby_right_now_you_can_still_boo')}
					{/if}
				</span>
				<span class="hidden sm:inline text-[11px] font-semibold text-muted-foreground">{t('details_selection')}</span>
				<ChevronDown class="w-4 h-4 text-muted-foreground transition-transform {expanded ? 'rotate-180' : ''}" aria-hidden="true" />
			</button>

			{#if expanded}
				<div class="px-4 pb-4 space-y-3 border-t border-black/5 dark:border-white/10 pt-3">
					<div class="grid grid-cols-2 md:grid-cols-4 gap-2.5">
						<div class="p-3 rounded-xl bg-card border border-emerald-200 dark:border-emerald-800">
							<div class="text-[11px] font-bold text-emerald-800 dark:text-emerald-300">{t('online')}</div>
							<div class="text-xl font-black text-emerald-950 dark:text-emerald-200">{formatNumber(nearby.online_count)}</div>
						</div>
						<div class="p-3 rounded-xl bg-card border border-amber-200 dark:border-amber-800">
							<div class="text-[11px] font-bold text-amber-800 dark:text-amber-300">{t('admin_call_busy')}</div>
							<div class="text-xl font-black text-amber-950 dark:text-amber-200">{formatNumber(nearby.busy_count)}</div>
						</div>
						<div class="p-3 rounded-xl bg-card border border-border">
							<div class="text-[11px] font-bold text-muted-foreground">{t('nearest_15')}</div>
							<div class="text-xl font-black text-foreground">{nearby.nearest_distance_km !== null ? km(nearby.nearest_distance_km) : '—'}</div>
						</div>
						<div class="p-3 rounded-xl bg-card border border-violet-200 dark:border-violet-800">
							<div class="text-[11px] font-bold text-violet-800 dark:text-violet-300">{t('pickup_in_about')}</div>
							<div class="text-xl font-black text-violet-950 dark:text-violet-200">
								{nearby.eta_minutes !== null ? tr(`${nearby.eta_minutes} min`, `${formatNumber(nearby.eta_minutes)} মি.`) : '—'}
							</div>
						</div>
					</div>

					{#if vehicleChips.length > 0}
						<ul class="flex flex-wrap gap-2" aria-label={t('riders_by_vehicle')}>
							{#each vehicleChips as v (v.type)}
								<li class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-card border border-border text-xs font-bold text-foreground">
									<Bike class="w-3.5 h-3.5 text-primary" aria-hidden="true" />
									{vehicleLabel(v.type)} ×{formatNumber(v.count)}
									<span class="font-semibold text-muted-foreground">· {t('nearest')} {km(v.nearest)}</span>
								</li>
							{/each}
						</ul>
					{/if}

					<!-- Preferred Rider Selection -->
					{#if onlineRiders.length > 0}
						<div class="pt-2 border-t border-border/60 space-y-2">
							<div class="flex items-center justify-between text-xs">
								<span class="font-bold text-foreground flex items-center gap-1.5">
									<UserCheck class="w-4 h-4 text-primary" />
									{t('choose_a_preferred_rider_or_keep_autoassign')}
								</span>
								{#if selectedRiderId}
									<button
										type="button"
										onclick={() => (selectedRiderId = null)}
										class="text-[11px] font-bold text-primary hover:underline cursor-pointer"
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
										? 'bg-primary/10 border-primary text-primary'
										: 'bg-card border-border hover:bg-accent text-foreground'}"
								>
									<div>
										<div class="text-xs font-bold flex items-center gap-1">
											<Sparkles class="w-3.5 h-3.5 text-primary" />
											{t('nearest_rider_auto')}
										</div>
										<div class="text-[10px] text-muted-foreground">{t('fastest_available')}</div>
									</div>
									{#if !selectedRiderId}
										<Check class="w-4 h-4 text-primary" />
									{/if}
								</button>
								{#each onlineRiders as r (r.id)}
									<button
										type="button"
										onclick={() => (selectedRiderId = selectedRiderId === r.id ? null : (r.id ?? null))}
										class="p-2.5 rounded-xl border text-left cursor-pointer transition-all flex items-center justify-between {selectedRiderId === r.id
											? 'bg-emerald-50 border-emerald-500 text-emerald-900 shadow-2xs dark:bg-emerald-950/40 dark:border-emerald-600 dark:text-emerald-200'
											: 'bg-card border-border hover:bg-accent text-foreground'}"
									>
										<div>
											<div class="text-xs font-bold">{r.name || t('kazi_rider_16')}</div>
											<div class="text-[10px] text-muted-foreground font-semibold">
												{vehicleLabel(r.vehicle_type)} · {km(r.distance_km)}
											</div>
										</div>
										{#if selectedRiderId === r.id}
											<Check class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
										{/if}
									</button>
								{/each}
							</div>
						</div>
					{/if}

					<p class="text-[11px] text-muted-foreground">{t('names_and_phone_numbers_are_private')}</p>
				</div>
			{/if}
		</div>
	{/if}
</section>
