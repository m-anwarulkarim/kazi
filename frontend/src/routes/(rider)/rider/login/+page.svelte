<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import AuthAlert from "$lib/components/auth/AuthAlert.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import {
    describeAuthFailure,
    missingCredentialsFeedback,
    portalAccessFeedback,
    wrongPortalFeedback,
    type AuthFeedback,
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

  let loginInput = $state("");
  let loginPassword = $state("");
  let showPassword = $state(false);
  let feedback = $state<AuthFeedback | null>(null);

  const isBn = $derived(i18n.isBangla);
  let redirectTo = $derived(page.url.searchParams.get("redirect") || "/rider");

  onMount(() => {
    if (auth.isLoggedIn && auth.isRider) {
      goto(redirectTo);
    }
  });

  async function handleRiderLogin() {
    feedback = null;
    const hasId = loginInput.trim() !== "";
    const hasPass = loginPassword.trim() !== "";
    if (!hasId || !hasPass) {
      feedback = missingCredentialsFeedback(
        i18n.isBangla,
        !hasId && !hasPass ? "both" : !hasId ? "identifier" : "password",
      );
      return;
    }

    const result = await auth.login(loginInput.trim(), loginPassword.trim());
    if (!result.success) {
      feedback = describeAuthFailure(
        { status: result.status, code: result.code, message: result.error },
        i18n.isBangla,
      );
      return;
    }

    if (!auth.isRider) {
      const role = auth.role;
      if (role === "customer") {
        toast.info(
          i18n.isBangla
            ? "আপনার অ্যাকাউন্ট সফলভাবে লগইন হয়েছে। রাইডার হতে ভেরিফিকেশন তথ্য দিন।"
            : "Signed in successfully! Please complete your rider verification."
        );
        goto("/rider/onboarding");
        return;
      }
      auth.logout();
      if (role !== "customer") {
        feedback = wrongPortalFeedback("rider", role, i18n.isBangla);
        return;
      }
      feedback = portalAccessFeedback("rider", i18n.isBangla);
      return;
    }
    toast.success(i18n.isBangla ? "রাইডার পোর্টালে স্বাগতম!" : "Welcome to the rider portal!");
    goto(redirectTo);
  }
</script>

<svelte:head>
  <title>{isBn ? 'KAZI রাইডার ফ্লিট | ডেলিভারি পার্টনার লগইন' : 'KAZI Rider Fleet | Delivery Partner Login'}</title>
</svelte:head>

<div
  class="min-h-screen bg-[#07130f] text-white flex flex-col justify-between relative overflow-hidden select-none"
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
    class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex items-center justify-between"
  >
    <a href="/" class="flex items-center gap-3 group">
      <div
        class="w-10 h-10 rounded-2xl bg-gradient-to-br from-emerald-500 via-teal-600 to-cyan-600 flex items-center justify-center text-white shadow-lg shadow-emerald-500/25 group-hover:scale-105 transition-transform"
      >
        <Bike class="w-5 h-5" />
      </div>
      <div>
        <div
          class="font-black text-base text-white tracking-tight flex items-center gap-1.5"
        >
          <span>KAZI SUPERAPP</span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 font-black"
            >RIDER</span
          >
        </div>
        <div class="text-[11px] text-slate-400">
          {isBn ? 'ডেলিভারি হিরো ও রাইডার ফ্লিট' : 'Delivery Hero & Rider Fleet'}
        </div>
      </div>
    </a>

    <!-- Top Right Actions: Language Switcher & Back Link -->
    <div class="flex items-center gap-2.5">
      <LanguageSwitcher
        variant="compact"
        class="!h-8.5 !px-2.5 !rounded-full !bg-white/[0.08] !border-white/15 !text-white hover:!bg-white/[0.15] hover:!text-emerald-300 shadow-sm"
      />

      <a
        href="/"
        class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
      >
        <User class="w-3.5 h-3.5 text-emerald-400" />
        <span>{isBn ? 'মূল সাইটে ফিরুন' : 'Back to main site'}</span>
      </a>
    </div>
  </header>

  <!-- Main Login Card Canvas -->
  <main class="relative z-10 w-full max-w-md mx-auto px-4 py-8">
    <div
      class="bg-white/[0.04] backdrop-blur-2xl border border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden"
    >
      <!-- Top Accent Glow Stripe -->
      <div
        class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-emerald-400 via-teal-500 to-cyan-500"
      ></div>

      <!-- Role Badge & Header -->
      <div class="text-center mb-6">
        <div
          class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 text-xs font-bold mb-3"
        >
          <Bike class="w-4 h-4 text-emerald-400" />
          <span>{isBn ? 'রাইডার ফ্লিট পোর্টাল' : 'Rider Fleet Portal'}</span>
        </div>
        <h1 class="text-2xl font-black text-white tracking-tight">
          {isBn ? 'রাইডার লগইন' : 'Rider Login'}
        </h1>
        <p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
          {isBn
            ? 'লাইভ অর্ডার পিকআপ, দ্রুত জিপিএস ডেলিভারি ও রিয়েল-টাইম আর্নিং ট্র্যাক করতে লগইন করুন।'
            : 'Log in to accept live orders, navigate with GPS, and track real-time earnings.'}
        </p>
      </div>

      <!-- Form Inputs -->
      <form
        onsubmit={(e) => {
          e.preventDefault();
          handleRiderLogin();
        }}
        class="space-y-4"
      >
        <div class="space-y-1.5">
          <label
            for="rider-login-id"
            class="text-xs font-bold text-slate-300 flex items-center justify-between"
          >
            <span>{isBn ? 'রাইডার ফোন অথবা ইমেইল' : 'Rider Phone or Email'}</span>
            <span class="text-[10px] text-emerald-400 font-normal"
              >Delivery Hero</span
            >
          </label>
          <div class="relative">
            <Bike
              class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
            />
            <input
              id="rider-login-id"
              bind:value={loginInput}
              oninput={() => (feedback = null)}
              autocomplete="username"
              type="text"
              placeholder={isBn ? 'rider@kazi.com অথবা 01XXXXXXXXX' : 'rider@kazi.com or 01XXXXXXXXX'}
              class="w-full pl-10 pr-4 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 focus:bg-white/[0.08] transition-all"
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <label for="rider-login-pass" class="text-xs font-bold text-slate-300"
            >{isBn ? 'পাসওয়ার্ড' : 'Password'}</label
          >
          <div class="relative">
            <Lock
              class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
            />
            <input
              id="rider-login-pass"
              bind:value={loginPassword}
              oninput={() => (feedback = null)}
              autocomplete="current-password"
              type={showPassword ? "text" : "password"}
              placeholder={isBn ? 'রাইডার পাসওয়ার্ড দিন' : 'Enter rider password'}
              class="w-full pl-10 pr-11 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 focus:bg-white/[0.08] transition-all"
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

        <AuthAlert {feedback} variant="dark" onDismiss={() => (feedback = null)} />

        <Button
          type="submit"
          disabled={auth.loading}
          class="w-full h-11 rounded-2xl bg-gradient-to-r from-emerald-500 via-teal-600 to-cyan-600 hover:from-emerald-600 hover:to-cyan-700 text-white font-bold text-sm shadow-lg shadow-emerald-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
        >
          {#if auth.loading}
            <Loader2 class="w-4 h-4 animate-spin" />
            <span>{isBn ? 'যাচাই করা হচ্ছে...' : 'Verifying...'}</span>
          {:else}
            <Navigation class="w-4 h-4" />
            <span>{isBn ? 'রাইডার পোর্টালে প্রবেশ করুন' : 'Sign In to Rider Portal'}</span>
          {/if}
        </Button>

        <div class="text-center pt-1">
          <a
            href="/rider/register"
            class="text-xs text-emerald-400 hover:text-emerald-300 font-bold hover:underline inline-flex items-center justify-center gap-1.5 transition-colors text-center"
          >
            <span>{isBn ? 'নতুন? রাইডার হিসেবে সাইন আপ করুন' : 'New here? Sign up as a rider'}</span>
            <ArrowRight class="w-3.5 h-3.5" />
          </a>
        </div>
      </form>

      <!-- New Rider Registration Callout -->
      <div
        class="mt-5 p-4 rounded-2xl bg-gradient-to-br from-emerald-500/10 via-teal-500/10 to-transparent border border-emerald-500/30 text-left"
      >
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div
              class="w-10 h-10 rounded-xl bg-emerald-500/20 text-emerald-400 flex items-center justify-center shrink-0"
            >
              <Bike class="w-5 h-5" />
            </div>
            <div class="min-w-0">
              <div class="text-sm font-bold text-white tracking-tight">
                {isBn ? 'নতুন রাইডার হতে চান?' : 'Want to become a Rider?'}
              </div>
              <div class="text-[11px] text-slate-400">
                {isBn
                  ? 'বাইক বা সাইকেল চালিয়ে আয় করতে এখনই সাইন আপ করুন'
                  : 'Drive a bike or bicycle to start earning today'}
              </div>
            </div>
          </div>
          <a
            href="/rider/register"
            class="px-3.5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-white text-xs font-bold transition-all shadow-md shadow-emerald-500/20 shrink-0 flex items-center gap-1.5"
          >
            <span>{isBn ? 'সাইন আপ করুন' : 'Sign Up'}</span>
            <ArrowRight class="w-3.5 h-3.5" />
          </a>
        </div>
        <div
          class="mt-3 pt-3 border-t border-emerald-500/20 flex items-center justify-between text-[11px] text-slate-400"
        >
          <span>{isBn ? 'সাধারণ কাস্টমার অ্যাকাউন্ট?' : 'Standard Customer Account?'}</span>
          <a
            href="/auth/login"
            class="text-emerald-400 hover:text-emerald-300 font-semibold hover:underline flex items-center gap-1"
          >
            <span>{isBn ? 'কাস্টমার লগইন' : 'Customer Login'}</span>
            <ArrowRight class="w-3 h-3" />
          </a>
        </div>
      </div>

      <!-- Rider Perks -->
      <div
        class="mt-6 pt-5 border-t border-white/[0.08] grid grid-cols-2 gap-2 text-center text-[10px] text-slate-400"
      >
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <DollarSign class="w-3.5 h-3.5 text-emerald-400 mx-auto mb-1" />
          <span>{isBn ? 'প্রতি অর্ডারে তাৎক্ষণিক কমিশন' : 'Instant earnings per order'}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Zap class="w-3.5 h-3.5 text-cyan-400 mx-auto mb-1" />
          <span>{isBn ? 'ফ্লেক্সিবল শিফট ও লাইভ ম্যাপ' : 'Flexible shifts & live map'}</span>
        </div>
      </div>
    </div>

    <!-- Cross Role Login Switcher -->
    <div
      class="mt-6 p-4 rounded-2xl bg-white/[0.02] border border-white/[0.06] text-center space-y-2"
    >
      <p class="text-xs text-slate-400 font-semibold">
        {isBn ? 'অন্যান্য পোর্টালে যেতে চান?' : 'Looking for another portal?'}
      </p>
      <div class="flex items-center justify-center gap-2 flex-wrap">
        <a
          href="/auth/login"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <User class="w-3.5 h-3.5 text-cyan-400" />
          <span>{isBn ? 'কাস্টমার লগইন' : 'Customer Login'}</span>
        </a>
        <a
          href="/merchant/login"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <Store class="w-3.5 h-3.5 text-amber-400" />
          <span>{isBn ? 'মার্চেন্ট পোর্টাল' : 'Merchant Portal'}</span>
        </a>
        <a
          href="/admin/login"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <Shield class="w-3.5 h-3.5 text-violet-400" />
          <span>{isBn ? 'অ্যাডমিন কনসোল' : 'Admin Console'}</span>
        </a>
      </div>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-slate-500">
    <p>{isBn ? '© ২০২৬ KAZI SuperApp Rider Fleet. সর্বস্বত্ব সংরক্ষিত।' : '© 2026 KAZI SuperApp Rider Fleet. All rights reserved.'}</p>
  </footer>
</div>
