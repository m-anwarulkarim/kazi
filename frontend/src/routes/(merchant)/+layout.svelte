<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { businessTypeRegistry } from "$lib/config/business-types-registry.svelte";
  import { pathToFeatureKey } from "$lib/config/business-types";
  import { merchantStore, featureForPath, type Feature } from "./merchant/_lib/merchant.svelte";
  import { pickVerticalText } from "$lib/config/merchant-vertical-config";
  import { sound } from "./merchant/_lib/sound.svelte";
  import { errorText } from "./merchant/_lib/format";
  import { page, navigating } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import { setupPortalViewTransition } from "$lib/utils/view-transition";
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Alert from "$lib/components/ui/alert/index.js";
  import { Separator } from "$lib/components/ui/separator/index.js";
  import { Avatar, AvatarFallback } from "$lib/components/ui/avatar/index.js";
  import { toast } from "svelte-sonner";
  import VerticalIcon from "$lib/components/shared/VerticalIcon.svelte";
  import PresenceAvatars from "$lib/components/shared/PresenceAvatars.svelte";
  import { presence } from "$lib/stores/presence.svelte";
  import {
    UtensilsCrossed,
    CookingPot,
    Menu as MenuIcon,
    Settings,
    Volume2,
    VolumeX,
    LogOut,
    Eye,
    Flame,
    ExternalLink,
    X,
    Headphones,
    ShoppingBag,
    BarChart3,
    Wallet,
    Package,
    Users,
    Tag,
    Star,
    ClipboardCheck,
    Sparkles,
    Bike,
    Store,
    PanelLeftClose,
    PanelLeftOpen,
    ArrowLeftRight,
    Video,
    Clock,
    Loader2,
    ArrowRight,
    ShieldAlert,
    PauseCircle,
    PlayCircle,
    Search,
    ChevronDown,
  } from "lucide-svelte";
  import { formatDateTimeInCountryTz } from "$lib/utils/country-time";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import PortalThemeSwitcher from "$lib/components/shared/portal-theme-switcher.svelte";
  import PortalSwitcher from "$lib/components/shared/PortalSwitcher.svelte";
  import NotificationBell from "$lib/components/shared/notification-bell.svelte";
  import MerchantNavbarCallBar from "$lib/components/merchant/MerchantNavbarCallBar.svelte";
  import PortalBackButton from "$lib/components/shared/portal-back-button.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import type { LayoutProps } from "./$types";
  import { auth } from "$lib/stores/auth.svelte";
  import { managedMerchant } from "$lib/stores/managed-merchant.svelte";
  import AdminStoreSwitcherBar from "$lib/components/merchant/AdminStoreSwitcherBar.svelte";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import { isPortalPath } from "$lib/utils/portal-paths";
  import MerchantSidebar from "$lib/components/merchant/merchant-sidebar.svelte";
  import { getMerchantMainNavItems, isMerchantPathAllowedForServices } from "$lib/components/merchant/merchant-nav";
  import PortalCommandSearch, { type CommandShortcut } from "$lib/components/shared/PortalCommandSearch.svelte";
  import { badgeCounts } from "$lib/stores/badge-counts.svelte";
  import PushPermissionPrompt from "$lib/components/shared/PushPermissionPrompt.svelte";
  import KaziCopilotWidget from "$lib/components/ai/KaziCopilotWidget.svelte";
  import GlobalBackgroundSeekPill from "$lib/components/sourcing/GlobalBackgroundSeekPill.svelte";

  let { children }: LayoutProps = $props();
  setupPortalViewTransition();

  let authChecked = $state(false);
  let roleRefreshTried = $state(false);
  let autoSwitchAttempted = $state(false);
  let switchingToMerchant = $state(false);
  // Merchant profile is fetched ONCE here and shared with every page through merchantStore.
  let merchantId = $derived(merchantStore.profile?.id ?? null);
  // The register page is public too: a visitor without an account (or any logged-in
  // partner opening a new store / phone number) must see the sign-up form.
  let isLoginPage = $derived(
    page.url.pathname === "/merchant/login" ||
      page.url.pathname === "/merchant/register" ||
      page.url.pathname.startsWith("/merchant/register/")
  );
  let isOnboardingPage = $derived(page.url.pathname.startsWith("/merchant/onboarding"));

  async function switchToMerchantPortal() {
    if (switchingToMerchant) return;
    switchingToMerchant = true;
    try {
      const res = await auth.switchRole("merchant");
      if (res.success) {
        toast.success(t('ui_switched_to_merchant_portal'));
        if (!page.url.pathname.startsWith("/merchant/onboarding")) {
          await loadRestaurantStatus();
        }
      } else {
        toast.error(res.error || (t('ui_could_not_switch_to_merchant_role')));
      }
    } finally {
      switchingToMerchant = false;
    }
  }

  function checkMerchantAuth(pathname = page.url.pathname) {
    if (typeof window === "undefined") return;
    const registerPage =
      pathname === "/merchant/register" || pathname.startsWith("/merchant/register/");
    const loginOnlyPage = pathname === "/merchant/login";
    const onboardingPage = pathname.startsWith("/merchant/onboarding");
    const loggedIn = auth.isLoggedIn;
    const merchant = auth.isMerchant;

    // Public register page MUST remain accessible even when logged in as merchant/partner
    if (registerPage) {
      authChecked = true;
      return;
    }

    if (loginOnlyPage) {
      if (loggedIn && (merchant || auth.hasApprovedRole("merchant"))) {
        goto("/merchant", { replaceState: true });
      }
      authChecked = true;
      return;
    }

    if (onboardingPage) {
      if (!loggedIn) {
        goto(`/merchant/login?redirect=${encodeURIComponent(pathname)}`, {
          replaceState: true,
        });
        return;
      }
      authChecked = true;
      return;
    }

    if (!loggedIn) {
      goto(`/merchant/login?redirect=${encodeURIComponent(pathname)}`, {
        replaceState: true,
      });
      authChecked = true;
    } else if (!merchant && auth.hasApprovedRole("merchant") && !autoSwitchAttempted) {
      // User holds an approved merchant role while currently on another active role (e.g. driver/customer)
      autoSwitchAttempted = true;
      switchingToMerchant = true;
      auth
        .switchRole("merchant")
        .then((res) => {
          if (res.success) {
            return loadRestaurantStatus();
          }
        })
        .finally(() => {
          switchingToMerchant = false;
          authChecked = true;
        });
    } else if (!merchant && !roleRefreshTried) {
      // The role saved in this browser can be older than the database: a merchant approved after
      // this session started still looks like a customer here. Ask the server once (this also
      // issues a fresh token with the new role) before showing the "apply" screen.
      roleRefreshTried = true;
      const fallbackTimer = setTimeout(() => {
        authChecked = true;
      }, 1000);
      auth
        .refreshProfile()
        .then(() => {
          if (!auth.isMerchant && auth.hasApprovedRole("merchant") && !autoSwitchAttempted) {
            autoSwitchAttempted = true;
            switchingToMerchant = true;
            return auth.switchRole("merchant").then((res) => {
              if (res.success) {
                return loadRestaurantStatus();
              }
            });
          }
        })
        .finally(() => {
          clearTimeout(fallbackTimer);
          switchingToMerchant = false;
          authChecked = true;
        });
    } else {
      authChecked = true;
      if (!onboardingPage && !merchantStore.loaded) {
        loadRestaurantStatus();
      }
    }
  }

  afterNavigate(({ to }) => {
    // The public sign-up pages follow the site theme; only real portal pages get the portal theme.
    if (isPortalPath(to?.url?.pathname ?? page.url.pathname)) portalTheme.apply();
    if (to?.url?.search && auth.canManageMerchantPanel) {
      if (managedMerchant.syncFromUrl(to.url.search)) {
        void merchantStore.load(true);
      }
    }
    if (to?.url?.pathname) {
      checkMerchantAuth(to.url.pathname);
    }
  });

  let merchantName = $derived(merchantStore.profile?.name ?? "");
  let isBusy = $derived(merchantStore.profile?.is_busy ?? false);
  let pausedUntil = $derived(merchantStore.profile?.paused_until ?? null);
  let nowTick = $state(Date.now());
  let pauseMenuOpen = $state(false);
  let soundAlerts = $derived(sound.enabled);
  let isTogglingBusy = $state(false);

  const pauseCountdown = $derived.by(() => {
    if (!pausedUntil) return null;
    const targetMs = new Date(pausedUntil).getTime();
    if (Number.isNaN(targetMs) || targetMs <= nowTick) return null;
    const mins = Math.max(1, Math.ceil((targetMs - nowTick) / 60000));
    const remLabel = mins >= 60 ? `${Math.floor(mins / 60)}h ${mins % 60}m` : `${mins}m`;
    const untilFormatted = formatDateTimeInCountryTz(pausedUntil);
    return { remLabel, untilFormatted };
  });

  const isPaused = $derived(Boolean(pauseCountdown));

  $effect(() => {
    if (!pausedUntil) return;
    nowTick = Date.now();
    const id = setInterval(() => {
      nowTick = Date.now();
    }, 15000);
    return () => clearInterval(id);
  });
  const roleLabel = $derived(
    ({
      owner: t("merchant_manager"),
      manager: t('manager'),
      cashier: t('cashier'),
      kitchen: merchantStore.terminology.opsStaffRoleLabel,
      pharmacist: 'Pharmacist',
      dispense: 'Dispenser',
      packer: 'Packer',
      waiter: 'Waiter',
      staff: t('staff'),
    } as Record<string, string>)[merchantStore.role] ?? t('staff'),
  );
  let mobileMenuOpen = $state(false);
  let commandSearchOpen = $state(false);
  let sidebarOpen = $state(true);
  let openSubmenu = $state<string | null>(null);

  let merchantInitials = $derived(
    (() => {
      const src = (merchantName || auth.user?.full_name || "M").trim();
      const parts = src.split(/\s+/).filter(Boolean);
      if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
      return src.slice(0, 2).toUpperCase();
    })(),
  );

  async function toggleSoundAlerts() {
    const on = await sound.toggle();
    toast.info(on ? t("sound_on") : t("sound_off"));
  }

  function toggleSidebar() {
    sidebarOpen = !sidebarOpen;
    if (typeof localStorage !== "undefined") {
      localStorage.setItem("kazi_portal_sidebar_open", String(sidebarOpen));
    }
  }

  const isBn = $derived(i18n.locale === 'bn' || i18n.isBangla);
  const isPharmacy = $derived(merchantStore.isPharmacy);

  const NAV_ITEMS = $derived(
    getMerchantMainNavItems(
      badgeCounts.counts.merchant_orders,
      badgeCounts.counts.merchant_withdrawal,
      merchantStore.merchant?.business_type,
      merchantStore.serviceSlugs,
    ).filter((i) => !i.feature || merchantStore.canAccess(i.feature)),
  );

  function isActive(href: string): boolean {
    if (href === "/merchant") {
      return (
        page.url.pathname === "/merchant" || page.url.pathname === "/merchant/"
      );
    }
    return page.url.pathname.startsWith(href);
  }

  async function loadRestaurantStatus() {
    if (!auth.isLoggedIn || isLoginPage || isOnboardingPage || !auth.isMerchant) return;
    await merchantStore.load();
  }

  // Staff role, vertical service-scope & admin feature-flag guard: block unauthorized,
  // wrong-vertical (e.g. Grocery accessing /merchant/kds or /merchant/floor-plan), or admin-disabled pages.
  $effect(() => {
    if (!authChecked || isLoginPage || isOnboardingPage || !merchantStore.loaded) return;
    const path = page.url.pathname;
    const feature = featureForPath(path);
    const basePath = "/" + path.split("?")[0].split("/").filter(Boolean).slice(0, 2).join("/");
    const featureKey = pathToFeatureKey(path) ?? pathToFeatureKey(basePath) ?? (feature ?? undefined);
    const disabledFeatures = merchantStore.merchant?.disabled_features ?? [];
    const enabledFeatures = merchantStore.merchant?.enabled_features ?? [];
    const isAdminDisabled =
      Boolean(featureKey) &&
      disabledFeatures.includes(featureKey!) &&
      !enabledFeatures.includes(featureKey!);
    const isServiceAllowed = isMerchantPathAllowedForServices(
      path,
      merchantStore.serviceSlugs,
      enabledFeatures,
      disabledFeatures,
    );
    untrack(() => {
      if (path !== "/merchant" && ((feature && !merchantStore.canAccess(feature)) || isAdminDisabled || !isServiceAllowed)) {
        toast.error(
          isAdminDisabled
            ? (t('ui_this_feature_is_currently_disabled_for_you'))
            : t('you_do_not_have_access_to_this_page'),
        );
        goto("/merchant", { replaceState: true });
      }
    });
  });

  async function applyBusyPreset(opts: {
    is_busy: boolean;
    pause_minutes?: number;
    pause_until_eod?: boolean;
    label: string;
  }) {
    const profile = merchantStore.profile;
    if (!profile) {
      toast.error(t('restaurant_data_is_still_loading'));
      return;
    }
    if (isTogglingBusy) return;
    pauseMenuOpen = false;
    try {
      isTogglingBusy = true;
      const payload: Record<string, unknown> = { is_busy: opts.is_busy };
      if (opts.pause_minutes) payload.pause_minutes = opts.pause_minutes;
      if (opts.pause_until_eod) payload.pause_until_eod = true;
      const res = await api.put<{ is_busy?: boolean; paused_until?: string | null }>(
        `/restaurants/${profile.id}/busy`,
        payload,
      );
      const nextBusy = res.data?.is_busy ?? opts.is_busy;
      const nextPausedUntil = res.data?.paused_until ?? null;
      merchantStore.patch({ is_busy: nextBusy, paused_until: nextPausedUntil });
      nowTick = Date.now();
      if (nextPausedUntil) {
        toast.warning(`Orders paused (${opts.label}) until ${formatDateTimeInCountryTz(nextPausedUntil)}`);
      } else if (nextBusy) {
        toast.warning(t('rush_mode_on_customers_will_see_a_busy_about_15_mi'));
      } else {
        toast.success(t('normal_mode_the_busy_badge_and_the_extra_15_minute'));
      }
    } catch (e) {
      toast.error(errorText(e, t('failed_to_update_status')));
    } finally {
      isTogglingBusy = false;
    }
  }

  function handleLogout() {
    merchantStore.reset();
    auth.logout();
    toast.success(
      t('signed_out_from_merchant_portal'),
    );
    goto("/merchant/login");
  }

  let activeHeaderMeta = $derived.by(() => {
    const p = page.url.pathname;
    const term = merchantStore.terminology;
    const vc = merchantStore.verticalConfig;
    if (p.startsWith("/merchant/kds")) {
      return {
        title: pickVerticalText(vc.orderLabels.boardTitle, isBn),
        subtitle: pickVerticalText(vc.orderLabels.boardSubtitle, isBn),
      };
    }
    if (p.startsWith("/merchant/menu/master-catalog")) {
      return { title: "Master Catalog", subtitle: "Browse & add pre-built products to your store" };
    }
    if (p.startsWith("/merchant/menu/categories")) {
      return { title: term.categoriesTitle, subtitle: "Organize your store sections and categories" };
    }
    if (p.startsWith("/merchant/menu") || p.startsWith("/merchant/inventory")) {
      return { title: term.catalogTitle, subtitle: term.catalogSubtitle };
    }
    if (p.startsWith("/merchant/deliveries")) {
      return { title: "Deliveries & Dispatch", subtitle: "Request couriers & track active store deliveries" };
    }
    if (p.startsWith("/merchant/reels")) {
      return { title: "Reels & Live", subtitle: "Short product videos & live shopping streams" };
    }
    if (p.startsWith("/merchant/reviews")) {
      return { title: "Customer Reviews", subtitle: "Ratings, feedback & AI sentiment insights" };
    }
    if (p.startsWith("/merchant/staff")) {
      return { title: "Team & Staff", subtitle: "Manage store staff roles & permissions" };
    }
    if (p.startsWith("/merchant/floor-plan") || p.startsWith("/merchant/floor-live")) {
      return { title: "Floor Plan & Tables", subtitle: "Dine-in tables, QR menus & live occupancy" };
    }
    if (p.startsWith("/merchant/global-shipping")) {
      return { title: "Global Shipping", subtitle: "Cross-border delivery destinations & rules" };
    }
    if (p.startsWith("/merchant/settings")) {
      return { title: "Store Settings", subtitle: "Manage store profile, hours, services & policies" };
    }
    if (p.startsWith("/merchant/payouts")) {
      return { title: "Payouts & Commission", subtitle: "Statements, settlements & commission rates" };
    }
    if (p.startsWith("/merchant/analytics")) {
      return { title: "Analytics & Insights", subtitle: "Sales trends, top items & store performance" };
    }
    if (p.startsWith("/merchant/orders")) {
      return { title: "Order History", subtitle: "Completed, cancelled & past store orders" };
    }
    return { title: term.portalTitle, subtitle: term.portalSubtitle };
  });

  onMount(() => {
    if (isPortalPath(page.url.pathname)) portalTheme.apply();
    if (auth.canManageMerchantPanel && typeof window !== "undefined") {
      const changed = managedMerchant.syncFromUrl(window.location.search);
      if (changed) {
        merchantStore.reset();
      }
    }
    businessTypeRegistry.load();
    checkMerchantAuth();
    if (typeof localStorage !== "undefined") {
      try {
        const saved = localStorage.getItem("kazi_portal_sidebar_open");
        if (saved === "false") sidebarOpen = false;
      } catch {}
    }
    const releaseSound = sound.retain();
    if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isMerchant) {
      loadRestaurantStatus();
    }

    const handleAccountSwitched = () => {
      merchantStore.reset();
      roleRefreshTried = false;
      autoSwitchAttempted = false;
      checkMerchantAuth(page.url.pathname);
      if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isMerchant) {
        loadRestaurantStatus();
      }
    };

    const handleRoleSwitched = () => {
      if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isMerchant) {
        merchantStore.load(true);
      } else if (!auth.isMerchant) {
        merchantStore.reset();
      }
    };

    window.addEventListener("kazi:account-switched", handleAccountSwitched);
    window.addEventListener("kazi:role-switched", handleRoleSwitched);

    return () => {
      releaseSound();
      window.removeEventListener("kazi:account-switched", handleAccountSwitched);
      window.removeEventListener("kazi:role-switched", handleRoleSwitched);
    };
  });
  $effect(() => {
    const pathname = page.url.pathname;
    const mid = merchantStore.profile?.id || "";
    if (!isLoginPage && auth.isLoggedIn && auth.isMerchant && mid) {
      presence.connect("merchant", mid);
      presence.setPresenceContext({ routeKey: pathname });
    }
  });

  onMount(() => {
    return () => {
      presence.disconnect();
    };
  });
</script>

<svelte:head>
  <title>{activeHeaderMeta.title} | {merchantName || t("app_name")}</title>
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
{:else if isOnboardingPage && !auth.isMerchant}
  <div class="min-h-screen bg-[#F8F9FD] text-foreground flex flex-col font-sans">
    <header class="h-16 bg-background border-b border-border/80 px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Store class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-foreground tracking-tight text-xs sm:text-sm truncate block">KAZI MERCHANT ONBOARDING</span>
          <span class="block text-[10px] text-muted-foreground font-medium truncate">Store Partner Onboarding</span>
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
{:else if !auth.isMerchant}
  <div class="min-h-screen bg-[#F8F9FD] text-foreground flex flex-col font-sans">
    <header class="h-16 bg-background border-b border-border/80 px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Store class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-foreground tracking-tight text-xs sm:text-sm truncate block">KAZI MERCHANT PORTAL</span>
          <span class="block text-[10px] text-muted-foreground font-medium truncate">{merchantStore.terminology.partnerRoleLabel} Portal</span>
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
      <div class="bg-background border border-border/80 rounded-3xl p-8 shadow-sm text-center space-y-5 w-full">
        <div class="w-16 h-16 rounded-2xl bg-amber-50 border border-amber-100 flex items-center justify-center mx-auto text-amber-600">
          <Store class="w-8 h-8" />
        </div>
        {#if auth.hasApprovedRole("merchant")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('ui_switch_to_merchant_portal')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('ui_your_account_has_approved_merchant_access_')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <button
              type="button"
              onclick={switchToMerchantPortal}
              disabled={switchingToMerchant}
              class="px-5 py-3 rounded-2xl bg-primary hover:bg-primary/90 text-white font-bold text-sm shadow-md shadow-primary/20 flex items-center justify-center gap-2 transition-all cursor-pointer disabled:opacity-60"
            >
              {#if switchingToMerchant}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{t('ui_switching')}</span>
              {:else}
                <Store class="w-4 h-4" />
                <span>{t('ui_switch_to_merchant_portal')}</span>
                <ArrowRight class="w-4 h-4" />
              {/if}
            </button>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-muted text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else if auth.hasPendingRole("merchant")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('ui_merchant_application_pending_approval')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('ui_your_merchant_partner_application_is_pendi')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <a
              href="/merchant/onboarding"
              class="px-5 py-3 rounded-2xl bg-amber-600 hover:bg-amber-700 text-white font-bold text-sm shadow-md shadow-amber-500/20 flex items-center justify-center gap-2 transition-all"
            >
              <Clock class="w-4 h-4" />
              <span>{t('ui_view_application_status')}</span>
            </a>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-muted text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight">
              {t('apply_to_become_a_merchant_partner')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground leading-relaxed">
              {t('you_are_currently_logged_in_as_a_customer_to_acces')}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <a
              href="/merchant/onboarding"
              class="px-5 py-3 rounded-2xl bg-amber-600 hover:bg-amber-700 text-white font-bold text-sm shadow-md shadow-amber-500/20 flex items-center justify-center gap-2 transition-all"
            >
              <Store class="w-4 h-4" />
              <span>{t('apply_to_become_a_merchant')}</span>
            </a>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-muted hover:bg-muted text-foreground font-bold text-sm flex items-center justify-center gap-2 transition-all"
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
    <!-- Desktop Sidebar (Admin Style with Search & Groups) -->
    <MerchantSidebar
      bind:openSubmenu
      {sidebarOpen}
      onToggleSidebar={toggleSidebar}
      onOpenSearch={() => (commandSearchOpen = true)}
    />

    <!-- Global Command Palette Search (Ctrl+K) -->
    <PortalCommandSearch
      portal="merchant"
      bind:open={commandSearchOpen}
      merchantId={merchantStore.merchant?.id || ""}
      shortcuts={getMerchantMainNavItems(
        0,
        0,
        merchantStore.merchant?.business_type,
        merchantStore.serviceSlugs
      ).flatMap((item): CommandShortcut[] => {
        if (item.submenu && item.submenu.length > 0) {
          return item.submenu.map((sub): CommandShortcut => ({
            label: sub.title,
            href: sub.href,
            group: item.title,
          }));
        }
        return item.href
          ? [{ label: item.title, href: item.href, group: "Merchant" }]
          : [];
      })}
    />

    <!-- Mobile Drawer Overlay -->
    {#if mobileMenuOpen}
      <div class="fixed inset-0 z-50 lg:hidden">
        <div
          class="fixed inset-0 bg-background/60 backdrop-blur-xs transition-opacity"
          onclick={() => (mobileMenuOpen = false)}
          role="button"
          tabindex="0"
          onkeydown={(e) => e.key === "Escape" && (mobileMenuOpen = false)}
        ></div>

        <div
          class="fixed inset-y-0 left-0 w-72 max-w-[85vw] bg-background shadow-2xl flex flex-col z-50"
        >
          <div
            class="h-18 flex items-center justify-between px-5 border-b border-border shrink-0"
          >
            <div class="flex items-center gap-3">
              <div
                class="w-10 h-10 rounded-2xl bg-gradient-to-br from-primary to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-primary/25 shrink-0"
              >
                <VerticalIcon key={merchantStore.terminology.iconKey} class="w-5 h-5" />
              </div>
              <span
                class="font-extrabold text-foreground text-[15px] tracking-tight"
                >{merchantStore.terminology.portalTitle}</span
              >
            </div>
            <Button
              variant="ghost"
              size="icon"
              class="w-8 h-8 rounded-lg text-muted-foreground hover:bg-muted cursor-pointer"
              onclick={() => (mobileMenuOpen = false)}
              aria-label={t('close_menu')}
            >
              <X class="w-4 h-4" />
            </Button>
          </div>

          <div class="flex-1 overflow-y-auto px-4 py-4 space-y-1.5 overscroll-contain">
            {#each NAV_ITEMS as item}
              {@const active = isActive(item.href)}
              <a
                href={item.href}
                onclick={() => (mobileMenuOpen = false)}
                class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-sm transition-all group {active
                  ? 'bg-primary text-white font-bold shadow-sm shadow-primary/25'
                  : 'text-foreground hover:bg-muted/80 font-semibold'}"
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

            <!-- Drawer Merchant Support & Language -->
            <div class="pt-3 pb-1 border-t border-border space-y-2">
              <a
                href="/merchant/support"
                onclick={() => (mobileMenuOpen = false)}
                class="w-full flex items-center justify-between p-2.5 rounded-xl bg-muted border border-border/80 text-xs font-bold text-foreground hover:text-primary hover:border-primary/40 transition-colors"
              >
                <div class="flex items-center gap-2">
                  <Headphones class="w-4 h-4 text-primary" />
                  <span>{t('admin_support')}</span>
                </div>
                <span class="text-[10px] text-muted-foreground font-mono">24/7</span>
              </a>

              <div class="flex items-center justify-between px-1">
                <span class="text-xs font-bold text-muted-foreground">{t('ui_language')}</span>
                <LanguageSwitcher variant="compact" />
              </div>
            </div>
          </div>

          <!-- Bottom Website View & Logout -->
          <div
            class="p-3.5 border-t border-border flex items-center justify-between text-sm shrink-0"
          >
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

    <!-- Main Content Area -->
    <div
      class="flex-1 flex flex-col min-h-screen min-w-0 transition-all duration-200 {sidebarOpen
        ? 'lg:pl-72'
        : 'lg:pl-20'}"
    >
      <AdminStoreSwitcherBar />

      <!-- Mobile Top Header -->
      <header
        class="lg:hidden h-14 bg-background border-b border-border/80 sticky top-0 z-20 flex items-center justify-between px-3 sm:px-4 shadow-2xs select-none gap-2"
      >
        <div class="flex items-center gap-2 shrink-0 min-w-0">
          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="w-8 h-8 rounded-xl border border-border/80 bg-muted text-muted-foreground hover:bg-muted flex items-center justify-center cursor-pointer shrink-0"
            aria-label={t('open_menu')}
          >
            <MenuIcon class="w-4 h-4" />
          </button>
          <PortalBackButton home="/merchant" compact />
          <a href="/merchant" class="flex items-center gap-1.5 shrink-0 group">
            <div
              class="w-8 h-8 rounded-xl bg-gradient-to-br from-primary to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-primary/25 shrink-0"
            >
              <VerticalIcon key={merchantStore.terminology.iconKey} class="w-4 h-4" />
            </div>
            <span
              class="hidden sm:inline text-xs font-black tracking-tight text-foreground uppercase shrink-0"
            >
              {merchantStore.terminology.portalShortBadge}
            </span>
          </a>
        </div>

        <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
          <!-- Merchant Support (in drawer on mobile, icon on sm+) -->
          <a
            href="/merchant/support"
            class="hidden sm:inline-flex w-8 h-8 rounded-full bg-primary text-white items-center justify-center shadow-sm shadow-primary/30 active:scale-95 transition-all cursor-pointer shrink-0"
            title={t("admin_support")}
            aria-label={t("admin_support")}
          >
            <Headphones class="w-4 h-4" />
          </a>

          <!-- Audio Alert Toggle -->
          <button
            type="button"
            onclick={toggleSoundAlerts}
            class="w-8 h-8 rounded-full bg-muted/90 text-foreground flex items-center justify-center hover:bg-muted active:scale-95 transition-all cursor-pointer shrink-0"
            title={t("sound_alerts")}
            aria-label={t("sound_alerts")}
            aria-pressed={soundAlerts}
          >
            {#if soundAlerts}
              <Volume2 class="w-4 h-4 text-emerald-600" />
            {:else}
              <VolumeX class="w-4 h-4 text-muted-foreground" />
            {/if}
          </button>

          <!-- Rush Hour / Timed Pause Toggle -->
          <div class="relative">
            <button
              type="button"
              onclick={() => (pauseMenuOpen = !pauseMenuOpen)}
              disabled={isTogglingBusy}
              aria-expanded={pauseMenuOpen}
              aria-label={t("rush_hour_mode")}
              class="h-8 px-2 rounded-full cursor-pointer disabled:opacity-60 {isPaused
                ? 'bg-rose-600 text-white shadow-xs shadow-rose-500/30'
                : isBusy
                  ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30'
                  : 'bg-muted/90 text-muted-foreground'} flex items-center justify-center gap-1 active:scale-95 transition-all shrink-0"
              title={pauseCountdown ? `Paused (${pauseCountdown.remLabel} left)` : t("rush_hour_mode")}
            >
              {#if isPaused}
                <PauseCircle class="w-4 h-4" />
                <span class="text-[10px] font-bold">{pauseCountdown?.remLabel}</span>
              {:else}
                <Flame class="w-4 h-4 {isBusy ? 'animate-pulse' : ''}" />
              {/if}
            </button>

            {#if pauseMenuOpen}
              <button
                type="button"
                aria-label="Close pause menu"
                class="fixed inset-0 z-40 cursor-default"
                onclick={() => (pauseMenuOpen = false)}
              ></button>
              <div class="absolute right-0 top-10 z-50 w-56 rounded-2xl border border-border bg-background shadow-xl p-2 space-y-1">
                {#if pauseCountdown}
                  <div class="px-2.5 py-1.5 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-[11px] font-bold text-rose-700 dark:text-rose-300">
                    Paused • {pauseCountdown.remLabel} left
                    <div class="text-[10px] font-normal opacity-80">Until {pauseCountdown.untilFormatted}</div>
                  </div>
                {/if}
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: false, label: 'Normal Pace' })} class="w-full text-left px-2.5 py-2 rounded-xl text-xs font-bold hover:bg-emerald-50 text-emerald-700 flex items-center gap-2 cursor-pointer">
                  <PlayCircle class="w-3.5 h-3.5" /> Normal Pace (Resume)
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, label: 'Busy (+15m ETA)' })} class="w-full text-left px-2.5 py-2 rounded-xl text-xs font-bold hover:bg-amber-50 text-amber-700 flex items-center gap-2 cursor-pointer">
                  <Flame class="w-3.5 h-3.5" /> Busy (+15m ETA)
                </button>
                <div class="border-t border-border my-1"></div>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 15, label: '15 min' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 15 min
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 30, label: '30 min' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 30 min
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 60, label: '1 hour' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 1 hour
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_until_eod: true, label: 'Rest of Today' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 text-rose-600 flex items-center gap-2 cursor-pointer">
                  <Clock class="w-3.5 h-3.5 text-rose-500" /> Pause Rest of Today
                </button>
              </div>
            {/if}
          </div>

          <MerchantNavbarCallBar />
          <button
            type="button"
            onclick={() => (commandSearchOpen = true)}
            class="w-8 h-8 rounded-full bg-muted/90 text-muted-foreground flex items-center justify-center hover:bg-muted active:scale-95 transition-all cursor-pointer shrink-0"
            title="{t('search')} (Ctrl+K)"
            aria-label={t("search")}
          >
            <Search class="w-4 h-4" />
          </button>
          <!-- Notifications Bell -->
          <NotificationBell
            size="compact"
            buttonClass="bg-muted/90 text-muted-foreground hover:bg-muted"
          />

          <!-- Language Switcher (compact on sm+) -->
          <div class="hidden sm:inline-flex items-center gap-1 shrink-0">
            <PortalThemeSwitcher variant="compact" />
            <LanguageSwitcher variant="compact" />
          </div>

          <!-- Merchant Avatar / Settings -->
          <a
            href="/merchant/settings"
            class="w-8 h-8 rounded-full bg-violet-100 text-primary font-black text-xs ring-2 ring-slate-100 flex items-center justify-center overflow-hidden cursor-pointer active:scale-95 transition-all shrink-0"
            title={merchantName || t("merchant_manager")}
          >
            {merchantInitials}
          </a>
        </div>
      </header>

      <!-- Desktop Top Sticky Navigation Bar -->
      <header
        class="hidden lg:flex h-16 bg-background border-b border-border/80 sticky top-0 z-30 px-4 xl:px-6 items-center justify-between gap-2 min-w-0 shadow-2xs"
      >
        <div class="flex items-center gap-2.5 min-w-0 flex-1">
          <button
            type="button"
            onclick={toggleSidebar}
            class="w-9 h-9 rounded-xl border border-border/80 bg-muted/80 hover:bg-muted text-muted-foreground hover:text-foreground flex items-center justify-center transition-colors cursor-pointer shrink-0"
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
          <PortalBackButton home="/merchant" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 min-w-0">
              <h1
                class="text-sm xl:text-base font-extrabold text-foreground dark:text-white tracking-tight truncate"
              >
                {activeHeaderMeta.title}
              </h1>
              <Badge
                class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold px-2 py-0.5 shrink-0"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1 animate-pulse"
                ></span>
                {t("active")}
              </Badge>
            </div>
            <p class="hidden xl:block text-[11px] text-muted-foreground truncate">
              {activeHeaderMeta.subtitle}
            </p>
          </div>
        </div>

        <!-- Right Action Controls -->
        <div class="flex items-center gap-1.5 xl:gap-2.5 shrink-0">
          <PresenceAvatars users={presence.allActiveOthers} showPopover={true} size="sm" />
          <div class="relative">
            <button
              type="button"
              onclick={() => (pauseMenuOpen = !pauseMenuOpen)}
              disabled={isTogglingBusy}
              aria-expanded={pauseMenuOpen}
              title={pauseCountdown ? `Orders paused until ${pauseCountdown.untilFormatted}` : t("rush_hour_mode")}
              aria-label={t("rush_hour_mode")}
              class="group/rush flex items-center gap-2 px-2 xl:px-3 py-1.5 rounded-xl border transition-all cursor-pointer select-none active:scale-[0.98] disabled:opacity-60 disabled:cursor-not-allowed {isPaused
                ? 'bg-rose-500/10 dark:bg-rose-500/15 border-rose-500/30 text-rose-900 dark:text-rose-200 shadow-xs'
                : isBusy
                  ? 'bg-amber-500/10 dark:bg-amber-500/15 border-amber-500/30 text-amber-900 dark:text-amber-200 shadow-xs shadow-amber-500/10'
                  : 'bg-muted hover:bg-muted/80/5 dark:hover:bg-background/10 border-border/80 dark:border-white/10 text-foreground'}"
            >
              <div
                class="w-7 h-7 rounded-lg flex items-center justify-center transition-colors {isPaused
                  ? 'bg-rose-600 text-white shadow-xs'
                  : isBusy
                    ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30'
                    : 'bg-muted/70/10 text-muted-foreground group-hover/rush:text-foreground dark:group-hover/rush:text-muted-foreground'}"
              >
                {#if isTogglingBusy}
                  <Loader2 class="w-3.5 h-3.5 animate-spin" />
                {:else if isPaused}
                  <PauseCircle class="w-3.5 h-3.5" />
                {:else}
                  <Flame class="w-3.5 h-3.5 {isBusy ? 'animate-pulse' : ''}" />
                {/if}
              </div>
              <div class="hidden xl:flex flex-col text-left">
                <span class="text-[11px] font-bold leading-tight">
                  {#if isPaused}
                    Paused • {pauseCountdown?.remLabel}
                  {:else}
                    {t("rush_hour_mode")}
                  {/if}
                </span>
                <span class="text-[9px] {isPaused ? 'text-rose-600 dark:text-rose-400 font-semibold' : isBusy ? 'text-amber-600 dark:text-amber-400 font-semibold' : 'text-muted-foreground'}">
                  {#if pauseCountdown}
                    Until {pauseCountdown.untilFormatted}
                  {:else if isBusy}
                    {t("rush_hour_active")}
                  {:else}
                    {t("normal_speed")}
                  {/if}
                </span>
              </div>
              <ChevronDown class="w-3.5 h-3.5 opacity-60 transition-transform {pauseMenuOpen ? 'rotate-180' : ''}" />
            </button>

            {#if pauseMenuOpen}
              <button
                type="button"
                aria-label="Close pause menu"
                class="fixed inset-0 z-40 cursor-default"
                onclick={() => (pauseMenuOpen = false)}
              ></button>
              <div class="absolute right-0 top-12 z-50 w-60 rounded-2xl border border-border bg-background shadow-xl p-2 space-y-1">
                {#if pauseCountdown}
                  <div class="px-2.5 py-1.5 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-[11px] font-bold text-rose-700 dark:text-rose-300">
                    Orders Paused • {pauseCountdown.remLabel} left
                    <div class="text-[10px] font-normal opacity-80">Resumes {pauseCountdown.untilFormatted}</div>
                  </div>
                {/if}
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: false, label: 'Normal Pace' })} class="w-full text-left px-2.5 py-2 rounded-xl text-xs font-bold hover:bg-emerald-50 dark:hover:bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 flex items-center gap-2 cursor-pointer">
                  <PlayCircle class="w-3.5 h-3.5" /> Normal Pace (Accepting)
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, label: 'Busy (+15m ETA)' })} class="w-full text-left px-2.5 py-2 rounded-xl text-xs font-bold hover:bg-amber-50 dark:hover:bg-amber-500/10 text-amber-700 dark:text-amber-400 flex items-center gap-2 cursor-pointer">
                  <Flame class="w-3.5 h-3.5" /> Busy (+15m ETA)
                </button>
                <div class="border-t border-border my-1"></div>
                <p class="px-2.5 pt-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground">Temporarily Pause Orders</p>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 15, label: '15 min' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 dark:hover:bg-rose-500/10 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 15 min
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 30, label: '30 min' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 dark:hover:bg-rose-500/10 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 30 min
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_minutes: 60, label: '1 hour' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 dark:hover:bg-rose-500/10 text-foreground flex items-center gap-2 cursor-pointer">
                  <PauseCircle class="w-3.5 h-3.5 text-rose-500" /> Pause 1 hour
                </button>
                <button type="button" onclick={() => void applyBusyPreset({ is_busy: true, pause_until_eod: true, label: 'Rest of Today' })} class="w-full text-left px-2.5 py-1.5 rounded-xl text-xs font-semibold hover:bg-rose-50 dark:hover:bg-rose-500/10 text-rose-600 dark:text-rose-400 flex items-center gap-2 cursor-pointer">
                  <Clock class="w-3.5 h-3.5 text-rose-500" /> Pause Rest of Today
                </button>
              </div>
            {/if}
          </div>

          <Button
            variant="outline"
            size="icon"
            class="w-9 h-9 rounded-xl border-border/80 text-muted-foreground hover:text-foreground hover:bg-muted"
            onclick={toggleSoundAlerts}
            title={t("sound_alerts")}
            aria-label={t("sound_alerts")}
            aria-pressed={soundAlerts}
          >
            {#if soundAlerts}
              <Volume2 class="w-4 h-4 text-emerald-600" />
            {:else}
              <VolumeX class="w-4 h-4 text-muted-foreground" />
            {/if}
          </Button>

          <Separator orientation="vertical" class="h-6 mx-0.5 bg-muted" />

          <MerchantNavbarCallBar />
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

          <PortalSwitcher currentPortal="merchant" />
          <PortalThemeSwitcher variant="segmented" />
          <LanguageSwitcher variant="pill" />

          <a
            href="/profile"
            title={merchantName || t("profile")}
            class="flex items-center gap-2 p-1 2xl:pl-1 2xl:pr-2 rounded-full hover:bg-muted transition-colors cursor-pointer shrink-0"
          >
            <Avatar class="w-8 h-8 border border-violet-100 shadow-xs">
              <AvatarFallback
                class="bg-violet-100 text-primary font-bold text-xs"
              >
                {merchantInitials}
              </AvatarFallback>
            </Avatar>
            <div class="hidden 2xl:flex flex-col text-left">
              <span class="text-xs font-bold text-foreground dark:text-white leading-none max-w-[120px] truncate"
                >{merchantName || merchantStore.terminology.portalTitle}</span
              >
              <span class="text-[10px] text-emerald-600 font-semibold mt-0.5"
                >{roleLabel}</span
              >
            </div>
          </a>
        </div>
      </header>

      <!-- Main Page Canvas -->
      <main
        style={navigating.to ? "view-transition-name: portal-main;" : undefined}
        class="flex-1 p-4 sm:p-6 lg:p-7 max-w-7xl w-full mx-auto space-y-6 pb-24 lg:pb-7 transition-opacity duration-150 {navigating.to ? 'opacity-65 pointer-events-none' : ''}"
      >
        {#if soundAlerts && sound.blocked}
          <button
            type="button"
            onclick={() => sound.unlock()}
            class="w-full flex items-center justify-center gap-2 min-h-12 rounded-2xl bg-amber-50 border border-amber-300 text-amber-900 text-sm font-bold cursor-pointer hover:bg-amber-100"
          >
            <Volume2 class="w-4 h-4" />
            {t('tap_here_to_enable_neworder_sound')}
          </button>
        {/if}
        {#if merchantStore.loaded && !merchantStore.profile}
          <div
            class="w-full flex items-center justify-between gap-3 p-3 rounded-2xl bg-rose-50 border border-rose-200 text-sm text-rose-700"
            role="alert"
          >
            <span>{t('could_not_load_your_store')}</span>
            <button type="button" class="underline font-bold cursor-pointer min-h-10" onclick={() => merchantStore.load(true)}>
              {t('pm_retry')}
            </button>
          </div>
        {/if}
        {#if merchantStore.isPending && !isOnboardingPage}
          <Alert.Root class="border-amber-300 bg-amber-50 text-amber-900">
            <ShieldAlert class="h-4 w-4" />
            <Alert.Title>
              {t('ui_view_only_mode_store_awaiting_approval')}
            </Alert.Title>
            <Alert.Description class="flex flex-wrap items-center justify-between gap-2">
              <span>
                {t('ui_you_can_look_around_but_opening_the_store_')}
              </span>
              <Button size="sm" onclick={() => goto('/merchant/onboarding')} class="gap-1.5 cursor-pointer">
                {t('ui_complete_verification')}
                <ArrowRight class="h-3.5 w-3.5" />
              </Button>
            </Alert.Description>
          </Alert.Root>
        {/if}
        {@render children()}
      </main>

      <!-- Push notification soft-prompt -->
      <PushPermissionPrompt role="Merchant" storageKey="kazi_merchant_push_dismissed" />

      <!-- Unified Merchant AI Copilot -->
      <KaziCopilotWidget portal="merchant" />
<GlobalBackgroundSeekPill portal="merchant" />

      <!-- Mobile Sticky Bottom Navigation Bar -->
      <nav
        class="lg:hidden fixed bottom-0 inset-x-0 bg-background/98 backdrop-blur-md border-t border-border/80 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-1 sm:px-3 pt-1.5 pb-[max(0.35rem,env(safe-area-inset-bottom))] flex flex-col select-none"
      >
        <div class="flex items-center justify-around w-full">
          <a
            href="/merchant"
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/merchant',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            {#if merchantStore.isFoodStore}
              <CookingPot
                class="w-5 h-5 {isActive('/merchant')
                  ? 'stroke-[2.5]'
                  : 'stroke-[1.75]'}"
              />
            {:else}
              <VerticalIcon key={merchantStore.terminology.iconKey} class="w-5 h-5" />
            {/if}
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{pickVerticalText(merchantStore.verticalConfig.orderLabels.mobileLiveNavLabel, isBn)}</span
            >
          </a>

          <a
            href="/merchant/orders"
            class="relative flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/merchant/orders',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            <ShoppingBag
              class="w-5 h-5 {isActive('/merchant/orders')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t("orders")}</span
            >
          </a>

          <a
            href="/merchant/menu"
            class="relative flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/merchant/menu',
            )
              ? 'text-primary'
              : 'text-muted-foreground hover:text-foreground'}"
          >
            {#if merchantStore.isFoodStore}
              <UtensilsCrossed
                class="w-5 h-5 {isActive('/merchant/menu')
                  ? 'stroke-[2.5]'
                  : 'stroke-[1.75]'}"
              />
            {:else}
              <Package
                class="w-5 h-5 {isActive('/merchant/menu')
                  ? 'stroke-[2.5]'
                  : 'stroke-[1.75]'}"
              />
            {/if}
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{merchantStore.isFoodStore ? t('menu') : merchantStore.terminology.itemPlural}</span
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
{/if}
