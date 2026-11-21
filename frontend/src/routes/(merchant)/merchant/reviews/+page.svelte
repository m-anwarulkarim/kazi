<script lang="ts">
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { toast } from "svelte-sonner";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Star, MessageSquare, Send, Sparkles, Loader2 } from "lucide-svelte";

  let loading = $state(true);
  let reviews = $state<any[]>([]);
  let replyingTo = $state<string | null>(null);
  let replyText = $state("");
  let submitting = $state(false);
  let generatingReplyFor = $state<string | null>(null);

  async function generateAIReply(review: any) {
    const id = review.review_id || review.id;
    replyingTo = id;
    generatingReplyFor = id;
    try {
      const res = await api.post<{ reply: string; sentiment: string }>(
        "/ai/merchant/review-reply",
        {
          rating: review.rating || 5,
          review_text: review.comment || "",
          customer_name: review.user_name || "",
        },
      );
      if (res.success && res.data?.reply) {
        replyText = res.data.reply;
        toast.success(
          i18n.isBangla
            ? "AI অটো-রিপ্লাই ড্রাফট তৈরি হয়েছে! চাইলে এডিট করে পাঠান"
            : "AI auto-reply draft generated! You can edit before sending",
        );
      } else {
        toast.error(
          res.error ||
            (i18n.isBangla
              ? "AI রিপ্লাই তৈরি করা যায়নি"
              : "Failed to generate AI reply"),
        );
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "AI সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে"
          : "Could not connect to AI service",
      );
    } finally {
      generatingReplyFor = null;
    }
  }

  async function loadReviews() {
    loading = true;
    try {
      const res = await api.get<any[]>("/restaurants/my/reviews?limit=50");
      if (res.success) reviews = res.data || [];
    } catch {
      toast.error(
        i18n.isBangla ? "রিভিউ লোড করতে সমস্যা" : "Failed to load reviews",
      );
    } finally {
      loading = false;
    }
  }

  async function respond(reviewId: string) {
    if (!replyText.trim()) {
      toast.error(
        i18n.isBangla ? "রিপ্লাই লিখুন" : "Please enter a response",
      );
      return;
    }
    submitting = true;
    try {
      const res = await api.post(
        `/restaurants/my/reviews/${reviewId}/respond`,
        { response_text: replyText },
      );
      if (res.success) {
        toast.success(
          i18n.isBangla ? "রিপ্লাই সেভ হয়েছে!" : "Reply saved successfully!",
        );
        replyingTo = null;
        replyText = "";
        loadReviews();
      } else {
        toast.error(
          res.error ||
            res.message ||
            (i18n.isBangla ? "সমস্যা হয়েছে" : "An error occurred"),
        );
      }
    } catch {
      toast.error(i18n.isBangla ? "সমস্যা হয়েছে" : "An error occurred");
    } finally {
      submitting = false;
    }
  }

  function renderStars(rating: number): string {
    const r = Math.min(5, Math.max(0, Math.round(Number(rating) || 0)));
    return "★".repeat(r) + "☆".repeat(5 - r);
  }

  $effect(() => {
    loadReviews();
  });
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-xl font-black text-slate-900">
        {i18n.isBangla ? "কাস্টমার রিভিউ" : "Customer Reviews"}
      </h1>
      <p class="text-sm text-slate-500 mt-1">
        {i18n.isBangla
          ? "রিভিউ দেখুন ও রিপ্লাই দিন"
          : "View customer feedback and send replies"}
      </p>
    </div>
    <Star class="w-8 h-8 text-[#5B4DFF]" />
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <div
        class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
      ></div>
    </div>
  {:else}
    <div class="space-y-3">
      {#each reviews as review}
        <div class="bg-white rounded-2xl border border-slate-200 p-4 space-y-3">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-sm font-bold text-slate-900">{review.user_name}</p>
              <div class="flex items-center gap-2 mt-0.5">
                <span class="text-amber-500 text-sm tracking-wider"
                  >{renderStars(review.rating)}</span
                >
                <span class="text-[10px] text-slate-400"
                  >{new Date(review.created_at).toLocaleDateString(
                    i18n.isBangla ? "bn-BD" : "en-US",
                  )}</span
                >
              </div>
            </div>
            <Badge
              class="{review.rating >= 4
                ? 'bg-emerald-100 text-emerald-700'
                : review.rating >= 3
                  ? 'bg-amber-100 text-amber-700'
                  : 'bg-red-100 text-red-700'} text-xs font-bold"
            >
              {formatNumber(review.rating)}/5
            </Badge>
          </div>

          {#if review.comment}
            <p class="text-sm text-slate-700 bg-slate-50 rounded-xl p-3">
              {review.comment}
            </p>
          {/if}

          {#if review.response_text}
            <div class="bg-violet-50 border border-violet-100 rounded-xl p-3">
              <p class="text-[10px] font-bold text-[#5B4DFF] mb-1">
                {i18n.isBangla ? "আপনার রিপ্লাই:" : "Your reply:"}
              </p>
              <p class="text-sm text-slate-700">{review.response_text}</p>
            </div>
          {/if}

          {#if replyingTo === review.review_id}
            <div class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-semibold text-slate-500">
                  {i18n.isBangla ? "গ্রাহকের জন্য রিপ্লাই" : "Reply to Customer"}
                </span>
                <button
                  type="button"
                  onclick={() => generateAIReply(review)}
                  disabled={generatingReplyFor === review.review_id}
                  class="inline-flex items-center gap-1.5 text-[11px] font-bold px-2.5 py-1 rounded-lg bg-violet-50 text-[#5B4DFF] hover:bg-violet-100 border border-violet-200 transition-colors disabled:opacity-50 cursor-pointer"
                >
                  {#if generatingReplyFor === review.review_id}
                    <Loader2 class="w-3 h-3 animate-spin" />
                    <span>{i18n.isBangla ? "AI ড্রাফট তৈরি হচ্ছে..." : "Generating AI draft..."}</span>
                  {:else}
                    <Sparkles class="w-3 h-3" />
                    <span>{i18n.isBangla ? "AI অটো-রিপ্লাই" : "AI Auto-Reply"}</span>
                  {/if}
                </button>
              </div>
              <div class="flex gap-2">
                <textarea
                  rows="2"
                  bind:value={replyText}
                  placeholder={i18n.isBangla
                    ? "আপনার রিপ্লাই লিখুন অথবা উপরের AI অটো-রিপ্লাই বাটনে ক্লিক করুন..."
                    : "Write your reply or click AI Auto-Reply above..."}
                  class="flex-1 px-3 py-2 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF] resize-none"
                ></textarea>
                <div class="flex flex-col gap-1.5">
                  <Button
                    class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 px-3 rounded-xl cursor-pointer"
                    disabled={submitting}
                    onclick={() => respond(review.review_id)}
                  >
                    <Send class="w-4 h-4" />
                  </Button>
                  <Button
                    variant="outline"
                    class="h-8 px-3 rounded-xl text-xs cursor-pointer"
                    onclick={() => {
                      replyingTo = null;
                      replyText = "";
                    }}
                  >
                    {i18n.isBangla ? "বাতিল" : "Cancel"}
                  </Button>
                </div>
              </div>
            </div>
          {:else}
            <div class="flex items-center gap-4">
              <button
                class="flex items-center gap-1.5 text-xs text-[#5B4DFF] font-bold hover:underline cursor-pointer"
                onclick={() => {
                  replyingTo = review.review_id;
                  replyText = review.response_text || "";
                }}
              >
                <MessageSquare class="w-3.5 h-3.5" />
                {review.response_text
                  ? (i18n.isBangla ? "রিপ্লাই এডিট" : "Edit Reply")
                  : (i18n.isBangla ? "রিপ্লাই দিন" : "Reply")}
              </button>
              <button
                type="button"
                onclick={() => generateAIReply(review)}
                disabled={generatingReplyFor === review.review_id}
                class="inline-flex items-center gap-1 text-xs font-bold text-violet-700 bg-violet-50 hover:bg-violet-100 border border-violet-200 px-2.5 py-1 rounded-lg transition-colors cursor-pointer"
              >
                <Sparkles class="w-3 h-3" />
                <span>{i18n.isBangla ? "AI অটো-রিপ্লাই" : "AI Auto-Reply"}</span>
              </button>
            </div>
          {/if}
        </div>
      {:else}
        <div
          class="bg-white rounded-2xl border border-slate-200 p-12 text-center"
        >
          <Star class="w-10 h-10 mx-auto mb-3 text-slate-300" />
          <p class="text-sm text-slate-500">
            {i18n.isBangla ? "এখনো কোনো রিভিউ আসেনি" : "No reviews received yet"}
          </p>
        </div>
      {/each}
    </div>
  {/if}
</div>