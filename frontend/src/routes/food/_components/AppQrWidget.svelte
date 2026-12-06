<script lang="ts">
  import { QrCode, Smartphone, X } from "lucide-svelte";
  import { api } from "$lib/api";
  import { floatingSlot } from "$lib/actions/floating-slot";
  import { t } from "$lib/i18n/index.svelte.js";

  interface Props {
    showAppQrModal: boolean;
  }

  let {
    showAppQrModal = $bindable(),
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- 10. RAPPI-STYLE FLOATING APP QR WIDGET     -->
<!-- ========================================== -->
<aside
  use:floatingSlot={{ order: 40 }}
  class="relative hidden md:block"
  aria-label="Mobile app download"
>
  <div class="relative">
    <button
      onclick={() => (showAppQrModal = !showAppQrModal)}
      class="flex items-center gap-2 px-4 py-2.5 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-2xl hover:bg-slate-50 dark:hover:bg-white/[0.12] text-slate-800 dark:text-white text-xs font-bold shadow-md dark:shadow-[0_0_20px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] transition-all cursor-pointer hover:scale-105"
    >
      <Smartphone class="w-4 h-4 text-cyan-500 dark:text-cyan-400" />
      <span>{t("mobile_app")}</span>
      <QrCode class="w-3.5 h-3.5 text-amber-500 dark:text-amber-400" />
    </button>

    {#if showAppQrModal}
      <div
        class="absolute bottom-12 right-0 w-64 bg-white dark:bg-[#0a0a1a]/95 backdrop-blur-2xl rounded-2xl shadow-xl dark:shadow-[0_0_30px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] p-4 text-center space-y-3 z-50"
      >
        <div
          class="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-white/[0.06]"
        >
          <span class="text-xs font-black text-slate-900 dark:text-white"
            >{t("kazi_mobile_app")}</span
          >
          <button
            onclick={() => (showAppQrModal = false)}
            class="text-slate-400 hover:text-slate-700 dark:text-slate-500 dark:hover:text-white transition-colors cursor-pointer"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        </div>
        <div
          class="w-36 h-36 mx-auto bg-slate-50 dark:bg-white/[0.06] rounded-xl flex items-center justify-center border border-slate-200 dark:border-white/[0.08] p-2"
        >
          <img
            src="https://api.qrserver.com/v1/create-qr-code/?size=140x140&data=https://kaziai.tech/downloads/kazi-app.apk"
            alt="KAZI App QR"
            class="w-full h-full rounded"
          />
        </div>
        <p
          class="text-[11px] text-slate-600 dark:text-slate-400 leading-snug"
        >
          {t("scan_qr_desc")}
        </p>
        <a
          href="https://kaziai.tech/downloads/kazi-app.apk"
          download="kazi-app.apk"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center justify-center w-full py-1.5 px-3 rounded-xl bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-700 dark:text-emerald-400 text-[11px] font-bold transition-colors"
        >
          {t("download_app")}
        </a>
      </div>
    {/if}
  </div>
</aside>

