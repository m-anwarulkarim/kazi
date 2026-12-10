<script lang="ts">
  import { goto } from "$app/navigation";
  import { toast } from "svelte-sonner";
  import {
    Flame,
    Headphones,
    Globe,
    Search,
    PlayCircle,
    Menu as MenuIcon,
    PanelLeftOpen,
    PanelLeftClose,
  } from "lucide-svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import AdminCountrySwitcher from "$lib/components/admin/AdminCountrySwitcher.svelte";
  import PortalThemeSwitcher from "$lib/components/shared/portal-theme-switcher.svelte";
  import NotificationBell from "$lib/components/shared/notification-bell.svelte";
  import PresenceAvatars from "$lib/components/shared/PresenceAvatars.svelte";
  import { presence } from "$lib/stores/presence.svelte";
  import AdminNavbarCallBar from "$lib/components/admin/AdminNavbarCallBar.svelte";
  import PortalBackButton from "$lib/components/shared/portal-back-button.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    currentTitle: string;
    sidebarOpen?: boolean;
    onToggleSidebar?: () => void;
    onOpenMobileMenu?: () => void;
    onOpenCallerLookup?: (phone?: string, userId?: string) => void;
  }

  let {
    currentTitle,
    sidebarOpen = true,
    onToggleSidebar,
    onOpenMobileMenu,
    onOpenCallerLookup,
  }: Props = $props();

  let userInitials = $derived.by(() => {
    const name = (auth.user?.full_name || "").trim();
    if (!name) return "AD";
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
    return name.slice(0, 2).toUpperCase();
  });
</script>

<!-- Mobile Top Header -->
<header
  class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-4 shadow-2xs select-none"
>
  <div class="flex items-center gap-2">
    <button
      type="button"
      onclick={() => onOpenMobileMenu?.()}
      class="w-8 h-8 rounded-xl border border-slate-200/80 bg-slate-50 text-slate-600 hover:bg-slate-100 flex items-center justify-center cursor-pointer"
      aria-label={t('open_menu')}
    >
      <MenuIcon class="w-4 h-4" />
    </button>
    <PortalBackButton home="/admin" compact />
    <a href="/admin" class="flex items-center gap-2 shrink-0 group">
      <div
        class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25"
      >
        <Flame class="w-4 h-4" />
      </div>
      <span class="text-xs font-black tracking-tight text-slate-900 uppercase">
        KAZI
      </span>
    </a>
  </div>

  <div class="flex items-center gap-2">
    <AdminNavbarCallBar {onOpenCallerLookup} />
    <PortalThemeSwitcher variant="compact" />
    <AdminCountrySwitcher variant="compact" />
    <LanguageSwitcher variant="compact" />

    <button
      type="button"
      onclick={() => goto("/admin/orders")}
      class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all"
      title={t("search")}
    >
      <Search class="w-4 h-4" />
    </button>

    <a
      href="/admin/my-activity"
      title={auth.user?.full_name || t("admin_nav_my_activity")}
      class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all"
    >
      {userInitials}
    </a>
  </div>
</header>

<!-- Desktop Top Navbar Header -->
<header
  class="hidden lg:flex h-16 bg-white/95 backdrop-blur-md border-b border-slate-200/80 sticky top-0 z-20 items-center justify-between px-6 lg:px-8 shadow-2xs"
>
  <div class="flex items-center gap-3">
    <button
      type="button"
      onclick={() => onToggleSidebar?.()}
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

    <PortalBackButton home="/admin" />

    <h2 class="text-base font-extrabold text-slate-900 tracking-tight">
      {currentTitle}
    </h2>

    <a
      href="/admin/analytics/ai-insights"
      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-rose-50 text-rose-600 border border-rose-200/70 text-xs font-semibold hover:bg-rose-100 transition-colors shadow-2xs"
    >
      <PlayCircle class="w-3.5 h-3.5 fill-rose-600 text-white" />
      <span>{t("admin_tutorial")}</span>
    </a>

    <a
      href="/admin/support-tickets"
      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#5B4DFF] text-white text-xs font-semibold hover:bg-[#4838F5] transition-colors shadow-sm shadow-[#5B4DFF]/20"
    >
      <Headphones class="w-3.5 h-3.5" />
      <span>{t("admin_support")}</span>
    </a>
  </div>

  <div class="flex items-center gap-2.5">
    <PresenceAvatars users={presence.allActiveOthers} showPopover={true} size="sm" />
    <AdminNavbarCallBar {onOpenCallerLookup} />
    <PortalThemeSwitcher variant="segmented" />
    <AdminCountrySwitcher variant="pill" />
    <LanguageSwitcher variant="pill" />

    <button
      type="button"
      onclick={() => goto("/admin/orders")}
      class="w-9 h-9 rounded-xl flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors cursor-pointer"
      title={t("search")}
    >
      <Search class="w-4 h-4" />
    </button>

    <NotificationBell />

    <a
      href="/profile"
      title={auth.user?.full_name || t("admin")}
      class="flex items-center gap-2 pl-1.5 pr-3 py-1 rounded-xl border border-slate-200/80 bg-slate-50/70 hover:bg-slate-100 transition-colors cursor-pointer"
    >
      <div
        class="w-7 h-7 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-bold text-[11px]"
      >
        {userInitials}
      </div>
      <span class="text-xs font-semibold text-slate-700 max-w-[120px] truncate">
        {auth.user?.full_name || (t('admin'))}
      </span>
    </a>
  </div>
</header>
