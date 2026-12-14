<script lang="ts">
  import ProductImage from "$lib/components/food/product-image.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import { goto } from "$app/navigation";
  import { Globe, Package, Clock, Star, Snowflake, Wheat, Thermometer, ShieldAlert } from "lucide-svelte";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { mediaUrl } from "$lib/utils/media-url";
  import type { GlobalProductItem } from "../_lib/types";

  interface Props {
    products: GlobalProductItem[];
    loading: boolean;
    searchQuery: string;
    selectedCategory: string;
    onCategoryChange: (cat: string) => void;
  }

  let { products, loading, searchQuery, selectedCategory, onCategoryChange }: Props = $props();

  let isBn = $derived(i18n.locale === "bn");

  const categories = [
    { id: 'all', icon: Globe },
    { id: 'frozen', icon: Snowflake },
    { id: 'dry', icon: Wheat },
    { id: 'ambient', icon: Thermometer },
    { id: 'fragile', icon: ShieldAlert },
  ];

  function getCategoryLabel(id: string): string {
    const key = id === 'all' ? 'filter_all' : `filter_${id}`;
    return t(key);
  }

  function getCategoryBadge(cat: string | undefined): { label: string; color: string; icon: any } {
    switch (cat) {
      case 'frozen': return { label: t('shipping_category_frozen'), color: 'bg-sky-100 text-sky-700 dark:bg-sky-900/40 dark:text-sky-300', icon: Snowflake };
      case 'dry': return { label: t('shipping_category_dry'), color: 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300', icon: Wheat };
      case 'ambient': return { label: t('shipping_category_ambient'), color: 'bg-green-100 text-green-700 dark:bg-green-900/40 dark:text-green-300', icon: Thermometer };
      case 'fragile': return { label: t('shipping_category_fragile'), color: 'bg-rose-100 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300', icon: ShieldAlert };
      default: return { label: t('shipping_category_ambient'), color: 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400', icon: Package };
    }
  }

  /** a price in the product's own currency, shown in the viewer's currency with live rates */
  function formatPrice(cents: number, currency?: string): string {
    return i18n.formatMinorPrice(cents, currency || 'BDT');
  }

  function handleProductClick(product: GlobalProductItem) {
    if (product.merchant_slug) {
      goto(`/restaurants/${product.merchant_slug}?product=${product.id}`);
    } else {
      goto(`/restaurants/${product.merchant_id}?product=${product.id}`);
    }
  }
</script>

<!-- Global Food Marketplace Header -->
<div class="text-center space-y-2 mb-6">
  <div class="inline-flex items-center gap-2 px-4 py-1.5 bg-gradient-to-r from-violet-100 to-indigo-100 dark:from-violet-900/30 dark:to-indigo-900/30 rounded-full">
    <Globe class="w-4 h-4 text-violet-600 dark:text-violet-400" />
    <span class="text-sm font-semibold text-violet-700 dark:text-violet-300">{t('global_food_marketplace')}</span>
  </div>
  <p class="text-sm text-gray-500 dark:text-gray-400 max-w-md mx-auto">{t('global_food_subtitle')}</p>
</div>

<!-- Category Filter Pills -->
<div class="flex items-center justify-center gap-2 mb-6 flex-wrap">
  {#each categories as cat}
    {@const isActive = selectedCategory === cat.id}
    <button
      type="button"
      onclick={() => onCategoryChange(cat.id)}
      class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-full text-xs font-medium transition-all duration-200
        {isActive
          ? 'bg-gradient-to-r from-violet-500 to-indigo-500 text-white shadow-md shadow-violet-500/25'
          : 'bg-white dark:bg-[#0D1F17] text-gray-600 dark:text-gray-400 border border-gray-200 dark:border-emerald-900/40 hover:border-violet-300 dark:hover:border-violet-700 hover:text-violet-600 dark:hover:text-violet-400'}"
    >
      <svelte:component this={cat.icon} class="w-3.5 h-3.5" />
      {getCategoryLabel(cat.id)}
    </button>
  {/each}
</div>

<!-- Loading Skeletons -->
{#if loading}
  <div class="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3 sm:gap-5">
    {#each Array(8) as _}
      <div class="bg-white dark:bg-[#0D1F17] rounded-2xl overflow-hidden border border-gray-100 dark:border-emerald-900/30 animate-pulse">
        <div class="h-44 bg-gray-200 dark:bg-emerald-900/40"></div>
        <div class="p-4 space-y-3">
          <div class="h-4 bg-gray-200 dark:bg-emerald-900/40 rounded w-3/4"></div>
          <div class="h-3 bg-gray-200 dark:bg-emerald-900/40 rounded w-1/2"></div>
          <div class="flex gap-2">
            <div class="h-5 bg-gray-200 dark:bg-emerald-900/40 rounded-full w-16"></div>
            <div class="h-5 bg-gray-200 dark:bg-emerald-900/40 rounded-full w-20"></div>
          </div>
          <div class="h-8 bg-gray-200 dark:bg-emerald-900/40 rounded-lg"></div>
        </div>
      </div>
    {/each}
  </div>

<!-- Empty State -->
{:else if products.length === 0}
  <div class="flex flex-col items-center justify-center py-16 px-6 text-center">
    <div class="w-20 h-20 rounded-full bg-gradient-to-br from-violet-100 to-indigo-100 dark:from-violet-900/30 dark:to-indigo-900/30 flex items-center justify-center mb-4">
      <Globe class="w-10 h-10 text-violet-500 dark:text-violet-400" />
    </div>
    <h3 class="text-lg font-semibold text-gray-800 dark:text-gray-200 mb-2">{t('no_global_products')}</h3>
    <p class="text-sm text-gray-500 dark:text-gray-400 max-w-sm">{t('no_global_products_desc')}</p>
  </div>

<!-- Products Grid -->
{:else}
  <div class="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3 sm:gap-5">
    {#each products as product (product.id)}
      {@const catBadge = getCategoryBadge(product.shipping_category)}
      {@const hasGlobalPrice = (product.global_price ?? 0) > 0}
      {@const displayPrice = hasGlobalPrice ? (product.global_price as number) : product.price}
      {@const displayCurrency = hasGlobalPrice ? (product.global_currency || product.currency || 'BDT') : (product.currency || 'BDT')}
      <button
        type="button"
        onclick={() => handleProductClick(product)}
        class="group bg-white dark:bg-[#0D1F17] rounded-2xl overflow-hidden border border-gray-100 dark:border-emerald-900/30 hover:border-violet-200 dark:hover:border-violet-800/50 shadow-sm hover:shadow-xl hover:shadow-violet-500/10 transition-all duration-300 text-left w-full"
      >
        <!-- Product Image -->
        <div class="relative h-44 overflow-hidden bg-gray-100 dark:bg-emerald-950/50">
          <ProductImage fill src={mediaUrl(product.image_urls?.[0])} alt={product.name} class="group-hover:scale-105 transition-transform duration-500" />
          <!-- Shipping Badge -->
          <div class="absolute top-3 left-3 flex items-center gap-1 px-2.5 py-1 rounded-full bg-white/90 dark:bg-black/70 backdrop-blur-sm text-xs font-medium text-violet-700 dark:text-violet-300 shadow-sm">
            <Globe class="w-3 h-3" />
            {t('ships_worldwide')}
          </div>
          <!-- Category Badge -->
          <div class="absolute top-3 right-3">
            <span class="flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold {catBadge.color}">
              <svelte:component this={catBadge.icon} class="w-3 h-3" />
              {catBadge.label}
            </span>
          </div>
          <!-- Price Tag -->
          <div class="absolute bottom-3 right-3 bg-white/95 dark:bg-black/80 backdrop-blur-sm rounded-lg px-3 py-1.5 shadow-lg">
            <span class="text-base font-bold text-gray-900 dark:text-white">{formatPrice(displayPrice, displayCurrency)}</span>
          </div>
        </div>

        <!-- Product Details -->
        <div class="p-4 space-y-2.5">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white line-clamp-1 group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors">
            {product.name}
          </h3>
          {#if product.description}
            <p class="text-xs text-gray-500 dark:text-gray-400 line-clamp-2 leading-relaxed">
              {product.description}
            </p>
          {/if}

          <!-- Merchant Info -->
          <div class="flex items-center gap-2 pt-1">
            {#if product.merchant_logo}
              <img src={mediaUrl(product.merchant_logo)} alt="" class="w-5 h-5 rounded-full object-cover ring-1 ring-gray-200 dark:ring-emerald-800" />
            {:else}
              <div class="w-5 h-5 rounded-full bg-gradient-to-br from-violet-400 to-indigo-500 flex items-center justify-center">
                <span class="text-[9px] font-bold text-white">{product.merchant_name?.charAt(0) || 'M'}</span>
              </div>
            {/if}
            <span class="text-xs text-gray-500 dark:text-gray-400 truncate">
              {t('from_merchant')} <span class="font-medium text-gray-700 dark:text-gray-300">{product.merchant_name}</span>
            </span>
          </div>

          <!-- Meta Row: Delivery + Weight + Shelf Life -->
          <div class="flex items-center gap-3 pt-1 text-[11px] text-gray-400 dark:text-gray-500">
            {#if product.estimated_days}
              <span class="flex items-center gap-1">
                <Clock class="w-3 h-3" />
                {t('estimated_delivery_days').replace('{days}', String(product.estimated_days))}
              </span>
            {/if}
            {#if product.shipping_weight_gram}
              <span class="flex items-center gap-1">
                <Package class="w-3 h-3" />
                {t('global_product_weight').replace('{g}', String(product.shipping_weight_gram))}
              </span>
            {/if}
            {#if product.shelf_life_days}
              <span class="flex items-center gap-1">
                <Clock class="w-3 h-3" />
                {t('shelf_life_days_label').replace('{days}', String(product.shelf_life_days))}
              </span>
            {/if}
          </div>

          <!-- Rating -->
          {#if product.rating_avg && product.rating_avg > 0}
            <div class="flex items-center gap-1 pt-0.5">
              <Star class="w-3.5 h-3.5 text-amber-400 fill-amber-400" />
              <span class="text-xs font-medium text-gray-700 dark:text-gray-300">{Number(product.rating_avg || 0).toFixed(1)}</span>
              {#if product.rating_count}
                <span class="text-[11px] text-gray-400">({product.rating_count})</span>
              {/if}
            </div>
          {/if}
        </div>
      </button>
    {/each}
  </div>
{/if}
