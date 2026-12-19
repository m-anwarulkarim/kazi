<script lang="ts">
  import { onMount } from "svelte";
  import KaziCopilotWidget from "$lib/components/ai/KaziCopilotWidget.svelte";
  import { page, navigating } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import { setupPortalViewTransition } from "$lib/utils/view-transition";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Separator } from "$lib/components/ui/separator/index.js";
  import { Avatar, AvatarFallback } from "$lib/components/ui/avatar/index.js";
  import { toast } from "svelte-sonner";
  import {
    Bike,
    Power,
    DollarSign,
    User,
    LogOut,
    Eye,
    Compass,
    Star,
    Menu as MenuIcon,
    X,
    Navigation,
    Headphones,
    Flame,
    Trophy,
    Wallet,
    Car,
    ShieldAlert,
    ClipboardCheck,
    PanelLeftClose,
    PanelLeftOpen,
    MapPin,
    Volume2,
    VolumeX,
    Video,
    History,
    Clock,
    Loader2,
    ArrowRight,
    Search,
  } from "lucide-svelte";
  import PortalCommandSearch, { type CommandShortcut } from "$lib/components/shared/PortalCommandSearch.svelte";
  import { getRiderMainNavItems } from "$lib/components/rider/rider-nav";
  import { notificationSound, NOTIFICATION_SOUND_EVENT } from "$lib/utils/notification-sound";
  import { initPushNotifications } from "$lib/utils/push-notifications";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import PortalThemeSwitcher from "$lib/components/shared/portal-theme-switcher.svelte";
  import PortalSwitcher from "$lib/components/shared/PortalSwitcher.svelte";
  import NotificationBell from "$lib/components/shared/notification-bell.svelte";
  import PortalBackButton from "$lib/components/shared/portal-back-button.svelte";
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import type { LayoutProps } from "./$types";
  import { auth } from "$lib/stores/auth.svelte";
  import { managedRider } from "$lib/stores/managed-rider.svelte";
  import { riderDuty } from "$lib/stores/rider-duty.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { api } from "$lib/api";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import RiderSidebar from "$lib/components/rider/rider-sidebar.svelte";
  import AdminRiderSwitcherBar from "$lib/components/rider/AdminRiderSwitcherBar.svelte";
  import RideRingOverlay from "$lib/components/rider/ride-ring-overlay.svelte";
  import RiderNavbarCallBar from "$lib/components/rider/RiderNavbarCallBar.svelte";
  import { callStore } from "$lib/stores/call.svelte";
  import PushPermissionPrompt from "$lib/components/shared/PushPermissionPrompt.svelte";

  let { children }: LayoutProps = $props();
  setupPortalViewTransition();

  let authChecked = $state(false);
  let roleRefreshTried = $state(false);
  let autoSwitchAttempted = $state(false);
  let switchingToRider = $state(false);
  // The register page is public too: a visitor without an account (or any logged-in
  // partner opening a new account / phone number) must see the sign-up form.
  let isLoginPage = $derived(
    page.url.pathname === "/rider/login" || page.url.pathname === "/rider/register"
  );
  let isOnboardingPage = $derived(page.url.pathname.startsWith("/rider/onboarding"));

  async function switchToRiderPortal() {
    if (switchingToRider) return;
    switchingToRider = true;
    try {
      const res = await auth.switchRole("driver");
      if (res.success) {
        toast.success(t('ui_switched_to_rider_portal'));
        if (!page.url.pathname.startsWith("/rider/onboarding")) {
          await loadRiderProfile();
          checkPendingRides();
          ensurePendingRidesTimer();
        }
      } else {
        toast.error(res.error || (t('ui_could_not_switch_to_rider_role')));
      }
    } finally {
      switchingToRider = false;
    }
  }

  function checkRiderAuth(pathname = page.url.pathname) {
    if (typeof window === "undefined") return;
    const registerPage = pathname === "/rider/register";
    const loginOnlyPage = pathname === "/rider/login";
    const onboardingPage = pathname.startsWith("/rider/onboarding");
    const loggedIn = auth.isLoggedIn;
    const rider = auth.isRider;

    // Public register page MUST remain accessible even when logged in as rider/partner
    if (registerPage) {
      authChecked = true;
      return;
    }

    if (loginOnlyPage) {
      if (loggedIn && (rider || auth.hasApprovedRole("driver"))) {
        goto("/rider", { replaceState: true });
      }
      authChecked = true;
      return;
    }

    if (onboardingPage) {
      if (!loggedIn) {
        goto(`/rider/login?redirect=${encodeURIComponent(pathname)}`, {
          replaceState: true,
        });
        return;
      }
      authChecked = true;
      return;
    }

    if (!loggedIn) {
      goto(`/rider/login?redirect=${encodeURIComponent(pathname)}`, {
        replaceState: true,
      });
      authChecked = true;
    } else if (!rider && auth.hasApprovedRole("driver") && !autoSwitchAttempted) {
      autoSwitchAttempted = true;
      switchingToRider = true;
      auth
        .switchRole("driver")
        .then((res) => {
          if (res.success) {
            return loadRiderProfile().then(() => {
              checkPendingRides();
              ensurePendingRidesTimer();
            });
          }
        })
        .finally(() => {
          switchingToRider = false;
          authChecked = true;
        });
    } else if (!rider && !roleRefreshTried) {
      // The role saved in this browser can be older than the database: a rider approved after
      // this session started still looks like a customer here. Ask the server once (this also
      // issues a fresh token with the new role) before showing the "apply" screen.
      roleRefreshTried = true;
      const fallbackTimer = setTimeout(() => {
        authChecked = true;
      }, 1000);
      auth
        .refreshProfile()
        .then(() => {
          if (!auth.isRider && auth.hasApprovedRole("driver") && !autoSwitchAttempted) {
            autoSwitchAttempted = true;
            switchingToRider = true;
            return auth.switchRole("driver").then((res) => {
              if (res.success) {
                return loadRiderProfile().then(() => {
                  checkPendingRides();
                  ensurePendingRidesTimer();
                });
              }
            });
          }
        })
        .finally(() => {
          clearTimeout(fallbackTimer);
          switchingToRider = false;
          authChecked = true;
        });
    } else {
      authChecked = true;
    }
  }

  afterNavigate(({ to }) => {
    portalTheme.apply();
    if (to?.url?.pathname) {
      checkRiderAuth(to.url.pathname);
    }
  });

  interface RiderProfile {
    id: string;
    user_id: string;
    status?: string;
    is_online?: boolean;
    is_busy?: boolean;
    vehicle_type?: string;
    vehicle_number?: string;
    rating_avg?: number;
    rating?: number;
    rating_count?: number;
    total_deliveries?: number;
    total_earnings?: number;
    name?: string;
    phone?: string;
  }

  let rider = $derived(riderDuty.profile as RiderProfile | null);
  // When an admin manages a rider, the managed rider is the visible/action identity.
  let riderDisplayName = $derived(
    managedRider.active?.name || rider?.name || auth.user?.full_name || t('ord_rider_assigned_label')
  );
  let riderDisplayPhone = $derived(
    managedRider.active?.phone || rider?.phone || auth.user?.phone || ''
  );
  let isOnline = $derived(riderDuty.isOnline);
  let isTogglingDuty = $derived(riderDuty.toggling);
  let soundEnabled = $state(notificationSound.enabled);
  let mobileMenuOpen = $state(false);
  let commandSearchOpen = $state(false);
  let sidebarOpen = $state(true);
  let openSubmenu = $state<string | null>(null);

  function vehicleLabel(v?: string): string {
    const bn = i18n.isBangla;
    switch ((v || "").toLowerCase()) {
      case "bicycle":
        return bn ? "বাইসাইকেল" : "Bicycle";
      case "scooter":
        return bn ? "স্কুটার" : "Scooter";
      case "ev_bike":
        return bn ? "ইভি বাইক" : "EV Bike";
      case "car":
      case "ev_car":
        return bn ? "গাড়ি" : "Car";
      case "van":
        return bn ? "ভ্যান" : "Van";
      case "truck":
        return bn ? "ট্রাক" : "Truck";
      default:
        return bn ? "মোটরসাইকেল" : "Motorcycle";
    }
  }

  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
    if (typeof localStorage !== "undefined") {
      localStorage.setItem("kazi_portal_sidebar_open", String(sidebarOpen));
    }
  }

  let pendingRidesCount = $state(0);
  let pendingRidesTimer: ReturnType<typeof setInterval> | null = null;

  /** Zone reassignment banner state — set when a ZONE_REASSIGNMENT notification arrives. */
  let zoneReassignment = $state<{ zoneName: string; lat?: number; lng?: number } | null>(null);

  function ensurePendingRidesTimer() {
    if (!pendingRidesTimer && !isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isRider) {
      pendingRidesTimer = setInterval(checkPendingRides, 6000);
    }
  }

  const NAV_ITEMS = $derived([
    {
      title: t('active_runs'),
      href: "/rider",
      icon: Bike,
      badge: t('live'),
    },
    {
      title: t('ai_demand_heatmap'),
      href: "/rider/heatmap",
      icon: Flame,
      badge: "AI",
    },
    {
      title: t('live_navigation'),
      href: "/rider/navigation",
      icon: Navigation,
      badge: "GPS",
    },
    {
      title: t('shift_booking'),
      href: "/rider/shifts",
      icon: Compass,
      badge: null,
    },
    {
      title: t('earnings_and_accounts'),
      href: "/rider/earnings",
      icon: DollarSign,
      badge: null,
    },
    {
      title: t('incentives_and_bonus'),
      href: "/rider/incentives",
      icon: Trophy,
      badge: null,
    },
    {
      title: t('cashout'),
      href: "/rider/cashout",
      icon: Wallet,
      badge: null,
    },
    {
      title: t('delivery_history'),
      href: "/rider/history",
      icon: History,
      badge: null,
    },
    {
      title: t('ride_hailing'),
      href: "/rider/rides",
      icon: Car,
      badge: pendingRidesCount > 0 ? formatNumber(pendingRidesCount) : null,
    },
    {
      title: t('rider_profile'),
      href: "/rider/profile",
      icon: User,
      badge: null,
    },
    {
      title: t('onboarding'),
      href: "/rider/onboarding",
      icon: ClipboardCheck,
      badge: null,
    },
    {
      title: t('sos_emergency'),
      href: "/rider/sos",
      icon: ShieldAlert,
      badge: null,
    },
    {
      title: i18n.isBangla ? "কর্ম এলাকা" : "Working Zone",
      href: "/rider/working-zone",
      icon: MapPin,
      badge: "GPS",
    },
    {
      title: t('rider_academy'),
      href: "/rider/tutorials",
      icon: Video,
      badge: t('new'),
    },
  ]);

  function isActive(href: string): boolean {
    if (href === "/rider") {
      return page.url.pathname === "/rider" || page.url.pathname === "/rider/";
    }
    return page.url.pathname.startsWith(href);
  }

  async function checkPendingRides() {
    if (isLoginPage || isOnboardingPage || !auth.isLoggedIn || !auth.isRider || !isOnline) {
      pendingRidesCount = 0;
      return;
    }
    try {
      const res = await api.get<any[]>('/logistics/drivers/rides/available');
      const count = res.success && Array.isArray(res.data) ? res.data.length : 0;
      if (count > pendingRidesCount && soundEnabled && page.url.pathname !== '/rider/rides') {
        notificationSound.playByType('ride_requested');
      }
      pendingRidesCount = count;
    } catch {
      // non-blocking
    }
  }

  async function loadRiderProfile() {
    if (isLoginPage || isOnboardingPage || !auth.isLoggedIn || !auth.isRider) return;
    await riderDuty.load();
    // No manual on/off switch any more — the rider is online for as long as
    // the app/site stays open; GPS heartbeats keep them online, and the
    // backend auto-offlines them once those heartbeats go stale.
    const wentOnline = await riderDuty.ensureOnline();
    if (wentOnline) {
      initPushNotifications().catch(() => {});
    }
  }

  // The duty switch is now a read-only status indicator — the rider stays
  // online automatically for as long as the app/site is open. Tapping it
  // just explains that instead of turning anything off.
  async function toggleDutyShift() {
    const nextState = !isOnline;
    const ok = await riderDuty.toggle();
    if (ok) {
      if (nextState) {
        toast.success(t('ui_you_are_now_online'));
      } else {
        toast.info(t('ui_you_are_now_offline'));
      }
    } else {
      toast.error(t('ui_failed_to_update_duty_status'));
    }
  }

  function handleLogout() {
    if (auth && typeof auth.logout === "function") {
      auth.logout();
    } else {
      sessionStorage.removeItem("access_token");
      localStorage.removeItem("access_token");
    }
    toast.success(
      t('signed_out_from_rider_portal'),
    );
    goto("/rider/login");
  }

  onMount(() => {
    portalTheme.apply();
    checkRiderAuth();
    // Country catalog ready before the profile loads, so even register/onboarding (no driver
    // profile yet) can show country-aware fields immediately.
    void country.init();
    if (typeof localStorage !== "undefined") {
      const saved = localStorage.getItem("kazi_portal_sidebar_open");
      if (saved === "false") sidebarOpen = false;
    }
    if (typeof window !== "undefined") {
      managedRider.syncFromUrl(window.location.search);
    }
    if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isRider) {
      loadRiderProfile();
      checkPendingRides();
      ensurePendingRidesTimer();
    }
    const handleSoundEvent = (e: Event) => {
      const d = (e as CustomEvent<{ enabled: boolean }>).detail;
      if (typeof d?.enabled === "boolean") soundEnabled = d.enabled;
    };
    window.addEventListener(NOTIFICATION_SOUND_EVENT, handleSoundEvent);

    const handleNewNotif = (e: Event) => {
      const detail = (e as CustomEvent<any>).detail;
      const type = (detail?.type || detail?.notif_type || '').toLowerCase();
      if (type === 'ride_requested' || type === 'ride_opportunity' || detail?.data?.entity_type === 'ride') {
        checkPendingRides();
      }
      if (type === 'zone_reassignment') {
        const d = detail?.data ?? {};
        const zoneName = d.zone_name ?? 'New Zone';
        const lat = d.lat;
        const lng = d.lng;
        zoneReassignment = { zoneName, lat, lng };
      }
    };
    window.addEventListener('kazi:new-notification', handleNewNotif);

    const handleAccountSwitched = () => {
      riderDuty.reset();
      pendingRidesCount = 0;
      roleRefreshTried = false;
      autoSwitchAttempted = false;
      checkRiderAuth(page.url.pathname);
      if (typeof window !== "undefined") {
      managedRider.syncFromUrl(window.location.search);
    }
    if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isRider) {
        loadRiderProfile();
        checkPendingRides();
        ensurePendingRidesTimer();
      }
    };

    const handleRoleSwitched = () => {
      if (typeof window !== "undefined") {
      managedRider.syncFromUrl(window.location.search);
    }
    if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isRider) {
        loadRiderProfile();
        checkPendingRides();
        ensurePendingRidesTimer();
      } else if (!auth.isRider) {
        riderDuty.reset();
        pendingRidesCount = 0;
      }
    };

    window.addEventListener('kazi:account-switched', handleAccountSwitched);
    window.addEventListener('kazi:role-switched', handleRoleSwitched);

    return () => {
      window.removeEventListener(NOTIFICATION_SOUND_EVENT, handleSoundEvent);
      window.removeEventListener('kazi:new-notification', handleNewNotif);
      window.removeEventListener('kazi:account-switched', handleAccountSwitched);
      window.removeEventListener('kazi:role-switched', handleRoleSwitched);
      if (pendingRidesTimer) clearInterval(pendingRidesTimer);
    };
  });
</script>

<svelte:head>
  <title>{t("rider_express")} | {t("app_name")}</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
</svelte:head>

{#if isLoginPage}
  {@render children()}
{:else if !authChecked}
  <div class="min-h-screen bg-[#F8F9FD] flex items-center justify-center">
    <div
      class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin"
    ></div>
  </div>
{:else if isOnboardingPage && !auth.isRider}
  <div class="min-h-screen bg-[#F8F9FD] text-foreground flex flex-col font-sans">
    <header class="h-16 bg-background border-b border-border px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Bike class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-foreground tracking-tight text-xs sm:text-sm truncate block">KAZI RIDER ONBOARDING</span>
          <span class="block text-[10px] text-muted-foreground font-medium truncate">{t('rider_application_verification')}</span>
        </div>
      </a>
      <div class="flex items-center gap-2 sm:gap-3 shrink-0">
        <LanguageSwitcher />
        <Button variant="ghost" size="sm" onclick={handleLogout} class="text-xs text-rose-600 hover:text-rose-700 hover:bg-rose-50 rounded-xl cursor-pointer">
          <LogOut class="w-3.5 h-3.5 mr-1.5" />
          {t('logout')}
        </Button>
      </div>
    </header>
    <main class="max-w-5xl mx-auto w-full p-4 sm:p-6 lg:p-8 flex-1">
      {@render children()}
    </main>
  </div>
{:else if !auth.isRider}
  <div class="min-h-screen bg-[#F8F9FD] text-foreground flex flex-col font-sans">
    <header class="h-16 bg-background border-b border-border px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Bike class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-foreground tracking-tight text-xs sm:text-sm truncate block">KAZI RIDER PORTAL</span>
          <span class="block text-[10px] text-muted-foreground font-medium truncate">{t('rider_fleet_platform')}</span>
        </div>
      </a>
      <div class="flex items-center gap-2 sm:gap-3 shrink-0">
        <LanguageSwitcher />
        <Button variant="ghost" size="sm" onclick={handleLogout} class="text-xs text-rose-600 hover:text-rose-700 hover:bg-rose-50 rounded-xl cursor-pointer">
          <LogOut class="w-3.5 h-3.5 mr-1.5" />
          {t('logout')}
        </Button>
      </div>
    </header>
    <main class="max-w-xl mx-auto w-full p-6 sm:p-8 flex-1 flex items-center justify-center">
      <div class="bg-background border border-border rounded-3xl p-8 shadow-sm text-center space-y-5 w-full">
        <div class="w-16 h-16 rounded-2xl bg-emerald-50 border border-emerald-100 flex items-center justify-center mx-auto text-emerald-600">
          <Bike class="w-8 h-8" />
        </div>
        {#if auth.hasApprovedRole("driver")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('ui_switch_to_rider_portal')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('ui_your_account_has_approved_rider_access_swi')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <button
              type="button"
              onclick={switchToRiderPortal}
              disabled={switchingToRider}
              class="px-5 py-3 rounded-2xl bg-primary hover:bg-[#4838F5] text-white font-bold text-sm shadow-md shadow-primary/20 flex items-center justify-center gap-2 transition-all cursor-pointer disabled:opacity-60"
            >
              {#if switchingToRider}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{t('ui_switching')}</span>
              {:else}
                <Bike class="w-4 h-4" />
                <span>{t('ui_switch_to_rider_portal')}</span>
                <ArrowRight class="w-4 h-4" />
              {/if}
            </button>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-slate-200 text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else if auth.hasPendingRole("driver")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('ui_rider_application_pending_approval')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('ui_your_rider_application_is_pending_review_c')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <a
              href="/rider/onboarding"
              class="px-5 py-3 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm shadow-md shadow-emerald-500/20 flex items-center justify-center gap-2 transition-all"
            >
              <Clock class="w-4 h-4" />
              <span>{t('ui_view_application_status')}</span>
            </a>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-slate-200 text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('apply_to_become_a_rider_partner')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('you_are_currently_logged_in_as_a_customer_to_acces_130')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <a
              href="/rider/onboarding"
              class="px-5 py-3 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm shadow-md shadow-emerald-500/20 flex items-center justify-center gap-2 transition-all"
            >
              <Bike class="w-4 h-4" />
              <span>{t('apply_to_become_a_rider')}</span>
            </a>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-slate-200 text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {/if}
      </div>
    </main>
  </div>
{:else}
  <div
    class="min-h-screen bg-[#F8F9FD] flex font-sans text-foreground"
    data-portal-root="true"
  >
    <!-- Desktop Sidebar (Admin Style with Search, Badges & Groups) -->
    <RiderSidebar
      bind:openSubmenu
      {sidebarOpen}
      onToggleSidebar={toggleSidebar}
      onOpenSearch={() => (commandSearchOpen = true)}
      {isOnline}
      {isTogglingDuty}
      onToggleDuty={toggleDutyShift}
    />

    <!-- Global Command Palette Search (Ctrl+K) -->
    <PortalCommandSearch
      portal="rider"
      bind:open={commandSearchOpen}
      shortcuts={getRiderMainNavItems(0).flatMap((item): CommandShortcut[] => {
        if (item.submenu && item.submenu.length > 0) {
          return item.submenu.map((sub): CommandShortcut => ({
            label: sub.title,
            href: sub.href,
            group: item.title,
          }));
        }
        return item.href
          ? [{ label: item.title, href: item.href, group: "Rider" }]
          : [];
      })}
    />

    <!-- Mobile Sidebar Drawer -->
    {#if mobileMenuOpen}
      <div
        class="fixed inset-0 bg-slate-900/40 backdrop-blur-xs z-40 lg:hidden"
        onclick={() => (mobileMenuOpen = false)}
        role="button"
        tabindex="0"
        onkeydown={(e) => e.key === "Escape" && (mobileMenuOpen = false)}
      ></div>
      <div
        class="fixed inset-y-0 left-0 w-72 max-w-[85vw] bg-background z-50 lg:hidden flex flex-col shadow-2xl animate-in slide-in-from-left duration-200"
      >
        <div
          class="h-18 flex items-center justify-between px-5 border-b border-border shrink-0"
        >
          <div class="flex items-center gap-3">
            <div
              class="w-10 h-10 rounded-2xl bg-gradient-to-br from-primary to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-primary/25 shrink-0"
            >
              <Bike class="w-5 h-5" />
            </div>
            <div class="flex flex-col min-w-0">
              <span
                class="font-extrabold text-foreground text-[15px] leading-tight truncate"
              >
                {t("rider_express")}
              </span>
              <span
                class="text-[11px] text-muted-foreground font-medium truncate mt-0.5"
                >{t("logistics_portal")}</span
              >
            </div>
          </div>
          <Button
            variant="ghost"
            size="icon"
            class="w-8 h-8 rounded-lg text-muted-foreground"
            onclick={() => (mobileMenuOpen = false)}
          >
            <X class="w-4 h-4" />
          </Button>
        </div>

        <div class="flex-1 overflow-y-auto px-4 py-4 space-y-1.5">
          {#each NAV_ITEMS as item}
            {@const active = isActive(item.href)}
            <a
              href={item.href}
              class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-sm transition-all group {active
                ? 'bg-primary text-white font-bold shadow-sm shadow-primary/25'
                : 'text-foreground hover:text-foreground hover:bg-muted/80 font-semibold'}"
              onclick={() => (mobileMenuOpen = false)}
            >
              <div class="flex items-center gap-3 min-w-0">
                <item.icon
                  class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
                    ? 'text-white'
                    : 'text-muted-foreground'}"
                />
                <span class="truncate">{item.title}</span>
              </div>
              {#if item.badge}
                <span
                  class="min-w-[22px] h-[20px] px-2 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {active
                    ? 'bg-background/20 text-white'
                    : 'bg-[#ECEAFE] text-primary'}"
                >
                  {item.badge}
                </span>
              {/if}
            </a>
          {/each}

          <Separator class="my-4 bg-muted" />

          <div
            class="p-4 rounded-2xl bg-muted border border-border space-y-3"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Power
                  class="w-4 h-4 {isOnline
                    ? 'text-emerald-500'
                    : 'text-muted-foreground'}"
                />
                <span class="text-xs font-bold text-foreground"
                  >{t("shift_duty_mode")}</span
                >
              </div>
              <button
                type="button"
                onclick={toggleDutyShift}
                disabled={isTogglingDuty}
                class="px-3 py-1.5 rounded-full text-[11px] font-bold flex items-center gap-1.5 transition-all active:scale-95 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed {isOnline
                  ? 'bg-emerald-500 text-white shadow-xs shadow-emerald-500/30'
                  : 'bg-slate-200 text-muted-foreground'}"
              >
                <Power class="w-3.5 h-3.5 {isOnline ? 'animate-pulse' : ''}" />
                {isOnline ? t('on_duty') : t('off_duty')}
              </button>
            </div>

            <!-- Quick Helpline Call in Drawer -->
            <button
              type="button"
              onclick={() => {
                mobileMenuOpen = false;
                callStore.startCall({
                  caller_name: riderDisplayName,
                  caller_phone: riderDisplayPhone,
                  caller_role: 'rider',
                  target_type: 'admin',
                  target_name: 'KAZI Rider Support',
                  topic: 'Rider Helpline Live Call'
                });
              }}
              class="w-full flex items-center justify-between p-2.5 rounded-xl bg-background border border-border text-xs font-bold text-foreground hover:text-primary hover:border-primary/40 transition-colors cursor-pointer"
            >
              <div class="flex items-center gap-2">
                <Headphones class="w-4 h-4 text-primary" />
                <span>{t('admin_support')} (16216)</span>
              </div>
              <span class="text-[10px] text-muted-foreground font-mono">24/7</span>
            </button>

            <!-- Language Switcher in Drawer -->
            <div class="flex items-center justify-between pt-1">
              <span class="text-xs font-bold text-muted-foreground">{t('ui_language')}</span>
              <LanguageSwitcher variant="compact" />
            </div>
          </div>
        </div>

        <div class="border-t border-border bg-background shrink-0">
          <div
            class="px-4 py-3 flex items-center justify-between border-b border-border/70"
          >
            <div class="flex items-center gap-2.5">
              <Avatar class="w-8 h-8 border border-border">
                <AvatarFallback
                  class="bg-primary/10 text-primary font-bold text-xs"
                >
                  {riderDisplayName.slice(0, 2).toUpperCase()}
                </AvatarFallback>
              </Avatar>
              <div class="flex flex-col text-left">
                <span class="text-xs font-bold text-foreground"
                  >{riderDisplayName}</span
                >
                <span class="text-[10px] text-muted-foreground">
                  {vehicleLabel(rider?.vehicle_type)} • {formatNumber(
                    rider?.rating_avg ? rider.rating_avg.toFixed(1) : "0.0",
                  )}
                  {t("rating_label")}
                </span>
              </div>
            </div>
          </div>

          <!-- Bottom Website View & Logout -->
          <div class="p-3.5 flex items-center justify-between text-sm">
            <a
              href="/"
              target="_blank"
              class="flex items-center gap-2 text-foreground hover:text-primary px-3 py-2 rounded-xl hover:bg-muted transition-colors font-semibold"
            >
              <Eye class="w-4 h-4" />
              <span>{t("admin_website")}</span>
            </a>

            <button
              type="button"
              onclick={handleLogout}
              class="flex items-center gap-2 text-rose-600 hover:text-rose-700 px-3 py-2 rounded-xl hover:bg-rose-50 transition-colors font-bold cursor-pointer"
            >
              <LogOut class="w-4 h-4" />
              <span>{t("logout")}</span>
            </button>
          </div>
        </div>
      </div>
    {/if}

    <!-- Canvas Wrapper -->
    <div
      class="flex-1 flex flex-col min-h-screen min-w-0 transition-all duration-200 {sidebarOpen
        ? 'lg:pl-72'
        : 'lg:pl-20'}"
    >
      <AdminRiderSwitcherBar
        onSwitched={async () => {
          riderDuty.reset();
          await loadRiderProfile();
          checkPendingRides();
        }}
      />
      <!-- Mobile Top Header -->
      <header
        class="lg:hidden h-14 bg-background border-b border-border sticky top-0 z-20 flex items-center justify-between px-3 sm:px-4 shadow-2xs select-none gap-2"
      >
        <div class="flex items-center gap-2 shrink-0 min-w-0">
          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="w-8 h-8 rounded-xl border border-border bg-muted text-muted-foreground hover:bg-muted flex items-center justify-center cursor-pointer shrink-0"
            aria-label={t('open_menu')}
          >
            <MenuIcon class="w-4 h-4" />
          </button>
          <PortalBackButton home="/rider" compact />
          <a href="/rider" class="flex items-center gap-1.5 shrink-0 group">
            <div
              class="w-8 h-8 rounded-xl bg-gradient-to-br from-primary to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-primary/25 shrink-0"
            >
              <Bike class="w-4 h-4" />
            </div>
            <span
              class="hidden sm:inline text-xs font-black tracking-tight text-foreground uppercase shrink-0"
            >
              KAZI RIDER
            </span>
          </a>
        </div>

        <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
          <!-- Live WebRTC Incoming / Support Call Bar -->
          <RiderNavbarCallBar />

          <!-- Audio Alert Mute/Unmute Toggle -->
          <button
            type="button"
            onclick={async () => {
              const next = await notificationSound.toggle();
              soundEnabled = next;
              toast.success(
                next
                  ? (t('sound_alerts_enabled'))
                  : (t('sound_alerts_muted'))
              );
            }}
            class="w-8 h-8 rounded-full shrink-0 {soundEnabled
              ? 'bg-emerald-50 text-emerald-600 border border-emerald-200 shadow-2xs'
              : 'bg-muted/90 text-muted-foreground'} flex items-center justify-center active:scale-95 transition-all cursor-pointer"
            title={soundEnabled
              ? (t('sound_alerts_on_click_to_mute'))
              : (t('sound_alerts_muted_click_to_enable'))}
            aria-label="Toggle Sound Alert"
          >
            {#if soundEnabled}
              <Volume2 class="w-4 h-4" />
            {:else}
              <VolumeX class="w-4 h-4" />
            {/if}
          </button>

          <!-- Shift Duty Toggle -->
          <button
            type="button"
            onclick={toggleDutyShift}
            class="w-8 h-8 rounded-full shrink-0 {isOnline
              ? 'bg-emerald-500 text-white shadow-xs shadow-emerald-500/30'
              : 'bg-muted/90 text-muted-foreground'} flex items-center justify-center active:scale-95 transition-all cursor-pointer"
            title={t("shift_duty_mode")}
          >
            <Power class="w-4 h-4 {isOnline ? 'animate-pulse' : ''}" />
          </button>

          <!-- GPS Radar (in drawer on mobile, icon button on sm+) -->
          <button
            type="button"
            onclick={() =>
              toast.info(
                t('gps_radar_signal_active_high_precision_3m'),
              )}
            class="hidden sm:inline-flex w-8 h-8 rounded-full bg-muted/90 text-muted-foreground items-center justify-center active:scale-95 transition-all shrink-0 cursor-pointer"
            title="GPS"
          >
            <Compass class="w-4 h-4 text-primary" />
          </button>

          <!-- Search Trigger (Mobile) -->
          <button
            type="button"
            onclick={() => (commandSearchOpen = true)}
            class="w-8 h-8 rounded-full bg-muted/90 text-muted-foreground flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all cursor-pointer shrink-0"
            title="{t('search')} (Ctrl+K)"
            aria-label={t("search")}
          >
            <Search class="w-4 h-4" />
          </button>

          <!-- Notifications Bell -->
          <NotificationBell
            size="compact"
            buttonClass="bg-muted/90 text-muted-foreground hover:bg-slate-200"
          />

          <!-- Language Switcher (compact on sm+) -->
          <div class="hidden sm:inline-flex items-center gap-1 shrink-0">
            <PortalThemeSwitcher variant="compact" />
            <LanguageSwitcher variant="compact" />
          </div>

          <!-- Rider Profile Avatar -->
          <a
            href="/profile"
            class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all shrink-0"
            title={t("profile")}
          >
            {riderDisplayName.slice(0, 2).toUpperCase()}
          </a>
        </div>
      </header>

      <!-- Desktop Top Sticky Navigation Bar -->
      <header
        class="hidden lg:flex h-16 bg-background/95 backdrop-blur-md border-b border-border sticky top-0 z-20 px-6 lg:px-8 items-center justify-between shadow-2xs"
      >
        <div class="flex items-center gap-3">
          <button
            type="button"
            onclick={toggleSidebar}
            class="w-9 h-9 rounded-xl border border-border bg-muted/80 hover:bg-muted text-muted-foreground hover:text-foreground flex items-center justify-center transition-colors cursor-pointer shrink-0"
            title={sidebarOpen
              ? t('hide_sidebar')
              : t('open_sidebar')}
            aria-label={sidebarOpen ? "Hide sidebar" : "Open sidebar"}
          >
            {#if sidebarOpen}
              <PanelLeftClose class="w-4 h-4" />
            {:else}
              <PanelLeftOpen class="w-4 h-4 text-primary" />
            {/if}
          </button>
          <PortalBackButton home="/rider" />
          <div class="flex flex-col">
            <div class="flex items-center gap-2">
              <h1
                class="text-base font-extrabold text-foreground tracking-tight"
              >
                {t("rider_express")}
              </h1>
              <Badge
                class="{isOnline
                  ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                  : 'bg-muted text-muted-foreground border-border'} text-[10px] font-bold px-2 py-0.5"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full {isOnline
                    ? 'bg-emerald-500 animate-pulse'
                    : 'bg-slate-400'} mr-1"
                ></span>
                {isOnline ? t("on_duty") : t("off_duty")}
              </Badge>
            </div>
            <span class="text-[11px] text-muted-foreground hidden sm:block">
              {t("logistics_portal")}
            </span>
          </div>
        </div>

        <!-- Top Actions -->
        <div class="flex items-center gap-2.5">
          <RiderNavbarCallBar />
          <a
            href="/rider/working-zone"
            class="hidden sm:flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-muted border border-border text-[11px] font-medium text-muted-foreground hover:border-primary/40 hover:text-primary transition-colors"
            title={t('set_working_zone')}
          >
            <MapPin class="w-4 h-4 text-primary" />
            <span>{t("gps_tracking_active")}</span>
          </a>

          <button
            type="button"
            onclick={toggleDutyShift}
            disabled={isTogglingDuty}
            title={t("shift_duty_mode")}
            class="flex items-center gap-2 px-3 py-1.5 rounded-xl border transition-all active:scale-95 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed {isOnline
              ? 'bg-emerald-50 border-emerald-200 text-emerald-700'
              : 'bg-muted border-border text-muted-foreground'}"
          >
            <Power class="w-4 h-4 {isOnline ? 'text-emerald-500 animate-pulse' : 'text-muted-foreground'}" />
            <span class="text-xs font-semibold hidden sm:inline">
              {isOnline ? t('on_duty') : t('off_duty')}
            </span>
          </button>

          <button
            type="button"
            onclick={async () => {
              const next = await notificationSound.toggle();
              soundEnabled = next;
              toast.success(
                next
                  ? (t('sound_alerts_enabled'))
                  : (t('sound_alerts_muted'))
              );
            }}
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border text-xs font-semibold transition-all cursor-pointer {soundEnabled
              ? 'bg-emerald-50 border-emerald-200 text-emerald-700 hover:bg-emerald-100'
              : 'bg-muted border-border text-muted-foreground hover:bg-muted'}"
            title={soundEnabled
              ? (t('sound_alerts_on_click_to_mute'))
              : (t('sound_alerts_muted_click_to_enable'))}
            aria-label="Toggle Sound Alert"
          >
            {#if soundEnabled}
              <Volume2 class="w-4 h-4 text-emerald-600" />
              <span class="hidden xl:inline">{t('sound_on_131')}</span>
            {:else}
              <VolumeX class="w-4 h-4 text-muted-foreground" />
              <span class="hidden xl:inline">{t('sound_muted')}</span>
            {/if}
          </button>

          <button
            type="button"
            onclick={() => (commandSearchOpen = true)}
            class="w-9 h-9 rounded-xl flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer shrink-0"
            title="{t('search')} (Ctrl+K)"
            aria-label={t("search")}
          >
            <Search class="w-4 h-4" />
          </button>

          <NotificationBell />

          <PortalSwitcher currentPortal="rider" />
          <PortalThemeSwitcher variant="segmented" />
          <LanguageSwitcher variant="pill" />

          <a
            href="/profile"
            title={t("profile")}
            class="flex items-center gap-2 pl-1 pr-2.5 py-1 rounded-full border border-border bg-muted/70 hover:bg-muted transition-colors cursor-pointer"
          >
            <Avatar class="w-7 h-7 border border-indigo-100">
              <AvatarFallback class="bg-primary text-white font-bold text-[11px]">
                {riderDisplayName.slice(0, 2).toUpperCase()}
              </AvatarFallback>
            </Avatar>
            <span class="text-xs font-bold text-foreground max-w-[100px] truncate">
              {riderDisplayName}
            </span>
          </a>

          <Button
            variant="ghost"
            size="icon"
            class="w-9 h-9 rounded-xl text-muted-foreground hover:text-rose-600 hover:bg-rose-50"
            onclick={handleLogout}
            title={t("logout")}
          >
            <LogOut class="w-4 h-4" />
          </Button>
        </div>
      </header>

      <!-- Main Workspace Canvas -->
      <main
        style="view-transition-name: portal-main;"
        class="flex-1 p-4 sm:p-6 lg:p-7 max-w-7xl w-full mx-auto pb-24 lg:pb-7 transition-opacity duration-150 {navigating.to ? 'opacity-65 pointer-events-none' : ''}"
      >
        {#if pendingRidesCount > 0 && page.url.pathname !== '/rider/rides'}
          <div class="mb-4 p-4 rounded-2xl bg-amber-50 border-2 border-amber-300 flex items-center justify-between gap-3 shadow-md">
            <div class="flex items-center gap-3">
              <span class="w-3.5 h-3.5 rounded-full bg-amber-500 animate-ping shrink-0"></span>
              <div>
                <p class="text-xs sm:text-sm font-black text-amber-950 flex items-center gap-1.5">
                  <Car class="w-4 h-4 text-amber-600" />
                  {t('ui_new_passenger_ride_request_nearby', { p0: pendingRidesCount })}
                </p>
                <p class="text-[11px] sm:text-xs text-amber-800 mt-0.5">
                  {t('ui_open_ride_hailing_console_to_view_and_acce')}
                </p>
              </div>
            </div>
            <a
              href="/rider/rides"
              class="px-3.5 sm:px-4 py-2 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-black shrink-0 shadow-xs transition-all active:scale-95 flex items-center gap-1.5 cursor-pointer"
            >
              <span>{t('ui_accept_ride')}</span>
              <span>&rarr;</span>
            </a>
          </div>
        {/if}

        <!-- Zone reassignment banner -->
        {#if zoneReassignment}
          <div class="mb-4 rounded-xl border border-amber-300 bg-amber-50 dark:bg-amber-950/40 dark:border-amber-700 p-4 flex flex-col sm:flex-row items-start sm:items-center gap-3 shadow-sm animate-in fade-in slide-in-from-top-2">
            <div class="flex items-center gap-2 text-amber-800 dark:text-amber-200 flex-1 min-w-0">
              <MapPin class="w-5 h-5 shrink-0" />
              <p class="text-sm font-semibold truncate">
                You have been moved to <span class="font-black">{zoneReassignment.zoneName}</span>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              {#if zoneReassignment.lat && zoneReassignment.lng}
                <a
                  href="https://www.google.com/maps/dir/?api=1&destination={zoneReassignment.lat},{zoneReassignment.lng}"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="px-3.5 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold shadow-xs transition-all active:scale-95 flex items-center gap-1.5"
                >
                  <Navigation class="w-3.5 h-3.5" />
                  Navigate
                </a>
              {/if}
              <button
                onclick={() => { zoneReassignment = null; }}
                class="p-1.5 rounded-lg hover:bg-amber-200/60 dark:hover:bg-amber-800/40 text-amber-700 dark:text-amber-300 transition-colors"
                aria-label="Dismiss"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>
        {/if}

        {#key managedRider.active?.id || 'own-rider'}
          {@render children()}
        {/key}
      </main>

      <!-- Push notification soft-prompt -->
      <PushPermissionPrompt role="Rider" storageKey="kazi_rider_push_dismissed" />

      <!-- Mobile Sticky Bottom Navigation Bar -->
      <nav
        class="lg:hidden fixed bottom-0 inset-x-0 bg-background/98 backdrop-blur-md border-t border-border z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-1 sm:px-3 pt-1.5 pb-[max(0.35rem,env(safe-area-inset-bottom))] flex flex-col select-none"
      >
        <div class="flex items-center justify-around w-full">
          <a
            href="/rider"
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/rider',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            <Bike
              class="w-5 h-5 {isActive('/rider')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t("active_runs")}</span
            >
          </a>

          <a
            href="/rider/earnings"
            class="relative flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/rider/earnings',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            <DollarSign
              class="w-5 h-5 {isActive('/rider/earnings')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t('earnings')}</span
            >
          </a>

          <a
            href="/rider/profile"
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/rider/profile',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            <User
              class="w-5 h-5 {isActive('/rider/profile')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t("profile")}</span
            >
          </a>

          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {mobileMenuOpen
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'} cursor-pointer"
          >
            <MenuIcon class="w-5 h-5 stroke-[1.75]" />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t('more')}</span
            >
          </button>
        </div>
      </nav>
    </div>
  </div>
  <KaziCopilotWidget portal="rider" />
<RideRingOverlay />
{/if}
