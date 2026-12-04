<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { toast } from "svelte-sonner";
  import SignupVisualPanel from "../_components/SignupVisualPanel.svelte";
  import { Loader2 } from "lucide-svelte";

  const smartFocus =
    "focus-visible:border-[#00EB79] focus-visible:ring-2 focus-visible:ring-[#00EB79]/25 dark:focus-visible:border-[#00EB79] dark:focus-visible:ring-[#00EB79]/25 transition-all";

  let sessionId = $state("");
  let phone = $state("");
  let channel = $state<"sms" | "whatsapp">("sms");
  let businessTypeLabel = $state("");
  let phoneCode = $state("");
  let submitting = $state(false);
  let errorMsg = $state("");
  let loadingSession = $state(true);
  let sessionError = $state("");

  let isBn = $derived(i18n.isBangla);

  onMount(async () => {
    const sid = page.url.searchParams.get("session");
    if (!sid) {
      await goto("/merchant/register");
      return;
    }
    sessionId = sid;
    await loadSession();
  });

  async function loadSession() {
    loadingSession = true;
    sessionError = "";
    try {
      const res = await api.get<{
        session_id: string;
        step: string;
        phone: string;
        channel: string;
        business_type: string;
        phone_verified: boolean;
      }>(`/restaurants/signup/session?session_id=${encodeURIComponent(sessionId)}`);
      if (res.success && res.data) {
        phone = res.data.phone;
        channel = res.data.channel === "whatsapp" ? "whatsapp" : "sms";
        businessTypeLabel = res.data.business_type;
        if (res.data.phone_verified) {
          await goto(`/merchant/register/verify-email?session=${sessionId}`, { replaceState: true });
          return;
        }
      } else {
        sessionError = res.error || "Signup session expired or not found.";
      }
    } catch (err: any) {
      sessionError = err?.message || "Signup session expired. Please start again.";
    } finally {
      loadingSession = false;
    }
  }

  async function handleVerifyPhone(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";
    if (!phoneCode.trim()) {
      errorMsg = "Please enter the 6-digit verification code.";
      return;
    }
    submitting = true;
    try {
      const res = await api.post<{ phone_verified: boolean; email_sent: boolean }>("/restaurants/signup/verify-phone", {
        session_id: sessionId,
        code: phoneCode.trim()
      });
      if (res.success) {
        toast.success(
          res.data?.email_sent ? "Verification code sent to your email" : "Phone confirmed! Enter the email code (or 123456)"
        );
        await goto(`/merchant/register/verify-email?session=${sessionId}`);
      } else {
        errorMsg = res.error || "Invalid verification code.";
      }
    } catch (err: any) {
      errorMsg = err?.message || "Verification failed. Please try again.";
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>Confirm your phone | KAZI</title>
</svelte:head>

<div class="min-h-[calc(100vh-4rem)] bg-white dark:bg-[#0B0F0E] text-slate-900 dark:text-white flex flex-col font-sans transition-colors">
  <main class="flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-stretch">
      <div class="order-1 lg:order-2 lg:col-span-7 space-y-6">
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
            <Button onclick={() => goto("/merchant/register")} class="h-11 rounded-lg">
              {isBn ? "আবার শুরু করুন" : "Start over"}
            </Button>
          </div>
        {:else}
          <div class="space-y-6">
            <div class="grid grid-cols-2 gap-2">
              <div class="h-1 rounded-full bg-[#00EB79]"></div>
              <div class="h-1 rounded-full bg-slate-200 dark:bg-white/15"></div>
            </div>

            <div class="space-y-1.5">
              <p class="text-xs font-semibold text-slate-500 dark:text-slate-400">Step 1 of 2</p>
              <h1 class="text-3xl font-black text-slate-900 dark:text-white">Confirm your phone</h1>
              <p class="text-sm text-slate-600 dark:text-slate-400">
                We sent a 6-digit code by {channel === "whatsapp" ? "WhatsApp" : "SMS"} to
                <span class="text-slate-900 dark:text-white font-medium">{phone}</span>. Default test code:
                <span class="font-mono font-bold text-emerald-600 dark:text-[#00EB79]">123456</span>.
              </p>
            </div>

            <form onsubmit={handleVerifyPhone} class="space-y-4">
              <div class="space-y-1.5">
                <Label for="ms-phone-code" class="text-xs font-semibold text-foreground/90">Verification code</Label>
                <Input
                  id="ms-phone-code"
                  type="text"
                  inputmode="numeric"
                  maxlength={6}
                  required
                  bind:value={phoneCode}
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
                class="w-full h-12 rounded-lg bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] font-bold text-sm cursor-pointer"
              >
                {#if submitting}
                  <Loader2 class="w-4 h-4 animate-spin mr-2" />
                {/if}
                <span>Verify and continue</span>
              </Button>
            </form>

            <div class="text-xs text-slate-500 dark:text-slate-400">
              Entered the wrong number?
              <button
                type="button"
                onclick={() => goto("/merchant/register")}
                class="text-emerald-600 dark:text-[#00EB79] font-semibold hover:underline ml-1 cursor-pointer"
              >
                Go back
              </button>
            </div>
          </div>
        {/if}
      </div>

      <SignupVisualPanel step="phone" verticalLabel={businessTypeLabel} />
    </div>
  </main>
</div>
