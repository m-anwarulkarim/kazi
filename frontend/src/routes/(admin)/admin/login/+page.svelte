<script lang="ts">
  import { goto } from "$app/navigation";
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import {
    describeAuthFailure,
    missingCredentialsFeedback,
    portalAccessFeedback,
    toastAuthFeedback,
  } from "$lib/auth/login-feedback";
  import {
    Shield,
    ShieldCheck,
    Lock,
    Eye,
    EyeOff,
    Flame,
    Loader2,
    ArrowRight,
    Crown,
    Store,
    Bike,
    User,
    CheckCircle2,
    KeyRound,
    Sparkles,
  } from "lucide-svelte";

  // Glass is the dark portal theme; Light and Aurora get the light login.
  const dark = $derived(portalTheme.isGlass);

  let loginInput = $state("");
  let loginPassword = $state("");
  let showPassword = $state(false);

  const isBn = $derived(i18n.isBangla || i18n.locale === "bn");
  let redirectTo = $derived(page.url.searchParams.get("redirect") || "/admin");

  onMount(() => {
    if (auth.isLoggedIn && auth.isAdmin) {
      goto(redirectTo);
    }
  });

  async function handleAdminLogin() {
    const hasId = loginInput.trim() !== "";
    const hasPass = loginPassword.trim() !== "";
    if (!hasId || !hasPass) {
      toastAuthFeedback(
        toast,
        missingCredentialsFeedback(
          i18n.isBangla,
          !hasId && !hasPass ? "both" : !hasId ? "identifier" : "password",
        ),
        goto,
      );
      return;
    }

    const result = await auth.login(loginInput.trim(), loginPassword.trim());
    if (result.success) {
      if (!auth.isAdmin) {
        auth.logout();
        toastAuthFeedback(toast, portalAccessFeedback("admin", i18n.isBangla), goto);
        return;
      }
      toast.success(
        t('welcome_to_the_admin_console'),
      );
      goto(redirectTo);
    } else {
      toastAuthFeedback(
        toast,
        describeAuthFailure(
          { status: result.status, code: result.code, message: result.error },
          i18n.isBangla,
        ),
        goto,
      );
    }
  }
</script>

<svelte:head>
  <title>KAZI Admin Console | Secure Login</title>
</svelte:head>

<div
  data-keep-dark={dark ? '' : undefined}
  class:dark={dark}
  class="min-h-screen bg-[#F4F6FB] dark:bg-[#070913] text-slate-900 dark:text-white flex flex-col justify-between relative overflow-hidden select-none"
>
  <!-- Holographic Glow Background -->
  <div
    class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[130px] pointer-events-none"
  ></div>
  <div
    class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-indigo-600/20 blur-[140px] pointer-events-none"
  ></div>
  <div
    class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-cyan-600/15 blur-[130px] pointer-events-none"
  ></div>

  <!-- Background Grid Pattern -->
  <div
    class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff06_1px,transparent_1px),linear-gradient(to_bottom,#ffffff06_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"
  ></div>

  <!-- Top Header Nav -->
  <header
    class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 sm:py-5 flex items-center justify-between gap-2 sm:gap-4"
  >
    <a href="/" class="flex items-center gap-2.5 sm:gap-3 group min-w-0">
      <div
        class="w-9 h-9 sm:w-10 sm:h-10 rounded-xl sm:rounded-2xl bg-gradient-to-br from-violet-600 to-indigo-600 flex items-center justify-center text-white shadow-lg shadow-violet-500/25 group-hover:scale-105 transition-transform shrink-0"
      >
        <Flame class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div class="min-w-0">
        <div
          class="font-black text-sm sm:text-base text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 min-w-0"
        >
          <span class="whitespace-nowrap">KAZI<span class="hidden sm:inline"> SUPERAPP</span></span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 dark:bg-violet-500/20 text-violet-700 dark:text-violet-300 border border-violet-200 dark:border-violet-500/30 font-black shrink-0"
            >ADMIN</span
          >
        </div>
        <div class="hidden sm:block text-[11px] text-slate-500 dark:text-[#94a3b8] truncate">
          {t('ui_admin_management_console')}
        </div>
      </div>
    </a>

    <div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
      <LanguageSwitcher
        variant="compact"
        class="!h-8.5 !px-2.5 !rounded-full !bg-slate-50 dark:!bg-white/[0.08] !border-slate-300 dark:!border-white/15 !text-slate-800 dark:!text-white hover:!bg-slate-100 dark:hover:!bg-white/[0.15] hover:!text-violet-700 dark:hover:!text-violet-300 shadow-sm shrink-0"
      />
      <a
        href="/"
        class="h-8.5 px-2.5 sm:px-3.5 rounded-full bg-slate-50 dark:bg-white/[0.06] hover:bg-slate-100 dark:hover:bg-white/[0.1] border border-slate-200 dark:border-white/10 text-xs text-slate-700 dark:text-[#cbd5e1] font-semibold transition-all flex items-center gap-1.5 whitespace-nowrap shrink-0"
      >
        <User class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400 shrink-0" />
        <span class="sm:hidden">Site</span>
        <span class="hidden sm:inline">{t('ui_back_to_site')}</span>
      </a>
    </div>
  </header>

  <!-- Main Full-Screen Split Canvas -->
  <main class="relative z-10 w-full max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10 flex-1 flex items-center">
    <div class="w-full grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
      <!-- Left Showcase Panel -->
      <section class="lg:col-span-6 space-y-6 order-2 lg:order-1">
        <div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-violet-100 dark:bg-violet-500/15 border border-violet-200 dark:border-violet-500/30 text-violet-700 dark:text-violet-300 text-xs font-bold">
          <Crown class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400" />
          <span>{t('ui_enterprise_command_console')}</span>
        </div>

        <div class="space-y-3">
          <h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white leading-[1.15]">
            {t('ui_orchestrate_platform_operations_fleet_merc')}
          </h2>
          <p class="text-sm sm:text-base text-slate-600 dark:text-[#cbd5e1]/90 leading-relaxed max-w-xl">
            {t('ui_monitor_live_orders_approve_merchant_onboa')}
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div class="p-4 rounded-2xl bg-white dark:bg-white/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <Sparkles class="w-5 h-5 text-violet-600 dark:text-violet-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('ui_live_telemetry')}</div>
            <p class="text-[11px] text-slate-500 dark:text-[#94a3b8] leading-snug">
              {t('ui_real_time_orders_fleet_revenue_metrics')}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-white dark:bg-white/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <ShieldCheck class="w-5 h-5 text-indigo-600 dark:text-indigo-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('ui_role_based_access')}</div>
            <p class="text-[11px] text-slate-500 dark:text-[#94a3b8] leading-snug">
              {t('ui_granular_permissions_full_audit_logs')}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-white dark:bg-white/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <CheckCircle2 class="w-5 h-5 text-cyan-600 dark:text-cyan-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('ui_merchant_kyb')}</div>
            <p class="text-[11px] text-slate-500 dark:text-[#94a3b8] leading-snug">
              {t('ui_instant_store_review_compliance_tools')}
            </p>
          </div>
        </div>

        <div class="p-4 rounded-2xl bg-white dark:bg-white/[0.03] border border-slate-200 dark:border-white/10 flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-emerald-100 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
            <Lock class="w-5 h-5" />
          </div>
          <div class="min-w-0">
            <div class="text-xs font-bold text-slate-900 dark:text-white">
              {t('ui_end_to_end_encrypted_session')}
            </div>
            <div class="text-[11px] text-slate-500 dark:text-[#94a3b8]">
              {t('ui_protected_with_strict_audit_logging_and_ro')}
            </div>
          </div>
        </div>
      </section>

      <!-- Right Login Card -->
      <section class="lg:col-span-6 order-1 lg:order-2 w-full max-w-md mx-auto lg:ml-auto lg:mr-0">
        <div
          class="bg-white dark:bg-white/[0.04] backdrop-blur-2xl border border-slate-200 dark:border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden"
        >
          <div
            class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-violet-500 via-indigo-500 to-cyan-500"
          ></div>

          <div class="mb-6">
            <div
              class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-violet-100 dark:bg-violet-500/15 border border-violet-200 dark:border-violet-500/30 text-violet-700 dark:text-violet-300 text-xs font-bold mb-3"
            >
              <ShieldCheck class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400" />
              <span>{t('ui_secure_admin_control')}</span>
            </div>
            <h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
              {t('ui_administrator_login')}
            </h1>
            <p class="text-xs sm:text-sm text-slate-500 dark:text-[#94a3b8] mt-1.5 leading-relaxed">
              {t('ui_sign_in_with_your_administrator_credential')}
            </p>
          </div>

          <form
            onsubmit={(e) => {
              e.preventDefault();
              handleAdminLogin();
            }}
            class="space-y-4"
          >
            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <Label for="admin-login-id" class="text-xs font-bold text-slate-700 dark:text-[#cbd5e1]">
                  {t('ui_admin_email_or_phone')}
                </Label>
                <span class="text-[10px] text-violet-600 dark:text-violet-400 font-medium">Super Admin / Staff</span>
              </div>
              <div class="relative">
                <KeyRound class="w-4 h-4 text-slate-500 dark:text-[#94a3b8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="admin-login-id"
                  bind:value={loginInput}
                  autocomplete="username"
                  type="text"
                  placeholder={t('ui_admin_kazi_com_or_01xxxxxxxxx')}
                  class="h-12 pl-10 pr-4 rounded-xl bg-slate-50 dark:bg-white/[0.05] hover:bg-slate-100 dark:hover:bg-white/[0.09] focus:bg-slate-100 dark:focus:bg-white/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-slate-900 dark:caret-white placeholder:text-slate-500 text-sm focus-visible:border-violet-500 focus-visible:ring-2 focus-visible:ring-violet-500/25"
                />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="admin-login-pass" class="text-xs font-bold text-slate-700 dark:text-[#cbd5e1]">
                {t('ui_password')}
              </Label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-500 dark:text-[#94a3b8] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="admin-login-pass"
                  bind:value={loginPassword}
                  autocomplete="current-password"
                  type={showPassword ? "text" : "password"}
                  placeholder={t('ui_enter_admin_password')}
                  class="h-12 pl-10 pr-11 rounded-xl bg-slate-50 dark:bg-white/[0.05] hover:bg-slate-100 dark:hover:bg-white/[0.09] focus:bg-slate-100 dark:focus:bg-white/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-slate-900 dark:caret-white placeholder:text-slate-500 text-sm focus-visible:border-violet-500 focus-visible:ring-2 focus-visible:ring-violet-500/25"
                />
                <button
                  type="button"
                  onclick={() => (showPassword = !showPassword)}
                  class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-500 dark:text-[#94a3b8] hover:text-slate-900 dark:hover:text-white transition-colors cursor-pointer"
                >
                  {#if showPassword}
                    <EyeOff class="w-4 h-4" />
                  {:else}
                    <Eye class="w-4 h-4" />
                  {/if}
                </button>
              </div>
            </div>

            <Button
              type="submit"
              disabled={auth.loading}
              class="w-full h-12 rounded-xl bg-gradient-to-r from-violet-600 via-indigo-600 to-cyan-600 hover:from-violet-500 hover:to-cyan-500 text-white font-bold text-sm shadow-lg shadow-violet-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
            >
              {#if auth.loading}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{t("loading")}</span>
              {:else}
                <Shield class="w-4 h-4" />
                <span>{t('ui_enter_admin_console')}</span>
              {/if}
            </Button>
          </form>

          <!-- Cross Role Login Switcher -->
          <div class="mt-6 pt-5 border-t border-slate-200 dark:border-white/[0.08] space-y-2.5 text-center">
            <p class="text-[11px] text-slate-500 dark:text-[#94a3b8] font-semibold">
              {t('ui_switch_to_another_portal')}
            </p>
            <div class="flex items-center justify-center gap-2 flex-wrap">
              <a
                href="/auth/login"
                class="px-3 py-1.5 rounded-xl bg-slate-50 dark:bg-white/[0.05] hover:bg-slate-100 dark:hover:bg-white/[0.1] border border-slate-200 dark:border-white/10 text-xs text-slate-700 dark:text-[#cbd5e1] font-medium transition-all flex items-center gap-1.5"
              >
                <User class="w-3.5 h-3.5 text-cyan-600 dark:text-cyan-400" />
                <span>{t("customer_login")}</span>
              </a>
              <a
                href="/merchant/login"
                class="px-3 py-1.5 rounded-xl bg-slate-50 dark:bg-white/[0.05] hover:bg-slate-100 dark:hover:bg-white/[0.1] border border-slate-200 dark:border-white/10 text-xs text-slate-700 dark:text-[#cbd5e1] font-medium transition-all flex items-center gap-1.5"
              >
                <Store class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
                <span>{t("merchant_kds")}</span>
              </a>
              <a
                href="/rider/login"
                class="px-3 py-1.5 rounded-xl bg-slate-50 dark:bg-white/[0.05] hover:bg-slate-100 dark:hover:bg-white/[0.1] border border-slate-200 dark:border-white/10 text-xs text-slate-700 dark:text-[#cbd5e1] font-medium transition-all flex items-center gap-1.5"
              >
                <Bike class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
                <span>{t("rider_express")}</span>
              </a>
            </div>
          </div>
        </div>
      </section>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-slate-500">
    <p>
      © 2026 KAZI SuperApp Enterprise. {t('all_rights_reserved')}
    </p>
  </footer>
</div>
