<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import type { LayoutProps } from "./$types";
  import { toast } from "svelte-sonner";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { customization } from "$lib/stores/customization.svelte";
  import { t } from "$lib/i18n/index.svelte.js";

  import AdminSidebar from "$lib/components/admin/admin-sidebar.svelte";
  import AdminTopbar from "$lib/components/admin/admin-topbar.svelte";
  import AdminMobileDrawer from "$lib/components/admin/admin-mobile-drawer.svelte";
  import AdminBottomNav from "$lib/components/admin/admin-bottom-nav.svelte";
  import {
    getDashboardSubItems,
    getAdminMainNavItems,
    getAdminPageTitle,
    isAdminDashboardActive,
    isAdminSubmenuParentActive,
  } from "$lib/components/admin/admin-nav";

  let { children }: LayoutProps = $props();

  let mobileMenuOpen = $state(false);
  let sidebarOpen = $state(true);
  let authChecked = $state(false);
  let openSubmenu = $state<string | null>(null);
  let pendingOrdersCount = $state(0);

  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
    if (typeof localStorage !== "undefined") {
      localStorage.setItem("kazi_portal_sidebar_open", String(sidebarOpen));
    }
  }

  async function refreshPendingOrderBadge() {
    if (!auth.isLoggedIn || !auth.isAdmin) return;
    try {
      const res = await api.get<{ counts_by_tab?: Record<string, number> }>(
        "/admin/orders?limit=1&status=ALL",
      );
      if (res.success && res.data?.counts_by_tab) {
        pendingOrdersCount =
          res.data.counts_by_tab["PLACED"] ??
          res.data.counts_by_tab["pending"] ??
          0;
      }
    } catch {
      // ignore background badge refresh errors
    }
  }

  let isLoginPage = $derived(page.url.pathname === "/admin/login");
  let isDemoPage = $derived(
    page.url.pathname === "/admin/demo" ||
      page.url.pathname.startsWith("/admin/demo/"),
  );

  const dashboardSubItems = $derived(getDashboardSubItems());
  const mainNavItems = $derived(getAdminMainNavItems(pendingOrdersCount));
  const currentTitle = $derived(getAdminPageTitle(page.url.pathname));

  onMount(() => {
    customization.init();
    if (typeof localStorage !== "undefined") {
      const saved = localStorage.getItem("kazi_portal_sidebar_open");
      if (saved === "false") sidebarOpen = false;
    }
    if (isAdminDashboardActive(page.url.pathname)) {
      openSubmenu = "dashboard";
    } else {
      const matched = mainNavItems.find(
        (item) =>
          item.submenu &&
          isAdminSubmenuParentActive(page.url.pathname, page.url.search, item),
      );
      openSubmenu = matched ? matched.href : null;
    }
    refreshPendingOrderBadge();
    const badgeInterval = setInterval(refreshPendingOrderBadge, 45000);
    return () => clearInterval(badgeInterval);
  });

  $effect(() => {
    if (typeof window === "undefined") return;
    const loginPage = isLoginPage;
    const loggedIn = auth.isLoggedIn;
    const admin = auth.isAdmin;
    const path = page.url.pathname;
    untrack(() => {
      if (loginPage) {
        if (loggedIn && admin) {
          goto("/admin");
        }
        return;
      }
      if (!loggedIn) {
        goto(`/admin/login?redirect=${encodeURIComponent(path)}`);
      } else if (!admin) {
        toast.error(t("admin_no_access"));
        goto("/admin/login");
      } else {
        authChecked = true;
      }
    });
  });
</script>

<svelte:head>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link
    rel="preconnect"
    href="https://fonts.gstatic.com"
    crossorigin="anonymous"
  />
  <link
    href="https://fonts.googleapis.com/css2?family=Hind+Siliguri:wght@400;500;600;700&family=Inter:wght@400;500;600;700;800&display=swap"
    rel="stylesheet"
  />
</svelte:head>

{#if isLoginPage}
  {@render children()}
{:else if !authChecked}
  <div class="min-h-screen bg-slate-950 flex items-center justify-center">
    <div
      class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
    ></div>
  </div>
{:else if isDemoPage}
  {@render children()}
{:else}
  <div class="min-h-screen bg-[#F8F9FD] flex text-slate-800">
    <!-- Desktop Sidebar -->
    <AdminSidebar
      bind:openSubmenu
      {sidebarOpen}
      onToggleSidebar={toggleSidebar}
      {dashboardSubItems}
      {mainNavItems}
    />

    <!-- Main Content Wrapper -->
    <div
      class="flex-1 flex flex-col min-w-0 transition-all duration-200 {sidebarOpen
        ? 'lg:pl-72'
        : 'lg:pl-20'}"
    >
      <!-- Mobile & Desktop Top Headers -->
      <AdminTopbar
        {currentTitle}
        {sidebarOpen}
        onToggleSidebar={toggleSidebar}
        onOpenMobileMenu={() => (mobileMenuOpen = true)}
      />

      <!-- Mobile Slide-out Navigation Drawer -->
      <AdminMobileDrawer
        bind:open={mobileMenuOpen}
        bind:openSubmenu
        {dashboardSubItems}
        {mainNavItems}
      />

      <!-- Page View Slot -->
      <main class="flex-1 p-4 sm:p-6 lg:p-7 pb-24 lg:pb-7">
        {@render children()}
      </main>

      <!-- Mobile Sticky Bottom Navigation -->
      <AdminBottomNav
        {mobileMenuOpen}
        {pendingOrdersCount}
        onOpenMenu={() => (mobileMenuOpen = true)}
      />
    </div>
  </div>
{/if}
