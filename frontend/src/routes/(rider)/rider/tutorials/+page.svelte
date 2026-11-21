<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		Play,
		Search,
		RefreshCw,
		CheckCircle2,
		ExternalLink,
		Sparkles,
		Clock,
		Eye,
		Bike,
		Wallet,
		Trophy,
		ShieldAlert,
		ArrowRight,
		X,
		BookOpen
	} from 'lucide-svelte';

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
				return isBn ? 'ডেলিভারি ট্রিপ ও নেভিগেশন' : 'Delivery & Navigation';
			case 'finance':
				return isBn ? 'ক্যাশ ইন হ্যান্ড ও ডিপোজিট' : 'Cash & Cashout';
			case 'features':
				return isBn ? 'বোনাস ও ডেইলি কোয়েস্ট' : 'Quests & Bonuses';
			case 'safety':
				return isBn ? 'নিরাপত্তা ও হেলমেট রুলস' : 'Safety & Regulations';
			default:
				return cat.charAt(0).toUpperCase() + cat.slice(1);
		}
	}

	const filteredTutorials = $derived.by(() => {
		return tutorials.filter((item) => {
			if (selectedCategory !== 'all' && item.category !== selectedCategory) {
				return false;
			}
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				const tEn = (item.title || '').toLowerCase();
				const tBn = (item.title_bn || '').toLowerCase();
				const descEn = (item.description || '').toLowerCase();
				const descBn = (item.description_bn || '').toLowerCase();
				if (!tEn.includes(q) && !tBn.includes(q) && !descEn.includes(q) && !descBn.includes(q)) {
					return false;
				}
			}
			return true;
		});
	});

	async function fetchTutorials() {
		loading = true;
		try {
			const res = await api.get<{ tutorials: Tutorial[]; categories: string[] }>('/tutorials?audience=rider');
			if (res.success && res.data) {
				tutorials = res.data.tutorials || [];
			} else {
				toast.error(res.message || 'Failed to load rider tutorials');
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

<div class="space-y-6 p-4 md:p-6 max-w-5xl mx-auto pb-16">
	<!-- Top Rider Academy Banner -->
	<div class="relative bg-gradient-to-r from-emerald-600 to-teal-700 text-white rounded-3xl p-6 md:p-8 overflow-hidden shadow-lg">
		<div class="relative z-10 space-y-2 max-w-xl">
			<div class="flex items-center gap-2">
				<Badge class="bg-white/20 text-white border-0 text-xs font-semibold backdrop-blur-xs">
					{isBn ? 'রাইডার একাডেমি' : 'Rider Academy'}
				</Badge>
				<span class="text-xs text-white/80 flex items-center gap-1">
					<Sparkles class="w-3.5 h-3.5" /> {isBn ? 'মাইক্রো-লার্নিং হাব' : 'Micro-Learning'}
				</span>
			</div>
			<h1 class="text-2xl md:text-3xl font-extrabold tracking-tight leading-tight">
				{isBn ? 'দৈনিক ইনকাম বাড়ানোর সহজ গাইড' : 'Boost Your Daily Delivery Earnings'}
			</h1>
			<p class="text-xs md:text-sm text-white/90 leading-relaxed">
				{isBn
					? 'কীভাবে ট্রিপ একসেপ্ট করবেন, পিক আওয়ার বোনাস ক্লেইম করবেন এবং ক্যাশ ইন হ্যান্ড লিমিট নিরাপদে জমা দেবেন তার বাস্তব ভিডিও।'
					: 'Watch quick 2-minute video guides on accepting runs, claiming peak hour multipliers and zero-fee cash deposits.'}
			</p>
		</div>

		<!-- Decorative Icon in Background -->
		<div class="absolute -right-6 -bottom-6 text-white/10 pointer-events-none">
			<Bike class="w-48 h-48" />
		</div>
	</div>

	<!-- Search & Category Filters -->
	<div class="space-y-3">
		<div class="relative">
			<Search class="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-muted-foreground" />
			<Input
				bind:value={searchQuery}
				placeholder={isBn ? 'যে বিষয়ে ভিডিও দেখতে চান তা সার্চ করুন...' : 'Search tutorial topics...'}
				class="pl-10 text-xs h-10 rounded-2xl bg-card border-border/60 shadow-xs"
			/>
		</div>

		<div class="flex items-center gap-2 overflow-x-auto pb-1 scrollbar-none">
			<button
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap {selectedCategory === 'all' ? 'bg-emerald-600 text-white shadow-xs' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = 'all')}
			>
				{isBn ? 'সকল ভিডিও' : 'All Guides'}
			</button>
			<button
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap {selectedCategory === 'operations' ? 'bg-emerald-600 text-white shadow-xs' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = 'operations')}
			>
				{isBn ? 'ডেলিভারি ট্রিপ' : 'Delivery Runs'}
			</button>
			<button
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap {selectedCategory === 'finance' ? 'bg-emerald-600 text-white shadow-xs' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = 'finance')}
			>
				{isBn ? 'ক্যাশ ও ডিপোজিট' : 'Cash & Deposit'}
			</button>
			<button
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap {selectedCategory === 'features' ? 'bg-emerald-600 text-white shadow-xs' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = 'features')}
			>
				{isBn ? 'বোনাস ও কোয়েস্ট' : 'Bonus & Quests'}
			</button>
			<button
				class="px-4 py-2 text-xs font-semibold rounded-2xl transition-all whitespace-nowrap {selectedCategory === 'safety' ? 'bg-emerald-600 text-white shadow-xs' : 'bg-card border border-border/60 text-muted-foreground hover:text-foreground'}"
				onclick={() => (selectedCategory = 'safety')}
			>
				{isBn ? 'নিরাপত্তা' : 'Safety'}
			</button>
		</div>
	</div>

	<!-- Video Cards List -->
	{#if loading}
		<div class="py-16 text-center text-muted-foreground space-y-2">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-emerald-600 opacity-60" />
			<p class="text-sm">{isBn ? 'রাইডার ভিডিও লোড হচ্ছে...' : 'Loading tutorials...'}</p>
		</div>
	{:else if filteredTutorials.length === 0}
		<div class="py-16 text-center border border-dashed border-border/60 rounded-3xl bg-muted/20 space-y-3">
			<Video class="w-12 h-12 text-muted-foreground mx-auto opacity-40" />
			<div class="space-y-1">
				<h3 class="font-medium text-foreground">
					{isBn ? 'কোনো ভিডিও টিউটোরিয়াল পাওয়া যায়নি' : 'No video guides found'}
				</h3>
				<p class="text-xs text-muted-foreground max-w-sm mx-auto">
					{isBn ? 'অন্য কোনো বিষয় লিখে অনুসন্ধান করুন।' : 'Try searching for another topic.'}
				</p>
			</div>
			<Button variant="outline" size="sm" onclick={() => { selectedCategory = 'all'; searchQuery = ''; }}>
				{isBn ? 'সব গাইড দেখুন' : 'Show All'}
			</Button>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
			{#each filteredTutorials as tut (tut.id)}
				<div
					class="flex flex-col bg-card rounded-2xl border border-border/60 overflow-hidden shadow-xs hover:shadow-md transition-all group cursor-pointer"
					onclick={() => playVideo(tut)}
				>
					<!-- Thumbnail Container -->
					<div class="relative aspect-video bg-muted/60 overflow-hidden">
						<img
							src={tut.thumbnail_url || 'https://img.youtube.com/vi/dQw4w9WgXcQ/hqdefault.jpg'}
							alt={tut.title}
							class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
						/>
						<!-- Play Button Overlay -->
						<div class="absolute inset-0 flex items-center justify-center bg-black/25 group-hover:bg-black/35 transition-colors">
							<div class="w-12 h-12 rounded-full bg-emerald-600 text-white flex items-center justify-center shadow-lg group-hover:scale-110 transition-transform">
								<Play class="w-6 h-6 ml-0.5 fill-current" />
							</div>
						</div>
						<!-- Duration Pill -->
						<div class="absolute bottom-2.5 right-2.5 bg-black/80 backdrop-blur-xs text-white text-[11px] font-medium px-2 py-0.5 rounded-md flex items-center gap-1 shadow-xs">
							<Clock class="w-3 h-3" />
							<span>{formatDuration(tut.duration_seconds)}</span>
						</div>
						<!-- Featured Pill -->
						{#if tut.is_featured}
							<div class="absolute top-2.5 left-2.5 bg-amber-500 text-white text-[10px] font-bold px-2.5 py-0.5 rounded-full flex items-center gap-1 shadow-xs">
								<Sparkles class="w-3 h-3 fill-white" />
								<span>{isBn ? 'জরুরি গাইড' : 'RECOMMENDED'}</span>
							</div>
						{/if}
					</div>

					<!-- Content Container -->
					<div class="p-4 flex-1 flex flex-col justify-between space-y-3">
						<div class="space-y-2">
							<div class="flex items-center justify-between text-[11px]">
								<span class="font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider text-[10px]">
									{getCategoryLabel(tut.category)}
								</span>
								<span class="text-muted-foreground flex items-center gap-1">
									<Eye class="w-3 h-3" />
									{formatNumber(tut.views_count)}
								</span>
							</div>

							<h3 class="font-bold text-sm text-foreground line-clamp-2 group-hover:text-emerald-600 transition-colors">
								{isBn ? tut.title_bn || tut.title : tut.title}
							</h3>

							<p class="text-xs text-muted-foreground line-clamp-2">
								{isBn ? tut.description_bn || tut.description : tut.description}
							</p>

							<!-- Key Takeaways Preview -->
							{#if (tut.key_takeaways && tut.key_takeaways.length > 0) || (tut.key_takeaways_bn && tut.key_takeaways_bn.length > 0)}
								<div class="pt-1 space-y-1">
									{#each (isBn ? tut.key_takeaways_bn || tut.key_takeaways || [] : tut.key_takeaways || []).slice(0, 2) as point}
										<div class="flex items-start gap-1.5 text-[11px] text-muted-foreground">
											<CheckCircle2 class="w-3 h-3 text-emerald-500 shrink-0 mt-0.5" />
											<span class="line-clamp-1">{point}</span>
										</div>
									{/each}
								</div>
							{/if}
						</div>

						<!-- In-App Action Target Link -->
						{#if tut.action_url}
							<div class="pt-2 border-t border-border/40 flex items-center justify-between text-xs text-emerald-600 dark:text-emerald-400 font-semibold">
								<span>{isBn ? tut.action_label_bn || tut.action_label || 'কাজ করুন' : tut.action_label || 'Go to Feature'}</span>
								<ArrowRight class="w-3.5 h-3.5 group-hover:translate-x-1 transition-transform" />
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Rider Video Player Modal -->
{#if activeVideo}
	<div class="fixed inset-0 z-50 bg-black/85 backdrop-blur-md flex items-center justify-center p-3 md:p-6">
		<div class="bg-card border border-border/60 rounded-3xl w-full max-w-2xl overflow-hidden shadow-2xl space-y-0">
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
			<div class="p-5 space-y-4 max-h-[50vh] overflow-y-auto">
				<div class="flex items-start justify-between gap-4">
					<div class="space-y-1">
						<div class="flex items-center gap-2">
							<Badge class="bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300 border-emerald-200 text-xs">
								{getCategoryLabel(activeVideo.category)}
							</Badge>
							<span class="text-xs text-muted-foreground flex items-center gap-1">
								<Eye class="w-3.5 h-3.5" />
								{formatNumber(activeVideo.views_count)} {isBn ? 'বার দেখা হয়েছে' : 'views'}
							</span>
						</div>
						<h2 class="text-base md:text-lg font-bold text-foreground">
							{isBn ? activeVideo.title_bn || activeVideo.title : activeVideo.title}
						</h2>
						<p class="text-xs text-muted-foreground leading-relaxed">
							{isBn ? activeVideo.description_bn || activeVideo.description : activeVideo.description}
						</p>
					</div>

					<button
						class="p-2 rounded-full hover:bg-muted text-muted-foreground hover:text-foreground shrink-0"
						onclick={() => (activeVideo = null)}
					>
						<X class="w-5 h-5" />
					</button>
				</div>

				<!-- Key Takeaways Box -->
				{#if (activeVideo.key_takeaways && activeVideo.key_takeaways.length > 0) || (activeVideo.key_takeaways_bn && activeVideo.key_takeaways_bn.length > 0)}
					<div class="p-3.5 bg-muted/40 rounded-2xl border border-border/50 space-y-2">
						<span class="text-xs font-bold text-foreground flex items-center gap-1.5">
							<CheckCircle2 class="w-4 h-4 text-emerald-500" />
							{isBn ? 'রাইডারের যা মনে রাখা জরুরি:' : 'Key Rules & Takeaways:'}
						</span>
						<ul class="space-y-1.5 text-xs text-muted-foreground">
							{#each isBn ? activeVideo.key_takeaways_bn || activeVideo.key_takeaways || [] : activeVideo.key_takeaways || [] as point}
								<li class="flex items-start gap-2">
									<span class="text-emerald-600 font-bold">•</span>
									<span>{point}</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}

				<!-- Modal Footer with CTA Button -->
				<div class="flex items-center justify-between pt-2 border-t border-border/40">
					<Button variant="outline" size="sm" onclick={() => (activeVideo = null)}>
						{isBn ? 'বন্ধ করুন' : 'Close'}
					</Button>

					{#if activeVideo.action_url}
						<a
							href={activeVideo.action_url}
							class="inline-flex items-center gap-2 text-xs font-semibold bg-emerald-600 text-white px-5 py-2.5 rounded-2xl shadow-sm hover:bg-emerald-700 transition-all"
						>
							<span>{isBn ? activeVideo.action_label_bn || activeVideo.action_label || 'কাজের পেজে যান' : activeVideo.action_label || 'Go to Feature'}</span>
							<ArrowRight class="w-4 h-4" />
						</a>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
