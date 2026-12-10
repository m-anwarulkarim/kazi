<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import {
		ArrowLeft,
		ShieldAlert,
		Loader2,
		Zap,
		ZapOff,
		RefreshCw,
		AlertTriangle,
		GitBranch,
		ArrowRight,
		Store,
		Bike,
		Truck,
		UserCheck,
		Clock,
		Route,
		CornerDownLeft,
		Save
	} from 'lucide-svelte';
	import { dispatchApi } from '../_lib/http';
	import { extractErrorMessage } from '../_lib/helpers';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import type { DispatchZone, ZoneSurgeStatus, DriverZoneViolation } from '../_lib/zones-types';

	let isBn = $derived(i18n.isBangla);
	let searchQuery = $state('');
	const sq = $derived(searchQuery.trim().toLowerCase());

	// ---- dispatch settings (automation + smart dispatch engine) ----
	interface DispatchSettingsPayload {
		zone_surge_automation_enabled?: boolean;
		cascade_enabled?: boolean;
		auto_3pl_fallback_enabled?: boolean;
		pre_assign_window_minutes?: number;
		short_hop_max_meters?: number;
		long_hop_min_meters?: number;
		return_trip_priority_enabled?: boolean;
		return_trip_bonus_score?: number;
	}

	let automationEnabled = $state(false);
	let automationLoading = $state(true);
	let automationSaving = $state(false);

	let cascadeEnabled = $state(true);
	let auto3plFallbackEnabled = $state(true);
	let preAssignWindowMinutes = $state(7);
	let shortHopMaxMeters = $state(200);
	let longHopMinMeters = $state(3000);
	let returnTripPriorityEnabled = $state(true);
	let returnTripBonusScore = $state(35);
	let smartDispatchSaving = $state(false);

	function parseBool(v: unknown, fallback: boolean): boolean {
		if (typeof v === 'boolean') return v;
		if (v === 'true' || v === 1) return true;
		if (v === 'false' || v === 0) return false;
		return fallback;
	}

	function parseNum(v: unknown, fallback: number): number {
		const n = Number(v);
		return Number.isFinite(n) ? n : fallback;
	}

	async function loadAutomation() {
		try {
			const res = await dispatchApi.get<DispatchSettingsPayload>('/admin/system-settings/dispatch');
			const d = res.data ?? {};
			automationEnabled = parseBool(d.zone_surge_automation_enabled, false);
			cascadeEnabled = parseBool(d.cascade_enabled, true);
			auto3plFallbackEnabled = parseBool(d.auto_3pl_fallback_enabled, true);
			preAssignWindowMinutes = Math.min(10, Math.max(5, parseNum(d.pre_assign_window_minutes, 7)));
			shortHopMaxMeters = Math.min(200, Math.max(150, parseNum(d.short_hop_max_meters, 200)));
			longHopMinMeters = Math.max(500, parseNum(d.long_hop_min_meters, 3000));
			returnTripPriorityEnabled = parseBool(d.return_trip_priority_enabled, true);
			returnTripBonusScore = Math.max(0, parseNum(d.return_trip_bonus_score, 35));
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_load_settings')));
		} finally {
			automationLoading = false;
		}
	}

	async function saveSmartDispatchSettings() {
		smartDispatchSaving = true;
		const preAssign = Math.min(10, Math.max(5, Math.round(Number(preAssignWindowMinutes) || 7)));
		const shortHop = Math.min(200, Math.max(150, Math.round(Number(shortHopMaxMeters) || 200)));
		const longHop = Math.max(500, Math.round(Number(longHopMinMeters) || 3000));
		const returnBonus = Math.max(0, Math.round(Number(returnTripBonusScore) || 35));

		preAssignWindowMinutes = preAssign;
		shortHopMaxMeters = shortHop;
		longHopMinMeters = longHop;
		returnTripBonusScore = returnBonus;

		try {
			await dispatchApi.put('/admin/system-settings/dispatch', {
				cascade_enabled: cascadeEnabled,
				auto_3pl_fallback_enabled: auto3plFallbackEnabled,
				pre_assign_window_minutes: preAssign,
				short_hop_max_meters: shortHop,
				long_hop_min_meters: longHop,
				return_trip_priority_enabled: returnTripPriorityEnabled,
				return_trip_bonus_score: returnBonus
			});
			toast.success('Smart Dispatch Engine settings saved');
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_save_settings')));
		} finally {
			smartDispatchSaving = false;
		}
	}

	async function toggleAutomation(next: boolean) {
		const prev = automationEnabled;
		automationEnabled = next;
		automationSaving = true;
		try {
			await dispatchApi.put('/admin/system-settings/dispatch', { zone_surge_automation_enabled: next });
			toast.success(
				next
					? t('ui_surge_assist_automation_turned_on')
					: t('ui_surge_assist_automation_turned_off')
			);
		} catch (err) {
			automationEnabled = prev;
			toast.error(extractErrorMessage(err, t('ui_failed_to_save_settings')));
		} finally {
			automationSaving = false;
		}
	}

	// ---- zones + surge status ----
	let zones = $state<DispatchZone[]>([]);
	let surgeStatus = $state<ZoneSurgeStatus[]>([]);
	let zonesLoading = $state(true);
	let zoneActionBusy = $state<string | null>(null);
	let surgeDurationInput = $state<Record<string, string>>({});

	let mergedZones = $derived(
		zones.map((z) => {
			const s = surgeStatus.find((x) => x.zone_id === z.id);
			return { ...z, surgeInfo: s };
		})
	);

	const filteredMergedZones = $derived(
		sq.length === 0
			? mergedZones
			: mergedZones.filter(
					(z) =>
						(z.id ?? '').toLowerCase().includes(sq) ||
						(z.name ?? '').toLowerCase().includes(sq) ||
						(z.surgeInfo?.reason ?? '').toLowerCase().includes(sq) ||
						(z.surgeInfo?.activated_by ?? '').toLowerCase().includes(sq) ||
						(z.surgeInfo?.is_active && 'surge active'.includes(sq))
				)
	);

	async function loadZones() {
		zonesLoading = true;
		try {
			const [zonesRes, surgeRes] = await Promise.all([
				dispatchApi.get<DispatchZone[]>('/admin/dispatch/zones'),
				dispatchApi.get<ZoneSurgeStatus[]>('/admin/dispatch/zones/surge-status')
			]);
			zones = zonesRes.data ?? [];
			surgeStatus = surgeRes.data ?? [];
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_load_zones')));
		} finally {
			zonesLoading = false;
		}
	}

	async function declareSurge(zoneId: string) {
		zoneActionBusy = zoneId;
		const raw = surgeDurationInput[zoneId]?.trim();
		const duration = raw ? parseInt(raw, 10) : undefined;
		try {
			await dispatchApi.post(`/admin/dispatch/zones/${zoneId}/surge`, {
				active: true,
				duration_minutes: duration && duration > 0 ? duration : undefined
			});
			toast.success(t('ui_surge_assist_declared'));
			await loadZones();
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_declare_surge')));
		} finally {
			zoneActionBusy = null;
		}
	}

	async function cancelSurge(zoneId: string) {
		zoneActionBusy = zoneId;
		try {
			await dispatchApi.post(`/admin/dispatch/zones/${zoneId}/surge`, { active: false });
			toast.success(t('ui_surge_assist_cancelled'));
			await loadZones();
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_cancel_surge')));
		} finally {
			zoneActionBusy = null;
		}
	}

	// ---- violations ----
	let violations = $state<DriverZoneViolation[]>([]);
	let violationsLoading = $state(true);
	let violationsOffset = $state(0);
	let violationsExhausted = $state(false);
	const VIOLATIONS_PAGE_SIZE = 20;

	async function loadViolations(reset = false) {
		if (reset) {
			violationsOffset = 0;
			violationsExhausted = false;
			violations = [];
		}
		violationsLoading = true;
		try {
			const res = await dispatchApi.get<DriverZoneViolation[]>(
				`/admin/dispatch/zone-violations?limit=${VIOLATIONS_PAGE_SIZE}&offset=${violationsOffset}`
			);
			const page = res.data ?? [];
			violations = [...violations, ...page];
			violationsOffset += page.length;
			if (page.length < VIOLATIONS_PAGE_SIZE) violationsExhausted = true;
		} catch (err) {
			toast.error(extractErrorMessage(err, t('ui_failed_to_load_violations')));
		} finally {
			violationsLoading = false;
		}
	}

	function relativeTime(iso: string): string {
		const diff = Date.now() - new Date(iso).getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return t('just_now');
		if (mins < 60) return t('ui_m_ago', { p0: mins });
		const hrs = Math.floor(mins / 60);
		if (hrs < 24) return t('ui_h_ago', { p0: hrs });
		const days = Math.floor(hrs / 24);
		return t('ui_d_ago', { p0: days });
	}

	function refreshAll() {
		void loadAutomation();
		void loadZones();
		void loadViolations(true);
	}

	onMount(() => {
		refreshAll();
	});
</script>

<svelte:head>
	<title>{t('ui_zone_surge_assist_control_kazi_admin')}</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border">
		<div>
			<button
				type="button"
				onclick={() => goto('/admin/dispatch')}
				class="inline-flex items-center gap-1 text-[11px] font-bold text-muted-foreground hover:text-primary dark:hover:text-indigo-300 cursor-pointer mb-1"
			>
				<ArrowLeft class="w-3.5 h-3.5" /> {t('ui_back_to_dispatch_center')}
			</button>
			<h1 class="text-2xl font-black text-foreground tracking-tight flex items-center gap-2.5">
				<ShieldAlert class="w-7 h-7 text-primary" />
				{t('ui_zone_surge_assist_control')}
			</h1>
			<p class="text-xs sm:text-sm text-muted-foreground mt-1">
				{t('ui_control_riders_working_areas_access_overri')}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={refreshAll} class="rounded-xl text-xs font-bold h-9 cursor-pointer w-fit">
			<RefreshCw class="w-3.5 h-3.5 mr-1.5" /> {t('refresh')}
		</Button>
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search zones by name or surge reason..."
		compact
		resultCount={filteredMergedZones.length}
		totalCount={mergedZones.length}
	/>

	<!-- Automation toggle -->
	<Card class="rounded-2xl border-border bg-card">
		<CardContent class="p-4">
			<div class="flex items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					{#if automationEnabled}
						<Zap class="w-5 h-5 text-emerald-500 shrink-0" />
					{:else}
						<ZapOff class="w-5 h-5 text-muted-foreground shrink-0" />
					{/if}
					<div>
						<h2 class="text-sm font-black text-foreground">
							{t('ui_zone_surge_automation')}
						</h2>
						<p class="text-[11px] text-muted-foreground mt-0.5">
							{t('ui_on_an_overloaded_zone_s_restriction_relaxe')}
						</p>
					</div>
				</div>
				{#if automationLoading}
					<Loader2 class="w-5 h-5 animate-spin text-muted-foreground shrink-0" />
				{:else}
					<Switch checked={automationEnabled} disabled={automationSaving} onCheckedChange={(v: boolean) => toggleAutomation(v)} />
				{/if}
			</div>
		</CardContent>
	</Card>

	<!-- Smart Dispatch Engine Configuration -->
	<Card id="smart-dispatch-engine" class="rounded-2xl border-border bg-card">
		<CardContent class="p-5 space-y-5">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-3 border-b border-border">
				<div class="flex items-start gap-2.5">
					<div class="w-9 h-9 rounded-xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
						<GitBranch class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-sm font-black text-foreground">Smart Dispatch Engine</h2>
						<p class="text-[11px] text-muted-foreground mt-0.5">
							Configure 4-tier fleet cascade, pre-assignment lookahead, vehicle distance thresholds, and cross-zone return priority.
						</p>
					</div>
				</div>
				<Button
					size="sm"
					disabled={automationLoading || smartDispatchSaving}
					onclick={saveSmartDispatchSettings}
					class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold h-9 px-4 cursor-pointer shrink-0"
				>
					{#if smartDispatchSaving}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						Saving...
					{:else}
						<Save class="w-3.5 h-3.5 mr-1.5" />
						Save Engine Rules
					{/if}
				</Button>
			</div>

			{#if automationLoading}
				<div class="py-8 text-center">
					<Loader2 class="w-5 h-5 animate-spin text-primary mx-auto" />
				</div>
			{:else}
				<!-- 4-Tier Cascade Visual Pipeline -->
				<div class="space-y-3">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<span class="text-xs font-black text-foreground uppercase tracking-wider">4-Tier Dispatch Cascade</span>
						<div class="flex flex-wrap items-center gap-4">
							<label class="inline-flex items-center gap-2 text-xs font-bold text-foreground cursor-pointer">
								<Switch bind:checked={cascadeEnabled} />
								<span>Cascade Enabled</span>
							</label>
							<label class="inline-flex items-center gap-2 text-xs font-bold text-foreground cursor-pointer">
								<Switch bind:checked={auto3plFallbackEnabled} disabled={!cascadeEnabled} />
								<span>Auto 3PL Fallback</span>
							</label>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 {!cascadeEnabled ? 'opacity-50' : ''}">
						<div class="relative p-3 rounded-xl border border-indigo-200 dark:border-indigo-800/80 bg-indigo-50/50 dark:bg-indigo-950/30">
							<div class="flex items-center justify-between">
								<span class="text-[10px] font-black uppercase text-indigo-600 dark:text-indigo-300">Tier 1</span>
								<Store class="w-4 h-4 text-indigo-600 dark:text-indigo-300" />
							</div>
							<p class="text-xs font-black text-foreground mt-1">1. Merchant Own</p>
							<p class="text-[10px] text-muted-foreground mt-0.5">Store-dedicated riders checked first</p>
							<ArrowRight class="hidden lg:block w-3.5 h-3.5 text-muted-foreground absolute -right-2.5 top-1/2 -translate-y-1/2 z-10 bg-card rounded-full" />
						</div>

						<div class="relative p-3 rounded-xl border border-emerald-200 dark:border-emerald-800/80 bg-emerald-50/50 dark:bg-emerald-950/30">
							<div class="flex items-center justify-between">
								<span class="text-[10px] font-black uppercase text-emerald-600 dark:text-emerald-300">Tier 2</span>
								<Bike class="w-4 h-4 text-emerald-600 dark:text-emerald-300" />
							</div>
							<p class="text-xs font-black text-foreground mt-1">2. KAZI System</p>
							<p class="text-[10px] text-muted-foreground mt-0.5">Free & pre-assignable platform fleet</p>
							<ArrowRight class="hidden lg:block w-3.5 h-3.5 text-muted-foreground absolute -right-2.5 top-1/2 -translate-y-1/2 z-10 bg-card rounded-full" />
						</div>

						<div class="relative p-3 rounded-xl border border-amber-200 dark:border-amber-800/80 bg-amber-50/50 dark:bg-amber-950/30 {!auto3plFallbackEnabled ? 'opacity-50' : ''}">
							<div class="flex items-center justify-between">
								<span class="text-[10px] font-black uppercase text-amber-600 dark:text-amber-300">Tier 3</span>
								<Truck class="w-4 h-4 text-amber-600 dark:text-amber-300" />
							</div>
							<p class="text-xs font-black text-foreground mt-1">3. 3PL / API</p>
							<p class="text-[10px] text-muted-foreground mt-0.5">External courier partner fallback</p>
							<ArrowRight class="hidden lg:block w-3.5 h-3.5 text-muted-foreground absolute -right-2.5 top-1/2 -translate-y-1/2 z-10 bg-card rounded-full" />
						</div>

						<div class="p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/60 dark:bg-slate-900/40">
							<div class="flex items-center justify-between">
								<span class="text-[10px] font-black uppercase text-slate-500">Tier 4</span>
								<UserCheck class="w-4 h-4 text-slate-500" />
							</div>
							<p class="text-xs font-black text-foreground mt-1">4. Admin Fallback</p>
							<p class="text-[10px] text-muted-foreground mt-0.5">Flagged for manual dispatcher action</p>
						</div>
					</div>
				</div>

				<!-- Rules Grid -->
				<div class="grid grid-cols-1 md:grid-cols-3 gap-3.5">
					<!-- Pre-Assignment Window -->
					<div class="p-3.5 rounded-xl border border-border bg-muted/30 space-y-2.5">
						<div class="flex items-center justify-between gap-2">
							<label for="pre-assign-slider" class="text-xs font-bold text-foreground inline-flex items-center gap-1.5">
								<Clock class="w-3.5 h-3.5 text-primary" />
								Pre-Assignment Window
							</label>
							<span class="px-2 py-0.5 rounded-md bg-primary/10 text-primary text-xs font-mono font-black">
								{preAssignWindowMinutes} min
							</span>
						</div>
						<input
							id="pre-assign-slider"
							type="range"
							min="5"
							max="10"
							step="1"
							bind:value={preAssignWindowMinutes}
							class="w-full accent-primary cursor-pointer"
						/>
						<div class="flex items-center justify-between text-[10px] text-muted-foreground font-mono">
							<span>5 min</span>
							<span>Default: 7 min</span>
							<span>10 min</span>
						</div>
						<p class="text-[10px] text-muted-foreground">
							Busy riders finishing a dropoff within this ETA window become eligible for next-job pre-assignment.
						</p>
					</div>

					<!-- Vehicle Distance Thresholds -->
					<div class="p-3.5 rounded-xl border border-border bg-muted/30 space-y-2.5">
						<div class="text-xs font-bold text-foreground inline-flex items-center gap-1.5">
							<Route class="w-3.5 h-3.5 text-primary" />
							Vehicle Distance Thresholds
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div>
								<label for="short-hop-m" class="block text-[10px] font-bold text-muted-foreground mb-1">
									Short-Hop (150-200m)
								</label>
								<input
									id="short-hop-m"
									type="number"
									min="150"
									max="200"
									step="10"
									bind:value={shortHopMaxMeters}
									class="h-8 w-full px-2.5 rounded-lg border border-border bg-card text-xs font-mono font-bold text-foreground"
								/>
							</div>
							<div>
								<label for="long-hop-m" class="block text-[10px] font-bold text-muted-foreground mb-1">
									Long-Hop (meters)
								</label>
								<input
									id="long-hop-m"
									type="number"
									min="500"
									max="25000"
									step="100"
									bind:value={longHopMinMeters}
									class="h-8 w-full px-2.5 rounded-lg border border-border bg-card text-xs font-mono font-bold text-foreground"
								/>
							</div>
						</div>
						<p class="text-[10px] text-muted-foreground">
							Short-hop favors bicycles/EV bikes; long-hop favors motorcycles & cars.
						</p>
					</div>

					<!-- Cross-Zone Return Priority -->
					<div class="p-3.5 rounded-xl border border-border bg-muted/30 space-y-2.5">
						<div class="flex items-center justify-between gap-2">
							<span class="text-xs font-bold text-foreground inline-flex items-center gap-1.5">
								<CornerDownLeft class="w-3.5 h-3.5 text-indigo-600" />
								Cross-Zone Return Priority
							</span>
							<Switch bind:checked={returnTripPriorityEnabled} />
						</div>
						<div>
							<label for="return-bonus" class="block text-[10px] font-bold text-muted-foreground mb-1">
								Return-Home Bonus Score
							</label>
							<input
								id="return-bonus"
								type="number"
								min="0"
								max="200"
								step="5"
								disabled={!returnTripPriorityEnabled}
								bind:value={returnTripBonusScore}
								class="h-8 w-full px-2.5 rounded-lg border border-border bg-card text-xs font-mono font-bold text-foreground disabled:opacity-50"
							/>
						</div>
						<p class="text-[10px] text-muted-foreground">
							Boosts score for out-of-zone riders whose next dropoff brings them back toward their Home Zone.
						</p>
					</div>
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Zone list + surge status -->
	<Card class="rounded-2xl border-border bg-card">
		<CardContent class="p-4 space-y-3">
			<h2 class="text-sm font-black text-foreground">{t('ui_zones')}</h2>
			{#if zonesLoading}
				<div class="py-10 text-center"><Loader2 class="w-6 h-6 animate-spin text-primary mx-auto" /></div>
			{:else if filteredMergedZones.length === 0}
				<div class="py-6 text-center space-y-2">
					<p class="text-xs text-muted-foreground">
						{sq.length > 0 ? 'No matching zones found' : t('ui_no_zones_found')}
					</p>
					{#if sq.length > 0}
						<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold h-8" onclick={() => (searchQuery = '')}>
							Clear search
						</Button>
					{/if}
				</div>
			{:else}
				<div class="space-y-2">
					{#each filteredMergedZones as z (z.id)}
						{@const surging = z.surgeInfo?.is_active}
						<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-xl border border-border bg-muted/40">
							<div class="min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="text-xs font-black text-foreground">{z.name}</span>
									<span class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-card border border-border text-muted-foreground">
										{t('ui_riders_3', { p0: z.assigned_drivers })}
									</span>
									{#if surging}
										<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-amber-100 text-amber-800 border border-amber-300 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800">
											{t('ui_surge_assist_active')}
											{z.surgeInfo?.activated_by === 'system' ? (t('ui_auto')) : t('ui_manual')}
										</span>
									{/if}
								</div>
								{#if surging}
									<p class="text-[10px] text-muted-foreground mt-1">
										{z.surgeInfo?.reason ?? ''}
										{z.surgeInfo?.expires_at
											? ` · ${t('ui_expires')} ${new Date(z.surgeInfo.expires_at).toLocaleTimeString(isBn ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' })}`
											: ` · ${t('ui_no_expiry')}`}
									</p>
								{/if}
							</div>
							<div class="flex items-center gap-1.5 shrink-0">
								{#if surging}
									<button
										type="button"
										onclick={() => cancelSurge(z.id)}
										disabled={zoneActionBusy === z.id}
										class="h-8 px-3 rounded-lg text-[11px] font-bold border border-rose-300 bg-rose-50 text-rose-700 hover:bg-rose-100 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800 cursor-pointer disabled:opacity-60 inline-flex items-center gap-1"
									>
										{#if zoneActionBusy === z.id}<Loader2 class="w-3 h-3 animate-spin" />{/if}
										{t('ui_cancel_surge')}
									</button>
								{:else}
									<input
										type="number"
										min="1"
										placeholder={t('ui_minutes')}
										bind:value={surgeDurationInput[z.id]}
										class="h-8 w-20 px-2 rounded-lg border border-border bg-card text-[11px]"
									/>
									<button
										type="button"
										onclick={() => declareSurge(z.id)}
										disabled={zoneActionBusy === z.id}
										class="h-8 px-3 rounded-lg text-[11px] font-black bg-primary hover:bg-primary/90 text-white cursor-pointer disabled:opacity-60 inline-flex items-center gap-1"
									>
										{#if zoneActionBusy === z.id}<Loader2 class="w-3 h-3 animate-spin" />{/if}
										{t('ui_declare_surge')}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Violations review -->
	<Card class="rounded-2xl border-border bg-card">
		<CardContent class="p-4 space-y-3">
			<h2 class="text-sm font-black text-foreground flex items-center gap-1.5">
				<AlertTriangle class="w-4 h-4 text-amber-500" />
				{t('ui_zone_violations_review')}
			</h2>
			{#if violationsLoading && violations.length === 0}
				<div class="py-10 text-center"><Loader2 class="w-6 h-6 animate-spin text-primary mx-auto" /></div>
			{:else if violations.length === 0}
				<p class="text-xs text-muted-foreground py-6 text-center">{t('ui_no_violations_found')}</p>
			{:else}
				<div class="space-y-1.5 max-h-96 overflow-y-auto pr-1">
					{#each violations as v (v.id)}
						<div class="flex items-center justify-between gap-2 p-2.5 rounded-lg border border-border bg-muted/40 text-[11px]">
							<div class="min-w-0">
								<span class="font-bold text-foreground">{v.driver_name}</span>
								{#if v.driver_phone}<span class="text-muted-foreground"> · {v.driver_phone}</span>{/if}
								<p class="text-muted-foreground">
									{v.nearest_zone_name
										? `Nearest zone: ${v.nearest_zone_name} (${(v.distance_km_outside ?? 0).toFixed(1)} km outside)`
										: t('ui_no_assigned_zone')}
								</p>
							</div>
							<div class="text-right shrink-0">
								<p class="text-muted-foreground">{relativeTime(v.detected_at)}</p>
								{#if v.reviewed}
									<span class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400">{t('ui_reviewed')}</span>
								{/if}
							</div>
						</div>
					{/each}
				</div>
				{#if !violationsExhausted}
					<Button
						variant="outline"
						size="sm"
						onclick={() => loadViolations(false)}
						disabled={violationsLoading}
						class="w-full rounded-xl text-xs font-bold h-9 cursor-pointer "
					>
						{#if violationsLoading}<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />{/if}
						{t('act_load_more')}
					</Button>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>
