<script lang="ts">
	import {
		BadgeDollarSign,
		Calendar,
		Gift,
		Layers,
		Percent,
		Sparkles,
		Tag,
		Truck,
		Wallet,
		Wand2
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { country } from '$lib/stores/country.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { cleanMojibake } from '$lib/utils/clean-mojibake';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	export interface AdminCampaign {
		id: string;
		name: string;
		campaign_type: string;
		description?: string | null;
		discount_type: string;
		discount_value: number;
		min_order: number; // paisa
		max_discount?: number | null; // paisa
		budget: number; // paisa
		spent: number; // paisa
		usage_limit?: number | null;
		used_count: number;
		coupon_code?: string | null;
		target_audience?: string;
		is_active: boolean;
		starts_at: string;
		ends_at: string;
		created_at: string;
	}

	export interface LinkedCouponMeta {
		title_bn?: string;
		applicable_to?: string;
	}

	export interface CampaignSubmitPayload {
		name: string;
		title_bn: string;
		description: string;
		coupon_code: string;
		campaign_type: 'free_delivery' | 'discount';
		discount_type: 'percentage' | 'fixed' | 'free_delivery' | 'bogo' | 'cashback';
		discount_value: number;
		min_order: number;
		max_discount: number | null;
		budget: number;
		usage_limit: number | null;
		applicable_to: 'all' | 'food' | 'grocery' | 'pharmacy';
		starts_at: string;
		ends_at: string;
		is_active: boolean;
	}

	let {
		mode,
		initial = null,
		linkedCoupon = null,
		saving = false,
		onsubmit
	}: {
		mode: 'create' | 'edit';
		initial?: AdminCampaign | null;
		linkedCoupon?: LinkedCouponMeta | null;
		saving?: boolean;
		onsubmit: (payload: CampaignSubmitPayload) => void | Promise<void>;
	} = $props();

	function toDateInput(d: Date): string {
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		return `${y}-${m}-${day}`;
	}

	const now = new Date();
	const nextMonth = new Date(now.getTime() + 30 * 24 * 60 * 60 * 1000);

	let name = $state('');
	let description = $state('');
	let code = $state('');
	let discountType = $state<'percentage' | 'fixed' | 'free_delivery' | 'bogo' | 'cashback'>('percentage');
	let discountValue = $state(15);
	let minOrderAmount = $state(200);
	let maxDiscountAmount = $state(150);
	let budgetAmount = $state(10000);
	let usageLimit = $state(500);
	let applicableTo = $state<'all' | 'food' | 'grocery' | 'pharmacy'>('all');

	const applicableOptions: FilterOption[] = [
		{ value: 'all', label: 'All Verticals', dotColor: 'indigo' },
		{ value: 'food', label: 'Food Only', dotColor: 'amber' },
		{ value: 'grocery', label: 'Grocery & Mart', dotColor: 'emerald' },
		{ value: 'pharmacy', label: 'Pharmacy', dotColor: 'rose' }
	];
	let startsAt = $state(toDateInput(now));
	let endsAt = $state(toDateInput(nextMonth));
	let isActive = $state(true);
	let initializedId = $state<string | null>(null);
	let fieldErrors = $state<FieldErrors>({});

	function clearFieldError(field: string) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	$effect(() => {
		if (mode === 'edit' && initial && initializedId !== initial.id) {
			name = cleanMojibake(resolveLocalized(initial, 'name', 'en') || initial.name || '');
			description = cleanMojibake(resolveLocalized(initial, 'description', 'en') || initial.description || '');
			code = initial.coupon_code || '';
			discountType =
				initial.discount_type === 'flat' || initial.discount_type === 'fixed'
					? 'fixed'
					: initial.discount_type === 'free_delivery'
						? 'free_delivery'
						: initial.discount_type === 'bogo'
							? 'bogo'
							: initial.discount_type === 'cashback'
								? 'cashback'
								: 'percentage';
			discountValue = initial.discount_value || 0;
			minOrderAmount = Math.round((initial.min_order || 0) / 100);
			maxDiscountAmount = initial.max_discount ? Math.round(initial.max_discount / 100) : 0;
			budgetAmount = Math.round((initial.budget || 0) / 100);
			usageLimit = initial.usage_limit ?? 0;
			const app = linkedCoupon?.applicable_to;
			applicableTo =
				app === 'food' || app === 'grocery' || app === 'pharmacy' ? app : 'all';
			startsAt = initial.starts_at
				? toDateInput(new Date(initial.starts_at))
				: toDateInput(new Date());
			endsAt = initial.ends_at
				? toDateInput(new Date(initial.ends_at))
				: toDateInput(new Date(Date.now() + 30 * 86400000));
			isActive = initial.is_active ?? true;
			initializedId = initial.id;
		}
	});

	function generateCode() {
		const prefix =
			discountType === 'free_delivery'
				? 'FREEDEL'
				: discountType === 'bogo'
					? 'BOGO'
					: discountType === 'cashback'
						? `CASH${discountValue || 10}`
						: discountType === 'fixed'
							? `SAVE${discountValue || 50}`
							: `KAZI${discountValue || 15}`;
		const suffix = Math.random().toString(36).substring(2, 5).toUpperCase();
		code = `${prefix}${suffix}`;
		clearFieldError('code');
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		if (!name.trim()) {
			nextErrors.name = 'Campaign name is required.';
		}
		if (!code.trim()) {
			nextErrors.code = 'Coupon code is required.';
		}
		if (discountType !== 'free_delivery' && discountType !== 'bogo') {
			const val = Number(discountValue);
			if (!Number.isFinite(val) || val <= 0) {
				nextErrors.discount_value = 'Discount value must be greater than 0.';
			} else if ((discountType === 'percentage' || discountType === 'cashback') && val > 100) {
				nextErrors.discount_value = 'Percentage cannot exceed 100%.';
			}
		}
		if (startsAt && endsAt && startsAt > endsAt) {
			nextErrors.ends_at = 'End date must be on or after the start date.';
		}

		const fieldOrder = ['name', 'code', 'discount_value', 'ends_at'];
		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, fieldOrder);
			return;
		}

		fieldErrors = {};

		const startsAtIso = startsAt
			? new Date(`${startsAt}T00:00:00`).toISOString()
			: new Date().toISOString();
		const endsAtIso = endsAt
			? new Date(`${endsAt}T23:59:59`).toISOString()
			: new Date(Date.now() + 30 * 86400000).toISOString();

		try {
			await onsubmit({
				name: name.trim(),
				title_bn: cleanMojibake(linkedCoupon?.title_bn ?? ''),
				description: description.trim(),
				coupon_code: code.trim().toUpperCase().replace(/\s+/g, ''),
				campaign_type: discountType === 'free_delivery' ? 'free_delivery' : 'discount',
				discount_type: discountType,
				discount_value:
					discountType === 'free_delivery'
						? 0
						: discountType === 'bogo'
							? 100
							: Math.max(0, Number(discountValue) || 0),
				min_order: Math.max(0, Math.round((Number(minOrderAmount) || 0) * 100)),
				max_discount:
					(discountType === 'percentage' || discountType === 'cashback' || discountType === 'bogo') &&
					Number(maxDiscountAmount) > 0
						? Math.round(Number(maxDiscountAmount) * 100)
						: null,
				budget: Math.max(0, Math.round((Number(budgetAmount) || 0) * 100)),
				usage_limit: Number(usageLimit) > 0 ? Math.round(Number(usageLimit)) : null,
				applicable_to: applicableTo,
				starts_at: startsAtIso,
				ends_at: endsAtIso,
				is_active: isActive
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save campaign.');
			const mapped = mapApiErrorToField(clean, {
				code: /code|coupon|duplicate|already exists/i,
				name: /name/i,
				discount_value: /discount/i,
				ends_at: /start|end|date/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, fieldOrder);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Create Promotional Campaign' : 'Edit Promotional Campaign'}
	subtitle="Automatically synced to live storefront checkout and coupon redemption."
	backHref="/admin/campaigns"
	backLabel="Back to Campaigns"
	submitLabel={mode === 'create' ? 'Launch Campaign' : 'Save Changes'}
	{saving}
	formId="campaign-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Core Campaign Info -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
					<BadgeDollarSign class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Campaign Details</h2>
					<p class="text-xs text-slate-500">Customer-facing campaign name, coupon code, and vertical targeting</p>
				</div>
			</div>

			<div class="space-y-4">
				<div data-field="name">
					<label for="camp-name" class="mb-1.5 block text-xs font-bold text-slate-700">
						Campaign Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="camp-name"
						bind:value={name}
						oninput={() => clearFieldError('name')}
						required
						placeholder="e.g. Eid Mega Feast"
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.name))}"
					/>
					{#if fieldErrors.name}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
					{/if}
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div data-field="code">
						<label for="camp-code" class="mb-1.5 block text-xs font-bold text-slate-700">
							Coupon Code <span class="text-rose-500">*</span>
						</label>
						<div class="flex items-center gap-2">
							<input
								id="camp-code"
								bind:value={code}
								oninput={() => clearFieldError('code')}
								required
								placeholder="EID50"
								class="h-10 flex-1 rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs font-bold uppercase text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.code))}"
							/>
							<button
								type="button"
								onclick={generateCode}
								class="inline-flex h-10 shrink-0 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-700 hover:border-[#5B4DFF]"
								title="Auto-generate coupon code"
							>
								<Wand2 class="h-3.5 w-3.5 text-[#5B4DFF]" />
								<span>Auto</span>
							</button>
						</div>
						{#if fieldErrors.code}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.code}</p>
						{/if}
					</div>

					<div>
						<span class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
							Applicable To
						</span>
						<FilterDropdown
							bind:value={applicableTo}
							options={applicableOptions}
							showAllOption={false}
							searchable={false}
							icon={Layers}
							widthClass="w-full"
							menuWidthClass="w-64"
						/>
					</div>
				</div>

				<div>
					<label for="camp-desc" class="mb-1.5 block text-xs font-bold text-slate-700">
						Description (Optional)
					</label>
					<textarea
						id="camp-desc"
						rows="2"
						bind:value={description}
						placeholder="Short promotional description shown to customers..."
						class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2.5 text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					></textarea>
				</div>
			</div>
		</section>

		<!-- Discount & Limits -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600">
					<Percent class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Discount Rules & Budget</h2>
					<p class="text-xs text-slate-500">Define discount mechanics, minimum spend, caps, and redemption limits</p>
				</div>
			</div>

			<div>
				<span class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">Discount Type</span>
				<div class="grid grid-cols-2 gap-2 sm:grid-cols-5">
					{#each [
						{ k: 'percentage' as const, label: 'Percentage (%)', icon: Percent },
						{ k: 'fixed' as const, label: `Flat (${country.current.currency_code})`, icon: Tag },
						{ k: 'free_delivery' as const, label: 'Free Delivery', icon: Truck },
						{ k: 'bogo' as const, label: 'Buy 1 Get 1', icon: Gift },
						{ k: 'cashback' as const, label: 'Cashback (%)', icon: Wallet }
					] as opt (opt.k)}
						{@const Icon = opt.icon}
						<button
							type="button"
							onclick={() => (discountType = opt.k)}
							class="flex cursor-pointer items-center justify-center gap-1.5 rounded-xl border p-2.5 text-xs font-bold transition-all {discountType === opt.k
								? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<Icon class="h-3.5 w-3.5" />
							<span>{opt.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
				{#if discountType !== 'free_delivery' && discountType !== 'bogo'}
					<div data-field="discount_value">
						<label for="camp-val" class="mb-1 block text-xs font-bold text-slate-700 dark:text-slate-300">
							{discountType === 'percentage'
								? 'Discount (%)'
								: discountType === 'cashback'
									? 'Cashback (%)'
									: `Discount (${country.current.currency_symbol})`}
						</label>
						<input
							id="camp-val"
							type="number"
							min="1"
							max={discountType === 'percentage' || discountType === 'cashback' ? 100 : 100000}
							bind:value={discountValue}
							oninput={() => clearFieldError('discount_value')}
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs font-bold text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.discount_value))}"
						/>
						{#if fieldErrors.discount_value}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.discount_value}</p>
						{/if}
					</div>
				{/if}

				<div>
					<label for="camp-min" class="mb-1 block text-xs font-bold text-slate-700">
						Min Order ({country.current.currency_symbol})
					</label>
					<input
						id="camp-min"
						type="number"
						min="0"
						bind:value={minOrderAmount}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>

				{#if discountType === 'percentage' || discountType === 'cashback' || discountType === 'bogo'}
					<div>
						<label for="camp-max" class="mb-1 block text-xs font-bold text-slate-700 dark:text-slate-300">
							Max Cap ({country.current.currency_symbol})
						</label>
						<input
							id="camp-max"
							type="number"
							min="0"
							bind:value={maxDiscountAmount}
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				{/if}

				<div>
					<label for="camp-limit" class="mb-1 block text-xs font-bold text-slate-700">
						Usage Limit
					</label>
					<input
						id="camp-limit"
						type="number"
						min="0"
						bind:value={usageLimit}
						placeholder="0 = Unlimited"
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>

				<div>
					<label for="camp-budget" class="mb-1 block text-xs font-bold text-slate-700">
						Budget ({country.current.currency_symbol})
					</label>
					<input
						id="camp-budget"
						type="number"
						min="0"
						bind:value={budgetAmount}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>
			</div>
		</section>

		<!-- Validity Schedule -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-50 text-amber-600">
					<Calendar class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Campaign Schedule</h2>
					<p class="text-xs text-slate-500">Set when customers can start and stop redeeming this code</p>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<div>
					<label for="camp-start" class="mb-1.5 block text-xs font-bold text-slate-700">
						Starts At
					</label>
					<input
						id="camp-start"
						type="date"
						bind:value={startsAt}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>
				<div data-field="ends_at">
					<label for="camp-end" class="mb-1.5 block text-xs font-bold text-slate-700">
						Ends At
					</label>
					<input
						id="camp-end"
						type="date"
						bind:value={endsAt}
						oninput={() => clearFieldError('ends_at')}
						min={startsAt || undefined}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.ends_at))}"
					/>
					{#if fieldErrors.ends_at}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.ends_at}</p>
					{/if}
				</div>
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<!-- Live Customer Preview -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
				<Sparkles class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900">Customer Preview</h2>
			</div>

			<div class="rounded-xl border border-[#5B4DFF]/20 bg-gradient-to-br from-[#5B4DFF]/10 via-violet-500/10 to-emerald-500/10 p-4 space-y-2.5">
				<div class="flex items-center justify-between gap-2">
					<span class="text-[10px] font-bold uppercase tracking-wider text-[#5B4DFF]">
						Checkout Offer
					</span>
					<span class="rounded-lg border border-[#5B4DFF]/30 bg-white px-2.5 py-1 font-mono text-xs font-black text-[#5B4DFF]">
						{code.trim().toUpperCase() || 'CODE'}
					</span>
				</div>
				<p class="text-sm font-black text-slate-900">
					{name.trim() || 'Campaign Name'}
				</p>
				<p class="text-xs font-bold text-emerald-700">
					{discountType === 'free_delivery'
						? 'Free Delivery'
						: discountType === 'bogo'
							? 'Buy 1 Get 1'
							: discountType === 'cashback'
								? `${discountValue || 0}% Cashback`
								: discountType === 'fixed'
									? `${country.current.currency_symbol} ${discountValue || 0} OFF`
									: `${discountValue || 0}% OFF`}
				</p>
				<p class="text-[11px] text-slate-500">
					{#if minOrderAmount > 0}
						Min order {country.current.currency_symbol} {minOrderAmount}
					{:else}
						No minimum order
					{/if}
					{#if (discountType === 'percentage' || discountType === 'cashback' || discountType === 'bogo') && maxDiscountAmount > 0}
						· Up to {country.current.currency_symbol} {maxDiscountAmount}
					{/if}
				</p>
			</div>

			<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
				<div>
					<p class="text-xs font-bold text-slate-900">Active Immediately</p>
					<p class="text-[11px] text-slate-500">
						{isActive ? 'Live in customer checkout' : 'Saved as paused'}
					</p>
				</div>
				<Switch bind:checked={isActive} />
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
