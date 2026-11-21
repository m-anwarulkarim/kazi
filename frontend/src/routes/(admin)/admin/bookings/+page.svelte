<script lang="ts">
  import { onMount, onDestroy, tick } from "svelte";
  import { page } from "$app/state";
  import { replaceState } from "$app/navigation";
  import { api } from "$lib/api";
  import { i18n, formatNumber, formatPrice } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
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
  } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { DispatchActions } from "../dispatch/_lib/actions.svelte";
  import type { DispatchItem } from "../dispatch/_lib/types";
  import RiderControl from "../dispatch/_components/RiderControl.svelte";
  import ArchiveAction from "$lib/components/admin/ArchiveAction.svelte";
  import ConfirmDialog from "../dispatch/_components/ConfirmDialog.svelte";

  type Kind = "food" | "ride" | "parcel";
  type KindFilter = "all" | Kind;

  interface Booking {
    kind: Kind;
    id: string;
    ref: string;
    status: string; // raw per-vertical status
    unified_status: string; // placed | confirmed | preparing | ready | assigned | picked_up | in_transit | delivered | cancelled | refunded
    amount: number; // paisa
    pickup: string;
    dropoff: string;
    order_type: string;
    requires_rider: boolean;
    awaiting_rider: boolean;
    created_at: string;
    customer_name: string;
    customer_phone: string;
    driver_id: string | null;
    driver_name: string;
    driver_phone: string;
    archived?: boolean;
  }

  interface BookingsResponse {
    items: Booking[];
    total: number;
    limit: number;
    offset: number;
    counts: { food: number; ride: number; parcel: number; unassigned: number }; // 30-day headline
    kind_counts: { food: number; ride: number; parcel: number }; // under the active filters
  }

  const isBn = $derived(i18n.locale === "bn");
  const REFRESH_MS = 20000;

  let PAGE = $state(30);
  let data = $state<BookingsResponse | null>(null);
  let loading = $state(true);
  let error = $state("");
  let type = $state<KindFilter>("all");
  let assigned = $state<"" | "no" | "yes">("");
  let statusFilter = $state("");
  let q = $state("");
  let dateFrom = $state("");
  let dateTo = $state("");
  let sort = $state<"newest" | "oldest" | "amount_desc" | "amount_asc">(
    "newest",
  );
  let offset = $state(0);
  let timer: ReturnType<typeof setInterval> | undefined;
  let debounce: ReturnType<typeof setTimeout> | undefined;
  let activeRequestId = 0;

  // ── labels ────────────────────────────────────────────────────────────
  const kindLabel = (k: string) => {
    if (k === "food") return isBn ? "খাবার/মার্ট" : "Food/Mart";
    if (k === "ride") return isBn ? "রাইড" : "Ride";
    return isBn ? "পার্সেল" : "Parcel";
  };

  const kindBadgeClass: Record<string, string> = {
    food: "bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20",
    ride: "bg-blue-500/10 text-blue-700 dark:text-blue-400 border border-blue-500/20",
    parcel:
      "bg-purple-500/10 text-purple-700 dark:text-purple-400 border border-purple-500/20",
  };

  const STATUS_META: Record<string, { bn: string; en: string; cls: string }> = {
    placed: {
      bn: "নতুন",
      en: "Placed",
      cls: "bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20",
    },
    confirmed: {
      bn: "কনফার্মড",
      en: "Confirmed",
      cls: "bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border-indigo-500/20",
    },
    preparing: {
      bn: "প্রস্তুতি",
      en: "Preparing",
      cls: "bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/20",
    },
    ready: {
      bn: "রেডি",
      en: "Ready",
      cls: "bg-violet-500/10 text-violet-700 dark:text-violet-400 border-violet-500/20",
    },
    assigned: {
      bn: "রাইডার নিশ্চিত",
      en: "Rider Assigned",
      cls: "bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border-cyan-500/20",
    },
    picked_up: {
      bn: "পিকআপ হয়েছে",
      en: "Picked Up",
      cls: "bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/20",
    },
    in_transit: {
      bn: "চলমান",
      en: "In Transit",
      cls: "bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20",
    },
    delivered: {
      bn: "সম্পন্ন",
      en: "Delivered",
      cls: "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20",
    },
    cancelled: {
      bn: "বাতিল",
      en: "Cancelled",
      cls: "bg-rose-500/10 text-rose-700 dark:text-rose-400 border-rose-500/20",
    },
    refunded: {
      bn: "রিফান্ডেড",
      en: "Refunded",
      cls: "bg-orange-500/10 text-orange-700 dark:text-orange-400 border-orange-500/20",
    },
  };

  function statusBadgeProps(b: Pick<Booking, "unified_status" | "status">) {
    const meta = STATUS_META[b.unified_status];
    if (meta) return { label: isBn ? meta.bn : meta.en, class: meta.cls };
    return {
      label: b.status || b.unified_status || "—",
      class:
        "bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20",
    };
  }

  const TERMINAL = ["delivered", "cancelled", "refunded"];

  /** What to show in the Rider column when no rider is attached. */
  function riderState(
    b: Booking,
  ): "awaiting" | "not_needed" | "merchant" | "none" {
    if (b.awaiting_rider) return "awaiting";
    if (TERMINAL.includes(b.unified_status)) return "none";
    if (!b.requires_rider) return "not_needed";
    if (b.kind === "food" && b.unified_status === "placed") return "merchant";
    return "none";
  }

  const detailHref = (b: Pick<Booking, "kind" | "id">) =>
    b.kind === "food"
      ? `/admin/orders/${b.id}`
      : `/admin/bookings/${b.kind}/${b.id}`;

  const taka = (paisa: number) => {
    const v = (paisa || 0) / 100;
    return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
  };

  const DHAKA = "Asia/Dhaka";

  function formatBookingDate(iso?: string): string {
    if (!iso) return "—";
    const d = new Date(iso);
    if (isNaN(d.getTime())) return "—";
    return d.toLocaleString(isBn ? "bn-BD" : "en-GB", {
      timeZone: DHAKA,
      day: "2-digit",
      month: "short",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
      hour12: true,
    });
  }

  function timeAgo(iso?: string): string {
    if (!iso) return "";
    const ts = Date.parse(iso);
    if (!Number.isFinite(ts)) return "";
    const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
    if (diffSec < 60) return isBn ? "এইমাত্র" : "Just now";
    const diffMin = Math.floor(diffSec / 60);
    if (diffMin < 60)
      return isBn ? `${formatNumber(diffMin)} মি. আগে` : `${diffMin}m ago`;
    const diffHr = Math.floor(diffMin / 60);
    if (diffHr < 24)
      return isBn ? `${formatNumber(diffHr)} ঘণ্টা আগে` : `${diffHr}h ago`;
    const diffDay = Math.floor(diffHr / 24);
    return isBn ? `${formatNumber(diffDay)} দিন আগে` : `${diffDay}d ago`;
  }

  // ── status filter options adapt to the selected vertical ──────────────
  const statusOptions = $derived.by(() => {
    const opts: { v: string; bn: string; en: string }[] = [
      { v: "placed", bn: "নতুন", en: "Placed / Requested" },
      { v: "assigned", bn: "রাইডার নিশ্চিত", en: "Rider Assigned" },
    ];
    if (type === "all" || type === "food") {
      opts.push(
        { v: "confirmed", bn: "কনফার্মড", en: "Confirmed" },
        { v: "preparing", bn: "প্রস্তুতি", en: "Preparing" },
        { v: "ready", bn: "রেডি (পিকআপের জন্য)", en: "Ready for Pickup" },
      );
    }
    if (type !== "ride")
      opts.push({ v: "picked_up", bn: "পিকআপ হয়েছে", en: "Picked Up" });
    opts.push(
      { v: "in_transit", bn: "চলমান", en: "In Transit / In Progress" },
      {
        v: "delivered",
        bn: "ডেলিভার্ড / সম্পন্ন",
        en: "Delivered / Completed",
      },
      { v: "cancelled", bn: "বাতিল", en: "Cancelled" },
      { v: "refunded", bn: "রিফান্ডেড", en: "Refunded" },
    );
    return opts;
  });

  const hasActiveFilters = $derived(
      type !== "all" ||
      assigned !== "" ||
      statusFilter !== "" ||
      q.trim() !== "" ||
      dateFrom !== "" ||
      dateTo !== "",
  );

  // ── URL <-> filter state ──────────────────────────────────────────────
  function syncUrl() {
    const p = new URLSearchParams();
    if (type !== "all") p.set("type", type);
    if (assigned) p.set("assigned", assigned);
    if (statusFilter) p.set("status", statusFilter);
    if (q.trim()) p.set("q", q.trim());
    if (dateFrom) p.set("date_from", dateFrom);
    if (dateTo) p.set("date_to", dateTo);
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
    type = t === "food" || t === "ride" || t === "parcel" ? t : "all";
    const a = sp.get("assigned");
    assigned = a === "no" || a === "yes" ? a : "";
    statusFilter = sp.get("status") || "";
    q = sp.get("q") || "";
    dateFrom = sp.get("date_from") || "";
    dateTo = sp.get("date_to") || "";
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
    if (assigned) p.set("assigned", assigned);
    if (statusFilter) p.set("status", statusFilter);
    if (q.trim()) p.set("q", q.trim());
    if (dateFrom) p.set("date_from", dateFrom);
    if (dateTo) p.set("date_to", dateTo);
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
        error = "";
      } else if (!silent || !data) {
        error =
          res.error ||
          res.message ||
          (isBn ? "ডাটা লোড করা যায়নি" : "Failed to load bookings");
      }
    } catch (e) {
      if (reqId !== activeRequestId) return;
      if (!silent || !data) {
        error =
          e instanceof Error
            ? e.message
            : isBn
              ? "ডাটা লোড করা যায়নি"
              : "Failed to load bookings";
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
    // drop a status that does not exist for the newly selected vertical
    if (statusFilter && !statusOptions.some((o) => o.v === statusFilter))
      statusFilter = "";
    reset();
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
    assigned = "";
    statusFilter = "";
    q = "";
    dateFrom = "";
    dateTo = "";
    sort = "newest";
    reset();
  }

  const dateRangeInvalid = $derived(
    Boolean(dateFrom && dateTo && dateFrom > dateTo),
  );

  function onDateChange() {
    if (dateRangeInvalid) {
      error = isBn
        ? "শুরুর তারিখ শেষ তারিখের পরে হতে পারবে না"
        : "The start date cannot be after the end date";
      return;
    }
    reset();
  }

  // ── drawer (always shows the freshest copy of the selected booking) ───
  let selectedSnap = $state<Booking | null>(null);
  const selectedBooking = $derived(
    selectedSnap
      ? (data?.items.find(
          (i) => i.kind === selectedSnap!.kind && i.id === selectedSnap!.id,
        ) ?? selectedSnap)
      : null,
  );
  let drawerCloseBtn = $state<HTMLButtonElement | null>(null);
  let drawerPanel = $state<HTMLDivElement | null>(null);
  let lastFocused: HTMLElement | null = null;
  let copiedRef = $state("");

  // ── Assign a rider without leaving this page ────────────────────────────────
  // Reuses the Dispatch Center controls (picker, confirmations for offline riders / unconfirmed
  // orders, auto-assign, change, unassign) so the rules are identical in both places.
  const kindToEntity = {
    food: "order",
    ride: "ride",
    parcel: "parcel",
  } as const;
  const actions = new DispatchActions(() => load(true));
  let pickedDriverId = $state("");

  /** A booking in the shape the dispatch controls expect. */
  function asDispatchItem(b: Booking): DispatchItem {
    return {
      id: b.id,
      status: b.status,
      driver_id: b.driver_id,
      driver_name: b.driver_name,
      driver_phone: b.driver_phone,
      awaiting_rider: b.awaiting_rider,
      requires_rider: b.requires_rider,
      order_number: b.ref,
      tracking_code: b.ref,
    } as DispatchItem;
  }

  async function openDrawer(b: Booking) {
    lastFocused = (document.activeElement as HTMLElement) ?? null;
    pickedDriverId = "";
    selectedSnap = b;
    await tick();
    drawerCloseBtn?.focus();
  }

  function closeDrawer() {
    selectedSnap = null;
    lastFocused?.focus?.();
    lastFocused = null;
  }

  $effect(() => {
    // lock background scroll while the drawer is open
    if (typeof document === "undefined") return;
    document.body.style.overflow = selectedSnap ? "hidden" : "";
    return () => {
      document.body.style.overflow = "";
    };
  });

  function handleWindowKeydown(e: KeyboardEvent) {
    if (!selectedSnap) return;
    if (e.key === "Escape") {
      closeDrawer();
      return;
    }
    if (e.key === "Tab" && drawerPanel) {
      const focusables = drawerPanel.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])',
      );
      if (focusables.length === 0) return;
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (e.shiftKey && document.activeElement === first) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && document.activeElement === last) {
        e.preventDefault();
        first.focus();
      }
    }
  }

  async function copyRef(ref: string, e?: Event) {
    e?.stopPropagation();
    if (!ref) return;
    try {
      await navigator.clipboard.writeText(ref);
      copiedRef = ref;
      toast.success(
        isBn
          ? `রেফারেন্স "${ref}" কপি করা হয়েছে`
          : `Copied "${ref}" to clipboard`,
      );
      setTimeout(() => {
        if (copiedRef === ref) copiedRef = "";
      }, 2000);
    } catch {
      toast.error(isBn ? "কপি করা যায়নি" : "Could not copy to clipboard");
    }
  }

  // ── lifecycle ─────────────────────────────────────────────────────────
  function tick20s() {
    // don't poll in a background tab or while a manual load is in flight
    if (document.hidden || loading) return;
    load(true);
  }
  function onVisibility() {
    if (!document.hidden) load(true);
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
    "w-full sm:w-auto h-9 px-2 sm:px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-800 dark:text-slate-200 outline-none focus:border-[#5B4DFF] cursor-pointer";
  const dateCls =
    "h-9 px-2 sm:px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-800 dark:text-slate-200 outline-none focus:border-[#5B4DFF] w-full sm:w-auto";
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
  <title
    >{isBn ? "সব বুকিং ও অর্ডার" : "All Bookings & Orders"} · KAZI Admin</title
  >
</svelte:head>

{#snippet kindBadge(k: string, size: "sm" | "md")}
  <span
    class="inline-flex items-center gap-1.5 rounded-lg font-bold shrink-0 {size ===
    'sm'
      ? 'px-2 py-0.5 text-[10px]'
      : 'px-2.5 py-1 text-[11px]'} {kindBadgeClass[k] ||
      'bg-slate-100 text-slate-700'}"
  >
    {#if k === "food"}
      <ShoppingBag class="w-3.5 h-3.5 shrink-0" />
    {:else if k === "ride"}
      <Car class="w-3.5 h-3.5 shrink-0" />
    {:else}
      <Package class="w-3.5 h-3.5 shrink-0" />
    {/if}
    <span>{kindLabel(k)}</span>
  </span>
{/snippet}

{#snippet rowArchive(b: Booking)}
  {#if ["delivered", "cancelled", "refunded"].includes(b.unified_status) ||
      (b.kind === "food" && b.unified_status === "placed" && !b.driver_id)}
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <span class="inline-block" onclick={(e) => e.stopPropagation()}>
      <ArchiveAction
        entityType={b.kind === "food" ? "order" : b.kind}
        id={b.id}
        label={b.ref}
        size="sm" iconOnly
        onDone={() => void load(true)}
      />
    </span>
  {/if}
{/snippet}

{#snippet riderCell(b: Booking, compact: boolean)}
  {#if b.driver_id}
    <div class="flex items-center gap-1.5 min-w-0">
      <Bike
        class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0"
      />
      <div class="min-w-0">
        <div
          class="font-bold text-slate-900 dark:text-white truncate {compact
            ? ''
            : 'max-w-[100px] lg:max-w-[125px]'} text-xs"
        >
          {b.driver_name || "—"}
        </div>
        {#if b.driver_phone}
          <div
            class="text-[10px] text-slate-500 dark:text-slate-400 font-mono truncate"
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
        <span>{isBn ? "রাইডার অপেক্ষমাণ" : "Waiting"}</span>
      </span>
      <button
        type="button"
        onclick={(e) => {
          e.stopPropagation();
          void openDrawer(b);
        }}
        class="ml-1.5 inline-flex items-center gap-1 rounded-full bg-[#5B4DFF] px-2 py-0.5 text-[10px] font-bold text-white hover:bg-[#4838F5] cursor-pointer whitespace-nowrap"
        aria-label={isBn
          ? `${b.ref} — রাইডার অ্যাসাইন করুন`
          : `${b.ref} — assign a rider`}
      >
        <Bike class="w-3 h-3" aria-hidden="true" />
        <span>{isBn ? "অ্যাসাইন" : "Assign"}</span>
      </button>
    {:else if rs === "not_needed"}
      <span class="text-[10px] font-semibold text-slate-400 whitespace-nowrap">
        {isBn ? "রাইডার লাগবে না" : "No rider needed"}
      </span>
    {:else if rs === "merchant"}
      <span class="text-[10px] font-semibold text-slate-400 whitespace-nowrap">
        {isBn ? "মার্চেন্টের অপেক্ষায়" : "Awaiting merchant"}
      </span>
    {:else}
      <span class="text-slate-400 text-xs">—</span>
    {/if}
  {/if}
{/snippet}

<div class="space-y-4 sm:space-y-5 max-w-7xl mx-auto">
  <!-- Filters -->
  <Card
    class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs"
  >
    <CardContent class="p-3 sm:p-4 space-y-3">
      <div
        class="flex flex-col lg:flex-row items-stretch lg:items-center justify-between gap-2.5 sm:gap-3"
      >
        <div
          class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1 lg:pb-0 -mx-1 px-1"
          role="group"
          aria-label={isBn ? "বুকিংয়ের ধরন" : "Booking type"}
        >
          {#each ["all", "food", "ride", "parcel"] as k (k)}
            {@const isSelected = type === k}
            <button
              type="button"
              onclick={() => setType(k as KindFilter)}
              aria-pressed={isSelected}
              class="px-3 sm:px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all shrink-0 cursor-pointer flex items-center gap-1.5 {isSelected
                ? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
                : 'bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
            >
              {#if k === "food"}
                <ShoppingBag class="w-3.5 h-3.5" />
              {:else if k === "ride"}
                <Car class="w-3.5 h-3.5" />
              {:else if k === "parcel"}
                <Package class="w-3.5 h-3.5" />
              {/if}
              <span
                >{k === "all"
                  ? isBn
                    ? "সকল বুকিং"
                    : "All Bookings"
                  : kindLabel(k)}</span
              >
              {#if data}
                {@const n =
                  k === "all"
                    ? data.kind_counts.food +
                      data.kind_counts.ride +
                      data.kind_counts.parcel
                    : data.kind_counts[k as Kind]}
                <span
                  class="text-[10px] font-mono px-1.5 rounded-full {isSelected
                    ? 'bg-white/20 text-white'
                    : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-400'}"
                >
                  {formatNumber(n || 0)}
                </span>
              {/if}
            </button>
          {/each}
        </div>

        <div
          class="grid grid-cols-2 sm:flex sm:flex-wrap sm:items-center gap-2"
        >
          <select
            bind:value={assigned}
            onchange={reset}
            aria-label={isBn ? "রাইডার ফিল্টার" : "Rider filter"}
            class={selectCls}
          >
            <option value="">{isBn ? "রাইডার: সকল" : "Rider: Any"}</option>
            <option value="no"
              >{isBn ? "রাইডার ছাড়া (অপেক্ষমাণ)" : "Awaiting rider"}</option
            >
            <option value="yes">{isBn ? "রাইডার নির্ধারিত" : "Assigned"}</option
            >
          </select>

          <select
            bind:value={statusFilter}
            onchange={reset}
            aria-label={isBn ? "স্ট্যাটাস ফিল্টার" : "Status filter"}
            class={selectCls}
          >
            <option value="">{isBn ? "স্ট্যাটাস: সকল" : "Status: All"}</option>
            {#each statusOptions as o (o.v)}
              <option value={o.v}>{isBn ? o.bn : o.en}</option>
            {/each}
          </select>

          <select
            bind:value={sort}
            onchange={reset}
            aria-label={isBn ? "সর্টিং" : "Sort order"}
            class={selectCls}
          >
            <option value="newest">{isBn ? "নতুন আগে" : "Newest first"}</option>
            <option value="oldest">{isBn ? "পুরনো আগে" : "Oldest first"}</option
            >
            <option value="amount_desc"
              >{isBn ? "বেশি টাকা আগে" : "Amount: high → low"}</option
            >
            <option value="amount_asc"
              >{isBn ? "কম টাকা আগে" : "Amount: low → high"}</option
            >
          </select>

          {#if hasActiveFilters}
            <Button
              variant="ghost"
              size="sm"
              onclick={clearAllFilters}
              class="col-span-2 sm:col-span-1 h-9 px-2.5 rounded-xl text-xs font-bold text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30 cursor-pointer justify-center"
            >
              <X class="w-3.5 h-3.5 mr-1" />
              <span>{isBn ? "ফিল্টার মুছুন" : "Reset"}</span>
            </Button>
          {/if}
        </div>
      </div>

      <div class="flex flex-col sm:flex-row gap-2.5">
        <div class="relative flex-1">
          <Search
            class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
          />
          <input
            bind:value={q}
            oninput={onSearch}
            aria-label={isBn ? "বুকিং সার্চ" : "Search bookings"}
            placeholder={isBn
              ? "রেফারেন্স আইডি, কাস্টমার নাম, ফোন বা ঠিকানা দিয়ে সার্চ করুন..."
              : "Search by reference ID, customer name, phone or address..."}
            class="w-full h-10 pl-10 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/50 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:border-[#5B4DFF] focus:ring-1 focus:ring-[#5B4DFF] transition-all"
          />
          {#if q.trim()}
            <button
              type="button"
              onclick={clearSearch}
              aria-label={isBn ? "সার্চ মুছুন" : "Clear search"}
              class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer p-0.5"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>
        <div class="flex items-center gap-2 flex-wrap sm:flex-nowrap">
          <label
            class="flex items-center gap-1.5 text-[11px] font-semibold text-slate-500 flex-1 sm:flex-none"
          >
            <span class="shrink-0">{isBn ? "থেকে" : "From"}</span>
            <input
              type="date"
              bind:value={dateFrom}
              max={dateTo || undefined}
              onchange={onDateChange}
              class={dateCls}
            />
          </label>
          <label
            class="flex items-center gap-1.5 text-[11px] font-semibold text-slate-500 flex-1 sm:flex-none"
          >
            <span class="shrink-0">{isBn ? "পর্যন্ত" : "To"}</span>
            <input
              type="date"
              bind:value={dateTo}
              min={dateFrom || undefined}
              onchange={onDateChange}
              class={dateCls}
            />
          </label>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onclick={() => load()}
            disabled={loading}
            class="h-10 px-3.5 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold cursor-pointer gap-1.5"
          >
            <RefreshCw
              class="w-3.5 h-3.5 {loading
                ? 'animate-spin text-[#5B4DFF]'
                : 'text-slate-500'}"
            />
            <span>{isBn ? "রিফ্রেশ" : "Refresh"}</span>
          </Button>
          <a
            href="/admin/dispatch"
            class="h-10 px-3.5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838f5] text-white text-xs font-bold inline-flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer whitespace-nowrap"
          >
            <Bike class="w-3.5 h-3.5" />
            <span>{isBn ? "ডিসপ্যাচ সেন্টার" : "Dispatch Center"}</span>
          </a>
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
    class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs {loading &&
    data
      ? 'opacity-70 transition-opacity'
      : ''}"
    aria-busy={loading}
  >
    <!-- Mobile cards -->
    <div class="md:hidden divide-y divide-slate-100 dark:divide-slate-800">
      {#if loading && !data}
        {#each [1, 2, 3, 4] as n (n)}
          <div class="p-3.5 space-y-3 animate-pulse">
            <div class="flex items-center justify-between">
              <div
                class="h-5 w-20 bg-slate-200 dark:bg-slate-800 rounded-lg"
              ></div>
              <div
                class="h-5 w-16 bg-slate-200 dark:bg-slate-800 rounded-full"
              ></div>
            </div>
            <div class="h-4 w-3/4 bg-slate-200 dark:bg-slate-800 rounded"></div>
            <div
              class="h-4 w-1/2 bg-slate-100 dark:bg-slate-800/60 rounded"
            ></div>
          </div>
        {/each}
      {:else if !data || data.items.length === 0}
        <div class="py-12 px-4 text-center space-y-2">
          <div
            class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
          >
            <ClipboardList class="w-6 h-6" />
          </div>
          <p class="text-sm font-bold text-slate-700 dark:text-slate-300">
            {isBn
              ? "কোনো বুকিং বা অর্ডার পাওয়া যায়নি"
              : "No bookings or orders found"}
          </p>
          <p class="text-xs text-slate-400">
            {isBn
              ? "অন্য কোনো ফিল্টার বা সার্চ দিয়ে চেষ্টা করুন।"
              : "Try adjusting your filters or search keywords."}
          </p>
        </div>
      {:else}
        {#each data.items as b (b.kind + b.id)}
          {@const stBadge = statusBadgeProps(b)}
          <div class="p-3.5 space-y-2.5 text-left">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                {@render kindBadge(b.kind, "sm")}
                <span
                  class="font-mono font-black text-xs text-[#5B4DFF] truncate"
                  >{b.ref}</span
                >
              </div>
              <Badge
                class="border font-bold text-[10px] px-2 py-0.5 shrink-0 {stBadge.class}"
              >
                {stBadge.label}
              </Badge>
            </div>

            <div
              class="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 text-xs space-y-1.5 border border-slate-100 dark:border-slate-800/80"
            >
              <div class="flex items-start gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full bg-emerald-500 mt-1 shrink-0"
                ></span>
                <span
                  class="text-slate-600 dark:text-slate-300 truncate font-medium text-[11px]"
                  title={b.pickup || "—"}>{b.pickup || "—"}</span
                >
              </div>
              <div class="flex items-start gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full bg-rose-500 mt-1 shrink-0"
                ></span>
                <span
                  class="text-slate-900 dark:text-white truncate font-bold text-[11px]"
                  title={b.dropoff || "—"}>{b.dropoff || "—"}</span
                >
              </div>
            </div>

            <div class="grid grid-cols-2 gap-2 text-xs">
              <div class="min-w-0">
                <span
                  class="text-[10px] font-semibold text-slate-400 block uppercase tracking-wider"
                  >{isBn ? "কাস্টমার" : "Customer"}</span
                >
                <div
                  class="font-bold text-slate-800 dark:text-slate-200 truncate text-xs"
                >
                  {b.customer_name || (isBn ? "সাধারণ গ্রাহক" : "Customer")}
                </div>
                {#if b.customer_phone}
                  <div class="text-[10px] text-slate-500 font-mono truncate">
                    {b.customer_phone}
                  </div>
                {/if}
              </div>
              <div class="min-w-0">
                <span
                  class="text-[10px] font-semibold text-slate-400 block uppercase tracking-wider"
                  >{isBn ? "রাইডার" : "Rider"}</span
                >
                {@render riderCell(b, true)}
              </div>
            </div>
            <div class="flex justify-end">{@render rowArchive(b)}</div>

            <div
              class="pt-2 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
            >
              <div>
                <div
                  class="text-base font-black text-slate-900 dark:text-white font-mono leading-none"
                >
                  {taka(b.amount)}
                </div>
                <div
                  class="text-[10px] text-slate-400 flex items-center gap-1 mt-1 font-medium"
                >
                  <Clock class="w-3 h-3" />
                  <span>{timeAgo(b.created_at)}</span>
                </div>
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  onclick={() => openDrawer(b)}
                  class="inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-[#5B4DFF] hover:text-white text-slate-700 dark:text-slate-200 text-xs font-bold transition-all cursor-pointer"
                >
                  <Eye class="w-3 h-3" />
                  <span>{isBn ? "কুইক ভিউ" : "Quick"}</span>
                </button>
                <a
                  href={detailHref(b)}
                  class="inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] hover:bg-[#5B4DFF] hover:text-white text-xs font-bold transition-all cursor-pointer"
                >
                  <span>{isBn ? "পূর্ণাঙ্গ" : "Full"}</span>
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
          class="bg-slate-50/90 dark:bg-slate-800/80 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider"
        >
          <tr>
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 w-20 lg:w-24 shrink-0"
              >{isBn ? "ধরন" : "Type"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 w-28 shrink-0"
              >{isBn ? "রেফারেন্স" : "Ref"}</th
            >
            <th scope="col" class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
              >{isBn ? "কাস্টমার" : "Customer"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 min-w-[140px] max-w-[200px]"
              >{isBn ? "পিকআপ → ড্রপ" : "Pickup → Drop"}</th
            >
            <th scope="col" class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
              >{isBn ? "রাইডার" : "Rider"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
              >{isBn ? "স্ট্যাটাস" : "Status"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 text-right whitespace-nowrap"
              >{isBn ? "বিল / ভাড়া" : "Amount"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
              >{isBn ? "সময়" : "Time"}</th
            >
            <th
              scope="col"
              class="py-2.5 sm:py-3 px-2 sm:px-3 text-center sticky right-0 z-20 bg-slate-50 dark:bg-slate-800 border-l border-slate-200/80 dark:border-slate-800 shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)] whitespace-nowrap"
              >{isBn ? "অ্যাকশন" : "Action"}</th
            >
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
          {#if loading && !data}
            {#each [1, 2, 3, 4, 5, 6] as n (n)}
              <tr class="animate-pulse">
                {#each [16, 24, 28, 40, 20, 16, 14, 24, 16] as w, i (i)}
                  <td
                    class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 {i === 8
                      ? 'sticky right-0 bg-white dark:bg-slate-900 border-l border-slate-100 dark:border-slate-800 shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)]'
                      : ''}"
                  >
                    <div
                      class="h-4 bg-slate-200 dark:bg-slate-800 rounded mx-auto"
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
                  class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
                >
                  <ClipboardList class="w-6 h-6" />
                </div>
                <p class="text-sm font-bold text-slate-700 dark:text-slate-300">
                  {isBn
                    ? "কোনো বুকিং বা অর্ডার পাওয়া যায়নি"
                    : "No bookings or orders found"}
                </p>
                <p class="text-xs text-slate-400">
                  {isBn
                    ? "অন্য কোনো ফিল্টার বা সার্চ দিয়ে চেষ্টা করুন।"
                    : "Try adjusting your filters or search keywords."}
                </p>
              </td>
            </tr>
          {:else}
            {#each data.items as b (b.kind + b.id)}
              {@const stBadge = statusBadgeProps(b)}
              <!-- Mouse convenience only: every action is also reachable by keyboard via the Ref / Quick / View controls in this row. -->
              <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
              <tr
                onclick={() => openDrawer(b)}
                class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors group cursor-pointer"
              >
                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
                  >{@render kindBadge(b.kind, "sm")}</td
                >

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 font-mono">
                  <button
                    type="button"
                    onclick={(e) => copyRef(b.ref, e)}
                    class="font-black text-[#5B4DFF] hover:underline flex items-center gap-1 cursor-pointer text-xs"
                    title={isBn
                      ? "কপি করতে ক্লিক করুন"
                      : "Click to copy reference"}
                  >
                    <span class="truncate">{b.ref}</span>
                    {#if copiedRef === b.ref}
                      <Check class="w-3 h-3 text-emerald-600 shrink-0" />
                    {:else}
                      <Copy
                        class="w-3 h-3 opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 transition-opacity shrink-0"
                      />
                    {/if}
                  </button>
                </td>

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3">
                  <div
                    class="font-bold text-slate-900 dark:text-white truncate max-w-[110px] lg:max-w-[140px] xl:max-w-[170px]"
                    title={b.customer_name || "Customer"}
                  >
                    {b.customer_name || (isBn ? "সাধারণ গ্রাহক" : "Customer")}
                  </div>
                  <div
                    class="text-[10px] text-slate-500 dark:text-slate-400 font-mono truncate"
                  >
                    {b.customer_phone || "—"}
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 min-w-[140px] max-w-[180px] lg:max-w-[220px] xl:max-w-[260px]"
                >
                  <div
                    class="text-xs text-slate-700 dark:text-slate-300 truncate font-medium flex items-center gap-1"
                    title="{b.pickup || '—'} → {b.dropoff || '—'}"
                  >
                    <span class="truncate">{b.pickup || "—"}</span>
                    <ArrowRight class="w-3 h-3 text-slate-400 shrink-0" />
                    <span
                      class="truncate font-semibold text-slate-900 dark:text-white"
                      >{b.dropoff || "—"}</span
                    >
                  </div>
                </td>

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3"
                  >{@render riderCell(b, false)}</td
                >

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap"
                >
                  <Badge
                    class="border font-bold text-[10px] px-2 py-0.5 {stBadge.class}"
                    >{stBadge.label}</Badge
                  >
                  <div class="mt-1">{@render rowArchive(b)}</div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 text-right whitespace-nowrap"
                >
                  <span
                    class="text-xs sm:text-sm font-black text-slate-900 dark:text-white font-mono"
                    >{taka(b.amount)}</span
                  >
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 whitespace-nowrap text-slate-500 dark:text-slate-400"
                >
                  <div
                    class="text-[11px] font-semibold text-slate-800 dark:text-slate-200"
                  >
                    {formatBookingDate(b.created_at)}
                  </div>
                  <div
                    class="text-[10px] text-slate-400 flex items-center gap-1 mt-0.5"
                  >
                    <Clock class="w-2.5 h-2.5 shrink-0" />
                    <span>{timeAgo(b.created_at)}</span>
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-3 text-center sticky right-0 z-10 bg-white group-hover:bg-slate-50 dark:bg-slate-900 dark:group-hover:bg-slate-800 transition-colors border-l border-slate-100 dark:border-slate-800 shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)] whitespace-nowrap"
                >
                  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
                  <div
                    class="flex items-center justify-center gap-1"
                    onclick={(e) => e.stopPropagation()}
                  >
                    <button
                      type="button"
                      onclick={() => openDrawer(b)}
                      class="inline-flex items-center justify-center gap-1 px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] hover:bg-[#5B4DFF]/10 text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] text-xs font-bold transition-all cursor-pointer"
                      title={isBn
                        ? "কুইক ভিউ ড্রয়ার খুলুন"
                        : "Quick view drawer"}
                    >
                      <Eye class="w-3.5 h-3.5" />
                      <span class="sr-only xl:not-sr-only text-[11px]"
                        >{isBn ? "কুইক" : "Quick"}</span
                      >
                    </button>
                    <a
                      href={detailHref(b)}
                      class="inline-flex items-center justify-center gap-1 px-2 sm:px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 hover:bg-[#5B4DFF] text-[#5B4DFF] hover:text-white text-xs font-bold transition-all cursor-pointer"
                      title={isBn
                        ? "পূর্ণাঙ্গ পেজে বিস্তারিত দেখুন"
                        : "View Full Details"}
                    >
                      <span class="text-[11px]">{isBn ? "দেখুন" : "View"}</span>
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
        class="p-3.5 sm:p-4 border-t border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs"
      >
        <div
          class="w-full sm:w-auto text-slate-500 dark:text-slate-400 flex items-center justify-between sm:justify-start gap-2 flex-wrap"
        >
          <span>
            {isBn ? "দেখাচ্ছে" : "Showing"}
            <strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(offset + 1)}</strong
            >–<strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(Math.min(offset + PAGE, data.total))}</strong
            >
            {isBn ? "মোট" : "of"}
            <strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(data.total)}</strong
            >
            {isBn ? "টি বুকিং" : "bookings"}
          </span>
          <span class="hidden sm:inline">•</span>
          <label class="flex items-center gap-1">
            <span>{isBn ? "প্রতি পেজে:" : "Per page:"}</span>
            <select
              bind:value={PAGE}
              onchange={reset}
              class="h-7 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-bold text-slate-800 dark:text-slate-200 cursor-pointer"
            >
              <option value={20}>20</option>
              <option value={30}>30</option>
              <option value={50}>50</option>
              <option value={100}>100</option>
            </select>
          </label>
        </div>

        <div class="flex items-center gap-2 w-full sm:w-auto justify-end">
          <Button
            variant="outline"
            size="sm"
            disabled={offset === 0 || loading}
            onclick={() => goTo(offset - PAGE)}
            class="flex-1 sm:flex-none justify-center rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold cursor-pointer gap-1"
          >
            <ChevronLeft class="w-3.5 h-3.5" />
            <span>{isBn ? "আগের" : "Prev"}</span>
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={offset + PAGE >= data.total || loading}
            onclick={() => goTo(offset + PAGE)}
            class="flex-1 sm:flex-none justify-center rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold cursor-pointer gap-1"
          >
            <span>{isBn ? "পরের" : "Next"}</span>
            <ChevronRight class="w-3.5 h-3.5" />
          </Button>
        </div>
      </div>
    {/if}
  </Card>

  <!-- Quick-view drawer -->
  {#if selectedBooking}
    {@const st = statusBadgeProps(selectedBooking)}
    <!-- Backdrop: pointer convenience; keyboard users close with Escape or the Close button. -->
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
    <div
      class="fixed inset-0 bg-slate-900/60 backdrop-blur-xs z-50 transition-opacity animate-in fade-in duration-200"
      onclick={closeDrawer}
      aria-hidden="true"
    ></div>

    <div
      bind:this={drawerPanel}
      role="dialog"
      aria-modal="true"
      aria-labelledby="booking-drawer-title"
      class="fixed inset-y-0 right-0 w-full sm:max-w-md bg-white dark:bg-slate-900 shadow-2xl z-50 flex flex-col border-l border-slate-200/80 dark:border-slate-800 animate-in slide-in-from-right duration-200"
    >
      <div
        class="p-4 sm:p-5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3 bg-slate-50/70 dark:bg-slate-800/50"
      >
        <div class="flex items-center gap-2 min-w-0">
          {@render kindBadge(selectedBooking.kind, "md")}
          <Badge class="border font-bold text-xs px-2.5 py-1 {st.class}"
            >{st.label}</Badge
          >
        </div>
        <button
          bind:this={drawerCloseBtn}
          type="button"
          onclick={closeDrawer}
          aria-label={isBn ? "বন্ধ করুন" : "Close details"}
          class="w-8 h-8 rounded-xl bg-white dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700 text-slate-500 hover:text-slate-800 dark:hover:text-white flex items-center justify-center transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="flex-1 overflow-y-auto p-4 sm:p-5 space-y-4">
        <div
          class="p-4 rounded-2xl bg-gradient-to-br from-slate-50 to-slate-100/60 dark:from-slate-800/60 dark:to-slate-800/30 border border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-3"
        >
          <div>
            <div
              class="text-[11px] font-bold text-slate-400 uppercase tracking-wider"
            >
              {isBn ? "রেফারেন্স আইডি" : "REFERENCE ID"}
            </div>
            <div class="flex items-center gap-2 mt-0.5">
              <h2
                id="booking-drawer-title"
                class="font-mono text-base sm:text-lg font-black text-slate-900 dark:text-white"
              >
                {selectedBooking.ref}
              </h2>
              <button
                type="button"
                onclick={(e) => copyRef(selectedBooking!.ref, e)}
                aria-label={isBn ? "রেফারেন্স কপি করুন" : "Copy reference"}
                class="p-1 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 hover:text-slate-800 dark:hover:text-white transition-colors cursor-pointer"
              >
                {#if copiedRef === selectedBooking.ref}
                  <Check class="w-3.5 h-3.5 text-emerald-600" />
                {:else}
                  <Copy class="w-3.5 h-3.5" />
                {/if}
              </button>
            </div>
            <div
              class="text-[11px] text-slate-400 flex items-center gap-1 mt-1"
            >
              <Clock class="w-3 h-3" />
              <span
                >{formatBookingDate(selectedBooking.created_at)} ({timeAgo(
                  selectedBooking.created_at,
                )})</span
              >
            </div>
          </div>
          <div class="text-right">
            <div
              class="text-[11px] font-bold text-slate-400 uppercase tracking-wider"
            >
              {isBn ? "মোট বিল" : "TOTAL AMOUNT"}
            </div>
            <div
              class="font-mono text-xl sm:text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5"
            >
              {taka(selectedBooking.amount)}
            </div>
          </div>
        </div>

        <div
          class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-800/40 space-y-3"
        >
          <div
            class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5"
          >
            <MapPin class="w-3.5 h-3.5 text-[#5B4DFF]" />
            <span>{isBn ? "রুট ও লোকেশন" : "Route & Location"}</span>
          </div>
          <div class="space-y-2.5">
            <div class="flex items-start gap-2.5">
              <div
                class="w-5 h-5 rounded-full bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0 mt-0.5"
              >
                <span class="w-2 h-2 rounded-full bg-emerald-500"></span>
              </div>
              <div class="min-w-0 flex-1">
                <span
                  class="text-[10px] font-bold text-slate-400 block uppercase"
                >
                  {selectedBooking.kind === "food"
                    ? isBn
                      ? "রেস্তোরাঁ / পিকআপ"
                      : "Merchant / Pickup"
                    : isBn
                      ? "পিকআপ স্থান"
                      : "Pickup Address"}
                </span>
                <div
                  class="text-xs font-bold text-slate-900 dark:text-white mt-0.5 break-words"
                >
                  {selectedBooking.pickup || "—"}
                </div>
              </div>
            </div>
            <div
              class="border-l-2 border-dashed border-slate-200 dark:border-slate-700 ml-2.5 h-3"
            ></div>
            <div class="flex items-start gap-2.5">
              <div
                class="w-5 h-5 rounded-full bg-rose-500/10 text-rose-600 flex items-center justify-center shrink-0 mt-0.5"
              >
                <span class="w-2 h-2 rounded-full bg-rose-500"></span>
              </div>
              <div class="min-w-0 flex-1">
                <span
                  class="text-[10px] font-bold text-slate-400 block uppercase"
                  >{isBn
                    ? "ড্রপঅফ / ডেলিভারি ঠিকানা"
                    : "Dropoff / Delivery Address"}</span
                >
                <div
                  class="text-xs font-bold text-slate-900 dark:text-white mt-0.5 break-words"
                >
                  {selectedBooking.dropoff || "—"}
                </div>
              </div>
            </div>
          </div>
        </div>

        <div
          class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-800/40 space-y-2.5"
        >
          <div
            class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5"
          >
            <User class="w-3.5 h-3.5 text-blue-500" />
            <span>{isBn ? "গ্রাহক তথ্য" : "Customer Details"}</span>
          </div>
          <div class="flex items-center justify-between gap-3">
            <div class="min-w-0">
              <div
                class="text-xs font-bold text-slate-900 dark:text-white truncate"
              >
                {selectedBooking.customer_name ||
                  (isBn ? "সাধারণ গ্রাহক" : "Customer")}
              </div>
              {#if selectedBooking.customer_phone}
                <div
                  class="text-[11px] font-mono font-semibold text-slate-500 dark:text-slate-400 mt-0.5"
                >
                  {selectedBooking.customer_phone}
                </div>
              {/if}
            </div>
            {#if selectedBooking.customer_phone}
              <a
                href="tel:{selectedBooking.customer_phone}"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-blue-500/10 hover:bg-blue-500 hover:text-white text-blue-600 dark:text-blue-400 text-xs font-bold transition-all shrink-0 cursor-pointer"
              >
                <Phone class="w-3.5 h-3.5" />
                <span>{isBn ? "কল করুন" : "Call"}</span>
              </a>
            {/if}
          </div>
        </div>

        <div
          class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-800/40 space-y-2.5"
        >
          <div
            class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5"
          >
            <Bike class="w-3.5 h-3.5 text-emerald-500" />
            <span
              >{isBn
                ? "রাইডার / ড্রাইভার তথ্য"
                : "Rider / Driver Details"}</span
            >
          </div>
          {#if selectedBooking.driver_id}
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <div
                  class="text-xs font-bold text-slate-900 dark:text-white truncate"
                >
                  {selectedBooking.driver_name || "—"}
                </div>
                {#if selectedBooking.driver_phone}
                  <div
                    class="text-[11px] font-mono font-semibold text-slate-500 dark:text-slate-400 mt-0.5"
                  >
                    {selectedBooking.driver_phone}
                  </div>
                {/if}
              </div>
              {#if selectedBooking.driver_phone}
                <a
                  href="tel:{selectedBooking.driver_phone}"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-500/10 hover:bg-emerald-500 hover:text-white text-emerald-600 dark:text-emerald-400 text-xs font-bold transition-all shrink-0 cursor-pointer"
                >
                  <Phone class="w-3.5 h-3.5" />
                  <span>{isBn ? "কল করুন" : "Call"}</span>
                </a>
              {/if}
            </div>
          {:else if selectedBooking.awaiting_rider}
            <div
              class="p-3 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200/80 dark:border-rose-900/40 flex items-center gap-2.5 text-xs text-rose-700 dark:text-rose-400"
            >
              <AlertCircle
                class="w-4 h-4 shrink-0 animate-pulse text-rose-600"
              />
              <div>
                <div class="font-bold">
                  {isBn
                    ? "রাইডার অপেক্ষমাণ (কোনো রাইডার অ্যাসাইন হয়নি)"
                    : "Awaiting Rider Acceptance"}
                </div>
                <div
                  class="text-[11px] text-rose-600/80 dark:text-rose-400/80 mt-0.5"
                >
                  {isBn
                    ? 'নিচ থেকে রাইডার বেছে এখানেই অ্যাসাইন করুন, অথবা "অটো" চাপলে সবচেয়ে কাছের রাইডার পাবেন।'
                    : 'Pick a rider below and assign right here, or press "Auto" to get the closest one.'}
                </div>
              </div>
            </div>
          {:else if riderState(selectedBooking) === "not_needed"}
            <div class="text-xs text-slate-500 italic">
              {isBn
                ? "এই অর্ডারে (পিকআপ/ডাইন-ইন) রাইডার লাগবে না।"
                : "This order (pickup / dine-in) does not need a rider."}
            </div>
          {:else if riderState(selectedBooking) === "merchant"}
            <div class="text-xs text-slate-500 italic">
              {isBn
                ? "মার্চেন্ট অর্ডার কনফার্ম করলে রাইডার অ্যাসাইন করা যাবে।"
                : "A rider can be assigned once the merchant confirms the order."}
            </div>
          {:else}
            <div class="text-xs text-slate-400 italic">
              {isBn
                ? "এই বুকিংয়ে কোনো রাইডার অ্যাসাইন ছিল না।"
                : "No rider was assigned to this booking."}
            </div>
          {/if}

          {#if selectedBooking.requires_rider || selectedBooking.driver_id}
            <div class="pt-1">
              <RiderControl
                kind={kindToEntity[selectedBooking.kind]}
                item={asDispatchItem(selectedBooking)}
                drivers={[]}
                {actions}
                bind:selectedDriverId={pickedDriverId}
              />
            </div>
          {/if}
        </div>
      </div>

      <div
        class="p-4 sm:p-5 border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/50 flex flex-col sm:flex-row items-center gap-2"
      >
        <a
          href={detailHref(selectedBooking)}
          class="w-full sm:flex-1 inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838f5] text-white text-xs font-bold transition-all shadow-sm shadow-[#5B4DFF]/25 cursor-pointer text-center"
        >
          <span>
            {selectedBooking.kind === "food"
              ? isBn
                ? "সম্পূর্ণ অর্ডার ম্যানেজমেন্ট খুলুন"
                : "Open Order Management"
              : isBn
                ? "পূর্ণাঙ্গ বিস্তারিত দেখুন"
                : "Open full details"}
          </span>
          <ArrowRight class="w-4 h-4" />
        </a>
        <ArchiveAction
          entityType={selectedBooking.kind === "food"
            ? "order"
            : selectedBooking.kind}
          id={selectedBooking.id}
          label={selectedBooking.ref}
          allowed={["delivered", "cancelled", "refunded"].includes(
            selectedBooking.unified_status,
          ) ||
            (selectedBooking.kind === "food" &&
              selectedBooking.unified_status === "placed" &&
              !selectedBooking.driver_id)}
          disabledHint={isBn
            ? "শুধু সম্পন্ন, বাতিল বা রাইডার-ছাড়া নতুন বুকিং মুছা যায়"
            : "Only finished, cancelled or not-yet-taken new bookings can be deleted"}
          onDone={() => {
            closeDrawer();
            void load(true);
          }}
        />
        {#if selectedBooking.awaiting_rider}
          <a
            href="/admin/dispatch"
            class="w-full sm:w-auto inline-flex items-center justify-center gap-1.5 px-3 py-2.5 rounded-xl border border-rose-300 text-rose-700 dark:text-rose-400 text-xs font-bold cursor-pointer"
          >
            <Bike class="w-3.5 h-3.5" />
            <span>{isBn ? "ডিসপ্যাচ ম্যাপে দেখুন" : "See on dispatch map"}</span
            >
          </a>
        {/if}
        <Button
          variant="outline"
          size="sm"
          onclick={closeDrawer}
          class="w-full sm:w-auto rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold cursor-pointer"
        >
          {isBn ? "বন্ধ করুন" : "Close"}
        </Button>
      </div>
    </div>
  {/if}
</div>

<!-- Risky-assign confirmations (offline rider, order not yet confirmed by the merchant, rider already on the job) -->
<ConfirmDialog
  open={actions.confirm !== null}
  title={actions.confirm?.title ?? ""}
  tone={actions.confirm?.tone ?? "warn"}
  confirmLabel={actions.confirm?.confirmLabel ?? ""}
  onconfirm={() => actions.answerConfirm(true)}
  oncancel={() => actions.answerConfirm(false)}
>
  <p>{actions.confirm?.message}</p>
</ConfirmDialog>
