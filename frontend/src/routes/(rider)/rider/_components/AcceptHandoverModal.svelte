<script lang="ts">
  import { onDestroy } from "svelte";
  import {
    Camera,
    CheckCircle2,
    Handshake,
    KeyRound,
    Loader2,
    MapPin,
    Navigation,
    Package,
    ShieldCheck,
    Sparkles,
    X
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";

  interface Props {
    isOpen: boolean;
    onClose: () => void;
    onSuccess: (order: any) => void;
    initialPin?: string;
    initialHandoverId?: string;
    initialCoords?: { lat: number; lng: number } | null;
  }

  let {
    isOpen,
    onClose,
    onSuccess,
    initialPin = "",
    initialHandoverId = "",
    initialCoords = null
  }: Props = $props();

  let pinDigits = $state(["", "", "", ""]);
  let accepting = $state(false);
  let showCamera = $state(false);
  let scannerVideo: HTMLVideoElement | null = $state(null);
  let scannerStream: MediaStream | null = null;
  let scanInterval: ReturnType<typeof setInterval> | null = null;
  let scanCanvas: HTMLCanvasElement | null = $state(null);

  $effect(() => {
    if (initialPin && initialPin.length === 4) {
      pinDigits = initialPin.split("");
    }
  });

  onDestroy(() => {
    stopCamera();
  });

  function handleDigitInput(index: number, e: Event) {
    const target = e.target as HTMLInputElement;
    const val = target.value.replace(/\D/g, "").slice(-1);
    pinDigits[index] = val;

    if (val && index < 3) {
      const next = document.getElementById(`handover-pin-${index + 1}`);
      next?.focus();
    }

    const fullPin = pinDigits.join("");
    if (fullPin.length === 4) {
      submitHandover(fullPin);
    }
  }

  function handleKeyDown(index: number, e: KeyboardEvent) {
    if (e.key === "Backspace" && !pinDigits[index] && index > 0) {
      const prev = document.getElementById(`handover-pin-${index - 1}`);
      prev?.focus();
    }
  }

  async function submitHandover(pin: string) {
    if (pin.length !== 4 || accepting) return;
    accepting = true;
    try {
      const res = await api.post("/logistics/drivers/emergency/handover/accept", {
        transfer_pin: pin,
        handover_id: initialHandoverId || undefined
      });

      if (res.success && res.data) {
        toast.success(
          i18n.isBangla
            ? "অর্ডার সফলভাবে গ্রহণ করা হয়েছে! এটি আপনার অ্যাক্টিভ ডেলিভারিতে যুক্ত হয়েছে।"
            : "Emergency handover accepted! The order is now in your active deliveries."
        );
        stopCamera();
        onSuccess(res.data);
        onClose();
      } else {
        toast.error(res.message || "Failed to accept handover");
      }
    } catch (e: any) {
      toast.error(e?.message || "Invalid or expired transfer PIN");
    } finally {
      accepting = false;
    }
  }

  async function startCamera() {
    showCamera = true;
    try {
      const stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: "environment", width: { ideal: 640 }, height: { ideal: 480 } }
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
      toast.error("Camera permission denied. Please enter PIN manually.");
      showCamera = false;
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
    showCamera = false;
  }

  function startScanning() {
    if (!scannerVideo || !scanCanvas) return;
    const ctx = scanCanvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) return;

    const hasBarcodeDetector = typeof (window as any).BarcodeDetector !== "undefined";
    let detector: any = null;
    if (hasBarcodeDetector) {
      try {
        detector = new (window as any).BarcodeDetector({ formats: ["qr_code"] });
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
            // Formats: KAZI-RELAY:<id>:<pin> or 4-digit numeric
            if (val.startsWith("KAZI-RELAY:")) {
              const parts = val.split(":");
              if (parts.length >= 3 && /^\d{4}$/.test(parts[2])) {
                initialHandoverId = parts[1];
                pinDigits = parts[2].split("");
                submitHandover(parts[2]);
                return;
              }
            } else if (/^\d{4}$/.test(val)) {
              pinDigits = val.split("");
              submitHandover(val);
              return;
            }
          }
        } catch {}
      }
    }, 300);
  }
</script>

{#if isOpen}
  <!-- Backdrop -->
  <div
    class="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto animate-in fade-in duration-150"
    onclick={(e) => {
      if (e.target === e.currentTarget) {
        stopCamera();
        onClose();
      }
    }}
  >
    <!-- Modal Card -->
    <div
      class="bg-white dark:bg-slate-900 rounded-3xl max-w-md w-full shadow-2xl border border-slate-100 dark:border-slate-800 flex flex-col overflow-hidden my-auto animate-in zoom-in-95 duration-150"
    >
      <!-- Header -->
      <div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between bg-gradient-to-r from-emerald-50/80 via-white to-indigo-50/80 dark:from-emerald-950/30 dark:via-slate-900 dark:to-indigo-950/20">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-emerald-500 text-white flex items-center justify-center shadow-md shadow-emerald-500/20">
            <Handshake class="w-5 h-5" />
          </div>
          <div>
            <h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
              <span>{i18n.isBangla ? "সহকর্মীর অর্ডার গ্রহণ" : "Accept Emergency Handover"}</span>
              <span class="inline-flex px-2 py-0.5 rounded-full text-[10px] font-black uppercase tracking-wider bg-emerald-100 text-emerald-800 dark:bg-emerald-900/50 dark:text-emerald-300">
                +৳২০ বোনাস
              </span>
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              {i18n.isBangla ? "৪-ডিজিট পিন বা QR কোড স্ক্যান করে অর্ডার নিন" : "Enter 4-digit PIN or scan QR code to adopt order"}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={() => {
            stopCamera();
            onClose();
          }}
          class="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Body -->
      <div class="p-5 space-y-5">
        {#if showCamera}
          <!-- Camera Scanner View -->
          <div class="space-y-3 text-center">
            <div class="relative w-full aspect-square max-w-[280px] mx-auto rounded-3xl overflow-hidden bg-slate-950 shadow-inner">
              <video
                bind:this={scannerVideo}
                class="w-full h-full object-cover"
                playsinline
                muted
              ></video>
              <canvas bind:this={scanCanvas} class="hidden"></canvas>
              <!-- Target overlay -->
              <div class="absolute inset-8 border-2 border-dashed border-emerald-400 rounded-2xl pointer-events-none animate-pulse"></div>
            </div>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {i18n.isBangla ? "সহকর্মী রাইডারের ফোনের QR কোডটি ক্যামেরার সামনে ধরুন" : "Point camera at colleague's Handover QR code"}
            </p>
            <Button
              variant="outline"
              size="sm"
              class="rounded-xl text-xs font-bold"
              onclick={stopCamera}
            >
              {i18n.isBangla ? "ক্যামেরা বন্ধ করুন / পিন লিখুন" : "Close Camera / Enter PIN"}
            </Button>
          </div>
        {:else}
          <!-- PIN Input View -->
          <div class="space-y-4">
            <div class="text-center space-y-2">
              <p class="text-xs font-bold text-slate-700 dark:text-slate-300">
                {i18n.isBangla ? "সহকর্মীর ৪-ডিজিটের হ্যান্ডওভার পিন দিন" : "Enter Colleague's 4-Digit Handover PIN"}
              </p>
              <!-- 4 Box Input -->
              <div class="flex items-center justify-center gap-3">
                {#each [0, 1, 2, 3] as idx}
                  <input
                    id={`handover-pin-${idx}`}
                    type="text"
                    inputmode="numeric"
                    pattern="[0-9]*"
                    maxlength="1"
                    value={pinDigits[idx]}
                    oninput={(e) => handleDigitInput(idx, e)}
                    onkeydown={(e) => handleKeyDown(idx, e)}
                    class="w-14 h-16 rounded-2xl border-2 border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-center font-mono text-2xl font-black text-slate-900 dark:text-white focus:outline-none focus:border-emerald-500 focus:bg-white dark:focus:bg-slate-900 transition-all shadow-xs"
                  />
                {/each}
              </div>
            </div>

            <!-- Divider or QR Button -->
            <div class="relative flex items-center justify-center py-1">
              <div class="absolute inset-0 flex items-center">
                <div class="w-full border-t border-slate-100 dark:border-slate-800"></div>
              </div>
              <span class="relative px-3 bg-white dark:bg-slate-900 text-[11px] font-bold text-slate-400 uppercase">
                {i18n.isBangla ? "অথবা" : "OR"}
              </span>
            </div>

            <Button
              type="button"
              variant="outline"
              class="w-full h-11 rounded-2xl border-slate-200 dark:border-slate-700 text-xs font-bold gap-2 cursor-pointer"
              onclick={startCamera}
            >
              <Camera class="w-4 h-4 text-emerald-600" />
              <span>{i18n.isBangla ? "QR কোড স্ক্যান করুন" : "Scan Colleague's QR Code"}</span>
            </Button>
          </div>
        {/if}

        {#if initialCoords?.lat && initialCoords?.lng}
          <!-- Navigation to Colleague -->
          <a
            href={`https://www.google.com/maps/dir/?api=1&destination=${initialCoords.lat},${initialCoords.lng}`}
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center justify-center gap-2 w-full py-2.5 px-4 rounded-2xl bg-indigo-50 hover:bg-indigo-100 dark:bg-indigo-950/40 dark:hover:bg-indigo-900/40 text-indigo-700 dark:text-indigo-300 text-xs font-bold border border-indigo-200 dark:border-indigo-800 transition-colors shadow-2xs"
          >
            <Navigation class="w-4 h-4 text-indigo-600 animate-pulse" />
            <span>{i18n.isBangla ? "সহকর্মীর লোকেশনে গুগল ম্যাপস ডিরেকশন" : "Directions to Colleague (Google Maps)"}</span>
          </a>
        {/if}

        <!-- Rescue Incentive Note -->
        <div class="p-4 rounded-2xl bg-gradient-to-r from-emerald-50/80 to-teal-50/80 dark:from-emerald-950/30 dark:to-teal-950/30 border border-emerald-200/80 dark:border-emerald-800/40 text-xs text-slate-700 dark:text-slate-300 space-y-1.5">
          <div class="flex items-center gap-1.5 font-bold text-emerald-800 dark:text-emerald-300">
            <Sparkles class="w-4 h-4 text-emerald-600" />
            <span>{i18n.isBangla ? "রেসকিউ পুরস্কার ও নিয়মাবলী:" : "Rescue Reward & Policy:"}</span>
          </div>
          <ul class="text-[11px] text-slate-600 dark:text-slate-400 space-y-1 list-disc pl-4">
            <li>
              {i18n.isBangla
                ? "জরুরি অবস্থায় সহকর্মীকে সাহায্য করায় আপনি অর্ডারের ডেলিভারি ফি-এর সাথে অতিরিক্ত ৳২০ বোনাস পাবেন।"
                : "For assisting a colleague in emergency, you earn the delivery fee plus an extra ৳20 Rescue Bonus."}
            </li>
            <li>
              {i18n.isBangla
                ? "প্যাকেজটি বুঝে নেওয়ার পর কাস্টমারের ঠিকানায় সরাসরি ডেলিভারি সম্পন্ন করুন।"
                : "Inspect the package condition and deliver directly to the customer's destination."}
            </li>
          </ul>
        </div>

        <!-- Submit Button -->
        {#if !showCamera}
          <Button
            class="w-full h-12 rounded-2xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm shadow-lg shadow-emerald-600/25 cursor-pointer"
            onclick={() => submitHandover(pinDigits.join(""))}
            disabled={accepting || pinDigits.join("").length !== 4}
          >
            {#if accepting}
              <Loader2 class="w-4 h-4 animate-spin mr-2" />
              {i18n.isBangla ? "যাচাই হচ্ছে..." : "Verifying & Accepting..."}
            {:else}
              <CheckCircle2 class="w-4 h-4 mr-2" />
              {i18n.isBangla ? "অর্ডার গ্রহণ ও ডেলিভারি শুরু" : "Accept Handover & Start Delivery"}
            {/if}
          </Button>
        {/if}
      </div>
    </div>
  </div>
{/if}
