<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		Plus,
		RefreshCw,
		Play,
		Eye,
		Edit3,
		Trash2,
		X,
		Search,
		CheckCircle2,
		ExternalLink,
		Store,
		Bike,
		Globe,
		Sparkles,
		Layers,
		Check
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
		audience: 'merchant' | 'rider' | 'all';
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
		updated_at: string;
	}

	interface TutorialStats {
		total_videos: number;
		merchant_videos: number;
		rider_videos: number;
		active_videos: number;
		total_views: number;
	}

	let loading = $state(true);
	let tutorials = $state<Tutorial[]>([]);
	let stats = $state<TutorialStats>({
		total_videos: 0,
		merchant_videos: 0,
		rider_videos: 0,
		active_videos: 0,
		total_views: 0
	});

	// Filters
	let filterAudience = $state<'all' | 'merchant' | 'rider'>('all');
	let filterCategory = $state<string>('all');
	let filterStatus = $state<'all' | 'active' | 'inactive'>('all');
	let searchQuery = $state('');

	// Modal States
	let showModal = $state(false);
	let isEditing = $state(false);
	let saving = $state(false);
	let showPreviewModal = $state(false);
	let previewTutorial = $state<Tutorial | null>(null);

	// Form State
	let formId = $state('');
	let formTitle = $state('');
	let formTitleBn = $state('');
	let formDescription = $state('');
	let formDescriptionBn = $state('');
	let formVideoSource = $state('youtube');
	let formVideoUrl = $state('');
	let formVideoId = $state('');
	let formThumbnailUrl = $state('');
	let formDurationSeconds = $state(180);
	let formAudience = $state<'merchant' | 'rider' | 'all'>('merchant');
	let formCategory = $state('operations');
	let formTagsInput = $state('');
	let formActionLabel = $state('');
	let formActionLabelBn = $state('');
	let formActionUrl = $state('');
	let formKeyTakeawaysInput = $state('');
	let formKeyTakeawaysBnInput = $state('');
	let formSortOrder = $state(0);
	let formIsFeatured = $state(false);
	let formIsActive = $state(true);

	const isBn = $derived(i18n.locale === 'bn');

	function extractYouTubeId(url: string): string {
		const raw = (url || '').trim();
		if (!raw) return '';
		const m1 = raw.match(/youtu\.be\/([a-zA-Z0-9_-]{11})/);
		if (m1 && m1[1]) return m1[1];
		const m2 = raw.match(/youtube\.com\/(?:embed|v|shorts)\/([a-zA-Z0-9_-]{11})/);
		if (m2 && m2[1]) return m2[1];
		const m3 = raw.match(/[?&]v=([a-zA-Z0-9_-]{11})/);
		if (m3 && m3[1]) return m3[1];
		if (raw.length === 11 && !raw.includes('/')) return raw;
		return '';
	}

	function handleVideoUrlChange() {
		if (formVideoSource === 'youtube') {
			const vid = extractYouTubeId(formVideoUrl);
			if (vid) {
				formVideoId = vid;
				if (!formThumbnailUrl || formThumbnailUrl.includes('img.youtube.com')) {
					formThumbnailUrl = `https://img.youtube.com/vi/${vid}/hqdefault.jpg`;
				}
			}
		}
	}

	function formatDuration(sec: number): string {
		const m = Math.floor(sec / 60);
		const s = sec % 60;
		return `${m}:${s < 10 ? '0' : ''}${s}`;
	}

	const filteredTutorials = $derived.by(() => {
		return tutorials.filter((item) => {
			if (filterAudience !== 'all' && item.audience !== filterAudience && item.audience !== 'all') {
				return false;
			}
			if (filterCategory !== 'all' && item.category !== filterCategory) {
				return false;
			}
			if (filterStatus === 'active' && !item.is_active) return false;
			if (filterStatus === 'inactive' && item.is_active) return false;
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				const tEn = (item.title || '').toLowerCase();
				const tBn = (item.title_bn || '').toLowerCase();
				const cat = (item.category || '').toLowerCase();
				if (!tEn.includes(q) && !tBn.includes(q) && !cat.includes(q)) return false;
			}
			return true;
		});
	});

	async function fetchTutorials() {
		loading = true;
		try {
			const res = await api.get<{ stats: TutorialStats; tutorials: Tutorial[] }>('/admin/tutorials');
			if (res.success && res.data) {
				tutorials = res.data.tutorials || [];
				stats = res.data.stats || {
					total_videos: 0,
					merchant_videos: 0,
					rider_videos: 0,
					active_videos: 0,
					total_views: 0
				};
			} else {
				toast.error(res.message || 'Failed to load tutorials');
			}
		} catch (e: any) {
			toast.error(e.message || 'Error loading tutorials');
		} finally {
			loading = false;
		}
	}

	function openCreateModal() {
		isEditing = false;
		formId = '';
		formTitle = '';
		formTitleBn = '';
		formDescription = '';
		formDescriptionBn = '';
		formVideoSource = 'youtube';
		formVideoUrl = '';
		formVideoId = '';
		formThumbnailUrl = '';
		formDurationSeconds = 180;
		formAudience = 'merchant';
		formCategory = 'operations';
		formTagsInput = '';
		formActionLabel = '';
		formActionLabelBn = '';
		formActionUrl = '';
		formKeyTakeawaysInput = '';
		formKeyTakeawaysBnInput = '';
		formSortOrder = 0;
		formIsFeatured = false;
		formIsActive = true;
		showModal = true;
	}

	function openEditModal(tut: Tutorial) {
		isEditing = true;
		formId = tut.id;
		formTitle = tut.title;
		formTitleBn = tut.title_bn || '';
		formDescription = tut.description || '';
		formDescriptionBn = tut.description_bn || '';
		formVideoSource = tut.video_source || 'youtube';
		formVideoUrl = tut.video_url;
		formVideoId = tut.video_id || '';
		formThumbnailUrl = tut.thumbnail_url || '';
		formDurationSeconds = tut.duration_seconds || 180;
		formAudience = tut.audience;
		formCategory = tut.category || 'operations';
		formTagsInput = (tut.tags || []).join(', ');
		formActionLabel = tut.action_label || '';
		formActionLabelBn = tut.action_label_bn || '';
		formActionUrl = tut.action_url || '';
		formKeyTakeawaysInput = (tut.key_takeaways || []).join('\n');
		formKeyTakeawaysBnInput = (tut.key_takeaways_bn || []).join('\n');
		formSortOrder = tut.sort_order;
		formIsFeatured = tut.is_featured;
		formIsActive = tut.is_active;
		showModal = true;
	}

	function openPreview(tut: Tutorial) {
		previewTutorial = tut;
		showPreviewModal = true;
	}

	async function handleSave() {
		if (!formTitle.trim()) {
			toast.error(isBn ? 'ভিডিও শিরোনাম (ইংরেজি) দেওয়া আবশ্যক' : 'Title is required');
			return;
		}
		if (!formVideoUrl.trim()) {
			toast.error(isBn ? 'ভিডিও URL দেওয়া আবশ্যক' : 'Video URL is required');
			return;
		}

		handleVideoUrlChange();

		const tags = formTagsInput
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);

		const takeaways = formKeyTakeawaysInput
			.split('\n')
			.map((s) => s.trim())
			.filter(Boolean);

		const takeawaysBn = formKeyTakeawaysBnInput
			.split('\n')
			.map((s) => s.trim())
			.filter(Boolean);

		const payload = {
			title: formTitle.trim(),
			title_bn: formTitleBn.trim() || undefined,
			description: formDescription.trim() || undefined,
			description_bn: formDescriptionBn.trim() || undefined,
			video_source: formVideoSource,
			video_url: formVideoUrl.trim(),
			video_id: formVideoId.trim() || undefined,
			thumbnail_url: formThumbnailUrl.trim() || undefined,
			duration_seconds: formDurationSeconds,
			audience: formAudience,
			category: formCategory,
			tags: tags.length ? tags : undefined,
			action_label: formActionLabel.trim() || undefined,
			action_label_bn: formActionLabelBn.trim() || undefined,
			action_url: formActionUrl.trim() || undefined,
			key_takeaways: takeaways.length ? takeaways : undefined,
			key_takeaways_bn: takeawaysBn.length ? takeawaysBn : undefined,
			sort_order: formSortOrder,
			is_featured: formIsFeatured,
			is_active: formIsActive
		};

		saving = true;
		try {
			if (isEditing) {
				const res = await api.put(`/admin/tutorials/${formId}`, payload);
				if (res.success) {
					toast.success(isBn ? 'টিউটোরিয়াল সফলভাবে আপডেট করা হয়েছে' : 'Tutorial updated successfully');
					showModal = false;
					await fetchTutorials();
				} else {
					toast.error(res.message || 'Failed to update tutorial');
				}
			} else {
				const res = await api.post('/admin/tutorials', payload);
				if (res.success) {
					toast.success(isBn ? 'নতুন টিউটোরিয়াল যুক্ত করা হয়েছে' : 'Tutorial created successfully');
					showModal = false;
					await fetchTutorials();
				} else {
					toast.error(res.message || 'Failed to create tutorial');
				}
			}
		} catch (e: any) {
			toast.error(e.message || 'Error saving tutorial');
		} finally {
			saving = false;
		}
	}

	async function toggleTutorialStatus(tut: Tutorial) {
		try {
			const res = await api.patch<{ id: string; is_active: boolean }>(`/admin/tutorials/${tut.id}/toggle`, {});
			if (res.success && res.data) {
				tut.is_active = res.data.is_active;
				toast.success(tut.is_active ? (isBn ? 'টিউটোরিয়াল চালু করা হয়েছে' : 'Tutorial activated') : (isBn ? 'টিউটোরিয়াল বন্ধ করা হয়েছে' : 'Tutorial deactivated'));
			} else {
				toast.error(res.message || 'Failed to toggle status');
			}
		} catch (e: any) {
			toast.error(e.message || 'Error updating status');
		}
	}

	async function deleteTutorial(tut: Tutorial) {
		const confirmMsg = isBn ? `আপনি কি নিশ্চিত যে "${tut.title_bn || tut.title}" টিউটোরিয়ালটি মুছে ফেলতে চান?` : `Are you sure you want to delete "${tut.title}"?`;
		if (!confirm(confirmMsg)) return;

		try {
			const res = await api.delete(`/admin/tutorials/${tut.id}`);
			if (res.success) {
				toast.success(isBn ? 'টিউটোরিয়াল মুছে ফেলা হয়েছে' : 'Tutorial deleted');
				tutorials = tutorials.filter((t) => t.id !== tut.id);
				stats.total_videos = Math.max(0, stats.total_videos - 1);
			} else {
				toast.error(res.message || 'Failed to delete tutorial');
			}
		} catch (e: any) {
			toast.error(e.message || 'Error deleting tutorial');
		}
	}

	onMount(() => {
		fetchTutorials();
	});
</script>

<div class="space-y-6 p-4 md:p-8 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-border/40 pb-5">
		<div>
			<div class="flex items-center gap-2">
				<div class="p-2 bg-primary/10 text-primary rounded-xl">
					<Video class="w-6 h-6" />
				</div>
				<h1 class="text-2xl md:text-3xl font-bold tracking-tight">
					{isBn ? 'ভিডিও একাডেমি ও টিউটোরিয়াল কন্ট্রোল' : 'Video Tutorials & Academy Hub'}
				</h1>
				<Badge variant="outline" class="bg-primary/5 text-primary border-primary/20 text-xs">
					{isBn ? 'নতুন ফিচার' : 'NEW HUB'}
				</Badge>
			</div>
			<p class="text-sm text-muted-foreground mt-1">
				{isBn
					? 'মার্চেন্ট এবং রাইডারদের জন্য প্রশিক্ষণ ভিডিও ও গাইড তৈরি, টার্গেট অডিয়েন্স ও পাবলিশিং কন্ট্রোল করুন'
					: 'Create and publish training videos, micro-learning guides, and in-app action workflows for merchants and riders'}
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" onclick={fetchTutorials} disabled={loading} class="gap-1.5">
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
				<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>

			<Button onclick={openCreateModal} class="gap-1.5 bg-primary text-primary-foreground shadow-sm">
				<Plus class="w-4 h-4" />
				<span>{isBn ? 'নতুন ভিডিও যোগ করুন' : 'Add New Video'}</span>
			</Button>
		</div>
	</div>

	<!-- KPI Summary Stats -->
	<div class="grid grid-cols-2 md:grid-cols-4 gap-4">
		<div class="p-4 rounded-2xl border border-border/60 bg-card shadow-sm space-y-1">
			<span class="text-xs font-medium text-muted-foreground uppercase tracking-wider">
				{isBn ? 'মোট টিউটোরিয়াল' : 'Total Videos'}
			</span>
			<div class="text-2xl font-bold text-foreground">
				{formatNumber(stats.total_videos)}
			</div>
			<span class="text-xs text-muted-foreground flex items-center gap-1">
				<Layers class="w-3.5 h-3.5 text-primary" /> {isBn ? 'সিস্টেম ভান্ডারে সংরক্ষিত' : 'In library'}
			</span>
		</div>

		<div class="p-4 rounded-2xl border border-border/60 bg-card shadow-sm space-y-1">
			<span class="text-xs font-medium text-blue-600 dark:text-blue-400 uppercase tracking-wider flex items-center gap-1">
				<Store class="w-3.5 h-3.5" /> {isBn ? 'মার্চেন্ট একাডেমি' : 'Merchant Academy'}
			</span>
			<div class="text-2xl font-bold text-foreground">
				{formatNumber(stats.merchant_videos)}
			</div>
			<span class="text-xs text-muted-foreground">
				{isBn ? 'রেস্তোরাঁ ও শপ পার্টনার' : 'Stores & Kitchens'}
			</span>
		</div>

		<div class="p-4 rounded-2xl border border-border/60 bg-card shadow-sm space-y-1">
			<span class="text-xs font-medium text-emerald-600 dark:text-emerald-400 uppercase tracking-wider flex items-center gap-1">
				<Bike class="w-3.5 h-3.5" /> {isBn ? 'রাইডার একাডেমি' : 'Rider Academy'}
			</span>
			<div class="text-2xl font-bold text-foreground">
				{formatNumber(stats.rider_videos)}
			</div>
			<span class="text-xs text-muted-foreground">
				{isBn ? 'ডেলিভারি পার্টনার ও বাইকার' : 'Fleet & Drivers'}
			</span>
		</div>

		<div class="p-4 rounded-2xl border border-border/60 bg-card shadow-sm space-y-1">
			<span class="text-xs font-medium text-purple-600 dark:text-purple-400 uppercase tracking-wider flex items-center gap-1">
				<Eye class="w-3.5 h-3.5" /> {isBn ? 'মোট ভিউজ' : 'Total Views'}
			</span>
			<div class="text-2xl font-bold text-foreground">
				{formatNumber(stats.total_views)}
			</div>
			<span class="text-xs text-muted-foreground">
				{isBn ? 'পার্টনারদের দেখা হয়েছে' : 'Partner watches'}
			</span>
		</div>
	</div>

	<!-- Filter & Search Toolbar -->
	<div class="flex flex-col md:flex-row gap-3 items-stretch md:items-center justify-between bg-card p-3 rounded-2xl border border-border/60 shadow-sm">
		<!-- Audience Tabs -->
		<div class="flex items-center gap-1 bg-muted/60 p-1 rounded-xl">
			<button
				class="px-3 py-1.5 text-xs font-medium rounded-lg transition-all {filterAudience === 'all' ? 'bg-card text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground'}"
				onclick={() => (filterAudience = 'all')}
			>
				{isBn ? 'সব অডিয়েন্স' : 'All Audience'}
			</button>
			<button
				class="px-3 py-1.5 text-xs font-medium rounded-lg transition-all {filterAudience === 'merchant' ? 'bg-card text-blue-600 dark:text-blue-400 shadow-xs' : 'text-muted-foreground hover:text-foreground'}"
				onclick={() => (filterAudience = 'merchant')}
			>
				{isBn ? 'মার্চেন্ট' : 'Merchants'}
			</button>
			<button
				class="px-3 py-1.5 text-xs font-medium rounded-lg transition-all {filterAudience === 'rider' ? 'bg-card text-emerald-600 dark:text-emerald-400 shadow-xs' : 'text-muted-foreground hover:text-foreground'}"
				onclick={() => (filterAudience = 'rider')}
			>
				{isBn ? 'রাইডার' : 'Riders'}
			</button>
		</div>

		<!-- Category & Status -->
		<div class="flex flex-wrap items-center gap-2">
			<select
				bind:value={filterCategory}
				class="text-xs bg-muted/40 border border-border/60 rounded-xl px-2.5 py-1.5 text-foreground focus:outline-none focus:ring-1 focus:ring-primary"
			>
				<option value="all">{isBn ? 'সব ক্যাটাগরি' : 'All Categories'}</option>
				<option value="operations">{isBn ? 'অপারেশনস ও KDS' : 'Operations & KDS'}</option>
				<option value="finance">{isBn ? 'পেআউট ও ফিন্যান্স' : 'Finance & Payouts'}</option>
				<option value="safety">{isBn ? 'নিরাপত্তা ও হাইজিন' : 'Safety & Policy'}</option>
				<option value="features">{isBn ? 'নতুন ফিচার ও টুলস' : 'Features & Tools'}</option>
				<option value="onboarding">{isBn ? 'অনবোর্ডিং ও শুরু' : 'Onboarding & Getting Started'}</option>
			</select>

			<select
				bind:value={filterStatus}
				class="text-xs bg-muted/40 border border-border/60 rounded-xl px-2.5 py-1.5 text-foreground focus:outline-none focus:ring-1 focus:ring-primary"
			>
				<option value="all">{isBn ? 'সব স্ট্যাটাস' : 'All Status'}</option>
				<option value="active">{isBn ? 'সক্রিয় (Active)' : 'Active'}</option>
				<option value="inactive">{isBn ? 'নিষ্ক্রিয় (Inactive)' : 'Inactive'}</option>
			</select>

			<div class="relative min-w-[200px]">
				<Search class="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
				<Input
					bind:value={searchQuery}
					placeholder={isBn ? 'শিরোনাম বা কিওয়ার্ড সার্চ...' : 'Search tutorials...'}
					class="pl-8 text-xs h-8 rounded-xl bg-background"
				/>
			</div>
		</div>
	</div>

	<!-- Tutorials Grid -->
	{#if loading && tutorials.length === 0}
		<div class="py-16 text-center text-muted-foreground space-y-2">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-primary opacity-60" />
			<p class="text-sm">{isBn ? 'টিউটোরিয়াল লোড হচ্ছে...' : 'Loading tutorials...'}</p>
		</div>
	{:else if filteredTutorials.length === 0}
		<div class="py-16 text-center border border-dashed border-border/60 rounded-2xl bg-muted/20 space-y-3">
			<Video class="w-12 h-12 text-muted-foreground mx-auto opacity-40" />
			<div class="space-y-1">
				<h3 class="font-medium text-foreground">
					{isBn ? 'কোনো ভিডিও টিউটোরিয়াল পাওয়া যায়নি' : 'No tutorials found'}
				</h3>
				<p class="text-xs text-muted-foreground max-w-sm mx-auto">
					{isBn
						? 'আপনার বর্তমান ফিল্টারের সাথে মিলে এমন কোনো টিউটোরিয়াল পাওয়া যায়নি। ফিল্টার পরিবর্তন করুন বা নতুন ভিডিও যোগ করুন।'
						: 'No video tutorials match the selected audience or category. Clear filters or add a new video.'}
				</p>
			</div>
			<Button size="sm" onclick={openCreateModal} class="gap-1 text-xs">
				<Plus class="w-3.5 h-3.5" />
				<span>{isBn ? 'প্রথম টিউটোরিয়াল যোগ করুন' : 'Add First Video'}</span>
			</Button>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
			{#each filteredTutorials as item (item.id)}
				<div class="flex flex-col bg-card rounded-2xl border border-border/60 overflow-hidden shadow-xs hover:shadow-md transition-all group">
					<!-- Thumbnail Container -->
					<div class="relative aspect-video bg-muted/60 overflow-hidden cursor-pointer" onclick={() => openPreview(item)}>
						{#if item.thumbnail_url}
							<img
								src={item.thumbnail_url}
								alt={item.title}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							/>
						{:else}
							<div class="w-full h-full flex items-center justify-center bg-muted">
								<Video class="w-10 h-10 text-muted-foreground/40" />
							</div>
						{/if}

						<!-- Duration Pill -->
						<div class="absolute bottom-2.5 right-2.5 bg-black/80 backdrop-blur-xs text-white text-[11px] font-medium px-2 py-0.5 rounded-md flex items-center gap-1 shadow-xs">
							{formatDuration(item.duration_seconds)}
						</div>

						<!-- Play Overlay Button -->
						<div class="absolute inset-0 flex items-center justify-center bg-black/20 group-hover:bg-black/40 transition-colors">
							<div class="w-11 h-11 rounded-full bg-white/90 text-primary flex items-center justify-center shadow-lg group-hover:scale-110 transition-transform">
								<Play class="w-5 h-5 ml-0.5 fill-current" />
							</div>
						</div>

						<!-- Featured Badge -->
						{#if item.is_featured}
							<div class="absolute top-2.5 left-2.5 bg-amber-500 text-white text-[10px] font-semibold px-2 py-0.5 rounded-full flex items-center gap-1 shadow-xs">
								<Sparkles class="w-3 h-3 fill-white" />
								<span>{isBn ? 'ফিচার্ড' : 'FEATURED'}</span>
							</div>
						{/if}
					</div>

					<!-- Card Body -->
					<div class="p-4 flex-1 flex flex-col justify-between space-y-3">
						<div class="space-y-2">
							<!-- Badges Row -->
							<div class="flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5">
									{#if item.audience === 'merchant'}
										<Badge variant="outline" class="bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-300 border-blue-200 text-[10px] py-0">
											<Store class="w-3 h-3 mr-1" />
											{isBn ? 'মার্চেন্ট' : 'Merchant'}
										</Badge>
									{:else if item.audience === 'rider'}
										<Badge variant="outline" class="bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300 border-emerald-200 text-[10px] py-0">
											<Bike class="w-3 h-3 mr-1" />
											{isBn ? 'রাইডার' : 'Rider'}
										</Badge>
									{:else}
										<Badge variant="outline" class="bg-purple-50 text-purple-700 dark:bg-purple-950 dark:text-purple-300 border-purple-200 text-[10px] py-0">
											<Globe class="w-3 h-3 mr-1" />
											{isBn ? 'উভয় পার্টনার' : 'All Partners'}
										</Badge>
									{/if}

									<span class="text-[10px] font-medium uppercase tracking-wider text-muted-foreground bg-muted/60 px-2 py-0.5 rounded-md">
										{item.category}
									</span>
								</div>

								<div class="flex items-center gap-1 text-[11px] text-muted-foreground">
									<Eye class="w-3 h-3 text-muted-foreground" />
									<span>{formatNumber(item.views_count)}</span>
								</div>
							</div>

							<!-- Title -->
							<div>
								<h3 class="font-semibold text-sm line-clamp-1 group-hover:text-primary transition-colors">
									{isBn ? item.title_bn || item.title : item.title}
								</h3>
								{#if isBn && item.title_bn && item.title}
									<p class="text-[11px] text-muted-foreground line-clamp-1 italic">{item.title}</p>
								{/if}
							</div>

							<!-- Description -->
							<p class="text-xs text-muted-foreground line-clamp-2">
								{isBn ? item.description_bn || item.description : item.description || ''}
							</p>

							<!-- In-App Action Target Pill (if defined) -->
							{#if item.action_url}
								<div class="flex items-center gap-1.5 text-[11px] text-primary bg-primary/5 px-2.5 py-1 rounded-lg border border-primary/10">
									<ExternalLink class="w-3 h-3 shrink-0" />
									<span class="truncate">
										{isBn ? item.action_label_bn || item.action_label || 'লিংক' : item.action_label || 'Action'}:
										<span class="font-mono text-[10px] opacity-80">{item.action_url}</span>
									</span>
								</div>
							{/if}

							<!-- Key Takeaways summary (first 2) -->
							{#if (item.key_takeaways && item.key_takeaways.length > 0) || (item.key_takeaways_bn && item.key_takeaways_bn.length > 0)}
								<div class="pt-1 space-y-1">
									{#each (isBn ? item.key_takeaways_bn || item.key_takeaways || [] : item.key_takeaways || []).slice(0, 2) as point}
										<div class="flex items-start gap-1.5 text-[11px] text-muted-foreground">
											<CheckCircle2 class="w-3 h-3 text-emerald-500 shrink-0 mt-0.5" />
											<span class="line-clamp-1">{point}</span>
										</div>
									{/each}
								</div>
							{/if}
						</div>

						<!-- Card Footer Actions -->
						<div class="flex items-center justify-between pt-3 border-t border-border/40 gap-2">
							<!-- Active Toggle -->
							<div class="flex items-center gap-1.5">
								<Switch
									checked={item.is_active}
									onCheckedChange={() => toggleTutorialStatus(item)}
								/>
								<span class="text-[11px] font-medium {item.is_active ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'}">
									{item.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ? 'বন্ধ' : 'Inactive')}
								</span>
							</div>

							<!-- Action Buttons -->
							<div class="flex items-center gap-1">
								<Button
									variant="ghost"
									size="icon"
									class="h-7 w-7 text-muted-foreground hover:text-foreground"
									onclick={() => openPreview(item)}
									title={isBn ? 'প্রিভিউ দেখুন' : 'Preview'}
								>
									<Eye class="w-3.5 h-3.5" />
								</Button>
								<Button
									variant="ghost"
									size="icon"
									class="h-7 w-7 text-muted-foreground hover:text-primary"
									onclick={() => openEditModal(item)}
									title={isBn ? 'এডিট করুন' : 'Edit'}
								>
									<Edit3 class="w-3.5 h-3.5" />
								</Button>
								<Button
									variant="ghost"
									size="icon"
									class="h-7 w-7 text-muted-foreground hover:text-destructive"
									onclick={() => deleteTutorial(item)}
									title={isBn ? 'মুছে ফেলুন' : 'Delete'}
								>
									<Trash2 class="w-3.5 h-3.5" />
								</Button>
							</div>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Add / Edit Modal -->
{#if showModal}
	<div class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4 overflow-y-auto">
		<div class="bg-card border border-border/60 rounded-3xl w-full max-w-2xl overflow-hidden shadow-2xl my-8">
			<!-- Modal Header -->
			<div class="p-5 border-b border-border/40 flex items-center justify-between">
				<div class="flex items-center gap-2">
					<div class="p-2 bg-primary/10 text-primary rounded-xl">
						<Video class="w-5 h-5" />
					</div>
					<h2 class="text-lg font-bold">
						{isEditing
							? (isBn ? 'টিউটোরিয়াল তথ্য সংশোধন' : 'Edit Tutorial Video')
							: (isBn ? 'নতুন ভিডিও টিউটোরিয়াল যোগ করুন' : 'Add New Video Tutorial')}
					</h2>
				</div>
				<button
					class="p-1.5 rounded-full hover:bg-muted text-muted-foreground hover:text-foreground"
					onclick={() => (showModal = false)}
				>
					<X class="w-5 h-5" />
				</button>
			</div>

			<!-- Modal Body -->
			<div class="p-6 space-y-4 max-h-[75vh] overflow-y-auto">
				<!-- Video Source & URL -->
				<div class="grid grid-cols-1 md:grid-cols-3 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ভিডিও সোর্স' : 'Video Platform'}
						</label>
						<select
							bind:value={formVideoSource}
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl px-3 py-2 text-foreground focus:ring-1 focus:ring-primary"
						>
							<option value="youtube">YouTube</option>
							<option value="vimeo">Vimeo</option>
							<option value="direct">Direct MP4 URL</option>
						</select>
					</div>

					<div class="md:col-span-2">
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ভিডিও URL (YouTube Link)' : 'Video URL *'}
						</label>
						<Input
							bind:value={formVideoUrl}
							oninput={handleVideoUrlChange}
							placeholder="https://www.youtube.com/watch?v=..."
							class="text-xs rounded-xl"
						/>
					</div>
				</div>

				<!-- Thumbnail & Duration Auto Preview -->
				{#if formThumbnailUrl}
					<div class="flex items-center gap-4 p-3 bg-muted/30 rounded-2xl border border-border/40">
						<img src={formThumbnailUrl} alt="Thumbnail preview" class="w-24 aspect-video rounded-lg object-cover shadow-xs" />
						<div class="text-xs space-y-0.5">
							<span class="font-medium text-emerald-600 dark:text-emerald-400 flex items-center gap-1">
								<Check class="w-3.5 h-3.5" />
								{isBn ? 'ইউটিউব আইডি ও থাম্বনেইল সনাক্ত হয়েছে' : 'YouTube ID & thumbnail extracted'}
							</span>
							<p class="text-muted-foreground font-mono text-[10px]">{formVideoId}</p>
						</div>
					</div>
				{/if}

				<!-- Audience & Category -->
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'টার্গেট অডিয়েন্স (কারা দেখতে পারবে)' : 'Audience *'}
						</label>
						<select
							bind:value={formAudience}
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl px-3 py-2 text-foreground focus:ring-1 focus:ring-primary"
						>
							<option value="merchant">{isBn ? 'মার্চেন্ট পোর্টাল (Merchant Portal)' : 'Merchant Portal'}</option>
							<option value="rider">{isBn ? 'রাইডার পোর্টাল (Rider App)' : 'Rider Portal'}</option>
							<option value="all">{isBn ? 'উভয় পোর্টাল (Both Merchant & Rider)' : 'All Partners'}</option>
						</select>
					</div>

					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ক্যাটাগরি' : 'Category *'}
						</label>
						<select
							bind:value={formCategory}
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl px-3 py-2 text-foreground focus:ring-1 focus:ring-primary"
						>
							<option value="operations">{isBn ? 'অপারেশনস ও KDS' : 'Operations & KDS'}</option>
							<option value="finance">{isBn ? 'পেআউট ও ফিন্যান্স' : 'Finance & Payouts'}</option>
							<option value="safety">{isBn ? 'নিরাপত্তা ও হাইজিন' : 'Safety & Policy'}</option>
							<option value="features">{isBn ? 'নতুন ফিচার ও টুলস' : 'Features & Tools'}</option>
							<option value="onboarding">{isBn ? 'অনবোর্ডিং ও শুরু' : 'Onboarding & Getting Started'}</option>
						</select>
					</div>
				</div>

				<!-- Titles (EN / BN) -->
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ভিডিও শিরোনাম (English) *' : 'Title (English) *'}
						</label>
						<Input bind:value={formTitle} placeholder="e.g. How to manage live KDS" class="text-xs rounded-xl" />
					</div>
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ভিডিও শিরোনাম (বাংলা)' : 'Title (Bangla)'}
						</label>
						<Input bind:value={formTitleBn} placeholder="যেমন: লাইভ KDS পরিচালনা গাইড" class="text-xs rounded-xl" />
					</div>
				</div>

				<!-- Descriptions (EN / BN) -->
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'বিবরণ (English)' : 'Description (English)'}
						</label>
						<textarea
							bind:value={formDescription}
							rows="2"
							placeholder="Brief overview of the tutorial..."
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl p-2.5 text-foreground focus:ring-1 focus:ring-primary"
						></textarea>
					</div>
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'বিবরণ (বাংলা)' : 'Description (Bangla)'}
						</label>
						<textarea
							bind:value={formDescriptionBn}
							rows="2"
							placeholder="টিউটোরিয়ালের সংক্ষিপ্ত পরিচিতি..."
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl p-2.5 text-foreground focus:ring-1 focus:ring-primary"
						></textarea>
					</div>
				</div>

				<!-- Duration & Sort Order -->
				<div class="grid grid-cols-1 md:grid-cols-3 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'সময়কাল (সেকেন্ড)' : 'Duration (Seconds)'}
						</label>
						<Input type="number" bind:value={formDurationSeconds} min="10" max="7200" class="text-xs rounded-xl" />
					</div>
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ক্রম নম্বর (Sort Order)' : 'Sort Order'}
						</label>
						<Input type="number" bind:value={formSortOrder} min="0" class="text-xs rounded-xl" />
					</div>
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'ট্যাগস (কমা দিয়ে পৃথক)' : 'Tags (comma separated)'}
						</label>
						<Input bind:value={formTagsInput} placeholder="kds, orders, live" class="text-xs rounded-xl" />
					</div>
				</div>

				<!-- In-App Action Target (CTA) -->
				<div class="p-3.5 bg-muted/20 border border-border/50 rounded-2xl space-y-3">
					<div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
						<ExternalLink class="w-3.5 h-3.5 text-primary" />
						<span>{isBn ? 'ইন-অ্যাপ অ্যাকশন বাটন (ভিডিও দেখে সরাসরি কাজের পেজে যাওয়ার বাটন)' : 'In-App Call to Action (CTA)'}</span>
					</div>
					<div class="grid grid-cols-1 md:grid-cols-3 gap-3">
						<div>
							<label class="block text-[11px] font-medium text-muted-foreground mb-1">
								{isBn ? 'বাটন টেক্সট (EN)' : 'Button Label (EN)'}
							</label>
							<Input bind:value={formActionLabel} placeholder="e.g. Open Live KDS" class="text-xs rounded-xl" />
						</div>
						<div>
							<label class="block text-[11px] font-medium text-muted-foreground mb-1">
								{isBn ? 'বাটন টেক্সট (BN)' : 'Button Label (BN)'}
							</label>
							<Input bind:value={formActionLabelBn} placeholder="যেমন: লাইভ কিচেন খুলুন" class="text-xs rounded-xl" />
						</div>
						<div>
							<label class="block text-[11px] font-medium text-muted-foreground mb-1">
								{isBn ? 'টার্গেট URL লিংক' : 'Target URL'}
							</label>
							<Input bind:value={formActionUrl} placeholder="/merchant or /rider/cashout" class="text-xs rounded-xl" />
						</div>
					</div>
				</div>

				<!-- Key Takeaways / Cheat Sheet -->
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'মূল শিক্ষণীয় বিষয় (EN - প্রতি লাইনে ১টি)' : 'Key Takeaways (EN - 1 per line)'}
						</label>
						<textarea
							bind:value={formKeyTakeawaysInput}
							rows="3"
							placeholder="Accept orders in 60s&#10;Adjust kitchen prep time&#10;Alert rider when ready"
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl p-2.5 text-foreground focus:ring-1 focus:ring-primary"
						></textarea>
					</div>
					<div>
						<label class="block text-xs font-medium text-foreground mb-1">
							{isBn ? 'মূল শিক্ষণীয় বিষয় (BN - প্রতি লাইনে ১টি)' : 'Key Takeaways (BN - 1 per line)'}
						</label>
						<textarea
							bind:value={formKeyTakeawaysBnInput}
							rows="3"
							placeholder="৬০ সেকেন্ডের মধ্যে অর্ডার গ্রহণ করুন&#10;রান্নার সময় প্রয়োজনে বাড়িয়ে নিন&#10;প্রস্তুত বাটনে চাপুন"
							class="w-full text-xs bg-muted/30 border border-border/60 rounded-xl p-2.5 text-foreground focus:ring-1 focus:ring-primary"
						></textarea>
					</div>
				</div>

				<!-- Featured & Active Switches -->
				<div class="flex items-center justify-between p-3 bg-muted/30 rounded-2xl border border-border/40">
					<div class="flex items-center gap-2">
						<Switch bind:checked={formIsFeatured} />
						<span class="text-xs font-medium">
							{isBn ? 'ফিচার্ড ভিডিও হিসেবে পিন করুন' : 'Feature on hero shelf'}
						</span>
					</div>

					<div class="flex items-center gap-2">
						<Switch bind:checked={formIsActive} />
						<span class="text-xs font-medium">
							{isBn ? 'অবিলম্বে প্রকাশ করুন (Active)' : 'Publish immediately (Active)'}
						</span>
					</div>
				</div>
			</div>

			<!-- Modal Footer -->
			<div class="p-5 border-t border-border/40 flex items-center justify-end gap-3 bg-muted/10">
				<Button variant="outline" size="sm" onclick={() => (showModal = false)} disabled={saving}>
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button size="sm" onclick={handleSave} disabled={saving} class="gap-1.5">
					{#if saving}
						<RefreshCw class="w-3.5 h-3.5 animate-spin" />
					{:else}
						<Check class="w-3.5 h-3.5" />
					{/if}
					<span>{isBn ? 'সংরক্ষণ করুন' : 'Save Tutorial'}</span>
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- Player Preview Modal -->
{#if showPreviewModal && previewTutorial}
	<div class="fixed inset-0 z-50 bg-black/80 backdrop-blur-md flex items-center justify-center p-4">
		<div class="bg-card border border-border/60 rounded-3xl w-full max-w-3xl overflow-hidden shadow-2xl space-y-0">
			<!-- Video Player -->
			<div class="relative aspect-video bg-black">
				{#if previewTutorial.video_id}
					<iframe
						src="https://www.youtube.com/embed/{previewTutorial.video_id}?autoplay=1"
						title={previewTutorial.title}
						class="w-full h-full border-0"
						allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
						allowfullscreen
					></iframe>
				{:else}
					<video src={previewTutorial.video_url} controls class="w-full h-full object-contain">
						<track kind="captions" />
					</video>
				{/if}
			</div>

			<!-- Video Info -->
			<div class="p-5 space-y-3">
				<div class="flex items-start justify-between gap-3">
					<div>
						<h3 class="text-lg font-bold">
							{isBn ? previewTutorial.title_bn || previewTutorial.title : previewTutorial.title}
						</h3>
						<p class="text-xs text-muted-foreground mt-1">
							{isBn ? previewTutorial.description_bn || previewTutorial.description : previewTutorial.description}
						</p>
					</div>
					<Button variant="outline" size="sm" onclick={() => (showPreviewModal = false)}>
						{isBn ? 'বন্ধ করুন' : 'Close'}
					</Button>
				</div>

				<!-- Takeaways preview -->
				{#if (previewTutorial.key_takeaways && previewTutorial.key_takeaways.length > 0) || (previewTutorial.key_takeaways_bn && previewTutorial.key_takeaways_bn.length > 0)}
					<div class="p-3 bg-muted/30 rounded-2xl border border-border/40 space-y-1.5">
						<span class="text-xs font-semibold text-foreground flex items-center gap-1.5">
							<CheckCircle2 class="w-3.5 h-3.5 text-emerald-500" />
							{isBn ? 'মূল শিক্ষণীয় বিষয় (Key Takeaways)' : 'Key Takeaways'}
						</span>
						<ul class="space-y-1 text-xs text-muted-foreground">
							{#each isBn ? previewTutorial.key_takeaways_bn || previewTutorial.key_takeaways || [] : previewTutorial.key_takeaways || [] as point}
								<li class="flex items-start gap-2">
									<span class="text-primary">•</span>
									<span>{point}</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}

				<!-- Action CTA -->
				{#if previewTutorial.action_url}
					<div class="flex justify-end pt-1">
						<a
							href={previewTutorial.action_url}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1.5 text-xs font-medium bg-primary text-primary-foreground px-4 py-2 rounded-xl shadow-xs hover:bg-primary/90 transition-all"
						>
							<ExternalLink class="w-3.5 h-3.5" />
							<span>{isBn ? previewTutorial.action_label_bn || previewTutorial.action_label || 'পেজে যান' : previewTutorial.action_label || 'Go to Page'}</span>
						</a>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
