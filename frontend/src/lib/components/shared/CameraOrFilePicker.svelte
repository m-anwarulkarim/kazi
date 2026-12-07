<script lang="ts">
  import { onDestroy } from "svelte";
  import { fade, scale } from "svelte/transition";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Camera, FolderOpen, X, RefreshCw, Aperture, AlertCircle } from "lucide-svelte";

  let {
    open = $bindable(false),
    onSelectFile,
  }: {
    open: boolean;
    onSelectFile: (file: File) => void;
  } = $props();

  let isBn = $derived(i18n.isBangla);
  let mode = $state<"choose" | "camera">("choose");
  let cameraError = $state("");
  let facingMode = $state<"environment" | "user">("environment");
  let videoEl = $state<HTMLVideoElement | null>(null);
  let stream: MediaStream | null = null;

  let browseInput = $state<HTMLInputElement | null>(null);
  let nativeCameraInput = $state<HTMLInputElement | null>(null);

  function stopStream() {
    if (stream) {
      stream.getTracks().forEach((t) => t.stop());
      stream = null;
    }
  }

  function closeModal() {
    stopStream();
    mode = "choose";
    cameraError = "";
    open = false;
  }

  async function startLiveCamera() {
    cameraError = "";
    if (typeof navigator === "undefined" || !navigator.mediaDevices?.getUserMedia) {
      // Fallback to native mobile camera input
      nativeCameraInput?.click();
      return;
    }
    mode = "camera";
    stopStream();
    try {
      stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: { ideal: facingMode }, width: { ideal: 1280 }, height: { ideal: 720 } },
        audio: false,
      });
      if (videoEl) {
        videoEl.srcObject = stream;
        await videoEl.play().catch(() => {});
      }
    } catch {
      cameraError = isBn
        ? "লাইভ ক্যামেরা চালু করা যায়নি — নিচের বাটন দিয়ে সরাসরি ক্যামেরা বা ফোল্ডার ব্যবহার করুন।"
        : "Could not access live camera — use native camera or browse files below.";
    }
  }

  async function flipCamera() {
    facingMode = facingMode === "environment" ? "user" : "environment";
    await startLiveCamera();
  }

  function captureSnapshot() {
    if (!videoEl || videoEl.videoWidth === 0) return;
    const canvas = document.createElement("canvas");
    canvas.width = videoEl.videoWidth;
    canvas.height = videoEl.videoHeight;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    ctx.drawImage(videoEl, 0, 0, canvas.width, canvas.height);
    canvas.toBlob(
      (blob) => {
        if (!blob) return;
        const file = new File([blob], `kazi-camera-${Date.now()}.jpg`, { type: "image/jpeg" });
        closeModal();
        onSelectFile(file);
      },
      "image/jpeg",
      0.9,
    );
  }

  function handleFileInputChange(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = "";
    if (!file) return;
    closeModal();
    onSelectFile(file);
  }

  onDestroy(stopStream);
</script>

<!-- Hidden Browse Files Input -->
<input
  bind:this={browseInput}
  type="file"
  accept="image/*"
  class="hidden"
  onchange={handleFileInputChange}
/>

<!-- Hidden Native Mobile Camera Capture Fallback -->
<input
  bind:this={nativeCameraInput}
  type="file"
  accept="image/*"
  capture="environment"
  class="hidden"
  onchange={handleFileInputChange}
/>

{#if open}
  <div
    class="fixed inset-0 z-[80] bg-slate-950/70 backdrop-blur-xs flex items-end sm:items-center justify-center p-3 sm:p-4"
    transition:fade={{ duration: 150 }}
    onclick={closeModal}
    role="presentation"
  >
    <div
      class="w-full max-w-md rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden"
      transition:scale={{ duration: 160, start: 0.96 }}
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      aria-label={isBn ? "ছবি দিয়ে সার্চ করুন" : "Search by Photo"}
    >
      <div class="flex items-center justify-between px-5 py-4 border-b border-slate-100 dark:border-slate-800">
        <div>
          <h3 class="text-sm font-black text-slate-900 dark:text-white">
            {mode === "camera"
              ? isBn
                ? "লাইভ ক্যামেরা"
                : "Live Camera"
              : isBn
                ? "ছবি দিয়ে সার্চ করুন"
                : "Visual Photo Search"}
          </h3>
          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            {mode === "camera"
              ? isBn
                ? "খাবার বা প্রোডাক্টের দিকে ক্যামেরা ধরে ছবি তুলুন"
                : "Point your camera at any dish or product"
              : isBn
                ? "লাইভ ছবি তুলবেন নাকি গ্যালারি/ফোল্ডার থেকে নেবেন?"
                : "Choose to take a live photo or browse your device"}
          </p>
        </div>
        <button
          type="button"
          onclick={closeModal}
          class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 cursor-pointer"
          aria-label="Close"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      {#if mode === "choose"}
        <div class="p-5 grid grid-cols-1 sm:grid-cols-2 gap-3">
          <button
            type="button"
            onclick={startLiveCamera}
            class="p-4 rounded-2xl border-2 border-emerald-500/30 bg-emerald-500/5 hover:bg-emerald-500/10 hover:border-emerald-500 transition-all text-left flex flex-col gap-2.5 cursor-pointer"
          >
            <div class="w-11 h-11 rounded-2xl bg-emerald-500 text-slate-950 flex items-center justify-center shadow-sm">
              <Camera class="w-5 h-5" />
            </div>
            <div>
              <p class="text-xs font-black text-slate-900 dark:text-white">
                {isBn ? "লাইভ ছবি তুলুন" : "Take Live Photo"}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {isBn ? "ক্যামেরা খুলে সরাসরি ছবি তুলুন" : "Open camera and snap right now"}
              </p>
            </div>
          </button>

          <button
            type="button"
            onclick={() => browseInput?.click()}
            class="p-4 rounded-2xl border-2 border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/60 hover:border-sky-500/60 hover:bg-sky-500/5 transition-all text-left flex flex-col gap-2.5 cursor-pointer"
          >
            <div class="w-11 h-11 rounded-2xl bg-sky-500/15 text-sky-600 dark:text-sky-400 flex items-center justify-center">
              <FolderOpen class="w-5 h-5" />
            </div>
            <div>
              <p class="text-xs font-black text-slate-900 dark:text-white">
                {isBn ? "ফোল্ডার / গ্যালারি" : "Browse Files"}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {isBn ? "ডিভাইস থেকে সেভ করা ছবি বাছুন" : "Pick an existing image from device"}
              </p>
            </div>
          </button>
        </div>
      {:else}
        <div class="p-4 space-y-3">
          {#if cameraError}
            <div class="rounded-2xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-800 p-4 space-y-3 text-center">
              <AlertCircle class="w-6 h-6 text-amber-500 mx-auto" />
              <p class="text-xs text-amber-800 dark:text-amber-200 font-semibold">{cameraError}</p>
              <div class="flex items-center justify-center gap-2">
                <button
                  type="button"
                  onclick={() => nativeCameraInput?.click()}
                  class="px-3.5 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-black cursor-pointer"
                >
                  {isBn ? "মোবাইল ক্যামেরা" : "Device Camera"}
                </button>
                <button
                  type="button"
                  onclick={() => browseInput?.click()}
                  class="px-3.5 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-800 dark:text-white text-xs font-bold cursor-pointer"
                >
                  {isBn ? "ফোল্ডার বাছুন" : "Browse Files"}
                </button>
              </div>
            </div>
          {:else}
            <div class="relative rounded-2xl overflow-hidden bg-slate-950 aspect-[4/3]">
              <!-- svelte-ignore a11y_media_has_caption -->
              <video
                bind:this={videoEl}
                autoplay
                playsinline
                muted
                class="w-full h-full object-cover"
              ></video>
              <button
                type="button"
                onclick={flipCamera}
                class="absolute top-3 right-3 w-9 h-9 rounded-full bg-slate-950/60 hover:bg-slate-950/80 text-white flex items-center justify-center backdrop-blur-md cursor-pointer"
                aria-label={isBn ? "ক্যামেরা ঘোরান" : "Flip camera"}
              >
                <RefreshCw class="w-4 h-4" />
              </button>
            </div>

            <div class="flex items-center justify-between gap-2">
              <button
                type="button"
                onclick={() => {
                  stopStream();
                  mode = "choose";
                }}
                class="h-10 px-4 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-bold cursor-pointer"
              >
                {isBn ? "পেছনে" : "Back"}
              </button>
              <button
                type="button"
                onclick={captureSnapshot}
                class="flex-1 h-10 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black flex items-center justify-center gap-2 cursor-pointer"
              >
                <Aperture class="w-4 h-4" />
                <span>{isBn ? "ছবি তুলুন ও সার্চ করুন" : "Capture & Search"}</span>
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
{/if}
