<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api';
  import { t, i18n, formatPrice } from '$lib/i18n/index.svelte.js';
  import { Card, CardContent } from '$lib/components/ui/card/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Input } from '$lib/components/ui/input/index.js';
  import * as Table from '$lib/components/ui/table/index.js';
  import { toast } from 'svelte-sonner';
  import {
    Search,
    RefreshCw,
    Eye,
    Users,
    ChevronLeft,
    ChevronRight,
    Crown,
    XCircle,
    Loader2,
    Store,
    Clock,
  } from 'lucide-svelte';

  interface GroupOrderRow {
    id: string;
    merchant_id: string;
    master_user_id: string;
    share_code: string;
    order_type: string;
    status: string;
    bill_split_mode: string;
    total_amount: number;
    max_members: number;
    created_at: string;
    members?: { id: string; role: string; status: string; user?: { full_name: string }; guest_name?: string }[];
    merchant?: { id: string; business_name: string; logo_url?: string };
    master?: { id: string; full_name: string };
  }

  let isBn = $derived(i18n.isBangla);
  let loading = $state(true);
  let orders = $state<GroupOrderRow[]>([]);
  let total = $state(0);
  let currentPage = $state(1);
  let selectedStatus = $state('');
  let searchQuery = $state('');
  let cancelling = $state<string | null>(null);
  const perPage = 20;

  let totalPages = $derived(Math.max(1, Math.ceil(total / perPage)));

  const statusTabs = [
    { value: '', label: ['সব', 'All'] },
    { value: 'open', label: ['চালু', 'Open'] },
    { value: 'locked', label: ['লক', 'Locked'] },
    { value: 'submitted', label: ['সাবমিট', 'Submitted'] },
    { value: 'completed', label: ['সম্পন্ন', 'Completed'] },
    { value: 'cancelled', label: ['বাতিল', 'Cancelled'] },
  ];

  async function fetchOrders() {
    loading = true;
    try {
      const params = new URLSearchParams();
      if (selectedStatus) params.set('status', selectedStatus);
      if (searchQuery) params.set('search', searchQuery);
      params.set('page', String(currentPage));
      params.set('limit', String(perPage));

      const res = await api.get<{ orders: GroupOrderRow[]; total: number }>(`/admin/group-orders?${params}`);
      if (res.data) {
        orders = res.data.orders ?? [];
        total = res.data.total ?? 0;
      }
    } catch {
      toast.error(isBn ? 'লোড করা যায়নি' : 'Failed to load');
    } finally {
      loading = false;
    }
  }

  async function cancelOrder(id: string) {
    cancelling = id;
    try {
      await api.post(`/admin/group-orders/${id}/cancel`);
      toast.success(isBn ? 'গ্রুপ অর্ডার বাতিল করা হয়েছে' : 'Group order cancelled');
      await fetchOrders();
    } catch {
      toast.error(isBn ? 'বাতিল করা যায়নি' : 'Failed to cancel');
    } finally {
      cancelling = null;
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

  function splitLabel(mode: string): string {
    const m: Record<string, [string, string]> = {
      single: ['একজন পে', 'Single Payer'],
      equal: ['সমান ভাগ', 'Equal Split'],
      per_item: ['আইটেম অনুযায়ী', 'Per Item'],
    };
    return (m[mode] ?? ['—', '—'])[isBn ? 0 : 1];
  }

  function timeAgo(dateStr: string): string {
    const diff = Date.now() - new Date(dateStr).getTime();
    const mins = Math.floor(diff / 60000);
    if (mins < 1) return isBn ? 'এইমাত্র' : 'Just now';
    if (mins < 60) return isBn ? `${mins} মি. আগে` : `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return isBn ? `${hrs} ঘণ্টা আগে` : `${hrs}h ago`;
    const days = Math.floor(hrs / 24);
    return isBn ? `${days} দিন আগে` : `${days}d ago`;
  }

  onMount(() => { fetchOrders(); });

  function handleSearch() { currentPage = 1; fetchOrders(); }
  function handleTabChange(tab: string) { selectedStatus = tab; currentPage = 1; fetchOrders(); }
  function prevPage() { if (currentPage > 1) { currentPage--; fetchOrders(); } }
  function nextPage() { if (currentPage < totalPages) { currentPage++; fetchOrders(); } }
</script>

<svelte:head>
  <title>{isBn ? 'গ্রুপ অর্ডার ম্যানেজমেন্ট' : 'Group Order Management'} — Admin</title>
</svelte:head>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <h1 class="text-2xl font-bold text-slate-900 dark:text-white flex items-center gap-2">
        <Users class="h-6 w-6 text-orange-500" />
        {isBn ? 'গ্রুপ অর্ডার ম্যানেজমেন্ট' : 'Group Order Management'}
      </h1>
      <p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
        {isBn ? 'সকল গ্রুপ অর্ডার দেখুন ও পরিচালনা করুন' : 'View and manage all group orders'}
      </p>
    </div>
    <Button variant="outline" size="sm" onclick={() => fetchOrders()}>
      <RefreshCw class="mr-2 h-4 w-4" />
      {isBn ? 'রিফ্রেশ' : 'Refresh'}
    </Button>
  </div>

  <!-- Status Tabs -->
  <div class="flex flex-wrap gap-2">
    {#each statusTabs as tab}
      <button
        class="px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-colors
          {selectedStatus === tab.value
            ? 'bg-orange-500 text-white'
            : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'}"
        onclick={() => handleTabChange(tab.value)}
      >
        {tab.label[isBn ? 0 : 1]}
      </button>
    {/each}
  </div>

  <!-- Search -->
  <div class="flex gap-2">
    <div class="relative flex-1 max-w-sm">
      <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-slate-400" />
      <Input
        type="text"
        placeholder={isBn ? 'শেয়ার কোড বা ID দিয়ে খুঁজুন...' : 'Search by share code or ID...'}
        class="pl-10"
        bind:value={searchQuery}
        onkeydown={(e: KeyboardEvent) => { if (e.key === 'Enter') handleSearch(); }}
      />
    </div>
    <Button size="sm" onclick={handleSearch}>
      <Search class="h-4 w-4" />
    </Button>
  </div>

  <!-- Table -->
  <Card class="border-0 shadow-sm">
    <CardContent class="p-0">
      {#if loading}
        <div class="flex items-center justify-center py-16">
          <Loader2 class="h-8 w-8 animate-spin text-orange-500" />
        </div>
      {:else if orders.length === 0}
        <div class="py-16 text-center">
          <Users class="mx-auto h-12 w-12 text-slate-300" />
          <p class="mt-3 text-sm text-slate-500">{isBn ? 'কোনো গ্রুপ অর্ডার নেই' : 'No group orders found'}</p>
        </div>
      {:else}
        <div class="overflow-x-auto">
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.Head>{isBn ? 'রেস্টুরেন্ট' : 'Restaurant'}</Table.Head>
                <Table.Head>{isBn ? 'হোস্ট' : 'Host'}</Table.Head>
                <Table.Head>{isBn ? 'কোড' : 'Code'}</Table.Head>
                <Table.Head>{isBn ? 'সদস্য' : 'Members'}</Table.Head>
                <Table.Head>{isBn ? 'মোট' : 'Total'}</Table.Head>
                <Table.Head>{isBn ? 'বিল ভাগ' : 'Split'}</Table.Head>
                <Table.Head>{isBn ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
                <Table.Head>{isBn ? 'সময়' : 'Time'}</Table.Head>
                <Table.Head class="text-right">{isBn ? 'অ্যাকশন' : 'Actions'}</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each orders as order (order.id)}
                <Table.Row class="hover:bg-slate-50 dark:hover:bg-slate-800/50">
                  <Table.Cell>
                    <div class="flex items-center gap-2">
                      {#if order.merchant?.logo_url}
                        <img src={order.merchant.logo_url} alt="" class="h-8 w-8 rounded-lg object-cover" />
                      {:else}
                        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 dark:bg-slate-800">
                          <Store class="h-4 w-4 text-slate-400" />
                        </div>
                      {/if}
                      <span class="text-sm font-medium truncate max-w-[150px]">{order.merchant?.business_name ?? '—'}</span>
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    <div class="flex items-center gap-1.5">
                      <Crown class="h-3.5 w-3.5 text-amber-500" />
                      <span class="text-sm">{order.master?.full_name ?? '—'}</span>
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    <code class="rounded bg-slate-100 px-2 py-0.5 text-xs font-mono dark:bg-slate-800">{order.share_code}</code>
                  </Table.Cell>
                  <Table.Cell>
                    <div class="flex items-center gap-1">
                      <Users class="h-3.5 w-3.5 text-slate-400" />
                      <span class="text-sm">{order.members?.filter(m => m.status !== 'removed').length ?? 0}/{order.max_members}</span>
                    </div>
                  </Table.Cell>
                  <Table.Cell>
                    <span class="text-sm font-semibold">{formatPrice(order.total_amount)}</span>
                  </Table.Cell>
                  <Table.Cell>
                    <span class="text-xs text-slate-500">{splitLabel(order.bill_split_mode)}</span>
                  </Table.Cell>
                  <Table.Cell>
                    <Badge class="text-[10px] {statusColor(order.status)}">{order.status}</Badge>
                  </Table.Cell>
                  <Table.Cell>
                    <div class="flex items-center gap-1 text-xs text-slate-400">
                      <Clock class="h-3 w-3" />
                      {timeAgo(order.created_at)}
                    </div>
                  </Table.Cell>
                  <Table.Cell class="text-right">
                    <div class="flex items-center justify-end gap-1">
                      <Button variant="ghost" size="sm" onclick={() => goto(`/admin/group-orders/${order.id}`)}>
                        <Eye class="h-4 w-4" />
                      </Button>
                      {#if order.status !== 'cancelled' && order.status !== 'completed'}
                        <Button
                          variant="ghost"
                          size="sm"
                          class="text-red-500 hover:text-red-600"
                          disabled={cancelling === order.id}
                          onclick={() => cancelOrder(order.id)}
                        >
                          {#if cancelling === order.id}
                            <Loader2 class="h-4 w-4 animate-spin" />
                          {:else}
                            <XCircle class="h-4 w-4" />
                          {/if}
                        </Button>
                      {/if}
                    </div>
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        </div>

        <!-- Pagination -->
        <div class="flex items-center justify-between border-t px-4 py-3 dark:border-slate-700">
          <p class="text-xs text-slate-500">
            {isBn ? `মোট ${total}টি গ্রুপ অর্ডার` : `${total} group orders total`}
          </p>
          <div class="flex items-center gap-2">
            <Button variant="outline" size="sm" disabled={currentPage <= 1} onclick={prevPage}>
              <ChevronLeft class="h-4 w-4" />
            </Button>
            <span class="text-xs text-slate-600 dark:text-slate-400">{currentPage} / {totalPages}</span>
            <Button variant="outline" size="sm" disabled={currentPage >= totalPages} onclick={nextPage}>
              <ChevronRight class="h-4 w-4" />
            </Button>
          </div>
        </div>
      {/if}
    </CardContent>
  </Card>
</div>
