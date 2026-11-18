<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { toast } from "svelte-sonner";
  import {
    User,
    Bike,
    ShieldCheck,
    Star,
    Phone,
    Save,
    Camera,
    RefreshCw,
  } from "lucide-svelte";

  interface DriverProfile {
    id: string;
    user_id: string;
    vehicle_type?: string;
    vehicle_number?: string;
    license_number?: string;
    status: string;
    is_verified: boolean;
    rating_avg: number;
    rating_count: number;
    total_deliveries: number;
    total_earnings: number;
    sos_contact_name?: string;
    sos_contact_phone?: string;
    created_at: string;
    user?: {
      id: string;
      full_name: string;
      phone: string;
      avatar_url?: string;
    };
  }

  let driver = $state<DriverProfile | null>(null);
  let loading = $state(true);
  let saving = $state(false);
  let uploadingAvatar = $state(false);

  let vehicleNumber = $state("");
  let vehicleType = $state("");
  let licenseNumber = $state("");
  let emergencyName = $state("");
  let emergencyPhone = $state("");

  async function loadProfile() {
    try {
      loading = true;
      const res = await api.get<DriverProfile>("/logistics/drivers/profile");
      if (res.success && res.data) {
        driver = res.data;
        vehicleNumber = res.data.vehicle_number ?? "";
        vehicleType = res.data.vehicle_type ?? "";
        licenseNumber = res.data.license_number ?? "";
        emergencyName = res.data.sos_contact_name ?? "";
        emergencyPhone = res.data.sos_contact_phone ?? "";
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "প্রোফাইল লোড করতে সমস্যা হয়েছে"
          : "Failed to load profile",
      );
    } finally {
      loading = false;
    }
  }

  async function saveProfile() {
    try {
      saving = true;
      const res = await api.put<DriverProfile>("/logistics/drivers/profile", {
        vehicle_type: vehicleType,
        vehicle_number: vehicleNumber,
        license_number: licenseNumber,
        emergency_name: emergencyName,
        emergency_phone: emergencyPhone,
      });
      if (res.success) {
        if (res.data) driver = res.data;
        toast.success(
          i18n.isBangla
            ? "রাইডার তথ্য সফলভাবে আপডেট করা হয়েছে"
            : "Rider profile updated successfully",
        );
      } else {
        toast.error(
          res.error ||
            (i18n.isBangla ? "আপডেট ব্যর্থ হয়েছে" : "Update failed"),
        );
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে"
          : "Server connection error",
      );
    } finally {
      saving = false;
    }
  }

  async function handleAvatarUpload(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      toast.error(
        i18n.isBangla
          ? "ছবির সাইজ ৫MB এর বেশি হতে পারবে না"
          : "Image size must not exceed 5MB",
      );
      return;
    }
    try {
      uploadingAvatar = true;
      const formData = new FormData();
      formData.append("file", file);
      const uploadRes = await api.upload<{ url: string }>(
        "/upload?folder=avatars",
        formData,
      );
      if (uploadRes.success && uploadRes.data?.url) {
        const newUrl = uploadRes.data.url;
        const saveRes = await api.put<DriverProfile>(
          "/logistics/drivers/profile",
          {
            avatar_url: newUrl,
          },
        );
        if (saveRes.success) {
          if (saveRes.data) {
            driver = saveRes.data;
          } else if (driver) {
            driver = {
              ...driver,
              user: {
                id: driver.user?.id || driver.user_id,
                full_name: driver.user?.full_name || auth.user?.full_name || "",
                phone: driver.user?.phone || auth.user?.phone || "",
                avatar_url: newUrl,
              },
            };
          }
          toast.success(
            i18n.isBangla
              ? "প্রোফাইল ছবি সফলভাবে সংরক্ষণ করা হয়েছে!"
              : "Profile photo updated!",
          );
        } else {
          toast.error(
            saveRes.error ||
              (i18n.isBangla
                ? "ছবি সংরক্ষণ ব্যর্থ হয়েছে"
                : "Failed to save photo"),
          );
        }
      } else {
        toast.error(
          uploadRes.error ||
            (i18n.isBangla ? "ছবি আপলোড ব্যর্থ" : "Photo upload failed"),
        );
      }
    } catch {
      toast.error(i18n.isBangla ? "সার্ভার এরর" : "Server error");
    } finally {
      uploadingAvatar = false;
      input.value = "";
    }
  }

  onMount(loadProfile);
</script>

<svelte:head>
  <title
    >{i18n.isBangla ? "রাইডার প্রোফাইল" : "Rider Profile"} | KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6 max-w-5xl">
  <div
    class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80"
  >
    <div>
      <h1
        class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
        >
          <User class="w-5 h-5" />
        </div>
        <span
          >{i18n.isBangla
            ? "রাইডার প্রোফাইল ও ডকুমেন্টস"
            : "Rider Profile & Documents"}</span
        >
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        {i18n.isBangla
          ? "ব্যক্তিগত পরিচিতি, ড্রাইভিং লাইসেন্স এবং যানবাহন ভেরিফিকেশন তথ্য"
          : "Personal details, driving license & vehicle verification records"}
      </p>
    </div>

    <Button
      class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 gap-2 shadow-sm shadow-[#5B4DFF]/25"
      onclick={saveProfile}
      disabled={saving || loading}
    >
      <Save class="w-4 h-4" />
      <span>
        {saving
          ? i18n.isBangla
            ? "সংরক্ষণ হচ্ছে..."
            : "Saving..."
          : i18n.isBangla
            ? "প্রোফাইল আপডেট করুন"
            : "Update Profile"}
      </span>
    </Button>
  </div>

  {#if loading}
    <div class="py-24 text-center">
      <div
        class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
      ></div>
      <p class="text-xs font-semibold text-slate-500">
        {i18n.isBangla ? "প্রোফাইল লোড হচ্ছে..." : "Loading profile..."}
      </p>
    </div>
  {:else if driver}
    <div
      class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col sm:flex-row items-center sm:items-start gap-5"
    >
      <label
        class="relative w-20 h-20 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center text-2xl font-black shadow-md shadow-[#5B4DFF]/30 shrink-0 cursor-pointer group"
      >
        <input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          class="hidden"
          onchange={handleAvatarUpload}
        />
        {#if driver.user?.avatar_url}
          <img
            src={driver.user.avatar_url}
            alt="Avatar"
            class="w-full h-full object-cover"
          />
        {:else}
          <span
            >{(driver.user?.full_name || auth.user?.full_name || "R")
              .charAt(0)
              .toUpperCase()}</span
          >
        {/if}
        <div
          class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
        >
          {#if uploadingAvatar}
            <RefreshCw class="w-5 h-5 text-white animate-spin" />
          {:else}
            <Camera class="w-5 h-5 text-white" />
          {/if}
        </div>
      </label>
      <div class="flex-1 text-center sm:text-left space-y-2">
        <div class="flex flex-col sm:flex-row sm:items-center gap-2">
          <h2 class="text-lg font-bold text-slate-900">
            {driver.user?.full_name ||
              auth.user?.full_name ||
              (i18n.isBangla ? "রাইডার" : "Rider")}
          </h2>
          {#if driver.is_verified}
            <Badge
              class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold gap-1 self-center sm:self-auto"
            >
              <ShieldCheck class="w-3.5 h-3.5 text-emerald-600" />
              <span>{i18n.isBangla ? "ভেরিফাইড রাইডার" : "Verified Rider"}</span
              >
            </Badge>
          {:else}
            <Badge
              class="bg-amber-50 text-amber-700 border-amber-200 text-xs font-bold self-center sm:self-auto"
            >
              {i18n.isBangla ? "ভেরিফিকেশন পেন্ডিং" : "Verification Pending"}
            </Badge>
          {/if}
        </div>
        <p class="text-xs text-slate-500">
          {i18n.isBangla ? "যুক্ত হয়েছেন:" : "Joined:"}
          {new Date(driver.created_at).toLocaleDateString(
            i18n.isBangla ? "bn-BD" : "en-US",
          )} •
          {i18n.isBangla
            ? `মোট ডেলিভারি: ${formatNumber(driver.total_deliveries)}টি`
            : `Total Deliveries: ${driver.total_deliveries}`}
        </p>

        <div
          class="flex flex-wrap items-center justify-center sm:justify-start gap-4 pt-2"
        >
          <div
            class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold"
          >
            <Star class="w-4 h-4 fill-amber-400 text-amber-400" />
            <span>
              {formatNumber((driver.rating_avg ?? 0).toFixed(1))}
              {i18n.isBangla
                ? `রেটিং (${formatNumber(driver.rating_count ?? 0)} রিভিউ)`
                : `Rating (${driver.rating_count ?? 0} reviews)`}
            </span>
          </div>
          {#if driver.vehicle_type}
            <div
              class="flex items-center gap-1.5 text-xs text-slate-700 font-semibold"
            >
              <Bike class="w-4 h-4 text-[#5B4DFF]" />
              <span class="capitalize">{driver.vehicle_type}</span>
            </div>
          {/if}
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div
        class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-4"
      >
        <h3
          class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2"
        >
          <Phone class="w-4 h-4 text-[#5B4DFF]" />
          <span>{i18n.isBangla ? "যোগাযোগ তথ্য" : "Contact Information"}</span>
        </h3>

        <div>
          <label
            for="rider-phone"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla
              ? "নিবন্ধিত মোবাইল নম্বর"
              : "Registered Phone Number"}
          </label>
          <Input
            id="rider-phone"
            value={driver.user?.phone || auth.user?.phone || ""}
            disabled
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs font-mono font-bold text-slate-800"
          />
          <p class="text-[11px] text-slate-400 mt-1">
            {i18n.isBangla
              ? "লগইন এবং কাস্টমার যোগাযোগের মূল নম্বর"
              : "Primary number used for sign-in and customer contact"}
          </p>
        </div>

        <div>
          <label
            for="rider-sos-name"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla ? "জরুরি যোগাযোগের নাম" : "Emergency Contact Name"}
          </label>
          <Input
            id="rider-sos-name"
            bind:value={emergencyName}
            placeholder={i18n.isBangla
              ? "জরুরি ব্যক্তির নাম"
              : "Contact person name"}
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs text-slate-900 focus:bg-white"
          />
        </div>

        <div>
          <label
            for="rider-sos-phone"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla ? "জরুরি যোগাযোগ নম্বর" : "Emergency Contact Phone"}
          </label>
          <Input
            id="rider-sos-phone"
            bind:value={emergencyPhone}
            placeholder="+8801XXXXXXXXX"
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs font-mono text-slate-900 focus:bg-white"
          />
          <p class="text-[11px] text-slate-400 mt-1">
            {i18n.isBangla
              ? "জরুরি প্রয়োজনে সহায়তা দলের সাথে যোগাযোগের জন্য"
              : "Used by our safety response team during emergencies"}
          </p>
        </div>
      </div>

      <div
        class="p-6 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-4"
      >
        <h3
          class="text-sm font-bold text-slate-900 border-b border-slate-100 pb-3 flex items-center gap-2"
        >
          <Bike class="w-4 h-4 text-emerald-600" />
          <span
            >{i18n.isBangla
              ? "যানবাহন ও লাইসেন্স নথিপত্র"
              : "Vehicle & License Credentials"}</span
          >
        </h3>

        <div>
          <label
            for="rider-veh-type"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla ? "যানবাহনের ধরন" : "Vehicle Type"}
          </label>
          <Input
            id="rider-veh-type"
            bind:value={vehicleType}
            placeholder={i18n.isBangla
              ? "মোটরসাইকেল / সাইকেল"
              : "Motorcycle / Bicycle"}
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs text-slate-900 focus:bg-white"
          />
        </div>

        <div>
          <label
            for="rider-veh-reg"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla
              ? "যানবাহন রেজিস্ট্রেশন নম্বর"
              : "Vehicle Registration Number"}
          </label>
          <Input
            id="rider-veh-reg"
            bind:value={vehicleNumber}
            placeholder={i18n.isBangla
              ? "ঢাকা মেট্রো-হ-১২-৩৪৫৬"
              : "Dhaka Metro-LA-12-3456"}
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs font-medium text-slate-900 focus:bg-white"
          />
        </div>

        <div>
          <label
            for="rider-license"
            class="text-xs text-slate-700 font-bold block mb-1"
          >
            {i18n.isBangla
              ? "বিআরটিএ ড্রাইভিং লাইসেন্স নম্বর"
              : "BRTA Driving License Number"}
          </label>
          <Input
            id="rider-license"
            bind:value={licenseNumber}
            placeholder="DL-XXXXXXXX"
            class="h-10 rounded-xl bg-slate-50 border-slate-200/80 text-xs font-mono text-slate-900 focus:bg-white"
          />
        </div>
      </div>
    </div>
  {:else}
    <div
      class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs"
    >
      <User class="w-12 h-12 text-slate-300 mx-auto" />
      <p class="text-base font-bold text-slate-800">
        {i18n.isBangla
          ? "রাইডার প্রোফাইল পাওয়া যায়নি"
          : "Rider profile not found"}
      </p>
      <p class="text-xs text-slate-500">
        {i18n.isBangla
          ? "অ্যাডমিন প্যানেল থেকে আপনার রাইডার অ্যাকাউন্ট তৈরি করা প্রয়োজন"
          : "Your rider account needs to be provisioned from the Admin panel"}
      </p>
    </div>
  {/if}
</div>
