<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { AlertCircle, RotateCcw, Home, Search } from "lucide-svelte";
  import { hardRefresh } from "$lib/utils/session-cleanup";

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
        label: t('admin_dashboard_title'),
      };
    if (p.startsWith("/merchant"))
      return {
        href: "/merchant",
        label: t('merchant_dashboard'),
      };
    if (p.startsWith("/rider"))
      return {
        href: "/rider",
        label: t('rider_dashboard'),
      };
    return { href: "/", label: t('back_to_home') };
  });
</script>

<svelte:head>
  <title
    >{page.status} - {page.status === 404 ? (t('page_not_found') || 'Page Not Found') : t('something_went_wrong')} | KAZI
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
      class="w-16 h-16 rounded-2xl {page.status === 404 ? 'bg-indigo-50 dark:bg-indigo-500/10 text-indigo-500 border-indigo-200/60 dark:border-indigo-500/20' : 'bg-rose-50 dark:bg-rose-500/10 text-rose-500 border-rose-200/60 dark:border-rose-500/20'} border flex items-center justify-center mx-auto mb-5 shadow-xs"
    >
      {#if page.status === 404}
        <Search class="w-8 h-8 stroke-[2.2]" />
      {:else}
        <AlertCircle class="w-8 h-8 stroke-[2.2]" />
      {/if}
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
        {t('page_not_found')}
      {:else}
        {t('temporary_server_error')}
      {/if}
    </h1>

    <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed mb-6">
      {#if page.status === 404}
        The page you&apos;re looking for doesn&apos;t exist or has moved.
      {:else}
        {page.error?.message ||
          (t('an_unexpected_error_occurred_please_refresh_the_pa'))}
      {/if}
    </p>

    <div class="flex flex-col sm:flex-row items-center justify-center gap-3">
      <button
        type="button"
        onclick={() => window.location.reload()}
        class="w-full sm:w-auto px-5 py-2.5 rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-bold transition-all shadow-md shadow-[#00EB79]/25 flex items-center justify-center gap-2 cursor-pointer active:scale-95"
      >
        <RotateCcw class="w-3.5 h-3.5" />
        <span>{t('reload_page')}</span>
      </button>

      <button
        type="button"
        onclick={() => void hardRefresh()}
        class="w-full sm:w-auto px-5 py-2.5 rounded-xl border border-slate-200/80 dark:border-white/15 bg-white dark:bg-white/5 hover:bg-slate-50 dark:hover:bg-white/10 text-xs font-bold text-slate-700 dark:text-slate-200 transition-all flex items-center justify-center gap-2 cursor-pointer"
      >
        <span>{t('ui_clear_cache_refresh')}</span>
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
