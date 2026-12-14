<script lang="ts">
  import { onDestroy } from "svelte";
  import { fade, scale } from "svelte/transition";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { Camera, FolderOpen, X, RefreshCw, Aperture, AlertCircle } from "lucide-svelte";

  let {
    open = $bindable(false),
    onSelectFile,
    initialMode = "choose",
  }: {
    open: boolean;
    onSelectFile: (file: File) => void;
    initialMode?: "choose" | "camera";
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
      const isDesktop = typeof window !== "undefined" && window.innerWidth >= 640;
      const videoConstraints: MediaTrackConstraints = isDesktop
        ? { facingMode: { ideal: facingMode }, width: { ideal: 1280 }, height: { ideal: 720 } }
        : { facingMode: { ideal: facingMode } };
      stream = await navigator.mediaDevices.getUserMedia({
        video: videoConstraints,
        audio: false,
      });
      if (videoEl) {
        videoEl.srcObject = stream;
        await videoEl.play().catch(() => {});
      }
    } catch {
      cameraError = t('ui_could_not_access_live_camera_use_native_ca');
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

  // When opened in "camera" mode, jump straight to the live viewfinder.
  let wasOpen = false;
  $effect(() => {
    const isOpen = open;
    if (isOpen && !wasOpen && initialMode === "camera") {
      void startLiveCamera();
    }
    if (!isOpen && wasOpen) {
      stopStream();
      mode = "choose";
      cameraError = "";
    }
    wasOpen = isOpen;
  });

  // Attach the stream once the <video> element mounts after switching to camera mode.
  $effect(() => {
    if (videoEl && stream && videoEl.srcObject !== stream) {
      videoEl.srcObject = stream;
      void videoEl.play().catch(() => {});
    }
  });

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
    class="fixed inset-0 z-[80] bg-slate-950/80 backdrop-blur-xs flex items-end sm:items-center justify-center {mode === 'camera' ? 'p-0 sm:p-4' : 'p-3 sm:p-4'}"
    transition:fade={{ duration: 150 }}
    onclick={closeModal}
    role="presentation"
  >
    <div
      class="{mode === 'camera'
        ? 'w-full sm:max-w-lg rounded-t-3xl sm:rounded-3xl bg-slate-950 sm:bg-white sm:dark:bg-slate-900 border-t sm:border border-white/15 sm:border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden flex flex-col'
        : 'w-full max-w-md rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden'}"
      transition:scale={{ duration: 160, start: 0.96 }}
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      aria-label={t('ui_search_by_photo')}
    >
      <div class="flex items-center justify-between px-4 sm:px-5 py-3.5 sm:py-4 border-b {mode === 'camera' ? 'border-white/10 sm:border-slate-100 sm:dark:border-slate-800 bg-slate-950/90 sm:bg-transparent text-white sm:text-slate-900 sm:dark:text-white' : 'border-slate-100 dark:border-slate-800'} shrink-0">
        <div>
          <h3 class="text-sm font-black {mode === 'camera' ? 'text-white sm:text-slate-900 sm:dark:text-white' : 'text-slate-900 dark:text-white'}">
            {mode === "camera"
              ? t('ui_live_camera')
              : t('ui_visual_photo_search')}
          </h3>
          <p class="text-[11px] {mode === 'camera' ? 'text-white/70 sm:text-slate-500 sm:dark:text-slate-400' : 'text-slate-500 dark:text-slate-400'}">
            {mode === "camera"
              ? 'Point your camera at any product, dish, medicine, or gadget'
              : t('ui_choose_to_take_a_live_photo_or_browse_your')}
          </p>
        </div>
        <button
          type="button"
          onclick={closeModal}
          class="w-9 h-9 rounded-xl {mode === 'camera' ? 'bg-white/15 hover:bg-white/25 text-white sm:bg-slate-100 sm:dark:bg-slate-800 sm:text-slate-600 sm:dark:text-slate-300' : 'bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-300'} flex items-center justify-center cursor-pointer"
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
                {t('ui_take_live_photo')}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {t('ui_open_camera_and_snap_right_now')}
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
                {t('ui_browse_files')}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {t('ui_pick_an_existing_image_from_device')}
              </p>
            </div>
          </button>
        </div>
      {:else}
        <div class="flex-1 flex flex-col p-0 sm:p-4 gap-0 sm:gap-3 min-h-0">
          {#if cameraError}
            <div class="m-4 sm:m-0 rounded-2xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-800 p-4 space-y-3 text-center">
              <AlertCircle class="w-6 h-6 text-amber-500 mx-auto" />
              <p class="text-xs text-amber-800 dark:text-amber-200 font-semibold">{cameraError}</p>
              <div class="flex items-center justify-center gap-2">
                <button
                  type="button"
                  onclick={() => nativeCameraInput?.click()}
                  class="px-3.5 py-2 rounded-xl bg-emerald-500 text-slate-950 text-xs font-black cursor-pointer"
                >
                  {t('ui_device_camera')}
                </button>
                <button
                  type="button"
                  onclick={() => browseInput?.click()}
                  class="px-3.5 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-800 dark:text-white text-xs font-bold cursor-pointer"
                >
                  {t('ui_browse_files_2')}
                </button>
              </div>
            </div>
          {:else}
            <div class="relative w-full h-[62dvh] min-h-[360px] max-h-[540px] sm:h-auto sm:min-h-0 sm:max-h-none sm:aspect-[4/3] sm:rounded-2xl overflow-hidden bg-slate-950">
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
                class="absolute top-4 right-4 w-11 h-11 rounded-full bg-slate-950/70 hover:bg-slate-950/90 text-white border border-white/15 flex items-center justify-center backdrop-blur-md cursor-pointer shadow-lg"
                aria-label={t('ui_flip_camera')}
              >
                <RefreshCw class="w-5 h-5" />
              </button>
            </div>

            <div class="flex items-center justify-between gap-3 px-4 py-4 sm:p-0 bg-slate-950 sm:bg-transparent pb-[max(1rem,env(safe-area-inset-bottom))] sm:pb-0 shrink-0">
              <button
                type="button"
                onclick={() => {
                  stopStream();
                  mode = "choose";
                }}
                class="h-12 sm:h-10 px-4 rounded-xl bg-white/15 sm:bg-slate-100 sm:dark:bg-slate-800 text-white sm:text-slate-700 sm:dark:text-slate-200 text-xs font-bold cursor-pointer"
              >
                {t('co_back')}
              </button>
              <button
                type="button"
                onclick={captureSnapshot}
                class="flex-1 h-12 sm:h-10 px-5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-sm sm:text-xs font-black flex items-center justify-center gap-2 cursor-pointer shadow-lg shadow-[#00EB79]/25"
              >
                <Aperture class="w-5 h-5 sm:w-4 sm:h-4" />
                <span>{t('ui_capture_search')}</span>
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
{/if}
