<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth.svelte';
  import { groupOrder } from '$lib/stores/group-order.svelte';
  import { t, formatPrice, i18n } from '$lib/i18n/index.svelte.js';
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
  } from 'lucide-svelte';

  let isBn = $derived(i18n.isBangla);
  let shareCode = $derived(page.params.code);
  let loaded = $state(false);
  let joining = $state(false);
  let guestName = $state('');
  let guestPhone = $state('');
  let showGuestForm = $state(false);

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
      loaded = true;
    } catch {
      toast.error(isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group order not found');
    }
  });

  async function handleJoin() {
    const cleanName = (guestName || auth.user?.full_name || '').trim();
    const cleanPhone = (guestPhone || auth.user?.phone || '').trim();
    if (!cleanName || cleanPhone.length < 6) {
      showGuestForm = true;
      toast.error(isBn ? 'যোগ দিতে আপনার নাম ও মোবাইল নাম্বার দিন' : 'Please enter your name and mobile number to join');
      return;
    }
    joining = true;
    try {
      await groupOrder.join(shareCode ?? '', {
        guestName: cleanName,
        guestPhone: cleanPhone,
        deviceFingerprint: getDeviceFingerprint(),
      });
      toast.success(isBn ? 'গ্রুপ অর্ডারে যোগ দেওয়া হয়েছে!' : 'Joined group order!');
      goto(`/group-orders/${groupOrder.current?.id}`);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed to join');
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
  <title>{isBn ? 'গ্রুপ অর্ডারে যোগ দিন' : 'Join Group Order'} — Kazi</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-orange-50 via-white to-amber-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950">
  <div class="mx-auto max-w-lg px-4 py-8 sm:py-12">
    {#if !loaded}
      <div class="flex flex-col items-center gap-4 py-20">
        <Loader2 class="h-8 w-8 animate-spin text-orange-500" />
        <p class="text-sm text-slate-500">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
      </div>
    {:else if go}
      <!-- Header -->
      <div class="mb-6 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-gradient-to-br from-orange-400 to-amber-500 shadow-lg shadow-orange-200 dark:shadow-orange-900/30">
          <Users class="h-8 w-8 text-white" />
        </div>
        <h1 class="text-2xl font-bold text-slate-900 dark:text-white">
          {isBn ? 'গ্রুপ অর্ডারে যোগ দিন' : 'Join Group Order'}
        </h1>
        <p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
          {isBn ? 'আপনাকে একটি গ্রুপ অর্ডারে আমন্ত্রণ জানানো হয়েছে' : "You've been invited to a group order"}
        </p>
      </div>

      <!-- Restaurant info -->
      <Card class="mb-4 overflow-hidden border-0 shadow-md">
        <CardContent class="p-4">
          <div class="flex items-center gap-3">
            <img
              src={go.merchant?.logo_url || PLACEHOLDER_IMG}
              alt={go.merchant?.business_name ?? ''}
              class="h-12 w-12 rounded-xl object-cover"
            />
            <div class="flex-1 min-w-0">
              <h3 class="font-semibold text-slate-900 dark:text-white truncate">
                {go.merchant?.business_name ?? 'Restaurant'}
              </h3>
              <div class="flex items-center gap-3 text-xs text-slate-500 dark:text-slate-400">
                <span class="flex items-center gap-1">
                  <Store class="h-3.5 w-3.5" />
                  {go.order_type === 'pickup' ? (isBn ? 'পিকআপ' : 'Pickup') : (isBn ? 'ডেলিভারি' : 'Delivery')}
                </span>
                <span class="flex items-center gap-1">
                  <ShoppingBag class="h-3.5 w-3.5" />
                  {go.bill_split_mode === 'equal' ? (isBn ? 'সমান ভাগ' : 'Equal split') : go.bill_split_mode === 'per_item' ? (isBn ? 'আইটেম অনুযায়ী' : 'Pay for your items') : (isBn ? 'একজন পে করবে' : 'Single payer')}
                </span>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Host info -->
      <Card class="mb-4 border-0 shadow-md">
        <CardContent class="p-4">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-amber-100 dark:bg-amber-900/30">
              <Crown class="h-5 w-5 text-amber-600 dark:text-amber-400" />
            </div>
            <div class="flex-1">
              <p class="text-xs text-slate-500 dark:text-slate-400">
                {isBn ? 'হোস্ট করেছেন' : 'Hosted by'}
              </p>
              <p class="font-medium text-slate-900 dark:text-white">
                {go.master?.full_name ?? 'Unknown'}
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Members -->
      <Card class="mb-4 border-0 shadow-md">
        <CardContent class="p-4">
          <div class="mb-3 flex items-center justify-between">
            <h3 class="text-sm font-semibold text-slate-700 dark:text-slate-300">
              {isBn ? 'সদস্য' : 'Members'} ({activeMembers.length}/{go.max_members})
            </h3>
          </div>
          <div class="space-y-2">
            {#each activeMembers as member}
              <div class="flex items-center gap-3 rounded-lg bg-slate-50 p-2.5 dark:bg-slate-800/50">
                <div class="flex h-8 w-8 items-center justify-center rounded-full text-xs font-bold
                  {member.role === 'master' ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300' : 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'}">
                  {(member.user?.full_name ?? member.guest_name ?? '?')[0]}
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-slate-800 dark:text-slate-200 truncate">
                    {member.user?.full_name ?? member.guest_name ?? 'Guest'}
                  </p>
                </div>
                {#if member.role === 'master'}
                  <span class="rounded-full bg-amber-100 px-2 py-0.5 text-[10px] font-semibold text-amber-700 dark:bg-amber-900/30 dark:text-amber-400">
                    {isBn ? 'হোস্ট' : 'Host'}
                  </span>
                {/if}
                {#if member.status === 'ready'}
                  <CheckCircle2 class="h-4 w-4 text-green-500" />
                {/if}
              </div>
            {/each}
          </div>
        </CardContent>
      </Card>

      <!-- Deadline -->
      {#if go.deadline}
        <Card class="mb-6 border-0 shadow-md">
          <CardContent class="flex items-center gap-3 p-4">
            <Clock class="h-5 w-5 text-orange-500" />
            <div>
              <p class="text-xs text-slate-500">{isBn ? 'সময়সীমা' : 'Deadline'}</p>
              <p class="text-sm font-medium text-slate-800 dark:text-slate-200">
                {new Date(go.deadline).toLocaleString(isBn ? 'bn-BD' : 'en-US')}
              </p>
            </div>
          </CardContent>
        </Card>
      {/if}

      <!-- Guest form -->
      {#if showGuestForm && !auth.user}
        <Card class="mb-4 border-0 shadow-md">
          <CardContent class="space-y-3 p-4">
            <h3 class="text-sm font-semibold text-slate-700 dark:text-slate-300">
              {isBn ? 'আপনার তথ্য দিন' : 'Enter your details'}
            </h3>
            <input
              type="text"
              bind:value={guestName}
              placeholder={isBn ? 'আপনার নাম' : 'Your name'}
              class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-orange-400"
            />
            <input
              type="tel"
              bind:value={guestPhone}
              placeholder={isBn ? 'ফোন নম্বর' : 'Phone number'}
              class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-sm dark:border-slate-700 dark:bg-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-orange-400"
            />
          </CardContent>
        </Card>
      {/if}

      <!-- Join button -->
      {#if isClosed}
        <div class="rounded-xl bg-red-50 p-4 text-center dark:bg-red-900/20">
          <p class="text-sm font-medium text-red-600 dark:text-red-400">
            {isBn ? 'এই গ্রুপ অর্ডার বন্ধ আছে' : 'This group order is closed'}
          </p>
        </div>
      {:else if isFull}
        <div class="rounded-xl bg-amber-50 p-4 text-center dark:bg-amber-900/20">
          <p class="text-sm font-medium text-amber-600 dark:text-amber-400">
            {isBn ? 'গ্রুপ অর্ডার পূর্ণ' : 'Group order is full'}
          </p>
        </div>
      {:else}
        <Button
          class="w-full rounded-xl bg-gradient-to-r from-orange-500 to-amber-500 py-3 text-base font-semibold text-white shadow-lg shadow-orange-200 hover:from-orange-600 hover:to-amber-600 dark:shadow-orange-900/20"
          disabled={joining}
          onclick={handleJoin}
        >
          {#if joining}
            <Loader2 class="mr-2 h-4 w-4 animate-spin" />
          {:else}
            <UserPlus class="mr-2 h-4 w-4" />
          {/if}
          {isBn ? 'যোগ দিন' : 'Join Group Order'}
        </Button>

        {#if !auth.user}
          <p class="mt-3 text-center text-xs text-slate-400 dark:text-slate-500">
            {isBn ? 'অথবা' : 'or'}
            <a href="/login?redirect=/groups/join/{shareCode}" class="text-orange-500 hover:underline">
              {isBn ? 'লগইন করুন' : 'Sign in'}
            </a>
            {isBn ? 'আরো সুবিধা পেতে' : 'for a better experience'}
          </p>
        {/if}
      {/if}
    {:else}
      <div class="py-20 text-center">
        <p class="text-slate-500">{isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group order not found'}</p>
      </div>
    {/if}
  </div>
</div>
