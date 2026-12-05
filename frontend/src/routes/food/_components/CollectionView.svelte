<script lang="ts">
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import ProductImage from "$lib/components/food/product-image.svelte";
  import { Store, MapPin, Star, Globe, PackageCheck, Loader2, SearchX } from "lucide-svelte";

  /**
   * Collection = the whole catalogue in one place: every product from nearby stores AND every
   * globally shippable product. The customer collects from wherever suits them best.
   */
  interface CollectionItem {
    id: string;
    name: string;
    name_bn?: string;
    description?: string;
    price: number;
    global_price?: number | null;
    currency: string;
    global_currency?: string | null;
    image_urls?: string[];
    merchant_id: string;
    merchant_name: string;
    merchant_slug: string;
    merchant_logo?: string | null;
    rating_avg: number;
    rating_count: number;
    distance_km?: number | null;
    is_global: boolean;
    is_local: boolean;
    shipping_category?: string | null;
  }

  interface Props {
    lat: number;
    lng: number;
    searchQuery: string;
    areaName: string;
  }

  let { lat, lng, searchQuery, areaName }: Props = $props();

  const PAGE = 24;
  const isBn = $derived(i18n.isBangla);

  let items = $state<CollectionItem[]>([]);
  let total = $state(0);
  let loading = $state(true);
  let loadingMore = $state(false);
  let failed = $state(false);
  let source = $state<"all" | "local" | "global">("all");
  let sort = $state<"nearest" | "rating" | "price_asc" | "price_desc">("nearest");

  const SORTS = $derived([
    { v: "nearest" as const, l: isBn ? "কাছের আগে" : "Nearest first" },
    { v: "rating" as const, l: isBn ? "সেরা রেটিং" : "Top rated" },
    { v: "price_asc" as const, l: isBn ? "দাম: কম → বেশি" : "Price: low → high" },
    { v: "price_desc" as const, l: isBn ? "দাম: বেশি → কম" : "Price: high → low" }
  ]);

  let seq = 0;

  async function fetchPage(offset: number, replace: boolean) {
    const mine = ++seq;
    if (replace) loading = true;
    else loadingMore = true;
    failed = false;
    try {
      const params = new URLSearchParams({
        lat: String(lat),
        lng: String(lng),
        source,
        sort,
        limit: String(PAGE),
        offset: String(offset)
      });
      if (searchQuery.trim()) params.set("q", searchQuery.trim());
      const res = await api.get<{ items: CollectionItem[]; total: number }>(`/restaurants/collection/products?${params}`);
      if (mine !== seq) return; // a newer request superseded this one
      if (res.success && res.data) {
        items = replace ? res.data.items : [...items, ...res.data.items];
        total = res.data.total;
      } else {
        failed = true;
      }
    } catch {
      if (mine === seq) failed = true;
    } finally {
      if (mine === seq) {
        loading = false;
        loadingMore = false;
      }
    }
  }

  // Reload from the top whenever a filter, the search text or the location changes (search debounced).
  $effect(() => {
    void source;
    void sort;
    void lat;
    void lng;
    const q = searchQuery;
    const timer = setTimeout(() => void fetchPage(0, true), q ? 350 : 0);
    return () => clearTimeout(timer);
  });

  function price(minor: number, currency?: string | null): string {
    const cur = currency || "BDT";
    try {
      return new Intl.NumberFormat(isBn ? "bn-BD" : "en-US", {
        style: "currency",
        currency: cur,
        minimumFractionDigits: 0,
        maximumFractionDigits: 2
      }).format(minor / 100);
    } catch {
      return `${(minor / 100).toFixed(2)} ${cur}`;
    }
  }

  function km(d: number): string {
    return d < 1 ? `${Math.round(d * 1000)} m` : `${d.toFixed(1)} km`;
  }
</script>

<section class="space-y-4" aria-label={isBn ? "কালেকশন" : "Collection"}>
  <div class="flex flex-wrap items-end justify-between gap-3">
    <div>
      <h2 class="flex items-center gap-2 text-xl font-black tracking-tight">
        <PackageCheck class="h-5 w-5 text-amber-500" />
        {isBn ? "কালেকশন — সব প্রোডাক্ট এক জায়গায়" : "Collection — every product in one place"}
      </h2>
      <p class="text-sm text-muted-foreground">
        {isBn
          ? `${areaName || "আপনার এলাকা"}-র সব স্টোর ও গ্লোবাল শিপিংয়ের সব প্রোডাক্ট। যেখান থেকে সুবিধা, সেখান থেকে নিন।`
          : `All products from stores around ${areaName || "you"} plus everything that ships worldwide. Collect from wherever suits you.`}
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Tabs.Root value={source} onValueChange={(v) => (source = v as typeof source)}>
        <Tabs.List>
          <Tabs.Trigger value="all">{isBn ? "সব" : "All"}</Tabs.Trigger>
          <Tabs.Trigger value="local">{isBn ? "লোকাল" : "Local"}</Tabs.Trigger>
          <Tabs.Trigger value="global">{isBn ? "গ্লোবাল" : "Global"}</Tabs.Trigger>
        </Tabs.List>
      </Tabs.Root>
      <Select.Root type="single" value={sort} onValueChange={(v) => (sort = v as typeof sort)}>
        <Select.Trigger class="h-9 w-44 text-xs">{SORTS.find((s) => s.v === sort)?.l}</Select.Trigger>
        <Select.Content>
          {#each SORTS as s (s.v)}
            <Select.Item value={s.v} label={s.l}>{s.l}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
    </div>
  </div>

  {#if loading}
    <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      {#each Array(8) as _, i (i)}
        <div class="animate-pulse overflow-hidden rounded-2xl border">
          <div class="aspect-[4/3] bg-muted"></div>
          <div class="space-y-2 p-3"><div class="h-3 w-3/4 rounded bg-muted"></div><div class="h-3 w-1/2 rounded bg-muted"></div></div>
        </div>
      {/each}
    </div>
  {:else if failed}
    <div class="rounded-2xl border border-dashed py-14 text-center text-sm text-muted-foreground">
      {isBn ? "প্রোডাক্ট লোড করা যায়নি।" : "Could not load products."}
      <Button variant="link" onclick={() => fetchPage(0, true)}>{isBn ? "আবার চেষ্টা করুন" : "Try again"}</Button>
    </div>
  {:else if items.length === 0}
    <div class="rounded-2xl border border-dashed py-16 text-center">
      <SearchX class="mx-auto mb-2 h-9 w-9 text-muted-foreground/50" />
      <p class="text-sm font-semibold">{isBn ? "কোনো প্রোডাক্ট পাওয়া যায়নি" : "No products found"}</p>
      <p class="text-xs text-muted-foreground">{isBn ? "সার্চ বা ফিল্টার বদলান।" : "Try a different search or filter."}</p>
    </div>
  {:else}
    <p class="text-xs text-muted-foreground">{total} {isBn ? "টি প্রোডাক্ট" : "products"}</p>
    <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      {#each items as p (p.id)}
        {@const showGlobalPrice = source === "global" && p.global_price != null && p.global_price > 0}
        <a href={`/restaurants/${p.merchant_slug || p.merchant_id}?product=${p.id}`} class="group block">
          <Card class="h-full overflow-hidden transition-shadow group-hover:shadow-md">
            <div class="relative">
              <ProductImage src={p.image_urls?.[0]} alt={p.name} ratio="4 / 3" class="transition-transform duration-500 group-hover:scale-[1.02]" />
              <div class="absolute left-2 top-2 flex flex-wrap gap-1">
                {#if p.is_local}
                  <Badge class="gap-1 bg-black/70 text-white"><MapPin class="h-3 w-3" />{p.distance_km != null ? km(p.distance_km) : isBn ? "লোকাল" : "Local"}</Badge>
                {:else if p.distance_km != null}
                  <Badge class="gap-1 bg-black/70 text-white"><Store class="h-3 w-3" />{km(p.distance_km)}</Badge>
                {/if}
                {#if p.is_global}
                  <Badge class="gap-1 bg-violet-600 text-white"><Globe class="h-3 w-3" />{isBn ? "গ্লোবাল" : "Global"}</Badge>
                {/if}
              </div>
            </div>
            <CardContent class="space-y-1.5 p-3">
              <h3 class="line-clamp-1 text-sm font-bold">{isBn && p.name_bn ? p.name_bn : p.name}</h3>
              <p class="line-clamp-1 text-xs text-muted-foreground">{p.merchant_name}</p>
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-black">{showGlobalPrice ? price(p.global_price as number, p.global_currency) : price(p.price, p.currency)}</span>
                {#if p.rating_avg}
                  <span class="inline-flex items-center gap-1 text-xs text-muted-foreground"><Star class="h-3 w-3 fill-amber-400 text-amber-400" />{p.rating_avg.toFixed(1)}</span>
                {/if}
              </div>
            </CardContent>
          </Card>
        </a>
      {/each}
    </div>
    {#if items.length < total}
      <div class="flex justify-center pt-2">
        <Button variant="outline" onclick={() => fetchPage(items.length, false)} disabled={loadingMore} class="gap-2">
          {#if loadingMore}<Loader2 class="h-4 w-4 animate-spin" />{/if}
          {isBn ? "আরও দেখুন" : "Load more"} ({total - items.length})
        </Button>
      </div>
    {/if}
  {/if}
</section>
