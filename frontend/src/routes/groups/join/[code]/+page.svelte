<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth.svelte';
  import { country } from '$lib/stores/country.svelte';
  import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
  import { groupOrder } from '$lib/stores/group-order.svelte';
  import { i18n, t } from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Card, CardContent } from '$lib/components/ui/card/index.js';
  import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
  import {
    Users,
    Store,
    Clock,
    ShoppingBag,
    UserPlus,
    Crown,
    CheckCircle2,
    Loader2,
    Phone,
    User,
    Utensils,
  } from 'lucide-svelte';

  let isBn = $derived(i18n.isBangla);
  let shareCode = $derived(page.params.code);
  let loaded = $state(false);
  let joining = $state(false);
  let guestName = $state('');
  let guestPhone = $state('');

  function getDeviceFingerprint(): string {
    if (typeof window === 'undefined') return 'ssr';
    let did = localStorage.getItem('kazi_device_id');
    if (!did) {
      did = `dev_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`;
      localStorage.setItem('kazi_device_id', did);
    }
    return `${did} | ${navigator.userAgent.slice(0, 120)}`;
  }

  onMount(async () => {
    if (auth.user) {
      if (!guestName) guestName = auth.user.full_name || '';
      if (!guestPhone) guestPhone = auth.user.phone || '';
    }
    try {
      await groupOrder.loadByCode(shareCode ?? '');
    } catch {
      toast.error(t('ui_group_order_not_found_3'));
    } finally {
      loaded = true;
    }
  });

  async function handleJoin(e?: Event) {
    e?.preventDefault();
    const cleanName = (guestName || auth.user?.full_name || '').trim();
    const cleanPhone = (guestPhone || auth.user?.phone || '').trim();
    if (!cleanName || cleanPhone.length < 6) {
      toast.error(
        t('ui_please_enter_your_name_and_valid_mobile_nu')
      );
      return;
    }
    joining = true;
    try {
      await groupOrder.join(shareCode ?? '', {
        guestName: cleanName,
        guestPhone: cleanPhone,
        deviceFingerprint: getDeviceFingerprint(),
      });
      toast.success(t('ui_joined_group_order'));
      goto(`/group-orders/${groupOrder.current?.id}`);
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : 'Failed to join');
    } finally {
      joining = false;
    }
  }

  let go = $derived(groupOrder.current);
  let activeMembers = $derived(
    go?.members?.filter((m) => m.status !== 'removed') ?? []
  );
  let isFull = $derived(activeMembers.length >= (go?.max_members ?? 10));
  let isClosed = $derived(go?.status !== 'open');
</script>

<svelte:head>
  <title>{t('ui_join_group_order')} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-orange-50 via-white to-amber-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 py-8 sm:py-12 px-4">
  <div class="mx-auto max-w-lg space-y-4">
    {#if !loaded}
      <div class="flex flex-col items-center gap-4 py-20">
        <Loader2 class="h-8 w-8 animate-spin text-orange-500" />
        <p class="text-sm text-slate-500">{t('loading')}</p>
      </div>
    {:else if go}
      <!-- Header -->
      <div class="mb-6 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-orange-400 to-amber-500 shadow-lg shadow-orange-200 dark:shadow-orange-900/30">
          <Users class="h-8 w-8 text-white" />
        </div>
        <h1 class="text-2xl font-bold text-slate-900 dark:text-white">
          {t('ui_join_group_order')}
        </h1>
        <p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
          {t('ui_no_account_needed_just_enter_your_name_pho')}
        </p>
      </div>

      <!-- Restaurant + Host Card -->
      <Card class="overflow-hidden border-0 shadow-md">
        <CardContent class="p-4 space-y-3">
          <div class="flex items-center gap-3">
            <img
              src={go.merchant?.logo_url || PLACEHOLDER_IMG}
              alt={go.merchant?.business_name ?? ''}
              class="h-12 w-12 rounded-xl object-cover"
            />
            <div class="min-w-0 flex-1">
              <h2 class="font-semibold text-slate-900 dark:text-white truncate">
                {go.merchant?.business_name ?? 'Restaurant'}
              </h2>
              <div class="flex flex-wrap items-center gap-3 text-xs text-slate-500 dark:text-slate-400 mt-0.5">
                <span class="inline-flex items-center gap-1">
                  <Store class="h-3.5 w-3.5 text-orange-500" />
                  {go.order_type === 'pickup' ? (t('otype_pickup')) : (t('co_step_delivery'))}
                </span>
                <span class="inline-flex items-center gap-1">
                  <ShoppingBag class="h-3.5 w-3.5 text-orange-500" />
                  {go.bill_split_mode === 'equal'
                    ? t('ui_equal_split_2')
                    : go.bill_split_mode === 'per_item'
                    ? t('ui_pay_per_item')
                    : t('ui_host_pays')}
                </span>
              </div>
            </div>
          </div>

          <div class="flex items-center justify-between pt-2.5 border-t border-slate-100 dark:border-white/10 text-xs">
            <div class="flex items-center gap-2 text-slate-600 dark:text-slate-300">
              <Crown class="h-3.5 w-3.5 text-amber-500" />
              <span>{t('ui_host')} <strong>{go.master?.full_name ?? 'Host'}</strong></span>
            </div>
            <span class="font-bold text-orange-600 dark:text-orange-400">
              {activeMembers.length}/{go.max_members} {t('ui_members_5')}
            </span>
          </div>

          {#if go.deadline}
            <div class="flex items-center gap-2 text-[11px] text-amber-600 dark:text-amber-400 bg-amber-500/10 px-3 py-1.5 rounded-xl">
              <Clock class="h-3.5 w-3.5 shrink-0" />
              <span>{t('ui_deadline_2')} {new Date(go.deadline).toLocaleString(isBn ? 'bn-BD' : 'en-US')}</span>
            </div>
          {/if}
        </CardContent>
      </Card>

      <!-- Members Preview -->
      {#if activeMembers.length > 0}
        <Card class="border-0 shadow-md">
          <CardContent class="p-4 space-y-2.5">
            <p class="text-xs font-semibold text-slate-600 dark:text-slate-300">
              {t('ui_already_in_this_group')}
            </p>
            <div class="flex flex-wrap gap-1.5">
              {#each activeMembers as member}
                <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-orange-50 dark:bg-white/[0.06] text-xs font-semibold text-slate-700 dark:text-slate-200">
                  {#if member.role === 'master'}
                    <Crown class="w-3 h-3 text-amber-500" />
                  {/if}
                  <span>{member.user?.full_name ?? member.guest_name ?? 'Guest'}</span>
                  {#if member.status === 'ready'}
                    <CheckCircle2 class="w-3 h-3 text-emerald-500" />
                  {/if}
                </span>
              {/each}
            </div>
          </CardContent>
        </Card>
      {/if}

      <!-- Join Form (Always visible for Guests — no login required!) -->
      {#if isClosed}
        <Card class="border-0 shadow-md">
          <CardContent class="p-4 text-center">
            <p class="text-sm font-bold text-rose-600 dark:text-rose-400">
              {t('ui_this_group_order_is_closed')}
            </p>
          </CardContent>
        </Card>
      {:else if isFull}
        <Card class="border-0 shadow-md">
          <CardContent class="p-4 text-center">
            <p class="text-sm font-bold text-amber-600 dark:text-amber-400">
              {t('ui_group_order_is_full')}
            </p>
          </CardContent>
        </Card>
      {:else}
        <Card class="border-0 shadow-md">
          <CardContent class="p-5">
            <form onsubmit={handleJoin} class="space-y-4">
              {#if auth.isLoggedIn && auth.user?.full_name && auth.user?.phone}
                <div class="flex items-center gap-3 p-3 rounded-xl bg-orange-50 border border-orange-200 dark:bg-orange-500/10 dark:border-orange-500/25">
                  <div class="w-9 h-9 rounded-full bg-orange-500 text-white flex items-center justify-center font-bold text-sm shrink-0">
                    {auth.user.full_name[0]}
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="text-xs font-bold text-slate-900 dark:text-white truncate">{auth.user.full_name}</p>
                    <p class="text-[11px] text-slate-500 dark:text-slate-400">{auth.user.phone}</p>
                  </div>
                  <CheckCircle2 class="w-4 h-4 text-orange-500 shrink-0" />
                </div>
              {:else}
                <div class="space-y-3">
                  <div>
                    <label for="guest-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
                      {t('ui_your_name_2')}
                    </label>
                    <div class="relative">
                      <User class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                      <input
                        id="guest-name"
                        type="text"
                        bind:value={guestName}
                        required
                        placeholder={t('ui_e_g_rakib_hasan')}
                        class="w-full h-11 pl-9 pr-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-slate-800/60 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-orange-500/40"
                      />
                    </div>
                  </div>

                  <div>
                    <label for="guest-phone" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
                      {t('ui_mobile_number')}
                    </label>
                    <div class="relative">
                      <Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                      <input
                        id="guest-phone"
                        type="tel"
                        bind:value={guestPhone}
                        required
                        placeholder={getCountryPlaceholders(country.code, country.current).phone}
                        class="w-full h-11 pl-9 pr-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-slate-800/60 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-orange-500/40"
                      />
                    </div>
                  </div>
                </div>
              {/if}

              <Button
                type="submit"
                disabled={joining}
                class="w-full h-11 rounded-xl bg-orange-500 hover:bg-orange-600 text-white font-bold text-sm shadow-md shadow-orange-500/20 cursor-pointer"
              >
                {#if joining}
                  <Loader2 class="mr-2 h-4 w-4 animate-spin" />
                {:else}
                  <UserPlus class="mr-2 h-4 w-4" />
                {/if}
                {t('ui_join_group_pick_dishes')}
              </Button>

              {#if !auth.user}
                <p class="text-center text-[11px] text-slate-500 dark:text-slate-400">
                  {t('ui_optional')}
                  <a href="/login?redirect=/groups/join/{shareCode}" class="text-orange-600 dark:text-orange-400 font-bold hover:underline">
                    {t('ui_sign_in_3')}
                  </a>
                </p>
              {/if}
            </form>
          </CardContent>
        </Card>
      {/if}
    {:else}
      <div class="py-20 text-center space-y-2">
        <Utensils class="w-10 h-10 text-slate-400 mx-auto" />
        <p class="text-sm font-bold text-slate-500">{t('ui_group_order_not_found_3')}</p>
      </div>
    {/if}
  </div>
</div>
