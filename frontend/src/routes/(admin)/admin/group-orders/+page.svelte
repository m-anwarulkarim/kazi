<script lang="ts">
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { api } from '$lib/api';
  import { auth } from '$lib/stores/auth.svelte';
  import { country } from '$lib/stores/country.svelte';
  import { i18n } from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import {
    Activity,
    AlarmClock,
    Banknote,
    CalendarDays,
    Check,
    ChevronLeft,
    ChevronRight,
    Copy,
    Download,
    Eye,
    Flame,
    RefreshCw,
    RotateCcw,
    Search,
    Store,
    Trash2,
    Truck,
    Users,
    Wallet,
    X,
    XCircle,
  } from 'lucide-svelte';
  import * as Table from '$lib/components/ui/table/index.js';
  import { Badge } from '$lib/components/ui/badge/index.js';
  import { Button } from '$lib/components/ui/button/index.js';
  import { Input } from '$lib/components/ui/input/index.js';
  import { Skeleton } from '$lib/components/ui/skeleton/index.js';
  import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
  import type { KpiItem } from '$lib/components/admin/category-tree/types';
  import CancelGroupOrderDialog from './_components/CancelGroupOrderDialog.svelte';
  import DeleteGroupOrderDialog from './_components/DeleteGroupOrderDialog.svelte';

  interface Row {
    id: string;
    share_code: string;
    status: string;
    order_type: string;
    bill_split_mode: string;
    total_amount: number;
    currency: string;
    max_members: number;
    deadline?: string;
    created_at: string;
    merchant_name: string;
    merchant_logo: string;
    host_name: string;
    host_phone: string;
    member_count: number;
    members: { name: string; role: string }[];
    deleted_at?: string;
    deleted_by_name?: string;
    delete_reason?: string;
  }

  interface Stats {
    by_status: Record<string, number>;
    total: number;
    active: number;
    overdue: number;
    at_risk: number;
    today: number;
    today_sales: { currency: string; amount: number }[];
    trash: number;
  }

  const PER_PAGE = 20;
  const isBn = $derived(i18n.isBangla);
  const tr = (bn: string, en: string) => (isBn ? bn : en);

  // ── the URL is the single source of the filters, so back / refresh / shared links keep them ──
  const params = $derived(page.url.searchParams);
  const status = $derived(params.get('status') ?? '');
  const split = $derived(params.get('split') ?? '');
  const orderType = $derived(params.get('type') ?? '');
  const query = $derived(params.get('q') ?? '');
  const fromDate = $derived(params.get('from') ?? '');
  const toDate = $derived(params.get('to') ?? '');
  const overdue = $derived(params.get('overdue') === '1');
  const atRisk = $derived(params.get('at_risk') === '1');
  const isTrash = $derived(status === 'trash');
  const currentPage = $derived(Math.max(1, Number(params.get('page')) || 1));
  const hasFilters = $derived(!!(status || split || orderType || query || fromDate || toDate || overdue || atRisk));

  let rows = $state<Row[]>([]);
  let total = $state(0);
  let stats = $state<Stats | null>(null);
  let loading = $state(true);
  let loadError = $state(false);
  let cancelId = $state<string | null>(null);
  let deleteId = $state<string | null>(null);
  let restoringId = $state<string | null>(null);
  let copiedId = $state<string | null>(null);
  let searchText = $state(page.url.searchParams.get('q') ?? '');
  let now = $state(Date.now());

  const totalPages = $derived(Math.max(1, Math.ceil(total / PER_PAGE)));

  function setFilters(changes: Record<string, string>) {
    const next = new URL(page.url.href);
    // any filter change starts again from the first page
    if (!('page' in changes)) next.searchParams.delete('page');
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.searchParams.set(key, value);
      else next.searchParams.delete(key);
    }
    void goto(`${next.pathname}${next.search}`, { replace: true, reset: false });
  }

  function clearFilters() {
    searchText = '';
    void goto(page.url.pathname, { replace: true, reset: false });
  }

  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  function onSearchInput() {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => setFilters({ q: searchText.trim() }), 350);
  }

  /** local midnight of a yyyy-mm-dd value, optionally the following day (the API's `to` is exclusive) */
  function dayBoundary(value: string, nextDay = false): string {
    const [y, m, d] = value.split('-').map(Number);
    return new Date(y, m - 1, d + (nextDay ? 1 : 0)).toISOString();
  }

  let requestNo = 0;
  async function loadList(quiet = false) {
    const q = new URLSearchParams({ page: String(currentPage), limit: String(PER_PAGE) });
    if (status) q.set('status', status);
    if (split) q.set('split', split);
    if (orderType) q.set('order_type', orderType);
    if (query) q.set('search', query);
    if (overdue) q.set('overdue', '1');
    if (atRisk) q.set('at_risk', '1');
    if (fromDate) q.set('from', dayBoundary(fromDate));
    if (toDate) q.set('to', dayBoundary(toDate, true));

    const mine = ++requestNo;
    if (!quiet) {
      loading = true;
      loadError = false;
    }
    try {
      const res = await api.get<{ orders: Row[]; total: number }>(`/admin/group-orders?${q}`);
      if (mine !== requestNo) return; // a newer filter already asked again
      if (res.success && res.data) {
        rows = res.data.orders ?? [];
        total = res.data.total ?? 0;
      } else if (!quiet) {
        loadError = true;
      }
    } catch {
      if (mine === requestNo && !quiet) loadError = true;
    } finally {
      if (mine === requestNo) loading = false;
    }
  }

  async function loadStats() {
    const start = new Date();
    start.setHours(0, 0, 0, 0);
    try {
      const res = await api.get<Stats>(`/admin/group-orders/stats?day_start=${encodeURIComponent(start.toISOString())}`);
      if (res.success && res.data) stats = res.data;
    } catch {
      toast.error('Could not load the summary');
    }
  }

  function refresh() {
    void loadList();
    void loadStats();
  }

  let exporting = $state(false);
  async function exportCsv() {
    exporting = true;
    try {
      const q = new URLSearchParams();
      if (status) q.set('status', status);
      if (split) q.set('split', split);
      if (orderType) q.set('order_type', orderType);
      if (query) q.set('search', query);
      if (overdue) q.set('overdue', '1');
      if (atRisk) q.set('at_risk', '1');
      if (fromDate) q.set('from', dayBoundary(fromDate));
      if (toDate) q.set('to', dayBoundary(toDate, true));
      const url = URL.createObjectURL(await api.download(`/admin/group-orders/export?${q}`));
      const link = document.createElement('a');
      link.href = url;
      link.download = 'group-orders.csv';
      link.click();
      URL.revokeObjectURL(url);
    } catch {
      toast.error('Could not export');
    } finally {
      exporting = false;
    }
  }

  /** keeps live groups current without blanking the table; only while this tab is looked at */
  async function quietRefresh() {
    if (document.visibilityState !== 'visible' || loading || cancelId || deleteId || restoringId) return;
    await Promise.all([loadList(true), loadStats()]);
  }

  // reloads whenever a filter in the URL changes (loadList reads them before it first awaits)
  $effect(() => {
    void loadList();
  });
  $effect(() => {
    void loadStats();
    // keeps the deadline countdowns honest and the live rows fresh
    const tick = setInterval(() => {
      now = Date.now();
      void quietRefresh();
    }, 30_000);
    return () => {
      clearInterval(tick);
      clearTimeout(searchTimer);
    };
  });

  const STATUS: Record<string, { bn: string; en: string; tone: string }> = {
    open: { bn: '', en: 'Open', tone: 'bg-emerald-500/10 text-emerald-700 border-emerald-500/30 dark:text-emerald-400' },
    locked: { bn: '', en: 'Locked', tone: 'bg-amber-500/10 text-amber-700 border-amber-500/30 dark:text-amber-400' },
    submitted: { bn: '', en: 'Submitted', tone: 'bg-sky-500/10 text-sky-700 border-sky-500/30 dark:text-sky-400' },
    completed: { bn: '', en: 'Completed', tone: 'bg-green-500/10 text-green-700 border-green-500/30 dark:text-green-400' },
    cancelled: { bn: '', en: 'Cancelled', tone: 'bg-rose-500/10 text-rose-700 border-rose-500/30 dark:text-rose-400' },
  };
  const statusLabel = (s: string) => (STATUS[s] ? tr(STATUS[s].bn, STATUS[s].en) : s);

  const SPLITS = [
    { value: 'single', bn: '', en: 'Single payer' },
    { value: 'equal', bn: '', en: 'Equal split' },
    { value: 'per_item', bn: '', en: 'Per item' },
  ];
  const TYPES = [
    { value: 'delivery', bn: '', en: 'Delivery' },
    { value: 'pickup', bn: '', en: 'Pickup' },
  ];
  const splitOptions = $derived<FilterOption[]>([
    { value: 'single', label: 'Single payer', dotColor: 'indigo' },
    { value: 'equal', label: 'Equal split', dotColor: 'emerald' },
    { value: 'per_item', label: 'Per item', dotColor: 'amber' },
  ]);
  const typeOptions = $derived<FilterOption[]>([
    { value: 'delivery', label: 'Delivery', dotColor: 'emerald' },
    { value: 'pickup', label: 'Pickup', dotColor: 'indigo' },
  ]);
  function applyQuickDate(days: number) {
    const nowDt = new Date();
    const toStr = nowDt.toISOString().slice(0, 10);
    const fromDt = new Date(nowDt);
    fromDt.setDate(nowDt.getDate() - (days - 1));
    setFilters({ from: fromDt.toISOString().slice(0, 10), to: toStr });
  }
  const labelOf = (list: { value: string; bn: string; en: string }[], value: string, fallback: string) => {
    const hit = list.find((x) => x.value === value);
    return hit ? tr(hit.bn, hit.en) : fallback;
  };

  const money = (minor: number, currency: string) => i18n.formatMinorPrice(minor, currency);

  const salesText = $derived.by(() => {
    const sales = stats?.today_sales ?? [];
    if (sales.length === 0) return money(0, country.current.currency_code || 'BDT');
    return money(sales[0].amount, sales[0].currency) + (sales.length > 1 ? ` +${sales.length - 1}` : '');
  });

  const kpis = $derived<KpiItem[]>([
    { key: 'active', label: 'Open and locked', value: stats?.active ?? '—', tone: 'emerald', icon: Activity },
    { key: 'today', label: "Today's group orders", value: stats?.today ?? '—', tone: 'sky', icon: CalendarDays },
    { key: 'sales', label: "Today's sales", value: stats ? salesText : '—', tone: 'slate', icon: Banknote },
    {
      key: 'overdue',
      label: 'Stuck past deadline',
      value: stats?.overdue ?? '—',
      tone: 'rose',
      icon: AlarmClock,
      active: overdue,
      onclick: () => setFilters({ overdue: overdue ? '' : '1', status: '', at_risk: '' }),
    },
    {
      key: 'at_risk',
      label: 'About to go at risk',
      value: stats?.at_risk ?? '—',
      tone: 'amber',
      icon: Flame,
      active: atRisk,
      onclick: () => setFilters({ at_risk: atRisk ? '' : '1', status: '', overdue: '' }),
    },
  ]);

  const tabs = $derived([
    { value: '', label: 'All', count: stats?.total },
    ...Object.keys(STATUS).map((s) => ({ value: s, label: statusLabel(s), count: stats ? (stats.by_status[s] ?? 0) : undefined })),
  ]);

  // a left accent bar on each row, same colors as the status badge, so the list scans at a glance
  const ACCENT: Record<string, string> = {
    open: 'border-l-emerald-500',
    locked: 'border-l-amber-500',
    submitted: 'border-l-sky-500',
    completed: 'border-l-green-500',
    cancelled: 'border-l-rose-500',
  };
  const accentOf = (s: string) => ACCENT[s] ?? 'border-l-transparent';

  function timeAgo(value: string): string {
    const mins = Math.floor((now - new Date(value).getTime()) / 60000);
    if (mins < 1) return 'Just now';
    if (mins < 60) return `${mins}m ago`;
    const hours = Math.floor(mins / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.floor(hours / 24)}d ago`;
  }

  /** only a group that is still collecting items has a live deadline */
  function deadline(row: Row): { text: string; late: boolean } | null {
    if (!row.deadline || (row.status !== 'open' && row.status !== 'locked')) return null;
    const mins = Math.round((new Date(row.deadline).getTime() - now) / 60000);
    if (mins <= 0) return { text: 'Deadline passed', late: true };
    const text = mins < 60 ? `${mins}m left` : `${Math.floor(mins / 60)}h left`;
    return { text, late: false };
  }

  const initial = (name: string) => (name.trim()[0] ?? '?').toUpperCase();
  const canEditStatus = $derived(auth.hasPermission('orders.edit'));
  const canDeletePerm = $derived(auth.hasPermission('orders.delete'));
  const canCancel = (s: string) => canEditStatus && s !== 'cancelled' && s !== 'completed';
  const canDelete = (_s: string) => canDeletePerm;
  const open = (id: string) => void goto(`/admin/group-orders/${id}`);
  let unlockingId = $state<string | null>(null);

  async function unlockGroupOrder(id: string) {
    unlockingId = id;
    try {
      const res = await api.post(`/admin/group-orders/${id}/unlock`, {});
      if (res.success) {
        toast.success('Group order unlocked to Open');
        await refresh();
      } else {
        toast.error(res.error || res.message || 'Could not unlock group order');
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Could not unlock group order');
    } finally {
      unlockingId = null;
    }
  }

  async function copyCode(row: Row) {
    try {
      await navigator.clipboard.writeText(row.share_code);
      copiedId = row.id;
      setTimeout(() => { if (copiedId === row.id) copiedId = null; }, 1500);
    } catch {
      toast.error('Could not copy');
    }
  }

  async function restore(id: string) {
    restoringId = id;
    try {
      const res = await api.post(`/admin/group-orders/${id}/restore`, {});
      if (!res.success) {
        toast.error(res.error || res.message || 'Could not restore');
        return;
      }
      toast.success('Group order restored');
      refresh();
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : 'Could not restore');
    } finally {
      restoringId = null;
    }
  }
</script>

<svelte:head>
  <title>{'Group Orders'} — Admin</title>
</svelte:head>

<CancelGroupOrderDialog groupOrderId={cancelId} onclose={() => (cancelId = null)} ondone={refresh} />
<DeleteGroupOrderDialog
  groupOrderId={deleteId}
  shareCode={rows.find((r) => r.id === deleteId)?.share_code ?? ''}
  memberCount={rows.find((r) => r.id === deleteId)?.member_count ?? 0}
  isActive={(() => {
    const st = rows.find((r) => r.id === deleteId)?.status ?? '';
    return st !== '' && st !== 'cancelled' && st !== 'completed';
  })()}
  onclose={() => (deleteId = null)}
  ondone={refresh}
/>

{#snippet statusBadge(row: Row)}
  {@const dl = deadline(row)}
  {@const canAct = !isTrash && canEditStatus && (row.status === 'locked' || canCancel(row.status))}
  {#if canAct}
    <select
      aria-label="Change group order status"
      disabled={unlockingId === row.id}
      value={row.status}
      onchange={(e) => {
        const val = (e.currentTarget as HTMLSelectElement).value;
        (e.currentTarget as HTMLSelectElement).value = row.status;
        if (val === 'open' && row.status === 'locked') {
          void unlockGroupOrder(row.id);
        } else if (val === 'cancelled') {
          cancelId = row.id;
        }
      }}
      class="cursor-pointer rounded-full border px-2.5 py-0.5 text-[11px] font-bold outline-none focus:ring-2 focus:ring-primary/30 {STATUS[row.status]?.tone ?? ''}"
    >
      <option value={row.status}>{statusLabel(row.status)}</option>
      {#if row.status === 'locked'}
        <option value="open">Unlock → Open</option>
      {/if}
      {#if canCancel(row.status)}
        <option value="cancelled">Cancel Group Order…</option>
      {/if}
    </select>
  {:else}
    <Badge variant="outline" class="whitespace-nowrap font-bold {STATUS[row.status]?.tone ?? ''}">{statusLabel(row.status)}</Badge>
  {/if}
  {#if dl}
    <p class="mt-1 text-[11px] font-semibold {dl.late ? 'text-destructive' : 'text-muted-foreground'}">{dl.text}</p>
  {/if}
{/snippet}

{#snippet members(row: Row)}
  <div class="flex items-center gap-2">
    <div class="flex -space-x-2">
      {#each row.members as m, i (i)}
        <span
          class="flex size-7 items-center justify-center rounded-full border-2 border-card text-[11px] font-black {m.role === 'master' ? 'bg-primary/15 text-primary' : 'bg-muted text-muted-foreground'}"
          title={m.name || 'Guest'}
        >
          {initial(m.name)}
        </span>
      {/each}
    </div>
    <span class="text-xs font-semibold text-muted-foreground">{row.member_count}/{row.max_members}</span>
  </div>
{/snippet}

{#snippet store(row: Row)}
  <div class="flex min-w-0 items-center gap-3">
    <div class="relative flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-border bg-muted text-muted-foreground">
      <Store class="size-4" aria-hidden="true" />
      {#if row.merchant_logo}
        <img src={row.merchant_logo} alt="" loading="lazy" class="absolute inset-0 size-full object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
      {/if}
    </div>
    <div class="min-w-0">
      <p class="truncate text-sm font-bold text-foreground">{row.merchant_name || '—'}</p>
      <p class="flex items-center gap-1 truncate text-xs text-muted-foreground">
        <button
          type="button"
          onclick={() => copyCode(row)}
          class="inline-flex items-center gap-1 rounded font-mono hover:text-foreground"
          title={'Copy code'}
        >
          {row.share_code}
          {#if copiedId === row.id}<Check class="size-3 text-emerald-500" aria-hidden="true" />{:else}<Copy class="size-3 opacity-50" aria-hidden="true" />{/if}
        </button>
        · {labelOf(TYPES, row.order_type, row.order_type)}
      </p>
      {#if isTrash && row.delete_reason}
        <p class="mt-0.5 truncate text-[11px] text-destructive" title={row.delete_reason}>{'Reason'}: {row.delete_reason}</p>
      {/if}
    </div>
  </div>
{/snippet}

<div class="space-y-5 pb-10">
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="flex items-center gap-3">
      <div class="flex size-11 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-sm">
        <Users class="size-5" aria-hidden="true" />
      </div>
      <div>
        <h1 class="text-xl font-black text-foreground">{'Group orders'}</h1>
        <p class="text-xs text-muted-foreground">{'See, search and manage shared orders'}</p>
      </div>
    </div>
    <div class="flex items-center gap-2">
      <Button variant="outline" size="sm" onclick={exportCsv} disabled={exporting || total === 0}>
        <Download />{'Export CSV'}
      </Button>
      <Button variant="outline" size="sm" onclick={refresh} disabled={loading}>
        <RefreshCw class={loading ? 'animate-spin' : ''} />{'Refresh'}
      </Button>
    </div>
  </div>

  <!-- 5 Balanced KPI Cards in 1 Crisp Row -->
  <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
    {#each kpis as item (item.key)}
      {@const Icon = item.icon}
      {@const toneCls =
        item.tone === 'emerald'
          ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-400'
          : item.tone === 'sky'
            ? 'bg-sky-50 text-sky-600 dark:bg-sky-500/15 dark:text-sky-400'
            : item.tone === 'rose'
              ? 'bg-rose-50 text-rose-600 dark:bg-rose-500/15 dark:text-rose-400'
              : item.tone === 'amber'
                ? 'bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-400'
                : 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'}
      {@const valueCls =
        item.tone === 'emerald'
          ? 'text-emerald-600 dark:text-emerald-400'
          : item.tone === 'sky'
            ? 'text-sky-600 dark:text-sky-400'
            : item.tone === 'rose'
              ? 'text-rose-600 dark:text-rose-400'
              : item.tone === 'amber'
                ? 'text-amber-600 dark:text-amber-400'
                : 'text-slate-900 dark:text-slate-100'}
      <button
        type="button"
        disabled={!item.onclick}
        onclick={() => item.onclick?.()}
        class="flex items-center gap-3 rounded-2xl border bg-card p-3.5 text-left shadow-2xs transition-all {item.active
          ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15'
          : 'border-border'} {item.onclick ? 'cursor-pointer hover:border-slate-300 dark:hover:border-slate-600' : 'cursor-default'}"
      >
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl {toneCls}">
          {#if Icon}<Icon class="size-4" />{/if}
        </div>
        <div class="min-w-0">
          <p class="truncate text-[11px] font-semibold text-muted-foreground">{item.label}</p>
          <p class="text-lg font-black leading-tight mt-0.5 {valueCls}">{item.value}</p>
        </div>
      </button>
    {/each}
  </div>

  <!-- Unified Status Tabs + Professional Filter Card -->
  <div class="rounded-2xl border border-border bg-card p-3.5 sm:p-4 shadow-xs space-y-3">
    <div class="flex flex-wrap items-center gap-2">
      <div class="flex gap-1 overflow-x-auto rounded-xl bg-muted p-1" role="group" aria-label={'Status'}>
        {#each tabs as tab (tab.value)}
          <button
            type="button"
            aria-pressed={status === tab.value && !overdue}
            onclick={() => setFilters({ status: tab.value, overdue: '', at_risk: '' })}
            class="flex shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold transition-colors {status === tab.value && !overdue ? 'bg-[#5B4DFF] text-white shadow-xs' : 'text-muted-foreground hover:text-foreground'}"
          >
            {tab.label}
            {#if tab.count !== undefined}<span class="rounded-full px-1.5 text-[10px] {status === tab.value && !overdue ? 'bg-white/20 text-white' : 'bg-muted-foreground/15'}">{tab.count}</span>{/if}
          </button>
        {/each}
        <button
          type="button"
          aria-pressed={isTrash}
          onclick={() => setFilters({ status: isTrash ? '' : 'trash', overdue: '', at_risk: '' })}
          class="flex shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold transition-colors {isTrash ? 'bg-rose-600 text-white shadow-xs' : 'text-muted-foreground hover:text-destructive'}"
        >
          <Trash2 class="size-3.5" aria-hidden="true" />
          {'Trash'}
          {#if stats?.trash !== undefined}<span class="rounded-full px-1.5 text-[10px] {isTrash ? 'bg-white/20 text-white' : 'bg-muted-foreground/15'}">{stats.trash}</span>{/if}
        </button>
      </div>

      <button
        type="button"
        aria-pressed={atRisk}
        onclick={() => setFilters({ at_risk: atRisk ? '' : '1', status: '', overdue: '' })}
        class="flex shrink-0 cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-bold transition-colors {atRisk ? 'border-orange-500/40 bg-orange-500/10 text-orange-600 dark:text-orange-400' : 'border-border text-muted-foreground hover:text-foreground'}"
      >
        <Flame class="size-3.5" aria-hidden="true" />
        {'At risk'}
        {#if stats?.at_risk !== undefined}<span class="rounded-full bg-muted-foreground/15 px-1.5 text-[10px]">{stats.at_risk}</span>{/if}
      </button>
    </div>

    {#if !isTrash}
      <div class="flex flex-wrap items-center gap-2.5 pt-2 border-t border-border/60">
        <div class="relative flex-1 min-w-[220px]">
          <Search class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input
            bind:value={searchText}
            oninput={onSearchInput}
            class="h-10 rounded-xl bg-slate-50/90 dark:bg-slate-800/80 border-slate-200 dark:border-slate-700 pl-10 pr-8 text-xs font-medium"
            aria-label={'Search'}
            placeholder={'Restaurant, host, phone or code...'}
          />
          {#if searchText}
            <button
              type="button"
              onclick={() => { searchText = ''; setFilters({ q: '' }); }}
              aria-label="Clear search"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-slate-400 hover:text-slate-600 cursor-pointer"
            >
              <X class="size-3.5" />
            </button>
          {/if}
        </div>

        <FilterDropdown
          value={split || 'ALL'}
          options={splitOptions}
          allLabel="Any split"
          searchable={false}
          icon={Wallet}
          widthClass="w-full sm:w-40"
          menuWidthClass="w-48"
          onchange={(v) => setFilters({ split: v === 'ALL' ? '' : v })}
        />

        <FilterDropdown
          value={orderType || 'ALL'}
          options={typeOptions}
          allLabel="Any type"
          searchable={false}
          icon={Truck}
          widthClass="w-full sm:w-36"
          menuWidthClass="w-44"
          onchange={(v) => setFilters({ type: v === 'ALL' ? '' : v })}
        />

        <!-- Unified Date Range Pill -->
        <div class="flex flex-wrap sm:flex-nowrap items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-2.5 h-auto sm:h-10 py-1.5 sm:py-0">
          <CalendarDays class="size-3.5 text-slate-400 shrink-0" />
          <input
            type="date"
            value={fromDate}
            max={toDate || undefined}
            onchange={(e) => setFilters({ from: e.currentTarget.value })}
            aria-label={'From date'}
            class="bg-transparent text-xs font-semibold text-slate-700 dark:text-slate-200 focus:outline-none w-[112px] cursor-pointer"
          />
          <span class="text-slate-300 dark:text-slate-600 text-xs font-bold">→</span>
          <input
            type="date"
            value={toDate}
            min={fromDate || undefined}
            onchange={(e) => setFilters({ to: e.currentTarget.value })}
            aria-label={'To date'}
            class="bg-transparent text-xs font-semibold text-slate-700 dark:text-slate-200 focus:outline-none w-[112px] cursor-pointer"
          />
          {#if fromDate || toDate}
            <button
              type="button"
              onclick={() => setFilters({ from: '', to: '' })}
              aria-label="Clear dates"
              class="p-0.5 rounded-md text-slate-400 hover:text-rose-600 cursor-pointer"
            >
              <X class="size-3.5" />
            </button>
          {/if}
        </div>

        <!-- Quick Date Presets -->
        <div class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-0.5 h-10 shrink-0">
          {#each [{ label: 'Today', days: 1 }, { label: '7D', days: 7 }, { label: '30D', days: 30 }] as preset}
            <button
              type="button"
              onclick={() => applyQuickDate(preset.days)}
              class="px-2.5 h-full rounded-lg text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:bg-[#5B4DFF]/10 hover:text-[#5B4DFF] transition-colors cursor-pointer"
            >
              {preset.label}
            </button>
          {/each}
        </div>

        {#if hasFilters}
          <Button
            variant="outline"
            size="sm"
            onclick={clearFilters}
            class="h-10 px-3 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold cursor-pointer"
          >
            <RotateCcw class="size-3.5" />
            <span>{'Clear'}</span>
          </Button>
        {/if}
      </div>
    {/if}
  </div>

  <div class="overflow-hidden rounded-2xl border border-border bg-card shadow-xs">
    {#if loading}
      <div class="space-y-3 p-4">
        {#each [0, 1, 2, 3, 4] as i (i)}<Skeleton class="h-12 w-full rounded-xl" />{/each}
      </div>
    {:else if loadError}
      <div class="py-16 text-center">
        <p class="text-sm text-destructive" role="alert">{'Could not load the list'}</p>
        <Button variant="outline" size="sm" class="mt-3" onclick={refresh}><RefreshCw />{'Try again'}</Button>
      </div>
    {:else if rows.length === 0}
      <div class="flex flex-col items-center gap-2 py-16 text-muted-foreground">
        {#if isTrash}
          <Trash2 class="size-10 opacity-40" aria-hidden="true" />
          <p class="text-sm">{'Trash is empty'}</p>
        {:else}
          <Users class="size-10 opacity-40" aria-hidden="true" />
          <p class="text-sm">{hasFilters ? 'Nothing matches these filters' : 'No group orders yet'}</p>
          {#if hasFilters}<Button variant="outline" size="sm" onclick={clearFilters}>{'Clear filters'}</Button>{/if}
        {/if}
      </div>
    {:else}
      <!-- desktop and tablet -->
      <div class="hidden overflow-x-auto md:block">
        <Table.Root>
          <Table.Header>
            <Table.Row class="bg-muted/40 hover:bg-muted/40">
              {#each ['Restaurant', 'Host', 'Members', 'Total', 'Status', 'Created'] as head (head)}
                <Table.Head class="text-[11px] font-bold uppercase tracking-wider">{head}</Table.Head>
              {/each}
              <Table.Head class="text-right text-[11px] font-bold uppercase tracking-wider">{'Actions'}</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each rows as row (row.id)}
              <Table.Row class="border-l-4 {accentOf(row.status)} {isTrash ? 'opacity-70' : ''}">
                <Table.Cell class="max-w-[260px]">{@render store(row)}</Table.Cell>
                <Table.Cell>
                  <p class="text-sm font-semibold">{row.host_name || '—'}</p>
                  <p class="text-xs text-muted-foreground">{row.host_phone}</p>
                </Table.Cell>
                <Table.Cell>{@render members(row)}</Table.Cell>
                <Table.Cell>
                  <p class="text-sm font-black">{money(row.total_amount, row.currency)}</p>
                  <p class="text-[11px] text-muted-foreground">{labelOf(SPLITS, row.bill_split_mode, '—')}</p>
                </Table.Cell>
                <Table.Cell>{@render statusBadge(row)}</Table.Cell>
                <Table.Cell class="whitespace-nowrap text-xs text-muted-foreground" title={new Date(row.created_at).toLocaleString()}>{timeAgo(row.created_at)}</Table.Cell>
                <Table.Cell class="text-right">
                  <div class="inline-flex items-center gap-1">
                    {#if isTrash}
                      <Button variant="ghost" size="icon-sm" class="text-emerald-600 hover:bg-emerald-500/10 hover:text-emerald-600" disabled={restoringId === row.id} onclick={() => restore(row.id)} aria-label={'Restore'}><RotateCcw /></Button>
                    {:else}
                      <Button variant="ghost" size="icon-sm" onclick={() => open(row.id)} aria-label={'View details'}><Eye /></Button>
                      {#if canCancel(row.status)}
                        <Button variant="ghost" size="icon-sm" class="text-destructive hover:bg-destructive/10 hover:text-destructive" onclick={() => (cancelId = row.id)} aria-label={'Cancel group order'}><XCircle /></Button>
                      {/if}
                      {#if canDelete(row.status)}
                        <Button variant="ghost" size="icon-sm" class="text-destructive hover:bg-destructive/10 hover:text-destructive" onclick={() => (deleteId = row.id)} aria-label={'Delete group order'}><Trash2 /></Button>
                      {/if}
                    {/if}
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>

      <!-- phones: one card per order -->
      <ul class="divide-y divide-border md:hidden">
        {#each rows as row (row.id)}
          <li class="space-y-3 border-l-4 p-4 {accentOf(row.status)} {isTrash ? 'opacity-70' : ''}">
            <div class="flex items-start justify-between gap-3">
              {@render store(row)}
              <div class="shrink-0 text-right">{@render statusBadge(row)}</div>
            </div>
            <div class="flex items-center justify-between gap-3">
              {@render members(row)}
              <p class="text-sm font-black">{money(row.total_amount, row.currency)}</p>
            </div>
            <div class="flex items-center justify-between gap-2">
              <p class="truncate text-xs text-muted-foreground">{row.host_name || '—'} · {timeAgo(row.created_at)}</p>
              <div class="flex shrink-0 gap-1">
                {#if isTrash}
                  <Button variant="outline" size="sm" class="text-emerald-600" disabled={restoringId === row.id} onclick={() => restore(row.id)}><RotateCcw />{'Restore'}</Button>
                {:else}
                  <Button variant="outline" size="sm" onclick={() => open(row.id)}><Eye />{'View'}</Button>
                  {#if canCancel(row.status)}
                    <Button variant="ghost" size="sm" class="text-destructive" onclick={() => (cancelId = row.id)}><XCircle />{'Cancel'}</Button>
                  {/if}
                  {#if canDelete(row.status)}
                    <Button variant="ghost" size="sm" class="text-destructive" onclick={() => (deleteId = row.id)}><Trash2 />{'Delete'}</Button>
                  {/if}
                {/if}
              </div>
            </div>
          </li>
        {/each}
      </ul>

      <div class="flex items-center justify-between border-t border-border px-4 py-3">
        <p class="text-xs text-muted-foreground">
          {`${(currentPage - 1) * PER_PAGE + 1}–${Math.min(currentPage * PER_PAGE, total)} of ${total}`}
        </p>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="icon-sm" disabled={currentPage <= 1} onclick={() => setFilters({ page: String(currentPage - 1) })} aria-label={'Previous page'}><ChevronLeft /></Button>
          <span class="text-xs text-muted-foreground">{currentPage} / {totalPages}</span>
          <Button variant="outline" size="icon-sm" disabled={currentPage >= totalPages} onclick={() => setFilters({ page: String(currentPage + 1) })} aria-label={'Next page'}><ChevronRight /></Button>
        </div>
      </div>
    {/if}
  </div>
</div>
