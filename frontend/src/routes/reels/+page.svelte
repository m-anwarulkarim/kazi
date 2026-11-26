<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Heart,
		Share2,
		ShoppingBag,
		Play,
		Pause,
		Volume2,
		VolumeX,
		Sparkles,
		Video,
		Plus,
		ChevronUp,
		ChevronDown,
		Store,
		Award,
		X,
		Radio
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let reels = $state<any[]>([]);
	let stories = $state<any[]>([]);
	let activeIndex = $state(0);
	let muted = $state(true);
	let paused = $state(false);
	let activeStory = $state<any | null>(null);

	// UGC Submit Modal
	let showUGCModal = $state(false);
	let ugcTitle = $state('');
	let ugcCaption = $state('');
	let ugcVideoUrl = $state('');
	let submittingUGC = $state(false);
	let mySubmissions = $state<any[]>([]);

	let feedContainer: HTMLElement | null = $state(null);

	onMount(async () => {
		await loadFeed();
		if (auth.isLoggedIn) {
			await loadMyUGC();
		}
	});

	async function loadFeed() {
		loading = true;
		try {
			const res = await api.get<{ reels: any[] }>('/reels/feed');
			if (res.success && res.data?.reels) {
				const all = res.data.reels;
				stories = all.filter((r) => r.is_story);
				reels = all.filter((r) => !r.is_story);
				if (reels.length === 0 && stories.length > 0) {
					reels = stories;
				}
				if (reels.length > 0) {
					void api.post(`/reels/${reels[0].id}/view`, {});
				}
			}
		} catch {
			toast.error(isBn ? 'রিলস লোড করতে ব্যর্থ হয়েছে' : 'Failed to load reels');
		} finally {
			loading = false;
		}
	}

	async function loadMyUGC() {
		try {
			const res = await api.get<{ submissions: any[] }>('/reels/ugc/mine');
			if (res.success && res.data?.submissions) {
				mySubmissions = res.data.submissions;
			}
		} catch {
			// ignore
		}
	}

	function scrollToIndex(idx: number) {
		if (idx < 0 || idx >= reels.length) return;
		activeIndex = idx;
		void api.post(`/reels/${reels[idx].id}/view`, {});
		if (feedContainer) {
			const card = feedContainer.children[idx] as HTMLElement | undefined;
			card?.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}
	}

	function onFeedScroll() {
		if (!feedContainer || reels.length === 0) return;
		const h = feedContainer.clientHeight || 1;
		const idx = Math.round(feedContainer.scrollTop / h);
		if (idx !== activeIndex && idx >= 0 && idx < reels.length) {
			activeIndex = idx;
			void api.post(`/reels/${reels[idx].id}/view`, {});
		}
	}

	async function toggleLike(reel: any) {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'লাইক দিতে লগইন করুন' : 'Please sign in to like');
			return;
		}
		try {
			const res = await api.post<{ liked: boolean; like_count: number }>(`/reels/${reel.id}/like`, {});
			if (res.success && res.data) {
				reel.liked_by_me = res.data.liked;
				reel.like_count = res.data.like_count;
			}
		} catch {
			toast.error(isBn ? 'লাইক আপডেট করা যায়নি' : 'Could not update like');
		}
	}

	function addProductToCart(reel: any, prod: any) {
		cart.addItem(
			prod.merchant_id,
			prod.merchant_name || 'KAZI Store',
			{
				id: prod.id,
				name: isBn && prod.name_bn ? prod.name_bn : prod.name,
				price: Math.round((prod.price || 0) / 100)
			},
			1
		);
		reel.cart_add_count = (reel.cart_add_count || 0) + 1;
		void api.post(`/reels/${reel.id}/cart-add`, {});
		if (reel.creator_slug) {
			void api.post(`/creators/${reel.creator_slug}/track`, {
				product_id: prod.id,
				event_type: 'add_to_cart'
			});
		}
		toast.success(isBn ? `${prod.name_bn || prod.name} কার্টে যোগ হয়েছে` : `Added ${prod.name} to cart`);
	}

	async function shareReel(reel: any) {
		const url = `${window.location.origin}/reels?id=${reel.id}`;
		if (navigator.share) {
			try {
				await navigator.share({ title: reel.title, url });
				return;
			} catch {
				// fallback copy
			}
		}
		await navigator.clipboard?.writeText(url);
		toast.success(isBn ? 'লিংক কপি হয়েছে!' : 'Reel link copied!');
	}

	async function submitUGC() {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'UGC ভিডিও জমা দিতে লগইন করুন' : 'Sign in to submit UGC');
			return;
		}
		if (!ugcTitle.trim() || !ugcVideoUrl.trim()) {
			toast.error(isBn ? 'টাইটেল ও ভিডিও লিংক দিন' : 'Title and video URL are required');
			return;
		}
		submittingUGC = true;
		try {
			const res = await api.post('/reels/ugc', {
				title: ugcTitle.trim(),
				caption: ugcCaption.trim(),
				video_url: ugcVideoUrl.trim()
			});
			if (res.success) {
				toast.success(isBn ? 'ভিডিও জমা হয়েছে! অনুমোদনের পর পয়েন্ট পাবেন।' : 'UGC submitted! You will earn points upon approval.');
				ugcTitle = '';
				ugcCaption = '';
				ugcVideoUrl = '';
				showUGCModal = false;
				await loadMyUGC();
			} else {
				toast.error(res.message || 'Failed');
			}
		} catch {
			toast.error(isBn ? 'জমা দিতে ব্যর্থ হয়েছে' : 'Submission failed');
		} finally {
			submittingUGC = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'শপেবল রিলস ও স্টোরিজ | KAZI' : 'Shoppable Reels & Stories | KAZI'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-950 text-white">
	<!-- Top Bar -->
	<div class="sticky top-0 z-30 border-b border-white/10 bg-slate-950/90 backdrop-blur-md">
		<div class="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3">
			<div class="flex items-center gap-3">
				<div class="grid h-9 w-9 place-items-center rounded-xl bg-gradient-to-br from-rose-500 to-amber-500 shadow-lg shadow-rose-500/20">
					<Video class="h-5 w-5 text-white" />
				</div>
				<div>
					<h1 class="text-base font-extrabold tracking-tight sm:text-lg">
						{isBn ? 'শপেবল রিলস' : 'Shoppable Reels'}
					</h1>
					<p class="hidden text-xs text-slate-400 sm:block">
						{isBn ? 'ভিডিও দেখুন আর ট্যাপ করেই কার্টে যোগ করুন' : 'Watch & tap product cards to shop instantly'}
					</p>
				</div>
			</div>

			<div class="flex items-center gap-2">
				<a href="/live" class="inline-flex items-center gap-1.5 rounded-xl border border-rose-500/40 bg-rose-500/15 px-3 py-1.5 text-xs font-bold text-rose-300 transition hover:bg-rose-500/25">
					<Radio class="h-3.5 w-3.5 animate-pulse" />
					{isBn ? 'লাইভ শপিং' : 'Live Shopping'}
				</a>
				<a href="/creator" class="hidden items-center gap-1.5 rounded-xl border border-white/15 bg-white/5 px-3 py-1.5 text-xs font-semibold text-slate-200 transition hover:bg-white/10 sm:inline-flex">
					<Sparkles class="h-3.5 w-3.5 text-amber-400" />
					{isBn ? 'ক্রিয়েটর' : 'Creators'}
				</a>
				<Button size="sm" class="h-8 gap-1.5 rounded-xl bg-emerald-500 text-xs font-bold text-slate-950 hover:bg-emerald-400" onclick={() => (showUGCModal = true)}>
					<Plus class="h-3.5 w-3.5" />
					{isBn ? 'ভিডিও দিন ও পয়েন্ট জিতুন' : 'Post & Earn'}
				</Button>
			</div>
		</div>

		<!-- Stories Strip -->
		{#if stories.length > 0}
			<div class="mx-auto flex max-w-6xl items-center gap-3 overflow-x-auto px-4 pb-3">
				{#each stories as st (st.id)}
					<button
						type="button"
						onclick={() => (activeStory = st)}
						class="group flex shrink-0 flex-col items-center gap-1 text-center"
					>
						<div class="rounded-full bg-gradient-to-tr from-amber-400 via-rose-500 to-violet-600 p-0.5 transition group-hover:scale-105">
							<div class="h-12 w-12 overflow-hidden rounded-full border-2 border-slate-950 bg-slate-800">
								{#if st.thumbnail_url}
									<img src={st.thumbnail_url} alt={st.title} class="h-full w-full object-cover" />
								{:else}
									<div class="grid h-full w-full place-items-center text-xs font-bold text-amber-300">
										{(st.merchant_name || st.author_name || 'K').slice(0, 2).toUpperCase()}
									</div>
								{/if}
							</div>
						</div>
						<span class="max-w-[64px] truncate text-[10px] font-medium text-slate-300">
							{st.merchant_name || st.author_name}
						</span>
					</button>
				{/each}
			</div>
		{/if}
	</div>

	<!-- Main Vertical Reels Theatre -->
	<div class="mx-auto flex max-w-6xl flex-col items-center justify-center px-2 py-4 sm:px-4">
		{#if loading}
			<div class="flex h-[75vh] w-full max-w-[420px] items-center justify-center rounded-3xl border border-white/10 bg-slate-900">
				<div class="h-10 w-10 animate-spin rounded-full border-4 border-emerald-400 border-t-transparent"></div>
			</div>
		{:else if reels.length === 0}
			<div class="my-12 w-full max-w-md rounded-3xl border border-white/10 bg-slate-900/80 p-8 text-center">
				<Video class="mx-auto mb-3 h-12 w-12 text-slate-500" />
				<h2 class="text-lg font-bold">{isBn ? 'এখনো কোনো রিলস নেই' : 'No Shoppable Reels Yet'}</h2>
				<p class="mt-1 text-sm text-slate-400">
					{isBn ? 'প্রথম ইউজার হিসেবে আপনার প্রিয় পণ্যের রিভিউ ভিডিও আপলোড করে রিওয়ার্ড পয়েন্ট জিতে নিন!' : 'Be the first to upload a product review reel and earn loyalty reward points!'}
				</p>
				<Button class="mt-4 bg-emerald-500 text-slate-950 hover:bg-emerald-400" onclick={() => (showUGCModal = true)}>
					{isBn ? 'UGC ভিডিও সাবমিট করুন' : 'Submit UGC Video'}
				</Button>
			</div>
		{:else}
			<div class="relative flex w-full items-center justify-center gap-4">
				<!-- Snap Vertical Feed -->
				<div
					bind:this={feedContainer}
					onscroll={onFeedScroll}
					class="h-[calc(100vh-140px)] w-full max-w-[430px] snap-y snap-mandatory overflow-y-auto rounded-3xl border border-white/10 bg-black shadow-2xl scrollbar-none"
				>
					{#each reels as reel, i (reel.id)}
						<article class="relative flex h-[calc(100vh-140px)] w-full snap-start flex-col justify-between overflow-hidden bg-slate-900">
							<!-- Video / Visual Backdrop -->
							{#if reel.video_url && (reel.video_url.endsWith('.mp4') || reel.video_url.endsWith('.webm') || reel.video_url.includes('video'))}
								<video
									src={reel.video_url}
									poster={reel.thumbnail_url}
									class="absolute inset-0 h-full w-full object-cover"
									autoplay={i === activeIndex && !paused}
									loop
									{muted}
									playsinline
								></video>
							{:else if reel.thumbnail_url}
								<img src={reel.thumbnail_url} alt={reel.title} class="absolute inset-0 h-full w-full object-cover" />
							{:else}
								<div class="absolute inset-0 bg-gradient-to-br from-indigo-950 via-slate-900 to-emerald-950"></div>
							{/if}

							<div class="pointer-events-none absolute inset-0 bg-gradient-to-t from-black/90 via-black/20 to-black/40"></div>

							<!-- Top Overlay Controls -->
							<div class="relative z-10 flex items-center justify-between p-4">
								<div class="flex items-center gap-2">
									{#if reel.merchant_name}
										<Badge class="border-white/20 bg-black/50 text-white backdrop-blur-md">
											<Store class="mr-1 h-3 w-3 text-emerald-400" />
											{reel.merchant_name}
										</Badge>
									{/if}
									{#if reel.creator_slug}
										<a href={`/creator/${reel.creator_slug}`} class="rounded-full bg-amber-500/90 px-2.5 py-0.5 text-[11px] font-bold text-slate-950 hover:bg-amber-400">
											@{reel.creator_slug}
										</a>
									{/if}
								</div>
								<div class="flex items-center gap-1.5">
									<button type="button" onclick={() => (paused = !paused)} class="grid h-8 w-8 place-items-center rounded-full bg-black/50 text-white backdrop-blur-md hover:bg-black/70" aria-label="Toggle playback">
										{#if paused}<Play class="h-4 w-4" />{:else}<Pause class="h-4 w-4" />{/if}
									</button>
									<button type="button" onclick={() => (muted = !muted)} class="grid h-8 w-8 place-items-center rounded-full bg-black/50 text-white backdrop-blur-md hover:bg-black/70" aria-label="Toggle sound">
										{#if muted}<VolumeX class="h-4 w-4" />{:else}<Volume2 class="h-4 w-4" />{/if}
									</button>
								</div>
							</div>

							<!-- Bottom Content + Right Action Rail -->
							<div class="relative z-10 flex items-end justify-between gap-3 p-4">
								<div class="min-w-0 flex-1 space-y-2.5">
									<div>
										<h2 class="text-base font-extrabold leading-snug text-white">
											{isBn && reel.title_bn ? reel.title_bn : reel.title}
										</h2>
										{#if reel.caption}
											<p class="mt-0.5 line-clamp-2 text-xs text-slate-300">{reel.caption}</p>
										{/if}
										{#if reel.tags?.length}
											<div class="mt-1.5 flex flex-wrap gap-1">
												{#each reel.tags as tag}
													<span class="text-[11px] font-semibold text-emerald-300">#{tag}</span>
												{/each}
											</div>
										{/if}
									</div>

									<!-- In-Video Tagged Shoppable Product Cards -->
									{#if reel.products?.length > 0}
										<div class="flex gap-2 overflow-x-auto pb-1">
											{#each reel.products as prod (prod.id)}
												<div class="flex min-w-[210px] items-center gap-2.5 rounded-2xl border border-white/15 bg-slate-950/85 p-2 backdrop-blur-md">
													{#if prod.image_url}
														<img src={prod.image_url} alt={prod.name} class="h-12 w-12 shrink-0 rounded-xl object-cover" />
													{:else}
														<div class="grid h-12 w-12 shrink-0 place-items-center rounded-xl bg-emerald-500/20 text-emerald-400">
															<ShoppingBag class="h-5 w-5" />
														</div>
													{/if}
													<div class="min-w-0 flex-1">
														<p class="truncate text-xs font-bold text-white">{isBn && prod.name_bn ? prod.name_bn : prod.name}</p>
														<p class="text-xs font-extrabold text-emerald-400">{formatPrice(Math.round((prod.price || 0) / 100))}</p>
													</div>
													<button
														type="button"
														onclick={() => addProductToCart(reel, prod)}
														class="shrink-0 rounded-xl bg-emerald-500 px-2.5 py-1.5 text-[11px] font-extrabold text-slate-950 transition hover:bg-emerald-400"
													>
														{isBn ? '+ কার্ট' : '+ Add'}
													</button>
												</div>
											{/each}
										</div>
									{/if}
								</div>

								<!-- Side Action Rail -->
								<div class="flex shrink-0 flex-col items-center gap-4 pb-2">
									<button type="button" onclick={() => toggleLike(reel)} class="flex flex-col items-center gap-1">
										<span class="grid h-11 w-11 place-items-center rounded-full bg-black/50 backdrop-blur-md transition hover:scale-110 {reel.liked_by_me ? 'text-rose-500' : 'text-white'}">
											<Heart class="h-5 w-5 {reel.liked_by_me ? 'fill-rose-500' : ''}" />
										</span>
										<span class="text-[11px] font-bold">{formatNumber(reel.like_count || 0)}</span>
									</button>

									<button type="button" onclick={() => shareReel(reel)} class="flex flex-col items-center gap-1">
										<span class="grid h-11 w-11 place-items-center rounded-full bg-black/50 text-white backdrop-blur-md transition hover:scale-110">
											<Share2 class="h-5 w-5" />
										</span>
										<span class="text-[11px] font-bold">{isBn ? 'শেয়ার' : 'Share'}</span>
									</button>

									<div class="flex flex-col items-center gap-0.5 text-slate-300">
										<ShoppingBag class="h-4 w-4 text-emerald-400" />
										<span class="text-[10px] font-bold">{formatNumber(reel.cart_add_count || 0)}</span>
									</div>
								</div>
							</div>
						</article>
					{/each}
				</div>

				<!-- Desktop Up/Down Navigation Controls -->
				<div class="hidden flex-col gap-2 sm:flex">
					<button
						type="button"
						disabled={activeIndex <= 0}
						onclick={() => scrollToIndex(activeIndex - 1)}
						class="grid h-11 w-11 place-items-center rounded-full border border-white/15 bg-slate-900 text-white transition hover:bg-slate-800 disabled:opacity-30"
						aria-label="Previous reel"
					>
						<ChevronUp class="h-5 w-5" />
					</button>
					<span class="text-center text-xs font-bold text-slate-400">{activeIndex + 1}/{reels.length}</span>
					<button
						type="button"
						disabled={activeIndex >= reels.length - 1}
						onclick={() => scrollToIndex(activeIndex + 1)}
						class="grid h-11 w-11 place-items-center rounded-full border border-white/15 bg-slate-900 text-white transition hover:bg-slate-800 disabled:opacity-30"
						aria-label="Next reel"
					>
						<ChevronDown class="h-5 w-5" />
					</button>
				</div>
			</div>
		{/if}
	</div>
</div>

<!-- Story Viewer Modal -->
{#if activeStory}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/90 p-4 backdrop-blur-sm">
		<div class="relative w-full max-w-sm overflow-hidden rounded-3xl border border-white/15 bg-slate-900 p-5">
			<button type="button" onclick={() => (activeStory = null)} class="absolute right-3 top-3 grid h-8 w-8 place-items-center rounded-full bg-white/10 text-white hover:bg-white/20">
				<X class="h-4 w-4" />
			</button>
			<p class="text-xs font-bold uppercase tracking-wider text-amber-400">{isBn ? '২৪ ঘণ্টার স্টোরি' : '24h Story'}</p>
			<h3 class="mt-1 text-lg font-extrabold text-white">{isBn && activeStory.title_bn ? activeStory.title_bn : activeStory.title}</h3>
			<p class="mt-1 text-xs text-slate-300">{activeStory.caption}</p>
			{#if activeStory.thumbnail_url}
				<img src={activeStory.thumbnail_url} alt={activeStory.title} class="mt-3 h-72 w-full rounded-2xl object-cover" />
			{/if}
			{#if activeStory.products?.length}
				<div class="mt-3 space-y-2">
					{#each activeStory.products as prod}
						<div class="flex items-center justify-between rounded-xl bg-white/5 p-2.5">
							<div>
								<p class="text-xs font-bold text-white">{prod.name}</p>
								<p class="text-xs font-bold text-emerald-400">{formatPrice(Math.round((prod.price || 0) / 100))}</p>
							</div>
							<Button size="sm" class="h-7 bg-emerald-500 text-xs text-slate-950" onclick={() => addProductToCart(activeStory, prod)}>
								{isBn ? '+ কার্ট' : '+ Add'}
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>
{/if}

<!-- UGC Submission Modal -->
{#if showUGCModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4 backdrop-blur-sm">
		<div class="w-full max-w-md rounded-3xl border border-white/15 bg-slate-900 p-6 text-white shadow-2xl">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Award class="h-5 w-5 text-amber-400" />
					<h2 class="text-lg font-extrabold">{isBn ? 'UGC ভিডিও জমা দিন' : 'Submit Review Video'}</h2>
				</div>
				<button type="button" onclick={() => (showUGCModal = false)} class="rounded-full p-1 text-slate-400 hover:bg-white/10 hover:text-white">
					<X class="h-5 w-5" />
				</button>
			</div>
			<p class="mt-1 text-xs text-slate-400">
				{isBn ? 'আপনার আনবক্সিং বা খাবারের রিভিউ ভিডিও দিন — অনুমোদিত হলে ১৫০+ লয়্যালটি পয়েন্ট পাবেন!' : 'Share your unboxing or food review video — earn 150+ loyalty points once approved!'}
			</p>

			<div class="mt-4 space-y-3">
				<div>
					<label class="mb-1 block text-xs font-semibold text-slate-300" for="ugc-title">{isBn ? 'ভিডিও শিরোনাম' : 'Video Title'}</label>
					<Input id="ugc-title" bind:value={ugcTitle} placeholder={isBn ? 'যেমন: দারুণ কাচ্চি বিরিয়ানি রিভিউ' : 'e.g. Best Kacchi Biryani Unboxing'} class="border-white/15 bg-slate-800 text-white" />
				</div>
				<div>
					<label class="mb-1 block text-xs font-semibold text-slate-300" for="ugc-url">{isBn ? 'ভিডিও URL (MP4 / Link)' : 'Video URL (MP4 / Link)'}</label>
					<Input id="ugc-url" bind:value={ugcVideoUrl} placeholder="https://..." class="border-white/15 bg-slate-800 text-white" />
				</div>
				<div>
					<label class="mb-1 block text-xs font-semibold text-slate-300" for="ugc-cap">{isBn ? 'ক্যাপশন' : 'Caption'}</label>
					<Input id="ugc-cap" bind:value={ugcCaption} placeholder={isBn ? 'আপনার অভিজ্ঞতা লিখুন...' : 'Share your thoughts...'} class="border-white/15 bg-slate-800 text-white" />
				</div>
				<Button class="w-full bg-emerald-500 font-bold text-slate-950 hover:bg-emerald-400" disabled={submittingUGC} onclick={submitUGC}>
					{submittingUGC ? (isBn ? 'জমা হচ্ছে...' : 'Submitting...') : (isBn ? 'ভিডিও জমা দিন' : 'Submit for Reward Points')}
				</Button>
			</div>

			{#if mySubmissions.length > 0}
				<div class="mt-5 border-t border-white/10 pt-4">
					<p class="mb-2 text-xs font-bold text-slate-400">{isBn ? 'আমার জমা দেওয়া ভিডিও' : 'My Submissions'}</p>
					<div class="max-h-36 space-y-2 overflow-y-auto">
						{#each mySubmissions as s (s.id)}
							<div class="flex items-center justify-between rounded-xl bg-white/5 px-3 py-2 text-xs">
								<span class="truncate font-semibold">{s.title}</span>
								<Badge class={s.status === 'approved' ? 'bg-emerald-500/20 text-emerald-300' : s.status === 'rejected' ? 'bg-rose-500/20 text-rose-300' : 'bg-amber-500/20 text-amber-300'}>
									{s.status}{s.reward_points > 0 ? ` (+${s.reward_points} pts)` : ''}
								</Badge>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</div>
{/if}
