<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Sparkles, Users, TrendingUp, MousePointerClick, ShoppingBag, DollarSign, Plus, Trash2, ExternalLink } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let creators = $state<any[]>([]);
	let myDash = $state<any>(null);
	let catalog = $state<any[]>([]);

	// Onboarding / Profile form
	let name = $state('');
	let slug = $state('');
	let bio = $state('');
	let specialty = $state('');
	let avatarUrl = $state('');
	let savingProfile = $state(false);

	// Curate product form
	let selectedProductId = $state('');
	let curateNote = $state('');
	let addingProduct = $state(false);

	onMount(async () => {
		await Promise.all([loadCreators(), auth.isLoggedIn ? loadMyDashboard() : Promise.resolve(), loadCatalog()]);
		loading = false;
	});

	async function loadCreators() {
		try {
			const res = await api.get<{ creators: any[] }>('/creators');
			if (res.success && res.data?.creators) creators = res.data.creators;
		} catch {
			// ignore
		}
	}

	async function loadMyDashboard() {
		try {
			const res = await api.get<any>('/creators/me/dashboard');
			if (res.success && res.data) {
				myDash = res.data;
				if (res.data.onboarded && res.data.creator) {
					name = res.data.creator.name || '';
					slug = res.data.creator.slug || '';
					bio = res.data.creator.bio || '';
					specialty = res.data.creator.specialty || '';
					avatarUrl = res.data.creator.avatar_url || '';
				}
			}
		} catch {
			// ignore
		}
	}

	async function loadCatalog() {
		try {
			const res = await api.get<{ products: any[] }>('/subscriptions/catalog');
			if (res.success && res.data?.products) {
				catalog = res.data.products;
				if (catalog.length > 0 && !selectedProductId) selectedProductId = catalog[0].id;
			}
		} catch {
			// ignore
		}
	}

	async function saveStorefront() {
		if (!auth.isLoggedIn) {
			toast.info(t('ui_please_sign_in_first'));
			return;
		}
		if (!name.trim()) {
			toast.error(t('ui_name_is_required'));
			return;
		}
		savingProfile = true;
		try {
			const res = await api.post<any>('/creators/me/onboard', {
				name: name.trim(),
				slug: slug.trim(),
				bio: bio.trim(),
				specialty: specialty.trim(),
				avatar_url: avatarUrl.trim()
			});
			if (res.success) {
				toast.success(t('ui_creator_storefront_saved'));
				await Promise.all([loadMyDashboard(), loadCreators()]);
			} else {
				toast.error(res.message || 'Failed');
			}
		} catch {
			toast.error(t('ui_failed_to_save_storefront'));
		} finally {
			savingProfile = false;
		}
	}

	async function curateProduct() {
		if (!selectedProductId) return;
		addingProduct = true;
		try {
			const res = await api.post('/creators/me/products', {
				product_id: selectedProductId,
				note: curateNote.trim()
			});
			if (res.success) {
				toast.success(t('ui_product_added_to_storefront'));
				curateNote = '';
				await loadMyDashboard();
			}
		} catch {
			toast.error(t('ui_failed_to_add_product'));
		} finally {
			addingProduct = false;
		}
	}

	async function removeCurated(productId: string) {
		await api.delete(`/creators/me/products/${productId}`);
		toast.success(t('ui_removed'));
		await loadMyDashboard();
	}
</script>

<svelte:head>
	<title>{t('ui_creator_storefronts_affiliates_kazi')}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 py-8 text-slate-900">
	<div class="mx-auto max-w-6xl space-y-8 px-4 sm:px-6">
		<!-- Hero Banner -->
		<div class="overflow-hidden rounded-3xl bg-gradient-to-br from-slate-900 via-indigo-950 to-emerald-950 p-6 text-white shadow-xl sm:p-8">
			<div class="flex flex-col justify-between gap-6 md:flex-row md:items-center">
				<div class="max-w-xl">
					<Badge class="border-amber-400/30 bg-amber-500/20 text-amber-300">
						<Sparkles class="mr-1 h-3.5 w-3.5" />
						{t('ui_kazi_creator_affiliate_program')}
					</Badge>
					<h1 class="mt-3 text-2xl font-black tracking-tight sm:text-3xl">
						{t('ui_curate_your_storefront_earn_commission_on_')}
					</h1>
					<p class="mt-2 text-sm text-slate-300">
						{t('ui_curate_your_favorite_restaurants_groceries')}
					</p>
				</div>
				<div class="flex gap-3">
					<a href="/reels" class="rounded-xl bg-white/10 px-4 py-2.5 text-xs font-bold text-white backdrop-blur hover:bg-white/20">
						{t('ui_watch_reels')}
					</a>
					<a href="/live" class="rounded-xl bg-rose-500 px-4 py-2.5 text-xs font-bold text-white hover:bg-rose-400">
						{t('ui_live_shopping')}
					</a>
				</div>
			</div>
		</div>

		<!-- My Creator Studio -->
		{#if auth.isLoggedIn}
			<section class="rounded-3xl border border-slate-200 bg-white p-6 shadow-xs">
				<div class="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 pb-4">
					<div>
						<h2 class="text-lg font-extrabold text-slate-900">
							{t('ui_my_creator_studio')}
						</h2>
						<p class="text-xs text-slate-500">
							{t('ui_manage_your_storefront_profile_curated_pro')}
						</p>
					</div>
					{#if myDash?.onboarded && myDash?.creator?.slug}
						<a href={`/creator/${myDash.creator.slug}`} class="inline-flex items-center gap-1.5 rounded-xl bg-indigo-50 px-3.5 py-2 text-xs font-bold text-indigo-700 hover:bg-indigo-100">
							<ExternalLink class="h-3.5 w-3.5" />
							{t('ui_view_public_storefront')}
						</a>
					{/if}
				</div>

				{#if myDash?.onboarded}
					<!-- Stats Row -->
					<div class="my-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
						<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4">
							<p class="flex items-center gap-1.5 text-xs font-semibold text-slate-500"><MousePointerClick class="h-3.5 w-3.5 text-blue-500" /> {t('ui_link_clicks')}</p>
							<p class="mt-1 text-2xl font-black text-slate-900">{formatNumber(myDash.stats?.clicks || 0)}</p>
						</div>
						<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4">
							<p class="flex items-center gap-1.5 text-xs font-semibold text-slate-500"><ShoppingBag class="h-3.5 w-3.5 text-amber-500" /> {t('ui_cart_adds')}</p>
							<p class="mt-1 text-2xl font-black text-slate-900">{formatNumber(myDash.stats?.cart_adds || 0)}</p>
						</div>
						<div class="rounded-2xl border border-slate-100 bg-slate-50 p-4">
							<p class="flex items-center gap-1.5 text-xs font-semibold text-slate-500"><TrendingUp class="h-3.5 w-3.5 text-emerald-500" /> {t('ui_purchases')}</p>
							<p class="mt-1 text-2xl font-black text-slate-900">{formatNumber(myDash.stats?.purchases || 0)}</p>
						</div>
						<div class="rounded-2xl border border-emerald-200 bg-emerald-50 p-4">
							<p class="flex items-center gap-1.5 text-xs font-semibold text-emerald-700"><DollarSign class="h-3.5 w-3.5" /> {t('ui_total_earned')}</p>
							<p class="mt-1 text-2xl font-black text-emerald-800">{formatPrice(Math.round((myDash.creator?.total_earned || 0) / 100))}</p>
						</div>
					</div>
				{/if}

				<div class="mt-4 grid grid-cols-1 gap-6 lg:grid-cols-2">
					<!-- Profile Form -->
					<div class="space-y-3 rounded-2xl border border-slate-100 bg-slate-50/60 p-4">
						<h3 class="text-sm font-bold text-slate-800">{t('ui_storefront_profile')}</h3>
						<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
							<div>
								<label class="mb-1 block text-xs font-semibold text-slate-600" for="cr-name">{t('ui_display_name')}</label>
								<Input id="cr-name" bind:value={name} placeholder="e.g. Foodie Rafi" />
							</div>
							<div>
								<label class="mb-1 block text-xs font-semibold text-slate-600" for="cr-slug">{t('ui_custom_slug')}</label>
								<Input id="cr-slug" bind:value={slug} placeholder="foodie-rafi" />
							</div>
						</div>
						<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
							<div>
								<label class="mb-1 block text-xs font-semibold text-slate-600" for="cr-spec">{t('ui_specialty')}</label>
								<Input id="cr-spec" bind:value={specialty} placeholder="Biryani & Street Food" />
							</div>
							<div>
								<label class="mb-1 block text-xs font-semibold text-slate-600" for="cr-avatar">{t('ui_avatar_url')}</label>
								<Input id="cr-avatar" bind:value={avatarUrl} placeholder="https://..." />
							</div>
						</div>
						<div>
							<label class="mb-1 block text-xs font-semibold text-slate-600" for="cr-bio">{t('ui_bio')}</label>
							<Input id="cr-bio" bind:value={bio} placeholder={t('ui_tell_shoppers_about_your_picks')} />
						</div>
						<Button class="bg-indigo-600 text-white hover:bg-indigo-500" disabled={savingProfile} onclick={saveStorefront}>
							{savingProfile ? (t('ui_saving')) : (t('ui_save_storefront'))}
						</Button>
					</div>

					<!-- Curate Products -->
					<div class="space-y-3 rounded-2xl border border-slate-100 bg-slate-50/60 p-4">
						<h3 class="text-sm font-bold text-slate-800">{t('ui_curate_products')}</h3>
						{#if myDash?.onboarded}
							<div class="flex flex-col gap-2 sm:flex-row">
								<select bind:value={selectedProductId} class="h-9 flex-1 rounded-lg border border-slate-200 bg-white px-3 text-xs">
									{#each catalog as p (p.id)}
										<option value={p.id}>{p.name} ({formatPrice(Math.round((p.price || 0) / 100))})</option>
									{/each}
								</select>
								<Input bind:value={curateNote} placeholder={t('ui_why_you_love_it')} class="h-9 sm:w-44" />
								<Button size="sm" class="h-9 bg-emerald-600 text-white hover:bg-emerald-500" disabled={addingProduct} onclick={curateProduct}>
									<Plus class="mr-1 h-3.5 w-3.5" /> {t('ui_add_2')}
								</Button>
							</div>
							<div class="max-h-44 space-y-2 overflow-y-auto pt-1">
								{#each myDash.curated || [] as item (item.product_id)}
									<div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-white px-3 py-2 text-xs">
										<div class="min-w-0">
											<p class="truncate font-bold text-slate-800">{item.name}</p>
											<p class="text-slate-500">{formatPrice(Math.round((item.price || 0) / 100))} {item.note ? `• ${item.note}` : ''}</p>
										</div>
										<button type="button" onclick={() => removeCurated(item.product_id)} class="rounded-lg p-1.5 text-rose-500 hover:bg-rose-50">
											<Trash2 class="h-3.5 w-3.5" />
										</button>
									</div>
								{/each}
							</div>
						{:else}
							<p class="text-xs text-slate-500">{t('ui_save_your_storefront_profile_on_the_left_f')}</p>
						{/if}
					</div>
				</div>
			</section>
		{/if}

		<!-- Featured Creators Directory -->
		<section>
			<h2 class="mb-4 text-lg font-extrabold text-slate-900">
				{t('ui_featured_creator_storefronts')}
			</h2>
			{#if loading}
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each [1, 2, 3] as _}
						<div class="h-40 animate-pulse rounded-2xl bg-slate-200"></div>
					{/each}
				</div>
			{:else if creators.length === 0}
				<div class="rounded-2xl border border-slate-200 bg-white p-8 text-center text-sm text-slate-500">
					{t('ui_no_active_creator_storefronts_yet')}
				</div>
			{:else}
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each creators as cr (cr.id)}
						<a href={`/creator/${cr.slug}`} class="group rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition hover:-translate-y-0.5 hover:border-indigo-300 hover:shadow-md">
							<div class="flex items-center gap-3.5">
								{#if cr.avatar_url}
									<img src={cr.avatar_url} alt={cr.name} class="h-12 w-12 rounded-full object-cover ring-2 ring-indigo-100" />
								{:else}
									<div class="grid h-12 w-12 place-items-center rounded-full bg-gradient-to-br from-indigo-500 to-emerald-500 text-sm font-black text-white">
										{(cr.name || 'CR').slice(0, 2).toUpperCase()}
									</div>
								{/if}
								<div class="min-w-0 flex-1">
									<h3 class="truncate font-extrabold text-slate-900 group-hover:text-indigo-600">{cr.name}</h3>
									<p class="truncate text-xs text-slate-500">@{cr.slug} {cr.specialty ? `• ${cr.specialty}` : ''}</p>
								</div>
							</div>
							{#if cr.bio}
								<p class="mt-3 line-clamp-2 text-xs text-slate-600">{cr.bio}</p>
							{/if}
							<div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3 text-xs font-semibold text-slate-500">
								<span class="inline-flex items-center gap-1"><Users class="h-3.5 w-3.5 text-indigo-500" /> {formatNumber(cr.follower_count || 0)} {t('ui_followers')}</span>
								<span class="text-emerald-600">{formatNumber(cr.curated_count || 0)} {t('ui_picks')}</span>
							</div>
						</a>
					{/each}
				</div>
			{/if}
		</section>
	</div>
</div>
