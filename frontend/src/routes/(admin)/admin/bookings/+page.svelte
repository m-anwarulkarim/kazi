<script lang="ts">
  import { onMount, onDestroy, tick } from "svelte";
  import { page } from "$app/state";
  import { replaceState } from "$app/navigation";
  import { api } from "$lib/api";
  import { i18n, formatNumber, formatPrice, t} from "$lib/i18n/index.svelte.js";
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
    Download,
    Archive,
    Pause,
    Play,
    CreditCard,
    Calendar,
    TrendingUp,
    AlertTriangle,
    Sparkles,
  } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { DispatchActions } from "../dispatch/_lib/actions.svelte";
  import type { DispatchItem } from "../dispatch/_lib/types";
  import RiderControl from "../dispatch/_components/RiderControl.svelte";
  import ArchiveAction from "$lib/components/admin/ArchiveAction.svelte";
  import ConfirmDialog from "../dispatch/_components/ConfirmDialog.svelte";

  type Kind = "food" | "ride" | "parcel" | "service";
  type KindFilter = "all" | Kind;

  interface Booking {
    kind: Kind;
    id: string;
    ref: string;
    status: string; // raw per-vertical status
    unified_status: string; // placed | confirmed | preparing | ready | assigned | picked_up | in_transit | delivered | cancelled | refunded
    amount: number; // paisa
    payment_method?: string;
    payment_status?: string;
    pickup: string;
    dropoff: string;
    order_type: string;
    provider_name?: string;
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
    counts: {
      food: number;
      ride: number;
      parcel: number;
      service?: number;
      unassigned: number;
      today_total?: number;
      today_revenue?: number;
    }; // 30-day + today headline
    kind_counts: { food: number; ride: number; parcel: number; service?: number }; // under the active filters
  }

  const isBn = $derived(i18n.locale === "bn");
  const REFRESH_MS = 20000;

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

  // ── labels ────────────────────────────────────────────────────────────
  const SERVICE_VERTICALS: { v: string; bn: string; en: string }[] = [
    { v: "home", bn: "হোম সার্ভিস", en: "Home" },
    { v: "beauty", bn: "বিউটি", en: "Beauty" },
    { v: "laundry", bn: "লন্ড্রি", en: "Laundry" },
    { v: "telehealth", bn: "টেলিহেলথ", en: "Telehealth" },
    { v: "travel", bn: "ট্রাভেল", en: "Travel" },
    { v: "transport", bn: "ট্রান্সপোর্ট", en: "Transport" },
    { v: "events", bn: "ইভেন্ট", en: "Events" },
    { v: "charity", bn: "চ্যারিটি", en: "Charity" },
  ];

  const verticalLabel = (slug?: string) => {
    const found = SERVICE_VERTICALS.find((x) => x.v === (slug || "").toLowerCase());
    if (!found) return isBn ? "সার্ভিস" : "Service";
    return isBn ? found.bn : found.en;
  };

  const kindLabel = (k: string, orderType?: string) => {
    if (k === "food") return t('foodmart');
    if (k === "ride") return t('ride');
    if (k === "parcel") return t('parcel');
    if (k === "service") return orderType ? verticalLabel(orderType) : (isBn ? "সার্ভিস" : "Services");
    return t('parcel');
  };

  const kindBadgeClass: Record<string, string> = {
    food: "bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20",
    ride: "bg-blue-500/10 text-blue-700 dark:text-blue-400 border border-blue-500/20",
    parcel:
      "bg-purple-500/10 text-purple-700 dark:text-purple-400 border border-purple-500/20",
    service:
      "bg-teal-500/10 text-teal-700 dark:text-teal-400 border border-teal-500/20",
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

  const detailHref = (b: Pick<Booking, "kind" | "id" | "ref">) =>
    b.kind === "food"
      ? `/admin/orders/${b.id}`
      : b.kind === "service"
        ? `/admin/verticals?tab=bookings&q=${encodeURIComponent(b.ref || "")}`
        : `/admin/bookings/${b.kind}/${b.id}`;

  const taka = (paisa: number) => {
    const v = (paisa || 0) / 100;
    return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
  };

  function formatBookingDate(iso?: string): string {
    if (!iso) return "—";
    const d = new Date(iso);
    if (isNaN(d.getTime())) return "—";
    return d.toLocaleString(i18n.intlLocale, {
      timeZone: i18n.timezone,
      day: "2-digit",
      month: "short",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
      hour12: true,
    });
  }

  function formatBookingDateCompact(iso?: string): string {
    if (!iso) return "—";
    const d = new Date(iso);
    if (isNaN(d.getTime())) return "—";
    return d.toLocaleString(i18n.intlLocale, {
      timeZone: i18n.timezone,
      day: "2-digit",
      month: "short",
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
    if (diffSec < 60) return t('admin_courier_just_now');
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
      verticalFilter !== "" ||
      assigned !== "" ||
      statusFilter !== "" ||
      q.trim() !== "" ||
      dateFrom !== "" ||
      dateTo !== "" ||
      showArchived,
  );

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
    if (v === "wallet") return isBn ? "ওয়ালেট" : "Wallet";
    if (v === "card" || v === "sslcommerz") return "Online";
    return v.toUpperCase();
  }

  function exportCsv() {
    const rows = data?.items ?? [];
    if (rows.length === 0) {
      toast.info(isBn ? "এক্সপোর্ট করার মতো কোনো বুকিং নেই" : "No bookings to export");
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
      "Amount (BDT)",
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
      isBn
        ? `${formatNumber(rows.length)}টি বুকিং CSV হিসেবে ডাউনলোড হয়েছে`
        : `Exported ${rows.length} bookings to CSV`,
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
          isBn
            ? `${b.ref} — স্ট্যাটাস "${nextStatus}" এ আপডেট হয়েছে`
            : `${b.ref} — status updated to ${nextStatus}`,
        );
        await load(true);
      } else {
        toast.error(res.error || (isBn ? "স্ট্যাটাস আপডেট করা যায়নি" : "Failed to update status"));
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
    service: "service",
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
    "w-full sm:w-auto h-9 px-2 sm:px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-800 dark:text-slate-200 outline-none focus:border-[#5B4DFF] cursor-pointer";
  const dateCls =
    "h-9 px-2 sm:px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-800 dark:text-slate-200 outline-none focus:border-[#5B4DFF] w-full sm:w-auto";
</script>

<svelte:window onkeydown={handleWindowKeydown} />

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
      'bg-slate-100 text-slate-700'}"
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
        <span>{t('waiting')}</span>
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
        <span>{t('assign')}</span>
      </button>
    {:else if rs === "not_needed"}
      {#if b.kind === "service" && b.provider_name}
        <div class="min-w-0">
          <div class="text-[11px] font-bold text-slate-700 dark:text-slate-200 truncate max-w-[115px]" title={b.provider_name}>
            {b.provider_name}
          </div>
          <div class="text-[9px] font-semibold text-slate-400 whitespace-nowrap">
            {t('no_rider_needed')}
          </div>
        </div>
      {:else}
        <span class="text-[10px] font-semibold text-slate-400 whitespace-nowrap">
          {t('no_rider_needed')}
        </span>
      {/if}
    {:else if rs === "merchant"}
      <span class="text-[10px] font-semibold text-slate-400 whitespace-nowrap">
        {t('awaiting_merchant')}
      </span>
    {:else}
      <span class="text-slate-400 text-xs">—</span>
    {/if}
  {/if}
{/snippet}

<div class="space-y-4 sm:space-y-5 max-w-7xl mx-auto">
  <!-- Executive Page Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div class="min-w-0">
      <div class="flex items-center gap-2.5 flex-wrap">
        <div
          class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center shrink-0"
        >
          <ClipboardList class="w-5 h-5" />
        </div>
        <div>
          <h1
            class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
          >
            <span>{t('all_bookings_orders')}</span>
            {#if showArchived}
              <Badge
                variant="outline"
                class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 text-[10px] font-bold"
              >
                {isBn ? "আর্কাইভড" : "Archived"}
              </Badge>
            {/if}
          </h1>
          <p class="text-[11px] sm:text-xs text-slate-500 dark:text-slate-400">
            {isBn
              ? "ফুড, মার্ট, রাইড, পার্সেল ও ৮টি সার্ভিস ভার্টিক্যাল — একক রিয়েল-টাইম অপারেশন মনিটর"
              : "Unified real-time operations monitor for Food, Mart, Rides, Parcels & Services"}
          </p>
        </div>
      </div>
    </div>

    <div class="flex items-center gap-2 flex-wrap">
      <!-- Live Polling Toggle -->
      <button
        type="button"
        onclick={() => (autoRefresh = !autoRefresh)}
        title={isBn
          ? "প্রতি ২০ সেকেন্ডে অটো-রিফ্রেশ চালু/বন্ধ করুন"
          : "Toggle 20s auto-refresh"}
        class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {autoRefresh
          ? 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
          : 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-500 dark:text-slate-400'}"
      >
        <span
          class="w-2 h-2 rounded-full {autoRefresh
            ? 'bg-emerald-500 animate-pulse'
            : 'bg-slate-400'}"
        ></span>
        <span>{autoRefresh ? (isBn ? "লাইভ • ২০সে." : "Live • 20s") : isBn ? "পজ করা" : "Paused"}</span>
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
          ? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300'
          : 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
      >
        <Archive class="w-3.5 h-3.5" />
        <span>{showArchived ? (isBn ? "সক্রিয় তালিকা" : "Active List") : isBn ? "আর্কাইভ" : "Archived"}</span>
      </button>

      <!-- CSV Export -->
      <Button
        type="button"
        variant="outline"
        size="sm"
        onclick={exportCsv}
        disabled={!data || data.items.length === 0}
        class="h-9 px-3 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold cursor-pointer gap-1.5"
      >
        <Download class="w-3.5 h-3.5 text-slate-500" />
        <span>CSV</span>
      </Button>

      <a
        href="/admin/dispatch"
        class="h-9 px-3.5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838f5] text-white text-xs font-bold inline-flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer whitespace-nowrap"
      >
        <Bike class="w-3.5 h-3.5" />
        <span>{t('dispatch_center')}</span>
      </a>
    </div>
  </div>

  <!-- 4 Interactive KPI Summary Cards -->
  {#if data?.counts}
    {@const c = data.counts}
    {@const total30d = (c.food || 0) + (c.ride || 0) + (c.parcel || 0) + (c.service || 0)}
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
      <!-- Today's Volume & Revenue -->
      <button
        type="button"
        onclick={() => applyDatePreset(activeDatePreset === "today" ? "all" : "today")}
        class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-[#5B4DFF]/50 transition-all cursor-pointer {activeDatePreset ===
        'today'
          ? 'border-[#5B4DFF] ring-1 ring-[#5B4DFF]/30'
          : 'border-slate-200/80 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {isBn ? "আজকের বুকিং ও আয়" : "Today's Bookings"}
          </span>
          <div class="w-8 h-8 rounded-xl bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center shrink-0">
            <TrendingUp class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2 flex items-baseline gap-2 flex-wrap">
          <span class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
            {formatNumber(c.today_total ?? 0)}
          </span>
          <span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 font-mono">
            {taka(c.today_revenue ?? 0)}
          </span>
        </div>
        <div class="text-[10px] text-slate-400 mt-1">
          {isBn ? `গত ৩০ দিনে মোট ${formatNumber(total30d)}টি` : `${formatNumber(total30d)} in last 30 days`}
        </div>
      </button>

      <!-- Awaiting Rider (Actionable Queue) -->
      <button
        type="button"
        onclick={() => {
          assigned = assigned === "no" ? "" : "no";
          showArchived = false;
          reset();
        }}
        class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs transition-all cursor-pointer {assigned ===
        'no'
          ? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/30 dark:bg-rose-950/20'
          : (c.unassigned || 0) > 0
            ? 'border-rose-200/90 dark:border-rose-900/50 hover:border-rose-400'
            : 'border-slate-200/80 dark:border-slate-800 hover:border-slate-300'}"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {isBn ? "রাইডার অপেক্ষমাণ" : "Awaiting Rider"}
          </span>
          <div
            class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0 {(c.unassigned || 0) >
            0
              ? 'bg-rose-500/15 text-rose-600 dark:text-rose-400'
              : 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'}"
          >
            <Bike class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2 flex items-center gap-2">
          <span
            class="text-xl sm:text-2xl font-black font-mono {(c.unassigned || 0) > 0
              ? 'text-rose-600 dark:text-rose-400'
              : 'text-emerald-600 dark:text-emerald-400'}"
          >
            {formatNumber(c.unassigned || 0)}
          </span>
          {#if (c.unassigned || 0) > 0}
            <span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>
          {/if}
        </div>
        <div class="text-[10px] text-slate-400 mt-1">
          {(c.unassigned || 0) > 0
            ? isBn
              ? "ক্লিক করে দ্রুত রাইডার অ্যাসাইন করুন"
              : "Click to filter & assign riders"
            : isBn
              ? "সব অ্যাক্টিভ বুকিংয়ে রাইডার যুক্ত"
              : "All active bookings covered"}
        </div>
      </button>

      <!-- Food & Mart (30d) -->
      <button
        type="button"
        onclick={() => setType(type === "food" ? "all" : "food")}
        class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-amber-400/70 transition-all cursor-pointer {type ===
        'food'
          ? 'border-amber-500 ring-1 ring-amber-500/30'
          : 'border-slate-200/80 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {isBn ? "ফুড ও মার্ট (৩০ দিন)" : "Food & Mart (30d)"}
          </span>
          <div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
            <ShoppingBag class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2 text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
          {formatNumber(c.food || 0)}
        </div>
        <div class="text-[10px] text-slate-400 mt-1">
          {isBn ? "রেস্টুরেন্ট, সুপারশপ ও ফার্মেসি" : "Restaurants, Mart & Pharmacy"}
        </div>
      </button>

      <!-- Rides, Parcels & Services (30d) -->
      <button
        type="button"
        onclick={() => setType(type === "ride" ? "parcel" : type === "parcel" ? "service" : type === "service" ? "all" : "ride")}
        class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-blue-400/70 transition-all cursor-pointer {type ===
          'ride' || type === 'parcel' || type === 'service'
          ? 'border-blue-500 ring-1 ring-blue-500/30'
          : 'border-slate-200/80 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {isBn ? "রাইড, পার্সেল ও সার্ভিস (৩০ দিন)" : "Rides, Parcels & Services (30d)"}
          </span>
          <div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-600 dark:text-blue-400 flex items-center justify-center shrink-0">
            <Car class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-2 text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
          {formatNumber((c.ride || 0) + (c.parcel || 0) + (c.service || 0))}
        </div>
        <div class="text-[10px] text-slate-400 mt-1 flex items-center gap-1.5 flex-wrap font-semibold">
          <span class="text-blue-600 dark:text-blue-400">{isBn ? "রাইড" : "Ride"}: {formatNumber(c.ride || 0)}</span>
          <span>•</span>
          <span class="text-purple-600 dark:text-purple-400">{isBn ? "পার্সেল" : "Parcel"}: {formatNumber(c.parcel || 0)}</span>
          <span>•</span>
          <span class="text-teal-600 dark:text-teal-400">{isBn ? "সার্ভিস" : "Services"}: {formatNumber(c.service || 0)}</span>
        </div>
      </button>
    </div>
  {/if}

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
          aria-label={t('booking_type')}
        >
          {#each ["all", "food", "ride", "parcel", "service"] as k (k)}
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
                    : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-400'}"
                >
                  {formatNumber(n)}
                </span>
              {/if}
            </button>
          {/each}
        </div>

        <div
          class="grid grid-cols-2 sm:flex sm:flex-wrap sm:items-center gap-2"
        >
          {#if type === "service"}
            <select
              bind:value={verticalFilter}
              onchange={reset}
              aria-label={isBn ? "সার্ভিস ভার্টিক্যাল" : "Service vertical"}
              class={selectCls}
            >
              <option value="">{isBn ? "সব সার্ভিস (৮টি)" : "All Verticals"}</option>
              {#each SERVICE_VERTICALS as sv (sv.v)}
                <option value={sv.v}>{isBn ? sv.bn : sv.en}</option>
              {/each}
            </select>
          {/if}
          <select
            bind:value={assigned}
            onchange={reset}
            aria-label={t('rider_filter')}
            class={selectCls}
          >
            <option value="">{t('rider_any')}</option>
            <option value="no"
              >{t('awaiting_rider')}</option
            >
            <option value="yes">{t('assigned')}</option
            >
          </select>

          <select
            bind:value={statusFilter}
            onchange={reset}
            aria-label={t('status_filter')}
            class={selectCls}
          >
            <option value="">{t('status_all')}</option>
            {#each statusOptions as o (o.v)}
              <option value={o.v}>{isBn ? o.bn : o.en}</option>
            {/each}
          </select>

          <select
            bind:value={sort}
            onchange={reset}
            aria-label={t('sort_order')}
            class={selectCls}
          >
            <option value="newest">{t('newest_first')}</option>
            <option value="oldest">{t('oldest_first')}</option
            >
            <option value="amount_desc"
              >{t('amount_high_low')}</option
            >
            <option value="amount_asc"
              >{t('amount_low_high')}</option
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
              <span>{t('reset')}</span>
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
            aria-label={t('search_bookings')}
            placeholder={t('search_by_reference_id_customer_name_phone_or_addr')}
            class="w-full h-10 pl-10 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/50 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:border-[#5B4DFF] focus:ring-1 focus:ring-[#5B4DFF] transition-all"
          />
          {#if q.trim()}
            <button
              type="button"
              onclick={clearSearch}
              aria-label={t('clear_search')}
              class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer p-0.5"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>
        <div class="flex items-center gap-2 flex-wrap sm:flex-nowrap">
          <div class="inline-flex items-center gap-1 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl shrink-0">
            {#each [
              { id: "all", bn: "সব", en: "All" },
              { id: "today", bn: "আজ", en: "Today" },
              { id: "7d", bn: "৭ দিন", en: "7d" },
              { id: "30d", bn: "৩০ দিন", en: "30d" },
            ] as p (p.id)}
              <button
                type="button"
                onclick={() => applyDatePreset(p.id as "all" | "today" | "7d" | "30d")}
                class="px-2.5 h-7 rounded-lg text-[11px] font-bold transition-all cursor-pointer {activeDatePreset ===
                p.id
                  ? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-2xs'
                  : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
              >
                {isBn ? p.bn : p.en}
              </button>
            {/each}
          </div>
          <label
            class="flex items-center gap-1.5 text-[11px] font-semibold text-slate-500 flex-1 sm:flex-none"
          >
            <Calendar class="w-3.5 h-3.5 text-slate-400 shrink-0 hidden sm:inline" />
            <span class="shrink-0">{t('from')}</span>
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
            <span class="shrink-0">{t('to')}</span>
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
            class="h-9 px-3 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold cursor-pointer gap-1.5"
          >
            <RefreshCw
              class="w-3.5 h-3.5 {loading
                ? 'animate-spin text-[#5B4DFF]'
                : 'text-slate-500'}"
            />
            <span>{t('refresh')}</span>
          </Button>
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
            {t('no_bookings_or_orders_found')}
          </p>
          <p class="text-xs text-slate-400">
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
                  class="font-mono font-black text-xs text-[#5B4DFF] truncate"
                  >{b.ref}</span
                >
                {#if b.kind === "food" && b.ref?.startsWith("GRP-")}
                  <span class="px-1.5 py-0.5 rounded bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 text-[9px] font-bold shrink-0">
                    {isBn ? "গ্রুপ" : "Group"}
                  </span>
                {/if}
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
                  >{t('admin_col_customer')}</span
                >
                <div
                  class="font-bold text-slate-800 dark:text-slate-200 truncate text-xs"
                >
                  {b.customer_name || (t('admin_col_customer'))}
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
                  >{t('ord_rider_assigned_label')}</span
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
                  <span>{t('quick')}</span>
                </button>
                <a
                  href={detailHref(b)}
                  class="inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] hover:bg-[#5B4DFF] hover:text-white text-xs font-bold transition-all cursor-pointer"
                >
                  <span>{t('full')}</span>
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
              class="py-2.5 sm:py-3 px-2 sm:px-3 text-center sticky right-0 z-20 bg-slate-50 dark:bg-slate-800 border-l border-slate-200/80 dark:border-slate-800 shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] dark:shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.3)] whitespace-nowrap"
              >{t('admin_col_action')}</th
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
                  {t('no_bookings_or_orders_found')}
                </p>
                <p class="text-xs text-slate-400">
                  {t('try_adjusting_your_filters_or_search_keywords')}
                </p>
              </td>
            </tr>
          {:else}
            {#each data.items as b (b.kind + b.id)}
              {@const stBadge = statusBadgeProps(b)}
              {@const waitMin = awaitingMinutes(b)}
              {@const pmLabel = formatPaymentMethod(b.payment_method)}
              <!-- Mouse convenience only: every action is also reachable by keyboard via the Ref / Quick / View controls in this row. -->
              <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
              <tr
                onclick={() => openDrawer(b)}
                class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors group cursor-pointer"
              >
                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5"
                  >{@render kindBadge(b.kind, "sm", b.order_type)}</td
                >

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5 font-mono">
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      onclick={(e) => copyRef(b.ref, e)}
                      class="font-black text-[#5B4DFF] hover:underline flex items-center gap-1 cursor-pointer text-xs"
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
                        {isBn ? "গ্রুপ" : "Group"}
                      </span>
                    {/if}
                  </div>
                </td>

                <td class="py-2.5 sm:py-3 px-2 sm:px-2.5">
                  <div
                    class="font-bold text-slate-900 dark:text-white truncate max-w-[105px] lg:max-w-[130px] xl:max-w-[155px]"
                    title={b.customer_name || "Customer"}
                  >
                    {b.customer_name || (t('admin_col_customer'))}
                  </div>
                  <div
                    class="text-[10px] text-slate-500 dark:text-slate-400 font-mono truncate"
                  >
                    {b.customer_phone || "—"}
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 min-w-[130px] max-w-[165px] lg:max-w-[200px] xl:max-w-[235px]"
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
                  <div class="flex flex-col items-start gap-1">
                    <Badge
                      class="border font-bold text-[10px] px-2 py-0.5 {stBadge.class}"
                      >{stBadge.label}</Badge
                    >
                    {#if waitMin >= 10}
                      <span
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[9px] font-bold"
                        title={isBn ? "দীর্ঘক্ষণ রাইডার অপেক্ষমাণ (SLA)" : "Long rider wait (SLA)"}
                      >
                        <AlertTriangle class="w-2.5 h-2.5" />
                        <span>{formatNumber(waitMin)}{isBn ? " মি. অপেক্ষা" : "m wait"}</span>
                      </span>
                    {/if}
                    <div>{@render rowArchive(b)}</div>
                  </div>
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 sm:px-2.5 lg:px-3 text-right whitespace-nowrap"
                >
                  <span
                    class="text-xs sm:text-sm font-black text-slate-900 dark:text-white font-mono block"
                    >{taka(b.amount)}</span
                  >
                  {#if pmLabel}
                    <span
                      class="inline-flex items-center gap-1 text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5"
                    >
                      <CreditCard class="w-2.5 h-2.5" />
                      <span>{pmLabel}</span>
                      {#if b.payment_status === "paid"}
                        <span class="text-emerald-600 dark:text-emerald-400 font-bold">• {isBn ? "পেইড" : "Paid"}</span>
                      {/if}
                    </span>
                  {/if}
                </td>

                <td
                  class="py-2.5 sm:py-3 px-2 whitespace-nowrap text-slate-500 dark:text-slate-400"
                  title={formatBookingDate(b.created_at)}
                >
                  <div
                    class="text-[11px] font-semibold text-slate-800 dark:text-slate-200"
                  >
                    {formatBookingDateCompact(b.created_at)}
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
                      title={t('quick_view_drawer')}
                    >
                      <Eye class="w-3.5 h-3.5" />
                      <span class="sr-only xl:not-sr-only text-[11px]"
                        >{t('quick')}</span
                      >
                    </button>
                    <a
                      href={detailHref(b)}
                      class="inline-flex items-center justify-center gap-1 px-2 sm:px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 hover:bg-[#5B4DFF] text-[#5B4DFF] hover:text-white text-xs font-bold transition-all cursor-pointer"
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
        class="p-3.5 sm:p-4 border-t border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs"
      >
        <div
          class="w-full sm:w-auto text-slate-500 dark:text-slate-400 flex items-center justify-between sm:justify-start gap-2 flex-wrap"
        >
          <span>
            {t('showing')}
            <strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(offset + 1)}</strong
            >–<strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(Math.min(offset + PAGE, data.total))}</strong
            >
            {t('of')}
            <strong class="text-slate-800 dark:text-white font-mono"
              >{formatNumber(data.total)}</strong
            >
            {t('bookings')}
          </span>
          <span class="hidden sm:inline">•</span>
          <label class="flex items-center gap-1">
            <span>{t('per_page')}</span>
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
            <span>{t('prev')}</span>
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={offset + PAGE >= data.total || loading}
            onclick={() => goTo(offset + PAGE)}
            class="flex-1 sm:flex-none justify-center rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold cursor-pointer gap-1"
          >
            <span>{t('next')}</span>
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
          {@render kindBadge(selectedBooking.kind, "md", selectedBooking.order_type)}
          <Badge class="border font-bold text-xs px-2.5 py-1 {st.class}"
            >{st.label}</Badge
          >
        </div>
        <button
          bind:this={drawerCloseBtn}
          type="button"
          onclick={closeDrawer}
          aria-label={t('close_details')}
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
              {t('reference_id')}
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
                aria-label={t('copy_reference')}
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
              {t('total_amount')}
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
            <span>{t('route_location')}</span>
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
                    ? t('merchant_pickup')
                    : selectedBooking.kind === "service"
                      ? (isBn ? "সার্ভিস" : "Service")
                      : t('pickup_address')}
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
                  >{t('dropoff_delivery_address')}</span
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
            <span>{t('customer_details')}</span>
          </div>
          <div class="flex items-center justify-between gap-3">
            <div class="min-w-0">
              <div
                class="text-xs font-bold text-slate-900 dark:text-white truncate"
              >
                {selectedBooking.customer_name ||
                  (t('admin_col_customer'))}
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
                <span>{t('call')}</span>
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
              >{t('rider_driver_details')}</span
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
                  <span>{t('call')}</span>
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
                  {t('awaiting_rider_acceptance')}
                </div>
                <div
                  class="text-[11px] text-rose-600/80 dark:text-rose-400/80 mt-0.5"
                >
                  {t('pick_a_rider_below_and_assign_right_here_or_press')}
                </div>
              </div>
            </div>
          {:else if riderState(selectedBooking) === "not_needed"}
            <div class="space-y-1">
              {#if selectedBooking.kind === "service" && selectedBooking.provider_name}
                <div class="text-xs font-bold text-slate-900 dark:text-white">
                  {isBn ? "প্রোভাইডার: " : "Provider: "}{selectedBooking.provider_name}
                </div>
              {/if}
              <div class="text-xs text-slate-500 italic">
                {selectedBooking.kind === "service"
                  ? (isBn
                      ? "এই সার্ভিস ভার্টিক্যালের জন্য ডেলিভারি রাইডার প্রয়োজন নেই।"
                      : "This service vertical does not require a delivery rider.")
                  : t('this_order_pickup_dinein_does_not_need_a_rider')}
              </div>
            </div>
          {:else if riderState(selectedBooking) === "merchant"}
            <div class="text-xs text-slate-500 italic">
              {t('a_rider_can_be_assigned_once_the_merchant_confirms')}
            </div>
          {:else}
            <div class="text-xs text-slate-400 italic">
              {t('no_rider_was_assigned_to_this_booking')}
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

        {#if selectedBooking.kind === "service"}
          <div
            class="p-4 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-800/40 space-y-2.5"
          >
            <div
              class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5"
            >
              <Sparkles class="w-3.5 h-3.5 text-teal-500" />
              <span>{isBn ? "কুইক স্ট্যাটাস আপডেট" : "Quick Status Update"}</span>
            </div>
            <div class="grid grid-cols-2 gap-2">
              {#each [
                { v: "confirmed", bn: "কনফার্মড", en: "Confirmed" },
                { v: "in_progress", bn: "চলমান", en: "In Progress" },
                { v: "completed", bn: "সম্পন্ন", en: "Completed" },
                { v: "cancelled", bn: "বাতিল", en: "Cancelled" },
              ] as opt (opt.v)}
                {@const isCurrent = selectedBooking.status === opt.v}
                <button
                  type="button"
                  disabled={updatingServiceStatus || isCurrent}
                  onclick={() => updateServiceBookingStatus(selectedBooking!, opt.v)}
                  class="px-3 py-2 rounded-xl text-xs font-bold border transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed {isCurrent
                    ? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
                    : opt.v === 'cancelled'
                      ? 'border-rose-200 dark:border-rose-900/50 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30'
                      : 'border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF]'}"
                >
                  {isBn ? opt.bn : opt.en}
                </button>
              {/each}
            </div>
          </div>
        {/if}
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
              ? t('open_order_management')
              : selectedBooking.kind === "service"
                ? (isBn ? "সার্ভিস ভার্টিক্যালে দেখুন" : "Open in Service Verticals")
                : t('open_full_details')}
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
          disabledHint={t('only_finished_cancelled_or_notyettaken_new_booking')}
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
            <span>{t('see_on_dispatch_map')}</span
            >
          </a>
        {/if}
        <Button
          variant="outline"
          size="sm"
          onclick={closeDrawer}
          class="w-full sm:w-auto rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold cursor-pointer"
        >
          {t('close')}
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
