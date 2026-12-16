<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";
  import { mediaUrl } from "$lib/utils/media-url";
  import { auth } from "$lib/stores/auth.svelte";
  import { managedMerchant } from "$lib/stores/managed-merchant.svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { Store, MapPin, Star, Clock, RefreshCw, Plus, BadgeCheck, Phone, Mail, Layers, Package, ShoppingBag, Pencil, ExternalLink, Trash2, Power, RotateCcw, Flame, ArrowUpRight } from "lucide-svelte";
  import { formatRating, getBusinessTypeMeta, getStatusMeta, getStoreZoneLabel } from "../_lib/helpers";

  let { loading, brokenLogos = $bindable(), togglingId, hasActiveFilters, paginatedStores, resetAllFilters, toggleStoreStatus, openDeleteModal }: { loading: any; brokenLogos: any; togglingId: any; hasActiveFilters: any; paginatedStores: any; resetAllFilters: any; toggleStoreStatus: any; openDeleteModal: any } = $props();

  function getStorefrontHref(st: { id: string; business_type?: string }): string {
    const bt = (st.business_type || "").toLowerCase();
    if (bt === "grocery_mart" || bt === "retail") {
      return `/turbo-mart/${st.id}`;
    }
    return `/restaurants/${st.id}`;
  }
</script>

<div class="overflow-x-auto">
  <Table.Root>
    <Table.Header
      class="bg-slate-50/90 dark:bg-slate-950/70 border-b border-slate-200/80 dark:border-slate-800"
    >
      <Table.Row class="hover:bg-transparent">
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[215px]"
        >
          Store & Address
        </Table.Head>
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[120px]"
        >
          Type & Zone
        </Table.Head>
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[125px]"
        >
          Catalog & Orders
        </Table.Head>
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[95px]"
        >
          Comm. & Prep
        </Table.Head>
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[125px]"
        >
          Rating &amp; SLA
        </Table.Head>
        <Table.Head
          class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 text-right min-w-[175px]"
        >
          Status & Actions
        </Table.Head>
      </Table.Row>
    </Table.Header>

    <Table.Body class="divide-y divide-slate-100 dark:divide-slate-800/80">
      {#if loading}
        <Table.Row>
          <Table.Cell
            colspan={6}
            class="text-center py-16 text-slate-400 dark:text-slate-500 text-xs"
          >
            <RefreshCw
              class="w-6 h-6 animate-spin mx-auto mb-2.5 text-[#5B4DFF]"
            />
            <span class="font-medium">Loading stores...</span>
          </Table.Cell>
        </Table.Row>
      {:else if paginatedStores.length > 0}
        {#each paginatedStores as st (st.id)}
          {@const typeMeta = getBusinessTypeMeta(st.business_type)}
          {@const statusMeta = getStatusMeta(st.status)}
          <Table.Row
            class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors"
          >
            <!-- 1. Store & Address -->
            <Table.Cell class="py-3.5 align-top">
              <div class="flex items-start gap-3">
                <!-- Logo / Avatar -->
                {#if st.logo_url && !brokenLogos[st.id]}
                  <img
                    src={mediaUrl(st.logo_url)}
                    alt={st.business_name}
                    onerror={() => {
                      brokenLogos = { ...brokenLogos, [st.id]: true };
                    }}
                    class="w-10 h-10 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0 bg-slate-100 dark:bg-slate-800"
                  />
                {:else}
                  <div
                    class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 border border-slate-200/70 dark:border-slate-700/70 {typeMeta.avatarClass}"
                  >
                    <Store class="w-4 h-4" />
                  </div>
                {/if}

                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <a
                      href="/admin/stores/{st.id}"
                      class="font-bold text-sm text-slate-900 dark:text-white hover:text-[#5B4DFF] dark:hover:text-violet-300 hover:underline leading-tight truncate max-w-[200px] transition-colors"
                      title={st.business_name}
                    >
                      {st.business_name}
                    </a>

                    {#if st.is_verified}
                      <span
                        title="Verified Store"
                        class="inline-flex items-center text-sky-500 dark:text-sky-400"
                      >
                        <BadgeCheck class="w-4 h-4" />
                      </span>
                    {/if}

                    {#if st.is_featured}
                      <span
                        title="Homepage Featured"
                        class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30"
                      >
                        <Star
                          class="w-2.5 h-2.5 fill-amber-500 text-amber-500"
                        />
                        <span>Featured</span>
                      </span>
                    {/if}

                    {#if st.is_busy}
                      <span
                        title="Store is currently in busy mode"
                        class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-100 text-amber-800 border border-amber-300/80 dark:bg-amber-500/20 dark:text-amber-200 dark:border-amber-500/40"
                      >
                        <Flame class="w-2.5 h-2.5" />
                        <span>Busy</span>
                      </span>
                    {/if}
                  </div>

                  <div
                    class="flex items-start gap-1 text-[11px] text-slate-500 dark:text-slate-400"
                  >
                    <MapPin class="w-3 h-3 mt-0.5 shrink-0 text-slate-400" />
                    <span class="line-clamp-1">
                      {st.full_address || "No address provided"}
                    </span>
                  </div>

                  {#if st.phone || st.email}
                    <div
                      class="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-[11px]"
                    >
                      {#if st.phone}
                        <a
                          href="tel:{st.phone}"
                          class="inline-flex items-center gap-1 text-[#5B4DFF] dark:text-violet-400 hover:underline font-semibold"
                        >
                          <Phone class="w-3 h-3" />
                          <span>{st.phone}</span>
                        </a>
                      {/if}
                      {#if st.email}
                        <span
                          class="inline-flex items-center gap-1 text-slate-400 dark:text-slate-500 truncate max-w-[160px]"
                          title={st.email}
                        >
                          <Mail class="w-3 h-3 shrink-0" />
                          <span class="truncate">{st.email}</span>
                        </span>
                      {/if}
                    </div>
                  {/if}
                </div>
              </div>
            </Table.Cell>

            <!-- 2. Business Type & Real Zone -->
            <Table.Cell class="py-3.5 align-top">
              <div class="space-y-1.5">
                <Badge
                  variant="outline"
                  class="text-[10px] font-bold px-2 py-0.5 rounded-lg border {typeMeta.badgeClass}"
                >
                  {typeMeta.label}
                </Badge>
                <div
                  class="flex items-center gap-1 text-xs font-medium text-slate-700 dark:text-slate-300"
                >
                  <MapPin
                    class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400 shrink-0"
                  />
                  <span class="truncate max-w-[130px]">
                    {getStoreZoneLabel(st)}
                  </span>
                </div>
              </div>
            </Table.Cell>

            <!-- 3. Catalog & Orders -->
            <Table.Cell class="py-3.5 align-top">
              <div class="flex flex-wrap items-center gap-1">
                <a
                  href="/admin/catalog/categories"
                  title="{formatNumber(st.category_count ?? 0)} Categories — Manage categories"
                  aria-label="{st.category_count ?? 0} categories"
                  class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-violet-50/80 dark:bg-violet-500/10 text-[#5B4DFF] dark:text-violet-300 border border-violet-200/70 dark:border-violet-500/25 hover:bg-violet-100 dark:hover:bg-violet-500/20 transition-colors"
                >
                  <Layers class="w-3 h-3 shrink-0" />
                  <span>{formatNumber(st.category_count ?? 0)}</span>
                </a>

                <a
                  href="/admin/catalog/products"
                  title="{formatNumber(st.product_count ?? 0)} Products — View products"
                  aria-label="{st.product_count ?? 0} products"
                  class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 border border-slate-200/80 dark:border-slate-700 hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors"
                >
                  <Package class="w-3 h-3 shrink-0" />
                  <span>{formatNumber(st.product_count ?? 0)}</span>
                </a>

                <span
                  title="{formatNumber(st.order_count ?? 0)} Total Orders"
                  aria-label="{st.order_count ?? 0} orders"
                  class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold bg-emerald-50/80 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-500/25"
                >
                  <ShoppingBag class="w-3 h-3 shrink-0" />
                  <span>{formatNumber(st.order_count ?? 0)}</span>
                </span>
              </div>
            </Table.Cell>

            <!-- 4. Commission & Prep Time -->
            <Table.Cell class="py-3.5 align-top">
              <div class="space-y-1">
                <div
                  class="text-sm font-black text-[#5B4DFF] dark:text-violet-400"
                >
                  {formatNumber(st.commission_rate ?? 0)}%
                </div>
                <div
                  class="inline-flex items-center gap-1 text-[11px] font-medium text-slate-500 dark:text-slate-400"
                >
                  <Clock class="w-3 h-3" />
                  <span>{formatNumber(st.prep_time_avg ?? 0)} min</span>
                </div>
              </div>
            </Table.Cell>

            <!-- 5. Rating & 30d SLA -->
            <Table.Cell class="py-3.5 align-top">
              <div
                class="inline-flex items-center gap-1 text-xs font-bold text-amber-600 dark:text-amber-400"
              >
                <Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
                <span>{formatRating(st.rating_avg)}</span>
                <span class="text-[11px] font-normal text-slate-400 dark:text-slate-500">
                  ({formatNumber(st.rating_count ?? 0)})
                </span>
              </div>
              <div class="mt-1.5 flex flex-wrap items-center gap-1">
                <span
                  title="30-day order acceptance rate"
                  class="inline-flex items-center px-1.5 py-0.5 rounded-md text-[10px] font-bold border {(st.acceptance_rate ?? 100) >= 90
                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
                    : (st.acceptance_rate ?? 100) >= 75
                      ? 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
                      : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'}"
                >
                  Acc {(st.acceptance_rate ?? 100).toFixed(0)}%
                </span>
                <span
                  title="30-day cancellation rate"
                  class="inline-flex items-center px-1.5 py-0.5 rounded-md text-[10px] font-bold border {(st.cancellation_rate ?? 0) <= 5
                    ? 'bg-slate-50 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
                    : (st.cancellation_rate ?? 0) <= 15
                      ? 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
                      : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'}"
                >
                  Canc {(st.cancellation_rate ?? 0).toFixed(0)}%
                </span>
              </div>
            </Table.Cell>

            <!-- 6. Status & Actions -->
            <Table.Cell class="py-3.5 align-top text-right">
              <div class="flex flex-col items-end gap-1.5">
                <Badge
                  variant="outline"
                  class="text-[10px] font-bold px-2 py-0.5 rounded-full inline-flex items-center gap-1.5 border {statusMeta.badgeClass}"
                >
                  <span class="w-1.5 h-1.5 rounded-full {statusMeta.dotClass}"
                  ></span>
                  <span>{statusMeta.label}</span>
                </Badge>

                <div class="inline-flex flex-nowrap items-center justify-end gap-1">
                  {#if auth.canManageMerchantPanel}
                    <!-- 1-Click Open Merchant Panel -->
                    <button
                      type="button"
                      onclick={() =>
                        void managedMerchant.openInMerchantPanel({
                          id: st.id,
                          name: st.business_name,
                          businessType: st.business_type,
                          logoUrl: st.logo_url || undefined,
                        })}
                      title="Open Merchant Panel for {st.business_name}"
                      aria-label={`Open Merchant Panel for ${st.business_name}`}
                      class="inline-flex items-center justify-center h-7 px-2 rounded-lg text-[11px] font-bold cursor-pointer border border-emerald-200 dark:border-emerald-500/35 bg-emerald-50/90 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-500/25 transition-colors whitespace-nowrap"
                    >
                      <Store class="w-3 h-3 mr-1 shrink-0" />
                      <span>Panel</span>
                      <ArrowUpRight class="w-3 h-3 ml-0.5 shrink-0" />
                    </button>
                  {/if}

                  <!-- Edit Link -->
                  <a
                    href="/admin/stores/{st.id}"
                    title="View & edit {st.business_name}"
                    aria-label={`View and edit ${st.business_name}`}
                    class="inline-flex items-center justify-center h-7 px-2 rounded-lg text-[11px] font-bold cursor-pointer border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-violet-50 dark:hover:bg-violet-500/15 hover:text-[#5B4DFF] dark:hover:text-violet-300 transition-colors whitespace-nowrap"
                  >
                    <Pencil class="w-3 h-3 mr-1 shrink-0" />
                    <span>Edit</span>
                  </a>

                  <!-- Quick Toggle Status (Icon + Tooltip) -->
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={togglingId === st.id}
                    onclick={() => toggleStoreStatus(st)}
                    title={st.status === "active" ? "Suspend store" : "Activate store"}
                    aria-label={st.status === "active"
                      ? `Suspend ${st.business_name}`
                      : `Activate ${st.business_name}`}
                    class="w-7 h-7 p-0 rounded-lg cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 shrink-0 {st.status ===
                    'active'
                      ? 'text-rose-600 dark:text-rose-400'
                      : 'text-emerald-600 dark:text-emerald-400'}"
                  >
                    {#if togglingId === st.id}
                      <RefreshCw class="w-3.5 h-3.5 animate-spin" />
                    {:else}
                      <Power class="w-3.5 h-3.5" />
                    {/if}
                  </Button>

                  <!-- Open Storefront External Link (Smart Vertical Route) -->
                  <a
                    href={getStorefrontHref(st)}
                    target="_blank"
                    rel="noopener noreferrer"
                    title="Open public storefront"
                    aria-label={`Open ${st.business_name} storefront`}
                    class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-[#5B4DFF] dark:hover:text-violet-300 transition-colors shrink-0"
                  >
                    <ExternalLink class="w-3.5 h-3.5" />
                  </a>

                  <!-- Delete Button -->
                  <button
                    type="button"
                    onclick={() => openDeleteModal(st)}
                    title="Delete / close store"
                    aria-label={`Delete ${st.business_name}`}
                    class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-rose-200/80 dark:border-rose-500/30 bg-rose-50/60 dark:bg-rose-500/10 text-rose-600 dark:text-rose-400 hover:bg-rose-100 dark:hover:bg-rose-500/20 transition-colors cursor-pointer shrink-0"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </Table.Cell>
          </Table.Row>
        {/each}
      {:else}
        <Table.Row>
          <Table.Cell colspan={6} class="text-center py-16">
            <div
              class="flex flex-col items-center justify-center max-w-xs mx-auto space-y-2.5"
            >
              <div
                class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center"
              >
                <Store class="w-6 h-6" />
              </div>
              <p class="text-sm font-bold text-slate-700 dark:text-slate-200">
                No stores found
              </p>
              <p class="text-xs text-slate-500 dark:text-slate-400">
                {#if hasActiveFilters}
                  No stores match the current filters. Try adjusting your filters.
                {:else}
                  Get started on your marketplace by adding a new store.
                {/if}
              </p>
              {#if hasActiveFilters}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={resetAllFilters}
                  class="rounded-xl text-xs font-bold mt-1 cursor-pointer"
                >
                  <RotateCcw class="w-3.5 h-3.5 mr-1.5" />
                  Reset Filters
                </Button>
              {:else}
                <a href="/admin/stores/new">
                  <Button
                    size="sm"
                    class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold mt-1 cursor-pointer"
                  >
                    <Plus class="w-3.5 h-3.5 mr-1" />
                    Add New Store
                  </Button>
                </a>
              {/if}
            </div>
          </Table.Cell>
        </Table.Row>
      {/if}
    </Table.Body>
  </Table.Root>
</div>
