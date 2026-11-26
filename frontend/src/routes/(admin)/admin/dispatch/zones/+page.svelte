<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { ArrowLeft, ShieldAlert, Loader2, Zap, ZapOff, RefreshCw, AlertTriangle } from 'lucide-svelte';
	import { dispatchApi } from '../_lib/http';
	import { extractErrorMessage } from '../_lib/helpers';
	import type { DispatchZone, ZoneSurgeStatus, DriverZoneViolation } from '../_lib/zones-types';

	let isBn = $derived(i18n.isBangla);

	// ---- automation toggle ----
	let automationEnabled = $state(false);
	let automationLoading = $state(true);
	let automationSaving = $state(false);

	async function loadAutomation() {
		try {
			const res = await dispatchApi.get<{ zone_surge_automation_enabled: boolean }>('/admin/system-settings/dispatch');
			automationEnabled = Boolean(res.data?.zone_surge_automation_enabled);
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'সেটিংস লোড করা যায়নি' : 'Failed to load settings'));
		} finally {
			automationLoading = false;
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
					? isBn
						? 'সার্জ-অ্যাসিস্ট অটোমেশন চালু হয়েছে'
						: 'Surge-assist automation turned on'
					: isBn
						? 'সার্জ-অ্যাসিস্ট অটোমেশন বন্ধ হয়েছে'
						: 'Surge-assist automation turned off'
			);
		} catch (err) {
			automationEnabled = prev;
			toast.error(extractErrorMessage(err, isBn ? 'সেটিংস সেভ করা যায়নি' : 'Failed to save settings'));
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
			toast.error(extractErrorMessage(err, isBn ? 'জোন লোড করা যায়নি' : 'Failed to load zones'));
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
			toast.success(isBn ? 'সার্জ-অ্যাসিস্ট ঘোষণা করা হয়েছে' : 'Surge-assist declared');
			await loadZones();
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'সার্জ ঘোষণা করা যায়নি' : 'Failed to declare surge'));
		} finally {
			zoneActionBusy = null;
		}
	}

	async function cancelSurge(zoneId: string) {
		zoneActionBusy = zoneId;
		try {
			await dispatchApi.post(`/admin/dispatch/zones/${zoneId}/surge`, { active: false });
			toast.success(isBn ? 'সার্জ-অ্যাসিস্ট বাতিল হয়েছে' : 'Surge-assist cancelled');
			await loadZones();
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'সার্জ বাতিল করা যায়নি' : 'Failed to cancel surge'));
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
			toast.error(extractErrorMessage(err, isBn ? 'ভায়োলেশন লোড করা যায়নি' : 'Failed to load violations'));
		} finally {
			violationsLoading = false;
		}
	}

	function relativeTime(iso: string): string {
		const diff = Date.now() - new Date(iso).getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return isBn ? 'এইমাত্র' : 'just now';
		if (mins < 60) return isBn ? `${mins} মিনিট আগে` : `${mins}m ago`;
		const hrs = Math.floor(mins / 60);
		if (hrs < 24) return isBn ? `${hrs} ঘন্টা আগে` : `${hrs}h ago`;
		const days = Math.floor(hrs / 24);
		return isBn ? `${days} দিন আগে` : `${days}d ago`;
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
	<title>{isBn ? 'জোন ও সার্জ-অ্যাসিস্ট কন্ট্রোল — KAZI অ্যাডমিন' : 'Zone & Surge-Assist Control — KAZI Admin'}</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800">
		<div>
			<button
				type="button"
				onclick={() => goto('/admin/dispatch')}
				class="inline-flex items-center gap-1 text-[11px] font-bold text-slate-500 dark:text-slate-400 hover:text-[#5B4DFF] dark:hover:text-indigo-300 cursor-pointer mb-1"
			>
				<ArrowLeft class="w-3.5 h-3.5" /> {isBn ? 'ডিসপ্যাচ সেন্টারে ফিরুন' : 'Back to Dispatch Center'}
			</button>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<ShieldAlert class="w-7 h-7 text-[#5B4DFF]" />
				{isBn ? 'জোন ও সার্জ-অ্যাসিস্ট কন্ট্রোল' : 'Zone & Surge-Assist Control'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				{isBn
					? 'রাইডারের কাজের এলাকা, ছাড় এবং চাপ বেশি হলে জোন শিথিল করার নিয়ন্ত্রণ।'
					: "Control riders' working areas, access overrides, and demand-surge zone relaxation."}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={refreshAll} class="rounded-xl text-xs font-bold h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 w-fit">
			<RefreshCw class="w-3.5 h-3.5 mr-1.5" /> {isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<!-- Automation toggle -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900">
		<CardContent class="p-4">
			<div class="flex items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					{#if automationEnabled}
						<Zap class="w-5 h-5 text-emerald-500 shrink-0" />
					{:else}
						<ZapOff class="w-5 h-5 text-slate-400 shrink-0" />
					{/if}
					<div>
						<h2 class="text-sm font-black text-slate-900 dark:text-white">
							{isBn ? 'জোন সার্জ অটোমেশন' : 'Zone Surge Automation'}
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
							{isBn
								? 'ON — চাপ বেশি হলে জোন-নিষেধাজ্ঞা নিজে থেকেই শিথিল হবে। OFF — শুধু নোটিফিকেশন যাবে, ম্যানুয়ালি ঘোষণা করতে হবে।'
								: 'ON — an overloaded zone’s restriction relaxes automatically. OFF — admins get a notification instead and must declare it manually.'}
						</p>
					</div>
				</div>
				{#if automationLoading}
					<Loader2 class="w-5 h-5 animate-spin text-slate-400 shrink-0" />
				{:else}
					<Switch checked={automationEnabled} disabled={automationSaving} onCheckedChange={(v: boolean) => toggleAutomation(v)} />
				{/if}
			</div>
		</CardContent>
	</Card>

	<!-- Zone list + surge status -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900">
		<CardContent class="p-4 space-y-3">
			<h2 class="text-sm font-black text-slate-900 dark:text-white">{isBn ? 'জোনসমূহ' : 'Zones'}</h2>
			{#if zonesLoading}
				<div class="py-10 text-center"><Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF] mx-auto" /></div>
			{:else if mergedZones.length === 0}
				<p class="text-xs text-slate-500 dark:text-slate-400 py-6 text-center">{isBn ? 'কোনো জোন পাওয়া যায়নি' : 'No zones found'}</p>
			{:else}
				<div class="space-y-2">
					{#each mergedZones as z (z.id)}
						{@const surging = z.surgeInfo?.is_active}
						<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60">
							<div class="min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="text-xs font-black text-slate-900 dark:text-white">{z.name}</span>
									<span class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300">
										{isBn ? `${z.assigned_drivers} জন রাইডার` : `${z.assigned_drivers} riders`}
									</span>
									{#if surging}
										<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-amber-100 text-amber-800 border border-amber-300 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800">
											{isBn ? 'সার্জ-অ্যাসিস্ট সক্রিয়' : 'Surge-assist active'}
											{z.surgeInfo?.activated_by === 'system' ? (isBn ? ' (অটো)' : ' (auto)') : isBn ? ' (ম্যানুয়াল)' : ' (manual)'}
										</span>
									{/if}
								</div>
								{#if surging}
									<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-1">
										{z.surgeInfo?.reason ?? ''}
										{z.surgeInfo?.expires_at
											? ` · ${isBn ? 'মেয়াদ শেষ' : 'expires'} ${new Date(z.surgeInfo.expires_at).toLocaleTimeString(isBn ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' })}`
											: ` · ${isBn ? 'মেয়াদহীন' : 'no expiry'}`}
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
										{isBn ? 'সার্জ বাতিল' : 'Cancel surge'}
									</button>
								{:else}
									<input
										type="number"
										min="1"
										placeholder={isBn ? 'মিনিট' : 'minutes'}
										bind:value={surgeDurationInput[z.id]}
										class="h-8 w-20 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-[11px]"
									/>
									<button
										type="button"
										onclick={() => declareSurge(z.id)}
										disabled={zoneActionBusy === z.id}
										class="h-8 px-3 rounded-lg text-[11px] font-black bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer disabled:opacity-60 inline-flex items-center gap-1"
									>
										{#if zoneActionBusy === z.id}<Loader2 class="w-3 h-3 animate-spin" />{/if}
										{isBn ? 'সার্জ ঘোষণা' : 'Declare surge'}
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
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900">
		<CardContent class="p-4 space-y-3">
			<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-1.5">
				<AlertTriangle class="w-4 h-4 text-amber-500" />
				{isBn ? 'জোন ভায়োলেশন রিভিউ' : 'Zone Violations Review'}
			</h2>
			{#if violationsLoading && violations.length === 0}
				<div class="py-10 text-center"><Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF] mx-auto" /></div>
			{:else if violations.length === 0}
				<p class="text-xs text-slate-500 dark:text-slate-400 py-6 text-center">{isBn ? 'কোনো ভায়োলেশন পাওয়া যায়নি' : 'No violations found'}</p>
			{:else}
				<div class="space-y-1.5 max-h-96 overflow-y-auto pr-1">
					{#each violations as v (v.id)}
						<div class="flex items-center justify-between gap-2 p-2.5 rounded-lg border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 text-[11px]">
							<div class="min-w-0">
								<span class="font-bold text-slate-800 dark:text-slate-200">{v.driver_name}</span>
								{#if v.driver_phone}<span class="text-slate-400"> · {v.driver_phone}</span>{/if}
								<p class="text-slate-500 dark:text-slate-400">
									{v.nearest_zone_name
										? isBn
											? `নিকটতম জোন: ${v.nearest_zone_name} (${(v.distance_km_outside ?? 0).toFixed(1)} কিমি বাইরে)`
											: `Nearest zone: ${v.nearest_zone_name} (${(v.distance_km_outside ?? 0).toFixed(1)} km outside)`
										: isBn
											? 'কোনো অ্যাসাইন করা জোন নেই'
											: 'No assigned zone'}
								</p>
							</div>
							<div class="text-right shrink-0">
								<p class="text-slate-400">{relativeTime(v.detected_at)}</p>
								{#if v.reviewed}
									<span class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400">{isBn ? 'রিভিউ হয়েছে' : 'Reviewed'}</span>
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
						class="w-full rounded-xl text-xs font-bold h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
					>
						{#if violationsLoading}<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />{/if}
						{isBn ? 'আরও দেখুন' : 'Load more'}
					</Button>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>
