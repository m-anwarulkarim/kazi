<script lang="ts">
  import { onMount } from "svelte";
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
  } from "lucide-svelte";
  import BottomLoader from "$lib/components/layout/bottom-loader.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import type { LayoutProps } from "./$types";
  import { auth } from "$lib/stores/auth.svelte";
  import { setMode } from "mode-watcher";

  let { children }: LayoutProps = $props();

  let authChecked = $state(false);
  let isLoginPage = $derived(page.url.pathname === "/rider/login");
  let isOnboardingPage = $derived(page.url.pathname.startsWith("/rider/onboarding"));

  function enforceRiderLightTheme() {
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

  function checkRiderAuth(pathname = page.url.pathname) {
    if (typeof window === "undefined") return;
    const loginPage = pathname === "/rider/login";
    const onboardingPage = pathname.startsWith("/rider/onboarding");
    const loggedIn = auth.isLoggedIn;
    const rider = auth.isRider;

    if (loginPage) {
      if (loggedIn && rider) {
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
    } else if (!rider) {
      toast.error(
        i18n.isBangla ? "রাইডার অ্যাক্সেস নেই" : "Rider access required",
      );
      goto("/rider/login", { replaceState: true });
    } else {
      authChecked = true;
    }
  }

  afterNavigate(({ to }) => {
    enforceRiderLightTheme();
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
  }

  let rider = $state<RiderProfile | null>(null);
  let isOnline = $state(false);
  let isTogglingDuty = $state(false);
  let mobileMenuOpen = $state(false);
  let sidebarOpen = $state(true);

  function vehicleLabel(v?: string): string {
    const bn = i18n.isBangla;
    switch ((v || "").toLowerCase()) {
      case "bicycle":
        return bn ? "সাইকেল" : "Bicycle";
      case "scooter":
        return bn ? "স্কুটার" : "Scooter";
      case "ev_bike":
        return bn ? "ইভি বাইক" : "EV Bike";
      case "car":
      case "ev_car":
        return bn ? "কার" : "Car";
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

  const NAV_ITEMS = $derived([
    {
      title: i18n.isBangla ? "চলমান ডেলিভারি" : "Active Runs",
      href: "/rider",
      icon: Bike,
      badge: i18n.isBangla ? "লাইভ" : "Live",
    },
    {
      title: i18n.isBangla ? "এআই ডিমান্ড হিটম্যাপ" : "AI Demand Heatmap",
      href: "/rider/heatmap",
      icon: Flame,
      badge: "AI",
    },
    {
      title: i18n.isBangla ? "লাইভ নেভিগেশন" : "Live Navigation",
      href: "/rider/navigation",
      icon: Navigation,
      badge: "GPS",
    },
    {
      title: i18n.isBangla ? "শিফট বুকিং" : "Shift Booking",
      href: "/rider/shifts",
      icon: Compass,
      badge: null,
    },
    {
      title: i18n.isBangla ? "উপার্জন ও হিসাব" : "Earnings & Accounts",
      href: "/rider/earnings",
      icon: DollarSign,
      badge: null,
    },
    {
      title: i18n.isBangla ? "ইনসেন্টিভ ও বোনাস" : "Incentives & Bonus",
      href: "/rider/incentives",
      icon: Trophy,
      badge: null,
    },
    {
      title: i18n.isBangla ? "ক্যাশআউট" : "Cashout",
      href: "/rider/cashout",
      icon: Wallet,
      badge: null,
    },
    {
      title: i18n.isBangla ? "রাইড হেইলিং" : "Ride Hailing",
      href: "/rider/rides",
      icon: Car,
      badge: null,
    },
    {
      title: i18n.isBangla ? "রাইডার প্রোফাইল" : "Rider Profile",
      href: "/rider/profile",
      icon: User,
      badge: null,
    },
    {
      title: i18n.isBangla ? "অনবোর্ডিং" : "Onboarding",
      href: "/rider/onboarding",
      icon: ClipboardCheck,
      badge: null,
    },
    {
      title: i18n.isBangla ? "জরুরি সহায়তা" : "SOS Emergency",
      href: "/rider/sos",
      icon: ShieldAlert,
      badge: null,
    },
  ]);

  function isActive(href: string): boolean {
    if (href === "/rider") {
      return page.url.pathname === "/rider" || page.url.pathname === "/rider/";
    }
    return page.url.pathname.startsWith(href);
  }

  async function loadRiderProfile() {
    if (isLoginPage || isOnboardingPage || !auth.isLoggedIn || !auth.isRider) return;
    try {
      const res = await api.get<RiderProfile>("/logistics/drivers/profile");
      if (res.success && res.data) {
        rider = res.data;
        isOnline =
          res.data.status === "online" ||
          res.data.status === "busy" ||
          res.data.is_online === true;
      }
    } catch (e) {
      console.warn("Failed to load rider profile", e);
    }
  }

  async function toggleDutyShift() {
    try {
      isTogglingDuty = true;
      const nextState = !isOnline;
      const res = await api.post<{ is_online: boolean }>(
        "/logistics/drivers/duty",
        {
          is_online: nextState,
        },
      );

      if (res.success) {
        isOnline = nextState;
        if (rider) {
          rider.status = nextState ? "online" : "offline";
          rider.is_online = nextState;
        }
        if (typeof window !== "undefined") {
          window.dispatchEvent(
            new CustomEvent("kazi:rider-duty-changed", {
              detail: { is_online: nextState },
            }),
          );
          window.dispatchEvent(
            new CustomEvent("rider-duty-changed", {
              detail: { isOnline: nextState },
            }),
          );
        }
        if (isOnline) {
          toast.success(
            i18n.isBangla
              ? "আপনি এখন অন-ডিউটি! নতুন অর্ডারের নোটিফিকেশন পাবেন"
              : "You are now On-Duty! Receiving live delivery requests",
          );
        } else {
          toast.warning(
            i18n.isBangla
              ? "আপনি এখন অফ-ডিউটি। নতুন ডেলিভারি পাওয়া স্থগিত রয়েছে"
              : "You are now Off-Duty. New delivery requests paused",
          );
        }
      } else {
        toast.error(
          res.message ||
            res.error ||
            (i18n.isBangla
              ? "শিফট স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে"
              : "Failed to update duty status"),
        );
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে"
          : "Server connection error",
      );
    } finally {
      isTogglingDuty = false;
    }
  }

  function handleLogout() {
    if (auth && typeof auth.logout === "function") {
      auth.logout();
    } else {
      localStorage.removeItem("access_token");
    }
    toast.success(
      i18n.isBangla
        ? "রাইডার পোর্টাল থেকে লগআউট সম্পন্ন হয়েছে"
        : "Signed out from Rider Portal",
    );
    goto("/rider/login");
  }

  onMount(() => {
    enforceRiderLightTheme();
    checkRiderAuth();
    if (typeof localStorage !== "undefined") {
      const saved = localStorage.getItem("kazi_portal_sidebar_open");
      if (saved === "false") sidebarOpen = false;
    }
    if (!isLoginPage && !isOnboardingPage && auth.isLoggedIn && auth.isRider) {
      loadRiderProfile();
    }
    const handleDutyEvent = (e: Event) => {
      const detail = (
        e as CustomEvent<{ isOnline?: boolean; is_online?: boolean }>
      ).detail;
      const nextVal =
        typeof detail?.is_online === "boolean"
          ? detail.is_online
          : typeof detail?.isOnline === "boolean"
            ? detail.isOnline
            : null;
      if (nextVal !== null) {
        isOnline = nextVal;
        if (rider) {
          rider.status = nextVal ? "online" : "offline";
          rider.is_online = nextVal;
        }
      }
    };
    window.addEventListener("kazi:rider-duty-changed", handleDutyEvent);
    window.addEventListener("rider-duty-changed", handleDutyEvent);
    return () => {
      window.removeEventListener("kazi:rider-duty-changed", handleDutyEvent);
      window.removeEventListener("rider-duty-changed", handleDutyEvent);
    };
  });
</script>

<svelte:head>
  <title>{t("rider_express")} | {t("app_name")}</title>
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
{:else if isOnboardingPage && !auth.isRider}
  <div class="min-h-screen bg-[#F8F9FD] text-slate-800 flex flex-col font-sans">
    <header class="h-16 bg-white border-b border-slate-200/80 px-4 sm:px-8 flex items-center justify-between sticky top-0 z-30 shadow-xs">
      <a href="/" class="flex items-center gap-2.5">
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center text-white shadow-xs">
          <Bike class="w-5 h-5" />
        </div>
        <div>
          <span class="font-black text-slate-900 tracking-tight text-sm">KAZI RIDER ONBOARDING</span>
          <span class="block text-[10px] text-slate-500 font-medium">{i18n.isBangla ? 'ডেলিভারি পার্টনার আবেদন ও ভেরিফিকেশন' : 'Rider Application & Verification'}</span>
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
          href="/rider"
          class="flex items-center gap-3 min-w-0"
          title={t("rider_express")}
        >
          <div
            class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25 shrink-0"
          >
            <Bike class="w-5 h-5" />
          </div>
          {#if sidebarOpen}
            <div class="flex flex-col min-w-0">
              <span
                class="font-extrabold text-slate-900 tracking-tight text-[15px] leading-tight truncate"
              >
                {t("rider_express")}
              </span>
              <span
                class="text-[11px] text-slate-400 font-medium truncate mt-0.5"
              >
                {t("logistics_portal")}
              </span>
            </div>
          {/if}
        </a>
        {#if sidebarOpen}
          <Badge
            class="{isOnline
              ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
              : 'bg-slate-100 text-slate-600 border-slate-200'} text-[10px] font-bold px-2 py-0.5 shrink-0"
          >
            <span
              class="w-1.5 h-1.5 rounded-full {isOnline
                ? 'bg-emerald-500 animate-pulse'
                : 'bg-slate-400'} mr-1"
            ></span>
            {isOnline ? t("on_duty") : t("off_duty")}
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
            {t("rider_ops")}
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

        <Separator class="my-4 bg-slate-100" />

        <!-- Shift Toggle Section in Sidebar -->
        {#if sidebarOpen}
          <div
            class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Power
                  class="w-4 h-4 {isOnline
                    ? 'text-emerald-500'
                    : 'text-slate-400'}"
                />
                <span class="text-xs font-bold text-slate-800"
                  >{t("shift_duty_mode")}</span
                >
              </div>
              <Switch
                checked={isOnline}
                onCheckedChange={toggleDutyShift}
                disabled={isTogglingDuty}
              />
            </div>
            <p class="text-[11px] text-slate-500 leading-snug">
              {isOnline ? t("duty_online_msg") : t("duty_offline_msg")}
            </p>
          </div>
        {:else}
          <div class="flex justify-center">
            <button
              type="button"
              onclick={toggleDutyShift}
              disabled={isTogglingDuty}
              title="{t('shift_duty_mode')} ({isOnline
                ? t('on_duty')
                : t('off_duty')})"
              class="w-11 h-11 rounded-xl border flex items-center justify-center transition-colors cursor-pointer {isOnline
                ? 'bg-emerald-50 border-emerald-200 text-emerald-600'
                : 'bg-slate-50 border-slate-200/80 text-slate-400 hover:text-slate-600'}"
            >
              <Power class="w-[18px] h-[18px]" />
            </button>
          </div>
        {/if}
      </div>

      <!-- Rider Profile Footer & Bottom Actions (Website + Logout) -->
      {#if sidebarOpen}
        <div class="border-t border-slate-100 bg-white shrink-0">
          <div
            class="px-4 py-3 flex items-center justify-between border-b border-slate-100/70"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <Avatar class="w-8 h-8 border border-slate-200/80 shrink-0">
                <AvatarFallback
                  class="bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold text-xs"
                >
                  {(auth.user?.full_name || "Rider").slice(0, 2).toUpperCase()}
                </AvatarFallback>
              </Avatar>
              <div class="flex flex-col text-left min-w-0">
                <span class="text-xs font-bold text-slate-900 truncate">
                  {auth.user?.full_name || (i18n.isBangla ? "রাইডার" : "Rider")}
                </span>
                <div
                  class="flex items-center gap-1 text-[10px] text-slate-500 font-medium"
                >
                  <span>{vehicleLabel(rider?.vehicle_type)}</span>
                  <span>•</span>
                  <span class="text-amber-500 flex items-center font-bold">
                    {formatNumber(
                      rider?.rating_avg ? rider.rating_avg.toFixed(1) : "0.0",
                    )}
                    <Star class="w-2.5 h-2.5 fill-amber-500 ml-0.5 inline" />
                  </span>
                </div>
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
          <a href="/rider/profile" title={auth.user?.full_name || t("profile")}>
            <Avatar class="w-9 h-9 border border-slate-200/80">
              <AvatarFallback
                class="bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold text-xs"
              >
                {(auth.user?.full_name || "Rider").slice(0, 2).toUpperCase()}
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
        class="fixed inset-y-0 left-0 w-72 bg-white z-50 lg:hidden flex flex-col shadow-2xl animate-in slide-in-from-left duration-200"
      >
        <div
          class="h-18 flex items-center justify-between px-5 border-b border-slate-100 shrink-0"
        >
          <div class="flex items-center gap-3">
            <div
              class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25 shrink-0"
            >
              <Bike class="w-5 h-5" />
            </div>
            <div class="flex flex-col min-w-0">
              <span
                class="font-extrabold text-slate-900 text-[15px] leading-tight truncate"
              >
                {t("rider_express")}
              </span>
              <span
                class="text-[11px] text-slate-400 font-medium truncate mt-0.5"
                >{t("logistics_portal")}</span
              >
            </div>
          </div>
          <Button
            variant="ghost"
            size="icon"
            class="w-8 h-8 rounded-lg text-slate-400"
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
                ? 'bg-[#5B4DFF] text-white font-bold shadow-sm shadow-[#5B4DFF]/25'
                : 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
              onclick={() => (mobileMenuOpen = false)}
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

          <Separator class="my-4 bg-slate-100" />

          <div
            class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <Power
                  class="w-4 h-4 {isOnline
                    ? 'text-emerald-500'
                    : 'text-slate-400'}"
                />
                <span class="text-xs font-bold text-slate-800"
                  >{t("shift_duty_mode")}</span
                >
              </div>
              <Switch
                checked={isOnline}
                onCheckedChange={toggleDutyShift}
                disabled={isTogglingDuty}
              />
            </div>
          </div>
        </div>

        <div class="border-t border-slate-100 bg-white shrink-0">
          <div
            class="px-4 py-3 flex items-center justify-between border-b border-slate-100/70"
          >
            <div class="flex items-center gap-2.5">
              <Avatar class="w-8 h-8 border border-slate-200/80">
                <AvatarFallback
                  class="bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold text-xs"
                >
                  {(auth.user?.full_name || "Rider").slice(0, 2).toUpperCase()}
                </AvatarFallback>
              </Avatar>
              <div class="flex flex-col text-left">
                <span class="text-xs font-bold text-slate-900"
                  >{auth.user?.full_name ||
                    (i18n.isBangla ? "রাইডার" : "Rider")}</span
                >
                <span class="text-[10px] text-slate-500">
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

    <!-- Canvas Wrapper -->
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
          <a href="/rider" class="flex items-center gap-2 shrink-0 group">
            <div
              class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25"
            >
              <Bike class="w-4 h-4" />
            </div>
            <span
              class="text-xs font-black tracking-tight text-slate-900 uppercase"
            >
              KAZI RIDER
            </span>
          </a>
        </div>

        <div class="flex items-center gap-2">
          <LanguageSwitcher variant="compact" />

          <button
            type="button"
            onclick={() =>
              toast.info(
                i18n.isBangla
                  ? "রাইডার হেল্পলাইন ও সাপোর্ট: ১৬২১৬"
                  : "Rider Helpline & Support: 16216",
              )}
            class="w-8 h-8 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all"
            title={t("admin_support")}
          >
            <Headphones class="w-4 h-4" />
          </button>

          <button
            type="button"
            onclick={toggleDutyShift}
            class="w-8 h-8 rounded-full {isOnline
              ? 'bg-emerald-500 text-white shadow-xs shadow-emerald-500/30'
              : 'bg-slate-100/90 text-slate-500'} flex items-center justify-center active:scale-95 transition-all"
            title={t("shift_duty_mode")}
          >
            <Power class="w-4 h-4 {isOnline ? 'animate-pulse' : ''}" />
          </button>

          <button
            type="button"
            onclick={() =>
              toast.info(
                i18n.isBangla
                  ? "জিপিএস সংকেত সক্রিয় (উচ্চ নির্ভুলতা)"
                  : "GPS radar signal active (High precision 3m)",
              )}
            class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center active:scale-95 transition-all"
            title="GPS"
          >
            <Compass class="w-4 h-4 text-[#5B4DFF]" />
          </button>

          <a
            href="/rider/profile"
            class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all"
            title={t("profile")}
          >
            {(auth.user?.full_name || "Rider").slice(0, 2).toUpperCase()}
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
          <div class="flex flex-col">
            <div class="flex items-center gap-2">
              <h1
                class="text-base font-extrabold text-slate-900 tracking-tight"
              >
                {t("rider_express")}
              </h1>
              <Badge
                class="{isOnline
                  ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                  : 'bg-slate-100 text-slate-600 border-slate-200'} text-[10px] font-bold px-2 py-0.5"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full {isOnline
                    ? 'bg-emerald-500 animate-pulse'
                    : 'bg-slate-400'} mr-1"
                ></span>
                {isOnline ? t("on_duty") : t("off_duty")}
              </Badge>
            </div>
            <span class="text-[11px] text-slate-500 hidden sm:block">
              {t("logistics_portal")}
            </span>
          </div>
        </div>

        <!-- Top Actions -->
        <div class="flex items-center gap-2.5">
          <div
            class="hidden sm:flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80 text-[11px] font-medium text-slate-600"
          >
            <Compass class="w-4 h-4 text-[#5B4DFF]" />
            <span>{t("gps_tracking_active")}</span>
          </div>

          <div
            class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80"
          >
            <Power
              class="w-4 h-4 {isOnline ? 'text-emerald-500' : 'text-slate-400'}"
            />
            <span class="text-xs font-semibold text-slate-700 hidden sm:inline"
              >{t("shift_duty_mode")}</span
            >
            <Switch
              checked={isOnline}
              onCheckedChange={toggleDutyShift}
              disabled={isTogglingDuty}
            />
          </div>

          <LanguageSwitcher variant="pill" />

          <Button
            variant="ghost"
            size="icon"
            class="w-9 h-9 rounded-xl text-slate-500 hover:text-rose-600 hover:bg-rose-50"
            onclick={handleLogout}
            title={t("logout")}
          >
            <LogOut class="w-4 h-4" />
          </Button>
        </div>
      </header>

      <!-- Main Workspace Canvas -->
      <main
        class="flex-1 p-4 sm:p-6 lg:p-7 max-w-7xl w-full mx-auto pb-24 lg:pb-7"
      >
        {@render children()}
      </main>

      <!-- Mobile Sticky Bottom Navigation Bar -->
      <nav
        class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/80 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none"
      >
        <div class="flex items-center justify-around">
          <a
            href="/rider"
            class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
              '/rider',
            )
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <Bike
              class="w-5 h-5 {isActive('/rider')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{t("active_runs")}</span
            >
          </a>

          <a
            href="/rider/earnings"
            class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
              '/rider/earnings',
            )
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <DollarSign
              class="w-5 h-5 {isActive('/rider/earnings')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{t("earnings_and_accounts")}</span
            >
          </a>

          <a
            href="/rider/profile"
            class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive(
              '/rider/profile',
            )
              ? 'text-[#5B4DFF]'
              : 'text-slate-500 hover:text-slate-800'}"
          >
            <User
              class="w-5 h-5 {isActive('/rider/profile')
                ? 'stroke-[2.5]'
                : 'stroke-[1.75]'}"
            />
            <span class="text-[10px] font-bold mt-1 tracking-tight"
              >{t("profile")}</span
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
