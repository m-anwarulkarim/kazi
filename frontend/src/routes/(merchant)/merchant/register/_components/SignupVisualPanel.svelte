<script lang="ts">
  import { CheckCircle2 } from "lucide-svelte";

  interface Props {
    step: "form" | "phone" | "email";
    verticalLabel: string;
  }

  let { step, verticalLabel }: Props = $props();
</script>

<div class="order-2 lg:order-1 lg:col-span-5 flex">
  <div class="w-full rounded-3xl bg-[#0D1311] text-white border border-border/20 dark:border-white/10 p-5 sm:p-6 flex flex-col justify-between gap-5 shadow-2xl relative overflow-hidden">
    <!-- Subtle ambient glow -->
    <div class="absolute -top-24 -left-24 w-56 h-56 rounded-full bg-amber-500/15 blur-3xl pointer-events-none"></div>

    <!-- Animated Compact 3-Step Visual Stepper (No verbose text) -->
    <div class="relative z-10 rounded-2xl bg-background/[0.04] border border-white/10 p-4">
      <div class="flex items-center justify-between gap-2 relative">
        <!-- Animated connecting line -->
        <div class="absolute left-6 right-6 top-4 h-0.5 bg-background/10 overflow-hidden rounded-full">
          <div
            class="h-full bg-gradient-to-r from-amber-500 to-orange-400 transition-all duration-500 ease-out"
            style="width: {step === 'form' ? '18%' : step === 'phone' ? '55%' : '100%'}"
          ></div>
        </div>

        <!-- Step 1 -->
        <div class="relative z-10 flex flex-col items-center gap-1.5">
          <span class="relative flex h-8 w-8 items-center justify-center rounded-full text-xs font-black transition-all duration-300 {step === 'form'
            ? 'bg-gradient-to-br from-amber-500 to-orange-600 text-white shadow-[0_0_20px_rgba(251,146,60,0.5)]'
            : 'bg-gradient-to-br from-amber-500 to-orange-600 text-white'}">
            {#if step === 'form'}
              <span class="absolute inset-0 rounded-full bg-amber-500 animate-ping opacity-35"></span>
            {/if}
            {#if step !== 'form'}<CheckCircle2 class="w-4 h-4 relative" />{:else}<span class="relative">1</span>{/if}
          </span>
          <span class="text-[11px] font-bold tracking-wide {step === 'form' ? 'text-amber-400' : 'text-muted-foreground'}">Details</span>
        </div>

        <!-- Step 2 -->
        <div class="relative z-10 flex flex-col items-center gap-1.5">
          <span class="relative flex h-8 w-8 items-center justify-center rounded-full text-xs font-black transition-all duration-300 {step === 'phone'
            ? 'bg-gradient-to-br from-amber-500 to-orange-600 text-white shadow-[0_0_20px_rgba(251,146,60,0.5)]'
            : step === 'email'
              ? 'bg-gradient-to-br from-amber-500 to-orange-600 text-white'
              : 'bg-[#17211E] border border-white/15 text-muted-foreground'}">
            {#if step === 'phone'}
              <span class="absolute inset-0 rounded-full bg-amber-500 animate-ping opacity-35"></span>
            {/if}
            {#if step === 'email'}<CheckCircle2 class="w-4 h-4 relative" />{:else}<span class="relative">2</span>{/if}
          </span>
          <span class="text-[11px] font-bold tracking-wide {step === 'phone' ? 'text-amber-400' : 'text-muted-foreground'}">Phone</span>
        </div>

        <!-- Step 3 -->
        <div class="relative z-10 flex flex-col items-center gap-1.5">
          <span class="relative flex h-8 w-8 items-center justify-center rounded-full text-xs font-black transition-all duration-300 {step === 'email'
            ? 'bg-gradient-to-br from-amber-500 to-orange-600 text-white shadow-[0_0_20px_rgba(251,146,60,0.5)]'
            : 'bg-[#17211E] border border-white/15 text-muted-foreground'}">
            {#if step === 'email'}
              <span class="absolute inset-0 rounded-full bg-amber-500 animate-ping opacity-35"></span>
            {/if}
            <span class="relative">3</span>
          </span>
          <span class="text-[11px] font-bold tracking-wide {step === 'email' ? 'text-amber-400' : 'text-muted-foreground'}">Launch</span>
        </div>
      </div>
    </div>

    <!-- Large Prominent Visual Illustration -->
    <div class="relative z-10 flex-1 flex flex-col justify-center rounded-2xl overflow-hidden bg-[#1a0f00] p-4 min-h-[340px] sm:min-h-[420px]">
      <div class="flex items-center justify-between mb-3">
        <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-orange-500/15 border border-orange-500/30 text-orange-300 text-[10px] font-bold tracking-wide">
          <span class="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse"></span>
          2-MIN SETUP
        </span>
        <span class="px-2.5 py-1 rounded-full bg-amber-500/15 border border-amber-500/30 text-amber-300 text-[10px] font-bold">
          {verticalLabel}
        </span>
      </div>
      <img
        src="/images/merchant-signup-hero.jpg"
        alt="KAZI Merchant Onboarding"
        class="w-full flex-1 rounded-xl object-cover shadow-md transition-transform duration-700 hover:scale-[1.02]"
      />
    </div>
  </div>
</div>
