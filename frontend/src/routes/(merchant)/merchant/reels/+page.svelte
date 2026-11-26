<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Video, Radio, Plus, Trash2, Eye, Heart, ShoppingBag, Play } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let tab = $state<'reels' | 'live'>('reels');
	let reels = $state<any[]>([]);
	let streams = $state<any[]>([]);
	let products = $state<any[]>([]);

	// New Reel Form
	let rTitle = $state('');
	let rTitleBn = $state('');
	let rVideoUrl = $state('');
	let rThumbUrl = $state('');
	let rCaption = $state('');
	let rIsStory = $state(false);
	let rSelectedProducts = $state<string[]>([]);
	let creatingReel = $state(false);

	// New Live Form
	let lTitle = $state('');
	let lTitleBn = $state('');
	let lStreamUrl = $state('');
	let lDesc = $state('');
	let lGoLiveNow = $state(true);
	let creatingLive = $state(false);

	onMount(async () => {
		await Promise.all([loadReels(), loadStreams(), loadMyProducts()]);
	});

	async function loadReels() {
		const res = await api.get<{ reels: any[] }>('/merchants/my/reels');
		if (res.success && res.data?.reels) reels = res.data.reels;
	}

	async function loadStreams() {
		const res = await api.get<{ streams: any[] }>('/merchants/my/live-streams');
		if (res.success && res.data?.streams) streams = res.data.streams;
	}

	async function loadMyProducts() {
		const res = await api.get<{ products: any[] }>('/subscriptions/catalog');
		if (res.success && res.data?.products) products = res.data.products.slice(0, 25);
	}

	function toggleProd(id: string) {
		if (rSelectedProducts.includes(id)) {
			rSelectedProducts = rSelectedProducts.filter((x) => x !== id);
		} else {
			rSelectedProducts = [...rSelectedProducts, id];
		}
	}

	async function createReel() {
		if (!rTitle.trim() || !rVideoUrl.trim()) {
			toast.error(isBn ? 'টাইটেল ও ভিডিও লিংক দিন' : 'Title and Video URL required');
			return;
		}
		creatingReel = true;
		try {
			const res = await api.post('/merchants/my/reels', {
				title: rTitle.trim(),
				title_bn: rTitleBn.trim(),
				caption: rCaption.trim(),
				video_url: rVideoUrl.trim(),
				thumbnail_url: rThumbUrl.trim(),
				product_ids: rSelectedProducts,
				is_story: rIsStory,
				tags: ['kazi', 'shoppable']
			});
			if (res.success) {
				toast.success(isBn ? 'রিলস পাবলিশ হয়েছে!' : 'Shoppable Reel published!');
				rTitle = '';
				rTitleBn = '';
				rVideoUrl = '';
				rThumbUrl = '';
				rCaption = '';
				rSelectedProducts = [];
				await loadReels();
			}
		} finally {
			creatingReel = false;
		}
	}

	async function deleteReel(id: string) {
		await api.delete(`/merchants/my/reels/${id}`);
		toast.success(isBn ? 'ডিলিট হয়েছে' : 'Deleted');
		await loadReels();
	}

	async function createLiveStream() {
		if (!lTitle.trim() || !lStreamUrl.trim()) {
			toast.error(isBn ? 'টাইটেল ও স্ট্রিম URL দিন' : 'Title and Stream URL required');
			return;
		}
		creatingLive = true;
		try {
			const res = await api.post('/merchants/my/live-streams', {
				title: lTitle.trim(),
				title_bn: lTitleBn.trim(),
				description: lDesc.trim(),
				stream_url: lStreamUrl.trim(),
				product_ids: rSelectedProducts,
				pinned_product_id: rSelectedProducts[0] || '',
				go_live_now: lGoLiveNow
			});
			if (res.success) {
				toast.success(isBn ? 'লাইভ স্ট্রিম তৈরি হয়েছে!' : 'Live stream created!');
				lTitle = '';
				lTitleBn = '';
				lStreamUrl = '';
				lDesc = '';
				await loadStreams();
			}
		} finally {
			creatingLive = false;
		}
	}

	async function setStreamStatus(id: string, status: 'live' | 'ended') {
		await api.patch(`/merchants/my/live-streams/${id}/status`, { status });
		toast.success(isBn ? `স্ট্রিম ${status}` : `Stream marked ${status}`);
		await loadStreams();
	}
</script>

<svelte:head>
	<title>{isBn ? 'শপেবল রিলস ও লাইভ শপিং | KAZI Merchant' : 'Reels & Live Commerce | KAZI Merchant'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
		<div>
			<h1 class="text-xl font-black text-slate-900">{isBn ? 'শপেবল রিলস ও লাইভ কমার্স স্টুডিও' : 'Shoppable Reels & Live Commerce Studio'}</h1>
			<p class="text-xs text-slate-500">{isBn ? 'ভিডিওতে পণ্য ট্যাগ করে সরাসরি বিক্রি বাড়ান' : 'Upload short vertical reels & host live shopping shows with instant Add-to-Cart'}</p>
		</div>
		<div class="inline-flex rounded-xl bg-slate-100 p-1">
			<button type="button" onclick={() => (tab = 'reels')} class="rounded-lg px-4 py-1.5 text-xs font-bold {tab === 'reels' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-600'}">
				<Video class="mr-1 inline h-3.5 w-3.5" /> {isBn ? 'শপেবল রিলস' : 'Reels & Stories'}
			</button>
			<button type="button" onclick={() => (tab = 'live')} class="rounded-lg px-4 py-1.5 text-xs font-bold {tab === 'live' ? 'bg-white text-rose-600 shadow-xs' : 'text-slate-600'}">
				<Radio class="mr-1 inline h-3.5 w-3.5" /> {isBn ? 'লাইভ শপিং' : 'Live Streams'}
			</button>
		</div>
	</div>

	{#if tab === 'reels'}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-5">
			<div class="space-y-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-2">
				<h2 class="text-sm font-extrabold text-slate-900">{isBn ? 'নতুন শপেবল রিল আপলোড' : 'Publish Shoppable Reel / Story'}</h2>
				<Input bind:value={rTitle} placeholder="Title (English)" />
				<Input bind:value={rTitleBn} placeholder="শিরোনাম (বাংলা - ঐচ্ছিক)" />
				<Input bind:value={rVideoUrl} placeholder="Video URL (https://.../video.mp4)" />
				<Input bind:value={rThumbUrl} placeholder="Thumbnail Image URL (optional)" />
				<Input bind:value={rCaption} placeholder="Caption" />
				<label class="flex items-center gap-2 text-xs font-semibold text-slate-700">
					<input type="checkbox" bind:checked={rIsStory} />
					{isBn ? '২৪ ঘণ্টার স্টোরি হিসেবে পাবলিশ করুন' : 'Publish as 24h Story'}
				</label>

				{#if products.length > 0}
					<div>
						<p class="mb-1.5 text-xs font-bold text-slate-700">{isBn ? 'পণ্য ট্যাগ করুন' : 'Tag Products in Video'}</p>
						<div class="flex max-h-32 flex-wrap gap-1.5 overflow-y-auto rounded-xl border border-slate-100 bg-slate-50 p-2">
							{#each products as p (p.id)}
								<button type="button" onclick={() => toggleProd(p.id)} class="rounded-full border px-2.5 py-1 text-[11px] font-semibold {rSelectedProducts.includes(p.id) ? 'border-emerald-500 bg-emerald-500 text-white' : 'border-slate-200 bg-white text-slate-700'}">
									{p.name}
								</button>
							{/each}
						</div>
					</div>
				{/if}

				<Button class="w-full bg-indigo-600 text-white hover:bg-indigo-500" disabled={creatingReel} onclick={createReel}>
					<Plus class="mr-1.5 h-4 w-4" /> {creatingReel ? (isBn ? 'পাবলিশ হচ্ছে...' : 'Publishing...') : (isBn ? 'পাবলিশ করুন' : 'Publish Reel')}
				</Button>
			</div>

			<div class="space-y-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-3">
				<h2 class="text-sm font-extrabold text-slate-900">{isBn ? 'আমার পাবলিশ করা রিলস' : 'Published Reels'} ({reels.length})</h2>
				{#if reels.length === 0}
					<p class="py-8 text-center text-xs text-slate-400">{isBn ? 'কোনো রিলস নেই।' : 'No reels published yet.'}</p>
				{:else}
					<div class="space-y-2.5">
						{#each reels as r (r.id)}
							<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3">
								<div class="min-w-0">
									<div class="flex items-center gap-2">
										<p class="truncate text-sm font-bold text-slate-900">{r.title}</p>
										{#if r.is_story}<Badge class="bg-amber-100 text-amber-800">24h Story</Badge>{/if}
									</div>
									<div class="mt-1 flex items-center gap-3 text-xs text-slate-500">
										<span class="inline-flex items-center gap-1"><Eye class="h-3.5 w-3.5" /> {formatNumber(r.view_count)}</span>
										<span class="inline-flex items-center gap-1"><Heart class="h-3.5 w-3.5 text-rose-500" /> {formatNumber(r.like_count)}</span>
										<span class="inline-flex items-center gap-1"><ShoppingBag class="h-3.5 w-3.5 text-emerald-600" /> {formatNumber(r.cart_add_count)}</span>
									</div>
								</div>
								<button type="button" onclick={() => deleteReel(r.id)} class="rounded-lg p-2 text-rose-500 hover:bg-rose-50">
									<Trash2 class="h-4 w-4" />
								</button>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-5">
			<div class="space-y-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-2">
				<h2 class="text-sm font-extrabold text-slate-900">{isBn ? 'নতুন লাইভ শপিং শো' : 'Create Live Shopping Stream'}</h2>
				<Input bind:value={lTitle} placeholder="Live Show Title (English)" />
				<Input bind:value={lTitleBn} placeholder="শো-এর শিরোনাম (বাংলা)" />
				<Input bind:value={lStreamUrl} placeholder="Stream / Video URL (https://...)" />
				<Input bind:value={lDesc} placeholder="Show description" />
				<label class="flex items-center gap-2 text-xs font-semibold text-slate-700">
					<input type="checkbox" bind:checked={lGoLiveNow} />
					{isBn ? 'এখনই লাইভ শুরু করুন' : 'Go Live Immediately'}
				</label>
				<Button class="w-full bg-rose-600 text-white hover:bg-rose-500" disabled={creatingLive} onclick={createLiveStream}>
					<Radio class="mr-1.5 h-4 w-4" /> {creatingLive ? '...' : (isBn ? 'লাইভ শো তৈরি করুন' : 'Launch Live Stream')}
				</Button>
			</div>

			<div class="space-y-3 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-3">
				<h2 class="text-sm font-extrabold text-slate-900">{isBn ? 'লাইভ স্ট্রিম তালিকা' : 'My Live Streams'}</h2>
				{#each streams as st (st.id)}
					<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3.5">
						<div>
							<div class="flex items-center gap-2">
								<Badge class={st.status === 'live' ? 'bg-rose-600 text-white' : 'bg-slate-200 text-slate-700'}>{st.status.toUpperCase()}</Badge>
								<p class="text-sm font-bold text-slate-900">{st.title}</p>
							</div>
							<p class="mt-1 text-xs text-slate-500">Viewers: {formatNumber(st.viewer_count)} (Peak {formatNumber(st.peak_viewers)}) • Likes: {formatNumber(st.like_count)}</p>
						</div>
						<div class="flex gap-2">
							{#if st.status === 'scheduled'}
								<Button size="sm" class="bg-rose-600 text-white" onclick={() => setStreamStatus(st.id, 'live')}><Play class="mr-1 h-3.5 w-3.5" /> Go Live</Button>
							{:else if st.status === 'live'}
								<Button size="sm" variant="outline" onclick={() => setStreamStatus(st.id, 'ended')}>End Stream</Button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
