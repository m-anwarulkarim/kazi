<script lang="ts">
  import { onMount } from "svelte";
  import { api, ApiError } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import { Building2, Users, CreditCard, CheckCircle2 } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);
  let account = $state<any>(null);
  let form = $state({
    company_name: "",
    company_email: "",
    trade_license: "",
    monthly_budget_bdt: 100000,
    employee_count: 25,
    per_employee_bdt: 500,
    cost_center_code: "CC-DHAKA-01",
  });
  let saving = $state(false);

  async function loadCorp() {
    try {
      const res = await api.get("/verticals/corporate");
      if (res.success && res.data) {
        const d = res.data as any;
        account = d;
        form = {
          company_name: d.company_name || "",
          company_email: d.company_email || "",
          trade_license: d.trade_license || "",
          monthly_budget_bdt: (d.monthly_budget || 5000000) / 100,
          employee_count: d.employee_count || 10,
          per_employee_bdt: (d.per_employee_limit || 50000) / 100,
          cost_center_code: d.cost_center_code || "",
        };
      }
    } catch (err) {
      if (!(err instanceof ApiError) || err.status !== 401) {
        toast.error(
          isBn
            ? "অ্যাকাউন্ট তথ্য লোড করতে সমস্যা হয়েছে"
            : "Failed to load account details",
        );
      }
    }
  }

  async function saveCorp() {
    if (!form.company_name.trim() || !form.company_email.trim()) {
      toast.error(
        isBn
          ? "কোম্পানির নাম ও অফিসিয়াল ইমেইল দিন"
          : "Enter company name and official email",
      );
      return;
    }
    if (!(form.monthly_budget_bdt > 0) || !(form.per_employee_bdt > 0)) {
      toast.error(
        isBn
          ? "মাসিক বাজেট ও কর্মী-প্রতি লিমিট শূন্যের বেশি হতে হবে"
          : "Monthly budget and per-employee limit must be greater than zero",
      );
      return;
    }
    saving = true;
    try {
      const res = await api.post("/verticals/corporate", form);
      if (res.success) {
        toast.success(
          isBn
            ? "কর্পোরেট B2B অ্যাকাউন্ট সংরক্ষিত হয়েছে!"
            : "Corporate B2B account saved!",
        );
        await loadCorp();
      } else
        toast.error(res.error || (isBn ? "সংরক্ষণ ব্যর্থ" : "Save failed"));
    } finally {
      saving = false;
    }
  }

  onMount(loadCorp);
</script>

<svelte:head
  ><title
    >{isBn
      ? "কাজী কর্পোরেট (B2B) | KAZI SuperApp"
      : "KAZI Corporate (B2B) | KAZI SuperApp"}</title
  ></svelte:head
>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
  <div
    class="rounded-3xl bg-gradient-to-r from-slate-900 via-indigo-900 to-violet-900 text-white p-8 shadow-lg"
  >
    <Badge class="bg-white/15 text-white border-white/25 mb-2"
      >KAZI FOR BUSINESS</Badge
    >
    <h1 class="text-3xl font-black">
      {isBn
        ? "কর্পোরেট মিল অ্যালাউন্স ও বাল্ক ক্যাটারিং পোর্টাল"
        : "Corporate Meal Allowance & Bulk Catering Portal"}
    </h1>
    <p class="text-sm text-slate-300 mt-1">
      {isBn
        ? "কর্মীদের দৈনিক লাঞ্চ অ্যালাউন্স, কস্ট-সেন্টার বিলিং এবং একক মাসিক ভ্যাট ইনভয়েস"
        : "Daily employee lunch allowance, cost-center billing and a single monthly VAT invoice"}
    </p>
  </div>

  {#if account}
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <Card class="rounded-2xl"
        ><CardContent class="p-4 flex justify-between items-center"
          ><div>
            <p class="text-xs text-slate-500">
              {isBn ? "মাসিক বাজেট" : "Monthly budget"}
            </p>
            <p class="text-2xl font-black text-[#00EB79]">
              ৳{((account.monthly_budget || 0) / 100).toLocaleString()}
            </p>
          </div>
          <CreditCard class="w-7 h-7 text-[#00EB79]" /></CardContent
        ></Card
      >
      <Card class="rounded-2xl"
        ><CardContent class="p-4 flex justify-between items-center"
          ><div>
            <p class="text-xs text-slate-500">
              {isBn ? "কর্মী সংখ্যা" : "Employees"}
            </p>
            <p class="text-2xl font-black">{account.employee_count}</p>
          </div>
          <Users class="w-7 h-7 text-emerald-600" /></CardContent
        ></Card
      >
      <Card class="rounded-2xl"
        ><CardContent class="p-4 flex justify-between items-center"
          ><div>
            <p class="text-xs text-slate-500">
              {isBn ? "অ্যাকাউন্ট স্ট্যাটাস" : "Account status"}
            </p>
            <p class="text-lg font-black text-emerald-600 uppercase">
              {account.status}
            </p>
          </div>
          <CheckCircle2 class="w-7 h-7 text-emerald-600" /></CardContent
        ></Card
      >
    </div>
  {/if}

  <Card class="rounded-3xl border-slate-200/80">
    <CardContent class="p-6 space-y-4 text-xs">
      <h2
        class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2"
      >
        <Building2 class="w-5 h-5 text-[#00EB79]" />
        {account
          ? isBn
            ? "কর্পোরেট প্রোফাইল আপডেট করুন"
            : "Update corporate profile"
          : isBn
            ? "কর্পোরেট অ্যাকাউন্ট রেজিস্ট্রেশন"
            : "Corporate account registration"}
      </h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label for="c-name" class="font-bold block mb-1"
            >{isBn ? "কোম্পানির নাম *" : "Company Name *"}</label
          ><input
            id="c-name"
            bind:value={form.company_name}
            placeholder="যেমন: Grameen Tech Ltd."
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-email" class="font-bold block mb-1"
            >{isBn ? "অফিসিয়াল ইমেইল *" : "Official Email *"}</label
          ><input
            id="c-email"
            type="email"
            bind:value={form.company_email}
            placeholder="hr@company.com"
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-tl" class="font-bold block mb-1"
            >{isBn ? "ট্রেড লাইসেন্স নম্বর" : "Trade License No."}</label
          ><input
            id="c-tl"
            bind:value={form.trade_license}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-cc" class="font-bold block mb-1"
            >{isBn ? "কস্ট সেন্টার কোড" : "Cost Center Code"}</label
          ><input
            id="c-cc"
            bind:value={form.cost_center_code}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-bud" class="font-bold block mb-1"
            >{isBn ? "মাসিক বাজেট (৳)" : "Monthly Budget (BDT)"}</label
          ><input
            id="c-bud"
            type="number"
            bind:value={form.monthly_budget_bdt}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-emp" class="font-bold block mb-1"
            >{isBn
              ? "কর্মী সংখ্যা ও দৈনিক লিমিট (৳)"
              : "Employee Count & Per-Employee Limit (BDT)"}</label
          >
          <div class="grid grid-cols-2 gap-2">
            <input
              id="c-emp"
              type="number"
              bind:value={form.employee_count}
              class="h-11 px-3 rounded-xl border bg-slate-50 text-sm"
            /><input
              type="number"
              bind:value={form.per_employee_bdt}
              class="h-11 px-3 rounded-xl border bg-slate-50 text-sm"
            />
          </div>
        </div>
      </div>
      <Button
        onclick={saveCorp}
        disabled={saving}
        class="h-11 px-6 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer"
      >
        {saving
          ? isBn
            ? "সংরক্ষণ হচ্ছে..."
            : "Saving..."
          : account
            ? isBn
              ? "আপডেট সংরক্ষণ করুন"
              : "Save Update"
            : isBn
              ? "কর্পোরেট অ্যাকাউন্ট চালু করুন"
              : "Activate Corporate Account"}
      </Button>
    </CardContent>
  </Card>
</div>
