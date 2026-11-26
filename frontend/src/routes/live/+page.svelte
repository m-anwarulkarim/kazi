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
	import { Radio, Users, Heart, ShoppingBag, Send, Calendar, PlayCircle, Sparkles } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let streams = $state<any[]>([]);
	let activeStream = $state<any | null>(null);
	let comments = $state<any[]>([]);
	let commentText = $state('');
	let sendingComment = $state(false);

	onMount(async () => {
		await loadStreams();
	});

	async function loadStreams() {
		loading = true;
		try {
			const res = await api.get<{ streams: any[] }>('/live-streams');
			if (res.success && res.data?.streams) {
				streams = res.data.streams;
				if (streams.length > 0 && !activeStream) {
					await selectStream(streams[0]);
				}
			}
		} catch {
			toast.error(isBn ? 'লাইভ স্ট্রিম লোড করা যায়নি' : 'Failed to load live streams');
		} finally {
			loading = false;
		}
	}

	async function selectStream(st: any) {
		activeStream = st;
		void api.post(`/live-streams/${st.id}/join`, {}).then((r: any) => {
			if (r.success && r.data?.viewer_count != null) {
				st.viewer_count = r.data.viewer_count;
			}
		});
		try {
			const res = await api.get<{ comments: any[] }>(`/live-streams/${st.id}`);
			if (res.success && res.data?.comments) {
				comments = res.data.comments;
			}
		} catch {
			comments = [];
		}
	}

	async function likeStream() {
		if (!activeStream) return;
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'লাইক দিতে লগইন করুন' : 'Please sign in to send hearts');
			return;
		}
		const res = await api.post<{ like_count: number }>(`/live-streams/${activeStream.id}/like`, {});
		if (res.success && res.data) {
			activeStream.like_count = res.data.like_count;
		}
	}

	async function sendComment() {
		if (!activeStream || !commentText.trim()) return;
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'কমেন্ট করতে লগইন করুন' : 'Sign in to chat');
			return;
		}
		sendingComment = true;
		try {
			const res = await api.post<any>(`/live-streams/${activeStream.id}/comments`, {
				message: commentText.trim()
			});
			if (res.success && res.data) {
				comments = [res.data, ...comments];
				commentText = '';
			}
		} catch {
			toast.error(isBn ? 'কমেন্ট পাঠানো যায়নি' : 'Failed to send comment');
		} finally {
			sendingComment = false;
		}
	}

	function addProduct(prod: any) {
		cart.addItem(
			prod.merchant_id,
			prod.merchant_name || 'KAZI Live',
			{
				id: prod.id,
				name: isBn && prod.name_bn ? prod.name_bn : prod.name,
				price: Math.round((prod.price || 0) / 100)
			},
			1
		);
		toast.success(isBn ? `${prod.name_bn || prod.name} কার্টে যোগ হয়েছে` : `Added ${prod.name} to cart`);
	}
</script>

<svelte:head>
	<title>{isBn ? 'লাইভ কমার্স শপিং | KAZI' : 'Live Shopping Streams | KAZI'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-950 text-white">
	<div class="mx-auto max-w-7xl px-4 py-6 sm:px-6">
		<!-- Header -->
		<div class="mb-6 flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3">
				<div class="grid h-10 w-10 place-items-center rounded-2xl bg-gradient-to-br from-rose-500 to-fuchsia-600 shadow-lg shadow-rose-500/25">
					<Radio class="h-5 w-5 animate-pulse text-white" />
				</div>
				<div>
					<h1 class="text-xl font-extrabold sm:text-2xl">{isBn ? 'লাইভ শপিং থিয়েটার' : 'Live Shopping Theatre'}</h1>
					<p class="text-xs text-slate-400">
						{isBn ? 'লাইভ ডেমো দেখুন, প্রশ্ন করুন ও সরাসরি ফ্ল্যাশ প্রাইসে অর্ডার করুন' : 'Watch live product demos, chat with hosts & shop pinned flash deals'}
					</p>
				</div>
			</div>
			<div class="flex gap-2">
				<a href="/reels" class="rounded-xl border border-white/15 bg-white/5 px-3 py-2 text-xs font-bold hover:bg-white/10">
					{isBn ? 'শপেবল রিলস' : 'Shoppable Reels'}
				</a>
				<a href="/creator" class="rounded-xl border border-amber-400/30 bg-amber-500/10 px-3 py-2 text-xs font-bold text-amber-300 hover:bg-amber-500/20">
					{isBn ? 'ক্রিয়েটর স্টোরফ্রন্ট' : 'Creator Storefronts'}
				</a>
			</div>
		</div>

		{#if loading}
			<div class="grid h-96 place-items-center rounded-3xl border border-white/10 bg-slate-900">
				<div class="h-10 w-10 animate-spin rounded-full border-4 border-rose-500 border-t-transparent"></div>
			</div>
		{:else if !activeStream}
			<div class="rounded-3xl border border-white/10 bg-slate-900/70 p-10 text-center">
				<PlayCircle class="mx-auto mb-3 h-12 w-12 text-slate-500" />
				<h2 class="text-lg font-bold">{isBn ? 'এখন কোনো লাইভ স্ট্রিম চালু নেই' : 'No Live Streams Scheduled'}</h2>
				<p class="mt-1 text-sm text-slate-400">
					{isBn ? 'মার্চেন্টরা লাইভ শো শুরু করলেই এখানে দেখতে পাবেন।' : 'Merchants can schedule and start live shopping shows from the Merchant Portal.'}
				</p>
			</div>
		{:else}
			<!-- Active Stream Layout -->
			<div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
				<!-- Player + Pinned Products -->
				<div class="space-y-4 lg:col-span-2">
					<div class="relative aspect-video overflow-hidden rounded-3xl border border-white/15 bg-black shadow-2xl">
						{#if activeStream.stream_url && (activeStream.stream_url.endsWith('.mp4') || activeStream.stream_url.endsWith('.webm'))}
							<video src={activeStream.stream_url} poster={activeStream.thumbnail_url} controls autoplay muted class="h-full w-full object-cover"></video>
						{:else if activeStream.thumbnail_url}
							<img src={activeStream.thumbnail_url} alt={activeStream.title} class="h-full w-full object-cover" />
						{:else}
							<div class="grid h-full w-full place-items-center bg-gradient-to-br from-rose-950 via-slate-900 to-indigo-950">
								<div class="text-center">
									<Radio class="mx-auto mb-2 h-12 w-12 text-rose-400" />
									<p class="text-sm font-bold">{activeStream.stream_url}</p>
								</div>
							</div>
						{/if}

						<div class="absolute left-4 top-4 flex items-center gap-2">
							<Badge class={activeStream.status === 'live' ? 'bg-rose-600 text-white' : 'bg-amber-500 text-slate-950'}>
								{activeStream.status === 'live' ? '● LIVE' : activeStream.status.toUpperCase()}
							</Badge>
							<span class="inline-flex items-center gap-1 rounded-full bg-black/60 px-2.5 py-1 text-xs font-bold backdrop-blur-md">
								<Users class="h-3.5 w-3.5 text-emerald-400" />
								{formatNumber(activeStream.viewer_count || 0)}
							</span>
						</div>

						<button
							type="button"
							onclick={likeStream}
							class="absolute bottom-4 right-4 inline-flex items-center gap-1.5 rounded-full bg-rose-600/90 px-3.5 py-2 text-xs font-bold text-white shadow-lg transition hover:scale-105 hover:bg-rose-500"
						>
							<Heart class="h-4 w-4 fill-white" />
							{formatNumber(activeStream.like_count || 0)}
						</button>
					</div>

					<div class="rounded-2xl border border-white/10 bg-slate-900/80 p-4">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<div>
								<h2 class="text-lg font-extrabold">{isBn && activeStream.title_bn ? activeStream.title_bn : activeStream.title}</h2>
								<p class="text-xs text-slate-400">
									{activeStream.merchant_name || activeStream.host_name} • {activeStream.description}
								</p>
							</div>
						</div>

						{#if activeStream.products?.length > 0}
							<div class="mt-4">
								<p class="mb-2 flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-amber-400">
									<Sparkles class="h-3.5 w-3.5" />
									{isBn ? 'লাইভ শো-এর পণ্যসমূহ' : 'Featured Live Products'}
								</p>
								<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
									{#each activeStream.products as prod (prod.id)}
										<div class="flex items-center justify-between gap-3 rounded-2xl border border-white/10 bg-white/5 p-3 {activeStream.pinned_product_id === prod.id ? 'ring-2 ring-amber-400' : ''}">
											<div class="flex min-w-0 items-center gap-3">
												{#if prod.image_url}
													<img src={prod.image_url} alt={prod.name} class="h-12 w-12 rounded-xl object-cover" />
												{/if}
												<div class="min-w-0">
													{#if activeStream.pinned_product_id === prod.id}
														<span class="text-[10px] font-extrabold uppercase text-amber-400">PINNED DEAL</span>
													{/if}
													<p class="truncate text-sm font-bold">{isBn && prod.name_bn ? prod.name_bn : prod.name}</p>
													<p class="text-xs font-extrabold text-emerald-400">{formatPrice(Math.round((prod.price || 0) / 100))}</p>
												</div>
											</div>
											<Button size="sm" class="shrink-0 bg-emerald-500 text-xs font-bold text-slate-950 hover:bg-emerald-400" onclick={() => addProduct(prod)}>
												<ShoppingBag class="mr-1 h-3.5 w-3.5" />
												{isBn ? 'কিনুন' : 'Add'}
											</Button>
										</div>
									{/each}
								</div>
							</div>
						{/if}
					</div>
				</div>

				<!-- Live Chat Panel -->
				<div class="flex h-[520px] flex-col rounded-3xl border border-white/10 bg-slate-900/90 p-4">
					<h3 class="border-b border-white/10 pb-3 text-sm font-extrabold">
						{isBn ? 'লাইভ চ্যাট ও প্রশ্নোত্তর' : 'Live Chat & Q&A'}
					</h3>
					<div class="flex-1 space-y-2.5 overflow-y-auto py-3">
						{#if comments.length === 0}
							<p class="py-10 text-center text-xs text-slate-500">
								{isBn ? 'প্রথম মেসেজটি পাঠান!' : 'Be the first to say hello!'}
							</p>
						{:else}
							{#each comments as c (c.id)}
								<div class="rounded-xl bg-white/5 px-3 py-2 text-xs">
									<span class="font-bold text-emerald-400">{c.user_name}: </span>
									<span class="text-slate-200">{c.message}</span>
								</div>
							{/each}
						{/if}
					</div>
					<form onsubmit={(e) => { e.preventDefault(); void sendComment(); }} class="flex gap-2 border-t border-white/10 pt-3">
						<Input bind:value={commentText} placeholder={isBn ? 'কিছু লিখুন...' : 'Ask about this product...'} class="border-white/15 bg-slate-800 text-xs text-white" />
						<Button type="submit" size="sm" class="bg-rose-500 text-white hover:bg-rose-400" disabled={sendingComment}>
							<Send class="h-4 w-4" />
						</Button>
					</form>
				</div>
			</div>

			<!-- Other Live / Scheduled Streams -->
			{#if streams.length > 1}
				<div class="mt-8">
					<h3 class="mb-3 flex items-center gap-2 text-sm font-extrabold uppercase tracking-wider text-slate-300">
						<Calendar class="h-4 w-4 text-rose-400" />
						{isBn ? 'অন্যান্য লাইভ ও আসন্ন শো' : 'More Live & Upcoming Shows'}
					</h3>
					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
						{#each streams as st (st.id)}
							<button
								type="button"
								onclick={() => selectStream(st)}
								class="rounded-2xl border border-white/10 bg-slate-900 p-4 text-left transition hover:border-rose-400/50 {activeStream?.id === st.id ? 'ring-2 ring-rose-500' : ''}"
							>
								<div class="flex items-center justify-between">
									<Badge class={st.status === 'live' ? 'bg-rose-600 text-white' : 'bg-slate-800 text-slate-300'}>
										{st.status.toUpperCase()}
									</Badge>
									<span class="text-[11px] text-slate-400">{formatNumber(st.viewer_count || 0)} viewers</span>
								</div>
								<p class="mt-2 truncate text-sm font-bold text-white">{isBn && st.title_bn ? st.title_bn : st.title}</p>
								<p class="truncate text-xs text-slate-400">{st.merchant_name || st.host_name}</p>
							</button>
						{/each}
					</div>
				</div>
			{/if}
		{/if}
	</div>
</div>
