<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    ShieldAlert,
    Phone,
    MapPin,
    AlertTriangle,
    Car,
    UserX,
    Wrench,
    HelpCircle,
    CheckCircle2,
    Loader2,
  } from "lucide-svelte";

  interface SOSEvent {
    id: string;
    sos_type: string;
    status: string;
    latitude: number;
    longitude: number;
    description?: string;
    created_at: string;
  }

  const SOS_TYPES = $derived([
    {
      value: "emergency",
      label: i18n.isBangla ? "জরুরি বিপদ" : "Emergency",
      icon: AlertTriangle,
      color: "bg-rose-500",
    },
    {
      value: "accident",
      label: i18n.isBangla ? "দুর্ঘটনা" : "Accident",
      icon: Car,
      color: "bg-orange-500",
    },
    {
      value: "harassment",
      label: i18n.isBangla ? "হয়রানি" : "Harassment",
      icon: UserX,
      color: "bg-purple-500",
    },
    {
      value: "vehicle_breakdown",
      label: i18n.isBangla ? "গাড়ি নষ্ট" : "Vehicle Breakdown",
      icon: Wrench,
      color: "bg-amber-500",
    },
    {
      value: "other",
      label: i18n.isBangla ? "অন্যান্য" : "Other",
      icon: HelpCircle,
      color: "bg-slate-500",
    },
  ]);

  let activeSOS = $state<SOSEvent | null>(null);
  let loading = $state(true);
  let triggering = $state(false);
  let resolving = $state(false);
  let selectedType = $state("");
  let description = $state("");
  let currentLat = $state(0);
  let currentLng = $state(0);

  async function loadActiveSOS() {
    try {
      const res = await api.get<SOSEvent[]>("/logistics/drivers/sos/active");
      if (res.success && res.data && res.data.length > 0) {
        activeSOS = res.data[0];
      }
    } catch {
      // No active SOS
    } finally {
      loading = false;
    }
  }

  async function resolveSOS() {
    if (!activeSOS) return;
    resolving = true;
    try {
      const res = await api.post(
        `/logistics/drivers/sos/${activeSOS.id}/resolve`,
        {
          status: "resolved",
        },
      );
      if (res.success) {
        toast.success(
          i18n.isBangla
            ? "জরুরি অ্যালার্ট সফলভাবে সমাধান ও বন্ধ করা হয়েছে"
            : "SOS alert resolved and closed",
        );
        activeSOS = null;
        selectedType = "";
        description = "";
      } else {
        toast.error(
          res.error ||
            (i18n.isBangla
              ? "অ্যালার্ট বন্ধ করা সম্ভব হয়নি"
              : "Failed to close SOS alert"),
        );
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "সার্ভারে যোগাযোগ ব্যর্থ হয়েছে"
          : "Server connection error",
      );
    } finally {
      resolving = false;
    }
  }

  function getCurrentLocation(): Promise<void> {
    return new Promise((resolve) => {
      if (!navigator.geolocation) {
        resolve();
        return;
      }
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          currentLat = pos.coords.latitude;
          currentLng = pos.coords.longitude;
          resolve();
        },
        () => resolve(),
        { enableHighAccuracy: true, timeout: 5000 },
      );
    });
  }

  async function triggerSOS() {
    if (!selectedType) {
      toast.error(
        i18n.isBangla
          ? "জরুরি অবস্থার ধরন নির্বাচন করুন"
          : "Please select an emergency type",
      );
      return;
    }
    triggering = true;
    await getCurrentLocation();
    try {
      const res = await api.post<SOSEvent>("/logistics/drivers/sos", {
        sos_type: selectedType,
        latitude: currentLat || 23.8103,
        longitude: currentLng || 90.4125,
        description: description || undefined,
      });
      if (res.success && res.data) {
        activeSOS = res.data;
        toast.success(
          i18n.isBangla
            ? "জরুরি সংকেত পাঠানো হয়েছে! সাহায্য আসছে।"
            : "SOS alert sent! Help is on the way.",
        );
      } else {
        toast.error(
          res.error ||
            (i18n.isBangla
              ? "সংকেত পাঠাতে ব্যর্থ"
              : "Failed to send SOS alert"),
        );
      }
    } catch {
      toast.error(i18n.isBangla ? "সার্ভারে সমস্যা হয়েছে" : "Server error");
    } finally {
      triggering = false;
    }
  }

  onMount(loadActiveSOS);
</script>

<svelte:head>
  <title>{i18n.isBangla ? "জরুরি সহায়তা" : "SOS Emergency"} | KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6">
  <div>
    <h1 class="text-xl font-bold text-slate-900">
      {i18n.isBangla ? "জরুরি সহায়তা" : "SOS Emergency Assistance"}
    </h1>
    <p class="text-sm text-slate-500 mt-1">
      {i18n.isBangla
        ? "বিপদে পড়লে তাৎক্ষণিক সাহায্যের জন্য জরুরি সংকেত পাঠান"
        : "Trigger an instant SOS alert if you need urgent safety assistance"}
    </p>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <div
        class="w-8 h-8 border-4 border-rose-500 border-t-transparent rounded-full animate-spin"
      ></div>
    </div>
  {:else if activeSOS && (activeSOS.status === "active" || activeSOS.status === "triggered" || activeSOS.status === "acknowledged")}
    <div
      class="bg-rose-50 rounded-2xl border border-rose-200 p-6 space-y-4 text-center"
    >
      <ShieldAlert class="w-16 h-16 text-rose-500 mx-auto animate-pulse" />
      <h2 class="text-lg font-bold text-rose-800">
        {i18n.isBangla ? "জরুরি সংকেত সক্রিয় আছে" : "SOS Alert Active"}
      </h2>
      <p class="text-sm text-rose-700">
        {i18n.isBangla
          ? "কন্ট্রোল রুম ও ইমার্জেন্সি রেসপন্স টিম আপনার লোকেশনে সাহায্য পাঠাচ্ছে। দয়া করে নিরাপদ স্থানে অবস্থান করুন।"
          : "Our safety control room and emergency response team are tracking your location. Please stay in a safe spot."}
      </p>

      <div
        class="flex items-center justify-center gap-2 text-sm text-rose-600 font-mono font-bold"
      >
        <MapPin class="w-4 h-4" />
        <span
          >{(activeSOS.latitude ?? 0).toFixed(4)}, {(
            activeSOS.longitude ?? 0
          ).toFixed(4)}</span
        >
      </div>

      <div
        class="pt-3 flex flex-col sm:flex-row items-center justify-center gap-3"
      >
        <a href="tel:999" class="w-full sm:w-auto">
          <Button
            class="bg-rose-600 hover:bg-rose-700 text-white w-full sm:w-auto px-6 h-12 text-sm font-bold"
          >
            <Phone class="w-5 h-5 mr-2" />
            {i18n.isBangla ? "৯৯৯ এ কল করুন" : "Call 999"}
          </Button>
        </a>
        <Button
          variant="outline"
          class="border-rose-200 bg-white hover:bg-rose-100 text-rose-700 w-full sm:w-auto px-6 h-12 text-sm font-bold cursor-pointer"
          onclick={resolveSOS}
          disabled={resolving}
        >
          <CheckCircle2 class="w-5 h-5 mr-2 text-rose-600" />
          <span>
            {resolving
              ? i18n.isBangla
                ? "বন্ধ করা হচ্ছে..."
                : "Resolving..."
              : i18n.isBangla
                ? "আমি এখন নিরাপদ"
                : "I Am Safe Now (Resolve)"}
          </span>
        </Button>
      </div>
    </div>
  {:else}
    <div class="space-y-4">
      <div
        class="bg-white rounded-2xl border border-slate-200/80 p-6 space-y-5"
      >
        <h2 class="text-base font-bold text-slate-900">
          {i18n.isBangla
            ? "জরুরি অবস্থার ধরন নির্বাচন করুন"
            : "Select Emergency Type"}
        </h2>

        <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
          {#each SOS_TYPES as sos}
            {@const SosIcon = sos.icon}
            <button
              type="button"
              class="p-4 rounded-xl border text-center transition-all cursor-pointer {selectedType ===
              sos.value
                ? 'border-rose-400 bg-rose-50'
                : 'border-slate-200/80 bg-white hover:border-slate-300'}"
              onclick={() => (selectedType = sos.value)}
            >
              <div
                class="w-10 h-10 rounded-full {sos.color} mx-auto flex items-center justify-center mb-2"
              >
                <SosIcon class="w-5 h-5 text-white" />
              </div>
              <span class="text-xs font-bold text-slate-800">{sos.label}</span>
            </button>
          {/each}
        </div>

        <div class="space-y-1.5">
          <label for="sos_desc" class="text-sm font-semibold text-slate-700">
            {i18n.isBangla ? "বিস্তারিত (ঐচ্ছিক)" : "Details (Optional)"}
          </label>
          <textarea
            id="sos_desc"
            bind:value={description}
            class="w-full px-3 py-2 rounded-xl border border-slate-200/80 text-sm resize-none focus:outline-none focus:ring-2 focus:ring-rose-300"
            rows="3"
            placeholder={i18n.isBangla
              ? "কি ঘটেছে সংক্ষেপে লিখুন..."
              : "Briefly describe what happened..."}></textarea>
        </div>

        <Button
          onclick={triggerSOS}
          class="w-full h-14 bg-rose-600 hover:bg-rose-700 text-white text-base font-bold rounded-2xl"
          disabled={triggering || !selectedType}
        >
          {#if triggering}
            <Loader2 class="w-5 h-5 mr-2 animate-spin" />
          {:else}
            <ShieldAlert class="w-5 h-5 mr-2" />
          {/if}
          {i18n.isBangla ? "জরুরি সংকেত পাঠান" : "Send SOS Alert"}
        </Button>
      </div>

      <div
        class="bg-amber-50 rounded-xl border border-amber-200 p-4 flex items-start gap-3"
      >
        <AlertTriangle class="w-5 h-5 text-amber-500 mt-0.5 shrink-0" />
        <div>
          <p class="text-sm font-bold text-amber-800">
            {i18n.isBangla ? "জরুরি নম্বর" : "Emergency Numbers"}
          </p>
          <p class="text-sm text-amber-700 mt-1">
            {i18n.isBangla ? "জাতীয় জরুরি সেবা:" : "National Emergency:"}
            <a href="tel:999" class="font-bold underline"
              >{i18n.isBangla ? "৯৯৯" : "999"}</a
            >
          </p>
          <p class="text-sm text-amber-700">
            {i18n.isBangla ? "ফায়ার সার্ভিস:" : "Fire Service:"}
            <a href="tel:16163" class="font-bold underline"
              >{i18n.isBangla ? "১৬১৬৩" : "16163"}</a
            >
          </p>
        </div>
      </div>
    </div>
  {/if}
</div>
