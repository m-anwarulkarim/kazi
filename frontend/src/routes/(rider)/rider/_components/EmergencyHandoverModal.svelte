<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import QRCode from "qrcode";
  import {
    AlertTriangle,
    Check,
    Clock,
    Copy,
    HeartPulse,
    HelpCircle,
    Loader2,
    MapPin,
    QrCode,
    Radio,
    ShieldAlert,
    ShieldCheck,
    UserCheck,
    Wrench,
    X,
    Bike,
    Phone
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { formatNumber, i18n, t } from "$lib/i18n/index.svelte.js";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";

  interface Props {
    activeOrder: any;
    isOpen: boolean;
    onClose: () => void;
    onHandoverComplete: (newOrder: any) => void;
  }

  let { activeOrder, isOpen, onClose, onHandoverComplete }: Props = $props();

  interface HandoverData {
    id: string;
    order_id: string;
    transfer_pin: string;
    reason: string;
    notes?: string;
    status: string;
    handover_type: string;
    rescue_bonus_amount: number;
    expires_at: string;
  }

  const INCIDENT_REASONS = [
    {
      id: "sudden_illness",
      label: "Sudden Illness", labelBn: "আকস্মিক অসুস্থতা",
      desc: "Fever, dizziness, acute pain", descBn: "জ্বর, মাথা ঘোরা, পেটের সমস্যা ইত্যাদি",
      icon: HeartPulse,
      color: "text-rose-500 bg-rose-50 border-rose-200"
    },
    {
      id: "accident",
      label: "Road Accident", labelBn: "সড়ক দুর্ঘটনা",
      desc: "Bike crash or road incident", descBn: "বাইক ক্র্যাশ বা রাস্তায় অপ্রত্যাশিত দুর্ঘটনা",
      icon: AlertTriangle,
      color: "text-amber-600 bg-amber-50 border-amber-200"
    },
    {
      id: "vehicle_breakdown",
      label: "Vehicle Breakdown", labelBn: "যানবাহন বিকল",
      desc: "Flat tire, engine or chain failure", descBn: "চাকা পাংচার, ইঞ্জিন বা চেইন সমস্যা",
      icon: Wrench,
      color: "text-orange-500 bg-orange-50 border-orange-200"
    },
    {
      id: "physical_injury",
      label: "Physical Injury", labelBn: "শারীরিক আঘাত",
      desc: "Unable to ride, needs medical care", descBn: "চলাচলে অক্ষমতা বা চিকিৎসা প্রয়োজন",
      icon: ShieldAlert,
      color: "text-red-600 bg-red-50 border-red-200"
    },
    {
      id: "other",
      label: "Other Emergency", labelBn: "অন্যান্য জরুরি কারণ",
      desc: "Family or critical personal matter", descBn: "পারিবারিক বা বিশেষ জরুরি পরিস্থিতি",
      icon: HelpCircle,
      color: "text-slate-600 bg-slate-50 border-slate-200"
    }
  ];

  let selectedReason = $state("sudden_illness");
  let handoverType = $state<"spot" | "broadcast">("spot");
  let notes = $state("");
  let goOffline = $state(true);
  let initiating = $state(false);
  let activeHandover = $state<HandoverData | null>(null);
  let checkingActive = $state(false);
  let cancelling = $state(false);
  let copied = $state(false);

  let qrCanvas: HTMLCanvasElement | null = $state(null);
  let pollInterval: ReturnType<typeof setInterval> | null = null;
  let remainingSeconds = $state(0);
  let timerInterval: ReturnType<typeof setInterval> | null = null;

  async function checkExistingHandover() {
    if (!activeOrder?.id) return;
    checkingActive = true;
    try {
      const res = await api.get<HandoverData>(
        `/logistics/drivers/emergency/handover/active?order_id=${activeOrder.id}`
      );
      if (res.success && res.data) {
        activeHandover = res.data;
        calculateRemainingTime(res.data.expires_at);
        startPolling();
      } else {
        activeHandover = null;
      }
    } catch {
      activeHandover = null;
    } finally {
      checkingActive = false;
    }
  }

  function calculateRemainingTime(expiresAtStr: string) {
    if (timerInterval) clearInterval(timerInterval);
    const update = () => {
      const diff = Math.max(0, Math.floor((new Date(expiresAtStr).getTime() - Date.now()) / 1000));
      remainingSeconds = diff;
      if (diff <= 0 && timerInterval) {
        clearInterval(timerInterval);
        timerInterval = null;
      }
    };
    update();
    timerInterval = setInterval(update, 1000);
  }

  $effect(() => {
    if (isOpen && activeOrder?.id) {
      checkExistingHandover();
      fetchLiveLocation();
    } else {
      stopPolling();
      if (timerInterval) {
        clearInterval(timerInterval);
        timerInterval = null;
      }
    }
  });

  $effect(() => {
    if (activeHandover && qrCanvas) {
      const payload = `KAZI-RELAY:${activeHandover.id}:${activeHandover.transfer_pin}`;
      QRCode.toCanvas(qrCanvas, payload, {
        width: 170,
        margin: 2,
        color: { dark: "#0f172a", light: "#ffffff" }
      }).catch((e) => console.error("QR render error:", e));
    }
  });

  onDestroy(() => {
    stopPolling();
    if (timerInterval) clearInterval(timerInterval);
  });

  function startPolling() {
    stopPolling();
    pollInterval = setInterval(async () => {
      if (!activeHandover) return;
      try {
        const res = await api.get<HandoverData>(
          `/logistics/drivers/emergency/handover/active?order_id=${activeOrder.id}`
        );
        if (!res.success || !res.data) {
          // Handover was completed or transferred
          stopPolling();
          toast.success(
            t('ui_order_successfully_transferred_to_colleagu')
          );
          onHandoverComplete(null);
          onClose();
        }
      } catch {}
    }, 4000);
  }

  function stopPolling() {
    if (pollInterval) {
      clearInterval(pollInterval);
      pollInterval = null;
    }
  }

  async function handleInitiate() {
    if (!activeOrder?.id || initiating) return;
    initiating = true;
    try {
      let lat = 0;
      let lng = 0;
      if (navigator.geolocation) {
        await new Promise<void>((resolve) => {
          navigator.geolocation.getCurrentPosition(
            (pos) => {
              lat = pos.coords.latitude;
              lng = pos.coords.longitude;
              resolve();
            },
            () => resolve(),
            { timeout: 3000 }
          );
        });
      }

      const res = await api.post<HandoverData>(
        "/logistics/drivers/emergency/handover/initiate",
        {
          order_id: activeOrder.id,
          reason: selectedReason,
          notes: notes.trim(),
          handover_type: handoverType,
          latitude: lat,
          longitude: lng,
          go_offline: goOffline
        }
      );

      if (res.success && res.data) {
        activeHandover = res.data;
        calculateRemainingTime(res.data.expires_at);
        toast.success(
          t('ui_emergency_handover_pin_generated_share_4_d')
        );
        startPolling();
      } else {
        toast.error(res.message || "Failed to initiate handover");
      }
    } catch (e: any) {
      toast.error(e?.message || "Failed to initiate handover");
    } finally {
      initiating = false;
    }
  }

  async function handleCancel() {
    if (!activeHandover || cancelling) return;
    cancelling = true;
    try {
      const res = await api.post(
        `/logistics/drivers/emergency/handover/${activeHandover.id}/cancel`,
        {}
      );
      if (res.success) {
        toast.success(
          t('ui_handover_request_cancelled')
        );
        activeHandover = null;
        stopPolling();
      } else {
        toast.error(res.message || "Failed to cancel handover");
      }
    } catch {
      toast.error("Network error");
    } finally {
      cancelling = false;
    }
  }

  function copyPin() {
    if (!activeHandover) return;
    navigator.clipboard.writeText(activeHandover.transfer_pin);
    copied = true;
    toast.success(t('ui_pin_copied_to_clipboard'));
    setTimeout(() => (copied = false), 2000);
  }

  let currentLat = $state(0);
  let currentLng = $state(0);

  function formatTimer(sec: number): string {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${m.toString().padStart(2, "0")}:${s.toString().padStart(2, "0")}`;
  }

  function fetchLiveLocation() {
    if (typeof navigator !== "undefined" && navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          currentLat = pos.coords.latitude;
          currentLng = pos.coords.longitude;
        },
        () => {},
        { timeout: 5000, enableHighAccuracy: true }
      );
    }
  }

  function copyLiveLocation() {
    if (!currentLat && !currentLng) return;
    const text = `https://maps.google.com/?q=${currentLat.toFixed(5)},${currentLng.toFixed(5)}`;
    navigator.clipboard.writeText(text);
    toast.success(
      t('ui_live_location_link_copied_to_clipboard')
    );
  }
</script>

{#if isOpen}
  <!-- Backdrop -->
  <div
    class="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto animate-in fade-in duration-150"
    onclick={(e) => {
      if (e.target === e.currentTarget) onClose();
    }}
  >
    <!-- Modal Container -->
    <div
      class="bg-white dark:bg-slate-900 rounded-3xl max-w-lg w-full shadow-2xl border border-slate-100 dark:border-slate-800 flex flex-col overflow-hidden my-auto animate-in zoom-in-95 duration-150"
    >
      <!-- Modal Header -->
      <div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between bg-gradient-to-r from-rose-50/80 via-white to-amber-50/80 dark:from-rose-950/30 dark:via-slate-900 dark:to-amber-950/20">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-rose-500 text-white flex items-center justify-center shadow-md shadow-rose-500/20">
            <ShieldAlert class="w-5 h-5 animate-pulse" />
          </div>
          <div>
            <h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
              <span>{t('ui_emergency_order_handover')}</span>
              <span class="inline-flex px-2 py-0.5 rounded-full text-[10px] font-black uppercase tracking-wider bg-rose-100 text-rose-700 dark:bg-rose-900/50 dark:text-rose-300">
                SOS Relay
              </span>
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              {t('ui_transfer_to_a_nearby_colleague_without_wai')}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={onClose}
          class="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body -->
      <div class="p-5 overflow-y-auto max-h-[75vh] space-y-5">
        {#if checkingActive}
          <div class="py-12 flex flex-col items-center justify-center gap-3 text-slate-400">
            <Loader2 class="w-8 h-8 animate-spin text-rose-500" />
            <p class="text-xs font-semibold">{t('ui_checking_handover_status')}</p>
          </div>
        {:else if activeHandover}
          <!-- ACTIVE HANDOVER VIEW (PIN & QR CODE READY) -->
          <div class="space-y-4">
            <div class="p-4 rounded-2xl bg-gradient-to-br from-amber-50 to-rose-50 dark:from-amber-950/30 dark:to-rose-950/30 border-2 border-amber-300/80 dark:border-amber-700/50 text-center space-y-3">
              <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-amber-500/10 text-amber-700 dark:text-amber-400 text-xs font-bold">
                <Clock class="w-3.5 h-3.5" />
                <span>{t('ui_expires_in')} {formatTimer(remainingSeconds)}</span>
              </div>

              <!-- Big PIN Display -->
              <div class="space-y-1">
                <p class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest">
                  {t('ui_lbl_4_digit_transfer_pin')}
                </p>
                <div class="flex items-center justify-center gap-2">
                  <div class="font-mono text-4xl sm:text-5xl font-black text-rose-600 dark:text-rose-400 tracking-[0.25em] pl-3 py-1">
                    {activeHandover.transfer_pin}
                  </div>
                  <button
                    type="button"
                    onclick={copyPin}
                    class="p-2.5 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:text-slate-900 shadow-2xs cursor-pointer"
                    title="Copy PIN"
                  >
                    {#if copied}
                      <Check class="w-4 h-4 text-emerald-500" />
                    {:else}
                      <Copy class="w-4 h-4" />
                    {/if}
                  </button>
                </div>
              </div>

              <!-- QR Code Display -->
              <div class="flex flex-col items-center justify-center pt-2">
                <div class="p-2 rounded-2xl bg-white shadow-md border border-slate-200/80 dark:border-slate-700">
                  <canvas bind:this={qrCanvas} class="w-[160px] h-[160px] rounded-xl"></canvas>
                </div>
                <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-2 font-medium">
                  {t('ui_ask_colleague_to_scan_this_qr_code_or_type')}
                </p>
              </div>

              <!-- Fair Compensation Alert -->
              <div class="p-3 rounded-xl bg-white/80 dark:bg-slate-800/80 border border-amber-200 dark:border-amber-800/50 text-left text-xs text-slate-700 dark:text-slate-300 space-y-1">
                <div class="font-bold flex items-center gap-1.5 text-amber-700 dark:text-amber-400">
                  <ShieldCheck class="w-4 h-4" />
                  <span>{t('ui_fair_split_rescue_bonus')}</span>
                </div>
                <p class="text-[11px] text-slate-500 dark:text-slate-400">
                  {t('ui_if_pickup_is_complete_you_retain_35_pickup')}
                </p>
              </div>
            </div>

            <!-- Cancel Button -->
            <div class="flex gap-2">
              <Button
                variant="outline"
                class="w-full h-11 rounded-2xl border-rose-200 text-rose-700 hover:bg-rose-50 dark:border-rose-900/50 dark:hover:bg-rose-950/30 text-xs font-bold cursor-pointer"
                onclick={handleCancel}
                disabled={cancelling}
              >
                {#if cancelling}
                  <Loader2 class="w-4 h-4 animate-spin mr-1.5" />
                  {t('cancelling')}
                {:else}
                  <X class="w-4 h-4 mr-1.5" />
                  {t('ui_cancel_handover_request')}
                {/if}
              </Button>
            </div>
          </div>
        {:else}
          <!-- INITIATE HANDOVER FORM -->
          <div class="space-y-4">
            <!-- Step 1: Select Incident Reason -->
            <div class="space-y-2">
              <label class="block text-xs font-bold text-slate-900 dark:text-white uppercase tracking-wider">
                {t('ui_lbl_1_select_emergency_reason')}
              </label>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                {#each INCIDENT_REASONS as r}
                  <button
                    type="button"
                    onclick={() => (selectedReason = r.id)}
                    class="p-3 rounded-2xl border text-left flex items-start gap-3 transition-all cursor-pointer {selectedReason === r.id ? 'border-rose-500 bg-rose-500/5 ring-2 ring-rose-500/20' : 'border-slate-200 dark:border-slate-800 hover:border-slate-300'}"
                  >
                    <div class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0 {r.color}">
                      <r.icon class="w-4 h-4" />
                    </div>
                    <div>
                      <p class="text-xs font-bold text-slate-900 dark:text-white">
                        {i18n.isBangla ? r.labelBn : r.label}
                      </p>
                      <p class="text-[10px] text-slate-400 mt-0.5 line-clamp-1">
                        {i18n.isBangla ? r.descBn : r.desc}
                      </p>
                    </div>
                  </button>
                {/each}
              </div>
            </div>

            <!-- Step 2: Handover Mode -->
            <div class="space-y-2 pt-2">
              <label class="block text-xs font-bold text-slate-900 dark:text-white uppercase tracking-wider">
                {t('ui_lbl_2_handover_method')}
              </label>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <button
                  type="button"
                  onclick={() => (handoverType = "spot")}
                  class="p-3 rounded-2xl border text-left flex items-start gap-3 transition-all cursor-pointer {handoverType === 'spot' ? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-2 ring-[#5B4DFF]/20' : 'border-slate-200 dark:border-slate-800'}"
                >
                  <div class="w-8 h-8 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
                    <QrCode class="w-4 h-4" />
                  </div>
                  <div>
                    <p class="text-xs font-bold text-slate-900 dark:text-white">
                      {t('ui_spot_handover_nearby')}
                    </p>
                    <p class="text-[10px] text-slate-400 mt-0.5">
                      {t('ui_show_qr_or_4_digit_pin_directly_to_colleag')}
                    </p>
                  </div>
                </button>

                <button
                  type="button"
                  onclick={() => (handoverType = "broadcast")}
                  class="p-3 rounded-2xl border text-left flex items-start gap-3 transition-all cursor-pointer {handoverType === 'broadcast' ? 'border-amber-500 bg-amber-500/5 ring-2 ring-amber-500/20' : 'border-slate-200 dark:border-slate-800'}"
                >
                  <div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
                    <Radio class="w-4 h-4 animate-pulse" />
                  </div>
                  <div>
                    <p class="text-xs font-bold text-slate-900 dark:text-white">
                      {t('ui_rescue_broadcast')}
                    </p>
                    <p class="text-[10px] text-slate-400 mt-0.5">
                      {t('ui_alert_all_online_riders_within_10km')}
                    </p>
                  </div>
                </button>
              </div>
            </div>

            <!-- Optional Note -->
            <div class="space-y-1.5 pt-1">
              <label for="handover-notes" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
                {t('ui_additional_notes_optional')}
              </label>
              <input
                id="handover-notes"
                type="text"
                bind:value={notes}
                placeholder={t('ui_e_g_standing_near_the_pharmacy_corner')}
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
              />
            </div>

            <!-- Auto Offline Toggle -->
            <label class="flex items-center gap-3 p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700 cursor-pointer">
              <input
                type="checkbox"
                bind:checked={goOffline}
                class="w-4 h-4 text-rose-600 rounded focus:ring-rose-500"
              />
              <span class="text-xs font-medium text-slate-700 dark:text-slate-300">
                {t('ui_set_me_offline_after_handover_for_rest_tre')}
              </span>
            </label>

            <!-- Submit Button -->
            <Button
              class="w-full h-12 rounded-2xl bg-gradient-to-r from-rose-600 to-rose-700 hover:from-rose-700 hover:to-rose-800 text-white font-bold text-sm shadow-lg shadow-rose-600/25 cursor-pointer"
              onclick={handleInitiate}
              disabled={initiating}
            >
              {#if initiating}
                <Loader2 class="w-4 h-4 animate-spin mr-2" />
                {t('ui_generating_handover_pin')}
              {:else}
                <ShieldAlert class="w-4 h-4 mr-2" />
                {t('ui_generate_handover_code')}
              {/if}
            </Button>
          </div>
        {/if}
      </div>

      <!-- Emergency Lifeline Footer -->
      <div class="p-3.5 bg-slate-50 dark:bg-slate-800/60 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2 flex-wrap">
        <div class="flex items-center gap-2">
          <a
            href="tel:999"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-black shadow-xs transition-colors"
          >
            <Phone class="w-3.5 h-3.5" />
            <span>999 Emergency</span>
          </a>
          <a
            href="tel:16555"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl bg-white dark:bg-slate-700 hover:bg-slate-100 text-slate-800 dark:text-white text-xs font-bold border border-slate-200 dark:border-slate-600 transition-colors"
          >
            <Phone class="w-3 h-3 text-emerald-500" />
            <span>{t('ui_kazi_support')}</span>
          </a>
        </div>

        {#if currentLat && currentLng}
          <button
            type="button"
            onclick={copyLiveLocation}
            class="inline-flex items-center gap-1 text-[11px] font-semibold text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white transition-colors cursor-pointer"
          >
            <MapPin class="w-3 h-3 text-rose-500" />
            <span>{t('ui_share_gps_link')}</span>
          </button>
        {/if}
      </div>
    </div>
  </div>
{/if}
