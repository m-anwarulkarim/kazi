<script lang="ts">
  import type { Component } from "svelte";
  import { Check, ChevronDown, Search, X } from "lucide-svelte";

  export interface FilterOption {
    value: string;
    label: string;
    sublabel?: string;
    badge?: string;
    count?: number;
    imageUrl?: string | null;
    dotColor?: "emerald" | "rose" | "slate" | "amber" | "indigo";
  }

  let {
    value = $bindable("ALL"),
    options = [],
    allLabel = "All",
    allCount,
    showAllOption = true,
    placeholder = "Search...",
    searchable = true,
    icon: TriggerIcon,
    widthClass = "w-full md:w-56",
    menuWidthClass = "w-72",
    onchange,
  }: {
    value?: string;
    options: FilterOption[];
    allLabel?: string;
    allCount?: number;
    showAllOption?: boolean;
    placeholder?: string;
    searchable?: boolean;
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon?: Component<{ class?: string }> | any;
    widthClass?: string;
    menuWidthClass?: string;
    onchange?: (val: string) => void;
  } = $props();

  let open = $state(false);
  let query = $state("");
  let containerEl = $state<HTMLDivElement | null>(null);
  let triggerEl = $state<HTMLButtonElement | null>(null);
  let menuEl = $state<HTMLDivElement | null>(null);
  let searchEl = $state<HTMLInputElement | null>(null);
  let menuPos = $state({ top: 0, left: 0, minWidth: 240 });

  function updateMenuPosition() {
    if (!triggerEl || typeof window === "undefined") return;
    const rect = triggerEl.getBoundingClientRect();
    const desiredWidth = Math.max(rect.width, 260);
    const maxLeft = Math.max(12, window.innerWidth - desiredWidth - 16);
    const left = Math.min(Math.max(12, rect.left), maxLeft);
    menuPos = {
      top: rect.bottom + 6,
      left,
      minWidth: Math.round(rect.width),
    };
  }

  const selectedOption = $derived(
    value === "ALL" ? null : (options.find((o) => o.value === value) ?? null),
  );

  const filteredOptions = $derived.by(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter(
      (o) =>
        o.label.toLowerCase().includes(q) ||
        (o.sublabel && o.sublabel.toLowerCase().includes(q)) ||
        (o.badge && o.badge.toLowerCase().includes(q)),
    );
  });

  function selectValue(next: string) {
    value = next;
    open = false;
    query = "";
    onchange?.(next);
  }

  function clearSelection(e: MouseEvent) {
    e.stopPropagation();
    selectValue("ALL");
  }

  function toggleOpen() {
    open = !open;
    if (open) {
      query = "";
      updateMenuPosition();
      if (searchable) {
        queueMicrotask(() => searchEl?.focus());
      }
    }
  }

  function handleWindowClick(e: MouseEvent) {
    if (!open || !containerEl) return;
    const target = e.target as Node;
    if (!containerEl.contains(target) && (!menuEl || !menuEl.contains(target))) {
      open = false;
    }
  }

  function handleViewportChange() {
    if (open) updateMenuPosition();
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === "Escape" && open) {
      open = false;
    }
  }

  function dotClasses(color?: FilterOption["dotColor"]): string {
    switch (color) {
      case "emerald":
        return "bg-emerald-500 ring-2 ring-emerald-500/20";
      case "rose":
        return "bg-rose-500 ring-2 ring-rose-500/20";
      case "amber":
        return "bg-amber-500 ring-2 ring-amber-500/20";
      case "indigo":
        return "bg-[#5B4DFF] ring-2 ring-[#5B4DFF]/20";
      default:
        return "bg-slate-400 ring-2 ring-slate-400/20";
    }
  }
</script>

<svelte:window
  onclick={handleWindowClick}
  onkeydown={handleKeydown}
  onresize={handleViewportChange}
  onscroll={handleViewportChange}
/>

<div bind:this={containerEl} class="relative {widthClass}">
  <button
    bind:this={triggerEl}
    type="button"
    onclick={toggleOpen}
    aria-haspopup="listbox"
    aria-expanded={open}
    class="group flex h-10 w-full items-center justify-between gap-2 rounded-xl border px-3 text-left text-xs font-semibold transition-all cursor-pointer {open
      ? 'border-[#5B4DFF] bg-white dark:bg-slate-900 ring-2 ring-[#5B4DFF]/20 text-slate-900 dark:text-slate-100'
      : selectedOption
        ? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/[0.06] dark:bg-[#5B4DFF]/15 text-[#4338CA] dark:text-indigo-200 hover:border-[#5B4DFF]/70'
        : 'border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 text-slate-700 dark:text-slate-200 hover:bg-white dark:hover:bg-slate-800 hover:border-slate-300'}"
  >
    <span class="flex min-w-0 items-center gap-2">
      {#if selectedOption?.imageUrl}
        <img
          src={selectedOption.imageUrl}
          alt=""
          class="size-5 shrink-0 rounded-md object-cover border border-slate-200/80"
        />
      {:else if selectedOption?.dotColor}
        <span class="size-2 shrink-0 rounded-full {dotClasses(selectedOption.dotColor)}"></span>
      {:else if TriggerIcon}
        <TriggerIcon
          class="size-3.5 shrink-0 {selectedOption
            ? 'text-[#5B4DFF]'
            : 'text-slate-400 group-hover:text-slate-600'}"
        />
      {/if}

      <span class="truncate">
        {#if selectedOption}
          {selectedOption.label}
        {:else}
          {allLabel}
        {/if}
      </span>

      {#if selectedOption?.badge}
        <span
          class="shrink-0 rounded-md bg-white/90 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300 border border-slate-200/80 dark:border-slate-700"
        >
          {selectedOption.badge}
        </span>
      {:else if !selectedOption && allCount !== undefined}
        <span
          class="shrink-0 rounded-full bg-slate-200/75 dark:bg-slate-700 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300"
        >
          {allCount}
        </span>
      {/if}
    </span>

    <span class="flex shrink-0 items-center gap-1">
      {#if selectedOption && showAllOption}
        <span
          role="button"
          tabindex="0"
          aria-label="Clear filter"
          onclick={clearSelection}
          onkeydown={(e) => {
            if (e.key === "Enter" || e.key === " ") {
              e.preventDefault();
              selectValue("ALL");
            }
          }}
          class="rounded-md p-0.5 text-slate-400 hover:bg-[#5B4DFF]/15 hover:text-[#5B4DFF] transition-colors"
        >
          <X class="size-3.5" />
        </span>
      {/if}
      <ChevronDown
        class="size-3.5 text-slate-400 transition-transform duration-150 {open ? 'rotate-180 text-[#5B4DFF]' : ''}"
      />
    </span>
  </button>

  {#if open}
    <div
      bind:this={menuEl}
      role="listbox"
      style="top: {menuPos.top}px; left: {menuPos.left}px; min-width: {menuPos.minWidth}px;"
      class="fixed z-[120] {menuWidthClass} max-w-[calc(100vw-2rem)] overflow-hidden rounded-2xl border border-slate-200/90 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-2xl shadow-slate-900/15"
    >
      {#if searchable && options.length > 5}
        <div class="border-b border-slate-100 dark:border-slate-800 p-2">
          <div class="relative flex items-center">
            <Search class="pointer-events-none absolute left-2.5 size-3.5 text-slate-400" />
            <input
              bind:this={searchEl}
              bind:value={query}
              type="text"
              {placeholder}
              class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-8 pr-7 text-xs font-medium text-slate-800 dark:text-slate-100 placeholder:text-slate-400 focus:border-[#5B4DFF] focus:bg-white dark:focus:bg-slate-900 focus:outline-none"
            />
            {#if query}
              <button
                type="button"
                onclick={() => (query = "")}
                class="absolute right-2 text-slate-400 hover:text-slate-600 cursor-pointer"
                aria-label="Clear search"
              >
                <X class="size-3" />
              </button>
            {/if}
          </div>
        </div>
      {/if}

      <div class="max-h-72 overflow-y-auto p-1.5 space-y-0.5">
        <!-- Default "All" Option -->
        {#if showAllOption && !query.trim()}
          <button
            type="button"
            role="option"
            aria-selected={value === "ALL"}
            onclick={() => selectValue("ALL")}
            class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs font-semibold transition-colors cursor-pointer {value === 'ALL'
              ? 'bg-[#5B4DFF]/10 text-[#4338CA] dark:text-indigo-200'
              : 'text-slate-700 dark:text-slate-200 hover:bg-slate-100/80 dark:hover:bg-slate-800'}"
          >
            <span class="flex items-center gap-2 min-w-0">
              {#if TriggerIcon}
                <TriggerIcon class="size-3.5 shrink-0 text-slate-400" />
              {/if}
              <span class="truncate font-bold">{allLabel}</span>
            </span>
            <span class="flex items-center gap-1.5 shrink-0">
              {#if allCount !== undefined}
                <span class="rounded-full bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[10px] font-bold text-slate-500">
                  {allCount}
                </span>
              {/if}
              {#if value === "ALL"}
                <Check class="size-3.5 text-[#5B4DFF]" />
              {/if}
            </span>
          </button>

          <div class="my-1 border-t border-slate-100 dark:border-slate-800"></div>
        {/if}

        {#if filteredOptions.length === 0}
          <div class="px-3 py-6 text-center text-xs text-slate-400 font-medium">
            No matches found
          </div>
        {:else}
          {#each filteredOptions as opt (opt.value)}
            {@const isSelected = value === opt.value}
            <button
              type="button"
              role="option"
              aria-selected={isSelected}
              onclick={() => selectValue(opt.value)}
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs transition-colors cursor-pointer {isSelected
                ? 'bg-[#5B4DFF]/10 text-[#4338CA] dark:text-indigo-200 font-bold'
                : 'text-slate-700 dark:text-slate-200 hover:bg-slate-100/80 dark:hover:bg-slate-800 font-medium'}"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                {#if opt.imageUrl}
                  <img
                    src={opt.imageUrl}
                    alt=""
                    loading="lazy"
                    class="size-6 shrink-0 rounded-lg object-cover border border-slate-200/80 dark:border-slate-700 bg-slate-100"
                    onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = "none")}
                  />
                {:else if opt.dotColor}
                  <span class="size-2 shrink-0 rounded-full {dotClasses(opt.dotColor)}"></span>
                {/if}
                <span class="min-w-0">
                  <span class="block truncate leading-tight">{opt.label}</span>
                  {#if opt.sublabel}
                    <span class="block truncate text-[10px] font-medium text-slate-400 dark:text-slate-400 mt-0.5">
                      {opt.sublabel}
                    </span>
                  {/if}
                </span>
              </span>

              <span class="flex shrink-0 items-center gap-1.5">
                {#if opt.badge}
                  <span
                    class="rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-500 dark:text-slate-300"
                  >
                    {opt.badge}
                  </span>
                {/if}
                {#if opt.count !== undefined}
                  <span
                    class="rounded-full px-1.5 py-0.5 text-[10px] font-bold {opt.count > 0
                      ? 'bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300'
                      : 'bg-slate-100 dark:bg-slate-800 text-slate-400'}"
                  >
                    {opt.count}
                  </span>
                {/if}
                {#if isSelected}
                  <Check class="size-3.5 text-[#5B4DFF]" />
                {/if}
              </span>
            </button>
          {/each}
        {/if}
      </div>
    </div>
  {/if}
</div>
