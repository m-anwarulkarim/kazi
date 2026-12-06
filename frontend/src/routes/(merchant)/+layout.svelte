<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { businessTypeRegistry } from "$lib/config/business-types-registry.svelte";
  import { pathToFeatureKey } from "$lib/config/business-types";
  import { merchantStore, featureForPath, type Feature } from "./merchant/_lib/merchant.svelte";
  import { sound } from "./merchant/_lib/sound.svelte";
  import { errorText } from "./merchant/_lib/format";
  import { page } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Alert from "$lib/components/ui/alert/index.js";
  import { Separator } from "$lib/components/ui/separator/index.js";
  import { Avatar, AvatarFallback } from "$lib/components/ui/avatar/index.js";
  import { toast } from "svelte-sonner";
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
  } from "lucide-svelte";
  import BottomLoader from "$lib/components/layout/bottom-loader.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import PortalThemeSwitcher from "$lib/components/shared/portal-theme-switcher.svelte";
  import NotificationBell from "$lib/components/shared/notification-bell.svelte";
  import MerchantNavbarCallBar from "$lib/components/merchant/MerchantNavbarCallBar.svelte";
  import RoleSwitcher from "$lib/components/auth/RoleSwitcher.svelte";
  import PortalBackButton from "$lib/components/shared/portal-back-button.svelte";
  import AccountSwitcher from "$lib/components/auth/AccountSwitcher.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import type { LayoutProps } from "./$types";
  import { auth } from "$lib/stores/auth.svelte";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import { isPortalPath } from "$lib/utils/portal-paths";
  import MerchantSidebar from "$lib/components/merchant/merchant-sidebar.svelte";
  import { getMerchantMainNavItems } from "$lib/components/merchant/merchant-nav";
  import { badgeCounts } from "$lib/stores/badge-counts.svelte";
  import PushPermissionPrompt from "$lib/components/shared/PushPermissionPrompt.svelte";

  let { children }: LayoutProps = $props();

  let authChecked = $state(false);
  let roleRefreshTried = false;
  let autoSwitchAttempted = false;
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
        toast.success(i18n.isBangla ? "মার্চেন্ট পোর্টালে পরিবর্তন করা হয়েছে" : "Switched to Merchant Portal");
        if (!page.url.pathname.startsWith("/merchant/onboarding")) {
          await loadRestaurantStatus();
        }
      } else {
        toast.error(res.error || (i18n.isBangla ? "মার্চেন্ট রোলে সুইচ করা যায়নি" : "Could not switch to Merchant role"));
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
    if (to?.url?.pathname) {
      checkMerchantAuth(to.url.pathname);
    }
  });

  let merchantName = $derived(merchantStore.profile?.name ?? "");
  let isBusy = $derived(merchantStore.profile?.is_busy ?? false);
  let soundAlerts = $derived(sound.enabled);
  let isTogglingBusy = $state(false);
  const roleLabel = $derived(
    {
      owner: t("merchant_manager"),
      manager: t('manager'),
      cashier: t('cashier'),
      kitchen: t('kitchen_staff'),
      staff: t('staff'),
    }[merchantStore.role],
  );
  let mobileMenuOpen = $state(false);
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
  const isPharmacy = $derived(merchantStore.merchant?.business_type === 'pharmacy');

  const NAV_ITEMS = $derived(
    getMerchantMainNavItems(
      badgeCounts.counts.merchant_orders,
      badgeCounts.counts.merchant_withdrawal,
      merchantStore.merchant?.business_type,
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

  // Staff role & admin feature-flag guard: block unauthorized or admin-disabled pages.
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
    untrack(() => {
      if (path !== "/merchant" && ((feature && !merchantStore.canAccess(feature)) || isAdminDisabled)) {
        toast.error(
          isAdminDisabled
            ? (isBn ? "এই ফিচারটি আপনার স্টোরের জন্য বন্ধ করা আছে" : "This feature is currently disabled for your store")
            : t('you_do_not_have_access_to_this_page'),
        );
        goto("/merchant", { replaceState: true });
      }
    });
  });

  async function toggleBusyMode() {
    const profile = merchantStore.profile;
    if (!profile) {
      toast.error(
        t('restaurant_data_is_still_loading'),
      );
      return;
    }
    if (isTogglingBusy) return;
    try {
      isTogglingBusy = true;
      const nextState = !profile.is_busy;
      await api.put(`/restaurants/${profile.id}/busy`, { is_busy: nextState });
      merchantStore.patch({ is_busy: nextState });
      if (nextState) {
        toast.warning(
          t('rush_mode_on_customers_will_see_a_busy_about_15_mi'),
        );
      } else {
        toast.success(
          t('normal_mode_the_busy_badge_and_the_extra_15_minute'),
        );
      }
    } catch (e) {
      toast.error(
        errorText(
          e,
          t('failed_to_update_status'),
        ),
      );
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

  onMount(() => {
    if (isPortalPath(page.url.pathname)) portalTheme.apply();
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
</script>

<svelte:head>
  <title>{isPharmacy ? (isBn ? 'ফার্মেসি অর্ডার কাউন্টার' : 'Pharmacy Order Counter') : t("merchant_kds")} | {t("app_name")}</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
</svelte:head>

{#if isLoginPage}
  {@render children()}
{:else if !authChecked}
  <div class="min-h-screen bg-[#F8F9FD] flex items-center justify-center">
    <div
      class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
    ></div>
  </div>
{:else if isOnboardingPage && !auth.isMerchant}
  <div class="min-h-screen bg-[#F8F9FD] text-slate-800 flex flex-col font-sans">
    <header class="h-16 bg-white border-b border-slate-200/80 px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Store class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-slate-900 tracking-tight text-xs sm:text-sm truncate block">KAZI MERCHANT ONBOARDING</span>
          <span class="block text-[10px] text-slate-500 font-medium truncate">{t('merchant_kitchen_partner_onboarding')}</span>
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
  <div class="min-h-screen bg-[#F8F9FD] text-slate-800 flex flex-col font-sans">
    <header class="h-16 bg-white border-b border-slate-200/80 px-3 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs gap-2">
      <a href="/" class="flex items-center gap-2.5 shrink-0 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-xs shrink-0">
          <Store class="w-5 h-5" />
        </div>
        <div class="min-w-0">
          <span class="font-black text-slate-900 tracking-tight text-xs sm:text-sm truncate block">KAZI MERCHANT PORTAL</span>
          <span class="block text-[10px] text-slate-500 font-medium truncate">{t('merchant_kitchen_partner_portal')}</span>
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
      <div class="bg-white border border-slate-200/80 rounded-3xl p-8 shadow-sm text-center space-y-5 w-full">
        <div class="w-16 h-16 rounded-2xl bg-amber-50 border border-amber-100 flex items-center justify-center mx-auto text-amber-600">
          <Store class="w-8 h-8" />
        </div>
        {#if auth.hasApprovedRole("merchant")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight">
              {i18n.isBangla ? "মার্চেন্ট পোর্টালে সুইচ করুন" : "Switch to Merchant Portal"}
            </h1>
            <p class="text-xs sm:text-sm text-slate-600 leading-relaxed">
              {i18n.isBangla
                ? "আপনার অ্যাকাউন্টে মার্চেন্ট রোল অনুমোদিত আছে। ১ ক্লিকে মার্চেন্ট ড্যাশবোর্ডে প্রবেশ করুন।"
                : "Your account has approved Merchant access. Switch your active role to open your store dashboard."}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <button
              type="button"
              onclick={switchToMerchantPortal}
              disabled={switchingToMerchant}
              class="px-5 py-3 rounded-2xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-sm shadow-md shadow-[#5B4DFF]/20 flex items-center justify-center gap-2 transition-all cursor-pointer disabled:opacity-60"
            >
              {#if switchingToMerchant}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{i18n.isBangla ? "সুইচ হচ্ছে..." : "Switching..."}</span>
              {:else}
                <Store class="w-4 h-4" />
                <span>{i18n.isBangla ? "মার্চেন্ট পোর্টালে সুইচ করুন" : "Switch to Merchant Portal"}</span>
                <ArrowRight class="w-4 h-4" />
              {/if}
            </button>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-slate-100 hover:bg-slate-200 text-slate-700 font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else if auth.hasPendingRole("merchant")}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight">
              {i18n.isBangla ? "মার্চেন্ট আবেদন পর্যালোচনাধীন" : "Merchant Application Pending Approval"}
            </h1>
            <p class="text-xs sm:text-sm text-slate-600 leading-relaxed">
              {i18n.isBangla
                ? "আপনার মার্চেন্ট আবেদনটি পর্যালোচনা করা হচ্ছে। ডকুমেন্ট ও স্ট্যাটাস দেখতে অনবোর্ডিংয়ে যান।"
                : "Your Merchant partner application is pending review. Check status or upload any missing documents in onboarding."}
            </p>
          </div>
          <div class="pt-2 flex flex-col sm:flex-row gap-3 justify-center">
            <a
              href="/merchant/onboarding"
              class="px-5 py-3 rounded-2xl bg-amber-600 hover:bg-amber-700 text-white font-bold text-sm shadow-md shadow-amber-500/20 flex items-center justify-center gap-2 transition-all"
            >
              <Clock class="w-4 h-4" />
              <span>{i18n.isBangla ? "আবেদনের স্ট্যাটাস দেখুন" : "View Application Status"}</span>
            </a>
            <a
              href="/"
              class="px-5 py-3 rounded-2xl bg-slate-100 hover:bg-slate-200 text-slate-700 font-bold text-sm flex items-center justify-center gap-2 transition-all"
            >
              <span>{t('back_to_home')}</span>
            </a>
          </div>
        {:else}
          <div class="space-y-2">
            <h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight">
              {t('apply_to_become_a_merchant_partner')}
            </h1>
            <p class="text-xs sm:text-sm text-slate-600 leading-relaxed">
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
              class="px-5 py-3 rounded-2xl bg-slate-100 hover:bg-slate-200 text-slate-700 font-bold text-sm flex items-center justify-center gap-2 transition-all"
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
    class="min-h-screen bg-[#F8F9FD] flex font-sans text-slate-800"
    data-portal-root="true"
  >
    <!-- Desktop Sidebar (Admin Style with Search & Groups) -->
    <MerchantSidebar
      bind:openSubmenu
      {sidebarOpen}
      onToggleSidebar={toggleSidebar}
    />

    <!-- Mobile Drawer Overlay -->
    {#if mobileMenuOpen}
      <div class="fixed inset-0 z-50 lg:hidden">
        <div
          class="fixed inset-0 bg-slate-900/60 backdrop-blur-xs transition-opacity"
          onclick={() => (mobileMenuOpen = false)}
          role="button"
          tabindex="0"
          onkeydown={(e) => e.key === "Escape" && (mobileMenuOpen = false)}
        ></div>

        <div
          class="fixed inset-y-0 left-0 w-72 max-w-[85vw] bg-white shadow-2xl flex flex-col z-50"
        >
          <div
            class="h-18 flex items-center justify-between px-5 border-b border-slate-100 shrink-0"
          >
            <div class="flex items-center gap-3">
              <div
                class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25 shrink-0"
              >
                <UtensilsCrossed class="w-5 h-5" />
              </div>
              <span
                class="font-extrabold text-slate-900 text-[15px] tracking-tight"
                >{isPharmacy ? (isBn ? 'ফার্মেসি পোর্টাল' : 'Pharmacy Portal') : t("merchant_kds")}</span
              >
            </div>
            <Button
              variant="ghost"
              size="icon"
              class="w-8 h-8 rounded-lg text-slate-500 hover:bg-slate-100 cursor-pointer"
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
                  ? 'bg-[#5B4DFF] text-white font-bold shadow-sm shadow-[#5B4DFF]/25'
                  : 'text-slate-700 hover:bg-slate-100/80 font-semibold'}"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <item.icon
                    class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
                      ? 'text-white'
                      : 'text-slate-500'}"
                  />
                  <span class="truncate">{item.title}</span>
                </div>
                {#if item.badge}
                  <span
                    class="min-w-[22px] h-[20px] px-2 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {active
                      ? 'bg-white/20 text-white'
                      : 'bg-[#ECEAFE] text-[#5B4DFF]'}"
                  >
                    {item.badge}
                  </span>
                {/if}
              </a>
            {/each}

            <!-- Drawer Merchant Support & Language -->
            <div class="pt-3 pb-1 border-t border-slate-100 space-y-2">
              <button
                type="button"
                onclick={() =>
                  toast.info(
                    t('merchant_helpline_16216'),
                  )}
                class="w-full flex items-center justify-between p-2.5 rounded-xl bg-slate-50 border border-slate-200/80 text-xs font-bold text-slate-700 hover:text-[#5B4DFF] hover:border-[#5B4DFF]/40 transition-colors"
              >
                <div class="flex items-center gap-2">
                  <Headphones class="w-4 h-4 text-[#5B4DFF]" />
                  <span>{t('admin_support')} (16216)</span>
                </div>
                <span class="text-[10px] text-slate-400 font-mono">24/7</span>
              </button>

              <div class="flex items-center justify-between px-1">
                <span class="text-xs font-bold text-slate-500">{i18n.isBangla ? 'ভাষা / Language' : 'Language'}</span>
                <LanguageSwitcher variant="compact" />
              </div>

              <div class="pt-2 space-y-2">
                <RoleSwitcher onNavigate={() => (mobileMenuOpen = false)} />
                <AccountSwitcher onSwitched={() => (mobileMenuOpen = false)} />
              </div>
            </div>
          </div>

          <!-- Bottom Website View & Logout -->
          <div
            class="p-3.5 border-t border-slate-100 flex items-center justify-between text-sm shrink-0"
          >
            <a
              href="/"
              target="_blank"
              class="flex items-center gap-2 text-slate-700 hover:text-[#5B4DFF] px-3 py-2 rounded-xl hover:bg-slate-100 transition-colors font-semibold"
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
      <!-- Mobile Top Header -->
      <header
        class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-3 sm:px-4 shadow-2xs select-none gap-2"
      >
        <div class="flex items-center gap-2 shrink-0 min-w-0">
          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="w-8 h-8 rounded-xl border border-slate-200/80 bg-slate-50 text-slate-600 hover:bg-slate-100 flex items-center justify-center cursor-pointer shrink-0"
            aria-label={t('open_menu')}
          >
            <MenuIcon class="w-4 h-4" />
          </button>
          <PortalBackButton home="/merchant" compact />
          <a href="/merchant" class="flex items-center gap-1.5 shrink-0 group">
            <div
              class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25 shrink-0"
            >
              <UtensilsCrossed class="w-4 h-4" />
            </div>
            <span
              class="text-xs font-black tracking-tight text-slate-900 uppercase shrink-0"
            >
              {isPharmacy ? 'KAZI PHM' : 'KAZI KDS'}
            </span>
          </a>
        </div>

        <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
          <!-- Merchant Helpline Support (in drawer on mobile, icon on sm+) -->
          <button
            type="button"
            onclick={() =>
              toast.info(
                t('merchant_helpline_16216'),
              )}
            class="hidden sm:inline-flex w-8 h-8 rounded-full bg-[#5B4DFF] text-white items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all cursor-pointer shrink-0"
            title={t("admin_support")}
            aria-label={t("admin_support")}
          >
            <Headphones class="w-4 h-4" />
          </button>

          <!-- Audio Alert Toggle -->
          <button
            type="button"
            onclick={toggleSoundAlerts}
            class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-700 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all cursor-pointer shrink-0"
            title={t("sound_alerts")}
            aria-label={t("sound_alerts")}
            aria-pressed={soundAlerts}
          >
            {#if soundAlerts}
              <Volume2 class="w-4 h-4 text-emerald-600" />
            {:else}
              <VolumeX class="w-4 h-4 text-slate-400" />
            {/if}
          </button>

          <!-- Rush Hour / Busy Mode Toggle -->
          <button
            type="button"
            onclick={toggleBusyMode}
            disabled={isTogglingBusy}
            aria-pressed={isBusy}
            aria-label={t("rush_hour_mode")}
            class="w-8 h-8 rounded-full cursor-pointer disabled:opacity-60 {isBusy
              ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30'
              : 'bg-slate-100/90 text-slate-600'} flex items-center justify-center active:scale-95 transition-all shrink-0"
            title={t("rush_hour_mode")}
          >
            <Flame class="w-4 h-4 {isBusy ? 'animate-pulse' : ''}" />
          </button>

          <MerchantNavbarCallBar />
          <!-- Notifications Bell -->
          <NotificationBell
            size="compact"
            buttonClass="bg-slate-100/90 text-slate-600 hover:bg-slate-200"
          />

          <!-- Language Switcher (compact on xs+) -->
          <div class="hidden xs:inline-flex shrink-0">
            <PortalThemeSwitcher variant="compact" />
            <LanguageSwitcher variant="compact" />
          </div>

          <!-- Merchant Avatar / Settings -->
          <a
            href="/merchant/settings"
            class="w-8 h-8 rounded-full bg-violet-100 text-[#5B4DFF] font-black text-xs ring-2 ring-slate-100 flex items-center justify-center overflow-hidden cursor-pointer active:scale-95 transition-all shrink-0"
            title={merchantName || t("merchant_manager")}
          >
            {merchantInitials}
          </a>
        </div>
      </header>

      <!-- Desktop Top Sticky Navigation Bar -->
      <header
        class="hidden lg:flex h-16 bg-white/95 backdrop-blur-md border-b border-slate-200/80 sticky top-0 z-20 px-6 lg:px-8 items-center justify-between shadow-2xs"
      >
        <div class="flex items-center gap-3">
          <button
            type="button"
            onclick={toggleSidebar}
            class="w-9 h-9 rounded-xl border border-slate-200/80 bg-slate-50/80 hover:bg-slate-100 text-slate-600 hover:text-slate-900 flex items-center justify-center transition-colors cursor-pointer shrink-0"
            title={sidebarOpen
              ? t('hide_sidebar')
              : t('open_sidebar')}
            aria-label={sidebarOpen ? "Hide sidebar" : "Open sidebar"}
          >
            {#if sidebarOpen}
              <PanelLeftClose class="w-4 h-4" />
            {:else}
              <PanelLeftOpen class="w-4 h-4 text-[#5B4DFF]" />
            {/if}
          </button>
          <PortalBackButton home="/merchant" />
          <div>
            <div class="flex items-center gap-2">
              <h1
                class="text-base font-extrabold text-slate-900 tracking-tight"
              >
                {isPharmacy ? (isBn ? 'ফার্মেসি অর্ডার কাউন্টার' : 'Pharmacy Order Counter') : t("kitchen_display_system")}
              </h1>
              <Badge
                class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold px-2 py-0.5"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1 animate-pulse"
                ></span>
                {t("active")}
              </Badge>
            </div>
            <p class="text-[11px] text-slate-500">
              {isPharmacy ? (isBn ? 'লাইভ প্রেসক্রিপশন ও ওষুধ অর্ডার পরিচালনা করুন' : 'Manage live prescription & medicine orders') : t("kds_subtitle")}
            </p>
          </div>
        </div>

        <!-- Right Action Controls -->
        <div class="flex items-center gap-2.5">
          <button
            type="button"
            onclick={toggleBusyMode}
            disabled={isTogglingBusy}
            aria-pressed={isBusy}
            title={t("rush_hour_mode")}
            aria-label={t("rush_hour_mode")}
            class="group/rush flex items-center gap-2.5 px-3 py-1.5 rounded-xl border transition-all cursor-pointer select-none active:scale-[0.98] disabled:opacity-60 disabled:cursor-not-allowed {isBusy
              ? 'bg-amber-500/10 dark:bg-amber-500/15 border-amber-500/30 text-amber-900 dark:text-amber-200 shadow-xs shadow-amber-500/10'
              : 'bg-slate-50 hover:bg-slate-100/80 dark:bg-white/5 dark:hover:bg-white/10 border-slate-200/80 dark:border-white/10 text-slate-700 dark:text-slate-300'}"
          >
            <div
              class="w-7 h-7 rounded-lg flex items-center justify-center transition-colors {isBusy
                ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30'
                : 'bg-slate-200/70 dark:bg-white/10 text-slate-500 dark:text-slate-400 group-hover/rush:text-slate-700 dark:group-hover/rush:text-slate-200'}"
            >
              {#if isTogglingBusy}
                <Loader2 class="w-3.5 h-3.5 animate-spin" />
              {:else}
                <Flame
                  class="w-3.5 h-3.5 {isBusy ? 'animate-pulse' : ''}"
                />
              {/if}
            </div>
            <div class="flex flex-col text-left">
              <span class="text-[11px] font-bold leading-tight"
                >{t("rush_hour_mode")}</span
              >
              <span class="text-[9px] {isBusy ? 'text-amber-600 dark:text-amber-400 font-semibold' : 'text-slate-400 dark:text-slate-500'}"
                >{isBusy ? t("rush_hour_active") : t("normal_speed")}</span
              >
            </div>
            <div
              class="relative inline-flex h-5 w-9 shrink-0 items-center rounded-full p-0.5 transition-colors {isBusy
                ? 'bg-amber-500'
                : 'bg-slate-300 dark:bg-slate-700'}"
            >
              <span
                class="inline-flex items-center justify-center h-4 w-4 rounded-full bg-white text-[9px] shadow-xs transition-transform {isBusy
                  ? 'translate-x-4 text-amber-600'
                  : 'translate-x-0 text-slate-400'}"
              >
                <Flame class="w-2.5 h-2.5 {isBusy ? 'fill-amber-500 text-amber-500' : ''}" />
              </span>
            </div>
          </button>

          <Button
            variant="outline"
            size="icon"
            class="w-9 h-9 rounded-xl border-slate-200/80 text-slate-600 hover:text-slate-900 hover:bg-slate-50"
            onclick={toggleSoundAlerts}
            title={t("sound_alerts")}
            aria-label={t("sound_alerts")}
            aria-pressed={soundAlerts}
          >
            {#if soundAlerts}
              <Volume2 class="w-4 h-4 text-emerald-600" />
            {:else}
              <VolumeX class="w-4 h-4 text-slate-400" />
            {/if}
          </Button>

          <Separator orientation="vertical" class="h-6 mx-0.5 bg-slate-200" />

          <MerchantNavbarCallBar />
          <NotificationBell />

          <PortalThemeSwitcher variant="segmented" />
          <LanguageSwitcher variant="pill" />

          <div class="flex items-center gap-2.5 pl-1">
            <Avatar class="w-8 h-8 border border-violet-100 shadow-xs">
              <AvatarFallback
                class="bg-violet-100 text-[#5B4DFF] font-bold text-xs"
              >
                {merchantInitials}
              </AvatarFallback>
            </Avatar>
            <div class="flex flex-col text-left">
              <span class="text-xs font-bold text-slate-900 leading-none"
                >{merchantName || (isPharmacy ? (isBn ? 'ফার্মেসি পোর্টাল' : 'Pharmacy Portal') : t("merchant_kds"))}</span
              >
              <span class="text-[10px] text-emerald-600 font-semibold mt-0.5"
                >{roleLabel}</span
              >
            </div>
          </div>
        </div>
      </header>

      <!-- Main Page Canvas -->
      <main
        class="flex-1 p-4 sm:p-6 lg:p-7 max-w-7xl w-full mx-auto space-y-6 pb-24 lg:pb-7"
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
              {i18n.isBangla ? 'ভিউ-অনলি মোড: স্টোর অনুমোদনের অপেক্ষায়' : 'View-only mode: store awaiting approval'}
            </Alert.Title>
            <Alert.Description class="flex flex-wrap items-center justify-between gap-2">
              <span>
                {i18n.isBangla
                  ? 'আপনি সবকিছু দেখতে পারবেন, কিন্তু অনুমোদনের আগে স্টোর চালু বা মেনু/অর্ডার পরিবর্তন করা যাবে না।'
                  : 'You can look around, but opening the store or changing menu/orders is locked until you are approved.'}
              </span>
              <Button size="sm" onclick={() => goto('/merchant/onboarding')} class="gap-1.5 cursor-pointer">
                {i18n.isBangla ? 'ভেরিফিকেশন সম্পন্ন করুন' : 'Complete verification'}
                <ArrowRight class="h-3.5 w-3.5" />
              </Button>
            </Alert.Description>
          </Alert.Root>
        {/if}
        {@render children()}
      </main>

      <!-- Push notification soft-prompt -->
      <PushPermissionPrompt role="মার্চেন্ট" storageKey="kazi_merchant_push_dismissed" />

      <!-- Mobile Sticky Bottom Navigation Bar -->
      <nav
        class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/80 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-1 sm:px-3 pt-1.5 pb-[max(0.35rem,env(safe-area-inset-bottom))] flex flex-col select-none"
      >
        <div class="flex items-center justify-around w-full">
          <a
            href="/merchant"
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/merchant',
            )
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <CookingPot
              class="w-5 h-5 {isActive('/merchant')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t('live_kds')}</span
            >
          </a>

          <a
            href="/merchant/orders"
            class="relative flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {isActive(
              '/merchant/orders',
            )
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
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
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <UtensilsCrossed
              class="w-5 h-5 {isActive('/merchant/menu')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t('menu')}</span
            >
          </a>

          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="flex-1 min-w-0 flex flex-col items-center justify-center py-1 px-1 rounded-xl transition-all {mobileMenuOpen
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'} cursor-pointer"
          >
            <MenuIcon class="w-5 h-5 stroke-[1.75]" />
            <span class="text-[10px] font-bold mt-1 tracking-tight truncate max-w-[68px] text-center"
              >{t('more')}</span
            >
          </button>
        </div>
        <BottomLoader />
      </nav>
    </div>
  </div>
{/if}
