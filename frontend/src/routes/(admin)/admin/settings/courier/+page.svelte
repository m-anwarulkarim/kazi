<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import {
    Card,
    CardHeader,
    CardTitle,
    CardContent,
  } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { toast } from "svelte-sonner";
  import {
    Truck,
    KeyRound,
    Globe,
    FileText,
    Save,
    ArrowLeft,
    RefreshCw,
    CheckCircle2,
    Eye,
    EyeOff,
    ExternalLink,
    Sliders,
    Copy,
    ShieldCheck,
    AlertTriangle,
    Webhook,
  } from "lucide-svelte";

  interface CourierSettings {
    steadfast_api_key: string;
    steadfast_secret_key: string;
    steadfast_base_url: string;
    default_note: string;
    dhaka_charge?: number;
    outside_dhaka_charge?: number;
    webhook_secret?: string;
    mode?: string;
    api_connected?: boolean;
    webhook_url?: string;
  }

  interface CourierTestResult {
    connected: boolean;
    mode: string;
    provider: string;
    message: string;
    balance?: number;
    latency_ms: number;
  }

  let loading = $state(true);
  let saving = $state(false);
  let testing = $state(false);
  let showSecret = $state(false);
  let showWebhookSecret = $state(false);

  let apiKey = $state("");
  let secretKey = $state("");
  let baseUrl = $state("https://portal.packzy.com/api/v1");
  let defaultNote = $state(
    "Handle with care - KAZI SuperApp Priority Delivery",
  );
  let dhakaCharge = $state(60);
  let outsideDhakaCharge = $state(120);
  let webhookSecret = $state("");
  let webhookPath = $state("/api/v1/webhooks/courier/steadfast");
  let apiMode = $state("sandbox");
  let apiConnected = $state(false);
  let testResult = $state<CourierTestResult | null>(null);

  // Pathao & RedX Partner Settings
  let pathaoEnabled = $state(false);
  let pathaoClientId = $state("");
  let pathaoClientSecret = $state("");
  let pathaoUsername = $state("");
  let pathaoPassword = $state("");
  let pathaoStoreId = $state("");
  let redxEnabled = $state(false);
  let redxApiToken = $state("");
  let redxSandbox = $state(true);

  async function loadSettings() {
    try {
      loading = true;
      const [res, partnerRes] = await Promise.all([
        api.get<CourierSettings>("/admin/courier/settings"),
        api.get<Record<string, any>>("/admin/system-settings/courier-partners"),
      ]);
      if (res.success && res.data) {
        apiKey = res.data.steadfast_api_key || "";
        secretKey = res.data.steadfast_secret_key || "";
        baseUrl =
          res.data.steadfast_base_url || "https://portal.packzy.com/api/v1";
        defaultNote =
          res.data.default_note ||
          "Handle with care - KAZI SuperApp Priority Delivery";
        dhakaCharge = res.data.dhaka_charge ?? 60;
        outsideDhakaCharge = res.data.outside_dhaka_charge ?? 120;
        webhookSecret = res.data.webhook_secret || "";
        webhookPath = res.data.webhook_url || "/api/v1/webhooks/courier/steadfast";
        apiMode = res.data.mode || "sandbox";
        apiConnected = Boolean(res.data.api_connected);
      }
      if (partnerRes.success && partnerRes.data) {
        pathaoEnabled = Boolean(partnerRes.data.pathao_enabled);
        pathaoClientId = partnerRes.data.pathao_client_id || "";
        pathaoClientSecret = partnerRes.data.pathao_client_secret || "";
        pathaoUsername = partnerRes.data.pathao_username || "";
        pathaoPassword = partnerRes.data.pathao_password || "";
        pathaoStoreId = partnerRes.data.pathao_store_id || "";
        redxEnabled = Boolean(partnerRes.data.redx_enabled);
        redxApiToken = partnerRes.data.redx_api_token || "";
        redxSandbox = partnerRes.data.redx_sandbox ?? true;
      }
    } catch (err) {
      toast.error(t('p4_toast_20e38f54'));
    } finally {
      loading = false;
    }
  }

  async function saveSettings(e?: Event) {
    if (e) e.preventDefault();
    try {
      saving = true;
      const [res, partnerRes] = await Promise.all([
        api.put("/admin/courier/settings", {
          steadfast_api_key: apiKey.trim(),
          steadfast_secret_key: secretKey.trim(),
          steadfast_base_url: baseUrl.trim(),
          default_note: defaultNote.trim(),
          dhaka_charge: Number(dhakaCharge) || 60,
          outside_dhaka_charge: Number(outsideDhakaCharge) || 120,
          webhook_secret: webhookSecret.trim(),
        }),
        api.put("/admin/system-settings/courier-partners", {
          pathao_enabled: pathaoEnabled,
          pathao_client_id: pathaoClientId.trim(),
          pathao_client_secret: pathaoClientSecret.trim(),
          pathao_username: pathaoUsername.trim(),
          pathao_password: pathaoPassword.trim(),
          pathao_store_id: pathaoStoreId.trim(),
          redx_enabled: redxEnabled,
          redx_api_token: redxApiToken.trim(),
          redx_sandbox: redxSandbox,
        }),
      ]);
      if (res.success && partnerRes.success) {
        toast.success(t('p4_toast_6f5e51ad'));
        await loadSettings();
      } else {
        toast.error(res.error || partnerRes.error || "Save failed");
      }
    } catch (err) {
      toast.error(t('p4_toast_b2b90f72'));
    } finally {
      saving = false;
    }
  }

  async function testConnection() {
    try {
      testing = true;
      const res = await api.post<CourierTestResult>("/admin/courier/test", {});
      if (res.success && res.data) {
        testResult = res.data;
        apiMode = res.data.mode || apiMode;
        apiConnected = Boolean(res.data.connected);
        if (res.data.connected) {
          toast.success(res.data.message);
        } else {
          toast.info(res.data.message);
        }
      } else {
        toast.error(res.error || "No response from server");
      }
    } catch (err) {
      toast.error(t('p4_toast_9d822617'));
    } finally {
      testing = false;
    }
  }

  function copyWebhookUrl() {
    const full = `${window.location.origin}${webhookPath}`;
    navigator.clipboard.writeText(full);
    toast.success(t('p4_toast_c2bebb55'));
  }

  onMount(() => {
    loadSettings();
  });
</script>

<svelte:head>
  <title>Courier API Configuration | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
  <!-- Top Navigation Breadcrumb / Header -->
  <div
    class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
  >
    <div>
      <div class="flex items-center gap-3 mb-2">
        <a
          href="/admin/settings"
          class="inline-flex items-center gap-1.5 text-xs font-bold text-[#5B4DFF] hover:underline transition-colors"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          <span>Back to All Settings</span>
        </a>
        <span class="text-slate-300">|</span>
        <a
          href="/admin/courier-hub"
          class="inline-flex items-center gap-1 text-xs font-semibold text-slate-500 hover:text-[#5B4DFF] transition-colors"
        >
          <span>Consignment Hub</span>
          <ExternalLink class="w-3 h-3" />
        </a>
      </div>
      <h1
        class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5"
      >
        <Sliders class="w-7 h-7 text-[#5B4DFF]" />
        <span>3PL Courier Integration Settings</span>
      </h1>
      <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
        Manage Steadfast, Pathao, and other 3PL courier parcel booking API
        credentials
      </p>
    </div>

    <div class="flex items-center gap-3">
      <Button
        variant="outline"
        class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs h-10 px-4"
        onclick={testConnection}
        disabled={testing}
      >
        <RefreshCw class="w-3.5 h-3.5 mr-1.5 {testing ? 'animate-spin' : ''}" />
        <span>Test API</span>
      </Button>

      <Button
        class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 px-5 shadow-md shadow-[#5B4DFF]/25 font-medium flex items-center gap-1.5"
        onclick={saveSettings}
        disabled={saving}
      >
        <Save class="w-3.5 h-3.5" />
        <span>{saving ? "Saving..." : "Save Settings"}</span>
      </Button>
    </div>
  </div>

  <!-- Dynamic Status Card (Never Hardcoded!) -->
  <div
    class="p-5 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs flex flex-col sm:flex-row sm:items-center justify-between gap-3"
  >
    <div class="flex items-center gap-3.5">
      <div
        class="w-11 h-11 rounded-xl {apiConnected ? 'bg-emerald-50 text-emerald-600' : 'bg-amber-50 text-amber-600'} flex items-center justify-center font-bold"
      >
        <Truck class="w-6 h-6" />
      </div>
      <div>
        <div class="flex items-center gap-2">
          <h3 class="font-bold text-slate-900 dark:text-white text-sm">
            Steadfast / Pathao / RedX 3PL Gateway
          </h3>
          {#if apiConnected}
            <Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-semibold">
              Live API Active
            </Badge>
          {:else if apiMode === "not_configured"}
            <Badge class="bg-rose-50 text-rose-700 border-rose-200 text-[10px] font-semibold">
              Not Configured
            </Badge>
          {:else}
            <Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-semibold">
              Sandbox Mode
            </Badge>
          {/if}
        </div>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {apiConnected
            ? "Live API credentials verified — bookings go directly to the 3PL server."
            : "Using test/sandbox key — enter a live API key for production bookings."}
        </p>
      </div>
    </div>

    <div
      class="flex items-center gap-1.5 text-xs font-semibold {apiConnected ? 'text-emerald-600' : 'text-amber-600'}"
    >
      <span class="w-2 h-2 rounded-full {apiConnected ? 'bg-emerald-500 animate-pulse' : 'bg-amber-500'}"></span>
      <span>{apiConnected ? "Live Integration" : "Sandbox Safe Mode"}</span>
    </div>
  </div>

  {#if testResult}
    <div
      class="p-4 rounded-2xl border text-xs flex items-start gap-3 {testResult.connected
        ? 'bg-emerald-50 border-emerald-200 text-emerald-800'
        : 'bg-amber-50 border-amber-200 text-amber-900'}"
    >
      {#if testResult.connected}
        <ShieldCheck class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
      {:else}
        <AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
      {/if}
      <div>
        <div class="font-bold">
          API Test Result ({testResult.mode.toUpperCase()} • {testResult.latency_ms}ms)
        </div>
        <p class="mt-0.5">{testResult.message}</p>
      </div>
    </div>
  {/if}

  {#if loading}
    <div class="py-20 text-center text-slate-400">
      <RefreshCw class="w-7 h-7 animate-spin mx-auto text-[#5B4DFF] mb-2" />
      <p class="text-xs">Loading courier settings...</p>
    </div>
  {:else}
    <!-- Main Form Grid -->
    <form onsubmit={saveSettings} class="space-y-6">
      <!-- Steadfast API Credentials Card -->
      <Card
        class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden"
      >
        <CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
          <CardTitle
            class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2"
          >
            <KeyRound class="w-4 h-4 text-[#5B4DFF]" />
            <span>Steadfast API Credentials</span>
          </CardTitle>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            Enter your API Key and Secret Key from the Steadfast Merchant Dashboard
          </p>
        </CardHeader>
        <CardContent class="p-6 space-y-5">
          <!-- Base URL -->
          <div>
            <label
              for="base-url-input"
              class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              API Base URL
            </label>
            <div class="relative">
              <Globe
                class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
              />
              <Input
                id="base-url-input"
                bind:value={baseUrl}
                placeholder="https://api.steadfast.com.bd/v1"
                class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
              />
            </div>
            <p class="text-[11px] text-slate-400 mt-1">
              Default: <code>https://api.steadfast.com.bd/v1</code>
            </p>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <!-- API Key -->
            <div>
              <label
                for="api-key-input"
                class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5"
              >
                Steadfast API Key
              </label>
              <div class="relative">
                <KeyRound
                  class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
                />
                <Input
                  id="api-key-input"
                  bind:value={apiKey}
                  placeholder="e.g. sf_live_xxxxxxxxxxxxxxxx"
                  class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
                />
              </div>
            </div>

            <!-- Secret Key -->
            <div>
              <label
                for="secret-key-input"
                class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5"
              >
                Steadfast Secret Key
              </label>
              <div class="relative">
                <Input
                  id="secret-key-input"
                  type={showSecret ? "text" : "password"}
                  bind:value={secretKey}
                  placeholder="e.g. sf_sec_xxxxxxxxxxxxxxxx"
                  class="pr-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
                />
                <button
                  type="button"
                  onclick={() => (showSecret = !showSecret)}
                  class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
                >
                  {#if showSecret}
                    <EyeOff class="w-4 h-4" />
                  {:else}
                    <Eye class="w-4 h-4" />
                  {/if}
                </button>
              </div>
            </div>
          </div>

          <!-- Delivery Zone Charges & Webhook Config -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-5 pt-2 border-t border-slate-100 dark:border-slate-800">
            <div>
              <label for="dhaka-charge-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
                Inside Dhaka Courier Charge (৳)
              </label>
              <Input
                id="dhaka-charge-input"
                type="number"
                step="0.01"
                min="0"
                inputmode="decimal"
                bind:value={dhakaCharge}
                class="h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs"
              />
            </div>

            <div>
              <label for="outside-dhaka-charge-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
                Outside Dhaka Courier Charge (৳)
              </label>
              <Input
                id="outside-dhaka-charge-input"
                type="number"
                step="0.01"
                min="0"
                inputmode="decimal"
                bind:value={outsideDhakaCharge}
                class="h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs"
              />
            </div>
          </div>

          <!-- Webhook Callback URL & Secret -->
          <div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200/80 dark:border-slate-700 space-y-3">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-white">
                <Webhook class="w-4 h-4 text-[#5B4DFF]" />
                <span>3PL Webhook Callback (Auto Status Update)</span>
              </div>
              <Button type="button" variant="outline" size="sm" class="h-7 text-[11px] rounded-lg" onclick={copyWebhookUrl}>
                <Copy class="w-3 h-3 mr-1" />
                <span>Copy URL</span>
              </Button>
            </div>
            <div class="text-[11px] font-mono bg-white dark:bg-slate-900 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 break-all">
              POST {webhookPath}
            </div>
            <div class="relative">
              <Input
                id="webhook-secret-input"
                type={showWebhookSecret ? "text" : "password"}
                bind:value={webhookSecret}
                placeholder="Optional Webhook Secret Token (Authorization: Bearer ...)"
                class="pr-10 h-10 bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-mono"
              />
              <button
                type="button"
                onclick={() => (showWebhookSecret = !showWebhookSecret)}
                class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
              >
                {#if showWebhookSecret}
                  <EyeOff class="w-4 h-4" />
                {:else}
                  <Eye class="w-4 h-4" />
                {/if}
              </button>
            </div>
          </div>

          <!-- Default Parcel Note -->
          <div>
            <label
              for="default-note-input"
              class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              Default Parcel Delivery Note
            </label>
            <div class="relative">
              <FileText
                class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
              />
              <Input
                id="default-note-input"
                bind:value={defaultNote}
                placeholder="Handle with care - KAZI SuperApp Priority Delivery"
                class="pl-10 h-11 bg-slate-50 dark:bg-slate-800/60 border-slate-200 dark:border-slate-700 rounded-xl text-xs"
              />
            </div>
            <p class="text-[11px] text-slate-400 mt-1">
              This instruction will be attached for the courier rider with every booking consignment.
            </p>
          </div>
        </CardContent>
      </Card>

      <!-- Other Providers Configuration Card (Pathao & RedX) -->
      <Card
        class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden"
      >
        <CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
          <CardTitle
            class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2"
          >
            <Truck class="w-4 h-4 text-[#5B4DFF]" />
            <span>Pathao Courier & RedX Integration</span>
          </CardTitle>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            Configure multi-courier routing and backup 3PL provider credentials
          </p>
        </CardHeader>
        <CardContent class="p-6 grid grid-cols-1 md:grid-cols-2 gap-6">
          <!-- Pathao Courier -->
          <div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 space-y-3">
            <div class="flex items-center justify-between">
              <div>
                <div class="font-bold text-sm text-slate-900 dark:text-white">Pathao Courier</div>
                <div class="text-[11px] text-slate-500">On-demand & express 3PL API</div>
              </div>
              <label class="inline-flex items-center gap-2 text-xs font-bold cursor-pointer">
                <input type="checkbox" bind:checked={pathaoEnabled} class="rounded accent-[#5B4DFF]" />
                <span class={pathaoEnabled ? "text-emerald-600" : "text-slate-400"}>{pathaoEnabled ? "Active" : "Off"}</span>
              </label>
            </div>
            <Input bind:value={pathaoClientId} placeholder="Pathao Client ID" class="h-10 bg-white rounded-xl text-xs font-mono" />
            <Input type="password" bind:value={pathaoClientSecret} placeholder="Pathao Client Secret" class="h-10 bg-white rounded-xl text-xs font-mono" />
            <Input bind:value={pathaoUsername} placeholder="Pathao Merchant Username (email)" class="h-10 bg-white rounded-xl text-xs font-mono" />
            <Input type="password" bind:value={pathaoPassword} placeholder="Pathao Merchant Password" class="h-10 bg-white rounded-xl text-xs font-mono" />
            <Input bind:value={pathaoStoreId} placeholder="Pathao Store ID (e.g. 123456)" class="h-10 bg-white rounded-xl text-xs font-mono" />
          </div>

          <!-- RedX Logistics -->
          <div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 space-y-3">
            <div class="flex items-center justify-between">
              <div>
                <div class="font-bold text-sm text-slate-900 dark:text-white">RedX Logistics</div>
                <div class="text-[11px] text-slate-500">Nationwide door-to-door parcel API</div>
              </div>
              <label class="inline-flex items-center gap-2 text-xs font-bold cursor-pointer">
                <input type="checkbox" bind:checked={redxEnabled} class="rounded accent-[#5B4DFF]" />
                <span class={redxEnabled ? "text-emerald-600" : "text-slate-400"}>{redxEnabled ? "Active" : "Off"}</span>
              </label>
            </div>
            <Input type="password" bind:value={redxApiToken} placeholder="RedX API Access Token (Bearer)" class="h-10 bg-white rounded-xl text-xs font-mono" />
            <label class="flex items-center gap-2 text-xs text-slate-600 pt-1 cursor-pointer">
              <input type="checkbox" bind:checked={redxSandbox} class="rounded accent-[#5B4DFF]" />
              <span>Use RedX Sandbox / Test Mode</span>
            </label>
          </div>
        </CardContent>
      </Card>

      <!-- Submit Button in Footer -->
      <div class="flex justify-end gap-3 pt-2">
        <Button
          type="submit"
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-11 px-6 shadow-md shadow-[#5B4DFF]/25 font-semibold flex items-center gap-2"
          disabled={saving}
        >
          <Save class="w-4 h-4" />
          <span>{saving ? "Saving..." : "Save Settings"}</span>
        </Button>
      </div>
    </form>
  {/if}
</div>
