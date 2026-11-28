<script lang="ts">
  import { api } from '$lib/api';
  import { t, formatNumber } from '$lib/i18n/index.svelte.js';
  import { auth } from '$lib/stores/auth.svelte';
  import { Trophy, Medal, Award, Crown } from 'lucide-svelte';

  interface LeaderboardEntry {
    user_id: string;
    full_name: string;
    avatar_url?: string | null;
    role: string;
    confirmed: number;
    delivered: number;
    cancelled: number;
    return_rate: number;
  }

  const periods = ['today', 'week', 'month', 'lifetime'] as const;
  type Period = (typeof periods)[number];

  let activePeriod = $state<Period>('today');
  let entries = $state<LeaderboardEntry[]>([]);
  let loading = $state(false);

  const periodLabels: Record<Period, string> = {
    today: 'Today',
    week: 'Week',
    month: 'Month',
    lifetime: 'Lifetime'
  };

  async function fetchLeaderboard(period: Period) {
    loading = true;
    try {
      const res = await api.get<{ entries: LeaderboardEntry[] }>(`/admin/leaderboard?period=${period}`);
      entries = res?.data?.entries ?? [];
    } catch {
      entries = [];
    } finally {
      loading = false;
    }
  }

  function switchPeriod(p: Period) {
    activePeriod = p;
    fetchLeaderboard(p);
  }

  // Load on mount
  $effect(() => {
    fetchLeaderboard(activePeriod);
  });

  function rankIcon(index: number) {
    if (index === 0) return Crown;
    if (index === 1) return Medal;
    if (index === 2) return Award;
    return null;
  }

  function rankColor(index: number) {
    if (index === 0) return 'text-amber-500';
    if (index === 1) return 'text-slate-400';
    if (index === 2) return 'text-amber-700';
    return 'text-slate-400';
  }

  function initials(name: string): string {
    return name
      .split(' ')
      .map((w) => w[0])
      .join('')
      .slice(0, 2)
      .toUpperCase();
  }

  const currentUserId = $derived(auth.user?.id);
</script>

<section class="kz-panel relative rounded-2xl border border-slate-200/80 bg-white shadow-xs">
  <!-- Header -->
  <div class="flex items-center justify-between gap-3 px-5 sm:px-6 pt-5 pb-3">
    <div class="flex items-center gap-2">
      <Trophy class="h-5 w-5 text-amber-500" />
      <h3 class="text-sm font-semibold text-slate-900">{t('leaderboard') || 'Leaderboard'}</h3>
    </div>
    <!-- Period tabs -->
    <div class="flex items-center gap-0.5 rounded-lg bg-slate-100 p-0.5">
      {#each periods as p (p)}
        <button
          class="rounded-md px-2.5 py-1 text-xs font-medium transition-all
            {activePeriod === p
              ? 'bg-white text-slate-900 shadow-sm'
              : 'text-slate-500 hover:text-slate-700'}"
          onclick={() => switchPeriod(p)}
        >
          {periodLabels[p]}
        </button>
      {/each}
    </div>
  </div>

  <!-- Content -->
  <div class="px-5 sm:px-6 pb-5">
    {#if loading}
      <div class="space-y-3">
        {#each Array(4) as _}
          <div class="flex items-center gap-3">
            <div class="h-9 w-9 animate-pulse rounded-full bg-slate-100"></div>
            <div class="flex-1 space-y-1.5">
              <div class="h-3 w-28 animate-pulse rounded bg-slate-100"></div>
              <div class="h-2.5 w-20 animate-pulse rounded bg-slate-100"></div>
            </div>
            <div class="h-5 w-10 animate-pulse rounded bg-slate-100"></div>
          </div>
        {/each}
      </div>
    {:else if entries.length === 0}
      <div class="grid h-24 place-items-center text-xs text-slate-500">
        {t('no_data_for_this_period') || 'No data for this period'}
      </div>
    {:else}
      <div class="space-y-2">
        {#each entries as entry, i (entry.user_id)}
          {@const isMe = entry.user_id === currentUserId}
          {@const Icon = rankIcon(i)}
          <div
            class="flex items-center gap-3 rounded-xl px-3 py-2.5 transition-colors
              {isMe ? 'bg-emerald-50 ring-1 ring-emerald-200' : 'hover:bg-slate-50'}"
          >
            <!-- Rank -->
            <div class="flex w-6 items-center justify-center">
              {#if Icon}
                <Icon class="h-4.5 w-4.5 {rankColor(i)}" />
              {:else}
                <span class="text-xs font-semibold text-slate-400">{i + 1}</span>
              {/if}
            </div>

            <!-- Avatar -->
            {#if entry.avatar_url}
              <img
                src={entry.avatar_url}
                alt={entry.full_name}
                class="h-9 w-9 rounded-full object-cover ring-2 {isMe ? 'ring-emerald-300' : 'ring-slate-200'}"
              />
            {:else}
              <div
                class="flex h-9 w-9 items-center justify-center rounded-full text-xs font-bold
                  {isMe
                    ? 'bg-emerald-100 text-emerald-700 ring-2 ring-emerald-300'
                    : 'bg-slate-100 text-slate-600 ring-2 ring-slate-200'}"
              >
                {initials(entry.full_name)}
              </div>
            {/if}

            <!-- Info -->
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-1.5">
                <span class="truncate text-sm font-medium text-slate-900">{entry.full_name}</span>
                {#if isMe}
                  <span class="text-[10px] font-medium text-emerald-600">({t('you') || 'you'})</span>
                {/if}
              </div>
              <p class="text-[11px] text-slate-500">
                {t('delivered')} {formatNumber(entry.delivered)} · {t('cancelled')} {formatNumber(entry.cancelled)}
              </p>
            </div>

            <!-- Stats -->
            <div class="text-right shrink-0">
              <div class="text-sm font-bold tabular-nums text-slate-900">{formatNumber(entry.confirmed)}</div>
              <div class="text-[10px] text-slate-500">{t('status_confirmed') || 'Confirmed'}</div>
            </div>

            <!-- Return rate -->
            <div class="text-right shrink-0 w-12">
              <div class="text-sm font-bold tabular-nums {entry.return_rate > 10 ? 'text-red-500' : 'text-emerald-600'}">
                {entry.return_rate.toFixed(0)}%
              </div>
              <div class="text-[10px] text-slate-500">{t('return') || 'Return'}</div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</section>
