<script lang="ts">
  import { onMount } from "svelte";
  import { page, navigating } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import { setupPortalViewTransition } from "$lib/utils/view-transition";
  import type { LayoutProps } from "./$types";
  import { toast } from "svelte-sonner";
  import { auth } from "$lib/stores/auth.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { customization } from "$lib/stores/customization.svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";

  import AdminSidebar from "$lib/components/admin/admin-sidebar.svelte";
  import AdminTopbar from "$lib/components/admin/admin-topbar.svelte";
  import AdminMobileDrawer from "$lib/components/admin/admin-mobile-drawer.svelte";
  import Caller360Drawer from "$lib/components/admin/Caller360Drawer.svelte";
  import AdminBottomNav from "$lib/components/admin/admin-bottom-nav.svelte";
  import {
    getDashboardSubItems,
    getAdminMainNavItems,
    getAdminPageTitle,
    isAdminDashboardActive,
    isAdminSubmenuParentActive,
  } from "$lib/components/admin/admin-nav";
  import { badgeCounts } from "$lib/stores/badge-counts.svelte";
  import { presence } from "$lib/stores/presence.svelte";
  import { adminBranding } from "$lib/stores/admin-branding.svelte";
  import { getAdminPermissionForPath } from "$lib/rbac/admin-permissions";
  import PushPermissionPrompt from "$lib/components/shared/PushPermissionPrompt.svelte";
  import KaziCopilotWidget from "$lib/components/ai/KaziCopilotWidget.svelte";
  import PortalCommandSearch, { type CommandShortcut } from "$lib/components/shared/PortalCommandSearch.svelte";
  import { api } from "$lib/api";
  import { AlertTriangle, VolumeX } from "lucide-svelte";

  let { children }: LayoutProps = $props();
  setupPortalViewTransition();

  let mobileMenuOpen = $state(false);
  let commandSearchOpen = $state(false);
  let callerDrawerOpen = $state(false);
  let callerLookupPhone = $state("");
  let callerLookupUserId = $state("");

  function openCallerLookup(phoneVal = "", userIdVal = "") {
    callerLookupPhone = phoneVal;
    callerLookupUserId = userIdVal;
    callerDrawerOpen = true;
  }
  let sidebarOpen = $state(true);
  let authChecked = $state(false);
  let roleRefreshTried = $state(false);
  let openSubmenu = $state<string | null>(null);
  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
    if (typeof localStorage !== "undefined") {
      localStorage.setItem("kazi_portal_sidebar_open", String(sidebarOpen));
    }
  }

  let isLoginPage = $derived(page.url.pathname === "/admin/login");
  let isDemoPage = $derived(
    page.url.pathname === "/admin/demo" ||
      page.url.pathname.startsWith("/admin/demo/"),
  );

  const dashboardSubItems = $derived(getDashboardSubItems());
  const mainNavItems = $derived(getAdminMainNavItems(badgeCounts.counts));
  const currentTitle = $derived(getAdminPageTitle(page.url.pathname));


  let urgentPharmacyAlert = $state<{ id: string; title: string; description: string } | null>(null);
  let alarmMuted = $state(false);

  function playAdminAlarmBeep() {
    if (alarmMuted || typeof window === "undefined") return;
    try {
      const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      if (!AudioCtx) return;
      const ctx = new AudioCtx();
      [0, 0.22, 0.44].forEach((delay) => {
        const osc = ctx.createOscillator();
        const gain = ctx.createGain();
        osc.type = "triangle";
        osc.frequency.setValueAtTime(880, ctx.currentTime + delay);
        gain.gain.setValueAtTime(0.18, ctx.currentTime + delay);
        gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + delay + 0.16);
        osc.connect(gain);
        gain.connect(ctx.destination);
        osc.start(ctx.currentTime + delay);
        osc.stop(ctx.currentTime + delay + 0.16);
      });
    } catch {
      // autoplay blocked before user interaction
    }
  }

  async function checkUrgentPharmacyAlerts() {
    if (!auth.isLoggedIn || !auth.isAdmin || page.url.pathname === "/admin/login") return;
    try {
      const res = await api.get<Array<{ id: string; alert_type: string; title: string; description: string; is_acknowledged: boolean }>>("/admin/anomaly-alerts?alert_type=no_rider_pharmacy&acknowledged=false&limit=5");
      if (res.success && Array.isArray(res.data)) {
        const hit = res.data.find((a) => a.alert_type === "no_rider_pharmacy" && !a.is_acknowledged);
        if (hit) {
          urgentPharmacyAlert = { id: hit.id, title: hit.title, description: hit.description };
          playAdminAlarmBeep();
        } else {
          urgentPharmacyAlert = null;
        }
      }
    } catch {
      // ignore
    }
  }

  onMount(() => {
    portalTheme.apply();
    customization.init();
    void country.init().then(() => country.restoreGlobalView());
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
    let alertInterval: ReturnType<typeof setInterval> | null = null;
    const startAlertPolling = () => {
      if (alertInterval) return;
      alertInterval = setInterval(checkUrgentPharmacyAlerts, 60_000);
    };
    const stopAlertPolling = () => {
      if (alertInterval) { clearInterval(alertInterval); alertInterval = null; }
    };
    const onVisChange = () => {
      if (document.visibilityState === "hidden") { stopAlertPolling(); }
      else { checkUrgentPharmacyAlerts(); startAlertPolling(); }
    };
    if (!isLoginPage && auth.isLoggedIn && auth.isAdmin) {
      badgeCounts.fetch();
      badgeCounts.connectWS();
      presence.connect("admin");
      void adminBranding.load();
      checkUrgentPharmacyAlerts();
      startAlertPolling();
      document.addEventListener("visibilitychange", onVisChange);
    }
    checkAdminAuth();

    const onAuthExpired = () => {
      authChecked = true;
      if (page.url.pathname !== "/admin/login") {
        redirectToAdminLogin(page.url.pathname);
      }
    };
    window.addEventListener("auth:expired", onAuthExpired);

    return () => {
      stopAlertPolling();
      document.removeEventListener("visibilitychange", onVisChange);
      badgeCounts.disconnectWS();
      presence.disconnect();
      window.removeEventListener("auth:expired", onAuthExpired);
    };
  });

  $effect(() => {
    const pathname = page.url.pathname;
    if (!isLoginPage && auth.isLoggedIn && auth.isAdmin) {
      presence.connect("admin");
      presence.setPresenceContext({ routeKey: pathname });
    }
  });

  function redirectToAdminLogin(pathname: string) {
    if (typeof window === "undefined") return;
    const target =
      pathname && pathname !== "/admin/login"
        ? `/admin/login?redirect=${encodeURIComponent(pathname)}`
        : "/admin/login";
    void goto(target, { replaceState: true });
    setTimeout(() => {
      if (window.location.pathname !== "/admin/login") {
        window.location.replace(target);
      }
    }, 500);
  }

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
      authChecked = false;
      redirectToAdminLogin(pathname);
    } else if (!admin && !roleRefreshTried) {
      roleRefreshTried = true;
      const fallbackTimer = setTimeout(() => {
        if (!authChecked && !auth.isAdmin) {
          window.location.replace(
            `/admin/login?redirect=${encodeURIComponent(pathname)}`
          );
        }
      }, 1500);

      auth
        .refreshProfile()
        .then(() => {
          clearTimeout(fallbackTimer);
          if (!auth.isAdmin) {
            toast.error(t("admin_no_access"));
            redirectToAdminLogin(pathname);
          } else {
            authChecked = true;
          }
        })
        .catch(() => {
          clearTimeout(fallbackTimer);
          toast.error(t("admin_no_access"));
          redirectToAdminLogin(pathname);
        });
    } else if (!admin) {
      toast.error(t("admin_no_access"));
      redirectToAdminLogin(pathname);
    } else {
      authChecked = true;
    }
  }

  let requiredPermission = $derived(getAdminPermissionForPath(page.url.pathname));
  let isRoutePermitted = $derived(
    isLoginPage || !auth.isLoggedIn || !auth.isAdmin || auth.hasPermission(requiredPermission)
  );

  afterNavigate(({ to }) => {
    portalTheme.apply();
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
</svelte:head>

{#if isLoginPage}
  {@render children()}
{:else if !authChecked || !auth.isLoggedIn || !auth.isAdmin}
  <div class="min-h-screen bg-[#F8F9FD] flex items-center justify-center">
    <div
      class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
    ></div>
  </div>
{:else if isDemoPage}
  {@render children()}
{:else}
  <div
    class="min-h-screen bg-[#F8F9FD] flex text-slate-800 overflow-x-clip"
    data-portal-root="true"
  >
    <!-- Desktop Sidebar -->
    <AdminSidebar
      bind:openSubmenu
      {sidebarOpen}
      onToggleSidebar={toggleSidebar}
      onOpenSearch={() => (commandSearchOpen = true)}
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
        onOpenCallerLookup={openCallerLookup}
        onOpenSearch={() => (commandSearchOpen = true)}
      />

      <!-- Global Command Palette Search (Ctrl+K) -->
      <PortalCommandSearch
        portal="admin"
        bind:open={commandSearchOpen}
        shortcuts={mainNavItems.flatMap((item): CommandShortcut[] => {
          if (item.submenu && item.submenu.length > 0) {
            return item.submenu.map((sub): CommandShortcut => ({
              label: sub.title,
              href: sub.href,
              group: item.title,
            }));
          }
          return item.href
            ? [{ label: item.title, href: item.href, group: "Admin" }]
            : [];
        })}
      />

      <!-- Caller 360° & Phone Lookup Drawer (outside backdrop-blur header + portaled to body) -->
      <Caller360Drawer
        bind:open={callerDrawerOpen}
        initialPhone={callerLookupPhone}
        initialUserId={callerLookupUserId}
      />

      <!-- Mobile Slide-out Navigation Drawer -->
      <AdminMobileDrawer
        bind:open={mobileMenuOpen}
        bind:openSubmenu
        {dashboardSubItems}
        {mainNavItems}
      />

      {#if urgentPharmacyAlert}
        <div class="mx-4 sm:mx-6 lg:mx-7 mt-3 p-3.5 rounded-2xl bg-rose-600 text-white shadow-lg flex flex-wrap items-center justify-between gap-3 animate-pulse">
          <div class="flex items-center gap-2.5">
            <AlertTriangle class="w-5 h-5 shrink-0" />
            <div>
              <p class="text-xs font-black">{urgentPharmacyAlert.title}</p>
              <p class="text-[11px] opacity-90">{urgentPharmacyAlert.description}</p>
            </div>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              onclick={() => (alarmMuted = !alarmMuted)}
              class="px-2.5 py-1.5 rounded-xl bg-white/15 hover:bg-white/25 text-[11px] font-bold flex items-center gap-1 cursor-pointer"
            >
              <VolumeX class="w-3.5 h-3.5" />
              <span>{alarmMuted ? "Unmute" : "Mute Sound"}</span>
            </button>
            <button
              type="button"
              onclick={() => goto("/admin/orders")}
              class="px-3 py-1.5 rounded-xl bg-white text-rose-700 text-[11px] font-black cursor-pointer"
            >
              Assign / Resolve →
            </button>
          </div>
        </div>
      {/if}

      <!-- Page View Slot -->
      <!-- Keyed on the active country so switching it in the topbar remounts
           every admin page's onMount — reloading Verticals/Services/Zones/
           Categories/Stores/Riders/Orders/Campaigns for the new country
           without each page needing its own country-change listener. -->
      <main
        style={navigating.to ? "view-transition-name: portal-main;" : undefined}
        class="flex-1 min-w-0 overflow-x-hidden p-4 sm:p-6 lg:p-7 pb-24 lg:pb-7 transition-opacity duration-150 {navigating.to ? 'opacity-65 pointer-events-none' : ''}"
      >
        {#if !isRoutePermitted}
          <div class="max-w-lg mx-auto mt-16 p-8 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm text-center">
            <div class="w-12 h-12 rounded-2xl bg-rose-50 dark:bg-rose-950/50 text-rose-600 flex items-center justify-center mx-auto mb-4">
              <AlertTriangle class="w-6 h-6" />
            </div>
            <h2 class="text-lg font-extrabold text-slate-900 dark:text-white">{t('admin_access_restricted') || 'Access Restricted'}</h2>
            <p class="mt-2 text-sm text-slate-500 dark:text-slate-400">
              {t('admin_access_restricted_desc') || 'You don\'t have permission to access this page.'}
              {#if requiredPermission}
                <span class="block mt-1.5 font-mono text-xs text-slate-400">Required: {requiredPermission}</span>
              {/if}
            </p>
            <button
              type="button"
              onclick={() => goto("/admin")}
              class="mt-5 px-4 py-2 rounded-xl bg-slate-900 dark:bg-white text-white dark:text-slate-900 text-xs font-bold cursor-pointer hover:opacity-90"
            >
              {t('admin_go_dashboard') || 'Go to Dashboard'}
            </button>
          </div>
        {:else}
          {#key country.code + (country.isGlobalView ? ':all' : '')}
            {@render children()}
          {/key}
        {/if}
      </main>

      <!-- Push notification soft-prompt -->
      <PushPermissionPrompt role="Admin" storageKey="kazi_admin_push_dismissed" />

      <!-- Unified Admin AI Copilot -->
      <KaziCopilotWidget portal="admin" />

      <!-- Mobile Sticky Bottom Navigation -->
      <AdminBottomNav
        {mobileMenuOpen}
        pendingOrdersCount={badgeCounts.counts.pending_orders}
        onOpenMenu={() => (mobileMenuOpen = true)}
      />
    </div>
  </div>
{/if}
