<script lang="ts">
  import { page } from "$app/state";
  import { toast } from "svelte-sonner";
  import { LayoutDashboard, ShoppingBag, Bell, Menu } from "lucide-svelte";
  import BottomLoader from "$lib/components/layout/bottom-loader.svelte";
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { isAdminDashboardActive, isAdminItemActive } from "./admin-nav";

  interface Props {
    mobileMenuOpen: boolean;
    pendingOrdersCount?: number;
    onOpenMenu: () => void;
  }

  let { mobileMenuOpen, pendingOrdersCount = 0, onOpenMenu }: Props = $props();
</script>

<nav
  class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/90 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none"
>
  <div class="flex items-center justify-around">
    <a
      href="/admin"
      class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isAdminDashboardActive(
        page.url.pathname,
      )
        ? 'text-[#5B4DFF]'
        : 'text-slate-500 hover:text-slate-800'}"
    >
      <LayoutDashboard
        class="w-5 h-5 {isAdminDashboardActive(page.url.pathname)
          ? 'stroke-[2.5]'
          : 'stroke-[1.75]'}"
      />
      <span class="text-[10px] font-bold mt-1 tracking-tight"
        >{t("admin_nav_dashboard")}</span
      >
    </a>

    <a
      href="/admin/orders"
      class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isAdminItemActive(
        page.url.pathname,
        '/admin/orders',
      )
        ? 'text-[#5B4DFF]'
        : 'text-slate-500 hover:text-slate-800'}"
    >
      <div class="relative">
        <ShoppingBag
          class="w-5 h-5 {isAdminItemActive(page.url.pathname, '/admin/orders')
            ? 'stroke-[2.5]'
            : 'stroke-[1.75]'}"
        />
        {#if pendingOrdersCount > 0}
          <span
            class="absolute -top-1 -right-2 px-1 py-0.2 rounded-full text-[9px] font-extrabold bg-[#5B4DFF] text-white ring-2 ring-white"
          >
            {formatNumber(pendingOrdersCount)}
          </span>
        {/if}
      </div>
      <span class="text-[10px] font-bold mt-1 tracking-tight"
        >{t("admin_order_list")}</span
      >
    </a>

    <button
      type="button"
      onclick={() =>
        toast.info(
          i18n.locale === "bn"
            ? "কোনো নতুন আনরিড নোটিফিকেশন নেই"
            : "No unread notifications",
        )}
      class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl text-slate-500 hover:text-slate-800 transition-all"
    >
      <div class="relative">
        <Bell class="w-5 h-5 stroke-[1.75]" />
        <span
          class="absolute -top-0.5 -right-0.5 w-2 h-2 rounded-full bg-rose-500 ring-2 ring-white"
        ></span>
      </div>
      <span class="text-[10px] font-bold mt-1 tracking-tight"
        >{t("admin_notifications")}</span
      >
    </button>

    <button
      type="button"
      onclick={onOpenMenu}
      class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {mobileMenuOpen
        ? 'text-[#5B4DFF]'
        : 'text-slate-500 hover:text-slate-800'}"
    >
      <Menu class="w-5 h-5 stroke-[1.75]" />
      <span class="text-[10px] font-bold mt-1 tracking-tight"
        >{t("admin_menu")}</span
      >
    </button>
  </div>

  <BottomLoader />
</nav>
