<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth.svelte';
  import { api } from '$lib/api';
  import { t, formatPrice, i18n } from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Card, CardContent } from '$lib/components/ui/card/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
  import type { GroupOrder } from '$lib/stores/group-order.svelte';
  import { groupOrder } from '$lib/stores/group-order.svelte';
  import {
    ArrowLeft,
    Users,
    Loader2,
    ShoppingBag,
    Clock,
    ChevronRight,
    Crown,
    Store,
  } from 'lucide-svelte';

  let isBn = $derived(i18n.isBangla);
  let orders = $state<GroupOrder[]>([]);
  let loading = $state(true);

  onMount(async () => {
    if (!auth.isLoggedIn) {
      loading = false;
      return;
    }
    try {
      const res = await api.get<GroupOrder[]>('/orders/group-orders');
      if (res.data) {
        orders = Array.isArray(res.data) ? res.data : [];
      }
    } catch {
      toast.error(isBn ? 'লোড করা যায়নি' : 'Failed to load');
    } finally {
      loading = false;
    }
  });

  function statusColor(status: string): string {
    switch (status) {
      case 'open': return 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400';
      case 'locked': return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400';
      case 'submitted': return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400';
      case 'completed': return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400';
      case 'cancelled': return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400';
      default: return 'bg-slate-100 text-slate-700';
    }
  }

  function statusLabel(status: string): string {
    const labels: Record<string, [string, string]> = {
      open: ['চালু', 'Open'],
      locked: ['লক', 'Locked'],
      submitted: ['সাবমিট', 'Submitted'],
      completed: ['সম্পন্ন', 'Completed'],
      cancelled: ['বাতিল', 'Cancelled'],
    };
    return (labels[status] ?? ['—', '—'])[isBn ? 0 : 1];
  }

  function timeAgo(dateStr: string): string {
    const diff = Date.now() - new Date(dateStr).getTime();
    const mins = Math.floor(diff / 60000);
    if (mins < 1) return isBn ? 'এইমাত্র' : 'Just now';
    if (mins < 60) return isBn ? `${mins} মিনিট আগে` : `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return isBn ? `${hrs} ঘণ্টা আগে` : `${hrs}h ago`;
    const days = Math.floor(hrs / 24);
    return isBn ? `${days} দিন আগে` : `${days}d ago`;
  }
</script>

<svelte:head>
  <title>{isBn ? 'গ্রুপ অর্ডার' : 'Group Orders'} — Kazi</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-orange-50 via-white to-amber-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950">
  <div class="mx-auto max-w-5xl px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <button onclick={() => goto('/')} class="flex h-10 w-10 items-center justify-center rounded-xl bg-white shadow-sm hover:bg-slate-50 dark:bg-slate-800 cursor-pointer">
          <ArrowLeft class="h-4 w-4 text-slate-600 dark:text-slate-300" />
        </button>
        <h1 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white flex items-center gap-2">
          <Users class="h-5 w-5 text-orange-500" />
          {isBn ? 'গ্রুপ অর্ডার' : 'Group Orders'}
        </h1>
      </div>
    </div>

    <!-- How it works -->
    <Card class="mb-6 border-0 shadow-md bg-gradient-to-r from-orange-500 to-amber-500 text-white overflow-hidden relative">
      <div class="absolute -top-6 -right-6 h-24 w-24 rounded-full bg-white/10"></div>
      <CardContent class="p-5 sm:p-6">
        <h2 class="mb-3 text-sm sm:text-base font-bold">{isBn ? 'বন্ধুদের সাথে একসাথে অর্ডার করুন!' : 'Order together with friends!'}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5 text-xs text-white/90">
          <p class="rounded-xl bg-white/10 px-3 py-2">1. {isBn ? 'রেস্টুরেন্ট থেকে গ্রুপ অর্ডার শুরু করুন' : 'Start a group order from a restaurant'}</p>
          <p class="rounded-xl bg-white/10 px-3 py-2">2. {isBn ? 'বন্ধুদের লিংক শেয়ার করুন' : 'Share the link with friends'}</p>
          <p class="rounded-xl bg-white/10 px-3 py-2">3. {isBn ? 'সবাই নিজেদের আইটেম বাছাই করুক' : 'Everyone picks their items'}</p>
          <p class="rounded-xl bg-white/10 px-3 py-2">4. {isBn ? 'একসাথে অর্ডার সাবমিট করুন' : 'Submit the order together'}</p>
        </div>
      </CardContent>
    </Card>

    {#if loading}
      <div class="flex flex-col items-center gap-4 py-16">
        <Loader2 class="h-8 w-8 animate-spin text-orange-500" />
        <p class="text-sm text-slate-500">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
      </div>
    {:else if !auth.isLoggedIn}
      {#if groupOrder.savedSession}
        <Card class="border-0 shadow-md mb-4">
          <CardContent class="p-5 flex items-center justify-between gap-3">
            <div class="min-w-0">
              <p class="text-xs font-bold uppercase tracking-wider text-orange-600 dark:text-orange-400">
                {isBn ? 'চলমান গেস্ট গ্রুপ অর্ডার' : 'Active Guest Group Order'}
              </p>
              <p class="text-sm font-bold text-slate-900 dark:text-white mt-0.5 truncate">
                {isBn ? `কোড: ${groupOrder.savedSession.shareCode}` : `Code: ${groupOrder.savedSession.shareCode}`}
              </p>
              <p class="text-xs text-slate-500 mt-0.5">
                {groupOrder.savedSession.itemCount ?? 0} {isBn ? 'টি আইটেম' : 'items'}
              </p>
            </div>
            <Button class="rounded-xl bg-orange-500 hover:bg-orange-600 text-white shrink-0" onclick={() => goto(`/group-orders/${groupOrder.savedSession?.groupId}`)}>
              {isBn ? 'খুলুন' : 'Open'}
              <ChevronRight class="ml-1 h-4 w-4" />
            </Button>
          </CardContent>
        </Card>
      {/if}
      <Card class="border-0 shadow-md">
        <CardContent class="py-10 text-center">
          <Users class="mx-auto mb-3 h-12 w-12 text-orange-300" />
          <p class="text-slate-600 dark:text-slate-300 font-medium">
            {isBn ? 'রেস্টুরেন্ট পেজ থেকে লগইন ছাড়াই গ্রুপ অর্ডার শুরু করুন!' : 'Start a group order from any restaurant page — no login needed!'}
          </p>
          <Button class="mt-4 rounded-xl bg-orange-500 hover:bg-orange-600 text-white" onclick={() => goto('/food')}>
            {isBn ? 'রেস্টুরেন্ট দেখুন' : 'Browse Restaurants'}
          </Button>
        </CardContent>
      </Card>
    {:else if orders.length === 0}
      <Card class="border-0 shadow-md">
        <CardContent class="py-12 text-center">
          <ShoppingBag class="mx-auto mb-3 h-12 w-12 text-slate-300" />
          <p class="font-medium text-slate-600 dark:text-slate-400">
            {isBn ? 'এখনো কোনো গ্রুপ অর্ডার নেই' : 'No group orders yet'}
          </p>
          <p class="mt-1 text-xs text-slate-400">
            {isBn ? 'রেস্টুরেন্ট পেজ থেকে গ্রুপ অর্ডার শুরু করুন' : 'Start a group order from a restaurant page'}
          </p>
          <Button class="mt-4 rounded-xl bg-orange-500 hover:bg-orange-600 text-white" onclick={() => goto('/food')}>
            <Store class="mr-2 h-4 w-4" />
            {isBn ? 'রেস্টুরেন্ট দেখুন' : 'Browse Restaurants'}
          </Button>
        </CardContent>
      </Card>
    {:else}
      <div class="space-y-3">
        {#each orders as order (order.id)}
          <button
            class="w-full text-left"
            onclick={() => goto(`/group-orders/${order.id}`)}
          >
            <Card class="border-0 shadow-sm hover:shadow-md transition-shadow cursor-pointer">
              <CardContent class="p-4">
                <div class="flex items-center gap-3">
                  <img
                    src={order.merchant?.logo_url || PLACEHOLDER_IMG}
                    alt=""
                    class="h-11 w-11 rounded-xl object-cover"
                  />
                  <div class="flex-1 min-w-0">
                    <div class="flex items-center gap-2">
                      <p class="font-semibold text-slate-900 dark:text-white truncate text-sm">
                        {order.merchant?.business_name ?? 'Restaurant'}
                      </p>
                      {#if order.master_user_id === auth.user?.id}
                        <Crown class="h-3.5 w-3.5 text-amber-500 shrink-0" />
                      {/if}
                    </div>
                    <div class="mt-0.5 flex items-center gap-2 text-xs text-slate-400">
                      <Badge class="text-[9px] {statusColor(order.status)}">
                        {statusLabel(order.status)}
                      </Badge>
                      <span class="flex items-center gap-1">
                        <Users class="h-3 w-3" />
                        {order.members?.filter(m => m.status !== 'removed').length ?? 0}
                      </span>
                      <span class="flex items-center gap-1">
                        <Clock class="h-3 w-3" />
                        {timeAgo(order.created_at)}
                      </span>
                    </div>
                  </div>
                  <div class="text-right shrink-0">
                    <p class="text-sm font-bold text-slate-900 dark:text-white">
                      {formatPrice(order.total_amount)}
                    </p>
                    <ChevronRight class="ml-auto mt-1 h-4 w-4 text-slate-300" />
                  </div>
                </div>
              </CardContent>
            </Card>
          </button>
        {/each}
      </div>
    {/if}
  </div>
</div>
