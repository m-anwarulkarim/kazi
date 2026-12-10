<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { BadgeDollarSign, Calendar, SlidersHorizontal, Target } from 'lucide-svelte';
	import type { CommissionRule, RuleTargets } from '../types';
	import { toDateTimeLocal } from '../helpers';

	let {
		mode,
		initialRule = null,
		targets,
		saving = false,
		onSave
	}: {
		mode: 'create' | 'edit';
		initialRule?: CommissionRule | null;
		targets: RuleTargets;
		saving?: boolean;
		onSave: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	const initialRuleType = (
		initialRule && ['global', 'zone', 'merchant', 'category'].includes(initialRule.rule_type)
			? initialRule.rule_type
			: 'global'
	) as 'global' | 'zone' | 'merchant' | 'category';

	const hadScheduleOnEdit = Boolean(initialRule?.starts_at || initialRule?.ends_at);

	let name = $state(initialRule?.name ?? '');
	let ruleType = $state<'global' | 'zone' | 'merchant' | 'category'>(initialRuleType);
	let zoneId = $state(initialRule?.zone_id ?? '');
	let merchantId = $state(initialRule?.merchant_id ?? '');
	let categoryId = $state(initialRule?.category_id ?? '');
	let commissionPct = $state<number>(Number(initialRule?.commission_pct ?? 15));
	let serviceFeeAmount = $state<number>(
		Number((((initialRule?.service_fee ?? 0) as number) / 100).toFixed(2))
	);
	let minOrderAmount = $state<number>(
		Number((((initialRule?.min_order ?? 0) as number) / 100).toFixed(2))
	);
	let priority = $state<number>(Number(initialRule?.priority ?? 10));
	let startsAt = $state(toDateTimeLocal(initialRule?.starts_at));
	let endsAt = $state(toDateTimeLocal(initialRule?.ends_at));
	let isActive = $state(initialRule ? Boolean(initialRule.is_active) : true);

	async function handleSubmit() {
		const trimmedName = name.trim();
		if (!trimmedName) {
			toast.error('Rule name is required');
			return;
		}
		if (ruleType === 'zone' && !zoneId) {
			toast.error('Please select a target zone');
			return;
		}
		if (ruleType === 'merchant' && !merchantId) {
			toast.error('Please select a target merchant');
			return;
		}
		if (ruleType === 'category' && !categoryId) {
			toast.error('Please select a target category');
			return;
		}

		const pct = Number(commissionPct);
		if (!Number.isFinite(pct) || pct < 0 || pct > 100) {
			toast.error('Commission rate must be between 0 and 100');
			return;
		}

		const fee = Number(serviceFeeAmount);
		const minOrder = Number(minOrderAmount);
		if (!Number.isFinite(fee) || fee < 0 || !Number.isFinite(minOrder) || minOrder < 0) {
			toast.error('Service fee and minimum order amount cannot be negative');
			return;
		}

		if (startsAt && endsAt) {
			if (new Date(endsAt).getTime() <= new Date(startsAt).getTime()) {
				toast.error('End date must be after start date');
				return;
			}
		}

		const payload: Record<string, unknown> = {
			name: trimmedName,
			rule_type: ruleType,
			commission_pct: pct,
			service_fee: Math.round(fee * 100),
			min_order: Math.round(minOrder * 100),
			priority: Math.round(Number(priority) || 0),
			is_active: isActive
		};

		if (ruleType === 'zone') payload.zone_id = zoneId;
		if (ruleType === 'merchant') payload.merchant_id = merchantId;
		if (ruleType === 'category') payload.category_id = categoryId;

		if (startsAt) payload.starts_at = new Date(startsAt).toISOString();
		if (endsAt) payload.ends_at = new Date(endsAt).toISOString();
		if (mode === 'edit' && hadScheduleOnEdit && !startsAt && !endsAt) {
			payload.clear_schedule = true;
		}

		await onSave(payload);
	}
</script>

<EntityFormLayout
	title={mode === 'create'
		? 'Create Commission Rule'
		: `Edit Commission Rule: ${initialRule?.name || ''}`}
	subtitle={mode === 'create'
		? 'Define a global, zone, merchant, or category commission structure'
		: 'Update commission percentage, flat fees, priority, and active schedule'}
	backHref="/admin/commission-rules"
	backLabel="Back to Commission Rules"
	submitLabel={mode === 'create' ? 'Create Rule' : 'Save Changes'}
	{saving}
	formId="admin-commission-rule-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Rule Identity & Scope -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
		>
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div
					class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
				>
					<Target class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Rule Scope & Target</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						Choose what this commission rule applies to
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5 sm:col-span-2">
					<label for="comm-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Rule Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="comm-name"
						type="text"
						required
						bind:value={name}
						placeholder="e.g. Dhaka Prime Zone Standard Commission"
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5 sm:col-span-2">
					<label for="comm-type" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Rule Scope
					</label>
					<select
						id="comm-type"
						bind:value={ruleType}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-medium text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					>
						<option value="global">Global (All Orders)</option>
						<option value="zone">Service Zone</option>
						<option value="merchant">Specific Store / Merchant</option>
						<option value="category">Category</option>
					</select>
				</div>

				{#if ruleType === 'zone'}
					<div class="space-y-1.5 sm:col-span-2">
						<label
							for="comm-zone"
							class="block text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							Target Zone <span class="text-rose-500">*</span>
						</label>
						<select
							id="comm-zone"
							bind:value={zoneId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						>
							<option value="">Select a zone</option>
							{#each targets.zones as z (z.id)}
								<option value={z.id}>{z.name}</option>
							{/each}
						</select>
					</div>
				{:else if ruleType === 'merchant'}
					<div class="space-y-1.5 sm:col-span-2">
						<label
							for="comm-merchant"
							class="block text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							Target Store / Merchant <span class="text-rose-500">*</span>
						</label>
						<select
							id="comm-merchant"
							bind:value={merchantId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						>
							<option value="">Select a merchant</option>
							{#each targets.merchants as m (m.id)}
								<option value={m.id}>{m.name}</option>
							{/each}
						</select>
					</div>
				{:else if ruleType === 'category'}
					<div class="space-y-1.5 sm:col-span-2">
						<label
							for="comm-category"
							class="block text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							Target Category <span class="text-rose-500">*</span>
						</label>
						<select
							id="comm-category"
							bind:value={categoryId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						>
							<option value="">Select a category</option>
							{#each targets.categories as c (c.id)}
								<option value={c.id}>{c.name || c.name_bn}</option>
							{/each}
						</select>
					</div>
				{/if}
			</div>
		</section>

		<!-- Commission & Fee Structure -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
		>
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div
					class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
				>
					<BadgeDollarSign class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Rates & Thresholds</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						Configure percentage commission, flat service fee, and minimum order amount
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
				<div class="space-y-1.5">
					<label for="comm-pct" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Commission Rate (%) <span class="text-rose-500">*</span>
					</label>
					<input
						id="comm-pct"
						type="number"
						min={0}
						max={100}
						step={0.1}
						bind:value={commissionPct}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5">
					<label for="comm-fee" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Flat Service Fee
					</label>
					<input
						id="comm-fee"
						type="number"
						min={0}
						step={0.01}
						inputmode="decimal"
						bind:value={serviceFeeAmount}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5">
					<label
						for="comm-min-order"
						class="block text-xs font-bold text-slate-700 dark:text-slate-300"
					>
						Minimum Order Amount
					</label>
					<input
						id="comm-min-order"
						type="number"
						min={0}
						step={0.01}
						inputmode="decimal"
						bind:value={minOrderAmount}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<!-- Priority & Status -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
		>
			<div class="flex items-center gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
				<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">Priority & Status</h2>
			</div>

			<div class="space-y-1.5">
				<label
					for="comm-priority"
					class="block text-xs font-bold text-slate-700 dark:text-slate-300"
				>
					Rule Priority
				</label>
				<input
					id="comm-priority"
					type="number"
					step={1}
					bind:value={priority}
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				/>
				<p class="text-[11px] text-slate-400 dark:text-slate-500">
					Higher priority rules take precedence when multiple rules match an order.
				</p>
			</div>

			<div
				class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
			>
				<label for="comm-active" class="cursor-pointer select-none space-y-0.5">
					<span class="block text-xs font-bold text-slate-800 dark:text-slate-100">
						Active Rule
					</span>
					<span class="block text-[10px] text-slate-500 dark:text-slate-400">
						Apply immediately to matching orders
					</span>
				</label>
				<Switch id="comm-active" bind:checked={isActive} />
			</div>
		</section>

		<!-- Schedule Window -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
		>
			<div class="flex items-center justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="flex items-center gap-2">
					<Calendar class="w-4 h-4 text-[#5B4DFF]" />
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Schedule (Optional)</h2>
				</div>
				{#if startsAt || endsAt}
					<button
						type="button"
						onclick={() => {
							startsAt = '';
							endsAt = '';
						}}
						class="text-[11px] font-semibold text-rose-500 hover:underline cursor-pointer"
					>
						Clear
					</button>
				{/if}
			</div>

			<div class="space-y-3">
				<div class="space-y-1.5">
					<label
						for="comm-starts"
						class="block text-xs font-bold text-slate-700 dark:text-slate-300"
					>
						Starts At
					</label>
					<input
						id="comm-starts"
						type="datetime-local"
						bind:value={startsAt}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-800 dark:text-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5">
					<label
						for="comm-ends"
						class="block text-xs font-bold text-slate-700 dark:text-slate-300"
					>
						Ends At
					</label>
					<input
						id="comm-ends"
						type="datetime-local"
						bind:value={endsAt}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-800 dark:text-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<p class="text-[11px] text-slate-400 dark:text-slate-500">
					Leave both blank for an always-active commission rule.
				</p>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
