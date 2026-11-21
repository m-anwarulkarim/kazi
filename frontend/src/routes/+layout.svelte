<script lang="ts">
  import "./layout.css";
  import favicon from "$lib/assets/favicon.svg";
  import Navbar from "$lib/components/layout/navbar.svelte";
  import Footer from "$lib/components/layout/footer.svelte";
  import TopLoader from "$lib/components/layout/top-loader.svelte";
  import { ModeWatcher, setMode } from "mode-watcher";
  import { page } from "$app/state";
  import { Toaster } from "$lib/components/ui/sonner/index.js";
  import { onMount, untrack } from "svelte";
  import { goto, afterNavigate } from "$app/navigation";
  import { auth } from "$lib/stores/auth.svelte";
  import { notifications } from "$lib/stores/notification.svelte";
  import { customization } from "$lib/stores/customization.svelte";
  import { publicTheme } from "$lib/stores/public-theme.svelte";
  import { pixel } from "$lib/utils/pixel";
  import { initPushNotifications } from "$lib/utils/push-notifications";
  import { installToastI18n } from "$lib/utils/toast-i18n";
  import { notificationSound } from "$lib/utils/notification-sound";
  import VoiceAssistant from "$lib/components/ai/voice-assistant.svelte";
  import ChatWidget from "$lib/components/layout/chat-widget.svelte";
  import type { LayoutProps } from "./$types";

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
    "/support",
  ];

  $effect(() => {
    if (typeof window === "undefined") return;
    const loggedIn = auth.isLoggedIn;
    const path = page.url.pathname;
    untrack(() => {
      const isPortal =
        path.startsWith("/admin") ||
        path.startsWith("/merchant") ||
        path.startsWith("/rider");

      if (!loggedIn) {
        notifications.disconnectWS();
        if (!isPortal) {
          const isGuestTracking = path.startsWith("/orders/track");
          const isOrdersList = path === "/orders" || (path.startsWith("/orders/") && !isGuestTracking);
          const needsAuth = isOrdersList || PROTECTED_PATHS.some(
            (p) => path === p || path.startsWith(p + "/"),
          );
          if (needsAuth) {
            goto(`/auth/login?redirect=${encodeURIComponent(path)}`);
          }
        }
      } else {
        if (!notifications.connected) {
          notifications.fetch();
        }
        if (!pushInitDone) {
          pushInitDone = true;
          setTimeout(() => {
            initPushNotifications();
          }, 2000);
        }
      }
    });
  });

  let { children }: LayoutProps = $props();
  let isStandalonePortal = $derived(
    page.url.pathname.startsWith("/admin") ||
      page.url.pathname.startsWith("/merchant") ||
      page.url.pathname.startsWith("/rider"),
  );

  // Sync dual Public Theme (Dark = Obsidian-Emerald | Light = Classic Light) without touching Admin/Merchant/Rider
  $effect(() => {
    if (typeof document === "undefined") return;
    const path = page.url.pathname;
    const isPortal =
      path.startsWith("/admin") ||
      path.startsWith("/merchant") ||
      path.startsWith("/rider");

    untrack(() => {
      const root = document.documentElement;
      if (isPortal) {
        if (root.classList.contains("dark")) root.classList.remove("dark");
        if (root.getAttribute("data-portal") !== "true") root.setAttribute("data-portal", "true");
        if (root.getAttribute("data-theme") !== "light") root.setAttribute("data-theme", "light");
        if (root.hasAttribute("data-public-theme")) root.removeAttribute("data-public-theme");
        try {
          if (localStorage.getItem("mode-watcher-mode") !== "light") {
            localStorage.setItem("mode-watcher-mode", "light");
          }
        } catch {}
      } else {
        if (root.hasAttribute("data-portal")) root.removeAttribute("data-portal");
        if (publicTheme.initialized) {
          publicTheme.applyToDocument(false);
        }
      }
    });
  });

  afterNavigate(({ to }) => {
    const nextPath = to?.url?.pathname || page.url.pathname;
    const isPortal =
      nextPath.startsWith("/admin") ||
      nextPath.startsWith("/merchant") ||
      nextPath.startsWith("/rider");

    if (!isPortal && to?.url?.pathname) {
      pixel.trackPageView(`${to.url.pathname}${to.url.search}`);
    } else if (isPortal) {
      if (typeof document !== "undefined") {
        document.documentElement.classList.remove("dark");
        document.documentElement.setAttribute("data-portal", "true");
        document.documentElement.setAttribute("data-theme", "light");
        document.documentElement.removeAttribute("data-public-theme");
      }
      try {
        setMode("light");
        localStorage.setItem("mode-watcher-mode", "light");
      } catch {}
    }
  });

  onMount(() => {
    installToastI18n();
    customization.init();
    publicTheme.init();
    publicTheme.applyToDocument(isStandalonePortal);
    notificationSound.init();

    if (!isStandalonePortal) {
      pixel.trackPageView(`${page.url.pathname}${page.url.search}`);
      pixel.init();
    }

    if (isStandalonePortal) {
      setMode("light");
      document.documentElement.classList.remove("dark");
      document.documentElement.setAttribute("data-portal", "true");
      document.documentElement.setAttribute("data-theme", "light");
      document.documentElement.removeAttribute("data-public-theme");
      try {
        localStorage.setItem("mode-watcher-mode", "light");
      } catch {}
    }

    if (auth.isLoggedIn) {
      notifications.fetch();
    }
  });
</script>

<svelte:head>
  <link rel="icon" href={favicon} />
  <script>
    (function () {
      try {
        var p = window.location.pathname;
        if (
          p.startsWith("/admin") ||
          p.startsWith("/merchant") ||
          p.startsWith("/rider")
        ) {
          document.documentElement.classList.remove("dark");
          document.documentElement.setAttribute("data-portal", "true");
          document.documentElement.setAttribute("data-theme", "light");
          document.documentElement.removeAttribute("data-public-theme");
          localStorage.setItem("mode-watcher-mode", "light");
        }
      } catch (e) {}
    })();
  </script>
</svelte:head>

<ModeWatcher defaultMode="light" track={false} />
<TopLoader />
<Toaster position="bottom-right" richColors />

{#if isStandalonePortal}
  {@render children()}
{:else}
  <div
    class="min-h-screen flex flex-col transition-colors duration-200 {publicTheme.isDark
      ? 'public-obsidian dark bg-[#04110D] text-[#F0FDF7] selection:bg-[#00EB79] selection:text-[#04110D]'
      : 'public-light bg-[#F8F9FD] text-slate-900 selection:bg-[#5B4DFF]/20 selection:text-[#5B4DFF]'}"
  >
    <Navbar />
    <main class="public-main flex-1">
      {@render children()}
    </main>
    <Footer />
  </div>
  <VoiceAssistant />
  <ChatWidget />
{/if}
