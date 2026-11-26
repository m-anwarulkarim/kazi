<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Users, ShoppingBag, Heart, Share2, Sparkles, ArrowLeft, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let slug = $derived(page.params.slug || '');
	let loading = $state(true);
	let creator = $state<any>(null);
	let products = $state<any[]>([]);
	let notFound = $state(false);

	onMount(async () => {
		await loadStorefront();
	});

	async function loadStorefront() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<{ creator: any; products: any[] }>(`/creators/${slug}`);
			if (res.success && res.data?.creator) {
				creator = res.data.creator;
				products = res.data.products || [];
				void api.post(`/creators/${slug}/track`, { event_type: 'click' });
			} else {
				notFound = true;
			}
		} catch {
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function toggleFollow() {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'ফলো করতে লগইন করুন' : 'Sign in to follow');
			return;
		}
		const res = await api.post<{ following: boolean; follower_count: number }>(`/creators/${slug}/follow`, {});
		if (res.success && res.data && creator) {
			creator.following_by_me = res.data.following;
			creator.follower_count = res.data.follower_count;
		}
	}

	function addToCart(prod: any) {
		cart.addItem(
			prod.merchant_id,
			prod.merchant_name || 'KAZI Store',
			{
				id: prod.product_id,
				name: isBn && prod.name_bn ? prod.name_bn : prod.name,
				price: Math.round((prod.price || 0) / 100)
			},
			1
		);
		void api.post(`/creators/${slug}/track`, {
			product_id: prod.product_id,
			event_type: 'add_to_cart'
		});
		toast.success(isBn ? `${prod.name_bn || prod.name} কার্টে যোগ হয়েছে` : `Added ${prod.name} to cart`);
	}

	async function copyLink() {
		await navigator.clipboard?.writeText(window.location.href);
		toast.success(isBn ? 'স্টোরফ্রন্ট লিংক কপি হয়েছে' : 'Storefront link copied!');
	}
</script>

<svelte:head>
	<title>{creator ? `${creator.name} | KAZI Creator` : 'Creator Storefront | KAZI'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 py-6 text-slate-900">
	<div class="mx-auto max-w-5xl px-4 sm:px-6">
		<a href="/creator" class="mb-4 inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-900">
			<ArrowLeft class="h-3.5 w-3.5" /> {isBn ? 'সকল ক্রিয়েটর' : 'All Creators'}
		</a>

		{#if loading}
			<div class="h-64 animate-pulse rounded-3xl bg-slate-200"></div>
		{:else if notFound || !creator}
			<div class="rounded-3xl border border-slate-200 bg-white p-12 text-center">
				<h1 class="text-xl font-extrabold text-slate-800">{isBn ? 'ক্রিয়েটর স্টোরফ্রন্ট পাওয়া যায়নি' : 'Creator Storefront Not Found'}</h1>
				<a href="/creator" class="mt-4 inline-block rounded-xl bg-indigo-600 px-4 py-2 text-xs font-bold text-white">
					{isBn ? 'ক্রিয়েটর ডিরেক্টরিতে ফিরুন' : 'Browse Creators'}
				</a>
			</div>
		{:else}
			<!-- Profile Header -->
			<div class="overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-sm">
				<div class="h-32 bg-gradient-to-r from-indigo-600 via-violet-600 to-emerald-500 sm:h-40"></div>
				<div class="px-6 pb-6">
					<div class="-mt-12 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
						<div class="flex items-end gap-4">
							{#if creator.avatar_url}
								<img src={creator.avatar_url} alt={creator.name} class="h-24 w-24 rounded-2xl border-4 border-white object-cover shadow-md" />
							{:else}
								<div class="grid h-24 w-24 place-items-center rounded-2xl border-4 border-white bg-slate-900 text-2xl font-black text-white shadow-md">
									{(creator.name || 'CR').slice(0, 2).toUpperCase()}
								</div>
							{/if}
							<div>
								<div class="flex items-center gap-2">
									<h1 class="text-xl font-black text-slate-900 sm:text-2xl">{creator.name}</h1>
									<Badge class="bg-indigo-50 text-indigo-700"><CheckCircle2 class="mr-1 h-3 w-3" /> Verified</Badge>
								</div>
								<p class="text-xs font-semibold text-slate-500">@{creator.slug} {creator.specialty ? `• ${creator.specialty}` : ''}</p>
							</div>
						</div>

						<div class="flex items-center gap-2">
							<Button
								variant={creator.following_by_me ? 'outline' : 'default'}
								class={creator.following_by_me ? '' : 'bg-indigo-600 text-white hover:bg-indigo-500'}
								onclick={toggleFollow}
							>
								<Heart class="mr-1.5 h-4 w-4 {creator.following_by_me ? 'fill-rose-500 text-rose-500' : ''}" />
								{creator.following_by_me ? (isBn ? 'ফলোয়িং' : 'Following') : (isBn ? 'ফলো করুন' : 'Follow')}
								({formatNumber(creator.follower_count || 0)})
							</Button>
							<Button variant="outline" size="icon" onclick={copyLink} aria-label="Share">
								<Share2 class="h-4 w-4" />
							</Button>
						</div>
					</div>
					{#if creator.bio}
						<p class="mt-4 max-w-2xl text-sm text-slate-600">{creator.bio}</p>
					{/if}
				</div>
			</div>

			<!-- Curated Picks -->
			<div class="mt-8">
				<h2 class="mb-4 flex items-center gap-2 text-lg font-extrabold text-slate-900">
					<Sparkles class="h-5 w-5 text-amber-500" />
					{isBn ? 'ক্রিয়েটরের পছন্দের কালেকশন' : "Creator's Curated Picks"}
				</h2>
				{#if products.length === 0}
					<div class="rounded-2xl border border-slate-200 bg-white p-8 text-center text-sm text-slate-500">
						{isBn ? 'এই স্টোরফ্রন্টে এখনো কোনো পণ্য যুক্ত করা হয়নি।' : 'No curated products added yet.'}
					</div>
				{:else}
					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
						{#each products as prod (prod.product_id)}
							<div class="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-4 shadow-xs transition hover:shadow-md">
								<div>
									{#if prod.image_url}
										<img src={prod.image_url} alt={prod.name} class="mb-3 h-40 w-full rounded-xl object-cover" />
									{:else}
										<div class="mb-3 grid h-36 w-full place-items-center rounded-xl bg-slate-100 text-slate-400">
											<ShoppingBag class="h-8 w-8" />
										</div>
									{/if}
									<p class="text-[11px] font-semibold text-indigo-600">{prod.merchant_name}</p>
									<h3 class="mt-0.5 text-sm font-extrabold text-slate-900">{isBn && prod.name_bn ? prod.name_bn : prod.name}</h3>
									{#if prod.note}
										<p class="mt-1 rounded-lg bg-amber-50 px-2.5 py-1.5 text-xs text-amber-900">“{prod.note}”</p>
									{/if}
								</div>
								<div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
									<span class="text-base font-black text-emerald-700">{formatPrice(Math.round((prod.price || 0) / 100))}</span>
									<Button size="sm" class="bg-emerald-600 text-xs font-bold text-white hover:bg-emerald-500" onclick={() => addToCart(prod)}>
										<ShoppingBag class="mr-1 h-3.5 w-3.5" /> {isBn ? 'কার্টে নিন' : 'Add to Cart'}
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</div>
</div>
