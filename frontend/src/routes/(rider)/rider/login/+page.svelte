<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { portalTheme } from "$lib/stores/portal-theme.svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import CountrySwitcher from "$lib/components/shared/country-switcher.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import { looksLikeEmail, normalizePhone, normalizePhoneForCountry } from "$lib/auth/phone";
  import {
    describeAuthFailure,
    missingCredentialsFeedback,
    portalAccessFeedback,
    toastAuthFeedback,
    wrongPortalFeedback,
  } from "$lib/auth/login-feedback";
  import {
    Bike,
    Navigation,
    Zap,
    Lock,
    Eye,
    EyeOff,
    Loader2,
    Shield,
    Store,
    User,
    DollarSign,
    CheckCircle2,
    ArrowRight,
  } from "lucide-svelte";

  // Glass is the dark portal theme; Light and Aurora get the light login.
  const dark = $derived(portalTheme.isGlass);

  let loginInput = $state("");
  let loginPassword = $state("");
  let showPassword = $state(false);

  const isBn = $derived(i18n.isBangla);
  let redirectTo = $derived(page.url.searchParams.get("redirect") || "/rider");

  onMount(() => {
    if (auth.isLoggedIn && auth.isRider) {
      goto(redirectTo);
    }
  });

  async function handleRiderLogin() {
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

    const rawId = loginInput.trim();
    const normalizedId = rawId.includes("@") && looksLikeEmail(rawId)
      ? rawId
      : normalizePhoneForCountry(rawId, country.code) ?? normalizePhone(rawId) ?? rawId;
    const result = await auth.login(normalizedId, loginPassword.trim());
    if (!result.success) {
      toastAuthFeedback(
        toast,
        describeAuthFailure(
          { status: result.status, code: result.code, message: result.error },
          i18n.isBangla,
        ),
        goto,
      );
      return;
    }

    if (!auth.isRider) {
      const role = auth.role;
      if (role === "customer") {
        toast.info(
          t('signed_in_successfully_please_complete_your_rider')
        );
        goto("/rider/onboarding");
        return;
      }
      auth.logout();
      if ((role as string) !== "customer") {
        toastAuthFeedback(toast, wrongPortalFeedback("rider", role, i18n.isBangla), goto);
        return;
      }
      toastAuthFeedback(toast, portalAccessFeedback("rider", i18n.isBangla), goto);
      return;
    }
    toast.success(t('welcome_to_the_rider_portal'));
    goto(redirectTo);
  }
</script>

<svelte:head>
  <title>{t('kazi_rider_fleet_delivery_partner_login')}</title>
</svelte:head>

<div
  data-keep-dark={dark ? '' : undefined}
  class:dark={dark}
  class="min-h-screen bg-[#F4F6FB] dark:bg-[#07130f] text-slate-900 dark:text-white flex flex-col justify-between relative overflow-hidden select-none"
>
  <!-- Holographic Energetic Emerald Glow Background -->
  <div
    class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-emerald-500/20 blur-[130px] pointer-events-none"
  ></div>
  <div
    class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-cyan-600/20 blur-[140px] pointer-events-none"
  ></div>
  <div
    class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-teal-500/15 blur-[130px] pointer-events-none"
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
        class="w-9 h-9 sm:w-10 sm:h-10 rounded-xl sm:rounded-2xl bg-gradient-to-br from-emerald-500 via-teal-600 to-cyan-600 flex items-center justify-center text-white shadow-lg shadow-emerald-500/25 group-hover:scale-105 transition-transform shrink-0"
      >
        <Bike class="w-4 h-4 sm:w-5 sm:h-5" />
      </div>
      <div class="min-w-0">
        <div
          class="font-black text-sm sm:text-base text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 min-w-0"
        >
          <span class="whitespace-nowrap">KAZI<span class="hidden sm:inline"> SUPERAPP</span></span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-emerald-100 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-500/30 font-black shrink-0"
            >RIDER</span
          >
        </div>
        <div class="hidden sm:block text-[11px] text-muted-foreground truncate">
          {t('delivery_hero_rider_fleet')}
        </div>
      </div>
    </a>

    <!-- Top Right Actions: Language Switcher & Back Link -->
    <div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
      <LanguageSwitcher
        variant="compact"
        class="!h-8.5 !px-2.5 !rounded-full !bg-background/[0.08] !border-slate-300 dark:!border-white/15 !text-slate-800 dark:!text-white hover:!bg-background/[0.15] hover:!text-emerald-700 dark:hover:!text-emerald-300 shadow-sm shrink-0"
      />

      <a
        href="/"
        class="h-8.5 px-2.5 sm:px-3.5 rounded-full bg-background/[0.06] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground/70 font-semibold transition-all flex items-center gap-1.5 whitespace-nowrap shrink-0"
      >
        <User class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
        <span class="sm:hidden">Site</span>
        <span class="hidden sm:inline">{t('back_to_main_site_134')}</span>
      </a>
    </div>
  </header>

  <!-- Main Full-Screen Split Canvas -->
  <main class="relative z-10 w-full max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10 flex-1 flex items-center">
    <div class="w-full grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
      <!-- Left Showcase Panel -->
      <section class="lg:col-span-6 space-y-6 order-2 lg:order-1">
        <div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-100 dark:bg-emerald-500/15 border border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 text-xs font-bold">
          <Navigation class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
          <span>{t('ui_smart_rider_fleet')}</span>
        </div>

        <div class="space-y-3">
          <h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white leading-[1.15]">
            {t('ui_deliver_smarter_across_zones_earn_faster_e')}
          </h2>
          <p class="text-sm sm:text-base text-muted-foreground/70/90 leading-relaxed max-w-xl">
            {t('ui_live_gps_routing_smart_order_batching_inst')}
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <DollarSign class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('instant_earnings_per_order')}</div>
            <p class="text-[11px] text-muted-foreground leading-snug">
              {t('ui_real_time_earnings_bonus_tracking')}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <Zap class="w-5 h-5 text-cyan-600 dark:text-cyan-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('flexible_shifts_live_map')}</div>
            <p class="text-[11px] text-muted-foreground leading-snug">
              {t('ui_go_online_anytime_in_high_demand_zones')}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
            <Shield class="w-5 h-5 text-teal-600 dark:text-teal-400" />
            <div class="text-xs font-bold text-slate-900 dark:text-white">{t('ui_lbl_24_7_sos_safety')}</div>
            <p class="text-[11px] text-muted-foreground leading-snug">
              {t('ui_one_tap_emergency_dispatch_live_help')}
            </p>
          </div>
        </div>

        <!-- New Rider Registration Callout -->
        <div class="p-4 sm:p-5 rounded-2xl bg-gradient-to-br from-emerald-500/15 via-teal-500/10 to-transparent border border-emerald-200 dark:border-emerald-500/30">
          <div class="flex items-center justify-between gap-4">
            <div class="flex items-center gap-3 min-w-0">
              <div class="w-11 h-11 rounded-xl bg-emerald-100 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
                <Bike class="w-5 h-5" />
              </div>
              <div class="min-w-0">
                <div class="text-sm font-bold text-slate-900 dark:text-white tracking-tight">
                  {t('want_to_become_a_rider')}
                </div>
                <div class="text-xs text-muted-foreground/70/80">
                  {t('drive_a_bike_or_bicycle_to_start_earning_today')}
                </div>
              </div>
            </div>
            <a
              href="/rider/register"
              class="px-4 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-white text-xs font-bold transition-all shadow-md shadow-emerald-500/20 shrink-0 flex items-center gap-1.5"
            >
              <span>{t('sign_up')}</span>
              <ArrowRight class="w-3.5 h-3.5" />
            </a>
          </div>
        </div>
      </section>

      <!-- Right Login Card -->
      <section class="lg:col-span-6 order-1 lg:order-2 w-full max-w-md mx-auto lg:ml-auto lg:mr-0">
        <div class="bg-background/[0.04] backdrop-blur-2xl border border-slate-200 dark:border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden">
          <div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-emerald-400 via-teal-500 to-cyan-500"></div>

          <div class="mb-6">
            <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/15 border border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 text-xs font-bold mb-3">
              <Bike class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
              <span>{t('rider_fleet_portal')}</span>
            </div>
            <h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
              {t('rider_login')}
            </h1>
            <p class="text-xs sm:text-sm text-muted-foreground mt-1.5 leading-relaxed">
              {t('log_in_to_accept_live_orders_navigate_with_gps_and')}
            </p>
          </div>

          <form
            onsubmit={(e) => {
              e.preventDefault();
              handleRiderLogin();
            }}
            class="space-y-4"
          >
            <div class="space-y-1.5">
              <div class="relative z-20 flex items-center justify-between gap-2">
                <Label for="rider-login-id" class="text-xs font-bold text-muted-foreground/70">
                  {t('rider_phone_or_email')}
                </Label>
                <CountrySwitcher tone="dark" />
              </div>
              <div class="relative">
                <Bike class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="rider-login-id"
                  bind:value={loginInput}
                  autocomplete="username"
                  type="text"
                  placeholder={`rider@kazi.com / ${getCountryPlaceholders(country.code, country.current).phone}`}
                  class="h-12 pl-10 pr-4 rounded-xl bg-background/[0.05] hover:bg-background/[0.09] focus:bg-background/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-slate-900 dark:caret-white placeholder:text-muted-foreground text-sm focus-visible:border-emerald-500 focus-visible:ring-2 focus-visible:ring-emerald-500/25"
                />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="rider-login-pass" class="text-xs font-bold text-muted-foreground/70">
                {t('password')}
              </Label>
              <div class="relative">
                <Lock class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="rider-login-pass"
                  bind:value={loginPassword}
                  autocomplete="current-password"
                  type={showPassword ? "text" : "password"}
                  placeholder={t('enter_rider_password')}
                  class="h-12 pl-10 pr-11 rounded-xl bg-background/[0.05] hover:bg-background/[0.09] focus:bg-background/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-slate-900 dark:caret-white placeholder:text-muted-foreground text-sm focus-visible:border-emerald-500 focus-visible:ring-2 focus-visible:ring-emerald-500/25"
                />
                <button
                  type="button"
                  onclick={() => (showPassword = !showPassword)}
                  class="absolute right-3.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-slate-900 dark:hover:text-white transition-colors cursor-pointer"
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
              class="w-full h-12 rounded-xl bg-gradient-to-r from-emerald-500 via-teal-600 to-cyan-600 hover:from-emerald-600 hover:to-cyan-700 text-white font-bold text-sm shadow-lg shadow-emerald-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
            >
              {#if auth.loading}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{t('verifying')}</span>
              {:else}
                <Navigation class="w-4 h-4" />
                <span>{t('sign_in_to_rider_portal')}</span>
              {/if}
            </Button>

            <div class="text-center pt-1">
              <a
                href="/rider/register"
                class="text-xs text-emerald-600 dark:text-emerald-400 hover:text-emerald-700 dark:hover:text-emerald-300 font-bold hover:underline inline-flex items-center justify-center gap-1.5 transition-colors"
              >
                <span>{t('new_here_sign_up_as_a_rider')}</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </a>
            </div>
          </form>

          <!-- Cross Role Login Switcher -->
          <div class="mt-6 pt-5 border-t border-slate-200 dark:border-white/[0.08] space-y-2.5 text-center">
            <p class="text-[11px] text-muted-foreground font-semibold">
              {t('looking_for_another_portal')}
            </p>
            <div class="flex items-center justify-center gap-2 flex-wrap">
              <a
                href="/auth/login"
                class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground/70 font-medium transition-all flex items-center gap-1.5"
              >
                <User class="w-3.5 h-3.5 text-cyan-600 dark:text-cyan-400" />
                <span>{t('customer_login')}</span>
              </a>
              <a
                href="/merchant/login"
                class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground/70 font-medium transition-all flex items-center gap-1.5"
              >
                <Store class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
                <span>{t('merchant_portal')}</span>
              </a>
              <a
                href="/admin/login"
                class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground/70 font-medium transition-all flex items-center gap-1.5"
              >
                <Shield class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400" />
                <span>{t('admin_console')}</span>
              </a>
            </div>
          </div>
        </div>
      </section>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-muted-foreground">
    <p>{t('2026_kazi_superapp_rider_fleet_all_rights_reserved')}</p>
  </footer>
</div>
