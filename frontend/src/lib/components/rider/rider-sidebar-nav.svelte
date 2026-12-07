<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { ChevronDown, ChevronUp } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import {
    type RiderNavItem,
    type RiderSubNavItem,
    isRiderItemActive,
    isRiderSubItemActive,
  } from "./rider-nav";

  interface Props {
    openSubmenu: string | null;
    mainNavItems: RiderNavItem[];
    searchQuery?: string;
    collapsed?: boolean;
    onRequestExpand?: () => void;
    onNavigate?: () => void;
  }

  let {
    openSubmenu = $bindable<string | null>(null),
    mainNavItems,
    searchQuery = "",
    collapsed = false,
    onRequestExpand,
    onNavigate,
  }: Props = $props();

  const isBn = $derived(i18n.locale === "bn" || i18n.isBangla);
  const normalizedQuery = $derived(searchQuery.trim().toLowerCase());

  const filteredItems = $derived(
    !normalizedQuery
      ? mainNavItems
      : mainNavItems.filter((item) => {
          const matchMain = item.title.toLowerCase().includes(normalizedQuery);
          const matchSub = item.submenu?.some((sub) =>
            sub.title.toLowerCase().includes(normalizedQuery),
          );
          return matchMain || matchSub;
        }),
  );

  const allNavHrefs = $derived(mainNavItems.map((item) => item.href));

  function toggleSubmenu(item: RiderNavItem) {
    const key = item.href;
    const firstHref = item.submenu?.[0]?.href;
    const alreadyInGroup = isRiderItemActive(page.url.pathname, item, allNavHrefs);
    if (collapsed) {
      openSubmenu = key;
      onRequestExpand?.();
      if (firstHref && !alreadyInGroup) {
        goto(firstHref);
        onNavigate?.();
      }
      return;
    }
    if (openSubmenu === key) {
      openSubmenu = null;
      return;
    }
    openSubmenu = key;
    if (firstHref && !alreadyInGroup) {
      goto(firstHref);
      onNavigate?.();
    }
  }

  function handleNonSubmenuClick() {
    openSubmenu = null;
    onNavigate?.();
  }

  function handleSubItemClick(parentKey: string) {
    openSubmenu = parentKey;
    onNavigate?.();
  }
</script>

<nav
  class="flex-1 {collapsed
    ? 'px-2.5 py-3'
    : 'px-4 py-4'} space-y-1.5 overflow-y-auto custom-scrollbar"
>
  {#each filteredItems as item, i}
    {#if item.sectionLabel && !collapsed && i > 0}
      <div class="!mt-4 pt-3 border-t border-slate-100 px-1 pb-1">
        <span
          class="text-[9px] font-black uppercase tracking-widest text-slate-400"
          >{item.sectionLabel}</span
        >
      </div>
    {:else if item.sectionLabel && !collapsed && i === 0}
      <div class="px-1 pb-1">
        <span
          class="text-[9px] font-black uppercase tracking-widest text-slate-400"
          >{item.sectionLabel}</span
        >
      </div>
    {:else if item.sectionLabel && collapsed && i > 0}
      <div class="!mt-3 mx-auto w-8 border-t border-slate-200/60"></div>
    {/if}
    {#if item.submenu}
      {@const active = isRiderItemActive(page.url.pathname, item, allNavHrefs)}
      {@const isOpen =
        !collapsed && (openSubmenu === item.href || Boolean(normalizedQuery))}
      <div>
        <button
          type="button"
          onclick={() => toggleSubmenu(item)}
          title={item.title}
          class="{collapsed
            ? 'w-11 h-11 mx-auto justify-center px-0'
            : 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all cursor-pointer group {active
            ? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
            : 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
        >
          <div
            class="flex items-center {collapsed
              ? 'justify-center'
              : 'gap-3 min-w-0'}"
          >
            <item.icon
              class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
                ? 'text-white'
                : 'text-slate-500 group-hover:text-slate-800'}"
            />
            {#if !collapsed}
              <span class="truncate tracking-tight">{item.title}</span>
            {/if}
          </div>

          {#if !collapsed}
            <div class="flex items-center gap-1.5 shrink-0">
              {#if item.badge}
                <span
                  class="px-1.5 py-0.5 rounded-full text-[10px] font-bold shrink-0 {item.badgeType !==
                  'count'
                    ? 'tracking-wider uppercase rounded-md text-[9px]'
                    : ''} {active
                    ? 'bg-white/20 text-white'
                    : item.badgeType === 'count'
                      ? 'bg-rose-500 text-white min-w-[20px] h-[20px] inline-flex items-center justify-center'
                      : item.badgeType === 'bonus'
                        ? 'bg-violet-100 text-[#5B4DFF]'
                        : item.badgeType === 'risk'
                          ? 'bg-rose-100 text-rose-700'
                          : 'bg-slate-100 text-slate-600'}"
                >
                  {item.badge}
                </span>
              {/if}
              <div class="transition-transform duration-200">
                {#if isOpen}
                  <ChevronUp
                    class="w-4 h-4 {active
                      ? 'text-white/80'
                      : 'text-slate-400'} stroke-[2]"
                  />
                {:else}
                  <ChevronDown
                    class="w-4 h-4 {active
                      ? 'text-white/80'
                      : 'text-slate-400'} stroke-[2]"
                  />
                {/if}
              </div>
            </div>
          {/if}
        </button>

        {#if isOpen}
          <div
            class="mt-1 ml-4 pl-3 border-l-2 border-slate-200/80 space-y-1 py-1 animate-in fade-in slide-in-from-top-1 duration-150"
          >
            {#each item.submenu as sub}
              {@const subActive = isRiderSubItemActive(
                page.url.pathname,
                sub.href,
              )}
              <a
                href={sub.href}
                onclick={() => handleSubItemClick(item.href)}
                class="flex items-center justify-between px-3 py-2 rounded-xl text-[13px] font-semibold transition-all group {subActive
                  ? 'text-[#5B4DFF] font-bold bg-violet-50/90'
                  : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/60'}"
              >
                <div class="flex items-center gap-2.5 min-w-0">
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0 {subActive
                      ? 'bg-[#5B4DFF]'
                      : 'bg-slate-300 group-hover:bg-slate-400'}"
                  ></span>
                  <span class="truncate">{sub.title}</span>
                </div>

                {#if sub.isLive}
                  <span
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[10px] font-bold shrink-0"
                  >
                    <span
                      class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"
                    ></span>
                    {t('pm_live')}
                  </span>
                {:else if sub.badge}
                  <span
                    class="min-w-[20px] h-[20px] px-1.5 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {subActive
                      ? 'bg-violet-100 text-[#5B4DFF]'
                      : sub.badgeType === 'bonus'
                        ? 'bg-violet-100 text-[#5B4DFF]'
                        : sub.badgeType === 'risk'
                          ? 'bg-rose-100 text-rose-700'
                          : 'bg-slate-100 text-slate-600'}"
                  >
                    {sub.badge}
                  </span>
                {/if}
              </a>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      {@const active = isRiderSubItemActive(
        page.url.pathname,
        item.href,
        allNavHrefs,
      )}
      <a
        href={item.href}
        onclick={handleNonSubmenuClick}
        title={item.title}
        class="{collapsed
          ? 'w-11 h-11 mx-auto justify-center px-0'
          : 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all group {active
          ? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
          : 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
      >
        <div
          class="flex items-center {collapsed
            ? 'justify-center'
            : 'gap-3 min-w-0'}"
        >
          <item.icon
            class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
              ? 'text-white'
              : 'text-slate-500 group-hover:text-slate-800'}"
          />
          {#if !collapsed}
            <span class="truncate tracking-tight">{item.title}</span>
          {/if}
        </div>

        {#if !collapsed}
          {#if item.isLive}
            <span
              class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold shrink-0 {active
                ? 'bg-white/20 text-white'
                : 'bg-emerald-50 border border-emerald-200 text-emerald-700'}"
            >
              <span
                class="w-1.5 h-1.5 rounded-full {active
                  ? 'bg-white'
                  : 'bg-emerald-500'} animate-pulse"
              ></span>
              {t('pm_live')}
            </span>
          {:else if item.badge}
            <span
              class="min-w-[20px] h-[20px] px-1.5 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {active
                ? 'bg-white/20 text-white'
                : item.badgeType === 'ai'
                  ? 'bg-indigo-50 text-indigo-600 border border-indigo-100'
                  : 'bg-slate-100 text-slate-600'}"
            >
              {item.badge}
            </span>
          {/if}
        {/if}
      </a>
    {/if}
  {/each}

  {#if filteredItems.length === 0}
    <div class="px-3 py-8 text-center text-xs text-slate-400">
      {t('no_menu_items_found')}
    </div>
  {/if}
</nav>
