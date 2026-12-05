<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import * as Alert from "$lib/components/ui/alert/index.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import {
    ShieldCheck,
    Lock,
    Unlock,
    PackageCheck,
    Copy,
    Eye,
    EyeOff,
    RefreshCw,
    FileText,
    CheckCircle2,
    AlertCircle,
    Stethoscope,
    Maximize2,
    ZoomIn,
    ZoomOut,
    RotateCw,
    Settings2,
    Loader2,
    ClipboardList,
    KeyRound,
    Clock3,
    Check
  } from "lucide-svelte";

  type VaultMode = "code" | "session" | "open";

  interface PharmacyOrder {
    id: string;
    order_number?: string;
    status: string;
    total_amount?: number;
    items_count?: number;
    has_prescription?: boolean;
    sealed_bag_ready?: boolean;
    created_at?: string;
  }

  const isBn = $derived(i18n.locale === "bn");

  // ── Data ──
  let loading = $state(true);
  let refreshing = $state(false);
  let pharmacyCode = $state("");
  let showCode = $state(false);
  let pharmacyName = $state("");
  let orders = $state<PharmacyOrder[]>([]);
  let sealedBagMap = $state<Record<string, boolean>>({});
  /** "prescription" = only orders carrying a prescription (default), "all" = every order */
  let scope = $state<"prescription" | "all">("prescription");

  // ── Vault access settings (per store) ──
  let mode = $state<VaultMode>("session");
  let sessionActive = $state(false);
  let sessionMinutes = $state(30);
  let canEditSettings = $state(false);
  let settingsOpen = $state(false);
  let savingMode = $state<VaultMode | "">("");

  const MODES: { key: VaultMode; icon: typeof Lock; en: [string, string]; bn: [string, string] }[] = [
    {
      key: "session",
      icon: Clock3,
      en: ["Unlock once, stay unlocked", "Enter the code once; the vault stays open for 30 minutes on your account. Recommended."],
      bn: ["একবার আনলক, ৩০ মিনিট খোলা", "একবার কোড দিলে আপনার অ্যাকাউন্টে ৩০ মিনিট ভল্ট খোলা থাকবে। সুপারিশকৃত।"]
    },
    {
      key: "code",
      icon: KeyRound,
      en: ["Code for every prescription", "Strictest. Best for shared counter devices."],
      bn: ["প্রতিটি প্রেসক্রিপশনে কোড", "সবচেয়ে কড়া। শেয়ার্ড কাউন্টার ডিভাইসের জন্য ভালো।"]
    },
    {
      key: "open",
      icon: Unlock,
      en: ["No code", "Signed-in staff open prescriptions directly. Every access is still logged."],
      bn: ["কোড ছাড়া", "লগইন করা স্টাফ সরাসরি খুলতে পারবেন। প্রতিটি অ্যাক্সেস তবুও লগ হয়।"]
    }
  ];

  const unlockedNow = $derived(mode === "open" || sessionActive);

  // ── Prescription vault dialog ──
  let vaultOpen = $state(false);
  let selectedOrder = $state<PharmacyOrder | null>(null);
  let vaultCodeInput = $state("");
  let unlocking = $state(false);
  let unlockError = $state("");
  let unlocked = $state(false);
  let rxUrl = $state<string | null>(null);
  let rxNotes = $state<string | null>(null);
  let showOriginalRx = $state(false);
  let editDigitalText = $state("");
  let editDigitalReason = $state("");
  let savingDigitalRx = $state(false);

  let fullscreenRx = $state(false);
  let rxZoom = $state(1);
  let rxRotation = $state(0);

  const sealedCount = $derived(orders.filter((o) => sealedBagMap[o.id]).length);
  const waitingCount = $derived(orders.filter((o) => o.has_prescription && !sealedBagMap[o.id]).length);
  const maskedCode = $derived(pharmacyCode ? pharmacyCode.slice(0, 4) + "••••" : "—");

  function timeAgo(iso?: string): string {
    if (!iso) return "";
    const min = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 60000));
    if (min < 1) return isBn ? "এইমাত্র" : "just now";
    if (min < 60) return isBn ? `${min} মি. আগে` : `${min} min ago`;
    const h = Math.round(min / 60);
    if (h < 24) return isBn ? `${h} ঘণ্টা আগে` : `${h} h ago`;
    const d = Math.round(h / 24);
    return isBn ? `${d} দিন আগে` : `${d} d ago`;
  }

  async function loadSettings() {
    const res = await api
      .get<{ mode: VaultMode; session_active: boolean; session_minutes: number; can_edit: boolean }>("/merchant/pharmacy/vault-settings")
      .catch(() => null);
    if (res?.success && res.data) {
      mode = res.data.mode;
      sessionActive = res.data.session_active;
      sessionMinutes = res.data.session_minutes;
      canEditSettings = res.data.can_edit;
    }
  }

  async function loadPharmacyData() {
    refreshing = true;
    try {
      const [profileRes, ordersRes] = await Promise.all([
        api.get<any>("/restaurants/my").catch(() => null),
        api.get<any[]>(`/merchant/pharmacy/orders?scope=${scope}`).catch(() => null)
      ]);
      if (profileRes?.data) {
        pharmacyName = profileRes.data.business_name || profileRes.data.name || "";
        // The backend creates the code on first load; never invent a placeholder here.
        pharmacyCode = profileRes.data.pharmacy_code || "";
      }
      if (ordersRes?.success && Array.isArray(ordersRes.data)) {
        const list: PharmacyOrder[] = ordersRes.data.map((o: any) => ({
          id: o.id,
          order_number: o.order_number,
          status: o.status,
          total_amount: typeof o.total_amount_minor === "number" ? o.total_amount_minor / 100 : undefined,
          items_count: o.items_count,
          has_prescription: !!o.has_prescription,
          sealed_bag_ready: !!o.sealed_bag_ready,
          created_at: o.created_at
        }));
        orders = list;
        sealedBagMap = Object.fromEntries(list.map((o) => [o.id, !!o.sealed_bag_ready]));
      }
    } catch (err) {
      console.warn("Pharmacy panel load notice:", err);
    } finally {
      loading = false;
      refreshing = false;
    }
  }

  function setScope(next: "prescription" | "all") {
    if (scope === next) return;
    scope = next;
    loading = true;
    void loadPharmacyData();
  }

  onMount(() => {
    void loadSettings();
    void loadPharmacyData();
  });

  function copyPharmacyCode() {
    if (!pharmacyCode || typeof navigator === "undefined" || !navigator.clipboard) return;
    navigator.clipboard.writeText(pharmacyCode);
    toast.success(isBn ? "ফার্মেসি কোড কপি করা হয়েছে" : "Pharmacy code copied");
  }

  // ── Access mode ──
  async function chooseMode(next: VaultMode) {
    if (!canEditSettings || next === mode || savingMode) return;
    savingMode = next;
    try {
      const res = await api.put("/merchant/pharmacy/vault-settings", { mode: next });
      if (!res.success) throw new Error(res.error || res.message);
      mode = next;
      sessionActive = next === "open";
      toast.success(isBn ? "অ্যাক্সেস সেটিং সেভ হয়েছে" : "Access setting saved");
    } catch (err: any) {
      toast.error(err?.message || (isBn ? "সেভ করা যায়নি" : "Could not save"));
    } finally {
      savingMode = "";
    }
  }

  async function lockNow() {
    await api.post("/merchant/pharmacy/vault-lock", {}).catch(() => null);
    sessionActive = false;
    toast.success(isBn ? "ভল্ট লক করা হয়েছে" : "Vault locked");
  }

  // ── Open / unlock ──
  async function openVault(order: PharmacyOrder) {
    selectedOrder = order;
    vaultCodeInput = "";
    unlockError = "";
    unlocked = false;
    rxUrl = null;
    rxNotes = null;
    showOriginalRx = false;
    vaultOpen = true;
    // No code needed when the store runs in "open" mode or the session is still unlocked.
    if (unlockedNow) await unlock("");
  }

  async function unlock(code: string) {
    if (!selectedOrder) return;
    unlocking = true;
    unlockError = "";
    try {
      const res = await api.post<any>("/merchant/pharmacy/unlock-prescription", {
        order_id: selectedOrder.id,
        pharmacy_code: code
      });
      if (!res.success) throw new Error(res.error || res.message || "Unlock failed");
      rxUrl = res.data?.prescription_url || null;
      rxNotes = res.data?.prescription_notes || null;
      editDigitalText = rxNotes || "";
      unlocked = true;
      if (mode === "session") sessionActive = true;
    } catch (err: any) {
      unlockError =
        err?.message ||
        (isBn ? "কোডটি সঠিক নয় বা আনলক করা যায়নি" : "Invalid pharmacy code or unable to unlock");
      // A stale "unlocked" session (expired on the server) falls back to asking for the code.
      if (mode === "session") sessionActive = false;
    } finally {
      unlocking = false;
    }
  }

  function submitCode(e: Event) {
    e.preventDefault();
    const code = vaultCodeInput.trim().toUpperCase();
    if (!code) {
      unlockError = isBn ? "আপনার ফার্মেসি কোড লিখুন" : "Please enter your pharmacy code";
      return;
    }
    void unlock(code);
  }

  async function viewOriginal() {
    if (!selectedOrder) return;
    showOriginalRx = !showOriginalRx;
    if (showOriginalRx) {
      await api
        .post("/merchant/pharmacy/view-original-log", { order_id: selectedOrder.id, reason: "Pharmacist temporary original view" })
        .catch(() => {});
    }
  }

  async function saveDigitalRx() {
    if (!selectedOrder || !editDigitalText.trim() || savingDigitalRx) return;
    savingDigitalRx = true;
    try {
      const res = await api.put("/merchant/pharmacy/prescription-digital", {
        order_id: selectedOrder.id,
        digital_text: editDigitalText.trim(),
        reason: editDigitalReason.trim() || "Pharmacist correction"
      });
      if (res.success) {
        rxNotes = editDigitalText.trim();
        editDigitalReason = "";
        toast.success(isBn ? "ডিজিটাল প্রেসক্রিপশন আপডেট ও লগ করা হয়েছে" : "Digital prescription updated and logged");
      } else {
        toast.error(res.error || "Failed to update");
      }
    } catch {
      toast.error(isBn ? "সার্ভার এরর" : "Server error");
    } finally {
      savingDigitalRx = false;
    }
  }

  async function toggleSealedBag(orderId: string) {
    const prev = !!sealedBagMap[orderId];
    const next = !prev;
    sealedBagMap = { ...sealedBagMap, [orderId]: next }; // optimistic
    try {
      const res = await api.put("/merchant/pharmacy/sealed-bag", { order_id: orderId, ready: next });
      if (!res.success) throw new Error(res.error || res.message);
      toast.success(
        next
          ? isBn ? "সিলড ব্যাগ প্রস্তুত হিসেবে চিহ্নিত" : "Marked as Sealed Bag Ready"
          : isBn ? "সিলড ব্যাগ স্ট্যাটাস সরানো হয়েছে" : "Sealed Bag status cleared"
      );
    } catch (err: any) {
      sealedBagMap = { ...sealedBagMap, [orderId]: prev }; // roll back
      toast.error(err?.message || (isBn ? "সেভ করা যায়নি" : "Could not save sealed bag status"));
    }
  }

  function openFullscreen() {
    rxZoom = 1;
    rxRotation = 0;
    fullscreenRx = true;
  }
</script>

<svelte:head>
  <title>{isBn ? "প্রেসক্রিপশন ভল্ট | কাজী" : "Prescription Vault | KAZI"}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5">
  <!-- Header -->
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="flex items-center gap-3">
      <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
        <Stethoscope class="h-6 w-6" />
      </div>
      <div>
        <h1 class="text-2xl font-black tracking-tight">{isBn ? "প্রেসক্রিপশন ভল্ট" : "Prescription Vault"}</h1>
        <p class="text-sm text-muted-foreground">
          {pharmacyName || (isBn ? "প্রেসক্রিপশন যাচাই ও ওষুধ ডিসপেন্স করুন" : "Verify prescriptions & dispense medicines")}
        </p>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button variant="outline" size="sm" onclick={() => (settingsOpen = true)} class="gap-1.5">
        <Settings2 class="h-4 w-4" />
        {isBn ? "অ্যাক্সেস সেটিং" : "Access settings"}
      </Button>
      <Button variant="outline" size="sm" onclick={loadPharmacyData} disabled={refreshing} class="gap-1.5">
        <RefreshCw class="h-4 w-4 {refreshing ? 'animate-spin' : ''}" />
        {isBn ? "রিফ্রেশ" : "Refresh"}
      </Button>
    </div>
  </div>

  <!-- Overview -->
  <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
    <Card>
      <CardContent class="flex items-center gap-3 p-4">
        <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-amber-500/10 text-amber-600"><ClipboardList class="h-5 w-5" /></div>
        <div>
          <p class="text-xs text-muted-foreground">{isBn ? "প্যাকিংয়ের অপেক্ষায়" : "Waiting to pack"}</p>
          <p class="text-2xl font-black">{waitingCount}</p>
        </div>
      </CardContent>
    </Card>
    <Card>
      <CardContent class="flex items-center gap-3 p-4">
        <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600"><PackageCheck class="h-5 w-5" /></div>
        <div>
          <p class="text-xs text-muted-foreground">{isBn ? "সিলড ব্যাগ প্রস্তুত" : "Sealed bags ready"}</p>
          <p class="text-2xl font-black">{sealedCount}</p>
        </div>
      </CardContent>
    </Card>
    <Card>
      <CardContent class="flex items-center justify-between gap-3 p-4">
        <div class="flex items-center gap-3">
          <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
            {#if unlockedNow}<Unlock class="h-5 w-5" />{:else}<Lock class="h-5 w-5" />{/if}
          </div>
          <div>
            <p class="text-xs text-muted-foreground">{isBn ? "ভল্ট স্ট্যাটাস" : "Vault status"}</p>
            <p class="text-sm font-bold">
              {#if mode === "open"}{isBn ? "কোড ছাড়া খোলা" : "Open (no code)"}
              {:else if sessionActive}{isBn ? `আনলকড · ${sessionMinutes} মি.` : `Unlocked · ${sessionMinutes} min`}
              {:else}{isBn ? "লকড" : "Locked"}{/if}
            </p>
          </div>
        </div>
        {#if mode === "session" && sessionActive}
          <Button size="sm" variant="outline" onclick={lockNow}>{isBn ? "লক করুন" : "Lock now"}</Button>
        {/if}
      </CardContent>
    </Card>
  </div>

  <!-- Pharmacy code (kept masked; needed only in code / session modes) -->
  {#if mode !== "open"}
    <Card>
      <CardContent class="flex flex-wrap items-center justify-between gap-3 p-4">
        <div class="flex items-center gap-3">
          <ShieldCheck class="h-5 w-5 text-primary" />
          <div>
            <p class="text-xs text-muted-foreground">{isBn ? "আপনার ফার্মেসি কোড" : "Your pharmacy code"}</p>
            <p class="font-mono text-lg font-bold tracking-wider">{showCode ? pharmacyCode || "—" : maskedCode}</p>
          </div>
        </div>
        <div class="flex gap-2">
          <Button variant="outline" size="sm" onclick={() => (showCode = !showCode)} disabled={!pharmacyCode} class="gap-1.5">
            {#if showCode}<EyeOff class="h-4 w-4" />{:else}<Eye class="h-4 w-4" />{/if}
            {showCode ? (isBn ? "লুকান" : "Hide") : isBn ? "দেখান" : "Show"}
          </Button>
          <Button variant="outline" size="sm" onclick={copyPharmacyCode} disabled={!pharmacyCode} class="gap-1.5">
            <Copy class="h-4 w-4" />{isBn ? "কপি" : "Copy"}
          </Button>
        </div>
      </CardContent>
    </Card>
  {/if}

  <!-- Orders -->
  <Card>
    <CardContent class="p-0">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b p-4">
        <div>
          <h2 class="text-base font-bold">{isBn ? "ফার্মেসি অর্ডার" : "Pharmacy orders"}</h2>
          <p class="text-xs text-muted-foreground">
            {isBn ? "প্রেসক্রিপশন যাচাই করুন, তারপর সিলড ব্যাগ প্রস্তুত চিহ্নিত করুন" : "Check the prescription, then mark the sealed bag ready"}
          </p>
        </div>
        <Tabs.Root value={scope} onValueChange={(v) => setScope(v as "prescription" | "all")}>
          <Tabs.List>
            <Tabs.Trigger value="prescription">{isBn ? "প্রেসক্রিপশনসহ" : "With prescription"}</Tabs.Trigger>
            <Tabs.Trigger value="all">{isBn ? "সব অর্ডার" : "All orders"}</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
      </div>

      {#if loading}
        <div class="flex items-center justify-center gap-2 p-12 text-sm text-muted-foreground">
          <Loader2 class="h-4 w-4 animate-spin" />{isBn ? "অর্ডার লোড হচ্ছে..." : "Loading orders..."}
        </div>
      {:else if orders.length === 0}
        <div class="space-y-2 p-12 text-center">
          <PackageCheck class="mx-auto h-10 w-10 text-muted-foreground/50" />
          <p class="text-sm font-semibold">{isBn ? "এখনো কোনো ফার্মেসি অর্ডার নেই" : "No pharmacy orders yet"}</p>
          <p class="text-xs text-muted-foreground">
            {isBn ? "নতুন অর্ডার এলে এখানে দেখা যাবে।" : "New orders will show up here as soon as customers place them."}
          </p>
        </div>
      {:else}
        <ul class="divide-y">
          {#each orders as order (order.id)}
            {@const sealed = !!sealedBagMap[order.id]}
            <li class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
              <div class="space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-sm font-bold">#{order.order_number || order.id.slice(0, 8)}</span>
                  <Badge variant="secondary" class="capitalize">{order.status}</Badge>
                  {#if sealed}
                    <Badge class="gap-1 bg-emerald-600 text-white"><CheckCircle2 class="h-3 w-3" />{isBn ? "ব্যাগ প্রস্তুত" : "Bag ready"}</Badge>
                  {/if}
                </div>
                <p class="text-xs text-muted-foreground">
                  {#if order.total_amount !== undefined}৳{order.total_amount}{/if}
                  {#if order.items_count !== undefined} · {order.items_count} {isBn ? "টি আইটেম" : "items"}{/if}
                  {#if order.created_at} · {timeAgo(order.created_at)}{/if}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                {#if order.has_prescription}
                  <Button size="sm" onclick={() => openVault(order)} class="gap-1.5">
                    {#if unlockedNow}<Unlock class="h-4 w-4" />{:else}<Lock class="h-4 w-4" />{/if}
                    {isBn ? "প্রেসক্রিপশন দেখুন" : "Open prescription"}
                  </Button>
                {:else}
                  <Badge variant="outline">{isBn ? "প্রেসক্রিপশন নেই (OTC)" : "No prescription (OTC)"}</Badge>
                {/if}
                <Button size="sm" variant={sealed ? "default" : "outline"} onclick={() => toggleSealedBag(order.id)} class="gap-1.5">
                  {#if sealed}<Check class="h-4 w-4" />{:else}<PackageCheck class="h-4 w-4" />{/if}
                  {isBn ? "সিলড ব্যাগ প্রস্তুত" : "Sealed bag ready"}
                </Button>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </CardContent>
  </Card>
</div>

<!-- Prescription dialog -->
<Dialog.Root bind:open={vaultOpen}>
  <Dialog.Content class="max-h-[92vh] overflow-y-auto sm:max-w-xl">
    <Dialog.Header>
      <Dialog.Title class="flex items-center gap-2">
        {#if unlocked}<Unlock class="h-5 w-5 text-emerald-600" />{:else}<Lock class="h-5 w-5 text-primary" />{/if}
        {isBn ? "প্রেসক্রিপশন" : "Prescription"} · #{selectedOrder?.order_number || selectedOrder?.id.slice(0, 8)}
      </Dialog.Title>
      <Dialog.Description>
        {unlocked
          ? isBn ? "প্রতিটি খোলা ও সংশোধন অডিট লগে সংরক্ষিত হয়।" : "Every access and edit is saved to the audit log."
          : isBn ? "প্রেসক্রিপশন দেখতে ফার্মেসি কোড দিন।" : "Enter your pharmacy code to see this prescription."}
      </Dialog.Description>
    </Dialog.Header>

    {#if unlocking && !unlocked}
      <div class="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground">
        <Loader2 class="h-4 w-4 animate-spin" />{isBn ? "খোলা হচ্ছে..." : "Opening..."}
      </div>
    {:else if unlocked}
      <div class="space-y-4">
        {#if rxUrl}
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-bold text-muted-foreground">{isBn ? "অরিজিনাল ছবি" : "Original image"}</p>
              <Button size="sm" variant="outline" onclick={viewOriginal}>
                {showOriginalRx ? (isBn ? "লুকান" : "Hide") : isBn ? "দেখুন" : "View"}
              </Button>
            </div>
            {#if showOriginalRx}
              <button type="button" onclick={openFullscreen} class="group relative block w-full cursor-zoom-in" aria-label="Fullscreen">
                <img src={rxUrl} alt="Prescription" class="max-h-80 w-full rounded-xl border bg-muted object-contain" />
                <span class="absolute right-2 top-2 rounded-lg bg-black/60 p-1.5 text-white opacity-0 transition-opacity group-hover:opacity-100">
                  <Maximize2 class="h-4 w-4" />
                </span>
              </button>
            {/if}
          </div>
        {/if}

        <div class="space-y-2">
          <p class="flex items-center gap-1.5 text-xs font-bold text-muted-foreground">
            <FileText class="h-3.5 w-3.5" />{isBn ? "ডিজিটাল প্রেসক্রিপশন" : "Digital prescription"}
          </p>
          <div class="max-h-44 overflow-y-auto whitespace-pre-wrap rounded-xl border bg-muted/50 p-3 font-mono text-sm">
            {rxNotes || (isBn ? "কোনো ডিজিটাল টেক্সট নেই" : "No digital text available")}
          </div>
        </div>

        <details class="rounded-xl border p-3">
          <summary class="cursor-pointer select-none text-xs font-bold">{isBn ? "ডিজিটাল প্রেসক্রিপশন সম্পাদনা" : "Edit digital prescription"}</summary>
          <div class="mt-3 space-y-2">
            <Textarea rows={5} bind:value={editDigitalText} placeholder={isBn ? "ওষুধের তালিকা ও ডোজ..." : "Medicines list & dosage..."} class="font-mono text-sm" />
            <div class="flex gap-2">
              <Input bind:value={editDigitalReason} placeholder={isBn ? "সংশোধনের কারণ (অডিট লগ)" : "Edit reason (audit log)"} class="h-9 flex-1 text-xs" />
              <Button size="sm" onclick={saveDigitalRx} disabled={savingDigitalRx || !editDigitalText.trim()}>
                {savingDigitalRx ? "..." : isBn ? "সেভ ও লগ" : "Save & log"}
              </Button>
            </div>
          </div>
        </details>
      </div>
    {:else}
      <form onsubmit={submitCode} class="space-y-3">
        <div class="space-y-1.5">
          <Label for="vault-code">{isBn ? "ফার্মেসি কোড" : "Pharmacy code"}</Label>
          <Input id="vault-code" bind:value={vaultCodeInput} placeholder="PHM-XXXX" autocomplete="off" class="h-11 font-mono uppercase tracking-wider" />
          {#if mode === "session"}
            <p class="text-xs text-muted-foreground">
              {isBn ? `একবার দিলে ${sessionMinutes} মিনিট আর কোড লাগবে না।` : `Enter it once — no code needed again for ${sessionMinutes} minutes.`}
            </p>
          {/if}
        </div>
        {#if unlockError}
          <Alert.Root variant="destructive">
            <AlertCircle class="h-4 w-4" />
            <Alert.Description>{unlockError}</Alert.Description>
          </Alert.Root>
        {/if}
        <Dialog.Footer>
          <Button type="button" variant="outline" onclick={() => (vaultOpen = false)}>{isBn ? "বাতিল" : "Cancel"}</Button>
          <Button type="submit" disabled={unlocking} class="gap-1.5">
            {#if unlocking}<Loader2 class="h-4 w-4 animate-spin" />{/if}
            {isBn ? "আনলক করুন" : "Unlock"}
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Access settings -->
<Dialog.Root bind:open={settingsOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title class="flex items-center gap-2"><Settings2 class="h-5 w-5" />{isBn ? "প্রেসক্রিপশন অ্যাক্সেস" : "Prescription access"}</Dialog.Title>
      <Dialog.Description>
        {isBn ? "কীভাবে প্রেসক্রিপশন খুলবেন তা ঠিক করুন। প্রতিটি অ্যাক্সেস সবসময় লগ হয়।" : "Choose how prescriptions are opened. Every access is always logged."}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-2">
      {#each MODES as m (m.key)}
        {@const MIcon = m.icon}
        {@const active = mode === m.key}
        <button
          type="button"
          disabled={!canEditSettings || !!savingMode}
          onclick={() => chooseMode(m.key)}
          class="flex w-full items-start gap-3 rounded-xl border p-3 text-left transition-colors {active ? 'border-primary bg-primary/5' : 'hover:bg-accent'} disabled:cursor-not-allowed disabled:opacity-70"
        >
          <span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {active ? 'bg-primary text-primary-foreground' : 'bg-muted'}">
            {#if savingMode === m.key}<Loader2 class="h-4 w-4 animate-spin" />{:else}<MIcon class="h-4 w-4" />{/if}
          </span>
          <span class="min-w-0 flex-1">
            <span class="flex items-center gap-2 text-sm font-bold">
              {isBn ? m.bn[0] : m.en[0]}
              {#if active}<Badge variant="secondary">{isBn ? "চালু" : "Active"}</Badge>{/if}
            </span>
            <span class="block text-xs text-muted-foreground">{isBn ? m.bn[1] : m.en[1]}</span>
          </span>
        </button>
      {/each}
    </div>
    {#if !canEditSettings}
      <p class="text-xs text-muted-foreground">
        {isBn ? "শুধু স্টোরের মালিক এই সেটিং বদলাতে পারেন।" : "Only the store owner can change this setting."}
      </p>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Fullscreen image viewer -->
<Dialog.Root bind:open={fullscreenRx}>
  <Dialog.Content class="flex h-[92vh] max-w-[96vw] flex-col gap-3 sm:max-w-[96vw]">
    <Dialog.Header class="flex-row items-center justify-between space-y-0">
      <Dialog.Title>{isBn ? "প্রেসক্রিপশন ছবি" : "Prescription image"}</Dialog.Title>
      <div class="mr-8 flex items-center gap-1.5">
        <Button size="icon" variant="outline" onclick={() => (rxZoom = Math.max(rxZoom - 0.5, 0.5))} aria-label="Zoom out"><ZoomOut class="h-4 w-4" /></Button>
        <span class="min-w-12 text-center text-xs text-muted-foreground">{Math.round(rxZoom * 100)}%</span>
        <Button size="icon" variant="outline" onclick={() => (rxZoom = Math.min(rxZoom + 0.5, 5))} aria-label="Zoom in"><ZoomIn class="h-4 w-4" /></Button>
        <Button size="icon" variant="outline" onclick={() => (rxRotation = (rxRotation + 90) % 360)} aria-label="Rotate"><RotateCw class="h-4 w-4" /></Button>
      </div>
    </Dialog.Header>
    <div class="flex flex-1 items-center justify-center overflow-auto rounded-xl bg-muted/40 p-4">
      {#if rxUrl}
        <img
          src={rxUrl}
          alt="Prescription fullscreen"
          class="max-w-none select-none transition-transform duration-200"
          style="transform: scale({rxZoom}) rotate({rxRotation}deg);"
          draggable="false"
        />
      {/if}
    </div>
  </Dialog.Content>
</Dialog.Root>
