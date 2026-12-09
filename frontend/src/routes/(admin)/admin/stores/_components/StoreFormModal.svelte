<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import { Store, RefreshCw, X, Sparkles, BadgeCheck, Check, Tag, Flame, MapPin, Pill } from "lucide-svelte";
  import { BUSINESS_TYPES } from "../_lib/constants";
  import { userLocation, type PlaceSuggestion } from "$lib/stores/location.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { getStoreFormSchema } from "$lib/config/vertical-form-schemas";

  let { zones, globalCategories, modalOpen, modalMode, savingStore, formBusinessName = $bindable(), formBusinessType = $bindable(), formServiceIds = $bindable(), formPhone = $bindable(), formEmail = $bindable(), formFullAddress = $bindable(), formLatitude = $bindable(), formLongitude = $bindable(), formDescription = $bindable(), formZoneId = $bindable(), formCommissionRate = $bindable(), formPrepTimeAvg = $bindable(), formStatus = $bindable(), formIsVerified = $bindable(), formIsFeatured = $bindable(), formIsBusy = $bindable(), formGlobalCategoryIds = $bindable(), formDrugLicenseNumber = $bindable(""), closeFormModal, toggleGlobalCategory, toggleServiceId, handleSaveStore }: { zones: any; globalCategories: any; modalOpen: any; modalMode: any; savingStore: any; formBusinessName: any; formBusinessType: any; formServiceIds: string[]; formPhone: any; formEmail: any; formFullAddress: any; formLatitude: any; formLongitude: any; formDescription: any; formZoneId: any; formCommissionRate: any; formPrepTimeAvg: any; formStatus: any; formIsVerified: any; formIsFeatured: any; formIsBusy: any; formGlobalCategoryIds: any; formDrugLicenseNumber?: string; closeFormModal: any; toggleGlobalCategory: any; toggleServiceId: (slug: string) => void; handleSaveStore: any } = $props();

  const storeSchema = $derived(getStoreFormSchema(formServiceIds, country.current));
  const pharmacyField = $derived(storeSchema.find((f) => f.key === "drug_license_number" && f.visible));

  let addrSuggestions = $state<PlaceSuggestion[]>([]);
  let searchingAddr = $state(false);
  let showAddrDropdown = $state(false);
  let addrTimer: ReturnType<typeof setTimeout> | undefined;
  let addrAbort: AbortController | undefined;

  function handleAddressInput(val: string) {
    formFullAddress = val;
    formLatitude = null;
    formLongitude = null;
    clearTimeout(addrTimer);
    addrAbort?.abort();
    const q = val.trim();
    if (q.length < 3) {
      addrSuggestions = [];
      showAddrDropdown = false;
      searchingAddr = false;
      return;
    }
    searchingAddr = true;
    addrTimer = setTimeout(async () => {
      addrAbort = new AbortController();
      try {
        const results = await userLocation.searchPlaces(q, { signal: addrAbort.signal });
        addrSuggestions = results;
        showAddrDropdown = results.length > 0;
      } catch {
        addrSuggestions = [];
        showAddrDropdown = false;
      } finally {
        searchingAddr = false;
      }
    }, 320);
  }

  function pickAddressSuggestion(s: PlaceSuggestion) {
    formFullAddress = s.address || s.title;
    formLatitude = s.lat;
    formLongitude = s.lng;
    showAddrDropdown = false;
    addrSuggestions = [];
  }
</script>

{#if modalOpen}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4"
    role="dialog"
    aria-modal="true"
    aria-labelledby="store-modal-title"
  >
    <!-- Backdrop button -->
    <button
      type="button"
      aria-label="Close modal"
      onclick={closeFormModal}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>

    <!-- Dialog Panel -->
    <div
      class="relative z-10 w-full max-w-2xl max-h-[90vh] flex flex-col rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <!-- Modal Header -->
      <div
        class="flex items-center justify-between px-6 py-4 border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
      >
        <div class="flex items-center gap-3">
          <div
            class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center"
          >
            <Store class="w-5 h-5" />
          </div>
          <div>
            <h2
              id="store-modal-title"
              class="text-base font-black text-slate-900 dark:text-white"
            >
              {modalMode === "create"
                ? "Add New Store"
                : "Edit Store Details"}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {modalMode === "create"
                ? "Register a new merchant or store on the marketplace"
                : "Update store profile, commission, zone, and global categories"}
            </p>
          </div>
        </div>

        <button
          type="button"
          onclick={closeFormModal}
          disabled={savingStore}
          aria-label="Close"
          class="p-2 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/60 dark:hover:bg-slate-800 transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Form Body -->
      <form
        onsubmit={handleSaveStore}
        class="flex flex-col flex-1 overflow-hidden"
      >
        <div class="overflow-y-auto px-6 py-5 space-y-5">
          <!-- Basic Info -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5 sm:col-span-2">
              <label
                for="store-business-name"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Store Name <span class="text-rose-500">*</span>
              </label>
              <input
                id="store-business-name"
                type="text"
                required
                bind:value={formBusinessName}
                placeholder="e.g. Kazi Biryani House"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5 sm:col-span-2">
              <div class="flex items-center justify-between gap-2">
                <span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
                  Services Offered <span class="text-rose-500">*</span>
                </span>
                <span class="text-[10px] text-slate-400 dark:text-slate-500">
                  Primary: <span class="font-bold">{formBusinessType}</span>
                </span>
              </div>
              <div class="flex flex-wrap gap-2">
                {#each BUSINESS_TYPES as bt (bt.value)}
                  {@const selected = formServiceIds.includes(bt.value)}
                  <button
                    type="button"
                    onclick={() => toggleServiceId(bt.value)}
                    aria-pressed={selected}
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
                      ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
                      : 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
                  >
                    {#if selected}<Check class="w-3.5 h-3.5" />{/if}
                    <span>{bt.label}</span>
                  </button>
                {/each}
              </div>
              <p class="text-[10px] text-slate-400 dark:text-slate-500">
                A Superstore can offer more than one — e.g. Grocery + Pharmacy. The first selected becomes the primary business type.
              </p>
            </div>

            {#if pharmacyField}
              <div class="space-y-1.5 sm:col-span-2">
                <label
                  for="store-drug-license"
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300"
                >
                  <Pill class="w-3.5 h-3.5 text-emerald-600" />
                  {pharmacyField.labelEn}
                  {#if pharmacyField.required}<span class="text-rose-500">*</span>{/if}
                </label>
                <input
                  id="store-drug-license"
                  type="text"
                  required={pharmacyField.required}
                  bind:value={formDrugLicenseNumber}
                  placeholder="e.g. DL-2024-000123"
                  class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
                />
              </div>
            {/if}

            <div class="space-y-1.5">
              <label
                for="store-zone-id"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Service Zone
              </label>
              <select
                id="store-zone-id"
                bind:value={formZoneId}
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              >
                <option value="">Select Zone</option>
                {#each zones as z}
                  <option value={z.id}>
                    {z.name}{z.city_name ? ` (${z.city_name})` : ""}
                  </option>
                {/each}
              </select>
            </div>

            <div class="space-y-1.5">
              <label
                for="store-phone"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Phone Number
              </label>
              <input
                id="store-phone"
                type="tel"
                bind:value={formPhone}
                placeholder="+880... / +44... / +1..."
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-email"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Email
              </label>
              <input
                id="store-email"
                type="email"
                bind:value={formEmail}
                placeholder="store@example.com"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5 sm:col-span-2 relative">
              <div class="flex items-center justify-between gap-2">
                <label
                  for="store-address"
                  class="block text-xs font-bold text-slate-700 dark:text-slate-300"
                >
                  Full Address (selecting a suggestion also updates the map location)
                </label>
                {#if formLatitude != null && formLongitude != null}
                  <span class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 inline-flex items-center gap-1">
                    <MapPin class="w-3 h-3 shrink-0" />
                    <span>{Number(formLatitude).toFixed(4)}, {Number(formLongitude).toFixed(4)}</span>
                  </span>
                {/if}
              </div>
              <div class="relative">
                <input
                  id="store-address"
                  type="text"
                  value={formFullAddress}
                  oninput={(e) => handleAddressInput((e.currentTarget as HTMLInputElement).value)}
                  onblur={() => setTimeout(() => (showAddrDropdown = false), 180)}
                  placeholder="Enter address (e.g. College Road, Debiganj)..."
                  autocomplete="off"
                  class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
                />
                {#if searchingAddr}
                  <span class="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] text-slate-400">Searching...</span>
                {/if}
                {#if showAddrDropdown && addrSuggestions.length > 0}
                  <div class="absolute left-0 right-0 top-full mt-1 z-30 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-xl max-h-56 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
                    {#each addrSuggestions as sug}
                      <button
                        type="button"
                        onmousedown={() => pickAddressSuggestion(sug)}
                        class="w-full text-left px-3.5 py-2.5 hover:bg-slate-50 dark:hover:bg-slate-800 flex items-start gap-2.5 cursor-pointer"
                      >
                        <MapPin class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
                        <div class="min-w-0">
                          <div class="text-xs font-bold text-slate-900 dark:text-white truncate">{sug.title}</div>
                          {#if sug.subtitle}
                            <div class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{sug.subtitle}</div>
                          {/if}
                        </div>
                      </button>
                    {/each}
                  </div>
                {/if}
              </div>
            </div>

            <div class="space-y-1.5 sm:col-span-2">
              <label
                for="store-description"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Description
              </label>
              <textarea
                id="store-description"
                rows={2}
                bind:value={formDescription}
                placeholder="Enter a short description or specialty of the store..."
                class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] resize-none"
              ></textarea>
            </div>
          </div>

          <!-- Operations & Status -->
          <div
            class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-3 border-t border-slate-100 dark:border-slate-800"
          >
            <div class="space-y-1.5">
              <label
                for="store-commission"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Commission Rate (%)
              </label>
              <input
                id="store-commission"
                type="number"
                min="0"
                max="100"
                step="0.5"
                bind:value={formCommissionRate}
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-prep-time"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Avg Prep Time (min)
              </label>
              <input
                id="store-prep-time"
                type="number"
                min="1"
                max="360"
                step="1"
                bind:value={formPrepTimeAvg}
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-status"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                Status
              </label>
              <select
                id="store-status"
                bind:value={formStatus}
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              >
                <option value="active">Active</option>
                <option value="pending">Pending</option>
                <option value="suspended">Suspended</option>
                <option value="closed">Closed</option>
              </select>
            </div>
          </div>

          <!-- Flags / Switches -->
          <div
            class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-3 border-t border-slate-100 dark:border-slate-800"
          >
            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-verified"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <BadgeCheck class="w-3.5 h-3.5 text-sky-500" />
                  <span>Verified</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  Show blue badge
                </span>
              </label>
              <Switch id="switch-verified" bind:checked={formIsVerified} />
            </div>

            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-featured"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <Sparkles class="w-3.5 h-3.5 text-amber-500" />
                  <span>Homepage Featured</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  Show in top listings
                </span>
              </label>
              <Switch id="switch-featured" bind:checked={formIsFeatured} />
            </div>

            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-busy"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <Flame class="w-3.5 h-3.5 text-amber-600" />
                  <span>Busy Mode</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  High order volume
                </span>
              </label>
              <Switch id="switch-busy" bind:checked={formIsBusy} />
            </div>
          </div>

          <!-- Global Categories Multi-Select Chips -->
          <div class="pt-3 border-t border-slate-100 dark:border-slate-800 space-y-2.5">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5">
                <Tag class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
                <span
                  class="text-xs font-bold text-slate-800 dark:text-slate-200"
                >
                  Homepage Global Category Mapping
                </span>
                {#if formGlobalCategoryIds.length > 0}
                  <Badge
                    class="text-[10px] bg-violet-50 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 border border-violet-200 dark:border-violet-500/30"
                  >
                    {formatNumber(formGlobalCategoryIds.length)} selected
                  </Badge>
                {/if}
              </div>

              {#if formGlobalCategoryIds.length > 0}
                <button
                  type="button"
                  onclick={() => (formGlobalCategoryIds = [])}
                  class="text-[11px] font-semibold text-rose-500 hover:underline cursor-pointer"
                >
                  Clear All
                </button>
              {/if}
            </div>

            {#if globalCategories.length > 0}
              <div class="flex flex-wrap gap-2">
                {#each globalCategories as cat (cat.id)}
                  {@const selected = formGlobalCategoryIds.includes(cat.id)}
                  <button
                    type="button"
                    onclick={() => toggleGlobalCategory(cat.id)}
                    aria-pressed={selected}
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
                      ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
                      : 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50 dark:hover:border-violet-500/50'}"
                  >
                    {#if selected}
                      <Check class="w-3.5 h-3.5" />
                    {/if}
                    <span>{cat.name_bn || cat.name}</span>
                  </button>
                {/each}
              </div>
            {:else}
              <p
                class="text-xs text-slate-400 dark:text-slate-500 italic bg-slate-50 dark:bg-slate-950 rounded-xl px-3 py-2.5 border border-dashed border-slate-200 dark:border-slate-800"
              >
                No global categories found.
              </p>
            {/if}
          </div>
        </div>

        <!-- Modal Footer -->
        <div
          class="flex items-center justify-end gap-2.5 px-6 py-4 border-t border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
        >
          <Button
            type="button"
            variant="outline"
            onclick={closeFormModal}
            disabled={savingStore}
            class="rounded-xl h-10 px-4 text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={savingStore}
            class="rounded-xl h-10 px-5 text-xs font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer"
          >
            {#if savingStore}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>Saving...</span>
            {:else}
              <Check class="w-4 h-4" />
              <span>
                {modalMode === "create"
                  ? "Create Store"
                  : "Save Changes"}
              </span>
            {/if}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}
