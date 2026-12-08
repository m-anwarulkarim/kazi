<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import { Gift, Flame, Sparkles, Trophy, Disc3, PartyPopper } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);
  let status = $state<any>({
    claimed_today: false,
    streak_days: 1,
    history: [],
  });
  let spinning = $state(false);
  let lastReward = $state<any>(null);

  async function loadStatus() {
    try {
      const res = await api.get("/verticals/games/status");
      if (res.success && res.data) status = res.data;
    } catch {
      // guest
    }
  }

  async function playGame(gameType: string) {
    spinning = true;
    try {
      await new Promise((r) => setTimeout(r, 700));
      const res = await api.post("/verticals/games/claim", {
        game_type: gameType,
      });
      if (res.success) {
        lastReward = res.data;
        toast.success((res.data as any)?.reward_label || "You won a reward!");
        await loadStatus();
      } else
        toast.error(
          res.error ||
            (t('please_log_in_to_play')),
        );
    } finally {
      spinning = false;
    }
  }

  onMount(loadStatus);
</script>

<svelte:head
  ><title
    >{t('reward_games_daily_streak_kazi')}</title
  ></svelte:head
>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
  <div
    class="rounded-3xl bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500 text-white p-8 shadow-lg flex flex-wrap items-center justify-between gap-4"
  >
    <div>
      <Badge class="bg-white/20 text-white border-white/30 mb-2"
        ><Trophy class="w-3.5 h-3.5 mr-1" />
        {isBn ? "KAZI PLAY & WIN" : "KAZI PLAY & WIN"}</Badge
      >
      <h1 class="text-3xl font-black">
        {t('spintowin_daily_streaks_mystery_box')}
      </h1>
      <p class="text-sm text-white/90 mt-1">
        {t('play_every_day_and_win_free_delivery_coupons_and_l')}
      </p>
    </div>
    <div class="bg-white/20 backdrop-blur-md rounded-2xl px-5 py-3 text-center">
      <div class="text-xs font-bold">
        {t('daily_streak')}
      </div>
      <div class="text-3xl font-black flex items-center justify-center gap-1">
        <Flame class="w-6 h-6" />
        {status.streak_days}
        {t('days')}
      </div>
    </div>
  </div>

  {#if lastReward}
    <div
      class="p-5 rounded-2xl bg-emerald-50 border border-emerald-200 text-center space-y-1"
    >
      <p class="text-lg font-black text-emerald-700">
        <PartyPopper class="h-5 w-5 inline-block shrink-0" strokeWidth={2} aria-hidden="true" /> {lastReward.reward_label}
      </p>
      {#if lastReward.coupon_code}
        <p class="text-xs font-mono font-bold text-[#00EB79]">
          Coupon code: {lastReward.coupon_code}
        </p>
      {/if}
    </div>
  {/if}

  <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
    {#each [{ id: "spin_wheel", title: t('lucky_spin_wheel'), desc: t('spin_the_wheel_to_win_150_points_or_free_delivery'), icon: Disc3, btn: t('spin_now') }, { id: "mystery_box", title: t('mystery_gift_box'), desc: t('open_the_secret_box_for_a_surprise_voucher'), icon: Gift, btn: t('open_box') }, { id: "daily_streak", title: t('daily_checkin_bonus'), desc: t('claim_a_guaranteed_reward_for_consecutive_logins'), icon: Flame, btn: t('claim_now') }] as g}
      {@const GameIcon = g.icon}
      <Card class="rounded-3xl border-slate-200/80 text-center">
        <CardContent class="p-6 space-y-3">
          <div class="flex justify-center text-[#5B4DFF] dark:text-[#00EB79] {spinning ? 'animate-bounce' : ''}">
            <GameIcon class="h-12 w-12" strokeWidth={1.6} aria-hidden="true" />
          </div>
          <h2 class="text-base font-black text-slate-900 dark:text-white">
            {g.title}
          </h2>
          <p class="text-xs text-slate-500">{g.desc}</p>
          <Button
            onclick={() => playGame(g.id)}
            disabled={spinning}
            class="w-full rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer"
          >
            <Sparkles class="w-3.5 h-3.5 mr-1" />
            {spinning ? (t('please_wait')) : g.btn}
          </Button>
        </CardContent>
      </Card>
    {/each}
  </div>

  {#if status.history?.length > 0}
    <Card class="rounded-3xl border-slate-200/80">
      <CardContent class="p-5 space-y-2">
        <h3 class="text-sm font-bold flex items-center gap-1.5">
          <Gift class="w-4 h-4 text-[#00EB79]" />
          {t('recent_rewards')}
        </h3>
        {#each status.history as h}
          <div
            class="flex items-center justify-between text-xs py-2 border-b border-slate-100 last:border-0"
          >
            <span class="font-semibold">{h.reward_label}</span>
            <Badge class="bg-violet-50 text-[#00EB79] font-mono"
              >+{h.points_awarded} pts</Badge
            >
          </div>
        {/each}
      </CardContent>
    </Card>
  {/if}
</div>
