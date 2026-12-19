<script lang="ts">
  import "./layout.css";
  import "./portal-aurora.css";
  import "flag-icons/css/flag-icons.min.css";
  import favicon from "$lib/assets/favicon.svg";
  import Navbar from "$lib/components/layout/navbar.svelte";
  import Footer from "$lib/components/layout/footer.svelte";
  import TopLoader from "$lib/components/layout/top-loader.svelte";
  import { ModeWatcher } from "mode-watcher";
  import { page } from "$app/state";
  import { Toaster } from "$lib/components/ui/sonner/index.js";
  import AppUpdateBanner from "$lib/components/shared/AppUpdateBanner.svelte";
  import { onMount, untrack } from "svelte";
  import { goto, afterNavigate, beforeNavigate } from "$app/navigation";
  import { auth } from "$lib/stores/auth.svelte";
  import { startTabTitleBadge } from "$lib/auth/tab-session";
  import { isPortalPath } from "$lib/utils/portal-paths";
  import { installSessionCleanup, hardRefresh } from "$lib/utils/session-cleanup";
  import { updated } from "$app/state";
  import { notifications } from "$lib/stores/notification.svelte";
  import { customization } from "$lib/stores/customization.svelte";
  import { publicTheme } from "$lib/stores/public-theme.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import PortalThemeScene from "$lib/components/shared/portal-theme-scene.svelte";
  import KaziCopilotWidget from "$lib/components/ai/KaziCopilotWidget.svelte";
  import GlobalBackgroundSeekPill from "$lib/components/sourcing/GlobalBackgroundSeekPill.svelte";
  import FoodSwitchConfirmSheet from "$lib/components/cart/FoodSwitchConfirmSheet.svelte";
  import CartSidebar from "$lib/components/cart/CartSidebar.svelte";
  import { pixel } from "$lib/utils/pixel";
  import { initPushNotifications } from "$lib/utils/push-notifications";
  import { installToastI18n } from "$lib/utils/toast-i18n";
  import { notificationSound } from "$lib/utils/notification-sound";
  import VoiceAssistant from "$lib/components/ai/voice-assistant.svelte";
  import FloatingCartDock from "$lib/components/layout/floating-cart-dock.svelte";
  import { voiceAI } from "$lib/stores/voice-ai.svelte";
  import ChatWidget from "$lib/components/layout/chat-widget.svelte";
  import FloatingStack from "$lib/components/layout/floating-stack.svelte";
  import { floatingUi } from "$lib/stores/floating-ui.svelte";
  import PushPermissionPrompt from "$lib/components/shared/PushPermissionPrompt.svelte";
  import FloatingCallWidget from "$lib/components/shared/FloatingCallWidget.svelte";
  import { toast } from "svelte-sonner";
  import { api } from "$lib/api";
  import { i18n, setCurrency, t } from "$lib/i18n/index.svelte.js";
  import { a11y } from "$lib/stores/accessibility.svelte";
  import { getPublicSettings } from "$lib/utils/public-settings";
  import { savePendingReferral } from "$lib/utils/referral";
  import type { LayoutProps } from "./$types";

  // Deep-link referral capture: a visitor arriving via `?ref=CODE` gets the code validated and
  // stashed (see $lib/utils/referral.ts) so any signup form on the site can auto-fill it — no
  // typing an 8-character code by hand. Runs once per page load that carries the param.
  async function captureReferralFromUrl() {
    const code = page.url.searchParams.get("ref")?.trim();
    if (!code) return;
    try {
      const res = await api.get<{ valid: boolean; referrer_name?: string }>(
        `/referrals/resolve/${encodeURIComponent(code)}`,
      );
      if (res.success && res.data?.valid) {
        const referrerName = res.data.referrer_name || "";
        savePendingReferral(code, referrerName);
        toast.success(
          `Invited by ${referrerName || "a friend"}! Sign up to get a bonus.`,
        );
      }
    } catch {
      // best-effort — an unreachable/invalid code just means no deep-link capture, not an error
    } finally {
      // Clean the param out of the address bar either way, so it isn't re-processed on refresh.
      const url = new URL(page.url.href);
      url.searchParams.delete("ref");
      goto(`${url.pathname}${url.search}`, { replaceState: true });
    }
  }

  let hasAdminReturnSession = $state(false);
  function checkAdminReturnSession() {
    if (typeof sessionStorage === "undefined") return;
    hasAdminReturnSession = !auth.isAdmin && Boolean(sessionStorage.getItem("kazi_admin_return_session"));
  }
  function returnToAdminSession() {
    if (typeof sessionStorage === "undefined") return;
    const raw = sessionStorage.getItem("kazi_admin_return_session");
    if (!raw) return;
    try {
      const saved = JSON.parse(raw);
      if (saved?.access_token && saved?.user) {
        sessionStorage.removeItem("kazi_admin_return_session");
        auth.setSession(saved);
        hasAdminReturnSession = false;
        void goto("/admin");
      }
    } catch {
      sessionStorage.removeItem("kazi_admin_return_session");
      hasAdminReturnSession = false;
    }
  }
  $effect(() => {
    void auth.user;
    void page.url.pathname;
    checkAdminReturnSession();
  });

  let pushInitDone = false;

  const PROTECTED_PATHS = [
    "/profile",
    "/wallet",
    "/account",
    "/favorites",
    "/loyalty",
    "/referrals",
    "/notifications",
    "/scheduled-orders",
    "/groups",
    "/reviews",
  ];

  $effect(() => {
    if (typeof window === "undefined") return;
    const loggedIn = auth.isLoggedIn;
    const path = page.url.pathname;
    untrack(() => {
      const isPortal = isPortalPath(path);

      if (!loggedIn) {
        pushInitDone = false;
        notifications.disconnectWS();
        if (!isPortal) {
          const isGuestTracking = path.startsWith("/orders/track");
          const isGuestGroupJoin = path.startsWith("/groups/join");
          const isOrdersList = path === "/orders" || (path.startsWith("/orders/") && !isGuestTracking);
          const needsAuth =
            !isGuestGroupJoin &&
            (isOrdersList ||
              PROTECTED_PATHS.some(
                (p) => path === p || path.startsWith(p + "/"),
              ));
          if (needsAuth) {
            const fullTarget = path + (page.url.search || "");
            goto(`/auth/login?redirect=${encodeURIComponent(fullTarget)}`);
          }
        }
      } else {
        if (!notifications.connected) {
          notifications.fetch();
        }
        if (!pushInitDone) {
          const hasWebPerm = typeof window !== "undefined" && "Notification" in window && Notification.permission === "granted";
          const isNative = typeof window !== "undefined" && !!(window as any).Capacitor?.isNativePlatform?.();
          if (hasWebPerm || isNative) {
            pushInitDone = true;
            setTimeout(() => {
              initPushNotifications();
            }, 1500);
          }
        }
      }
    });
  });

  let { children }: LayoutProps = $props();
  let isStandalonePortal = $derived(isPortalPath(page.url.pathname));

  // Sync dual Public Theme (Dark = Obsidian-Emerald | Light = Classic Light) without touching Admin/Merchant/Rider
  $effect(() => {
    if (typeof document === "undefined") return;
    const path = page.url.pathname;
    const isPortal = isPortalPath(path);

    untrack(() => {
      if (isPortal) {
        portalTheme.apply();
      } else {
        portalTheme.release();
        if (publicTheme.initialized) {
          publicTheme.applyToDocument(false);
        }
      }
    });
  });

  afterNavigate(({ to }) => {
    const nextPath = to?.url?.pathname || page.url.pathname;
    const isPortal = isPortalPath(nextPath);

    publicTheme.applyToDocument(isPortal);
    if (!isPortal && to?.url?.pathname) {
      pixel.trackPageView(`${to.url.pathname}${to.url.search}`);
    } else if (isPortal) {
      voiceAI.stopListening();
      voiceAI.stopWakeWordListening();
      portalTheme.apply();
    }
  });

  // Prefix the tab title with the signed-in portal role so several tabs are easy to tell apart.
  onMount(() => startTabTitleBadge(() => auth.role));

  // Forget the previous user's data whenever the session changes, and support /any-page?reset=1.
  onMount(() => {
    const stop = installSessionCleanup();
    if (new URLSearchParams(window.location.search).get("reset") === "1") void hardRefresh();
    return stop;
  });

  // A new deploy is detected by SvelteKit's version polling (kit.version.pollInterval).
  // Notify the user, purge all SW & Cache Storage caches, check for a fresh SW, and reload cleanly once.
  let updateToastShown = false;
  $effect(() => {
    if (!updated.current || updateToastShown) return;
    updateToastShown = true;
    toast.info(
      t('ui_new_update_available_clearing_cache_refres'),
      { duration: 5000 }
    );
    void (async () => {
      try {
        if ("serviceWorker" in navigator) {
          navigator.serviceWorker.controller?.postMessage({ type: "CLEAR_CACHES" });
          const regs = await navigator.serviceWorker.getRegistrations();
          await Promise.all(regs.map((reg) => reg.update().catch(() => {})));
        }
        if ("caches" in window) {
          const keys = await window.caches.keys();
          await Promise.all(keys.map((k) => window.caches.delete(k)));
        }
      } catch {
        // best-effort cache cleanup before reload
      } finally {
        setTimeout(() => {
          window.location.reload();
        }, 800);
      }
    })();
  });
  beforeNavigate(({ willUnload, to }) => {
    if (updated.current && !willUnload && to?.url) {
      location.href = to.url.href; // full load of the next page = new build, no stale chunks
    }
  });

  onMount(() => {
    installToastI18n();
    customization.init();
    a11y.init();
    void country.init();
    // Location-first resolution: check serviceability for whatever coordinate is already
    // known (GPS/saved address from a previous visit, or the country's default centre on a
    // first visit) as soon as the app boots, so isServiceable never stays null longer than
    // the single round trip needed.
    void userLocation.resolveServiceability(userLocation.lat, userLocation.lng);
    publicTheme.init();
    portalTheme.init();
    publicTheme.applyToDocument(isStandalonePortal);
    notificationSound.init();

    if (!isStandalonePortal) {
      pixel.trackPageView(`${page.url.pathname}${page.url.search}`);
      pixel.init();
      if (!userLocation.manuallySelected && typeof navigator !== "undefined" && navigator.permissions?.query) {
        navigator.permissions
          .query({ name: "geolocation" })
          .then((status) => {
            if (status.state === "granted") {
              void userLocation.detectLiveLocation();
            }
          })
          .catch(() => {});
      }
    }

    if (auth.isLoggedIn) {
      notifications.fetch();
    }

    if (page.url.searchParams.get("ref")) {
      captureReferralFromUrl();
    }

    // Apply the admin's configured default currency (Settings → Currency, Country
    // & VAT) unless the user already has an explicit local preference saved.
    if (!localStorage.getItem("kazi_currency")) {
      getPublicSettings().then((settings) => {
        const code = (settings?.currency as Record<string, unknown> | undefined)?.currency_code;
        if (typeof code === "string" && code) {
          setCurrency(code);
        }
      });
    }
  });
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
  <script>
    // Anti-flash: set the portal theme on <html> before first paint. Mirrors
    // portalTheme.apply() (lib/stores/portal-theme.svelte.ts); keep the key in sync.
    (function () {
      try {
        var p = window.location.pathname;
        if (/^\/(admin|merchant|rider)(\/|$)/.test(p) && !/^\/merchant\/register(\/|$)/.test(p)) {
          var r = document.documentElement;
          var t = localStorage.getItem("kazi-portal-theme-v1");
          if (t !== "glass" && t !== "aurora") t = "light";
          r.classList.remove("dark");
          r.removeAttribute("data-public-theme");
          r.setAttribute("data-portal", "true");
          r.setAttribute("data-portal-theme", t);
          r.setAttribute("data-theme", t === "glass" ? "dark" : "light"); // aurora is a light-scheme theme
        } else {
          // Public site: mirrors publicTheme.applyToDocument (lib/stores/public-theme.svelte.ts).
          var m = localStorage.getItem("kazi-public-theme-v2");
          var map = { light: ["light", "light"], dark: ["obsidian", "dark"], glass: ["glass", "dark"], aurora: ["aurora", "light"] };
          var d = map[m] || map.light;
          var h = document.documentElement;
          h.setAttribute("data-public-theme", d[0]);
          h.setAttribute("data-theme", d[1]);
          if (d[1] === "dark") h.classList.add("dark");
          else h.classList.remove("dark");
        }
      } catch (e) {}
    })();
  </script>
</svelte:head>

<ModeWatcher defaultMode="light" track={false} />
<TopLoader />
<!-- Toasts rise above the floating button stack instead of covering it. -->
<Toaster
  position="bottom-right"
  richColors
  offset={{
    bottom: floatingUi.stackHeight > 0 ? floatingUi.stackHeight + 36 : 24,
    right: 20,
  }}
  mobileOffset={{
    bottom: (floatingUi.cartDockVisible ? 134 : 80) + (floatingUi.stackHeight > 0 ? floatingUi.stackHeight + 12 : 0),
    left: 16,
    right: 16,
  }}
/>
<AppUpdateBanner />

{#if isStandalonePortal}
  <PortalThemeScene />
  {@render children()}
{:else}
  <div
    class="min-h-screen flex flex-col transition-colors duration-200 print:min-h-0 print:block print:bg-white {publicTheme.isGlass
      ? 'public-glass dark text-white selection:bg-white/20 selection:text-white'
      : publicTheme.isDark
        ? 'public-obsidian dark bg-[#04110D] text-[#F0FDF7] selection:bg-[#00EB79] selection:text-[#04110D]'
        : publicTheme.isAurora
          ? 'public-light public-aurora bg-[#F8F9FD] text-slate-900 selection:bg-[#5B4DFF]/20 selection:text-[#5B4DFF]'
          : 'public-light bg-[#F8F9FD] text-slate-900 selection:bg-[#5B4DFF]/20 selection:text-[#5B4DFF]'}"
  >
    {#if publicTheme.hasScene}
      <!-- Backdrop scene: gives backdrop-filter something real to refract.
           Only mounted in glass mode, so other themes cost nothing. -->
      <div class="glass-scene print:hidden" aria-hidden="true"></div>
    {/if}
    <!-- Rendered as a direct flex child (not wrapped in an extra div) so its
         own `sticky top-0` has the full-page flex container as its
         containing block. A wrapping div here would shrink-wrap to the
         navbar's own height, giving position:sticky zero room to work and
         making the header scroll away instead of sticking. The header
         already carries `print:hidden` itself, so nothing is lost. -->
    <Navbar />
    {#if !a11y.isOnline}
      <div class="bg-amber-500 px-4 py-1.5 text-center text-xs font-bold text-slate-950" role="status">
        Offline Mode Active — Cached browsing & sync queue ({a11y.offlineQueue.length} pending) enabled
      </div>
    {/if}
    <main class="public-main flex-1 print:p-0 print:m-0 print:bg-white">
      {@render children()}
    </main>
    <!-- Footer already carries `print:hidden` itself; no wrapper needed. -->
    <Footer />
  </div>
  <div class="print:hidden">
    <!-- The stack must come before the assistant so the open chat panel paints above it. -->
    <FloatingStack />
    <FloatingCartDock />
    <KaziCopilotWidget portal="customer" docked />
  <GlobalBackgroundSeekPill portal="customer" />
  <FoodSwitchConfirmSheet />
  <CartSidebar />
    <ChatWidget />
    {#if auth.isLoggedIn}
      <PushPermissionPrompt
        dock
        role={t('ui_orders_rides')}
        storageKey="kazi_customer_push_dismissed"
      />
    {/if}
  </div>
{/if}
<div class="print:hidden">
  <FloatingCallWidget />
  {#if hasAdminReturnSession}
    <button
      type="button"
      onclick={returnToAdminSession}
      class="fixed bottom-4 left-4 z-[90] inline-flex items-center gap-2 rounded-full bg-slate-900 px-3.5 py-2 text-xs font-bold text-white shadow-xl ring-2 ring-emerald-400/80 transition hover:bg-slate-800 cursor-pointer"
    >
      <span class="h-2 w-2 rounded-full bg-emerald-400 animate-pulse"></span>
      {t('ui_test_session_return_to_admin')}
    </button>
  {/if}
</div>
