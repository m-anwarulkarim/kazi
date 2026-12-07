<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api';
  import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
  import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { toast } from 'svelte-sonner';
  import {
    ArrowLeft,
    Users,
    Store,
    Crown,
    MapPin,
    Clock,
    ShoppingBag,
    XCircle,
    Loader2,
    RefreshCw,
    ExternalLink,
    Copy,
    Pencil
  } from 'lucide-svelte';
  import CancelGroupOrderDialog from '../_components/CancelGroupOrderDialog.svelte';
  import GroupActivityPanel from '../_components/GroupActivityPanel.svelte';

  interface GroupOrderItem {
    id: string;
    product_id: string;
    product_name?: string;
    quantity: number;
    unit_price: number;
    total_price: number;
    special_instructions?: string;
    product?: { id: string; name: string; image_urls?: string[] };
  }

  interface GroupOrderMember {
    id: string;
    user_id?: string;
    guest_name?: string;
    guest_phone?: string;
    role: string;
    status: string;
    subtotal?: number;
    amount_owed?: number;
    payment_status?: string;
    joined_at?: string;
    user?: { id: string; full_name: string; phone?: string };
    items?: GroupOrderItem[];
  }

  interface GroupOrderDetail {
    id: string;
    merchant_id: string;
    master_user_id: string;
    order_id?: string;
    share_code: string;
    order_type: string;
    status: string;
    bill_split_mode: string;
    delivery_address?: string;
    subtotal?: number;
    delivery_fee?: number;
    service_fee?: number;
    total_amount: number;
    max_members: number;
    expires_at?: string;
    created_at: string;
    merchant?: { id: string; business_name: string; slug?: string; logo_url?: string; full_address?: string };
    master?: { id: string; full_name: string; phone?: string };
    members?: GroupOrderMember[];
  }

  let isBn = $derived(i18n.isBangla);
  let id = $derived(page.params.id);
  let loading = $state(true);
  let cancelId = $state<string | null>(null);
  let groupOrder = $state<GroupOrderDetail | null>(null);
  let errorMsg = $state('');

  // Admin Edit Modal state
  let editOpen = $state(false);
  let savingEdit = $state(false);
  let editExtendMin = $state<number>(0);
  let editAddress = $state('');
  let editNote = $state('');
  let editSplit = $state('single');

  function openGroupEdit() {
    if (!groupOrder) return;
    editExtendMin = 0;
    editAddress = groupOrder.delivery_address || '';
    editNote = (groupOrder as any).delivery_note || '';
    editSplit = groupOrder.bill_split_mode || 'single';
    editOpen = true;
  }

  async function saveGroupEdit() {
    if (!groupOrder || savingEdit) return;
    const payload: Record<string, unknown> = {};
    if (editExtendMin > 0) payload.extend_minutes = editExtendMin;
    if (editAddress.trim() && editAddress.trim() !== (groupOrder.delivery_address || '').trim()) {
      payload.delivery_address = editAddress.trim();
    }
    if (editNote.trim() !== ((groupOrder as any).delivery_note || '').trim()) {
      payload.delivery_note = editNote.trim();
    }
    if (editSplit !== groupOrder.bill_split_mode) {
      payload.bill_split_mode = editSplit;
    }
    if (Object.keys(payload).length === 0) {
      editOpen = false;
      return;
    }
    savingEdit = true;
    try {
      const res = await api.put(`/admin/group-orders/${groupOrder.id}`, payload);
      if (res.success) {
        toast.success(isBn ? 'গ্রুপ অর্ডার আপডেট হয়েছে' : 'Group order updated');
        editOpen = false;
        await fetchDetail();
      } else {
        toast.error(res.error || (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update group order'));
      }
    } catch {
      toast.error(isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update group order');
    } finally {
      savingEdit = false;
    }
  }

  const statusColor: Record<string, string> = {
    open: 'bg-emerald-500/15 text-emerald-700 border-emerald-500/30',
    locked: 'bg-amber-500/15 text-amber-700 border-amber-500/30',
    submitted: 'bg-blue-500/15 text-blue-700 border-blue-500/30',
    completed: 'bg-green-500/15 text-green-700 border-green-500/30',
    cancelled: 'bg-rose-500/15 text-rose-700 border-rose-500/30',
    expired: 'bg-slate-500/15 text-slate-600 border-slate-500/30'
  };

  function splitLabel(mode: string): string {
    switch (mode) {
      case 'single':
        return isBn ? 'হোস্ট সম্পূর্ণ পেমেন্ট করবেন' : 'Single Payer (Host)';
      case 'equal':
        return isBn ? 'সমান ভাগে বিভক্ত' : 'Equal Split';
      case 'per_item':
      default:
        return isBn ? 'নিজ নিজ আইটেম অনুযায়ী' : 'Pay for Own Items';
    }
  }

  function formatMoney(paisa: number | undefined): string {
    return formatPrice(Math.round((paisa || 0) / 100));
  }

  async function fetchDetail() {
    if (!id) return;
    loading = true;
    errorMsg = '';
    try {
      const res = await api.get<GroupOrderDetail>(`/admin/group-orders/${id}`);
      if (res.success && res.data) {
        groupOrder = res.data;
      } else {
        errorMsg = res.error || (isBn ? 'গ্রুপ অর্ডার পাওয়া যায়নি' : 'Group order not found');
      }
    } catch {
      errorMsg = isBn ? 'সার্ভার থেকে তথ্য আনা যায়নি' : 'Failed to load group order';
    } finally {
      loading = false;
    }
  }

  function copyShareCode(code: string) {
    if (typeof navigator !== 'undefined' && navigator.clipboard) {
      navigator.clipboard.writeText(code);
      toast.success(isBn ? 'শেয়ার কোড কপি হয়েছে' : 'Share code copied');
    }
  }

  onMount(fetchDetail);
</script>

<CancelGroupOrderDialog groupOrderId={cancelId} onclose={() => (cancelId = null)} ondone={fetchDetail} />

{#if editOpen && groupOrder}
  <div class="fixed inset-0 z-50 bg-slate-950/50 backdrop-blur-xs flex items-center justify-center p-4">
    <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl shadow-2xl w-full max-w-md p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
        <h3 class="text-base font-bold text-slate-900 dark:text-white">
          {isBn ? 'গ্রুপ অর্ডার এডিট করুন' : 'Edit Group Order'}
        </h3>
        <button type="button" onclick={() => (editOpen = false)} class="text-slate-400 hover:text-slate-600 cursor-pointer">✕</button>
      </div>

      <div class="space-y-3 text-xs">
        <div>
          <label class="block font-bold text-slate-700 dark:text-slate-300 mb-1.5">
            {isBn ? 'ডেডলাইন বাড়ান (ঐচ্ছিক)' : 'Extend Deadline (optional)'}
          </label>
          <div class="flex items-center gap-2">
            {#each [0, 15, 30, 60] as mins}
              <button
                type="button"
                onclick={() => (editExtendMin = mins)}
                class="px-3 py-1.5 rounded-lg border text-xs font-bold cursor-pointer transition-colors {editExtendMin === mins
                  ? 'bg-violet-600 text-white border-violet-600'
                  : 'border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50'}"
              >
                {mins === 0 ? (isBn ? 'পরিবর্তন নয়' : 'No change') : `+${mins}m`}
              </button>
            {/each}
          </div>
        </div>

        <div>
          <label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
            {isBn ? 'ডেলিভারি ঠিকানা' : 'Delivery Address'}
          </label>
          <input
            type="text"
            bind:value={editAddress}
            class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
          />
        </div>

        <div>
          <label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
            {isBn ? 'ডেলিভারি নোট' : 'Delivery Note'}
          </label>
          <input
            type="text"
            bind:value={editNote}
            class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
          />
        </div>

        <div>
          <label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
            {isBn ? 'বিল স্প্লিট মোড' : 'Bill Split Mode'}
          </label>
          <select
            bind:value={editSplit}
            class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
          >
            <option value="single">{isBn ? 'হোস্ট সম্পূর্ণ পেমেন্ট করবেন' : 'Single Payer (Host)'}</option>
            <option value="equal">{isBn ? 'সমান ভাগে বিভক্ত' : 'Equal Split'}</option>
            <option value="per_item">{isBn ? 'নিজ নিজ আইটেম অনুযায়ী' : 'Pay for Own Items'}</option>
          </select>
        </div>
      </div>

      <div class="flex justify-end gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
        <Button variant="outline" size="sm" onclick={() => (editOpen = false)} disabled={savingEdit}>
          {isBn ? 'বাতিল' : 'Cancel'}
        </Button>
        <Button size="sm" onclick={saveGroupEdit} disabled={savingEdit} class="bg-violet-600 hover:bg-violet-700 text-white">
          {savingEdit ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'সংরক্ষণ করুন' : 'Save Changes')}
        </Button>
      </div>
    </div>
  </div>
{/if}

<div class="space-y-6 p-4 md:p-6 max-w-6xl mx-auto">
  <!-- Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div class="flex items-center gap-3">
      <Button variant="outline" size="sm" onclick={() => goto('/admin/group-orders')}>
        <ArrowLeft class="h-4 w-4 mr-1.5" />
        {isBn ? 'ফিরে যান' : 'Back'}
      </Button>
      <div>
        <h1 class="text-xl font-bold flex items-center gap-2">
          <Users class="h-5 w-5 text-violet-600" />
          {isBn ? 'গ্রুপ অর্ডার বিস্তারিত' : 'Group Order Details'}
        </h1>
        {#if groupOrder}
          <p class="text-xs text-muted-foreground font-mono">{groupOrder.id}</p>
        {/if}
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Button variant="outline" size="sm" onclick={fetchDetail} disabled={loading}>
        <RefreshCw class="h-4 w-4 mr-1.5 {loading ? 'animate-spin' : ''}" />
        {isBn ? 'রিফ্রেশ' : 'Refresh'}
      </Button>
      {#if groupOrder && (groupOrder.status === 'open' || groupOrder.status === 'locked')}
        <Button variant="outline" size="sm" onclick={openGroupEdit} class="border-violet-300 text-violet-700 hover:bg-violet-50">
          <Pencil class="h-4 w-4 mr-1.5" />
          {isBn ? 'এডিট করুন' : 'Edit'}
        </Button>
      {/if}
      {#if groupOrder && groupOrder.status !== 'cancelled' && groupOrder.status !== 'completed'}
        <Button variant="destructive" size="sm" onclick={() => (cancelId = groupOrder?.id ?? null)}>
          <XCircle class="h-4 w-4 mr-1.5" />
          {isBn ? 'গ্রুপ অর্ডার বাতিল করুন' : 'Cancel Group Order'}
        </Button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <Loader2 class="h-7 w-7 animate-spin text-muted-foreground" />
    </div>
  {:else if errorMsg || !groupOrder}
    <Card>
      <CardContent class="py-16 text-center space-y-3">
        <p class="text-sm font-semibold text-rose-600">{errorMsg || 'Not found'}</p>
        <Button variant="outline" size="sm" onclick={() => goto('/admin/group-orders')}>
          {isBn ? 'তালিকায় ফিরে যান' : 'Back to Group Orders'}
        </Button>
      </CardContent>
    </Card>
  {:else}
    <!-- Top Summary Grid -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-xs uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
            <Store class="h-3.5 w-3.5" />
            {isBn ? 'রেস্টুরেন্ট ও হোস্ট' : 'Restaurant & Host'}
          </CardTitle>
        </CardHeader>
        <CardContent class="space-y-2 text-sm">
          <div class="font-bold text-base">{groupOrder.merchant?.business_name || '—'}</div>
          {#if groupOrder.merchant?.full_address}
            <div class="text-xs text-muted-foreground flex items-start gap-1">
              <MapPin class="h-3.5 w-3.5 shrink-0 mt-0.5" />
              <span>{groupOrder.merchant.full_address}</span>
            </div>
          {/if}
          <div class="pt-2 border-t flex items-center justify-between text-xs">
            <span class="text-muted-foreground flex items-center gap-1">
              <Crown class="h-3.5 w-3.5 text-amber-500" />
              {isBn ? 'হোস্ট:' : 'Host:'}
            </span>
            <span class="font-semibold">
              {groupOrder.master?.full_name || 'Host'} {groupOrder.master?.phone ? `(${groupOrder.master.phone})` : ''}
            </span>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-xs uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
            <ShoppingBag class="h-3.5 w-3.5" />
            {isBn ? 'সেশন তথ্য' : 'Session Info'}
          </CardTitle>
        </CardHeader>
        <CardContent class="space-y-2 text-xs">
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'স্ট্যাটাস' : 'Status'}</span>
            <Badge class={statusColor[groupOrder.status] ?? 'bg-slate-100 text-slate-700'}>{groupOrder.status}</Badge>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'শেয়ার কোড' : 'Share Code'}</span>
            <button
              type="button"
              onclick={() => copyShareCode(groupOrder!.share_code)}
              class="inline-flex items-center gap-1 font-mono font-bold bg-muted px-2 py-0.5 rounded hover:bg-muted/80 cursor-pointer"
            >
              {groupOrder.share_code}
              <Copy class="h-3 w-3 opacity-60" />
            </button>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'বিল স্প্লিট' : 'Bill Split'}</span>
            <span class="font-semibold">{splitLabel(groupOrder.bill_split_mode)}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'সদস্য' : 'Members'}</span>
            <span class="font-semibold">{groupOrder.members?.length ?? 0} / {groupOrder.max_members}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'তৈরি হয়েছে' : 'Created'}</span>
            <span class="flex items-center gap-1">
              <Clock class="h-3 w-3 opacity-60" />
              {new Date(groupOrder.created_at).toLocaleString()}
            </span>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader class="pb-2">
          <CardTitle class="text-xs uppercase tracking-wider text-muted-foreground">
            {isBn ? 'মোট হিসাব ও ডেলিভারি' : 'Totals & Delivery'}
          </CardTitle>
        </CardHeader>
        <CardContent class="space-y-2 text-xs">
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'সাবটোটাল' : 'Subtotal'}</span>
            <span class="font-medium">{formatMoney(groupOrder.subtotal)}</span>
          </div>
          <div class="flex items-center justify-between">
            <span class="text-muted-foreground">{isBn ? 'ডেলিভারি ফি' : 'Delivery Fee'}</span>
            <span class="font-medium">{formatMoney(groupOrder.delivery_fee)}</span>
          </div>
          <div class="flex items-center justify-between pt-1 border-t text-sm font-bold">
            <span>{isBn ? 'সর্বমোট' : 'Total'}</span>
            <span class="text-emerald-600">{formatMoney(groupOrder.total_amount)}</span>
          </div>
          {#if groupOrder.delivery_address}
            <div class="pt-2 border-t text-muted-foreground flex items-start gap-1">
              <MapPin class="h-3.5 w-3.5 shrink-0 mt-0.5" />
              <span>{groupOrder.delivery_address}</span>
            </div>
          {/if}
          {#if groupOrder.order_id}
            <div class="pt-2">
              <Button variant="outline" size="sm" class="w-full" onclick={() => goto(`/admin/orders?search=${groupOrder?.order_id}`)}>
                <ExternalLink class="h-3.5 w-3.5 mr-1.5" />
                {isBn ? 'মাস্টার অর্ডার দেখুন' : 'View Master Order'}
              </Button>
            </div>
          {/if}
        </CardContent>
      </Card>
    </div>

    <GroupActivityPanel groupOrderId={groupOrder.id} status={groupOrder.status} split={groupOrder.bill_split_mode} onchanged={fetchDetail} />

    <!-- Members & Items -->
    <Card>
      <CardHeader>
        <CardTitle class="text-base flex items-center gap-2">
          <Users class="h-4 w-4 text-violet-600" />
          {isBn ? `অংশগ্রহণকারী ও অর্ডারকৃত আইটেম (${groupOrder.members?.length ?? 0})` : `Participants & Items (${groupOrder.members?.length ?? 0})`}
        </CardTitle>
      </CardHeader>
      <CardContent class="space-y-4">
        {#if !groupOrder.members || groupOrder.members.length === 0}
          <p class="text-sm text-muted-foreground py-6 text-center">
            {isBn ? 'এখনো কোনো সদস্য যোগ দেয়নি' : 'No participants yet'}
          </p>
        {:else}
          {#each groupOrder.members as member (member.id)}
            {@const memberName = member.user?.full_name || member.guest_name || (isBn ? 'অতিথি' : 'Guest')}
            <div class="rounded-xl border p-4 space-y-3">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex items-center gap-2">
                  <span class="font-bold text-sm">{memberName}</span>
                  {#if member.role === 'master'}
                    <Badge class="bg-amber-500/15 text-amber-700 border-amber-500/30 text-[10px]">
                      <Crown class="h-3 w-3 mr-1" /> Host
                    </Badge>
                  {:else}
                    <Badge variant="outline" class="text-[10px]">{member.role}</Badge>
                  {/if}
                  <Badge variant="outline" class="text-[10px]">{member.status}</Badge>
                </div>
                <div class="text-xs font-semibold">
                  {isBn ? 'সাবটোটাল:' : 'Subtotal:'} {formatMoney(member.subtotal)}
                </div>
              </div>

              {#if member.items && member.items.length > 0}
                <div class="divide-y rounded-lg bg-muted/40 px-3">
                  {#each member.items as item (item.id)}
                    <div class="py-2 flex items-center justify-between gap-3 text-xs">
                      <div class="min-w-0">
                        <span class="font-semibold">{item.quantity}x {item.product?.name || item.product_name || 'Item'}</span>
                        {#if item.special_instructions}
                          <p class="text-[11px] text-muted-foreground">{item.special_instructions}</p>
                        {/if}
                      </div>
                      <span class="font-mono font-semibold shrink-0">{formatMoney(item.total_price)}</span>
                    </div>
                  {/each}
                </div>
              {:else}
                <p class="text-xs text-muted-foreground italic">
                  {isBn ? 'কোনো আইটেম যোগ করেননি' : 'No items added yet'}
                </p>
              {/if}
            </div>
          {/each}
        {/if}
      </CardContent>
    </Card>
  {/if}
</div>
