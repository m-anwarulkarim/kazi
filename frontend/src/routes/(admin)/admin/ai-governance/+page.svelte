<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Shield, RefreshCw, Sparkles } from "lucide-svelte";

  let stats = $state<any>(null);
  let logs = $state<any[]>([]);
  let loading = $state(true);

  async function loadGovernance() {
    loading = true;
    try {
      const [sRes, lRes] = await Promise.all([
        api.get("/admin/ai-governance/stats"),
        api.get<any[]>("/admin/ai-governance/logs"),
      ]);
      if (sRes.success) stats = sRes.data;
      if (lRes.success && Array.isArray(lRes.data)) logs = lRes.data;
    } finally {
      loading = false;
    }
  }

  onMount(loadGovernance);
</script>

<svelte:head><title>AI গভার্নেন্স ও অডিট | KAZI Admin</title></svelte:head>

<div class="max-w-6xl mx-auto space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
        <Shield class="w-6 h-6 text-[#5B4DFF]" /> AI গভার্নেন্স, সেফটি ও অডিট লগ
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        সকল LLM প্রম্পট, ল্যাটেন্সি, মডেল ইউসেজ এবং সেফটি ফ্ল্যাগ মনিটরিং
      </p>
    </div>
    <Button
      variant="outline"
      size="sm"
      onclick={loadGovernance}
      class="rounded-xl text-xs cursor-pointer"
      ><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ</Button
    >
  </div>

  {#if stats}
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <Card class="rounded-2xl"
        ><CardContent class="p-4"
          ><p class="text-xs text-slate-500">মোট AI কল</p>
          <p class="text-2xl font-black">
            {stats.total_calls ?? 0}
          </p></CardContent
        ></Card
      >
      <Card class="rounded-2xl"
        ><CardContent class="p-4"
          ><p class="text-xs text-slate-500">গড় ল্যাটেন্সি</p>
          <p class="text-2xl font-black text-[#5B4DFF]">
            {Math.round(stats.avg_latency_ms || 0)} ms
          </p></CardContent
        ></Card
      >
      <Card class="rounded-2xl"
        ><CardContent class="p-4"
          ><p class="text-xs text-slate-500">ফ্ল্যাগড কল</p>
          <p class="text-2xl font-black text-rose-600">
            {stats.flagged_calls ?? 0}
          </p></CardContent
        ></Card
      >
      <Card class="rounded-2xl"
        ><CardContent class="p-4"
          ><p class="text-xs text-slate-500">ক্যাশ হিট</p>
          <p class="text-2xl font-black text-emerald-600">
            {stats.cached_calls ?? 0}
          </p></CardContent
        ></Card
      >
    </div>
  {/if}

  <Card class="rounded-3xl border-slate-200/80 overflow-hidden">
    <CardContent class="p-0 divide-y divide-slate-100">
      {#if logs.length === 0}
        <p class="p-10 text-center text-xs text-slate-400">
          এখনো কোনো AI অডিট লগ রেকর্ড হয়নি — AI অ্যাসিস্ট্যান্ট, মিল প্ল্যানার
          বা NL BI ব্যবহার করলে এখানে দেখাবে।
        </p>
      {:else}
        {#each logs as log}
          <div class="p-4 space-y-1 text-xs">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <Badge class="bg-violet-50 text-[#5B4DFF] font-mono"
                  ><Sparkles class="w-3 h-3 mr-1" />{log.feature}</Badge
                >
                <Badge variant="outline" class="text-[10px]">{log.model}</Badge>
                <span class="text-slate-400"
                  >{log.latency_ms}ms · {log.user_role}</span
                >
              </div>
              <span class="font-mono text-[10px] text-slate-400"
                >{new Date(log.created_at).toLocaleString("bn-BD")}</span
              >
            </div>
            <p class="text-slate-700 truncate">
              <b>Prompt:</b>
              {log.prompt_preview}
            </p>
            <p class="text-slate-500 truncate">
              <b>Response:</b>
              {log.response_preview}
            </p>
          </div>
        {/each}
      {/if}
    </CardContent>
  </Card>
</div>
