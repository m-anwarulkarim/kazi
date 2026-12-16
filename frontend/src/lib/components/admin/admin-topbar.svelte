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
    Camera,
    User,
    Activity,
    Palette,
    Loader2,
  } from "lucide-svelte";
  import { api } from "$lib/api";
  import { adminBranding } from "$lib/stores/admin-branding.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import AdminCountrySwitcher from "$lib/components/admin/AdminCountrySwitcher.svelte";
  import PortalThemeSwitcher from "$lib/components/shared/portal-theme-switcher.svelte";
  import PortalSwitcher from "$lib/components/shared/PortalSwitcher.svelte";
  import NotificationBell from "$lib/components/shared/notification-bell.svelte";
  import PresenceAvatars from "$lib/components/shared/PresenceAvatars.svelte";
  import { presence } from "$lib/stores/presence.svelte";
  import AdminNavbarCallBar from "$lib/components/admin/AdminNavbarCallBar.svelte";
  import AdminWatchlistDrawer from "$lib/components/admin/AdminWatchlistDrawer.svelte";
  import PortalBackButton from "$lib/components/shared/portal-back-button.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { mediaUrl } from "$lib/utils/media-url";
  import { t, i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    currentTitle: string;
    sidebarOpen?: boolean;
    onToggleSidebar?: () => void;
    onOpenMobileMenu?: () => void;
    onOpenCallerLookup?: (phone?: string, userId?: string) => void;
    onOpenSearch?: () => void;
  }

  let {
    currentTitle,
    sidebarOpen = true,
    onToggleSidebar,
    onOpenMobileMenu,
    onOpenCallerLookup,
    onOpenSearch,
  }: Props = $props();

  let userInitials = $derived.by(() => {
    const name = (auth.user?.full_name || "").trim();
    if (!name) return "AD";
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
    return name.slice(0, 2).toUpperCase();
  });

  let profileMenuOpen = $state(false);
  let uploadingAvatar = $state(false);
  let avatarFailed = $state(false);
  const avatarSrc = $derived(mediaUrl(auth.user?.avatar_url));
  const brandLogoSrc = $derived(mediaUrl(adminBranding.logoUrl));

  $effect(() => {
    void avatarSrc;
    avatarFailed = false;
  });
  let avatarInputEl = $state<HTMLInputElement | null>(null);

  async function handleAdminAvatarUpload(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      toast.error("Image size cannot exceed 5MB");
      return;
    }
    uploadingAvatar = true;
    try {
      const fd = new FormData();
      fd.append("file", file);
      const upRes = await api.upload<{ url: string }>("/upload?folder=avatars", fd);
      if (!upRes.success || !upRes.data?.url) {
        toast.error("Failed to upload photo");
        return;
      }
      const updateRes = await api.put<any>("/auth/me", { avatar_url: upRes.data.url });
      if (updateRes.success && auth.user) {
        const nextUser = {
          ...auth.user,
          ...(updateRes.data && typeof updateRes.data === "object" ? updateRes.data : {}),
          avatar_url: upRes.data.url,
        };
        auth.user = nextUser;
        const serialized = JSON.stringify(nextUser);
        if (typeof sessionStorage !== "undefined") {
          sessionStorage.setItem("kazi_user", serialized);
        }
        if (typeof localStorage !== "undefined" && localStorage.getItem("kazi_user")) {
          localStorage.setItem("kazi_user", serialized);
        }
        toast.success("Admin profile photo saved!");
        profileMenuOpen = false;
      } else {
        toast.error(updateRes.message || "Failed to update profile photo");
      }
    } catch {
      toast.error("Failed to upload profile photo");
    } finally {
      uploadingAvatar = false;
      input.value = "";
    }
  }
</script>

<!-- Mobile Top Header -->
<header
  class="lg:hidden h-14 bg-white dark:bg-slate-900 border-b border-slate-200/80 dark:border-slate-800 sticky top-0 z-20 flex items-center justify-between gap-1.5 px-3 sm:px-4 shadow-2xs select-none"
>
  <div class="flex items-center gap-1.5 sm:gap-2 min-w-0">
    <button
      type="button"
      onclick={() => onOpenMobileMenu?.()}
      class="w-8 h-8 rounded-xl border border-slate-200/80 bg-slate-50 text-slate-600 hover:bg-slate-100 flex items-center justify-center cursor-pointer shrink-0"
      aria-label={t('open_menu')}
    >
      <MenuIcon class="w-4 h-4" />
    </button>
    <PortalBackButton home="/admin" compact />
    <a href="/admin" class="flex items-center gap-1.5 shrink-0 group">
      <div
        class="w-8 h-8 rounded-xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25 shrink-0"
      >
        {#if brandLogoSrc}
          <img src={brandLogoSrc} alt={adminBranding.brandName} class="w-full h-full object-cover" />
        {:else}
          <Flame class="w-4 h-4" />
        {/if}
      </div>
      <span class="hidden sm:inline text-xs font-black tracking-tight text-slate-900 dark:text-white uppercase">
        {adminBranding.brandName.split(' ')[0] || 'KAZI'}
      </span>
    </a>
  </div>

  <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
    <div class="hidden sm:inline-flex items-center gap-1.5">
      <AdminNavbarCallBar {onOpenCallerLookup} />
    <AdminWatchlistDrawer {onOpenCallerLookup} />
      <PortalThemeSwitcher variant="compact" />
      <AdminCountrySwitcher variant="compact" />
      <LanguageSwitcher variant="compact" />
    </div>

    <button
      type="button"
      onclick={() => onOpenSearch?.()}
      class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all cursor-pointer shrink-0"
      title="{t('search')} (Ctrl+K)"
      aria-label={t("search")}
    >
      <Search class="w-4 h-4" />
    </button>

    <NotificationBell
      size="compact"
      buttonClass="bg-slate-100/90 text-slate-600 hover:bg-slate-200"
    />

    <button
      type="button"
      onclick={() => (profileMenuOpen = !profileMenuOpen)}
      title={auth.user?.full_name || t("admin_nav_my_activity")}
      class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all shrink-0"
    >
      {#if avatarSrc && !avatarFailed}
        <img src={avatarSrc} alt={auth.user?.full_name || "Admin"} onerror={() => (avatarFailed = true)} class="w-full h-full object-cover" />
      {:else}
        {userInitials}
      {/if}
    </button>
  </div>
</header>

<!-- Desktop Top Navbar Header -->
<header
  class="hidden lg:flex h-16 bg-white dark:bg-slate-900 border-b border-slate-200/80 dark:border-slate-800 sticky top-0 z-30 items-center justify-between gap-2 px-4 xl:px-6 min-w-0 shadow-2xs"
>
  <div class="flex items-center gap-2 xl:gap-2.5 min-w-0 flex-1 overflow-hidden">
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

    <h2 class="text-sm xl:text-base font-extrabold text-slate-900 dark:text-white tracking-tight truncate min-w-[72px]">
      {currentTitle}
    </h2>

    <a
      href="/admin/analytics/ai-insights"
      title={t("admin_tutorial")}
      aria-label={t("admin_tutorial")}
      class="inline-flex items-center justify-center gap-1.5 w-9 h-9 min-[1750px]:w-auto min-[1750px]:h-8 min-[1750px]:px-3 rounded-xl min-[1750px]:rounded-full bg-rose-50 text-rose-600 border border-rose-200/70 text-xs font-semibold hover:bg-rose-100 transition-colors shadow-2xs shrink-0"
    >
      <PlayCircle class="w-4 h-4 min-[1750px]:w-3.5 min-[1750px]:h-3.5 fill-rose-600 text-white shrink-0" />
      <span class="hidden min-[1750px]:inline whitespace-nowrap">{t("admin_tutorial")}</span>
    </a>

    <a
      href="/admin/support-tickets"
      title={t("admin_support")}
      aria-label={t("admin_support")}
      class="inline-flex items-center justify-center gap-1.5 w-9 h-9 min-[1750px]:w-auto min-[1750px]:h-8 min-[1750px]:px-3 rounded-xl min-[1750px]:rounded-full bg-[#5B4DFF] text-white text-xs font-semibold hover:bg-[#4838F5] transition-colors shadow-sm shadow-[#5B4DFF]/20 shrink-0"
    >
      <Headphones class="w-4 h-4 min-[1750px]:w-3.5 min-[1750px]:h-3.5 shrink-0" />
      <span class="hidden min-[1750px]:inline whitespace-nowrap">{t("admin_support")}</span>
    </a>
  </div>

  <div class="flex items-center gap-1.5 2xl:gap-2 shrink-0">
    <PortalSwitcher currentPortal="admin" />
    <PresenceAvatars users={presence.allActiveOthers} showPopover={true} size="sm" />
    <AdminNavbarCallBar {onOpenCallerLookup} />
    <AdminWatchlistDrawer {onOpenCallerLookup} />
    <PortalThemeSwitcher variant="segmented" />
    <AdminCountrySwitcher variant="pill" />
    <LanguageSwitcher variant="pill" />

    <button
      type="button"
      onclick={() => onOpenSearch?.()}
      class="w-9 h-9 rounded-xl flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors cursor-pointer shrink-0"
      title="{t('search')} (Ctrl+K)"
      aria-label={t("search")}
    >
      <Search class="w-4 h-4" />
    </button>

    <NotificationBell />

    <div class="relative shrink-0">
      <button
        type="button"
        onclick={() => (profileMenuOpen = !profileMenuOpen)}
        title={auth.user?.full_name || t("admin")}
        class="flex items-center gap-2 p-1 2xl:pl-1.5 2xl:pr-3 rounded-xl border border-slate-200/80 bg-slate-50/70 hover:bg-slate-100 transition-colors cursor-pointer"
      >
        <div
          class="w-7 h-7 rounded-full overflow-hidden bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-bold text-[11px] shrink-0"
        >
          {#if avatarSrc && !avatarFailed}
            <img src={avatarSrc} alt={auth.user?.full_name || "Admin"} onerror={() => (avatarFailed = true)} class="w-full h-full object-cover" />
          {:else}
            {userInitials}
          {/if}
        </div>
        <span class="hidden 2xl:inline text-xs font-semibold text-slate-700 max-w-[120px] truncate">
          {auth.user?.full_name || (t('admin'))}
        </span>
      </button>

      {#if profileMenuOpen}
        <button
          type="button"
          aria-label="Close profile menu"
          onclick={() => (profileMenuOpen = false)}
          class="fixed inset-0 z-40 cursor-default"
        ></button>
        <div class="absolute right-0 mt-2 w-64 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-xl z-50 p-3 space-y-2.5">
          <div class="flex items-center gap-3 pb-2.5 border-b border-slate-100 dark:border-slate-800">
            <div class="w-11 h-11 rounded-full overflow-hidden bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-sm shrink-0">
              {#if avatarSrc && !avatarFailed}
                <img src={avatarSrc} alt={auth.user?.full_name || "Admin"} onerror={() => (avatarFailed = true)} class="w-full h-full object-cover" />
              {:else}
                {userInitials}
              {/if}
            </div>
            <div class="min-w-0">
              <p class="text-xs font-extrabold text-slate-900 dark:text-white truncate">{auth.user?.full_name || 'Admin'}</p>
              <p class="text-[11px] text-slate-500 truncate">{auth.user?.email || auth.user?.phone || ''}</p>
            </div>
          </div>

          <input
            bind:this={avatarInputEl}
            type="file"
            accept="image/jpeg,image/png,image/webp"
            class="hidden"
            onchange={handleAdminAvatarUpload}
          />
          <button
            type="button"
            disabled={uploadingAvatar}
            onclick={() => avatarInputEl?.click()}
            class="w-full flex items-center gap-2 px-3 py-2 rounded-xl bg-violet-50 hover:bg-violet-100 text-[#5B4DFF] text-xs font-bold transition-colors cursor-pointer"
          >
            {#if uploadingAvatar}
              <Loader2 class="w-3.5 h-3.5 animate-spin" />
              <span>Uploading Photo...</span>
            {:else}
              <Camera class="w-3.5 h-3.5" />
              <span>Change Profile Photo</span>
            {/if}
          </button>

          <div class="space-y-0.5 pt-1">
            <a
              href="/admin/settings/branding"
              onclick={() => (profileMenuOpen = false)}
              class="flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              <Palette class="w-3.5 h-3.5 text-[#5B4DFF]" />
              <span>Admin Logo & Branding</span>
            </a>
            <a
              href="/admin/my-activity"
              onclick={() => (profileMenuOpen = false)}
              class="flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              <Activity class="w-3.5 h-3.5 text-emerald-600" />
              <span>My Activity</span>
            </a>
            <a
              href="/profile"
              onclick={() => (profileMenuOpen = false)}
              class="flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              <User class="w-3.5 h-3.5 text-slate-500" />
              <span>Full Account Profile</span>
            </a>
          </div>
        </div>
      {/if}
    </div>
  </div>
</header>
