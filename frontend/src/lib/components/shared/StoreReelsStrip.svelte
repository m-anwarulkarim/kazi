<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Play, Video, Eye, Megaphone } from 'lucide-svelte';

	interface StoreReelItem {
		id: string;
		title: string;
		thumbnail_url?: string;
		video_url?: string;
		view_count?: number;
		is_promoted?: boolean;
	}

	let {
		merchantId,
		storeName = 'Store',
		fromPath = '/'
	}: {
		merchantId: string;
		storeName?: string;
		fromPath?: string;
	} = $props();

	let reels = $state<StoreReelItem[]>([]);

	async function loadStoreReels(mid: string) {
		if (!mid) return;
		try {
			const res = await api.get<{ reels?: StoreReelItem[] }>(
				`/reels/feed?merchant_id=${encodeURIComponent(mid)}`
			);
			if (res.success && Array.isArray(res.data?.reels)) {
				reels = res.data.reels;
			}
		} catch {
			// non-blocking
		}
	}

	onMount(() => {
		void loadStoreReels(merchantId);
	});
</script>

{#if reels.length > 0}
	<section class="my-5 space-y-2.5" aria-label="{storeName} Reels">
		<div class="flex items-center justify-between gap-2">
			<h2 class="text-sm sm:text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
				<span class="grid h-6 w-6 place-items-center rounded-lg bg-gradient-to-br from-rose-500 to-amber-500 text-white">
					<Video class="h-3.5 w-3.5" />
				</span>
				<span>{storeName} Reels</span>
				<span class="text-xs font-bold text-slate-400">({reels.length})</span>
			</h2>
			<a
				href="/reels?merchant_id={encodeURIComponent(merchantId)}&from={encodeURIComponent(fromPath)}"
				class="text-xs font-bold text-[#5B4DFF] hover:underline"
			>
				Watch all →
			</a>
		</div>

		<div class="flex gap-3 overflow-x-auto pb-2 scrollbar-none">
			{#each reels as r (r.id)}
				<a
					href="/reels?merchant_id={encodeURIComponent(merchantId)}&id={encodeURIComponent(r.id)}&from={encodeURIComponent(fromPath)}"
					class="group relative w-32 sm:w-36 h-52 sm:h-56 shrink-0 overflow-hidden rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-900 shadow-xs transition hover:-translate-y-0.5 hover:shadow-md"
				>
					{#if r.thumbnail_url}
						<img
							src={mediaUrl(r.thumbnail_url)}
							alt={r.title}
							class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
						/>
					{:else}
						<div class="h-full w-full bg-gradient-to-br from-indigo-900 via-slate-900 to-rose-900"></div>
					{/if}
					<div class="absolute inset-0 bg-gradient-to-t from-black/85 via-black/15 to-black/25"></div>

					<div class="absolute top-2 left-2 flex items-center gap-1">
						{#if r.is_promoted}
							<span class="inline-flex items-center gap-0.5 rounded-full bg-amber-400 px-1.5 py-0.5 text-[9px] font-black text-slate-950">
								<Megaphone class="h-2.5 w-2.5" /> Ad
							</span>
						{/if}
					</div>

					<div class="absolute inset-0 grid place-items-center">
						<span class="grid h-10 w-10 place-items-center rounded-full bg-black/50 text-white backdrop-blur-sm border border-white/25 transition group-hover:scale-110 group-hover:bg-rose-500">
							<Play class="h-4 w-4 fill-current ml-0.5" />
						</span>
					</div>

					<div class="absolute bottom-0 inset-x-0 p-2.5 space-y-1">
						<p class="line-clamp-2 text-[11px] font-bold leading-snug text-white">{r.title}</p>
						<p class="flex items-center gap-1 text-[10px] text-white/75">
							<Eye class="h-2.5 w-2.5" /> {r.view_count ?? 0}
						</p>
					</div>
				</a>
			{/each}
		</div>
	</section>
{/if}
