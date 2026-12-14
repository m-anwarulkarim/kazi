<script lang="ts">
  import { Check } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";

  export interface ThemeMenuItem {
    id: string;
    label: string;
    icon: any;
  }

  interface Props {
    items: ThemeMenuItem[];
    current: string;
    onSelect: (id: string) => void;
    /** Extra classes for the trigger button (each surface styles its own chrome). */
    triggerClass?: string;
    /** Which edge of the trigger the popover lines up with. */
    align?: "start" | "end";
    class?: string;
  }

  let { items, current, onSelect, triggerClass = "", align = "end", class: className = "" }: Props = $props();

  const uid = $props.id();
  const menuId = `theme-menu-${uid}`;

  let open = $state(false);
  let openedByHover = $state(false);
  let root = $state<HTMLElement>();
  let closeTimer: ReturnType<typeof setTimeout> | undefined;

  const active = $derived(items.find((i) => i.id === current) ?? items[0]);
  const Icon = $derived(active?.icon);

  function show() {
    clearTimeout(closeTimer);
    open = true;
  }
  function closeMenu() {
    clearTimeout(closeTimer);
    open = false;
    openedByHover = false;
  }
  /** Short grace period so a slight mouse drift between trigger and popover does not close it. */
  function hideSoon() {
    clearTimeout(closeTimer);
    closeTimer = setTimeout(() => {
      open = false;
      openedByHover = false;
    }, 160);
  }
  function itemButtons(): HTMLButtonElement[] {
    return root ? Array.from(root.querySelectorAll<HTMLButtonElement>('[role="menuitemradio"]')) : [];
  }
  function focusItem(i: number) {
    const list = itemButtons();
    if (list.length) list[(i + list.length) % list.length].focus();
  }
  function choose(id: string) {
    closeMenu();
    if (id !== current) onSelect(id);
    root?.querySelector<HTMLButtonElement>("[data-theme-trigger]")?.focus();
  }

  // Hover only for real mice: track openedByHover so clicking right after hover pins it open
  // instead of immediately toggling it shut.
  function onPointerEnter(e: PointerEvent) {
    if (e.pointerType === "mouse") {
      if (!open) openedByHover = true;
      show();
    }
  }
  function onPointerLeave(e: PointerEvent) {
    if (e.pointerType === "mouse") hideSoon();
  }
  function onTriggerClick() {
    if (open && openedByHover) {
      openedByHover = false;
      clearTimeout(closeTimer);
      return;
    }
    if (open) {
      closeMenu();
    } else {
      openedByHover = false;
      show();
    }
  }
  function onTriggerKey(e: KeyboardEvent) {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      show();
      queueMicrotask(() => focusItem(e.key === "ArrowDown" ? 0 : items.length - 1));
    }
  }
  function onMenuKey(e: KeyboardEvent) {
    const list = itemButtons();
    const i = list.indexOf(document.activeElement as HTMLButtonElement);
    if (e.key === "ArrowDown") { e.preventDefault(); focusItem(i + 1); }
    else if (e.key === "ArrowUp") { e.preventDefault(); focusItem(i - 1); }
    else if (e.key === "Home") { e.preventDefault(); focusItem(0); }
    else if (e.key === "End") { e.preventDefault(); focusItem(list.length - 1); }
  }
  function onKeydown(e: KeyboardEvent) {
    if (e.key === "Escape" && open) {
      e.stopPropagation();
      closeMenu();
      root?.querySelector<HTMLButtonElement>("[data-theme-trigger]")?.focus();
    }
  }
  function onFocusOut(e: FocusEvent) {
    if (!root?.contains(e.relatedTarget as Node | null)) closeMenu();
  }
</script>

<svelte:window onpointerdown={(e) => { if (open && root && !root.contains(e.target as Node)) closeMenu(); }} />

<div
  bind:this={root}
  class="relative shrink-0 {className}"
  role="presentation"
  onpointerenter={onPointerEnter}
  onpointerleave={onPointerLeave}
  onkeydown={onKeydown}
  onfocusout={onFocusOut}
>
  <button
    type="button"
    data-theme-trigger
    class="inline-flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl transition-all active:scale-95 {triggerClass}"
    aria-haspopup="menu"
    aria-expanded={open}
    aria-controls={open ? menuId : undefined}
    aria-label="{t('theme_switch')}: {active?.label}"
    title="{t('theme_switch')}: {active?.label}"
    onclick={onTriggerClick}
    onkeydown={onTriggerKey}
  >
    {#if Icon}<Icon class="h-4 w-4" />{/if}
  </button>

  {#if open}
    <!-- pt-2 is part of the hover area, so moving from the button into the list never leaves it -->
    <div class="absolute z-50 pt-2 {align === 'end' ? 'right-0' : 'left-0'}">
      <div
        id={menuId}
        data-popover-surface
        role="menu"
        aria-label={t("theme_switch")}
        tabindex="-1"
        onkeydown={onMenuKey}
        class="theme-menu-pop min-w-44 rounded-2xl border border-border bg-popover p-1.5 text-popover-foreground shadow-xl"
      >
        {#each items as it (it.id)}
          {@const I = it.icon}
          {@const on = it.id === current}
          <button
            type="button"
            role="menuitemradio"
            aria-checked={on}
            tabindex={on ? 0 : -1}
            onpointerdown={(e) => e.preventDefault()}
            onclick={() => choose(it.id)}
            class="flex w-full cursor-pointer items-center gap-2.5 rounded-xl px-3 py-2 text-left text-sm font-semibold transition-colors hover:bg-accent focus-visible:bg-accent focus-visible:outline-none {on ? 'text-primary' : ''}"
          >
            <I class="h-4 w-4 shrink-0" />
            <span class="flex-1 truncate">{it.label}</span>
            {#if on}<Check class="h-4 w-4 shrink-0" />{/if}
          </button>
        {/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .theme-menu-pop { animation: theme-menu-in 0.14s ease-out; }
  @keyframes theme-menu-in {
    from { opacity: 0; transform: translateY(-4px) scale(0.98); }
    to { opacity: 1; transform: none; }
  }
  @media (prefers-reduced-motion: reduce) { .theme-menu-pop { animation: none; } }
</style>
