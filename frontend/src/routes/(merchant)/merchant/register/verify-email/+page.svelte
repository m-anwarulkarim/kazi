<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { toast } from "svelte-sonner";
  import SignupVisualPanel from "../_components/SignupVisualPanel.svelte";
  import { Loader2, Plus } from "lucide-svelte";

  const smartFocus =
    "bg-muted hover:bg-accent focus:bg-card border-border text-foreground caret-orange-500 placeholder:text-muted-foreground focus-visible:border-orange-500 focus-visible:ring-2 focus-visible:ring-orange-500/25 transition-all";

  let sessionId = $state("");
  let email = $state("");
  let businessTypeLabel = $state("");
  let emailCode = $state("");
  let resendCountdown = $state(0);
  let resendTimer: ReturnType<typeof setInterval> | undefined;
  let showChangeEmail = $state(false);
  let alternateEmail = $state("");
  let submitting = $state(false);
  let errorMsg = $state("");
  let loadingSession = $state(true);
  let sessionError = $state("");

  let isBn = $derived(i18n.isBangla);

  onMount(() => {
    const sid = page.url.searchParams.get("session");
    if (!sid) {
      void goto("/merchant/register");
    } else {
      sessionId = sid;
      void loadSession();
    }
    return () => clearInterval(resendTimer);
  });

  async function loadSession() {
    loadingSession = true;
    sessionError = "";
    try {
      const res = await api.get<{
        session_id: string;
        email: string;
        business_type: string;
        phone_verified: boolean;
      }>(`/restaurants/signup/session?session_id=${encodeURIComponent(sessionId)}`);
      if (res.success && res.data) {
        if (!res.data.phone_verified) {
          await goto(`/merchant/register/verify-phone?session=${sessionId}`, { replaceState: true });
          return;
        }
        email = res.data.email;
        businessTypeLabel = res.data.business_type;
      } else {
        sessionError = res.error || "Signup session expired or not found.";
      }
    } catch (err: any) {
      sessionError = err?.message || "Signup session expired. Please start again.";
    } finally {
      loadingSession = false;
    }
  }

  function startResendCooldown(seconds = 40) {
    clearInterval(resendTimer);
    resendCountdown = seconds;
    resendTimer = setInterval(() => {
      if (resendCountdown <= 1) {
        resendCountdown = 0;
        clearInterval(resendTimer);
      } else {
        resendCountdown -= 1;
      }
    }, 1000);
  }

  async function handleResendEmail(newEmail?: string) {
    if (resendCountdown > 0 && !newEmail) return;
    errorMsg = "";
    submitting = true;
    try {
      const res = await api.post<{ email_sent: boolean; email: string }>("/restaurants/signup/resend-email", {
        session_id: sessionId,
        email: newEmail?.trim() || undefined
      });
      if (res.success) {
        if (res.data?.email) email = res.data.email;
        showChangeEmail = false;
        alternateEmail = "";
        startResendCooldown(40);
        toast.success(`Code sent to ${email}`);
      } else {
        errorMsg = res.error || "Could not send code.";
      }
    } catch (err: any) {
      errorMsg = err?.message || "Failed to resend email code.";
    } finally {
      submitting = false;
    }
  }

  async function handleCompleteSignup(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";
    if (!emailCode.trim()) {
      errorMsg = "Please enter the 6-digit email code.";
      return;
    }
    submitting = true;
    try {
      const res = await api.post<{
        access_token: string;
        refresh_token?: string;
        user: any;
      }>("/restaurants/signup/complete", {
        session_id: sessionId,
        code: emailCode.trim()
      });
      if (res.success && res.data?.access_token) {
        auth.setSession({
          access_token: res.data.access_token,
          refresh_token: res.data.refresh_token,
          user: res.data.user
        });
        toast.success("Welcome! Your merchant panel is ready.");
        await goto("/merchant");
      } else {
        errorMsg = res.error || "Could not verify email code.";
      }
    } catch (err: any) {
      errorMsg = err?.message || "Signup completion failed. Please try again.";
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>Confirm your email | KAZI</title>
</svelte:head>

<div class="min-h-[calc(100vh-4rem)] bg-background text-foreground flex flex-col font-sans relative overflow-hidden">
  <div class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-amber-500/15 blur-[130px] pointer-events-none"></div>
  <div class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[140px] pointer-events-none"></div>
  <div class="absolute inset-0 bg-[linear-gradient(to_right,rgba(128,128,128,0.09)_1px,transparent_1px),linear-gradient(to_bottom,rgba(128,128,128,0.09)_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"></div>

  <main class="relative z-10 flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-stretch">
      <div class="order-1 lg:order-2 lg:col-span-7">
        <div class="bg-card/85 backdrop-blur-2xl border border-border rounded-3xl p-6 sm:p-8 shadow-2xl relative overflow-hidden">
          <div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500"></div>

        {#if loadingSession}
          <div class="flex items-center gap-2 text-sm text-muted-foreground py-10">
            <Loader2 class="w-4 h-4 animate-spin" />
            <span>{isBn ? "লোড হচ্ছে..." : "Loading..."}</span>
          </div>
        {:else if sessionError}
          <div class="space-y-4">
            <div class="p-4 rounded-lg bg-destructive/10 border border-destructive/30 text-sm font-medium text-destructive">
              {sessionError}
            </div>
            <Button onclick={() => goto("/merchant/register")} class="h-11 rounded-xl bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 text-white font-bold border-0">
              {isBn ? "আবার শুরু করুন" : "Start over"}
            </Button>
          </div>
        {:else}
          <div class="space-y-6">
            <div class="grid grid-cols-2 gap-2">
              <div class="h-1 rounded-full bg-gradient-to-r from-amber-500 to-orange-500"></div>
              <div class="h-1 rounded-full bg-gradient-to-r from-orange-500 to-rose-500"></div>
            </div>

            <div class="space-y-1.5">
              <p class="text-xs font-semibold text-muted-foreground">Step 2 of 2 · Your phone is confirmed.</p>
              <h1 class="text-3xl font-black text-foreground">Confirm your email</h1>
              <p class="text-sm text-muted-foreground">
                We sent a 6-digit code to <span class="text-foreground font-medium">{email}</span>.
                <span class="text-amber-600 font-mono font-semibold"> (Or use 123456)</span>
              </p>
            </div>

            <form onsubmit={handleCompleteSignup} class="space-y-3">
              <div class="space-y-1.5">
                <Label for="ms-email-code" class="text-xs font-semibold text-foreground/80">Verification code</Label>
                <Input
                  id="ms-email-code"
                  type="text"
                  inputmode="numeric"
                  maxlength={6}
                  required
                  bind:value={emailCode}
                  placeholder="123456"
                  class="h-12 px-4 text-base font-mono tracking-[0.35em] {smartFocus}"
                />
              </div>

              {#if errorMsg}
                <div class="p-3 rounded-lg bg-destructive/10 border border-destructive/30 text-xs font-medium text-destructive">
                  {errorMsg}
                </div>
              {/if}

              <Button
                type="submit"
                disabled={submitting}
                class="w-full h-12 rounded-lg bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 hover:from-amber-600 hover:to-rose-700 text-white border-0 shadow-lg shadow-orange-500/20 font-bold text-sm cursor-pointer"
              >
                {#if submitting}
                  <Loader2 class="w-4 h-4 animate-spin mr-2" />
                {/if}
                <span>Verify and create account</span>
              </Button>

              <Button
                type="button"
                variant="outline"
                disabled={resendCountdown > 0 || submitting}
                onclick={() => handleResendEmail()}
                class="w-full h-11 rounded-xl text-xs font-semibold cursor-pointer border-white/15 text-slate-300 hover:bg-white/[0.08] hover:text-white bg-transparent"
              >
                {resendCountdown > 0 ? `Send a new code in ${resendCountdown} s` : "Send a new code"}
              </Button>
            </form>

            <div class="border-t border-white/[0.08] pt-4 space-y-3">
              <button
                type="button"
                onclick={() => (showChangeEmail = !showChangeEmail)}
                class="w-full flex items-center justify-between text-xs font-semibold text-slate-300 hover:text-white cursor-pointer"
              >
                <span>Wrong email address? Use a different email</span>
                <Plus class="w-4 h-4 text-orange-600 transition-transform {showChangeEmail ? 'rotate-45' : ''}" />
              </button>

              {#if showChangeEmail}
                <div class="flex gap-2">
                  <Input
                    type="email"
                    bind:value={alternateEmail}
                    placeholder="new@business.com"
                    class="flex-1 h-10 px-3 text-xs {smartFocus}"
                  />
                  <button
                    type="button"
                    disabled={submitting || !alternateEmail.trim()}
                    onclick={() => handleResendEmail(alternateEmail)}
                    class="px-4 h-10 rounded-lg bg-gradient-to-r from-amber-500 to-orange-600 text-white font-bold text-xs cursor-pointer"
                  >
                    Update & Send
                  </button>
                </div>
              {/if}

              <div class="text-xs text-slate-400">
                Start over?
                <button
                  type="button"
                  onclick={() => goto("/merchant/register")}
                  class="text-amber-400 hover:text-amber-300 font-semibold hover:underline ml-1 cursor-pointer"
                >
                  Go back
                </button>
              </div>
            </div>
          </div>
        {/if}
        </div><!-- end glass card -->
      </div>

      <SignupVisualPanel step="email" verticalLabel={businessTypeLabel} />
    </div>
  </main>
</div>
