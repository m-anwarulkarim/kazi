<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import {
    Pill,
    ShieldCheck,
    Lock,
    Unlock,
    PackageCheck,
    Settings,
    Copy,
    RefreshCw,
    FileText,
    CheckCircle2,
    AlertCircle,
    X,
    ExternalLink,
    Stethoscope,
    Maximize2,
    ZoomIn,
    ZoomOut,
    RotateCw
  } from "lucide-svelte";

  interface PharmacyOrder {
    id: string;
    order_number?: string;
    customer_name?: string;
    status: string;
    total_amount?: number;
    items_count?: number;
    has_prescription?: boolean;
    prescription_unlocked?: boolean;
    prescription_url?: string;
    prescription_notes?: string;
    sealed_bag_ready?: boolean;
    created_at?: string;
  }

  let isBn = $derived(i18n.locale === "bn");

  let loading = $state(true);
  let refreshing = $state(false);
  let pharmacyCode = $state<string>("PHM-0000");
  let pharmacyName = $state<string>("");
  let orders = $state<PharmacyOrder[]>([]);
  let sealedBagMap = $state<Record<string, boolean>>({});

  // Prescription Vault modal state
  let vaultOpen = $state(false);
  let selectedOrder = $state<PharmacyOrder | null>(null);
  let vaultCodeInput = $state("");
  let unlocking = $state(false);
  let unlockError = $state("");
  let unlockedPrescriptionUrl = $state<string | null>(null);
  let unlockedPrescriptionNotes = $state<string | null>(null);

  let fullscreenRx = $state(false);
  let rxZoom = $state(1);
  let rxRotation = $state(0);

  function openFullscreenRx() {
    rxZoom = 1;
    rxRotation = 0;
    fullscreenRx = true;
  }
  function closeFullscreenRx() { fullscreenRx = false; }
  function zoomIn() { rxZoom = Math.min(rxZoom + 0.5, 5); }
  function zoomOut() { rxZoom = Math.max(rxZoom - 0.5, 0.5); }
  function rotateRx() { rxRotation = (rxRotation + 90) % 360; }

  async function loadPharmacyData() {
    refreshing = true;
    try {
      const profileRes = await api.get<any>("/restaurants/my");
      if (profileRes?.data) {
        const p = profileRes.data;
        pharmacyCode = p.pharmacy_code || p.code || "PHM-1042";
        pharmacyName = p.business_name || p.name || "";

        const merchantId = p.id;
        if (merchantId) {
          const ordersRes = await api
            .get<any>(`/orders/merchant/${merchantId}/all?limit=100`)
            .catch(() => null);
          if (ordersRes?.data) {
            const rawList = Array.isArray(ordersRes.data) ? ordersRes.data : ordersRes.data.orders || [];
            const list: PharmacyOrder[] = rawList.map((o: any) => ({
              id: o.id,
              order_number: o.order_number,
              status: o.status,
              total_amount: o.grand_total,
              items_count: Array.isArray(o.items) ? o.items.length : undefined,
              has_prescription: !!o.has_prescription,
              created_at: o.created_at
            }));
            orders = list;
          }
        }
      }
    } catch (err) {
      console.warn("Pharmacy panel load notice:", err);
    } finally {
      loading = false;
      refreshing = false;
    }
  }

  onMount(() => {
    loadPharmacyData();
  });

  function copyPharmacyCode() {
    if (typeof navigator !== "undefined" && navigator.clipboard) {
      navigator.clipboard.writeText(pharmacyCode);
      toast.success(t('ui_pharmacy_code_copied'));
    }
  }

  function openVault(order: PharmacyOrder) {
    selectedOrder = order;
    vaultCodeInput = "";
    unlockError = "";
    unlockedPrescriptionUrl = order.prescription_unlocked ? order.prescription_url || null : null;
    unlockedPrescriptionNotes = order.prescription_unlocked ? order.prescription_notes || null : null;
    vaultOpen = true;
  }

  function closeVault() {
    vaultOpen = false;
    selectedOrder = null;
    vaultCodeInput = "";
    unlockError = "";
  }

  async function handleUnlockPrescription(e: Event) {
    e.preventDefault();
    if (!selectedOrder) return;
    const code = vaultCodeInput.trim().toUpperCase();
    if (!code) {
      unlockError = t('ui_please_enter_your_pharmacy_code');
      return;
    }

    unlocking = true;
    unlockError = "";
    try {
      const res = await api.post<any>("/merchant/pharmacy/unlock-prescription", {
        order_id: selectedOrder.id,
        pharmacy_code: code
      });
      const data = res?.data || {};
      unlockedPrescriptionUrl = data.prescription_url || selectedOrder.prescription_url || null;
      unlockedPrescriptionNotes = data.prescription_notes || selectedOrder.prescription_notes || null;

      orders = orders.map((o) =>
        o.id === selectedOrder!.id
          ? {
              ...o,
              prescription_unlocked: true,
              prescription_url: unlockedPrescriptionUrl || o.prescription_url,
              prescription_notes: unlockedPrescriptionNotes || o.prescription_notes
            }
          : o
      );

      toast.success(
        t('ui_prescription_vault_unlocked')
      );
    } catch (err: any) {
      unlockError =
        err?.message ||
        (t('ui_invalid_pharmacy_code_or_unable_to_unlock'));
    } finally {
      unlocking = false;
    }
  }

  function toggleSealedBag(orderId: string) {
    const next = !sealedBagMap[orderId];
    sealedBagMap = { ...sealedBagMap, [orderId]: next };
    toast.success(
      next
        ? t('ui_marked_as_sealed_bag_ready')
        : t('ui_sealed_bag_status_cleared')
    );
  }
</script>

<svelte:head>
  <title>{t('ui_pharmacy_panel_kazi')}</title>
</svelte:head>

<div class="min-h-screen bg-[#041815] text-emerald-50">
  <!-- Top Medical Header -->
  <header class="border-b border-emerald-500/20 bg-gradient-to-r from-[#072B22] via-[#0C4235] to-[#051F19] backdrop-blur-md sticky top-0 z-30">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 py-4 flex flex-wrap items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <div class="w-11 h-11 rounded-xl bg-emerald-500/20 border border-emerald-400/30 flex items-center justify-center text-emerald-300">
          <Stethoscope class="w-6 h-6" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h1 class="text-lg sm:text-xl font-bold tracking-tight text-white">
              {t('ui_kazi_pharmacy_panel')}
            </h1>
            <span class="px-2.5 py-0.5 text-xs font-semibold rounded-full bg-teal-500/20 text-teal-300 border border-teal-400/30">
              {t('ui_pharmacy_mode')}
            </span>
          </div>
          <p class="text-xs text-emerald-200/75">
            {pharmacyName || (auth.user?.full_name ? `${auth.user.full_name} Pharmacy` : t('ui_verified_medical_store'))}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-3 flex-wrap">
        <!-- Pharmacy Code Badge -->
        <button
          type="button"
          onclick={copyPharmacyCode}
          class="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-emerald-950/80 border border-emerald-400/30 hover:border-emerald-300/60 transition text-sm"
          title={t('ui_copy_pharmacy_code')}
        >
          <ShieldCheck class="w-4 h-4 text-emerald-400" />
          <span class="text-emerald-200/80 text-xs">{t('ui_code')}</span>
          <span class="font-mono font-bold text-emerald-300 tracking-wider">{pharmacyCode}</span>
          <Copy class="w-3.5 h-3.5 text-emerald-400/80" />
        </button>

        <a
          href="/merchant"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-white/10 hover:bg-white/15 border border-white/15 text-sm font-medium text-white transition"
        >
          <Settings class="w-4 h-4 text-teal-300" />
          <span>{t('ui_settings_payouts')}</span>
          <ExternalLink class="w-3.5 h-3.5 opacity-70" />
        </a>

        <LanguageSwitcher />
      </div>
    </div>
  </header>

  <main class="max-w-6xl mx-auto px-4 sm:px-6 py-8 space-y-6">
    <!-- Quick Info & Actions Bar -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <div class="rounded-2xl bg-[#072620] border border-emerald-500/20 p-5 flex items-center gap-4">
        <div class="w-12 h-12 rounded-xl bg-teal-500/15 border border-teal-400/25 flex items-center justify-center text-teal-300">
          <Pill class="w-6 h-6" />
        </div>
        <div>
          <p class="text-xs text-emerald-200/70">{t('ui_active_pharmacy_code')}</p>
          <p class="text-xl font-mono font-bold text-white tracking-wider">{pharmacyCode}</p>
        </div>
      </div>

      <div class="rounded-2xl bg-[#072620] border border-emerald-500/20 p-5 flex items-center gap-4">
        <div class="w-12 h-12 rounded-xl bg-emerald-500/15 border border-emerald-400/25 flex items-center justify-center text-emerald-300">
          <Lock class="w-6 h-6" />
        </div>
        <div>
          <p class="text-xs text-emerald-200/70">{t('ui_prescription_vault')}</p>
          <p class="text-sm font-medium text-emerald-100">
            {t('ui_unlock_securely_with_your_code')}
          </p>
        </div>
      </div>

      <div class="rounded-2xl bg-[#072620] border border-emerald-500/20 p-5 flex items-center justify-between gap-3">
        <div>
          <p class="text-xs text-emerald-200/70">{t('ui_new_pharmacy')}</p>
          <p class="text-sm font-medium text-emerald-100">
            {t('ui_lbl_1_minute_quick_registration')}
          </p>
        </div>
        <a
          href="/pharmacy/quick-register"
          class="px-3.5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] font-semibold text-xs transition shrink-0"
        >
          {t('ui_quick_register')}
        </a>
      </div>
    </div>

    <!-- Orders Section -->
    <section class="rounded-2xl bg-[#072620] border border-emerald-500/20 overflow-hidden">
      <div class="px-5 py-4 border-b border-emerald-500/15 flex items-center justify-between gap-4">
        <div>
          <h2 class="text-base sm:text-lg font-semibold text-white">
            {t('ui_pharmacy_orders_2')}
          </h2>
          <p class="text-xs text-emerald-200/70">
            {t('ui_verify_prescriptions_in_the_vault_and_mark')}
          </p>
        </div>
        <button
          type="button"
          onclick={loadPharmacyData}
          disabled={refreshing}
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-400/25 text-xs font-medium text-emerald-200 transition disabled:opacity-50"
        >
          <RefreshCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin' : ''}" />
          <span>{t('refresh')}</span>
        </button>
      </div>

      {#if loading}
        <div class="p-10 text-center text-emerald-200/70 text-sm">
          {t('ui_loading_pharmacy_orders')}
        </div>
      {:else if orders.length === 0}
        <div class="p-10 text-center space-y-2">
          <PackageCheck class="w-10 h-10 text-emerald-400/50 mx-auto" />
          <p class="text-sm font-medium text-emerald-100">
            {t('ui_no_pharmacy_orders_yet')}
          </p>
          <p class="text-xs text-emerald-200/60">
            {t('ui_new_orders_will_appear_here_with_prescript')}
          </p>
        </div>
      {:else}
        <div class="divide-y divide-emerald-500/15">
          {#each orders as order (order.id)}
            {@const isSealed = !!sealedBagMap[order.id]}
            <div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 hover:bg-emerald-950/30 transition">
              <div class="space-y-1.5">
                <div class="flex items-center gap-2.5 flex-wrap">
                  <span class="font-mono font-bold text-white text-sm">
                    #{order.order_number || order.id.slice(0, 8)}
                  </span>
                  <span class="px-2 py-0.5 rounded-md text-xs font-medium bg-teal-500/20 text-teal-200 border border-teal-400/25">
                    {order.status}
                  </span>
                  {#if isSealed}
                    <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/20 text-emerald-300 border border-emerald-400/35">
                      <CheckCircle2 class="w-3.5 h-3.5" />
                      {t('ui_sealed_bag_ready_2')}
                    </span>
                  {/if}
                </div>
                <p class="text-xs text-emerald-200/75">
                  {order.customer_name || (t('ref_col_customer'))}
                  {#if order.total_amount !== undefined}
                    • ৳{order.total_amount}
                  {/if}
                  {#if order.items_count !== undefined}
                    • {order.items_count} {t('ui_items')}
                  {/if}
                </p>
              </div>

              <div class="flex items-center gap-2.5 flex-wrap">
                {#if order.has_prescription}
                  <button
                    type="button"
                    onclick={() => openVault(order)}
                    class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-teal-500/20 hover:bg-teal-500/30 border border-teal-400/30 text-xs font-semibold text-teal-200 transition"
                  >
                    {#if order.prescription_unlocked}
                      <Unlock class="w-3.5 h-3.5 text-emerald-300" />
                      <span>{t('ui_view_prescription')}</span>
                    {:else}
                      <Lock class="w-3.5 h-3.5" />
                      <span>{t('ui_prescription_vault')}</span>
                    {/if}
                  </button>
                {:else}
                  <span class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/5 border border-white/10 text-xs font-medium text-emerald-200/50">
                    {t('ui_no_prescription_otc_2')}
                  </span>
                {/if}

                <button
                  type="button"
                  onclick={() => toggleSealedBag(order.id)}
                  class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl border text-xs font-semibold transition {isSealed
                    ? 'bg-emerald-500 text-[#041815] border-emerald-400'
                    : 'bg-white/5 hover:bg-white/10 text-emerald-100 border-emerald-500/25'}"
                >
                  <PackageCheck class="w-3.5 h-3.5" />
                  <span>{t('ui_sealed_bag_ready_2')}</span>
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </section>
  </main>
</div>

<!-- Prescription Vault Modal -->
{#if vaultOpen && selectedOrder}
  <div class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
    <div class="w-full max-w-lg rounded-2xl bg-[#06221D] border border-emerald-400/30 shadow-2xl overflow-hidden">
      <div class="px-5 py-4 border-b border-emerald-500/20 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <Lock class="w-5 h-5 text-teal-300" />
          <h3 class="font-bold text-white text-base">
            {t('ui_prescription_vault')}
          </h3>
        </div>
        <button
          type="button"
          onclick={closeVault}
          class="p-1.5 rounded-lg text-emerald-200/70 hover:text-white hover:bg-white/10 transition"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="p-5 space-y-4">
        <p class="text-xs text-emerald-200/80">
          {isBn
            ? `অর্ডার #${selectedOrder.order_number || selectedOrder.id.slice(0, 8)} এর প্রেসক্রিপশন দেখতে আপনার PHM-XXXX কোড দিন।`
            : `Enter your PHM-XXXX pharmacy code to unlock the prescription for Order #${selectedOrder.order_number || selectedOrder.id.slice(0, 8)}.`}
        </p>

        {#if unlockedPrescriptionUrl || unlockedPrescriptionNotes || selectedOrder.prescription_unlocked}
          <div class="rounded-xl bg-emerald-950/60 border border-emerald-400/30 p-4 space-y-3">
            <div class="flex items-center gap-2 text-emerald-300 text-xs font-semibold">
              <Unlock class="w-4 h-4" />
              <span>{t('ui_prescription_unlocked')}</span>
            </div>
            {#if unlockedPrescriptionUrl}
              <div class="relative group">
                <button
                  type="button"
                  onclick={openFullscreenRx}
                  class="w-full cursor-zoom-in"
                  aria-label={t('ui_view_prescription_fullscreen')}
                >
                  <img
                    src={unlockedPrescriptionUrl}
                    alt="Prescription"
                    class="w-full max-h-96 object-contain rounded-lg border border-emerald-500/20 bg-black/40"
                  />
                </button>
                <button
                  type="button"
                  onclick={openFullscreenRx}
                  class="absolute top-2 right-2 p-2 rounded-lg bg-black/60 text-white opacity-0 group-hover:opacity-100 transition-opacity"
                  title={t('ui_view_fullscreen')}
                >
                  <Maximize2 class="w-4 h-4" />
                </button>
              </div>
            {:else}
              <div class="flex items-center gap-2 text-xs text-emerald-100/80">
                <FileText class="w-4 h-4 text-teal-300" />
                <span>{t('ui_prescription_verified_accessible')}</span>
              </div>
            {/if}
            {#if unlockedPrescriptionNotes}
              <div class="rounded-lg bg-white/5 border border-emerald-500/20 p-4">
                <h4 class="text-xs font-semibold text-emerald-300 mb-2 flex items-center gap-1.5">
                  <FileText class="w-3.5 h-3.5" />
                  {t('ui_digital_prescription_text')}
                </h4>
                <div class="text-sm text-emerald-100 leading-relaxed whitespace-pre-wrap font-mono bg-black/30 rounded-lg p-3 max-h-48 overflow-y-auto">
                  {unlockedPrescriptionNotes}
                </div>
              </div>
            {/if}
          </div>
        {:else}
          <form onsubmit={handleUnlockPrescription} class="space-y-3">
            <div>
              <label for="vault-code" class="block text-xs font-medium text-emerald-200 mb-1.5">
                {t('ui_pharmacy_code_phm_xxxx')}
              </label>
              <input
                id="vault-code"
                type="text"
                bind:value={vaultCodeInput}
                placeholder="PHM-1042"
                class="w-full px-3.5 py-2.5 rounded-xl bg-[#041815] border border-emerald-500/30 text-white font-mono uppercase placeholder:text-emerald-200/30 focus:outline-none focus:border-teal-400"
              />
            </div>

            {#if unlockError}
              <div class="flex items-center gap-2 text-xs text-rose-300 bg-rose-500/15 border border-rose-400/30 rounded-xl px-3 py-2">
                <AlertCircle class="w-4 h-4 shrink-0" />
                <span>{unlockError}</span>
              </div>
            {/if}

            <div class="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onclick={closeVault}
                class="px-4 py-2 rounded-xl bg-white/10 hover:bg-white/15 text-xs font-medium text-white transition"
              >
                {t('p4_cancel')}
              </button>
              <button
                type="submit"
                disabled={unlocking}
                class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] text-xs font-bold transition disabled:opacity-50"
              >
                {unlocking
                  ? t('ui_unlocking')
                  : t('ui_unlock_vault')}
              </button>
            </div>
          </form>
        {/if}
      </div>
    </div>
  </div>
{/if}

<!-- Fullscreen Prescription Image Viewer -->
{#if fullscreenRx && unlockedPrescriptionUrl}
  <div
    class="fixed inset-0 z-[100] bg-black/95 flex flex-col"
    role="dialog"
    aria-label={t('ui_prescription_fullscreen_viewer')}
  >
    <div class="flex items-center justify-between px-4 py-3 bg-black/80 border-b border-white/10">
      <span class="text-sm font-semibold text-white">
        {t('ui_prescription_image_2')} — #{selectedOrder?.order_number || ''}
      </span>
      <div class="flex items-center gap-2">
        <button onclick={zoomOut} class="p-2 rounded-lg bg-white/10 hover:bg-white/20 text-white transition" title="Zoom Out">
          <ZoomOut class="w-4 h-4" />
        </button>
        <span class="text-xs text-white/70 min-w-[3rem] text-center">{Math.round(rxZoom * 100)}%</span>
        <button onclick={zoomIn} class="p-2 rounded-lg bg-white/10 hover:bg-white/20 text-white transition" title="Zoom In">
          <ZoomIn class="w-4 h-4" />
        </button>
        <button onclick={rotateRx} class="p-2 rounded-lg bg-white/10 hover:bg-white/20 text-white transition" title="Rotate">
          <RotateCw class="w-4 h-4" />
        </button>
        <div class="w-px h-6 bg-white/20 mx-1"></div>
        <button onclick={closeFullscreenRx} class="p-2 rounded-lg bg-white/10 hover:bg-white/20 text-white transition" title="Close">
          <X class="w-5 h-5" />
        </button>
      </div>
    </div>
    <div class="flex-1 overflow-auto flex items-center justify-center p-4">
      <img
        src={unlockedPrescriptionUrl}
        alt="Prescription fullscreen"
        class="max-w-none transition-transform duration-200 ease-out select-none"
        style="transform: scale({rxZoom}) rotate({rxRotation}deg);"
        draggable="false"
      />
    </div>
  </div>
{/if}
