<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { auth } from '$lib/stores/auth.svelte';
  import { groupOrder, type GroupOrderMember, type GroupOrderItem } from '$lib/stores/group-order.svelte';
  import { t, formatPrice, i18n } from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Card, CardContent } from '$lib/components/ui/card/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
  import {
    ArrowLeft,
    Users,
    Store,
    Crown,
    CheckCircle2,
    Clock,
    Lock,
    ShoppingBag,
    Trash2,
    Plus,
    Share2,
    Copy,
    UserMinus,
    Loader2,
    AlertTriangle,
    Receipt,
    Utensils,
    XCircle,
  } from 'lucide-svelte';

  let isBn = $derived(i18n.isBangla);
  let orderId = $derived(page.params.id ?? '');
  let loaded = $state(false);
  let finalizing = $state(false);
  let locking = $state(false);
  let unlocking = $state(false);
  let cancelling = $state(false);
  let selectedSplitMode = $state<'single' | 'equal' | 'per_item'>('single');

  onMount(() => {
    void (async () => {
      try {
        await groupOrder.load(orderId);
        loaded = true;
      } catch {
        toast.error(isBn ? 'গ্রুপ অর্ডার লোড করা যায়নি' : 'Failed to load group order');
      }
    })();

    const timer = setInterval(() => {
      if (groupOrder.current?.status === 'open') {
        void groupOrder.load(orderId).catch(() => {});
      }
    }, 5000);
    return () => clearInterval(timer);
  });

  let go = $derived(groupOrder.current);
  let activeMembers = $derived(
    go?.members?.filter((m) => m.status !== 'removed') ?? []
  );
  let myMember = $derived(
    activeMembers.find(
      (m) =>
        (groupOrder.savedSession?.memberId && m.id === groupOrder.savedSession.memberId) ||
        (auth.user?.id && m.user_id === auth.user.id)
    )
  );
  let isMaster = $derived(
    Boolean(
      (auth.user?.id && go?.master_user_id === auth.user.id) ||
      (myMember && myMember.role === 'master')
    )
  );

  let shareUrl = $derived(
    go ? `${typeof window !== 'undefined' ? window.location.origin : ''}/groups/join/${go.share_code}` : ''
  );

  async function copyShareLink() {
    if (!shareUrl) return;
    try {
      await navigator.clipboard.writeText(shareUrl);
      toast.success(isBn ? 'লিংক কপি হয়েছে!' : 'Link copied!');
    } catch {
      toast.error(isBn ? 'কপি করা যায়নি' : 'Failed to copy');
    }
  }

  let invitePhone = $state('');

  function sendDirectInvite() {
    const cleaned = invitePhone.trim().replace(/[^\d+]/g, '');
    const msg = encodeURIComponent(
      isBn
        ? `আমাদের KAZI গ্রুপ অর্ডারে যোগ দিন! আপনার পছন্দের খাবার যোগ করতে এই লিংকে ক্লিক করুন: ${shareUrl}`
        : `Join our KAZI Group Order! Pick your items here: ${shareUrl}`
    );
    if (cleaned.length >= 6) {
      const waDigits = cleaned.replace(/^\+/, '');
      window.open(`https://wa.me/${waDigits}?text=${msg}`, '_blank', 'noopener,noreferrer');
      invitePhone = '';
      return;
    }
    if (typeof navigator !== 'undefined' && navigator.share) {
      navigator.share({ title: 'KAZI Group Order', text: decodeURIComponent(msg), url: shareUrl }).catch(() => {});
    } else {
      copyShareLink();
    }
  }

  async function handleLock() {
    locking = true;
    try {
      await groupOrder.lock();
      toast.success(isBn ? 'অর্ডার লক করা হয়েছে' : 'Order locked');
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      locking = false;
    }
  }

  async function handleUnlock() {
    unlocking = true;
    try {
      await groupOrder.unlock();
      toast.success(isBn ? 'অর্ডার আনলক করা হয়েছে — এখন এডিট করা যাবে' : 'Order unlocked — editing re-enabled');
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      unlocking = false;
    }
  }

  async function handleFinalize() {
    if (!go) return;
    finalizing = true;
    try {
      const finalized = await groupOrder.finalize(selectedSplitMode);
      toast.success(isBn ? 'অর্ডার সাবমিট হয়েছে!' : 'Order submitted!');
      if (finalized?.order_id) {
        await goto(`/orders/track/${finalized.order_id}?new=1`);
        return;
      }
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      finalizing = false;
    }
  }

  async function handleCancel() {
    cancelling = true;
    try {
      await groupOrder.cancel();
      toast.success(isBn ? 'অর্ডার বাতিল হয়েছে' : 'Order cancelled');
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    } finally {
      cancelling = false;
    }
  }

  async function handleMarkReady() {
    if (!myMember) return;
    try {
      await groupOrder.markReady(myMember.id);
      toast.success(isBn ? 'আপনি রেডি!' : "You're ready!");
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    }
  }

  async function handleRemoveItem(memberId: string, itemId: string) {
    try {
      await groupOrder.removeItem(memberId, itemId);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    }
  }

  async function handleRemoveMember(memberId: string) {
    try {
      await groupOrder.removeMember(memberId);
      toast.success(isBn ? 'সদস্য সরানো হয়েছে' : 'Member removed');
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : 'Failed');
    }
  }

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
</script>

<svelte:head>
  <title>{isBn ? 'গ্রুপ অর্ডার' : 'Group Order'} — Kazi</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-orange-50 via-white to-amber-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950">
  <div class="mx-auto max-w-6xl px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
    {#if !loaded}
      <div class="flex flex-col items-center gap-4 py-24">
        <Loader2 class="h-8 w-8 animate-spin text-orange-500" />
        <p class="text-sm text-slate-500">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
      </div>
    {:else if go}
      <!-- Top Header -->
      <div class="mb-6 flex items-center justify-between gap-3">
        <div class="flex items-center gap-3 min-w-0">
          <button onclick={() => goto('/group-orders')} class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white shadow-sm hover:bg-slate-50 dark:bg-slate-800 dark:hover:bg-slate-700 cursor-pointer">
            <ArrowLeft class="h-4 w-4 text-slate-600 dark:text-slate-300" />
          </button>
          <div class="min-w-0">
            <h1 class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white truncate">
              {go.merchant?.business_name ?? (isBn ? 'গ্রুপ অর্ডার' : 'Group Order')}
            </h1>
            <div class="flex flex-wrap items-center gap-2 mt-0.5">
              <Badge class="text-[11px] font-semibold {statusColor(go.status)}">
                {statusLabel(go.status)}
              </Badge>
              <span class="text-xs font-mono text-slate-500 dark:text-slate-400">#{go.share_code}</span>
              <span class="text-xs text-slate-400">·</span>
              <span class="text-xs text-slate-500 dark:text-slate-400">
                {activeMembers.length}/{go.max_members} {isBn ? 'জন সদস্য' : 'members'}
              </span>
            </div>
          </div>
        </div>
        {#if go.status === 'open'}
          <Button
            size="sm"
            variant="outline"
            onclick={copyShareLink}
            class="shrink-0 rounded-xl border-orange-200 bg-orange-50 text-orange-600 hover:bg-orange-100 dark:border-orange-500/30 dark:bg-orange-900/20 dark:text-orange-400 cursor-pointer"
          >
            <Share2 class="h-4 w-4 sm:mr-1.5" />
            <span class="hidden sm:inline">{isBn ? 'লিংক শেয়ার' : 'Share Link'}</span>
          </Button>
        {/if}
      </div>

      <!-- Full-width Responsive 2-Column Layout -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <!-- Left Column: Restaurant Banner + Members & Items -->
        <div class="lg:col-span-7 xl:col-span-8 space-y-5">
          <!-- Restaurant + Order Type + Add Items CTA -->
          <Card class="border-0 shadow-md">
            <CardContent class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div class="flex items-center gap-3.5 min-w-0">
                <img
                  src={go.merchant?.logo_url || PLACEHOLDER_IMG}
                  alt=""
                  class="h-13 w-13 rounded-xl object-cover shrink-0"
                />
                <div class="flex-1 min-w-0">
                  <p class="font-bold text-base text-slate-900 dark:text-white truncate">
                    {go.merchant?.business_name ?? 'Restaurant'}
                  </p>
                  <div class="flex flex-wrap items-center gap-3 text-xs text-slate-500 dark:text-slate-400 mt-1">
                    <span class="flex items-center gap-1">
                      <Store class="h-3.5 w-3.5 text-orange-500" />
                      {go.order_type === 'pickup' ? (isBn ? 'পিকআপ' : 'Pickup') : (isBn ? 'ডেলিভারি' : 'Delivery')}
                    </span>
                    <span class="flex items-center gap-1">
                      <Receipt class="h-3.5 w-3.5 text-orange-500" />
                      {go.bill_split_mode === 'equal' ? (isBn ? 'সমান ভাগ' : 'Equal') : go.bill_split_mode === 'per_item' ? (isBn ? 'আইটেম অনুযায়ী' : 'Per item') : (isBn ? 'একজন পে' : 'Single')}
                    </span>
                    {#if go.status === 'open'}
                      <span class="inline-flex items-center gap-1 text-[11px] font-bold text-orange-600 dark:text-orange-400">
                        <span class="w-1.5 h-1.5 rounded-full bg-orange-500 animate-pulse"></span>
                        Live
                      </span>
                    {/if}
                  </div>
                </div>
              </div>

              {#if go.status === 'open' && myMember}
                <Button
                  onclick={() => goto(`/restaurants/${go.merchant_id}?group=${go.id}`)}
                  class="w-full sm:w-auto h-10 px-5 rounded-xl bg-orange-500 hover:bg-orange-600 text-white font-bold text-xs shadow-sm shrink-0 cursor-pointer"
                >
                  <Plus class="w-4 h-4 mr-1.5" />
                  {isBn ? 'মেনু থেকে খাবার যোগ করুন' : 'Browse Menu & Add Items'}
                </Button>
              {/if}
            </CardContent>
          </Card>

          <!-- Members & Their Items -->
          <div class="space-y-3">
            <div class="flex items-center justify-between">
              <h2 class="text-sm font-bold text-slate-700 dark:text-slate-300 flex items-center gap-2">
                <Users class="h-4 w-4 text-orange-500" />
                {isBn ? 'সদস্য ও আইটেম' : 'Members & Items'} ({activeMembers.length})
              </h2>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-1 xl:grid-cols-2 gap-3.5">
              {#each activeMembers as member (member.id)}
                <Card class="border-0 shadow-sm overflow-hidden">
                  <CardContent class="p-0">
                    <!-- Member header -->
                    <div class="flex items-center gap-3 p-3.5 bg-slate-50 dark:bg-slate-800/50">
                      <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-xs font-bold
                        {member.role === 'master' ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300' : 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'}">
                        {(member.user?.full_name ?? member.guest_name ?? '?')[0]}
                      </div>
                      <div class="flex-1 min-w-0">
                        <div class="flex items-center gap-1.5">
                          <p class="text-sm font-semibold text-slate-800 dark:text-slate-200 truncate">
                            {member.user?.full_name ?? member.guest_name ?? 'Guest'}
                          </p>
                          {#if member.role === 'master'}
                            <Crown class="h-3.5 w-3.5 text-amber-500 shrink-0" />
                          {/if}
                        </div>
                        <p class="text-[11px] text-slate-400">
                          {member.items?.length ?? 0} {isBn ? 'টি আইটেম' : 'items'} · {formatPrice(member.subtotal)}
                        </p>
                      </div>
                      <div class="flex items-center gap-1.5 shrink-0">
                        {#if member.status === 'ready'}
                          <Badge class="text-[10px] bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400">
                            <CheckCircle2 class="mr-0.5 h-3 w-3" />
                            {isBn ? 'রেডি' : 'Ready'}
                          </Badge>
                        {:else if member.status === 'browsing'}
                          <Badge class="text-[10px] bg-slate-100 text-slate-500 dark:bg-slate-700 dark:text-slate-400">
                            <Utensils class="mr-0.5 h-3 w-3" />
                            {isBn ? 'বাছাই করছে' : 'Browsing'}
                          </Badge>
                        {/if}
                        {#if isMaster && member.role !== 'master' && go.status === 'open'}
                          <button
                            onclick={() => handleRemoveMember(member.id)}
                            class="p-1 rounded text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 cursor-pointer"
                          >
                            <UserMinus class="h-3.5 w-3.5" />
                          </button>
                        {/if}
                      </div>
                    </div>

                    <!-- Member items -->
                    {#if member.items && member.items.length > 0}
                      <div class="divide-y divide-slate-100 dark:divide-slate-800">
                        {#each member.items as item (item.id)}
                          <div class="flex items-center gap-3 px-3.5 py-2.5">
                            {#if item.product_image_url}
                              <img src={item.product_image_url} alt="" class="h-10 w-10 rounded-lg object-cover shrink-0" />
                            {:else}
                              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-orange-50 dark:bg-orange-900/20">
                                <ShoppingBag class="h-4 w-4 text-orange-400" />
                              </div>
                            {/if}
                            <div class="flex-1 min-w-0">
                              <p class="text-xs font-medium text-slate-700 dark:text-slate-200 truncate">
                                {isBn && item.product_name_bn ? item.product_name_bn : item.product_name}
                              </p>
                              <p class="text-[11px] text-slate-400">
                                {item.quantity} × {formatPrice(item.unit_price)}
                              </p>
                            </div>
                            <p class="text-xs font-semibold text-slate-700 dark:text-slate-200 shrink-0">
                              {formatPrice(item.total_price)}
                            </p>
                            {#if ((myMember && member.id === myMember.id) || isMaster) && go.status === 'open'}
                              <button
                                onclick={() => handleRemoveItem(member.id, item.id)}
                                class="p-1 text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded cursor-pointer shrink-0"
                              >
                                <Trash2 class="h-3.5 w-3.5" />
                              </button>
                            {/if}
                          </div>
                        {/each}
                      </div>
                    {:else}
                      <p class="px-3.5 py-5 text-center text-xs text-slate-400">
                        {isBn ? 'এখনো কোনো আইটেম নেই' : 'No items yet'}
                      </p>
                    {/if}
                  </CardContent>
                </Card>
              {/each}
            </div>
          </div>
        </div>

        <!-- Right Column: Invite, Order Summary & Actions -->
        <div class="lg:col-span-5 xl:col-span-4 space-y-4 lg:sticky lg:top-24">
          <!-- Share link card (open status) -->
          {#if go.status === 'open'}
            <Card class="border-0 shadow-md bg-gradient-to-r from-orange-50 to-amber-50 dark:from-orange-950/20 dark:to-amber-950/20">
              <CardContent class="p-4 space-y-2.5">
                <p class="text-xs font-bold text-orange-700 dark:text-orange-400">
                  {isBn ? 'বন্ধুদের আমন্ত্রণ করুন' : 'Invite friends'}
                </p>
                <div class="flex items-center gap-2">
                  <div class="flex-1 min-w-0 rounded-lg bg-white px-3 py-2 text-xs text-slate-600 truncate dark:bg-slate-800 dark:text-slate-300">
                    {shareUrl}
                  </div>
                  <Button size="sm" class="shrink-0 rounded-lg bg-orange-500 hover:bg-orange-600 text-white cursor-pointer" onclick={copyShareLink}>
                    <Copy class="mr-1 h-3.5 w-3.5" />
                    {isBn ? 'কপি' : 'Copy'}
                  </Button>
                </div>
                <div class="flex items-center gap-2">
                  <input
                    type="tel"
                    bind:value={invitePhone}
                    placeholder={isBn ? 'বন্ধুর মোবাইল নাম্বার দিন (+88017...)' : 'Enter friend phone (+88017... / +44...)'}
                    class="flex-1 min-w-0 h-9 rounded-lg border border-orange-200 bg-white px-3 text-xs text-slate-700 dark:bg-slate-800 dark:border-slate-700 dark:text-slate-200"
                  />
                  <Button size="sm" variant="outline" class="shrink-0 h-9 rounded-lg border-orange-300 text-orange-700 hover:bg-orange-100 text-xs font-bold cursor-pointer" onclick={sendDirectInvite}>
                    <Share2 class="mr-1 h-3.5 w-3.5" />
                    {isBn ? 'পাঠান' : 'Send'}
                  </Button>
                </div>
              </CardContent>
            </Card>
          {/if}

          <!-- Order Summary -->
          <Card class="border-0 shadow-md">
            <CardContent class="p-4 sm:p-5">
              <h3 class="mb-3 text-sm font-bold text-slate-800 dark:text-slate-200">
                {isBn ? 'অর্ডার সামারি' : 'Order Summary'}
              </h3>
              <div class="space-y-2 text-xs">
                <div class="flex justify-between text-slate-500 dark:text-slate-400">
                  <span>{isBn ? 'সাবটোটাল' : 'Subtotal'}</span>
                  <span>{formatPrice(go.subtotal)}</span>
                </div>
                {#if go.delivery_fee > 0}
                  <div class="flex justify-between text-slate-500 dark:text-slate-400">
                    <span>{isBn ? 'ডেলিভারি ফি' : 'Delivery fee'}</span>
                    <span>{formatPrice(go.delivery_fee)}</span>
                  </div>
                {/if}
                {#if go.service_fee > 0}
                  <div class="flex justify-between text-slate-500 dark:text-slate-400">
                    <span>{isBn ? 'সার্ভিস ফি' : 'Service fee'}</span>
                    <span>{formatPrice(go.service_fee)}</span>
                  </div>
                {/if}
                {#if go.tax_amount > 0}
                  <div class="flex justify-between text-slate-500 dark:text-slate-400">
                    <span>{isBn ? 'ট্যাক্স' : 'Tax'}</span>
                    <span>{formatPrice(go.tax_amount)}</span>
                  </div>
                {/if}
                {#if go.discount_amount > 0}
                  <div class="flex justify-between text-green-600">
                    <span>{isBn ? 'ডিসকাউন্ট' : 'Discount'}</span>
                    <span>-{formatPrice(go.discount_amount)}</span>
                  </div>
                {/if}
                <div class="flex justify-between border-t border-slate-200 pt-2.5 text-sm font-bold text-slate-900 dark:border-slate-700 dark:text-white">
                  <span>{isBn ? 'মোট' : 'Total'}</span>
                  <span>{formatPrice(go.total_amount)}</span>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Action buttons -->
          <div class="space-y-2.5">
            {#if go.status === 'open'}
              {#if myMember && myMember.status === 'browsing'}
                <Button
                  class="w-full rounded-xl bg-white py-3 text-sm font-semibold text-orange-600 shadow-sm border border-orange-200 hover:bg-orange-50 dark:bg-slate-800 dark:border-orange-800 dark:text-orange-400 cursor-pointer"
                  onclick={() => goto(`/restaurants/${go?.merchant_id}?group=${go?.id}`)}
                >
                  <Plus class="mr-2 h-4 w-4" />
                  {isBn ? 'আইটেম যোগ করুন' : 'Add Items from Menu'}
                </Button>
              {/if}

              {#if myMember && myMember.status === 'browsing' && myMember.items && myMember.items.length > 0}
                <Button
                  class="w-full rounded-xl bg-green-500 py-3 text-sm font-semibold text-white hover:bg-green-600 cursor-pointer"
                  onclick={handleMarkReady}
                >
                  <CheckCircle2 class="mr-2 h-4 w-4" />
                  {isBn ? 'আমি রেডি' : "I'm Ready"}
                </Button>
              {/if}

              {#if isMaster}
                <Button
                  class="w-full rounded-xl bg-amber-500 py-3 text-sm font-semibold text-white hover:bg-amber-600 cursor-pointer"
                  onclick={handleLock}
                  disabled={locking}
                >
                  {#if locking}
                    <Loader2 class="mr-2 h-4 w-4 animate-spin" />
                  {:else}
                    <Lock class="mr-2 h-4 w-4" />
                  {/if}
                  {isBn ? 'অর্ডার লক করুন' : 'Lock Order'}
                </Button>
                <Button
                  class="w-full rounded-xl bg-red-50 py-3 text-sm font-semibold text-red-600 hover:bg-red-100 dark:bg-red-900/20 dark:text-red-400 cursor-pointer"
                  onclick={handleCancel}
                  disabled={cancelling}
                >
                  {#if cancelling}
                    <Loader2 class="mr-2 h-4 w-4 animate-spin" />
                  {:else}
                    <XCircle class="mr-2 h-4 w-4" />
                  {/if}
                  {isBn ? 'অর্ডার বাতিল' : 'Cancel Order'}
                </Button>
              {/if}
            {/if}

            {#if go.status === 'locked' && isMaster}
              <div class="space-y-3 rounded-2xl border border-orange-200 bg-orange-50/70 p-4 dark:border-orange-900/40 dark:bg-orange-950/20">
                <p class="text-xs font-bold text-slate-800 dark:text-slate-200">
                  {isBn ? 'বিল পেমেন্ট কে করবে?' : 'How should the bill be paid?'}
                </p>
                <div class="grid grid-cols-3 gap-2">
                  <button
                    type="button"
                    onclick={() => (selectedSplitMode = 'single')}
                    class="rounded-xl border px-2 py-2 text-xs font-bold transition-all cursor-pointer {selectedSplitMode === 'single' ? 'bg-orange-500 text-white border-orange-500' : 'bg-white text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300'}"
                  >
                    {isBn ? 'একজনই পুরোটা' : 'One Person Pays'}
                  </button>
                  <button
                    type="button"
                    onclick={() => (selectedSplitMode = 'equal')}
                    class="rounded-xl border px-2 py-2 text-xs font-bold transition-all cursor-pointer {selectedSplitMode === 'equal' ? 'bg-orange-500 text-white border-orange-500' : 'bg-white text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300'}"
                  >
                    {isBn ? 'সমান ভাগ' : 'Split Equally'}
                  </button>
                  <button
                    type="button"
                    onclick={() => (selectedSplitMode = 'per_item')}
                    class="rounded-xl border px-2 py-2 text-xs font-bold transition-all cursor-pointer {selectedSplitMode === 'per_item' ? 'bg-orange-500 text-white border-orange-500' : 'bg-white text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300'}"
                  >
                    {isBn ? 'যার যার অর্ডার' : 'Pay Own Items'}
                  </button>
                </div>
                <p class="text-[11px] text-slate-500 dark:text-slate-400">
                  {selectedSplitMode === 'single'
                    ? (isBn ? 'আপনি নিজেই পুরো বিল পে করবেন।' : 'You will pay the full bill on checkout.')
                    : (isBn ? 'প্রত্যেক সদস্য নিজ নিজ ভাগের পেমেন্ট লিংক পাবে (পুরনো কাস্টমার COD/কার্ড, নতুনদের আগে পে করতে হবে)।' : 'Each member receives a payment link for their share (returning customers get COD/Card, new users prepay).')}
                </p>
                <div class="flex gap-2">
                  <Button
                    variant="outline"
                    class="rounded-xl border-amber-300 text-amber-800 hover:bg-amber-100 text-xs font-bold cursor-pointer"
                    onclick={handleUnlock}
                    disabled={unlocking || finalizing}
                  >
                    {#if unlocking}
                      <Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
                    {/if}
                    {isBn ? 'লক খুলুন' : 'Unlock'}
                  </Button>
                  <Button
                    class="flex-1 rounded-xl bg-gradient-to-r from-orange-500 to-amber-500 py-3 text-sm font-semibold text-white shadow-lg shadow-orange-200 hover:from-orange-600 hover:to-amber-600 dark:shadow-orange-900/20 cursor-pointer"
                    onclick={handleFinalize}
                    disabled={finalizing}
                  >
                    {#if finalizing}
                      <Loader2 class="mr-2 h-4 w-4 animate-spin" />
                    {:else}
                      <ShoppingBag class="mr-2 h-5 w-5" />
                    {/if}
                    {isBn ? 'অর্ডার সাবমিট করুন' : 'Submit Order'}
                  </Button>
                </div>
              </div>
            {/if}

            {#if go.status === 'submitted'}
              <div class="rounded-xl bg-blue-50 p-4 text-center dark:bg-blue-900/20 space-y-3">
                <CheckCircle2 class="mx-auto h-8 w-8 text-blue-500" />
                <div>
                  <p class="text-sm font-semibold text-blue-700 dark:text-blue-300">
                    {isBn ? 'অর্ডার সাবমিট হয়েছে!' : 'Order Submitted!'}
                  </p>
                  <p class="mt-1 text-xs text-blue-500">
                    {isBn ? 'রেস্টুরেন্ট থেকে কনফার্মেশনের অপেক্ষায়' : 'Waiting for restaurant confirmation'}
                  </p>
                </div>
                {#if go.bill_split_mode !== 'single' && myMember && !isMaster}
                  <Button class="w-full rounded-xl" href="/group-orders/{go.id}/pay">
                    {isBn ? 'আমার ভাগ দিন' : 'Pay my share'}
                  </Button>
                {/if}
                {#if go.order_id}
                  <Button
                    class="w-full rounded-xl bg-blue-600 text-white hover:bg-blue-700 cursor-pointer"
                    onclick={() => goto(`/orders/track/${go?.order_id}`)}
                  >
                    {isBn ? 'অর্ডার ট্র্যাক করুন' : 'Track Order'}
                  </Button>
                {/if}
              </div>
            {/if}

            {#if go.status === 'cancelled'}
              <div class="rounded-xl bg-red-50 p-4 text-center dark:bg-red-900/20">
                <XCircle class="mx-auto mb-2 h-8 w-8 text-red-400" />
                <p class="text-sm font-semibold text-red-600 dark:text-red-400">
                  {isBn ? 'এই অর্ডার বাতিল করা হয়েছে' : 'This order has been cancelled'}
                </p>
              </div>
            {/if}
          </div>

          {#if go.deadline}
            <div class="flex items-center justify-center gap-2 text-xs text-slate-400 pt-1">
              <Clock class="h-3.5 w-3.5" />
              <span>
                {isBn ? 'সময়সীমা:' : 'Deadline:'}
                {new Date(go.deadline).toLocaleString(isBn ? 'bn-BD' : 'en-US')}
              </span>
            </div>
          {/if}
        </div>
      </div>
    {:else}
      <div class="py-20 text-center">
        <AlertTriangle class="mx-auto mb-3 h-10 w-10 text-slate-300" />
        <p class="text-slate-500">{isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group order not found'}</p>
        <Button class="mt-4 rounded-xl" onclick={() => goto('/group-orders')}>
          {isBn ? 'ফিরে যান' : 'Go Back'}
        </Button>
      </div>
    {/if}
  </div>
</div>
