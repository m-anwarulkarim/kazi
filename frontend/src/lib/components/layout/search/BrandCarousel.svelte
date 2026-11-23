<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Sparkles, Store } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { PopularMerchant } from "./types";

  interface Props {
    merchants: PopularMerchant[];
    loading: boolean;
    handleBrandClick: (m: PopularMerchant) => void;
  }

  let { merchants, loading, handleBrandClick }: Props = $props();

  // "Popular" only when real orders exist; otherwise these are simply the stores near the customer.
  const hasOrders = $derived(merchants.some((m) => m.order_count > 0));
</script>

{#if loading || merchants.length > 0}
  <div class="p-4 bg-slate-50/50 dark:bg-slate-800/40">
    <div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider mb-2.5 flex items-center gap-1.5">
      <Sparkles class="w-3.5 h-3.5 text-[#00EB79]" />
      <span>
        {#if hasOrders}
          {t('popular_near_you')}
        {:else}
          {t('restaurants_near_you')}
        {/if}
      </span>
    </div>
    <div class="flex items-center gap-3 overflow-x-auto pb-1 scrollbar-none">
      {#if loading}
        {#each Array(6) as _}
          <div class="flex flex-col items-center gap-1.5 shrink-0">
            <div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
            <div class="w-12 h-2.5 rounded bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
          </div>
        {/each}
      {:else}
        {#each merchants as m (m.id)}
          <button
            type="button"
            onclick={() => handleBrandClick(m)}
            class="flex flex-col items-center gap-1.5 shrink-0 group focus:outline-none cursor-pointer"
          >
            <div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full p-0.5 border-2 border-violet-100 dark:border-slate-700 group-hover:border-[#00EB79] transition-all overflow-hidden bg-white dark:bg-slate-800 shadow-2xs flex items-center justify-center">
              {#if m.logo_url || m.cover_image_url}
                <img
                  src={m.logo_url || m.cover_image_url}
                  alt={m.business_name}
                  class="w-full h-full object-cover rounded-full group-hover:scale-105 transition-transform"
                />
              {:else}
                <Store class="w-6 h-6 text-slate-400" />
              {/if}
            </div>
            <span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors truncate max-w-[68px] text-center">
              {m.business_name}
            </span>
          </button>
        {/each}
      {/if}
    </div>
  </div>
{/if}
