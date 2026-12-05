<script lang="ts">
  import { goto } from "$app/navigation";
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
  <title>KAZI অ্যাডমিন কনসোল | সিকিউর লগইন</title>
</svelte:head>

<div
  data-keep-dark
  class="min-h-screen bg-[#070913] text-white flex flex-col justify-between relative overflow-hidden select-none"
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
    class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex items-center justify-between"
  >
    <a href="/" class="flex items-center gap-3 group">
      <div
        class="w-10 h-10 rounded-2xl bg-gradient-to-br from-violet-600 to-indigo-600 flex items-center justify-center text-white shadow-lg shadow-violet-500/25 group-hover:scale-105 transition-transform"
      >
        <Flame class="w-5 h-5" />
      </div>
      <div>
        <div
          class="font-black text-base text-white tracking-tight flex items-center gap-1.5"
        >
          <span>KAZI SUPERAPP</span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-500/20 text-violet-300 border border-violet-500/30 font-black"
            >ADMIN</span
          >
        </div>
        <div class="text-[11px] text-slate-400">
          {i18n.locale === "bn"
            ? "অ্যাডমিন ও ম্যানেজমেন্ট কনসোল"
            : "Admin & Management Console"}
        </div>
      </div>
    </a>

    <div class="flex items-center gap-2.5">
      <LanguageSwitcher variant="pill" />
      <a
        href="/"
        class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
      >
        <User class="w-3.5 h-3.5 text-violet-400" />
        <span>{i18n.locale === "bn" ? "মূল সাইটে ফিরুন" : "Back to Site"}</span>
      </a>
    </div>
  </header>

  <!-- Main Full-Screen Split Canvas -->
  <main class="relative z-10 w-full max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10 flex-1 flex items-center">
    <div class="w-full grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
      <!-- Left Showcase Panel -->
      <section class="lg:col-span-6 space-y-6 order-2 lg:order-1">
        <div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-violet-500/15 border border-violet-500/30 text-violet-300 text-xs font-bold">
          <Crown class="w-3.5 h-3.5 text-violet-400" />
          <span>{isBn ? 'এন্টারপ্রাইজ কমান্ড কনসোল' : 'Enterprise Command Console'}</span>
        </div>

        <div class="space-y-3">
          <h2 class="text-3xl sm:text-4xl font-black tracking-tight text-white leading-[1.15]">
            {isBn
              ? 'পুরো প্ল্যাটফর্ম, ফ্লিট ও মার্চেন্ট অপারেশন নিয়ন্ত্রণ করুন'
              : 'Orchestrate platform operations, fleet & merchants at scale'}
          </h2>
          <p class="text-sm sm:text-base text-slate-300/90 leading-relaxed max-w-xl">
            {isBn
              ? 'লাইভ অর্ডার মনিটরিং, মার্চেন্ট অ্যাপ্রুভাল, রাইডার জোন ডিসপ্যাচ, সেটেলমেন্ট এবং সিস্টেম সিকিউরিটি সব এক সেন্ট্রাল কনসোলে।'
              : 'Monitor live orders, approve merchant onboarding, manage rider dispatch zones, audit settlements, and control platform security from one place.'}
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div class="p-4 rounded-2xl bg-white/[0.04] border border-white/10 space-y-1.5">
            <Sparkles class="w-5 h-5 text-violet-400" />
            <div class="text-xs font-bold text-white">{isBn ? 'রিয়েল-টাইম টেলিমেট্রি' : 'Live Telemetry'}</div>
            <p class="text-[11px] text-slate-400 leading-snug">
              {isBn ? 'লাইভ অর্ডার, রাইডার ও রেভিনিউ মনিটরিং' : 'Real-time orders, fleet & revenue metrics'}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-white/[0.04] border border-white/10 space-y-1.5">
            <ShieldCheck class="w-5 h-5 text-indigo-400" />
            <div class="text-xs font-bold text-white">{isBn ? 'রোল-ভিত্তিক অ্যাক্সেস' : 'Role-Based Access'}</div>
            <p class="text-[11px] text-slate-400 leading-snug">
              {isBn ? 'সুপার অ্যাডমিন ও স্টাফ পারমিশন কন্ট্রোল' : 'Granular permissions & full audit logs'}
            </p>
          </div>
          <div class="p-4 rounded-2xl bg-white/[0.04] border border-white/10 space-y-1.5">
            <CheckCircle2 class="w-5 h-5 text-cyan-400" />
            <div class="text-xs font-bold text-white">{isBn ? 'মার্চেন্ট ও কেওয়াইবি' : 'Merchant & KYB'}</div>
            <p class="text-[11px] text-slate-400 leading-snug">
              {isBn ? 'স্টোর অ্যাপ্রুভাল ও কমপ্লায়েন্স যাচাই' : 'Instant store review & compliance tools'}
            </p>
          </div>
        </div>

        <div class="p-4 rounded-2xl bg-white/[0.03] border border-white/10 flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-emerald-500/15 text-emerald-400 flex items-center justify-center shrink-0">
            <Lock class="w-5 h-5" />
          </div>
          <div class="min-w-0">
            <div class="text-xs font-bold text-white">
              {isBn ? 'এন্ড-টু-এন্ড এনক্রিপ্টেড সেশন' : 'End-to-End Encrypted Session'}
            </div>
            <div class="text-[11px] text-slate-400">
              {isBn
                ? 'সিকিউর অডিট লগিং ও আইপি মনিটরিং সক্রিয় আছে'
                : 'Protected with strict audit logging and role verification'}
            </div>
          </div>
        </div>
      </section>

      <!-- Right Login Card -->
      <section class="lg:col-span-6 order-1 lg:order-2 w-full max-w-md mx-auto lg:ml-auto lg:mr-0">
        <div
          class="bg-white/[0.04] backdrop-blur-2xl border border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden"
        >
          <div
            class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-violet-500 via-indigo-500 to-cyan-500"
          ></div>

          <div class="mb-6">
            <div
              class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-violet-500/15 border border-violet-500/30 text-violet-300 text-xs font-bold mb-3"
            >
              <ShieldCheck class="w-3.5 h-3.5 text-violet-400" />
              <span>{isBn ? "সিকিউর অ্যাডমিন কন্ট্রোল" : "Secure Admin Control"}</span>
            </div>
            <h1 class="text-2xl sm:text-3xl font-black text-white tracking-tight">
              {isBn ? "অ্যাডমিনিস্ট্রেটর লগইন" : "Administrator Login"}
            </h1>
            <p class="text-xs sm:text-sm text-slate-400 mt-1.5 leading-relaxed">
              {isBn
                ? "প্ল্যাটফর্ম ম্যানেজমেন্ট, ফ্লিট কন্ট্রোল ও অ্যানালিটিক্স অ্যাক্সেস করতে আপনার অ্যাডমিন ক্রেডেনশিয়াল ব্যবহার করুন।"
                : "Sign in with your administrator credentials to manage the platform, fleet, and analytics."}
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
                <Label for="admin-login-id" class="text-xs font-bold text-slate-300">
                  {isBn ? "অ্যাডমিন ইমেইল অথবা ফোন" : "Admin Email or Phone"}
                </Label>
                <span class="text-[10px] text-violet-400 font-medium">Super Admin / Staff</span>
              </div>
              <div class="relative">
                <KeyRound class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="admin-login-id"
                  bind:value={loginInput}
                  autocomplete="username"
                  type="text"
                  placeholder={isBn ? "admin@kazi.com অথবা 01XXXXXXXXX" : "admin@kazi.com or 01XXXXXXXXX"}
                  class="h-12 pl-10 pr-4 rounded-xl bg-white/[0.05] hover:bg-white/[0.09] focus:bg-white/[0.09] border-white/15 text-white caret-white placeholder:text-slate-500 text-sm focus-visible:border-violet-500 focus-visible:ring-2 focus-visible:ring-violet-500/25"
                />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="admin-login-pass" class="text-xs font-bold text-slate-300">
                {isBn ? "পাসওয়ার্ড" : "Password"}
              </Label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                <Input
                  id="admin-login-pass"
                  bind:value={loginPassword}
                  autocomplete="current-password"
                  type={showPassword ? "text" : "password"}
                  placeholder={isBn ? "অ্যাডমিন পাসওয়ার্ড দিন" : "Enter admin password"}
                  class="h-12 pl-10 pr-11 rounded-xl bg-white/[0.05] hover:bg-white/[0.09] focus:bg-white/[0.09] border-white/15 text-white caret-white placeholder:text-slate-500 text-sm focus-visible:border-violet-500 focus-visible:ring-2 focus-visible:ring-violet-500/25"
                />
                <button
                  type="button"
                  onclick={() => (showPassword = !showPassword)}
                  class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white transition-colors cursor-pointer"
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
                <span>{isBn ? "অ্যাডমিন কনসোলে প্রবেশ করুন" : "Enter Admin Console"}</span>
              {/if}
            </Button>
          </form>

          <!-- Cross Role Login Switcher -->
          <div class="mt-6 pt-5 border-t border-white/[0.08] space-y-2.5 text-center">
            <p class="text-[11px] text-slate-400 font-semibold">
              {isBn ? "অন্যান্য পোর্টালে যেতে চান?" : "Switch to another portal?"}
            </p>
            <div class="flex items-center justify-center gap-2 flex-wrap">
              <a
                href="/auth/login"
                class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
              >
                <User class="w-3.5 h-3.5 text-cyan-400" />
                <span>{t("customer_login")}</span>
              </a>
              <a
                href="/merchant/login"
                class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
              >
                <Store class="w-3.5 h-3.5 text-amber-400" />
                <span>{t("merchant_kds")}</span>
              </a>
              <a
                href="/rider/login"
                class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
              >
                <Bike class="w-3.5 h-3.5 text-emerald-400" />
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
      © 2026 KAZI SuperApp Enterprise. {i18n.locale === "bn"
        ? "সর্বস্বত্ব সংরক্ষিত।"
        : "All rights reserved."}
    </p>
  </footer>
</div>
