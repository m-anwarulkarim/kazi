<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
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
  let showOriginalRx = $state(false);
  let editDigitalText = $state("");
  let editDigitalReason = $state("");
  let savingDigitalRx = $state(false);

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

  async function handleViewOriginalFallback() {
    if (!selectedOrder) return;
    showOriginalRx = !showOriginalRx;
    if (showOriginalRx) {
      await api.post("/merchant/pharmacy/view-original-log", {
        order_id: selectedOrder.id,
        reason: "Pharmacist temporary original view"
      }).catch(() => {});
    }
  }

  async function handleSaveDigitalRx() {
    if (!selectedOrder || !editDigitalText.trim() || savingDigitalRx) return;
    savingDigitalRx = true;
    try {
      const res = await api.put("/merchant/pharmacy/prescription-digital", {
        order_id: selectedOrder.id,
        digital_text: editDigitalText.trim(),
        reason: editDigitalReason.trim() || "Pharmacist correction"
      });
      if (res.success) {
        unlockedPrescriptionNotes = editDigitalText.trim();
        toast.success(isBn ? "ডিজিটাল প্রেসক্রিপশন আপডেট ও লগ করা হয়েছে" : "Digital prescription updated & logged");
        editDigitalReason = "";
      } else {
        toast.error(res.error || "Failed to update");
      }
    } catch {
      toast.error(isBn ? "সার্ভার এরর" : "Server error");
    } finally {
      savingDigitalRx = false;
    }
  }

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
      toast.success(isBn ? "ফার্মেসি কোড কপি করা হয়েছে" : "Pharmacy code copied");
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
      unlockError = isBn ? "আপনার ফার্মেসি কোড লিখুন" : "Please enter your pharmacy code";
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
      editDigitalText = unlockedPrescriptionNotes || "";
      showOriginalRx = false;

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
        isBn ? "প্রেসক্রিপশন ভল্ট আনলক হয়েছে" : "Prescription Vault unlocked"
      );
    } catch (err: any) {
      unlockError =
        err?.message ||
        (isBn
          ? "কোডটি সঠিক নয় বা আনলক করা যায়নি"
          : "Invalid pharmacy code or unable to unlock");
    } finally {
      unlocking = false;
    }
  }

  function toggleSealedBag(orderId: string) {
    const next = !sealedBagMap[orderId];
    sealedBagMap = { ...sealedBagMap, [orderId]: next };
    toast.success(
      next
        ? isBn
          ? "সিলড ব্যাগ প্রস্তুত হিসেবে চিহ্নিত"
          : "Marked as Sealed Bag Ready"
        : isBn
          ? "সিলড ব্যাগ স্ট্যাটাস সরানো হয়েছে"
          : "Sealed Bag status cleared"
    );
  }
</script>

<svelte:head>
  <title>{isBn ? "ফার্মেসি প্যানেল | কাজী" : "Pharmacy Panel | KAZI"}</title>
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
              {isBn ? "কাজী ফার্মেসি প্যানেল" : "KAZI Pharmacy Panel"}
            </h1>
            <span class="px-2.5 py-0.5 text-xs font-semibold rounded-full bg-teal-500/20 text-teal-300 border border-teal-400/30">
              {isBn ? "ফার্মেসি মোড" : "Pharmacy Mode"}
            </span>
          </div>
          <p class="text-xs text-emerald-200/75">
            {pharmacyName || (auth.user?.full_name ? `${auth.user.full_name} Pharmacy` : isBn ? "ভেরিফায়েড মেডিকেল স্টোর" : "Verified Medical Store")}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-3 flex-wrap">
        <!-- Pharmacy Code Badge -->
        <button
          type="button"
          onclick={copyPharmacyCode}
          class="flex items-center gap-2 px-3.5 py-2 rounded-xl bg-emerald-950/80 border border-emerald-400/30 hover:border-emerald-300/60 transition text-sm"
          title={isBn ? "কোড কপি করুন" : "Copy Pharmacy Code"}
        >
          <ShieldCheck class="w-4 h-4 text-emerald-400" />
          <span class="text-emerald-200/80 text-xs">{isBn ? "কোড:" : "Code:"}</span>
          <span class="font-mono font-bold text-emerald-300 tracking-wider">{pharmacyCode}</span>
          <Copy class="w-3.5 h-3.5 text-emerald-400/80" />
        </button>

        <a
          href="/merchant"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-white/10 hover:bg-white/15 border border-white/15 text-sm font-medium text-white transition"
        >
          <Settings class="w-4 h-4 text-teal-300" />
          <span>{isBn ? "সেটিংস ও পেআউট" : "Settings & Payouts"}</span>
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
          <p class="text-xs text-emerald-200/70">{isBn ? "সক্রিয় ফার্মেসি কোড" : "Active Pharmacy Code"}</p>
          <p class="text-xl font-mono font-bold text-white tracking-wider">{pharmacyCode}</p>
        </div>
      </div>

      <div class="rounded-2xl bg-[#072620] border border-emerald-500/20 p-5 flex items-center gap-4">
        <div class="w-12 h-12 rounded-xl bg-emerald-500/15 border border-emerald-400/25 flex items-center justify-center text-emerald-300">
          <Lock class="w-6 h-6" />
        </div>
        <div>
          <p class="text-xs text-emerald-200/70">{isBn ? "প্রেসক্রিপশন ভল্ট" : "Prescription Vault"}</p>
          <p class="text-sm font-medium text-emerald-100">
            {isBn ? "কোড দিয়ে নিরাপদে আনলক করুন" : "Unlock securely with your code"}
          </p>
        </div>
      </div>

      <div class="rounded-2xl bg-[#072620] border border-emerald-500/20 p-5 flex items-center justify-between gap-3">
        <div>
          <p class="text-xs text-emerald-200/70">{isBn ? "নতুন ফার্মেসি?" : "New Pharmacy?"}</p>
          <p class="text-sm font-medium text-emerald-100">
            {isBn ? "১ মিনিটে কুইক রেজিস্ট্রেশন" : "1-minute quick registration"}
          </p>
        </div>
        <a
          href="/pharmacy/quick-register"
          class="px-3.5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] font-semibold text-xs transition shrink-0"
        >
          {isBn ? "রেজিস্টার" : "Quick Register"}
        </a>
      </div>
    </div>

    <!-- Orders Section -->
    <section class="rounded-2xl bg-[#072620] border border-emerald-500/20 overflow-hidden">
      <div class="px-5 py-4 border-b border-emerald-500/15 flex items-center justify-between gap-4">
        <div>
          <h2 class="text-base sm:text-lg font-semibold text-white">
            {isBn ? "ফার্মেসি অর্ডারসমূহ" : "Pharmacy Orders"}
          </h2>
          <p class="text-xs text-emerald-200/70">
            {isBn
              ? "প্রেসক্রিপশন যাচাই করুন এবং সিলড ব্যাগ প্রস্তুত চিহ্নিত করুন"
              : "Verify prescriptions in the vault and mark Sealed Bag Ready"}
          </p>
        </div>
        <button
          type="button"
          onclick={loadPharmacyData}
          disabled={refreshing}
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-400/25 text-xs font-medium text-emerald-200 transition disabled:opacity-50"
        >
          <RefreshCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin' : ''}" />
          <span>{isBn ? "রিফ্রেশ" : "Refresh"}</span>
        </button>
      </div>

      {#if loading}
        <div class="p-10 text-center text-emerald-200/70 text-sm">
          {isBn ? "অর্ডার লোড হচ্ছে..." : "Loading pharmacy orders..."}
        </div>
      {:else if orders.length === 0}
        <div class="p-10 text-center space-y-2">
          <PackageCheck class="w-10 h-10 text-emerald-400/50 mx-auto" />
          <p class="text-sm font-medium text-emerald-100">
            {isBn ? "এখনো কোনো ফার্মেসি অর্ডার নেই" : "No pharmacy orders yet"}
          </p>
          <p class="text-xs text-emerald-200/60">
            {isBn
              ? "নতুন অর্ডার এলে এখানে প্রেসক্রিপশন ভল্ট ও সিলড ব্যাগ কন্ট্রোল দেখা যাবে।"
              : "New orders will appear here with Prescription Vault and Sealed Bag controls."}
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
                      {isBn ? "সিলড ব্যাগ প্রস্তুত" : "Sealed Bag Ready"}
                    </span>
                  {/if}
                </div>
                <p class="text-xs text-emerald-200/75">
                  {order.customer_name || (isBn ? "গ্রাহক" : "Customer")}
                  {#if order.total_amount !== undefined}
                    • ৳{order.total_amount}
                  {/if}
                  {#if order.items_count !== undefined}
                    • {order.items_count} {isBn ? "টি আইটেম" : "items"}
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
                      <span>{isBn ? "প্রেসক্রিপশন দেখুন" : "View Prescription"}</span>
                    {:else}
                      <Lock class="w-3.5 h-3.5" />
                      <span>{isBn ? "প্রেসক্রিপশন ভল্ট" : "Prescription Vault"}</span>
                    {/if}
                  </button>
                {:else}
                  <span class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/5 border border-white/10 text-xs font-medium text-emerald-200/50">
                    {isBn ? "প্রেসক্রিপশন নেই (OTC)" : "No Prescription (OTC)"}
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
                  <span>{isBn ? "সিলড ব্যাগ প্রস্তুত" : "Sealed Bag Ready"}</span>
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
            {isBn ? "প্রেসক্রিপশন ভল্ট" : "Prescription Vault"}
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
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 text-emerald-300 text-xs font-semibold">
                <Unlock class="w-4 h-4" />
                <span>{isBn ? "ডিজিটাল প্রেসক্রিপশন (হালকা টেক্সট)" : "Digital Prescription (Lightweight)"}</span>
              </div>
              {#if unlockedPrescriptionUrl}
                <button
                  type="button"
                  onclick={handleViewOriginalFallback}
                  class="px-2.5 py-1 rounded-lg bg-amber-500/20 border border-amber-400/40 text-amber-200 text-[11px] font-bold hover:bg-amber-500/30 cursor-pointer"
                >
                  {showOriginalRx ? (isBn ? "অরিজিনাল লুকান" : "Hide Original") : (isBn ? "অরিজিনাল ছবি দেখুন (সাময়িক)" : "View Original (Temporary)")}
                </button>
              {/if}
            </div>

            {#if showOriginalRx && unlockedPrescriptionUrl}
              <div class="relative group">
                <button
                  type="button"
                  onclick={openFullscreenRx}
                  class="w-full cursor-zoom-in"
                  aria-label={isBn ? "প্রেসক্রিপশন বড় করে দেখুন" : "View prescription fullscreen"}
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
                  title={isBn ? "ফুলস্ক্রিন দেখুন" : "View Fullscreen"}
                >
                  <Maximize2 class="w-4 h-4" />
                </button>
              </div>
            {/if}

            <!-- Digital Prescription Display -->
            {#if unlockedPrescriptionNotes || editDigitalText}
              <div class="rounded-lg bg-white/5 border border-emerald-500/20 p-4">
                <h4 class="text-xs font-semibold text-emerald-300 mb-2 flex items-center gap-1.5">
                  <FileText class="w-3.5 h-3.5" />
                  {isBn ? "ডিজিটাল প্রেসক্রিপশন টেক্সট" : "Digital Prescription Text"}
                </h4>
                <div class="text-sm text-emerald-100 leading-relaxed whitespace-pre-wrap font-mono bg-black/30 rounded-lg p-3 max-h-48 overflow-y-auto">
                  {unlockedPrescriptionNotes || editDigitalText || (isBn ? "কোনো ডিজিটাল টেক্সট নেই" : "No digital text available")}
                </div>
              </div>
            {/if}

            <!-- Edit Digital Prescription -->
            <details class="group">
              <summary class="text-[11px] font-medium text-emerald-200/70 cursor-pointer hover:text-emerald-200 transition select-none">
                {isBn ? "▸ ডিজিটাল প্রেসক্রিপশন সম্পাদনা করুন" : "▸ Edit Digital Prescription"}
              </summary>
              <div class="mt-2 space-y-2">
                <textarea
                  rows="6"
                  bind:value={editDigitalText}
                  placeholder={isBn ? "ডিজিটাল ওষুধের তালিকা ও ডোজ..." : "Digital medicines list & dosage..."}
                  class="w-full px-3 py-2.5 rounded-lg bg-black/30 border border-emerald-500/30 text-sm text-emerald-100 font-mono leading-relaxed focus:outline-none focus:border-teal-400 focus:ring-1 focus:ring-teal-400/30"
                ></textarea>
                <div class="flex gap-2">
                  <input
                    type="text"
                    bind:value={editDigitalReason}
                    placeholder={isBn ? "সংশোধনের কারণ (অডিট লগের জন্য)" : "Edit reason (audit log)"}
                    class="flex-1 h-8 px-2.5 rounded-lg bg-black/30 border border-emerald-500/30 text-[11px] text-emerald-100"
                  />
                  <button
                    type="button"
                    onclick={handleSaveDigitalRx}
                    disabled={savingDigitalRx || !editDigitalText.trim()}
                    class="px-3 h-8 rounded-lg bg-teal-500 hover:bg-teal-400 text-[#041815] text-[11px] font-bold cursor-pointer disabled:opacity-50"
                  >
                    {savingDigitalRx ? "..." : (isBn ? "সেভ ও লগ করুন" : "Save & Log")}
                  </button>
                </div>
              </div>
            </details>
          </div>
        {:else}
          <form onsubmit={handleUnlockPrescription} class="space-y-3">
            <div>
              <label for="vault-code" class="block text-xs font-medium text-emerald-200 mb-1.5">
                {isBn ? "ফার্মেসি কোড (pharmacy_code)" : "Pharmacy Code (PHM-XXXX)"}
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
                {isBn ? "বাতিল" : "Cancel"}
              </button>
              <button
                type="submit"
                disabled={unlocking}
                class="px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] text-xs font-bold transition disabled:opacity-50"
              >
                {unlocking
                  ? isBn
                    ? "আনলক হচ্ছে..."
                    : "Unlocking..."
                  : isBn
                    ? "ভল্ট আনলক করুন"
                    : "Unlock Vault"}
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
    aria-label={isBn ? "প্রেসক্রিপশন ফুলস্ক্রিন ভিউয়ার" : "Prescription Fullscreen Viewer"}
  >
    <div class="flex items-center justify-between px-4 py-3 bg-black/80 border-b border-white/10">
      <span class="text-sm font-semibold text-white">
        {isBn ? "প্রেসক্রিপশন ইমেজ" : "Prescription Image"} — #{selectedOrder?.order_number || ''}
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
