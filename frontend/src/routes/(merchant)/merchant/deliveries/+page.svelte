<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  /**
   * Merchant "Deliveries" page: send an order, a parcel or a cash collection with a KAZI rider.
   *  - Nearby riders are ANONYMISED by the backend: counts, nearest distance, ETA and per-vehicle chips only.
   *  - Pickup is always the store (the backend uses the saved store location); the drop-off MUST be a chosen
   *    place (suggestion / area chip / map tap / a previous customer) - there is no default coordinate.
   *  - The delivery fee is previewed before booking via POST /restaurants/my/book-rider/estimate (same fare
   *    function as the booking). If that call fails the fee is simply shown after booking, as before.
   *  - Booking goes through a review step. No rider phone number anywhere (backend no longer sends it).
   */
  import { onMount, tick } from "svelte";
  import { toast } from "svelte-sonner";
  import { api, ApiError } from "$lib/api";
  import { formatNumber, i18n } from "$lib/i18n/index.svelte.js";
  import LeafletMap, {
    type MapMarker,
  } from "$lib/components/map/leaflet-map.svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import * as Alert from "$lib/components/ui/alert/index.js";
  import {
    AlertTriangle,
    Banknote,
    Truck,
    Clock3,
    Search,
    BookUser,
    BookmarkPlus,
    Layers,
    ReceiptText,
    CalendarClock,
    CheckCircle2,
    Copy,
    CreditCard,
    History,
    Loader2,
    MapPin,
    MessageCircle,
    MessageSquare,
    Navigation,
    Package,
    RefreshCw,
    Send,
    Store,
    X,
  } from "lucide-svelte";
  import { errorCode, errorText, toNum, tr } from "../_lib/format";
  import { country } from "$lib/stores/country.svelte";
  import { normalizePhone, normalizePhoneForCountry } from "$lib/auth/phone";
  import { loadAreaPresets } from "$lib/data/service-areas.svelte";
  import { merchantStore } from "../_lib/merchant.svelte";
  import { Poller } from "../_lib/poller.svelte";
  import { clock } from "../_lib/clock.svelte";
  import { sound } from "../_lib/sound.svelte";
  import {
    AREA_PRESETS,
    isInsideBangladesh,
    normalizeBdPhone,
    presetText,
    searchPlaces,
    type PlaceSuggestion,
  } from "../_lib/places";
  import ConfirmDialog from "../_components/ConfirmDialog.svelte";
  import LiveIndicator from "../_components/LiveIndicator.svelte";
  import SearchToolbar from "$lib/components/shared/SearchToolbar.svelte";
  import NearbyBanner from "./_components/NearbyBanner.svelte";
  import VehiclePicker from "./_components/VehiclePicker.svelte";
  import SchedulePicker from "./_components/SchedulePicker.svelte";
  import AddressBook from "./_components/AddressBook.svelte";
  import OrderPicker from "./_components/OrderPicker.svelte";
  import BulkSend from "./_components/BulkSend.svelte";
  import ActiveMap from "./_components/ActiveMap.svelte";
  import ReviewDialog from "./_components/ReviewDialog.svelte";
  import ResultDialog from "./_components/ResultDialog.svelte";
  import RequestCard from "./_components/RequestCard.svelte";
  import {
    isActive,
    km,
    makeMoney,
    vehicleLabel,
    type DeliveryConfig,
    type OpenOrder,
    type ReviewSummary,
    type SavedAddress,
    type BookingResult,
    type FeeEstimate,
    type NearbyRiders,
    type RiderRequest,
  } from "./shared";

  type Filter = "all" | "active" | "delivered" | "cancelled";
  type FieldKey = "name" | "phone" | "dropoff" | "cod" | "weight" | "schedule";

  // ------------------------------------------------------------------ state

  const allowed = $derived(merchantStore.canAccess("book_rider"));
  const profile = $derived(merchantStore.profile);
  const storeName = $derived(profile?.name ?? "");

  let nearby = $state<NearbyRiders | null>(null);
  let nearbyFailed = $state(false);
  let requests = $state<RiderRequest[]>([]);
  let statusFilter = $state<Filter>("all");
  let searchQuery = $state("");

  // Remember each request's last status so we can tell the merchant when a rider gets confirmed.
  const prevStatus = new Map<string, string>();
  let seeded = false;

  function announceChanges(list: RiderRequest[]) {
    if (seeded) {
      for (const r of list) {
        if (
          prevStatus.get(r.id) === "placed" &&
          r.status === "rider_assigned"
        ) {
          toast.success(
            `Delivery partner confirmed for delivery #${r.tracking_code}`,
          );
          sound.chime();
        }
      }
    }
    prevStatus.clear();
    for (const r of list) prevStatus.set(r.id, r.status);
    seeded = true;
  }

  const poller = new Poller<{
    nearby: NearbyRiders | null;
    requests: RiderRequest[] | null;
  }>({
    intervalMs: 10000,
    fetcher: async () => {
      const [n, r] = await Promise.allSettled([
        api.get<NearbyRiders>("/restaurants/my/nearby-riders"),
        api.get<RiderRequest[]>("/restaurants/my/rider-requests"),
      ]);
      if (n.status === "rejected" && r.status === "rejected") throw r.reason;
      return {
        nearby: n.status === "fulfilled" ? (n.value.data ?? null) : null,
        requests:
          r.status === "fulfilled" && Array.isArray(r.value.data)
            ? r.value.data
            : null,
      };
    },
    onData: (d) => {
      nearbyFailed = d.nearby === null;
      if (d.nearby) nearby = d.nearby;
      if (d.requests) {
        announceChanges(d.requests);
        requests = d.requests;
      }
    },
    toMessage: (e) =>
      errorText(
        e,
        t('could_not_refresh_riders'),
      ),
  });

  // booking form
  let receiverName = $state("");
  let receiverPhone = $state("");
  let addressText = $state("");
  let dropLat = $state<number | null>(null);
  let dropLng = $state<number | null>(null);
  /** the address text was edited after the pin was set: the pin may no longer match the text */
  let addressEdited = $state(false);
  let category = $state("");
  let weightKg = $state<number | null>(1);
  let paymentMethod = $state<"cod" | "prepaid">("cod");
  let codAmount = $state<number | null>(null);
  let isFragile = $state(false);
  let notes = $state("");
  let tab = $state<"new" | "active" | "history" | "bulk">("new");
  let vehicle = $state("");
  let scheduleAt = $state("");
  let addressBookOpen = $state(false);
  let orderPickerOpen = $state(false);
  let savingAddress = $state(false);
  let addressSaved = $state(false);
  let cfg = $state<DeliveryConfig | null>(null);
  let cfgFailed = $state(false);

  let errors = $state<Partial<Record<FieldKey, string>>>({});
  let formError = $state("");
  let submitting = $state(false);
  let reviewOpen = $state(false);
  let result = $state<BookingResult | null>(null);
  let preferredDriverId = $state<string | null>(null);

  let cancelTarget = $state<RiderRequest | null>(null);
  let cancelling = $state(false);

  // address autocomplete
  let suggestions = $state<PlaceSuggestion[]>([]);
  let suggOpen = $state(false);
  let suggActive = $state(-1);
  let searching = $state(false);
  let searchTimer: ReturnType<typeof setTimeout> | null = null;
  let searchAbort: AbortController | null = null;

  // fee preview
  let estimate = $state<FeeEstimate | null>(null);
  let estimating = $state(false);
  let estimateFailed = $state(false);
  let estimateSeq = 0;

  const dropSet = $derived(dropLat !== null && dropLng !== null);

  const categories = $derived(cfg?.categories ?? []);
  const vehicles = $derived(cfg?.vehicles ?? []);
  const vehicleMult = $derived(vehicles.find((v) => v.key === vehicle)?.multiplier ?? 1);
  const vehicleLabelOf = (k: string) => {
    const v = vehicles.find((x) => x.key === k);
    return v ? (i18n.isBangla ? v.bn : v.en) : k;
  };
  const minWeight = $derived(cfg?.min_weight_kg ?? 0);
  const maxWeight = $derived(cfg?.max_weight_kg ?? 0);
  const currency = $derived(cfg?.currency ?? "");
  const currencySymbol = $derived.by(() => {
    if (!currency) return "";
    try {
      return (
        new Intl.NumberFormat(i18n.isBangla ? "bn-BD" : "en-US", { style: "currency", currency })
          .formatToParts(0)
          .find((x) => x.type === "currency")?.value ?? currency
      );
    } catch {
      return currency;
    }
  });
  const money = $derived(makeMoney(currency, i18n.isBangla));
  const categoryLabel = (key: string) => {
    const c = categories.find((x) => x.key === key);
    return c ? (i18n.isBangla ? c.bn : c.en) : key;
  };
  const weightOk = (w: number) => w > 0 && (!cfg || (w >= minWeight && w <= maxWeight));

  async function loadConfig() {
    cfgFailed = false;
    try {
      const res = await api.get<DeliveryConfig>("/restaurants/my/delivery-config");
      if (res.data && Array.isArray(res.data.categories)) {
        cfg = res.data;
        if (!vehicle) vehicle = cfg.vehicles?.[0]?.key ?? "";
        if (!cfg.categories.some((c) => c.key === category)) category = cfg.categories[0]?.key ?? "";
      } else cfgFailed = true;
    } catch {
      cfgFailed = true;
    }
  }

  const NOTE_CHIPS: Array<[string, string]> = [
    ["Hot food", "Hot food"],
    ["Handle with care", "Handle with care"],
    ["Call before arriving", "Call before arriving"],
    ["Wait at the gate", "Wait at the gate"],
  ];

  // ------------------------------------------------------------------ derived

  const markers = $derived<MapMarker[]>(
    dropSet
      ? [
          {
            id: "drop",
            lat: dropLat as number,
            lng: dropLng as number,
            kind: "customer",
            label: t('customer_dropoff_6'),
          },
        ]
      : [],
  );

  /** active requests first, then newest first */
  const sorted = $derived(
    [...requests].sort(
      (a, b) =>
        Number(isActive(b.status)) - Number(isActive(a.status)) ||
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
    ),
  );
  const counts = $derived({
    all: requests.length,
    active: requests.filter((r) => isActive(r.status)).length,
    delivered: requests.filter((r) => r.status === "delivered").length,
    cancelled: requests.filter((r) => r.status === "cancelled").length,
  });
  const filtered = $derived(
    statusFilter === "active"
      ? sorted.filter((r) => isActive(r.status))
      : statusFilter === "delivered"
        ? sorted.filter((r) => r.status === "delivered")
        : statusFilter === "cancelled"
          ? sorted.filter((r) => r.status === "cancelled")
          : sorted,
  );

  /** the last few different customers, for one-tap re-booking */
  const recentCustomers = $derived.by(() => {
    const seen = new Set<string>();
    const out: RiderRequest[] = [];
    for (const r of requests) {
      if (!r.receiver_phone || seen.has(r.receiver_phone)) continue;
      seen.add(r.receiver_phone);
      out.push(r);
      if (out.length >= 4) break;
    }
    return out;
  });

  const baseTabList = $derived(
    tab === "active"
      ? sorted.filter((r) => isActive(r.status))
      : filtered.filter((r) => !isActive(r.status)),
  );
  const tabList = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q) return baseTabList;
    return baseTabList.filter(
      (r) =>
        (r.tracking_code ?? "").toLowerCase().includes(q) ||
        (r.receiver_name ?? "").toLowerCase().includes(q) ||
        (r.receiver_phone ?? "").toLowerCase().includes(q) ||
        (r.dropoff_address ?? "").toLowerCase().includes(q) ||
        (r.driver_name ?? "").toLowerCase().includes(q) ||
        (r.status ?? "").toLowerCase().includes(q) ||
        (r.vehicle_type ?? "").toLowerCase().includes(q) ||
        (r.id ?? "").toLowerCase().includes(q),
    );
  });
  const todayKey = new Date().toDateString();
  const isToday = (iso: string) => new Date(iso).toDateString() === todayKey;
  const waitingCount = $derived(requests.filter((r) => r.status === "placed").length);
  const deliveredToday = $derived(requests.filter((r) => r.status === "delivered" && isToday(r.created_at)).length);
  const feesToday = $derived(
    requests
      .filter((r) => r.status === "delivered" && isToday(r.created_at))
      .reduce((a, r) => a + toNum(r.delivery_fee, 0) / 100, 0),
  );

  /** the fee as if it were the default-multiplier vehicle, so each option can show its own price */
  const baseFee = $derived(estimate ? toNum(estimate.delivery_fee_bdt) / (vehicleMult || 1) : null);

  const scheduledIso = $derived(scheduleAt ? new Date(scheduleAt).toISOString() : "");
  const scheduledLabel = $derived(scheduleAt ? new Date(scheduleAt).toLocaleString(i18n.isBangla ? "bn-BD" : undefined, { dateStyle: "medium", timeStyle: "short" }) : "");

  const reviewSummary = $derived<ReviewSummary>({
    store: profile?.name || t("your_store"),
    receiver: receiverName.trim(),
    phone: receiverPhone.trim(),
    address: addressText.trim(),
    pinMayNotMatch: addressEdited,
    cashToCollect: paymentMethod === "cod" ? toNum(codAmount, 0) : null,
    parcel: `${categoryLabel(category)} · ${toNum(weightKg, 1)} ${t("kg")}${isFragile ? ` · ${t("fragile")}` : ""}`,
    vehicle: vehicleLabelOf(vehicle),
    notes: notes.trim(),
    rider: preferredDriverId
      ? (() => {
          const sel = nearby?.riders?.find((r) => r.id === preferredDriverId);
          return `${sel?.name || "Delivery Partner"} (${vehicleLabel(sel?.vehicle_type || "bike")})`;
        })()
      : "Nearest online delivery partner (Auto)",
    scheduledLabel,
  });

  // ------------------------------------------------------------------ helpers

  function focusField(id: string) {
    void tick().then(() => document.getElementById(id)?.focus());
  }

  function addNote(text: string) {
    if (notes.includes(text)) return;
    const next = notes.trim() ? `${notes.trim()}, ${text}` : text;
    notes = next.slice(0, 500);
  }

  // ------------------------------------------------------------------ fee preview

  $effect(() => {
    const lat = dropLat;
    const lng = dropLng;
    const w = toNum(weightKg, 0);
    const fragile = isFragile;
    const veh = vehicle;
    const seq = ++estimateSeq; // any newer run (or a cleared drop-off) invalidates in-flight answers
    if (lat === null || lng === null || !weightOk(w)) {
      estimate = null;
      estimating = false;
      estimateFailed = false;
      return;
    }
    estimating = true;
    const timer = setTimeout(async () => {
      try {
        const res = await api.post<FeeEstimate>(
          "/restaurants/my/book-rider/estimate",
          {
            dropoff_lat: lat,
            dropoff_lng: lng,
            weight_kg: w,
            is_fragile: fragile,
            vehicle_type: veh || undefined,
          },
        );
        if (seq !== estimateSeq) return;
        estimate = res.data ?? null;
        estimateFailed = !res.data;
      } catch {
        if (seq !== estimateSeq) return;
        estimate = null;
        estimateFailed = true;
      } finally {
        if (seq === estimateSeq) estimating = false;
      }
    }, 400);
    return () => clearTimeout(timer);
  });

  // ------------------------------------------------------------------ drop-off picking

  function setDrop(lat: number, lng: number, text?: string) {
    dropLat = lat;
    dropLng = lng;
    addressEdited = false;
    if (text !== undefined) addressText = text;
    else if (!addressText.trim())
      addressText = `Dropped pin (${lat.toFixed(4)}, ${lng.toFixed(4)})`;
    errors = { ...errors, dropoff: undefined };
  }

  function clearPin() {
    dropLat = null;
    dropLng = null;
    addressEdited = false;
  }

  function onMapClick(lat: number, lng: number) {
    if (!isInsideBangladesh(lat, lng)) {
      toast.error("Please pick a valid drop-off point on the map");
      return;
    }
    setDrop(lat, lng);
    toast.info(t('dropoff_pin_set'));
  }

  function pickSuggestion(s: PlaceSuggestion) {
    setDrop(s.lat, s.lng, s.display_name);
    suggOpen = false;
    suggActive = -1;
  }

  function useCustomer(r: RiderRequest) {
    receiverName = r.receiver_name;
    receiverPhone = r.receiver_phone;
    errors = {};
    formError = "";
    const lat = r.dropoff_lat != null ? toNum(r.dropoff_lat, NaN) : NaN;
    const lng = r.dropoff_lng != null ? toNum(r.dropoff_lng, NaN) : NaN;
    if (isInsideBangladesh(lat, lng)) {
      setDrop(lat, lng, r.dropoff_address);
      focusField(paymentMethod === "cod" ? "br-cod" : "br-name");
    } else {
      clearPin();
      addressText = r.dropoff_address;
      focusField("br-dropoff");
      toast.info("Pick the exact drop-off point for this address.");
    }
  }

  function useAddress(a: SavedAddress) {
    receiverName = a.receiver_name;
    receiverPhone = a.receiver_phone;
    errors = {};
    formError = "";
    setDrop(a.lat, a.lng, a.address);
    addressSaved = true;
    focusField(paymentMethod === "cod" ? "br-cod" : "br-name");
  }

  function useOrder(o: OpenOrder) {
    receiverName = o.receiver_name;
    receiverPhone = o.receiver_phone;
    errors = {};
    formError = "";
    if (o.cod_amount_bdt > 0) {
      paymentMethod = "cod";
      codAmount = o.cod_amount_bdt;
    } else {
      paymentMethod = "prepaid";
      codAmount = null;
    }
    if (o.lat !== null && o.lng !== null && isInsideBangladesh(o.lat, o.lng)) {
      setDrop(o.lat, o.lng, o.address);
    } else {
      clearPin();
      addressText = o.address;
      toast.info("Pick the exact drop-off point for this address.");
      focusField("br-dropoff");
    }
    toast.success(`Order #${o.order_number} loaded`);
  }

  async function saveAddress() {
    if (savingAddress || !dropSet || !receiverName.trim() || !receiverPhone.trim() || !addressText.trim()) return;
    savingAddress = true;
    try {
      const phone = normalizePhoneForCountry(receiverPhone, country.code) ?? normalizePhone(receiverPhone) ?? normalizeBdPhone(receiverPhone);
      await api.post("/restaurants/my/delivery-addresses", {
        receiver_name: receiverName.trim(),
        receiver_phone: phone ?? receiverPhone.trim(),
        address: addressText.trim(),
        lat: dropLat,
        lng: dropLng,
      });
      addressSaved = true;
      toast.success("Address saved");
    } catch (e) {
      toast.error(errorText(e, "Could not save the address"));
    } finally {
      savingAddress = false;
    }
  }

  function onAddressInput() {
    addressSaved = false;
    // The pin stays (it is what decides the fare and where the rider goes) but we flag that the text changed.
    if (dropSet) addressEdited = true;
    errors = { ...errors, dropoff: undefined };
    if (searchTimer) clearTimeout(searchTimer);
    searchAbort?.abort();
    const q = addressText.trim();
    if (q.length === 0) clearPin();
    if (q.length < 2) {
      suggestions = [];
      suggOpen = false;
      return;
    }
    searchTimer = setTimeout(async () => {
      const ac = new AbortController();
      searchAbort = ac;
      searching = true;
      try {
        const items = await searchPlaces(q, i18n.isBangla, ac.signal);
        if (ac.signal.aborted) return;
        suggestions = items;
        suggOpen = items.length > 0;
        suggActive = -1;
      } catch {
        /* aborted */
      } finally {
        if (searchAbort === ac) searching = false;
      }
    }, 300);
  }

  function onAddressKey(e: KeyboardEvent) {
    if (e.key === "Escape") {
      if (suggOpen) {
        e.stopPropagation();
        suggOpen = false;
      }
      return;
    }
    if (!suggOpen || suggestions.length === 0) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      suggActive = (suggActive + 1) % suggestions.length;
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      suggActive = (suggActive - 1 + suggestions.length) % suggestions.length;
    } else if (e.key === "Enter" && suggActive >= 0) {
      e.preventDefault();
      pickSuggestion(suggestions[suggActive]);
    }
  }

  // ------------------------------------------------------------------ booking

  function validate(): boolean {
    const e: Partial<Record<FieldKey, string>> = {};
    if (!receiverName.trim())
      e.name = t('enter_the_customer_name');
    if (!(normalizePhoneForCountry(receiverPhone, country.code) ?? normalizePhone(receiverPhone) ?? normalizeBdPhone(receiverPhone)))
      e.phone = `Enter a valid mobile number (e.g. ${country.current.config.phone_example ?? '017XXXXXXXX'})`;
    if (!addressText.trim())
      e.dropoff = t('enter_the_delivery_address');
    else if (
      dropLat === null ||
      dropLng === null ||
      !isInsideBangladesh(dropLat, dropLng)
    )
      e.dropoff = "Choose a suggestion or tap the map to set the exact drop-off point";
    const cod = toNum(codAmount, 0);
    if (paymentMethod === "cod") {
      if (cod <= 0)
        e.cod = "Enter the amount to collect, or choose Prepaid";
      else if (cod > (cfg?.max_cod ?? 10_000_000))
        e.cod = t('enter_a_valid_amount');
    }
    const w = toNum(weightKg, 0);
    if (!weightOk(w)) {
      e.weight = `Weight must be ${minWeight}–${maxWeight} kg`;
    }
    if (!category) e.weight = e.weight ?? "Choose a parcel type";
    if (scheduleAt && cfg) {
      const at = new Date(scheduleAt).getTime();
      const lo = Date.now() + cfg.schedule.min_lead_minutes * 60_000;
      const hi = Date.now() + cfg.schedule.max_days_ahead * 86_400_000;
      if (Number.isNaN(at) || at < lo || at > hi)
        e.schedule = "Choose a pickup time inside the allowed window";
    }
    errors = e;
    const first = (
      ["name", "phone", "dropoff", "cod", "weight", "schedule"] as FieldKey[]
    ).find((k) => e[k]);
    if (first) {
      focusField(`br-${first}`);
      return false;
    }
    return true;
  }

  function applyApiError(err: unknown) {
    const code = errorCode(err);
    const msg = errorText(err, "");
    const by = (en: string) => msg || en;
    formError = "";
    switch (code) {
      case "invalid_coordinates":
        errors = {
          ...errors,
          dropoff: by("Pick the customer location on the map"),
        };
        focusField("br-dropoff");
        break;
      case "invalid_phone":
        errors = {
          ...errors,
          phone: by("Enter a valid mobile number (e.g. 017XXXXXXXX)"),
        };
        focusField("br-phone");
        break;
      case "receiver_required":
        errors = {
          ...errors,
          name: by("Customer name and delivery address are required"),
        };
        focusField("br-name");
        break;
      case "invalid_cod":
        errors = {
          ...errors,
          cod: by("Invalid cash-on-delivery amount"),
        };
        focusField("br-cod");
        break;
      case "invalid_schedule":
        errors = { ...errors, schedule: by("Choose a pickup time inside the allowed window") };
        focusField("br-schedule");
        break;
      case "invalid_vehicle_type":
        formError = by("This vehicle is not available. Choose another.");
        break;
      case "invalid_weight":
        errors = {
          ...errors,
          weight: by("Invalid parcel weight"),
        };
        focusField("br-weight");
        break;
      case "address_required":
        formError = by(
          "Your store has no saved address. Add it in Settings or contact support.",
        );
        break;
      case "invalid_payment_method":
        formError = by(
          "This payment method is not supported. Choose cash on delivery or prepaid.",
        );
        break;
      case "staff_forbidden":
        formError = by(
          "Your staff role cannot send deliveries. Ask the owner or a manager.",
        );
        break;
      case "merchant_required":
      case "no_merchant":
        formError = by("No store is linked to this account.");
        break;
      default:
        formError =
          err instanceof ApiError && err.status === 0
            ? errorText(err, "")
            : by("Could not send the delivery right now. Please try again.");
    }
    if (formError) toast.error(formError);
  }

  /** Step 1: validate, then show the review dialog. */
  function review() {
    formError = "";
    if (submitting) return;
    if (!validate()) return;
    reviewOpen = true;
  }

  /** Step 2: the merchant confirmed the review. */
  async function book() {
    if (submitting) return;
    formError = "";
    if (!validate()) {
      reviewOpen = false;
      return;
    }
    submitting = true;
    try {
      const phone = (normalizePhoneForCountry(receiverPhone, country.code) ?? normalizePhone(receiverPhone) ?? normalizeBdPhone(receiverPhone)) as string;
      const res = await api.post<
        Omit<BookingResult, "receiver" | "receiver_phone" | "dropoff">
      >("/restaurants/my/book-rider", {
        // pickup omitted on purpose: the backend uses the saved store location and address
        receiver_name: receiverName.trim(),
        receiver_phone: phone,
        dropoff_address: addressText.trim(),
        dropoff_lat: dropLat,
        dropoff_lng: dropLng,
        parcel_category: category,
        weight_kg: toNum(weightKg, 1),
        is_fragile: isFragile,
        payment_method: paymentMethod,
        cod_amount_bdt:
          paymentMethod === "prepaid" ? 0 : Math.max(0, toNum(codAmount, 0)),
        notes: notes.trim(),
        preferred_driver_id: preferredDriverId || undefined,
        vehicle_type: vehicle || undefined,
        scheduled_at: scheduledIso || undefined,
      });
      if (res.data) {
        reviewOpen = false;
        result = {
          ...res.data,
          receiver: receiverName.trim(),
          receiver_phone: phone,
          dropoff: addressText.trim(),
          scheduled_at: res.data.scheduled_at ?? (scheduledIso || null),
        };
        receiverName = "";
        receiverPhone = "";
        addressText = "";
        clearPin();
        codAmount = null;
        notes = "";
        isFragile = false;
        weightKg = 1;
        category = categories[0]?.key ?? "";
        preferredDriverId = null;
        scheduleAt = "";
        vehicle = cfg?.vehicles?.[0]?.key ?? "";
        addressSaved = false;
        errors = {};
        void poller.refresh(true);
      }
    } catch (e) {
      reviewOpen = false;
      applyApiError(e);
    } finally {
      submitting = false;
    }
  }

  async function confirmCancel() {
    const req = cancelTarget;
    if (!req || cancelling) return;
    cancelling = true;
    try {
      await api.post(`/verticals/parcels/${req.id}/cancel`, {
        reason: "Cancelled by merchant",
      });
      toast.success(
        'Delivery cancelled',
      );
      cancelTarget = null;
      void poller.refresh(true);
    } catch (e) {
      toast.error(
        errorText(
          e,
          t('could_not_cancel_the_request'),
        ),
      );
    } finally {
      cancelling = false;
    }
  }

  onMount(() => {
    const release = clock.retain();
    const releaseSound = sound.retain();
    void merchantStore.ready();
    void loadConfig();
    void loadAreaPresets();
    poller.start();
    return () => {
      poller.stop();
      release();
      releaseSound();
      if (searchTimer) clearTimeout(searchTimer);
      searchAbort?.abort();
    };
  });

</script>

<svelte:head>
  <title>{"Deliveries | KAZI Merchant"}</title>
</svelte:head>

<div class="mx-auto max-w-7xl space-y-5 pb-10">
  <!-- Header -->
  <div class="flex flex-wrap items-start justify-between gap-4">
    <div class="flex items-center gap-3">
      <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
        <Truck class="h-6 w-6" aria-hidden="true" />
      </div>
      <div>
        <h1 class="text-2xl font-black tracking-tight">{"Deliveries"}</h1>
        <p class="text-sm text-muted-foreground">
          Send a customer order, a parcel or a cash collection with a KAZI courier / delivery partner — straight from your store.
        </p>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <LiveIndicator
        failed={poller.failed}
        hidden={poller.hidden}
        lastUpdated={poller.lastUpdated}
        errorMessage={poller.errorMessage}
        onretry={() => poller.refresh(true)}
      />
      <Button variant="outline" size="sm" onclick={() => poller.refresh(true)} disabled={poller.refreshing} class="gap-1.5" aria-label={t('common.refresh')}>
        <RefreshCw class="h-4 w-4 {poller.refreshing ? 'animate-spin' : ''}" />
        <span class="hidden sm:inline">{t('common.refresh')}</span>
      </Button>
    </div>
  </div>

  {#if !allowed}
    <Alert.Root class="border-amber-300 bg-amber-50 text-amber-900">
      <AlertTriangle class="h-4 w-4" />
      <Alert.Title>{"Your role cannot send deliveries"}</Alert.Title>
      <Alert.Description>{"Ask the store owner or a manager."}</Alert.Description>
    </Alert.Root>
  {:else}
    <!-- Overview -->
    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {#each [
        { label: "Active now", value: counts.active, icon: Truck, tone: "text-primary bg-primary/10" },
        { label: "Waiting for delivery partner", value: waitingCount, icon: Clock3, tone: "text-amber-600 bg-amber-500/10" },
        { label: "Delivered today", value: deliveredToday, icon: CheckCircle2, tone: "text-emerald-600 bg-emerald-500/10" },
        { label: "Delivery fees today", value: feesToday, icon: Banknote, tone: "text-violet-600 bg-violet-500/10", money: true }
      ] as s (s.label)}
        {@const SIcon = s.icon}
        <Card>
          <CardContent class="flex items-center gap-3 p-4">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl {s.tone}"><SIcon class="h-5 w-5" /></div>
            <div class="min-w-0">
              <p class="truncate text-xs text-muted-foreground">{s.label}</p>
              <p class="text-xl font-black">{s.money ? money(s.value) : formatNumber(s.value)}</p>
            </div>
          </CardContent>
        </Card>
      {/each}
    </div>

    <Tabs.Root value={tab} onValueChange={(v) => (tab = v as typeof tab)}>
      <Tabs.List>
        <Tabs.Trigger value="new" class="gap-1.5"><Send class="h-4 w-4" />{"New delivery"}</Tabs.Trigger>
        <Tabs.Trigger value="active" class="gap-1.5">
          <Package class="h-4 w-4" />{"Active"}
          {#if counts.active > 0}<Badge class="ml-1 h-5 px-1.5">{formatNumber(counts.active)}</Badge>{/if}
        </Tabs.Trigger>
        <Tabs.Trigger value="bulk" class="gap-1.5"><Layers class="h-4 w-4" />{"Bulk send"}</Tabs.Trigger>
        <Tabs.Trigger value="history" class="gap-1.5"><History class="h-4 w-4" />{"History"}</Tabs.Trigger>
      </Tabs.List>
    </Tabs.Root>

    {#if tab === "new"}
      <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
        <!-- Form -->
        <form
          class="space-y-5 lg:col-span-7"
          onsubmit={(e) => {
            e.preventDefault();
            review();
          }}
          novalidate
        >
          {#if formError}
            <Alert.Root variant="destructive" role="alert">
              <AlertTriangle class="h-4 w-4" />
              <Alert.Description>{formError}</Alert.Description>
            </Alert.Root>
          {/if}

          <!-- 1 · Receiver -->
          <Card>
            <CardContent class="space-y-4 p-5">
              <div class="flex items-center gap-2">
                <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-black text-primary-foreground">1</span>
                <h2 class="text-sm font-black">{"Who is receiving it?"}</h2>
              </div>

              <div class="flex flex-wrap gap-2">
                <Button type="button" variant="outline" size="sm" class="gap-1.5" onclick={() => (addressBookOpen = true)}>
                  <BookUser class="h-4 w-4" />{"Saved addresses"}
                </Button>
                <Button type="button" variant="outline" size="sm" class="gap-1.5" onclick={() => (orderPickerOpen = true)}>
                  <ReceiptText class="h-4 w-4" />{"From an order"}
                </Button>
              </div>

              {#if recentCustomers.length > 0}
                <div>
                  <p class="mb-1.5 flex items-center gap-1 text-[11px] font-bold text-muted-foreground">
                    <History class="h-3.5 w-3.5" aria-hidden="true" />{"Send to a previous customer"}
                  </p>
                  <div class="flex flex-wrap gap-1.5">
                    {#each recentCustomers as c (c.id)}
                      <Button type="button" variant="secondary" size="sm" onclick={() => useCustomer(c)} class="max-w-full truncate" title={c.dropoff_address}>
                        {c.receiver_name} · {c.receiver_phone}
                      </Button>
                    {/each}
                  </div>
                </div>
              {/if}

              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label for="br-name">{t('customer_name')} <span class="text-destructive" aria-hidden="true">*</span></Label>
                  <Input
                    id="br-name"
                    bind:value={receiverName}
                    oninput={() => (errors = { ...errors, name: undefined })}
                    autocomplete="off"
                    aria-required="true"
                    aria-invalid={errors.name ? "true" : undefined}
                    placeholder={t('eg_rafi_ahmed')}
                    class="h-11"
                  />
                  {#if errors.name}<p class="text-[11px] font-semibold text-destructive">{errors.name}</p>{/if}
                </div>
                <div class="space-y-1.5">
                  <Label for="br-phone">{t('customer_phone')} <span class="text-destructive" aria-hidden="true">*</span></Label>
                  <Input
                    id="br-phone"
                    type="tel"
                    inputmode="tel"
                    bind:value={receiverPhone}
                    oninput={() => (errors = { ...errors, phone: undefined })}
                    autocomplete="off"
                    aria-required="true"
                    aria-invalid={errors.phone ? "true" : undefined}
                    placeholder={country.current.config.phone_example ?? ""}
                    class="h-11"
                  />
                  {#if errors.phone}<p class="text-[11px] font-semibold text-destructive">{errors.phone}</p>{/if}
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- 2 · Drop-off -->
          <Card>
            <CardContent class="space-y-3 p-5">
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2">
                  <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-black text-primary-foreground">2</span>
                  <h2 class="text-sm font-black">{"Where should it go?"}</h2>
                </div>
                <p class="flex min-w-0 items-center gap-1.5 text-[11px] text-muted-foreground" title={profile?.address || ""}>
                  <Store class="h-3.5 w-3.5 shrink-0 text-primary" aria-hidden="true" />
                  <span class="truncate"><b class="text-foreground">{t('otype_pickup')}:</b> {profile?.name || t('your_store')}</span>
                </p>
              </div>

              <div class="relative space-y-1.5">
                <Label for="br-dropoff">{t('co_address_label')} <span class="text-destructive" aria-hidden="true">*</span></Label>
                <div class="relative">
                  <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
                  <Input
                    id="br-dropoff"
                    role="combobox"
                    aria-expanded={suggOpen && suggestions.length > 0}
                    aria-controls="br-dropoff-list"
                    aria-autocomplete="list"
                    aria-activedescendant={suggOpen && suggActive >= 0 ? `br-dropoff-opt-${suggActive}` : undefined}
                    aria-required="true"
                    aria-invalid={errors.dropoff ? "true" : undefined}
                    aria-describedby="br-dropoff-hint"
                    bind:value={addressText}
                    oninput={onAddressInput}
                    onkeydown={onAddressKey}
                    onblur={() => setTimeout(() => (suggOpen = false), 150)}
                    autocomplete="off"
                    placeholder={"Type the area / road, then pick a suggestion"}
                    class="h-11 pl-9 pr-9"
                  />
                  {#if searching}<Loader2 class="absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 animate-spin text-muted-foreground" aria-hidden="true" />{/if}
                </div>
                {#if suggOpen && suggestions.length > 0}
                  <ul id="br-dropoff-list" role="listbox" class="absolute left-0 right-0 z-20 mt-1 max-h-56 overflow-y-auto rounded-xl border bg-popover text-popover-foreground shadow-lg">
                    {#each suggestions as s, i (s.display_name + i)}
                      <li
                        id="br-dropoff-opt-{i}"
                        role="option"
                        aria-selected={suggActive === i}
                        class="cursor-pointer px-3 py-2.5 text-xs {suggActive === i ? 'bg-accent' : 'hover:bg-accent'}"
                        onmousedown={(e) => {
                          e.preventDefault();
                          pickSuggestion(s);
                        }}
                      >
                        <span class="flex items-center gap-1.5"><MapPin class="h-3.5 w-3.5 shrink-0 text-muted-foreground" aria-hidden="true" /><span class="line-clamp-2">{s.display_name}</span></span>
                      </li>
                    {/each}
                  </ul>
                {/if}
              </div>

              {#if AREA_PRESETS.length > 0}
                <div class="flex flex-wrap gap-1.5" role="group" aria-label={t('quick_areas')}>
                  {#each AREA_PRESETS.slice(0, 12) as a (a.en)}
                    <Button type="button" variant="secondary" size="sm" onclick={() => setDrop(a.lat, a.lng, presetText(a, i18n.isBangla))} class="h-8 rounded-full text-[11px]">
                      {i18n.isBangla ? a.bn : a.en}
                    </Button>
                  {/each}
                </div>
              {/if}

              <div class="overflow-hidden rounded-2xl border">
                <LeafletMap zoom={12} {markers} fitBounds={dropSet} height="h-56" {onMapClick} />
              </div>

              <div id="br-dropoff-hint" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] {dropSet ? 'font-semibold text-emerald-700' : 'text-muted-foreground'}">
                {#if dropSet}
                  <span class="inline-flex items-center gap-1"><CheckCircle2 class="h-3.5 w-3.5" aria-hidden="true" />{"Drop-off pin set"}</span>
                  <button type="button" onclick={clearPin} class="inline-flex min-h-8 cursor-pointer items-center gap-1 font-semibold text-muted-foreground hover:text-destructive">
                    <X class="h-3 w-3" aria-hidden="true" />{"Remove pin"}
                  </button>
                {:else}
                  {"Pick a suggestion or tap the map to set the exact point."}
                {/if}
              </div>
              {#if dropSet && receiverName.trim() && receiverPhone.trim() && !addressSaved}
                <Button type="button" variant="ghost" size="sm" class="h-8 gap-1.5 px-2 text-[11px]" disabled={savingAddress} onclick={saveAddress}>
                  {#if savingAddress}<Loader2 class="h-3.5 w-3.5 animate-spin" />{:else}<BookmarkPlus class="h-3.5 w-3.5" />{/if}
                  {"Save this address"}
                </Button>
              {/if}
              {#if addressEdited}
                <p class="flex items-start gap-1.5 text-[11px] font-semibold text-amber-700" role="status">
                  <AlertTriangle class="mt-px h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  You changed the address, but the pin is still at the old spot. Pick a new suggestion or move the pin if needed.
                </p>
              {/if}
              {#if errors.dropoff}<p class="text-[11px] font-semibold text-destructive" role="alert">{errors.dropoff}</p>{/if}
            </CardContent>
          </Card>

          <!-- 3 · Parcel -->
          <Card>
            <CardContent class="space-y-4 p-5">
              <div class="flex items-center gap-2">
                <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-black text-primary-foreground">3</span>
                <h2 class="text-sm font-black">{"What are you sending?"}</h2>
              </div>

              {#if !cfg && !cfgFailed}
                <div class="h-20 animate-pulse rounded-xl bg-muted" role="status" aria-label={t('loading_8')}></div>
              {:else if cfgFailed}
                <Alert.Root variant="destructive">
                  <AlertTriangle class="h-4 w-4" />
                  <Alert.Description class="flex flex-wrap items-center justify-between gap-2">
                    {"Parcel options could not be loaded."}
                    <Button type="button" size="sm" variant="outline" onclick={loadConfig}>{"Try again"}</Button>
                  </Alert.Description>
                </Alert.Root>
              {:else}
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="br-cat">{t('admin_col_type')}</Label>
                    <Select.Root type="single" bind:value={category}>
                      <Select.Trigger id="br-cat" class="h-11 w-full">{categoryLabel(category)}</Select.Trigger>
                      <Select.Content>
                        {#each categories as c (c.key)}
                          <Select.Item value={c.key} label={i18n.isBangla ? c.bn : c.en}>{i18n.isBangla ? c.bn : c.en}</Select.Item>
                        {/each}
                      </Select.Content>
                    </Select.Root>
                  </div>
                  <div class="space-y-1.5">
                    <Label for="br-weight">{t('weight_kg')}</Label>
                    <Input
                      id="br-weight"
                      type="number"
                      step="0.5"
                      min={cfg?.min_weight_kg}
                      max={cfg?.max_weight_kg}
                      inputmode="decimal"
                      bind:value={weightKg}
                      oninput={() => (errors = { ...errors, weight: undefined })}
                      aria-invalid={errors.weight ? "true" : undefined}
                      class="h-11"
                    />
                    {#if errors.weight}<p class="text-[11px] font-semibold text-destructive" role="alert">{errors.weight}</p>{/if}
                  </div>
                </div>
              {/if}

              <VehiclePicker {vehicles} bind:value={vehicle} {money} {baseFee} />

              <div class="flex items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 p-3">
                <Label for="br-fragile" class="flex cursor-pointer items-center gap-2 font-bold text-amber-900">
                  <AlertTriangle class="h-4 w-4 text-amber-600" aria-hidden="true" />{"Fragile or liquid — extra care"}
                </Label>
                <Switch id="br-fragile" checked={isFragile} onCheckedChange={(v) => (isFragile = v)} />
              </div>

              <div class="space-y-1.5">
                <Label for="br-notes">{"Note for the delivery partner (optional)"}</Label>
                <Textarea id="br-notes" bind:value={notes} maxlength={500} rows={2} placeholder={"e.g. hot food, handle carefully"} />
                <div class="flex flex-wrap gap-1.5">
                  {#each NOTE_CHIPS as [en, bn] (en)}
                    <Button type="button" variant="secondary" size="sm" onclick={() => addNote(tr(en, bn))} class="h-8 rounded-full text-[11px]">+ {tr(en, bn)}</Button>
                  {/each}
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- 4 · Payment -->
          <Card>
            <CardContent class="space-y-3 p-5">
              <div class="flex items-center gap-2">
                <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-black text-primary-foreground">4</span>
                <h2 class="text-sm font-black">{t('co_step_payment')}</h2>
              </div>
              <div class="grid grid-cols-2 gap-2" role="group">
                <Button
                  type="button"
                  variant={paymentMethod === "cod" ? "default" : "outline"}
                  aria-pressed={paymentMethod === "cod"}
                  onclick={() => {
                    paymentMethod = "cod";
                    focusField("br-cod");
                  }}
                  class="h-11 gap-1.5"
                >
                  <Banknote class="h-4 w-4" aria-hidden="true" />{"Collect cash"}
                </Button>
                <Button
                  type="button"
                  variant={paymentMethod === "prepaid" ? "default" : "outline"}
                  aria-pressed={paymentMethod === "prepaid"}
                  onclick={() => {
                    paymentMethod = "prepaid";
                    codAmount = null;
                    errors = { ...errors, cod: undefined };
                  }}
                  class="h-11 gap-1.5"
                >
                  <CreditCard class="h-4 w-4" aria-hidden="true" />{"Already paid"}
                </Button>
              </div>
              {#if paymentMethod === "cod"}
                <div class="space-y-1.5">
                  <Label for="br-cod">
                    {"Cash the delivery partner collects from the customer"} ({currencySymbol})
                    <span class="text-destructive" aria-hidden="true">*</span>
                  </Label>
                  <Input
                    id="br-cod"
                    type="number"
                    min="0.01"
                    step="0.01"
                    inputmode="decimal"
                    bind:value={codAmount}
                    oninput={() => (errors = { ...errors, cod: undefined })}
                    aria-required="true"
                    aria-invalid={errors.cod ? "true" : undefined}
                    class="h-11 font-mono font-bold"
                  />
                  {#if errors.cod}<p class="text-[11px] font-semibold text-destructive" role="alert">{errors.cod}</p>{/if}
                </div>
              {:else}
                <p class="text-[11px] font-semibold text-emerald-700">
                  {"The customer has already paid — the delivery partner will not collect any cash."}
                </p>
              {/if}
            </CardContent>
          </Card>

          <!-- 5 · When -->
          {#if cfg}
            <Card>
              <CardContent class="space-y-3 p-5">
                <div class="flex items-center gap-2">
                  <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-black text-primary-foreground">5</span>
                  <h2 class="text-sm font-black">{"When should the delivery partner come?"}</h2>
                </div>
                <SchedulePicker bind:value={scheduleAt} minLeadMinutes={cfg.schedule.min_lead_minutes} maxDaysAhead={cfg.schedule.max_days_ahead} error={errors.schedule ?? ""} />
              </CardContent>
            </Card>
          {/if}
        </form>

        <!-- Live summary -->
        <aside class="space-y-4 lg:sticky lg:top-4 lg:col-span-5">
          <NearbyBanner {nearby} failed={nearbyFailed} loading={poller.loading} bind:selectedRiderId={preferredDriverId} />

          <Card>
            <CardContent class="space-y-3 p-5" aria-live="polite">
              <p class="flex items-center gap-2 text-sm font-black"><Navigation class="h-4 w-4 text-primary" aria-hidden="true" />{"Delivery summary"}</p>
              <dl class="space-y-2 text-xs">
                <div class="flex justify-between gap-3"><dt class="text-muted-foreground">{"To"}</dt><dd class="truncate text-right font-semibold">{receiverName.trim() || "—"}</dd></div>
                <div class="flex justify-between gap-3"><dt class="shrink-0 text-muted-foreground">{"Drop-off"}</dt><dd class="line-clamp-2 text-right font-semibold">{addressText.trim() || "—"}</dd></div>
                <div class="flex justify-between gap-3"><dt class="text-muted-foreground">{"Parcel"}</dt><dd class="text-right font-semibold">{category ? categoryLabel(category) : "—"}{#if toNum(weightKg, 0) > 0} · {toNum(weightKg, 0)} {t('kg')}{/if}{#if isFragile} · {t('fragile')}{/if}{#if vehicle} · {vehicleLabelOf(vehicle)}{/if}</dd></div>
                {#if scheduledLabel}<div class="flex justify-between gap-3"><dt class="text-muted-foreground">{"Pickup"}</dt><dd class="flex items-center gap-1 text-right font-semibold"><CalendarClock class="h-3.5 w-3.5 text-primary" />{scheduledLabel}</dd></div>{/if}
                <div class="flex justify-between gap-3"><dt class="text-muted-foreground">{t('co_step_payment')}</dt><dd class="text-right font-semibold">{paymentMethod === "cod" ? (toNum(codAmount, 0) > 0 ? `${"Collect"} ${money(toNum(codAmount, 0))}` : "Collect cash") : "Already paid"}</dd></div>
              </dl>

              <div class="rounded-xl border bg-muted/40 p-3">
                {#if !dropSet}
                  <p class="text-[11px] text-muted-foreground">{"Set the drop-off to see the delivery fee before you book."}</p>
                {:else if estimating}
                  <p class="inline-flex items-center gap-1.5 text-[11px] text-muted-foreground"><Loader2 class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />{"Calculating the delivery fee…"}</p>
                {:else if estimate}
                  <p class="text-[11px] font-bold text-muted-foreground">{t('delivery_fee_7')}</p>
                  <p class="font-mono text-2xl font-black">{money(estimate.delivery_fee_bdt)}</p>
                  <p class="text-[11px] text-muted-foreground">
                    {km(toNum(estimate.distance_km))}{#if toNum(estimate.duration_min) > 0} · ~{`${estimate.duration_min} min`}{/if}
                    · {"calculated from the real distance"}
                  </p>
                {:else if estimateFailed}
                  <p class="text-[11px] text-muted-foreground">{"The fee could not be previewed right now — it will be shown right after you book."}</p>
                {/if}
              </div>

              <Button type="button" onclick={review} disabled={submitting || !cfg} class="h-12 w-full gap-1.5 text-sm font-black">
                {#if submitting}
                  <Loader2 class="h-4 w-4 animate-spin" />{"Finding a delivery partner…"}
                {:else}
                  <Truck class="h-4 w-4" />{scheduleAt ? "Review & schedule delivery" : "Review & send delivery"}
                {/if}
              </Button>
            </CardContent>
          </Card>
        </aside>
      </div>
    {:else if tab === "bulk"}
      {#if cfg}
        <BulkSend {cfg} {money} onbooked={() => poller.refresh(true)} />
      {:else if cfgFailed}
        <Alert.Root variant="destructive">
          <AlertTriangle class="h-4 w-4" />
          <Alert.Description class="flex flex-wrap items-center justify-between gap-2">
            {"Delivery options could not be loaded."}
            <Button type="button" size="sm" variant="outline" onclick={loadConfig}>{"Try again"}</Button>
          </Alert.Description>
        </Alert.Root>
      {:else}
        <div class="h-40 animate-pulse rounded-xl bg-muted" role="status" aria-label={t('loading_8')}></div>
      {/if}
    {:else}
      <!-- Active / History -->
      <Card id="br-requests">
        <CardContent class="p-0">
          {#if tab === "history"}
            <div class="flex flex-wrap items-center gap-1.5 border-b p-4" role="group" aria-label={t('filter_requests')}>
              {#each [["all", "All"], ["delivered", "Delivered"], ["cancelled", "Cancelled"]] as [k, label] (k)}
                <Button type="button" size="sm" variant={statusFilter === k ? "default" : "secondary"} aria-pressed={statusFilter === k} onclick={() => (statusFilter = k as Filter)} class="h-9">
                  {label} ({formatNumber(counts[k as Filter] - (k === "all" ? counts.active : 0))})
                </Button>
              {/each}
            </div>
          {/if}
          <div class="border-b px-4 py-3">
            <SearchToolbar
              bind:value={searchQuery}
              placeholder="Search by tracking code, customer, phone, address, or driver..."
              compact
              resultCount={tabList.length}
              totalCount={baseTabList.length}
            />
          </div>
          {#if tab === "active"}
            <div class="p-4 pb-0"><ActiveMap requests={tabList} storeLabel={"Where your active deliveries are going"} /></div>
          {/if}
          <div class="p-4">
            {#if poller.loading}
              <div class="space-y-3" role="status" aria-label={t('loading_8')}>
                <div class="h-24 animate-pulse rounded-2xl bg-muted"></div>
                <div class="h-24 animate-pulse rounded-2xl bg-muted"></div>
              </div>
            {:else if tabList.length === 0}
              <div class="space-y-2 py-12 text-center">
                <Truck class="mx-auto h-9 w-9 text-muted-foreground/50" />
                {#if searchQuery.trim().length > 0}
                  <p class="text-sm font-bold">No deliveries match your search</p>
                  <p class="text-xs text-muted-foreground">Try a different tracking code, customer name, phone number, or address.</p>
                  <Button variant="outline" size="sm" onclick={() => (searchQuery = "")} class="cursor-pointer">Clear search</Button>
                {:else}
                  <p class="text-sm font-bold">
                    {tab === "active" ? "No active deliveries" : "Nothing in your history yet"}
                  </p>
                  <p class="text-xs text-muted-foreground">{"Send your first delivery from the “New delivery” tab."}</p>
                  <Button size="sm" onclick={() => (tab = "new")} class="gap-1.5"><Send class="h-4 w-4" />{"New delivery"}</Button>
                {/if}
              </div>
            {:else}
              <ul class="space-y-3">
                {#each tabList as req (req.id)}
                  <RequestCard {req} shopName={storeName} {money} oncancel={(r) => (cancelTarget = r)} />
                {/each}
              </ul>
            {/if}
          </div>
        </CardContent>
      </Card>
    {/if}
  {/if}
</div>


<ReviewDialog
  open={reviewOpen}
  busy={submitting}
  summary={reviewSummary}
  {estimate}
  {estimating}
  {money}
  onconfirm={book}
  oncancel={() => (reviewOpen = false)}
/>

<ResultDialog {result} {storeName} {money} onclose={() => (result = null)} />

<AddressBook bind:open={addressBookOpen} onuse={useAddress} />
<OrderPicker bind:open={orderPickerOpen} {money} onpick={useOrder} />

<ConfirmDialog
  open={cancelTarget !== null}
  tone="danger"
  busy={cancelling}
  title={'Cancel this delivery?'}
  confirmLabel={t('yes_cancel_request')}
  cancelLabel={t('keep_it')}
  onconfirm={confirmCancel}
  oncancel={() => (cancelTarget = null)}
>
  {#if cancelTarget}
    <p>
      {`Tracking #${cancelTarget.tracking_code} for ${cancelTarget.receiver_name} will be cancelled.`}
    </p>
  {/if}
</ConfirmDialog>
