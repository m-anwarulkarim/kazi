<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { AlertCircle, RotateCcw, Home } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);

  onMount(() => {
    // Automatically recover from stale Vite dev-server chunk hashes during HMR/re-optimization
    if (
      page.error?.message?.includes(
        "Failed to fetch dynamically imported module",
      )
    ) {
      const reloadKey = "vite_chunk_retry_" + page.url.pathname;
      const lastRetry = sessionStorage.getItem(reloadKey);
      const now = Date.now();
      if (!lastRetry || now - Number(lastRetry) > 10000) {
        sessionStorage.setItem(reloadKey, String(now));
        window.location.reload();
      }
    }
  });

  let homeTarget = $derived.by(() => {
    const p = page.url.pathname;
    if (p.startsWith("/admin"))
      return {
        href: "/admin",
        label: isBn ? "এডমিন ড্যাশবোর্ড" : "Admin Dashboard",
      };
    if (p.startsWith("/merchant"))
      return {
        href: "/merchant",
        label: isBn ? "মার্চেন্ট ড্যাশবোর্ড" : "Merchant Dashboard",
      };
    if (p.startsWith("/rider"))
      return {
        href: "/rider",
        label: isBn ? "রাইডার ড্যাশবোর্ড" : "Rider Dashboard",
      };
    return { href: "/", label: isBn ? "হোম পেজে ফিরে যান" : "Back to Home" };
  });
</script>

<svelte:head>
  <title
    >{page.status} - {isBn ? "সমস্যা দেখা দিয়েছে" : "Something went wrong"} | KAZI
    SuperApp</title
  >
</svelte:head>

<div
  class="min-h-screen bg-slate-50 dark:bg-[#05140E] flex items-center justify-center p-6 text-slate-800 dark:text-slate-100"
>
  <div
    class="max-w-md w-full bg-white dark:bg-[#091D16] rounded-3xl shadow-xl border border-slate-200/80 dark:border-white/10 p-8 text-center"
  >
    <div
      class="w-16 h-16 rounded-2xl bg-rose-50 dark:bg-rose-500/10 text-rose-500 border border-rose-200/60 dark:border-rose-500/20 flex items-center justify-center mx-auto mb-5 shadow-xs"
    >
      <AlertCircle class="w-8 h-8 stroke-[2.2]" />
    </div>

    <div
      class="inline-block px-3 py-1 rounded-full bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 font-mono text-xs font-bold mb-3"
    >
      HTTP Error {page.status}
    </div>

    <h1
      class="text-xl font-extrabold text-slate-900 dark:text-white tracking-tight mb-2"
    >
      {#if page.status === 404}
        {isBn ? "পৃষ্ঠাটি খুঁজে পাওয়া যায়নি" : "Page Not Found"}
      {:else}
        {isBn ? "সার্ভারে সাময়িক সমস্যা হয়েছে" : "Temporary Server Error"}
      {/if}
    </h1>

    <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed mb-6">
      {page.error?.message ||
        (isBn
          ? "একটি অপ্রত্যাশিত ত্রুটি ঘটেছে। দয়া করে পেজটি রিফ্রেশ করুন অথবা হোম পেজে ফিরে যান।"
          : "An unexpected error occurred. Please refresh the page or return to home.")}
    </p>

    <div class="flex flex-col sm:flex-row items-center justify-center gap-3">
      <button
        type="button"
        onclick={() => window.location.reload()}
        class="w-full sm:w-auto px-5 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-bold transition-all shadow-md shadow-[#00EB79]/25 flex items-center justify-center gap-2 cursor-pointer active:scale-95"
      >
        <RotateCcw class="w-3.5 h-3.5" />
        <span>{isBn ? "রিলোড করুন" : "Reload Page"}</span>
      </button>

      <a
        href={homeTarget.href}
        class="w-full sm:w-auto px-5 py-2.5 rounded-xl border border-slate-200/80 dark:border-white/15 bg-white dark:bg-white/5 hover:bg-slate-50 dark:hover:bg-white/10 text-slate-700 dark:text-white text-xs font-bold transition-all flex items-center justify-center gap-2 cursor-pointer active:scale-95 shadow-2xs"
      >
        <Home class="w-3.5 h-3.5" />
        <span>{homeTarget.label}</span>
      </a>
    </div>
  </div>
</div>
