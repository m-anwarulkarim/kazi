<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Pencil, Trash2, BadgeDollarSign, Building2, Flag, Search, Calendar, Globe, MapPin, Store, Tag, Package } from 'lucide-svelte';
	import {
		cleanRuleText,
		formatBusinessTypeBadge,
		formatPaisa,
		formatRuleCalcSummary,
		formatShortDate,
		ruleTypeBadgeClass,
		ruleTypeLabel
	} from '../helpers';
	import type { CommissionRule, RuleTargets } from '../types';

	let {
		loading,
		togglingId,
		typeFilter = $bindable(),
		searchQuery = $bindable(),
		merchantIdFilter = $bindable(''),
		targets = { zones: [], merchants: [], categories: [] } as RuleTargets,
		allRules = [] as CommissionRule[],
		resolveTargetLabel,
		toggleActive,
		confirmDelete,
		typeTabs,
		filteredRules
	} = $props();

	const storeFilterOptions = $derived<FilterOption[]>(
		(targets.merchants ?? []).map((m) => {
			const ruleCount = allRules.filter((r: CommissionRule) => r.merchant_id === m.id).length;
			return {
				value: m.id,
				label: m.name,
				imageUrl: m.logo_url ? mediaUrl(m.logo_url) : null,
				badge: formatBusinessTypeBadge(m.business_type),
				sublabel: m.zone_name || m.currency || undefined,
				count: ruleCount > 0 ? ruleCount : undefined
			};
		})
	);
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
	<div
		class="p-4 border-b border-slate-100 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
	>
		<div class="flex items-center gap-1.5 flex-wrap">
			{#each typeTabs as tab (tab.key)}
				<button
					type="button"
					onclick={() => (typeFilter = tab.key)}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1.5 {typeFilter === tab.key
						? 'bg-[#5B4DFF] text-white shadow-xs'
						: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
				>
					<span>{tab.label}</span>
					<span
						class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {typeFilter === tab.key
							? 'bg-white/20 text-white'
							: 'bg-white text-slate-500'}"
					>
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<FilterDropdown
				value={merchantIdFilter || 'ALL'}
				options={storeFilterOptions}
				allLabel="All Stores"
				allCount={(targets.merchants ?? []).length}
				placeholder="Filter by store..."
				icon={Store}
				widthClass="w-full sm:w-52"
				menuWidthClass="w-76"
				onchange={(v) => {
					merchantIdFilter = v === 'ALL' ? '' : v;
				}}
			/>
			<div class="relative flex-1 sm:flex-initial">
				<Search
					class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
				/>
				<label for="comm-search" class="sr-only">{t('search')}</label>
				<input
					id="comm-search"
					type="text"
					bind:value={searchQuery}
					placeholder={t('comm_search_ph')}
					class="pl-9 pr-3 h-9 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] focus:bg-white w-full sm:w-60 transition-all"
				/>
			</div>
			{#if typeFilter !== 'all' || searchQuery.trim() || merchantIdFilter}
				<Button
					variant="ghost"
					size="sm"
					class="h-8 px-2.5 text-xs text-slate-500 rounded-xl cursor-pointer"
					onclick={() => {
						typeFilter = 'all';
						searchQuery = '';
						merchantIdFilter = '';
					}}
				>
					{t('ord_clear_filters')}
				</Button>
			{/if}
		</div>
	</div>

	{#if loading}
		<div class="py-20 text-center">
			<div
				class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs text-slate-500">{t('loading')}</p>
		</div>
	{:else if filteredRules.length === 0}
		<div class="py-16 text-center space-y-2 px-4">
			<BadgeDollarSign class="w-11 h-11 text-slate-300 mx-auto" />
			<p class="text-sm font-bold text-slate-600">{t('comm_empty')}</p>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<Table.Root class="w-full">
				<Table.Header class="bg-slate-50/80 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3">
							{t('comm_col_name')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_scope')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_pct')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_fee')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_min_order')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_schedule')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_priority')}
						</Table.Head>
						<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
							{t('comm_col_status')}
						</Table.Head>
						<Table.Head
							class="text-[11px] font-bold text-slate-600 px-3 py-3 text-right whitespace-nowrap"
						>
							{t('comm_col_action')}
						</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each filteredRules as rule (rule.id)}
						<Table.Row class="hover:bg-slate-50/60 transition-colors border-b border-slate-100/80">
							<!-- Rule Name -->
							<Table.Cell class="px-3 py-3 font-bold text-xs text-slate-900">
								{cleanRuleText(rule.name)}
							</Table.Cell>

							<!-- Scope & Target -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap">
								<div class="flex items-center gap-1.5">
									<Badge
										class="{ruleTypeBadgeClass(rule.rule_type)} border text-[10px] font-bold gap-1"
									>
										{#if rule.rule_type === 'country'}
											<Flag class="w-3 h-3" />
										{:else if rule.rule_type === 'city'}
											<Building2 class="w-3 h-3" />
										{:else if rule.rule_type === 'zone'}
											<MapPin class="w-3 h-3" />
										{:else if rule.rule_type === 'merchant'}
											<Store class="w-3 h-3" />
										{:else if rule.rule_type === 'category'}
											<Tag class="w-3 h-3" />
										{:else if rule.rule_type === 'product'}
											<Package class="w-3 h-3" />
										{:else}
											<Globe class="w-3 h-3" />
										{/if}
										{ruleTypeLabel(rule.rule_type)}
									</Badge>
									{#if rule.merchant_logo}
										<img
											src={mediaUrl(rule.merchant_logo)}
											alt=""
											class="h-5 w-5 rounded-full object-cover border border-slate-200 shrink-0 bg-white"
										/>
									{/if}
									<span class="text-xs text-slate-600 font-medium max-w-[195px] truncate" title={cleanRuleText(resolveTargetLabel(rule))}>
										{cleanRuleText(resolveTargetLabel(rule))}
									</span>
								</div>
							</Table.Cell>

							<!-- Commission Rate / Calc Type -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap">
								<div class="flex flex-col">
									<span class="font-mono font-black text-xs text-[#5B4DFF]">
										{formatRuleCalcSummary(rule)}
									</span>
									{#if rule.calc_type && rule.calc_type !== 'percentage'}
										<span class="text-[10px] font-semibold uppercase tracking-wide text-slate-400">
											{rule.calc_type === 'flat_amount' ? 'Flat Fee' : 'Tiered Slab'}
										</span>
									{/if}
								</div>
							</Table.Cell>

							<!-- Service Fee -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap font-mono text-xs text-slate-700">
								{formatPaisa(rule.service_fee, rule.currency)}
							</Table.Cell>

							<!-- Min Order -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap font-mono text-xs text-slate-700">
								{formatPaisa(rule.min_order, rule.currency)}
							</Table.Cell>

							<!-- Schedule -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap">
								{#if rule.starts_at || rule.ends_at}
									<span class="inline-flex items-center gap-1 text-[11px] text-slate-600 font-mono">
										<Calendar class="w-3 h-3 text-slate-400" />
										{formatShortDate(rule.starts_at) || '∞'} – {formatShortDate(rule.ends_at) || '∞'}
									</span>
								{:else}
									<span class="text-[11px] text-slate-400">{t('comm_always_active')}</span>
								{/if}
							</Table.Cell>

							<!-- Priority -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap">
								<span
									class="inline-flex items-center justify-center px-2 py-0.5 rounded-md bg-slate-100 text-slate-700 font-mono text-xs font-bold"
								>
									{formatNumber(rule.priority)}
								</span>
							</Table.Cell>

							<!-- Status Toggle -->
							<Table.Cell class="px-3 py-3 whitespace-nowrap">
								<button
									type="button"
									disabled={togglingId === rule.id}
									onclick={() => toggleActive(rule)}
									class="cursor-pointer disabled:opacity-50"
								>
									{#if rule.is_active}
										<Badge
											class="bg-emerald-50 text-emerald-700 border border-emerald-200 hover:bg-emerald-100 text-[10px] font-bold"
										>
											{t('active')}
										</Badge>
									{:else}
										<Badge
											class="bg-slate-100 text-slate-500 border border-slate-200 hover:bg-slate-200 text-[10px] font-bold"
										>
											{t('inactive')}
										</Badge>
									{/if}
								</button>
							</Table.Cell>

							<!-- Actions -->
							<Table.Cell class="px-3 py-3 text-right whitespace-nowrap">
								<div class="inline-flex items-center justify-end gap-1">
									<a href="/admin/commission-rules/{rule.id}/edit" aria-label={t('edit')}>
										<Button
											variant="ghost"
											size="icon"
											aria-label={t('edit')}
											class="h-8 w-8 rounded-lg text-slate-600 hover:text-[#5B4DFF] hover:bg-[#5B4DFF]/10 cursor-pointer"
										>
											<Pencil class="w-3.5 h-3.5" />
										</Button>
									</a>
									<Button
										variant="ghost"
										size="icon"
										aria-label={t('delete')}
										class="h-8 w-8 rounded-lg text-rose-500 hover:text-rose-700 hover:bg-rose-50 cursor-pointer"
										onclick={() => confirmDelete(rule)}
									>
										<Trash2 class="w-3.5 h-3.5" />
									</Button>
								</div>
							</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</div>
	{/if}
</div>
