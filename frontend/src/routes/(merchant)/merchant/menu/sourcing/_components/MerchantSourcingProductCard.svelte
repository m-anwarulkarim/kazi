<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import {
		Package,
		ShieldCheck,
		Clock,
		Truck,
		Eye,
		CheckCircle2,
		AlertTriangle,
		Plus
	} from 'lucide-svelte';

	let {
		item,
		keyId,
		priceValue = $bindable(0),
		categoryId = $bindable(''),
		categories = [],
		maxMarkupPct = 25,
		importing = false,
		importedState = null,
		proxyImage,
		fmtMinor,
		onInspect,
		onImport
	}: {
		item: any;
		keyId: string;
		priceValue: number;
		categoryId: string;
		categories: Array<{ id: string; name: string }>;
		maxMarkupPct: number;
		importing: boolean;
		importedState?: { status: string; message?: string } | null;
		proxyImage: (rawUrl?: string, key?: string) => string;
		fmtMinor: (minor: number, cur?: string) => string;
		onInspect: () => void;
		onImport: () => void;
	} = $props();

	const markup = $derived.by(() => {
		const src = Number(item.source_cost_minor || 0);
		if (src <= 0) return 0;
		const sellMinor = Math.round((Number(priceValue) || 0) * 100);
		if (sellMinor <= src) return 0;
		return ((sellMinor - src) / src) * 100;
	});

	const overCap = $derived(markup > maxMarkupPct + 0.01);
</script>

<div class="rounded-2xl border border-border/80 bg-background p-4 space-y-3.5 shadow-2xs hover:border-primary/40 transition-colors">
	<div class="flex gap-3">
		<button
			type="button"
			onclick={onInspect}
			class="shrink-0 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary cursor-pointer"
			aria-label={`Inspect ${item.title}`}
		>
			{#if item.image_url}
				<img
					src={proxyImage(item.image_url, item.candidate_key)}
					alt={item.title}
					class="h-16 w-16 rounded-xl border border-border object-cover bg-muted hover:opacity-90 transition-opacity"
				/>
			{:else}
				<div class="flex h-16 w-16 items-center justify-center rounded-xl border border-dashed border-border bg-muted text-muted-foreground">
					<Package class="h-6 w-6" />
				</div>
			{/if}
		</button>
		<div class="min-w-0 flex-1 space-y-1">
			<div class="flex flex-wrap items-center gap-1.5">
				<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-bold gap-0.5">
					<ShieldCheck class="h-2.5 w-2.5" />
					KAZI Verified Sourcing
				</Badge>
				{#if item.confidence_score}
					<Badge variant="outline" class="text-[10px] font-bold">Match {item.confidence_score}%</Badge>
				{/if}
				{#if item.origin_country}
					<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
						Origin: {item.origin_country}
					</Badge>
				{/if}
				{#if item.eta_label}
					<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
						<Clock class="h-2.5 w-2.5" />
						{item.eta_label}
					</Badge>
				{/if}
			</div>
			<button
				type="button"
				onclick={onInspect}
				class="block text-left text-xs font-black text-foreground dark:text-white line-clamp-2 hover:text-primary transition-colors cursor-pointer"
			>
				{item.title}
			</button>
			{#if item.brand}
				<p class="text-[11px] text-muted-foreground">{item.brand}</p>
			{/if}
		</div>
	</div>

	<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 rounded-xl bg-muted/70 border border-border p-3 text-xs">
		<div>
			<span class="block text-[10px] font-bold text-muted-foreground">Source Price</span>
			<span class="font-mono font-black text-foreground dark:text-white">
				{fmtMinor(item.source_cost_minor, item.currency)}
			</span>
			<div class="mt-0.5">
				{#if item.delivery_price_unconfirmed}
					<span class="inline-flex items-center rounded-md bg-amber-100 dark:bg-amber-950/70 px-1.5 py-0.5 text-[9px] font-bold text-amber-800 dark:text-amber-300">
						Shipping confirmed on quote
					</span>
				{:else if item.delivery_charge_minor === 0}
					<span class="inline-flex items-center gap-0.5 rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-1.5 py-0.5 text-[9px] font-black text-emerald-700 dark:text-emerald-300">
						<Truck class="h-2.5 w-2.5" />
						Free Delivery
					</span>
				{:else if (item.delivery_charge_minor ?? 0) > 0}
					<span class="block text-[10px] font-mono text-muted-foreground">
						+ Delivery: {fmtMinor(item.delivery_charge_minor, item.currency)}
					</span>
				{/if}
			</div>
			<span class="block text-[10px] text-muted-foreground mt-0.5">
				Max: {fmtMinor(item.max_allowed_price_minor, item.currency)}
			</span>
		</div>
		<div>
			<label for={`price-${keyId}`} class="block text-[10px] font-bold text-muted-foreground">Your Selling Price</label>
			<Input
				id={`price-${keyId}`}
				type="text"
				inputmode="decimal"
				bind:value={priceValue}
				class="h-8 text-xs font-mono mt-0.5 {overCap ? 'border-rose-500 ring-1 ring-rose-500/30' : ''}"
			/>
			<span class="block text-[10px] font-bold mt-0.5 {overCap ? 'text-rose-600' : 'text-emerald-600'}">
				Markup: {markup.toFixed(1)}% {overCap ? `(max ${maxMarkupPct}%)` : ''}
			</span>
		</div>
		<div>
			<span class="block text-[10px] font-bold text-muted-foreground mb-0.5">Store Category</span>
			<FilterDropdown
				value={categoryId || 'ALL'}
				options={categories.map((c): FilterOption => ({ value: c.id, label: c.name }))}
				allLabel="Uncategorized"
				placeholder="Search category..."
				widthClass="w-full"
				menuWidthClass="w-64"
				onchange={(val) => (categoryId = val === 'ALL' ? '' : val)}
			/>
		</div>
	</div>

	<div class="flex flex-wrap items-center justify-between gap-2">
		<Button
			type="button"
			size="sm"
			variant="outline"
			onclick={onInspect}
			class="h-8 rounded-xl border-primary/30 text-primary hover:bg-primary/5 text-xs font-bold gap-1 cursor-pointer"
		>
			<Eye class="h-3.5 w-3.5" />
			<span>Inspect &amp; Actions</span>
		</Button>

		{#if importedState}
			{#if importedState.status === 'approved'}
				<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[11px] font-bold gap-1">
					<CheckCircle2 class="h-3.5 w-3.5" />
					Published to Store
				</Badge>
			{:else}
				<Badge class="bg-amber-50 text-amber-800 border border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 text-[11px] font-bold gap-1">
					<AlertTriangle class="h-3.5 w-3.5" />
					Routed to Admin Review
				</Badge>
			{/if}
		{:else}
			<Button
				type="button"
				size="sm"
				disabled={overCap || importing}
				onclick={onImport}
				class="h-8 rounded-xl bg-primary hover:bg-[#493CE8] text-white text-xs font-bold gap-1 cursor-pointer"
			>
				<Plus class="h-3.5 w-3.5" />
				<span>{importing ? 'Adding...' : 'Add to My Store'}</span>
			</Button>
		{/if}
	</div>
</div>
