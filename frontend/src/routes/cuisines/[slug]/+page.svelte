<script lang="ts">
  import PageSearchBar from "$lib/components/shared/PageSearchBar.svelte";
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import SeoHead from "$lib/components/shared/SeoHead.svelte";
  import { ArrowLeft, UtensilsCrossed, Star, Clock, Sparkles } from "lucide-svelte";

  const slug = $derived(page.params.slug);
  const isBn = $derived(i18n.isBangla);

  let loading = $state(true);
  let cuisine = $state<any>(null);
  let restaurants = $state<any[]>([]);
  let dishes = $state<any[]>([]);
  let categories = $state<any[]>([]);

  onMount(async () => {
    try {
      const res = await api.get<{
        cuisine: any;
        restaurants: any[];
        dishes: any[];
        categories: any[];
      }>(`/restaurants/cuisines/${slug}`);
      if (res.data) {
        cuisine = res.data.cuisine;
        restaurants = res.data.restaurants || [];
        dishes = res.data.dishes || [];
        categories = res.data.categories || [];
      }
    } catch {
      /* ignore */
    } finally {
      loading = false;
    }
  });
</script>

<SeoHead
  seoEntity="cuisine"
  seoSlug={slug}
  title={cuisine?.meta_title || ""}
  fallbackTitle={cuisine ? `${cuisine.name} | KAZI` : "Cuisine | KAZI"}
  description={cuisine?.meta_description || cuisine?.description || ""}
  fallbackDescription={cuisine ? `Order authentic ${cuisine.name} dishes from top nearby restaurants on KAZI.` : "Explore cuisines and dishes near you on KAZI."}
  keywords={cuisine?.meta_keywords}
  fallbackKeywords={cuisine ? [cuisine.name, "food delivery", "restaurants", "KAZI"] : ["cuisines", "KAZI"]}
  image={cuisine?.cover_url || cuisine?.icon_url || dishes[0]?.image_url || ""}
/>

<PageSearchBar />

<div class="max-w-7xl mx-auto px-4 sm:px-6 py-6 space-y-6">
  <a href="/food" class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-emerald-600">
    <ArrowLeft class="w-4 h-4" />
    <span>{t('ui_back_to_food')}</span>
  </a>

  {#if loading}
    <div class="py-20 text-center text-xs text-slate-400">{t('ui_loading_cuisine')}</div>
  {:else if !cuisine}
    <div class="py-20 text-center space-y-2">
      <p class="text-sm font-bold text-slate-700 dark:text-slate-300">{t('ui_cuisine_not_found')}</p>
      <a href="/food" class="text-xs font-bold text-emerald-600 hover:underline">{t('ui_go_back_3')}</a>
    </div>
  {:else}
    <!-- Hero Banner -->
    <div
      class="relative rounded-3xl overflow-hidden border border-slate-200 dark:border-white/10 p-6 sm:p-10 text-white"
      style="background: linear-gradient(135deg, {cuisine.color_hex || '#10b981'}, #04110D);"
    >
      {#if cuisine.cover_url}
        <img src={cuisine.cover_url} alt={cuisine.name} class="absolute inset-0 w-full h-full object-cover opacity-25" />
      {/if}
      <div class="relative z-10 space-y-2 max-w-2xl">
        <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/15 backdrop-blur text-xs font-bold">
          <UtensilsCrossed class="w-3.5 h-3.5" />
          <span>{cuisine.merchant_count || restaurants.length} {t('ui_restaurants')}</span>
        </div>
        <h1 class="text-2xl sm:text-4xl font-black tracking-tight">
          {isBn && cuisine.name_bn ? cuisine.name_bn : cuisine.name}
        </h1>
        {#if cuisine.description || cuisine.description_bn}
          <p class="text-xs sm:text-sm text-white/85">
            {isBn && cuisine.description_bn ? cuisine.description_bn : cuisine.description}
          </p>
        {/if}
      </div>
    </div>

    <!-- Categories -->
    {#if categories.length > 0}
      <section class="space-y-2">
        <h2 class="text-sm font-black text-slate-900 dark:text-white">{t('popular_categories')}</h2>
        <div class="flex flex-wrap gap-2">
          {#each categories as cat}
            <a
              href="/food?cuisines={cuisine.slug}&categories={cat.id}"
              class="px-3 py-1.5 rounded-full bg-white dark:bg-white/[0.06] border border-slate-200 dark:border-white/10 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-emerald-500"
            >
              {isBn && cat.name_bn ? cat.name_bn : cat.name} ({cat.dish_count})
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <!-- Restaurants -->
    {#if restaurants.length > 0}
      <section class="space-y-3">
        <h2 class="text-base font-black text-slate-900 dark:text-white">{t('ui_top_restaurants')}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {#each restaurants as r (r.id)}
            <a
              href="/restaurants/{r.slug || r.id}"
              class="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/[0.04] overflow-hidden hover:border-emerald-500/50 transition-all"
            >
              <div class="h-36 bg-slate-100 dark:bg-slate-800">
                {#if r.cover_image_url || r.logo_url}
                  <img src={r.cover_image_url || r.logo_url} alt={r.business_name} class="w-full h-full object-cover" />
                {/if}
              </div>
              <div class="p-4 space-y-1">
                <h3 class="font-bold text-sm text-slate-900 dark:text-white">{r.business_name}</h3>
                <div class="flex items-center gap-3 text-xs text-slate-500 dark:text-slate-400">
                  <span class="inline-flex items-center gap-1 font-bold text-amber-500">
                    <Star class="w-3.5 h-3.5 fill-amber-500" /> {Number(r.rating_avg || 0).toFixed(1)}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <Clock class="w-3.5 h-3.5" /> {r.prep_time_avg || 25} min
                  </span>
                </div>
              </div>
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <!-- Dishes -->
    {#if dishes.length > 0}
      <section class="space-y-3">
        <h2 class="text-base font-black text-slate-900 dark:text-white">{t('ui_trending_dishes')}</h2>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
          {#each dishes as d (d.id)}
            <a
              href="/restaurants/{d.merchant_slug || d.merchant_id}"
              class="rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/[0.04] overflow-hidden hover:border-emerald-500/50 transition-all"
            >
              <div class="h-28 bg-slate-100 dark:bg-slate-800 flex items-center justify-center">
                {#if d.image_url}
                  <img src={d.image_url} alt={d.name} class="w-full h-full object-cover" />
                {:else}
                  <Sparkles class="w-5 h-5 text-slate-400" />
                {/if}
              </div>
              <div class="p-3 space-y-0.5">
                <p class="text-xs font-bold text-slate-900 dark:text-white line-clamp-1">{isBn && d.name_bn ? d.name_bn : d.name}</p>
                <p class="text-[11px] text-slate-500 line-clamp-1">{d.merchant_name}</p>
                <p class="text-xs font-black text-emerald-600 dark:text-emerald-400 pt-1">{i18n.formatPrice(d.price / 100)}</p>
              </div>
            </a>
          {/each}
        </div>
      </section>
    {/if}
  {/if}
</div>
