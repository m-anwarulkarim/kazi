<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { onMount } from "svelte";
  import { api, ApiError } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import { Building2, Users, CreditCard, CheckCircle2 } from "lucide-svelte";
  import CorporateEmployeesPanel from "$lib/components/corporate/CorporateEmployeesPanel.svelte";

  let isBn = $derived(i18n.isBangla);
  let account = $state<any>(null);
  let form = $state({
    company_name: "",
    company_email: "",
    trade_license: "",
    monthly_budget_bdt: 100000,
    employee_count: 25,
    per_employee_bdt: 500,
    cost_center_code: getCountryPlaceholders(country.code, country.current).costCenterExample,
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
          t('failed_to_load_account_details'),
        );
      }
    }
  }

  async function saveCorp() {
    if (!form.company_name.trim() || !form.company_email.trim()) {
      toast.error(
        t('enter_company_name_and_official_email'),
      );
      return;
    }
    if (!(form.monthly_budget_bdt > 0) || !(form.per_employee_bdt > 0)) {
      toast.error(
        t('monthly_budget_and_peremployee_limit_must_be_great'),
      );
      return;
    }
    saving = true;
    try {
      const res = await api.post("/verticals/corporate", form);
      if (res.success) {
        toast.success(
          t('corporate_b2b_account_saved'),
        );
        await loadCorp();
      } else
        toast.error(res.error || (t('save_failed')));
    } finally {
      saving = false;
    }
  }

  onMount(loadCorp);
</script>

<svelte:head
  ><title
    >{t('kazi_corporate_b2b_kazi_superapp')}</title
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
      {t('corporate_meal_allowance_bulk_catering_portal')}
    </h1>
    <p class="text-sm text-slate-300 mt-1">
      {t('daily_employee_lunch_allowance_costcenter_billing')}
    </p>
  </div>

  {#if account}
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <Card class="rounded-2xl"
        ><CardContent class="p-4 flex justify-between items-center"
          ><div>
            <p class="text-xs text-slate-500">
              {t('monthly_budget')}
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
              {t('employees')}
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
              {t('account_status')}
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
          ? t('update_corporate_profile')
          : t('corporate_account_registration')}
      </h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label for="c-name" class="font-bold block mb-1"
            >{t('company_name')}</label
          ><input
            id="c-name"
            bind:value={form.company_name}
            placeholder={getCountryPlaceholders(country.code, country.current).companyExample}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-email" class="font-bold block mb-1"
            >{t('official_email')}</label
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
            >{t('trade_license_no')}</label
          ><input
            id="c-tl"
            bind:value={form.trade_license}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-cc" class="font-bold block mb-1"
            >{t('cost_center_code')}</label
          ><input
            id="c-cc"
            bind:value={form.cost_center_code}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-bud" class="font-bold block mb-1"
            >{t('monthly_budget_bdt')}</label
          ><input
            id="c-bud"
            type="number"
            bind:value={form.monthly_budget_bdt}
            class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm"
          />
        </div>
        <div>
          <label for="c-emp" class="font-bold block mb-1"
            >{t('employee_count_peremployee_limit_bdt')}</label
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
          ? t('saving')
          : account
            ? t('save_update')
            : t('activate_corporate_account')}
      </Button>
    </CardContent>
  </Card>

  <CorporateEmployeesPanel />
</div>
