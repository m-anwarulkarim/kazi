<script lang="ts">
  /**
   * Merchant "book an on-demand rider" page.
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
  import {
    AlertTriangle,
    Banknote,
    Bike,
    ChevronDown,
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
  import { errorCode, errorText, formatMoney, toNum, tr } from "../_lib/format";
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
  import NearbyBanner from "./_components/NearbyBanner.svelte";
  import RequestCard from "./_components/RequestCard.svelte";
  import {
    copy,
    isActive,
    km,
    otpMessage,
    smsLink,
    vehicleLabel,
    whatsappLink,
    type BookingResult,
    type FeeEstimate,
    type NearbyRiders,
    type RiderRequest,
  } from "./shared";

  type Filter = "all" | "active" | "delivered" | "cancelled";
  type FieldKey = "name" | "phone" | "dropoff" | "cod" | "weight";

  // ------------------------------------------------------------------ state

  const allowed = $derived(merchantStore.canAccess("book_rider"));
  const profile = $derived(merchantStore.profile);
  const storeName = $derived(profile?.name ?? "");

  let nearby = $state<NearbyRiders | null>(null);
  let nearbyFailed = $state(false);
  let requests = $state<RiderRequest[]>([]);
  let statusFilter = $state<Filter>("all");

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
            tr(
              `Rider confirmed for #${r.tracking_code}`,
              `#${r.tracking_code} এর জন্য রাইডার নিশ্চিত হয়েছে`,
            ),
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
        tr("Could not refresh riders", "রাইডারের তথ্য রিফ্রেশ করা যায়নি"),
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
  let category = $state("food");
  let weightKg = $state<number | null>(1);
  let paymentMethod = $state<"cod" | "prepaid">("cod");
  let codAmount = $state<number | null>(null);
  let isFragile = $state(false);
  let notes = $state("");
  let showMore = $state(false);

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

  const CATEGORIES: Array<[string, string, string]> = [
    ["food", "Food", "খাবার"],
    ["grocery", "Grocery", "গ্রোসারি"],
    ["medicine", "Medicine", "ওষুধ"],
    ["electronics", "Electronics", "ইলেকট্রনিক্স"],
    ["document", "Document", "ডকুমেন্ট"],
    ["clothing", "Clothing", "পোশাক"],
  ];

  const NOTE_CHIPS: Array<[string, string]> = [
    ["Hot food", "গরম খাবার"],
    ["Handle with care", "সাবধানে নেবেন"],
    ["Call before arriving", "আসার আগে ফোন দিন"],
    ["Wait at the gate", "গেটে অপেক্ষা করুন"],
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
            label: tr("Customer drop-off", "কাস্টমারের ড্রপ-অফ"),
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

  /** short summary shown on the collapsed "more options" toggle */
  const moreSummary = $derived(
    [
      category !== "food"
        ? tr(
            CATEGORIES.find((c) => c[0] === category)?.[1] ?? category,
            CATEGORIES.find((c) => c[0] === category)?.[2] ?? category,
          )
        : "",
      toNum(weightKg, 1) !== 1
        ? `${toNum(weightKg, 1)} ${tr("kg", "কেজি")}`
        : "",
      isFragile ? tr("Fragile", "ভঙ্গুর") : "",
      notes.trim() ? tr("Note", "নোট") : "",
    ].filter(Boolean),
  );

  // ------------------------------------------------------------------ helpers

  function focusField(id: string) {
    void tick().then(() => document.getElementById(id)?.focus());
  }

  function otpText(r: BookingResult): string {
    return r.delivery_otp
      ? otpMessage(storeName, r.delivery_otp, r.tracking_code)
      : "";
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
    const seq = ++estimateSeq; // any newer run (or a cleared drop-off) invalidates in-flight answers
    if (lat === null || lng === null || !(w > 0 && w <= 20)) {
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
      addressText = tr(
        `Dropped pin (${lat.toFixed(4)}, ${lng.toFixed(4)})`,
        `ম্যাপ পিন (${lat.toFixed(4)}, ${lng.toFixed(4)})`,
      );
    errors = { ...errors, dropoff: undefined };
  }

  function clearPin() {
    dropLat = null;
    dropLng = null;
    addressEdited = false;
  }

  function onMapClick(lat: number, lng: number) {
    if (!isInsideBangladesh(lat, lng)) {
      toast.error(
        tr(
          "Please pick a point inside Bangladesh",
          "বাংলাদেশের ভেতরের একটি স্থান বাছাই করুন",
        ),
      );
      return;
    }
    setDrop(lat, lng);
    toast.info(tr("Drop-off pin set", "ড্রপ-অফ পিন সেট হয়েছে"));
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
      toast.info(
        tr(
          "Pick the exact drop-off point for this address.",
          "এই ঠিকানার সঠিক ড্রপ-অফ পয়েন্ট বাছাই করুন।",
        ),
      );
    }
  }

  function onAddressInput() {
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
      e.name = tr("Enter the customer name", "কাস্টমারের নাম দিন");
    if (!normalizeBdPhone(receiverPhone))
      e.phone = tr(
        "Enter a valid mobile number (e.g. 017XXXXXXXX)",
        "সঠিক মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)",
      );
    if (!addressText.trim())
      e.dropoff = tr("Enter the delivery address", "ডেলিভারি ঠিকানা দিন");
    else if (
      dropLat === null ||
      dropLng === null ||
      !isInsideBangladesh(dropLat, dropLng)
    )
      e.dropoff = tr(
        "Choose a suggestion or tap the map to set the exact drop-off point",
        "একটি সাজেশন বাছুন অথবা ম্যাপে ট্যাপ করে সঠিক ড্রপ-অফ পয়েন্ট দিন",
      );
    const cod = toNum(codAmount, 0);
    if (paymentMethod === "cod") {
      if (cod <= 0)
        e.cod = tr(
          "Enter the amount to collect, or choose Prepaid",
          "সংগ্রহের পরিমাণ দিন, অথবা প্রিপেইড বাছুন",
        );
      else if (cod > 1_000_000)
        e.cod = tr("Enter a valid amount", "সঠিক পরিমাণ দিন");
    }
    const w = toNum(weightKg, 0);
    if (!(w > 0 && w <= 20)) {
      e.weight = tr(
        "Weight must be 0.5–20 kg",
        "ওজন ০.৫–২০ কেজির মধ্যে হতে হবে",
      );
      showMore = true;
    }
    errors = e;
    const first = (
      ["name", "phone", "dropoff", "cod", "weight"] as FieldKey[]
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
    const by = (en: string, bn: string) => msg || tr(en, bn);
    formError = "";
    switch (code) {
      case "invalid_coordinates":
        errors = {
          ...errors,
          dropoff: by(
            "Pick the customer location on the map inside Bangladesh",
            "বাংলাদেশের ভেতরে ম্যাপে কাস্টমারের লোকেশন বাছাই করুন",
          ),
        };
        focusField("br-dropoff");
        break;
      case "invalid_phone":
        errors = {
          ...errors,
          phone: by(
            "Enter a valid mobile number (e.g. 017XXXXXXXX)",
            "সঠিক মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)",
          ),
        };
        focusField("br-phone");
        break;
      case "receiver_required":
        errors = {
          ...errors,
          name: by(
            "Customer name and delivery address are required",
            "কাস্টমারের নাম ও ডেলিভারি ঠিকানা আবশ্যক",
          ),
        };
        focusField("br-name");
        break;
      case "invalid_cod":
        errors = {
          ...errors,
          cod: by(
            "Invalid cash-on-delivery amount",
            "ক্যাশ অন ডেলিভারির পরিমাণ সঠিক নয়",
          ),
        };
        focusField("br-cod");
        break;
      case "invalid_weight":
        showMore = true;
        errors = {
          ...errors,
          weight: by("Invalid parcel weight", "পার্সেলের ওজন সঠিক নয়"),
        };
        focusField("br-weight");
        break;
      case "address_required":
        formError = by(
          "Your store has no saved address. Add it in Settings or contact support.",
          "আপনার স্টোরের ঠিকানা সেভ করা নেই। সেটিংসে ঠিকানা দিন অথবা সাপোর্টে যোগাযোগ করুন।",
        );
        break;
      case "invalid_payment_method":
        formError = by(
          "This payment method is not supported. Choose cash on delivery or prepaid.",
          "এই পেমেন্ট পদ্ধতি সমর্থিত নয়। ক্যাশ অন ডেলিভারি বা প্রিপেইড বাছুন।",
        );
        break;
      case "staff_forbidden":
        formError = by(
          "Your staff role cannot book paid riders. Ask the owner or a manager.",
          "আপনার স্টাফ ভূমিকায় রাইডার বুক করা যাবে না। মালিক বা ম্যানেজারকে বলুন।",
        );
        break;
      case "merchant_required":
      case "no_merchant":
        formError = by(
          "No store is linked to this account.",
          "এই অ্যাকাউন্টে কোনো স্টোর যুক্ত নেই।",
        );
        break;
      default:
        formError =
          err instanceof ApiError && err.status === 0
            ? errorText(err, "")
            : by(
                "Could not book a rider right now. Please try again.",
                "এখন রাইডার বুক করা যায়নি। আবার চেষ্টা করুন।",
              );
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
      const phone = normalizeBdPhone(receiverPhone) as string;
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
      });
      if (res.data) {
        reviewOpen = false;
        result = {
          ...res.data,
          receiver: receiverName.trim(),
          receiver_phone: phone,
          dropoff: addressText.trim(),
        };
        receiverName = "";
        receiverPhone = "";
        addressText = "";
        clearPin();
        codAmount = null;
        notes = "";
        isFragile = false;
        weightKg = 1;
        category = "food";
        preferredDriverId = null;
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
        tr("Rider request cancelled", "রাইডার রিকোয়েস্ট বাতিল করা হয়েছে"),
      );
      cancelTarget = null;
      void poller.refresh(true);
    } catch (e) {
      toast.error(
        errorText(
          e,
          tr("Could not cancel the request", "রিকোয়েস্ট বাতিল করা যায়নি"),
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
    poller.start();
    return () => {
      poller.stop();
      release();
      releaseSound();
      if (searchTimer) clearTimeout(searchTimer);
      searchAbort?.abort();
    };
  });

  const inputCls =
    "w-full min-h-11 px-3 rounded-xl border bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30";
  const labelCls = "text-xs font-bold text-slate-600 block mb-1";
</script>

<svelte:head>
  <title
    >{tr(
      "Book a rider | KAZI Merchant",
      "রাইডার বুক করুন | KAZI Merchant",
    )}</title
  >
</svelte:head>

<div class="max-w-7xl mx-auto space-y-5 pb-10">
  <div
    class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-200/80"
  >
    <div>
      <h1
        class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5"
      >
        <Bike class="w-7 h-7 text-[#5B4DFF]" aria-hidden="true" />
        {tr("Book an on-demand KAZI rider", "অন-ডিমান্ড KAZI রাইডার বুক করুন")}
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        {tr(
          "For phone, WhatsApp or walk-in orders: call a KAZI rider straight from your store.",
          "ফোন, হোয়াটসঅ্যাপ বা অফলাইন অর্ডারের জন্য সরাসরি আপনার স্টোর থেকে KAZI রাইডার ডাকুন।",
        )}
      </p>
    </div>
    <div class="flex items-center gap-2 flex-wrap">
      <LiveIndicator
        failed={poller.failed}
        hidden={poller.hidden}
        lastUpdated={poller.lastUpdated}
        errorMessage={poller.errorMessage}
        onretry={() => poller.refresh(true)}
      />
      <Button
        variant="outline"
        onclick={() => poller.refresh(true)}
        disabled={poller.refreshing}
        class="rounded-xl min-h-10 text-xs font-bold cursor-pointer gap-1.5"
        aria-label={tr("Refresh", "রিফ্রেশ")}
      >
        <RefreshCw class="w-4 h-4 {poller.refreshing ? 'animate-spin' : ''}" />
        <span class="hidden sm:inline">{tr("Refresh", "রিফ্রেশ")}</span>
      </Button>
    </div>
  </div>

  {#if !allowed}
    <div
      class="p-8 rounded-3xl bg-white border border-amber-200 text-center space-y-2"
      role="alert"
    >
      <AlertTriangle class="w-9 h-9 text-amber-500 mx-auto" />
      <p class="text-sm font-black text-slate-900">
        {tr(
          "Your role cannot book riders",
          "আপনার ভূমিকায় রাইডার বুক করা যায় না",
        )}
      </p>
      <p class="text-xs text-slate-500">
        {tr(
          "Ask the store owner or a manager.",
          "স্টোরের মালিক বা ম্যানেজারকে বলুন।",
        )}
      </p>
    </div>
  {:else}
    <NearbyBanner
      {nearby}
      failed={nearbyFailed}
      loading={poller.loading}
      bind:selectedRiderId={preferredDriverId}
    />

    {#if counts.active > 0}
      <a
        href="#br-requests"
        class="lg:hidden flex items-center justify-between gap-2 px-4 min-h-11 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/20 text-xs font-bold text-[#5B4DFF]"
      >
        <span class="inline-flex items-center gap-2"
          ><Package class="w-4 h-4" aria-hidden="true" />{tr(
            `${counts.active} active rider requests`,
            `${formatNumber(counts.active)}টি চলমান রাইডার রিকোয়েস্ট`,
          )}</span
        >
        <ChevronDown class="w-4 h-4" aria-hidden="true" />
      </a>
    {/if}

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Booking form -->
      <form
        class="lg:col-span-6 xl:col-span-5 rounded-3xl border border-slate-200/80 bg-white shadow-xs p-5 space-y-4 text-xs"
        onsubmit={(e) => {
          e.preventDefault();
          review();
        }}
        novalidate
      >
        <div class="flex items-start justify-between gap-3">
          <h2 class="text-sm font-black flex items-center gap-2">
            <Send class="w-4 h-4 text-[#5B4DFF]" aria-hidden="true" />{tr(
              "New rider request",
              "নতুন রাইডার রিকোয়েস্ট",
            )}
          </h2>
          <div
            class="flex items-center gap-1.5 text-[11px] text-slate-500 min-w-0"
            title={profile?.address || ""}
          >
            <Store
              class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0"
              aria-hidden="true"
            />
            <span class="truncate"
              ><b class="text-slate-700">{tr("Pickup", "পিকআপ")}:</b>
              {profile?.name || tr("Your store", "আপনার স্টোর")}</span
            >
          </div>
        </div>

        {#if formError}
          <div
            class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-rose-700 font-semibold flex items-start gap-2"
            role="alert"
          >
            <AlertTriangle
              class="w-4 h-4 shrink-0 mt-0.5"
              aria-hidden="true"
            />{formError}
          </div>
        {/if}

        {#if recentCustomers.length > 0}
          <div>
            <p
              class="text-[11px] font-bold text-slate-500 mb-1.5 flex items-center gap-1"
            >
              <History class="w-3.5 h-3.5" aria-hidden="true" />{tr(
                "Previous customers",
                "আগের কাস্টমার",
              )}
            </p>
            <div class="flex flex-wrap gap-1.5">
              {#each recentCustomers as c (c.id)}
                <button
                  type="button"
                  onclick={() => useCustomer(c)}
                  class="px-3 min-h-10 rounded-full text-[11px] font-bold bg-slate-100 hover:bg-[#5B4DFF]/15 text-slate-700 hover:text-[#5B4DFF] cursor-pointer max-w-full truncate"
                  title={c.dropoff_address}
                >
                  {c.receiver_name} · {c.receiver_phone}
                </button>
              {/each}
            </div>
          </div>
        {/if}

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div>
            <label for="br-name" class={labelCls}
              >{tr("Customer name", "কাস্টমারের নাম")}
              <span class="text-rose-500" aria-hidden="true">*</span></label
            >
            <input
              id="br-name"
              bind:value={receiverName}
              oninput={() => (errors = { ...errors, name: undefined })}
              autocomplete="off"
              aria-required="true"
              aria-invalid={errors.name ? "true" : undefined}
              aria-describedby={errors.name ? "br-name-err" : undefined}
              placeholder={tr("e.g. Rafi Ahmed", "যেমন: রাফি আহমেদ")}
              class="{inputCls} {errors.name
                ? 'border-rose-400 bg-rose-50/40'
                : 'border-slate-200'}"
            />
            {#if errors.name}<p
                id="br-name-err"
                class="text-[11px] font-semibold text-rose-600 mt-1"
              >
                {errors.name}
              </p>{/if}
          </div>
          <div>
            <label for="br-phone" class={labelCls}
              >{tr("Customer phone", "কাস্টমারের ফোন")}
              <span class="text-rose-500" aria-hidden="true">*</span></label
            >
            <input
              id="br-phone"
              type="tel"
              inputmode="tel"
              bind:value={receiverPhone}
              oninput={() => (errors = { ...errors, phone: undefined })}
              autocomplete="off"
              aria-required="true"
              aria-invalid={errors.phone ? "true" : undefined}
              aria-describedby={errors.phone ? "br-phone-err" : undefined}
              placeholder="017XXXXXXXX"
              class="{inputCls} {errors.phone
                ? 'border-rose-400 bg-rose-50/40'
                : 'border-slate-200'}"
            />
            {#if errors.phone}<p
                id="br-phone-err"
                class="text-[11px] font-semibold text-rose-600 mt-1"
              >
                {errors.phone}
              </p>{/if}
          </div>
        </div>

        <!-- Address + map together -->
        <div class="relative">
          <label for="br-dropoff" class={labelCls}
            >{tr("Delivery address", "ডেলিভারি ঠিকানা")}
            <span class="text-rose-500" aria-hidden="true">*</span></label
          >
          <input
            id="br-dropoff"
            role="combobox"
            aria-expanded={suggOpen && suggestions.length > 0}
            aria-controls="br-dropoff-list"
            aria-autocomplete="list"
            aria-activedescendant={suggOpen && suggActive >= 0
              ? `br-dropoff-opt-${suggActive}`
              : undefined}
            aria-required="true"
            aria-invalid={errors.dropoff ? "true" : undefined}
            aria-describedby="br-dropoff-hint"
            bind:value={addressText}
            oninput={onAddressInput}
            onkeydown={onAddressKey}
            onblur={() => setTimeout(() => (suggOpen = false), 150)}
            autocomplete="off"
            placeholder={tr(
              "Type the area / road, then pick a suggestion",
              "এলাকা / রোড লিখে সাজেশন বাছুন",
            )}
            class="{inputCls} {errors.dropoff
              ? 'border-rose-400 bg-rose-50/40'
              : 'border-slate-200'}"
          />
          {#if searching}<Loader2
              class="w-4 h-4 animate-spin text-slate-400 absolute right-3 top-9"
              aria-hidden="true"
            />{/if}
          {#if suggOpen && suggestions.length > 0}
            <ul
              id="br-dropoff-list"
              role="listbox"
              class="absolute z-20 left-0 right-0 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-lg"
            >
              {#each suggestions as s, i (s.display_name + i)}
                <li
                  id="br-dropoff-opt-{i}"
                  role="option"
                  aria-selected={suggActive === i}
                  class="px-3 py-2.5 cursor-pointer text-xs {suggActive === i
                    ? 'bg-[#5B4DFF]/10'
                    : 'hover:bg-slate-50'}"
                  onmousedown={(e) => {
                    e.preventDefault();
                    pickSuggestion(s);
                  }}
                >
                  <span class="flex items-center gap-1.5"
                    ><MapPin
                      class="w-3.5 h-3.5 text-slate-400 shrink-0"
                      aria-hidden="true"
                    /><span class="line-clamp-2">{s.display_name}</span></span
                  >
                </li>
              {/each}
            </ul>
          {/if}

          <div
            class="flex flex-wrap gap-1.5 mt-2"
            role="group"
            aria-label={tr("Quick areas", "দ্রুত এলাকা")}
          >
            {#each AREA_PRESETS as a (a.en)}
              <button
                type="button"
                onclick={() =>
                  setDrop(a.lat, a.lng, presetText(a, i18n.isBangla))}
                class="px-3 min-h-9 rounded-full text-[11px] font-bold bg-slate-100 hover:bg-[#5B4DFF]/15 text-slate-700 hover:text-[#5B4DFF] cursor-pointer"
              >
                {i18n.isBangla ? a.bn : a.en}
              </button>
            {/each}
          </div>

          <div class="mt-3 rounded-2xl overflow-hidden border border-slate-200">
            <LeafletMap
              zoom={12}
              {markers}
              fitBounds={dropSet}
              height="h-48"
              {onMapClick}
            />
          </div>

          <div
            id="br-dropoff-hint"
            class="text-[11px] mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 {dropSet
              ? 'text-emerald-700 font-semibold'
              : 'text-slate-500'}"
          >
            {#if dropSet}
              <span class="inline-flex items-center gap-1"
                ><CheckCircle2 class="w-3.5 h-3.5" aria-hidden="true" />{tr(
                  "Drop-off pin set",
                  "ড্রপ-অফ পিন সেট হয়েছে",
                )}</span
              >
              <button
                type="button"
                onclick={clearPin}
                class="inline-flex items-center gap-1 text-slate-500 hover:text-rose-600 font-semibold cursor-pointer min-h-8"
              >
                <X class="w-3 h-3" aria-hidden="true" />{tr(
                  "Remove pin",
                  "পিন সরান",
                )}
              </button>
            {:else}
              {tr(
                "Pick a suggestion, an area above, or tap the map to set the exact point.",
                "সাজেশন, ওপরের এলাকা অথবা ম্যাপে ট্যাপ করে সঠিক পয়েন্ট দিন।",
              )}
            {/if}
          </div>
          {#if addressEdited}
            <p
              class="text-[11px] font-semibold text-amber-700 mt-1 flex items-start gap-1.5"
              role="status"
            >
              <AlertTriangle
                class="w-3.5 h-3.5 shrink-0 mt-px"
                aria-hidden="true"
              />
              {tr(
                "You changed the address, but the pin is still at the old spot. Pick a new suggestion or move the pin if needed.",
                "ঠিকানা বদলেছে, কিন্তু পিন আগের জায়গাতেই আছে। দরকার হলে নতুন সাজেশন বাছুন বা ম্যাপে পিন সরান।",
              )}
            </p>
          {/if}
          {#if errors.dropoff}<p
              class="text-[11px] font-semibold text-rose-600 mt-1"
              role="alert"
            >
              {errors.dropoff}
            </p>{/if}
        </div>

        <!-- Payment -->
        <fieldset class="space-y-2">
          <legend class="text-[11px] font-bold text-slate-500 mb-1"
            >{tr("Payment", "পেমেন্ট পদ্ধতি")}</legend
          >
          <div class="grid grid-cols-2 gap-2">
            <button
              type="button"
              aria-pressed={paymentMethod === "cod"}
              onclick={() => {
                paymentMethod = "cod";
                focusField("br-cod");
              }}
              class="flex items-center justify-center gap-1.5 min-h-11 px-3 rounded-xl border text-[11px] font-bold cursor-pointer {paymentMethod ===
              'cod'
                ? 'bg-amber-50 border-amber-400 text-amber-900'
                : 'bg-white border-slate-200 text-slate-600'}"
            >
              <Banknote class="w-4 h-4" aria-hidden="true" />{tr(
                "Cash on delivery",
                "ক্যাশ অন ডেলিভারি",
              )}
            </button>
            <button
              type="button"
              aria-pressed={paymentMethod === "prepaid"}
              onclick={() => {
                paymentMethod = "prepaid";
                codAmount = null;
                errors = { ...errors, cod: undefined };
              }}
              class="flex items-center justify-center gap-1.5 min-h-11 px-3 rounded-xl border text-[11px] font-bold cursor-pointer {paymentMethod ===
              'prepaid'
                ? 'bg-emerald-50 border-emerald-400 text-emerald-900'
                : 'bg-white border-slate-200 text-slate-600'}"
            >
              <CreditCard class="w-4 h-4" aria-hidden="true" />{tr(
                "Prepaid",
                "প্রিপেইড",
              )}
            </button>
          </div>
          {#if paymentMethod === "cod"}
            <div>
              <label for="br-cod" class="{labelCls} text-amber-700"
                >{tr(
                  "Cash the rider collects from the customer (৳)",
                  "রাইডার কাস্টমারের কাছ থেকে যত টাকা নেবে (৳)",
                )}
                <span class="text-rose-500" aria-hidden="true">*</span></label
              >
              <input
                id="br-cod"
                type="number"
                min="1"
                step="1"
                inputmode="decimal"
                bind:value={codAmount}
                oninput={() => (errors = { ...errors, cod: undefined })}
                placeholder={tr("e.g. 850", "যেমন: ৮৫০")}
                aria-required="true"
                aria-invalid={errors.cod ? "true" : undefined}
                class="{inputCls} font-mono font-bold {errors.cod
                  ? 'border-rose-400 bg-rose-50/40'
                  : 'border-amber-300 bg-amber-50/40'}"
              />
              {#if errors.cod}<p
                  class="text-[11px] font-semibold text-rose-600 mt-1"
                  role="alert"
                >
                  {errors.cod}
                </p>{/if}
            </div>
          {:else}
            <p class="text-[11px] text-emerald-700 font-semibold">
              {tr(
                "The customer has already paid — the rider will not collect any cash.",
                "কাস্টমার আগেই পরিশোধ করেছেন — রাইডার কোনো টাকা নেবে না।",
              )}
            </p>
          {/if}
        </fieldset>

        <!-- More options -->
        <div class="rounded-2xl border border-slate-200">
          <button
            type="button"
            onclick={() => (showMore = !showMore)}
            aria-expanded={showMore}
            aria-controls="br-more"
            class="w-full min-h-11 px-3.5 flex items-center justify-between gap-2 text-left cursor-pointer"
          >
            <span class="font-bold text-slate-700"
              >{tr("More options", "অতিরিক্ত অপশন")}
              <span class="font-semibold text-slate-400"
                >· {moreSummary.length > 0
                  ? moreSummary.join(", ")
                  : tr("type, weight, note", "ধরন, ওজন, নোট")}</span
              >
            </span>
            <ChevronDown
              class="w-4 h-4 text-slate-500 transition-transform {showMore
                ? 'rotate-180'
                : ''}"
              aria-hidden="true"
            />
          </button>
          {#if showMore}
            <div
              id="br-more"
              class="px-3.5 pb-3.5 space-y-3 border-t border-slate-100 pt-3"
            >
              <div class="grid grid-cols-2 gap-2.5">
                <div>
                  <label for="br-cat" class={labelCls}
                    >{tr("Type", "ধরন")}</label
                  >
                  <select
                    id="br-cat"
                    bind:value={category}
                    class="{inputCls} border-slate-200 bg-white px-2"
                  >
                    {#each CATEGORIES as [v, en, bn] (v)}<option value={v}
                        >{tr(en, bn)}</option
                      >{/each}
                  </select>
                </div>
                <div>
                  <label for="br-weight" class={labelCls}
                    >{tr("Weight (kg)", "ওজন (কেজি)")}</label
                  >
                  <input
                    id="br-weight"
                    type="number"
                    step="0.5"
                    min="0.5"
                    max="20"
                    inputmode="decimal"
                    bind:value={weightKg}
                    oninput={() => (errors = { ...errors, weight: undefined })}
                    aria-invalid={errors.weight ? "true" : undefined}
                    class="{inputCls} {errors.weight
                      ? 'border-rose-400'
                      : 'border-slate-200'} px-2"
                  />
                </div>
              </div>
              {#if errors.weight}<p
                  class="text-[11px] font-semibold text-rose-600 -mt-1"
                  role="alert"
                >
                  {errors.weight}
                </p>{/if}

              <label
                class="flex items-center gap-2.5 p-3 rounded-xl bg-amber-50 border border-amber-200 cursor-pointer min-h-11"
              >
                <input
                  type="checkbox"
                  bind:checked={isFragile}
                  class="w-5 h-5 accent-amber-600"
                />
                <AlertTriangle
                  class="w-4 h-4 text-amber-600"
                  aria-hidden="true"
                />
                <span class="font-bold text-amber-900"
                  >{tr(
                    "Fragile / liquid — extra care",
                    "ভঙ্গুর / লিকুইড — বিশেষ সুরক্ষা",
                  )}</span
                >
              </label>

              <div>
                <label for="br-notes" class={labelCls}
                  >{tr(
                    "Note for the rider (optional)",
                    "রাইডারের জন্য নির্দেশনা (ঐচ্ছিক)",
                  )}</label
                >
                <input
                  id="br-notes"
                  bind:value={notes}
                  maxlength="500"
                  class="{inputCls} border-slate-200"
                  placeholder={tr(
                    "e.g. hot food, handle carefully",
                    "যেমন: গরম খাবার, সাবধানে নেবেন",
                  )}
                />
                <div class="flex flex-wrap gap-1.5 mt-2">
                  {#each NOTE_CHIPS as [en, bn] (en)}
                    <button
                      type="button"
                      onclick={() => addNote(tr(en, bn))}
                      class="px-3 min-h-9 rounded-full text-[11px] font-bold bg-slate-100 hover:bg-[#5B4DFF]/15 text-slate-700 hover:text-[#5B4DFF] cursor-pointer"
                    >
                      + {tr(en, bn)}
                    </button>
                  {/each}
                </div>
              </div>
            </div>
          {/if}
        </div>

        <!-- Fee preview -->
        <div
          class="p-3.5 rounded-2xl bg-[#5B4DFF]/5 border border-[#5B4DFF]/20 flex items-start gap-2.5"
          aria-live="polite"
        >
          <Navigation
            class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5"
            aria-hidden="true"
          />
          <div class="min-w-0 flex-1">
            {#if !dropSet}
              <p class="text-[11px] text-slate-600">
                {tr(
                  "Set the drop-off to see the delivery fee before you book.",
                  "বুক করার আগে ডেলিভারি ফি দেখতে ড্রপ-অফ পয়েন্ট দিন।",
                )}
              </p>
            {:else if estimating}
              <p
                class="text-[11px] text-slate-600 inline-flex items-center gap-1.5"
              >
                <Loader2
                  class="w-3.5 h-3.5 animate-spin"
                  aria-hidden="true"
                />{tr(
                  "Calculating the delivery fee…",
                  "ডেলিভারি ফি হিসাব হচ্ছে…",
                )}
              </p>
            {:else if estimate}
              <p class="text-[11px] font-bold text-slate-500">
                {tr("Delivery fee", "ডেলিভারি ফি")}
              </p>
              <p class="text-lg font-black font-mono text-slate-900">
                {formatMoney(estimate.delivery_fee_bdt)}
                <span
                  class="text-[11px] font-semibold text-slate-500 font-sans"
                >
                  · {km(
                    toNum(estimate.distance_km),
                  )}{#if toNum(estimate.duration_min) > 0}
                    · ~{tr(
                      `${estimate.duration_min} min`,
                      `${formatNumber(estimate.duration_min)} মি.`,
                    )}{/if}
                </span>
              </p>
              <p class="text-[10px] text-slate-500">
                {tr(
                  "Calculated by KAZI from the real distance.",
                  "আসল দূরত্ব ধরে KAZI হিসাব করেছে।",
                )}
              </p>
            {:else if estimateFailed}
              <p class="text-[11px] text-slate-600">
                {tr(
                  "The fee could not be previewed right now — it will be shown right after you book.",
                  "এখন ফি আগে দেখানো যাচ্ছে না — বুক করার পরপরই দেখানো হবে।",
                )}
              </p>
            {/if}
          </div>
        </div>

        <!-- Sticky on phones so the main action is always reachable -->
        <div
          class="sticky bottom-2 z-10 -mx-2 px-2 py-2 rounded-2xl bg-white/90 backdrop-blur lg:static lg:mx-0 lg:p-0 lg:bg-transparent lg:backdrop-blur-none"
        >
          <Button
            type="submit"
            disabled={submitting}
            class="w-full min-h-12 rounded-2xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-black text-sm cursor-pointer shadow-sm"
          >
            {#if submitting}
              <Loader2 class="w-4 h-4 mr-1.5 animate-spin" />{tr(
                "Finding a rider…",
                "রাইডার খোঁজা হচ্ছে…",
              )}
            {:else}
              <Bike class="w-4 h-4 mr-1.5" />{tr(
                "Review & book rider",
                "রিভিউ করে রাইডার বুক করুন",
              )}
            {/if}
          </Button>
        </div>
      </form>

      <!-- Requests -->
      <section
        id="br-requests"
        class="lg:col-span-6 xl:col-span-7 rounded-3xl border border-slate-200/80 bg-white shadow-xs scroll-mt-4"
      >
        <div class="p-5 border-b border-slate-100 space-y-3">
          <h2 class="text-sm font-black flex items-center gap-2">
            <Package class="w-4 h-4 text-[#5B4DFF]" aria-hidden="true" />{tr(
              `Your rider requests (${requests.length})`,
              `আপনার রাইডার রিকোয়েস্ট (${formatNumber(requests.length)})`,
            )}
          </h2>
          <div
            class="flex items-center gap-1.5 flex-wrap"
            role="group"
            aria-label={tr("Filter requests", "রিকোয়েস্ট ফিল্টার")}
          >
            {#each [["all", "All", "সব"], ["active", "Active", "চলমান"], ["delivered", "Done", "সম্পন্ন"], ["cancelled", "Cancelled", "বাতিল"]] as [k, en, bn] (k)}
              <button
                type="button"
                aria-pressed={statusFilter === k}
                onclick={() => (statusFilter = k as Filter)}
                class="px-3.5 min-h-10 rounded-xl text-[11px] font-bold cursor-pointer {statusFilter ===
                k
                  ? 'bg-[#5B4DFF] text-white'
                  : 'bg-slate-100 text-slate-600 hover:bg-slate-200/80'}"
              >
                {tr(en, bn)} ({formatNumber(counts[k as Filter])})
              </button>
            {/each}
          </div>
        </div>

        <div class="p-4">
          {#if poller.loading}
            <div
              class="space-y-3"
              role="status"
              aria-label={tr("Loading", "লোড হচ্ছে")}
            >
              <div class="h-24 rounded-2xl bg-slate-100 animate-pulse"></div>
              <div class="h-24 rounded-2xl bg-slate-100 animate-pulse"></div>
            </div>
          {:else if requests.length === 0}
            <div class="py-10 text-center space-y-2">
              <Bike class="w-9 h-9 text-slate-300 mx-auto" />
              <p class="text-xs font-bold text-slate-600">
                {tr("No rider booked yet", "এখনো কোনো রাইডার বুক করা হয়নি")}
              </p>
              <p class="text-[11px] text-slate-400">
                {tr(
                  "Fill in the form to call your first rider.",
                  "ফর্ম পূরণ করে প্রথম রাইডার ডাকুন।",
                )}
              </p>
            </div>
          {:else if filtered.length === 0}
            <div class="py-10 text-center space-y-2">
              <Package class="w-8 h-8 text-slate-300 mx-auto" />
              <p class="text-xs font-bold text-slate-600">
                {tr(
                  "No requests in this filter",
                  "এই ফিল্টারে কোনো রিকোয়েস্ট নেই",
                )}
              </p>
              <button
                type="button"
                onclick={() => (statusFilter = "all")}
                class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer min-h-10"
                >{tr("Show all", "সব দেখুন")}</button
              >
            </div>
          {:else}
            <ul class="space-y-3">
              {#each filtered as req (req.id)}
                <RequestCard
                  {req}
                  shopName={storeName}
                  oncancel={(r) => (cancelTarget = r)}
                />
              {/each}
            </ul>
          {/if}
        </div>
      </section>
    </div>
  {/if}
</div>

<!-- Review before booking: a paid rider is called, so show everything once more -->
<ConfirmDialog
  open={reviewOpen}
  tone="info"
  busy={submitting}
  title={tr("Review and book", "রিভিউ করে বুক করুন")}
  confirmLabel={tr("Book KAZI rider", "রাইডার বুক করুন")}
  cancelLabel={tr("Edit", "এডিট করুন")}
  onconfirm={book}
  oncancel={() => (reviewOpen = false)}
>
  <dl
    class="rounded-xl border border-slate-200 divide-y divide-slate-100 text-xs"
  >
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">{tr("Pickup", "পিকআপ")}</dt>
      <dd class="font-bold text-slate-900 text-right">
        {profile?.name || tr("Your store", "আপনার স্টোর")}
      </dd>
    </div>
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">{tr("Customer", "কাস্টমার")}</dt>
      <dd class="font-bold text-slate-900 text-right">
        {receiverName.trim()} · {receiverPhone.trim()}
      </dd>
    </div>
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">{tr("Drop-off", "ড্রপ-অফ")}</dt>
      <dd class="font-bold text-slate-900 text-right">
        {addressText.trim()}
        {#if addressEdited}<span
            class="block text-[11px] font-semibold text-amber-700"
            >{tr(
              "Check that the pin matches this address.",
              "পিনটি এই ঠিকানার সঙ্গে মিলছে কি না দেখে নিন।",
            )}</span
          >{/if}
      </dd>
    </div>
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">{tr("Payment", "পেমেন্ট")}</dt>
      <dd
        class="font-bold text-right {paymentMethod === 'cod'
          ? 'text-amber-800'
          : 'text-emerald-700'}"
      >
        {#if paymentMethod === "cod"}{tr("Rider collects", "রাইডার নেবে")}
          {formatMoney(toNum(codAmount, 0))}{:else}{tr(
            "Prepaid — no cash",
            "প্রিপেইড — নগদ নেই",
          )}{/if}
      </dd>
    </div>
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">{tr("Parcel", "পার্সেল")}</dt>
      <dd class="font-bold text-slate-900 text-right">
        {tr(
          CATEGORIES.find((c) => c[0] === category)?.[1] ?? category,
          CATEGORIES.find((c) => c[0] === category)?.[2] ?? category,
        )} · {toNum(weightKg, 1)}
        {tr("kg", "কেজি")}{#if isFragile}
          · {tr("Fragile", "ভঙ্গুর")}{/if}
      </dd>
    </div>
    {#if notes.trim()}
      <div class="flex justify-between gap-3 p-3">
        <dt class="text-slate-500 shrink-0">{tr("Note", "নোট")}</dt>
        <dd class="font-semibold text-slate-700 text-right">{notes.trim()}</dd>
      </div>
    {/if}
    <div class="flex justify-between gap-3 p-3">
      <dt class="text-slate-500 shrink-0">
        {tr("Assigned rider", "রাইডার নির্ধারণ")}
      </dt>
      <dd class="font-bold text-slate-900 text-right">
        {#if preferredDriverId}
          {@const sel = nearby?.riders?.find((r) => r.id === preferredDriverId)}
          <span class="text-emerald-700 font-bold"
            >{sel?.name || "Rider"} ({vehicleLabel(
              sel?.vehicle_type || "bike",
            )})</span
          >
        {:else}
          <span class="text-[#5B4DFF] font-bold"
            >{tr(
              "Nearest online rider (Auto)",
              "নিকটস্থ অনলাইন রাইডার (স্বয়ংক্রিয়)",
            )}</span
          >
        {/if}
      </dd>
    </div>
    <div class="flex justify-between gap-3 p-3 bg-[#5B4DFF]/5">
      <dt class="text-slate-600 font-bold shrink-0">
        {tr("Delivery fee", "ডেলিভারি ফি")}
      </dt>
      <dd class="font-black font-mono text-slate-900 text-right">
        {#if estimate}
          {formatMoney(estimate.delivery_fee_bdt)}<span
            class="font-sans font-semibold text-slate-500"
          >
            · {km(toNum(estimate.distance_km))}</span
          >
        {:else if estimating}
          {tr("Calculating…", "হিসাব হচ্ছে…")}
        {:else}
          <span class="font-sans font-semibold text-slate-500"
            >{tr("Shown after booking", "বুক করার পরে দেখানো হবে")}</span
          >
        {/if}
      </dd>
    </div>
  </dl>
  <p class="text-[11px] text-slate-500">
    {tr(
      "The nearest online rider is assigned right away after you confirm.",
      "কনফার্ম করলেই কাছের অনলাইন রাইডারকে সঙ্গে সঙ্গে নির্ধারণ করা হবে।",
    )}
  </p>
</ConfirmDialog>

<!-- Booking success: copyable tracking code, PIN and OTP (never the rider phone) -->
<ConfirmDialog
  open={result !== null}
  tone="info"
  title={result?.assigned
    ? tr("Rider confirmed!", "রাইডার নিশ্চিত হয়েছে!")
    : tr("Rider request created", "রাইডার রিকোয়েস্ট তৈরি হয়েছে")}
  confirmLabel={tr("Done", "ঠিক আছে")}
  cancelLabel={tr("Close", "বন্ধ করুন")}
  onconfirm={() => (result = null)}
  oncancel={() => (result = null)}
>
  {#if result}
    {@const r = result}
    <p class="text-xs text-slate-600">
      {#if r.assigned && r.driver}
        {tr(
          `${r.driver.full_name ?? "A rider"}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ""} ${r.driver.vehicle_number})` : ""} is heading to your store.`,
          `${r.driver.full_name ?? "একজন রাইডার"}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ""} ${r.driver.vehicle_number})` : ""} আপনার স্টোরে আসছেন।`,
        )}
      {:else}
        {tr(
          "No rider accepted yet — nearby riders are being notified. You will see the rider here once assigned.",
          "এখনো কোনো রাইডার নেননি — কাছের রাইডারদের জানানো হচ্ছে। রাইডার নির্ধারিত হলে এখানে দেখতে পাবেন।",
        )}
      {/if}
    </p>

    <div
      class="rounded-xl border border-slate-200 divide-y divide-slate-100 text-xs"
    >
      <div class="flex items-center justify-between gap-2 p-3">
        <div class="min-w-0">
          <div class="text-[10px] font-bold text-slate-500 uppercase">
            {tr("Tracking code", "ট্র্যাকিং কোড")}
          </div>
          <div class="font-mono font-black text-sm text-[#5B4DFF] break-all">
            {r.tracking_code}
          </div>
        </div>
        <button
          type="button"
          data-autofocus
          onclick={() =>
            copy(r.tracking_code, tr("Tracking code", "ট্র্যাকিং কোড"))}
          class="w-11 h-11 shrink-0 rounded-xl border border-slate-200 hover:bg-slate-50 flex items-center justify-center cursor-pointer"
          aria-label={tr("Copy tracking code", "ট্র্যাকিং কোড কপি করুন")}
        >
          <Copy class="w-4 h-4" />
        </button>
      </div>
      {#if r.pickup_pin}
        <div class="flex items-center justify-between gap-2 p-3 bg-amber-50/50">
          <div>
            <div class="text-[10px] font-bold text-amber-800 uppercase">
              {tr("Pickup PIN — tell the rider", "পিকআপ পিন — রাইডারকে বলুন")}
            </div>
            <div
              class="font-mono font-black text-xl tracking-widest text-amber-950"
            >
              {r.pickup_pin}
            </div>
          </div>
          <button
            type="button"
            onclick={() =>
              copy(r.pickup_pin as string, tr("Pickup PIN", "পিকআপ পিন"))}
            class="w-11 h-11 shrink-0 rounded-xl border border-amber-200 hover:bg-amber-100 flex items-center justify-center cursor-pointer"
            aria-label={tr("Copy pickup PIN", "পিকআপ পিন কপি করুন")}
          >
            <Copy class="w-4 h-4" />
          </button>
        </div>
      {/if}
      {#if r.delivery_otp}
        <div class="p-3 bg-emerald-50/50 space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <div>
              <div class="text-[10px] font-bold text-emerald-800 uppercase">
                {tr(
                  "Customer OTP — give to the customer",
                  "কাস্টমার ওটিপি — কাস্টমারকে দিন",
                )}
              </div>
              <div
                class="font-mono font-black text-xl tracking-widest text-emerald-950"
              >
                {r.delivery_otp}
              </div>
            </div>
            <button
              type="button"
              onclick={() =>
                copy(
                  r.delivery_otp as string,
                  tr("Delivery OTP", "ডেলিভারি ওটিপি"),
                )}
              class="w-11 h-11 shrink-0 rounded-xl border border-emerald-200 hover:bg-emerald-100 flex items-center justify-center cursor-pointer"
              aria-label={tr("Copy delivery OTP", "ডেলিভারি ওটিপি কপি করুন")}
            >
              <Copy class="w-4 h-4" />
            </button>
          </div>
          <div class="flex gap-2">
            <a
              href={whatsappLink(r.receiver_phone, otpText(r))}
              target="_blank"
              rel="noopener noreferrer"
              class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-11 rounded-xl bg-white border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
            >
              <MessageCircle class="w-4 h-4" aria-hidden="true" />{tr(
                "Send on WhatsApp",
                "WhatsApp-এ পাঠান",
              )}
            </a>
            <a
              href={smsLink(r.receiver_phone, otpText(r))}
              class="flex-1 inline-flex items-center justify-center gap-1.5 min-h-11 rounded-xl bg-white border border-emerald-200 text-emerald-800 hover:bg-emerald-100 text-[11px] font-bold"
            >
              <MessageSquare class="w-4 h-4" aria-hidden="true" />{tr(
                "Send SMS",
                "SMS পাঠান",
              )}
            </a>
          </div>
        </div>
      {/if}
      <div class="flex items-center justify-between gap-2 p-3">
        <span class="text-slate-500">{tr("Delivery fee", "ডেলিভারি ফি")}</span>
        <span class="font-mono font-black text-slate-900">
          {r.delivery_fee_bdt !== undefined
            ? formatMoney(r.delivery_fee_bdt)
            : r.delivery_fee !== undefined
              ? formatMoney(r.delivery_fee / 100)
              : "—"}
          {#if r.distance_km}<span class="text-slate-400 font-semibold">
              · {km(toNum(r.distance_km))}</span
            >{/if}
        </span>
      </div>
      <div class="p-3 text-slate-600">
        <b>{r.receiver}</b> · {r.dropoff}
      </div>
    </div>
    <p class="text-[11px] text-slate-500">
      {tr(
        "Share the OTP only with the customer. The rider asks for it at delivery.",
        "ওটিপি শুধু কাস্টমারকে দিন। ডেলিভারির সময় রাইডার এটি চাইবেন।",
      )}
    </p>
  {/if}
</ConfirmDialog>

<ConfirmDialog
  open={cancelTarget !== null}
  tone="danger"
  busy={cancelling}
  title={tr("Cancel this rider request?", "এই রাইডার রিকোয়েস্ট বাতিল করবেন?")}
  confirmLabel={tr("Yes, cancel request", "হ্যাঁ, বাতিল করুন")}
  cancelLabel={tr("Keep it", "রেখে দিন")}
  onconfirm={confirmCancel}
  oncancel={() => (cancelTarget = null)}
>
  {#if cancelTarget}
    <p>
      {tr(
        `Tracking #${cancelTarget.tracking_code} for ${cancelTarget.receiver_name} will be cancelled.`,
        `${cancelTarget.receiver_name} এর ট্র্যাকিং #${cancelTarget.tracking_code} বাতিল হবে।`,
      )}
    </p>
  {/if}
</ConfirmDialog>
