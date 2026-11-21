<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import type { LayoutProps } from "./$types";
  import { toast } from "svelte-sonner";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { customization } from "$lib/stores/customization.svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { setMode } from "mode-watcher";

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
  let roleRefreshTried = false;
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

  function enforceAdminLightTheme() {
    if (typeof document !== "undefined") {
      document.documentElement.classList.remove("dark");
      document.documentElement.removeAttribute("data-public-theme");
      document.documentElement.setAttribute("data-portal", "true");
      document.documentElement.setAttribute("data-theme", "light");
      try {
        setMode("light");
        localStorage.setItem("mode-watcher-mode", "light");
      } catch {
        // ignore storage access errors
      }
    }
  }

  onMount(() => {
    enforceAdminLightTheme();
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
    checkAdminAuth();
    const badgeInterval = setInterval(refreshPendingOrderBadge, 45000);

    const onAuthExpired = () => {
      authChecked = true;
      if (page.url.pathname !== "/admin/login") {
        window.location.href = `/admin/login?redirect=${encodeURIComponent(page.url.pathname)}`;
      }
    };
    window.addEventListener("auth:expired", onAuthExpired);

    return () => {
      clearInterval(badgeInterval);
      window.removeEventListener("auth:expired", onAuthExpired);
    };
  });

  function checkAdminAuth(pathname = page.url.pathname) {
    if (typeof window === "undefined") return;
    const loginPage = pathname === "/admin/login";
    const loggedIn = auth.isLoggedIn;
    const admin = auth.isAdmin;

    if (loginPage) {
      if (loggedIn && admin) {
        goto("/admin", { replaceState: true });
      }
      authChecked = true;
      return;
    }

    if (!loggedIn) {
      goto(`/admin/login?redirect=${encodeURIComponent(pathname)}`, {
        replaceState: true,
      });
      // Safety timeout: if client-side navigation stalls, redirect via location so user is never stuck on spinner
      setTimeout(() => {
        if (!authChecked && page.url.pathname !== "/admin/login") {
          window.location.href = `/admin/login?redirect=${encodeURIComponent(pathname)}`;
        }
      }, 800);
    } else if (!admin && !roleRefreshTried) {
      roleRefreshTried = true;
      const fallbackTimer = setTimeout(() => {
        if (!authChecked) {
          if (!auth.isAdmin) {
            window.location.href = `/admin/login?redirect=${encodeURIComponent(pathname)}`;
          } else {
            authChecked = true;
          }
        }
      }, 1500);

      auth.refreshProfile().then(() => {
        clearTimeout(fallbackTimer);
        if (!auth.isAdmin) {
          toast.error(t("admin_no_access"));
          window.location.href = "/admin/login";
        } else {
          authChecked = true;
        }
      }).catch(() => {
        clearTimeout(fallbackTimer);
        toast.error(t("admin_no_access"));
        window.location.href = "/admin/login";
      });
    } else if (!admin) {
      toast.error(t("admin_no_access"));
      window.location.href = "/admin/login";
    } else {
      authChecked = true;
    }
  }

  afterNavigate(({ to }) => {
    enforceAdminLightTheme();
    if (to?.url?.pathname) {
      checkAdminAuth(to.url.pathname);
    }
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
  <script>
    (function () {
      try {
        document.documentElement.classList.remove("dark");
        document.documentElement.setAttribute("data-portal", "true");
        document.documentElement.setAttribute("data-theme", "light");
        document.documentElement.removeAttribute("data-public-theme");
        localStorage.setItem("mode-watcher-mode", "light");
      } catch (e) {}
    })();
  </script>
</svelte:head>

{#if isLoginPage}
  {@render children()}
{:else if !authChecked}
  <div class="min-h-screen bg-[#F8F9FD] flex items-center justify-center">
    <div
      class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
    ></div>
  </div>
{:else if isDemoPage}
  {@render children()}
{:else}
  <div
    class="min-h-screen bg-[#F8F9FD] flex text-slate-800"
    data-portal-root="true"
  >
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
