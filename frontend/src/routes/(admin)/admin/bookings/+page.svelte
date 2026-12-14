<script lang="ts">
  import { onMount, onDestroy, tick } from "svelte";
  import { page } from "$app/state";
  import { replaceState } from "$app/navigation";
  import { api } from "$lib/api";
  import { i18n, formatNumber, formatPrice, t} from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as NativeSelect from "$lib/components/ui/native-select/index.js";
  import {
    ClipboardList,
    RefreshCw,
    Search,
    ShoppingBag,
    Car,
    Package,
    Bike,
    AlertCircle,
    MapPin,
    ArrowRight,
    Clock,
    ChevronLeft,
    ChevronRight,
    X,
    Phone,
    Copy,
    Check,
    Eye,
    User,
    Download,
    Archive,
    Pause,
    Play,
    CreditCard,
    Calendar,
    TrendingUp,
    AlertTriangle,
    Sparkles,
    SlidersHorizontal,
  } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import ArchiveAction from "$lib/components/admin/ArchiveAction.svelte";
  import BookingKpiStrip from "./_components/BookingKpiStrip.svelte";
  import BookingStatusSelect from "./_components/BookingStatusSelect.svelte";
  import FilterDropdown, { type FilterOption } from "$lib/components/admin/FilterDropdown.svelte";
  import * as Popover from "$lib/components/ui/popover/index.js";
  import {
    type Kind,
    type KindFilter,
    type Booking,
    type BookingsResponse,
    SERVICE_VERTICALS,
    kindBadgeClass,
    STATUS_META,
    TERMINAL,
    verticalLabel as _verticalLabel,
    kindLabel as _kindLabel,
    statusBadgeProps as _statusBadgeProps,
    riderState,
    detailHref,
    taka,
    formatBookingDate,
    formatBookingDateCompact,
    formatWaitDuration,
    timeAgo as _timeAgo,
  } from "./_lib/constants";

  const isBn = $derived(i18n.locale === "bn");
  const REFRESH_MS = 20000;

  // Bind locale-aware wrappers so template call sites stay concise.
  const verticalLabel = (slug?: string) => _verticalLabel(slug, isBn);
  const kindLabel = (k: string, orderType?: string) => _kindLabel(k, isBn, orderType);
  const statusBadgeProps = (b: Pick<Booking, "unified_status" | "status">) => _statusBadgeProps(b, isBn);
  const timeAgo = (iso?: string) => _timeAgo(iso, isBn);

  let PAGE = $state(30);
  let data = $state<BookingsResponse | null>(null);
  let loading = $state(true);
  let error = $state("");
  let type = $state<KindFilter>("all");
  let verticalFilter = $state("");
  let assigned = $state<"" | "no" | "yes">("");
  let updatingServiceStatus = $state(false);
  let statusFilter = $state("");
  let q = $state("");
  let dateFrom = $state("");
  let dateTo = $state("");
  let showArchived = $state(false);
  let autoRefresh = $state(true);
  let lastSyncedAt = $state<Date | null>(null);
  let sort = $state<"newest" | "oldest" | "amount_desc" | "amount_asc">(
    "newest",
  );
  let offset = $state(0);
  let timer: ReturnType<typeof setInterval> | undefined;
  let debounce: ReturnType<typeof setTimeout> | undefined;
  let activeRequestId = 0;

  // ── status filter options adapt to the selected vertical ──────────────
  const statusOptions = $derived.by(() => {
    const opts: { v: string; bn: string; en: string }[] = [
      { v: "placed", bn: '', en: "Placed / Requested" },
      { v: "assigned", bn: '', en: "Rider Assigned" },
    ];
    if (type === "all" || type === "food") {
      opts.push(
        { v: "confirmed", bn: '', en: "Confirmed" },
        { v: "preparing", bn: '', en: "Preparing" },
        { v: "ready", bn: '', en: "Ready for Pickup" },
      );
    }
    if (type !== "ride")
      opts.push({ v: "picked_up", bn: '', en: "Picked Up" });
    opts.push(
      { v: "in_transit", bn: '', en: "In Transit / In Progress" },
      {
        v: "delivered",
        bn: '',
        en: "Delivered / Completed",
      },
      { v: "cancelled", bn: '', en: "Cancelled" },
      { v: "refunded", bn: '', en: "Refunded" },
    );
    return opts;
  });

  const hasActiveFilters = $derived(
      type !== "all" ||
      verticalFilter !== "" ||
      assigned !== "" ||
      statusFilter !== "" ||
      q.trim() !== "" ||
      dateFrom !== "" ||
      dateTo !== "" ||
      showArchived,
  );

  /** how many of the "More filters" popover's own controls are set away from their default */
  const moreFiltersCount = $derived(
    [verticalFilter !== "", assigned !== "", statusFilter !== "", sort !== "newest"].filter(Boolean).length,
  );
  let filtersOpen = $state(false);

  function localDateStr(d: Date): string {
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, "0");
    const day = String(d.getDate()).padStart(2, "0");
    return `${y}-${m}-${day}`;
  }

  function applyDatePreset(preset: "all" | "today" | "7d" | "30d") {
    const now = new Date();
    if (preset === "all") {
      dateFrom = "";
      dateTo = "";
    } else if (preset === "today") {
      const today = localDateStr(now);
      dateFrom = today;
      dateTo = today;
    } else if (preset === "7d") {
      const from = new Date(now);
      from.setDate(now.getDate() - 6);
      dateFrom = localDateStr(from);
      dateTo = localDateStr(now);
    } else {
      const from = new Date(now);
      from.setDate(now.getDate() - 29);
      dateFrom = localDateStr(from);
      dateTo = localDateStr(now);
    }
    reset();
  }

  const activeDatePreset = $derived.by<"all" | "today" | "7d" | "30d" | "custom">(() => {
    if (!dateFrom && !dateTo) return "all";
    const now = new Date();
    const today = localDateStr(now);
    if (dateFrom === today && dateTo === today) return "today";
    const d7 = new Date(now);
    d7.setDate(now.getDate() - 6);
    if (dateFrom === localDateStr(d7) && dateTo === today) return "7d";
    const d30 = new Date(now);
    d30.setDate(now.getDate() - 29);
    if (dateFrom === localDateStr(d30) && dateTo === today) return "30d";
    return "custom";
  });

  function awaitingMinutes(b: Booking): number {
    if (!b.awaiting_rider || !b.created_at) return 0;
    const ts = Date.parse(b.created_at);
    if (!Number.isFinite(ts)) return 0;
    return Math.max(0, Math.floor((Date.now() - ts) / 60000));
  }

  function formatPaymentMethod(pm?: string): string {
    const v = (pm || "").trim().toLowerCase();
    if (!v) return "";
    if (v === "cod" || v === "cash" || v === "cash_on_delivery") return "COD";
    if (v === "bkash") return "bKash";
    if (v === "nagad") return "Nagad";
    if (v === "rocket") return "Rocket";
    if (v === "wallet") return t('wallet');
    if (v === "card" || v === "sslcommerz") return "Online";
    return v.toUpperCase();
  }

  function exportCsv() {
    const rows = data?.items ?? [];
    if (rows.length === 0) {
      toast.info(t('ui_no_bookings_to_export'));
      return;
    }
    const headers = [
      "Type",
      "Reference",
      "Status",
      "Customer",
      "Customer Phone",
      "Pickup",
      "Dropoff",
      "Rider",
      "Rider Phone",
      `Amount (${country.current.currency_code})`,
      "Payment Method",
      "Payment Status",
      "Created At",
    ];
    const esc = (v: unknown) => {
      const s = String(v ?? "").replace(/"/g, '""');
      return `"${s}"`;
    };
    const lines = [
      headers.map(esc).join(","),
      ...rows.map((b) =>
        [
          b.kind,
          b.ref,
          b.unified_status,
          b.customer_name,
          b.customer_phone,
          b.pickup,
          b.dropoff,
          b.driver_name,
          b.driver_phone,
          ((b.amount || 0) / 100).toFixed(2),
          b.payment_method || "",
          b.payment_status || "",
          b.created_at,
        ]
          .map(esc)
          .join(","),
      ),
    ];
    const blob = new Blob(["\uFEFF" + lines.join("\r\n")], {
      type: "text/csv;charset=utf-8;",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `kazi-bookings-${localDateStr(new Date())}.csv`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    toast.success(
      t('ui_exported_bookings_to_csv', { p0: rows.length }),
    );
  }

  // ── URL <-> filter state ──────────────────────────────────────────────
  function syncUrl() {
    const p = new URLSearchParams();
    if (type !== "all") p.set("type", type);
    if (type === "service" && verticalFilter) p.set("vertical", verticalFilter);
    if (assigned) p.set("assigned", assigned);
    if (statusFilter) p.set("status", statusFilter);
    if (q.trim()) p.set("q", q.trim());
    if (dateFrom) p.set("date_from", dateFrom);
    if (dateTo) p.set("date_to", dateTo);
    if (showArchived) p.set("archived", "1");
    if (sort !== "newest") p.set("sort", sort);
    if (offset > 0) p.set("offset", String(offset));
    if (PAGE !== 30) p.set("limit", String(PAGE));
    const qs = p.toString();
    try {
      replaceState(qs ? `/admin/bookings?${qs}` : "/admin/bookings", {});
    } catch {
      // ignore navigation race
    }
  }

  function readFiltersFromUrl() {
    const sp = page.url.searchParams;
    const t = sp.get("type");
    type = t === "food" || t === "ride" || t === "parcel" || t === "service" ? t : "all";
    const v = sp.get("vertical") || "";
    verticalFilter = SERVICE_VERTICALS.some((x) => x.v === v) ? v : "";
    const a = sp.get("assigned");
    assigned = a === "no" || a === "yes" ? a : "";
    statusFilter = sp.get("status") || "";
    q = sp.get("q") || "";
    dateFrom = sp.get("date_from") || "";
    dateTo = sp.get("date_to") || "";
    showArchived = sp.get("archived") === "1" || sp.get("archived") === "true";
    const s = sp.get("sort");
    sort =
      s === "oldest" || s === "amount_desc" || s === "amount_asc"
        ? s
        : "newest";
    const o = parseInt(sp.get("offset") || "0", 10);
    offset = Number.isFinite(o) && o > 0 ? o : 0;
    const l = parseInt(sp.get("limit") || "30", 10);
    PAGE = [20, 30, 50, 100].includes(l) ? l : 30;
  }

  function buildParams(pageOffset: number, pageLimit: number) {
    const p = new URLSearchParams({
      type,
      limit: String(pageLimit),
      offset: String(pageOffset),
      sort,
    });
    if (type === "service" && verticalFilter) p.set("vertical", verticalFilter);
    if (assigned) p.set("assigned", assigned);
    if (statusFilter) p.set("status", statusFilter);
    if (q.trim()) p.set("q", q.trim());
    if (dateFrom) p.set("date_from", dateFrom);
    if (dateTo) p.set("date_to", dateTo);
    if (showArchived) p.set("archived", "1");
    return p;
  }

  // ── data loading (stale responses are ignored) ────────────────────────
  async function load(silent = false) {
    const reqId = ++activeRequestId;
    if (!silent) loading = true;
    try {
      const res = await api.get<BookingsResponse>(
        `/admin/bookings?${buildParams(offset, PAGE).toString()}`,
      );
      if (reqId !== activeRequestId) return;
      if (res.success && res.data) {
        const d = res.data;
        // The current page no longer exists (filters/data shrank) -> jump to the last page.
        if (d.total > 0 && offset >= d.total) {
          offset = Math.floor((d.total - 1) / PAGE) * PAGE;
          syncUrl();
          await load(silent);
          return;
        }
        data = d;
        lastSyncedAt = new Date();
        error = "";
      } else if (!silent || !data) {
        error =
          res.error ||
          res.message ||
          (t('failed_to_load_bookings'));
      }
    } catch (e) {
      if (reqId !== activeRequestId) return;
      if (!silent || !data) {
        error =
          e instanceof Error
            ? e.message
            : t('failed_to_load_bookings');
      }
    } finally {
      if (reqId === activeRequestId) loading = false;
    }
  }

  function reset() {
    offset = 0;
    syncUrl();
    load();
  }

  function setType(k: KindFilter) {
    type = k;
    if (k !== "service") verticalFilter = "";
    // drop a status that does not exist for the newly selected vertical
    if (statusFilter && !statusOptions.some((o) => o.v === statusFilter))
      statusFilter = "";
    reset();
  }

  async function updateServiceBookingStatus(b: Booking, nextStatus: string) {
    if (updatingServiceStatus) return;
    updatingServiceStatus = true;
    try {
      const res = await api.put(`/admin/verticals/bookings/${b.id}/status`, {
        status: nextStatus,
      });
      if (res.success) {
        toast.success(
          t('ui_status_updated_to', { p0: b.ref, p1: nextStatus }),
        );
        await load(true);
      } else {
        toast.error(res.error || (t('failed_to_update_status')));
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to update status");
    } finally {
      updatingServiceStatus = false;
    }
  }

  function goTo(newOffset: number) {
    offset = Math.max(0, newOffset);
    syncUrl();
    load();
  }

  function onSearch() {
    clearTimeout(debounce);
    debounce = setTimeout(reset, 300);
  }

  function clearSearch() {
    q = "";
    reset();
  }

  function clearAllFilters() {
    type = "all";
    verticalFilter = "";
    assigned = "";
    statusFilter = "";
    q = "";
    dateFrom = "";
    dateTo = "";
    showArchived = false;
    sort = "newest";
    reset();
  }

  const dateRangeInvalid = $derived(
    Boolean(dateFrom && dateTo && dateFrom > dateTo),
  );

  function onDateChange() {
    if (dateRangeInvalid) {
      error = t('the_start_date_cannot_be_after_the_end_date');
      return;
    }
    reset();
  }

  let copiedRef = $state("");

  async function copyRef(ref: string, e?: Event) {
    e?.stopPropagation();
    if (!ref) return;
    try {
      await navigator.clipboard.writeText(ref);
      copiedRef = ref;
      toast.success(
        t('ui_copied_to_clipboard', { p0: ref }),
      );
      setTimeout(() => {
        if (copiedRef === ref) copiedRef = "";
      }, 2000);
    } catch {
      toast.error(t('could_not_copy_to_clipboard'));
    }
  }

  // ── lifecycle ─────────────────────────────────────────────────────────
  function tick20s() {
    // don't poll in a background tab, when paused, or while a manual load is in flight
    if (!autoRefresh || document.hidden || loading) return;
    load(true);
  }
  function onVisibility() {
    if (autoRefresh && !document.hidden) load(true);
  }
  function onPopState() {
    readFiltersFromUrl();
    load();
  }

  onMount(() => {
    readFiltersFromUrl();
    load();
    timer = setInterval(tick20s, REFRESH_MS);
    document.addEventListener("visibilitychange", onVisibility);
    window.addEventListener("popstate", onPopState);
  });

  onDestroy(() => {
    if (timer) clearInterval(timer);
    if (debounce) clearTimeout(debounce);
    if (typeof document !== "undefined") {
      document.removeEventListener("visibilitychange", onVisibility);
      document.body.style.overflow = "";
    }
    if (typeof window !== "undefined")
      window.removeEventListener("popstate", onPopState);
  });

  const selectCls =
    "w-full sm:w-auto h-9 px-2 sm:px-2.5 rounded-xl border border-border bg-muted text-xs font-semibold text-foreground outline-none focus:border-primary cursor-pointer";
  const dateCls =
    "h-9 px-2 sm:px-2.5 rounded-xl border border-border bg-muted text-xs font-semibold text-foreground outline-none focus:border-primary w-full sm:w-auto";

  const verticalDropdownOptions = $derived<FilterOption[]>(
    SERVICE_VERTICALS.map((sv) => ({
      value: sv.v,
      label: isBn && sv.bn ? sv.bn : sv.en,
      dotColor: "indigo",
    })),
  );

  const riderDropdownOptions = $derived<FilterOption[]>([
    { value: "no", label: t("awaiting_rider"), dotColor: "amber" },
    { value: "yes", label: t("assigned"), dotColor: "emerald" },
  ]);

  const statusDropdownOptions = $derived<FilterOption[]>(
    statusOptions.map((o) => ({
      value: o.v,
      label: isBn && o.bn ? o.bn : o.en,
      dotColor:
        o.v === "delivered" || o.v === "completed"
          ? "emerald"
          : o.v === "cancelled" || o.v === "canceled"
            ? "rose"
            : "amber",
    })),
  );

  const sortDropdownOptions = $derived<FilterOption[]>([
    { value: "newest", label: t("newest_first"), dotColor: "indigo" },
    { value: "oldest", label: t("oldest_first"), dotColor: "slate" },
    { value: "amount_desc", label: t("amount_high_low"), dotColor: "emerald" },
    { value: "amount_asc", label: t("amount_low_high"), dotColor: "amber" },
  ]);
</script>

<svelte:head>
  <title
    >{t('all_bookings_orders')} · KAZI Admin</title
  >
</svelte:head>

{#snippet kindBadge(k: string, size: "sm" | "md", orderType?: string)}
  <span
    class="inline-flex items-center gap-1.5 rounded-lg font-bold shrink-0 {size ===
    'sm'
      ? 'px-2 py-0.5 text-[10px]'
      : 'px-2.5 py-1 text-[11px]'} {kindBadgeClass[k] ||
      'bg-muted text-foreground'}"
  >
    {#if k === "food"}
      <ShoppingBag class="w-3.5 h-3.5 shrink-0" />
    {:else if k === "ride"}
      <Car class="w-3.5 h-3.5 shrink-0" />
    {:else if k === "service"}
      <Sparkles class="w-3.5 h-3.5 shrink-0" />
    {:else}
      <Package class="w-3.5 h-3.5 shrink-0" />
    {/if}
    <span>{kindLabel(k, orderType)}</span>
  </span>
{/snippet}

{#snippet rowArchive(b: Booking)}
  {@const isFinished =
    ["delivered", "completed", "cancelled", "refunded"].includes(b.unified_status) ||
    (b.kind === "food" && b.unified_status === "placed" && !b.driver_id)}
  <span class="inline-block">
    <ArchiveAction
      entityType={b.kind === "food" ? "order" : b.kind}
      id={b.id}
      label={b.ref}
      allowed={isFinished}
      size="sm"
      iconOnly
      onDone={() => void load(true)}
    />
  </span>
{/snippet}

{#snippet riderCell(b: Booking, compact: boolean)}
  {#if b.driver_id}
    <div class="flex items-center gap-1.5 min-w-0">
      <Bike
        class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0"
      />
      <div class="min-w-0">
        <div
          class="font-bold text-foreground truncate {compact
            ? ''
            : 'max-w-[100px] lg:max-w-[125px]'} text-xs"
        >
          {b.driver_name || "—"}
        </div>
        {#if b.driver_phone}
          <div
            class="text-[10px] text-muted-foreground font-mono truncate"
          >
            {b.driver_phone}
          </div>
        {/if}
      </div>
    </div>
  {:else}
    {@const rs = riderState(b)}
    {#if rs === "awaiting"}
      <span
        class="inline-flex items-center gap-1 px-1.5 sm:px-2 py-0.5 rounded-full bg-rose-500/10 text-rose-700 dark:text-rose-400 border border-rose-500/20 font-bold text-[10px] whitespace-nowrap"
      >
        <span class="w-1.5 h-1.5 rounded-full bg-rose-500 animate-pulse"></span>
        <span>{t('waiting')}</span>
      </span>
      <a
        href="/admin/dispatch?search={encodeURIComponent(b.ref || '')}"
        class="ml-1.5 inline-flex items-center gap-1 rounded-full bg-primary px-2 py-0.5 text-[10px] font-bold text-white hover:bg-primary/90 cursor-pointer whitespace-nowrap"
        aria-label={t('ui_assign_a_rider', { p0: b.ref })}
      >
        <Bike class="w-3 h-3" aria-hidden="true" />
        <span>{t('assign')}</span>
      </a>
    {:else if rs === "not_needed"}
      {#if b.kind === "service" && b.provider_name}
        <div class="min-w-0">
          <div class="text-[11px] font-bold text-foreground truncate max-w-[115px]" title={b.provider_name}>
            {b.provider_name}
          </div>
          <div class="text-[9px] font-semibold text-muted-foreground whitespace-nowrap">
            {t('no_rider_needed')}
          </div>
        </div>
      {:else}
        <span class="text-[10px] font-semibold text-muted-foreground whitespace-nowrap">
          {t('no_rider_needed')}
        </span>
      {/if}
    {:else if rs === "merchant"}
      <span class="text-[10px] font-semibold text-muted-foreground whitespace-nowrap">
        {t('awaiting_merchant')}
      </span>
    {:else}
      <span class="text-muted-foreground text-xs">—</span>
    {/if}
  {/if}
{/snippet}

<div class="space-y-4 sm:space-y-5 max-w-7xl mx-auto">
  <!-- Executive Page Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div class="min-w-0">
      <div class="flex items-center gap-2.5 flex-wrap">
        <div
          class="w-9 h-9 rounded-xl bg-primary/10 text-primary flex items-center justify-center shrink-0"
        >
          <ClipboardList class="w-5 h-5" />
        </div>
        <div>
          <h1
            class="text-lg sm:text-xl font-black text-foreground tracking-tight flex items-center gap-2"
          >
            <span>{t('all_bookings_orders')}</span>
            {#if showArchived}
              <Badge
                variant="outline"
                class="bg-muted text-foreground border-border text-[10px] font-bold"
              >
                {t('ui_archived')}
              </Badge>
            {/if}
          </h1>
          <p class="text-[11px] sm:text-xs text-muted-foreground">
            {t('ui_unified_real_time_operations_monitor_for_f')}
          </p>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2 flex-wrap">
      <!-- Live Polling Toggle -->
      <button
        type="button"
        onclick={() => (autoRefresh = !autoRefresh)}
        title={t('ui_toggle_20s_auto_refresh')}
        class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {autoRefresh
          ? 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
          : 'border-border bg-card text-muted-foreground'}"
      >
        <span
          class="w-2 h-2 rounded-full {autoRefresh
            ? 'bg-emerald-500 animate-pulse'
            : 'bg-muted-foreground'}"
        ></span>
        <span>{autoRefresh ? (t('ui_live_20s')) : t('ui_paused_2')}</span>
        {#if autoRefresh}
          <Pause class="w-3 h-3 opacity-70" />
        {:else}
          <Play class="w-3 h-3 opacity-70" />
        {/if}
      </button>

      <!-- Active / Archived Toggle -->
      <button
        type="button"
        onclick={() => {
          showArchived = !showArchived;
          reset();
        }}
        class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {showArchived
          ? 'border-primary bg-primary/10 text-primary'
          : 'border-border bg-card text-foreground hover:bg-accent'}"
      >
        <Archive class="w-3.5 h-3.5" />
        <span>{showArchived ? (t('ui_active_list')) : t('ui_archived_2')}</span>
      </button>

      <!-- CSV Export -->
      <Button
        type="button"
        variant="outline"
        size="sm"
        onclick={exportCsv}
        disabled={!data || data.items.length === 0}
        class="h-9 px-3 rounded-xl border-border bg-card text-xs font-bold cursor-pointer gap-1.5"
      >
        <Download class="w-3.5 h-3.5 text-muted-foreground" />
        <span>CSV</span>
      </Button>

      <a
        href="/admin/dispatch"
        class="h-9 px-3.5 rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold inline-flex items-center gap-1.5 shadow-sm shadow-primary/25 cursor-pointer whitespace-nowrap"
      >
        <Bike class="w-3.5 h-3.5" />
        <span>{t('dispatch_center')}</span>
      </a>
    </div>
  </div>

  <!-- 4 Interactive KPI Summary Cards -->
  {#if data?.counts}
    <BookingKpiStrip
      counts={data.counts}
      {isBn}
      {activeDatePreset}
      {assigned}
      {type}
      onToggleToday={() => applyDatePreset(activeDatePreset === "today" ? "all" : "today")}
      onToggleUnassigned={() => {
        assigned = assigned === "no" ? "" : "no";
        showArchived = false;
        reset();
      }}
      onSetType={setType}
    />
  {/if}

  <!-- Filters -->
  <Card class="rounded-2xl border-border bg-card shadow-xs">
    <CardContent class="p-3 sm:p-4 space-y-3">
      <!-- Row 1: the two controls used on every visit — type and search -->
      <div class="flex flex-col lg:flex-row items-stretch lg:items-center gap-2.5 sm:gap-3">
        <div
          class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1 lg:pb-0 -mx-1 px-1"
          role="group"
          aria-label={t('booking_type')}
        >
          {#each ["all", "food", "ride", "parcel", "service"] as k (k)}
            {@const isSelected = type === k}
            <button
              type="button"
              onclick={() => setType(k as KindFilter)}
              aria-pressed={isSelected}
              class="px-3 sm:px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all shrink-0 cursor-pointer flex items-center gap-1.5 {isSelected
                ? 'bg-primary text-white shadow-sm shadow-primary/25'
                : 'bg-muted text-foreground hover:bg-accent'}"
            >
              {#if k === "food"}
                <ShoppingBag class="w-3.5 h-3.5" />
              {:else if k === "ride"}
                <Car class="w-3.5 h-3.5" />
              {:else if k === "parcel"}
                <Package class="w-3.5 h-3.5" />
              {:else if k === "service"}
                <Sparkles class="w-3.5 h-3.5" />
              {/if}
              <span
                >{k === "all"
                  ? t('all_bookings')
                  : kindLabel(k)}</span
              >
              {#if data}
                {@const n =
                  k === "all"
                    ? (data.kind_counts.food || 0) +
                      (data.kind_counts.ride || 0) +
                      (data.kind_counts.parcel || 0) +
                      (data.kind_counts.service || 0)
                    : (data.kind_counts[k as Kind] || 0)}
                <span
                  class="text-[10px] font-mono px-1.5 rounded-full {isSelected
                    ? 'bg-white/20 text-white'
                    : 'bg-muted-foreground/15 text-muted-foreground'}"
                >
                  {formatNumber(n)}
                </span>
              {/if}
            </button>
          {/each}
        </div>

        <div class="relative flex-1 lg:max-w-sm">
          <Search class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input
            bind:value={q}
            oninput={onSearch}
            aria-label={t('search_bookings')}
            placeholder={t('search_by_reference_id_customer_name_phone_or_addr')}
            class="w-full h-9 pl-10 pr-9 rounded-xl border border-border bg-muted text-xs text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary transition-all"
          />
          {#if q.trim()}
            <button
              type="button"
              onclick={clearSearch}
              aria-label={t('clear_search')}
              class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer p-0.5"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>
      </div>

      <!-- Row 2: date range (common) + the rest tucked behind a "Filters" popover -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5">
        <div class="flex items-center gap-2 flex-wrap sm:flex-nowrap">
          <div class="inline-flex items-center gap-1 bg-muted p-1 rounded-xl shrink-0">
            {#each [
              { id: "all", bn: '', en: "All" },
              { id: "today", bn: '', en: "Today" },
              { id: "7d", bn: '', en: "7d" },
              { id: "30d", bn: '', en: "30d" },
            ] as p (p.id)}
              <button
                type="button"
                onclick={() => applyDatePreset(p.id as "all" | "today" | "7d" | "30d")}
                class="px-2.5 h-7 rounded-lg text-[11px] font-bold transition-all cursor-pointer {activeDatePreset ===
                p.id
                  ? 'bg-card text-primary shadow-2xs'
                  : 'text-muted-foreground hover:text-foreground'}"
              >
                {isBn ? p.bn : p.en}
              </button>
            {/each}
          </div>
          <!-- Unified Date Range Pill -->
          <div class="hidden sm:flex items-center gap-1.5 rounded-xl border border-border bg-muted/80 px-2.5 h-9">
            <Calendar class="w-3.5 h-3.5 text-muted-foreground shrink-0" />
            <input
              type="date"
              bind:value={dateFrom}
              max={dateTo || undefined}
              onchange={onDateChange}
              aria-label={t('from')}
              title={t('from')}
              class="bg-transparent text-xs font-semibold text-foreground focus:outline-none w-[112px] cursor-pointer"
            />
            <span class="text-muted-foreground/50 text-xs font-bold">→</span>
            <input
              type="date"
              bind:value={dateTo}
              min={dateFrom || undefined}
              onchange={onDateChange}
              aria-label={t('to')}
              title={t('to')}
              class="bg-transparent text-xs font-semibold text-foreground focus:outline-none w-[112px] cursor-pointer"
            />
            {#if dateFrom || dateTo}
              <button
                type="button"
                onclick={() => { dateFrom = ''; dateTo = ''; reset(); }}
                aria-label="Clear dates"
                class="p-0.5 rounded-md text-muted-foreground hover:text-rose-600 cursor-pointer"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            {/if}
          </div>
        </div>

        <div class="flex items-center gap-2">
          <Popover.Root bind:open={filtersOpen}>
            <Popover.Trigger
              type="button"
              class="relative inline-flex h-9 items-center gap-1.5 rounded-xl border border-border bg-card px-3 text-xs font-bold text-foreground cursor-pointer hover:bg-accent transition-colors {moreFiltersCount > 0 ? 'border-primary/40 text-primary' : ''}"
            >
              <SlidersHorizontal class="w-3.5 h-3.5" />
              <span>{'Filters'}</span>
              {#if moreFiltersCount > 0}
                <span class="inline-flex size-4 items-center justify-center rounded-full bg-primary text-[10px] font-bold text-white">{moreFiltersCount}</span>
              {/if}
            </Popover.Trigger>
            <Popover.Content align="end" sideOffset={6} class="w-72 space-y-3 p-3 z-50">
              <!-- date range, repeated here for narrow screens where the inline inputs are hidden -->
              <div class="flex items-center gap-2 sm:hidden">
                <input type="date" bind:value={dateFrom} max={dateTo || undefined} onchange={onDateChange} class="{dateCls} flex-1" aria-label={t('from')} />
                <span class="text-xs text-muted-foreground">—</span>
                <input type="date" bind:value={dateTo} min={dateFrom || undefined} onchange={onDateChange} class="{dateCls} flex-1" aria-label={t('to')} />
              </div>

              {#if type === "service"}
                <div class="space-y-1">
                  <span class="text-[11px] font-bold text-muted-foreground">{t('ui_service_vertical')}</span>
                  <FilterDropdown
                    value={verticalFilter || "ALL"}
                    options={verticalDropdownOptions}
                    allLabel={t('ui_all_verticals')}
                    searchable={false}
                    widthClass="w-full"
                    menuWidthClass="w-64"
                    onchange={(v) => { verticalFilter = v === "ALL" ? "" : v; reset(); }}
                  />
                </div>
              {/if}

              <div class="space-y-1">
                <span class="text-[11px] font-bold text-muted-foreground">{t('rider_filter')}</span>
                <FilterDropdown
                  value={assigned || "ALL"}
                  options={riderDropdownOptions}
                  allLabel={t('rider_any')}
                  searchable={false}
                  icon={Bike}
                  widthClass="w-full"
                  menuWidthClass="w-64"
                  onchange={(v) => { assigned = v === "ALL" ? "" : v; reset(); }}
                />
              </div>

              <div class="space-y-1">
                <span class="text-[11px] font-bold text-muted-foreground">{t('status_filter')}</span>
                <FilterDropdown
                  value={statusFilter || "ALL"}
                  options={statusDropdownOptions}
                  allLabel={t('status_all')}
                  searchable={statusDropdownOptions.length > 6}
                  widthClass="w-full"
                  menuWidthClass="w-64"
                  onchange={(v) => { statusFilter = v === "ALL" ? "" : v; reset(); }}
                />
              </div>

              <div class="space-y-1">
                <span class="text-[11px] font-bold text-muted-foreground">{t('sort_order')}</span>
                <FilterDropdown
                  value={sort || "newest"}
                  options={sortDropdownOptions}
                  allLabel={t('newest_first')}
                  searchable={false}
                  widthClass="w-full"
                  menuWidthClass="w-64"
                  onchange={(v) => { sort = v === "ALL" ? "newest" : v; reset(); }}
                />
              </div>

              {#if moreFiltersCount > 0}
                <Button
                  variant="ghost"
                  size="sm"
                  onclick={() => { verticalFilter = ''; assigned = ''; statusFilter = ''; sort = 'newest'; reset(); }}
                  class="w-full justify-center text-xs font-bold text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                >
                  <X class="w-3.5 h-3.5 mr-1" />
                  <span>{'Clear these filters'}</span>
                </Button>
              {/if}
            </Popover.Content>
          </Popover.Root>

          <Button
            type="button"
            variant="outline"
            size="sm"
            onclick={() => load()}
            disabled={loading}
            class="h-9 px-3 rounded-xl border-border bg-card text-xs font-bold cursor-pointer gap-1.5"
          >
            <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-primary' : 'text-muted-foreground'}" />
            <span>{t('refresh')}</span>
          </Button>

          {#if hasActiveFilters}
            <Button
              variant="ghost"
              size="sm"
              onclick={clearAllFilters}
              class="h-9 px-2.5 rounded-xl text-xs font-bold text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30 cursor-pointer justify-center"
            >
              <X class="w-3.5 h-3.5 mr-1" />
              <span>{t('reset')}</span>
            </Button>
          {/if}
        </div>
      </div>
    </CardContent>
  </Card>

  {#if error}
    <div
      role="alert"
      class="p-4 rounded-2xl border border-rose-200 dark:border-rose-900/40 bg-rose-50 dark:bg-rose-950/20 text-rose-700 dark:text-rose-300 text-xs font-medium flex items-center gap-2"
    >
      <AlertCircle class="w-4 h-4 shrink-0" />
      <span>{error}</span>
    </div>
  {/if}

  <!-- List -->
  <Card
    class="rounded-2xl border-border bg-card overflow-hidden shadow-xs {loading &&
    data
      ? 'opacity-70 transition-opacity'
      : ''}"
    aria-busy={loading}
  >
    <!-- Mobile cards -->
    <div class="md:hidden divide-y divide-border">
      {#if loading && !data}
        {#each [1, 2, 3, 4] as n (n)}
          <div class="p-3.5 space-y-3 animate-pulse">
            <div class="flex items-center justify-between">
              <div
                class="h-5 w-20 bg-muted-foreground/15 rounded-lg"
              ></div>
              <div
                class="h-5 w-16 bg-muted-foreground/15 rounded-full"
              ></div>
            </div>
            <div class="h-4 w-3/4 bg-muted-foreground/15 rounded"></div>
            <div
              class="h-4 w-1/2 bg-muted rounded"
            ></div>
          </div>
        {/each}
      {:else if !data || data.items.length === 0}
        <div class="py-12 px-4 text-center space-y-2">
          <div
            class="w-12 h-12 rounded-full bg-muted text-muted-foreground flex items-center justify-center mx-auto"
          >
            <ClipboardList class="w-6 h-6" />
          </div>
          <p class="text-sm font-bold text-foreground">
            {t('no_bookings_or_orders_found')}
          </p>
          <p class="text-xs text-muted-foreground">
            {t('try_adjusting_your_filters_or_search_keywords')}
          </p>
        </div>
      {:else}
        {#each data.items as b (b.kind + b.id)}
          {@const stBadge = statusBadgeProps(b)}
          <div class="p-3.5 space-y-2.5 text-left">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                {@render kindBadge(b.kind, "sm", b.order_type)}
                <span
                  class="font-mono font-black text-xs text-primary truncate"
                  >{b.ref}</span
                >
                {#if b.kind === "food" && b.ref?.startsWith("GRP-")}
                  <span class="px-1.5 py-0.5 rounded bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 text-[9px] font-bold shrink-0">
                    {t('ui_group')}
                  </span>
                {/if}
              </div>
              <div class="flex flex-col items-end gap-1 shrink-0">
                <BookingStatusSelect booking={b} onChanged={() => void load(true)} />
                {#if awaitingMinutes(b) >= 10}
                  <span
                    class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[9px] font-bold"
                    title={t('ui_long_rider_wait_sla')}
                  >
                    <AlertTriangle class="w-2.5 h-2.5" />
                    <span>{formatWaitDuration(awaitingMinutes(b))}</span>
                  </span>
                {/if}
              </div>
            </div>

            <div
              class="p-2.5 rounded-xl bg-muted text-xs space-y-1.5 border border-border"
            >
              <div class="flex items-start gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full bg-emerald-500 mt-1 shrink-0"
                ></span>
                <span
                  class="text-foreground truncate font-medium text-[11px]"
                  title={b.pickup || "—"}>{b.pickup || "—"}</span
                >
              </div>
              <div class="flex items-start gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full bg-rose-500 mt-1 shrink-0"
                ></span>
                <span
                  class="text-foreground truncate font-bold text-[11px]"
                  title={b.dropoff || "—"}>{b.dropoff || "—"}</span
                >
              </div>
            </div>

            <div class="grid grid-cols-2 gap-2 text-xs">
              <div class="min-w-0">
                <span
                  class="text-[10px] font-semibold text-muted-foreground block uppercase tracking-wider"
                  >{t('admin_col_customer')}</span
                >
                <div
                  class="font-bold text-foreground truncate text-xs"
                >
                  {b.customer_name || (t('admin_col_customer'))}
                </div>
                {#if b.customer_phone}
                  <div class="text-[10px] text-muted-foreground font-mono truncate">
                    {b.customer_phone}
                  </div>
                {/if}
              </div>
              <div class="min-w-0">
                <span
                  class="text-[10px] font-semibold text-muted-foreground block uppercase tracking-wider"
                  >{t('ord_rider_assigned_label')}</span
                >
                {@render riderCell(b, true)}
              </div>
            </div>
            <div
              class="pt-2 border-t border-border flex items-center justify-between gap-2"
            >
              <div>
                <div
                  class="text-base font-black text-foreground font-mono leading-none"
                >
                  {taka(b.amount)}
                </div>
                <div class="mt-1 flex flex-wrap items-center gap-2 text-[10px] text-muted-foreground font-medium">
                  <span class="inline-flex items-center gap-1">
                    <Clock class="w-3 h-3" />
                    <span>{timeAgo(b.created_at)}</span>
                  </span>
                  {#if formatPaymentMethod(b.payment_method)}
                    <span class="inline-flex items-center gap-1">
                      <CreditCard class="w-2.5 h-2.5" />
                      <span>{formatPaymentMethod(b.payment_method)}</span>
                      {#if b.payment_status === "paid"}
                        <span class="text-emerald-600 dark:text-emerald-400 font-bold">• {t('ui_paid')}</span>
                      {/if}
                    </span>
                  {/if}
                </div>
              </div>
              <div class="flex items-center gap-1.5">
                {@render rowArchive(b)}
                <a
                  href={detailHref(b)}
                  class="inline-flex items-center justify-center gap-1 px-3 py-1.5 rounded-xl bg-primary text-white hover:bg-primary/90 text-xs font-bold transition-all cursor-pointer"
                >
                  <span>{t('view')}</span>
                  <ArrowRight class="w-3 h-3" />
                </a>
              </div>
            </div>
          </div>
        {/each}
      {/if}
    </div>

    <!-- Desktop table -->
    <div class="hidden md:block overflow-x-auto relative overscroll-x-contain">
      <table class="w-full min-w-[780px] text-left border-collapse text-xs">
        <thead
          class="bg-muted/70 border-b border-border text-[11px] font-bold text-muted-foreground uppercase tracking-wider"
        >
          <tr>
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 w-20 lg:w-24 shrink-0"
              >{t('admin_col_type')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 w-28 shrink-0"
              >{t('ref')}</th
            >
            <th scope="col" class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
              >{t('admin_col_customer')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 min-w-[140px] max-w-[200px]"
              >{t('pickup_drop')}</th
            >
            <th scope="col" class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
              >{t('ord_rider_assigned_label')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
              >{t('admin_col_status')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 text-right whitespace-nowrap"
              >{t('ref_col_amount')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
              >{t('time')}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-3 text-center sticky right-0 z-20 bg-muted border-l border-border shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)] whitespace-nowrap"
              >{t('admin_col_action')}</th
            >
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          {#if loading && !data}
            {#each [1, 2, 3, 4, 5, 6] as n (n)}
              <tr class="animate-pulse">
                {#each [16, 24, 28, 40, 20, 16, 14, 24, 16] as w, i (i)}
                  <td
                    class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 {i === 8
                      ? 'sticky right-0 bg-card border-l border-border shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)]'
                      : ''}"
                  >
                    <div
                      class="h-4 bg-muted-foreground/15 rounded mx-auto"
                      style="width:{Math.min(w * 4, 80)}px"
                    ></div>
                  </td>
                {/each}
              </tr>
            {/each}
          {:else if !data || data.items.length === 0}
            <tr>
              <td colspan="9" class="py-12 text-center space-y-2">
                <div
                  class="w-12 h-12 rounded-full bg-muted text-muted-foreground flex items-center justify-center mx-auto"
                >
                  <ClipboardList class="w-6 h-6" />
                </div>
                <p class="text-sm font-bold text-foreground">
                  {t('no_bookings_or_orders_found')}
                </p>
                <p class="text-xs text-muted-foreground">
                  {t('try_adjusting_your_filters_or_search_keywords')}
                </p>
              </td>
            </tr>
          {:else}
            {#each data.items as b (b.kind + b.id)}
              {@const stBadge = statusBadgeProps(b)}
              {@const waitMin = awaitingMinutes(b)}
              {@const pmLabel = formatPaymentMethod(b.payment_method)}
              <tr
                class="hover:bg-accent/50 transition-colors group"
              >
                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5"
                  >{@render kindBadge(b.kind, "sm", b.order_type)}</td
                >

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 font-mono">
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      onclick={(e) => copyRef(b.ref, e)}
                      class="font-black text-primary hover:underline flex items-center gap-1 cursor-pointer text-xs"
                      title={t('click_to_copy_reference')}
                    >
                      <span class="truncate max-w-[125px]">{b.ref}</span>
                      {#if copiedRef === b.ref}
                        <Check class="w-3 h-3 text-emerald-600 shrink-0" />
                      {:else}
                        <Copy
                          class="w-3 h-3 opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 transition-opacity shrink-0"
                        />
                      {/if}
                    </button>
                    {#if b.kind === "food" && b.ref?.startsWith("GRP-")}
                      <span class="px-1 py-0.5 rounded bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 text-[9px] font-bold shrink-0">
                        {t('ui_group')}
                      </span>
                    {/if}
                  </div>
                </td>

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5">
                  <div
                    class="font-bold text-foreground truncate max-w-[105px] lg:max-w-[130px] xl:max-w-[155px]"
                    title={b.customer_name || "Customer"}
                  >
                    {b.customer_name || (t('admin_col_customer'))}
                  </div>
                  <div
                    class="text-[10px] text-muted-foreground font-mono truncate"
                  >
                    {b.customer_phone || "—"}
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 min-w-[180px] max-w-[240px] xl:max-w-[300px]"
                >
                  <div class="space-y-1 text-[11px]">
                    <div class="flex items-center gap-1.5 min-w-0" title={b.pickup || "—"}>
                      <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 shrink-0"></span>
                      <span class="truncate text-muted-foreground font-medium">{b.pickup || "—"}</span>
                    </div>
                    <div class="flex items-center gap-1.5 min-w-0" title={b.dropoff || "—"}>
                      <span class="w-1.5 h-1.5 rounded-full bg-rose-500 shrink-0"></span>
                      <span class="truncate font-semibold text-foreground">{b.dropoff || "—"}</span>
                    </div>
                  </div>
                </td>

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
                  >{@render riderCell(b, false)}</td
                >

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
                >
                  <div class="flex flex-col items-start gap-1">
                    <BookingStatusSelect booking={b} onChanged={() => void load(true)} />
                    {#if waitMin >= 10}
                      <span
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[9px] font-bold"
                        title={t('ui_long_rider_wait_sla')}
                      >
                        <AlertTriangle class="w-2.5 h-2.5" />
                        <span>{formatWaitDuration(waitMin)}</span>
                      </span>
                    {/if}
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 text-right whitespace-nowrap"
                >
                  <span
                    class="text-xs sm:text-sm font-black text-foreground font-mono block"
                    >{taka(b.amount)}</span
                  >
                  {#if pmLabel}
                    <span
                      class="inline-flex items-center gap-1 text-[10px] font-semibold text-muted-foreground mt-0.5"
                    >
                      <CreditCard class="w-2.5 h-2.5" />
                      <span>{pmLabel}</span>
                      {#if b.payment_status === "paid"}
                        <span class="text-emerald-600 dark:text-emerald-400 font-bold">• {t('ui_paid')}</span>
                      {/if}
                    </span>
                  {/if}
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 whitespace-nowrap text-muted-foreground"
                  title={formatBookingDate(b.created_at)}
                >
                  <div
                    class="text-[11px] font-semibold text-foreground"
                  >
                    {formatBookingDateCompact(b.created_at)}
                  </div>
                  <div
                    class="text-[10px] text-muted-foreground flex items-center gap-1 mt-0.5"
                  >
                    <Clock class="w-2.5 h-2.5 shrink-0" />
                    <span>{timeAgo(b.created_at)}</span>
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-3 text-center sticky right-0 z-10 bg-card group-hover:bg-accent/50 transition-colors border-l border-border shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)] whitespace-nowrap"
                >
                  <div class="flex items-center justify-center gap-1.5">
                    {@render rowArchive(b)}
                    <a
                      href={detailHref(b)}
                      class="inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-lg bg-primary/10 hover:bg-primary text-primary hover:text-white text-xs font-bold transition-all cursor-pointer"
                      title={t('view_full_details')}
                    >
                      <span class="text-[11px]">{t('view')}</span>
                      <ArrowRight class="w-3 h-3" />
                    </a>
                  </div>
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    {#if data && data.total > 0}
      <div
        class="p-3.5 sm:p-4 border-t border-border flex flex-col sm:flex-row items-center justify-between gap-3 text-xs"
      >
        <div
          class="w-full sm:w-auto text-muted-foreground flex items-center justify-between sm:justify-start gap-2 flex-wrap"
        >
          <span>
            {t('showing')}
            <strong class="text-foreground font-mono"
              >{formatNumber(offset + 1)}</strong
            >–<strong class="text-foreground font-mono"
              >{formatNumber(Math.min(offset + PAGE, data.total))}</strong
            >
            {t('of')}
            <strong class="text-foreground font-mono"
              >{formatNumber(data.total)}</strong
            >
            {t('bookings')}
          </span>
          <span class="hidden sm:inline">•</span>
          <label class="flex items-center gap-1">
            <span>{t('per_page')}</span>
            <NativeSelect.Root bind:value={PAGE} onchange={reset} size="sm" aria-label={t('per_page')}>
              <option value={20}>20</option>
              <option value={30}>30</option>
              <option value={50}>50</option>
              <option value={100}>100</option>
            </NativeSelect.Root>
          </label>
        </div>

        <div class="flex items-center gap-2 w-full sm:w-auto justify-end">
          <Button
            variant="outline"
            size="sm"
            disabled={offset === 0 || loading}
            onclick={() => goTo(offset - PAGE)}
            class="flex-1 sm:flex-none justify-center rounded-xl border-border text-xs font-bold cursor-pointer gap-1"
          >
            <ChevronLeft class="w-3.5 h-3.5" />
            <span>{t('prev')}</span>
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={offset + PAGE >= data.total || loading}
            onclick={() => goTo(offset + PAGE)}
            class="flex-1 sm:flex-none justify-center rounded-xl border-border text-xs font-bold cursor-pointer gap-1"
          >
            <span>{t('next')}</span>
            <ChevronRight class="w-3.5 h-3.5" />
          </Button>
        </div>
      </div>
    {/if}
  </Card>

</div>
