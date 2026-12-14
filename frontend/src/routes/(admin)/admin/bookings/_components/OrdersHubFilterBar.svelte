<script lang="ts">
	import {
		Search,
		X,
		SlidersHorizontal,
		Download,
		Archive,
		Pause,
		Play,
		Loader2,
		ShoppingBag,
		Store,
		Pill,
		Tag,
		Users,
		Globe2,
		Car,
		Package,
		Sparkles
	} from 'lucide-svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import { KIND_TABS, type KindTab, type OrdersHubController } from '../_lib/orders-hub.svelte';

	interface Props {
		hub: OrdersHubController;
	}

	let { hub }: Props = $props();

	function tabCount(id: KindTab): number | null {
		if (!hub.data) return null;
		const kc = hub.data.kind_counts ?? {};
		if (id === 'all') {
			return Object.values(kc).reduce((acc, v) => acc + (Number(v) || 0), 0);
		}
		if (kc[id] !== undefined) return Number(kc[id]) || 0;
		return null;
	}

	const DATE_PRESETS: readonly { id: 'all' | 'today' | '7d' | '30d'; label: string }[] = [
		{ id: 'all', label: 'All' },
		{ id: 'today', label: 'Today' },
		{ id: '7d', label: '7D' },
		{ id: '30d', label: '30D' }
	];
</script>

<Card class="rounded-2xl border-border bg-card shadow-xs">
	<CardContent class="p-3 sm:p-4 space-y-3">
		<!-- Row 1: Kind / Vertical Pill Tabs -->
		<div
			class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1 -mx-1 px-1"
			role="tablist"
			aria-label="Order & booking verticals"
		>
			{#each KIND_TABS as tab (tab.id)}
				{@const active = hub.filters.kind === tab.id}
				{@const cnt = tabCount(tab.id)}
				<button
					type="button"
					role="tab"
					aria-selected={active}
					onclick={() => hub.setKind(tab.id)}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all shrink-0 cursor-pointer flex items-center gap-1.5 {active
						? 'bg-primary text-white shadow-sm shadow-primary/25'
						: 'bg-muted text-foreground hover:bg-accent'}"
				>
					{#if tab.id === 'food'}
						<ShoppingBag class="size-3.5" />
					{:else if tab.id === 'grocery_mart'}
						<Store class="size-3.5" />
					{:else if tab.id === 'pharmacy'}
						<Pill class="size-3.5" />
					{:else if tab.id === 'retail'}
						<Tag class="size-3.5" />
					{:else if tab.id === 'group'}
						<Users class="size-3.5" />
					{:else if tab.id === 'sourcing'}
						<Globe2 class="size-3.5" />
					{:else if tab.id === 'ride'}
						<Car class="size-3.5" />
					{:else if tab.id === 'parcel'}
						<Package class="size-3.5" />
					{:else if tab.id === 'service'}
						<Sparkles class="size-3.5" />
					{/if}
					<span>{tab.label}</span>
					{#if cnt !== null}
						<span
							class="rounded-full px-1.5 py-0.2 text-[10px] font-mono {active
								? 'bg-white/20 text-white'
								: 'bg-background/80 text-muted-foreground'}"
						>
							{formatNumber(cnt)}
						</span>
					{/if}
				</button>
			{/each}
		</div>

		<!-- Row 2: Search + Quick Date Presets + Utility Toggles -->
		<div class="flex flex-col lg:flex-row items-stretch lg:items-center gap-2.5">
			<!-- Search input -->
			<div class="relative flex-1 min-w-[200px]">
				<Search class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground" />
				<input
					type="text"
					value={hub.filters.q}
					oninput={(e) => hub.setSearch((e.currentTarget as HTMLInputElement).value)}
					placeholder="Ref, customer, phone, store, rider..."
					class="h-9 w-full rounded-xl border border-border bg-muted/70 pl-9 pr-8 text-xs font-semibold text-foreground placeholder:text-muted-foreground outline-none focus:border-primary focus:bg-background transition-colors"
				/>
				{#if hub.filters.q}
					<button
						type="button"
						onclick={() => hub.removeChip('q')}
						aria-label="Clear search"
						class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
					>
						<X class="size-3.5" />
					</button>
				{/if}
			</div>

			<!-- Quick Date Presets -->
			<div class="inline-flex items-center rounded-xl border border-border bg-muted/60 p-0.5 shrink-0">
				{#each DATE_PRESETS as dp (dp.id)}
					{@const active = hub.activeDatePreset === dp.id}
					<button
						type="button"
						onclick={() => hub.applyDatePreset(dp.id)}
						class="h-8 px-2.5 rounded-lg text-[11px] font-bold transition-all cursor-pointer {active
							? 'bg-background text-primary shadow-2xs'
							: 'text-muted-foreground hover:text-foreground'}"
					>
						{dp.label}
					</button>
				{/each}
			</div>

			<!-- Action Controls -->
			<div class="flex items-center gap-2 flex-wrap">
				<!-- Active / Archived -->
				<button
					type="button"
					onclick={() => {
						hub.filters.archived = !hub.filters.archived;
						hub.applyAndReload(true);
					}}
					class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {hub.filters.archived
						? 'border-primary bg-primary/10 text-primary'
						: 'border-border bg-card text-foreground hover:bg-accent'}"
				>
					<Archive class="size-3.5" />
					<span>{hub.filters.archived ? 'Archived' : 'Active'}</span>
				</button>

				<!-- Live Polling Toggle -->
				<button
					type="button"
					onclick={() => (hub.autoRefresh = !hub.autoRefresh)}
					title="Toggle 20s live polling"
					class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {hub.autoRefresh
						? 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
						: 'border-border bg-card text-muted-foreground'}"
				>
					<span
						class="size-2 rounded-full {hub.autoRefresh
							? 'bg-emerald-500 animate-pulse'
							: 'bg-muted-foreground'}"
					></span>
					<span>{hub.autoRefresh ? 'Live' : 'Paused'}</span>
					{#if hub.autoRefresh}
						<Pause class="size-3 opacity-70" />
					{:else}
						<Play class="size-3 opacity-70" />
					{/if}
				</button>

				<!-- Advanced Filters Toggle -->
				<button
					type="button"
					onclick={() => {
						hub.advancedOpen = !hub.advancedOpen;
						if (hub.advancedOpen) void hub.ensureRefOptions();
					}}
					aria-expanded={hub.advancedOpen}
					class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {hub.advancedOpen ||
					hub.advancedFilterCount > 0
						? 'border-primary bg-primary/10 text-primary'
						: 'border-border bg-card text-foreground hover:bg-accent'}"
				>
					<SlidersHorizontal class="size-3.5" />
					<span>Filters</span>
					{#if hub.advancedFilterCount > 0}
						<span class="rounded-full bg-primary px-1.5 py-0.2 text-[10px] font-bold text-white">
							{hub.advancedFilterCount}
						</span>
					{/if}
				</button>

				<!-- CSV Export -->
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => hub.exportCsv()}
					disabled={hub.exporting}
					class="h-9 px-3 rounded-xl border-border bg-card text-xs font-bold cursor-pointer gap-1.5"
				>
					{#if hub.exporting}
						<Loader2 class="size-3.5 animate-spin" />
					{:else}
						<Download class="size-3.5 text-muted-foreground" />
					{/if}
					<span>CSV</span>
				</Button>
			</div>
		</div>

		<!-- Row 3: Active Filter Chips -->
		{#if hub.activeChips.length > 0}
			<div class="flex items-center gap-1.5 flex-wrap pt-1 border-t border-border/60">
				<span class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground mr-1">
					Active:
				</span>
				{#each hub.activeChips as chip (chip.key)}
					<button
						type="button"
						onclick={() => hub.removeChip(chip.key)}
						class="inline-flex items-center gap-1 rounded-full border border-primary/25 bg-primary/10 px-2.5 py-0.5 text-[11px] font-semibold text-primary hover:bg-primary/15 cursor-pointer transition-colors"
					>
						<span class="opacity-75">{chip.label}:</span>
						<span class="font-bold max-w-[140px] truncate">{chip.value}</span>
						<X class="size-3 ml-0.5" />
					</button>
				{/each}
				<button
					type="button"
					onclick={() => hub.clearAllFilters()}
					class="ml-auto text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:underline cursor-pointer"
				>
					Clear all
				</button>
			</div>
		{/if}
	</CardContent>
</Card>
