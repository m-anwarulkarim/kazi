<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		Radio,
		Plus,
		Trash2,
		Eye,
		Heart,
		ShoppingBag,
		Play,
		Edit3
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';

	let tab = $state<'reels' | 'live'>('reels');
	let reels = $state<any[]>([]);
	let streams = $state<any[]>([]);
	let loading = $state(true);
	let searchQuery = $state('');

	let filteredReels = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return reels;
		return reels.filter(
			(r: any) =>
				(r.title ?? '').toLowerCase().includes(q) ||
				(r.caption ?? '').toLowerCase().includes(q) ||
				(Array.isArray(r.tags) ? r.tags.join(' ') : '').toLowerCase().includes(q) ||
				(r.id ?? '').toLowerCase().includes(q)
		);
	});

	let filteredStreams = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return streams;
		return streams.filter(
			(s: any) =>
				(s.title ?? '').toLowerCase().includes(q) ||
				(s.description ?? '').toLowerCase().includes(q) ||
				(s.status ?? '').toLowerCase().includes(q) ||
				(s.id ?? '').toLowerCase().includes(q)
		);
	});

	// New Live Form
	let lTitle = $state('');
	let lStreamUrl = $state('');
	let lDesc = $state('');
	let lGoLiveNow = $state(true);
	let creatingLive = $state(false);

	let lastStoreVersion = -1;
	$effect(() => {
		const ver = merchantStore.storeVersion;
		if (lastStoreVersion !== -1 && ver !== lastStoreVersion) {
			lastStoreVersion = ver;
			void Promise.all([loadReels(), loadStreams()]);
		}
	});

	onMount(async () => {
		lastStoreVersion = merchantStore.storeVersion;
		loading = true;
		try {
			await Promise.all([loadReels(), loadStreams()]);
		} finally {
			loading = false;
		}
	});

	async function loadReels() {
		try {
			const res = await api.get<{ reels: any[] }>('/restaurants/my/reels');
			if (res.success && Array.isArray(res.data?.reels)) {
				reels = res.data.reels;
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load reels.'));
		}
	}

	async function loadStreams() {
		try {
			const res = await api.get<{ streams: any[] }>('/restaurants/my/live-streams');
			if (res.success && Array.isArray(res.data?.streams)) {
				streams = res.data.streams;
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load live streams.'));
		}
	}

	async function deleteReel(id: string) {
		if (!confirm('Are you sure you want to delete this reel?')) return;
		try {
			const res = await api.delete(`/restaurants/my/reels/${id}`);
			if (res.success) {
				toast.success('Reel deleted.');
				await loadReels();
			} else {
				toast.error(res.error || res.message || 'Could not delete reel.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not delete reel.'));
		}
	}

	async function createLiveStream() {
		if (!lTitle.trim() || !lStreamUrl.trim()) {
			toast.error(t('md_title_stream_required'));
			return;
		}
		creatingLive = true;
		try {
			const res = await api.post('/restaurants/my/live-streams', {
				title: lTitle.trim(),
				description: lDesc.trim(),
				stream_url: lStreamUrl.trim(),
				product_ids: [],
				pinned_product_id: '',
				go_live_now: lGoLiveNow
			});
			if (res.success) {
				toast.success('Live stream created.');
				lTitle = '';
				lStreamUrl = '';
				lDesc = '';
				await loadStreams();
			} else {
				toast.error(res.error || res.message || 'Could not create live stream.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not create live stream.'));
		} finally {
			creatingLive = false;
		}
	}

	async function setStreamStatus(id: string, status: 'live' | 'ended') {
		try {
			await api.patch(`/restaurants/my/live-streams/${id}/status`, { status });
			toast.success(`Stream marked as ${status}.`);
			await loadStreams();
		} catch (err) {
			toast.error(formatApiError(err, 'Could not update stream status.'));
		}
	}
</script>

<svelte:head>
	<title>Reels & Live Commerce - Kazi Merchant</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-border bg-background p-5 shadow-xs">
		<div>
			<h1 class="text-xl font-black text-foreground">Shoppable Reels & Live Commerce Studio</h1>
			<p class="text-xs text-muted-foreground">
				Upload short vertical reels and host live shopping streams with tagged products.
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-3">
			<div class="inline-flex rounded-xl bg-muted p-1">
				<button
					type="button"
					onclick={() => (tab = 'reels')}
					class="cursor-pointer rounded-lg px-4 py-1.5 text-xs font-bold {tab === 'reels'
						? 'bg-background text-indigo-600 shadow-xs'
						: 'text-muted-foreground'}"
				>
					<Video class="mr-1 inline h-3.5 w-3.5" /> Reels & Stories
				</button>
				<button
					type="button"
					onclick={() => (tab = 'live')}
					class="cursor-pointer rounded-lg px-4 py-1.5 text-xs font-bold {tab === 'live'
						? 'bg-background text-rose-600 shadow-xs'
						: 'text-muted-foreground'}"
				>
					<Radio class="mr-1 inline h-3.5 w-3.5" /> Live Streams
				</button>
			</div>

			{#if tab === 'reels'}
				<a href="/merchant/reels/new">
					<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-primary px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
						<Plus class="h-3.5 w-3.5" />
						Create Reel
					</Button>
				</a>
			{/if}
		</div>
	</div>

	{#if tab === 'reels'}
		<div class="space-y-4 rounded-2xl border border-border bg-background p-5 shadow-xs">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<h2 class="text-sm font-extrabold text-foreground">Published Reels ({reels.length})</h2>
			</div>

			<SearchToolbar
				bind:value={searchQuery}
				placeholder="Search reels by title, caption, or tag..."
				compact
				resultCount={filteredReels.length}
				totalCount={reels.length}
			/>

			{#if loading}
				<div class="flex items-center justify-center py-16">
					<div class="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
				</div>
			{:else if reels.length === 0}
				<div class="py-12 text-center space-y-3">
					<Video class="mx-auto h-10 w-10 text-muted-foreground" />
					<p class="text-sm font-medium text-muted-foreground">No reels published yet.</p>
					<a href="/merchant/reels/new" class="inline-block">
						<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-primary px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
							<Plus class="h-3.5 w-3.5" />
							Create Your First Reel
						</Button>
					</a>
				</div>
			{:else if filteredReels.length === 0}
				<div class="space-y-2 py-8 text-center">
					<p class="text-xs text-muted-foreground">No reels match your search.</p>
					<Button
						variant="outline"
						size="sm"
						onclick={() => (searchQuery = '')}
						class="cursor-pointer rounded-xl text-xs"
					>
						Clear search
					</Button>
				</div>
			{:else}
				<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
					{#each filteredReels as r (r.id)}
						<div class="flex items-center justify-between gap-3 rounded-xl border border-border bg-muted p-3.5">
							<div class="flex min-w-0 items-center gap-3">
								<div class="flex h-14 w-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-background text-muted-foreground">
									{#if r.thumbnail_url}
										<img src={r.thumbnail_url} alt={r.title} class="h-full w-full object-cover" />
									{:else}
										<Video class="h-5 w-5" />
									{/if}
								</div>
								<div class="min-w-0">
									<div class="flex flex-wrap items-center gap-2">
										<p class="truncate text-sm font-bold text-foreground">{r.title}</p>
										{#if r.is_story}
											<Badge class="bg-amber-100 text-amber-800 text-[10px] font-bold">24h Story</Badge>
										{/if}
										{#if r.status && r.status !== 'published'}
											<Badge class="bg-muted text-foreground text-[10px] font-bold">
												{r.status}
											</Badge>
										{/if}
									</div>
									<div class="mt-1.5 flex items-center gap-3 text-xs text-muted-foreground">
										<span class="inline-flex items-center gap-1">
											<Eye class="h-3.5 w-3.5" /> {formatNumber(r.view_count)}
										</span>
										<span class="inline-flex items-center gap-1">
											<Heart class="h-3.5 w-3.5 text-rose-500" /> {formatNumber(r.like_count)}
										</span>
										<span class="inline-flex items-center gap-1">
											<ShoppingBag class="h-3.5 w-3.5 text-emerald-600" /> {formatNumber(r.cart_add_count)}
										</span>
									</div>
								</div>
							</div>
							<div class="flex shrink-0 items-center gap-1">
								<a
									href="/merchant/reels/{r.id}/edit"
									class="rounded-lg p-2 text-muted-foreground transition-colors hover:bg-background hover:text-foreground"
									title="Edit reel"
								>
									<Edit3 class="h-4 w-4" />
								</a>
								<button
									type="button"
									onclick={() => deleteReel(r.id)}
									class="cursor-pointer rounded-lg p-2 text-rose-500 transition-colors hover:bg-rose-50"
									title="Delete reel"
								>
									<Trash2 class="h-4 w-4" />
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-5">
			<div class="space-y-3 rounded-2xl border border-border bg-background p-5 shadow-xs lg:col-span-2">
				<h2 class="text-sm font-extrabold text-foreground">Create Live Shopping Stream</h2>
				<Input bind:value={lTitle} placeholder="Live Show Title" />
				<Input bind:value={lStreamUrl} placeholder="Stream / Video URL (https://...)" />
				<Input bind:value={lDesc} placeholder="Show description" />
				<label class="flex items-center gap-2 text-xs font-semibold text-foreground">
					<input type="checkbox" bind:checked={lGoLiveNow} />
					Go live immediately
				</label>
				<Button
					class="w-full cursor-pointer bg-rose-600 text-white hover:bg-rose-500"
					disabled={creatingLive}
					onclick={createLiveStream}
				>
					<Radio class="mr-1.5 h-4 w-4" />
					{creatingLive ? 'Creating...' : 'Launch Live Stream'}
				</Button>
			</div>

			<div class="space-y-3 rounded-2xl border border-border bg-background p-5 shadow-xs lg:col-span-3">
				<h2 class="text-sm font-extrabold text-foreground">My Live Streams ({streams.length})</h2>
				<SearchToolbar
					bind:value={searchQuery}
					placeholder="Search live streams by title, description, or status..."
					compact
					resultCount={filteredStreams.length}
					totalCount={streams.length}
				/>
				{#if filteredStreams.length === 0}
					<div class="space-y-2 py-8 text-center">
						<p class="text-xs text-muted-foreground">
							{searchQuery.trim().length > 0
								? 'No live streams match your search.'
								: 'No live streams created yet.'}
						</p>
						{#if searchQuery.trim().length > 0}
							<Button
								variant="outline"
								size="sm"
								onclick={() => (searchQuery = '')}
								class="cursor-pointer rounded-xl text-xs"
							>
								Clear search
							</Button>
						{/if}
					</div>
				{:else}
					{#each filteredStreams as st (st.id)}
						<div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-muted p-3.5">
							<div>
								<div class="flex items-center gap-2">
									<Badge class={st.status === 'live' ? 'bg-rose-600 text-white' : 'bg-muted text-foreground'}>
										{st.status.toUpperCase()}
									</Badge>
									<p class="text-sm font-bold text-foreground">{st.title}</p>
								</div>
								<p class="mt-1 text-xs text-muted-foreground">
									Viewers: {formatNumber(st.viewer_count)} (Peak {formatNumber(st.peak_viewers)}) - Likes: {formatNumber(st.like_count)}
								</p>
							</div>
							<div class="flex gap-2">
								{#if st.status === 'scheduled'}
									<Button
										size="sm"
										class="cursor-pointer bg-rose-600 text-white"
										onclick={() => setStreamStatus(st.id, 'live')}
									>
										<Play class="mr-1 h-3.5 w-3.5" /> Go Live
									</Button>
								{:else if st.status === 'live'}
									<Button
										size="sm"
										variant="outline"
										class="cursor-pointer"
										onclick={() => setStreamStatus(st.id, 'ended')}
									>
										End Stream
									</Button>
								{/if}
							</div>
						</div>
					{/each}
				{/if}
			</div>
		</div>
	{/if}
</div>
