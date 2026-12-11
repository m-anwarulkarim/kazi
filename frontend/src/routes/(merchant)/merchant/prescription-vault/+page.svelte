<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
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
  import SearchToolbar from "$lib/components/shared/SearchToolbar.svelte";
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
  let searchQuery = $state("");

  const filteredOrders = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q) return orders;
    return orders.filter((o) => {
      const sealedText = sealedBagMap[o.id] ? "sealed bag ready" : "waiting";
      const rxText = o.has_prescription ? "prescription rx" : "otc no prescription";
      return (
        (o.order_number ?? "").toLowerCase().includes(q) ||
        (o.id ?? "").toLowerCase().includes(q) ||
        (o.status ?? "").toLowerCase().includes(q) ||
        sealedText.includes(q) ||
        rxText.includes(q)
      );
    });
  });

  // ── Vault access settings (per store) ──
  let mode = $state<VaultMode>("session");
  let sessionActive = $state(false);
  let sessionMinutes = $state(30);
  let canEditSettings = $state(false);
  let settingsOpen = $state(false);
  let savingMode = $state<VaultMode | "">("");

  const MODES: { key: VaultMode; icon: typeof Lock; label: [string, string] }[] = [
    {
      key: "session",
      icon: Clock3,
      label: ["Unlock once, stay unlocked", "Enter the code once; the vault stays open for 30 minutes on your account. Recommended."]
    },
    {
      key: "code",
      icon: KeyRound,
      label: ["Code for every prescription", "Strictest. Best for shared counter devices."]
    },
    {
      key: "open",
      icon: Unlock,
      label: ["No code", "Signed-in staff open prescriptions directly. Every access is still logged."]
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
    if (min < 1) return t('just_now');
    if (min < 60) return t('ui_min_ago', { p0: min });
    const h = Math.round(min / 60);
    if (h < 24) return t('ui_h_ago_3', { p0: h });
    const d = Math.round(h / 24);
    return t('ui_d_ago_2', { p0: d });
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
          total_amount: typeof o.total_amount_minor === "number" ? o.total_amount_minor / (country.current.config?.minor_units_per_major ?? 100) : undefined,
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
    toast.success(t('ui_pharmacy_code_copied'));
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
      toast.success(t('ui_access_setting_saved'));
    } catch (err: any) {
      toast.error(err?.message || (t('ui_could_not_save_2')));
    } finally {
      savingMode = "";
    }
  }

  async function lockNow() {
    await api.post("/merchant/pharmacy/vault-lock", {}).catch(() => null);
    sessionActive = false;
    toast.success(t('ui_vault_locked'));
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
        (t('ui_invalid_pharmacy_code_or_unable_to_unlock'));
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
      unlockError = t('ui_please_enter_your_pharmacy_code');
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
        toast.success(t('ui_digital_prescription_updated_and_logged'));
      } else {
        toast.error(res.error || "Failed to update");
      }
    } catch {
      toast.error(t('p4_server_error_2'));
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
          ? t('ui_marked_as_sealed_bag_ready')
          : t('ui_sealed_bag_status_cleared')
      );
    } catch (err: any) {
      sealedBagMap = { ...sealedBagMap, [orderId]: prev }; // roll back
      toast.error(err?.message || (t('ui_could_not_save_sealed_bag_status')));
    }
  }

  function openFullscreen() {
    rxZoom = 1;
    rxRotation = 0;
    fullscreenRx = true;
  }
</script>

<svelte:head>
  <title>{t('ui_prescription_vault_kazi')}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5">
  <!-- Header -->
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="flex items-center gap-3">
      <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
        <Stethoscope class="h-6 w-6" />
      </div>
      <div>
        <h1 class="text-2xl font-black tracking-tight">{t('ui_prescription_vault')}</h1>
        <p class="text-sm text-muted-foreground">
          {pharmacyName || (t('ui_verify_prescriptions_dispense_medicines'))}
        </p>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button variant="outline" size="sm" onclick={() => (settingsOpen = true)} class="gap-1.5">
        <Settings2 class="h-4 w-4" />
        {t('ui_access_settings')}
      </Button>
      <Button variant="outline" size="sm" onclick={loadPharmacyData} disabled={refreshing} class="gap-1.5">
        <RefreshCw class="h-4 w-4 {refreshing ? 'animate-spin' : ''}" />
        {t('refresh')}
      </Button>
    </div>
  </div>

  <!-- Overview -->
  <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
    <Card>
      <CardContent class="flex items-center gap-3 p-4">
        <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-amber-500/10 text-amber-600"><ClipboardList class="h-5 w-5" /></div>
        <div>
          <p class="text-xs text-muted-foreground">{t('ui_waiting_to_pack')}</p>
          <p class="text-2xl font-black">{waitingCount}</p>
        </div>
      </CardContent>
    </Card>
    <Card>
      <CardContent class="flex items-center gap-3 p-4">
        <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600"><PackageCheck class="h-5 w-5" /></div>
        <div>
          <p class="text-xs text-muted-foreground">{t('ui_sealed_bags_ready')}</p>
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
            <p class="text-xs text-muted-foreground">{t('ui_vault_status')}</p>
            <p class="text-sm font-bold">
              {#if mode === "open"}{t('ui_open_no_code')}
              {:else if sessionActive}{t('ui_unlocked_min', { p0: sessionMinutes })}
              {:else}{t('ui_locked')}{/if}
            </p>
          </div>
        </div>
        {#if mode === "session" && sessionActive}
          <Button size="sm" variant="outline" onclick={lockNow}>{t('ui_lock_now')}</Button>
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
            <p class="text-xs text-muted-foreground">{t('ui_your_pharmacy_code')}</p>
            <p class="font-mono text-lg font-bold tracking-wider">{showCode ? pharmacyCode || "—" : maskedCode}</p>
          </div>
        </div>
        <div class="flex gap-2">
          <Button variant="outline" size="sm" onclick={() => (showCode = !showCode)} disabled={!pharmacyCode} class="gap-1.5">
            {#if showCode}<EyeOff class="h-4 w-4" />{:else}<Eye class="h-4 w-4" />{/if}
            {showCode ? (t('pm_hide')) : t('pm_show')}
          </Button>
          <Button variant="outline" size="sm" onclick={copyPharmacyCode} disabled={!pharmacyCode} class="gap-1.5">
            <Copy class="h-4 w-4" />{t('ord_detail_copy')}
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
          <h2 class="text-base font-bold">{t('ui_pharmacy_orders')}</h2>
          <p class="text-xs text-muted-foreground">
            {t('ui_check_the_prescription_then_mark_the_seale')}
          </p>
        </div>
        <Tabs.Root value={scope} onValueChange={(v) => setScope(v as "prescription" | "all")}>
          <Tabs.List>
            <Tabs.Trigger value="prescription">{t('ui_with_prescription')}</Tabs.Trigger>
            <Tabs.Trigger value="all">{t('ui_all_orders')}</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
      </div>

      <div class="border-b px-4 py-3">
        <SearchToolbar
          bind:value={searchQuery}
          placeholder="Search by order number, status, or prescription type..."
          compact
          resultCount={filteredOrders.length}
          totalCount={orders.length}
        />
      </div>

      {#if loading}
        <div class="flex items-center justify-center gap-2 p-12 text-sm text-muted-foreground">
          <Loader2 class="h-4 w-4 animate-spin" />{t('loading_orders')}
        </div>
      {:else if filteredOrders.length === 0}
        <div class="space-y-2 p-12 text-center">
          <PackageCheck class="mx-auto h-10 w-10 text-muted-foreground/50" />
          {#if searchQuery.trim().length > 0}
            <p class="text-sm font-semibold">No pharmacy orders match your search</p>
            <p class="text-xs text-muted-foreground">
              Try searching by another order number or status.
            </p>
            <Button variant="outline" size="sm" onclick={() => (searchQuery = "")} class="cursor-pointer">
              Clear search
            </Button>
          {:else}
            <p class="text-sm font-semibold">{t('ui_no_pharmacy_orders_yet')}</p>
            <p class="text-xs text-muted-foreground">
              {t('ui_new_orders_will_show_up_here_as_soon_as_cu')}
            </p>
          {/if}
        </div>
      {:else}
        <ul class="divide-y">
          {#each filteredOrders as order (order.id)}
            {@const sealed = !!sealedBagMap[order.id]}
            <li class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
              <div class="space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-mono text-sm font-bold">#{order.order_number || order.id.slice(0, 8)}</span>
                  <Badge variant="secondary" class="capitalize">{order.status}</Badge>
                  {#if sealed}
                    <Badge class="gap-1 bg-emerald-600 text-white"><CheckCircle2 class="h-3 w-3" />{t('ui_bag_ready')}</Badge>
                  {/if}
                </div>
                <p class="text-xs text-muted-foreground">
                  {#if order.total_amount !== undefined}{i18n.formatPrice(order.total_amount, country.currencyCode)}{/if}
                  {#if order.items_count !== undefined} · {order.items_count} {t('ui_items')}{/if}
                  {#if order.created_at} · {timeAgo(order.created_at)}{/if}
                </p>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                {#if order.has_prescription}
                  <Button size="sm" onclick={() => openVault(order)} class="gap-1.5">
                    {#if unlockedNow}<Unlock class="h-4 w-4" />{:else}<Lock class="h-4 w-4" />{/if}
                    {t('ui_open_prescription')}
                  </Button>
                {:else}
                  <Badge variant="outline">{t('ui_no_prescription_otc')}</Badge>
                {/if}
                <Button size="sm" variant={sealed ? "default" : "outline"} onclick={() => toggleSealedBag(order.id)} class="gap-1.5">
                  {#if sealed}<Check class="h-4 w-4" />{:else}<PackageCheck class="h-4 w-4" />{/if}
                  {t('ui_sealed_bag_ready')}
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
        {t('ui_prescription')} · #{selectedOrder?.order_number || selectedOrder?.id.slice(0, 8)}
      </Dialog.Title>
      <Dialog.Description>
        {unlocked
          ? t('ui_every_access_and_edit_is_saved_to_the_audi')
          : t('ui_enter_your_pharmacy_code_to_see_this_presc')}
      </Dialog.Description>
    </Dialog.Header>

    {#if unlocking && !unlocked}
      <div class="flex items-center justify-center gap-2 py-10 text-sm text-muted-foreground">
        <Loader2 class="h-4 w-4 animate-spin" />{t('ui_opening')}
      </div>
    {:else if unlocked}
      <div class="space-y-4">
        {#if rxUrl}
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <p class="text-xs font-bold text-muted-foreground">{t('ui_original_image')}</p>
              <Button size="sm" variant="outline" onclick={viewOriginal}>
                {showOriginalRx ? (t('pm_hide')) : t('view')}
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
            <FileText class="h-3.5 w-3.5" />{t('ui_digital_prescription')}
          </p>
          <div class="max-h-44 overflow-y-auto whitespace-pre-wrap rounded-xl border bg-muted/50 p-3 font-mono text-sm">
            {rxNotes || (t('ui_no_digital_text_available'))}
          </div>
        </div>

        <details class="rounded-xl border p-3">
          <summary class="cursor-pointer select-none text-xs font-bold">{t('ui_edit_digital_prescription')}</summary>
          <div class="mt-3 space-y-2">
            <Textarea rows={5} bind:value={editDigitalText} placeholder={t('ui_medicines_list_dosage')} class="font-mono text-sm" />
            <div class="flex gap-2">
              <Input bind:value={editDigitalReason} placeholder={t('ui_edit_reason_audit_log')} class="h-9 flex-1 text-xs" />
              <Button size="sm" onclick={saveDigitalRx} disabled={savingDigitalRx || !editDigitalText.trim()}>
                {savingDigitalRx ? "..." : t('ui_save_log')}
              </Button>
            </div>
          </div>
        </details>
      </div>
    {:else}
      <form onsubmit={submitCode} class="space-y-3">
        <div class="space-y-1.5">
          <Label for="vault-code">{t('ui_pharmacy_code')}</Label>
          <Input id="vault-code" bind:value={vaultCodeInput} placeholder="PHM-XXXX" autocomplete="off" class="h-11 font-mono uppercase tracking-wider" />
          {#if mode === "session"}
            <p class="text-xs text-muted-foreground">
              {t('ui_enter_it_once_no_code_needed_again_for_min', { p0: sessionMinutes })}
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
          <Button type="button" variant="outline" onclick={() => (vaultOpen = false)}>{t('p4_cancel')}</Button>
          <Button type="submit" disabled={unlocking} class="gap-1.5">
            {#if unlocking}<Loader2 class="h-4 w-4 animate-spin" />{/if}
            {t('ui_unlock')}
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
      <Dialog.Title class="flex items-center gap-2"><Settings2 class="h-5 w-5" />{t('ui_prescription_access')}</Dialog.Title>
      <Dialog.Description>
        {t('ui_choose_how_prescriptions_are_opened_every_')}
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
              {m.label[0]}
              {#if active}<Badge variant="secondary">{t('p4_active_2')}</Badge>{/if}
            </span>
            <span class="block text-xs text-muted-foreground">{m.label[1]}</span>
          </span>
        </button>
      {/each}
    </div>
    {#if !canEditSettings}
      <p class="text-xs text-muted-foreground">
        {t('ui_only_the_store_owner_can_change_this_setti')}
      </p>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Fullscreen image viewer -->
<Dialog.Root bind:open={fullscreenRx}>
  <Dialog.Content class="flex h-[92vh] max-w-[96vw] flex-col gap-3 sm:max-w-[96vw]">
    <Dialog.Header class="flex-row items-center justify-between space-y-0">
      <Dialog.Title>{t('ui_prescription_image')}</Dialog.Title>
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
