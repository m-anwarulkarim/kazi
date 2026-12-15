<script lang="ts">
	import { Calendar, Gift, Layers, Palette, Sparkles } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { country } from '$lib/stores/country.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { cleanMojibake } from '$lib/utils/clean-mojibake';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	export interface ClaimableOffer {
		id: string;
		title: string;
		subtitle?: string;
		badge_text?: string;
		cta_label: string;
		offer_type: string;
		banner_theme: string;
		zone_id?: string;
		vertical_id?: string;
		max_claims_total?: number;
		max_claims_per_user: number;
		claimed_count: number;
		starts_at: string;
		ends_at: string;
		is_active: boolean;
		sort_order: number;
		claim_rate?: number;
	}

	export interface VerticalOption {
		id: string;
		slug: string;
		name: string;
	}

	export interface ClaimableOfferSubmitPayload {
		title: string;
		subtitle: string | null;
		badge_text: string | null;
		cta_label: string;
		offer_type: string;
		banner_theme: string;
		vertical_id: string | null;
		max_claims_total: number | null;
		max_claims_per_user: number;
		ends_at: string;
		is_active: boolean;
		sort_order: number;
	}

	let {
		mode,
		initial = null,
		verticals = [],
		saving = false,
		onsubmit
	}: {
		mode: 'create' | 'edit';
		initial?: ClaimableOffer | null;
		verticals: VerticalOption[];
		saving?: boolean;
		onsubmit: (payload: ClaimableOfferSubmitPayload) => void | Promise<void>;
	} = $props();

	const OFFER_TYPES: FilterOption[] = [
		{ value: 'mystery_box', label: 'Mystery Box', dotColor: 'amber' },
		{ value: 'coupon', label: 'Coupon', dotColor: 'indigo' },
		{ value: 'free_delivery', label: 'Free Delivery', dotColor: 'emerald' },
		{ value: 'cashback', label: 'Cashback', dotColor: 'emerald' },
		{ value: 'bundle', label: 'Bundle', dotColor: 'rose' }
	];

	const THEMES: Array<{ value: string; label: string; previewClass: string; dotColor: FilterOption['dotColor'] }> = [
		{ value: 'emerald', label: 'Emerald', previewClass: 'from-emerald-600 to-teal-600', dotColor: 'emerald' },
		{ value: 'amber', label: 'Amber', previewClass: 'from-amber-500 to-orange-600', dotColor: 'amber' },
		{ value: 'violet', label: 'Violet', previewClass: 'from-[#5B4DFF] to-violet-600', dotColor: 'indigo' },
		{ value: 'rose', label: 'Rose', previewClass: 'from-rose-500 to-pink-600', dotColor: 'rose' }
	];

	let title = $state('');
	let subtitle = $state('');
	let badgeText = $state('');
	let ctaLabel = $state('CLAIM NOW');
	let offerType = $state('mystery_box');
	let bannerTheme = $state('emerald');
	let verticalId = $state('');
	let maxClaimsTotal = $state<string | number>('');
	let maxClaimsPerUser = $state(1);
	let endsAt = $state('');
	let isActive = $state(true);
	let sortOrder = $state(0);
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
			title = cleanMojibake(initial.title || '');
			subtitle = cleanMojibake(initial.subtitle ?? '');
			badgeText = cleanMojibake(initial.badge_text ?? '');
			ctaLabel = cleanMojibake(initial.cta_label || 'CLAIM NOW');
			offerType = initial.offer_type || 'mystery_box';
			bannerTheme = initial.banner_theme || 'emerald';
			verticalId = initial.vertical_id ?? '';
			maxClaimsTotal = initial.max_claims_total ?? '';
			maxClaimsPerUser = initial.max_claims_per_user ?? 1;
			endsAt = initial.ends_at ? initial.ends_at.slice(0, 16) : '';
			isActive = initial.is_active ?? true;
			sortOrder = initial.sort_order ?? 0;
			initializedId = initial.id;
		}
	});

	const verticalOptions = $derived<FilterOption[]>(
		verticals.map((v) => ({ value: v.id, label: cleanMojibake(v.name) }))
	);

	const themeOptions: FilterOption[] = THEMES.map((th) => ({
		value: th.value,
		label: th.label,
		dotColor: th.dotColor
	}));

	const activeThemeClass = $derived(
		THEMES.find((t) => t.value === bannerTheme)?.previewClass ?? 'from-emerald-600 to-teal-600'
	);

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		if (!title.trim()) {
			nextErrors.title = 'Offer title is required.';
		}
		if (Number(maxClaimsPerUser) < 1) {
			nextErrors.max_claims_per_user = 'Max claims per user must be at least 1.';
		}
		if (!endsAt) {
			nextErrors.ends_at = 'End date & time is required.';
		}

		const fieldOrder = ['title', 'max_claims_per_user', 'ends_at'];
		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, fieldOrder);
			return;
		}

		fieldErrors = {};
		try {
			await onsubmit({
				title: title.trim(),
				subtitle: subtitle.trim() || null,
				badge_text: badgeText.trim() || null,
				cta_label: ctaLabel.trim() || 'CLAIM NOW',
				offer_type: offerType,
				banner_theme: bannerTheme,
				vertical_id: verticalId || null,
				max_claims_total: maxClaimsTotal === '' ? null : Number(maxClaimsTotal),
				max_claims_per_user: Number(maxClaimsPerUser) || 1,
				ends_at: new Date(endsAt).toISOString(),
				is_active: isActive,
				sort_order: Number(sortOrder) || 0
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save offer.');
			const mapped = mapApiErrorToField(clean, {
				title: /title|name/i,
				max_claims_per_user: /claim|limit/i,
				ends_at: /end|expir|date/i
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
	title={mode === 'create' ? 'Create Claimable Offer' : 'Edit Claimable Offer'}
	subtitle={`Scoped to ${country.current.name} (${country.current.code}) — shown as interactive mystery or claim banners.`}
	backHref="/admin/campaigns?view=offers"
	backLabel="Back to Claimable Offers"
	submitLabel={mode === 'create' ? 'Create Offer' : 'Save Changes'}
	{saving}
	formId="claimable-offer-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Offer Copy -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600">
					<Gift class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Offer Content</h2>
					<p class="text-xs text-slate-500">Headline, supporting copy, badge, and call-to-action button</p>
				</div>
			</div>

			<div class="space-y-4">
				<div data-field="title">
					<label for="of-title" class="mb-1.5 block text-xs font-bold text-slate-700">
						Title <span class="text-rose-500">*</span>
					</label>
					<input
						id="of-title"
						bind:value={title}
						oninput={() => clearFieldError('title')}
						required
						placeholder="e.g. Mystery Reward Box"
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.title))}"
					/>
					{#if fieldErrors.title}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.title}</p>
					{/if}
				</div>

				<div>
					<label for="of-subtitle" class="mb-1.5 block text-xs font-bold text-slate-700">
						Description / Subtitle
					</label>
					<input
						id="of-subtitle"
						bind:value={subtitle}
						placeholder="Open it to reveal a surprise discount"
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label for="of-badge" class="mb-1.5 block text-xs font-bold text-slate-700">
							Badge Text
						</label>
						<input
							id="of-badge"
							bind:value={badgeText}
							placeholder="MYSTERY GIFT"
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold uppercase text-slate-900 outline-none focus:border-[#5B4DFF]"
						/>
					</div>

					<div>
						<label for="of-cta" class="mb-1.5 block text-xs font-bold text-slate-700">
							CTA Label
						</label>
						<input
							id="of-cta"
							bind:value={ctaLabel}
							placeholder="CLAIM NOW"
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>
			</div>
		</section>

		<!-- Targeting, Limits & Schedule -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
					<Layers class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Offer Rules & Schedule</h2>
					<p class="text-xs text-slate-500">Configure offer type, vertical scope, claim caps, and expiry</p>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<div>
					<span class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
						Offer Type
					</span>
					<FilterDropdown
						bind:value={offerType}
						options={OFFER_TYPES}
						showAllOption={false}
						searchable={false}
						icon={Gift}
						widthClass="w-full"
						menuWidthClass="w-64"
					/>
				</div>

				<div>
					<span class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
						Vertical
					</span>
					<FilterDropdown
						value={verticalId || 'ALL'}
						options={verticalOptions}
						allLabel="All Verticals"
						searchable={verticalOptions.length > 5}
						icon={Layers}
						widthClass="w-full"
						menuWidthClass="w-64"
						onchange={(val) => (verticalId = val === 'ALL' ? '' : val)}
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
				<div>
					<label for="of-max-total" class="mb-1.5 block text-xs font-bold text-slate-700">
						Max Claims Total
					</label>
					<input
						id="of-max-total"
						type="number"
						min="0"
						bind:value={maxClaimsTotal}
						placeholder="Unlimited"
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>

				<div data-field="max_claims_per_user">
					<label for="of-max-user" class="mb-1.5 block text-xs font-bold text-slate-700">
						Max Claims / User
					</label>
					<input
						id="of-max-user"
						type="number"
						min="1"
						bind:value={maxClaimsPerUser}
						oninput={() => clearFieldError('max_claims_per_user')}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.max_claims_per_user))}"
					/>
					{#if fieldErrors.max_claims_per_user}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.max_claims_per_user}</p>
					{/if}
				</div>

				<div>
					<label for="of-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
						Sort Order
					</label>
					<input
						id="of-sort"
						type="number"
						min="0"
						bind:value={sortOrder}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 font-mono text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
					/>
				</div>
			</div>

			<div data-field="ends_at">
				<label for="of-ends" class="mb-1.5 block text-xs font-bold text-slate-700">
					Ends At <span class="text-rose-500">*</span>
				</label>
				<div class="relative">
					<input
						id="of-ends"
						type="datetime-local"
						required
						bind:value={endsAt}
						oninput={() => clearFieldError('ends_at')}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs text-slate-900 outline-none focus:border-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.ends_at))}"
					/>
				</div>
				{#if fieldErrors.ends_at}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.ends_at}</p>
				{/if}
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<!-- Theme & Live Preview -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
				<Palette class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900">Banner Theme & Preview</h2>
			</div>

			<div>
				<span class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-300">
					Banner Theme
				</span>
				<FilterDropdown
					bind:value={bannerTheme}
					options={themeOptions}
					showAllOption={false}
					searchable={false}
					icon={Palette}
					widthClass="w-full"
					menuWidthClass="w-56"
				/>
			</div>

			<div class="rounded-2xl bg-gradient-to-br {activeThemeClass} p-4 text-white shadow-sm space-y-2">
				{#if badgeText.trim()}
					<span class="inline-flex items-center gap-1 rounded-full bg-white/20 px-2.5 py-0.5 text-[10px] font-black uppercase tracking-wider">
						<Sparkles class="h-3 w-3" />
						<span>{badgeText.trim()}</span>
					</span>
				{/if}
				<p class="text-sm font-black leading-snug">{title.trim() || 'Offer Title'}</p>
				{#if subtitle.trim()}
					<p class="text-xs text-white/85">{subtitle.trim()}</p>
				{/if}
				<div class="pt-1">
					<span class="inline-block rounded-lg bg-white px-3 py-1 text-[11px] font-black text-slate-900">
						{ctaLabel.trim() || 'CLAIM NOW'}
					</span>
				</div>
			</div>

			<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
				<div>
					<p class="text-xs font-bold text-slate-900">Active</p>
					<p class="text-[11px] text-slate-500">
						{isActive ? 'Visible to eligible customers' : 'Paused and hidden'}
					</p>
				</div>
				<Switch bind:checked={isActive} />
			</div>

			<div class="rounded-xl bg-slate-50 p-3 text-[11px] text-slate-500 flex items-start gap-2">
				<Calendar class="h-3.5 w-3.5 text-[#5B4DFF] shrink-0 mt-0.5" />
				<span>Offers automatically expire once the configured end timestamp is reached.</span>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
