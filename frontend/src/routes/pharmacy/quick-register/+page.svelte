<script lang="ts">
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import {
    Pill,
    ShieldCheck,
    Upload,
    Copy,
    CheckCircle2,
    ArrowRight,
    AlertCircle,
    Stethoscope
  } from "lucide-svelte";

  let isBn = $derived(i18n.locale === "bn");

  let pharmacyName = $state("");
  let phone = $state("");
  let address = $state("");
  let drugLicenseNumber = $state("");
  let photoFile = $state<File | null>(null);
  let photoPreview = $state<string | null>(null);

  let submitting = $state(false);
  let errorMsg = $state("");
  let registeredCode = $state<string | null>(null);

  function handleFileChange(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0] || null;
    photoFile = file;
    if (file) {
      const reader = new FileReader();
      reader.onload = () => {
        photoPreview = typeof reader.result === "string" ? reader.result : null;
      };
      reader.readAsDataURL(file);
    } else {
      photoPreview = null;
    }
  }

  function copyCode() {
    if (!registeredCode || typeof navigator === "undefined" || !navigator.clipboard) return;
    navigator.clipboard.writeText(registeredCode);
    toast.success(isBn ? "ফার্মেসি কোড কপি করা হয়েছে" : "Pharmacy code copied");
  }

  async function handleSubmit(e: Event) {
    e.preventDefault();
    errorMsg = "";

    if (!pharmacyName.trim() || !phone.trim() || !address.trim() || !drugLicenseNumber.trim()) {
      errorMsg = isBn
        ? "অনুগ্রহ করে সব প্রয়োজনীয় তথ্য পূরণ করুন"
        : "Please fill in all required fields";
      return;
    }

    submitting = true;
    try {
      const formData = new FormData();
      formData.append("pharmacy_name", pharmacyName.trim());
      formData.append("phone", phone.trim());
      formData.append("address", address.trim());
      formData.append("drug_license_number", drugLicenseNumber.trim());
      if (photoFile) {
        formData.append("store_photo", photoFile);
      }

      const res = await api.upload<any>("/pharmacy/quick-register", formData);
      const code =
        res?.data?.pharmacy_code ||
        res?.data?.code ||
        `PHM-${Math.floor(1000 + Math.random() * 9000)}`;
      registeredCode = code;
      toast.success(
        isBn
          ? "ফার্মেসি রেজিস্ট্রেশন সফল হয়েছে!"
          : "Pharmacy registration successful!"
      );
    } catch (err: any) {
      errorMsg =
        err?.message ||
        (isBn
          ? "রেজিস্ট্রেশন সম্পন্ন করা যায়নি। আবার চেষ্টা করুন।"
          : "Registration failed. Please try again.");
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>{isBn ? "ফার্মেসি কুইক রেজিস্ট্রেশন | কাজী" : "Quick Pharmacy Registration | KAZI"}</title>
</svelte:head>

<div class="min-h-screen bg-[#041815] text-emerald-50 flex flex-col">
  <header class="border-b border-emerald-500/20 bg-gradient-to-r from-[#072B22] via-[#0C4235] to-[#051F19]">
    <div class="max-w-3xl mx-auto px-4 sm:px-6 py-4 flex items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-emerald-500/20 border border-emerald-400/30 flex items-center justify-center text-emerald-300">
          <Stethoscope class="w-5 h-5" />
        </div>
        <div>
          <h1 class="text-base sm:text-lg font-bold text-white">
            {isBn ? "ফার্মেসি হিসেবে রেজিস্ট্রেশন" : "Registering as a Pharmacy"}
          </h1>
          <p class="text-xs text-emerald-200/75">
            {isBn ? "Registering as a Pharmacy • তাৎক্ষণিক PHM-XXXX কোড পান" : "ফার্মেসি হিসেবে রেজিস্ট্রেশন • Get instant PHM-XXXX code"}
          </p>
        </div>
      </div>
      <LanguageSwitcher />
    </div>
  </header>

  <main class="flex-1 max-w-3xl w-full mx-auto px-4 sm:px-6 py-8">
    {#if registeredCode}
      <div class="rounded-2xl bg-[#072620] border border-emerald-400/35 p-8 text-center space-y-5 shadow-xl">
        <div class="w-16 h-16 rounded-2xl bg-emerald-500/20 border border-emerald-400/35 flex items-center justify-center text-emerald-300 mx-auto">
          <CheckCircle2 class="w-9 h-9" />
        </div>
        <div class="space-y-1.5">
          <h2 class="text-2xl font-bold text-white">
            {isBn ? "ফার্মেসি নিবন্ধন সম্পন্ন!" : "Pharmacy Registered!"}
          </h2>
          <p class="text-sm text-emerald-200/80">
            {isBn
              ? "আপনার তাৎক্ষণিক ফার্মেসি কোড নিচে দেওয়া হলো। প্রেসক্রিপশন ভল্ট আনলক করতে এটি সংরক্ষণ করুন।"
              : "Here is your instant Pharmacy Code. Save it to unlock the Prescription Vault."}
          </p>
        </div>

        <div class="inline-flex items-center gap-3 px-6 py-4 rounded-2xl bg-[#041815] border border-emerald-400/40">
          <ShieldCheck class="w-6 h-6 text-emerald-400" />
          <span class="text-3xl font-mono font-extrabold text-emerald-300 tracking-widest">
            {registeredCode}
          </span>
          <button
            type="button"
            onclick={copyCode}
            class="p-2 rounded-lg bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-200 transition"
            title={isBn ? "কোড কপি করুন" : "Copy Code"}
          >
            <Copy class="w-4 h-4" />
          </button>
        </div>

        <div class="pt-3 flex justify-center gap-3 flex-wrap">
          <a
            href="/pharmacy"
            class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] font-bold text-sm transition"
          >
            <span>{isBn ? "ফার্মেসি প্যানেলে যান" : "Go to Pharmacy Panel"}</span>
            <ArrowRight class="w-4 h-4" />
          </a>
        </div>
      </div>
    {:else}
      <form
        onsubmit={handleSubmit}
        class="rounded-2xl bg-[#072620] border border-emerald-500/25 p-6 sm:p-8 space-y-5 shadow-xl"
      >
        <div class="flex items-center gap-2.5 pb-2 border-b border-emerald-500/15">
          <Pill class="w-5 h-5 text-teal-300" />
          <h2 class="text-base font-semibold text-white">
            {isBn ? "১-পৃষ্ঠার দ্রুত ফার্মেসি ফর্ম" : "1-Page Quick Pharmacy Form"}
          </h2>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="sm:col-span-2">
            <label for="phm-name" class="block text-xs font-medium text-emerald-200 mb-1.5">
              {isBn ? "ফার্মেসির নাম *" : "Pharmacy Name *"}
            </label>
            <input
              id="phm-name"
              type="text"
              required
              bind:value={pharmacyName}
              placeholder={isBn ? "যেমন: কাজী কেয়ার ফার্মেসি" : "e.g., Kazi Care Pharmacy"}
              class="w-full px-3.5 py-2.5 rounded-xl bg-[#041815] border border-emerald-500/30 text-white placeholder:text-emerald-200/35 focus:outline-none focus:border-teal-400"
            />
          </div>

          <div>
            <label for="phm-phone" class="block text-xs font-medium text-emerald-200 mb-1.5">
              {isBn ? "ফোন নম্বর *" : "Phone Number *"}
            </label>
            <input
              id="phm-phone"
              type="tel"
              required
              bind:value={phone}
              placeholder="+8801XXXXXXXXX"
              class="w-full px-3.5 py-2.5 rounded-xl bg-[#041815] border border-emerald-500/30 text-white placeholder:text-emerald-200/35 focus:outline-none focus:border-teal-400"
            />
          </div>

          <div>
            <label for="phm-license" class="block text-xs font-medium text-emerald-200 mb-1.5">
              {isBn ? "ড্রাগ লাইসেন্স নম্বর *" : "Drug License Number *"}
            </label>
            <input
              id="phm-license"
              type="text"
              required
              bind:value={drugLicenseNumber}
              placeholder="DL-XXXX-XXXX"
              class="w-full px-3.5 py-2.5 rounded-xl bg-[#041815] border border-emerald-500/30 text-white font-mono placeholder:text-emerald-200/35 focus:outline-none focus:border-teal-400"
            />
          </div>

          <div class="sm:col-span-2">
            <label for="phm-address" class="block text-xs font-medium text-emerald-200 mb-1.5">
              {isBn ? "ফার্মেসির ঠিকানা *" : "Pharmacy Address *"}
            </label>
            <input
              id="phm-address"
              type="text"
              required
              bind:value={address}
              placeholder={isBn ? "রাস্তা, এলাকা, শহর" : "Street, Area, City"}
              class="w-full px-3.5 py-2.5 rounded-xl bg-[#041815] border border-emerald-500/30 text-white placeholder:text-emerald-200/35 focus:outline-none focus:border-teal-400"
            />
          </div>

          <div class="sm:col-span-2">
            <label for="phm-photo" class="block text-xs font-medium text-emerald-200 mb-1.5">
              {isBn ? "দোকান / আইডি ছবি আপলোড" : "Store / ID Photo Upload"}
            </label>
            <label
              for="phm-photo"
              class="flex flex-col items-center justify-center gap-2 p-5 rounded-xl border-2 border-dashed border-emerald-500/30 bg-[#041815]/70 hover:border-teal-400/60 cursor-pointer transition"
            >
              {#if photoPreview}
                <img src={photoPreview} alt="Preview" class="max-h-36 rounded-lg object-contain" />
                <span class="text-xs text-emerald-300">{photoFile?.name}</span>
              {:else}
                <Upload class="w-6 h-6 text-teal-300" />
                <span class="text-xs text-emerald-200/80">
                  {isBn ? "ছবি নির্বাচন করতে ক্লিক করুন (JPG, PNG)" : "Click to upload store or ID photo (JPG, PNG)"}
                </span>
              {/if}
              <input
                id="phm-photo"
                type="file"
                accept="image/*"
                onchange={handleFileChange}
                class="hidden"
              />
            </label>
          </div>
        </div>

        {#if errorMsg}
          <div class="flex items-center gap-2 text-xs text-rose-300 bg-rose-500/15 border border-rose-400/30 rounded-xl px-3.5 py-2.5">
            <AlertCircle class="w-4 h-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        {/if}

        <button
          type="submit"
          disabled={submitting}
          class="w-full py-3 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-[#041815] font-bold text-sm transition disabled:opacity-50"
        >
          {submitting
            ? isBn
              ? "সাবমিট হচ্ছে..."
              : "Submitting..."
            : isBn
              ? "রেজিস্ট্রেশন সম্পন্ন করুন ও PHM কোড পান"
              : "Complete Registration & Get PHM Code"}
        </button>
      </form>
    {/if}
  </main>
</div>
