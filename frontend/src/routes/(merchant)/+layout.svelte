<script lang="ts">
  import { onMount } from "svelte";
  import { merchantStore, featureForPath, type Feature } from "./merchant/_lib/merchant.svelte";
  import { sound } from "./merchant/_lib/sound.svelte";
  import { errorText } from "./merchant/_lib/format";
  import { page } from "$app/state";
  import { goto, afterNavigate } from "$app/navigation";
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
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
  } from "lucide-svelte";
  import BottomLoader from "$lib/components/layout/bottom-loader.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import type { LayoutProps } from "./$types";
  import { auth } from "$lib/stores/auth.svelte";
  import { setMode } from "mode-watcher";

  let { children }: LayoutProps = $props();

  let authChecked = $state(false);
  // Merchant profile is fetched ONCE here and shared with every page through merchantStore.
  let merchantId = $derived(merchantStore.profile?.id ?? null);
  let isLoginPage = $derived(page.url.pathname === "/merchant/login");
  let isOnboardingPage = $derived(page.url.pathname.startsWith("/merchant/onboarding"));

  function enforceMerchantLightTheme() {
    if (typeof document !== "undefined") {
      document.documentElement.classList.remove("dark");
      document.documentElement.removeAttribute("data-public-theme");
      document.documentElement.setAttribute("data-portal", "true");
      document.documentElement.setAttribute("data-theme", "light");
      try {
        setMode("light");
        localStorage.setItem("mode-watcher-mode", "light");
      } catch {}
    }
  }

  function checkMerchantAuth(pathname = page.url.pathname) {
    if (typeof window === "undefined") return;
    const loginPage = pathname === "/merchant/login";
    const onboardingPage = pathname.startsWith("/merchant/onboarding");
    const loggedIn = auth.isLoggedIn;
    const merchant = auth.isMerchant;

    if (loginPage) {
      if (loggedIn && merchant) {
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
    } else if (!merchant) {
      toast.error(
        i18n.isBangla ? "মার্চেন্ট অ্যাক্সেস নেই" : "Merchant access required",
      );
      goto("/merchant/login", { replaceState: true });
    } else {
      authChecked = true;
    }
  }

  afterNavigate(({ to }) => {
    enforceMerchantLightTheme();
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
      manager: i18n.isBangla ? "ম্যানেজার" : "Manager",
      cashier: i18n.isBangla ? "ক্যাশিয়ার" : "Cashier",
      kitchen: i18n.isBangla ? "কিচেন স্টাফ" : "Kitchen staff",
      staff: i18n.isBangla ? "স্টাফ" : "Staff",
    }[merchantStore.role],
  );
  let mobileMenuOpen = $state(false);
  let sidebarOpen = $state(true);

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

  const ALL_NAV_ITEMS = $derived([
    {
      title: i18n.isBangla ? "লাইভ কিচেন" : "Live KDS",
      href: "/merchant",
      feature: "dashboard" as Feature,
      icon: CookingPot,
      badge: i18n.isBangla ? "লাইভ" : "Live",
    },
    {
      title: i18n.isBangla ? "কানবান কিচেন বোর্ড" : "Kanban KDS",
      href: "/merchant/kds",
      feature: "kds" as Feature,
      icon: CookingPot,
      badge: "KDS",
    },
    {
      title: i18n.isBangla ? "অর্ডার হিস্টোরি" : "Order History",
      href: "/merchant/orders",
      feature: "orders" as Feature,
      icon: ShoppingBag,
      badge: "",
    },
    {
      title: i18n.isBangla ? "রাইডার বুক করুন" : "Book KAZI Rider",
      href: "/merchant/book-rider",
      feature: "book_rider" as Feature,
      icon: Bike,
      badge: i18n.isBangla ? "এক্সপ্রেস" : "Express",
    },
    {
      title: i18n.isBangla ? "মেনু ও স্টক" : "Menu & Stock",
      href: "/merchant/menu",
      feature: "menu" as Feature,
      icon: UtensilsCrossed,
      badge: i18n.isBangla ? "সক্রিয়" : "Active",
    },
    {
      title: i18n.isBangla ? "অ্যানালিটিক্স" : "Analytics",
      href: "/merchant/analytics",
      feature: "analytics" as Feature,
      icon: BarChart3,
      badge: "",
    },
    {
      title: i18n.isBangla ? "স্পন্সরড অ্যাডস" : "Sponsored Ads",
      href: "/merchant/ads",
      feature: "ads" as Feature,
      icon: Tag,
      badge: "ROAS",
    },
    {
      title: i18n.isBangla ? "এআই কো-পাইলট" : "AI Copilot",
      href: "/merchant/ai-copilot",
      feature: "copilot" as Feature,
      icon: Sparkles,
      badge: "AI",
    },
    {
      title: i18n.isBangla ? "পেআউট" : "Payouts",
      href: "/merchant/payouts",
      feature: "payouts" as Feature,
      icon: Wallet,
      badge: "",
    },
    {
      title: i18n.isBangla ? "ইনভেন্টরি" : "Inventory",
      href: "/merchant/inventory",
      feature: "inventory" as Feature,
      icon: Package,
      badge: "",
    },
    {
      title: i18n.isBangla ? "প্রমোশন" : "Promotions",
      href: "/merchant/promotions",
      feature: "promotions" as Feature,
      icon: Tag,
      badge: "",
    },
    {
      title: i18n.isBangla ? "রিভিউ" : "Reviews",
      href: "/merchant/reviews",
      feature: "reviews" as Feature,
      icon: Star,
      badge: "",
    },
    {
      title: i18n.isBangla ? "স্টাফ" : "Staff",
      href: "/merchant/staff",
      feature: "staff" as Feature,
      icon: Users,
      badge: "",
    },
    {
      title: i18n.isBangla ? "অনবোর্ডিং" : "Onboarding",
      href: "/merchant/onboarding",
      feature: "onboarding" as Feature,
      icon: ClipboardCheck,
      badge: "",
    },
    {
      title: i18n.isBangla ? "স্টোর সেটিংস" : "Store Settings",
      href: "/merchant/settings",
      feature: "settings" as Feature,
      icon: Settings,
      badge: "",
    },
    {
      title: i18n.isBangla ? "পার্টনার সাপোর্ট" : "Partner Support",
      href: "/merchant/support",
      feature: "support" as Feature,
      icon: ClipboardCheck,
      badge: "",
    },
  ]);

  const NAV_ITEMS = $derived(
    ALL_NAV_ITEMS.filter((i) => merchantStore.canAccess(i.feature)),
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

  // Staff role guard: send e.g. kitchen staff away from pages they may not use.
  $effect(() => {
    if (!authChecked || isLoginPage || isOnboardingPage || !merchantStore.loaded) return;
    const feature = featureForPath(page.url.pathname);
    if (feature && !merchantStore.canAccess(feature)) {
      toast.error(
        i18n.isBangla
          ? "এই পেজ দেখার অনুমতি আপনার নেই"
          : "You do not have access to this page",
      );
      goto("/merchant", { replaceState: true });
    }
  });

  async function toggleBusyMode() {
    const profile = merchantStore.profile;
    if (!profile) {
      toast.error(
        i18n.isBangla
          ? "রেস্তোরাঁর তথ্য এখনো লোড হয়নি"
          : "Restaurant data is still loading",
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
          i18n.isBangla
            ? "রাশ মোড চালু: গ্রাহকরা আপনার স্টোরে “প্রায় +১৫ মিনিট” ব্যস্ততার ব্যাজ দেখবেন এবং ডেলিভারি সময় ১৫ মিনিট বেশি দেখাবে।"
            : "Rush mode ON: customers will see a “Busy — about +15 min” badge on your store and delivery estimates get 15 extra minutes.",
        );
      } else {
        toast.success(
          i18n.isBangla
            ? "স্বাভাবিক মোড: ব্যস্ততার ব্যাজ ও অতিরিক্ত ১৫ মিনিট সরানো হয়েছে"
            : "Normal mode: the busy badge and the extra 15 minutes are removed",
        );
      }
    } catch (e) {
      toast.error(
        errorText(
          e,
          i18n.isBangla
            ? "স্ট্যাটাস আপডেট করতে সমস্যা হয়েছে"
            : "Failed to update status",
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
      i18n.isBangla
        ? "সফলভাবে কিচেন পোর্টাল থেকে লগআউট হয়েছে"
        : "Signed out from Merchant Portal",
    );
    goto("/merchant/login");
  }

  onMount(() => {
    enforceMerchantLightTheme();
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
    return releaseSound;
  });
</script>

<svelte:head>
  <title>{t("merchant_kds")} | {t("app_name")}</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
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
{:else if isOnboardingPage && !auth.isMerchant}
  <div class="min-h-screen bg-[#F8F9FD] text-slate-800 flex flex-col font-sans">
    <header class="h-16 bg-white border-b border-slate-200/80 px-4 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs">
      <a href="/" class="flex items-center gap-2.5">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center text-white shadow-xs">
          <Store class="w-5 h-5" />
        </div>
        <div>
          <span class="font-black text-slate-900 tracking-tight text-sm">KAZI MERCHANT ONBOARDING</span>
          <span class="block text-[10px] text-slate-500 font-medium">{i18n.isBangla ? 'রেস্তোরাঁ ও কিচেন পার্টনার আবেদন পোর্টাল' : 'Merchant & Kitchen Partner Onboarding'}</span>
        </div>
      </a>
      <div class="flex items-center gap-3">
        <LanguageSwitcher />
        <Button variant="ghost" size="sm" onclick={handleLogout} class="text-xs text-rose-600 hover:text-rose-700 hover:bg-rose-50 rounded-xl cursor-pointer">
          <LogOut class="w-3.5 h-3.5 mr-1.5" />
          {i18n.isBangla ? 'লগআউট' : 'Logout'}
        </Button>
      </div>
    </header>
    <main class="max-w-5xl mx-auto w-full p-4 sm:p-6 lg:p-8 flex-1">
      {@render children()}
    </main>
  </div>
{:else}
  <div
    class="min-h-screen bg-[#F8F9FD] flex font-sans text-slate-800"
    data-portal-root="true"
  >
    <!-- Desktop Sidebar (Unified Mini Icon-Rail <-> Full Design across Admin, Merchant & Rider) -->
    <aside
      class="hidden lg:flex flex-col bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-xs select-none transition-all duration-200 ease-out {sidebarOpen
        ? 'w-72'
        : 'w-20'}"
    >
      <!-- Brand Header -->
      <div
        class="h-18 flex items-center {sidebarOpen
          ? 'justify-between px-5'
          : 'justify-center px-2'} border-b border-slate-100 shrink-0"
      >
        <a
          href="/merchant"
          class="flex items-center gap-3 min-w-0"
          title={t("merchant_kds")}
        >
          <div
            class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25 shrink-0"
          >
            <UtensilsCrossed class="w-5 h-5" />
          </div>
          {#if sidebarOpen}
            <div class="flex flex-col min-w-0">
              <span
                class="font-extrabold text-slate-900 tracking-tight text-[15px] leading-tight truncate"
              >
                {t("merchant_kds")}
              </span>
              <span
                class="text-[11px] text-slate-400 font-medium truncate max-w-[140px] mt-0.5"
              >
                {t("kitchen_display_system")}
              </span>
            </div>
          {/if}
        </a>
        {#if sidebarOpen}
          <Badge
            class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold px-2 py-0.5 shrink-0"
          >
            <span
              class="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1 animate-pulse"
            ></span>
            {t("active")}
          </Badge>
        {/if}
      </div>

      <!-- Navigation Items -->
      <div
        class="flex-1 overflow-y-auto {sidebarOpen
          ? 'px-4 py-4'
          : 'px-2.5 py-3'} space-y-1.5 custom-scrollbar"
      >
        {#if sidebarOpen}
          <div
            class="px-3 pb-1.5 text-[11px] font-bold text-slate-400 uppercase tracking-wider"
          >
            {t("kitchen_ops")}
          </div>
        {/if}
        {#each NAV_ITEMS as item}
          {@const active = isActive(item.href)}
          <a
            href={item.href}
            title={item.title}
            class="{sidebarOpen
              ? 'w-full justify-between px-3.5 py-2.5'
              : 'w-11 h-11 mx-auto justify-center px-0'} flex items-center rounded-xl text-sm transition-all group {active
              ? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
              : 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
          >
            <div
              class="flex items-center {sidebarOpen
                ? 'gap-3 min-w-0'
                : 'justify-center'}"
            >
              <item.icon
                class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
                  ? 'text-white'
                  : 'text-slate-500 group-hover:text-slate-800'}"
              />
              {#if sidebarOpen}
                <span class="truncate tracking-tight">{item.title}</span>
              {/if}
            </div>
            {#if sidebarOpen && item.badge}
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

        {#if sidebarOpen}
          <div
            class="pt-5 px-3 pb-1.5 text-[11px] font-bold text-slate-400 uppercase tracking-wider"
          >
            {t("public_view")}
          </div>
        {:else}
          <Separator class="my-3 bg-slate-100" />
        {/if}
        {#if merchantId}
          <a
            href="/restaurants/{merchantId}"
            target="_blank"
            title={t("customer_menu_view")}
            class="{sidebarOpen
              ? 'w-full justify-between px-3.5 py-2.5'
              : 'w-11 h-11 mx-auto justify-center px-0'} flex items-center rounded-xl text-sm text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold transition-all group"
          >
            <div
              class="flex items-center {sidebarOpen
                ? 'gap-3 min-w-0'
                : 'justify-center'}"
            >
              <ExternalLink
                class="w-[18px] h-[18px] stroke-[2] shrink-0 text-slate-500 group-hover:text-slate-800"
              />
              {#if sidebarOpen}
                <span class="truncate tracking-tight"
                  >{t("customer_menu_view")}</span
                >
              {/if}
            </div>
            {#if sidebarOpen}
              <span
                class="min-w-[22px] h-[20px] px-2 rounded-full text-[10px] font-bold inline-flex items-center justify-center bg-slate-100 text-slate-600 shrink-0"
              >
                {i18n.isBangla ? "লাইভ" : "Live"}
              </span>
            {/if}
          </a>
        {/if}
      </div>

      <!-- Bottom Merchant User Profile Card & Actions (Website + Logout) -->
      {#if sidebarOpen}
        <div class="border-t border-slate-100 bg-white shrink-0">
          <div
            class="px-4 py-3 flex items-center justify-between border-b border-slate-100/70"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <Avatar class="w-8 h-8 border border-violet-100 shrink-0">
                <AvatarFallback
                  class="bg-violet-100 text-[#5B4DFF] font-bold text-xs"
                >
                  {merchantInitials}
                </AvatarFallback>
              </Avatar>
              <div class="flex flex-col min-w-0">
                <span class="text-xs font-bold text-slate-800 truncate">
                  {merchantName ||
                    auth.user?.full_name ||
                    t("merchant_manager")}
                </span>
                <span class="text-[10px] text-slate-400 font-mono truncate"
                  >{auth.user?.phone || auth.user?.email || ""}</span
                >
              </div>
            </div>
          </div>

          <!-- Bottom Website View & Logout -->
          <div class="p-3.5 flex items-center justify-between text-sm">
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
      {:else}
        <div
          class="p-2.5 border-t border-slate-100 bg-white flex flex-col items-center gap-1.5 shrink-0"
        >
          <a
            href="/merchant/settings"
            title={merchantName || t("merchant_manager")}
          >
            <Avatar class="w-9 h-9 border border-violet-100">
              <AvatarFallback
                class="bg-violet-100 text-[#5B4DFF] font-bold text-xs"
              >
                {merchantInitials}
              </AvatarFallback>
            </Avatar>
          </a>
          <a
            href="/"
            target="_blank"
            title={t("admin_website")}
            class="w-11 h-11 rounded-xl flex items-center justify-center text-slate-600 hover:text-[#5B4DFF] hover:bg-slate-100 transition-colors"
          >
            <Eye class="w-[18px] h-[18px]" />
          </a>
          <button
            type="button"
            onclick={handleLogout}
            title={t("logout")}
            class="w-11 h-11 rounded-xl flex items-center justify-center text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
          >
            <LogOut class="w-[18px] h-[18px]" />
          </button>
        </div>
      {/if}
    </aside>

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
          class="fixed inset-y-0 left-0 w-72 bg-white shadow-2xl flex flex-col z-50"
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
                >{t("merchant_kds")}</span
              >
            </div>
            <Button
              variant="ghost"
              size="icon"
              class="w-8 h-8 rounded-lg text-slate-500 hover:bg-slate-100"
              onclick={() => (mobileMenuOpen = false)}
              aria-label={i18n.isBangla ? "মেনু বন্ধ করুন" : "Close menu"}
            >
              <X class="w-4 h-4" />
            </Button>
          </div>

          <div class="flex-1 overflow-y-auto px-4 py-4 space-y-1.5">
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
        class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-4 shadow-2xs select-none"
      >
        <div class="flex items-center gap-2">
          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="w-8 h-8 rounded-xl border border-slate-200/80 bg-slate-50 text-slate-600 hover:bg-slate-100 flex items-center justify-center cursor-pointer"
            aria-label={i18n.isBangla ? "মেনু খুলুন" : "Open menu"}
          >
            <MenuIcon class="w-4 h-4" />
          </button>
          <a href="/merchant" class="flex items-center gap-2 shrink-0 group">
            <div
              class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25"
            >
              <UtensilsCrossed class="w-4 h-4" />
            </div>
            <span
              class="text-xs font-black tracking-tight text-slate-900 uppercase"
            >
              KAZI KDS
            </span>
          </a>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            onclick={() =>
              toast.info(
                i18n.isBangla
                  ? "মার্চেন্ট হেল্পলাইন: ১৬২১৬"
                  : "Merchant Helpline: 16216",
              )}
            class="w-10 h-10 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all cursor-pointer"
            title={t("admin_support")}
            aria-label={t("admin_support")}
          >
            <Headphones class="w-4 h-4" />
          </button>

          <LanguageSwitcher variant="compact" />

          <button
            type="button"
            onclick={toggleSoundAlerts}
            class="w-10 h-10 rounded-full bg-slate-100/90 text-slate-700 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all cursor-pointer"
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

          <button
            type="button"
            onclick={toggleBusyMode}
            disabled={isTogglingBusy}
            aria-pressed={isBusy}
            aria-label={t("rush_hour_mode")}
            class="w-10 h-10 rounded-full cursor-pointer disabled:opacity-60 {isBusy
              ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30'
              : 'bg-slate-100/90 text-slate-600'} flex items-center justify-center active:scale-95 transition-all"
            title={t("rush_hour_mode")}
          >
            <Flame class="w-4 h-4 {isBusy ? 'animate-pulse' : ''}" />
          </button>

          <a
            href="/merchant/settings"
            class="w-8 h-8 rounded-full bg-violet-100 text-[#5B4DFF] font-black text-xs ring-2 ring-slate-100 flex items-center justify-center overflow-hidden cursor-pointer active:scale-95 transition-all"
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
              ? i18n.isBangla
                ? "সাইডবার বন্ধ করুন"
                : "Hide sidebar"
              : i18n.isBangla
                ? "সাইডবার খুলুন"
                : "Open sidebar"}
            aria-label={sidebarOpen ? "Hide sidebar" : "Open sidebar"}
          >
            {#if sidebarOpen}
              <PanelLeftClose class="w-4 h-4" />
            {:else}
              <PanelLeftOpen class="w-4 h-4 text-[#5B4DFF]" />
            {/if}
          </button>
          <div>
            <div class="flex items-center gap-2">
              <h1
                class="text-base font-extrabold text-slate-900 tracking-tight"
              >
                {t("kitchen_display_system")}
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
              {t("kds_subtitle")}
            </p>
          </div>
        </div>

        <!-- Right Action Controls -->
        <div class="flex items-center gap-2.5">
          <div
            class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80"
          >
            <Flame
              class="w-4 h-4 {isBusy
                ? 'text-amber-500 animate-pulse'
                : 'text-slate-400'}"
            />
            <div class="flex flex-col text-left">
              <span class="text-[11px] font-bold text-slate-800 leading-tight"
                >{t("rush_hour_mode")}</span
              >
              <span class="text-[9px] text-slate-400"
                >{isBusy ? t("rush_hour_active") : t("normal_speed")}</span
              >
            </div>
            <Switch
              checked={isBusy}
              aria-label={t("rush_hour_mode")}
              onCheckedChange={toggleBusyMode}
              disabled={isTogglingBusy}
            />
          </div>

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
                >{merchantName || t("merchant_kds")}</span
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
            {i18n.isBangla
              ? "নতুন অর্ডারের শব্দ শুনতে এখানে ট্যাপ করুন"
              : "Tap here to enable new-order sound"}
          </button>
        {/if}
        {#if merchantStore.loaded && !merchantStore.profile}
          <div
            class="w-full flex items-center justify-between gap-3 p-3 rounded-2xl bg-rose-50 border border-rose-200 text-sm text-rose-700"
            role="alert"
          >
            <span>{i18n.isBangla ? "স্টোরের তথ্য লোড করা যায়নি" : "Could not load your store"}</span>
            <button type="button" class="underline font-bold cursor-pointer min-h-10" onclick={() => merchantStore.load(true)}>
              {i18n.isBangla ? "আবার চেষ্টা" : "Retry"}
            </button>
          </div>
        {/if}
        {@render children()}
      </main>

      <!-- Mobile Sticky Bottom Navigation Bar -->
      <nav
        class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/80 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none"
      >
        <div class="flex items-center justify-around">
          <a
            href="/merchant"
            class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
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
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{i18n.isBangla ? "কিচেন" : "Live KDS"}</span
            >
          </a>

          <a
            href="/merchant/orders"
            class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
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
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{t("orders")}</span
            >
          </a>

          <a
            href="/merchant/menu"
            class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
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
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{i18n.isBangla ? "মেনু" : "Menu"}</span
            >
          </a>

          <button
            type="button"
            onclick={() => (mobileMenuOpen = true)}
            class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {mobileMenuOpen
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <MenuIcon class="w-5 h-5 stroke-[1.75]" />
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{i18n.isBangla ? "আরও" : "More"}</span
            >
          </button>
        </div>
        <BottomLoader />
      </nav>
    </div>
  </div>
{/if}
