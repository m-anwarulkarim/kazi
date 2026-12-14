<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { X, Save, BadgeDollarSign, RefreshCw, MapPin, Store, Tag, Globe } from 'lucide-svelte';
	import { categoryDisplayName, formatBusinessTypeBadge } from '../helpers';

	let { targets, saving, showForm, editingId, form = $bindable(), resetForm, saveRule } = $props();
</script>

{#if showForm}
	<Card class="rounded-2xl border-[#5B4DFF]/30 shadow-sm bg-white">
		<CardHeader class="border-b border-slate-100 pb-4 flex flex-row items-center justify-between">
			<CardTitle class="text-base font-extrabold text-slate-900 flex items-center gap-2">
				<BadgeDollarSign class="w-5 h-5 text-[#5B4DFF]" />
				{editingId ? t('comm_edit_rule') : t('comm_create_rule')}
			</CardTitle>
			<button
				type="button"
				aria-label={t('cancel')}
				onclick={resetForm}
				class="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer"
			>
				<X class="w-4 h-4" />
			</button>
		</CardHeader>
		<CardContent class="pt-5">
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
				<!-- Rule Name -->
				<div class="lg:col-span-2">
					<label for="comm-name" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_name')} <span class="text-rose-500">*</span>
					</label>
					<input
						id="comm-name"
						type="text"
						bind:value={form.name}
						placeholder={t('comm_field_name_ph')}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Rule Type -->
				<div>
					<span class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_type')}
					</span>
					<FilterDropdown
						value={form.rule_type || 'global'}
						searchable={false}
						allLabel={t('comm_type_global')}
						icon={Globe}
						widthClass="w-full"
						options={[
							{ value: 'global', label: t('comm_type_global') },
							{ value: 'zone', label: t('comm_type_zone') },
							{ value: 'merchant', label: t('comm_type_merchant') },
							{ value: 'category', label: t('comm_type_category') }
						]}
						onchange={(v) => {
							form.rule_type = v === 'ALL' ? 'global' : v;
						}}
					/>
				</div>

				<!-- Conditional Target Select -->
				{#if form.rule_type === 'zone'}
					<div class="md:col-span-2 lg:col-span-3">
						<span class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_zone')} <span class="text-rose-500">*</span>
						</span>
						<FilterDropdown
							value={form.zone_id || 'ALL'}
							allLabel={t('comm_field_zone')}
							placeholder="Search zone..."
							icon={MapPin}
							widthClass="w-full"
							options={(targets.zones ?? []).map((z: any) => ({ value: z.id, label: z.name, sublabel: z.city_name }))}
							onchange={(v) => (form.zone_id = v === 'ALL' ? '' : v)}
						/>
					</div>
				{:else if form.rule_type === 'merchant'}
					<div class="md:col-span-2 lg:col-span-3">
						<span class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_merchant')} <span class="text-rose-500">*</span>
						</span>
						<FilterDropdown
							value={form.merchant_id || 'ALL'}
							allLabel={t('comm_field_merchant')}
							placeholder="Search store..."
							icon={Store}
							widthClass="w-full"
							options={(targets.merchants ?? []).map((m: any) => ({
								value: m.id,
								label: m.name,
								imageUrl: m.logo_url ? mediaUrl(m.logo_url) : null,
								badge: formatBusinessTypeBadge(m.business_type)
							}))}
							onchange={(v) => (form.merchant_id = v === 'ALL' ? '' : v)}
						/>
					</div>
				{:else if form.rule_type === 'category'}
					<div class="md:col-span-2 lg:col-span-3">
						<span class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_category')} <span class="text-rose-500">*</span>
						</span>
						<FilterDropdown
							value={form.category_id || 'ALL'}
							allLabel={t('comm_field_category')}
							placeholder="Search category..."
							icon={Tag}
							widthClass="w-full"
							options={(targets.categories ?? []).map((c: any) => ({
								value: c.id,
								label: categoryDisplayName(c),
								imageUrl: c.icon_url ? mediaUrl(c.icon_url) : null
							}))}
							onchange={(v) => (form.category_id = v === 'ALL' ? '' : v)}
						/>
					</div>
				{/if}

				<!-- Commission % -->
				<div>
					<label for="comm-pct" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_pct')}
					</label>
					<input
						id="comm-pct"
						type="number"
						min={0}
						max={100}
						step={0.1}
						bind:value={form.commission_pct}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Service Fee (BDT) -->
				<div>
					<label for="comm-fee" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_service_fee')}
					</label>
					<input
						id="comm-fee"
						type="number"
						min={0}
						step={0.01}
						inputmode="decimal"
						bind:value={form.service_fee_bdt}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Min Order (BDT) -->
				<div>
					<label for="comm-min-order" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_min_order')}
					</label>
					<input
						id="comm-min-order"
						type="number"
						min={0}
						step={0.01}
						inputmode="decimal"
						bind:value={form.min_order_bdt}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Priority -->
				<div>
					<label for="comm-priority" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_priority')}
					</label>
					<input
						id="comm-priority"
						type="number"
						step={1}
						bind:value={form.priority}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Starts At -->
				<div>
					<label for="comm-starts" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_starts_at')}
					</label>
					<input
						id="comm-starts"
						type="datetime-local"
						bind:value={form.starts_at}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<!-- Ends At -->
				<div>
					<label for="comm-ends" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('comm_field_ends_at')}
					</label>
					<input
						id="comm-ends"
						type="datetime-local"
						bind:value={form.ends_at}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>
			</div>

			<div class="flex items-center justify-end gap-2 mt-5 pt-4 border-t border-slate-100">
				<Button
					variant="outline"
					class="rounded-xl text-xs cursor-pointer"
					onclick={resetForm}
					disabled={saving}
				>
					<X class="w-3.5 h-3.5 mr-1" />
					{t('cancel')}
				</Button>
				<Button
					class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
					onclick={saveRule}
					disabled={saving}
				>
					{#if saving}
						<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{:else}
						<Save class="w-3.5 h-3.5 mr-1.5" />
					{/if}
					{t('save')}
				</Button>
			</div>
		</CardContent>
	</Card>
{/if}
