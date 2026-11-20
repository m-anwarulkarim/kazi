<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import { Gift, Flame, Sparkles, Trophy } from "lucide-svelte";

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
        toast.success((res.data as any)?.reward_label || "পুরস্কার জিতেছেন!");
        await loadStatus();
      } else
        toast.error(
          res.error ||
            (isBn ? "খেলতে অনুগ্রহ করে লগইন করুন" : "Please log in to play"),
        );
    } finally {
      spinning = false;
    }
  }

  onMount(loadStatus);
</script>

<svelte:head
  ><title
    >{isBn
      ? "রিওয়ার্ড গেমস ও ডেইলি স্ট্রিক | KAZI"
      : "Reward Games & Daily Streak | KAZI"}</title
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
        {isBn
          ? "স্পিন-টু-উইন, ডেইলি স্ট্রিক ও মিস্ট্রি বক্স"
          : "Spin-to-Win, Daily Streaks & Mystery Box"}
      </h1>
      <p class="text-sm text-white/90 mt-1">
        {isBn
          ? "প্রতিদিন খেলুন এবং ফ্রি ডেলিভারি কুপন ও লয়্যালটি পয়েন্ট জিতুন!"
          : "Play every day and win free delivery coupons and loyalty points!"}
      </p>
    </div>
    <div class="bg-white/20 backdrop-blur-md rounded-2xl px-5 py-3 text-center">
      <div class="text-xs font-bold">
        {isBn ? "ডেইলি স্ট্রিক" : "Daily Streak"}
      </div>
      <div class="text-3xl font-black flex items-center justify-center gap-1">
        <Flame class="w-6 h-6" />
        {status.streak_days}
        {isBn ? "দিন" : "days"}
      </div>
    </div>
  </div>

  {#if lastReward}
    <div
      class="p-5 rounded-2xl bg-emerald-50 border border-emerald-200 text-center space-y-1"
    >
      <p class="text-lg font-black text-emerald-700">
        🎉 {lastReward.reward_label}
      </p>
      {#if lastReward.coupon_code}
        <p class="text-xs font-mono font-bold text-[#00EB79]">
          কুপন কোড: {lastReward.coupon_code}
        </p>
      {/if}
    </div>
  {/if}

  <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
    {#each [{ id: "spin_wheel", title: isBn ? "লাকি স্পিন হুইল" : "Lucky Spin Wheel", desc: isBn ? "চাকা ঘুরিয়ে ১৫০ পয়েন্ট বা ফ্রি ডেলিভারি জিতুন" : "Spin the wheel to win 150 points or free delivery", emoji: "🎡", btn: isBn ? "স্পিন করুন" : "Spin Now" }, { id: "mystery_box", title: isBn ? "মিস্ট্রি গিফট বক্স" : "Mystery Gift Box", desc: isBn ? "গোপন বক্স খুলে সারপ্রাইজ ভাউচার পান" : "Open the secret box for a surprise voucher", emoji: "🎁", btn: isBn ? "বক্স খুলুন" : "Open Box" }, { id: "daily_streak", title: isBn ? "ডেইলি চেক-ইন বোনাস" : "Daily Check-in Bonus", desc: isBn ? "টানা লগইনে নিশ্চিত রিওয়ার্ড ক্লেইম করুন" : "Claim a guaranteed reward for consecutive logins", emoji: "🔥", btn: isBn ? "ক্লেইম করুন" : "Claim Now" }] as g}
      <Card class="rounded-3xl border-slate-200/80 text-center">
        <CardContent class="p-6 space-y-3">
          <div class="text-5xl {spinning ? 'animate-bounce' : ''}">
            {g.emoji}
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
            {spinning ? (isBn ? "অপেক্ষা করুন..." : "Please wait...") : g.btn}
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
          {isBn ? "সাম্প্রতিক পুরস্কারসমূহ" : "Recent Rewards"}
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
