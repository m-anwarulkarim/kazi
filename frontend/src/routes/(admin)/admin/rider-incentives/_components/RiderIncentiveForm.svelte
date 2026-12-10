<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Trophy,
		Target,
		Clock,
		Calendar,
		MapPin,
		Star
	} from 'lucide-svelte';

	export interface IncentiveRuleData {
		id?: string;
		name: string;
		description?: string;
		city_id?: string;
		city_name?: string;
		incentive_type: string;
		target_value: number;
		bonus_amount: number; // in paisa
		currency?: string;
		period: 'daily' | 'weekly' | 'monthly';
		peak_start_hour?: number;
		peak_end_hour?: number;
		min_rating?: number;
		zone_id?: string;
		is_active: boolean;
		starts_at?: string;
		ends_at?: string;
	}

	let {
		mode = 'create',
		initial = null,
		saving = false,
		onSave
	}: {
		mode?: 'create' | 'edit';
		initial?: IncentiveRuleData | null;
		saving?: boolean;
		onSave: (payload: Record<string, any>) => Promise<void> | void;
	} = $props();

	const INCENTIVE_TYPES = [
		{ value: 'delivery_count', label: 'Delivery Target' },
		{ value: 'peak_hour', label: 'Peak Hour Boost' },
		{ value: 'earnings_target', label: 'Earnings Goal' },
		{ value: 'streak', label: 'Streak Bonus' },
		{ value: 'rating_bonus', label: 'Rating Streak' }
	];

	let name = $state('');
	let description = $state('');
	let incentiveType = $state('delivery_count');
	let period = $state<'daily' | 'weekly' | 'monthly'>('daily');
	let targetValue = $state(10);
	let bonusAmountMajor = $state(250);
	let peakStartHour = $state(18);
	let peakEndHour = $state(22);
	let minRating = $state(4.8);
	let cityId = $state('');
	let zoneId = $state('');
	let currency = $state(country.currencyCode || 'BDT');
	let startsAt = $state('');
	let endsAt = $state('');
	let isActive = $state(true);

	$effect(() => {
		if (initial) {
			name = initial.name || '';
			description = initial.description || '';
			incentiveType = initial.incentive_type || 'delivery_count';
			period = initial.period || 'daily';
			targetValue = initial.target_value ?? 10;
			bonusAmountMajor = Math.round((initial.bonus_amount ?? 0) / 100);
			peakStartHour = initial.peak_start_hour ?? 18;
			peakEndHour = initial.peak_end_hour ?? 22;
			minRating = initial.min_rating ?? 4.8;
			cityId = initial.city_id || '';
			zoneId = initial.zone_id || '';
			currency = initial.currency || country.currencyCode || 'BDT';
			startsAt = initial.starts_at ? initial.starts_at.slice(0, 10) : '';
			endsAt = initial.ends_at ? initial.ends_at.slice(0, 10) : '';
			isActive = initial.is_active !== false;
		}
	});

	function formatHour(h?: number): string {
		if (h == null || Number.isNaN(h)) return '';
		const normalized = ((Math.floor(h) % 24) + 24) % 24;
		const suffix = normalized >= 12 ? 'PM' : 'AM';
		const h12 = normalized % 12 === 0 ? 12 : normalized % 12;
		return `${h12}:00 ${suffix}`;
	}

	const typeLabel = $derived(
		INCENTIVE_TYPES.find((item) => item.value === incentiveType)?.label || incentiveType
	);

	async function handleSubmit() {
		if (!name.trim()) {
			toast.error('Please enter a challenge title');
			return;
		}
		if (Number(targetValue) <= 0) {
			toast.error('Target value must be greater than 0');
			return;
		}
		if (Number(bonusAmountMajor) <= 0) {
			toast.error('Bonus amount must be greater than 0');
			return;
		}

		const payload: Record<string, any> = {
			name: name.trim(),
			description: description.trim() ? description.trim() : null,
			incentive_type: incentiveType,
			target_value: Number(targetValue),
			bonus_amount: Math.round(Number(bonusAmountMajor) * 100),
			currency: currency.trim() || country.currencyCode || 'BDT',
			period,
			is_active: isActive
		};

		if (incentiveType === 'peak_hour') {
			payload.peak_start_hour = Number(peakStartHour);
			payload.peak_end_hour = Number(peakEndHour);
		}
		if (incentiveType === 'rating_bonus') {
			payload.min_rating = Number(minRating);
		}
		if (cityId.trim()) {
			payload.city_id = cityId.trim();
		}
		if (zoneId.trim()) {
			payload.zone_id = zoneId.trim();
		}
		if (startsAt) {
			payload.starts_at = new Date(startsAt).toISOString();
		}
		if (endsAt) {
			payload.ends_at = new Date(endsAt).toISOString();
		}

		await onSave(payload);
	}

	const selectCls =
		'w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm font-semibold focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5';
</script>

<EntityFormLayout
	title={mode === 'edit' ? `Edit Incentive: ${initial?.name || ''}` : 'Create Rider Incentive'}
	subtitle="Configure automated performance quests, bonus payouts, peak windows, and schedule limits."
	backHref="/admin/rider-incentives"
	backLabel="Back to Rider Incentives"
	submitLabel={mode === 'edit' ? 'Update Incentive' : 'Create Incentive'}
	{saving}
	formId="rider-incentive-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Challenge Info -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 flex items-center justify-center shrink-0">
					<Trophy class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Challenge Overview</h2>
					<p class="text-xs text-slate-500">Title and rider-facing instructions for this incentive quest.</p>
				</div>
			</div>

			<div>
				<label for="inc-name" class={labelCls}>
					Title <span class="text-rose-500">*</span>
				</label>
				<Input
					id="inc-name"
					type="text"
					required
					bind:value={name}
					placeholder="e.g. Friday Evening Mega Quest"
					class="rounded-xl h-10 text-sm"
				/>
			</div>

			<div>
				<label for="inc-desc" class={labelCls}>Description</label>
				<textarea
					id="inc-desc"
					rows="3"
					bind:value={description}
					placeholder="Short description visible to riders explaining how to qualify..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</div>

		<!-- Rules & Reward Target -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Target class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Target & Reward Configuration</h2>
					<p class="text-xs text-slate-500">Define the incentive metric, reset cadence, goal threshold, and bonus payout.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="inc-type" class={labelCls}>
						Incentive Type <span class="text-rose-500">*</span>
					</label>
					<select id="inc-type" bind:value={incentiveType} class={selectCls}>
						{#each INCENTIVE_TYPES as item (item.value)}
							<option value={item.value}>{item.label}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="inc-period" class={labelCls}>
						Recurrence Period <span class="text-rose-500">*</span>
					</label>
					<select id="inc-period" bind:value={period} class={selectCls}>
						<option value="daily">Daily (resets at midnight)</option>
						<option value="weekly">Weekly (resets Sunday)</option>
						<option value="monthly">Monthly</option>
					</select>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="inc-target" class={labelCls}>
						{incentiveType === 'earnings_target' ? 'Target Earnings' : 'Target Trips / Deliveries'}
						<span class="text-rose-500">*</span>
					</label>
					<div class="relative">
						<Input
							id="inc-target"
							type="number"
							min="1"
							required
							bind:value={targetValue}
							class="rounded-xl h-10 text-sm font-mono font-bold pr-16"
						/>
						<span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-slate-400">
							{incentiveType === 'earnings_target' ? currency : 'trips'}
						</span>
					</div>
				</div>

				<div>
					<label for="inc-bonus" class={labelCls}>
						Bonus Amount ({currency}) <span class="text-rose-500">*</span>
					</label>
					<div class="relative">
						<Input
							id="inc-bonus"
							type="number"
							min="1"
							step="1"
							required
							bind:value={bonusAmountMajor}
							class="rounded-xl h-10 text-sm font-mono font-bold pl-9 text-emerald-600"
						/>
						<span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-bold text-emerald-600">
							{country.currencySymbol}
						</span>
					</div>
				</div>
			</div>

			{#if incentiveType === 'peak_hour'}
				<div class="p-4 bg-amber-50/70 dark:bg-amber-950/20 rounded-2xl border border-amber-200/80 dark:border-amber-800/40 space-y-3">
					<div class="flex items-center gap-1.5 text-xs font-bold text-amber-800 dark:text-amber-300">
						<Clock class="w-4 h-4 text-amber-600" />
						<span>Peak Hour Window (24-Hour Format)</span>
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div>
							<label for="inc-peak-start" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								Start Hour (0–23)
							</label>
							<Input
								id="inc-peak-start"
								type="number"
								min="0"
								max="23"
								bind:value={peakStartHour}
								class="rounded-xl h-9 text-xs font-mono bg-white dark:bg-slate-900"
							/>
							<span class="text-[11px] text-slate-500 font-mono mt-1 inline-block">
								= {formatHour(peakStartHour)}
							</span>
						</div>
						<div>
							<label for="inc-peak-end" class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
								End Hour (0–23)
							</label>
							<Input
								id="inc-peak-end"
								type="number"
								min="0"
								max="23"
								bind:value={peakEndHour}
								class="rounded-xl h-9 text-xs font-mono bg-white dark:bg-slate-900"
							/>
							<span class="text-[11px] text-slate-500 font-mono mt-1 inline-block">
								= {formatHour(peakEndHour)}
							</span>
						</div>
					</div>
				</div>
			{/if}

			{#if incentiveType === 'rating_bonus'}
				<div class="p-4 bg-indigo-50/60 dark:bg-indigo-950/20 rounded-2xl border border-indigo-200/80 dark:border-indigo-800/40 space-y-2 max-w-xs">
					<div class="flex items-center gap-1.5 text-xs font-bold text-indigo-800 dark:text-indigo-300">
						<Star class="w-4 h-4 text-indigo-600" />
						<span>Minimum Rating Requirement</span>
					</div>
					<Input
						id="inc-min-rating"
						type="number"
						min="1"
						max="5"
						step="0.1"
						bind:value={minRating}
						class="rounded-xl h-9 text-xs font-mono bg-white dark:bg-slate-900"
					/>
				</div>
			{/if}
		</div>

		<!-- Geography & Validity Dates -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-600 flex items-center justify-center shrink-0">
					<MapPin class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Geography & Schedule</h2>
					<p class="text-xs text-slate-500">Optional zone/city targeting, currency, and active date range.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div>
					<label for="inc-city" class={labelCls}>City ID (Optional)</label>
					<Input
						id="inc-city"
						type="text"
						bind:value={cityId}
						placeholder="All cities"
						class="rounded-xl h-10 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="inc-zone" class={labelCls}>Zone ID (Optional)</label>
					<Input
						id="inc-zone"
						type="text"
						bind:value={zoneId}
						placeholder="All zones"
						class="rounded-xl h-10 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="inc-currency" class={labelCls}>Currency</label>
					<select id="inc-currency" bind:value={currency} class={selectCls}>
						{#each country.countries.length ? country.countries : [{ code: 'BD', name: 'Bangladesh', currency_code: 'BDT' }, { code: 'GB', name: 'United Kingdom', currency_code: 'GBP' }, { code: 'US', name: 'United States', currency_code: 'USD' }] as c (c.code)}
							<option value={c.currency_code}>{c.currency_code} ({c.name})</option>
						{/each}
					</select>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="inc-start" class={labelCls}>Start Date</label>
					<div class="relative">
						<Calendar class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						<Input
							id="inc-start"
							type="date"
							bind:value={startsAt}
							class="rounded-xl h-10 text-sm pl-9"
						/>
					</div>
				</div>

				<div>
					<label for="inc-end" class={labelCls}>End Date</label>
					<div class="relative">
						<Calendar class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						<Input
							id="inc-end"
							type="date"
							bind:value={endsAt}
							class="rounded-xl h-10 text-sm pl-9"
						/>
					</div>
				</div>
			</div>
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Activation Status -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<h3 class="text-sm font-black text-slate-900 dark:text-white">Campaign Status</h3>

			<div class="flex items-center justify-between gap-3 p-3.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Active Immediately</p>
					<p class="text-[11px] text-slate-500">Make live for all eligible drivers.</p>
				</div>
				<Switch bind:checked={isActive} />
			</div>
		</div>

		<!-- Quest Summary -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Quest Summary</h3>
				<Badge class={isActive ? 'bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold' : 'bg-slate-100 text-slate-600 text-[10px] font-bold'}>
					{isActive ? 'Active' : 'Paused'}
				</Badge>
			</div>

			<div class="space-y-2 text-xs">
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Type</span>
					<span class="font-bold text-slate-900 dark:text-white">{typeLabel}</span>
				</div>
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Recurrence</span>
					<span class="font-bold uppercase text-slate-800 dark:text-slate-200">{period}</span>
				</div>
				<div class="flex items-center justify-between py-1 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Target Goal</span>
					<span class="font-mono font-bold text-slate-900 dark:text-white">
						{targetValue} {incentiveType === 'earnings_target' ? currency : 'trips'}
					</span>
				</div>
				<div class="flex items-center justify-between py-1">
					<span class="text-slate-500">Reward Bonus</span>
					<span class="font-mono font-bold text-emerald-600">
						{formatCurrency(Number(bonusAmountMajor || 0), country.current)}
					</span>
				</div>
			</div>
		</div>
	{/snippet}
</EntityFormLayout>
