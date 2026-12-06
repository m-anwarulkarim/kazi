<script lang="ts">
  import { onDestroy } from "svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import {
    Bike,
    Check,
    KeyRound,
    MapPin,
    Navigation,
    Phone,
    ShieldCheck,
    ShieldAlert,
    UtensilsCrossed,
    Clock,
    Bell,
    AlertTriangle,
    X,
    Send,
    Sliders,
    ScanLine,
    QrCode,
    Camera,
    Store,
    Lock,
    Package,
    DoorOpen,
    Home,
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import {
    formatNumber,
    formatPrice,
    i18n,
    t,
  } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { callStore } from "$lib/stores/call.svelte";
  import { toast } from "svelte-sonner";
  import EmergencyHandoverModal from "./EmergencyHandoverModal.svelte";
  import OrderLiveChatDrawer from "$lib/components/orders/OrderLiveChatDrawer.svelte";

  interface Props {
    activeInProgressOrders: any;
    activeOrder: any;
    currentOtp: string;
    currentPin: string;
    isOnline: boolean;
    loading: boolean;
    selectedActiveOrderId: string | null;
    settingOnTheWay: boolean;
    submitDeliveryVerification: (...args: any[]) => any;
    submitHandoverVerification: (...args: any[]) => any;
    submitOnTheWay: (...args: any[]) => any;
    verifyingDelivery: boolean;
    verifyingHandover: boolean;
    lastLat?: number;
    lastLng?: number;
    onOrderUpdated?: () => Promise<void> | void;
  }

  let {
    activeInProgressOrders,
    activeOrder,
    currentOtp = $bindable(),
    currentPin = $bindable(),
    isOnline,
    loading,
    selectedActiveOrderId = $bindable(),
    settingOnTheWay,
    submitDeliveryVerification,
    submitHandoverVerification,
    submitOnTheWay,
    verifyingDelivery,
    verifyingHandover,
    lastLat = 0,
    lastLng = 0,
    onOrderUpdated,
  }: Props = $props();

  let markingArrived = $state(false);
  let uploadingDropoffPhoto = $state(false);

  async function handleArrivedAtRestaurant() {
    if (!activeOrder || markingArrived) return;
    markingArrived = true;
    try {
      const res = await api.post<{ arrived_at: string; food_ready: boolean }>(
        `/logistics/orders/${activeOrder.id}/arrived-at-restaurant`,
        {
          ...(lastLat !== 0 || lastLng !== 0 ? { latitude: lastLat, longitude: lastLng } : {}),
        },
      );
      if (res.success) {
        activeOrder.metadata = {
          ...(activeOrder.metadata || {}),
          arrived_at_restaurant_at: res.data?.arrived_at || new Date().toISOString(),
        };
        toast.success(
          res.data?.food_ready
            ? (i18n.isBangla ? "রেস্টুরেন্টে পৌঁছেছেন — খাবার পিকআপের জন্য প্রস্তুত!" : "Arrived! Food is ready for pickup.")
            : (i18n.isBangla ? "রেস্টুরেন্টে পৌঁছানোর তথ্য আপডেট হয়েছে" : "Marked arrived at restaurant"),
        );
        await onOrderUpdated?.();
      } else {
        toast.error(res.message || res.error || (i18n.isBangla ? "অবস্থান যাচাই করা যায়নি" : "Could not mark arrival"));
      }
    } catch (err: any) {
      toast.error(err?.message || (i18n.isBangla ? "আপনি রেস্টুরেন্টের ২০০ মিটারের মধ্যে নেই" : "Must be within 200m of restaurant"));
    } finally {
      markingArrived = false;
    }
  }

  async function handleDropoffPhotoUpload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file || !activeOrder || uploadingDropoffPhoto) return;
    uploadingDropoffPhoto = true;
    try {
      const fd = new FormData();
      fd.append("file", file);
      const upRes = await api.upload<{ url: string }>("/upload?folder=deliveries", fd);
      if (!upRes.success || !upRes.data?.url) {
        toast.error(upRes.message || upRes.error || (i18n.isBangla ? "ছবি আপলোড ব্যর্থ হয়েছে" : "Photo upload failed"));
        return;
      }
      const saveRes = await api.post(`/orders/${activeOrder.id}/photo`, { photo_url: upRes.data.url });
      if (saveRes.success) {
        activeOrder.delivery_photo_url = upRes.data.url;
        toast.success(i18n.isBangla ? "ড্রপঅফ ছবি সংরক্ষিত হয়েছে!" : "Dropoff proof photo saved!");
        await onOrderUpdated?.();
      } else {
        toast.error(saveRes.message || saveRes.error || (i18n.isBangla ? "ছবি সেভ করা যায়নি" : "Failed to save photo"));
      }
    } catch {
      toast.error(i18n.isBangla ? "ছবি আপলোড ব্যর্থ হয়েছে" : "Photo upload failed");
    } finally {
      uploadingDropoffPhoto = false;
      input.value = "";
    }
  }

  // Time Extension Modal State
  let showExtendModal = $state(false);
  let extraMinutes = $state(10);
  let extensionReason = $state("");
  let extending = $state(false);

  // Proximity Alert State
  let triggeringArrival = $state(false);

  // Emergency Handover Modal State
  let showEmergencyHandoverModal = $state(false);

  const reasonChips = [
    { label: "Heavy Traffic", labelBn: "তীব্র ট্র্যাফিক জ্যাম" },
    { label: "Rain / Bad Weather", labelBn: "প্রতিকূল আবহাওয়া / বৃষ্টি" },
    { label: "Restaurant Delay", labelBn: "রেস্তোরাঁয় খাবার তৈরিতে বিলম্ব" },
    { label: "Vehicle Issue", labelBn: "যানবাহনে যান্ত্রিক ত্রুটি" },
    { label: "Finding Address", labelBn: "ঠিকানা খুঁজে পেতে বিলম্ব" },
    { label: "Other Reason", labelBn: "অন্যান্য জরুরি কারণ" },
  ];

  async function handleExtendSubmit() {
    if (!activeOrder || extending) return;
    const r = extensionReason.trim();
    if (r.length < 5) {
      toast.error(t("reason_must_be_at_least_5_characters_long"));
      return;
    }
    extending = true;
    try {
      const res = await api.post(
        `/logistics/orders/${activeOrder.id}/extend-time`,
        {
          extra_minutes: Number(extraMinutes),
          reason: r,
        },
      );
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? `ডেলিভারি সময় +${extraMinutes} মিনিট বৃদ্ধি করা হয়েছে!`
            : `Delivery time extended by +${extraMinutes} minutes!`,
        );
        activeOrder.eta_extended_minutes =
          (activeOrder.eta_extended_minutes || 0) + Number(extraMinutes);
        activeOrder.eta_extension_reason = r;
        showExtendModal = false;
        extensionReason = "";
      } else {
        toast.error(
          res.message || res.error || t("failed_to_extend_delivery_time"),
        );
      }
    } catch {
      toast.error(t("server_error"));
    } finally {
      extending = false;
    }
  }

  async function handleTriggerArrivalAlert() {
    if (!activeOrder || triggeringArrival) return;
    triggeringArrival = true;
    try {
      const res = await api.post(
        `/logistics/orders/${activeOrder.id}/trigger-arrival-alert`,
        {},
      );
      if (res.success) {
        toast.success(t("arrival_alert_sent_to_customer_143"));
        activeOrder.arrival_alert_sent_at = new Date().toISOString();
      } else {
        toast.error(res.message || res.error || t("failed_to_send_alert"));
      }
    } catch {
      toast.error(t("server_error"));
    } finally {
      triggeringArrival = false;
    }
  }

  async function handleSetArrivalMinutes(mins: number) {
    if (!activeOrder) return;
    try {
      const res = await api.put(
        `/logistics/orders/${activeOrder.id}/arrival-alert-setting`,
        {
          minutes: mins,
        },
      );
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? `অ্যালার্ট সময় ${mins} মিনিট নির্ধারণ করা হয়েছে`
            : `Alert threshold set to ${mins} minutes before arrival`,
        );
        activeOrder.arrival_alert_minutes = mins;
      }
    } catch {
      toast.error(t("failed_to_update_setting"));
    }
  }

  // QR Scanner State
  let showQrScanner = $state(false);
  let scannerVideo: HTMLVideoElement | null = $state(null);
  let scannerStream: MediaStream | null = null;
  let scanInterval: ReturnType<typeof setInterval> | null = null;
  let scanCanvas: HTMLCanvasElement | null = $state(null);

  function openQrScanner() {
    showQrScanner = true;
    startCamera();
  }

  function closeQrScanner() {
    showQrScanner = false;
    stopCamera();
  }

  async function startCamera() {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: "environment",
          width: { ideal: 640 },
          height: { ideal: 480 },
        },
      });
      scannerStream = stream;
      await new Promise((r) => setTimeout(r, 100));
      if (scannerVideo) {
        scannerVideo.srcObject = stream;
        await scannerVideo.play();
        startScanning();
      }
    } catch (err) {
      console.error("Camera access error:", err);
      toast.error(t("camera_access_denied_grant_camera_permission_or_en"));
      closeQrScanner();
    }
  }

  function stopCamera() {
    if (scanInterval) {
      clearInterval(scanInterval);
      scanInterval = null;
    }
    if (scannerStream) {
      scannerStream.getTracks().forEach((t) => t.stop());
      scannerStream = null;
    }
    if (scannerVideo) {
      scannerVideo.srcObject = null;
    }
  }

  function startScanning() {
    if (!scannerVideo || !scanCanvas) return;
    const ctx = scanCanvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) return;

    const hasBarcodeDetector =
      typeof (window as any).BarcodeDetector !== "undefined";
    let detector: any = null;
    if (hasBarcodeDetector) {
      try {
        detector = new (window as any).BarcodeDetector({
          formats: ["qr_code"],
        });
      } catch {
        detector = null;
      }
    }

    scanInterval = setInterval(async () => {
      if (!scannerVideo || scannerVideo.readyState < 2 || !scanCanvas) return;
      scanCanvas.width = scannerVideo.videoWidth || 640;
      scanCanvas.height = scannerVideo.videoHeight || 480;
      ctx.drawImage(scannerVideo, 0, 0, scanCanvas.width, scanCanvas.height);

      if (detector) {
        try {
          const barcodes = await detector.detect(scanCanvas);
          for (const barcode of barcodes) {
            const val = (barcode.rawValue || "").trim();
            let otp = "";
            if (val.startsWith("KAZI-PIN:")) {
              otp = val.replace("KAZI-PIN:", "").trim();
            } else if (val.startsWith("KAZI-OTP:")) {
              otp = val.replace("KAZI-OTP:", "").trim();
            } else if (/^\d{4}$/.test(val)) {
              otp = val;
            }
            if (otp.length === 4) {
              handleScannedOtp(otp);
              return;
            }
          }
        } catch {}
      } else {
        if (scanInterval) {
          clearInterval(scanInterval);
          scanInterval = null;
        }
        toast.info(t("qr_scanner_not_supported_in_this_browser_enter_pin"));
        closeQrScanner();
      }
    }, 300);
  }

  function handleScannedOtp(otp: string) {
    currentOtp = otp;
    toast.success(
      i18n.isBangla
        ? `QR কোড স্ক্যান সফল! ওটিপি: ${otp}`
        : `QR scanned successfully! OTP: ${otp}`,
    );
    closeQrScanner();
    setTimeout(() => {
      if (activeOrder) {
        submitDeliveryVerification(activeOrder.id);
      }
    }, 400);
  }

  onDestroy(() => {
    stopCamera();
  });
</script>

<!-- ═══════════════════════════════════════════════════════════════ -->
<!-- 3. ACTIVE DELIVERY TASK HERO CARD                               -->
<!-- ═══════════════════════════════════════════════════════════════ -->
{#if loading}
  <div
    class="py-16 text-center bg-white rounded-2xl border border-slate-200/80"
  >
    <div
      class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
    ></div>
    <p class="text-xs font-semibold text-slate-500">{t("loading")}</p>
  </div>
{:else if activeOrder}
  {@const isPickedUp =
    activeOrder.status === "PICKED_UP" || activeOrder.status === "ON_THE_WAY"}
  {@const isEnRoute = activeOrder.status === "ON_THE_WAY"}
  {@const orderTotal = activeOrder.grand_total ?? activeOrder.total_amount ?? 0}
  {#if activeInProgressOrders.length > 1}
    <div class="flex items-center gap-2 flex-wrap">
      <span class="text-[11px] font-bold text-slate-500">
        {t("active_orders_144")}
      </span>
      {#each activeInProgressOrders as ao}
        <button
          type="button"
          onclick={() => (selectedActiveOrderId = ao.id)}
          class="px-3 py-1 rounded-full text-xs font-mono font-bold transition-all cursor-pointer {activeOrder.id ===
          ao.id
            ? 'bg-[#5B4DFF] text-white shadow-xs'
            : 'bg-white border border-slate-200/80 text-slate-600 hover:bg-slate-50'}"
        >
          #{ao.order_number}
        </button>
      {/each}
    </div>
  {/if}
  <div
    class="rounded-3xl border {isPickedUp
      ? 'border-emerald-200/90 bg-emerald-50/30'
      : 'border-amber-200/90 bg-amber-50/20'} p-6 space-y-5 shadow-xs transition-all"
  >
    <!-- Header -->
    <div
      class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b {isPickedUp
        ? 'border-emerald-200'
        : 'border-amber-200'}"
    >
      <div class="flex items-center gap-2.5">
        <span
          class="w-3 h-3 rounded-full {isPickedUp
            ? 'bg-emerald-500'
            : 'bg-amber-500'} animate-ping shrink-0"
        ></span>
        <div>
          <h2 class="font-extrabold text-sm text-slate-900">
            {isPickedUp
              ? t("delivery_phase_customer")
              : t("pickup_phase_restaurant")}
          </h2>
          <p class="text-xs text-slate-500 mt-0.5">
            {isPickedUp
              ? t("confirm_with_customer_otp")
              : t("confirm_with_kitchen_pin")}
          </p>
        </div>
      </div>
      <div
        class="flex items-center gap-2 self-start sm:self-auto shrink-0 flex-wrap"
      >
        <!-- Active Extension Badge -->
        {#if Number(activeOrder.eta_extended_minutes) > 0}
          <Badge
            class="bg-amber-100 text-amber-900 border-amber-300 font-bold text-[11px] px-2.5 py-1 flex items-center gap-1 shadow-2xs"
            title={activeOrder.eta_extension_reason || ""}
          >
            <Clock class="w-3 h-3 text-amber-700" />
            <span>+{activeOrder.eta_extended_minutes} {t("m_extended")}</span>
          </Badge>
        {/if}

        <!-- Request Extra Time Button -->
        <Button
          variant="outline"
          size="sm"
          class="h-8.5 px-3 rounded-xl border-amber-300/90 bg-amber-50/80 hover:bg-amber-100 text-amber-900 text-xs font-bold gap-1.5 shadow-2xs cursor-pointer"
          onclick={() => (showExtendModal = true)}
        >
          <Clock class="w-3.5 h-3.5 text-amber-700" />
          <span>{t("time_145")}</span>
        </Button>

        <!-- Emergency Handover Button -->
        <Button
          variant="outline"
          size="sm"
          class="h-8.5 px-3 rounded-xl border-rose-300 dark:border-rose-800/80 bg-rose-50/80 hover:bg-rose-100 dark:bg-rose-950/40 dark:hover:bg-rose-900/50 text-rose-800 dark:text-rose-300 text-xs font-bold gap-1.5 shadow-2xs cursor-pointer"
          onclick={() => (showEmergencyHandoverModal = true)}
        >
          <ShieldAlert class="w-3.5 h-3.5 text-rose-600 animate-pulse" />
          <span
            >{i18n.isBangla ? "জরুরি হ্যান্ডওভার" : "Emergency Handover"}</span
          >
        </Button>

        <a
          href="/rider/navigation"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shadow-xs transition-colors"
        >
          <Navigation class="w-3.5 h-3.5" />
          {t("navigate")}
        </a>
        <Badge
          class="font-mono text-xs font-bold bg-white text-slate-800 border-slate-200 px-3 py-1.5 shadow-2xs"
        >
          # {activeOrder.order_number}
        </Badge>
      </div>
    </div>

    <!-- Details grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <!-- Pickup info -->
      <div
        class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-bold text-slate-900">
            <div
              class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
            >
              <UtensilsCrossed class="w-3.5 h-3.5" />
            </div>
            {t("restaurant_pickup")}
          </div>
          {#if isPickedUp}
            <Badge
              class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold inline-flex items-center gap-1"
            >
              <Check class="w-3 h-3" />
              {t("collected")}
            </Badge>
          {:else}
            <Badge
              class="bg-amber-100 text-amber-800 border-amber-200 text-[10px] font-bold"
              >{t("ready")}</Badge
            >
          {/if}
        </div>
        {#if activeOrder.merchant?.business_name}
          <div class="flex items-start justify-between gap-2">
            <div class="text-xs font-bold text-slate-800">
              {activeOrder.merchant.business_name}
              {#if activeOrder.merchant.full_address || activeOrder.merchant.address}
                <p class="text-[11px] font-normal text-slate-500 mt-0.5">
                  {activeOrder.merchant.full_address ||
                    activeOrder.merchant.address}
                </p>
              {/if}
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                onclick={() =>
                  callStore.startCall({
                    caller_name: auth.user?.full_name || 'KAZI Rider',
                    caller_phone: auth.user?.phone || '',
                    caller_role: 'rider',
                    target_type: 'merchant',
                    target_merchant_id: activeOrder.merchant?.id || activeOrder.merchant_id || activeOrder.restaurant_id,
                    target_name: activeOrder.merchant?.business_name || 'Store',
                    order_id: activeOrder.id,
                    order_ref: activeOrder.order_number,
                    topic: `Order #${activeOrder.order_number} · Rider Pickup Call`
                  })}
                disabled={callStore.callState !== 'idle'}
                class="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold inline-flex items-center gap-1 cursor-pointer disabled:opacity-50"
              >
                <Phone class="w-3 h-3" />
                {i18n.isBangla ? 'ফ্রি কল' : 'Free Call'}
              </button>
              {#if activeOrder.merchant.phone}
                <a
                  href="tel:{activeOrder.merchant.phone}"
                  class="px-2 py-1 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] font-bold inline-flex items-center gap-1"
                >
                  <Phone class="w-3 h-3" />
                  SIM
                </a>
              {/if}
            </div>
          </div>
        {/if}
        {#if activeOrder.items?.length}
          <div class="pt-3 border-t border-slate-100 space-y-1.5">
            <span
              class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block"
              >{t("items_list")}</span
            >
            {#each activeOrder.items as itm}
              <div
                class="flex items-center justify-between text-xs font-medium text-slate-700"
              >
                <span>• {itm.product_name || itm.item_name || t("item")}</span>
                <span class="font-mono font-bold text-slate-500"
                  >× {formatNumber(itm.quantity)}</span
                >
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Delivery address -->
      <div
        class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 text-xs font-bold text-slate-900">
            <div
              class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center"
            >
              <MapPin class="w-3.5 h-3.5" />
            </div>
            {t("customer_address")}
          </div>
          <span
            class="text-xs font-mono font-bold text-slate-900 bg-slate-50 px-2 py-0.5 rounded-lg border border-slate-200/60"
          >
            {formatPrice(Math.round(orderTotal / 100))} ({activeOrder.payment_method ===
            "cod"
              ? t("cod_tag")
              : t("paid")})
          </span>
        </div>
        <p class="text-xs font-bold text-slate-800 leading-snug">
          {activeOrder.delivery_address}
        </p>
        <div class="pt-1 flex items-center justify-between gap-2 flex-wrap">
          <div class="flex items-center gap-2 flex-wrap">
            <button
              type="button"
              onclick={() =>
                callStore.startCall({
                  caller_name: auth.user?.full_name || 'KAZI Rider',
                  caller_phone: auth.user?.phone || '',
                  caller_role: 'rider',
                  target_type: 'customer',
                  target_user_id: activeOrder.customer_id || activeOrder.user_id,
                  order_id: activeOrder.id,
                  order_ref: activeOrder.order_number,
                  topic: `Order #${activeOrder.order_number} · Rider Delivery Call`
                })}
              disabled={callStore.callState !== 'idle'}
              class="h-9 px-3.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black inline-flex items-center gap-1.5 shadow-sm shadow-emerald-600/20 cursor-pointer disabled:opacity-50 transition-colors"
            >
              <Phone class="w-3.5 h-3.5" />
              <span>{i18n.isBangla ? 'কাস্টমারকে ফ্রি কল দিন (নম্বর গোপন)' : 'Free Call Customer (Masked ID)'}</span>
            </button>
            <OrderLiveChatDrawer orderId={activeOrder.id} orderNumber={activeOrder.order_number} roleHint="rider" />
          </div>
          <span class="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full">
            <Lock class="w-3 h-3 shrink-0" />
            <span>{i18n.isBangla ? 'নম্বর সুরক্ষিত' : 'Number Masked'}</span>
          </span>
        </div>
        {#if activeOrder.dropoff_mode}
          <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-bold {activeOrder.dropoff_mode === 'leave_at_door' ? 'bg-emerald-50 text-emerald-800 border border-emerald-200' : 'bg-slate-100 text-slate-700 border border-slate-200'}">
            {#if activeOrder.dropoff_mode === 'leave_at_door'}
              <Package class="w-3.5 h-3.5 shrink-0" />
              <span>{i18n.isBangla ? 'দরজায় রেখে যান (ছবি প্রয়োজন · OTP নয়)' : 'Leave at Door (Photo proof · No OTP)'}</span>
            {:else if activeOrder.dropoff_mode === 'meet_outside'}
              <DoorOpen class="w-3.5 h-3.5 shrink-0" />
              <span>{i18n.isBangla ? 'বাইরে দেখা করুন (OTP সহ)' : 'Meet Outside (OTP)'}</span>
            {:else}
              <Home class="w-3.5 h-3.5 shrink-0" />
              <span>{i18n.isBangla ? 'দরজায় দেখা করুন (OTP সহ)' : 'Meet at Door (OTP)'}</span>
            {/if}
          </div>
        {/if}
        {#if activeOrder.delivery_note || activeOrder.delivery_notes}
          <div
            class="p-2.5 rounded-xl bg-amber-50/80 border border-amber-100 text-[11px] text-amber-900 font-medium"
          >
            <span class="font-bold">{t("customer_notes")}:</span>
            "{activeOrder.delivery_note ?? activeOrder.delivery_notes}"
          </div>
        {/if}
      </div>
    </div>

    <!-- Step 1.5: On the way to customer -->
    {#if isPickedUp && !isEnRoute}
      <div
        class="p-5 rounded-2xl bg-white border border-[#5B4DFF]/30 shadow-xs space-y-3"
      >
        <div class="flex items-center gap-2 text-xs font-bold text-[#5B4DFF]">
          <Bike class="w-4 h-4 text-[#5B4DFF]" />
          {t("head_to_the_customer")}
        </div>
        <p class="text-xs text-slate-600 leading-relaxed">
          {t("youve_collected_the_order_let_the_customer_know_yo")}
        </p>
        <div
          class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1"
        >
          <Button
            class="h-12 px-6 rounded-xl bg-[#5B4DFF] hover:bg-[#4a3dE0] text-white font-black text-xs shadow-sm shadow-[#5B4DFF]/20 shrink-0"
            onclick={() => submitOnTheWay(activeOrder!.id)}
            disabled={settingOnTheWay}
          >
            <Bike class="w-4 h-4 mr-1.5" />
            {settingOnTheWay ? t("loading") : t("im_on_the_way")}
          </Button>
        </div>
      </div>
    {/if}

    <!-- Step 1: Arrived at Restaurant + Handover PIN -->
    {#if !isPickedUp}
      <div
        class="p-4 rounded-2xl bg-white border border-indigo-200/80 shadow-2xs flex flex-col sm:flex-row sm:items-center justify-between gap-3"
      >
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl {activeOrder.metadata?.arrived_at_restaurant_at ? 'bg-emerald-100 text-emerald-700' : 'bg-indigo-100 text-indigo-700'} flex items-center justify-center shrink-0">
            <Store class="w-4 h-4" />
          </div>
          <div>
            <h3 class="text-xs font-bold text-slate-900">
              {i18n.isBangla ? 'রেস্টুরেন্টে উপস্থিতি' : 'Restaurant Arrival (200m GPS Check)'}
            </h3>
            <p class="text-[11px] text-slate-500">
              {#if activeOrder.metadata?.arrived_at_restaurant_at}
                {i18n.isBangla ? 'রেস্টুরেন্টে পৌঁছানো নিশ্চিত হয়েছে — পিকআপ PIN দিন।' : 'Arrived at restaurant — enter handover PIN when ready.'}
              {:else}
                {i18n.isBangla ? 'রেস্টুরেন্টের ২০০ মিটারের মধ্যে পৌঁছে বাটনে চাপুন।' : 'Tap when within 200m of the restaurant to notify customer & kitchen.'}
              {/if}
            </p>
          </div>
        </div>
        {#if activeOrder.metadata?.arrived_at_restaurant_at}
          <Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-xs font-bold px-3 py-1 shrink-0">
            <Check class="w-3.5 h-3.5 mr-1" />
            {i18n.isBangla ? 'পৌঁছেছেন' : 'Arrived'}
          </Badge>
        {:else}
          <Button
            type="button"
            variant="outline"
            onclick={handleArrivedAtRestaurant}
            disabled={markingArrived}
            class="h-9 px-4 rounded-xl border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 text-xs font-bold cursor-pointer shrink-0"
          >
            {markingArrived ? t('loading') : (i18n.isBangla ? 'রেস্টুরেন্টে পৌঁছেছি' : 'Arrived at Restaurant')}
          </Button>
        {/if}
      </div>

      <div
        class="p-5 rounded-2xl bg-white border border-amber-200/90 shadow-xs space-y-3"
      >
        <div class="flex items-center gap-2 text-xs font-bold text-amber-900">
          <KeyRound class="w-4 h-4 text-amber-600" />
          {t("step_1_handover_pin")}
        </div>
        <p class="text-xs text-slate-600 leading-relaxed">
          {t("enter_handover_pin_desc")}
        </p>
        <div
          class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1"
        >
          <Input
            bind:value={currentPin}
            placeholder="••••••"
            inputmode="numeric"
            maxlength={6}
            class="h-12 max-w-xs rounded-xl bg-slate-50 border-amber-200 font-mono text-center text-xl tracking-widest font-black text-amber-900 placeholder:text-slate-400 focus-visible:ring-amber-500"
          />
          <Button
            class="h-12 px-6 rounded-xl bg-amber-500 hover:bg-amber-600 text-slate-950 font-black text-xs shadow-sm shadow-amber-500/20 shrink-0"
            onclick={() => submitHandoverVerification(activeOrder!.id)}
            disabled={verifyingHandover}
          >
            {verifyingHandover ? t("loading") : t("confirm_handover_btn")}
          </Button>
        </div>
      </div>
    {/if}

    <!-- Customer Proximity Alert Panel (When Rider is on the way or picked up) -->
    {#if isPickedUp}
      <div
        class="p-4 rounded-2xl bg-white border border-teal-200/90 shadow-2xs flex flex-col sm:flex-row sm:items-center justify-between gap-3"
      >
        <div class="flex items-center gap-3">
          <div
            class="w-9 h-9 rounded-xl {activeOrder.arrival_alert_sent_at
              ? 'bg-emerald-100 text-emerald-700'
              : 'bg-teal-100 text-teal-700'} flex items-center justify-center shrink-0"
          >
            <Bell class="w-4 h-4" />
          </div>
          <div>
            <h3
              class="text-xs font-bold text-slate-900 flex items-center gap-2"
            >
              <span>{t("customer_arrival_alert")}</span>
              {#if activeOrder.arrival_alert_sent_at}
                <span
                  class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold"
                >
                  {t("sent")}
                </span>
              {/if}
            </h3>
            <p class="text-[11px] text-slate-500">
              {#if activeOrder.arrival_alert_sent_at}
                {t("customer_notified_to_be_ready_for_arrival")}
              {:else}
                {i18n.isBangla
                  ? `স্বয়ংক্রিয়ভাবে ${activeOrder.arrival_alert_minutes || 5} মিনিট আগে যাবে, অথবা এখনই জানান:`
                  : `Auto-triggers ${activeOrder.arrival_alert_minutes || 5}m before arrival, or notify now:`}
              {/if}
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0 flex-wrap">
          <!-- Toggle minutes preference (3m or 5m) -->
          <div
            class="flex items-center bg-slate-100 p-0.5 rounded-lg border border-slate-200 text-[11px] font-bold"
          >
            <button
              type="button"
              class="px-2 py-1 rounded-md transition-all cursor-pointer {(activeOrder.arrival_alert_minutes ||
                5) === 3
                ? 'bg-white shadow-2xs text-teal-700 font-black'
                : 'text-slate-500 hover:text-slate-900'}"
              onclick={() => handleSetArrivalMinutes(3)}
            >
              {t("3m")}
            </button>
            <button
              type="button"
              class="px-2 py-1 rounded-md transition-all cursor-pointer {(activeOrder.arrival_alert_minutes ||
                5) === 5
                ? 'bg-white shadow-2xs text-teal-700 font-black'
                : 'text-slate-500 hover:text-slate-900'}"
              onclick={() => handleSetArrivalMinutes(5)}
            >
              {t("5m")}
            </button>
          </div>

          {#if !activeOrder.arrival_alert_sent_at}
            <Button
              variant="outline"
              size="sm"
              class="h-8.5 rounded-xl border-teal-300 bg-teal-50 hover:bg-teal-100 text-teal-800 text-xs font-bold gap-1 cursor-pointer"
              onclick={handleTriggerArrivalAlert}
              disabled={triggeringArrival}
            >
              <Bell class="w-3.5 h-3.5 text-teal-600" />
              <span
                >{triggeringArrival ? t("sending") : t("notify_arriving")}</span
              >
            </Button>
          {/if}
        </div>
      </div>
    {/if}

    <!-- Step 2: Delivery OTP or Leave-at-Door Photo Proof -->
    {#if isPickedUp}
      {#if activeOrder.dropoff_mode === "leave_at_door"}
        <div
          class="p-5 rounded-2xl bg-white border border-emerald-200/90 shadow-xs space-y-3"
        >
          <div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
            <Camera class="w-4 h-4 text-emerald-600" />
            {i18n.isBangla ? "ধাপ ২: দরজায় রেখে ছবি তুলে ডেলিভারি সম্পন্ন করুন (OTP নেই)" : "Step 2: Leave at Door — Photo Proof (No OTP)"}
          </div>
          <p class="text-xs text-slate-600 leading-relaxed">
            {i18n.isBangla
              ? "কাস্টমারের দরজায় প্যাকেট রেখে পরিষ্কার একটি ছবি আপলোড করুন, তারপর ডেলিভারি সম্পন্ন করুন।"
              : "Place the order safely at the customer's door, upload a clear proof photo, then complete delivery."}
          </p>

          {#if activeOrder.delivery_photo_url}
            <div class="flex items-center gap-3 p-2.5 rounded-xl bg-emerald-50 border border-emerald-200">
              <img
                src={activeOrder.delivery_photo_url}
                alt="Dropoff proof"
                class="w-16 h-16 object-cover rounded-lg border border-emerald-200"
              />
              <div class="text-xs">
                <p class="font-bold text-emerald-800 inline-flex items-center gap-1">
                  <span>{i18n.isBangla ? "ছবি সংরক্ষিত হয়েছে" : "Proof photo saved"}</span>
                  <Check class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
                </p>
                <p class="text-[11px] text-emerald-700">{i18n.isBangla ? "এখন ডেলিভারি সম্পন্ন করতে পারেন" : "Ready to complete delivery"}</p>
              </div>
            </div>
          {/if}

          <div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
            <label class="inline-flex h-12 px-4 rounded-xl border border-emerald-300 text-emerald-800 hover:bg-emerald-50 font-bold text-xs items-center justify-center gap-2 cursor-pointer shrink-0">
              <Camera class="w-4 h-4 text-emerald-600" />
              <span>
                {uploadingDropoffPhoto
                  ? t("loading")
                  : activeOrder.delivery_photo_url
                    ? (i18n.isBangla ? "নতুন ছবি তুলুন" : "Retake Photo")
                    : (i18n.isBangla ? "ড্রপঅফ ছবি তুলুন / আপলোড" : "Upload Dropoff Photo")}
              </span>
              <input
                type="file"
                accept="image/*"
                capture="environment"
                class="hidden"
                disabled={uploadingDropoffPhoto}
                onchange={handleDropoffPhotoUpload}
              />
            </label>

            <Button
              class="h-12 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-black text-xs shadow-sm shadow-emerald-600/20 shrink-0 cursor-pointer"
              onclick={() => submitDeliveryVerification(activeOrder!.id)}
              disabled={verifyingDelivery || !activeOrder.delivery_photo_url}
            >
              {verifyingDelivery ? t("loading") : t("complete_delivery_btn")}
            </Button>
          </div>
        </div>
      {:else}
        <div
          class="p-5 rounded-2xl bg-white border border-emerald-200/90 shadow-xs space-y-3"
        >
          <div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
            <ShieldCheck class="w-4 h-4 text-emerald-600" />
            {t("step_2_delivery_otp")}
          </div>
          <p class="text-xs text-slate-600 leading-relaxed">
            {t("enter_delivery_otp_desc")}
          </p>
          <div
            class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1"
          >
            <Input
              bind:value={currentOtp}
              placeholder="••••"
              inputmode="numeric"
              maxlength={4}
              class="h-12 max-w-xs rounded-xl bg-slate-50 border-emerald-300 font-mono text-center text-xl tracking-widest font-black text-emerald-900 placeholder:text-slate-400 focus-visible:ring-emerald-500"
            />
            <Button
              type="button"
              variant="outline"
              class="h-12 px-4 rounded-xl border-emerald-300 text-emerald-800 hover:bg-emerald-50 font-bold text-xs flex items-center justify-center gap-2 cursor-pointer shrink-0"
              onclick={openQrScanner}
            >
              <ScanLine class="w-4 h-4 text-emerald-600" />
              <span>{t("scan_qr_code")}</span>
            </Button>
            <Button
              class="h-12 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-black text-xs shadow-sm shadow-emerald-600/20 shrink-0 cursor-pointer"
              onclick={() => submitDeliveryVerification(activeOrder!.id)}
              disabled={verifyingDelivery}
            >
              {verifyingDelivery ? t("loading") : t("complete_delivery_btn")}
            </Button>
          </div>
        </div>
      {/if}
    {/if}
  </div>
{:else}
  <!-- No active order placeholder -->
  <div
    class="p-10 rounded-3xl bg-white border border-slate-200/80 text-center space-y-3 shadow-xs"
  >
    <div
      class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto"
    >
      <Bike class="w-7 h-7" />
    </div>
    <h3 class="text-sm font-bold text-slate-900">{t("no_active_delivery")}</h3>
    <p class="text-xs text-slate-500 max-w-md mx-auto">
      {isOnline ? t("no_active_delivery_desc") : t("go_online_prompt")}
    </p>
  </div>
{/if}

<!-- Delivery Time Extension Modal -->
{#if showExtendModal && activeOrder}
  <div
    class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4"
  >
    <div
      class="bg-white rounded-3xl shadow-2xl max-w-md w-full border border-slate-100 p-6 space-y-4 animate-in fade-in zoom-in-95 duration-150"
      role="dialog"
      aria-modal="true"
    >
      <div
        class="flex items-center justify-between border-b border-slate-100 pb-3"
      >
        <div class="flex items-center gap-2.5">
          <div
            class="w-10 h-10 rounded-2xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0"
          >
            <Clock class="w-5 h-5" />
          </div>
          <div>
            <h3 class="font-black text-sm text-slate-900">
              {t("request_extra_delivery_time")}
            </h3>
            <p class="text-[11px] text-slate-500">
              {t("instantly_updates_customer_tracking_countdown")}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={() => (showExtendModal = false)}
          class="w-8 h-8 rounded-full bg-slate-100 hover:bg-slate-200 text-slate-500 flex items-center justify-center cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Extra minutes chips -->
      <div class="space-y-2">
        <span class="block text-xs font-bold text-slate-700">
          {t("how_many_extra_minutes_do_you_need")}
        </span>
        <div class="grid grid-cols-5 gap-2">
          {#each [5, 10, 15, 20, 30] as mins}
            <button
              type="button"
              class="py-2.5 rounded-xl border text-xs font-black transition-all cursor-pointer {extraMinutes ===
              mins
                ? 'bg-amber-500 text-slate-950 border-amber-500 shadow-xs'
                : 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
              onclick={() => (extraMinutes = mins)}
            >
              +{mins}
              {t("m")}
            </button>
          {/each}
        </div>
      </div>

      <!-- Preset reasons chips -->
      <div class="space-y-2">
        <span class="block text-xs font-bold text-slate-700">
          {t("reason_for_extra_time_select_one")}
        </span>
        <div class="flex flex-wrap gap-1.5">
          {#each reasonChips as rc}
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg border text-[11px] font-semibold transition-all cursor-pointer {extensionReason ===
              rc.label
                ? 'bg-amber-100 border-amber-300 text-amber-900 font-bold'
                : 'bg-slate-50 border-slate-200 text-slate-600 hover:bg-slate-100'}"
              onclick={() => (extensionReason = rc.label)}
            >
              {i18n.isBangla ? rc.label : rc.labelEn}
            </button>
          {/each}
        </div>
      </div>

      <!-- Reason Input / Textarea -->
      <div class="space-y-1.5">
        <label
          for="extension-reason-input"
          class="block text-xs font-bold text-slate-700"
        >
          {t("detailed_reason_min_5_chars")}
        </label>
        <textarea
          id="extension-reason-input"
          rows="2"
          bind:value={extensionReason}
          placeholder={t("eg_heavy_traffic_jam_on_main_road_delayed_arrival")}
          class="w-full text-xs rounded-xl border border-slate-200 bg-slate-50 p-2.5 text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-amber-500 focus:bg-white transition-all"
        ></textarea>
      </div>

      <div
        class="p-2.5 rounded-xl bg-amber-50/70 border border-amber-100 text-[11px] text-amber-900 flex items-start gap-2"
      >
        <Clock class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
        <span>
          {t("time_will_be_instantly_updated_for_the_customer_ad")}
        </span>
      </div>

      <div
        class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100"
      >
        <Button
          variant="ghost"
          size="sm"
          class="rounded-xl text-xs font-bold"
          onclick={() => (showExtendModal = false)}
          disabled={extending}
        >
          {t("cancel")}
        </Button>
        <Button
          size="sm"
          class="bg-amber-500 hover:bg-amber-600 text-slate-950 font-black rounded-xl text-xs shadow-xs gap-1.5 cursor-pointer"
          onclick={handleExtendSubmit}
          disabled={extending}
        >
          {#if extending}
            <Clock class="w-3.5 h-3.5 animate-spin" />
          {:else}
            <Send class="w-3.5 h-3.5" />
          {/if}
          <span>{extending ? t("applying") : t("confirm_time")}</span>
        </Button>
      </div>
    </div>
  </div>
{/if}

<!-- QR Scanner Modal -->
{#if showQrScanner}
  <div
    class="fixed inset-0 z-50 bg-black/80 backdrop-blur-xs flex flex-col items-center justify-center p-4"
  >
    <div
      class="w-full max-w-md bg-slate-900 rounded-3xl p-5 border border-slate-700 text-white space-y-4 shadow-2xl animate-in fade-in zoom-in-95 duration-150"
    >
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <ScanLine class="w-5 h-5 text-emerald-400" />
          <h3 class="font-bold text-base">{t("scan_qr_code")}</h3>
        </div>
        <button
          type="button"
          onclick={closeQrScanner}
          class="p-2 rounded-xl text-slate-400 hover:text-white hover:bg-slate-800 transition-colors cursor-pointer"
          aria-label="Close scanner"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Video viewport -->
      <div
        class="relative w-full aspect-square rounded-2xl overflow-hidden bg-black flex items-center justify-center"
      >
        <!-- svelte-ignore a11y_media_has_caption -->
        <video
          bind:this={scannerVideo}
          playsinline
          autoplay
          muted
          class="w-full h-full object-cover"
        ></video>

        <!-- Scan overlay frame -->
        <div
          class="absolute inset-8 border-2 border-emerald-400/80 rounded-2xl pointer-events-none"
        >
          <div
            class="absolute -top-1 -left-1 w-5 h-5 border-t-4 border-l-4 border-emerald-400 rounded-tl-lg"
          ></div>
          <div
            class="absolute -top-1 -right-1 w-5 h-5 border-t-4 border-r-4 border-emerald-400 rounded-tr-lg"
          ></div>
          <div
            class="absolute -bottom-1 -left-1 w-5 h-5 border-b-4 border-l-4 border-emerald-400 rounded-bl-lg"
          ></div>
          <div
            class="absolute -bottom-1 -right-1 w-5 h-5 border-b-4 border-r-4 border-emerald-400 rounded-br-lg"
          ></div>
        </div>

        <!-- Scan line animation -->
        <div
          class="absolute left-8 right-8 h-0.5 bg-emerald-400/70 animate-scan-line"
        ></div>
      </div>

      <!-- Offscreen canvas for frame capture -->
      <canvas bind:this={scanCanvas} class="hidden"></canvas>

      <p class="text-xs text-center text-slate-400">
        {i18n.isBangla
          ? "কাস্টমারের ফোনের QR কোডটি ক্যামেরার সামনে ধরুন, এটি স্বয়ংক্রিয়ভাবে স্ক্যান হবে।"
          : "Hold the customer's QR code in front of the camera, it will scan automatically."}
      </p>

      <Button
        variant="outline"
        class="w-full rounded-xl border-slate-700 text-slate-300 hover:bg-slate-800 hover:text-white"
        onclick={closeQrScanner}
      >
        {t("cancel")}
      </Button>
    </div>
  </div>
{/if}

<!-- Emergency Handover Modal -->
<EmergencyHandoverModal
  {activeOrder}
  isOpen={showEmergencyHandoverModal}
  onClose={() => (showEmergencyHandoverModal = false)}
  onHandoverComplete={() => {
    activeOrder = null;
    showEmergencyHandoverModal = false;
  }}
/>

<style>
  @keyframes scan-line {
    0%,
    100% {
      top: 2rem;
      opacity: 0.4;
    }
    50% {
      top: calc(100% - 2rem);
      opacity: 1;
    }
  }
  :global(.animate-scan-line) {
    animation: scan-line 2.5s ease-in-out infinite;
  }
</style>
