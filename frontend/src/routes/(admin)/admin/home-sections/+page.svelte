<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowDown,
		ArrowUp,
		ExternalLink,
		Gift,
		Globe,
		Heart,
		LayoutGrid,
		Loader2,
		Megaphone,
		PackageCheck,
		Repeat,
		Pencil,
		Plus,
		ShieldCheck,
		Store,
		Trash2,
		TrendingUp,
		Trophy
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import type { HomeScope, HomeSection, HomeSectionConfig } from '$lib/components/home/home-types';
	import type { HomeSectionBusinessType } from './_components/HomeSectionForm.svelte';

	const TYPES: Record<HomeSection['type'], { label: string; icon: typeof Heart; scope?: boolean }> =
		{
			recommended: { label: 'Recommended for you', icon: Heart, scope: true },
			services: { label: 'Services (local)', icon: LayoutGrid },
			global_services: { label: 'Global services', icon: Globe },
			ad_slot: { label: 'Ad slot', icon: Megaphone },
			collection_teaser: { label: 'Collection banner', icon: PackageCheck },
			category_stores: { label: 'Stores of one category', icon: Store, scope: true },
			trending: { label: 'Trending stores', icon: TrendingUp, scope: true },
			popular: { label: 'All-time popular', icon: Trophy, scope: true },
			reorder: { label: 'Order again (customer\'s past products)', icon: Repeat },
			trust: { label: 'Trust & partner portals', icon: ShieldCheck },
			deals_rewards: { label: 'Deals & Rewards strip', icon: Gift }
		};

	const SCOPES: Record<HomeScope, { label: string }> = {
		local: { label: 'Local' },
		global: { label: 'Global' },
		collection: { label: 'Collection' }
	};

	/** products when the rail lists products (explicitly, or by default for Global / Collection and Order again) */
	const cardsOf = (s: HomeSection): 'stores' | 'products' | 'products_and_stores' => {
		const c = (s.config ?? {}) as HomeSectionConfig;
		if (s.type === 'reorder') return 'products';
		return c.cards ?? (scopeOf(s) === 'local' ? 'stores' : 'products');
	};

	const scopeOf = (s: HomeSection): HomeScope =>
		((s.config ?? {}) as HomeSectionConfig).scope ?? 'local';

	let sections = $state<HomeSection[]>([]);
	let businessTypes = $state<HomeSectionBusinessType[]>([]);
	let activeCountries = $state<Array<{ code: string; name: string }>>([]);
	let countryFilter = $state<string>('ALL');
	let loading = $state(true);
	let failed = $state(false);
	let busyId = $state('');

	function scheduleState(s: HomeSection): 'scheduled' | 'live' | 'expired' | null {
		if (!s.starts_at && !s.ends_at) return null;
		const now = Date.now();
		const start = s.starts_at ? new Date(s.starts_at).getTime() : null;
		const end = s.ends_at ? new Date(s.ends_at).getTime() : null;
		if (start && !Number.isNaN(start) && now < start) return 'scheduled';
		if (end && !Number.isNaN(end) && now > end) return 'expired';
		return 'live';
	}

	const titleOf = (s: HomeSection) =>
		(s as any).title || s.title_en || TYPES[s.type].label;

	const regionText = (s: HomeSection) => {
		const parts = [...(s.allowed_countries ?? []), ...(s.allowed_cities ?? [])];
		return parts.length ? parts.join(', ') : 'Everywhere';
	};

	const detailOf = (s: HomeSection) => {
		const c = (s.config ?? {}) as HomeSectionConfig;
		if (s.type === 'category_stores') {
			const match = businessTypes.find((b) => b.slug === c.business_type);
			return match?.label || match?.label_en || c.business_type || '';
		}
		if (s.type === 'ad_slot') return c.placement === 'featured' ? 'Featured stores' : 'Banner';
		return '';
	};

	let searchQuery = $state('');

	const filteredSections = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return sections.filter((s) => {
			if (countryFilter !== 'ALL') {
				const allowed = (s.allowed_countries ?? []).map((c) => c.toUpperCase());
				if (allowed.length > 0 && !allowed.includes(countryFilter) && !allowed.includes('ALL')) {
					return false;
				}
			}
			if (!q) return true;
			return (
				(titleOf(s) ?? '').toLowerCase().includes(q) ||
				(s.key ?? '').toLowerCase().includes(q) ||
				(s.type ?? '').toLowerCase().includes(q) ||
				(TYPES[s.type]?.label ?? '').toLowerCase().includes(q) ||
				(detailOf(s) ?? '').toLowerCase().includes(q) ||
				(regionText(s) ?? '').toLowerCase().includes(q) ||
				(s.is_active ? 'active visible' : 'hidden inactive').includes(q) ||
				(s.is_system ? 'built-in system' : '').includes(q)
			);
		});
	});

	let removeTarget = $state<HomeSection | null>(null);
	let removing = $state(false);

	async function load() {
		loading = true;
		failed = false;
		try {
			const [s, b, c] = await Promise.all([
				api.get<HomeSection[]>('/home/admin/sections'),
				api.get<HomeSectionBusinessType[]>('/admin/business-types').catch(() => null),
				api.get<Array<{ code: string; name: string; is_active: boolean }>>('/admin/countries').catch(() => null)
			]);
			sections = s.success && Array.isArray(s.data) ? s.data : [];
			businessTypes = b && b.success && Array.isArray(b.data) ? b.data : [];
			activeCountries =
				c && c.success && Array.isArray(c.data)
					? c.data.filter((x) => x.is_active).map((x) => ({ code: x.code.toUpperCase(), name: x.name }))
					: [];
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}
	onMount(load);

	const errText = (e: unknown, fallback: string) =>
		e instanceof Error && e.message ? e.message : fallback;

	async function toggle(s: HomeSection) {
		if (busyId) return;
		busyId = s.id;
		try {
			await api.patch(`/home/admin/sections/${s.id}/toggle`, {});
			sections = sections.map((x) => (x.id === s.id ? { ...x, is_active: !x.is_active } : x));
		} catch (e) {
			toast.error(errText(e, 'Could not change visibility'));
		} finally {
			busyId = '';
		}
	}

	async function move(index: number, dir: -1 | 1) {
		const target = index + dir;
		if (target < 0 || target >= sections.length || busyId) return;
		const before = sections;
		const next = [...sections];
		[next[index], next[target]] = [next[target], next[index]];
		sections = next;
		try {
			await api.put('/home/admin/sections/reorder', { ids: next.map((x) => x.id) });
		} catch (e) {
			sections = before;
			toast.error(errText(e, 'Could not save the new order'));
		}
	}

	async function confirmRemove() {
		const s = removeTarget;
		if (!s || removing) return;
		removing = true;
		try {
			await api.delete(`/home/admin/sections/${s.id}`);
			sections = sections.filter((x) => x.id !== s.id);
			removeTarget = null;
			toast.success('Section removed');
		} catch (e) {
			toast.error(errText(e, 'Could not remove section'));
		} finally {
			removing = false;
		}
	}

</script>

<svelte:head><title>Homepage Layout | Admin</title></svelte:head>

<div class="mx-auto max-w-4xl space-y-5 p-4 sm:p-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black tracking-tight">Homepage Layout</h1>
			<p class="mt-1 max-w-xl text-sm text-muted-foreground">
				The homepage is rendered from these sections, top to bottom. Reorder them, hide them, or add
				more. Changes go live immediately.
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				href="/"
				target="_blank"
				rel="noopener noreferrer"
				class="gap-1.5"
			>
				<ExternalLink class="h-4 w-4" />
				View Homepage
			</Button>
			<a href="/admin/home-sections/new">
				<Button size="sm" class="gap-1.5 rounded-xl bg-[#5B4DFF] text-white hover:bg-[#4838F5]">
					<Plus class="h-4 w-4" />
					Add Section
				</Button>
			</a>
		</div>
	</div>

	<p class="flex items-start gap-2 rounded-xl border bg-muted/40 p-3 text-xs text-muted-foreground">
		<Megaphone class="mt-0.5 h-4 w-4 shrink-0 text-primary" aria-hidden="true" />
		<span>
			Ad slots show campaigns from the Ads manager — yours and merchants' — matched to the visitor's
			country, city, and schedule. A slot with no matching ad takes no space.
			<a href="/admin/ads" class="font-bold text-primary hover:underline">Manage ads</a>
		</span>
	</p>

	{#if activeCountries.length > 0}
		<div class="flex flex-wrap items-center gap-1.5">
			<span class="text-[11px] font-bold text-slate-500 mr-1">Preview Country:</span>
			<button
				type="button"
				onclick={() => (countryFilter = 'ALL')}
				class="px-2.5 py-1 rounded-lg text-xs font-bold border transition-colors cursor-pointer {countryFilter === 'ALL'
					? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
					: 'bg-white text-slate-600 border-slate-200 hover:border-[#5B4DFF]/50'}"
			>
				All
			</button>
			{#each activeCountries as c (c.code)}
				<button
					type="button"
					onclick={() => (countryFilter = c.code)}
					class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-bold border transition-colors cursor-pointer {countryFilter === c.code
						? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
						: 'bg-white text-slate-700 border-slate-200 hover:border-[#5B4DFF]/50'}"
				>
					<CountryFlag code={c.code} size="xs" />
					<span>{c.code}</span>
				</button>
			{/each}
		</div>
	{/if}

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search sections by title, type, key, region..."
		resultCount={filteredSections.length}
		totalCount={sections.length}
	/>

	{#if loading}
		<div class="space-y-3" role="status" aria-label="Loading">
			{#each Array(5) as _, i (i)}
				<div class="h-20 animate-pulse rounded-2xl bg-muted"></div>
			{/each}
		</div>
	{:else if failed}
		<div class="space-y-3 rounded-2xl border border-dashed py-12 text-center text-sm text-muted-foreground">
			Could not load the homepage layout.
			<div><Button size="sm" variant="outline" onclick={load}>Try again</Button></div>
		</div>
	{:else if filteredSections.length === 0}
		<div class="rounded-2xl border border-dashed py-12 text-center text-sm text-muted-foreground flex flex-col items-center gap-2">
			<p>{searchQuery.trim() ? 'No sections match your search.' : 'No homepage sections yet.'}</p>
			{#if searchQuery.trim()}
				<Button variant="outline" size="sm" class="rounded-xl text-xs mt-1" onclick={() => (searchQuery = '')}>
					Clear search
				</Button>
			{/if}
		</div>
	{:else}
		<ol class="space-y-3">
			{#each filteredSections as s, i (s.id)}
				{@const T = TYPES[s.type]}
				{@const sched = scheduleState(s)}
				<li>
					<Card class={s.is_active ? '' : 'opacity-60'}>
						<CardContent class="flex flex-wrap items-center gap-3 p-4">
							<div class="flex flex-col gap-1">
								<Button
									variant="ghost"
									size="icon"
									class="h-7 w-7"
									disabled={i === 0 || !!searchQuery.trim()}
									onclick={() => move(i, -1)}
									aria-label="Move up"
								>
									<ArrowUp class="h-4 w-4" />
								</Button>
								<Button
									variant="ghost"
									size="icon"
									class="h-7 w-7"
									disabled={i === filteredSections.length - 1 || !!searchQuery.trim()}
									onclick={() => move(i, 1)}
									aria-label="Move down"
								>
									<ArrowDown class="h-4 w-4" />
								</Button>
							</div>
							<span
								class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary"
							>
								<T.icon class="h-5 w-5" />
							</span>
							<div class="min-w-0 flex-1">
								<p class="flex flex-wrap items-center gap-2 font-bold">
									<span class="truncate">{titleOf(s)}</span>
									<Badge variant="secondary" class="text-[10px]">{T.label}</Badge>
									{#if T.scope}
										<Badge class="text-[10px]">{SCOPES[scopeOf(s)].label}</Badge>
									{/if}
									{#if cardsOf(s) === 'products'}
										<Badge variant="outline" class="text-[10px]">Products</Badge>
									{:else if cardsOf(s) === 'products_and_stores'}
										<Badge variant="outline" class="text-[10px]">Products + Stores</Badge>
									{/if}
									{#if s.is_system}
										<Badge variant="outline" class="text-[10px]">Built-in</Badge>
									{/if}
									{#if sched === 'scheduled'}
										<Badge variant="outline" class="text-[10px] bg-amber-50 text-amber-700 border-amber-200">
											Scheduled
										</Badge>
									{:else if sched === 'live'}
										<Badge variant="outline" class="text-[10px] bg-emerald-50 text-emerald-700 border-emerald-200">
											Campaign Live
										</Badge>
									{:else if sched === 'expired'}
										<Badge variant="outline" class="text-[10px] bg-rose-50 text-rose-700 border-rose-200">
											Expired
										</Badge>
									{/if}
								</p>
								<p class="truncate text-xs text-muted-foreground">
									#{i + 1} · {s.key}{#if detailOf(s)} · {detailOf(s)}{/if} · {regionText(s)}
								</p>
							</div>
							<div class="flex items-center gap-2">
								<Switch
									checked={s.is_active}
									disabled={busyId === s.id}
									onCheckedChange={() => toggle(s)}
									aria-label="Show on homepage"
								/>
								<a href={`/admin/home-sections/${s.id}/edit`}>
									<Button variant="outline" size="icon" class="h-9 w-9" aria-label="Edit">
										<Pencil class="h-4 w-4" />
									</Button>
								</a>
								{#if !s.is_system}
									<Button
										variant="outline"
										size="icon"
										class="h-9 w-9 text-destructive"
										onclick={() => (removeTarget = s)}
										aria-label="Remove"
									>
										<Trash2 class="h-4 w-4" />
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				</li>
			{/each}
		</ol>

		{#if !loading && !failed && searchQuery.trim() && filteredSections.length === 0}
			<div class="rounded-2xl border border-dashed py-12 text-center text-sm text-muted-foreground">
				No sections match your search.
				<div class="mt-2">
					<button
						class="text-primary hover:underline"
						onclick={() => (searchQuery = '')}
					>
						Clear search
					</button>
				</div>
			</div>
		{/if}
	{/if}
</div>

<Dialog.Root open={removeTarget !== null} onOpenChange={(o) => !o && (removeTarget = null)}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>Remove this section?</Dialog.Title>
			<Dialog.Description>
				{removeTarget ? titleOf(removeTarget) : ''} — it will disappear from the homepage. You can add
				it again later.
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (removeTarget = null)}>Keep it</Button>
			<Button variant="destructive" onclick={confirmRemove} disabled={removing} class="gap-1.5">
				{#if removing}<Loader2 class="h-4 w-4 animate-spin" />{/if}
				Remove
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
