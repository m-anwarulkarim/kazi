<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { toast } from "svelte-sonner";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Star, MessageSquare, Send, Sparkles, Loader2 } from "lucide-svelte";

  let loading = $state(true);
  let reviews = $state<any[]>([]);
  let searchQuery = $state('');

  let filteredReviews = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q) return reviews;
    return reviews.filter((r: any) =>
      (r.user_name ?? '').toLowerCase().includes(q) ||
      (r.comment ?? '').toLowerCase().includes(q) ||
      (r.response_text ?? '').toLowerCase().includes(q) ||
      (r.order_number ?? '').toLowerCase().includes(q) ||
      String(r.rating ?? '').toLowerCase().includes(q)
    );
  });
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
          t('ai_autoreply_draft_generated_you_can_edit_before_s'),
        );
      } else {
        toast.error(
          res.error ||
            (t('failed_to_generate_ai_reply')),
        );
      }
    } catch {
      toast.error(
        t('could_not_connect_to_ai_service'),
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
        t('failed_to_load_reviews'),
      );
    } finally {
      loading = false;
    }
  }

  async function respond(reviewId: string) {
    if (!replyText.trim()) {
      toast.error(
        t('please_enter_a_response'),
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
          t('reply_saved_successfully'),
        );
        replyingTo = null;
        replyText = "";
        loadReviews();
      } else {
        toast.error(
          res.error ||
            res.message ||
            (t('an_error_occurred')),
        );
      }
    } catch {
      toast.error(t('an_error_occurred'));
    } finally {
      submitting = false;
    }
  }

  function starCount(rating: number): number {
    return Math.min(5, Math.max(0, Math.round(Number(rating) || 0)));
  }

  $effect(() => {
    loadReviews();
  });
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-xl font-black text-foreground">
        {t('customer_reviews')}
      </h1>
      <p class="text-sm text-muted-foreground mt-1">
        {t('view_customer_feedback_and_send_replies')}
      </p>
    </div>
    <Star class="w-8 h-8 text-primary" />
  </div>

  <SearchToolbar bind:value={searchQuery} placeholder={t('ui_search_reviews')} compact resultCount={filteredReviews.length} totalCount={reviews.length} />

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <div
        class="w-8 h-8 border-4 border-primary border-t-transparent rounded-full animate-spin"
      ></div>
    </div>
  {:else if filteredReviews.length === 0}
    <div class="rounded-2xl border border-dashed border-border p-12 text-center space-y-3">
      <p class="text-sm text-muted-foreground">
        {searchQuery.trim().length > 0 ? 'No customer reviews match your search.' : t('ui_no_reviews_yet')}
      </p>
      {#if searchQuery.trim().length > 0}
        <Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
          Clear search
        </Button>
      {/if}
    </div>
  {:else}
    <div class="space-y-3">
      {#each filteredReviews as review}
        <div class="bg-background rounded-2xl border border-border p-4 space-y-3">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-sm font-bold text-foreground">{review.user_name}</p>
              <div class="flex items-center gap-2 mt-0.5">
                <span class="inline-flex items-center gap-0.5">
                  {#each [1, 2, 3, 4, 5] as star}
                    <Star
                      class="w-3.5 h-3.5 {star <= starCount(review.rating)
                        ? 'fill-amber-400 text-amber-400'
                        : 'text-muted-foreground'}"
                    />
                  {/each}
                </span>
                <span class="text-[10px] text-muted-foreground"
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
            <p class="text-sm text-foreground bg-muted rounded-xl p-3">
              {review.comment}
            </p>
          {/if}

          {#if review.response_text}
            <div class="bg-violet-50 border border-violet-100 rounded-xl p-3">
              <p class="text-[10px] font-bold text-primary mb-1">
                {t('your_reply')}
              </p>
              <p class="text-sm text-foreground">{review.response_text}</p>
            </div>
          {/if}

          {#if replyingTo === review.review_id}
            <div class="space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-semibold text-muted-foreground">
                  {t('reply_to_customer')}
                </span>
                <button
                  type="button"
                  onclick={() => generateAIReply(review)}
                  disabled={generatingReplyFor === review.review_id}
                  class="inline-flex items-center gap-1.5 text-[11px] font-bold px-2.5 py-1 rounded-lg bg-violet-50 text-primary hover:bg-violet-100 border border-violet-200 transition-colors disabled:opacity-50 cursor-pointer"
                >
                  {#if generatingReplyFor === review.review_id}
                    <Loader2 class="w-3 h-3 animate-spin" />
                    <span>{t('generating_ai_draft')}</span>
                  {:else}
                    <Sparkles class="w-3 h-3" />
                    <span>{t('ai_autoreply')}</span>
                  {/if}
                </button>
              </div>
              <div class="flex gap-2">
                <textarea
                  rows="2"
                  bind:value={replyText}
                  placeholder={t('write_your_reply_or_click_ai_autoreply_above')}
                  class="flex-1 px-3 py-2 rounded-xl border border-border text-sm outline-none focus:border-primary resize-none"
                ></textarea>
                <div class="flex flex-col gap-1.5">
                  <Button
                    class="bg-primary hover:bg-primary/90 text-white h-9 px-3 rounded-xl cursor-pointer"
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
                    {t('cancel')}
                  </Button>
                </div>
              </div>
            </div>
          {:else}
            <div class="flex items-center gap-4">
              <button
                class="flex items-center gap-1.5 text-xs text-primary font-bold hover:underline cursor-pointer"
                onclick={() => {
                  replyingTo = review.review_id;
                  replyText = review.response_text || "";
                }}
              >
                <MessageSquare class="w-3.5 h-3.5" />
                {review.response_text
                  ? (t('edit_reply'))
                  : (t('reply'))}
              </button>
              <button
                type="button"
                onclick={() => generateAIReply(review)}
                disabled={generatingReplyFor === review.review_id}
                class="inline-flex items-center gap-1 text-xs font-bold text-violet-700 bg-violet-50 hover:bg-violet-100 border border-violet-200 px-2.5 py-1 rounded-lg transition-colors cursor-pointer"
              >
                <Sparkles class="w-3 h-3" />
                <span>{t('ai_autoreply')}</span>
              </button>
            </div>
          {/if}
        </div>
      {:else}
        <div
          class="bg-background rounded-2xl border border-border p-12 text-center"
        >
          <Star class="w-10 h-10 mx-auto mb-3 text-muted-foreground" />
          <p class="text-sm text-muted-foreground">
            {t('no_reviews_received_yet')}
          </p>
        </div>
      {/each}
    </div>
  {/if}
</div>