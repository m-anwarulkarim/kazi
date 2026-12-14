<script lang="ts">
	import { safeHref } from '$lib/utils/safe-href';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		Play,
		RefreshCw,
		CheckCircle2,
		Sparkles,
		Clock,
		Eye,
		X,
		BookOpen,
		ChefHat,
		PackageCheck,
		Pill,
		Store,
		Wallet,
		ShieldCheck,
		ArrowRight
	} from 'lucide-svelte';
	import { merchantStore } from '../_lib/merchant.svelte';

	interface Tutorial {
		id: string;
		title: string;
		title_bn?: string;
		description?: string;
		description_bn?: string;
		video_source: string;
		video_url: string;
		video_id?: string;
		thumbnail_url?: string;
		duration_seconds: number;
		audience: string;
		category: string;
		tags?: string[];
		action_label?: string;
		action_label_bn?: string;
		action_url?: string;
		key_takeaways?: string[];
		key_takeaways_bn?: string[];
		sort_order: number;
		is_featured: boolean;
		is_active: boolean;
		views_count: number;
		created_at: string;
	}

	let loading = $state(true);
	let tutorials = $state<Tutorial[]>([]);
	let categories = $state<string[]>([]);
	let selectedCategory = $state<string>('all');
	let searchQuery = $state('');

	// Active Video Player Modal
	let activeVideo = $state<Tutorial | null>(null);

	const isBn = $derived(i18n.locale === 'bn');

	function formatDuration(sec: number): string {
		const m = Math.floor(sec / 60);
		const s = sec % 60;
		return `${m}:${s < 10 ? '0' : ''}${s}`;
	}

	function getCategoryLabel(cat: string): string {
		switch (cat.toLowerCase()) {
			case 'operations':
				return t('store_kitchen_operations');
			case 'finance':
				return t('payouts_finance');
			case 'safety':
				return t('safety_hygiene');
			case 'features':
				return t('features_tools');
			case 'onboarding':
				return t('getting_started');
			default:
				return cat.charAt(0).toUpperCase() + cat.slice(1);
		}
	}

	function getCategoryIcon(cat: string) {
		switch (cat.toLowerCase()) {
			case 'operations': {
				const k = merchantStore.verticalConfig.orderLabels.actionIconKey;
				return k === 'cooking-pot' ? ChefHat : k === 'pill' ? Pill : k === 'store' ? Store : PackageCheck;
			}
			case 'finance':
				return Wallet;
			case 'safety':
				return ShieldCheck;
			default:
				return BookOpen;
		}
	}

	const featuredVideo = $derived.by(() => {
		return tutorials.find((item) => item.is_featured) || tutorials[0] || null;
	});

	const categoryFilteredTutorials = $derived.by(() => {
		if (selectedCategory === 'all') return tutorials;
		return tutorials.filter((item) => item.category === selectedCategory);
	});

	const filteredTutorials = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return categoryFilteredTutorials;
		return categoryFilteredTutorials.filter((item) =>
			(item.title ?? '').toLowerCase().includes(q) ||
			(item.title_bn ?? '').toLowerCase().includes(q) ||
			(item.description ?? '').toLowerCase().includes(q) ||
			(item.description_bn ?? '').toLowerCase().includes(q) ||
			(item.category ?? '').toLowerCase().includes(q) ||
			(Array.isArray(item.tags) ? item.tags.join(' ') : '').toLowerCase().includes(q)
		);
	});

	// Group by category for shelf view when no specific category is selected
	const shelfGroups = $derived.by(() => {
		if (selectedCategory !== 'all' || searchQuery.trim()) {
			return [{ category: selectedCategory, items: filteredTutorials }];
		}

		const map = new Map<string, Tutorial[]>();
		for (const item of filteredTutorials) {
			const group = map.get(item.category) || [];
			group.push(item);
			map.set(item.category, group);
		}

		return Array.from(map.entries()).map(([category, items]) => ({
			category,
			items
		}));
	});

	async function fetchTutorials() {
		loading = true;
		try {
			const res = await api.get<{ tutorials: Tutorial[]; categories: string[] }>('/tutorials?audience=merchant');
			if (res.success && res.data) {
				tutorials = res.data.tutorials || [];
				categories = res.data.categories || [];
			} else {
				toast.error(res.message || 'Failed to load video guides');
			}
		} catch (e: any) {
			toast.error(e.message || 'Error loading tutorials');
		} finally {
			loading = false;
		}
	}

	function playVideo(tut: Tutorial) {
		activeVideo = tut;
		api.post(`/tutorials/${tut.id}/view`, {}).then(() => {
			tut.views_count += 1;
		}).catch(() => {});
	}

	onMount(() => {
		fetchTutorials();
	});
</script>

<div class="space-y-8 p-4 md:p-8 max-w-7xl mx-auto">
	<!-- Top Academy Header -->
	<div class="flex flex-col md:flex-row md:items-end justify-between gap-4 border-b border-border/40 pb-6">
		<div class="space-y-1.5">
			<div class="flex items-center gap-2">
				<div class="p-2 bg-primary/10 text-primary rounded-2xl">
					<Video class="w-6 h-6" />
				</div>
				<h1 class="text-2xl md:text-3xl font-extrabold tracking-tight">
					{t('merchant_academy_video_guides')}
				</h1>
				<Badge variant="outline" class="bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300 border-blue-200 text-xs">
					{t('help_center')}
				</Badge>
			</div>
			<p class="text-sm text-muted-foreground max-w-2xl">
				{t('master_kitchen_operations_manage_live_orders_confi')}
			</p>
		</div>
	</div>

	<!-- Search & Category Filter Toolbar -->
	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search lessons, tutorials, categories, or keywords..."
		compact
		resultCount={filteredTutorials.length}
		totalCount={categoryFilteredTutorials.length}
	/>

	<!-- Category Filter Pills -->
	<div class="flex items-center gap-2 overflow-x-auto pb-2 scrollbar-none">
		<button
			type="button"
			class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap cursor-pointer {selectedCategory === 'all' ? 'bg-primary text-primary-foreground shadow-sm' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
			onclick={() => (selectedCategory = 'all')}
		>
			{t('all_tutorials')}
		</button>
		{#each categories as cat}
			{@const CatIcon = getCategoryIcon(cat)}
			<button
				type="button"
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap flex items-center gap-1.5 cursor-pointer {selectedCategory === cat ? 'bg-primary text-primary-foreground shadow-sm' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = cat)}
			>
				<CatIcon class="w-3.5 h-3.5" />
				<span>{getCategoryLabel(cat)}</span>
			</button>
		{/each}
	</div>

	<!-- Hero Featured Video (When showing all and no search) -->
	{#if selectedCategory === 'all' && !searchQuery.trim() && featuredVideo}
		<div class="relative bg-gradient-to-br from-card to-muted/40 rounded-3xl border border-border/60 overflow-hidden shadow-sm p-6 md:p-8">
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
				<!-- Video Thumbnail / Play Trigger -->
				<button
					type="button"
					class="lg:col-span-7 relative aspect-video bg-black rounded-2xl overflow-hidden cursor-pointer group shadow-lg text-left"
					onclick={() => playVideo(featuredVideo)}
				>
					<img
						src={featuredVideo.thumbnail_url || 'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg'}
						alt={featuredVideo.title}
						class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500 opacity-90 group-hover:opacity-100"
					/>
					<!-- Play Button -->
					<div class="absolute inset-0 flex items-center justify-center bg-black/25 group-hover:bg-black/35 transition-colors">
						<div class="w-16 h-16 rounded-full bg-primary text-primary-foreground flex items-center justify-center shadow-xl group-hover:scale-110 transition-transform">
							<Play class="w-8 h-8 ml-1 fill-current" />
						</div>
					</div>
					<!-- Duration Badge -->
					<div class="absolute bottom-3 right-3 bg-black/80 backdrop-blur-xs text-white text-xs font-medium px-2.5 py-1 rounded-lg flex items-center gap-1">
						<Clock class="w-3.5 h-3.5" />
						<span>{formatDuration(featuredVideo.duration_seconds)}</span>
					</div>
					<!-- Featured Tag -->
					<div class="absolute top-3 left-3 bg-amber-500 text-white text-xs font-bold px-3 py-1 rounded-full flex items-center gap-1.5 shadow-md">
						<Sparkles class="w-3.5 h-3.5 fill-white" />
						<span>{t('featured_guide')}</span>
					</div>
				</button>

				<!-- Hero Content & Takeaways -->
				<div class="lg:col-span-5 space-y-4">
					<div class="space-y-2">
						<span class="text-xs font-semibold uppercase tracking-wider text-primary bg-primary/10 px-3 py-1 rounded-full inline-block">
							{getCategoryLabel(featuredVideo.category)}
						</span>
						<h2 class="text-xl md:text-2xl font-bold tracking-tight text-foreground leading-snug">
							{isBn ? featuredVideo.title_bn || featuredVideo.title : featuredVideo.title}
						</h2>
						<p class="text-xs text-muted-foreground leading-relaxed">
							{isBn ? featuredVideo.description_bn || featuredVideo.description : featuredVideo.description}
						</p>
					</div>

					<!-- Key Takeaways Preview -->
					{#if (featuredVideo.key_takeaways && featuredVideo.key_takeaways.length > 0) || (featuredVideo.key_takeaways_bn && featuredVideo.key_takeaways_bn.length > 0)}
						<div class="p-4 bg-muted/40 rounded-2xl border border-border/50 space-y-2">
							<span class="text-xs font-bold text-foreground flex items-center gap-1.5">
								<CheckCircle2 class="w-4 h-4 text-emerald-500" />
								{t('key_takeaways_129')}
							</span>
							<ul class="space-y-1.5 text-xs text-muted-foreground">
								{#each isBn ? featuredVideo.key_takeaways_bn || featuredVideo.key_takeaways || [] : featuredVideo.key_takeaways || [] as point}
									<li class="flex items-start gap-2">
										<span class="text-primary font-bold">•</span>
										<span>{point}</span>
									</li>
								{/each}
							</ul>
						</div>
					{/if}

					<!-- Action Buttons -->
					<div class="flex flex-wrap items-center gap-3 pt-2">
						<Button onclick={() => playVideo(featuredVideo)} class="gap-2 rounded-2xl bg-primary text-primary-foreground shadow-sm cursor-pointer">
							<Play class="w-4 h-4 fill-current" />
							<span>{t('watch_tutorial')}</span>
						</Button>

						{#if safeHref(featuredVideo.action_url)}
							<a
								href={safeHref(featuredVideo.action_url)}
								class="inline-flex items-center gap-1.5 text-xs font-medium px-4 py-2.5 rounded-2xl bg-card border border-border/60 hover:bg-muted/50 text-foreground transition-colors"
							>
								<span>{featuredVideo.action_label || 'Go to Page'}</span>
								<ArrowRight class="w-3.5 h-3.5" />
							</a>
						{/if}
					</div>
				</div>
			</div>
		</div>
	{/if}

	<!-- Shelves or Search Grid -->
	{#if loading}
		<div class="py-16 text-center text-muted-foreground space-y-2">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-primary opacity-60" />
			<p class="text-sm">{t('loading_tutorials')}</p>
		</div>
	{:else if filteredTutorials.length === 0}
		<div class="py-16 text-center border border-dashed border-border/60 rounded-3xl bg-muted/20 space-y-3">
			<Video class="w-12 h-12 text-muted-foreground mx-auto opacity-40" />
			<div class="space-y-1">
				<h3 class="font-medium text-foreground">
					{searchQuery.trim().length > 0 ? 'No lessons match your search' : t('no_video_tutorials_found')}
				</h3>
				<p class="text-xs text-muted-foreground max-w-sm mx-auto">
					{t('no_tutorials_match_your_search_query_try_searching')}
				</p>
			</div>
			<div class="flex items-center justify-center gap-2 flex-wrap">
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="cursor-pointer">
						Clear search
					</Button>
				{/if}
				{#if selectedCategory !== 'all'}
					<Button variant="outline" size="sm" onclick={() => { selectedCategory = 'all'; searchQuery = ''; }} class="cursor-pointer">
						{t('view_all_tutorials')}
					</Button>
				{/if}
			</div>
		</div>
	{:else}
		<!-- Render Shelves -->
		<div class="space-y-10">
			{#each shelfGroups as shelf}
				{#if shelf.items.length > 0}
					<div class="space-y-4">
						<!-- Shelf Header -->
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2">
								<h2 class="text-lg md:text-xl font-bold tracking-tight text-foreground">
									{shelf.category === 'all' ? t('all_tutorials') : getCategoryLabel(shelf.category)}
								</h2>
								<span class="text-xs bg-muted text-muted-foreground px-2 py-0.5 rounded-full font-medium">
									{formatNumber(shelf.items.length)}
								</span>
							</div>
						</div>

						<!-- Shelf Cards Grid -->
						<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
							{#each shelf.items as tut (tut.id)}
								<button
									type="button"
									class="flex flex-col bg-card rounded-2xl border border-border/60 overflow-hidden shadow-xs hover:shadow-md transition-all group cursor-pointer text-left"
									onclick={() => playVideo(tut)}
								>
									<!-- Thumbnail -->
									<div class="relative aspect-video w-full bg-muted/60 overflow-hidden">
										<img
											src={tut.thumbnail_url || 'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg'}
											alt={tut.title}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
										/>
										<!-- Play Overlay -->
										<div class="absolute inset-0 flex items-center justify-center bg-black/20 group-hover:bg-black/35 transition-colors">
											<div class="w-11 h-11 rounded-full bg-background/90 text-primary flex items-center justify-center shadow-lg group-hover:scale-110 transition-transform">
												<Play class="w-5 h-5 ml-0.5 fill-current" />
											</div>
										</div>
										<!-- Duration -->
										<div class="absolute bottom-2.5 right-2.5 bg-black/80 backdrop-blur-xs text-white text-[11px] font-medium px-2 py-0.5 rounded-md flex items-center gap-1 shadow-xs">
											{formatDuration(tut.duration_seconds)}
										</div>
									</div>

									<!-- Card Body -->
									<div class="p-4 flex-1 flex flex-col justify-between space-y-3 w-full">
										<div class="space-y-2">
											<div class="flex items-center justify-between text-[11px] text-muted-foreground">
												<span class="font-semibold text-primary uppercase tracking-wider text-[10px]">
													{getCategoryLabel(tut.category)}
												</span>
												<span class="flex items-center gap-1">
													<Eye class="w-3 h-3" />
													{formatNumber(tut.views_count)}
												</span>
											</div>

											<h3 class="font-bold text-sm text-foreground line-clamp-2 group-hover:text-primary transition-colors">
												{isBn ? tut.title_bn || tut.title : tut.title}
											</h3>

											<p class="text-xs text-muted-foreground line-clamp-2">
												{isBn ? tut.description_bn || tut.description : tut.description}
											</p>
										</div>

										<!-- Action CTA snippet if available -->
										{#if tut.action_url}
											<div class="pt-2 border-t border-border/40 flex items-center justify-between text-xs text-primary font-medium">
												<span>{tut.action_label || 'Action'}</span>
												<ArrowRight class="w-3.5 h-3.5 group-hover:translate-x-1 transition-transform" />
											</div>
										{/if}
									</div>
								</button>
							{/each}
						</div>
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</div>

<!-- Video Player & Takeaway Modal -->
{#if activeVideo}
	<div class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-4">
		<div class="bg-card border border-border/60 rounded-3xl w-full max-w-3xl overflow-hidden shadow-2xl space-y-0">
			<!-- Video Player -->
			<div class="relative aspect-video bg-black">
				{#if activeVideo.video_id}
					<iframe
						src="https://www.youtube.com/embed/{activeVideo.video_id}?autoplay=1&rel=0"
						title={activeVideo.title}
						class="w-full h-full border-0"
						allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
						allowfullscreen
					></iframe>
				{:else}
					<video src={activeVideo.video_url} controls autoplay class="w-full h-full object-contain">
						<track kind="captions" />
					</video>
				{/if}
			</div>

			<!-- Video Info & Takeaways -->
			<div class="p-6 space-y-4 max-h-[45vh] overflow-y-auto">
				<div class="flex items-start justify-between gap-4">
					<div class="space-y-1">
						<div class="flex items-center gap-2">
							<span class="text-xs font-semibold text-primary bg-primary/10 px-2.5 py-0.5 rounded-full">
								{getCategoryLabel(activeVideo.category)}
							</span>
							<span class="text-xs text-muted-foreground flex items-center gap-1">
								<Eye class="w-3.5 h-3.5" />
								{formatNumber(activeVideo.views_count)} {t('views')}
							</span>
						</div>
						<h2 class="text-lg md:text-xl font-bold text-foreground">
							{isBn ? activeVideo.title_bn || activeVideo.title : activeVideo.title}
						</h2>
						<p class="text-xs text-muted-foreground leading-relaxed">
							{isBn ? activeVideo.description_bn || activeVideo.description : activeVideo.description}
						</p>
					</div>

					<button
						type="button"
						class="p-2 rounded-full hover:bg-muted text-muted-foreground hover:text-foreground shrink-0 cursor-pointer"
						onclick={() => (activeVideo = null)}
					>
						<X class="w-5 h-5" />
					</button>
				</div>

				<!-- Key Takeaways Box -->
				{#if (activeVideo.key_takeaways && activeVideo.key_takeaways.length > 0) || (activeVideo.key_takeaways_bn && activeVideo.key_takeaways_bn.length > 0)}
					<div class="p-4 bg-muted/40 rounded-2xl border border-border/50 space-y-2">
						<span class="text-xs font-bold text-foreground flex items-center gap-1.5">
							<CheckCircle2 class="w-4 h-4 text-emerald-500" />
							{t('key_takeaways_cheat_sheet')}
						</span>
						<ul class="space-y-1.5 text-xs text-muted-foreground">
							{#each isBn ? activeVideo.key_takeaways_bn || activeVideo.key_takeaways || [] : activeVideo.key_takeaways || [] as point}
								<li class="flex items-start gap-2">
									<span class="text-primary font-bold">•</span>
									<span>{point}</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}

				<!-- Modal Footer with CTA Button -->
				<div class="flex items-center justify-between pt-2 border-t border-border/40">
					<Button variant="outline" size="sm" onclick={() => (activeVideo = null)} class="cursor-pointer">
						{t('close')}
					</Button>

					{#if safeHref(activeVideo.action_url)}
						<a
							href={safeHref(activeVideo.action_url)}
							class="inline-flex items-center gap-2 text-xs font-semibold bg-primary text-primary-foreground px-5 py-2.5 rounded-2xl shadow-sm hover:bg-primary/90 transition-all"
						>
							<span>{activeVideo.action_label || 'Go to Feature'}</span>
							<ArrowRight class="w-4 h-4" />
						</a>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
